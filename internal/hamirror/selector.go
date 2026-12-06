package hamirror

import "slices"

// Selector picks devices. Every list that is set must match; within a list,
// any value does. An empty Selector picks every device.
type Selector struct {
	DeviceIDs    []string
	Areas        []string
	Integrations []string
	Labels       []string
}

// Select returns the ids of the enabled devices the selector picks, sorted.
func (r *Registry) Select(s Selector) []string {
	var out []string
	for id, d := range r.Devices {
		if d.DisabledBy != "" {
			continue
		}
		if r.matches(s, d) {
			out = append(out, id)
		}
	}
	slices.Sort(out)
	return out
}

func (r *Registry) matches(s Selector, d Device) bool {
	if len(s.DeviceIDs) > 0 && !slices.Contains(s.DeviceIDs, d.ID) {
		return false
	}
	if len(s.Areas) > 0 && !slices.Contains(s.Areas, d.AreaID) {
		return false
	}
	if len(s.Labels) > 0 && !anyOf(s.Labels, d.Labels) {
		return false
	}
	if len(s.Integrations) > 0 && !anyOf(s.Integrations, r.Integrations(d)) {
		return false
	}
	return true
}

func anyOf(want, have []string) bool {
	for _, w := range want {
		if slices.Contains(have, w) {
			return true
		}
	}
	return false
}
