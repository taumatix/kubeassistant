package controller

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
)

var deploymentKind = schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"}

// startTargetWatches runs a TargetWatches against the suite's API server until
// the test ends, and returns the channel its target events arrive on.
func startTargetWatches(t *testing.T) (*TargetWatches, <-chan event.GenericEvent) {
	t.Helper()
	watches, err := NewTargetWatches(cfg, k8sClient.Scheme(), k8sClient.RESTMapper())
	require.NoError(t, err)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- watches.Start(ctx) }()
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
		assert.Empty(t, watches.running(), "stopping the watches stops every informer")
	})
	return watches, watches.Events()
}

func namespacedUse(namespace, name string) types.NamespacedName {
	return types.NamespacedName{Namespace: namespace, Name: name}
}

func clusterUse(name string) types.NamespacedName { return types.NamespacedName{Name: name} }

func TestNamespacedBindingsWatchOnlyTheirNamespaces(t *testing.T) {
	ctx := context.Background()
	watches, _ := startTargetWatches(t)
	home := newNamespace(t)
	garage := home + "-garage"
	require.NoError(t, createNamespace(garage))

	require.NoError(t, watches.Watch(ctx, namespacedUse(home, "media"), deploymentKind, home))
	require.NoError(t, watches.Watch(ctx, namespacedUse(home, "lights"), deploymentKind, home))
	require.NoError(t, watches.Watch(ctx, namespacedUse(garage, "door"), deploymentKind, garage))

	assert.ElementsMatch(t, []watchScope{{deploymentKind, home}, {deploymentKind, garage}}, watches.running(),
		"one informer per namespace, shared by the bindings in it")

	watches.Unwatch(namespacedUse(home, "media"))
	assert.ElementsMatch(t, []watchScope{{deploymentKind, home}, {deploymentKind, garage}}, watches.running(),
		"another binding in home still uses its informer")

	watches.Unwatch(namespacedUse(home, "lights"))
	assert.Equal(t, []watchScope{{deploymentKind, garage}}, watches.running(),
		"the last binding in a namespace stops its informer")
}

func TestAClusterBindingReplacesNamespaceInformers(t *testing.T) {
	ctx := context.Background()
	watches, _ := startTargetWatches(t)
	home := newNamespace(t)

	require.NoError(t, watches.Watch(ctx, namespacedUse(home, "media"), deploymentKind, home))
	require.NoError(t, watches.Watch(ctx, clusterUse("everything"), deploymentKind, ""))
	assert.Equal(t, []watchScope{{deploymentKind, ""}}, watches.running(),
		"a cluster-wide informer already sees home")

	watches.Unwatch(clusterUse("everything"))
	assert.Equal(t, []watchScope{{deploymentKind, home}}, watches.running(),
		"without the cluster binding, home needs its own informer again")
}

func TestRewatchingMovesABindingsUse(t *testing.T) {
	ctx := context.Background()
	watches, _ := startTargetWatches(t)
	home := newNamespace(t)
	statefulSets := schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "StatefulSet"}

	require.NoError(t, watches.Watch(ctx, namespacedUse(home, "media"), deploymentKind, home))
	require.NoError(t, watches.Watch(ctx, namespacedUse(home, "media"), statefulSets, home))

	assert.Equal(t, []watchScope{{statefulSets, home}}, watches.running(),
		"a binding whose target kind changed no longer holds the old kind's informer")
}

func TestTargetsAreListedAndChangesForwardedFromTheScopedInformer(t *testing.T) {
	ctx := context.Background()
	watches, events := startTargetWatches(t)
	home := newNamespace(t)
	createDeployment(t, home, "jellyfin", map[string]string{"tier": "media"}, 1)

	require.NoError(t, watches.Watch(ctx, namespacedUse(home, "media"), deploymentKind, home))

	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(deploymentKind.GroupVersion().WithKind("DeploymentList"))
	listCtx, cancel := context.WithTimeout(ctx, eventually)
	defer cancel()
	require.NoError(t, watches.List(listCtx, list, client.InNamespace(home),
		client.MatchingLabels{"tier": "media"}))
	require.Len(t, list.Items, 1)
	assert.Equal(t, "jellyfin", list.Items[0].GetName())

	got := awaitEvent(t, events, home, "jellyfin")
	assert.Equal(t, deploymentKind, got.Object.GetObjectKind().GroupVersionKind(),
		"the binding controller maps an event by its kind")
}

func TestAWatchThatCannotStartKeepsTheBindingsPreviousUse(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	working, err := NewTargetWatches(cfg, k8sClient.Scheme(), k8sClient.RESTMapper())
	require.NoError(t, err)
	watches := newTargetWatches(func(namespace string) (cache.Cache, error) {
		if namespace == "broken" {
			return nil, errors.New("no cache for you")
		}
		return working.newCache(namespace)
	})
	go func() { _ = watches.Start(ctx) }()
	home := newNamespace(t)
	require.NoError(t, watches.Watch(ctx, namespacedUse(home, "media"), deploymentKind, home))

	err = watches.Watch(ctx, namespacedUse(home, "media"), deploymentKind, "broken")

	assert.ErrorContains(t, err, "no cache for you")
	assert.Equal(t, []watchScope{{deploymentKind, home}}, watches.running(),
		"the binding keeps the informer it had")
	require.NoError(t, watches.Watch(ctx, namespacedUse(home, "lights"), deploymentKind, home),
		"the failed use is not left behind to fail every later watch")
}

func TestListingAnUnwatchedScopeFails(t *testing.T) {
	watches, _ := startTargetWatches(t)
	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(deploymentKind.GroupVersion().WithKind("DeploymentList"))

	err := watches.List(context.Background(), list, client.InNamespace("nowhere"))

	assert.ErrorContains(t, err, "not watched")
}

func createNamespace(name string) error {
	return k8sClient.Create(context.Background(), &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name}})
}

func awaitEvent(t *testing.T, events <-chan event.GenericEvent, namespace, name string) event.GenericEvent {
	t.Helper()
	timeout := time.After(eventually)
	for {
		select {
		case got := <-events:
			if got.Object.GetNamespace() == namespace && got.Object.GetName() == name {
				return got
			}
		case <-timeout:
			t.Fatalf("no event for %s/%s", namespace, name)
		}
	}
}

// Watch starts an informer's cache in the background and returns, so the
// binding reconciler's first List can reach the cache before it runs. CI saw
// it on main at 9fb996e: "the cache is not started, can not read objects".
func TestAReadBeforeTheInformerStartsWaitsForIt(t *testing.T) {
	home := newNamespace(t)
	createDeployment(t, home, "jellyfin", nil, 1)
	httpClient, err := rest.HTTPClientFor(cfg)
	require.NoError(t, err)
	c, err := cache.New(cfg, cacheOptions(httpClient, k8sClient.Scheme(), k8sClient.RESTMapper(), home))
	require.NoError(t, err)

	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(deploymentKind.GroupVersion().WithKind("DeploymentList"))
	read := func() error { return c.List(context.Background(), list, client.InNamespace(home)) }

	// The cause: an unstarted cache refuses at once instead of blocking.
	var notStarted *cache.ErrCacheNotStarted
	require.ErrorAs(t, read(), &notStarted)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	t.Cleanup(func() {
		cancel()
		assert.NoError(t, <-done)
	})
	go func() {
		time.Sleep(200 * time.Millisecond)
		done <- c.Start(ctx)
	}()

	readCtx, stop := context.WithTimeout(context.Background(), eventually)
	defer stop()
	require.NoError(t, whenStarted(readCtx, c, read))
	require.Len(t, list.Items, 1)
	assert.Equal(t, "jellyfin", list.Items[0].GetName())
}

func TestAReadFromACacheThatNeverStartsEndsWithItsContext(t *testing.T) {
	httpClient, err := rest.HTTPClientFor(cfg)
	require.NoError(t, err)
	c, err := cache.New(cfg, cacheOptions(httpClient, k8sClient.Scheme(), k8sClient.RESTMapper(), "default"))
	require.NoError(t, err)
	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(deploymentKind.GroupVersion().WithKind("DeploymentList"))

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	err = whenStarted(ctx, c, func() error { return c.List(ctx, list) })
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}
