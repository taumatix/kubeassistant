package controller

import (
	"context"
	"fmt"
	"sync"
	"time"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/manager"
	"sigs.k8s.io/controller-runtime/pkg/predicate"
	"sigs.k8s.io/controller-runtime/pkg/source"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/fieldschema"
	"github.com/taumatix/kubeassistant/internal/hamirror"
)

// Field indexes the notifier looks objects up by.
const (
	indexDeviceID = "spec.deviceID"
	indexEntityID = "spec.fields.entityID"
)

// MirrorOptions are what mirroring needs beyond the manager.
type MirrorOptions struct {
	Store  *hamirror.Store
	Caller ServiceCaller
	// AllowControl is --ha-control.
	AllowControl bool
	// SyncInterval batches entity changes: the objects that hold a changed
	// entity are reconciled at most once per interval.
	SyncInterval time.Duration
}

// SetupMirror registers the mirror, device and entity binding controllers.
// Like Setup, it is shared by cmd/kubeassistant and the tests.
func SetupMirror(mgr ctrl.Manager, opts MirrorOptions) error {
	schemas, err := fieldschema.NewResolverForConfig(mgr.GetConfig())
	if err != nil {
		return fmt.Errorf("reading published schemas: %w", err)
	}
	indexer := mgr.GetFieldIndexer()
	ctx := context.Background()
	if err := indexer.IndexField(ctx, &kubeassistantv1.HomeAssistantDevice{}, indexDeviceID,
		func(o client.Object) []string {
			return []string{string(o.(*kubeassistantv1.HomeAssistantDevice).Spec.DeviceID)}
		}); err != nil {
		return fmt.Errorf("indexing devices: %w", err)
	}
	if err := indexer.IndexField(ctx, &kubeassistantv1.HomeAssistantEntityBinding{}, indexEntityID,
		func(o client.Object) []string {
			var out []string
			for _, f := range o.(*kubeassistantv1.HomeAssistantEntityBinding).Spec.Fields {
				out = append(out, string(f.EntityID))
			}
			return out
		}); err != nil {
		return fmt.Errorf("indexing entity bindings: %w", err)
	}

	n := &notifier{
		reader:   mgr.GetCache(),
		store:    opts.Store,
		interval: opts.SyncInterval,
		mirrors:  make(chan event.GenericEvent, 1024),
		devices:  make(chan event.GenericEvent, 1024),
		bindings: make(chan event.GenericEvent, 1024),
		entities: map[string]bool{},
	}
	opts.Store.OnChange(n.record)
	if err := mgr.Add(manager.RunnableFunc(n.run)); err != nil {
		return fmt.Errorf("registering the Home Assistant notifier: %w", err)
	}

	if err := ctrl.NewControllerManagedBy(mgr).
		Named("homeassistantmirror").
		For(&kubeassistantv1.HomeAssistantMirror{}, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		Owns(&kubeassistantv1.HomeAssistantDevice{}, builder.WithPredicates(predicate.Funcs{
			// A device's own status writes do not change what the mirror holds.
			UpdateFunc: func(event.UpdateEvent) bool { return false },
		})).
		WatchesRawSource(source.Channel(n.mirrors, &handler.EnqueueRequestForObject{})).
		Complete(&MirrorReconciler{Client: mgr.GetClient(), Store: opts.Store}); err != nil {
		return fmt.Errorf("registering the mirror controller: %w", err)
	}

	if err := ctrl.NewControllerManagedBy(mgr).
		Named("homeassistantdevice").
		For(&kubeassistantv1.HomeAssistantDevice{}, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		WatchesRawSource(source.Channel(n.devices, &handler.EnqueueRequestForObject{})).
		Complete(&MirroredDeviceReconciler{
			Client: mgr.GetClient(), Store: opts.Store, Caller: opts.Caller, AllowControl: opts.AllowControl,
		}); err != nil {
		return fmt.Errorf("registering the device controller: %w", err)
	}

	if err := ctrl.NewControllerManagedBy(mgr).
		Named("homeassistantentitybinding").
		For(&kubeassistantv1.HomeAssistantEntityBinding{}, builder.WithPredicates(predicate.GenerationChangedPredicate{})).
		WatchesRawSource(source.Channel(n.bindings, &handler.EnqueueRequestForObject{})).
		Complete(&EntityBindingReconciler{
			Client: mgr.GetClient(), Targets: mgr.GetClient(), Store: opts.Store, Schemas: schemas,
		}); err != nil {
		return fmt.Errorf("registering the entity binding controller: %w", err)
	}
	return nil
}

// notifier turns store changes into reconciles, batched per interval so a
// chatty sensor costs one status write per interval rather than one per
// report.
type notifier struct {
	reader   client.Reader
	store    *hamirror.Store
	interval time.Duration

	mirrors, devices, bindings chan event.GenericEvent

	mu       sync.Mutex
	registry bool
	entities map[string]bool
}

// record runs on the WebSocket read loop: it only notes what changed.
func (n *notifier) record(c hamirror.Change) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if c.Registry {
		n.registry = true
	}
	for _, e := range c.Entities {
		n.entities[e] = true
	}
}

func (n *notifier) run(ctx context.Context) error {
	ticker := time.NewTicker(n.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			if err := n.flush(ctx); err != nil {
				ctrl.Log.WithName("mirror").Error(err, "enqueueing Home Assistant changes")
			}
		}
	}
}

func (n *notifier) flush(ctx context.Context) error {
	n.mu.Lock()
	registry, entities := n.registry, n.entities
	n.registry, n.entities = false, map[string]bool{}
	n.mu.Unlock()

	if registry {
		// The registries were re-read, or the connection came or went:
		// anything may have changed.
		return n.enqueueAll(ctx)
	}
	if len(entities) == 0 {
		return nil
	}

	reg, _ := n.store.Registry()
	deviceIDs := map[string]bool{}
	for entityID := range entities {
		if reg != nil {
			if e, ok := reg.Entities[entityID]; ok && e.DeviceID != "" {
				deviceIDs[e.DeviceID] = true
			}
		}
		bindings := &kubeassistantv1.HomeAssistantEntityBindingList{}
		if err := n.reader.List(ctx, bindings, client.MatchingFields{indexEntityID: entityID}); err != nil {
			return err
		}
		for i := range bindings.Items {
			if !send(ctx, n.bindings, &bindings.Items[i]) {
				return nil
			}
		}
	}
	for id := range deviceIDs {
		devices := &kubeassistantv1.HomeAssistantDeviceList{}
		if err := n.reader.List(ctx, devices, client.MatchingFields{indexDeviceID: id}); err != nil {
			return err
		}
		for i := range devices.Items {
			if !send(ctx, n.devices, &devices.Items[i]) {
				return nil
			}
		}
	}
	return nil
}

// send hands one object to a controller, giving up when ctx ends.
func send(ctx context.Context, ch chan<- event.GenericEvent, object client.Object) bool {
	select {
	case ch <- event.GenericEvent{Object: object}:
		return true
	case <-ctx.Done():
		return false
	}
}

func (n *notifier) enqueueAll(ctx context.Context) error {
	mirrors := &kubeassistantv1.HomeAssistantMirrorList{}
	if err := n.reader.List(ctx, mirrors); err != nil {
		return err
	}
	for i := range mirrors.Items {
		if !send(ctx, n.mirrors, &mirrors.Items[i]) {
			return nil
		}
	}
	devices := &kubeassistantv1.HomeAssistantDeviceList{}
	if err := n.reader.List(ctx, devices); err != nil {
		return err
	}
	for i := range devices.Items {
		if !send(ctx, n.devices, &devices.Items[i]) {
			return nil
		}
	}
	bindings := &kubeassistantv1.HomeAssistantEntityBindingList{}
	if err := n.reader.List(ctx, bindings); err != nil {
		return err
	}
	for i := range bindings.Items {
		if !send(ctx, n.bindings, &bindings.Items[i]) {
			return nil
		}
	}
	return nil
}
