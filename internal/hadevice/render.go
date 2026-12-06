// Package hadevice serves Kubernetes-declared devices to Home Assistant over
// MQTT device discovery.
//
// It renders a device spec into the discovery payload Home Assistant expects,
// publishes it retained, and implements the removal protocol the Home
// Assistant documentation specifies. It has no Kubernetes client dependency,
// so it is exercised end to end against an in-memory broker.
package hadevice

import (
	"sort"
	"strings"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
)

// OriginName is stamped into the origin section of every discovery config we
// publish, and it is the only value the orphan sweep will act on.
//
// This is load bearing in both directions. Too narrow and the sweep leaves our
// own orphaned entities behind; too broad and it deletes devices belonging to
// zigbee2mqtt, ESPHome or Tasmota, which share the same discovery tree.
const OriginName = "kubeassistant"

// topicRoot is the prefix for every state and command topic we serve. It is
// deliberately distinct from the discovery prefix and from any plausible
// mqtt_statestream base topic.
const topicRoot = "kubeassistant"

// StateTopic is where a component's state is published, retained.
func StateTopic(deviceID, slot string) string {
	return topicRoot + "/" + deviceID + "/" + slot + "/state"
}

// CommandTopic is where Home Assistant publishes commands for a component.
func CommandTopic(deviceID, slot string) string {
	return topicRoot + "/" + deviceID + "/" + slot + "/set"
}

// ChannelStateTopic is where one control of a multi-control component reports
// its state, for example a climate slot's mode or target temperature.
func ChannelStateTopic(deviceID, slot, channel string) string {
	if channel == "" {
		return StateTopic(deviceID, slot)
	}
	return topicRoot + "/" + deviceID + "/" + slot + "/" + channel + "/state"
}

// ChannelCommandTopic is where Home Assistant publishes commands for one
// control of a multi-control component.
func ChannelCommandTopic(deviceID, slot, channel string) string {
	if channel == "" {
		return CommandTopic(deviceID, slot)
	}
	return topicRoot + "/" + deviceID + "/" + slot + "/" + channel + "/set"
}

// CommandFilters are the MQTT filters matching every command topic we serve:
// a plain control's and a named control's. Neither matches a state or
// availability topic, so subscribing to them does not replay our own retained
// state.
func CommandFilters() []string {
	return []string{topicRoot + "/+/+/set", topicRoot + "/+/+/+/set"}
}

// Command identifies the control a command topic addresses.
type Command struct {
	DeviceID string
	Slot     string
	// Channel is the named control, or "" for the domain's plain one.
	Channel string
}

// ParseCommandTopic inverts ChannelCommandTopic.
func ParseCommandTopic(topic string) (Command, bool) {
	rest, found := strings.CutPrefix(topic, topicRoot+"/")
	if !found {
		return Command{}, false
	}
	rest, found = strings.CutSuffix(rest, "/set")
	if !found {
		return Command{}, false
	}
	parts := strings.Split(rest, "/")
	for _, part := range parts {
		if part == "" {
			return Command{}, false
		}
	}
	switch len(parts) {
	case 2:
		return Command{DeviceID: parts[0], Slot: parts[1]}, true
	case 3:
		return Command{DeviceID: parts[0], Slot: parts[1], Channel: parts[2]}, true
	}
	return Command{}, false
}

// AvailabilityTopic is where the device reports online or offline.
func AvailabilityTopic(deviceID string) string {
	return topicRoot + "/" + deviceID + "/availability"
}

// OperatorAvailabilityTopic is where kubeassistant itself reports online or
// offline, for the whole process rather than any one device.
//
// Every served device lists this topic alongside its own, so registering it as
// the MQTT Last Will makes one broker-side message mark every entity we serve
// unavailable when the process dies without a clean disconnect. Per-device
// wills would not work: MQTT allows a connection exactly one.
const OperatorAvailabilityTopic = topicRoot + "/availability"

// Config is a JSON-serializable device discovery payload.
type Config map[string]any

// Render builds the device discovery payload for spec.
//
// slots restricts which components are emitted; nil emits all of them.
func Render(deviceID string, spec kubeassistantv1.DeviceSpec, slots []string) Config {
	wanted := map[string]bool{}
	for _, slot := range slots {
		wanted[slot] = true
	}

	components := map[string]any{}
	for slot, c := range spec.Components {
		if slots != nil && !wanted[slot] {
			continue
		}
		components[slot] = renderComponent(deviceID, slot, c)
	}

	config := renderRoot(deviceID, spec)
	config["components"] = components
	return config
}

// RenderRemoval builds the first payload of the two-publish component removal
// protocol: every surviving component in full, and each removed slot reduced
// to its platform alone.
//
// The platform field remains mandatory in a deletion payload, and survivors
// must be sent complete -- a survivor rendered with its options omitted would
// be removed along with the intended target.
//
// removed carries the platform explicitly because the usual case is a
// component already deleted from spec, whose platform is only recoverable from
// what was last published.
func RenderRemoval(deviceID string, spec kubeassistantv1.DeviceSpec, removed map[string]kubeassistantv1.Platform) Config {
	components := map[string]any{}
	for slot, c := range spec.Components {
		if _, gone := removed[slot]; gone {
			continue
		}
		components[slot] = renderComponent(deviceID, slot, c)
	}
	for slot, platform := range removed {
		components[slot] = map[string]any{"p": string(platform)}
	}

	config := renderRoot(deviceID, spec)
	config["components"] = components
	return config
}

// renderRoot builds the sections shared by every payload: the device registry
// block, our origin, availability and QoS.
func renderRoot(deviceID string, spec kubeassistantv1.DeviceSpec) Config {
	return Config{
		"device": renderDevice(deviceID, spec.Device),
		"origin": map[string]any{"name": OriginName},
		"availability": []map[string]any{
			{"topic": AvailabilityTopic(deviceID)},
			{"topic": OperatorAvailabilityTopic},
		},
		// Both topics must say online. The device topic covers the device
		// being retracted; the operator topic covers the process dying, which
		// is delivered by the broker as our Last Will.
		"availability_mode": "all",
		"qos":               1,
	}
}

func renderDevice(deviceID string, details kubeassistantv1.DeviceDetails) map[string]any {
	device := map[string]any{
		"identifiers": []string{OriginName + "_" + deviceID},
		"name":        details.Name,
	}
	// Optional fields are omitted rather than zeroed: Home Assistant treats a
	// present-but-empty option differently from an absent one.
	setIfNotEmpty(device, "manufacturer", details.Manufacturer)
	setIfNotEmpty(device, "model", details.Model)
	setIfNotEmpty(device, "sw_version", details.SoftwareVersion)
	setIfNotEmpty(device, "serial_number", details.SerialNumber)
	setIfNotEmpty(device, "suggested_area", details.SuggestedArea)
	return device
}

func renderComponent(deviceID, slot string, c kubeassistantv1.Component) map[string]any {
	component := map[string]any{}

	// The domain's own configuration goes down first, so the identity and
	// topic defaults below can still override a caller who set them, and the
	// common shorthand fields win over their domain-specific equivalents.
	for key, value := range c.Options.ForPlatform(c.Platform) {
		component[key] = value
	}

	// Identity and topics are derived, and they overwrite anything the domain
	// options set.
	//
	// This is the one place the "everything is settable" rule does not hold,
	// and the reason is that kubeassistant is the publisher for a served
	// device. It reports state to StateTopic and subscribes commands on
	// CommandTopic; an entity announcing different ones would be announced,
	// validated, and then never receive anything. unique_id is the same
	// problem in another guise -- it is what the entity index and the orphan
	// sweep correlate on, so a caller-chosen value silently breaks both.
	//
	// Mirroring an existing Home Assistant device, where the topics belong to
	// somebody else, is a different job and goes through the discovered path.
	component["p"] = string(c.Platform)
	component["unique_id"] = deviceID + "_" + slot
	component["state_topic"] = StateTopic(deviceID, slot)

	setIfNotEmpty(component, "name", c.Name)
	setIfNotEmpty(component, "device_class", c.DeviceClass)
	setIfNotEmpty(component, "unit_of_measurement", c.UnitOfMeasurement)
	setIfNotEmpty(component, "state_class", c.StateClass)
	setIfNotEmpty(component, "icon", c.Icon)
	setIfNotEmpty(component, "entity_category", c.EntityCategory)

	// Only controllable platforms advertise command topics. Advertising one
	// for a sensor would make Home Assistant offer a control that goes
	// nowhere.
	//
	// A domain with several controls needs one pair of topics per control:
	// climate's mode_command_topic, temperature_command_topic and the rest.
	// Announcing only a plain command_topic would leave ten of its eleven
	// controls inert.
	for _, channel := range c.Platform.Commands() {
		writable, served := true, true
		if c.Channels != nil {
			writable, served = c.Channels[channel]
		}
		if !served {
			continue
		}
		component[channelKey(channel, "state_topic")] = ChannelStateTopic(deviceID, slot, channel)
		// A plain control's command_topic is a required key in Home
		// Assistant: without it a read-only number or switch is rejected and
		// never appears. It is announced, and the router routes nothing from
		// it, so a command there is dropped. A named control's command topic
		// is optional, and left out when read-only.
		if writable || channel == "" {
			component[channelKey(channel, "command_topic")] = ChannelCommandTopic(deviceID, slot, channel)
		}
	}
	return component
}

// channelKey names a control's topic field the way Home Assistant does:
// "command_topic" for a domain's plain control, "mode_command_topic" for a
// named one.
func channelKey(channel, suffix string) string {
	if channel == "" {
		return suffix
	}
	return channel + "_" + suffix
}

func setIfNotEmpty(m map[string]any, key, value string) {
	if value != "" {
		m[key] = value
	}
}

// SortedSlots returns component slot names in a stable order, so a reconcile
// that changes nothing produces a byte-identical payload rather than
// republishing endlessly.
func SortedSlots(spec kubeassistantv1.DeviceSpec) []string {
	slots := make([]string, 0, len(spec.Components))
	for slot := range spec.Components {
		slots = append(slots, slot)
	}
	sort.Strings(slots)
	return slots
}
