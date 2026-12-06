package hamirror

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// Command is what a HomeAssistantDevice asks of one entity: a state, a
// service, or both, with service data.
type Command struct {
	State   string
	Service string
	// Data values are read as JSON when they parse, and as strings otherwise.
	Data map[string]string
}

// Hash identifies a command, so it is sent once per change rather than once
// per reconcile.
func (c Command) Hash() string {
	// A hash.Hash never returns an error from Write.
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "state=%q\nservice=%q\n", c.State, c.Service)
	for _, k := range slices.Sorted(maps.Keys(c.Data)) {
		_, _ = fmt.Fprintf(h, "data.%q=%q\n", k, c.Data[k])
	}
	return hex.EncodeToString(h.Sum(nil))[:16]
}

// Call is one Home Assistant service call.
type Call struct {
	Domain   string
	Service  string
	EntityID string
	Data     map[string]any
}

// String names the service as Home Assistant does, domain.service.
func (c Call) String() string { return c.Domain + "." + c.Service }

// stateServices maps a domain's target state to the service that reaches it.
// Every service named here exists in Home Assistant 2026.11.3
// (testdata/services.json, asserted in command_test.go).
var stateServices = map[string]map[string]string{
	"alarm_control_panel": {
		"disarmed":            "alarm_disarm",
		"armed_home":          "alarm_arm_home",
		"armed_away":          "alarm_arm_away",
		"armed_night":         "alarm_arm_night",
		"armed_vacation":      "alarm_arm_vacation",
		"armed_custom_bypass": "alarm_arm_custom_bypass",
		"triggered":           "alarm_trigger",
	},
	"cover":      {"open": "open_cover", "closed": "close_cover"},
	"valve":      {"open": "open_valve", "closed": "close_valve"},
	"lock":       {"locked": "lock", "unlocked": "unlock", "open": "open"},
	"vacuum":     {"cleaning": "start", "docked": "return_to_base", "paused": "pause", "idle": "stop"},
	"lawn_mower": {"mowing": "start_mowing", "docked": "dock", "paused": "pause"},
	"media_player": {
		"on": "turn_on", "off": "turn_off",
		"playing": "media_play", "paused": "media_pause", "idle": "media_stop",
	},
}

// onOff are the domains whose state is on or off, set by turn_on and
// turn_off.
var onOff = []string{
	"automation", "fan", "humidifier", "input_boolean", "light", "remote", "script", "siren", "switch",
}

// valueServices are the domains whose state is set by one service taking the
// state as one field.
var valueServices = map[string]struct{ service, field string }{
	"number":       {"set_value", "value"},
	"input_number": {"set_value", "value"},
	"text":         {"set_value", "value"},
	"input_text":   {"set_value", "value"},
	"select":       {"select_option", "option"},
	"input_select": {"select_option", "option"},
	"climate":      {"set_hvac_mode", "hvac_mode"},
	"water_heater": {"set_operation_mode", "operation_mode"},
	"date":         {"set_value", "date"},
	"time":         {"set_value", "time"},
	"datetime":     {"set_value", "datetime"},
}

// pressOnly are the domains with nothing to set but a press.
var pressOnly = []string{"button", "input_button", "scene"}

// Resolve turns a command for entityID into a service call.
func Resolve(entityID string, c Command) (Call, error) {
	domain, _, ok := strings.Cut(entityID, ".")
	if !ok || domain == "" {
		return Call{}, fmt.Errorf("%q is not an entity id", entityID)
	}
	call := Call{Domain: domain, EntityID: entityID, Data: DecodeData(c.Data)}

	if c.Service != "" {
		call.Service = c.Service
		if c.State != "" {
			if field, ok := valueServices[domain]; ok && field.service == c.Service {
				call.Data[field.field] = decodeValue(c.State)
			}
		}
		return call, nil
	}
	if c.State == "" {
		return Call{}, fmt.Errorf("set state or service")
	}

	switch {
	case slices.Contains(onOff, domain):
		switch c.State {
		case "on":
			call.Service = "turn_on"
		case "off":
			call.Service = "turn_off"
		default:
			return Call{}, fmt.Errorf("%s state %q is neither on nor off", domain, c.State)
		}
	case slices.Contains(pressOnly, domain):
		return Call{}, fmt.Errorf("%s has no state to set: use service", domain)
	default:
		if field, ok := valueServices[domain]; ok {
			call.Service = field.service
			call.Data[field.field] = decodeValue(c.State)
			break
		}
		services, ok := stateServices[domain]
		if !ok {
			return Call{}, fmt.Errorf("no state of %s maps to a service: use service", domain)
		}
		service, ok := services[c.State]
		if !ok {
			return Call{}, fmt.Errorf("%s state %q maps to no service (one of %s), or use service",
				domain, c.State, strings.Join(slices.Sorted(maps.Keys(services)), ", "))
		}
		call.Service = service
	}
	return call, nil
}

// DecodeData reads each value as JSON when it parses, so "128" is a number
// and "[255, 0, 0]" a list, and as the string itself otherwise.
func DecodeData(data map[string]string) map[string]any {
	out := make(map[string]any, len(data))
	for k, v := range data {
		out[k] = decodeValue(v)
	}
	return out
}

func decodeValue(v string) any {
	var decoded any
	if err := json.Unmarshal([]byte(v), &decoded); err == nil {
		return decoded
	}
	return v
}
