package fieldschema

import (
	"context"
	"fmt"
	"sync"

	"k8s.io/apimachinery/pkg/runtime/schema"
	"k8s.io/client-go/discovery"
	"k8s.io/client-go/openapi"
	"k8s.io/client-go/rest"
)

// Resolver looks fields up in the schemas the API server publishes, keeping
// one parsed document per GroupVersion.
//
// Each lookup lists the published documents again, which is one small request.
// The listing carries each document's URL with a hash of its content, so a
// changed CRD, or one installed since the last lookup, shows up as a URL the
// cache does not hold and is fetched again; an unchanged one is not.
type Resolver struct {
	client openapi.ClientWithContext

	mu        sync.Mutex
	documents map[string]cachedDocument
}

type cachedDocument struct {
	url      string
	document *Document
}

// NewResolver reads schemas through client, which must not cache the
// listing: an uncached discovery client's OpenAPIV3WithContext.
func NewResolver(client openapi.ClientWithContext) *Resolver {
	return &Resolver{client: client, documents: map[string]cachedDocument{}}
}

// NewResolverForConfig reads schemas from the API server config points at.
func NewResolverForConfig(config *rest.Config) (*Resolver, error) {
	client, err := discovery.NewDiscoveryClientForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("building a discovery client: %w", err)
	}
	// The context only scopes the client's logging; each request takes its own.
	return NewResolver(client.OpenAPIV3WithContext(context.Background())), nil
}

// Lookup returns the type the kind's schema declares at the path. It returns
// an error wrapping ErrKindNotPublished when the API server publishes no
// schema for the kind, and a *NotInSchemaError when the schema does not
// declare the path.
func (r *Resolver) Lookup(ctx context.Context, gvk schema.GroupVersionKind, segments []string) (Type, error) {
	document, err := r.document(ctx, gvk.GroupVersion())
	if err != nil {
		return Unknown, err
	}
	if document == nil {
		return Unknown, fmt.Errorf("%s: %w", gvk, ErrKindNotPublished)
	}
	return document.Lookup(gvk, segments)
}

func (r *Resolver) document(ctx context.Context, gv schema.GroupVersion) (*Document, error) {
	paths, err := r.client.PathsWithContext(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing OpenAPI v3 documents: %w", err)
	}
	path := documentPath(gv)
	published, ok := paths[path]
	if !ok {
		return nil, nil
	}
	url := published.ServerRelativeURL()

	r.mu.Lock()
	cached, ok := r.documents[path]
	r.mu.Unlock()
	if ok && cached.url == url {
		return cached.document, nil
	}

	raw, err := published.SchemaWithContext(ctx, "application/json")
	if err != nil {
		return nil, fmt.Errorf("fetching the OpenAPI v3 document for %s: %w", gv, err)
	}
	document, err := Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", gv, err)
	}

	r.mu.Lock()
	r.documents[path] = cachedDocument{url: url, document: document}
	r.mu.Unlock()
	return document, nil
}

// documentPath is the key the API server lists a GroupVersion's document
// under: api/v1 for the core group, apis/<group>/<version> for the rest.
func documentPath(gv schema.GroupVersion) string {
	if gv.Group == "" {
		return "api/" + gv.Version
	}
	return "apis/" + gv.Group + "/" + gv.Version
}
