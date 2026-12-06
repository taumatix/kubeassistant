//go:build integration

package integration

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
)

var thermostatGVK = schema.GroupVersionKind{Group: "integration.kubeassistant.test", Version: "v1", Kind: "Thermostat"}

// thermostatCRD is a custom resource with the fields a climate entity maps:
// no built-in kind has a mode and a target temperature.
func thermostatCRD() *apiextensionsv1.CustomResourceDefinition {
	return &apiextensionsv1.CustomResourceDefinition{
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
								"mode":   {Type: "string"},
								"target": {Type: "number"},
							},
						},
					},
				}},
			}},
		},
	}
}

// TestClimateChannelsRoundTrip: a climate entity with two named controls,
// each mapped to a field, set from Home Assistant.
func TestClimateChannelsRoundTrip(t *testing.T) {
	h := newHarness(t)
	ctx := context.Background()
	thermostat := &unstructured.Unstructured{}
	thermostat.SetGroupVersionKind(thermostatGVK)
	thermostat.SetNamespace(h.namespace)
	thermostat.SetName("lounge")
	thermostat.SetLabels(map[string]string{"bound": "yes"})
	thermostat.Object["spec"] = map[string]any{"mode": "off", "target": int64(20)}
	require.NoError(t, h.k8s.Create(ctx, thermostat))
	require.NoError(t, h.k8s.Create(ctx, &kubeassistantv1.DeviceBinding{
		ObjectMeta: metav1.ObjectMeta{Namespace: h.namespace, Name: "heating"},
		Spec: kubeassistantv1.DeviceBindingSpec{
			Target: kubeassistantv1.BindingTarget{
				APIVersion: thermostatGVK.GroupVersion().String(), Kind: thermostatGVK.Kind,
				Selector: metav1.LabelSelector{MatchLabels: map[string]string{"bound": "yes"}},
			},
			Device: kubeassistantv1.DeviceDetails{Name: "{{ .metadata.name }}"},
			Entities: map[string]kubeassistantv1.BindingEntity{"climate": {
				Platform: kubeassistantv1.PlatformClimate,
				Channels: map[string]kubeassistantv1.FieldPath{"mode": ".spec.mode", "temperature": ".spec.target"},
				Options: &kubeassistantv1.DomainConfig{Climate: &kubeassistantv1.ClimateConfig{
					DefaultEntityId: ptr.To("climate.integration_lounge"),
					Modes:           []string{"off", "heat"},
				}},
			}},
		},
	}))
	assert.Equal(t, "off", awaitAvailable(t, "climate.integration_lounge"))

	haCallService(t, "climate", "set_hvac_mode", `{"entity_id":"climate.integration_lounge","hvac_mode":"heat"}`)
	haCallService(t, "climate", "set_temperature", `{"entity_id":"climate.integration_lounge","temperature":21.5}`)

	require.Eventually(t, func() bool {
		current := &unstructured.Unstructured{}
		current.SetGroupVersionKind(thermostatGVK)
		require.NoError(t, h.k8s.Get(ctx, client.ObjectKeyFromObject(thermostat), current))
		mode, _, _ := unstructured.NestedString(current.Object, "spec", "mode")
		target, _, _ := unstructured.NestedFieldNoCopy(current.Object, "spec", "target")
		return mode == "heat" && target == 21.5
	}, 30*time.Second, 500*time.Millisecond, "set_hvac_mode and set_temperature must land in spec")
	awaitState(t, "climate.integration_lounge", "heat")
}
