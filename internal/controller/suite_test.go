package controller

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	corev1 "k8s.io/api/core/v1"
	apiextensionsv1 "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/client-go/rest"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/fieldschema"
)

// These tests run against a real API server rather than a fake client.
//
// That is not thoroughness for its own sake: Server-Side Apply field
// ownership, conflict detection and force semantics are implemented in the API
// server, and the fake client does not reproduce them. The whole ownership
// design rests on managedFields behaving exactly as the API server says it
// does, so testing it anywhere else would prove nothing.

// testDiscoveryPrefix is the discovery prefix every test publishes under.
const testDiscoveryPrefix = "homeassistant"

var (
	k8sClient client.Client
	testEnv   *envtest.Environment
	cfg       *rest.Config
	// schemas reads the schemas the suite's API server publishes.
	schemas *fieldschema.Resolver
)

func TestMain(m *testing.M) {
	code, err := runSuite(m)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(code)
}

func runSuite(m *testing.M) (int, error) {
	if os.Getenv("KUBEBUILDER_ASSETS") == "" {
		return 1, fmt.Errorf(
			"KUBEBUILDER_ASSETS is unset: these tests need a real API server.\n" +
				"Run them with `make test`, which resolves the binaries via setup-envtest")
	}

	testEnv = &envtest.Environment{
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "config", "crd", "bases")},
		ErrorIfCRDPathMissing: true,
	}

	var err error
	cfg, err = testEnv.Start()
	if err != nil {
		return 1, fmt.Errorf("starting envtest: %w", err)
	}
	defer func() { _ = testEnv.Stop() }()

	scheme := runtime.NewScheme()
	if err := kubeassistantv1.AddToScheme(scheme); err != nil {
		return 1, fmt.Errorf("registering kubeassistant types: %w", err)
	}
	// Bindings target built-in kinds, and the end-to-end tests create
	// Deployments and read Events.
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		return 1, fmt.Errorf("registering built-in types: %w", err)
	}
	// The CRD size tests read CustomResourceDefinitions back.
	if err := apiextensionsv1.AddToScheme(scheme); err != nil {
		return 1, fmt.Errorf("registering apiextensions types: %w", err)
	}

	k8sClient, err = client.New(cfg, client.Options{Scheme: scheme})
	if err != nil {
		return 1, fmt.Errorf("building client: %w", err)
	}
	schemas, err = fieldschema.NewResolverForConfig(cfg)
	if err != nil {
		return 1, fmt.Errorf("building the schema resolver: %w", err)
	}

	return m.Run(), nil
}

// newNamespace creates a namespace unique to a test, so objects from different
// tests cannot collide on name.
func newNamespace(t *testing.T) string {
	t.Helper()
	name := "test-" + sanitizeTestName(t.Name())
	ns := &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name}}
	if err := k8sClient.Create(context.Background(), ns); err != nil {
		t.Fatalf("creating namespace %s: %v", name, err)
	}
	return name
}
