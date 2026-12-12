package controller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sync"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/binding"
	"github.com/taumatix/kubeassistant/internal/fieldschema"
	"github.com/taumatix/kubeassistant/internal/hadevice"
	"github.com/taumatix/kubeassistant/internal/mqttbroker"
)

// Event reasons recorded on a binding when a command is not written.
const (
	// ReasonCommandRefused is a payload that does not convert to the type the
	// field holds, such as 2.5 for an integer.
	ReasonCommandRefused = kubeassistantv1.ReasonCommandRefused
	// ReasonCommandFailed is a write the API server rejected, for example
	// because the operator may not patch the kind.
	ReasonCommandFailed = kubeassistantv1.ReasonCommandFailed
)

// FieldTypes answers what type a kind's published schema declares at a path;
// a *fieldschema.Resolver in production.
type FieldTypes interface {
	Lookup(ctx context.Context, gvk schema.GroupVersionKind, segments []string) (fieldschema.Type, error)
}

// Route is where a command topic writes.
type Route struct {
	Target    schema.GroupVersionKind
	Namespace string
	Name      string
	Control   binding.Control
	// Binding is the binding that published the control, for events.
	Binding client.Object
	// Command is the topic the route serves. The router fills it in when it looks the route up.
	Command hadevice.Command
}

// CommandRouter writes commands from Home Assistant into target objects.
//
// It holds one subscription for every command topic we serve and routes each
// through an index the binding reconciler keeps current, rather than
// subscribing per device: a device comes and goes with its object, and one
// subscription cannot be left behind by a device that vanished while the
// operator was down.
type CommandRouter struct {
	// Client reads the target object's current value and applies the write.
	// Reads must not lag behind the API server, so in production it is the
	// manager's client, which does not cache unstructured objects.
	Client   client.Client
	Recorder events.EventRecorder
	// Schemas declares the type a command converts to. It is asked at
	// command time rather than when the route is set, so a CRD changed since
	// the binding's last reconcile is honoured.
	Schemas FieldTypes

	// statusLocks holds one mutex per binding, so two commands for one binding do not each read the
	// list, add themselves, and write over each other.
	statusLocks sync.Map

	mu        sync.RWMutex
	routes    map[hadevice.Command]Route
	byBinding map[types.NamespacedName][]hadevice.Command
}

// NewCommandRouter returns a router with no routes.
func NewCommandRouter(c client.Client, recorder events.EventRecorder, schemas FieldTypes) *CommandRouter {
	return &CommandRouter{
		Client:    c,
		Recorder:  recorder,
		Schemas:   schemas,
		routes:    map[hadevice.Command]Route{},
		byBinding: map[types.NamespacedName][]hadevice.Command{},
	}
}

// Set replaces a binding's routes.
func (r *CommandRouter) Set(bindingKey types.NamespacedName, routes map[hadevice.Command]Route) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.removeLocked(bindingKey)
	commands := make([]hadevice.Command, 0, len(routes))
	for command, route := range routes {
		r.routes[command] = route
		commands = append(commands, command)
	}
	r.byBinding[bindingKey] = commands
}

// Add adds routes to a binding's, replacing any for the same command and
// keeping the rest. A reconcile adds the routes of what it is about to
// announce, then Sets the final list once what it retracts is gone, so a
// command never meets an entity Home Assistant shows and the router does not.
func (r *CommandRouter) Add(bindingKey types.NamespacedName, routes map[hadevice.Command]Route) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for command, route := range routes {
		if !slices.Contains(r.byBinding[bindingKey], command) {
			r.byBinding[bindingKey] = append(r.byBinding[bindingKey], command)
		}
		r.routes[command] = route
	}
}

// Remove drops a binding's routes.
func (r *CommandRouter) Remove(bindingKey types.NamespacedName) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.removeLocked(bindingKey)
}

func (r *CommandRouter) removeLocked(bindingKey types.NamespacedName) {
	for _, command := range r.byBinding[bindingKey] {
		delete(r.routes, command)
	}
	delete(r.byBinding, bindingKey)
}

func (r *CommandRouter) lookup(command hadevice.Command) (Route, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	route, ok := r.routes[command]
	return route, ok
}

// Subscribe starts receiving commands. The returned function unsubscribes.
func (r *CommandRouter) Subscribe(ctx context.Context, broker mqttbroker.Broker) (mqttbroker.Unsubscribe, error) {
	var unsubscribes []mqttbroker.Unsubscribe
	unsubscribeAll := func(ctx context.Context) error {
		var firstErr error
		for _, unsubscribe := range unsubscribes {
			if err := unsubscribe(ctx); err != nil && firstErr == nil {
				firstErr = err
			}
		}
		return firstErr
	}
	for _, filter := range hadevice.CommandFilters() {
		unsubscribe, err := broker.Subscribe(ctx, filter, func(m mqttbroker.Message) error {
			r.Handle(ctx, m.Topic, string(m.Payload))
			return nil
		})
		if err != nil {
			_ = unsubscribeAll(ctx)
			return nil, fmt.Errorf("subscribing to %s: %w", filter, err)
		}
		unsubscribes = append(unsubscribes, unsubscribe)
	}
	return unsubscribeAll, nil
}

// Handle writes one command. A command nobody routes is dropped: it may be
// for a device retracted a moment ago.
func (r *CommandRouter) Handle(ctx context.Context, topic, payload string) {
	logger := log.FromContext(ctx).WithValues("topic", topic)
	command, ok := hadevice.ParseCommandTopic(topic)
	if !ok {
		return
	}
	route, ok := r.lookup(command)
	if !ok {
		logger.V(1).Info("dropping a command for no known control")
		return
	}
	route.Command = command

	current := &unstructured.Unstructured{}
	current.SetGroupVersionKind(route.Target)
	key := client.ObjectKey{Namespace: route.Namespace, Name: route.Name}
	if err := r.Client.Get(ctx, key, current); err != nil {
		r.reject(ctx, route, payload, ReasonCommandFailed, "reading %s %s: %v", route.Target.Kind, key, err)
		return
	}

	declared, err := r.declaredType(ctx, route)
	var missing *fieldschema.NotInSchemaError
	if errors.As(err, &missing) {
		r.reject(ctx, route, payload, ReasonCommandRefused, "refused %q for %s %s: %v", payload, route.Target.Kind, key, err)
		return
	}
	if err != nil {
		r.reject(ctx, route, payload, ReasonCommandFailed, "reading the schema of %s: %v", route.Target.Kind, err)
		return
	}

	value, present := route.Control.Path.Get(current.Object)
	field := binding.Field{Declared: declared, Current: value, Present: present}
	converted, err := binding.ConvertCommand(payload, field, route.Control.Platform, route.Control.Payloads)
	if err != nil {
		r.reject(ctx, route, payload, ReasonCommandRefused, "refused %q for %s of %s %s: %v",
			payload, route.Control.Path, route.Target.Kind, key, err)
		return
	}

	// A merge patch, not an apply: see fieldpath.Path.MergePatch. An update
	// takes the field from whichever manager held it, as a forced apply
	// would, and leaves the other fields home-assistant set alone.
	body, err := json.Marshal(route.Control.Path.MergePatch(converted))
	if err != nil {
		r.reject(ctx, route, payload, ReasonCommandFailed, "encoding %s: %v", route.Control.Path, err)
		return
	}
	if err := r.Client.Patch(ctx, current, client.RawPatch(types.MergePatchType, body),
		client.FieldOwner(ManagerHomeAssistant)); err != nil {
		r.reject(ctx, route, payload, ReasonCommandFailed, "writing %s of %s %s: %v",
			route.Control.Path, route.Target.Kind, key, err)
		return
	}
	logger.Info("applied a command from Home Assistant",
		"target", key, "path", route.Control.Path.String())
	r.record(ctx, route, payload, kubeassistantv1.ReasonWritten, "")
}

// reject emits the event for a command that was not written and records it in the binding's status.
func (r *CommandRouter) reject(ctx context.Context, route Route, payload, reason, note string, args ...any) {
	r.event(route, reason, note, args...)
	r.record(ctx, route, payload, reason, fmt.Sprintf(note, args...))
}

// declaredType is the type the target's schema declares at the control's
// path, or Unknown for a kind the API server publishes no schema for, where
// the current value decides instead.
func (r *CommandRouter) declaredType(ctx context.Context, route Route) (fieldschema.Type, error) {
	declared, err := r.Schemas.Lookup(ctx, route.Target, route.Control.Path.Segments())
	if errors.Is(err, fieldschema.ErrKindNotPublished) {
		return fieldschema.Unknown, nil
	}
	return declared, err
}

func (r *CommandRouter) event(route Route, reason, note string, args ...any) {
	if r.Recorder == nil || route.Binding == nil {
		return
	}
	r.Recorder.Eventf(route.Binding, nil, corev1.EventTypeWarning, reason, "ApplyCommand", note, args...)
}
