package controller

import (
	"context"
	"fmt"

	"k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/hamirror"
)

// MirrorReconciler creates a HomeAssistantDevice for every device a mirror
// selects and deletes those it no longer selects.
type MirrorReconciler struct {
	Client client.Client
	Store  *hamirror.Store
}

// +kubebuilder:rbac:groups=kubeassistant.taumatix.dev,resources=homeassistantmirrors,verbs=get;list;watch
// +kubebuilder:rbac:groups=kubeassistant.taumatix.dev,resources=homeassistantmirrors/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=kubeassistant.taumatix.dev,resources=homeassistantdevices,verbs=get;list;watch;create;delete

// Reconcile brings a mirror's devices in line with what it selects.
func (r *MirrorReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	mirror := &kubeassistantv1.HomeAssistantMirror{}
	if err := r.Client.Get(ctx, req.NamespacedName, mirror); err != nil {
		// A deleted mirror's devices go by garbage collection.
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	owned := &kubeassistantv1.HomeAssistantDeviceList{}
	if err := r.Client.List(ctx, owned, client.InNamespace(mirror.Namespace),
		client.MatchingLabels{kubeassistantv1.LabelMirror: mirror.Name}); err != nil {
		return ctrl.Result{}, err
	}

	registry, connected := r.Store.Registry()
	if !connected || registry == nil {
		// An outage is not a reason to delete anything.
		return ctrl.Result{}, r.writeStatus(ctx, mirror, int32(len(owned.Items)),
			notReady("Disconnected", "not connected to Home Assistant; devices are kept as they are"))
	}

	selected := map[string]bool{}
	for _, id := range registry.Select(selectorOf(mirror.Spec.Selector)) {
		selected[id] = true
	}

	have := map[string]bool{}
	for i := range owned.Items {
		device := &owned.Items[i]
		id := string(device.Spec.DeviceID)
		if selected[id] && !have[id] {
			have[id] = true
			continue
		}
		if err := r.Client.Delete(ctx, device); client.IgnoreNotFound(err) != nil {
			return ctrl.Result{}, fmt.Errorf("deleting %s: %w", device.Name, err)
		}
	}

	count, conflicts := len(have), 0
	for id := range selected {
		if have[id] {
			continue
		}
		device := &kubeassistantv1.HomeAssistantDevice{
			ObjectMeta: metav1.ObjectMeta{
				Name:      hamirror.ObjectName(registry.Devices[id]),
				Namespace: mirror.Namespace,
				Labels: map[string]string{
					kubeassistantv1.LabelMirror:   mirror.Name,
					kubeassistantv1.LabelDeviceID: id,
				},
			},
			Spec: kubeassistantv1.HomeAssistantDeviceSpec{DeviceID: kubeassistantv1.HomeAssistantID(id)},
		}
		if err := controllerutil.SetControllerReference(mirror, device, r.Client.Scheme()); err != nil {
			return ctrl.Result{}, err
		}
		err := r.Client.Create(ctx, device)
		switch {
		case apierrors.IsAlreadyExists(err):
			// Another mirror in this namespace holds it.
			conflicts++
		case err != nil:
			return ctrl.Result{}, fmt.Errorf("creating %s: %w", device.Name, err)
		default:
			count++
		}
	}

	message := fmt.Sprintf("%d devices mirrored", count)
	if conflicts > 0 {
		message += fmt.Sprintf("; %d selected devices are mirrored by another HomeAssistantMirror in this namespace", conflicts)
	}
	return ctrl.Result{}, r.writeStatus(ctx, mirror, int32(count),
		condition(kubeassistantv1.ConditionReady, metav1.ConditionTrue, "Mirrored", message))
}

func (r *MirrorReconciler) writeStatus(
	ctx context.Context,
	mirror *kubeassistantv1.HomeAssistantMirror,
	devices int32,
	ready metav1.Condition,
) error {
	before := mirror.Status.DeepCopy()
	mirror.Status.ObservedGeneration = mirror.Generation
	mirror.Status.Devices = devices
	ready.ObservedGeneration = mirror.Generation
	meta.SetStatusCondition(&mirror.Status.Conditions, ready)
	if equality.Semantic.DeepEqual(before, &mirror.Status) {
		return nil
	}
	return r.Client.Status().Update(ctx, mirror)
}

func selectorOf(s kubeassistantv1.MirrorSelector) hamirror.Selector {
	return hamirror.Selector{
		DeviceIDs:    ids(s.DeviceIDs),
		Areas:        ids(s.Areas),
		Integrations: ids(s.Integrations),
		Labels:       ids(s.Labels),
	}
}

func ids(in []kubeassistantv1.HomeAssistantID) []string {
	out := make([]string, len(in))
	for i, id := range in {
		out[i] = string(id)
	}
	return out
}
