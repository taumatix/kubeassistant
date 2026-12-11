package controller

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/hamirror"
)

func fieldStatus(b *kubeassistantv1.HomeAssistantEntityBinding, path kubeassistantv1.FieldPath) *kubeassistantv1.EntityBindingFieldStatus {
	for i := range b.Status.Fields {
		if b.Status.Fields[i].Path == path {
			return &b.Status.Fields[i]
		}
	}
	return nil
}

// Each field says what happened to it, so a binding with one bad path among
// several is troubleshot from its status and not from one joined message.
func TestEntityBindingStatusSaysWhatHappenedToEachField(t *testing.T) {
	h := startMirror(t, false)
	h.store.Replace(demoRegistry(), demoStates())
	ns := newNamespace(t)
	ctx := context.Background()
	require.NoError(t, k8sClient.Create(ctx, &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "mixed"}}))
	require.NoError(t, k8sClient.Create(ctx, &kubeassistantv1.HomeAssistantEntityBinding{
		ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "mixed"},
		Spec: kubeassistantv1.HomeAssistantEntityBindingSpec{
			Target: kubeassistantv1.EntityBindingTarget{APIVersion: "v1", Kind: "ConfigMap", Name: "mixed"},
			Fields: []kubeassistantv1.EntityBindingField{
				{EntityID: "light.kitchen_lights", Path: ".data.light"},
				{EntityID: "light.kitchen_lights", Attribute: "brightness", Path: ".data.brightness"},
				{EntityID: "light.nowhere", Path: ".data.ghost"},
				{EntityID: "camera.door", Attribute: "access_token", Path: ".data.token"},
			},
		},
	}))

	key := client.ObjectKey{Namespace: ns, Name: "mixed"}
	binding := &kubeassistantv1.HomeAssistantEntityBinding{}
	require.Eventually(t, func() bool {
		_ = k8sClient.Get(ctx, key, binding)
		return len(binding.Status.Fields) == 4
	}, eventually, 20*time.Millisecond)

	written := fieldStatus(binding, ".data.light")
	require.NotNil(t, written)
	assert.Empty(t, written.Reason)
	assert.Equal(t, `"on"`, written.Value)
	assert.NotNil(t, written.WrittenAt)
	assert.Equal(t, "string", written.Type)
	assert.Equal(t, `"180"`, fieldStatus(binding, ".data.brightness").Value, "a ConfigMap holds strings")

	assert.Equal(t, kubeassistantv1.ReasonEntityNotFound, fieldStatus(binding, ".data.ghost").Reason)
	assert.Equal(t, kubeassistantv1.ReasonAttributeRedacted, fieldStatus(binding, ".data.token").Reason)
	for _, bad := range []kubeassistantv1.FieldPath{".data.ghost", ".data.token"} {
		assert.Empty(t, fieldStatus(binding, bad).Value, "%s was never written", bad)
		assert.NotEmpty(t, fieldStatus(binding, bad).Message, bad)
	}
	assert.Equal(t, kubeassistantv1.ReasonFieldsNotWritten, binding.Status.Conditions[0].Reason)

	// A value that changes is written again, and its time moves with it; one
	// that does not keeps the time of the write that put it there.
	first := fieldStatus(binding, ".data.light").WrittenAt.DeepCopy()
	time.Sleep(1100 * time.Millisecond)
	h.store.SetState("light.kitchen_lights", &hamirror.State{EntityID: "light.kitchen_lights", State: "off",
		Attributes: map[string]any{"brightness": float64(180)}})
	require.Eventually(t, func() bool {
		_ = k8sClient.Get(ctx, key, binding)
		return fieldStatus(binding, ".data.light").Value == `"off"`
	}, eventually, 20*time.Millisecond)
	assert.True(t, fieldStatus(binding, ".data.light").WrittenAt.After(first.Time), "the time did not move")
	assert.Equal(t, first.Unix(), fieldStatus(binding, ".data.brightness").WrittenAt.Unix(), "an unchanged value was timestamped again")
}
