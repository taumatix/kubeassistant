package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	hamqtt "github.com/taumatix/homeassistant-go/mqtt"
	"github.com/taumatix/homeassistant-go/mqtt/mqtttest"

	"github.com/taumatix/kubeassistant/internal/hadevice"
	"github.com/taumatix/kubeassistant/internal/hagobroker"
)

// connectBroker returns the production MQTT adapter over a real broker.
func connectBroker(t *testing.T, server *mqtttest.Broker) *hagobroker.Broker {
	t.Helper()
	client := hamqtt.NewClient(hamqtt.WithBroker(server.URL()), hamqtt.WithClientID("sweep-test"))
	require.NoError(t, client.Connect(context.Background(), nil))
	broker, err := hagobroker.Connect(context.Background(), client, hagobroker.Options{
		BrokerURL: server.URL(),
		ClientID:  "sweep-test",
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = broker.Close(ctx)
		_ = client.Close(ctx)
	})
	return broker
}

// retainOurConfig plants a retained discovery config kubeassistant owns.
func retainOurConfig(t *testing.T, server *mqtttest.Broker, deviceID string) {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"origin": map[string]any{"name": hadevice.OriginName},
	})
	require.NoError(t, err)
	server.Publish(t, testDiscoveryPrefix+"/device/"+deviceID+"/config", string(payload), true)
}

func TestSweepSeesEveryRetainedConfigFromARealBroker(t *testing.T) {
	// Far more retained configs than a bounded delivery queue holds, on as few
	// processors as a pod with a small CPU limit gets. Every orphan must be
	// found, and the device backed by an object must survive.
	previous := runtime.GOMAXPROCS(2)
	t.Cleanup(func() { runtime.GOMAXPROCS(previous) })

	const orphans = 1500
	server := mqtttest.New(t)
	retainOurConfig(t, server, "ns_home_media_jellyfin")
	for i := range orphans {
		retainOurConfig(t, server, fmt.Sprintf("ns_home_media_orphan-%d", i))
	}
	broker := connectBroker(t, server)

	deleted, err := Sweep(context.Background(), knowing("ns_home_media_jellyfin"), broker,
		hadevice.NewPublisher(broker, testDiscoveryPrefix),
		SweepOptions{DiscoveryPrefix: testDiscoveryPrefix, Settle: time.Second})

	require.NoError(t, err)
	assert.Len(t, deleted, orphans)
	assert.NotContains(t, deleted, "ns_home_media_jellyfin")
}
