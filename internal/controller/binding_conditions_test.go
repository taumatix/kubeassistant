package controller

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/rest"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/fieldschema"
	"github.com/taumatix/kubeassistant/internal/hadevice"
	"github.com/taumatix/kubeassistant/internal/mqttbroker"
)

// accessFuncs is a hand-written AccessReviewer.
type accessFuncs struct {
	canWatch func(resource schema.GroupVersionResource, namespace string) (bool, string, error)
}

func (a accessFuncs) CanWatch(_ context.Context, resource schema.GroupVersionResource, namespace string) (bool, string, error) {
	return a.canWatch(resource, namespace)
}

// watchFuncs is a hand-written TargetWatcher that records which scope each
// binding uses now, and every Watch call.
type watchFuncs struct {
	uses    map[types.NamespacedName]watchScope
	started []watchScope
}

func (w *watchFuncs) Watch(_ context.Context, binding types.NamespacedName, gvk schema.GroupVersionKind, namespace string) error {
	scope := watchScope{GVK: gvk, Namespace: namespace}
	w.uses[binding] = scope
	w.started = append(w.started, scope)
	return nil
}

func (w *watchFuncs) Unwatch(binding types.NamespacedName) { delete(w.uses, binding) }

func newBindingReconciler(access AccessReviewer) (*BindingReconciler, *watchFuncs) {
	watches := &watchFuncs{uses: map[types.NamespacedName]watchScope{}}
	return &BindingReconciler{
		Client:     k8sClient,
		Targets:    k8sClient,
		RESTMapper: k8sClient.RESTMapper(),
		Access:     access,
		Watches:    watches,
		Schemas:    schemas,
		Publisher:  hadevice.NewPublisher(mqttbroker.NewFake(), testDiscoveryPrefix),
		Router:     NewCommandRouter(k8sClient, nil, schemas),
		Published:  NewDeviceSet(),
	}, watches
}

func allowAll() AccessReviewer {
	return accessFuncs{canWatch: func(schema.GroupVersionResource, string) (bool, string, error) { return true, "", nil }}
}

// reviewedScopes is an AccessReviewer that allows everything and records the
// namespace of each review.
func reviewedScopes(namespaces *[]string) AccessReviewer {
	return accessFuncs{canWatch: func(_ schema.GroupVersionResource, namespace string) (bool, string, error) {
		*namespaces = append(*namespaces, namespace)
		return true, "", nil
	}}
}

func reconcileBinding(t *testing.T, r *BindingReconciler, key client.ObjectKey) (ctrl.Result, *kubeassistantv1.DeviceBinding) {
	t.Helper()
	result, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)
	current := &kubeassistantv1.DeviceBinding{}
	require.NoError(t, k8sClient.Get(context.Background(), key, current))
	return result, current
}

func findCondition(t *testing.T, conditions []metav1.Condition, conditionType string) metav1.Condition {
	t.Helper()
	for _, c := range conditions {
		if c.Type == conditionType {
			return c
		}
	}
	t.Fatalf("no %s condition in %+v", conditionType, conditions)
	return metav1.Condition{}
}

func TestAForbiddenTargetIsReportedAndRetried(t *testing.T) {
	b := replicasBinding(newNamespace(t), "media", replicasEntities())
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, watches := newBindingReconciler(accessFuncs{canWatch: func(schema.GroupVersionResource, string) (bool, string, error) {
		return false, "the operator may not list deployments.apps in namespace home", nil
	}})
	key := client.ObjectKeyFromObject(b)
	// Watched before the grant was revoked.
	watches.uses[key] = watchScope{GVK: deploymentKind, Namespace: b.Namespace}

	result, current := reconcileBinding(t, r, key)

	watched := findCondition(t, current.Status.Conditions, kubeassistantv1.ConditionTargetWatched)
	assert.Equal(t, metav1.ConditionFalse, watched.Status)
	assert.Equal(t, "Forbidden", watched.Reason)
	assert.Equal(t, "the operator may not list deployments.apps in namespace home", watched.Message)
	assert.Equal(t, metav1.ConditionFalse, findCondition(t, current.Status.Conditions, kubeassistantv1.ConditionReady).Status)
	assert.Equal(t, retryForbidden, result.RequeueAfter, "a grant raises no event, so look again")
	assert.Empty(t, watches.uses, "a binding that cannot watch its kind holds no informer")
}

func TestAnUnservedKindIsReported(t *testing.T) {
	b := replicasBinding(newNamespace(t), "media", replicasEntities())
	b.Spec.Target.APIVersion = "example.invalid/v1"
	b.Spec.Target.Kind = "Widget"
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, _ := newBindingReconciler(allowAll())

	result, current := reconcileBinding(t, r, client.ObjectKeyFromObject(b))

	assert.Equal(t, "KindNotFound", findCondition(t, current.Status.Conditions, kubeassistantv1.ConditionTargetWatched).Reason)
	assert.Equal(t, retryKindNotFound, result.RequeueAfter)
}

func TestANamespacedBindingRefusesAClusterScopedKind(t *testing.T) {
	b := replicasBinding(newNamespace(t), "nodes", map[string]kubeassistantv1.BindingEntity{
		"unschedulable": {Platform: kubeassistantv1.PlatformSwitch, Path: ".spec.unschedulable"},
	})
	b.Spec.Target.APIVersion = "v1"
	b.Spec.Target.Kind = "Node"
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, _ := newBindingReconciler(allowAll())

	_, current := reconcileBinding(t, r, client.ObjectKeyFromObject(b))

	assert.Equal(t, "ClusterScopedKind", findCondition(t, current.Status.Conditions, kubeassistantv1.ConditionTargetWatched).Reason)
}

func TestEntitiesTheDomainCannotServeAreReported(t *testing.T) {
	b := replicasBinding(newNamespace(t), "media", map[string]kubeassistantv1.BindingEntity{
		"hvac": {Platform: kubeassistantv1.PlatformClimate, Path: ".spec.replicas"},
	})
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, watches := newBindingReconciler(allowAll())
	key := client.ObjectKeyFromObject(b)
	// Watched while its entities were valid.
	watches.uses[key] = watchScope{GVK: deploymentKind, Namespace: b.Namespace}

	_, current := reconcileBinding(t, r, key)

	ready := findCondition(t, current.Status.Conditions, kubeassistantv1.ConditionReady)
	assert.Equal(t, "InvalidEntities", ready.Reason)
	assert.Contains(t, ready.Message, "climate has several controls")
	assert.Empty(t, watches.uses, "a binding that publishes nothing holds no informer")
}

func TestAWritablePathToAnObjectIsInvalid(t *testing.T) {
	b := replicasBinding(newNamespace(t), "media", map[string]kubeassistantv1.BindingEntity{
		"template": {Platform: kubeassistantv1.PlatformText, Path: ".spec.template"},
	})
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, watches := newBindingReconciler(allowAll())
	key := client.ObjectKeyFromObject(b)
	// Watched while its spec was good.
	watches.uses[key] = watchScope{GVK: deploymentKind, Namespace: b.Namespace}

	_, current := reconcileBinding(t, r, key)

	message := `entity "template": .spec.template is an object, which a command cannot write`
	ready := findCondition(t, current.Status.Conditions, kubeassistantv1.ConditionReady)
	assert.Equal(t, metav1.ConditionFalse, ready.Status)
	assert.Equal(t, ReasonInvalidPath, ready.Reason)
	assert.Equal(t, message, ready.Message)
	watched := findCondition(t, current.Status.Conditions, kubeassistantv1.ConditionTargetWatched)
	assert.Equal(t, metav1.ConditionFalse, watched.Status)
	assert.Equal(t, ReasonInvalidPath, watched.Reason)
	assert.Equal(t, message, watched.Message)
	assert.Empty(t, watches.started, "an invalid path is found before any informer starts")
	assert.Empty(t, watches.uses, "the informer it held for its previous spec is released")
}

// unpublishedSchemas is a FieldTypes for a kind whose schema the API server
// does not publish yet, as right after its CRD is installed.
type unpublishedSchemas struct{}

func (unpublishedSchemas) Lookup(context.Context, schema.GroupVersionKind, []string) (fieldschema.Type, error) {
	return fieldschema.Unknown, fieldschema.ErrKindNotPublished
}

func TestAnUnpublishedSchemaPublishesUncheckedAndLooksAgain(t *testing.T) {
	ns := newNamespace(t)
	createDeployment(t, ns, "jellyfin", map[string]string{"tier": "media"}, 1)
	b := replicasBinding(ns, "media", replicasEntities())
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, watches := newBindingReconciler(allowAll())
	r.Schemas = unpublishedSchemas{}

	result, current := reconcileBinding(t, r, client.ObjectKeyFromObject(b))

	assert.Equal(t, retrySchemaUnpublished, result.RequeueAfter)
	assert.Equal(t, []watchScope{{deploymentKind, ns}}, watches.started, "it publishes, so it is watched")
	assert.Equal(t, metav1.ConditionTrue, findCondition(t, current.Status.Conditions, kubeassistantv1.ConditionTargetWatched).Status)
	assert.Equal(t, metav1.ConditionTrue, findCondition(t, current.Status.Conditions, kubeassistantv1.ConditionReady).Status)
	assert.Len(t, current.Status.Devices, 1)
}

func TestAReadOnlyPathToAnObjectIsPublishedAsJSON(t *testing.T) {
	b := replicasBinding(newNamespace(t), "media", map[string]kubeassistantv1.BindingEntity{
		"selector": {Platform: kubeassistantv1.PlatformSensor, Path: ".spec.selector"},
	})
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, _ := newBindingReconciler(allowAll())

	_, current := reconcileBinding(t, r, client.ObjectKeyFromObject(b))

	assert.Equal(t, metav1.ConditionTrue, findCondition(t, current.Status.Conditions, kubeassistantv1.ConditionReady).Status)
}

// The fixtures in internal/fieldschema assume how the API server publishes a
// built-in IntOrString; this asks a real one.
func TestTheAPIServerPublishesABuiltinIntOrStringAsSuch(t *testing.T) {
	declared, err := schemas.Lookup(context.Background(),
		schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"},
		[]string{"spec", "strategy", "rollingUpdate", "maxSurge"})

	require.NoError(t, err)
	assert.Equal(t, fieldschema.IntOrString, declared)
}

func TestANamespacedBindingIsWatchedInItsNamespace(t *testing.T) {
	ns := newNamespace(t)
	b := replicasBinding(ns, "media", replicasEntities())
	require.NoError(t, k8sClient.Create(context.Background(), b))
	var reviewed []string
	r, watches := newBindingReconciler(reviewedScopes(&reviewed))

	_, current := reconcileBinding(t, r, client.ObjectKeyFromObject(b))

	assert.Equal(t, metav1.ConditionTrue, findCondition(t, current.Status.Conditions, kubeassistantv1.ConditionTargetWatched).Status)
	assert.Equal(t, []string{ns}, reviewed, "access is reviewed in the binding's namespace only")
	assert.Equal(t, map[types.NamespacedName]watchScope{
		client.ObjectKeyFromObject(b): {GVK: deploymentKind, Namespace: ns},
	}, watches.uses)
}

func TestAClusterBindingIsWatchedAcrossTheCluster(t *testing.T) {
	ctx := context.Background()
	name := "media-" + newNamespace(t)
	b := &kubeassistantv1.ClusterDeviceBinding{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: kubeassistantv1.ClusterDeviceBindingSpec{
			Target: kubeassistantv1.ClusterBindingTarget{
				APIVersion: "apps/v1",
				Kind:       "Deployment",
				Selector:   metav1.LabelSelector{MatchLabels: map[string]string{"tier": name}},
			},
			Device:   kubeassistantv1.DeviceDetails{Name: "{{ .metadata.name }}"},
			Entities: replicasEntities(),
		},
	}
	require.NoError(t, k8sClient.Create(ctx, b))
	var reviewed []string
	r, watches := newBindingReconciler(reviewedScopes(&reviewed))
	key := client.ObjectKeyFromObject(b)
	t.Cleanup(func() {
		require.NoError(t, k8sClient.Delete(ctx, b))
		_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
		require.NoError(t, err, "finalizing")
		assert.Empty(t, watches.uses, "a finalized binding holds no informer")
	})

	_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: key})
	require.NoError(t, err)

	assert.Equal(t, []string{""}, reviewed, "access is reviewed across the cluster")
	assert.Equal(t, map[types.NamespacedName]watchScope{key: {GVK: deploymentKind}}, watches.uses)
}

func TestADeletedBindingReleasesItsWatch(t *testing.T) {
	b := replicasBinding(newNamespace(t), "media", replicasEntities())
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, watches := newBindingReconciler(allowAll())
	key := client.ObjectKeyFromObject(b)
	reconcileBinding(t, r, key)
	require.Len(t, watches.uses, 1)

	require.NoError(t, k8sClient.Delete(context.Background(), b))
	_, err := r.Reconcile(context.Background(), ctrl.Request{NamespacedName: key})
	require.NoError(t, err)

	assert.Empty(t, watches.uses)
}

// The reviewer asks the real API server, so it is tested against users the
// RBAC authorizer has granted nothing, or one namespace.
func TestSelfAccessReviewerReportsWhatRBACAllows(t *testing.T) {
	deployments := schema.GroupVersionResource{Group: "apps", Version: "v1", Resource: "deployments"}

	allowed, _, err := (&SelfAccessReviewer{Client: k8sClient}).CanWatch(context.Background(), deployments, "")
	require.NoError(t, err)
	assert.True(t, allowed, "the suite's admin may watch deployments")

	nobody := userClient(t, "nobody")
	allowed, reason, err := (&SelfAccessReviewer{Client: nobody}).CanWatch(context.Background(), deployments, "")
	require.NoError(t, err)
	assert.False(t, allowed)
	assert.Contains(t, reason, "may not list deployments.apps across the cluster")
}

func TestSelfAccessReviewerReviewsOneNamespace(t *testing.T) {
	ctx := context.Background()
	deployments := schema.GroupVersionResource{Group: "apps", Version: "v1", Resource: "deployments"}
	home := newNamespace(t)
	user := "home-reader-" + home
	grantDeployments(t, home, user)
	reviewer := &SelfAccessReviewer{Client: userClient(t, user)}

	allowed, _, err := reviewer.CanWatch(ctx, deployments, home)
	require.NoError(t, err)
	assert.True(t, allowed, "a Role in the namespace is enough to watch there")

	allowed, reason, err := reviewer.CanWatch(ctx, deployments, "default")
	require.NoError(t, err)
	assert.False(t, allowed)
	assert.Contains(t, reason, "may not list deployments.apps in namespace default")
	assert.Contains(t, reason, "Role in that namespace")

	allowed, _, err = reviewer.CanWatch(ctx, deployments, "")
	require.NoError(t, err)
	assert.False(t, allowed, "a Role grants nothing across the cluster")
}

// userClient is a client authenticated as a new envtest user.
func userClient(t *testing.T, name string) client.Client {
	t.Helper()
	c, err := client.New(userConfig(t, name), client.Options{Scheme: k8sClient.Scheme()})
	require.NoError(t, err)
	return c
}

// grantDeployments gives user what the README's namespaced example gives the
// operator: get, list, watch and patch on Deployments in namespace.
func grantDeployments(t *testing.T, namespace, user string) {
	t.Helper()
	ctx := context.Background()
	require.NoError(t, k8sClient.Create(ctx, &rbacv1.Role{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "kubeassistant-targets"},
		Rules: []rbacv1.PolicyRule{{
			APIGroups: []string{"apps"},
			Resources: []string{"deployments"},
			Verbs:     []string{"get", "list", "watch", "patch"},
		}},
	}))
	require.NoError(t, k8sClient.Create(ctx, &rbacv1.RoleBinding{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "kubeassistant-targets"},
		RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "Role", Name: "kubeassistant-targets"},
		Subjects:   []rbacv1.Subject{{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: user}},
	}))
}

// userConfig authenticates as a new envtest user, whom RBAC grants nothing
// until a test binds a role to name.
func userConfig(t *testing.T, name string) *rest.Config {
	t.Helper()
	user, err := testEnv.AddUser(envtest.User{Name: name}, nil)
	require.NoError(t, err)
	return user.Config()
}
