// Code generated from homeassistant-go's MQTT configuration types. DO NOT EDIT.
package v1

// Platform is a Home Assistant domain.
//
// The list is derived from homeassistant-go, whose configuration types are generated
// from Home Assistant's code, so it follows what Home Assistant accepts as of
// the release pinned in UPSTREAM.md.
// +kubebuilder:validation:Enum=alarm_control_panel;binary_sensor;button;camera;climate;cover;date;datetime;device_tracker;device_trigger;event;fan;humidifier;image;infrared;lawn_mower;light;lock;notify;number;scene;select;sensor;siren;switch;tag;text;time;update;vacuum;valve;water_heater
type Platform string

const (
	// PlatformAlarmControlPanel is Home Assistant's "alarm_control_panel" domain.
	PlatformAlarmControlPanel Platform = "alarm_control_panel"
	// PlatformBinarySensor is Home Assistant's "binary_sensor" domain.
	PlatformBinarySensor Platform = "binary_sensor"
	// PlatformButton is Home Assistant's "button" domain.
	PlatformButton Platform = "button"
	// PlatformCamera is Home Assistant's "camera" domain.
	PlatformCamera Platform = "camera"
	// PlatformClimate is Home Assistant's "climate" domain.
	PlatformClimate Platform = "climate"
	// PlatformCover is Home Assistant's "cover" domain.
	PlatformCover Platform = "cover"
	// PlatformDate is Home Assistant's "date" domain.
	PlatformDate Platform = "date"
	// PlatformDatetime is Home Assistant's "datetime" domain.
	PlatformDatetime Platform = "datetime"
	// PlatformDeviceTracker is Home Assistant's "device_tracker" domain.
	PlatformDeviceTracker Platform = "device_tracker"
	// PlatformDeviceTrigger is Home Assistant's "device_trigger" domain.
	PlatformDeviceTrigger Platform = "device_trigger"
	// PlatformEvent is Home Assistant's "event" domain.
	PlatformEvent Platform = "event"
	// PlatformFan is Home Assistant's "fan" domain.
	PlatformFan Platform = "fan"
	// PlatformHumidifier is Home Assistant's "humidifier" domain.
	PlatformHumidifier Platform = "humidifier"
	// PlatformImage is Home Assistant's "image" domain.
	PlatformImage Platform = "image"
	// PlatformInfrared is Home Assistant's "infrared" domain.
	PlatformInfrared Platform = "infrared"
	// PlatformLawnMower is Home Assistant's "lawn_mower" domain.
	PlatformLawnMower Platform = "lawn_mower"
	// PlatformLight is Home Assistant's "light" domain.
	PlatformLight Platform = "light"
	// PlatformLock is Home Assistant's "lock" domain.
	PlatformLock Platform = "lock"
	// PlatformNotify is Home Assistant's "notify" domain.
	PlatformNotify Platform = "notify"
	// PlatformNumber is Home Assistant's "number" domain.
	PlatformNumber Platform = "number"
	// PlatformScene is Home Assistant's "scene" domain.
	PlatformScene Platform = "scene"
	// PlatformSelect is Home Assistant's "select" domain.
	PlatformSelect Platform = "select"
	// PlatformSensor is Home Assistant's "sensor" domain.
	PlatformSensor Platform = "sensor"
	// PlatformSiren is Home Assistant's "siren" domain.
	PlatformSiren Platform = "siren"
	// PlatformSwitch is Home Assistant's "switch" domain.
	PlatformSwitch Platform = "switch"
	// PlatformTag is Home Assistant's "tag" domain.
	PlatformTag Platform = "tag"
	// PlatformText is Home Assistant's "text" domain.
	PlatformText Platform = "text"
	// PlatformTime is Home Assistant's "time" domain.
	PlatformTime Platform = "time"
	// PlatformUpdate is Home Assistant's "update" domain.
	PlatformUpdate Platform = "update"
	// PlatformVacuum is Home Assistant's "vacuum" domain.
	PlatformVacuum Platform = "vacuum"
	// PlatformValve is Home Assistant's "valve" domain.
	PlatformValve Platform = "valve"
	// PlatformWaterHeater is Home Assistant's "water_heater" domain.
	PlatformWaterHeater Platform = "water_heater"
)

// platformCommands lists the independent control channels of each domain.
//
// A domain is not simply controllable or not. climate has no plain command
// topic at all, but ten named ones; cover has a plain topic and a tilt one.
// An empty channel name is a domain's plain command topic.
var platformCommands = map[Platform][]string{
	PlatformAlarmControlPanel: {""},
	PlatformButton:            {""},
	PlatformClimate:           {"fan_mode", "mode", "power", "preset_mode", "swing_horizontal_mode", "swing_mode", "target_humidity", "temperature", "temperature_high", "temperature_low"},
	PlatformCover:             {"", "tilt"},
	PlatformDate:              {""},
	PlatformDatetime:          {""},
	PlatformFan:               {"", "direction", "oscillation", "percentage", "preset_mode"},
	PlatformHumidifier:        {"", "mode", "target_humidity"},
	PlatformInfrared:          {""},
	PlatformLawnMower:         {"dock", "pause", "start_mowing", "stop"},
	PlatformLight:             {"", "brightness", "color_temp", "effect", "hs", "rgb", "rgbw", "rgbww", "white", "xy"},
	PlatformLock:              {""},
	PlatformNotify:            {""},
	PlatformNumber:            {""},
	PlatformScene:             {""},
	PlatformSelect:            {""},
	PlatformSiren:             {""},
	PlatformSwitch:            {""},
	PlatformText:              {""},
	PlatformTime:              {""},
	PlatformUpdate:            {""},
	PlatformVacuum:            {"", "clean_segments", "send"},
	PlatformValve:             {""},
	PlatformWaterHeater:       {"mode", "power", "temperature"},
}

// readOnlyPlatforms are the domains Home Assistant never sends commands to.
var readOnlyPlatforms = []Platform{
	PlatformBinarySensor,
	PlatformCamera,
	PlatformDeviceTracker,
	PlatformDeviceTrigger,
	PlatformEvent,
	PlatformImage,
	PlatformSensor,
	PlatformTag,
}

// Controllable reports whether Home Assistant can send this domain a command.
//
// It decides whether a slot of this platform gets a desired value in spec as
// well as an observed one in status, and whether its discovery config
// advertises a command topic. Deriving both from one place is what stops them
// disagreeing.
func (p Platform) Controllable() bool { return len(platformCommands[p]) > 0 }

// Commands returns the domain's control channel names. An empty string is the
// domain's plain command topic.
func (p Platform) Commands() []string {
	commands := platformCommands[p]
	out := make([]string, len(commands))
	copy(out, commands)
	return out
}

// SingleChannel reports whether the domain has exactly one unnamed control, so
// a slot's desired value can be a plain string rather than a structure.
func (p Platform) SingleChannel() bool {
	commands := platformCommands[p]
	return len(commands) == 1 && commands[0] == ""
}

// Known reports whether the platform is one Home Assistant defines.
func (p Platform) Known() bool {
	if _, controllable := platformCommands[p]; controllable {
		return true
	}
	for _, known := range readOnlyPlatforms {
		if p == known {
			return true
		}
	}
	return false
}
