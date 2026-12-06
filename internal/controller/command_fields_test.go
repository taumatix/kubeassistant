package controller

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
)

// TestACommandKeepsTheFieldsEarlierCommandsWrote is the regression the
// integration suite found with a climate entity: Server-Side Apply treats a
// field its manager owned and an apply omits as one to remove, so with every
// command applying one field as home-assistant, setting the temperature
// deleted the mode set a moment before. Here: scaling, then pausing, must
// leave the Deployment scaled.
func TestACommandKeepsTheFieldsEarlierCommandsWrote(t *testing.T) {
	ctx := context.Background()
	server := startOperator(t)
	ns := newNamespace(t)
	createDeployment(t, ns, "jellyfin", map[string]string{"tier": "media"}, 1)
	require.NoError(t, k8sClient.Create(ctx, replicasBinding(ns, "media", map[string]kubeassistantv1.BindingEntity{
		"replicas": {Platform: kubeassistantv1.PlatformNumber, Path: ".spec.replicas"},
		"paused":   {Platform: kubeassistantv1.PlatformSwitch, Path: ".spec.paused"},
	})))
	deviceID := "ns_" + ns + "_media_jellyfin"
	awaitRetained(t, server, configTopic(deviceID))

	server.Publish(t, "kubeassistant/"+deviceID+"/replicas/set", "3", false)
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/replicas/state", "3")
	server.Publish(t, "kubeassistant/"+deviceID+"/paused/set", "ON", false)
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/paused/state", "ON")

	deployment := &appsv1.Deployment{}
	require.NoError(t, k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: "jellyfin"}, deployment))
	assert.Equal(t, int32(3), *deployment.Spec.Replicas, "pausing must not undo the scale")
	assert.True(t, deployment.Spec.Paused)
	assert.Equal(t, ManagerHomeAssistant, managerOf(t, deployment, "f:spec", "f:replicas"))
	assert.Equal(t, ManagerHomeAssistant, managerOf(t, deployment, "f:spec", "f:paused"))
}
