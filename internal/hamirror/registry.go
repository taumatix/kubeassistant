// Package hamirror reads Home Assistant's registries and entity states over
// the WebSocket API and turns Kubernetes commands into service calls. It does
// not import Kubernetes: the controllers in internal/controller sit on top.
package hamirror

import (
	"encoding/json"
	"fmt"
	"sort"

	"github.com/taumatix/homeassistant-go/api"
)

// Device is one entry of config/device_registry/list.
type Device struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	NameByUser    string   `json:"name_by_user"`
	Manufacturer  string   `json:"manufacturer"`
	Model         string   `json:"model"`
	ModelID       string   `json:"model_id"`
	SWVersion     string   `json:"sw_version"`
	HWVersion     string   `json:"hw_version"`
	SerialNumber  string   `json:"serial_number"`
	AreaID        string   `json:"area_id"`
	Labels        []string `json:"labels"`
	ConfigEntries []string `json:"config_entries"`
	DisabledBy    string   `json:"disabled_by"`
	EntryType     string   `json:"entry_type"`
}

// DisplayName is the name Home Assistant shows: the user's, else the
// integration's.
func (d Device) DisplayName() string {
	if d.NameByUser != "" {
		return d.NameByUser
	}
	return d.Name
}

// Entity is one entry of config/entity_registry/list.
type Entity struct {
	EntityID       string   `json:"entity_id"`
	DeviceID       string   `json:"device_id"`
	Name           string   `json:"name"`
	OriginalName   string   `json:"original_name"`
	Platform       string   `json:"platform"`
	EntityCategory string   `json:"entity_category"`
	DisabledBy     string   `json:"disabled_by"`
	HiddenBy       string   `json:"hidden_by"`
	Labels         []string `json:"labels"`
}

// Area is one entry of config/area_registry/list.
type Area struct {
	AreaID string `json:"area_id"`
	Name   string `json:"name"`
}

// ConfigEntry is one entry of config_entries/get: an integration instance.
type ConfigEntry struct {
	EntryID string `json:"entry_id"`
	Domain  string `json:"domain"`
	Title   string `json:"title"`
}

// State is an entity's state as Home Assistant reports it.
type State = api.StateEntry

// Registry is what Home Assistant knows about devices and entities at one
// moment.
type Registry struct {
	Devices map[string]Device
	// Entities is keyed by entity id.
	Entities map[string]Entity
	Areas    map[string]Area
	Entries  map[string]ConfigEntry
}

// DecodeRegistry builds a Registry from the four registry answers.
func DecodeRegistry(devices, entities, areas, entries json.RawMessage) (*Registry, error) {
	r := &Registry{
		Devices:  map[string]Device{},
		Entities: map[string]Entity{},
		Areas:    map[string]Area{},
		Entries:  map[string]ConfigEntry{},
	}
	var (
		deviceList []Device
		entityList []Entity
		areaList   []Area
		entryList  []ConfigEntry
	)
	for name, decode := range map[string]struct {
		raw json.RawMessage
		out any
	}{
		"device registry": {devices, &deviceList},
		"entity registry": {entities, &entityList},
		"area registry":   {areas, &areaList},
		"config entries":  {entries, &entryList},
	} {
		if err := json.Unmarshal(decode.raw, decode.out); err != nil {
			return nil, fmt.Errorf("decoding the %s: %w", name, err)
		}
	}
	for _, d := range deviceList {
		r.Devices[d.ID] = d
	}
	for _, e := range entityList {
		r.Entities[e.EntityID] = e
	}
	for _, a := range areaList {
		r.Areas[a.AreaID] = a
	}
	for _, e := range entryList {
		r.Entries[e.EntryID] = e
	}
	return r, nil
}

// Integrations returns the integration domains a device belongs to, sorted.
func (r *Registry) Integrations(d Device) []string {
	seen := map[string]bool{}
	var out []string
	for _, id := range d.ConfigEntries {
		entry, ok := r.Entries[id]
		if !ok || seen[entry.Domain] {
			continue
		}
		seen[entry.Domain] = true
		out = append(out, entry.Domain)
	}
	sort.Strings(out)
	return out
}

// EntitiesOf returns the enabled entities of a device, sorted by entity id.
// A disabled entity has no state, so there is nothing to mirror.
func (r *Registry) EntitiesOf(deviceID string) []Entity {
	var out []Entity
	for _, e := range r.Entities {
		if e.DeviceID == deviceID && e.DisabledBy == "" {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].EntityID < out[j].EntityID })
	return out
}
