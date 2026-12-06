// Package fieldschema reads the type of one field of a kind from the OpenAPI
// v3 schema the API server publishes for it, so a command from Home Assistant
// can be converted to what the field is declared to hold rather than to
// whatever it happens to hold now.
package fieldschema

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/kube-openapi/pkg/spec3"
	"k8s.io/kube-openapi/pkg/validation/spec"
)

// Type is what a schema declares a field to hold.
type Type int

const (
	// Unknown means the schema says nothing: no type, or a field under
	// x-kubernetes-preserve-unknown-fields.
	Unknown Type = iota
	Integer
	Number
	Boolean
	String
	// IntOrString is either an integer or a string, such as a Deployment's
	// maxSurge.
	IntOrString
	Object
	Array
)

func (t Type) String() string {
	switch t {
	case Integer:
		return "integer"
	case Number:
		return "number"
	case Boolean:
		return "boolean"
	case String:
		return "string"
	case IntOrString:
		return "int-or-string"
	case Object:
		return "object"
	case Array:
		return "array"
	default:
		return "unknown"
	}
}

// Scalar reports whether a command can write the type: one MQTT payload maps
// to one value, not to an object or a list.
func (t Type) Scalar() bool {
	switch t {
	case Integer, Number, Boolean, String, IntOrString:
		return true
	default:
		return false
	}
}

// ErrKindNotPublished is a kind the document has no schema for. The API
// server publishes a new CRD's schema a moment after the CRD is established,
// and an aggregated API may publish none at all.
var ErrKindNotPublished = errors.New("the API server publishes no schema for the kind")

// NotInSchemaError is a path the kind's schema does not declare.
type NotInSchemaError struct {
	Kind string
	// Path is the path up to and including Key, as `.a.b`.
	Path string
	Key  string
}

func (e *NotInSchemaError) Error() string {
	return fmt.Sprintf("%s has no field %s", e.Kind, e.Path)
}

// maxRefDepth bounds following $ref and allOf, which a malformed document
// could make cyclic.
const maxRefDepth = 32

const componentPrefix = "#/components/schemas/"

// Document is one GroupVersion's OpenAPI v3 document.
type Document struct {
	schemas map[string]*spec.Schema
}

// Parse reads an OpenAPI v3 document as served at /openapi/v3/<group-version>.
func Parse(raw []byte) (*Document, error) {
	var document spec3.OpenAPI
	if err := json.Unmarshal(raw, &document); err != nil {
		return nil, fmt.Errorf("parsing OpenAPI v3 document: %w", err)
	}
	schemas := map[string]*spec.Schema{}
	if document.Components != nil && document.Components.Schemas != nil {
		schemas = document.Components.Schemas
	}
	return &Document{schemas: schemas}, nil
}

// Lookup returns the type the kind's schema declares at the path, given as
// segments from the object root.
func (d *Document) Lookup(gvk schema.GroupVersionKind, segments []string) (Type, error) {
	root, ok := d.kind(gvk)
	if !ok {
		return Unknown, fmt.Errorf("%s: %w", gvk, ErrKindNotPublished)
	}

	current := root
	for i, key := range segments {
		child, found := d.child(current, key)
		switch found {
		case childUnknown:
			return Unknown, nil
		case childAbsent:
			return Unknown, &NotInSchemaError{Kind: gvk.Kind, Path: dotted(segments[:i+1]), Key: key}
		}
		current = child
	}
	return d.typeOf(current), nil
}

func dotted(segments []string) string {
	var b strings.Builder
	for _, s := range segments {
		b.WriteByte('.')
		b.WriteString(s)
	}
	return b.String()
}

// kind finds the schema tagged with the GroupVersionKind.
func (d *Document) kind(gvk schema.GroupVersionKind) (*spec.Schema, bool) {
	for _, s := range d.schemas {
		if s != nil && tagged(s, gvk) {
			return s, true
		}
	}
	return nil, false
}

func tagged(s *spec.Schema, gvk schema.GroupVersionKind) bool {
	tags, _ := s.Extensions["x-kubernetes-group-version-kind"].([]any)
	for _, tag := range tags {
		m, _ := tag.(map[string]any)
		if m["group"] == gvk.Group && m["version"] == gvk.Version && m["kind"] == gvk.Kind {
			return true
		}
	}
	return false
}

type childFound int

const (
	childDeclared childFound = iota
	childUnknown
	childAbsent
)

// child finds the schema of one key under s, looking through s's $ref and
// allOf, which is how the API server wraps every nested built-in struct.
func (d *Document) child(s *spec.Schema, key string) (*spec.Schema, childFound) {
	parts := d.flatten(s)

	for _, part := range parts {
		if property, ok := part.Properties[key]; ok {
			return &property, childDeclared
		}
	}

	declaresAnything := false
	for _, part := range parts {
		if preservesUnknown(part) {
			return nil, childUnknown
		}
		if additional := part.AdditionalProperties; additional != nil {
			if additional.Schema != nil {
				return additional.Schema, childDeclared
			}
			if additional.Allows {
				return nil, childUnknown
			}
		}
		if len(part.Type) > 0 || len(part.Properties) > 0 || part.AdditionalProperties != nil || intOrString(part) {
			declaresAnything = true
		}
	}
	if !declaresAnything {
		return nil, childUnknown
	}
	return nil, childAbsent
}

// typeOf is the type s declares, through its $ref and allOf.
func (d *Document) typeOf(s *spec.Schema) Type {
	parts := d.flatten(s)
	for _, part := range parts {
		if intOrString(part) {
			return IntOrString
		}
	}
	for _, part := range parts {
		switch {
		case part.Type.Contains("integer"):
			return Integer
		case part.Type.Contains("number"):
			return Number
		case part.Type.Contains("boolean"):
			return Boolean
		case part.Type.Contains("string"):
			return String
		case part.Type.Contains("array"):
			return Array
		case part.Type.Contains("object"):
			return Object
		}
	}
	for _, part := range parts {
		if len(part.Properties) > 0 || part.AdditionalProperties != nil {
			return Object
		}
	}
	return Unknown
}

// flatten returns s and every schema it refers to through $ref and allOf.
func (d *Document) flatten(s *spec.Schema) []*spec.Schema {
	var out []*spec.Schema
	var walk func(*spec.Schema, int)
	walk = func(s *spec.Schema, depth int) {
		if s == nil || depth > maxRefDepth {
			return
		}
		out = append(out, s)
		if ref := s.Ref.String(); ref != "" {
			walk(d.schemas[strings.TrimPrefix(ref, componentPrefix)], depth+1)
		}
		for i := range s.AllOf {
			walk(&s.AllOf[i], depth+1)
		}
	}
	walk(s, 0)
	return out
}

func preservesUnknown(s *spec.Schema) bool {
	preserve, _ := s.Extensions.GetBool("x-kubernetes-preserve-unknown-fields")
	return preserve
}

// intOrString recognises both spellings: a CRD's extension, and the format
// the built-in IntOrString type publishes as.
func intOrString(s *spec.Schema) bool {
	if extension, _ := s.Extensions.GetBool("x-kubernetes-int-or-string"); extension {
		return true
	}
	return s.Format == "int-or-string"
}
