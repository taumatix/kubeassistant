package binding

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/fieldschema"
)

var defaultPayloads = Payloads{On: "ON", Off: "OFF"}

func TestEncodeState(t *testing.T) {
	assert.Equal(t, "jellyfin", EncodeState("jellyfin", defaultPayloads))
	assert.Equal(t, "3", EncodeState(int64(3), defaultPayloads))
	assert.Equal(t, "-12", EncodeState(int64(-12), defaultPayloads))
	assert.Equal(t, "0.5", EncodeState(0.5, defaultPayloads))
	assert.Equal(t, "21.25", EncodeState(21.25, defaultPayloads))
	assert.Equal(t, "10000000", EncodeState(1e7, defaultPayloads), "a number is decimal, never an exponent")
	assert.Equal(t, "ON", EncodeState(true, defaultPayloads))
	assert.Equal(t, "OFF", EncodeState(false, defaultPayloads))
	assert.Equal(t, `{"app":"x","tier":"media"}`,
		EncodeState(map[string]any{"tier": "media", "app": "x"}, defaultPayloads))
	assert.Equal(t, `["a",1]`, EncodeState([]any{"a", int64(1)}, defaultPayloads))
}

func TestEncodeStateUsesTheDomainsPayloads(t *testing.T) {
	payloads := Payloads{On: "suspended", Off: "running"}

	assert.Equal(t, "suspended", EncodeState(true, payloads))
	assert.Equal(t, "running", EncodeState(false, payloads))
}

func TestPayloadsForDefaultsToOnAndOff(t *testing.T) {
	assert.Equal(t, Payloads{On: "ON", Off: "OFF"}, PayloadsFor(kubeassistantv1.PlatformSwitch, nil))
}

func TestPayloadsForReadsTheDomainOptions(t *testing.T) {
	on, off := "OPEN", "CLOSE"
	options := &kubeassistantv1.DomainConfig{Switch: &kubeassistantv1.SwitchConfig{PayloadOn: &on, PayloadOff: &off}}

	assert.Equal(t, Payloads{On: "OPEN", Off: "CLOSE"}, PayloadsFor(kubeassistantv1.PlatformSwitch, options))
}

// convert converts for a field whose schema says nothing, so the value it
// holds, or the domain, decides.
func convert(t *testing.T, payload string, current any, platform kubeassistantv1.Platform) any {
	t.Helper()
	value, err := ConvertCommand(payload, Field{Current: current, Present: current != nil}, platform, defaultPayloads)
	require.NoError(t, err)
	return value
}

func refuse(t *testing.T, payload string, current any, platform kubeassistantv1.Platform) {
	t.Helper()
	_, err := ConvertCommand(payload, Field{Current: current, Present: current != nil}, platform, defaultPayloads)
	assert.Error(t, err, "%q must be refused for a field holding %#v", payload, current)
}

// convertDeclared converts for a field the schema declares, holding current.
func convertDeclared(t *testing.T, payload string, declared fieldschema.Type, current any) any {
	t.Helper()
	field := Field{Declared: declared, Current: current, Present: current != nil}
	value, err := ConvertCommand(payload, field, kubeassistantv1.PlatformText, defaultPayloads)
	require.NoError(t, err)
	return value
}

// refuseDeclared asserts the payload is refused, and returns why.
func refuseDeclared(t *testing.T, payload string, declared fieldschema.Type) string {
	t.Helper()
	_, err := ConvertCommand(payload, Field{Declared: declared}, kubeassistantv1.PlatformText, defaultPayloads)
	require.Error(t, err, "%q must be refused for a field declared %s", payload, declared)
	return err.Error()
}

func TestTheDeclaredTypeOutranksTheValueTheFieldHolds(t *testing.T) {
	assert.Equal(t, 20.5, convertDeclared(t, "20.5", fieldschema.Number, int64(20)),
		"a number field holding 20 is still a number field")
	assert.Equal(t, 20.0, convertDeclared(t, "20", fieldschema.Number, int64(20)))
	assert.Equal(t, int64(7), convertDeclared(t, "7", fieldschema.Integer, "7"))
	assert.Equal(t, "42", convertDeclared(t, "42", fieldschema.String, int64(1)))
}

func TestTheDeclaredTypeDecidesAnAbsentField(t *testing.T) {
	assert.Equal(t, int64(7), convertDeclared(t, "7", fieldschema.Integer, nil),
		"a text entity on an integer field writes an integer")
	assert.Equal(t, int64(7), convertDeclared(t, "7.0", fieldschema.Integer, nil))
	assert.Equal(t, 0.5, convertDeclared(t, "0.5", fieldschema.Number, nil))
	assert.Equal(t, true, convertDeclared(t, "ON", fieldschema.Boolean, nil))
	assert.Equal(t, "7", convertDeclared(t, "7", fieldschema.String, nil))
}

func TestAnIntOrStringFieldTakesAnIntegerWhereThePayloadIsOne(t *testing.T) {
	assert.Equal(t, int64(3), convertDeclared(t, "3", fieldschema.IntOrString, "25%"))
	assert.Equal(t, int64(3), convertDeclared(t, "3.0", fieldschema.IntOrString, nil))
	assert.Equal(t, "50%", convertDeclared(t, "50%", fieldschema.IntOrString, int64(1)))
	assert.Equal(t, "2.5", convertDeclared(t, "2.5", fieldschema.IntOrString, nil))
}

func TestADeclaredTypeRefusesWhatItCannotHold(t *testing.T) {
	assert.Contains(t, refuseDeclared(t, "2.5", fieldschema.Integer), `"2.5" is not an integer`)
	assert.Contains(t, refuseDeclared(t, "warm", fieldschema.Number), `"warm" is not a number`)
	assert.Contains(t, refuseDeclared(t, "NaN", fieldschema.Number), `"NaN" is not a number`)
	assert.Contains(t, refuseDeclared(t, "+Inf", fieldschema.Number), `"+Inf" is not a number`)
	assert.Contains(t, refuseDeclared(t, "maybe", fieldschema.Boolean), `"maybe" is neither "ON" nor "OFF"`)
	assert.Contains(t, refuseDeclared(t, `{"a":1}`, fieldschema.Object), "declared object")
	assert.Contains(t, refuseDeclared(t, `["a"]`, fieldschema.Array), "declared array")
}

func TestConvertFollowsTheTypeTheFieldHolds(t *testing.T) {
	assert.Equal(t, int64(2), convert(t, "2", int64(3), kubeassistantv1.PlatformNumber))
	assert.Equal(t, int64(2), convert(t, "2.0", int64(3), kubeassistantv1.PlatformNumber),
		"an integral decimal is still an integer")
	assert.Equal(t, 2.5, convert(t, "2.5", 1.5, kubeassistantv1.PlatformNumber))
	assert.Equal(t, true, convert(t, "ON", false, kubeassistantv1.PlatformSwitch))
	assert.Equal(t, false, convert(t, "OFF", true, kubeassistantv1.PlatformSwitch))
	assert.Equal(t, "heat", convert(t, "heat", "off", kubeassistantv1.PlatformSelect))
	assert.Equal(t, "42", convert(t, "42", "7", kubeassistantv1.PlatformText),
		"a string field stays a string even when the payload looks numeric")
	assert.Equal(t, map[string]any{"a": "b"}, convert(t, `{"a":"b"}`, map[string]any{}, kubeassistantv1.PlatformText))
	assert.Equal(t, []any{"x"}, convert(t, `["x"]`, []any{}, kubeassistantv1.PlatformText))
}

func TestConvertRefusesWhatTheFieldCannotHold(t *testing.T) {
	refuse(t, "2.5", int64(3), kubeassistantv1.PlatformNumber)
	refuse(t, "two", int64(3), kubeassistantv1.PlatformNumber)
	refuse(t, "two", 1.5, kubeassistantv1.PlatformNumber)
	refuse(t, "maybe", true, kubeassistantv1.PlatformSwitch)
	refuse(t, "true", true, kubeassistantv1.PlatformSwitch)
	refuse(t, `["a"]`, map[string]any{}, kubeassistantv1.PlatformText)
	refuse(t, `{"a":1}`, []any{}, kubeassistantv1.PlatformText)
	refuse(t, `not json`, map[string]any{}, kubeassistantv1.PlatformText)
}

func TestConvertUsesTheDomainsPayloadsForABool(t *testing.T) {
	payloads := Payloads{On: "suspend", Off: "resume"}

	value, err := ConvertCommand("suspend", Field{Declared: fieldschema.Boolean, Current: false, Present: true},
		kubeassistantv1.PlatformSwitch, payloads)

	require.NoError(t, err)
	assert.Equal(t, true, value)
}

func TestConvertLetsTheDomainDecideAnAbsentField(t *testing.T) {
	assert.Equal(t, int64(2), convert(t, "2", nil, kubeassistantv1.PlatformNumber))
	assert.Equal(t, 2.5, convert(t, "2.5", nil, kubeassistantv1.PlatformNumber))
	assert.Equal(t, true, convert(t, "ON", nil, kubeassistantv1.PlatformSwitch))
	assert.Equal(t, "2", convert(t, "2", nil, kubeassistantv1.PlatformText))
	assert.Equal(t, "ON", convert(t, "ON", nil, kubeassistantv1.PlatformSelect))

	refuse(t, "lots", nil, kubeassistantv1.PlatformNumber)
	refuse(t, "toggle", nil, kubeassistantv1.PlatformSwitch)
}
