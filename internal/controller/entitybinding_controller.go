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
	ready, fields := r.write(ctx, b)
	return ctrl.Result{}, r.writeStatus(ctx, b, ready, fields)
}

// fieldKey identifies a spec field in the status that came before it.
func fieldKey(entity kubeassistantv1.EntityID, attribute string, path kubeassistantv1.FieldPath) string {
	return string(entity) + "\x00" + attribute + "\x00" + string(path)
}

// valueLimit is how much of a written value the status keeps.
const valueLimit = 256

// jsonValue renders a written value for the status, cut at valueLimit bytes.
func jsonValue(value any) string {
	body, err := json.Marshal(value)
	if err != nil {
		return ""
	}
	if len(body) <= valueLimit {
		return string(body)
	}
	return strings.ToValidUTF8(string(body[:valueLimit-3]), "") + "..."
}

func (r *EntityBindingReconciler) write(ctx context.Context, b *kubeassistantv1.HomeAssistantEntityBinding) (metav1.Condition, []kubeassistantv1.EntityBindingFieldStatus) {
	// One status per spec field, in order. What an earlier write left (the
	// value and when) is carried until the field is written again, so an
	// outage or an unavailable entity does not erase it.
	previous := map[string]kubeassistantv1.EntityBindingFieldStatus{}
	for _, f := range b.Status.Fields {
		previous[fieldKey(f.EntityID, f.Attribute, f.Path)] = f
	}
	fields := make([]kubeassistantv1.EntityBindingFieldStatus, len(b.Spec.Fields))
	for i, f := range b.Spec.Fields {
		fields[i] = kubeassistantv1.EntityBindingFieldStatus{EntityID: f.EntityID, Attribute: f.Attribute, Path: f.Path}
		if old, ok := previous[fieldKey(f.EntityID, f.Attribute, f.Path)]; ok {
			fields[i].Value, fields[i].WrittenAt, fields[i].Type = old.Value, old.WrittenAt, old.Type
		}
	}

	if !r.Store.Connected() {
		return notReady(kubeassistantv1.ReasonDisconnected, "not connected to Home Assistant; the target keeps its values"), fields
	}

	gvk := schema.FromAPIVersionAndKind(b.Spec.Target.APIVersion, b.Spec.Target.Kind)
	target := &unstructured.Unstructured{}
	target.SetGroupVersionKind(gvk)
	key := client.ObjectKey{Namespace: b.Namespace, Name: b.Spec.Target.Name}
	if err := r.Targets.Get(ctx, key, target); err != nil {
		reason := kubeassistantv1.ReasonTargetUnreadable
		switch {
		case apierrors.IsNotFound(err), meta.IsNoMatchError(err):
			reason = kubeassistantv1.ReasonTargetNotFound
		case apierrors.IsForbidden(err):
			reason = kubeassistantv1.ReasonForbidden
		}
		return notReady(reason, fmt.Sprintf("reading %s %s: %v", gvk.Kind, key.Name, err)), fields
	}

	// One merge patch of the fields that changed, as for commands (see
	// fieldpath.Path.MergePatch): it records this manager's ownership of what
	// it writes and removes nothing, so a field whose entity is unavailable
	// keeps its last value.
	patch := map[string]any{}
	var problems []string
	written := 0
	// changed holds what the patch puts in each field, by index into fields.
	changed := map[int]any{}
	fail := func(i int, reason, message string) {
		fields[i].Reason, fields[i].Message = reason, message
		problems = append(problems, message)
	}
	for i, field := range b.Spec.Fields {
		path, err := fieldpath.Parse(string(field.Path))
		if err != nil {
			fail(i, kubeassistantv1.ReasonInvalidPath, fmt.Sprintf("%s: %v", field.Path, err))
			continue
		}
		value, ok, reason, why := r.value(field)
		if !ok {
			if why != "" {
				fail(i, reason, why)
			}
			continue
		}
		current, present := path.Get(target.Object)
		kind, err := r.kind(ctx, gvk, path, current, present)
		if err != nil {
			fail(i, kubeassistantv1.ReasonInvalidPath, fmt.Sprintf("%s: %v", field.Path, err))
			continue
		}
		fields[i].Type = ""
		if kind != hamirror.KindUnknown {
			fields[i].Type = kind.String()
		}
		converted, err := hamirror.ConvertValue(value, kind)
		if err != nil {
			fail(i, kubeassistantv1.ReasonNotConvertible, fmt.Sprintf("%s into %s: %v", field.EntityID, field.Path, err))
			continue
		}
		written++
		if present && equality.Semantic.DeepEqual(current, normalise(converted)) {
			// Already there. A value this operator did not write has no time.
			if fields[i].Value == "" {
				changed[i] = converted
			}
			continue
		}
		setPath(patch, path.Segments(), converted)
		changed[i] = converted
	}

	if len(patch) > 0 {
		body, err := json.Marshal(patch)
		if err != nil {
			return notReady(kubeassistantv1.ReasonWriteFailed, fmt.Sprintf("encoding the patch: %v", err)), fields
		}
		if err := r.Client.Patch(ctx, target, client.RawPatch(types.MergePatchType, body),
			client.FieldOwner(ManagerHomeAssistantMirror)); err != nil {
			reason := kubeassistantv1.ReasonWriteFailed
			if apierrors.IsForbidden(err) {
				reason = kubeassistantv1.ReasonForbidden
			}
			return notReady(reason, fmt.Sprintf("writing %s %s: %v", gvk.Kind, key.Name, err)), fields
		}
	}
	now := metav1.Now()
	for i, value := range changed {
		fields[i].Value = jsonValue(value)
		fields[i].WrittenAt = &now
	}

	if len(problems) > 0 {
		return notReady(kubeassistantv1.ReasonFieldsNotWritten, strings.Join(problems, "; ")), fields
	}
	return condition(kubeassistantv1.ConditionReady, metav1.ConditionTrue, kubeassistantv1.ReasonWritten,
		fmt.Sprintf("%d fields follow Home Assistant", written)), fields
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
// an entity that is momentarily unavailable, and reason saying which.
func (r *EntityBindingReconciler) value(field kubeassistantv1.EntityBindingField) (value any, ok bool, reason, why string) {
	state, found := r.Store.State(string(field.EntityID))
	if !found {
		return nil, false, kubeassistantv1.ReasonEntityNotFound, fmt.Sprintf("%s: no such entity", field.EntityID)
	}
	if field.Attribute == "" {
		if unsetStates[state.State] {
			return nil, false, "", ""
		}
		return state.State, true, "", ""
	}
	attribute, found := state.Attributes[field.Attribute]
	if !found || attribute == nil {
		return nil, false, "", ""
	}
	attribute, allowed := hamirror.Redact(field.Attribute, attribute)
	if !allowed {
		return nil, false, kubeassistantv1.ReasonAttributeRedacted,
			fmt.Sprintf("%s: %s is never copied out of Home Assistant", field.EntityID, field.Attribute)
	}
	return attribute, true, "", ""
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
	fields []kubeassistantv1.EntityBindingFieldStatus,
) error {
	before := b.Status.DeepCopy()
	b.Status.ObservedGeneration = b.Generation
	ready.ObservedGeneration = b.Generation
	meta.SetStatusCondition(&b.Status.Conditions, ready)
	b.Status.Fields = fields
	if equality.Semantic.DeepEqual(before, &b.Status) {
		return nil
	}
	return r.Client.Status().Update(ctx, b)
}
