package hadevice

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
)

// garageSpec is a device with one controllable and one read-only component,
// which is the minimum shape that exercises both halves of the rendering.
func garageSpec() kubeassistantv1.DeviceSpec {
	return kubeassistantv1.DeviceSpec{
		Device: kubeassistantv1.DeviceDetails{
			Name:         "Main Garage",
			Manufacturer: "kubeassistant",
			Model:        "garage-door",
		},
		Components: map[string]kubeassistantv1.Component{
			"open": {
				Platform:        kubeassistantv1.PlatformSwitch,
				ComponentConfig: kubeassistantv1.ComponentConfig{Name: "Open"},
			},
			"humidity": {
				Platform:        kubeassistantv1.PlatformSensor,
				ComponentConfig: kubeassistantv1.ComponentConfig{Name: "Humidity", UnitOfMeasurement: "%"},
			},
		},
	}
}

// components extracts the components map from a rendered config.
func components(t *testing.T, c Config) map[string]any {
	t.Helper()
	raw, ok := c["components"]
	require.True(t, ok, "config has no components section")
	cmps, ok := raw.(map[string]any)
	require.True(t, ok, "components is not a map")
	return cmps
}

// component extracts one component from a rendered config.
func component(t *testing.T, c Config, slot string) map[string]any {
	t.Helper()
	raw, ok := components(t, c)[slot]
	require.True(t, ok, "no component %q", slot)
	cmp, ok := raw.(map[string]any)
	require.True(t, ok, "component %q is not a map", slot)
	return cmp
}

// The Home Assistant MQTT integration documentation states that a device
// discovery payload has three mandatory root sections: device (dev), origin
// (o) and components (cmps), and that each component carries platform (p)
// plus its entity options.
func TestRenderHasTheThreeMandatoryRootSections(t *testing.T) {
	config := Render("garage", garageSpec(), nil)

	for _, section := range []string{"device", "origin", "components"} {
		assert.Contains(t, config, section, "missing mandatory root section")
	}
}

func TestRenderCarriesPlatformOnEveryComponent(t *testing.T) {
	// platform is mandatory on every component, and Home Assistant rejects a
	// component without it.
	config := Render("garage", garageSpec(), nil)

	for slot := range components(t, config) {
		assert.Equal(t, string(garageSpec().Components[slot].Platform), component(t, config, slot)["p"],
			"component %q must declare its platform", slot)
	}
}

func TestRenderGivesCommandTopicsOnlyToControllableComponents(t *testing.T) {
	config := Render("garage", garageSpec(), nil)

	assert.Equal(t, "kubeassistant/garage/open/set", component(t, config, "open")["command_topic"],
		"a switch must be commandable")
	assert.NotContains(t, component(t, config, "humidity"), "command_topic",
		"a sensor is read-only and must not advertise a command topic")
}

func TestAReadOnlyPlainControlStillAnnouncesItsCommandTopic(t *testing.T) {
	// Home Assistant 2026.11.3 rejects a number, switch or other
	// MQTT_RW_SCHEMA domain without command_topic ("required key not
	// provided"), so a read-only one would never appear. The topic is
	// announced and nothing is routed from it.
	spec := kubeassistantv1.DeviceSpec{
		Device: kubeassistantv1.DeviceDetails{Name: "Jellyfin"},
		Components: map[string]kubeassistantv1.Component{
			"ready": {Platform: kubeassistantv1.PlatformNumber, Channels: map[string]bool{"": false}},
		},
	}

	ready := component(t, Render("dev", spec, nil), "ready")

	assert.Equal(t, "kubeassistant/dev/ready/set", ready["command_topic"])
	assert.Equal(t, "kubeassistant/dev/ready/state", ready["state_topic"])
}

func TestRenderAnnouncesOnlyTheListedControls(t *testing.T) {
	spec := kubeassistantv1.DeviceSpec{
		Device: kubeassistantv1.DeviceDetails{Name: "Thermostat"},
		Components: map[string]kubeassistantv1.Component{
			"hvac": {Platform: kubeassistantv1.PlatformClimate, Channels: map[string]bool{
				"mode":        true,
				"temperature": false,
			}},
		},
	}

	hvac := component(t, Render("dev", spec, nil), "hvac")

	assert.Equal(t, "kubeassistant/dev/hvac/mode/set", hvac["mode_command_topic"])
	assert.Equal(t, "kubeassistant/dev/hvac/mode/state", hvac["mode_state_topic"])
	assert.NotContains(t, hvac, "temperature_command_topic", "a read-only control takes no commands")
	assert.Equal(t, "kubeassistant/dev/hvac/temperature/state", hvac["temperature_state_topic"])
	assert.NotContains(t, hvac, "fan_mode_command_topic", "a control nothing feeds is not announced")
	assert.NotContains(t, hvac, "fan_mode_state_topic", "a control nothing feeds is not announced")
}

func TestRenderGivesStateTopicsToEveryComponent(t *testing.T) {
	config := Render("garage", garageSpec(), nil)

	assert.Equal(t, "kubeassistant/garage/open/state", component(t, config, "open")["state_topic"])
	assert.Equal(t, "kubeassistant/garage/humidity/state", component(t, config, "humidity")["state_topic"])
}

func TestRenderStampsOurOriginName(t *testing.T) {
	// The orphan sweep deletes retained configs by matching origin.name. If
	// this value drifts, the sweep either misses our own orphans or -- far
	// worse -- starts matching somebody else's devices.
	config := Render("garage", garageSpec(), nil)

	origin, ok := config["origin"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, OriginName, origin["name"])
}

func TestRenderCarriesDeviceRegistryFields(t *testing.T) {
	config := Render("garage", garageSpec(), nil)

	device, ok := config["device"].(map[string]any)
	require.True(t, ok)
	assert.Equal(t, "Main Garage", device["name"])
	assert.Equal(t, "kubeassistant", device["manufacturer"])
	assert.Equal(t, "garage-door", device["model"])
	assert.Contains(t, device, "identifiers", "a device needs identifiers to be registered")
}

func TestRenderOmitsEmptyOptionalFields(t *testing.T) {
	// Home Assistant treats a present-but-empty option differently from an
	// absent one, so optional fields must be omitted rather than zeroed.
	spec := kubeassistantv1.DeviceSpec{
		Device:     kubeassistantv1.DeviceDetails{Name: "Bare"},
		Components: map[string]kubeassistantv1.Component{"reading": {Platform: kubeassistantv1.PlatformSensor}},
	}
	config := Render("bare", spec, nil)

	device := config["device"].(map[string]any)
	assert.NotContains(t, device, "manufacturer")
	assert.NotContains(t, device, "model")

	cmp := component(t, config, "reading")
	assert.NotContains(t, cmp, "device_class")
	assert.NotContains(t, cmp, "unit_of_measurement")
	assert.NotContains(t, cmp, "icon")
}

func TestDomainOptionsReachTheWire(t *testing.T) {
	// Without this, `options` would be declarable and inert: accepted by the
	// API server, validated, and then silently never published.
	spec := kubeassistantv1.DeviceSpec{
		Device: kubeassistantv1.DeviceDetails{Name: "Main Garage"},
		Components: map[string]kubeassistantv1.Component{
			"open": {
				Platform: kubeassistantv1.PlatformSwitch,
				Options: &kubeassistantv1.DomainConfig{
					Switch: &kubeassistantv1.SwitchConfig{
						PayloadOn:  ptr("OPEN"),
						PayloadOff: ptr("CLOSE"),
						Optimistic: ptrBool(false),
					},
				},
			},
		},
	}

	config := Render("garage", spec, nil)
	open := component(t, config, "open")

	assert.Equal(t, "OPEN", open["payload_on"], "domain options must be published")
	assert.Equal(t, "CLOSE", open["payload_off"])
	assert.Equal(t, false, open["optimistic"])
}

func TestDerivedIdentityWinsOverDomainOptions(t *testing.T) {
	// unique_id and the platform are how kubeassistant recognises what it
	// published. Letting a caller overwrite them would break the orphan sweep
	// and the entity index.
	spec := kubeassistantv1.DeviceSpec{
		Device: kubeassistantv1.DeviceDetails{Name: "Main Garage"},
		Components: map[string]kubeassistantv1.Component{
			"open": {
				Platform: kubeassistantv1.PlatformSwitch,
				Options: &kubeassistantv1.DomainConfig{
					Switch: &kubeassistantv1.SwitchConfig{UniqueId: ptr("hijacked")},
				},
			},
		},
	}

	open := component(t, Render("garage", spec, nil), "open")

	assert.Equal(t, "garage_open", open["unique_id"])
	assert.Equal(t, "switch", open["p"])
}

func TestAMultiControlDomainAnnouncesEveryControlsTopics(t *testing.T) {
	// climate has ten command topics. Announcing only a plain command_topic
	// would leave the entity created and all but one control inert, with
	// nothing failing to say so.
	spec := kubeassistantv1.DeviceSpec{
		Device: kubeassistantv1.DeviceDetails{Name: "Thermostat"},
		Components: map[string]kubeassistantv1.Component{
			"hvac": {Platform: kubeassistantv1.PlatformClimate},
		},
	}

	hvac := component(t, Render("home-thermostat", spec, nil), "hvac")

	for _, control := range []string{"mode", "temperature", "fan_mode", "preset_mode"} {
		assert.Equal(t, ChannelCommandTopic("home-thermostat", "hvac", control),
			hvac[control+"_command_topic"], "climate control %q needs a command topic", control)
		assert.Equal(t, ChannelStateTopic("home-thermostat", "hvac", control),
			hvac[control+"_state_topic"], "climate control %q needs a state topic", control)
	}
}

func TestAControlsTopicsAreDistinctPerControl(t *testing.T) {
	// Two controls sharing a topic would make setting one appear to set both.
	seen := map[string]string{}
	for _, control := range []string{"", "mode", "temperature", "fan_mode"} {
		topic := ChannelCommandTopic("dev", "slot", control)
		previous, collided := seen[topic]
		require.False(t, collided, "controls %q and %q share topic %q", control, previous, topic)
		seen[topic] = control
	}
}

func TestThePlainControlKeepsTheUnprefixedTopics(t *testing.T) {
	// cover has a plain command topic alongside a tilt one, and Home Assistant
	// expects the plain one under command_topic, not _command_topic.
	assert.Equal(t, CommandTopic("dev", "slot"), ChannelCommandTopic("dev", "slot", ""))
	assert.Equal(t, StateTopic("dev", "slot"), ChannelStateTopic("dev", "slot", ""))
}

func TestServedTopicsAreDerivedNotOverridable(t *testing.T) {
	// kubeassistant is the publisher for a served device: it reports state to
	// StateTopic and listens on CommandTopic. An entity announcing a different
	// state topic would be created, validated, and then never receive
	// anything -- a silent failure, since nothing errors and the entity simply
	// stays unknown forever.
	spec := kubeassistantv1.DeviceSpec{
		Device: kubeassistantv1.DeviceDetails{Name: "Main Garage"},
		Components: map[string]kubeassistantv1.Component{
			"open": {
				Platform: kubeassistantv1.PlatformSwitch,
				Options: &kubeassistantv1.DomainConfig{
					Switch: &kubeassistantv1.SwitchConfig{
						StateTopic:   ptr("somewhere/else"),
						CommandTopic: ptr("somewhere/else/set"),
					},
				},
			},
		},
	}

	open := component(t, Render("garage", spec, nil), "open")

	assert.Equal(t, StateTopic("garage", "open"), open["state_topic"],
		"the topic we publish to must be the topic we announce")
	assert.Equal(t, CommandTopic("garage", "open"), open["command_topic"],
		"the topic we listen on must be the topic we announce")
}

func TestCommonFieldsWinOverDomainOptions(t *testing.T) {
	// The shorthand and the full surface can both set an icon. A value set
	// twice must resolve the same way every time.
	spec := kubeassistantv1.DeviceSpec{
		Device: kubeassistantv1.DeviceDetails{Name: "Main Garage"},
		Components: map[string]kubeassistantv1.Component{
			"open": {
				Platform:        kubeassistantv1.PlatformSwitch,
				ComponentConfig: kubeassistantv1.ComponentConfig{Icon: "mdi:shorthand"},
				Options: &kubeassistantv1.DomainConfig{
					Switch: &kubeassistantv1.SwitchConfig{Icon: ptr("mdi:domain")},
				},
			},
		},
	}

	open := component(t, Render("garage", spec, nil), "open")

	assert.Equal(t, "mdi:shorthand", open["icon"])
}

func TestOptionsForAnotherDomainAreIgnored(t *testing.T) {
	// The union is discriminated by platform. A climate block on a switch slot
	// is a mistake, and publishing it would produce an entity Home Assistant
	// rejects.
	spec := kubeassistantv1.DeviceSpec{
		Device: kubeassistantv1.DeviceDetails{Name: "Main Garage"},
		Components: map[string]kubeassistantv1.Component{
			"open": {
				Platform: kubeassistantv1.PlatformSwitch,
				Options: &kubeassistantv1.DomainConfig{
					Climate: &kubeassistantv1.ClimateConfig{ModeCommandTopic: ptr("nonsense")},
				},
			},
		},
	}

	open := component(t, Render("garage", spec, nil), "open")

	assert.NotContains(t, open, "mode_command_topic")
}

func ptr(s string) *string { return &s }
func ptrBool(b bool) *bool { return &b }

func TestRenderRestrictsToRequestedSlots(t *testing.T) {
	config := Render("garage", garageSpec(), []string{"open"})

	assert.Len(t, components(t, config), 1)
	assert.Contains(t, components(t, config), "open")
}

// The documentation's component-removal procedure requires the removed
// component to be published carrying only its platform, with every surviving
// component sent in full. The platform field remains mandatory even in a
// deletion payload.
func TestRenderRemovalReducesRemovedComponentToItsPlatform(t *testing.T) {
	config := RenderRemoval("garage", garageSpec(), map[string]kubeassistantv1.Platform{
		"humidity": kubeassistantv1.PlatformSensor,
	})

	removed := component(t, config, "humidity")
	assert.Len(t, removed, 1, "a removal entry carries the platform and nothing else")
	assert.Equal(t, "sensor", removed["p"])
}

func TestRenderRemovalKeepsSurvivorsInFull(t *testing.T) {
	config := RenderRemoval("garage", garageSpec(), map[string]kubeassistantv1.Platform{
		"humidity": kubeassistantv1.PlatformSensor,
	})

	survivor := component(t, config, "open")
	assert.Equal(t, "kubeassistant/garage/open/set", survivor["command_topic"],
		"omitting a survivor's options would remove it too")
	assert.Equal(t, "Open", survivor["name"])
}

func TestRenderRemovalHandlesSlotsAbsentFromSpec(t *testing.T) {
	// The common case: the component was deleted from spec, so its platform
	// comes from what we last published rather than from the current object.
	spec := garageSpec()
	delete(spec.Components, "humidity")

	config := RenderRemoval("garage", spec, map[string]kubeassistantv1.Platform{
		"humidity": kubeassistantv1.PlatformSensor,
	})

	assert.Equal(t, "sensor", component(t, config, "humidity")["p"])
	assert.Contains(t, components(t, config), "open")
}

func TestRenderedConfigIsJSONSerializable(t *testing.T) {
	_, err := json.Marshal(Render("garage", garageSpec(), nil))
	require.NoError(t, err)
}

func TestSortedSlotsIsStable(t *testing.T) {
	// Publishing must be deterministic: an unstable component order would
	// produce a different payload on every reconcile and republish endlessly.
	assert.Equal(t, []string{"humidity", "open"}, SortedSlots(garageSpec()))
}
