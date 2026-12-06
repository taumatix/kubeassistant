package controller

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// etcdObjectLimit is the default maximum request size the API server accepts,
// and the practical ceiling on a CustomResourceDefinition.
const etcdObjectLimit = 1 << 20 // 1 MiB

// bindingCRDs are the CRDs carrying the full per-domain configuration surface.
var bindingCRDs = []string{"devicebindings", "clusterdevicebindings"}

// Every entity carries the whole Home Assistant configuration surface for all
// 32 domains, so whether the CRD fits under the object limit is measured
// rather than assumed.
func TestTheBindingCRDsFitWithinTheObjectLimit(t *testing.T) {
	for _, plural := range bindingCRDs {
		path := filepath.Join("..", "..", "config", "crd", "bases", "kubeassistant.taumatix.dev_"+plural+".yaml")
		info, err := os.Stat(path)
		require.NoError(t, err, "generated %s CRD not found; run make generate", plural)

		assert.Less(t, info.Size(), int64(etcdObjectLimit),
			"the %s CRD is %d bytes, at or past the API server's object limit; "+
				"trim field descriptions before trimming fields", plural, info.Size())
	}
}

func entitySchema(t *testing.T, plural string) apiextensionsv1.JSONSchemaProps {
	t.Helper()
	crd := &apiextensionsv1.CustomResourceDefinition{}
	require.NoError(t, k8sClient.Get(context.Background(),
		client.ObjectKey{Name: plural + ".kubeassistant.taumatix.dev"}, crd),
		"the API server did not accept the generated %s CRD", plural)

	entities := crd.Spec.Versions[0].Schema.OpenAPIV3Schema.Properties["spec"].Properties["entities"]
	require.NotNil(t, entities.AdditionalProperties, "entities must be a map")
	return *entities.AdditionalProperties.Schema
}

// Size is necessary but not sufficient: the API server also rejects schemas it
// considers too complex, CEL cost included. envtest installed these CRDs when
// the suite started, so reading them back proves they were accepted whole.
func TestTheAPIServerServesTheFullEntitySchema(t *testing.T) {
	for _, plural := range bindingCRDs {
		options := entitySchema(t, plural).Properties["options"]
		assert.GreaterOrEqual(t, len(options.Properties), 31,
			"every Home Assistant domain must be configurable on an entity; got %d", len(options.Properties))

		climate := options.Properties["climate"]
		assert.Greater(t, len(climate.Properties), 50,
			"climate's configuration surface is large and must survive generation")
	}
}

func TestDomainConfigurationCarriesDescriptions(t *testing.T) {
	sensor := entitySchema(t, "devicebindings").Properties["options"].Properties["sensor"]

	expireAfter, ok := sensor.Properties["expireAfter"]
	require.True(t, ok, "sensor must expose expire_after")
	assert.NotEmpty(t, expireAfter.Description, "a description must reach the CRD")
	assert.Less(t, len(expireAfter.Description), 400,
		"descriptions are truncated so a thousand of them do not approach the object limit")
}
