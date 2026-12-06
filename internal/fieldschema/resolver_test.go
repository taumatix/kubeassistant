package fieldschema

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/openapi"
)

// fakeServer is a hand-written openapi.ClientWithContext serving one document
// per GroupVersion path, and counting the documents it was asked for.
type fakeServer struct {
	documents map[string]fakeDocument
	fetched   map[string]int
	pathsErr  error
}

type fakeDocument struct {
	url string
	raw string
}

func newFakeServer() *fakeServer {
	return &fakeServer{documents: map[string]fakeDocument{}, fetched: map[string]int{}}
}

func (f *fakeServer) serve(path, url, raw string) {
	f.documents[path] = fakeDocument{url: url, raw: raw}
}

func (f *fakeServer) PathsWithContext(context.Context) (map[string]openapi.GroupVersionWithContext, error) {
	if f.pathsErr != nil {
		return nil, f.pathsErr
	}
	out := map[string]openapi.GroupVersionWithContext{}
	for path, document := range f.documents {
		out[path] = fakeGroupVersion{server: f, path: path, document: document}
	}
	return out, nil
}

type fakeGroupVersion struct {
	server   *fakeServer
	path     string
	document fakeDocument
}

func (g fakeGroupVersion) SchemaWithContext(context.Context, string) ([]byte, error) {
	g.server.fetched[g.path]++
	return []byte(g.document.raw), nil
}

func (g fakeGroupVersion) ServerRelativeURL() string { return g.document.url }

func TestTheResolverReadsTheKindsGroupVersionDocument(t *testing.T) {
	server := newFakeServer()
	server.serve("apis/apps/v1", "/openapi/v3/apis/apps/v1?hash=1", builtinDocument)
	resolver := NewResolver(server)

	got, err := resolver.Lookup(context.Background(), deployment, []string{"spec", "replicas"})
	require.NoError(t, err)
	assert.Equal(t, Integer, got)
}

func TestTheCoreGroupLivesUnderApi(t *testing.T) {
	server := newFakeServer()
	server.serve("api/v1", "/openapi/v3/api/v1?hash=1", `{"openapi": "3.0.0", "info": {"title": "x", "version": "1"}, "paths": {},
	  "components": {"schemas": {"io.k8s.api.core.v1.ConfigMap": {"type": "object", "properties": {"immutable": {"type": "boolean"}},
	  "x-kubernetes-group-version-kind": [{"group": "", "kind": "ConfigMap", "version": "v1"}]}}}}`)

	got, err := NewResolver(server).Lookup(context.Background(),
		schema.GroupVersionKind{Version: "v1", Kind: "ConfigMap"}, []string{"immutable"})
	require.NoError(t, err)
	assert.Equal(t, Boolean, got)
}

func TestTheResolverFetchesADocumentOnceWhileItsHashHolds(t *testing.T) {
	server := newFakeServer()
	server.serve("apis/apps/v1", "/openapi/v3/apis/apps/v1?hash=1", builtinDocument)
	resolver := NewResolver(server)

	for range 3 {
		_, err := resolver.Lookup(context.Background(), deployment, []string{"spec", "replicas"})
		require.NoError(t, err)
	}
	assert.Equal(t, 1, server.fetched["apis/apps/v1"])
}

func TestAChangedSchemaIsFetchedAgain(t *testing.T) {
	server := newFakeServer()
	server.serve("apis/example.dev/v1", "/openapi/v3/apis/example.dev/v1?hash=1", crdDocument)
	resolver := NewResolver(server)
	_, err := resolver.Lookup(context.Background(), thermostat, []string{"spec", "humidity"})
	var missing *NotInSchemaError
	require.ErrorAs(t, err, &missing)

	// The CRD gained a field; the API server publishes it under a new hash.
	server.serve("apis/example.dev/v1", "/openapi/v3/apis/example.dev/v1?hash=2", `{"openapi": "3.0.0",
	  "info": {"title": "x", "version": "1"}, "paths": {}, "components": {"schemas": {"dev.example.v1.Thermostat": {
	  "type": "object", "properties": {"spec": {"type": "object", "properties": {"humidity": {"type": "number"}}}},
	  "x-kubernetes-group-version-kind": [{"group": "example.dev", "kind": "Thermostat", "version": "v1"}]}}}}`)

	got, err := resolver.Lookup(context.Background(), thermostat, []string{"spec", "humidity"})
	require.NoError(t, err)
	assert.Equal(t, Number, got)
	assert.Equal(t, 2, server.fetched["apis/example.dev/v1"])
}

func TestAGroupVersionThatIsNotPublishedYetIsReportedAsSuch(t *testing.T) {
	_, err := NewResolver(newFakeServer()).Lookup(context.Background(), thermostat, []string{"spec"})
	assert.ErrorIs(t, err, ErrKindNotPublished)
}

func TestAFailingServerIsAnError(t *testing.T) {
	server := newFakeServer()
	server.pathsErr = errors.New("connection refused")

	_, err := NewResolver(server).Lookup(context.Background(), deployment, []string{"spec"})
	assert.ErrorContains(t, err, "connection refused")
	assert.NotErrorIs(t, err, ErrKindNotPublished)
}
