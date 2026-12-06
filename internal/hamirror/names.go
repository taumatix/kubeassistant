package hamirror

import (
	"strings"
)

// ObjectName is the Kubernetes name of a mirrored device: a slug of the
// integration's name for it and the first eight characters of its id, so two
// devices with the same name do not collide.
//
// The integration's name is used rather than the user's: renaming a device in
// Home Assistant would otherwise delete and recreate its object, losing the
// record of the commands already sent.
func ObjectName(d Device) string {
	id := strings.ToLower(d.ID)
	if len(id) > 8 {
		id = id[:8]
	}
	slug := slugify(d.Name)
	// 63 is the label-value limit the name is also stored under.
	if max := 63 - len(id) - 1; len(slug) > max {
		slug = strings.TrimRight(slug[:max], "-")
	}
	if slug == "" {
		return "device-" + id
	}
	return slug + "-" + id
}

func slugify(s string) string {
	var b strings.Builder
	dash := false
	for _, r := range strings.ToLower(s) {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
			dash = false
		case !dash && b.Len() > 0:
			b.WriteByte('-')
			dash = true
		}
	}
	return strings.TrimRight(b.String(), "-")
}
