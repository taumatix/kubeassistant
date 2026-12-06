// Package fieldpath addresses one field of a Kubernetes object, the way a
// device binding names the value an entity publishes and the field a command
// writes.
//
// The syntax is `.`-separated keys, with `["a.b"]` for a key that contains a
// dot, such as a label or annotation key: `.spec.replicas`,
// `.metadata.labels["app.kubernetes.io/name"]`. List elements cannot be
// addressed: a patch that sets one element of a list replaces or merges the
// list according to its schema, and picking that apart is not worth doing
// before anyone needs it.
package fieldpath

import (
	"fmt"
	"strings"
)

// Path is a parsed field path.
type Path struct {
	raw      string
	segments []string
}

// Parse reads a field path.
func Parse(raw string) (Path, error) {
	if !strings.HasPrefix(raw, ".") {
		return Path{}, fmt.Errorf("field path %q must start with '.'", raw)
	}

	var segments []string
	rest := raw
	for rest != "" {
		var (
			segment string
			err     error
		)
		switch rest[0] {
		case '.':
			segment, rest, err = dotted(rest[1:])
		case '[':
			if len(segments) == 0 {
				return Path{}, fmt.Errorf("field path %q must start with a dotted key", raw)
			}
			segment, rest, err = bracketed(rest[1:])
		default:
			err = fmt.Errorf("unexpected %q", rest[0])
		}
		if err != nil {
			return Path{}, fmt.Errorf("field path %q: %w", raw, err)
		}
		segments = append(segments, segment)
	}
	return Path{raw: raw, segments: segments}, nil
}

// dotted reads a key up to the next '.' or '['.
func dotted(rest string) (segment, remainder string, err error) {
	end := strings.IndexAny(rest, ".[")
	if end < 0 {
		end = len(rest)
	}
	segment = rest[:end]
	if segment == "" {
		return "", "", fmt.Errorf("empty key")
	}
	if strings.ContainsAny(segment, `]"`) {
		return "", "", fmt.Errorf("key %q holds a bracket or a quote; use [\"...\"]", segment)
	}
	return segment, rest[end:], nil
}

// bracketed reads `"key"]`, the part after an opening bracket.
func bracketed(rest string) (segment, remainder string, err error) {
	if !strings.HasPrefix(rest, `"`) {
		return "", "", fmt.Errorf(`a bracketed key must be quoted, as in ["a.b"]; list elements cannot be addressed`)
	}
	end := strings.Index(rest[1:], `"]`)
	if end < 0 {
		return "", "", fmt.Errorf("unterminated bracketed key")
	}
	segment = rest[1 : 1+end]
	if segment == "" {
		return "", "", fmt.Errorf("empty key")
	}
	remainder = rest[1+end+2:]
	if remainder != "" && remainder[0] != '.' && remainder[0] != '[' {
		return "", "", fmt.Errorf("unexpected %q after a bracketed key", remainder[0])
	}
	return segment, remainder, nil
}

// String returns the path as written.
func (p Path) String() string { return p.raw }

// Segments returns the keys from the object root down.
func (p Path) Segments() []string {
	out := make([]string, len(p.segments))
	copy(out, p.segments)
	return out
}

// ReadOnly reports whether the path sits under .status or .metadata, which a
// command never writes: status belongs to the object's own controller, and
// metadata is identity.
func (p Path) ReadOnly() bool {
	return len(p.segments) > 0 && (p.segments[0] == "status" || p.segments[0] == "metadata")
}

// Get returns the value at the path. A field that is absent, null, or under a
// value that is not a map is reported not found.
func (p Path) Get(object map[string]any) (any, bool) {
	var current any = object
	for _, key := range p.segments {
		m, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		current, ok = m[key]
		if !ok {
			return nil, false
		}
	}
	return current, current != nil
}

// MergePatch returns the JSON merge patch (RFC 7396) setting the field to
// value and touching nothing else.
//
// Not a Server-Side Apply patch: an apply declares the whole set of fields
// its manager owns, so applying one field as home-assistant removes every
// other field home-assistant set before -- a command to pause a Deployment
// would undo the scale set a moment earlier. A merge patch sent with the
// home-assistant field manager records the same ownership and removes
// nothing.
func (p Path) MergePatch(value any) map[string]any {
	patch := map[string]any{}
	parent := patch
	for _, key := range p.segments[:len(p.segments)-1] {
		child, ok := parent[key].(map[string]any)
		if !ok {
			child = map[string]any{}
			parent[key] = child
		}
		parent = child
	}
	parent[p.segments[len(p.segments)-1]] = value
	return patch
}
