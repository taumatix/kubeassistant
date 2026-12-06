package controller

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	eventsv1 "k8s.io/api/events/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/taumatix/homeassistant-go/mqtt/mqtttest"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/fieldschema"
)

// These tests install a CRD of their own, because the cases that matter --
// a number field holding a whole number, an int-or-string, a field the
// object does not set -- are about the published schema, and no built-in
// kind has all of them.

var thermostatGVK = schema.GroupVersionKind{Group: "e2e.kubeassistant.test", Version: "v1", Kind: "Thermostat"}

var installThermostats sync.Once

// installThermostatCRD installs the Thermostat CRD once for the suite and
// waits until the API server publishes its schema, which happens a moment
// after the CRD is established.
func installThermostatCRD(t *testing.T) {
	t.Helper()
	installThermostats.Do(func() {
		number := apiextensionsv1.JSONSchemaProps{Type: "number"}
		crd := &apiextensionsv1.CustomResourceDefinition{
			ObjectMeta: metav1.ObjectMeta{Name: "thermostats." + thermostatGVK.Group},
			Spec: apiextensionsv1.CustomResourceDefinitionSpec{
				Group: thermostatGVK.Group,
				Scope: apiextensionsv1.NamespaceScoped,
				Names: apiextensionsv1.CustomResourceDefinitionNames{
					Plural: "thermostats", Singular: "thermostat", Kind: "Thermostat", ListKind: "ThermostatList",
				},
				Versions: []apiextensionsv1.CustomResourceDefinitionVersion{{
					Name: thermostatGVK.Version, Served: true, Storage: true,
					Schema: &apiextensionsv1.CustomResourceValidation{OpenAPIV3Schema: &apiextensionsv1.JSONSchemaProps{
						Type: "object",
						Properties: map[string]apiextensionsv1.JSONSchemaProps{
							"spec": {
								Type: "object",
								Properties: map[string]apiextensionsv1.JSONSchemaProps{
									"target":   number,
									"setpoint": {Type: "integer", Nullable: true},
									"fan":      {XIntOrString: true},
									"mode":     {Type: "string"},
									"zones":    {Type: "array", Items: &apiextensionsv1.JSONSchemaPropsOrArray{Schema: &apiextensionsv1.JSONSchemaProps{Type: "string"}}},
								},
							},
						},
					}},
				}},
			},
		}
		err := k8sClient.Create(context.Background(), crd)
		if !apierrors.IsAlreadyExists(err) {
			require.NoError(t, err)
		}

		require.Eventually(t, func() bool {
			declared, err := schemas.Lookup(context.Background(), thermostatGVK, []string{"spec", "target"})
			return err == nil && declared == fieldschema.Number
		}, eventually, 100*time.Millisecond, "the API server never published the Thermostat schema")
	})
}

func createThermostat(t *testing.T, namespace, name string, spec map[string]any) {
	t.Helper()
	thermostat := &unstructured.Unstructured{Object: map[string]any{"spec": spec}}
	thermostat.SetGroupVersionKind(thermostatGVK)
	thermostat.SetNamespace(namespace)
	thermostat.SetName(name)
	thermostat.SetLabels(map[string]string{"room": "lounge"})
	require.NoError(t, k8sClient.Create(context.Background(), thermostat))
}

func thermostatBinding(namespace string, entities map[string]kubeassistantv1.BindingEntity) *kubeassistantv1.DeviceBinding {
	return &kubeassistantv1.DeviceBinding{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: "heating"},
		Spec: kubeassistantv1.DeviceBindingSpec{
			Target: kubeassistantv1.BindingTarget{
				APIVersion: thermostatGVK.GroupVersion().String(),
				Kind:       thermostatGVK.Kind,
				Selector:   metav1.LabelSelector{MatchLabels: map[string]string{"room": "lounge"}},
			},
			Device:   kubeassistantv1.DeviceDetails{Name: "{{ .metadata.name }}"},
			Entities: entities,
		},
	}
}

// awaitSpecField waits for the thermostat's spec field to hold want, exactly:
// 20.5 and "20.5" are different answers.
func awaitSpecField(t *testing.T, namespace, name, field string, want any) {
	t.Helper()
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		thermostat := &unstructured.Unstructured{}
		thermostat.SetGroupVersionKind(thermostatGVK)
		require.NoError(c, k8sClient.Get(context.Background(), client.ObjectKey{Namespace: namespace, Name: name}, thermostat))
		assert.Equal(c, want, thermostat.Object["spec"].(map[string]any)[field], "spec.%s", field)
	}, eventually, 50*time.Millisecond)
}

func startThermostatBinding(t *testing.T, entities map[string]kubeassistantv1.BindingEntity) (*mqtttest.Broker, string, string) {
	t.Helper()
	installThermostatCRD(t)
	server := startOperator(t)
	ns := newNamespace(t)
	createThermostat(t, ns, "lounge", map[string]any{"target": int64(20), "fan": "auto"})
	require.NoError(t, k8sClient.Create(context.Background(), thermostatBinding(ns, entities)))
	return server, ns, "ns_" + ns + "_heating_lounge"
}

func TestANumberFieldHoldingAWholeNumberAcceptsAFraction(t *testing.T) {
	server, ns, deviceID := startThermostatBinding(t, map[string]kubeassistantv1.BindingEntity{
		"target": {Platform: kubeassistantv1.PlatformNumber, Path: ".spec.target"},
	})
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/target/state", "20")

	server.Publish(t, "kubeassistant/"+deviceID+"/target/set", "20.5", false)

	awaitSpecField(t, ns, "lounge", "target", 20.5)
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/target/state", "20.5")
}

func TestAnIntOrStringFieldTakesAnIntegerOrAString(t *testing.T) {
	server, ns, deviceID := startThermostatBinding(t, map[string]kubeassistantv1.BindingEntity{
		"fan": {Platform: kubeassistantv1.PlatformText, Path: ".spec.fan"},
	})
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/fan/state", "auto")

	server.Publish(t, "kubeassistant/"+deviceID+"/fan/set", "3", false)
	awaitSpecField(t, ns, "lounge", "fan", int64(3))

	server.Publish(t, "kubeassistant/"+deviceID+"/fan/set", "high", false)
	awaitSpecField(t, ns, "lounge", "fan", "high")
}

// Without the schema, a text entity on an absent field writes the string
// "7", which the API server refuses for an integer.
func TestAnAbsentFieldTakesTheSchemasType(t *testing.T) {
	server, ns, deviceID := startThermostatBinding(t, map[string]kubeassistantv1.BindingEntity{
		"setpoint": {Platform: kubeassistantv1.PlatformText, Path: ".spec.setpoint"},
	})
	awaitRetained(t, server, configTopic(deviceID))

	server.Publish(t, "kubeassistant/"+deviceID+"/setpoint/set", "7", false)

	awaitSpecField(t, ns, "lounge", "setpoint", int64(7))
}

func TestAMisspelledPathMakesTheBindingInvalid(t *testing.T) {
	ctx := context.Background()
	server, ns, deviceID := startThermostatBinding(t, map[string]kubeassistantv1.BindingEntity{
		"target": {Platform: kubeassistantv1.PlatformNumber, Path: ".spec.taget"},
	})

	require.EventuallyWithT(t, func(c *assert.CollectT) {
		current := &kubeassistantv1.DeviceBinding{}
		require.NoError(c, k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: "heating"}, current))
		var ready metav1.Condition
		for _, condition := range current.Status.Conditions {
			if condition.Type == kubeassistantv1.ConditionReady {
				ready = condition
			}
		}
		assert.Equal(c, metav1.ConditionFalse, ready.Status)
		assert.Equal(c, ReasonInvalidPath, ready.Reason)
		assert.Equal(c, `entity "target": Thermostat has no field .spec.taget`, ready.Message)
		assert.Equal(c, []kubeassistantv1.EntityStatus{{
			Name: "target", Platform: kubeassistantv1.PlatformNumber,
			Fields: []kubeassistantv1.FieldStatus{{
				Path: ".spec.taget", Writable: true,
				Reason: ReasonInvalidPath, Message: "Thermostat has no field .spec.taget",
			}},
		}}, current.Status.Entities)
	}, eventually, 50*time.Millisecond)

	// The operator's own recorder, so `kubectl events` shows it.
	require.EventuallyWithT(t, func(c *assert.CollectT) {
		list := &eventsv1.EventList{}
		require.NoError(c, k8sClient.List(ctx, list, client.InNamespace(ns)))
		var notes []string
		for _, e := range list.Items {
			if e.Regarding.Kind == "DeviceBinding" && e.Regarding.Name == "heating" && e.Reason == ReasonInvalidPath {
				assert.Equal(c, corev1.EventTypeWarning, e.Type)
				notes = append(notes, e.Note)
			}
		}
		assert.Equal(c, []string{`entity "target": Thermostat has no field .spec.taget`}, notes)
	}, eventually, 50*time.Millisecond)

	_, published := server.Retained(configTopic(deviceID))
	assert.False(t, published, "a binding with an invalid path publishes nothing")
}
