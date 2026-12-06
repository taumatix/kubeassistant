package hamirror

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The fixtures in testdata are Home Assistant 2026.11.3's literal answers to
// the WebSocket messages named by each file, read from an instance running
// the demo integration (camera tokens redacted).

const (
	kitchenLights = "179b14710877971becf2a924801f768d"
	sunDevice     = "f74724e35e9458a555274dc1d601624c"
)

func fixture(t *testing.T, name string) json.RawMessage {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", name))
	require.NoError(t, err)
	return raw
}

func demoRegistry(t *testing.T) *Registry {
	t.Helper()
	r, err := DecodeRegistry(
		fixture(t, "config_device_registry_list.json"),
		fixture(t, "config_entity_registry_list.json"),
		fixture(t, "config_area_registry_list.json"),
		fixture(t, "config_entries_get.json"),
	)
	require.NoError(t, err)
	return r
}

func TestDecodeRegistryReadsTheDemoInstance(t *testing.T) {
	r := demoRegistry(t)
	assert.Len(t, r.Devices, 61)
	assert.Len(t, r.Entities, 89)

	d := r.Devices[kitchenLights]
	assert.Equal(t, "Kitchen Lights", d.Name)
	assert.Equal(t, []string{"demo"}, r.Integrations(d))
	assert.Equal(t, "Living Room", r.Areas["living_room"].Name)

	sun := r.Devices[sunDevice]
	assert.Equal(t, "service", sun.EntryType)
	assert.Equal(t, []string{"sun"}, r.Integrations(sun))
}

func TestEntitiesOfSkipsDisabledEntities(t *testing.T) {
	r := demoRegistry(t)
	var ids []string
	for _, e := range r.EntitiesOf(sunDevice) {
		ids = append(ids, e.EntityID)
	}
	// binary_sensor.sun_solar_rising, sensor.sun_solar_elevation and
	// sensor.sun_solar_azimuth are disabled_by "integration".
	assert.Equal(t, []string{
		"sensor.sun_next_dawn", "sensor.sun_next_dusk", "sensor.sun_next_midnight",
		"sensor.sun_next_noon", "sensor.sun_next_rising", "sensor.sun_next_setting",
	}, ids)
}

func TestSelect(t *testing.T) {
	r := demoRegistry(t)
	r.Devices[kitchenLights] = withArea(r.Devices[kitchenLights], "kitchen", "kubernetes")

	t.Run("empty selects every enabled device", func(t *testing.T) {
		assert.Len(t, r.Select(Selector{}), 61)
	})
	t.Run("by integration", func(t *testing.T) {
		assert.Equal(t, []string{sunDevice}, r.Select(Selector{Integrations: []string{"sun"}}))
	})
	t.Run("by area", func(t *testing.T) {
		assert.Equal(t, []string{kitchenLights}, r.Select(Selector{Areas: []string{"kitchen"}}))
	})
	t.Run("by label", func(t *testing.T) {
		assert.Equal(t, []string{kitchenLights}, r.Select(Selector{Labels: []string{"other", "kubernetes"}}))
	})
	t.Run("lists combine with and", func(t *testing.T) {
		assert.Empty(t, r.Select(Selector{Areas: []string{"kitchen"}, Integrations: []string{"sun"}}))
		assert.Equal(t, []string{kitchenLights},
			r.Select(Selector{Areas: []string{"kitchen"}, Integrations: []string{"demo"}}))
	})
	t.Run("by id", func(t *testing.T) {
		assert.Equal(t, []string{kitchenLights, sunDevice},
			r.Select(Selector{DeviceIDs: []string{sunDevice, kitchenLights, "absent"}}))
	})
	t.Run("disabled devices are never selected", func(t *testing.T) {
		d := r.Devices[sunDevice]
		d.DisabledBy = "user"
		r.Devices[sunDevice] = d
		assert.Empty(t, r.Select(Selector{DeviceIDs: []string{sunDevice}}))
	})
}

func withArea(d Device, area string, labels ...string) Device {
	d.AreaID = area
	d.Labels = labels
	return d
}

func TestObjectName(t *testing.T) {
	cases := map[string]Device{
		"kitchen-lights-179b1471":              {ID: kitchenLights, Name: "Kitchen Lights"},
		"entrance-color-white-lights-17f20bed": {ID: "17f20beda150e81a235a1bec469996bc", Name: "Entrance Color + White Lights"},
		"device-17f20bed":                      {ID: "17f20beda150e81a235a1bec469996bc", Name: "  !!"},
	}
	for want, d := range cases {
		assert.Equal(t, want, ObjectName(d), d.Name)
	}
	t.Run("the user's name does not change the object", func(t *testing.T) {
		d := Device{ID: kitchenLights, Name: "Kitchen Lights", NameByUser: "Cuisine"}
		assert.Equal(t, "kitchen-lights-179b1471", ObjectName(d))
	})
	t.Run("long names fit a label value", func(t *testing.T) {
		long := Device{ID: kitchenLights, Name: "a very long device name that goes on and on past what fits in a label"}
		name := ObjectName(long)
		assert.LessOrEqual(t, len(name), 63)
		assert.Regexp(t, `^[a-z0-9]([-a-z0-9]*[a-z0-9])?$`, name)
	})
}

// Every service Resolve can name must exist in Home Assistant, with the field
// it fills: testdata/services.json is get_services from 2026.11.3, reduced to
// field names.
func TestResolvedServicesExistInHomeAssistant(t *testing.T) {
	var services map[string]map[string][]string
	require.NoError(t, json.Unmarshal(fixture(t, "services.json"), &services))

	exists := func(t *testing.T, domain, service string) {
		t.Helper()
		_, ok := services[domain][service]
		assert.True(t, ok, "%s.%s is not a Home Assistant service", domain, service)
	}
	for domain, states := range stateServices {
		for _, service := range states {
			exists(t, domain, service)
		}
	}
	for _, domain := range onOff {
		exists(t, domain, "turn_on")
		exists(t, domain, "turn_off")
	}
	for domain, field := range valueServices {
		exists(t, domain, field.service)
		assert.Contains(t, services[domain][field.service], field.field,
			"%s.%s takes no %s", domain, field.service, field.field)
	}
}

func TestResolve(t *testing.T) {
	cases := []struct {
		name     string
		entityID string
		command  Command
		want     Call
		err      string
	}{
		{
			name: "on with data", entityID: "light.kitchen_lights",
			command: Command{State: "on", Data: map[string]string{"brightness": "128", "rgb_color": "[255, 0, 0]", "effect": "rainbow"}},
			want: Call{Domain: "light", Service: "turn_on", EntityID: "light.kitchen_lights",
				Data: map[string]any{"brightness": float64(128), "rgb_color": []any{float64(255), float64(0), float64(0)}, "effect": "rainbow"}},
		},
		{
			name: "off", entityID: "switch.decorative_lights", command: Command{State: "off"},
			want: Call{Domain: "switch", Service: "turn_off", EntityID: "switch.decorative_lights", Data: map[string]any{}},
		},
		{
			name: "number value", entityID: "number.pwm_1", command: Command{State: "0.5"},
			want: Call{Domain: "number", Service: "set_value", EntityID: "number.pwm_1", Data: map[string]any{"value": 0.5}},
		},
		{
			name: "climate mode", entityID: "climate.hvac", command: Command{State: "heat"},
			want: Call{Domain: "climate", Service: "set_hvac_mode", EntityID: "climate.hvac", Data: map[string]any{"hvac_mode": "heat"}},
		},
		{
			name: "cover closed", entityID: "cover.garage_door", command: Command{State: "closed"},
			want: Call{Domain: "cover", Service: "close_cover", EntityID: "cover.garage_door", Data: map[string]any{}},
		},
		{
			name: "explicit service", entityID: "cover.hall_window",
			command: Command{Service: "set_cover_position", Data: map[string]string{"position": "30"}},
			want:    Call{Domain: "cover", Service: "set_cover_position", EntityID: "cover.hall_window", Data: map[string]any{"position": float64(30)}},
		},
		{
			name: "button needs a service", entityID: "button.push", command: Command{State: "pressed"},
			err: "button has no state to set: use service",
		},
		{
			name: "button press", entityID: "button.push", command: Command{Service: "press"},
			want: Call{Domain: "button", Service: "press", EntityID: "button.push", Data: map[string]any{}},
		},
		{
			name: "unknown state", entityID: "lock.front_door", command: Command{State: "jammed"},
			err: `lock state "jammed" maps to no service (one of locked, open, unlocked), or use service`,
		},
		{
			name: "light state that is not on or off", entityID: "light.bed_light", command: Command{State: "bright"},
			err: `light state "bright" is neither on nor off`,
		},
		{
			name: "sensor has nothing to command", entityID: "sensor.outside_temperature", command: Command{State: "20"},
			err: "no state of sensor maps to a service: use service",
		},
		{name: "nothing asked", entityID: "light.bed_light", command: Command{}, err: "set state or service"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Resolve(tc.entityID, tc.command)
			if tc.err != "" {
				assert.EqualError(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestCommandHashChangesWithEveryField(t *testing.T) {
	base := Command{State: "on", Data: map[string]string{"brightness": "128"}}
	assert.Equal(t, base.Hash(), Command{State: "on", Data: map[string]string{"brightness": "128"}}.Hash())
	for _, other := range []Command{
		{State: "off", Data: map[string]string{"brightness": "128"}},
		{State: "on", Data: map[string]string{"brightness": "129"}},
		{State: "on", Service: "turn_on", Data: map[string]string{"brightness": "128"}},
		{State: "on"},
	} {
		assert.NotEqual(t, base.Hash(), other.Hash(), "%+v", other)
	}
}

func TestEncodeAttributesKeepsSecretsOut(t *testing.T) {
	var states []State
	require.NoError(t, json.Unmarshal(fixture(t, "get_states.json"), &states))
	byID := map[string]State{}
	for _, s := range states {
		byID[s.EntityID] = s
	}

	camera := EncodeAttributes(byID["camera.demo_camera"].Attributes)
	assert.NotContains(t, camera, "access_token")
	assert.Equal(t, "/api/camera_proxy/camera.demo_camera?token=REDACTED", camera["entity_picture"])

	// The redaction must not depend on the fixture already being redacted.
	live := EncodeAttributes(map[string]any{
		"access_token":   "1e86e3017499e28091ef",
		"entity_picture": "/api/camera_proxy/camera.x?token=1e86e3017499e28091ef&w=1",
	})
	assert.Equal(t, map[string]string{"entity_picture": "/api/camera_proxy/camera.x?token=REDACTED&w=1"}, live)

	light := EncodeAttributes(byID["light.kitchen_lights"].Attributes)
	assert.Equal(t, "180", light["brightness"])
	assert.Equal(t, "Kitchen Lights", light["friendly_name"])
	assert.Equal(t, "[255,64,112]", light["rgb_color"])
	assert.Equal(t, "null", light["color_temp_kelvin"])

	long := EncodeAttributes(map[string]any{"playlist": string(make([]byte, MaxAttributeBytes+1))})
	assert.Empty(t, long)
}

func TestConvertValue(t *testing.T) {
	cases := []struct {
		name  string
		value any
		kind  FieldKind
		want  any
		err   string
	}{
		{name: "unknown keeps the state string", value: "21.5", kind: KindUnknown, want: "21.5"},
		{name: "unknown writes a number's string form", value: float64(180), kind: KindUnknown, want: "180"},
		{name: "unknown writes a list as JSON", value: []any{float64(255), float64(64)}, kind: KindUnknown, want: "[255,64]"},
		{name: "string from a number attribute", value: float64(180), kind: KindString, want: "180"},
		{name: "number from a state", value: "15.6", kind: KindNumber, want: 15.6},
		{name: "integer from a state", value: "3", kind: KindInteger, want: int64(3)},
		{name: "integer from 3.0", value: float64(3), kind: KindInteger, want: int64(3)},
		{name: "integer refuses 3.5", value: "3.5", kind: KindInteger, err: "3.5 is not an integer, and the field holds one"},
		{name: "int-or-string takes an integer", value: "3", kind: KindIntOrString, want: int64(3)},
		{name: "int-or-string keeps a percentage", value: "25%", kind: KindIntOrString, want: "25%"},
		{name: "boolean from on", value: "on", kind: KindBoolean, want: true},
		{name: "boolean from a JSON bool", value: false, kind: KindBoolean, want: false},
		{name: "boolean refuses unknown", value: "unknown", kind: KindBoolean, err: "unknown is not on, off, true or false, and the field holds a boolean"},
		{name: "number refuses text", value: "unavailable", kind: KindNumber, err: `"unavailable" is not a number, and the field holds one`},
		{name: "object refuses a string", value: "x", kind: KindObject, err: "x is not an object, and the field holds one"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ConvertValue(tc.value, tc.kind)
			if tc.err != "" {
				assert.EqualError(t, err, tc.err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestStoreKeepsAStateNewerThanTheList(t *testing.T) {
	s := NewStore()
	var changes []Change
	s.OnChange(func(c Change) { changes = append(changes, c) })

	// An event delivered while get_states was in flight.
	s.SetState("light.kitchen_lights", &State{EntityID: "light.kitchen_lights", State: "off",
		LastUpdated: "2026-12-05T18:00:02.000000+00:00"})
	s.Replace(&Registry{}, []State{
		{EntityID: "light.kitchen_lights", State: "on", LastUpdated: "2026-12-05T18:00:01.000000+00:00"},
		{EntityID: "light.bed_light", State: "off", LastUpdated: "2026-12-05T18:00:01.000000+00:00"},
	})

	got, _ := s.State("light.kitchen_lights")
	assert.Equal(t, "off", got.State)
	_, connected := s.Registry()
	assert.True(t, connected)
	assert.Equal(t, []Change{{Entities: []string{"light.kitchen_lights"}}, {Registry: true}}, changes)

	s.SetState("light.bed_light", nil)
	_, ok := s.State("light.bed_light")
	assert.False(t, ok, "a nil new_state removes the entity")

	s.SetDisconnected()
	r, connected := s.Registry()
	assert.NotNil(t, r, "the last registry is kept through an outage")
	assert.False(t, connected)
}
