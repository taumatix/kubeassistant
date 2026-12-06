package hadevice

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/mqttbroker"
)

func newPublisher(t *testing.T) (*mqttbroker.Fake, *Publisher) {
	t.Helper()
	f := mqttbroker.NewFake()
	return f, NewPublisher(f, "homeassistant")
}

// decodeComponents parses the components map out of a published payload.
func decodeComponents(t *testing.T, payload []byte) map[string]any {
	t.Helper()
	var config map[string]any
	require.NoError(t, json.Unmarshal(payload, &config))
	cmps, ok := config["components"].(map[string]any)
	require.True(t, ok, "payload has no components map: %s", payload)
	return cmps
}

// Home Assistant's MQTT documentation specifies component removal as two
// publishes: first republish the config with the removed component reduced to
// its platform and all survivors in full, then republish omitting it entirely.
// A single empty payload removes an entire device, not one component of one --
// getting this wrong leaves a ghost entity in Home Assistant permanently.
func TestRemovingAComponentPublishesTwiceInOrder(t *testing.T) {
	f, p := newPublisher(t)
	ctx := context.Background()

	remaining := garageSpec()
	delete(remaining.Components, "humidity")

	require.NoError(t, p.Publish(ctx, "garage", remaining, map[string]kubeassistantv1.Platform{
		"humidity": kubeassistantv1.PlatformSensor,
	}))

	msgs := f.Published(p.ConfigTopic("garage"))
	require.Len(t, msgs, 2, "removal is a two-publish protocol")

	first := decodeComponents(t, msgs[0].Payload)
	removed, ok := first["humidity"].(map[string]any)
	require.True(t, ok, "first publish must still carry the removed component")
	assert.Len(t, removed, 1)
	assert.Equal(t, "sensor", removed["p"], "platform stays mandatory in a deletion payload")
	survivor, ok := first["open"].(map[string]any)
	require.True(t, ok)
	assert.Contains(t, survivor, "command_topic", "survivors must be sent in full")

	second := decodeComponents(t, msgs[1].Payload)
	assert.NotContains(t, second, "humidity", "second publish must omit the component entirely")
	assert.Contains(t, second, "open")
}

func TestPublishWithoutRemovalsPublishesOnce(t *testing.T) {
	f, p := newPublisher(t)

	require.NoError(t, p.Publish(context.Background(), "garage", garageSpec(), nil))

	assert.Len(t, f.Published(p.ConfigTopic("garage")), 1,
		"with nothing to retract there is no removal phase")
}

func TestDiscoveryConfigsAreRetained(t *testing.T) {
	// Home Assistant reads discovery configs from retained messages on
	// startup. A non-retained config vanishes the moment Home Assistant
	// restarts.
	f, p := newPublisher(t)

	require.NoError(t, p.Publish(context.Background(), "garage", garageSpec(), nil))

	msgs := f.Published(p.ConfigTopic("garage"))
	require.Len(t, msgs, 1)
	assert.True(t, msgs[0].Retain)
}

func TestConfigTopicFollowsDeviceDiscoveryShape(t *testing.T) {
	// Documented topic: <discovery_prefix>/device/<object_id>/config
	_, p := newPublisher(t)
	assert.Equal(t, "homeassistant/device/garage/config", p.ConfigTopic("garage"))
}

func TestDeleteClearsTheRetainedConfigAndEveryStateTopic(t *testing.T) {
	// Removing a whole device is one empty retained payload to its discovery
	// topic. State topics are retained separately and would otherwise linger.
	f, p := newPublisher(t)
	ctx := context.Background()

	require.NoError(t, p.Publish(ctx, "garage", garageSpec(), nil))
	require.NoError(t, p.ReportState(ctx, "garage", "open", "ON"))
	require.NoError(t, p.ReportAvailability(ctx, "garage", true))

	require.NoError(t, p.Delete(ctx, "garage", map[string]kubeassistantv1.Platform{
		"open":     kubeassistantv1.PlatformSwitch,
		"humidity": kubeassistantv1.PlatformSensor,
	}))

	_, retained := f.Retained(p.ConfigTopic("garage"))
	assert.False(t, retained, "discovery config still retained after Delete")
	_, retained = f.Retained(StateTopic("garage", "open"))
	assert.False(t, retained, "state topic still retained after Delete")
	_, retained = f.Retained(AvailabilityTopic("garage"))
	assert.False(t, retained, "availability topic still retained after Delete")
}

func TestReportStateIsRetained(t *testing.T) {
	// Home Assistant restores entity state from retained messages, so a
	// non-retained state leaves entities unknown after a restart.
	f, p := newPublisher(t)

	require.NoError(t, p.ReportState(context.Background(), "garage", "open", "ON"))

	payload, retained := f.Retained(StateTopic("garage", "open"))
	require.True(t, retained)
	assert.Equal(t, "ON", string(payload))
}

func TestReportAvailabilityUsesHomeAssistantPayloads(t *testing.T) {
	f, p := newPublisher(t)
	ctx := context.Background()

	require.NoError(t, p.ReportAvailability(ctx, "garage", true))
	payload, _ := f.Retained(AvailabilityTopic("garage"))
	assert.Equal(t, PayloadOnline, string(payload))

	require.NoError(t, p.ReportAvailability(ctx, "garage", false))
	payload, _ = f.Retained(AvailabilityTopic("garage"))
	assert.Equal(t, PayloadOffline, string(payload))
}

func TestEveryDeviceDependsOnOperatorAvailability(t *testing.T) {
	// MQTT allows a connection exactly one Last Will, so per-device wills are
	// impossible. Every device instead lists the shared operator topic
	// alongside its own with availability_mode "all", which lets a single
	// broker-delivered will mark everything we serve unavailable at once.
	config := Render("garage", garageSpec(), nil)

	availability, ok := config["availability"].([]map[string]any)
	require.True(t, ok, "availability must be a list: %v", config["availability"])

	topics := make([]string, 0, len(availability))
	for _, entry := range availability {
		topics = append(topics, entry["topic"].(string))
	}
	assert.Contains(t, topics, AvailabilityTopic("garage"))
	assert.Contains(t, topics, OperatorAvailabilityTopic)
	assert.Equal(t, "all", config["availability_mode"],
		"either topic going offline must make the entity unavailable")
}

func TestOperatorAvailabilityIsSharedAndRetained(t *testing.T) {
	f, p := newPublisher(t)
	ctx := context.Background()

	require.NoError(t, p.ReportOperatorAvailability(ctx, true))
	payload, retained := f.Retained(OperatorAvailabilityTopic)
	require.True(t, retained, "Home Assistant reads availability on its next start")
	assert.Equal(t, PayloadOnline, string(payload))

	require.NoError(t, p.ReportOperatorAvailability(ctx, false))
	payload, _ = f.Retained(OperatorAvailabilityTopic)
	assert.Equal(t, PayloadOffline, string(payload))
}

func TestOperatorAvailabilityTopicIsNotDeviceSpecific(t *testing.T) {
	assert.NotEqual(t, AvailabilityTopic("garage"), OperatorAvailabilityTopic)
	assert.NotContains(t, OperatorAvailabilityTopic, "garage")
}

func TestDeleteClearsEveryControlsStateTopic(t *testing.T) {
	f, p := newPublisher(t)
	ctx := context.Background()
	require.NoError(t, p.ReportChannelState(ctx, "thermostat", "hvac", "mode", "heat"))
	require.NoError(t, p.ReportChannelState(ctx, "thermostat", "hvac", "temperature", "21"))

	require.NoError(t, p.Delete(ctx, "thermostat", map[string]kubeassistantv1.Platform{"hvac": kubeassistantv1.PlatformClimate}))

	_, retained := f.Retained("kubeassistant/thermostat/hvac/mode/state")
	assert.False(t, retained)
	_, retained = f.Retained("kubeassistant/thermostat/hvac/temperature/state")
	assert.False(t, retained)
}

func TestCommandFiltersMatchEveryCommandTopicAndNoStateTopic(t *testing.T) {
	matches := func(topic string) bool {
		for _, filter := range CommandFilters() {
			if mqttbroker.Match(topic, filter) {
				return true
			}
		}
		return false
	}

	assert.True(t, matches("kubeassistant/ns_home_media_jellyfin/replicas/set"))
	assert.True(t, matches("kubeassistant/ns_home_media_jellyfin/hvac/mode/set"))
	assert.False(t, matches("kubeassistant/ns_home_media_jellyfin/replicas/state"))
	assert.False(t, matches("kubeassistant/ns_home_media_jellyfin/hvac/mode/state"))
	assert.False(t, matches("kubeassistant/ns_home_media_jellyfin/availability"))
}

func TestParseCommandTopic(t *testing.T) {
	command, ok := ParseCommandTopic("kubeassistant/ns_home_media_jellyfin/replicas/set")
	assert.True(t, ok)
	assert.Equal(t, Command{DeviceID: "ns_home_media_jellyfin", Slot: "replicas"}, command)

	command, ok = ParseCommandTopic("kubeassistant/cluster_heating_lounge/hvac/mode/set")
	assert.True(t, ok)
	assert.Equal(t, Command{DeviceID: "cluster_heating_lounge", Slot: "hvac", Channel: "mode"}, command)

	for _, topic := range []string{
		"kubeassistant/dev/slot/state",
		"kubeassistant/dev/set",
		"other/dev/slot/set",
		"kubeassistant/dev/slot/a/b/set",
	} {
		_, ok := ParseCommandTopic(topic)
		assert.False(t, ok, topic)
	}
}

func TestParseCommandTopicInvertsChannelCommandTopic(t *testing.T) {
	command, ok := ParseCommandTopic(ChannelCommandTopic("dev", "slot", "fan_mode"))

	assert.True(t, ok)
	assert.Equal(t, Command{DeviceID: "dev", Slot: "slot", Channel: "fan_mode"}, command)
}
