package fieldpath

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func mustParse(t *testing.T, raw string) Path {
	t.Helper()
	path, err := Parse(raw)
	require.NoError(t, err)
	return path
}

func TestParseSplitsDottedKeys(t *testing.T) {
	assert.Equal(t, []string{"spec", "replicas"}, mustParse(t, ".spec.replicas").Segments())
}

func TestParseKeepsADotInsideBrackets(t *testing.T) {
	path := mustParse(t, `.metadata.labels["app.kubernetes.io/name"]`)

	assert.Equal(t, []string{"metadata", "labels", "app.kubernetes.io/name"}, path.Segments())
}

func TestParseAcceptsABracketInTheMiddle(t *testing.T) {
	path := mustParse(t, `.spec["a.b"].c`)

	assert.Equal(t, []string{"spec", "a.b", "c"}, path.Segments())
}

func TestParseRefusesMalformedPaths(t *testing.T) {
	for _, raw := range []string{
		"",
		"spec.replicas",       // must start with a dot
		".",                   // empty key
		".spec..replicas",     // empty key
		".spec.",              // trailing dot
		`.spec["a`,            // unterminated bracket
		`.spec[a]`,            // unquoted bracket key
		`.spec[""]`,           // empty bracket key
		`.spec["a"]b`,         // junk after a bracket
		`.spec.containers[0]`, // list elements cannot be addressed
		`["spec"].replicas`,   // the first key must be dotted
	} {
		_, err := Parse(raw)
		assert.Error(t, err, "%q must be refused", raw)
	}
}

func TestStringReturnsThePathAsWritten(t *testing.T) {
	assert.Equal(t, `.metadata.labels["a.b"]`, mustParse(t, `.metadata.labels["a.b"]`).String())
}

func TestGetReadsANestedValue(t *testing.T) {
	object := map[string]any{"spec": map[string]any{"replicas": int64(3)}}

	value, found := mustParse(t, ".spec.replicas").Get(object)

	assert.True(t, found)
	assert.Equal(t, int64(3), value)
}

func TestGetReadsAKeyContainingADot(t *testing.T) {
	object := map[string]any{"metadata": map[string]any{
		"labels": map[string]any{"app.kubernetes.io/name": "jellyfin"},
	}}

	value, found := mustParse(t, `.metadata.labels["app.kubernetes.io/name"]`).Get(object)

	assert.True(t, found)
	assert.Equal(t, "jellyfin", value)
}

func TestGetReturnsAMapAsIs(t *testing.T) {
	object := map[string]any{"spec": map[string]any{"selector": map[string]any{"app": "x"}}}

	value, found := mustParse(t, ".spec.selector").Get(object)

	assert.True(t, found)
	assert.Equal(t, map[string]any{"app": "x"}, value)
}

func TestGetReportsAnAbsentField(t *testing.T) {
	object := map[string]any{"spec": map[string]any{}}

	_, found := mustParse(t, ".spec.replicas").Get(object)

	assert.False(t, found)
}

func TestGetTreatsNullAsAbsent(t *testing.T) {
	object := map[string]any{"spec": map[string]any{"replicas": nil}}

	_, found := mustParse(t, ".spec.replicas").Get(object)

	assert.False(t, found)
}

func TestGetDoesNotDescendThroughAScalar(t *testing.T) {
	object := map[string]any{"spec": "not a map"}

	_, found := mustParse(t, ".spec.replicas").Get(object)

	assert.False(t, found)
}

func TestReadOnlyCoversStatusAndMetadata(t *testing.T) {
	assert.True(t, mustParse(t, ".status.readyReplicas").ReadOnly())
	assert.True(t, mustParse(t, `.metadata.labels["a.b"]`).ReadOnly())
	assert.True(t, mustParse(t, ".status").ReadOnly())
	assert.False(t, mustParse(t, ".spec.replicas").ReadOnly())
	assert.False(t, mustParse(t, ".statusLine").ReadOnly())
}

func TestMergePatchCarriesOnlyTheField(t *testing.T) {
	patch := mustParse(t, ".spec.replicas").MergePatch(int64(2))

	assert.Equal(t, map[string]any{"spec": map[string]any{"replicas": int64(2)}}, patch)
}

func TestMergePatchBuildsABracketedKey(t *testing.T) {
	patch := mustParse(t, `.spec.settings["a.b"]`).MergePatch("on")

	assert.Equal(t, map[string]any{"spec": map[string]any{"settings": map[string]any{"a.b": "on"}}}, patch)
}
