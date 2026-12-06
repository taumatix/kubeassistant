//go:build integration

// Package integration exercises kubeassistant against a real Home Assistant
// and a real MQTT broker. The Kubernetes side is envtest.
//
// Run with make test-integration, which starts both under Docker or Apple
// container (hack/integration.sh), runs this suite, and removes them. TestMain
// onboards the fresh Home Assistant itself; see onboard.
package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	ctrlconfig "sigs.k8s.io/controller-runtime/pkg/config"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	hamqtt "github.com/taumatix/homeassistant-go/mqtt"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/config"
	"github.com/taumatix/kubeassistant/internal/controller"
	"github.com/taumatix/kubeassistant/internal/hadevice"
	"github.com/taumatix/kubeassistant/internal/hagobroker"
)

// Environment, written by hack/integration.sh up.
const (
	// envHAToken skips onboarding, for a Home Assistant onboarded already.
	envHAToken   = "KUBEASSISTANT_TEST_HA_TOKEN"
	envHAURL     = "KUBEASSISTANT_TEST_HA_URL"
	envBrokerURL = "KUBEASSISTANT_TEST_BROKER_URL"
	// envHABrokerHost is the broker's address as Home Assistant reaches it,
	// on the container network rather than through the host.
	envHABrokerHost = "KUBEASSISTANT_TEST_HA_BROKER_HOST"
)

// token is this run's Home Assistant access token. It is kept in memory and
// never logged.
var token string

func TestMain(m *testing.M) {
	ctrl.SetLogger(zap.New(zap.WriteTo(os.Stderr)))
	token = os.Getenv(envHAToken)
	if token == "" {
		brokerHost := os.Getenv(envHABrokerHost)
		if brokerHost == "" {
			fmt.Fprintf(os.Stderr, "%s or %s must be set; run make test-integration\n", envHAToken, envHABrokerHost)
			os.Exit(1)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		var err error
		token, err = onboard(ctx, haURLFromEnv(), brokerHost)
		cancel()
		if err != nil {
			fmt.Fprintln(os.Stderr, "onboarding Home Assistant:", err)
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}

func haURLFromEnv() string {
	if url := os.Getenv(envHAURL); url != "" {
		return url
	}
	return "http://localhost:18123"
}

func haURL(t *testing.T) string {
	t.Helper()
	return haURLFromEnv()
}

func brokerURL(t *testing.T) string {
	t.Helper()
	if url := os.Getenv(envBrokerURL); url != "" {
		return url
	}
	return "tcp://localhost:11883"
}

func haToken(t *testing.T) string {
	t.Helper()
	require.NotEmpty(t, token, "TestMain sets the token")
	return token
}

// haGet reads an entity's state through the Home Assistant REST API, which is
// the independent observer for this suite: asserting through our own MQTT code
// would only prove self-consistency.
func haGet(t *testing.T, entityID string) (state string, found bool) {
	t.Helper()
	request, err := http.NewRequest(http.MethodGet,
		haURL(t)+"/api/states/"+url.PathEscape(entityID), nil)
	require.NoError(t, err)
	request.Header.Set("Authorization", "Bearer "+haToken(t))

	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer func() { _ = response.Body.Close() }()

	if response.StatusCode == http.StatusNotFound {
		return "", false
	}
	require.Equal(t, http.StatusOK, response.StatusCode)

	var payload struct {
		State string `json:"state"`
	}
	require.NoError(t, json.NewDecoder(response.Body).Decode(&payload))
	return payload.State, true
}

// haCallService invokes a Home Assistant service with a JSON body, standing in
// for a user pressing a control in the Home Assistant UI.
func haCallService(t *testing.T, domain, service, body string) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost,
		fmt.Sprintf("%s/api/services/%s/%s", haURL(t), domain, service), strings.NewReader(body))
	require.NoError(t, err)
	request.Header.Set("Authorization", "Bearer "+haToken(t))
	request.Header.Set("Content-Type", "application/json")

	response, err := http.DefaultClient.Do(request)
	require.NoError(t, err)
	defer func() { _ = response.Body.Close() }()
	require.Equal(t, http.StatusOK, response.StatusCode)
}

// awaitAvailable waits until Home Assistant has the entity and it is not
// unavailable. Home Assistant drops a service call to an unavailable entity
// without publishing anything, which failed every command test of the first
// run.
func awaitAvailable(t *testing.T, entityID string) string {
	t.Helper()
	var state string
	require.Eventually(t, func() bool {
		var found bool
		state, found = haGet(t, entityID)
		return found && state != "unavailable"
	}, 60*time.Second, time.Second, "Home Assistant never made %s available", entityID)
	return state
}

// harness is an API server with a namespace for the test's objects, and an
// operator watching it.
type harness struct {
	k8s       client.Client
	namespace string
}

// apiServer starts envtest with kubeassistant's CRDs installed.
func apiServer(t *testing.T) (*envtest.Environment, *rest.Config, client.Client) {
	t.Helper()
	testEnv := &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "config", "crd", "bases")},
		CRDs:                  []*apiextensionsv1.CustomResourceDefinition{thermostatCRD()},
		ErrorIfCRDPathMissing: true,
	}
	cfg, err := testEnv.Start()
	require.NoError(t, err)
	t.Cleanup(func() { _ = testEnv.Stop() })

	scheme := runtime.NewScheme()
	require.NoError(t, clientgoscheme.AddToScheme(scheme))
	require.NoError(t, kubeassistantv1.AddToScheme(scheme))
	k8s, err := client.New(cfg, client.Options{Scheme: scheme})
	require.NoError(t, err)
	return testEnv, cfg, k8s
}

// newNamespacedHarness creates the namespace the test's objects go in.
func newNamespacedHarness(t *testing.T, k8s client.Client) *harness {
	t.Helper()
	namespace := "integration"
	require.NoError(t, k8s.Create(context.Background(), &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{Name: namespace},
	}))
	return &harness{k8s: k8s, namespace: namespace}
}

// newHarness runs the operator in process, wired as cmd/kubeassistant wires
// it less the Last Will, against envtest and the broker.
func newHarness(t *testing.T) *harness {
	t.Helper()
	_, cfg, k8s := apiServer(t)
	scheme := k8s.Scheme()

	ctx, cancel := context.WithCancel(context.Background())
	defaults := config.Defaults()
	mqttClient := hamqtt.NewClient(
		hamqtt.WithBroker(brokerURL(t)),
		hamqtt.WithClientID("kubeassistant-integration"),
		hamqtt.WithDiscoveryPrefix(defaults.DiscoveryPrefix),
	)
	require.NoError(t, mqttClient.Connect(ctx, nil))
	broker, err := hagobroker.Connect(ctx, mqttClient, hagobroker.Options{
		BrokerURL: brokerURL(t),
		ClientID:  "kubeassistant-integration",
	})
	require.NoError(t, err)
	publisher := hadevice.NewPublisher(broker, defaults.DiscoveryPrefix)
	require.NoError(t, publisher.ReportOperatorAvailability(ctx, true))

	mgr, err := ctrl.NewManager(cfg, ctrl.Options{
		Scheme:                 scheme,
		Metrics:                metricsserver.Options{BindAddress: "0"},
		HealthProbeBindAddress: "0",
		// Each test runs its own manager in one process.
		Controller: ctrlconfig.Controller{SkipNameValidation: ptr.To(true)},
	})
	require.NoError(t, err)
	require.NoError(t, controller.Setup(mgr, controller.Options{
		Publisher: publisher,
		Broker:    broker,
		Published: controller.NewDeviceSet(),
	}))
	done := make(chan error, 1)
	go func() { done <- mgr.Start(ctx) }()

	// Cleanups run last in, first out: stop the manager, then close the
	// read connection, then the publishing client.
	t.Cleanup(func() {
		shutdown, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_ = mqttClient.Close(shutdown)
	})
	t.Cleanup(func() {
		shutdown, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		_ = broker.Close(shutdown)
	})
	t.Cleanup(func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("manager: %v", err)
		}
	})

	return newNamespacedHarness(t, k8s)
}

// createDeployment creates a Deployment labelled bound=yes with one replica.
func (h *harness) createDeployment(t *testing.T, name string) {
	t.Helper()
	require.NoError(t, h.k8s.Create(context.Background(), &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{Namespace: h.namespace, Name: name, Labels: map[string]string{"bound": "yes"}},
		Spec: appsv1.DeploymentSpec{
			Replicas: ptr.To[int32](1),
			Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"app": name}},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: map[string]string{"app": name}},
				Spec:       corev1.PodSpec{Containers: []corev1.Container{{Name: "app", Image: "example.invalid/app:1"}}},
			},
		},
	}))
}

func deploymentOf(t *testing.T, h *harness, name string) *appsv1.Deployment {
	t.Helper()
	deployment := &appsv1.Deployment{}
	require.NoError(t, h.k8s.Get(context.Background(), client.ObjectKey{Namespace: h.namespace, Name: name}, deployment))
	return deployment
}

// bind creates a Deployment and a binding publishing it. Each entity names
// its Home Assistant entity id through defaultEntityId: Home Assistant builds
// the id from names otherwise, and the test would have to guess it.
func (h *harness) bind(t *testing.T, name string, entities map[string]kubeassistantv1.BindingEntity) *kubeassistantv1.DeviceBinding {
	t.Helper()
	ctx := context.Background()
	h.createDeployment(t, name)
	binding := &kubeassistantv1.DeviceBinding{
		ObjectMeta: metav1.ObjectMeta{Namespace: h.namespace, Name: name},
		Spec: kubeassistantv1.DeviceBindingSpec{
			Target: kubeassistantv1.BindingTarget{
				APIVersion: "apps/v1",
				Kind:       "Deployment",
				Selector:   metav1.LabelSelector{MatchLabels: map[string]string{"bound": "yes"}},
			},
			Device:   kubeassistantv1.DeviceDetails{Name: "{{ .metadata.name }}", Manufacturer: "Kubernetes"},
			Entities: entities,
		},
	}
	require.NoError(t, h.k8s.Create(ctx, binding))
	return binding
}

func replicasEntity(entityID string) kubeassistantv1.BindingEntity {
	max := 3.0
	return kubeassistantv1.BindingEntity{
		Platform: kubeassistantv1.PlatformNumber,
		Path:     ".spec.replicas",
		Options: &kubeassistantv1.DomainConfig{Number: &kubeassistantv1.NumberConfig{
			Max: &max, DefaultEntityId: ptr.To(entityID),
		}},
	}
}

// TestABoundDeploymentAppearsInHomeAssistant is the publish path end to end:
// an existing Deployment becomes a real entity in a real Home Assistant.
func TestABoundDeploymentAppearsInHomeAssistant(t *testing.T) {
	h := newHarness(t)
	h.bind(t, "appears", map[string]kubeassistantv1.BindingEntity{
		"replicas": replicasEntity("number.integration_appears_replicas"),
	})

	state := awaitAvailable(t, "number.integration_appears_replicas")
	assert.Equal(t, "1", state)
}

// TestHomeAssistantSetsReplicas is the command path and the ownership model
// under real conditions: setting the number in Home Assistant scales the
// Deployment, and the field moves to the home-assistant manager.
func TestHomeAssistantSetsReplicas(t *testing.T) {
	h := newHarness(t)
	h.bind(t, "scaled", map[string]kubeassistantv1.BindingEntity{
		"replicas": replicasEntity("number.integration_scaled_replicas"),
	})
	awaitAvailable(t, "number.integration_scaled_replicas")

	haCallService(t, "number", "set_value",
		`{"entity_id":"number.integration_scaled_replicas","value":2}`)

	key := client.ObjectKey{Namespace: h.namespace, Name: "scaled"}
	deployment := &appsv1.Deployment{}
	require.Eventually(t, func() bool {
		require.NoError(t, h.k8s.Get(context.Background(), key, deployment))
		return *deployment.Spec.Replicas == 2
	}, 30*time.Second, 500*time.Millisecond, "a Home Assistant action must land in spec.replicas")

	var owner string
	for _, entry := range deployment.ManagedFields {
		if entry.FieldsV1 != nil && strings.Contains(entry.FieldsV1.GetRawString(), `"f:replicas"`) {
			owner = entry.Manager
		}
	}
	assert.Equal(t, controller.ManagerHomeAssistant, owner)
}

// TestRemovingAnEntityRemovesItInHomeAssistant verifies the two-publish
// removal protocol against Home Assistant, the only place it can be: our own
// tests can only assert that we send what the documentation describes.
func TestRemovingAnEntityRemovesItInHomeAssistant(t *testing.T) {
	h := newHarness(t)
	binding := h.bind(t, "retract", map[string]kubeassistantv1.BindingEntity{
		"replicas": replicasEntity("number.integration_retract_replicas"),
		"paused": {
			Platform: kubeassistantv1.PlatformSwitch,
			Path:     ".spec.paused",
			Options: &kubeassistantv1.DomainConfig{Switch: &kubeassistantv1.SwitchConfig{
				DefaultEntityId: ptr.To("switch.integration_retract_paused"),
			}},
		},
	})
	awaitAvailable(t, "switch.integration_retract_paused")

	current := &kubeassistantv1.DeviceBinding{}
	require.NoError(t, h.k8s.Get(context.Background(), client.ObjectKeyFromObject(binding), current))
	delete(current.Spec.Entities, "paused")
	require.NoError(t, h.k8s.Update(context.Background(), current))

	assert.Eventually(t, func() bool {
		_, found := haGet(t, "switch.integration_retract_paused")
		return !found
	}, 60*time.Second, time.Second, "the removed entity must disappear from Home Assistant")
	state, found := haGet(t, "number.integration_retract_replicas")
	assert.True(t, found, "removing one entity must not remove its siblings")
	assert.Equal(t, "1", state, "the sibling must stay available with its state")
}

// TestReplacingTheOnlyEntity covers a device losing its last entity. A
// binding cannot have none (entities has MinProperties=1), so the last one
// goes only by being replaced: the two-publish removal then carries no
// survivor but the newcomer.
func TestReplacingTheOnlyEntity(t *testing.T) {
	h := newHarness(t)
	binding := h.bind(t, "renamed", map[string]kubeassistantv1.BindingEntity{
		"replicas": replicasEntity("number.integration_renamed_replicas"),
	})
	awaitAvailable(t, "number.integration_renamed_replicas")

	current := &kubeassistantv1.DeviceBinding{}
	require.NoError(t, h.k8s.Get(context.Background(), client.ObjectKeyFromObject(binding), current))
	current.Spec.Entities = map[string]kubeassistantv1.BindingEntity{
		"scale": replicasEntity("number.integration_renamed_scale"),
	}
	require.NoError(t, h.k8s.Update(context.Background(), current))

	assert.Equal(t, "1", awaitAvailable(t, "number.integration_renamed_scale"))
	awaitGone(t, "number.integration_renamed_replicas")
}

// TestDeletingTheBindingRemovesTheDevice is whole-device removal: an empty
// retained config on the device's discovery topic.
func TestDeletingTheBindingRemovesTheDevice(t *testing.T) {
	h := newHarness(t)
	binding := h.bind(t, "deleted", map[string]kubeassistantv1.BindingEntity{
		"replicas": replicasEntity("number.integration_deleted_replicas"),
	})
	awaitAvailable(t, "number.integration_deleted_replicas")

	require.NoError(t, h.k8s.Delete(context.Background(), binding))

	awaitGone(t, "number.integration_deleted_replicas")
}

// TestATargetThatStopsMatchingIsRemoved: relabelling the Deployment out of
// the selector retracts its device.
func TestATargetThatStopsMatchingIsRemoved(t *testing.T) {
	h := newHarness(t)
	h.bind(t, "unlabelled", map[string]kubeassistantv1.BindingEntity{
		"replicas": replicasEntity("number.integration_unlabelled_replicas"),
	})
	awaitAvailable(t, "number.integration_unlabelled_replicas")

	deployment := &appsv1.Deployment{}
	key := client.ObjectKey{Namespace: h.namespace, Name: "unlabelled"}
	require.NoError(t, h.k8s.Get(context.Background(), key, deployment))
	deployment.Labels = map[string]string{"bound": "no"}
	require.NoError(t, h.k8s.Update(context.Background(), deployment))

	awaitGone(t, "number.integration_unlabelled_replicas")
}

// awaitGone waits until Home Assistant no longer has the entity at all, as
// opposed to having it unavailable.
func awaitGone(t *testing.T, entityID string) {
	t.Helper()
	require.Eventually(t, func() bool {
		_, found := haGet(t, entityID)
		return !found
	}, 60*time.Second, time.Second, "Home Assistant still has %s", entityID)
}
