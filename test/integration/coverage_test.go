//go:build integration

package integration

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	batchv1 "k8s.io/api/batch/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	hamqtt "github.com/taumatix/homeassistant-go/mqtt"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/hadevice"
)

// TestASwitchCommandWritesABoolField: a CronJob's spec.suspend as a switch,
// turned on from Home Assistant.
func TestASwitchCommandWritesABoolField(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	cronJob := &batchv1.CronJob{
		ObjectMeta: metav1.ObjectMeta{Namespace: h.namespace, Name: "nightly", Labels: map[string]string{"bound": "yes"}},
		Spec: batchv1.CronJobSpec{
			Schedule: "0 3 * * *",
			Suspend:  ptr.To(false),
			JobTemplate: batchv1.JobTemplateSpec{Spec: batchv1.JobSpec{Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					RestartPolicy: corev1.RestartPolicyNever,
					Containers:    []corev1.Container{{Name: "job", Image: "example.invalid/job:1"}},
				},
			}}},
		},
	}
	require.NoError(t, h.k8s.Create(ctx, cronJob))
	require.NoError(t, h.k8s.Create(ctx, &kubeassistantv1.DeviceBinding{
		ObjectMeta: metav1.ObjectMeta{Namespace: h.namespace, Name: "jobs"},
		Spec: kubeassistantv1.DeviceBindingSpec{
			Target: kubeassistantv1.BindingTarget{
				APIVersion: "batch/v1", Kind: "CronJob",
				Selector: metav1.LabelSelector{MatchLabels: map[string]string{"bound": "yes"}},
			},
			Device: kubeassistantv1.DeviceDetails{Name: "{{ .metadata.name }}"},
			Entities: map[string]kubeassistantv1.BindingEntity{"suspend": {
				Platform: kubeassistantv1.PlatformSwitch,
				Path:     ".spec.suspend",
				Options: &kubeassistantv1.DomainConfig{Switch: &kubeassistantv1.SwitchConfig{
					DefaultEntityId: ptr.To("switch.integration_nightly_suspend"),
				}},
			}},
		},
	}))
	assert.Equal(t, "off", awaitAvailable(t, "switch.integration_nightly_suspend"))

	haCallService(t, "switch", "turn_on", `{"entity_id":"switch.integration_nightly_suspend"}`)

	require.Eventually(t, func() bool {
		current := &batchv1.CronJob{}
		require.NoError(t, h.k8s.Get(ctx, client.ObjectKeyFromObject(cronJob), current))
		return current.Spec.Suspend != nil && *current.Spec.Suspend
	}, 30*time.Second, 500*time.Millisecond, "turn_on must land in spec.suspend")
	awaitState(t, "switch.integration_nightly_suspend", "on")
}

// TestASensorReportsAField: a string field as a sensor's state.
func TestASensorReportsAField(t *testing.T) {
	h := newHarness(t)
	h.bind(t, "labelled", map[string]kubeassistantv1.BindingEntity{
		"bound": {
			Platform: kubeassistantv1.PlatformSensor,
			Path:     `.metadata.labels.bound`,
			Options: &kubeassistantv1.DomainConfig{Sensor: &kubeassistantv1.SensorConfig{
				DefaultEntityId: ptr.To("sensor.integration_labelled_bound"),
			}},
		},
	})
	assert.Equal(t, "yes", awaitAvailable(t, "sensor.integration_labelled_bound"))
}

// TestAReadOnlyControlAppearsAndIgnoresCommands: a number bound readOnly is
// still a number in Home Assistant, whose MQTT number requires a
// command_topic, and a value set there never reaches the object.
func TestAReadOnlyControlAppearsAndIgnoresCommands(t *testing.T) {
	h := newHarness(t)
	entity := replicasEntity("number.integration_watched_replicas")
	entity.ReadOnly = true
	h.bind(t, "watched", map[string]kubeassistantv1.BindingEntity{"replicas": entity})
	assert.Equal(t, "1", awaitAvailable(t, "number.integration_watched_replicas"))

	haCallService(t, "number", "set_value", `{"entity_id":"number.integration_watched_replicas","value":2}`)

	// Nothing to wait for when it works; give a wrong write time to land.
	time.Sleep(3 * time.Second)
	state, _ := haGet(t, "number.integration_watched_replicas")
	assert.Equal(t, "1", state, "Home Assistant must show the field, not the refused value")
	assert.Equal(t, int32(1), replicasOf(t, h, "watched"), "a read-only field must not be written")
}

// TestAClusterBindingPublishesAcrossNamespaces: a ClusterDeviceBinding's
// device appears in Home Assistant.
func TestAClusterBindingPublishesAcrossNamespaces(t *testing.T) {
	h := newHarness(t)
	h.createDeployment(t, "fleet")
	require.NoError(t, h.k8s.Create(context.Background(), &kubeassistantv1.ClusterDeviceBinding{
		ObjectMeta: metav1.ObjectMeta{Name: "fleet"},
		Spec: kubeassistantv1.ClusterDeviceBindingSpec{
			Target: kubeassistantv1.ClusterBindingTarget{
				APIVersion: "apps/v1", Kind: "Deployment",
				Selector: metav1.LabelSelector{MatchLabels: map[string]string{"bound": "yes"}},
			},
			Device:   kubeassistantv1.DeviceDetails{Name: "{{ .metadata.namespace }}/{{ .metadata.name }}"},
			Entities: map[string]kubeassistantv1.BindingEntity{"replicas": replicasEntity("number.integration_cluster_fleet_replicas")},
		},
	}))
	assert.Equal(t, "1", awaitAvailable(t, "number.integration_cluster_fleet_replicas"))
}

// TestTheStartupSweepClearsAnOrphan: a retained config carrying our origin
// that no binding accounts for, left by a previous run, is removed from Home
// Assistant when the operator starts.
func TestTheStartupSweepClearsAnOrphan(t *testing.T) {
	const deviceID = "ns_integration_gone_gone"
	orphan, err := json.Marshal(map[string]any{
		"device": map[string]any{"identifiers": []string{"kubeassistant_" + deviceID}, "name": "gone"},
		"origin": map[string]any{"name": hadevice.OriginName},
		"components": map[string]any{"replicas": map[string]any{
			"p":                 "sensor",
			"unique_id":         deviceID + "_replicas",
			"state_topic":       hadevice.StateTopic(deviceID, "replicas"),
			"default_entity_id": "sensor.integration_orphan_replicas",
		}},
	})
	require.NoError(t, err)
	publishRetained(t, "homeassistant/device/"+deviceID+"/config", orphan)
	awaitPresent(t, "sensor.integration_orphan_replicas")

	_, cfg, _ := apiServer(t)
	startOperator(t, cfg, brokerURL(t), "--sweep-allow-empty")

	awaitGone(t, "sensor.integration_orphan_replicas")
}

// TestEntitiesSurviveAHomeAssistantRestart: Home Assistant rebuilds them from
// the retained configs and states.
func TestEntitiesSurviveAHomeAssistantRestart(t *testing.T) {
	h := newHarness(t)
	h.bind(t, "restarted", map[string]kubeassistantv1.BindingEntity{
		"replicas": replicasEntity("number.integration_restarted_replicas"),
	})
	awaitAvailable(t, "number.integration_restarted_replicas")

	restartHomeAssistant(t)

	assert.Equal(t, "1", awaitAvailable(t, "number.integration_restarted_replicas"))
}

// TestABrokerRestartIsRepublished: a broker restarted without persistence
// has forgotten every retained config and state; the operator's reconnect
// puts them back, so a Home Assistant starting afterwards still finds them.
func TestABrokerRestartIsRepublished(t *testing.T) {
	_, cfg, k8s := apiServer(t)
	startOperator(t, cfg, brokerURL(t))
	h := newNamespacedHarness(t, k8s)
	h.bind(t, "forgotten", map[string]kubeassistantv1.BindingEntity{
		"replicas": replicasEntity("number.integration_forgotten_replicas"),
	})
	awaitAvailable(t, "number.integration_forgotten_replicas")
	const deviceID = "ns_integration_forgotten_forgotten"

	restartBroker(t)

	assert.NotEmpty(t, awaitRetainedOnBroker(t, "homeassistant/device/"+deviceID+"/config"))
	assert.Equal(t, "1", awaitRetainedOnBroker(t, hadevice.StateTopic(deviceID, "replicas")))
	assert.Equal(t, "online", awaitRetainedOnBroker(t, hadevice.AvailabilityTopic(deviceID)))
	assert.Equal(t, "online", awaitRetainedOnBroker(t, hadevice.OperatorAvailabilityTopic))
	assert.Equal(t, "1", awaitAvailable(t, "number.integration_forgotten_replicas"))
}

func awaitState(t *testing.T, entityID, want string) {
	t.Helper()
	require.Eventually(t, func() bool {
		state, _ := haGet(t, entityID)
		return state == want
	}, 30*time.Second, 500*time.Millisecond, "%s never reached %q", entityID, want)
}

func awaitPresent(t *testing.T, entityID string) {
	t.Helper()
	require.Eventually(t, func() bool {
		_, found := haGet(t, entityID)
		return found
	}, 60*time.Second, time.Second, "Home Assistant never created %s", entityID)
}

func replicasOf(t *testing.T, h *harness, name string) int32 {
	t.Helper()
	deployment := deploymentOf(t, h, name)
	return *deployment.Spec.Replicas
}

// mqttClient connects a client of the test's own to the broker.
func mqttClient(t *testing.T) *hamqtt.Client {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c := hamqtt.NewClient(hamqtt.WithBroker(brokerURL(t)), hamqtt.WithClientID("integration-"+t.Name()))
	require.NoError(t, c.Connect(ctx, nil))
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = c.Close(ctx)
	})
	return c
}

func publishRetained(t *testing.T, topic string, payload []byte) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	require.NoError(t, mqttClient(t).Publish(ctx, topic, payload, 1, true))
}

// awaitRetainedOnBroker waits for a retained message on topic, read by a
// fresh subscription, and returns its payload.
func awaitRetainedOnBroker(t *testing.T, topic string) string {
	t.Helper()
	var payload string
	require.Eventually(t, func() bool {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		c := hamqtt.NewClient(hamqtt.WithBroker(brokerURL(t)), hamqtt.WithClientID("integration-reader"))
		if err := c.Connect(ctx, nil); err != nil {
			return false
		}
		defer func() { _ = c.Close(ctx) }()
		got := make(chan string, 1)
		if _, err := c.Subscribe(ctx, topic, func(m hamqtt.Message) error {
			if len(m.Payload) > 0 {
				select {
				case got <- string(m.Payload):
				default:
				}
			}
			return nil
		}); err != nil {
			return false
		}
		select {
		case payload = <-got:
			return true
		case <-time.After(time.Second):
			return false
		}
	}, 60*time.Second, time.Second, "nothing retained on %s", topic)
	return payload
}

// restartBroker kills mosquitto inside its container; hack/integration.sh
// runs it in a loop, so it comes back on the same address with nothing
// retained.
func restartBroker(t *testing.T) {
	t.Helper()
	runtime, name := os.Getenv("KUBEASSISTANT_TEST_RUNTIME"), os.Getenv("KUBEASSISTANT_TEST_MQTT_CONTAINER")
	require.NotEmpty(t, runtime, "hack/integration.sh writes KUBEASSISTANT_TEST_RUNTIME")
	require.NotEmpty(t, name, "hack/integration.sh writes KUBEASSISTANT_TEST_MQTT_CONTAINER")
	out, err := exec.Command(runtime, "exec", name, "pkill", "mosquitto").CombinedOutput()
	require.NoError(t, err, "%s", out)
}

// restartHomeAssistant calls homeassistant.restart and waits for the API to
// go away and come back. The run's token survives: its refresh token is in
// /config/.storage.
func restartHomeAssistant(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	err := do(ctx, http.MethodPost, haURL(t)+"/api/services/homeassistant/restart", haToken(t),
		"application/json", strings.NewReader("{}"), &json.RawMessage{})
	// The answer may be cut off by the restart itself.
	if err != nil && !isConnectionError(err) {
		require.NoError(t, err)
	}
	require.Eventually(t, func() bool { return !apiAnswers(t) }, 60*time.Second, 200*time.Millisecond,
		"Home Assistant never went down")
	require.Eventually(t, func() bool { return apiAnswers(t) }, 180*time.Second, time.Second,
		"Home Assistant never came back")
}

func apiAnswers(t *testing.T) bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var message json.RawMessage
	return do(ctx, http.MethodGet, haURL(t)+"/api/", haToken(t), "", nil, &message) == nil
}

func isConnectionError(err error) bool {
	var urlErr interface{ Timeout() bool }
	return errors.As(err, &urlErr) || strings.Contains(err.Error(), "EOF") ||
		strings.Contains(err.Error(), "connection reset") || strings.Contains(err.Error(), "502")
}
