package controller

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/events"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/log"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/binding"
	"github.com/taumatix/kubeassistant/internal/fieldschema"
	"github.com/taumatix/kubeassistant/internal/hadevice"
)

// Requeue intervals for a binding that cannot watch its target. Neither an
// RBAC grant nor a newly installed CRD triggers an event on the binding, so
// the only way to notice either is to look again.
const (
	retryForbidden         = time.Minute
	retryKindNotFound      = 30 * time.Second
	retrySchemaUnpublished = 30 * time.Second
)

// listTimeout bounds listing a binding's targets. Listing from the cache
// starts an informer and waits for it to sync, which never happens if the
// kind cannot be listed after all.
const listTimeout = 30 * time.Second

// AccessReviewer answers whether the operator may list and watch a resource
// in a namespace, or across the cluster when namespace is empty.
type AccessReviewer interface {
	CanWatch(ctx context.Context, resource schema.GroupVersionResource, namespace string) (allowed bool, reason string, err error)
}

// TargetWatcher keeps the informers that bindings need, so that a change to a
// target reconciles the bindings of its kind.
type TargetWatcher interface {
	// Watch records that binding uses gvk in namespace, or across the
	// cluster when namespace is empty, replacing what it used before. It
	// must be idempotent.
	Watch(ctx context.Context, binding types.NamespacedName, gvk schema.GroupVersionKind, namespace string) error
	// Unwatch records that binding uses no target.
	Unwatch(binding types.NamespacedName)
}

// BindingReconciler publishes the objects a DeviceBinding or
// ClusterDeviceBinding selects, one device each.
//
// One reconciler serves both kinds: a request with a namespace names a
// DeviceBinding, which is namespaced, and one without names a
// ClusterDeviceBinding.
type BindingReconciler struct {
	// Client reads bindings and writes their status and finalizers.
	Client client.Client
	// Targets lists target objects; the TargetWatches in production, which
	// reads from the informers Watches started.
	Targets    client.Reader
	RESTMapper meta.RESTMapper
	Access     AccessReviewer
	Watches    TargetWatcher
	// Schemas checks the binding's paths against the target kind's schema.
	Schemas   FieldTypes
	Publisher *hadevice.Publisher
	Router    *CommandRouter
	// Published tracks what this process has announced, for the orphan sweep.
	Published *DeviceSet
	// Recorder records an event on the binding each time its Ready
	// condition changes status or reason; nil records none.
	Recorder events.EventRecorder
}

// +kubebuilder:rbac:groups=kubeassistant.taumatix.dev,resources=devicebindings;clusterdevicebindings,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=kubeassistant.taumatix.dev,resources=devicebindings/status;clusterdevicebindings/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=kubeassistant.taumatix.dev,resources=devicebindings/finalizers;clusterdevicebindings/finalizers,verbs=update
// +kubebuilder:rbac:groups="",resources=namespaces,verbs=get;list;watch
// +kubebuilder:rbac:groups="",resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=events.k8s.io,resources=events,verbs=create;patch
// +kubebuilder:rbac:groups=authorization.k8s.io,resources=selfsubjectaccessreviews,verbs=create

// Reconcile publishes a binding's matching objects and retracts the devices
// of objects that no longer match.
func (r *BindingReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	b, err := r.load(ctx, req)
	if apierrors.IsNotFound(err) {
		// The finalizer retracted the devices before the object went.
		r.Router.Remove(req.NamespacedName)
		r.Watches.Unwatch(req.NamespacedName)
		return ctrl.Result{}, nil
	}
	if err != nil {
		return ctrl.Result{}, err
	}

	if !b.object.GetDeletionTimestamp().IsZero() {
		return ctrl.Result{}, r.finalize(ctx, b)
	}
	if !controllerutil.ContainsFinalizer(b.object, kubeassistantv1.BindingFinalizer) {
		patch := client.MergeFrom(b.object.DeepCopyObject().(client.Object))
		controllerutil.AddFinalizer(b.object, kubeassistantv1.BindingFinalizer)
		if err := r.Client.Patch(ctx, b.object, patch); err != nil {
			return ctrl.Result{}, fmt.Errorf("adding finalizer: %w", err)
		}
	}

	controls, entities, err := compileEntities(b.entities)
	b.entityStatus = entities
	if err != nil {
		r.Watches.Unwatch(b.key())
		r.Router.Remove(b.key())
		return ctrl.Result{}, r.writeStatus(ctx, b, b.status.Devices, b.status.Components,
			watchedUnknown(), notReady(kubeassistantv1.ReasonInvalidEntities, err.Error()))
	}

	gvk := schema.FromAPIVersionAndKind(b.target.APIVersion, b.target.Kind)
	if gvk.Group == "" && gvk.Kind == "Secret" {
		// The CRD refuses this too; checking again costs nothing.
		return ctrl.Result{}, r.unwatchable(ctx, b, kubeassistantv1.ReasonSecretRefused,
			"a Secret cannot be a target: MQTT would put its data on a broker every Home Assistant client can read")
	}

	mapping, err := r.RESTMapper.RESTMapping(gvk.GroupKind(), gvk.Version)
	if meta.IsNoMatchError(err) {
		return ctrl.Result{RequeueAfter: retryKindNotFound}, r.unwatchable(ctx, b, kubeassistantv1.ReasonKindNotFound,
			fmt.Sprintf("the API server serves no %s in %s", gvk.Kind, gvk.GroupVersion()))
	}
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("resolving %s: %w", gvk, err)
	}
	namespacedKind := mapping.Scope.Name() == meta.RESTScopeNameNamespace
	if !b.cluster && !namespacedKind {
		return ctrl.Result{}, r.unwatchable(ctx, b, kubeassistantv1.ReasonClusterScopedKind,
			fmt.Sprintf("%s is cluster-scoped; a DeviceBinding targets its own namespace only, use a ClusterDeviceBinding", gvk.Kind))
	}

	// A DeviceBinding needs its own namespace only; a ClusterDeviceBinding
	// selects across namespaces, or targets a cluster-scoped kind.
	scope := ""
	if !b.cluster {
		scope = b.object.GetNamespace()
	}
	allowed, reason, err := r.Access.CanWatch(ctx, mapping.Resource, scope)
	if err != nil {
		return ctrl.Result{}, fmt.Errorf("reviewing access to %s: %w", mapping.Resource, err)
	}
	if !allowed {
		return ctrl.Result{RequeueAfter: retryForbidden}, r.unwatchable(ctx, b, kubeassistantv1.ReasonForbidden, reason)
	}

	// Paths are checked against the published schema, not the informer, so
	// they are checked before one starts: an invalid binding publishes
	// nothing and needs no watch. Fixing the path edits the binding, which
	// reconciles it.
	result := ctrl.Result{}
	checked, invalid, err := checkPaths(ctx, r.Schemas, gvk, controls, b.entityStatus)
	if err != nil {
		return ctrl.Result{}, err
	}
	if len(invalid) > 0 {
		return ctrl.Result{}, r.unwatchable(ctx, b, ReasonInvalidPath, invalidPathsMessage(invalid))
	}
	if !checked {
		// A CRD's schema is published a moment after the CRD, and a binding
		// created with it would otherwise never be checked. It publishes
		// unchecked meanwhile, so it is watched.
		result.RequeueAfter = retrySchemaUnpublished
	}

	if err := r.Watches.Watch(ctx, b.key(), gvk, scope); err != nil {
		return ctrl.Result{RequeueAfter: retryKindNotFound}, r.unwatchable(ctx, b, kubeassistantv1.ReasonWatchFailed, err.Error())
	}
	watched := condition(kubeassistantv1.ConditionTargetWatched, metav1.ConditionTrue, kubeassistantv1.ReasonWatching,
		fmt.Sprintf("watching %s", gvk.Kind))

	targets, err := r.listTargets(ctx, b, gvk, namespacedKind)
	if err != nil {
		var invalid invalidSelectorError
		if errors.As(err, &invalid) {
			r.Router.Remove(b.key())
			return ctrl.Result{}, r.writeStatus(ctx, b, b.status.Devices, b.status.Components,
				watched, notReady(kubeassistantv1.ReasonInvalidSelector, err.Error()))
		}
		return ctrl.Result{}, err
	}

	return result, r.publish(ctx, b, gvk, targets, watched)
}

// ReasonInvalidPath is a binding whose path the target kind's schema does not
// declare, or that writes a field a command cannot hold.
const ReasonInvalidPath = kubeassistantv1.ReasonInvalidPath

// compileEntities compiles each entity on its own, so the status names every
// entity its platform cannot serve rather than the first. On success the
// status lists each entity's paths, not checked against a schema yet.
func compileEntities(entities map[string]kubeassistantv1.BindingEntity) (binding.Controls, []kubeassistantv1.EntityStatus, error) {
	names := make([]string, 0, len(entities))
	for name := range entities {
		names = append(names, name)
	}
	sort.Strings(names)

	var (
		controls binding.Controls
		statuses = make([]kubeassistantv1.EntityStatus, 0, len(names))
		problems []string
	)
	for _, name := range names {
		status := kubeassistantv1.EntityStatus{Name: name, Platform: entities[name].Platform}
		compiled, err := binding.CompileControls(map[string]kubeassistantv1.BindingEntity{name: entities[name]})
		if err != nil {
			problems = append(problems, err.Error())
			status.Reason = kubeassistantv1.ReasonInvalidEntity
			status.Message = err.Error()
			if inner := errors.Unwrap(err); inner != nil {
				status.Message = inner.Error()
			}
		}
		for _, control := range compiled {
			status.Fields = append(status.Fields, kubeassistantv1.FieldStatus{
				Channel: control.Channel, Path: control.Path.String(), Writable: control.Writable,
			})
		}
		controls = append(controls, compiled...)
		statuses = append(statuses, status)
	}
	if len(problems) > 0 {
		return nil, statuses, errors.New(strings.Join(problems, "; "))
	}
	return controls, statuses, nil
}

// checkPaths checks every control's path against the target kind's schema,
// so a misspelled path is reported when the binding is applied rather than
// when someone first moves a slider. It records each path's type and problem
// in entities, and returns one line per invalid path. It reports checked
// false when the API server publishes no schema for the kind, and nothing
// could be checked.
func checkPaths(
	ctx context.Context,
	schemas FieldTypes,
	gvk schema.GroupVersionKind,
	controls binding.Controls,
	entities []kubeassistantv1.EntityStatus,
) (checked bool, invalid []string, err error) {
	fields := map[[2]string]*kubeassistantv1.FieldStatus{}
	for i := range entities {
		for j := range entities[i].Fields {
			f := &entities[i].Fields[j]
			fields[[2]string{entities[i].Name, f.Channel}] = f
		}
	}

	checked = true
	for _, control := range controls {
		field := fields[[2]string{control.Slot, control.Channel}]
		if field == nil {
			return false, nil, fmt.Errorf("entity %q channel %q has no status", control.Slot, control.Channel)
		}
		if !checked {
			// One unpublished lookup answers for the whole kind.
			unpublished(field, gvk)
			continue
		}

		declared, err := schemas.Lookup(ctx, gvk, control.Path.Segments())
		var missing *fieldschema.NotInSchemaError
		switch {
		case errors.Is(err, fieldschema.ErrKindNotPublished):
			checked = false
			unpublished(field, gvk)
			continue
		case errors.As(err, &missing):
			field.Reason, field.Message = kubeassistantv1.ReasonInvalidPath, err.Error()
		case err != nil:
			return false, nil, fmt.Errorf("reading the schema of %s: %w", gvk.Kind, err)
		default:
			if declared != fieldschema.Unknown {
				field.Type = declared.String()
			}
			if control.Writable && declared != fieldschema.Unknown && !declared.Scalar() {
				field.Reason = kubeassistantv1.ReasonInvalidPath
				field.Message = fmt.Sprintf("%s is %s, which a command cannot write", control.Path, withArticle(declared))
			}
		}
		if field.Reason != "" {
			entity := fmt.Sprintf("entity %q", control.Slot)
			if control.Channel != "" {
				entity += fmt.Sprintf(" channel %q", control.Channel)
			}
			invalid = append(invalid, entity+": "+field.Message)
		}
	}
	return checked, invalid, nil
}

func unpublished(field *kubeassistantv1.FieldStatus, gvk schema.GroupVersionKind) {
	field.Reason = kubeassistantv1.ReasonSchemaUnpublished
	field.Message = fmt.Sprintf("the API server publishes no schema for %s yet; checked again in %s",
		gvk.Kind, retrySchemaUnpublished)
}

// invalidPathsMessage is the Ready message for invalid paths: the path itself
// when there is one, so the common case reads plainly.
func invalidPathsMessage(invalid []string) string {
	if len(invalid) == 1 {
		return invalid[0]
	}
	entities := map[string]bool{}
	for _, line := range invalid {
		entities[strings.SplitN(line, ":", 2)[0]] = true
	}
	return fmt.Sprintf("%d entities have invalid paths: %s", len(entities), strings.Join(invalid, "; "))
}

func withArticle(t fieldschema.Type) string {
	if t == fieldschema.Object || t == fieldschema.Array {
		return "an " + t.String()
	}
	return "a " + t.String()
}

// publish announces every target, retracts what no longer matches, and
// records the result.
func (r *BindingReconciler) publish(
	ctx context.Context,
	b *bindingView,
	gvk schema.GroupVersionKind,
	targets []unstructured.Unstructured,
	watched metav1.Condition,
) error {
	removedSlots := map[string]kubeassistantv1.Platform{}
	for slot, platform := range b.status.Components {
		if _, still := b.entities[slot]; !still {
			removedSlots[slot] = kubeassistantv1.Platform(platform)
		}
	}

	type renderedTarget struct {
		target   *unstructured.Unstructured
		deviceID string
		rendered binding.Rendered
	}
	var (
		renderedTargets []renderedTarget
		devices         []kubeassistantv1.BoundDevice
		routes          = map[hadevice.Command]Route{}
		failures        []string
		published       = map[string]bool{}
	)
	for i := range targets {
		target := &targets[i]
		rendered, err := binding.Render(b.device, b.entities, target.Object)
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", objectName(target), err))
			continue
		}
		deviceID := b.deviceID(target)
		renderedTargets = append(renderedTargets, renderedTarget{target: target, deviceID: deviceID, rendered: rendered})
		for _, control := range rendered.Controls.Writable() {
			routes[hadevice.Command{DeviceID: deviceID, Slot: control.Slot, Channel: control.Channel}] = Route{
				Target:    gvk,
				Namespace: target.GetNamespace(),
				Name:      target.GetName(),
				Control:   control,
				Binding:   b.reference(),
			}
		}
	}

	// Routable before announced: Home Assistant may send a command the
	// moment it reads a config. The routes of devices about to be retracted
	// stay until their configs are cleared, below.
	r.Router.Add(b.key(), routes)

	for _, t := range renderedTargets {
		// Recorded before publishing, so an orphan sweep running now does not
		// retract a device whose binding status does not list it yet.
		r.Published.Add(t.deviceID)
		if err := r.announce(ctx, t.deviceID, t.rendered, removedSlots); err != nil {
			return err
		}
		published[t.deviceID] = true
		devices = append(devices, kubeassistantv1.BoundDevice{
			DeviceID: t.deviceID,
			Target:   kubeassistantv1.BoundObject{Namespace: t.target.GetNamespace(), Name: t.target.GetName()},
		})
	}

	previous := platformsOf(b.status.Components)
	for _, device := range b.status.Devices {
		if published[device.DeviceID] {
			continue
		}
		if err := r.Publisher.Delete(ctx, device.DeviceID, previous); err != nil {
			return fmt.Errorf("retracting %s: %w", device.DeviceID, err)
		}
		r.Published.Remove(device.DeviceID)
		log.FromContext(ctx).Info("retracted device", "device", device.DeviceID)
	}
	// Everything retracted is gone from Home Assistant now, and so are
	// removed components, so the routes can shrink to what was announced.
	r.Router.Set(b.key(), routes)

	components := make(map[string]string, len(b.entities))
	for slot, entity := range b.entities {
		components[slot] = string(entity.Platform)
	}

	ready := condition(kubeassistantv1.ConditionReady, metav1.ConditionTrue, kubeassistantv1.ReasonPublished,
		fmt.Sprintf("%d device(s) published", len(devices)))
	if len(failures) > 0 {
		sort.Strings(failures)
		ready = notReady(kubeassistantv1.ReasonRenderFailed, fmt.Sprintf("%d object(s) not published: %s",
			len(failures), failures[0]))
	}
	return r.writeStatus(ctx, b, devices, components, watched, ready)
}

// announce publishes one device: its discovery config, retracting removed
// components first, its availability and its state.
func (r *BindingReconciler) announce(
	ctx context.Context,
	deviceID string,
	rendered binding.Rendered,
	removedSlots map[string]kubeassistantv1.Platform,
) error {
	if err := r.Publisher.Publish(ctx, deviceID, rendered.Spec, removedSlots); err != nil {
		return err
	}
	for slot, platform := range removedSlots {
		if err := r.Publisher.ClearState(ctx, deviceID, slot, platform); err != nil {
			return err
		}
	}
	if err := r.Publisher.ReportAvailability(ctx, deviceID, true); err != nil {
		return err
	}
	for _, state := range rendered.States {
		if err := r.Publisher.ReportChannelState(ctx, deviceID, state.Slot, state.Channel, state.Payload); err != nil {
			return err
		}
	}
	return nil
}

// finalize retracts every device the binding published, then lets it go.
func (r *BindingReconciler) finalize(ctx context.Context, b *bindingView) error {
	if !controllerutil.ContainsFinalizer(b.object, kubeassistantv1.BindingFinalizer) {
		return nil
	}
	r.Watches.Unwatch(b.key())

	components := platformsOf(b.status.Components)
	for _, device := range b.status.Devices {
		if err := r.Publisher.Delete(ctx, device.DeviceID, components); err != nil {
			// Keep the finalizer: retrying beats leaving a ghost device. Its
			// routes stay too, since Home Assistant still shows it.
			return fmt.Errorf("retracting %s: %w", device.DeviceID, err)
		}
		r.Published.Remove(device.DeviceID)
	}
	r.Router.Remove(b.key())

	patch := client.MergeFrom(b.object.DeepCopyObject().(client.Object))
	controllerutil.RemoveFinalizer(b.object, kubeassistantv1.BindingFinalizer)
	return r.Client.Patch(ctx, b.object, patch)
}

// unwatchable reports a target the operator cannot or will not watch. Devices
// already published stay: a revoked grant, an uninstalled CRD or a mistyped
// path may be temporary, and retracting would discard what Home Assistant
// users arranged around them. The binding's informer is released: it could
// not list the kind, or has nothing to publish from it.
func (r *BindingReconciler) unwatchable(ctx context.Context, b *bindingView, reason, message string) error {
	r.Watches.Unwatch(b.key())
	// The devices stay, but commands do not: a route is the binding's paths as they were, and a
	// binding that no longer accepts them must not keep writing through them.
	r.Router.Remove(b.key())
	return r.writeStatus(ctx, b, b.status.Devices, b.status.Components,
		condition(kubeassistantv1.ConditionTargetWatched, metav1.ConditionFalse, reason, message),
		notReady(reason, message))
}

// listTargets lists the objects a binding selects.
func (r *BindingReconciler) listTargets(
	ctx context.Context,
	b *bindingView,
	gvk schema.GroupVersionKind,
	namespacedKind bool,
) ([]unstructured.Unstructured, error) {
	selector, err := metav1.LabelSelectorAsSelector(&b.target.Selector)
	if err != nil {
		return nil, invalidSelectorError{fmt.Errorf("target.selector: %w", err)}
	}

	listCtx, cancel := context.WithTimeout(ctx, listTimeout)
	defer cancel()

	list := &unstructured.UnstructuredList{}
	list.SetGroupVersionKind(gvk.GroupVersion().WithKind(gvk.Kind + "List"))
	opts := []client.ListOption{client.MatchingLabelsSelector{Selector: selector}}
	if !b.cluster {
		opts = append(opts, client.InNamespace(b.object.GetNamespace()))
	}
	if err := r.Targets.List(listCtx, list, opts...); err != nil {
		return nil, fmt.Errorf("listing %s: %w", gvk.Kind, err)
	}

	if !b.cluster || !namespacedKind || b.namespaceSelector == nil {
		return list.Items, nil
	}

	namespaces, err := r.selectedNamespaces(listCtx, b.namespaceSelector)
	if err != nil {
		return nil, err
	}
	var selected []unstructured.Unstructured
	for _, item := range list.Items {
		if namespaces[item.GetNamespace()] {
			selected = append(selected, item)
		}
	}
	return selected, nil
}

func (r *BindingReconciler) selectedNamespaces(ctx context.Context, raw *metav1.LabelSelector) (map[string]bool, error) {
	selector, err := metav1.LabelSelectorAsSelector(raw)
	if err != nil {
		return nil, invalidSelectorError{fmt.Errorf("target.namespaceSelector: %w", err)}
	}
	namespaces := &corev1.NamespaceList{}
	if err := r.Client.List(ctx, namespaces, client.MatchingLabelsSelector{Selector: selector}); err != nil {
		return nil, fmt.Errorf("listing namespaces: %w", err)
	}
	selected := make(map[string]bool, len(namespaces.Items))
	for _, ns := range namespaces.Items {
		selected[ns.Name] = true
	}
	return selected, nil
}

type invalidSelectorError struct{ error }

func (e invalidSelectorError) Unwrap() error { return e.error }

// writeStatus applies the binding's status as the kubeassistant field manager.
func (r *BindingReconciler) writeStatus(
	ctx context.Context,
	b *bindingView,
	devices []kubeassistantv1.BoundDevice,
	components map[string]string,
	conditions ...metav1.Condition,
) error {
	patch := &unstructured.Unstructured{Object: map[string]any{}}
	patch.SetGroupVersionKind(b.gvk)
	patch.SetName(b.object.GetName())
	if !b.cluster {
		patch.SetNamespace(b.object.GetNamespace())
	}

	status := map[string]any{
		"observedGeneration": b.object.GetGeneration(),
		"conditions":         encodeConditions(b.status.Conditions, b.object.GetGeneration(), conditions),
	}
	if len(devices) > 0 {
		sort.Slice(devices, func(i, j int) bool { return devices[i].DeviceID < devices[j].DeviceID })
		encoded := make([]any, 0, len(devices))
		for _, device := range devices {
			target := map[string]any{"name": device.Target.Name}
			if device.Target.Namespace != "" {
				target["namespace"] = device.Target.Namespace
			}
			encoded = append(encoded, map[string]any{"deviceID": device.DeviceID, "target": target})
		}
		status["devices"] = encoded
	}
	if len(components) > 0 {
		encoded := make(map[string]any, len(components))
		for slot, platform := range components {
			encoded[slot] = platform
		}
		status["components"] = encoded
	}
	if len(b.entityStatus) > 0 {
		encoded := make([]any, 0, len(b.entityStatus))
		for i := range b.entityStatus {
			entity, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&b.entityStatus[i])
			if err != nil {
				return fmt.Errorf("encoding entity %q: %w", b.entityStatus[i].Name, err)
			}
			encoded = append(encoded, entity)
		}
		status["entities"] = encoded
	}
	if err := unstructured.SetNestedField(patch.Object, status, "status"); err != nil {
		return fmt.Errorf("building status patch: %w", err)
	}

	if err := r.Client.Status().Apply(ctx, client.ApplyConfigurationFromUnstructured(patch),
		client.FieldOwner(ManagerKubeassistant), client.ForceOwnership); err != nil {
		return err
	}
	r.recordTransition(b, conditions)
	return nil
}

// recordTransition records an event when the Ready condition changes status
// or reason, so `kubectl describe` and `kubectl events` show a binding's
// history: once per transition, not once per reconcile.
func (r *BindingReconciler) recordTransition(b *bindingView, conditions []metav1.Condition) {
	if r.Recorder == nil {
		return
	}
	for _, c := range conditions {
		if c.Type != kubeassistantv1.ConditionReady {
			continue
		}
		before := meta.FindStatusCondition(b.status.Conditions, kubeassistantv1.ConditionReady)
		if before != nil && before.Status == c.Status && before.Reason == c.Reason {
			return
		}
		eventType := corev1.EventTypeNormal
		if c.Status != metav1.ConditionTrue {
			eventType = corev1.EventTypeWarning
		}
		r.Recorder.Eventf(b.reference(), nil, eventType, c.Reason, "Reconcile", "%s", c.Message)
	}
}

// encodeConditions prepares conditions for an apply patch, keeping
// LastTransitionTime where the status did not change so the timestamp records
// the transition rather than the last reconcile.
func encodeConditions(existing []metav1.Condition, generation int64, conditions []metav1.Condition) []any {
	previous := make(map[string]metav1.Condition, len(existing))
	for _, c := range existing {
		previous[c.Type] = c
	}

	encoded := make([]any, 0, len(conditions))
	for _, c := range conditions {
		if c.Type == "" {
			continue
		}
		transition := metav1.NewTime(metav1.Now().UTC().Truncate(time.Second))
		if before, ok := previous[c.Type]; ok && before.Status == c.Status {
			transition = before.LastTransitionTime
		}
		encoded = append(encoded, map[string]any{
			"type":               c.Type,
			"status":             string(c.Status),
			"reason":             c.Reason,
			"message":            c.Message,
			"observedGeneration": generation,
			"lastTransitionTime": transition.UTC().Format(time.RFC3339),
		})
	}
	return encoded
}

func condition(conditionType string, status metav1.ConditionStatus, reason, message string) metav1.Condition {
	return metav1.Condition{Type: conditionType, Status: status, Reason: reason, Message: message}
}

func notReady(reason, message string) metav1.Condition {
	return condition(kubeassistantv1.ConditionReady, metav1.ConditionFalse, reason, message)
}

// watchedUnknown leaves TargetWatched out of a status written before the
// target was looked at.
func watchedUnknown() metav1.Condition { return metav1.Condition{} }

func platformsOf(components map[string]string) map[string]kubeassistantv1.Platform {
	out := make(map[string]kubeassistantv1.Platform, len(components))
	for slot, platform := range components {
		out[slot] = kubeassistantv1.Platform(platform)
	}
	return out
}

func objectName(object client.Object) string {
	if object.GetNamespace() == "" {
		return object.GetName()
	}
	return object.GetNamespace() + "/" + object.GetName()
}

// bindingView is what the reconciler needs from either kind of binding.
type bindingView struct {
	object            client.Object
	gvk               schema.GroupVersionKind
	cluster           bool
	target            kubeassistantv1.BindingTarget
	namespaceSelector *metav1.LabelSelector
	device            kubeassistantv1.DeviceDetails
	entities          map[string]kubeassistantv1.BindingEntity
	status            kubeassistantv1.DeviceBindingStatus
	// entityStatus is status.entities as this reconcile found it.
	entityStatus []kubeassistantv1.EntityStatus
}

func (r *BindingReconciler) load(ctx context.Context, req ctrl.Request) (*bindingView, error) {
	if req.Namespace != "" {
		b := &kubeassistantv1.DeviceBinding{}
		if err := r.Client.Get(ctx, req.NamespacedName, b); err != nil {
			return nil, err
		}
		return &bindingView{
			object:   b,
			gvk:      kubeassistantv1.GroupVersion.WithKind("DeviceBinding"),
			target:   b.Spec.Target,
			device:   b.Spec.Device,
			entities: b.Spec.Entities,
			status:   b.Status,
		}, nil
	}

	b := &kubeassistantv1.ClusterDeviceBinding{}
	if err := r.Client.Get(ctx, req.NamespacedName, b); err != nil {
		return nil, err
	}
	return &bindingView{
		object:  b,
		gvk:     kubeassistantv1.GroupVersion.WithKind("ClusterDeviceBinding"),
		cluster: true,
		target: kubeassistantv1.BindingTarget{
			APIVersion: b.Spec.Target.APIVersion,
			Kind:       b.Spec.Target.Kind,
			Selector:   b.Spec.Target.Selector,
		},
		namespaceSelector: b.Spec.Target.NamespaceSelector,
		device:            b.Spec.Device,
		entities:          b.Spec.Entities,
		status:            b.Status,
	}, nil
}

func (b *bindingView) key() types.NamespacedName {
	return types.NamespacedName{Namespace: b.object.GetNamespace(), Name: b.object.GetName()}
}

func (b *bindingView) deviceID(target client.Object) string {
	if b.cluster {
		return binding.ClusterDeviceID(b.object.GetName(), target.GetNamespace(), target.GetName())
	}
	return binding.NamespacedDeviceID(b.object.GetNamespace(), b.object.GetName(), target.GetName())
}

// reference is the binding as an event's regarding object.
func (b *bindingView) reference() client.Object {
	ref := b.object.DeepCopyObject().(client.Object)
	ref.GetObjectKind().SetGroupVersionKind(b.gvk)
	return ref
}

// selects reports whether a binding's label selector may select object. A selector that does
// not parse says yes, so the binding's own reconcile reports InvalidSelector.
func selects(selector metav1.LabelSelector, object client.Object) bool {
	parsed, err := metav1.LabelSelectorAsSelector(&selector)
	if err != nil {
		return true
	}
	return parsed.Matches(labels.Set(object.GetLabels()))
}

// bindingsOf maps a target object to the bindings of its kind whose selector may select it:
// DeviceBindings in its namespace, and ClusterDeviceBindings. A ClusterDeviceBinding's namespace
// selector is not checked here; its reconcile does that.
func (r *BindingReconciler) bindingsOf(gvk schema.GroupVersionKind) handler.MapFunc {
	apiVersion := gvk.GroupVersion().String()
	return func(ctx context.Context, object client.Object) []ctrl.Request {
		var requests []ctrl.Request
		if object.GetNamespace() != "" {
			namespaced := &kubeassistantv1.DeviceBindingList{}
			if err := r.Client.List(ctx, namespaced, client.InNamespace(object.GetNamespace())); err != nil {
				log.FromContext(ctx).Error(err, "listing DeviceBindings for a target event")
			}
			for _, b := range namespaced.Items {
				if b.Spec.Target.APIVersion == apiVersion && b.Spec.Target.Kind == gvk.Kind && selects(b.Spec.Target.Selector, object) {
					requests = append(requests, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(&b)})
				}
			}
		}
		cluster := &kubeassistantv1.ClusterDeviceBindingList{}
		if err := r.Client.List(ctx, cluster); err != nil {
			log.FromContext(ctx).Error(err, "listing ClusterDeviceBindings for a target event")
		}
		for _, b := range cluster.Items {
			if b.Spec.Target.APIVersion == apiVersion && b.Spec.Target.Kind == gvk.Kind && selects(b.Spec.Target.Selector, object) {
				requests = append(requests, ctrl.Request{NamespacedName: types.NamespacedName{Name: b.Name}})
			}
		}
		return requests
	}
}

// clusterBindingsWithNamespaceSelector maps a namespace change to the cluster
// bindings whose selection it may change.
func (r *BindingReconciler) clusterBindingsWithNamespaceSelector(ctx context.Context, _ client.Object) []ctrl.Request {
	cluster := &kubeassistantv1.ClusterDeviceBindingList{}
	if err := r.Client.List(ctx, cluster); err != nil {
		log.FromContext(ctx).Error(err, "listing ClusterDeviceBindings for a namespace event")
		return nil
	}
	var requests []ctrl.Request
	for _, b := range cluster.Items {
		if b.Spec.Target.NamespaceSelector != nil {
			requests = append(requests, ctrl.Request{NamespacedName: types.NamespacedName{Name: b.Name}})
		}
	}
	return requests
}
