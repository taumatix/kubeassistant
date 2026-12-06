package controller

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/meta"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/hamirror"
)

// ServiceCaller makes Home Assistant service calls. An error wrapping
// hamirror.ErrDisconnected is retried; any other is recorded and not.
type ServiceCaller interface {
	Call(ctx context.Context, call hamirror.Call) error
}

// MirroredDeviceReconciler keeps a HomeAssistantDevice's status current and
// sends the commands in its spec.
type MirroredDeviceReconciler struct {
	Client client.Client
	Store  *hamirror.Store
	Caller ServiceCaller
	// AllowControl is the operator's --ha-control. Without it no command is
	// sent, whatever a mirror says.
	AllowControl bool
	// Now is the clock; time.Now unless a test replaces it.
	Now func() time.Time

	// handled remembers the record last written per device and entity in
	// this process. The cache can serve a status older than our own last
	// write, and a command must not be sent twice because of it.
	handled sync.Map // handledKey -> v1alpha1.CommandStatus
}

type handledKey struct {
	device types.UID
	entity string
}

// +kubebuilder:rbac:groups=kubeassistant.taumatix.dev,resources=homeassistantdevices,verbs=get;list;watch
// +kubebuilder:rbac:groups=kubeassistant.taumatix.dev,resources=homeassistantdevices/status,verbs=get;update;patch

// retryDisconnected is how soon a command that found no connection is tried
// again.
const retryDisconnected = 10 * time.Second

// Reconcile writes the device's status from the store and sends the commands
// whose spec entry changed since it was last handled.
func (r *MirroredDeviceReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	device := &kubeassistantv1.HomeAssistantDevice{}
	if err := r.Client.Get(ctx, req.NamespacedName, device); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}
	before := device.Status.DeepCopy()

	registry, connected := r.Store.Registry()
	r.describe(device, registry, connected)

	result := ctrl.Result{}
	if retry := r.command(ctx, device, registry, connected); retry {
		result.RequeueAfter = retryDisconnected
	} else {
		// Every command of this generation went out or was refused.
		device.Status.ObservedGeneration = device.Generation
	}

	if equality.Semantic.DeepEqual(before, &device.Status) {
		return result, nil
	}
	// A merge patch carries no resourceVersion, so a concurrent spec edit
	// cannot make it fail after a command went out. This reconciler is the
	// only writer of the status.
	original := device.DeepCopy()
	original.Status = *before
	return result, r.Client.Status().Patch(ctx, device, client.MergeFrom(original))
}

// describe fills the status from the registry and the states.
func (r *MirroredDeviceReconciler) describe(device *kubeassistantv1.HomeAssistantDevice, registry *hamirror.Registry, connected bool) {
	if connected {
		meta.SetStatusCondition(&device.Status.Conditions, metav1.Condition{
			Type: kubeassistantv1.ConditionConnected, Status: metav1.ConditionTrue,
			Reason: "Connected", Message: "status follows Home Assistant",
			ObservedGeneration: device.Generation,
		})
	} else {
		meta.SetStatusCondition(&device.Status.Conditions, metav1.Condition{
			Type: kubeassistantv1.ConditionConnected, Status: metav1.ConditionFalse,
			Reason: "Disconnected", Message: "not connected to Home Assistant; status shows the last known values",
			ObservedGeneration: device.Generation,
		})
	}
	if registry == nil {
		return
	}
	d, ok := registry.Devices[string(device.Spec.DeviceID)]
	if !ok {
		// The mirror deletes the object once it sees the device gone.
		return
	}

	s := &device.Status
	s.Name = d.DisplayName()
	s.Manufacturer, s.Model = d.Manufacturer, d.Model
	s.SWVersion, s.HWVersion, s.SerialNumber = d.SWVersion, d.HWVersion, d.SerialNumber
	s.Area = registry.Areas[d.AreaID].Name
	s.Integrations = registry.Integrations(d)
	s.Labels = slices.Clone(d.Labels)
	if len(s.Labels) == 0 {
		s.Labels = nil
	}

	entities := registry.EntitiesOf(d.ID)
	s.Entities = make([]kubeassistantv1.MirroredEntity, 0, len(entities))
	for _, e := range entities {
		mirrored := kubeassistantv1.MirroredEntity{
			EntityID: kubeassistantv1.EntityID(e.EntityID),
			Name:     entityName(e),
			Category: e.EntityCategory,
		}
		if state, ok := r.Store.State(e.EntityID); ok {
			mirrored.State = state.State
			mirrored.LastChanged = string(state.LastChanged)
			if attributes := hamirror.EncodeAttributes(state.Attributes); len(attributes) > 0 {
				mirrored.Attributes = attributes
			}
		}
		s.Entities = append(s.Entities, mirrored)
	}
	if len(s.Entities) == 0 {
		s.Entities = nil
	}
}

func entityName(e hamirror.Entity) string {
	if e.Name != "" {
		return e.Name
	}
	return e.OriginalName
}

// command sends every spec entry not yet handled. It reports whether one has
// to be retried because there was no connection.
func (r *MirroredDeviceReconciler) command(
	ctx context.Context,
	device *kubeassistantv1.HomeAssistantDevice,
	registry *hamirror.Registry,
	connected bool,
) (retry bool) {
	handled := map[string]kubeassistantv1.CommandStatus{}
	for _, c := range device.Status.Commands {
		handled[string(c.EntityID)] = c
	}

	refusal := sync.OnceValue(func() string { return r.controlRefusal(ctx, device) })
	for _, entityID := range slices.Sorted(maps.Keys(device.Spec.Entities)) {
		entry := device.Spec.Entities[entityID]
		command := hamirror.Command{State: entry.State, Service: entry.Service, Data: entry.Data}
		hash := command.Hash()
		key := handledKey{device: device.UID, entity: entityID}
		if remembered, ok := r.handled.Load(key); ok && remembered.(kubeassistantv1.CommandStatus).Hash == hash {
			// Handled by this process. The status read may be older than our
			// write of it, so the remembered record is the one to keep.
			handled[entityID] = remembered.(kubeassistantv1.CommandStatus)
			continue
		}
		if handled[entityID].Hash == hash {
			continue
		}
		record := kubeassistantv1.CommandStatus{
			EntityID: kubeassistantv1.EntityID(entityID),
			Hash:     hash,
			Time:     metav1.NewTime(r.now().UTC().Truncate(time.Second)),
		}

		call, err := hamirror.Resolve(entityID, command)
		switch {
		case refusal() != "":
			record.Error = refusal()
		case err != nil:
			record.Error = err.Error()
		case !connected:
			retry = true
			continue
		case !belongsTo(registry, entityID, device.Spec.DeviceID):
			record.Error = fmt.Sprintf("%s is not an entity of this device", entityID)
		default:
			record.Service = call.String()
			if err := r.Caller.Call(ctx, call); err != nil {
				if errors.Is(err, hamirror.ErrDisconnected) {
					retry = true
					continue
				}
				record.Error = err.Error()
			} else {
				log.FromContext(ctx).Info("sent a command to Home Assistant",
					"device", device.Name, "entity", entityID, "service", record.Service)
			}
		}
		handled[entityID] = record
		r.handled.Store(key, record)
	}

	// An entry removed from spec forgets its record, so adding it back sends
	// it again.
	for entityID := range handled {
		if _, ok := device.Spec.Entities[entityID]; !ok {
			delete(handled, entityID)
			r.handled.Delete(handledKey{device: device.UID, entity: entityID})
		}
	}
	commands := make([]kubeassistantv1.CommandStatus, 0, len(handled))
	for _, entityID := range slices.Sorted(maps.Keys(handled)) {
		commands = append(commands, handled[entityID])
	}
	if len(commands) == 0 {
		commands = nil
	}
	device.Status.Commands = commands
	return retry
}

// controlRefusal says why commands may not be sent, or "" when they may.
func (r *MirroredDeviceReconciler) controlRefusal(ctx context.Context, device *kubeassistantv1.HomeAssistantDevice) string {
	if !r.AllowControl {
		return "control is off: the operator runs without --ha-control"
	}
	name := device.Labels[kubeassistantv1.LabelMirror]
	mirror := &kubeassistantv1.HomeAssistantMirror{}
	if err := r.Client.Get(ctx, types.NamespacedName{Namespace: device.Namespace, Name: name}, mirror); err != nil {
		return fmt.Sprintf("reading HomeAssistantMirror %q: %v", name, err)
	}
	if !mirror.Spec.Control {
		return fmt.Sprintf("control is off: HomeAssistantMirror %q does not set control", name)
	}
	return ""
}

func belongsTo(registry *hamirror.Registry, entityID string, deviceID kubeassistantv1.HomeAssistantID) bool {
	if registry == nil {
		return false
	}
	e, ok := registry.Entities[entityID]
	return ok && e.DeviceID == string(deviceID) && e.DisabledBy == ""
}

func (r *MirroredDeviceReconciler) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}
