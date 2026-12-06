package v1

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The CEL rule that lets a read-only domain sit on .status names those
// domains literally, because CEL cannot call Platform.Controllable. This
// catches the list falling behind homeassistant-go.
func TestTheWritablePathRuleNamesEveryReadOnlyDomain(t *testing.T) {
	quoted := make([]string, 0, len(readOnlyPlatforms))
	for _, platform := range readOnlyPlatforms {
		quoted = append(quoted, "'"+string(platform)+"'")
	}
	want := "self.platform in [" + strings.Join(quoted, ", ") + "]"

	for _, crd := range []string{"devicebindings", "clusterdevicebindings"} {
		raw, err := os.ReadFile(filepath.Join("..", "..", "config", "crd", "bases",
			"kubeassistant.taumatix.dev_"+crd+".yaml"))
		require.NoError(t, err, "run make generate")
		// The YAML folds long rules across lines.
		unfolded := strings.Join(strings.Fields(string(raw)), " ")
		assert.Contains(t, unfolded, want, crd)
	}
}
