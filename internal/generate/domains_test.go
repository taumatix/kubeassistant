package generate

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// haGoPath resolves the source directory of the homeassistant-go module that
// go.mod requires, the same way `make generate-platforms` does.
func haGoPath(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}",
		"github.com/taumatix/homeassistant-go").Output()
	if err != nil {
		t.Skipf("homeassistant-go module source not available: %v", err)
	}
	return strings.TrimSpace(string(out))
}

func loadDomains(t *testing.T) []Domain {
	t.Helper()
	domains, err := LoadDomains(haGoPath(t))
	require.NoError(t, err)
	return domains
}

func domainNamed(t *testing.T, domains []Domain, name string) Domain {
	t.Helper()
	for _, domain := range domains {
		if domain.Name == name {
			return domain
		}
	}
	t.Fatalf("no domain %q among %d loaded", name, len(domains))
	return Domain{}
}

func TestEveryHomeAssistantDomainIsFound(t *testing.T) {
	// homeassistant-go gives every domain with an MQTT discovery platform a
	// Config. Deriving from that rather than keeping a list here is what stops
	// kubeassistant silently falling behind Home Assistant.
	domains := loadDomains(t)
	assert.GreaterOrEqual(t, len(domains), 32,
		"expected every domain homeassistant-go models; got %d", len(domains))
}

func TestDomainNamesUseHomeAssistantSpelling(t *testing.T) {
	domains := loadDomains(t)
	for _, name := range []string{
		"sensor", "binary_sensor", "switch", "climate", "light", "cover",
		"device_tracker", "alarm_control_panel", "water_heater", "lawn_mower",
	} {
		domainNamed(t, domains, name)
	}
}

func TestControllabilityIsDerivedFromCommandTopics(t *testing.T) {
	// A domain is controllable exactly when Home Assistant has somewhere to
	// send a command. Deriving it means a new domain cannot be miscategorised
	// by someone forgetting to update a list.
	domains := loadDomains(t)

	for _, name := range []string{"switch", "light", "climate", "cover", "lock", "fan"} {
		assert.True(t, domainNamed(t, domains, name).Controllable(),
			"%s accepts commands and must be controllable", name)
	}
	for _, name := range []string{"sensor", "binary_sensor", "device_tracker", "image"} {
		assert.False(t, domainNamed(t, domains, name).Controllable(),
			"%s is read-only and must not be controllable", name)
	}
}

func TestRichDomainsHaveSeveralIndependentControls(t *testing.T) {
	// climate has NO plain command_topic. It has mode_command_topic,
	// temperature_command_topic, fan_mode_command_topic and more, each a
	// separate thing a user can set. A single-channel model would leave all
	// but one of them unreachable, so the shape is derived per domain.
	domains := loadDomains(t)

	climate := domainNamed(t, domains, "climate")
	assert.False(t, climate.SingleChannel(), "climate is not a single-control domain")
	assert.Greater(t, len(climate.Commands), 5, "climate exposes many controls")

	names := map[string]bool{}
	for _, command := range climate.Commands {
		names[command.Name] = true
	}
	for _, expected := range []string{"mode", "temperature", "fan_mode", "preset_mode"} {
		assert.True(t, names[expected], "climate must expose a %q control: %v", expected, names)
	}
	assert.False(t, names[""], "climate has no unnamed command topic")
}

func TestSimpleDomainsHaveOneUnnamedControl(t *testing.T) {
	// A switch is the simple case: one command topic, so its desired value can
	// stay a plain string.
	switchDomain := domainNamed(t, loadDomains(t), "switch")

	assert.True(t, switchDomain.SingleChannel())
	require.Len(t, switchDomain.Commands, 1)
	assert.Empty(t, switchDomain.Commands[0].Name)
	assert.Equal(t, "CommandTopic", switchDomain.Commands[0].TopicField)
}

func TestADomainCanMixNamedAndUnnamedControls(t *testing.T) {
	// cover has both a plain command topic and a tilt one, so it is neither
	// purely single-channel nor purely named.
	cover := domainNamed(t, loadDomains(t), "cover")

	assert.False(t, cover.SingleChannel())
	names := map[string]bool{}
	for _, command := range cover.Commands {
		names[command.Name] = true
	}
	assert.True(t, names[""], "cover has a plain command topic")
	assert.True(t, names["tilt"], "cover also has a tilt control")
}

func TestReadOnlyDomainsHaveNoControls(t *testing.T) {
	sensor := domainNamed(t, loadDomains(t), "sensor")
	assert.Empty(t, sensor.Commands)
	assert.False(t, sensor.SingleChannel(), "no controls is not one control")
}

func TestFieldsCarryTheirWireNamesAndDocumentation(t *testing.T) {
	// The doc comments say what each option accepts; carrying them through is
	// what makes kubectl explain useful on a generated kind.
	sensor := domainNamed(t, loadDomains(t), "sensor")
	require.NotEmpty(t, sensor.Fields)

	var deviceClass, expireAfter *Field
	for i := range sensor.Fields {
		switch sensor.Fields[i].GoName {
		case "DeviceClass":
			deviceClass = &sensor.Fields[i]
		case "ExpireAfter":
			expireAfter = &sensor.Fields[i]
		}
	}

	require.NotNil(t, deviceClass, "sensor must expose device_class")
	assert.Equal(t, "device_class", deviceClass.JSONName)
	assert.Contains(t, deviceClass.Doc, `Allowed: "date"`, "what the comment says about the option must survive")
	assert.NotContains(t, deviceClass.Doc, "DeviceClass",
		"the field name homeassistant-go repeats at the start of each comment must be trimmed")

	require.NotNil(t, expireAfter, "sensor must expose expire_after")
	assert.Equal(t, "*int", expireAfter.Type)
	assert.Equal(t, `Home Assistant's "expire_after" option.`, expireAfter.Doc,
		"an option the library says nothing about is still named by its wire key")
}

func TestRequiredIsNotRepeatedOntoOptionalFields(t *testing.T) {
	// Every generated field is optional in Kubernetes, because kubeassistant
	// fills in the topics Home Assistant requires. "Required." in kubectl
	// explain would say the opposite.
	for _, domain := range loadDomains(t) {
		for _, field := range domain.Fields {
			assert.NotContains(t, field.Doc, "Required.", "%s %s", domain.Name, field.JSONName)
		}
	}
}

func TestOnlyPackagesWithADiscoveryConfigAreDomains(t *testing.T) {
	// media_player and weather are entity domains with no MQTT discovery
	// platform, so there is nothing to publish for them.
	for _, domain := range loadDomains(t) {
		assert.NotContains(t, []string{"media_player", "weather"}, domain.Name)
	}
}

// fakeModule writes a module holding one domain package.
func fakeModule(t *testing.T, source string) string {
	t.Helper()
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module fake\n\ngo 1.26\n"), 0o600))
	require.NoError(t, os.MkdirAll(filepath.Join(dir, "domains", "thing"), 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "domains", "thing", "config.go"), []byte(source), 0o600))
	return dir
}

func TestTheDomainNameComesFromTheDomainConstant(t *testing.T) {
	dir := fakeModule(t, "package thing\n\nconst Domain = \"odd_name_2x\"\n\ntype Config struct{}\n")

	domains, err := LoadDomains(dir)

	require.NoError(t, err)
	require.Len(t, domains, 1)
	assert.Equal(t, "odd_name_2x", domains[0].Name)
	assert.Equal(t, "OddName2x", domains[0].GoName)
}

func TestAConfigWithoutADomainConstantIsAnError(t *testing.T) {
	// Skipping it would silently remove a platform from the CRDs.
	dir := fakeModule(t, "package thing\n\ntype Config struct{}\n")

	_, err := LoadDomains(dir)

	assert.ErrorContains(t, err, "Domain")
}

func TestAnUnrecognisedFieldTypeFailsGeneration(t *testing.T) {
	// A renamed library type once treated as "not expressible" would silently
	// remove the field from the CRDs, and the API server would then prune it
	// from stored objects.
	domains := []Domain{{
		Name: "thing", GoName: "Thing",
		Fields: []Field{{GoName: "Odd", JSONName: "odd", Type: "*ha.Surprise"}},
	}}

	_, configsErr := EmitDomainConfigs("v1", domains)

	assert.ErrorContains(t, configsErr, "*ha.Surprise")
}

func TestLongDocumentationIsCutBetweenCharacters(t *testing.T) {
	// A cut in the middle of a multi-byte character would put invalid UTF-8
	// into the CRD.
	assert.True(t, utf8.ValidString(TruncateDoc(strings.Repeat("°", 300))))
}

func TestTheSurfaceIsLargeEnoughToBeWorthGenerating(t *testing.T) {
	// If this were a handful of fields per domain, a hand-written union would
	// be reasonable. It is not.
	domains := loadDomains(t)
	total := 0
	for _, domain := range domains {
		total += len(domain.Fields)
	}
	assert.Greater(t, total, 500, "expected the full Home Assistant MQTT surface")
}

func TestDomainsAreSortedForDeterministicOutput(t *testing.T) {
	// Generated files must be byte-identical between runs, or `make verify`
	// fails on nothing.
	domains := loadDomains(t)
	for i := 1; i < len(domains); i++ {
		assert.LessOrEqual(t, domains[i-1].Name, domains[i].Name)
	}
}

func TestSnakeCase(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{name: "simple", in: "Sensor", want: "sensor"},
		{name: "two words", in: "BinarySensor", want: "binary_sensor"},
		{name: "three words", in: "AlarmControlPanel", want: "alarm_control_panel"},
		{name: "acronym followed by word", in: "HVACMode", want: "hvac_mode"},
		{name: "leading acronym alone", in: "JSON", want: "json"},
		{name: "acronym in the middle", in: "PayloadHVACOff", want: "payload_hvac_off"},
		{name: "trailing digit", in: "Rgbw2", want: "rgbw2"},
		{name: "digit then word", in: "Rgb2Color", want: "rgb2_color"},
		{name: "already lower", in: "sensor", want: "sensor"},
		{name: "empty", in: "", want: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, SnakeCase(tc.in))
		})
	}
}
