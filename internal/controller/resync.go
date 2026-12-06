package controller

import (
	"context"

	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/reconcile"
	"sigs.k8s.io/controller-runtime/pkg/source"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
)

// Resync requeues every binding, so each republishes its devices' configs,
// states and availability.
//
// Everything kubeassistant publishes is retained on the broker, and nowhere
// else. A broker restarted without persistence forgets all of it, and the
// only sign a client sees is a reconnect; Home Assistant meanwhile has no
// devices. Triggering a Resync from that reconnect puts them back.
type Resync struct {
	events chan event.GenericEvent
}

// NewResync returns a Resync for Options.Resync.
func NewResync() *Resync {
	// One pending event is enough: a resync requeues every binding, so
	// triggers that arrive while one is pending add nothing.
	return &Resync{events: make(chan event.GenericEvent, 1)}
}

// Trigger requeues every binding. It never blocks, and may be called from any
// goroutine, before or after the manager starts.
func (s *Resync) Trigger() {
	select {
	case s.events <- event.GenericEvent{Object: &kubeassistantv1.DeviceBinding{}}:
	default:
	}
}

// source delivers triggers to the binding controller as requests for every
// binding of both scopes.
func (s *Resync) source(reader client.Reader) source.Source {
	return source.Channel(s.events, handler.EnqueueRequestsFromMapFunc(
		func(ctx context.Context, _ client.Object) []reconcile.Request {
			return allBindings(ctx, reader)
		}))
}

func allBindings(ctx context.Context, reader client.Reader) []reconcile.Request {
	var requests []reconcile.Request
	namespaced := &kubeassistantv1.DeviceBindingList{}
	if err := reader.List(ctx, namespaced); err != nil {
		log.FromContext(ctx).Error(err, "listing bindings to resync")
	}
	for _, b := range namespaced.Items {
		requests = append(requests, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(&b)})
	}
	cluster := &kubeassistantv1.ClusterDeviceBindingList{}
	if err := reader.List(ctx, cluster); err != nil {
		log.FromContext(ctx).Error(err, "listing cluster bindings to resync")
	}
	for _, b := range cluster.Items {
		requests = append(requests, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(&b)})
	}
	return requests
}
