package controller

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"sort"
	"strings"
	"sync"

	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/rest"
	toolscache "k8s.io/client-go/tools/cache"
	"sigs.k8s.io/controller-runtime/pkg/cache"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/log"
)

// watchScope is one informer: a kind, in one namespace or, with Namespace
// empty, across the cluster.
type watchScope struct {
	GVK       schema.GroupVersionKind
	Namespace string
}

func (s watchScope) String() string {
	if s.Namespace == "" {
		return s.GVK.String() + " across the cluster"
	}
	return s.GVK.String() + " in namespace " + s.Namespace
}

// TargetWatches runs the informers behind target kinds, scoped to what the
// bindings using them need, and lists targets from them.
//
// A kind that only DeviceBindings use is watched in each namespace that has
// one, so the operator needs no cluster-wide read for it. A kind that a
// ClusterDeviceBinding uses is watched across the cluster, and that one
// informer serves the kind's DeviceBindings too. An informer stops when the
// last binding using it goes.
//
// Each informer lives in a cache of its own, because a controller-runtime
// cache fixes its namespaces when it is built and a controller cannot drop a
// watch once added. Events reach the binding controller through one channel,
// registered when the controller is built.
type TargetWatches struct {
	newCache func(namespace string) (cache.Cache, error)
	events   chan event.GenericEvent

	ready   chan struct{}
	baseCtx context.Context

	mu        sync.Mutex
	uses      map[types.NamespacedName]watchScope
	informers map[watchScope]*scopedInformer
}

type scopedInformer struct {
	cache cache.Cache
	stop  context.CancelFunc
	done  chan struct{}
}

// NewTargetWatches returns a TargetWatches that builds its informers from
// config. It must be started, normally by adding it to the manager.
func NewTargetWatches(config *rest.Config, scheme *runtime.Scheme, mapper meta.RESTMapper) (*TargetWatches, error) {
	httpClient, err := rest.HTTPClientFor(config)
	if err != nil {
		return nil, fmt.Errorf("building the target watches' HTTP client: %w", err)
	}
	return newTargetWatches(func(namespace string) (cache.Cache, error) {
		return cache.New(config, cacheOptions(httpClient, scheme, mapper, namespace))
	}), nil
}

func cacheOptions(httpClient *http.Client, scheme *runtime.Scheme, mapper meta.RESTMapper, namespace string) cache.Options {
	opts := cache.Options{HTTPClient: httpClient, Scheme: scheme, Mapper: mapper}
	if namespace != "" {
		opts.DefaultNamespaces = map[string]cache.Config{namespace: {}}
	}
	return opts
}

func newTargetWatches(newCache func(namespace string) (cache.Cache, error)) *TargetWatches {
	return &TargetWatches{
		newCache:  newCache,
		events:    make(chan event.GenericEvent, 64),
		ready:     make(chan struct{}),
		uses:      map[types.NamespacedName]watchScope{},
		informers: map[watchScope]*scopedInformer{},
	}
}

// Events carries a GenericEvent for every change to a watched target.
func (w *TargetWatches) Events() <-chan event.GenericEvent { return w.events }

// Start implements manager.Runnable. Informers run until ctx ends.
func (w *TargetWatches) Start(ctx context.Context) error {
	w.mu.Lock()
	w.baseCtx = ctx
	close(w.ready)
	w.mu.Unlock()

	<-ctx.Done()

	w.mu.Lock()
	defer w.mu.Unlock()
	for scope, informer := range w.informers {
		informer.halt()
		delete(w.informers, scope)
	}
	return nil
}

// Watch implements TargetWatcher: the binding uses gvk in namespace, or
// across the cluster when namespace is empty. A binding uses one kind in one
// scope, so a second call replaces the first.
func (w *TargetWatches) Watch(ctx context.Context, binding types.NamespacedName, gvk schema.GroupVersionKind, namespace string) error {
	select {
	case <-w.ready:
	case <-ctx.Done():
		return ctx.Err()
	}

	w.mu.Lock()
	defer w.mu.Unlock()
	previous, had := w.uses[binding]
	w.uses[binding] = watchScope{GVK: gvk, Namespace: namespace}
	if err := w.syncLocked(ctx); err != nil {
		if had {
			w.uses[binding] = previous
		} else {
			delete(w.uses, binding)
		}
		return err
	}
	return nil
}

// Unwatch implements TargetWatcher: the binding uses no target any more.
func (w *TargetWatches) Unwatch(binding types.NamespacedName) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if _, ok := w.uses[binding]; !ok {
		return
	}
	delete(w.uses, binding)
	// Stopping informers cannot fail, and nothing new is started.
	_ = w.syncLocked(context.Background())
}

// desiredLocked is the informers the current uses need.
func (w *TargetWatches) desiredLocked() map[watchScope]bool {
	clusterWide := map[schema.GroupVersionKind]bool{}
	for _, use := range w.uses {
		if use.Namespace == "" {
			clusterWide[use.GVK] = true
		}
	}
	desired := map[watchScope]bool{}
	for _, use := range w.uses {
		if clusterWide[use.GVK] {
			use.Namespace = ""
		}
		desired[use] = true
	}
	return desired
}

// syncLocked starts the informers the uses need and stops the rest. New
// informers are started before old ones stop, so a kind moving from
// namespaces to the cluster is never unwatched in between.
func (w *TargetWatches) syncLocked(ctx context.Context) error {
	desired := w.desiredLocked()
	for scope := range desired {
		if _, ok := w.informers[scope]; ok {
			continue
		}
		informer, err := w.startLocked(scope)
		if err != nil {
			return err
		}
		w.informers[scope] = informer
		log.FromContext(ctx).Info("watching target kind", "kind", scope.GVK.String(), "namespace", scope.Namespace)
	}
	for scope, informer := range w.informers {
		if desired[scope] {
			continue
		}
		informer.halt()
		delete(w.informers, scope)
		log.FromContext(ctx).Info("stopped watching target kind", "kind", scope.GVK.String(), "namespace", scope.Namespace)
	}
	return nil
}

func (w *TargetWatches) startLocked(scope watchScope) (*scopedInformer, error) {
	c, err := w.newCache(scope.Namespace)
	if err != nil {
		return nil, fmt.Errorf("watching %s: %w", scope, err)
	}
	ctx, stop := context.WithCancel(w.baseCtx)
	informer := &scopedInformer{cache: c, stop: stop, done: make(chan struct{})}
	go func() {
		defer close(informer.done)
		if err := c.Start(ctx); err != nil {
			log.FromContext(ctx).Error(err, "target informer stopped", "scope", scope.String())
		}
	}()

	object := &unstructured.Unstructured{}
	object.SetGroupVersionKind(scope.GVK)
	// Not blocking: an informer the API server refuses never syncs, and
	// listing from it times out where the caller can report it.
	shared, err := c.GetInformer(ctx, object, cache.BlockUntilSynced(false))
	if err == nil {
		_, err = shared.AddEventHandler(w.forward(ctx, scope.GVK))
	}
	if err != nil {
		informer.halt()
		return nil, fmt.Errorf("watching %s: %w", scope, err)
	}
	return informer, nil
}

func (i *scopedInformer) halt() {
	i.stop()
	<-i.done
}

// forward sends every change to a target as a GenericEvent. A send gives up
// when the informer stops, so a stopped informer is never stuck on a
// controller that has stopped reading.
func (w *TargetWatches) forward(ctx context.Context, gvk schema.GroupVersionKind) toolscache.ResourceEventHandler {
	send := func(obj any) {
		if tombstone, ok := obj.(toolscache.DeletedFinalStateUnknown); ok {
			obj = tombstone.Obj
		}
		object, ok := obj.(*unstructured.Unstructured)
		if !ok {
			return
		}
		if object.GroupVersionKind() != gvk {
			object = object.DeepCopy()
			object.SetGroupVersionKind(gvk)
		}
		select {
		case w.events <- event.GenericEvent{Object: object}:
		case <-ctx.Done():
		}
	}
	return toolscache.ResourceEventHandlerFuncs{
		AddFunc: send,
		// A change of labels can take an object out of a binding's selection, and the binding must
		// hear of it to retract the device, so the old object is forwarded as well.
		UpdateFunc: func(old, obj any) {
			if labelsChanged(old, obj) {
				send(old)
			}
			send(obj)
		},
		DeleteFunc: send,
	}
}

// errNotWatched is a read from a scope no binding watches.
var errNotWatched = errors.New("not watched")

// cacheFor is the informer that serves reads of gvk in namespace: the
// cluster-wide one if it runs, else the namespace's own.
func (w *TargetWatches) cacheFor(gvk schema.GroupVersionKind, namespace string) (cache.Cache, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if informer, ok := w.informers[watchScope{GVK: gvk}]; ok {
		return informer.cache, nil
	}
	if informer, ok := w.informers[watchScope{GVK: gvk, Namespace: namespace}]; ok && namespace != "" {
		return informer.cache, nil
	}
	return nil, fmt.Errorf("%s: %w", watchScope{GVK: gvk, Namespace: namespace}, errNotWatched)
}

// Get implements client.Reader from the informer that watches the object.
func (w *TargetWatches) Get(ctx context.Context, key client.ObjectKey, obj client.Object, opts ...client.GetOption) error {
	c, err := w.cacheFor(obj.GetObjectKind().GroupVersionKind(), key.Namespace)
	if err != nil {
		return err
	}
	return whenStarted(ctx, c, func() error { return c.Get(ctx, key, obj, opts...) })
}

// whenStarted runs read, and once more after the cache syncs if the cache
// had not started yet. Watch starts an informer in the background and
// returns, so the first read after it can arrive before the informer runs,
// and an unstarted cache fails a read at once rather than blocking like a
// started one. Waiting is bounded by ctx, as a read from an unsynced cache
// is.
func whenStarted(ctx context.Context, c cache.Cache, read func() error) error {
	err := read()
	var notStarted *cache.ErrCacheNotStarted
	if !errors.As(err, &notStarted) {
		return err
	}
	if !c.WaitForCacheSync(ctx) {
		return fmt.Errorf("waiting for the target informer: %w", context.Cause(ctx))
	}
	return read()
}

// List implements client.Reader from the informer that watches the listed
// namespace, or the cluster-wide one.
func (w *TargetWatches) List(ctx context.Context, list client.ObjectList, opts ...client.ListOption) error {
	gvk := list.GetObjectKind().GroupVersionKind()
	gvk.Kind = strings.TrimSuffix(gvk.Kind, "List")
	listOpts := &client.ListOptions{}
	listOpts.ApplyOptions(opts)
	c, err := w.cacheFor(gvk, listOpts.Namespace)
	if err != nil {
		return err
	}
	return whenStarted(ctx, c, func() error { return c.List(ctx, list, opts...) })
}

// running lists the informers that run now, for tests.
func (w *TargetWatches) running() []watchScope {
	w.mu.Lock()
	defer w.mu.Unlock()
	scopes := make([]watchScope, 0, len(w.informers))
	for scope := range w.informers {
		scopes = append(scopes, scope)
	}
	sort.Slice(scopes, func(i, j int) bool { return scopes[i].String() < scopes[j].String() })
	return scopes
}

// labelsChanged reports whether an update changed the labels of an informer object.
func labelsChanged(old, updated any) bool {
	before, ok1 := old.(*unstructured.Unstructured)
	after, ok2 := updated.(*unstructured.Unstructured)
	return ok1 && ok2 && !maps.Equal(before.GetLabels(), after.GetLabels())
}
