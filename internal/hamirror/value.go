package hamirror

import (
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"strconv"
)

// MaxAttributeBytes bounds one mirrored attribute. A media player's playlist
// or a weather forecast would otherwise carry a device's status towards the
// API server's object size limit.
const MaxAttributeBytes = 2048

// secretAttributes are never copied into Kubernetes: a camera's access_token
// opens its stream to anyone holding it, and a status is readable by anyone
// who can list the object.
var secretAttributes = map[string]bool{"access_token": true}

// tokenQuery matches a token in a URL, as in a camera's entity_picture.
var tokenQuery = regexp.MustCompile(`([?&]token=)[^&]*`)

// EncodeAttributes renders a state's attributes as strings: a string as is,
// anything else as JSON. Secrets are dropped, tokens in URLs redacted, and an
// attribute longer than MaxAttributeBytes omitted.
func EncodeAttributes(attributes map[string]any) map[string]string {
	out := make(map[string]string, len(attributes))
	for k, v := range attributes {
		v, ok := Redact(k, v)
		if !ok {
			continue
		}
		s, ok := EncodeValue(v)
		if !ok || len(s) > MaxAttributeBytes {
			continue
		}
		// A token can also sit in a URL inside a list or map.
		out[k] = tokenQuery.ReplaceAllString(s, "${1}REDACTED")
	}
	return out
}

// Redact removes what must not leave Home Assistant from one attribute: it
// reports false for a secret attribute, and redacts a token in a URL.
func Redact(name string, value any) (any, bool) {
	if secretAttributes[name] {
		return nil, false
	}
	if s, ok := value.(string); ok {
		return tokenQuery.ReplaceAllString(s, "${1}REDACTED"), true
	}
	return value, true
}

// EncodeValue renders one value as a string: a string as is, anything else as
// JSON. It reports false for a value with no representation.
func EncodeValue(v any) (string, bool) {
	if s, ok := v.(string); ok {
		return s, true
	}
	raw, err := json.Marshal(v)
	if err != nil {
		return "", false
	}
	return string(raw), true
}

// FieldKind is the type a Kubernetes field holds, as far as a write needs to
// know it.
type FieldKind int

const (
	// KindUnknown is a field whose type nothing says: absent from an object
	// whose schema is silent about it.
	KindUnknown FieldKind = iota
	KindString
	KindInteger
	KindNumber
	KindBoolean
	// KindIntOrString takes an integer where the value is one, and the
	// string form otherwise.
	KindIntOrString
	KindObject
	KindArray
)

func (k FieldKind) String() string {
	return [...]string{"unknown", "string", "integer", "number", "boolean", "int-or-string", "object", "array"}[k]
}

// KindOf is the kind of a value a field holds now. A nil value says nothing.
func KindOf(current any) FieldKind {
	switch current.(type) {
	case string:
		return KindString
	case int64:
		return KindInteger
	case float64:
		return KindNumber
	case bool:
		return KindBoolean
	case map[string]any:
		return KindObject
	case []any:
		return KindArray
	default:
		return KindUnknown
	}
}

// ConvertValue turns a Home Assistant value (a state string, or an attribute
// as decoded from JSON) into the value written to a field of the given kind.
// A field of unknown kind gets the string form: string is what the common
// targets hold (a ConfigMap's data, a label, an annotation). A value that
// does not fit is refused rather than coerced.
func ConvertValue(value any, kind FieldKind) (any, error) {
	switch kind {
	case KindUnknown, KindString:
		s, ok := EncodeValue(value)
		if !ok {
			return nil, fmt.Errorf("%v has no string form", value)
		}
		return s, nil
	case KindInteger:
		return integer(value)
	case KindNumber:
		return number(value)
	case KindIntOrString:
		if i, err := integer(value); err == nil {
			return i, nil
		}
		return ConvertValue(value, KindString)
	case KindBoolean:
		switch v := value.(type) {
		case bool:
			return v, nil
		case string:
			switch v {
			case "on", "true", "True":
				return true, nil
			case "off", "false", "False":
				return false, nil
			}
		}
		return nil, fmt.Errorf("%v is not on, off, true or false, and the field holds a boolean", value)
	case KindObject:
		if m, ok := value.(map[string]any); ok {
			return m, nil
		}
		return nil, fmt.Errorf("%v is not an object, and the field holds one", value)
	case KindArray:
		if l, ok := value.([]any); ok {
			return l, nil
		}
		return nil, fmt.Errorf("%v is not a list, and the field holds one", value)
	}
	return nil, fmt.Errorf("a %s field cannot be written", kind)
}

func integer(value any) (int64, error) {
	f, err := number(value)
	if err != nil {
		return 0, err
	}
	if f != math.Trunc(f) || math.Abs(f) >= math.MaxInt64 {
		return 0, fmt.Errorf("%v is not an integer, and the field holds one", value)
	}
	return int64(f), nil
}

func number(value any) (float64, error) {
	switch v := value.(type) {
	case float64:
		return v, nil
	case int64:
		return float64(v), nil
	case string:
		f, err := strconv.ParseFloat(v, 64)
		if err != nil {
			return 0, fmt.Errorf("%q is not a number, and the field holds one", v)
		}
		return f, nil
	}
	return 0, fmt.Errorf("%v is not a number, and the field holds one", value)
}
