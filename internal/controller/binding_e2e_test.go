package controller

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	eventsv1 "k8s.io/api/events/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/rest"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/config"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/taumatix/homeassistant-go/mqtt/mqtttest"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/hadevice"
)

// These tests run the operator as cmd/kubeassistant wires it -- the same
// Setup, a real manager, a real API server and a real MQTT broker -- and
// observe it from the outside: retained messages on the broker and objects
// in the API server.

const eventually = 15 * time.Second

// startOperator runs the operator as the suite's admin against a fresh broker
// until the test ends.
func startOperator(t *testing.T) *mqtttest.Broker {
	t.Helper()
	server, _ := startOperatorAs(t, cfg)
	return server
}

// startOperatorWith is startOperator with a Resync wired in.
func startOperatorWith(t *testing.T, resync *Resync) *mqtttest.Broker {
	t.Helper()
	server, _ := runOperator(t, cfg, resync)
	return server
}

// startOperatorAs runs the operator with identity's credentials, and returns
// its target watches so a test can see which informers run.
func startOperatorAs(t *testing.T, identity *rest.Config) (*mqtttest.Broker, *TargetWatches) {
	t.Helper()
	return runOperator(t, identity, nil)
}

func runOperator(t *testing.T, identity *rest.Config, resync *Resync) (*mqtttest.Broker, *TargetWatches) {
	t.Helper()
	server := mqtttest.New(t)
	broker := connectBroker(t, server)

	mgr, err := ctrl.NewManager(identity, ctrl.Options{
		Scheme:                 k8sClient.Scheme(),
		Metrics:                metricsserver.Options{BindAddress: "0"},
		HealthProbeBindAddress: "0",
		// Every test starts its own manager, each with a "binding" controller.
		Controller: config.Controller{SkipNameValidation: ptr.To(true)},
	})
	require.NoError(t, err)
	reconciler, err := setup(mgr, Options{
		Publisher: hadevice.NewPublisher(broker, testDiscoveryPrefix),
		Broker:    broker,
		Published: NewDeviceSet(),
		Resync:    resync,
	})
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- mgr.Start(ctx) }()
	t.Cleanup(func() {
		cancel()
		require.NoError(t, <-done)
	})
	return server, reconciler.Watches.(*TargetWatches)
}

func createDeployment(t *testing.T, namespace, name string, labels map[string]string, replicas int32) *appsv1.Deployment {
	t.Helper()
	deployment := &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name, Labels: labels},
		Spec: appsv1.DeploymentSpec{
			Replicas: ptr.To(replicas),
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": name}},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": name}},
				Spec: corev1.PodSpec{Containers: []corev1.Container{
					{Name: "app", Image: "example.invalid/app:1"},
				}},
			},
		},
	}
	require.NoError(t, k8sClient.Create(context.Background(), deployment))
	return deployment
}

func replicasEntities() map[string]kubeassistantv1.BindingEntity {
	return map[string]kubeassistantv1.BindingEntity{
		"replicas": {
			Platform:        kubeassistantv1.PlatformNumber,
			ComponentConfig: kubeassistantv1.ComponentConfig{Name: "Replicas"},
			Path:            ".spec.replicas",
		},
		"ready": {Platform: kubeassistantv1.PlatformSensor, Path: ".status.readyReplicas"},
	}
}

func configTopic(deviceID string) string {
	return testDiscoveryPrefix + "/device/" + deviceID + "/config"
}

// awaitRetained waits for a retained payload on topic and returns it.
func awaitRetained(t *testing.T, server *mqtttest.Broker, topic string) string {
	t.Helper()
	var payload string
	require.Eventually(t, func() bool {
		var ok bool
		payload, ok = server.Retained(topic)
		return ok
	}, eventually, 20*time.Millisecond, "nothing retained on %s", topic)
	return payload
}

func awaitRetainedPayload(t *testing.T, server *mqtttest.Broker, topic, want string) {
	t.Helper()
	require.Eventually(t, func() bool {
		payload, _ := server.Retained(topic)
		return payload == want
	}, eventually, 20*time.Millisecond, "%s never held %q", topic, want)
}

func awaitCleared(t *testing.T, server *mqtttest.Broker, topic string) {
	t.Helper()
	require.Eventually(t, func() bool {
		_, ok := server.Retained(topic)
		return !ok
	}, eventually, 20*time.Millisecond, "%s is still retained", topic)
}

func decodeConfig(t *testing.T, payload string) map[string]any {
	t.Helper()
	var config map[string]any
	require.NoError(t, json.Unmarshal([]byte(payload), &config))
	return config
}

func TestABoundDeploymentIsPublishedCommandedAndRetracted(t *testing.T) {
	ctx := context.Background()
	server := startOperator(t)
	ns := newNamespace(t)
	createDeployment(t, ns, "jellyfin", map[string]string{"tier": "media"}, 1)
	b := replicasBinding(ns, "media", replicasEntities())
	b.Spec.Device.Manufacturer = "Kubernetes"
	b.Spec.Device.Model = "{{ .kind }}"
	require.NoError(t, k8sClient.Create(ctx, b))
	deviceID := "ns_" + ns + "_media_jellyfin"

	// The discovery config, as Home Assistant reads it.
	config := decodeConfig(t, awaitRetained(t, server, configTopic(deviceID)))
	assert.Equal(t, map[string]any{
		"identifiers":  []any{"kubeassistant_" + deviceID},
		"name":         "jellyfin",
		"manufacturer": "Kubernetes",
		"model":        "Deployment",
	}, config["device"])
	replicas := config["components"].(map[string]any)["replicas"].(map[string]any)
	assert.Equal(t, "number", replicas["p"])
	assert.Equal(t, "Replicas", replicas["name"])
	assert.Equal(t, "kubeassistant/"+deviceID+"/replicas/set", replicas["command_topic"])
	assert.Equal(t, "kubeassistant/"+deviceID+"/replicas/state", replicas["state_topic"])
	ready := config["components"].(map[string]any)["ready"].(map[string]any)
	assert.NotContains(t, ready, "command_topic")

	// State, retained; an absent field publishes nothing.
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/replicas/state", "1")
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/availability", "online")
	_, readyPublished := server.Retained("kubeassistant/" + deviceID + "/ready/state")
	assert.False(t, readyPublished, "envtest runs no deployment controller, so readyReplicas is absent")

	// The binding records what it published.
	require.Eventually(t, func() bool {
		current := &kubeassistantv1.DeviceBinding{}
		require.NoError(t, k8sClient.Get(ctx, client.ObjectKeyFromObject(b), current))
		return len(current.Status.Devices) == 1
	}, eventually, 50*time.Millisecond)
	current := &kubeassistantv1.DeviceBinding{}
	require.NoError(t, k8sClient.Get(ctx, client.ObjectKeyFromObject(b), current))
	assert.Equal(t, []kubeassistantv1.BoundDevice{{
		DeviceID: deviceID,
		Target:   kubeassistantv1.BoundObject{Namespace: ns, Name: "jellyfin"},
	}}, current.Status.Devices)
	assert.Equal(t, metav1.ConditionTrue, conditionStatus(current.Status.Conditions, kubeassistantv1.ConditionReady))
	assert.Equal(t, metav1.ConditionTrue, conditionStatus(current.Status.Conditions, kubeassistantv1.ConditionTargetWatched))
	assert.Contains(t, current.Finalizers, kubeassistantv1.BindingFinalizer)

	// A command from Home Assistant lands in spec, owned by home-assistant,
	// and the new value comes back as state.
	server.Publish(t, "kubeassistant/"+deviceID+"/replicas/set", "2", false)
	deployment := &appsv1.Deployment{}
	require.Eventually(t, func() bool {
		require.NoError(t, k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: "jellyfin"}, deployment))
		return *deployment.Spec.Replicas == 2
	}, eventually, 50*time.Millisecond, "the command never reached spec.replicas")
	assert.Equal(t, ManagerHomeAssistant, managerOf(t, deployment, "f:spec", "f:replicas"))
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/replicas/state", "2")

	// Relabelled out of the selector: the device is retracted.
	deployment.Labels = map[string]string{"tier": "other"}
	require.NoError(t, k8sClient.Update(ctx, deployment))
	awaitCleared(t, server, configTopic(deviceID))
	awaitCleared(t, server, "kubeassistant/"+deviceID+"/replicas/state")
	require.Eventually(t, func() bool {
		require.NoError(t, k8sClient.Get(ctx, client.ObjectKeyFromObject(b), current))
		return len(current.Status.Devices) == 0
	}, eventually, 50*time.Millisecond)

	// Back in, then the binding deleted: the finalizer retracts it.
	deployment.Labels = map[string]string{"tier": "media"}
	require.NoError(t, k8sClient.Update(ctx, deployment))
	awaitRetained(t, server, configTopic(deviceID))
	require.Eventually(t, func() bool {
		require.NoError(t, k8sClient.Get(ctx, client.ObjectKeyFromObject(b), current))
		return len(current.Status.Devices) == 1
	}, eventually, 50*time.Millisecond)

	require.NoError(t, k8sClient.Delete(ctx, b))
	awaitCleared(t, server, configTopic(deviceID))
	awaitCleared(t, server, "kubeassistant/"+deviceID+"/availability")
	require.Eventually(t, func() bool {
		return apierrors.IsNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(b), current))
	}, eventually, 50*time.Millisecond, "the finalizer was never released")
}

func TestARefusedCommandIsAnEventAndNoWrite(t *testing.T) {
	ctx := context.Background()
	server := startOperator(t)
	ns := newNamespace(t)
	createDeployment(t, ns, "jellyfin", map[string]string{"tier": "media"}, 1)
	b := replicasBinding(ns, "media", replicasEntities())
	require.NoError(t, k8sClient.Create(ctx, b))
	deviceID := "ns_" + ns + "_media_jellyfin"
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/replicas/state", "1")

	server.Publish(t, "kubeassistant/"+deviceID+"/replicas/set", "2.5", false)

	var refused eventsv1.Event
	require.Eventually(t, func() bool {
		list := &eventsv1.EventList{}
		require.NoError(t, k8sClient.List(ctx, list, client.InNamespace(ns)))
		for _, event := range list.Items {
			if event.Reason == ReasonCommandRefused && event.Regarding.Name == "media" {
				refused = event
				return true
			}
		}
		return false
	}, eventually, 50*time.Millisecond, "no CommandRefused event on the binding")
	assert.Equal(t, corev1.EventTypeWarning, refused.Type)
	assert.Equal(t, "DeviceBinding", refused.Regarding.Kind)
	assert.Contains(t, refused.Note, `"2.5" is not an integer`)

	deployment := &appsv1.Deployment{}
	require.NoError(t, k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: "jellyfin"}, deployment))
	assert.Equal(t, int32(1), *deployment.Spec.Replicas)
	assert.NotEqual(t, ManagerHomeAssistant, managerOf(t, deployment, "f:spec", "f:replicas"))
}

func TestAClusterBindingSelectsNamespacesByLabel(t *testing.T) {
	ctx := context.Background()
	server, watches := startOperatorAs(t, cfg)
	selected := newNamespace(t)
	other := selected + "-other"
	labelNamespace(t, selected, map[string]string{"media": "yes"})
	require.NoError(t, k8sClient.Create(ctx, &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: other}}))
	createDeployment(t, selected, "jellyfin", map[string]string{"tier": "media"}, 1)
	createDeployment(t, other, "plex", map[string]string{"tier": "media"}, 1)

	name := "media-" + selected
	b := &kubeassistantv1.ClusterDeviceBinding{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Spec: kubeassistantv1.ClusterDeviceBindingSpec{
			Target: kubeassistantv1.ClusterBindingTarget{
				APIVersion:        "apps/v1",
				Kind:              "Deployment",
				Selector:          metav1.LabelSelector{MatchLabels: map[string]string{"tier": "media"}},
				NamespaceSelector: &metav1.LabelSelector{MatchLabels: map[string]string{"media": "yes"}},
			},
			Device:   kubeassistantv1.DeviceDetails{Name: "{{ .metadata.namespace }}/{{ .metadata.name }}"},
			Entities: replicasEntities(),
		},
	}
	require.NoError(t, k8sClient.Create(ctx, b))
	t.Cleanup(func() {
		require.NoError(t, client.IgnoreNotFound(k8sClient.Delete(ctx, b)))
		awaitCleared(t, server, configTopic("cluster_"+name+"_"+selected+"_jellyfin"))
	})

	selectedID := "cluster_" + name + "_" + selected + "_jellyfin"
	config := decodeConfig(t, awaitRetained(t, server, configTopic(selectedID)))
	assert.Equal(t, selected+"/jellyfin", config["device"].(map[string]any)["name"])
	assert.Contains(t, watches.running(), watchScope{GVK: deploymentKind},
		"a cluster binding watches its kind across the cluster")
	awaitRetainedPayload(t, server, "kubeassistant/"+selectedID+"/replicas/state", "1")

	_, published := server.Retained(configTopic("cluster_" + name + "_" + other + "_plex"))
	assert.False(t, published, "a namespace the selector does not match is not published")

	// Labelling the other namespace brings its deployment in.
	labelNamespace(t, other, map[string]string{"media": "yes"})
	awaitRetained(t, server, configTopic("cluster_"+name+"_"+other+"_plex"))

	// A command reaches a deployment through a cluster binding too.
	server.Publish(t, "kubeassistant/"+selectedID+"/replicas/set", "0", false)
	require.Eventually(t, func() bool {
		deployment := &appsv1.Deployment{}
		require.NoError(t, k8sClient.Get(ctx, client.ObjectKey{Namespace: selected, Name: "jellyfin"}, deployment))
		return *deployment.Spec.Replicas == 0
	}, eventually, 50*time.Millisecond)
}

func labelNamespace(t *testing.T, name string, labels map[string]string) {
	t.Helper()
	ns := &corev1.Namespace{}
	require.NoError(t, k8sClient.Get(context.Background(), client.ObjectKey{Name: name}, ns))
	ns.Labels = labels
	require.NoError(t, k8sClient.Update(context.Background(), ns))
}

func conditionStatus(conditions []metav1.Condition, conditionType string) metav1.ConditionStatus {
	for _, c := range conditions {
		if c.Type == conditionType {
			return c.Status
		}
	}
	return ""
}

// managerOf returns the field manager that owns a field, read from the API
// server's own managedFields record.
func managerOf(t *testing.T, object client.Object, path ...string) string {
	t.Helper()
	for _, entry := range object.GetManagedFields() {
		if entry.Subresource != "" || entry.FieldsV1 == nil {
			continue
		}
		var fields map[string]any
		require.NoError(t, json.Unmarshal(entry.FieldsV1.GetRawBytes(), &fields))
		current := fields
		found := true
		for _, key := range path {
			next, ok := current[key].(map[string]any)
			if !ok {
				found = false
				break
			}
			current = next
		}
		if found {
			return entry.Manager
		}
	}
	return ""
}
