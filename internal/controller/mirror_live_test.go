//go:build mirror

package controller

import (
	"context"
	"io"
	"log/slog"
	"net"
	neturl "net/url"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/config"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/taumatix/homeassistant-go/api"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/hamirror"
	"github.com/taumatix/kubeassistant/internal/hatest"
)

// This suite runs the mirroring controllers as cmd/kubeassistant wires them,
// with the real WebSocket connector, against a real Home Assistant running
// the demo integration (test/mirror/ha.sh) and a real API server. It is the
// one that says what Home Assistant actually does with our service calls.
//
//	eval "$(test/mirror/ha.sh up)" && make test-mirror

const live = 60 * time.Second

type liveHA struct {
	rest      *api.Client
	store     *hamirror.Store
	connector *hamirror.Connector
	// proxy sits between the connector and Home Assistant when the test asked
	// for one, so the test can cut the connection.
	proxy *cutProxy
}

func startLive(t *testing.T) *liveHA { return startLiveVia(t, false) }

func startLiveVia(t *testing.T, throughProxy bool) *liveHA {
	t.Helper()
	url := os.Getenv("KUBEASSISTANT_TEST_HA_URL")
	require.NotEmpty(t, url, "KUBEASSISTANT_TEST_HA_URL is unset: start Home Assistant with test/mirror/ha.sh up")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	token, err := hatest.Token(ctx, url)
	require.NoError(t, err)

	h := &liveHA{rest: api.NewClient(api.WithBaseURL(url), api.WithAuthToken(token)), store: hamirror.NewStore()}
	connectTo := url
	if throughProxy {
		h.proxy = newCutProxy(t, url)
		connectTo = h.proxy.url
	}
	h.connector = hamirror.NewConnector(connectTo, token, h.store, slog.New(slog.NewTextHandler(os.Stderr, nil)))

	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:                 k8sClient.Scheme(),
		Metrics:                metricsserver.Options{BindAddress: "0"},
		HealthProbeBindAddress: "0",
		Controller:             config.Controller{SkipNameValidation: ptr.To(true)},
	})
	require.NoError(t, err)
	require.NoError(t, mgr.Add(runnableFunc(h.connector.Run)))
	require.NoError(t, SetupMirror(mgr, MirrorOptions{
		Store: h.store, Caller: h.connector, AllowControl: true, SyncInterval: 200 * time.Millisecond,
	}))
	runCtx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- mgr.Start(runCtx) }()
	t.Cleanup(func() {
		stop()
		require.NoError(t, <-done)
	})

	require.Eventually(t, h.store.Connected, live, 100*time.Millisecond, "never connected to Home Assistant")
	return h
}

type runnableFunc func(context.Context) error

func (f runnableFunc) Start(ctx context.Context) error { return f(ctx) }

// deviceNamed finds a demo device by name: ids are random per installation.
func (h *liveHA) deviceNamed(t *testing.T, name string) hamirror.Device {
	t.Helper()
	registry, _ := h.store.Registry()
	require.NotNil(t, registry)
	for _, d := range registry.Devices {
		if d.Name == name {
			return d
		}
	}
	t.Fatalf("Home Assistant has no device named %q", name)
	return hamirror.Device{}
}

func (h *liveHA) state(t *testing.T, entityID string) string {
	t.Helper()
	state, err := h.rest.GetState(context.Background(), entityID)
	require.NoError(t, err)
	return state.State
}

func (h *liveHA) call(t *testing.T, domain, service, entityID string) {
	t.Helper()
	_, err := h.rest.CallService(context.Background(), domain, service, map[string]any{"entity_id": entityID})
	require.NoError(t, err)
}

func entityState(d *kubeassistantv1.HomeAssistantDevice, entityID string) (kubeassistantv1.MirroredEntity, bool) {
	for _, e := range d.Status.Entities {
		if string(e.EntityID) == entityID {
			return e, true
		}
	}
	return kubeassistantv1.MirroredEntity{}, false
}

func TestLiveMirrorAndControlALight(t *testing.T) {
	h := startLive(t)
	kitchen := h.deviceNamed(t, "Kitchen Lights")
	ns := newNamespace(t)
	createMirror(t, ns, "kitchen", kubeassistantv1.MirrorSelector{DeviceIDs: []kubeassistantv1.HomeAssistantID{
		kubeassistantv1.HomeAssistantID(kitchen.ID),
	}}, true)
	name := hamirror.ObjectName(kitchen)

	h.call(t, "light", "turn_on", "light.kitchen_lights")
	device := awaitDeviceLive(t, ns, name, func(d *kubeassistantv1.HomeAssistantDevice) bool {
		e, ok := entityState(d, "light.kitchen_lights")
		return ok && e.State == "on"
	})
	assert.Equal(t, "Kitchen Lights", device.Status.Name)
	assert.Equal(t, []string{"demo"}, device.Status.Integrations)
	light, _ := entityState(device, "light.kitchen_lights")
	assert.Equal(t, "Kitchen Lights", light.Attributes["friendly_name"])
	assert.NotEmpty(t, light.Attributes["brightness"])

	// Kubernetes to Home Assistant.
	setCommand(t, ns, name, "light.kitchen_lights", kubeassistantv1.EntityCommand{State: "off"})
	require.Eventually(t, func() bool { return h.state(t, "light.kitchen_lights") == "off" },
		live, 100*time.Millisecond, "Home Assistant never turned the light off")
	device = awaitDeviceLive(t, ns, name, func(d *kubeassistantv1.HomeAssistantDevice) bool {
		c, ok := commandOf(d, "light.kitchen_lights")
		return ok && c.Service == "light.turn_off"
	})
	record, _ := commandOf(device, "light.kitchen_lights")
	assert.Empty(t, record.Error)

	// Brightness travels as service data, decoded from a string to a number.
	setCommand(t, ns, name, "light.kitchen_lights", kubeassistantv1.EntityCommand{
		State: "on", Data: map[string]string{"brightness": "77"},
	})
	require.Eventually(t, func() bool {
		state, err := h.rest.GetState(context.Background(), "light.kitchen_lights")
		return err == nil && state.State == "on" && state.Attributes["brightness"] == float64(77)
	}, live, 100*time.Millisecond, "the brightness never reached Home Assistant")

	// Home Assistant to Kubernetes, and the command is not sent again to
	// undo it.
	h.call(t, "light", "turn_off", "light.kitchen_lights")
	awaitDeviceLive(t, ns, name, func(d *kubeassistantv1.HomeAssistantDevice) bool {
		e, _ := entityState(d, "light.kitchen_lights")
		return e.State == "off"
	})
	time.Sleep(time.Second)
	assert.Equal(t, "off", h.state(t, "light.kitchen_lights"), "the operator fought a change made in Home Assistant")

	// Home Assistant's own refusal comes back on the record.
	setCommand(t, ns, name, "light.kitchen_lights", kubeassistantv1.EntityCommand{Service: "no_such_service"})
	device = awaitDeviceLive(t, ns, name, func(d *kubeassistantv1.HomeAssistantDevice) bool {
		c, _ := commandOf(d, "light.kitchen_lights")
		return c.Service == "light.no_such_service" && c.Error != ""
	})
	record, _ = commandOf(device, "light.kitchen_lights")
	t.Logf("Home Assistant refused with: %s", record.Error)
}

func TestLiveMirrorFollowsTheRegistry(t *testing.T) {
	h := startLive(t)
	window := h.deviceNamed(t, "Living Room Window")
	ns := newNamespace(t)
	createMirror(t, ns, "living-room", kubeassistantv1.MirrorSelector{Areas: []kubeassistantv1.HomeAssistantID{"living_room"}}, false)
	name := hamirror.ObjectName(window)

	conn, err := h.rest.ConnectWebSocket(context.Background())
	require.NoError(t, err)
	// Cleanups run last-registered first, so this closes after the area is
	// restored below.
	t.Cleanup(func() { _ = conn.Close() })
	move := func(area any) {
		_, err := conn.Call(context.Background(), "config/device_registry/update", map[string]any{
			"device_id": window.ID, "area_id": area,
		})
		require.NoError(t, err)
	}
	t.Cleanup(func() { move(nil) })

	// Moving the device into the area is a device_registry_updated event,
	// which must re-read the registry and create the object.
	move("living_room")
	device := awaitDeviceLive(t, ns, name, func(d *kubeassistantv1.HomeAssistantDevice) bool { return d.Status.Area != "" })
	assert.Equal(t, "Living Room", device.Status.Area)
	_, ok := entityState(device, "cover.living_room_window")
	assert.True(t, ok)

	move(nil)
	require.Eventually(t, func() bool {
		err := k8sClient.Get(context.Background(), client.ObjectKey{Namespace: ns, Name: name}, &kubeassistantv1.HomeAssistantDevice{})
		return err != nil
	}, live, 100*time.Millisecond, "the device left the area and its object stayed")
}

func TestLiveEntityBindingWritesASensorIntoAConfigMap(t *testing.T) {
	startLive(t)
	ns := newNamespace(t)
	ctx := context.Background()
	require.NoError(t, k8sClient.Create(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "weather"}}))
	require.NoError(t, k8sClient.Create(ctx, &kubeassistantv1.HomeAssistantEntityBinding{
		ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "weather"},
		Spec: kubeassistantv1.HomeAssistantEntityBindingSpec{
			Target: kubeassistantv1.EntityBindingTarget{APIVersion: "v1", Kind: "ConfigMap", Name: "weather"},
			Fields: []kubeassistantv1.EntityBindingField{
				{EntityID: "sensor.outside_temperature", Path: ".data.temperature"},
				{EntityID: "sensor.outside_temperature", Attribute: "unit_of_measurement", Path: ".data.unit"},
			},
		},
	}))

	cm := &corev1.ConfigMap{}
	require.Eventually(t, func() bool {
		_ = k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: "weather"}, cm)
		return cm.Data["temperature"] != ""
	}, live, 100*time.Millisecond)
	// The demo's sensor reports 15.6 °C (testdata/get_states.json).
	assert.Equal(t, "15.6", cm.Data["temperature"])
	assert.Equal(t, "°C", cm.Data["unit"])
}

// The connection to Home Assistant drops: status says so and keeps the last
// values, nothing is deleted, a command waits, and on reconnect the status
// catches up with what changed meanwhile and the command goes out.
func TestLiveMirrorSurvivesALostConnection(t *testing.T) {
	h := startLiveVia(t, true)
	kitchen := h.deviceNamed(t, "Kitchen Lights")
	ns := newNamespace(t)
	createMirror(t, ns, "kitchen", kubeassistantv1.MirrorSelector{DeviceIDs: []kubeassistantv1.HomeAssistantID{
		kubeassistantv1.HomeAssistantID(kitchen.ID),
	}}, true)
	name := hamirror.ObjectName(kitchen)
	h.call(t, "light", "turn_on", "light.kitchen_lights")
	awaitDeviceLive(t, ns, name, func(d *kubeassistantv1.HomeAssistantDevice) bool {
		e, _ := entityState(d, "light.kitchen_lights")
		return e.State == "on"
	})

	h.proxy.cut()
	device := awaitDeviceLive(t, ns, name, func(d *kubeassistantv1.HomeAssistantDevice) bool {
		return conditionStatus(d.Status.Conditions, kubeassistantv1.ConditionConnected) == metav1.ConditionFalse
	})
	light, _ := entityState(device, "light.kitchen_lights")
	assert.Equal(t, "on", light.State, "an outage cleared the last known state")

	// Meanwhile: Home Assistant moves on, and Kubernetes asks for something.
	h.call(t, "light", "turn_off", "light.kitchen_lights")
	setCommand(t, ns, name, "light.kitchen_lights", kubeassistantv1.EntityCommand{
		State: "on", Data: map[string]string{"brightness": "42"},
	})
	time.Sleep(2 * time.Second)
	assert.Equal(t, "off", h.state(t, "light.kitchen_lights"), "a command went out with no connection")
	device = awaitDeviceLive(t, ns, name, func(*kubeassistantv1.HomeAssistantDevice) bool { return true })
	_, recorded := commandOf(device, "light.kitchen_lights")
	assert.False(t, recorded, "a command that found no connection was recorded as handled")
	assert.NoError(t, k8sClient.Get(context.Background(),
		client.ObjectKey{Namespace: ns, Name: "kitchen"}, &kubeassistantv1.HomeAssistantMirror{}))

	h.proxy.restore()
	awaitDeviceLive(t, ns, name, func(d *kubeassistantv1.HomeAssistantDevice) bool {
		c, ok := commandOf(d, "light.kitchen_lights")
		return conditionStatus(d.Status.Conditions, kubeassistantv1.ConditionConnected) == metav1.ConditionTrue &&
			ok && c.Service == "light.turn_on" && c.Error == ""
	})
	require.Eventually(t, func() bool {
		state, err := h.rest.GetState(context.Background(), "light.kitchen_lights")
		return err == nil && state.State == "on" && state.Attributes["brightness"] == float64(42)
	}, live, 100*time.Millisecond, "the waiting command never reached Home Assistant")
	assert.GreaterOrEqual(t, h.proxy.accepted(), 2, "the connector never reconnected")
}

// cutProxy forwards TCP to Home Assistant until cut: then it closes every
// connection and refuses new ones until restored.
type cutProxy struct {
	url string

	mu       sync.Mutex
	open     map[net.Conn]bool
	down     bool
	accepts  int
	listener net.Listener
	target   string
}

func newCutProxy(t *testing.T, haURL string) *cutProxy {
	t.Helper()
	u, err := neturl.Parse(haURL)
	require.NoError(t, err)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	p := &cutProxy{
		url:      "http://" + listener.Addr().String() + "/",
		open:     map[net.Conn]bool{},
		listener: listener,
		target:   u.Host,
	}
	go p.serve()
	t.Cleanup(func() {
		_ = listener.Close()
		p.cut()
	})
	return p
}

func (p *cutProxy) serve() {
	for {
		in, err := p.listener.Accept()
		if err != nil {
			return
		}
		p.mu.Lock()
		if p.down {
			p.mu.Unlock()
			_ = in.Close()
			continue
		}
		p.accepts++
		p.mu.Unlock()
		out, err := net.Dial("tcp", p.target)
		if err != nil {
			_ = in.Close()
			continue
		}
		p.track(in, out)
		go p.pipe(in, out)
		go p.pipe(out, in)
	}
}

func (p *cutProxy) pipe(dst, src net.Conn) {
	_, _ = io.Copy(dst, src)
	_ = dst.Close()
	_ = src.Close()
}

func (p *cutProxy) track(conns ...net.Conn) {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, c := range conns {
		p.open[c] = true
	}
}

func (p *cutProxy) cut() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.down = true
	for c := range p.open {
		_ = c.Close()
		delete(p.open, c)
	}
}

func (p *cutProxy) restore() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.down = false
}

func (p *cutProxy) accepted() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.accepts
}

func awaitDeviceLive(t *testing.T, namespace, name string, ok func(*kubeassistantv1.HomeAssistantDevice) bool) *kubeassistantv1.HomeAssistantDevice {
	t.Helper()
	device := &kubeassistantv1.HomeAssistantDevice{}
	require.Eventually(t, func() bool {
		if err := k8sClient.Get(context.Background(), client.ObjectKey{Namespace: namespace, Name: name}, device); err != nil {
			return false
		}
		return ok(device)
	}, live, 100*time.Millisecond, "device %s/%s never reached the expected state", namespace, name)
	return device
}
