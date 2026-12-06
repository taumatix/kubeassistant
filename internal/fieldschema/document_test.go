package fieldschema

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// builtinDocument is shaped like the API server's /openapi/v3/apis/apps/v1:
// every nested struct is a $ref wrapped in allOf beside its default, and
// IntOrString is a string of format int-or-string rather than the CRD
// extension.
const builtinDocument = `{
  "openapi": "3.0.0",
  "info": {"title": "Kubernetes", "version": "v1.37.0"},
  "paths": {},
  "components": {"schemas": {
    "io.k8s.api.apps.v1.Deployment": {
      "type": "object",
      "properties": {
        "apiVersion": {"type": "string"},
        "metadata": {"default": {}, "allOf": [{"$ref": "#/components/schemas/io.k8s.apimachinery.pkg.apis.meta.v1.ObjectMeta"}]},
        "spec": {"default": {}, "allOf": [{"$ref": "#/components/schemas/io.k8s.api.apps.v1.DeploymentSpec"}]},
        "status": {"default": {}, "allOf": [{"$ref": "#/components/schemas/io.k8s.api.apps.v1.DeploymentStatus"}]}
      },
      "x-kubernetes-group-version-kind": [{"group": "apps", "kind": "Deployment", "version": "v1"}]
    },
    "io.k8s.api.apps.v1.DeploymentSpec": {
      "type": "object",
      "properties": {
        "replicas": {"type": "integer", "format": "int32"},
        "paused": {"type": "boolean"},
        "strategy": {"default": {}, "allOf": [{"$ref": "#/components/schemas/io.k8s.api.apps.v1.DeploymentStrategy"}]},
        "template": {"default": {}, "allOf": [{"$ref": "#/components/schemas/io.k8s.api.core.v1.PodTemplateSpec"}]}
      }
    },
    "io.k8s.api.apps.v1.DeploymentStrategy": {
      "type": "object",
      "properties": {
        "rollingUpdate": {"allOf": [{"$ref": "#/components/schemas/io.k8s.api.apps.v1.RollingUpdateDeployment"}]}
      }
    },
    "io.k8s.api.apps.v1.RollingUpdateDeployment": {
      "type": "object",
      "properties": {
        "maxSurge": {"allOf": [{"$ref": "#/components/schemas/io.k8s.apimachinery.pkg.util.intstr.IntOrString"}]}
      }
    },
    "io.k8s.apimachinery.pkg.util.intstr.IntOrString": {"type": "string", "format": "int-or-string"},
    "io.k8s.api.apps.v1.DeploymentStatus": {
      "type": "object",
      "properties": {"readyReplicas": {"type": "integer", "format": "int32"}}
    },
    "io.k8s.api.core.v1.PodTemplateSpec": {
      "type": "object",
      "properties": {"metadata": {"default": {}, "allOf": [{"$ref": "#/components/schemas/io.k8s.apimachinery.pkg.apis.meta.v1.ObjectMeta"}]}}
    },
    "io.k8s.apimachinery.pkg.apis.meta.v1.ObjectMeta": {
      "type": "object",
      "properties": {
        "name": {"type": "string"},
        "labels": {"type": "object", "additionalProperties": {"type": "string", "default": ""}}
      }
    }
  }}
}`

// crdDocument is shaped like what the API server publishes for a CRD: the
// structural schema inline, with its x-kubernetes extensions kept.
const crdDocument = `{
  "openapi": "3.0.0",
  "info": {"title": "Kubernetes CRD Swagger", "version": "v0.1.0"},
  "paths": {},
  "components": {"schemas": {
    "dev.example.v1.Thermostat": {
      "type": "object",
      "properties": {
        "metadata": {"allOf": [{"$ref": "#/components/schemas/io.k8s.apimachinery.pkg.apis.meta.v1.ObjectMeta"}]},
        "spec": {
          "type": "object",
          "properties": {
            "target": {"type": "number"},
            "setpoint": {"type": "integer", "nullable": true},
            "fan": {"x-kubernetes-int-or-string": true, "anyOf": [{"type": "integer"}, {"type": "string"}]},
            "mode": {"type": "string"},
            "zones": {"type": "array", "items": {"type": "string"}},
            "schedule": {"type": "object", "properties": {"start": {"type": "string"}}},
            "extra": {"type": "object", "x-kubernetes-preserve-unknown-fields": true},
            "anything": {"x-kubernetes-preserve-unknown-fields": true},
            "tags": {"type": "object", "additionalProperties": true}
          }
        }
      },
      "x-kubernetes-group-version-kind": [{"group": "example.dev", "kind": "Thermostat", "version": "v1"}]
    },
    "io.k8s.apimachinery.pkg.apis.meta.v1.ObjectMeta": {
      "type": "object",
      "properties": {"name": {"type": "string"}}
    }
  }}
}`

var (
	deployment = schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"}
	thermostat = schema.GroupVersionKind{Group: "example.dev", Version: "v1", Kind: "Thermostat"}
)

func parse(t *testing.T, raw string) *Document {
	t.Helper()
	document, err := Parse([]byte(raw))
	require.NoError(t, err)
	return document
}

func typeAt(t *testing.T, raw string, gvk schema.GroupVersionKind, segments ...string) Type {
	t.Helper()
	got, err := parse(t, raw).Lookup(gvk, segments)
	require.NoError(t, err)
	return got
}

func TestABuiltinFieldIsFoundThroughRefsWrappedInAllOf(t *testing.T) {
	assert.Equal(t, Integer, typeAt(t, builtinDocument, deployment, "spec", "replicas"))
	assert.Equal(t, Boolean, typeAt(t, builtinDocument, deployment, "spec", "paused"))
	assert.Equal(t, Integer, typeAt(t, builtinDocument, deployment, "status", "readyReplicas"))
	assert.Equal(t, String, typeAt(t, builtinDocument, deployment, "spec", "template", "metadata", "name"))
	assert.Equal(t, Object, typeAt(t, builtinDocument, deployment, "spec", "strategy"))
}

func TestABuiltinIntOrStringIsAFormatNotAnExtension(t *testing.T) {
	assert.Equal(t, IntOrString, typeAt(t, builtinDocument, deployment,
		"spec", "strategy", "rollingUpdate", "maxSurge"))
}

func TestAMapKeyTakesTheTypeOfItsValues(t *testing.T) {
	assert.Equal(t, String, typeAt(t, builtinDocument, deployment, "metadata", "labels", "app.kubernetes.io/name"))
}

func TestACRDFieldTakesItsDeclaredType(t *testing.T) {
	assert.Equal(t, Number, typeAt(t, crdDocument, thermostat, "spec", "target"))
	assert.Equal(t, Integer, typeAt(t, crdDocument, thermostat, "spec", "setpoint"), "nullable changes nothing")
	assert.Equal(t, String, typeAt(t, crdDocument, thermostat, "spec", "mode"))
	assert.Equal(t, Array, typeAt(t, crdDocument, thermostat, "spec", "zones"))
	assert.Equal(t, String, typeAt(t, crdDocument, thermostat, "spec", "schedule", "start"))
}

func TestACRDIntOrStringIsTheExtension(t *testing.T) {
	assert.Equal(t, IntOrString, typeAt(t, crdDocument, thermostat, "spec", "fan"))
}

func TestUnderPreservedUnknownFieldsTheSchemaSaysNothing(t *testing.T) {
	assert.Equal(t, Unknown, typeAt(t, crdDocument, thermostat, "spec", "extra", "anything"))
	assert.Equal(t, Unknown, typeAt(t, crdDocument, thermostat, "spec", "extra", "deep", "down"))
	assert.Equal(t, Unknown, typeAt(t, crdDocument, thermostat, "spec", "anything"),
		"a field with no type of its own is unknown")
	assert.Equal(t, Unknown, typeAt(t, crdDocument, thermostat, "spec", "tags", "colour"),
		"additionalProperties: true allows any value")
}

func TestAFieldTheSchemaDoesNotDeclareIsNotInIt(t *testing.T) {
	for _, segments := range [][]string{
		{"spec", "replica"},
		{"spec", "replicas", "value"},
		{"spec", "strategy", "nope"},
		{"nope"},
	} {
		_, err := parse(t, builtinDocument).Lookup(deployment, segments)
		var missing *NotInSchemaError
		require.ErrorAs(t, err, &missing, "%v", segments)
	}

	_, err := parse(t, crdDocument).Lookup(thermostat, []string{"spec", "schedule", "end"})
	var missing *NotInSchemaError
	require.ErrorAs(t, err, &missing)
	assert.Equal(t, "end", missing.Key)
	assert.Equal(t, "Thermostat has no field .spec.schedule.end", err.Error())
}

func TestAKindTheDocumentDoesNotPublishIsReportedAsSuch(t *testing.T) {
	_, err := parse(t, builtinDocument).Lookup(schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "StatefulSet"},
		[]string{"spec"})
	assert.ErrorIs(t, err, ErrKindNotPublished)
}

func TestAReferenceCycleDoesNotHang(t *testing.T) {
	cyclic := `{"openapi": "3.0.0", "info": {"title": "x", "version": "1"}, "paths": {}, "components": {"schemas": {
	  "a": {"$ref": "#/components/schemas/b", "x-kubernetes-group-version-kind": [{"group": "g", "kind": "A", "version": "v1"}]},
	  "b": {"$ref": "#/components/schemas/a"}
	}}}`
	got, err := parse(t, cyclic).Lookup(schema.GroupVersionKind{Group: "g", Version: "v1", Kind: "A"}, []string{"spec"})
	require.NoError(t, err)
	assert.Equal(t, Unknown, got)
}

func TestScalarTypesAreTheOnesACommandCanWrite(t *testing.T) {
	for _, scalar := range []Type{Integer, Number, Boolean, String, IntOrString} {
		assert.True(t, scalar.Scalar(), scalar.String())
	}
	for _, other := range []Type{Unknown, Object, Array} {
		assert.False(t, other.Scalar(), other.String())
	}
}
