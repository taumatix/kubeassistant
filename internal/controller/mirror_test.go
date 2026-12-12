package controller

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/config"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/hamirror"
)

// These tests run the mirroring controllers against a real API server, with
// Home Assistant replaced at the store: the test writes registries and states
// into it as the WebSocket connector would. mirror_live_test.go runs the same
// controllers against a real Home Assistant.

const (
	kitchenID = "179b14710877971becf2a924801f768d"
	sunID     = "f74724e35e9458a555274dc1d601624c"
)

// callerFuncs is a ServiceCaller that records its calls.
type callerFuncs struct {
	mu    sync.Mutex
	calls []hamirror.Call
	err   error
}

func (c *callerFuncs) Call(_ context.Context, call hamirror.Call) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.err != nil {
		return c.err
	}
	c.calls = append(c.calls, call)
	return nil
}

func (c *callerFuncs) recorded() []hamirror.Call {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]hamirror.Call(nil), c.calls...)
}

func (c *callerFuncs) fail(err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.err = err
}

func demoRegistry() *hamirror.Registry {
	return &hamirror.Registry{
		Devices: map[string]hamirror.Device{
			kitchenID: {ID: kitchenID, Name: "Kitchen Lights", AreaID: "kitchen", ConfigEntries: []string{"demo-entry"}},
			sunID:     {ID: sunID, Name: "Sun", ConfigEntries: []string{"sun-entry"}, EntryType: "service"},
		},
		Entities: map[string]hamirror.Entity{
			"light.kitchen_lights":   {EntityID: "light.kitchen_lights", DeviceID: kitchenID, OriginalName: "Kitchen Lights"},
			"sensor.sun_next_dawn":   {EntityID: "sensor.sun_next_dawn", DeviceID: sunID, OriginalName: "Next dawn"},
			"sensor.sun_solar_angle": {EntityID: "sensor.sun_solar_angle", DeviceID: sunID, DisabledBy: "integration"},
		},
		Areas: map[string]hamirror.Area{"kitchen": {AreaID: "kitchen", Name: "Kitchen"}},
		Entries: map[string]hamirror.ConfigEntry{
			"demo-entry": {EntryID: "demo-entry", Domain: "demo"},
			"sun-entry":  {EntryID: "sun-entry", Domain: "sun"},
		},
	}
}

func demoStates() []hamirror.State {
	return []hamirror.State{
		{EntityID: "light.kitchen_lights", State: "on", LastUpdated: "2026-12-05T18:00:00+00:00",
			Attributes: map[string]any{"brightness": float64(180), "friendly_name": "Kitchen Lights"}},
		{EntityID: "sensor.sun_next_dawn", State: "2026-12-06T07:12:00+00:00", LastUpdated: "2026-12-05T18:00:00+00:00"},
		{EntityID: "camera.door", State: "idle", Attributes: map[string]any{"access_token": "secret"}},
	}
}

type mirrorHarness struct {
	store  *hamirror.Store
	caller *callerFuncs
}

func startMirror(t *testing.T, allowControl bool) *mirrorHarness {
	t.Helper()
	h := &mirrorHarness{store: hamirror.NewStore(), caller: &callerFuncs{}}
	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:                 k8sClient.Scheme(),
		Metrics:                metricsserver.Options{BindAddress: "0"},
		HealthProbeBindAddress: "0",
		Controller:             config.Controller{SkipNameValidation: ptr.To(true)},
	})
	require.NoError(t, err)
	require.NoError(t, SetupMirror(mgr, MirrorOptions{
		Store: h.store, Caller: h.caller, AllowControl: allowControl, SyncInterval: 50 * time.Millisecond,
	}))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- mgr.Start(ctx) }()
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})
	return h
}

func createMirror(t *testing.T, namespace, name string, selector kubeassistantv1.MirrorSelector, control bool) {
	t.Helper()
	require.NoError(t, k8sClient.Create(context.Background(), &kubeassistantv1.HomeAssistantMirror{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name},
		Spec:       kubeassistantv1.HomeAssistantMirrorSpec{Selector: selector, Control: control},
	}))
}

func awaitDevice(t *testing.T, namespace, name string, ok func(*kubeassistantv1.HomeAssistantDevice) bool) *kubeassistantv1.HomeAssistantDevice {
	t.Helper()
	device := &kubeassistantv1.HomeAssistantDevice{}
	require.Eventually(t, func() bool {
		if err := k8sClient.Get(context.Background(), client.ObjectKey{Namespace: namespace, Name: name}, device); err != nil {
			return false
		}
		return ok(device)
	}, eventually, 20*time.Millisecond, "device %s/%s never reached the expected state", namespace, name)
	return device
}

func listDevices(t *testing.T, namespace string) []string {
	t.Helper()
	list := &kubeassistantv1.HomeAssistantDeviceList{}
	require.NoError(t, k8sClient.List(context.Background(), list, client.InNamespace(namespace)))
	var names []string
	for _, d := range list.Items {
		names = append(names, d.Name)
	}
	return names
}

func TestMirrorCreatesOneObjectPerSelectedDevice(t *testing.T) {
	h := startMirror(t, false)
	h.store.Replace(demoRegistry(), demoStates())
	ns := newNamespace(t)
	createMirror(t, ns, "kitchen", kubeassistantv1.MirrorSelector{Integrations: []kubeassistantv1.HomeAssistantID{"demo"}}, false)

	device := awaitDevice(t, ns, "kitchen-lights-179b1471", func(d *kubeassistantv1.HomeAssistantDevice) bool {
		return len(d.Status.Entities) == 1
	})
	assert.Equal(t, kubeassistantv1.HomeAssistantID(kitchenID), device.Spec.DeviceID)
	assert.Equal(t, "kitchen", device.Labels[kubeassistantv1.LabelMirror])
	assert.Equal(t, kitchenID, device.Labels[kubeassistantv1.LabelDeviceID])
	require.Len(t, device.OwnerReferences, 1)
	assert.Equal(t, "kitchen", device.OwnerReferences[0].Name)
	assert.Equal(t, "Kitchen Lights", device.Status.Name)
	assert.Equal(t, "Kitchen", device.Status.Area)
	assert.Equal(t, []string{"demo"}, device.Status.Integrations)
	assert.Equal(t, kubeassistantv1.MirroredEntity{
		EntityID: "light.kitchen_lights", Name: "Kitchen Lights", State: "on",
		Attributes: map[string]string{"brightness": "180", "friendly_name": "Kitchen Lights"},
	}, device.Status.Entities[0])

	assert.Equal(t, []string{"kitchen-lights-179b1471"}, listDevices(t, ns), "the sun is not a demo device")

	mirror := &kubeassistantv1.HomeAssistantMirror{}
	require.Eventually(t, func() bool {
		_ = k8sClient.Get(context.Background(), client.ObjectKey{Namespace: ns, Name: "kitchen"}, mirror)
		return mirror.Status.Devices == 1
	}, eventually, 20*time.Millisecond)
}

func TestMirroredStatusFollowsStateChangesAndSkipsDisabledEntities(t *testing.T) {
	h := startMirror(t, false)
	h.store.Replace(demoRegistry(), demoStates())
	ns := newNamespace(t)
	createMirror(t, ns, "all", kubeassistantv1.MirrorSelector{}, false)

	sun := awaitDevice(t, ns, "sun-f74724e3", func(d *kubeassistantv1.HomeAssistantDevice) bool {
		return len(d.Status.Entities) > 0
	})
	require.Len(t, sun.Status.Entities, 1, "sensor.sun_solar_angle is disabled")
	assert.Equal(t, kubeassistantv1.EntityID("sensor.sun_next_dawn"), sun.Status.Entities[0].EntityID)

	h.store.SetState("light.kitchen_lights", &hamirror.State{EntityID: "light.kitchen_lights", State: "off",
		LastChanged: "2026-12-05T18:01:00+00:00"})
	kitchen := awaitDevice(t, ns, "kitchen-lights-179b1471", func(d *kubeassistantv1.HomeAssistantDevice) bool {
		return len(d.Status.Entities) == 1 && d.Status.Entities[0].State == "off"
	})
	assert.Equal(t, "2026-12-05T18:01:00+00:00", kitchen.Status.Entities[0].LastChanged)
	assert.Empty(t, kitchen.Status.Entities[0].Attributes)
}

func TestMirrorDeletesWhatHomeAssistantRemovedButNotDuringAnOutage(t *testing.T) {
	h := startMirror(t, false)
	h.store.Replace(demoRegistry(), demoStates())
	ns := newNamespace(t)
	createMirror(t, ns, "all", kubeassistantv1.MirrorSelector{}, false)
	awaitDevice(t, ns, "sun-f74724e3", func(*kubeassistantv1.HomeAssistantDevice) bool { return true })
	awaitDevice(t, ns, "kitchen-lights-179b1471", func(*kubeassistantv1.HomeAssistantDevice) bool { return true })

	// An outage, then a registry that no longer has the sun: the outage alone
	// must delete nothing.
	h.store.SetDisconnected()
	awaitDevice(t, ns, "sun-f74724e3", func(d *kubeassistantv1.HomeAssistantDevice) bool {
		return conditionStatus(d.Status.Conditions, kubeassistantv1.ConditionConnected) == metav1.ConditionFalse
	})
	time.Sleep(300 * time.Millisecond)
	assert.Len(t, listDevices(t, ns), 2, "an outage deleted mirrored devices")

	without := demoRegistry()
	delete(without.Devices, sunID)
	h.store.Replace(without, demoStates())
	require.Eventually(t, func() bool {
		return assert.ObjectsAreEqual([]string{"kitchen-lights-179b1471"}, listDevices(t, ns))
	}, eventually, 20*time.Millisecond)
}

func TestMirrorLeavesADeviceAnotherMirrorHolds(t *testing.T) {
	h := startMirror(t, false)
	h.store.Replace(demoRegistry(), demoStates())
	ns := newNamespace(t)
	createMirror(t, ns, "first", kubeassistantv1.MirrorSelector{DeviceIDs: []kubeassistantv1.HomeAssistantID{kitchenID}}, false)
	awaitDevice(t, ns, "kitchen-lights-179b1471", func(*kubeassistantv1.HomeAssistantDevice) bool { return true })
	createMirror(t, ns, "second", kubeassistantv1.MirrorSelector{}, false)

	mirror := &kubeassistantv1.HomeAssistantMirror{}
	require.Eventually(t, func() bool {
		_ = k8sClient.Get(context.Background(), client.ObjectKey{Namespace: ns, Name: "second"}, mirror)
		return mirror.Status.Devices == 1
	}, eventually, 20*time.Millisecond)
	assert.Contains(t, mirror.Status.Conditions[0].Message, "1 selected devices are mirrored by another HomeAssistantMirror")
	device := &kubeassistantv1.HomeAssistantDevice{}
	require.NoError(t, k8sClient.Get(context.Background(), client.ObjectKey{Namespace: ns, Name: "kitchen-lights-179b1471"}, device))
	assert.Equal(t, "first", device.Labels[kubeassistantv1.LabelMirror])
}

func setCommand(t *testing.T, namespace, name, entityID string, command kubeassistantv1.EntityCommand) {
	t.Helper()
	require.Eventually(t, func() bool {
		device := &kubeassistantv1.HomeAssistantDevice{}
		if err := k8sClient.Get(context.Background(), client.ObjectKey{Namespace: namespace, Name: name}, device); err != nil {
			return false
		}
		if device.Spec.Entities == nil {
			device.Spec.Entities = map[string]kubeassistantv1.EntityCommand{}
		}
		device.Spec.Entities[entityID] = command
		return k8sClient.Update(context.Background(), device) == nil
	}, eventually, 20*time.Millisecond)
}

func commandOf(d *kubeassistantv1.HomeAssistantDevice, entityID string) (kubeassistantv1.CommandStatus, bool) {
	for _, c := range d.Status.Commands {
		if string(c.EntityID) == entityID {
			return c, true
		}
	}
	return kubeassistantv1.CommandStatus{}, false
}

func TestCommandsAreSentOncePerChange(t *testing.T) {
	h := startMirror(t, true)
	h.store.Replace(demoRegistry(), demoStates())
	ns := newNamespace(t)
	createMirror(t, ns, "kitchen", kubeassistantv1.MirrorSelector{DeviceIDs: []kubeassistantv1.HomeAssistantID{kitchenID}}, true)
	const name = "kitchen-lights-179b1471"
	awaitDevice(t, ns, name, func(*kubeassistantv1.HomeAssistantDevice) bool { return true })

	setCommand(t, ns, name, "light.kitchen_lights", kubeassistantv1.EntityCommand{State: "on", Data: map[string]string{"brightness": "128"}})
	device := awaitDevice(t, ns, name, func(d *kubeassistantv1.HomeAssistantDevice) bool {
		_, ok := commandOf(d, "light.kitchen_lights")
		return ok
	})
	record, _ := commandOf(device, "light.kitchen_lights")
	assert.Equal(t, "light.turn_on", record.Service)
	assert.Empty(t, record.Error)
	assert.Equal(t, device.Generation, device.Status.ObservedGeneration)
	assert.Equal(t, []hamirror.Call{{Domain: "light", Service: "turn_on", EntityID: "light.kitchen_lights",
		Data: map[string]any{"brightness": float64(128)}}}, h.caller.recorded())

	// State changes in Home Assistant reconcile the device again; the command
	// must not be sent again.
	for _, s := range []string{"off", "on", "off"} {
		h.store.SetState("light.kitchen_lights", &hamirror.State{EntityID: "light.kitchen_lights", State: s})
		time.Sleep(100 * time.Millisecond)
	}
	assert.Len(t, h.caller.recorded(), 1, "a command was resent without its entry changing")

	setCommand(t, ns, name, "light.kitchen_lights", kubeassistantv1.EntityCommand{State: "off"})
	require.Eventually(t, func() bool { return len(h.caller.recorded()) == 2 }, eventually, 20*time.Millisecond)
	assert.Equal(t, "turn_off", h.caller.recorded()[1].Service)
}

func TestCommandsAreRefusedWithoutControl(t *testing.T) {
	cases := map[string]struct {
		operator, mirror bool
		want             string
	}{
		"operator without --ha-control": {operator: false, mirror: true,
			want: "control is off: the operator runs without --ha-control"},
		"mirror without control": {operator: true, mirror: false,
			want: `control is off: HomeAssistantMirror "kitchen" does not set control`},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			h := startMirror(t, tc.operator)
			h.store.Replace(demoRegistry(), demoStates())
			ns := newNamespace(t)
			createMirror(t, ns, "kitchen", kubeassistantv1.MirrorSelector{DeviceIDs: []kubeassistantv1.HomeAssistantID{kitchenID}}, tc.mirror)
			const device = "kitchen-lights-179b1471"
			awaitDevice(t, ns, device, func(*kubeassistantv1.HomeAssistantDevice) bool { return true })

			setCommand(t, ns, device, "light.kitchen_lights", kubeassistantv1.EntityCommand{State: "on"})
			d := awaitDevice(t, ns, device, func(d *kubeassistantv1.HomeAssistantDevice) bool {
				_, ok := commandOf(d, "light.kitchen_lights")
				return ok
			})
			record, _ := commandOf(d, "light.kitchen_lights")
			assert.Equal(t, tc.want, record.Error)
			assert.Empty(t, h.caller.recorded())
		})
	}
}

func TestCommandsThatCannotBeSentSayWhy(t *testing.T) {
	h := startMirror(t, true)
	h.store.Replace(demoRegistry(), demoStates())
	ns := newNamespace(t)
	createMirror(t, ns, "kitchen", kubeassistantv1.MirrorSelector{DeviceIDs: []kubeassistantv1.HomeAssistantID{kitchenID}}, true)
	const name = "kitchen-lights-179b1471"
	awaitDevice(t, ns, name, func(*kubeassistantv1.HomeAssistantDevice) bool { return true })

	setCommand(t, ns, name, "switch.not_this_device", kubeassistantv1.EntityCommand{State: "on"})
	setCommand(t, ns, name, "light.kitchen_lights", kubeassistantv1.EntityCommand{State: "bright"})
	d := awaitDevice(t, ns, name, func(d *kubeassistantv1.HomeAssistantDevice) bool { return len(d.Status.Commands) == 2 })
	other, _ := commandOf(d, "switch.not_this_device")
	assert.Equal(t, "switch.not_this_device is not an entity of this device", other.Error)
	bad, _ := commandOf(d, "light.kitchen_lights")
	assert.Equal(t, `light state "bright" is neither on nor off`, bad.Error)
	assert.Empty(t, h.caller.recorded())

	// Home Assistant refusing the call is recorded, not retried.
	h.caller.fail(&hamirror.ServiceError{Code: "service_validation_error", Message: "bad brightness"})
	setCommand(t, ns, name, "light.kitchen_lights", kubeassistantv1.EntityCommand{State: "on"})
	d = awaitDevice(t, ns, name, func(d *kubeassistantv1.HomeAssistantDevice) bool {
		c, _ := commandOf(d, "light.kitchen_lights")
		return c.Service == "light.turn_on"
	})
	refused, _ := commandOf(d, "light.kitchen_lights")
	assert.Equal(t, "service_validation_error: bad brightness", refused.Error)
}

func TestACommandWaitsOutAnOutage(t *testing.T) {
	h := startMirror(t, true)
	h.store.Replace(demoRegistry(), demoStates())
	ns := newNamespace(t)
	createMirror(t, ns, "kitchen", kubeassistantv1.MirrorSelector{DeviceIDs: []kubeassistantv1.HomeAssistantID{kitchenID}}, true)
	const name = "kitchen-lights-179b1471"
	awaitDevice(t, ns, name, func(*kubeassistantv1.HomeAssistantDevice) bool { return true })

	h.caller.fail(hamirror.ErrDisconnected)
	setCommand(t, ns, name, "light.kitchen_lights", kubeassistantv1.EntityCommand{State: "off"})
	time.Sleep(300 * time.Millisecond)
	d := awaitDevice(t, ns, name, func(*kubeassistantv1.HomeAssistantDevice) bool { return true })
	_, recorded := commandOf(d, "light.kitchen_lights")
	assert.False(t, recorded, "a command that found no connection was recorded as handled")

	h.caller.fail(nil)
	// The registry re-read on reconnect reconciles every device.
	h.store.Replace(demoRegistry(), demoStates())
	require.Eventually(t, func() bool { return len(h.caller.recorded()) == 1 }, eventually, 20*time.Millisecond)
}

func TestEntityBindingWritesStateIntoAField(t *testing.T) {
	h := startMirror(t, false)
	h.store.Replace(demoRegistry(), demoStates())
	ns := newNamespace(t)
	ctx := context.Background()
	require.NoError(t, k8sClient.Create(ctx, &corev1.ConfigMap{
		ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "kitchen"},
		Data:       map[string]string{"owner": "gitops"},
	}))
	require.NoError(t, k8sClient.Create(ctx, &kubeassistantv1.HomeAssistantEntityBinding{
		ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "kitchen"},
		Spec: kubeassistantv1.HomeAssistantEntityBindingSpec{
			Target: kubeassistantv1.EntityBindingTarget{APIVersion: "v1", Kind: "ConfigMap", Name: "kitchen"},
			Fields: []kubeassistantv1.EntityBindingField{
				{EntityID: "light.kitchen_lights", Path: ".data.light"},
				{EntityID: "light.kitchen_lights", Attribute: "brightness", Path: ".data.brightness"},
				{EntityID: "light.kitchen_lights", Attribute: "brightness", Path: `.metadata.annotations["home/brightness"]`},
			},
		},
	}))

	cm := &corev1.ConfigMap{}
	key := client.ObjectKey{Namespace: ns, Name: "kitchen"}
	if !assert.Eventually(t, func() bool {
		_ = k8sClient.Get(ctx, key, cm)
		return cm.Data["light"] == "on"
	}, eventually, 20*time.Millisecond) {
		b := &kubeassistantv1.HomeAssistantEntityBinding{}
		_ = k8sClient.Get(ctx, key, b)
		t.Fatalf("not written; binding conditions: %+v", b.Status.Conditions)
	}
	assert.Equal(t, map[string]string{"owner": "gitops", "light": "on", "brightness": "180"}, cm.Data)
	assert.Equal(t, "180", cm.Annotations["home/brightness"])

	// Unavailable keeps the last value rather than writing it or dropping it.
	h.store.SetState("light.kitchen_lights", &hamirror.State{EntityID: "light.kitchen_lights", State: "unavailable"})
	time.Sleep(300 * time.Millisecond)
	require.NoError(t, k8sClient.Get(ctx, key, cm))
	assert.Equal(t, "on", cm.Data["light"])
	assert.Equal(t, "180", cm.Data["brightness"], "a field skipped while unavailable lost its value")

	h.store.SetState("light.kitchen_lights", &hamirror.State{EntityID: "light.kitchen_lights", State: "off",
		Attributes: map[string]any{"brightness": nil}})
	require.Eventually(t, func() bool {
		_ = k8sClient.Get(ctx, key, cm)
		return cm.Data["light"] == "off"
	}, eventually, 20*time.Millisecond)
	assert.Equal(t, "180", cm.Data["brightness"])

	binding := &kubeassistantv1.HomeAssistantEntityBinding{}
	require.NoError(t, k8sClient.Get(ctx, key, binding))
	assert.Equal(t, metav1.ConditionTrue, conditionStatus(binding.Status.Conditions, kubeassistantv1.ConditionReady))
}

// The target kind's schema types each write, so an absent field of a typed
// kind gets a number rather than a string.
func TestEntityBindingTypesWritesFromTheTargetsSchema(t *testing.T) {
	installThermostatCRD(t)
	h := startMirror(t, false)
	h.store.Replace(demoRegistry(), []hamirror.State{
		{EntityID: "sensor.outside_temperature", State: "15.6"},
		{EntityID: "sensor.fan_level", State: "3"},
		{EntityID: "sensor.room", State: "lounge"},
	})
	ns := newNamespace(t)
	ctx := context.Background()
	createThermostat(t, ns, "lounge", map[string]any{"mode": "heat"})
	require.NoError(t, k8sClient.Create(ctx, &kubeassistantv1.HomeAssistantEntityBinding{
		ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "lounge"},
		Spec: kubeassistantv1.HomeAssistantEntityBindingSpec{
			Target: kubeassistantv1.EntityBindingTarget{
				APIVersion: thermostatGVK.GroupVersion().String(), Kind: thermostatGVK.Kind, Name: "lounge",
			},
			Fields: []kubeassistantv1.EntityBindingField{
				{EntityID: "sensor.outside_temperature", Path: ".spec.target"},
				{EntityID: "sensor.fan_level", Path: ".spec.fan"},
				{EntityID: "sensor.room", Path: ".spec.mode"},
			},
		},
	}))

	thermostat := &unstructured.Unstructured{}
	thermostat.SetGroupVersionKind(thermostatGVK)
	key := client.ObjectKey{Namespace: ns, Name: "lounge"}
	require.Eventually(t, func() bool {
		_ = k8sClient.Get(ctx, key, thermostat)
		_, ok := thermostat.Object["spec"].(map[string]any)["target"]
		return ok
	}, eventually, 20*time.Millisecond)
	spec := thermostat.Object["spec"].(map[string]any)
	assert.Equal(t, 15.6, spec["target"], "a number field got %T", spec["target"])
	assert.Equal(t, int64(3), spec["fan"], "an int-or-string field got %T", spec["fan"])
	assert.Equal(t, "lounge", spec["mode"])

	// A path the schema does not declare is refused, as for a command.
	binding := &kubeassistantv1.HomeAssistantEntityBinding{}
	require.NoError(t, k8sClient.Get(ctx, key, binding))
	binding.Spec.Fields = append(binding.Spec.Fields,
		kubeassistantv1.EntityBindingField{EntityID: "sensor.room", Path: ".spec.nowhere"})
	require.NoError(t, k8sClient.Update(ctx, binding))
	require.Eventually(t, func() bool {
		_ = k8sClient.Get(ctx, key, binding)
		return conditionStatus(binding.Status.Conditions, kubeassistantv1.ConditionReady) == metav1.ConditionFalse
	}, eventually, 20*time.Millisecond)
	assert.Contains(t, binding.Status.Conditions[0].Message, ".spec.nowhere")

	// The status names the path, with the type the schema declares for the others.
	nowhere := fieldStatus(binding, ".spec.nowhere")
	require.NotNil(t, nowhere)
	assert.Equal(t, kubeassistantv1.ReasonInvalidPath, nowhere.Reason)
	assert.Equal(t, "number", fieldStatus(binding, ".spec.target").Type)
	assert.Equal(t, "int-or-string", fieldStatus(binding, ".spec.fan").Type)
}

func TestEntityBindingNeverCopiesACameraToken(t *testing.T) {
	h := startMirror(t, false)
	h.store.Replace(demoRegistry(), []hamirror.State{{EntityID: "camera.door", State: "idle", Attributes: map[string]any{
		"access_token":   "1e86e3017499e28091ef",
		"entity_picture": "/api/camera_proxy/camera.door?token=1e86e3017499e28091ef",
	}}})
	ns := newNamespace(t)
	ctx := context.Background()
	require.NoError(t, k8sClient.Create(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "door"}}))
	require.NoError(t, k8sClient.Create(ctx, &kubeassistantv1.HomeAssistantEntityBinding{
		ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "door"},
		Spec: kubeassistantv1.HomeAssistantEntityBindingSpec{
			Target: kubeassistantv1.EntityBindingTarget{APIVersion: "v1", Kind: "ConfigMap", Name: "door"},
			Fields: []kubeassistantv1.EntityBindingField{
				{EntityID: "camera.door", Attribute: "access_token", Path: ".data.token"},
				{EntityID: "camera.door", Attribute: "entity_picture", Path: ".data.picture"},
			},
		},
	}))

	cm := &corev1.ConfigMap{}
	require.Eventually(t, func() bool {
		_ = k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: "door"}, cm)
		return cm.Data["picture"] != ""
	}, eventually, 20*time.Millisecond)
	assert.Equal(t, map[string]string{"picture": "/api/camera_proxy/camera.door?token=REDACTED"}, cm.Data)

	// The reconciler patches the target first and writes the binding's status
	// after, so the ConfigMap can be ready while the status is still empty.
	binding := &kubeassistantv1.HomeAssistantEntityBinding{}
	require.Eventually(t, func() bool {
		_ = k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: "door"}, binding)
		return len(binding.Status.Conditions) > 0
	}, eventually, 20*time.Millisecond)
	require.Len(t, binding.Status.Conditions, 1)
	assert.Equal(t, "camera.door: access_token is never copied out of Home Assistant", binding.Status.Conditions[0].Message)
}

func TestEntityBindingValidation(t *testing.T) {
	ns := newNamespace(t)
	create := func(target kubeassistantv1.EntityBindingTarget, path kubeassistantv1.FieldPath) error {
		return k8sClient.Create(context.Background(), &kubeassistantv1.HomeAssistantEntityBinding{
			ObjectMeta: metav1.ObjectMeta{Namespace: ns, GenerateName: "b-"},
			Spec: kubeassistantv1.HomeAssistantEntityBindingSpec{
				Target: target,
				Fields: []kubeassistantv1.EntityBindingField{{EntityID: "sensor.x", Path: path}},
			},
		})
	}
	cm := kubeassistantv1.EntityBindingTarget{APIVersion: "v1", Kind: "ConfigMap", Name: "x"}
	assert.NoError(t, create(cm, ".data.x"))
	assert.NoError(t, create(cm, `.metadata.labels["home/x"]`))
	for name, err := range map[string]error{
		"a Secret":      create(kubeassistantv1.EntityBindingTarget{APIVersion: "v1", Kind: "Secret", Name: "x"}, ".data.x"),
		"a status path": create(cm, ".status.x"),
		"metadata.name": create(cm, ".metadata.name"),
	} {
		assert.True(t, apierrors.IsInvalid(err), "%s was accepted: %v", name, err)
	}
}

func TestDeviceIDIsImmutableAndCommandKeysAreEntityIDs(t *testing.T) {
	ns := newNamespace(t)
	ctx := context.Background()
	device := &kubeassistantv1.HomeAssistantDevice{
		ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "d"},
		Spec:       kubeassistantv1.HomeAssistantDeviceSpec{DeviceID: kitchenID},
	}
	require.NoError(t, k8sClient.Create(ctx, device))
	device.Spec.DeviceID = sunID
	assert.True(t, apierrors.IsInvalid(k8sClient.Update(ctx, device)))

	require.NoError(t, k8sClient.Get(ctx, client.ObjectKeyFromObject(device), device))
	device.Spec.Entities = map[string]kubeassistantv1.EntityCommand{"not an entity": {State: "on"}}
	assert.True(t, apierrors.IsInvalid(k8sClient.Update(ctx, device)))
	device.Spec.Entities = map[string]kubeassistantv1.EntityCommand{"light.x": {}}
	assert.True(t, apierrors.IsInvalid(k8sClient.Update(ctx, device)), "an empty command was accepted")
}
