package controller

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
)

func TestTheInventoryKnowsDevicesFromBindingStatus(t *testing.T) {
	ctx := context.Background()
	ns := newNamespace(t)
	binding := replicasBinding(ns, "media", map[string]kubeassistantv1.BindingEntity{
		"replicas": entity(kubeassistantv1.PlatformNumber, ".spec.replicas"),
	})
	require.NoError(t, k8sClient.Create(ctx, binding))
	binding.Status.Devices = []kubeassistantv1.BoundDevice{{
		DeviceID: "ns_" + ns + "_media_jellyfin",
		Target:   kubeassistantv1.BoundObject{Namespace: ns, Name: "jellyfin"},
	}}
	require.NoError(t, k8sClient.Status().Update(ctx, binding))

	known, bindings, err := (&BindingInventory{Reader: k8sClient}).KnownDevices(ctx)

	require.NoError(t, err)
	assert.True(t, known["ns_"+ns+"_media_jellyfin"])
	assert.GreaterOrEqual(t, bindings, 1)
}

func TestTheInventoryKnowsDevicesPublishedButNotYetRecorded(t *testing.T) {
	published := NewDeviceSet()
	published.Add("ns_home_media_just-announced")

	known, _, err := (&BindingInventory{Reader: k8sClient, Published: published}).KnownDevices(context.Background())

	require.NoError(t, err)
	assert.True(t, known["ns_home_media_just-announced"])
}
