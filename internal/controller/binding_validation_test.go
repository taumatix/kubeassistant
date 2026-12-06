package controller

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
)

// These tests ask the API server, because the rules are CEL in the CRD and
// nothing in Go evaluates them.

func replicasBinding(namespace, name string, entities map[string]kubeassistantv1.BindingEntity) *kubeassistantv1.DeviceBinding {
	return &kubeassistantv1.DeviceBinding{
		ObjectMeta: metav1.ObjectMeta{Namespace: namespace, Name: name},
		Spec: kubeassistantv1.DeviceBindingSpec{
			Target: kubeassistantv1.BindingTarget{
				APIVersion: "apps/v1",
				Kind:       "Deployment",
				Selector:   metav1.LabelSelector{MatchLabels: map[string]string{"tier": "media"}},
			},
			Device:   kubeassistantv1.DeviceDetails{Name: "{{ .metadata.name }}"},
			Entities: entities,
		},
	}
}

// admit asks the API server to validate a binding without storing it.
func admit(t *testing.T, entities map[string]kubeassistantv1.BindingEntity) error {
	t.Helper()
	return k8sClient.Create(context.Background(), replicasBinding("default", "media", entities), client.DryRunAll)
}

func entity(platform kubeassistantv1.Platform, path string) kubeassistantv1.BindingEntity {
	return kubeassistantv1.BindingEntity{Platform: platform, Path: kubeassistantv1.FieldPath(path)}
}

func TestAWritableNumberEntityIsAdmitted(t *testing.T) {
	require.NoError(t, admit(t, map[string]kubeassistantv1.BindingEntity{
		"replicas": entity(kubeassistantv1.PlatformNumber, ".spec.replicas"),
		"ready":    entity(kubeassistantv1.PlatformSensor, ".status.readyReplicas"),
		"app":      entity(kubeassistantv1.PlatformSensor, `.metadata.labels["app.kubernetes.io/name"]`),
	}))
}

func TestAnEntityNeedsExactlyOneOfPathAndChannels(t *testing.T) {
	neither := kubeassistantv1.BindingEntity{Platform: kubeassistantv1.PlatformSensor}
	both := entity(kubeassistantv1.PlatformClimate, ".spec.mode")
	both.Channels = map[string]kubeassistantv1.FieldPath{"mode": ".spec.mode"}

	assert.ErrorContains(t, admit(t, map[string]kubeassistantv1.BindingEntity{"x": neither}),
		"set exactly one of path or channels")
	assert.ErrorContains(t, admit(t, map[string]kubeassistantv1.BindingEntity{"x": both}),
		"set exactly one of path or channels")
}

func TestAControllableEntityNeedsAWritablePath(t *testing.T) {
	err := admit(t, map[string]kubeassistantv1.BindingEntity{
		"ready": entity(kubeassistantv1.PlatformNumber, ".status.readyReplicas"),
	})

	assert.ErrorContains(t, err, "a controllable entity needs a path outside .status and .metadata")
}

func TestAControllableEntityUnderMetadataIsRefusedToo(t *testing.T) {
	err := admit(t, map[string]kubeassistantv1.BindingEntity{
		"label": entity(kubeassistantv1.PlatformText, `.metadata.labels["tier"]`),
	})

	assert.ErrorContains(t, err, "a controllable entity needs a path outside .status and .metadata")
}

func TestReadOnlyAdmitsAControllableDomainOnStatus(t *testing.T) {
	ready := entity(kubeassistantv1.PlatformNumber, ".status.readyReplicas")
	ready.ReadOnly = true

	require.NoError(t, admit(t, map[string]kubeassistantv1.BindingEntity{"ready": ready}))
}

func TestAMultiControlEntityNeedsOneWritableChannel(t *testing.T) {
	readOnly := kubeassistantv1.BindingEntity{Platform: kubeassistantv1.PlatformClimate, Channels: map[string]kubeassistantv1.FieldPath{
		"current_temperature": ".status.temperature",
	}}
	writable := kubeassistantv1.BindingEntity{Platform: kubeassistantv1.PlatformClimate, Channels: map[string]kubeassistantv1.FieldPath{
		"current_temperature": ".status.temperature",
		"temperature":         ".spec.target",
	}}

	assert.ErrorContains(t, admit(t, map[string]kubeassistantv1.BindingEntity{"x": readOnly}),
		"a controllable entity needs a path outside .status and .metadata")
	require.NoError(t, admit(t, map[string]kubeassistantv1.BindingEntity{"x": writable}))
}

func TestAListElementPathIsRefused(t *testing.T) {
	err := admit(t, map[string]kubeassistantv1.BindingEntity{
		"image": entity(kubeassistantv1.PlatformSensor, ".spec.template.spec.containers[0].image"),
	})

	assert.ErrorContains(t, err, "spec.entities.image.path in body should match")
}

func TestAnEntityNameMustFitInATopic(t *testing.T) {
	err := admit(t, map[string]kubeassistantv1.BindingEntity{
		"a/b": entity(kubeassistantv1.PlatformSensor, ".status.readyReplicas"),
	})

	assert.ErrorContains(t, err, "entity names are 1 to 64 letters")
}

func TestASecretIsRefusedAsATarget(t *testing.T) {
	binding := replicasBinding("default", "secrets", map[string]kubeassistantv1.BindingEntity{
		"data": entity(kubeassistantv1.PlatformSensor, ".data"),
	})
	binding.Spec.Target.APIVersion = "v1"
	binding.Spec.Target.Kind = "Secret"

	err := k8sClient.Create(context.Background(), binding, client.DryRunAll)

	assert.ErrorContains(t, err, "a Secret cannot be a target")
}

func TestASecretIsRefusedAsAClusterTarget(t *testing.T) {
	binding := &kubeassistantv1.ClusterDeviceBinding{
		ObjectMeta: metav1.ObjectMeta{Name: "every-secret"},
		Spec: kubeassistantv1.ClusterDeviceBindingSpec{
			Target:   kubeassistantv1.ClusterBindingTarget{APIVersion: "v1", Kind: "Secret"},
			Device:   kubeassistantv1.DeviceDetails{Name: "{{ .metadata.name }}"},
			Entities: map[string]kubeassistantv1.BindingEntity{"data": entity(kubeassistantv1.PlatformSensor, ".data")},
		},
	}

	err := k8sClient.Create(context.Background(), binding, client.DryRunAll)

	assert.ErrorContains(t, err, "a Secret cannot be a target")
}
