package binding

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/fieldpath"
)

func TestNamespacedDeviceID(t *testing.T) {
	assert.Equal(t, "ns_home_media_jellyfin", NamespacedDeviceID("home", "media", "jellyfin"))
}

func TestClusterDeviceID(t *testing.T) {
	assert.Equal(t, "cluster_media_home_jellyfin", ClusterDeviceID("media", "home", "jellyfin"))
	assert.Equal(t, "cluster_nodes_worker-1", ClusterDeviceID("nodes", "", "worker-1"))
}

// Kubernetes names may hold dots, which an MQTT discovery object id may not.
// A dot becomes "__": names never hold "_", nor two dots in a row, nor start
// or end with one, so the id still names exactly one object.
func TestADotInANameBecomesADoubleUnderscore(t *testing.T) {
	assert.Equal(t, "ns_home_media__v2_app__example", NamespacedDeviceID("home", "media.v2", "app.example"))
	assert.Equal(t, "cluster_b_node__a", ClusterDeviceID("b", "", "node.a"))
}

func mustPath(t *testing.T, raw string) fieldpath.Path {
	t.Helper()
	path, err := fieldpath.Parse(raw)
	require.NoError(t, err)
	return path
}

func deployment() map[string]any {
	return map[string]any{
		"apiVersion": "apps/v1",
		"kind":       "Deployment",
		"metadata": map[string]any{
			"name":      "jellyfin",
			"namespace": "home",
			"labels":    map[string]any{"app.kubernetes.io/version": "10.9"},
		},
		"spec":   map[string]any{"replicas": int64(1), "paused": false},
		"status": map[string]any{"readyReplicas": int64(1)},
	}
}

func TestRenderTemplatesTheDeviceOverTheObject(t *testing.T) {
	details := kubeassistantv1.DeviceDetails{
		Name:            "{{ .metadata.name }}",
		Manufacturer:    "Kubernetes",
		Model:           "{{ .kind }}",
		SoftwareVersion: `{{ index .metadata.labels "app.kubernetes.io/version" }}`,
	}

	rendered, err := Render(details, map[string]kubeassistantv1.BindingEntity{
		"replicas": {Platform: kubeassistantv1.PlatformNumber, Path: ".spec.replicas"},
	}, deployment())

	require.NoError(t, err)
	assert.Equal(t, kubeassistantv1.DeviceDetails{
		Name:            "jellyfin",
		Manufacturer:    "Kubernetes",
		Model:           "Deployment",
		SoftwareVersion: "10.9",
	}, rendered.Spec.Device)
}

func TestRenderRefusesATemplateNamingAnAbsentKey(t *testing.T) {
	_, err := Render(kubeassistantv1.DeviceDetails{Name: "{{ .metadata.nickname }}"}, map[string]kubeassistantv1.BindingEntity{
		"replicas": {Platform: kubeassistantv1.PlatformNumber, Path: ".spec.replicas"},
	}, deployment())

	assert.ErrorContains(t, err, "nickname")
}

func TestRenderRefusesAnEmptyDeviceName(t *testing.T) {
	_, err := Render(kubeassistantv1.DeviceDetails{Name: `{{ "" }}`}, map[string]kubeassistantv1.BindingEntity{
		"replicas": {Platform: kubeassistantv1.PlatformNumber, Path: ".spec.replicas"},
	}, deployment())

	assert.ErrorContains(t, err, "device name")
}

func render(t *testing.T, entities map[string]kubeassistantv1.BindingEntity) Rendered {
	t.Helper()
	rendered, err := Render(kubeassistantv1.DeviceDetails{Name: "x"}, entities, deployment())
	require.NoError(t, err)
	return rendered
}

func TestAWritablePathAnnouncesItsCommandTopic(t *testing.T) {
	rendered := render(t, map[string]kubeassistantv1.BindingEntity{
		"replicas": {Platform: kubeassistantv1.PlatformNumber, Path: ".spec.replicas"},
	})

	assert.Equal(t, map[string]bool{"": true}, rendered.Spec.Components["replicas"].Channels)
}

func TestAStatusPathIsReadOnly(t *testing.T) {
	rendered := render(t, map[string]kubeassistantv1.BindingEntity{
		"ready": {Platform: kubeassistantv1.PlatformNumber, Path: ".status.readyReplicas", ReadOnly: true},
	})

	assert.Equal(t, map[string]bool{"": false}, rendered.Spec.Components["ready"].Channels)
}

func TestReadOnlyWithholdsTheCommandTopic(t *testing.T) {
	rendered := render(t, map[string]kubeassistantv1.BindingEntity{
		"replicas": {Platform: kubeassistantv1.PlatformNumber, Path: ".spec.replicas", ReadOnly: true},
	})

	assert.Equal(t, map[string]bool{"": false}, rendered.Spec.Components["replicas"].Channels)
	assert.Empty(t, rendered.Controls.Writable())
}

func TestRenderCarriesTheEntityConfiguration(t *testing.T) {
	max := 3.0
	options := &kubeassistantv1.DomainConfig{Number: &kubeassistantv1.NumberConfig{Max: &max}}
	rendered := render(t, map[string]kubeassistantv1.BindingEntity{
		"replicas": {
			Platform:        kubeassistantv1.PlatformNumber,
			ComponentConfig: kubeassistantv1.ComponentConfig{Name: "Replicas", Icon: "mdi:counter"},
			Options:         options,
			Path:            ".spec.replicas",
		},
	})

	component := rendered.Spec.Components["replicas"]
	assert.Equal(t, kubeassistantv1.PlatformNumber, component.Platform)
	assert.Equal(t, kubeassistantv1.ComponentConfig{Name: "Replicas", Icon: "mdi:counter"}, component.ComponentConfig)
	assert.Same(t, options, component.Options)
}

func TestChannelsMapEachControlToAField(t *testing.T) {
	rendered := render(t, map[string]kubeassistantv1.BindingEntity{
		"hvac": {Platform: kubeassistantv1.PlatformClimate, Channels: map[string]kubeassistantv1.FieldPath{
			"mode":        ".spec.mode",
			"temperature": ".status.target",
		}},
	})

	assert.Equal(t, map[string]bool{"mode": true, "temperature": false},
		rendered.Spec.Components["hvac"].Channels)
	assert.Equal(t, []Control{{
		Slot: "hvac", Channel: "mode", Path: mustPath(t, ".spec.mode"),
		Platform: kubeassistantv1.PlatformClimate, Payloads: defaultPayloads, Writable: true,
	}}, rendered.Controls.Writable())
}

func TestRenderRefusesAMismatchBetweenDomainAndControls(t *testing.T) {
	for name, entity := range map[string]kubeassistantv1.BindingEntity{
		"a path for a domain with no plain control": {Platform: kubeassistantv1.PlatformClimate, Path: ".spec.mode"},
		"channels for a single-control domain": {Platform: kubeassistantv1.PlatformNumber,
			Channels: map[string]kubeassistantv1.FieldPath{"value": ".spec.replicas"}},
		"channels for a read-only domain": {Platform: kubeassistantv1.PlatformSensor,
			Channels: map[string]kubeassistantv1.FieldPath{"value": ".spec.replicas"}},
		"a control the domain does not have": {Platform: kubeassistantv1.PlatformClimate,
			Channels: map[string]kubeassistantv1.FieldPath{"colour": ".spec.colour"}},
		"neither path nor channels": {Platform: kubeassistantv1.PlatformSensor},
		"an unparseable path":       {Platform: kubeassistantv1.PlatformSensor, Path: "spec"},
	} {
		_, err := Render(kubeassistantv1.DeviceDetails{Name: "x"}, map[string]kubeassistantv1.BindingEntity{"e": entity}, deployment())
		assert.Error(t, err, name)
	}
}

func TestStatesEncodeEveryPresentField(t *testing.T) {
	rendered := render(t, map[string]kubeassistantv1.BindingEntity{
		"replicas": {Platform: kubeassistantv1.PlatformNumber, Path: ".spec.replicas"},
		"paused":   {Platform: kubeassistantv1.PlatformSwitch, Path: ".spec.paused"},
		"ready":    {Platform: kubeassistantv1.PlatformSensor, Path: ".status.readyReplicas"},
		"missing":  {Platform: kubeassistantv1.PlatformSensor, Path: ".status.unavailableReplicas"},
	})

	assert.Equal(t, []State{
		{Slot: "paused", Payload: "OFF"},
		{Slot: "ready", Payload: "1"},
		{Slot: "replicas", Payload: "1"},
	}, rendered.States, "an absent field publishes nothing")
}
