// Package binding holds what a device binding means, independent of how it
// is reconciled: the device id of a bound object, the device it renders to,
// and how a field's value crosses MQTT in each direction.
package binding

import (
	"encoding/json"
	"fmt"
	"math"
	"strconv"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/fieldschema"
)

// Payloads are the strings a domain uses for a boolean.
type Payloads struct {
	On  string
	Off string
}

// PayloadsFor returns the domain's payload_on and payload_off, defaulting to
// Home Assistant's own defaults, ON and OFF.
func PayloadsFor(platform kubeassistantv1.Platform, options *kubeassistantv1.DomainConfig) Payloads {
	payloads := Payloads{On: "ON", Off: "OFF"}
	config := options.ForPlatform(platform)
	if on, ok := config["payload_on"].(string); ok {
		payloads.On = on
	}
	if off, ok := config["payload_off"].(string); ok {
		payloads.Off = off
	}
	return payloads
}

// EncodeState renders a field's value as the payload published to its state
// topic: a string as is, a number in decimal, a bool as the domain's on or
// off payload, and anything else as JSON.
func EncodeState(value any, payloads Payloads) string {
	switch v := value.(type) {
	case string:
		return v
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		if v {
			return payloads.On
		}
		return payloads.Off
	default:
		encoded, err := json.Marshal(v)
		if err != nil {
			// Unstructured objects decode from JSON, so they encode back.
			return fmt.Sprint(v)
		}
		return string(encoded)
	}
}

// Field is what is known about the field a command writes.
type Field struct {
	// Declared is the type the kind's schema declares, or fieldschema.Unknown
	// where the schema says nothing.
	Declared fieldschema.Type
	// Current is the value the field holds, when Present.
	Current any
	Present bool
}

// ConvertCommand turns a command payload into the value written to the field.
//
// The type the schema declares decides, so a number field holding 20 accepts
// 20.5: a payload of "2" is an integer for .spec.replicas and a string for a
// text field. Where the schema says nothing, as under
// x-kubernetes-preserve-unknown-fields, the value the field holds decides, and
// where the field is absent too, the domain does: number is numeric, switch
// is a bool, and anything else is a string.
//
// A payload that does not fit is refused rather than coerced. Writing 2.5 into
// an integer field would be rejected by the API server at best, and truncated
// silently at worst.
func ConvertCommand(payload string, field Field, platform kubeassistantv1.Platform, payloads Payloads) (any, error) {
	if field.Declared != fieldschema.Unknown {
		return toDeclared(payload, field.Declared, payloads)
	}
	return toUndeclared(payload, field.Current, field.Present, platform, payloads)
}

func toDeclared(payload string, declared fieldschema.Type, payloads Payloads) (any, error) {
	switch declared {
	case fieldschema.Integer:
		return parseInteger(payload)
	case fieldschema.Number:
		return parseFloat(payload)
	case fieldschema.Boolean:
		return parseBool(payload, payloads)
	case fieldschema.String:
		return payload, nil
	case fieldschema.IntOrString:
		// "3" is the integer 3, as a user setting maxSurge from a number
		// entity means; "25%" stays a string.
		if value, err := parseInteger(payload); err == nil {
			return value, nil
		}
		return payload, nil
	default:
		return nil, fmt.Errorf("the field is declared %s, which a command cannot write", declared)
	}
}

func toUndeclared(
	payload string,
	current any,
	present bool,
	platform kubeassistantv1.Platform,
	payloads Payloads,
) (any, error) {
	if !present {
		switch platform {
		case kubeassistantv1.PlatformNumber:
			return parseNumber(payload)
		case kubeassistantv1.PlatformSwitch:
			return parseBool(payload, payloads)
		default:
			return payload, nil
		}
	}

	switch current.(type) {
	case string:
		return payload, nil
	case int64:
		return parseInteger(payload)
	case float64:
		return parseFloat(payload)
	case bool:
		return parseBool(payload, payloads)
	case map[string]any:
		var value map[string]any
		if err := json.Unmarshal([]byte(payload), &value); err != nil {
			return nil, fmt.Errorf("%q is not a JSON object: %w", payload, err)
		}
		return value, nil
	case []any:
		var value []any
		if err := json.Unmarshal([]byte(payload), &value); err != nil {
			return nil, fmt.Errorf("%q is not a JSON list: %w", payload, err)
		}
		return value, nil
	default:
		return nil, fmt.Errorf("the field holds a %T, which a command cannot write", current)
	}
}

// parseInteger accepts an integer, or a decimal with no fractional part: Home
// Assistant's number entity works in floats and may send 2.0 for 2.
func parseInteger(payload string) (int64, error) {
	if value, err := strconv.ParseInt(payload, 10, 64); err == nil {
		return value, nil
	}
	value, err := strconv.ParseFloat(payload, 64)
	if err != nil {
		return 0, fmt.Errorf("%q is not a number", payload)
	}
	if value != math.Trunc(value) || math.Abs(value) >= math.MaxInt64 {
		return 0, fmt.Errorf("%q is not an integer, and the field is one", payload)
	}
	return int64(value), nil
}

func parseFloat(payload string) (float64, error) {
	value, err := strconv.ParseFloat(payload, 64)
	if err != nil || math.IsInf(value, 0) || math.IsNaN(value) {
		return 0, fmt.Errorf("%q is not a number", payload)
	}
	return value, nil
}

func parseNumber(payload string) (any, error) {
	if value, err := strconv.ParseInt(payload, 10, 64); err == nil {
		return value, nil
	}
	return parseFloat(payload)
}

func parseBool(payload string, payloads Payloads) (bool, error) {
	switch payload {
	case payloads.On:
		return true, nil
	case payloads.Off:
		return false, nil
	}
	return false, fmt.Errorf("%q is neither %q nor %q", payload, payloads.On, payloads.Off)
}
