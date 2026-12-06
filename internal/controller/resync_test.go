package controller

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	hamqtt "github.com/taumatix/homeassistant-go/mqtt"
	"github.com/taumatix/homeassistant-go/mqtt/mqtttest"
)

// TestAResyncRepublishesWhatTheBrokerForgot stands in for a broker restarted
// without persistence: the retained config, state and availability are
// cleared behind the operator's back, and a Resync puts them all back.
func TestAResyncRepublishesWhatTheBrokerForgot(t *testing.T) {
	resync := NewResync()
	server := startOperatorWith(t, resync)
	ns := newNamespace(t)
	createDeployment(t, ns, "jellyfin", map[string]string{"tier": "media"}, 1)
	require.NoError(t, k8sClient.Create(context.Background(), replicasBinding(ns, "media", replicasEntities())))
	deviceID := "ns_" + ns + "_media_jellyfin"
	topics := []string{
		configTopic(deviceID),
		"kubeassistant/" + deviceID + "/replicas/state",
		"kubeassistant/" + deviceID + "/availability",
	}
	for _, topic := range topics {
		awaitRetained(t, server, topic)
	}

	forget(t, server, topics)
	resync.Trigger()

	awaitRetained(t, server, configTopic(deviceID))
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/replicas/state", "1")
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/availability", "online")
}

func TestTriggeringAResyncNeverBlocks(t *testing.T) {
	resync := NewResync()
	done := make(chan struct{})
	go func() {
		for range 10 {
			resync.Trigger()
		}
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Trigger blocked with nothing consuming it")
	}
}

// forget clears retained topics, through a client of its own.
func forget(t *testing.T, server *mqtttest.Broker, topics []string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client := hamqtt.NewClient(hamqtt.WithBroker(server.URL()), hamqtt.WithClientID("forget"))
	require.NoError(t, client.Connect(ctx, nil))
	defer func() { _ = client.Close(ctx) }()
	for _, topic := range topics {
		require.NoError(t, client.Publish(ctx, topic, nil, 1, true))
	}
	for _, topic := range topics {
		require.Eventually(t, func() bool {
			_, retained := server.Retained(topic)
			return !retained
		}, eventually, 20*time.Millisecond, "%s still retained", topic)
	}
}
