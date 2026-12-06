package controller

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/taumatix/kubeassistant/internal/hadevice"
	"github.com/taumatix/kubeassistant/internal/mqttbroker"
)

// sweepOptions uses a zero settle window so tests do not sleep; the quiet
// window is exercised separately.
func sweepOptions() SweepOptions {
	return SweepOptions{DiscoveryPrefix: testDiscoveryPrefix}
}

// inventoryFuncs is a hand-written Inventory.
type inventoryFuncs struct {
	knownDevices func(ctx context.Context) (map[string]bool, int, error)
}

func (f inventoryFuncs) KnownDevices(ctx context.Context) (map[string]bool, int, error) {
	return f.knownDevices(ctx)
}

// knowing is an inventory of one binding backing the given devices, or of no
// binding at all when none are given.
func knowing(deviceIDs ...string) Inventory {
	return inventoryFuncs{knownDevices: func(context.Context) (map[string]bool, int, error) {
		known := map[string]bool{}
		for _, id := range deviceIDs {
			known[id] = true
		}
		bindings := 0
		if len(deviceIDs) > 0 {
			bindings = 1
		}
		return known, bindings, nil
	}}
}

// publishConfigOwnedBy plants a retained discovery config attributed to an
// origin, standing in for whatever published it.
func publishConfigOwnedBy(t *testing.T, broker *mqttbroker.Fake, deviceID, origin string) {
	t.Helper()
	payload, err := json.Marshal(map[string]any{
		"device":     map[string]any{"name": deviceID},
		"origin":     map[string]any{"name": origin},
		"components": map[string]any{},
	})
	require.NoError(t, err)
	require.NoError(t, broker.Publish(context.Background(),
		testDiscoveryPrefix+"/device/"+deviceID+"/config", payload, 1, true))
}

func TestSweepClearsOurOrphanedConfig(t *testing.T) {
	broker := mqttbroker.NewFake()
	publisher := hadevice.NewPublisher(broker, testDiscoveryPrefix)

	publishConfigOwnedBy(t, broker, "ns_home_media_jellyfin", hadevice.OriginName)
	publishConfigOwnedBy(t, broker, "ns_home_media_vanished", hadevice.OriginName)

	deleted, err := Sweep(context.Background(), knowing("ns_home_media_jellyfin"), broker, publisher, sweepOptions())
	require.NoError(t, err)

	assert.Equal(t, []string{"ns_home_media_vanished"}, deleted)
	_, retained := broker.Retained(testDiscoveryPrefix + "/device/ns_home_media_vanished/config")
	assert.False(t, retained, "the orphaned config must be cleared")
	_, retained = broker.Retained(testDiscoveryPrefix + "/device/ns_home_media_jellyfin/config")
	assert.True(t, retained, "a backed device must be left alone")
}

func TestSweepNeverTouchesForeignConfigs(t *testing.T) {
	// The discovery tree is shared with zigbee2mqtt, ESPHome, Tasmota and
	// anything else doing MQTT discovery. Deleting one of their devices would
	// be an outage in somebody's house.
	broker := mqttbroker.NewFake()
	publisher := hadevice.NewPublisher(broker, testDiscoveryPrefix)

	publishConfigOwnedBy(t, broker, "ns_home_media_jellyfin", hadevice.OriginName)
	for _, foreign := range []string{"zigbee2mqtt", "esphome", "Tasmota"} {
		publishConfigOwnedBy(t, broker, "foreign-"+foreign, foreign)
	}

	deleted, err := Sweep(context.Background(), knowing("ns_home_media_jellyfin"), broker, publisher, sweepOptions())
	require.NoError(t, err)

	assert.Empty(t, deleted)
	for _, foreign := range []string{"zigbee2mqtt", "esphome", "Tasmota"} {
		_, retained := broker.Retained(testDiscoveryPrefix + "/device/foreign-" + foreign + "/config")
		assert.True(t, retained, "%s config must survive the sweep", foreign)
	}
}

// The catastrophic case is an unsynced informer cache listing nothing while
// retained configs of ours exist, which a naive sweep would read as "every
// binding was deleted" and act on.
func TestSweepRefusesASuspiciouslyEmptyCluster(t *testing.T) {
	broker := mqttbroker.NewFake()
	publisher := hadevice.NewPublisher(broker, testDiscoveryPrefix)
	publishConfigOwnedBy(t, broker, "ns_home_media_jellyfin", hadevice.OriginName)

	deleted, err := Sweep(context.Background(), knowing(), broker, publisher, sweepOptions())

	assert.ErrorIs(t, err, ErrNoBackingDevices)
	assert.Empty(t, deleted)
	_, retained := broker.Retained(testDiscoveryPrefix + "/device/ns_home_media_jellyfin/config")
	assert.True(t, retained)
}

func TestRefusesToSweepOnASuspiciouslyEmptyCluster(t *testing.T) {
	cases := []struct {
		name       string
		ourConfigs int
		bindings   int
		allowEmpty bool
		refuse     bool
	}{
		{name: "our configs but no bindings at all", ourConfigs: 2, bindings: 0, refuse: true},
		{name: "explicitly allowed to sweep an empty cluster", ourConfigs: 2, bindings: 0, allowEmpty: true},
		{name: "bindings exist so the cache clearly synced", ourConfigs: 2, bindings: 1},
		{name: "nothing of ours to sweep", ourConfigs: 0, bindings: 0},
		{name: "nothing of ours, bindings present", ourConfigs: 0, bindings: 3},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.refuse, RefusesToSweep(tc.ourConfigs, tc.bindings, tc.allowEmpty))
		})
	}
}

func TestSweepProceedsWhenExplicitlyAllowedOnAnEmptyCluster(t *testing.T) {
	broker := mqttbroker.NewFake()
	publisher := hadevice.NewPublisher(broker, testDiscoveryPrefix)

	publishConfigOwnedBy(t, broker, "orphan-explicit", hadevice.OriginName)

	opts := sweepOptions()
	opts.AllowEmpty = true
	deleted, err := Sweep(context.Background(), knowing(), broker, publisher, opts)

	require.NoError(t, err)
	assert.Equal(t, []string{"orphan-explicit"}, deleted)
}

func TestSweepIgnoresUnparseableConfigs(t *testing.T) {
	// A config we cannot read might belong to anyone, so leaving it alone is
	// the safe reading.
	broker := mqttbroker.NewFake()
	publisher := hadevice.NewPublisher(broker, testDiscoveryPrefix)
	ctx := context.Background()

	require.NoError(t, broker.Publish(ctx,
		testDiscoveryPrefix+"/device/garbled/config", []byte("not json at all"), 1, true))

	deleted, err := Sweep(ctx, knowing("other"), broker, publisher, sweepOptions())
	require.NoError(t, err)
	assert.Empty(t, deleted)
	_, retained := broker.Retained(testDiscoveryPrefix + "/device/garbled/config")
	assert.True(t, retained)
}

func TestSweepWithNothingOfOursIsANoOp(t *testing.T) {
	broker := mqttbroker.NewFake()
	publisher := hadevice.NewPublisher(broker, testDiscoveryPrefix)

	deleted, err := Sweep(context.Background(), knowing(), broker, publisher, sweepOptions())

	require.NoError(t, err)
	assert.Empty(t, deleted)
}

func TestDeviceIDFromConfigTopic(t *testing.T) {
	cases := []struct {
		name  string
		topic string
		want  string
		ok    bool
	}{
		{name: "device discovery topic", topic: "homeassistant/device/ns_home_media_jellyfin/config", want: "ns_home_media_jellyfin", ok: true},
		{name: "component discovery topic is not ours", topic: "homeassistant/sensor/attic/config"},
		{name: "nested object id", topic: "homeassistant/device/a/b/config"},
		{name: "missing suffix", topic: "homeassistant/device/garage"},
		{name: "different prefix", topic: "other/device/garage/config"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := deviceIDFromConfigTopic("homeassistant", tc.topic)
			assert.Equal(t, tc.ok, ok)
			assert.Equal(t, tc.want, got)
		})
	}
}
