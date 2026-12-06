package controller

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/fieldpath"
	"github.com/taumatix/kubeassistant/internal/fieldschema"
	"github.com/taumatix/kubeassistant/internal/hamirror"
)

// ManagerHomeAssistantMirror is the field manager that writes Home Assistant
// values into the targets of entity bindings.
const ManagerHomeAssistantMirror = "home-assistant-mirror"

// EntityBindingReconciler writes Home Assistant values into the fields an
// entity binding names.
type EntityBindingReconciler struct {
	Client client.Client
	// Targets reads the target object. It must not lag behind the API
	// server, so in production it is the manager's client, which does not
	// cache unstructured objects.
	Targets client.Reader
	Store   *hamirror.Store
	// Schemas types each write from the target kind's published schema; nil
	// types it from the value the field holds.
	Schemas FieldTypes
}

// unsetStates are what Home Assistant reports when it has no value. They are
// not written: a field keeps its last real value through an outage of the
// device.
var unsetStates = map[string]bool{"unavailable": true, "unknown": true}

// +kubebuilder:rbac:groups=kubeassistant.taumatix.dev,resources=homeassistantentitybindings,verbs=get;list;watch
// +kubebuilder:rbac:groups=kubeassistant.taumatix.dev,resources=homeassistantentitybindings/status,verbs=get;update;patch

// Reconcile writes the binding's values into its target.
func (r *EntityBindingReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	b := &kubeassistantv1.HomeAssistantEntityBinding{}
	if err := r.Client.Get(ctx, req.NamespacedName, b); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	ready := r.write(ctx, b)
	return ctrl.Result{}, r.writeStatus(ctx, b, ready)
}

func (r *EntityBindingReconciler) write(ctx context.Context, b *kubeassistantv1.HomeAssistantEntityBinding) metav1.Condition {
	if !r.Store.Connected() {
		return notReady("Disconnected", "not connected to Home Assistant; the target keeps its values")
	}

	gvk := schema.FromAPIVersionAndKind(b.Spec.Target.APIVersion, b.Spec.Target.Kind)
	target := &unstructured.Unstructured{}
	target.SetGroupVersionKind(gvk)
	key := client.ObjectKey{Namespace: b.Namespace, Name: b.Spec.Target.Name}
	if err := r.Targets.Get(ctx, key, target); err != nil {
		reason := "TargetUnreadable"
		switch {
		case apierrors.IsNotFound(err), meta.IsNoMatchError(err):
			reason = "TargetNotFound"
		case apierrors.IsForbidden(err):
			reason = "Forbidden"
		}
		return notReady(reason, fmt.Sprintf("reading %s %s: %v", gvk.Kind, key.Name, err))
	}

	// One merge patch of the fields that changed, as for commands (see
	// fieldpath.Path.MergePatch): it records this manager's ownership of what
	// it writes and removes nothing, so a field whose entity is unavailable
	// keeps its last value.
	patch := map[string]any{}
	var problems []string
	written := 0
	for _, field := range b.Spec.Fields {
		path, err := fieldpath.Parse(string(field.Path))
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", field.Path, err))
			continue
		}
		value, ok, why := r.value(field)
		if !ok {
			if why != "" {
				problems = append(problems, why)
			}
			continue
		}
		current, present := path.Get(target.Object)
		kind, err := r.kind(ctx, gvk, path, current, present)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", field.Path, err))
			continue
		}
		converted, err := hamirror.ConvertValue(value, kind)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s into %s: %v", field.EntityID, field.Path, err))
			continue
		}
		written++
		if present && equality.Semantic.DeepEqual(current, normalise(converted)) {
			continue
		}
		setPath(patch, path.Segments(), converted)
	}

	if len(patch) > 0 {
		body, err := json.Marshal(patch)
		if err != nil {
			return notReady("WriteFailed", fmt.Sprintf("encoding the patch: %v", err))
		}
		if err := r.Client.Patch(ctx, target, client.RawPatch(types.MergePatchType, body),
			client.FieldOwner(ManagerHomeAssistantMirror)); err != nil {
			reason := "WriteFailed"
			if apierrors.IsForbidden(err) {
				reason = "Forbidden"
			}
			return notReady(reason, fmt.Sprintf("writing %s %s: %v", gvk.Kind, key.Name, err))
		}
	}

	if len(problems) > 0 {
		return notReady("FieldsNotWritten", strings.Join(problems, "; "))
	}
	return condition(kubeassistantv1.ConditionReady, metav1.ConditionTrue, "Written",
		fmt.Sprintf("%d fields follow Home Assistant", written))
}

// kind is the field's type: what the target kind's published schema declares,
// or, where it says nothing, what the field holds now. A path the schema does
// not declare is an error, as for a command.
func (r *EntityBindingReconciler) kind(
	ctx context.Context,
	gvk schema.GroupVersionKind,
	path fieldpath.Path,
	current any,
	present bool,
) (hamirror.FieldKind, error) {
	declared := fieldschema.Unknown
	if r.Schemas != nil {
		var err error
		declared, err = r.Schemas.Lookup(ctx, gvk, path.Segments())
		if errors.Is(err, fieldschema.ErrKindNotPublished) {
			declared, err = fieldschema.Unknown, nil
		}
		if err != nil {
			return hamirror.KindUnknown, err
		}
	}
	switch declared {
	case fieldschema.String:
		return hamirror.KindString, nil
	case fieldschema.Integer:
		return hamirror.KindInteger, nil
	case fieldschema.Number:
		return hamirror.KindNumber, nil
	case fieldschema.Boolean:
		return hamirror.KindBoolean, nil
	case fieldschema.IntOrString:
		return hamirror.KindIntOrString, nil
	case fieldschema.Object:
		return hamirror.KindObject, nil
	case fieldschema.Array:
		return hamirror.KindArray, nil
	}
	if present {
		return hamirror.KindOf(current), nil
	}
	return hamirror.KindUnknown, nil
}

// normalise gives a converted value the type an unstructured object holds it
// as, so it compares equal to what the target already has: JSON numbers are
// int64 when integral.
func normalise(value any) any {
	if f, ok := value.(float64); ok && f == math.Trunc(f) && math.Abs(f) < math.MaxInt64 {
		return int64(f)
	}
	return value
}

// value returns the Home Assistant value a field takes. ok is false when
// there is nothing to write, with why set when that is a problem rather than
// an entity that is momentarily unavailable.
func (r *EntityBindingReconciler) value(field kubeassistantv1.EntityBindingField) (value any, ok bool, why string) {
	state, found := r.Store.State(string(field.EntityID))
	if !found {
		return nil, false, fmt.Sprintf("%s: no such entity", field.EntityID)
	}
	if field.Attribute == "" {
		if unsetStates[state.State] {
			return nil, false, ""
		}
		return state.State, true, ""
	}
	attribute, found := state.Attributes[field.Attribute]
	if !found || attribute == nil {
		return nil, false, ""
	}
	attribute, allowed := hamirror.Redact(field.Attribute, attribute)
	if !allowed {
		return nil, false, fmt.Sprintf("%s: %s is never copied out of Home Assistant", field.EntityID, field.Attribute)
	}
	return attribute, true, ""
}

func setPath(object map[string]any, segments []string, value any) {
	parent := object
	for _, key := range segments[:len(segments)-1] {
		child, ok := parent[key].(map[string]any)
		if !ok {
			child = map[string]any{}
			parent[key] = child
		}
		parent = child
	}
	parent[segments[len(segments)-1]] = value
}

func (r *EntityBindingReconciler) writeStatus(
	ctx context.Context,
	b *kubeassistantv1.HomeAssistantEntityBinding,
	ready metav1.Condition,
) error {
	before := b.Status.DeepCopy()
	b.Status.ObservedGeneration = b.Generation
	ready.ObservedGeneration = b.Generation
	meta.SetStatusCondition(&b.Status.Conditions, ready)
	if equality.Semantic.DeepEqual(before, &b.Status) {
		return nil
	}
	return r.Client.Status().Update(ctx, b)
}
