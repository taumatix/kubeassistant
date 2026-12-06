// Package manifests_test builds the shipped kustomizations and hands the result
// to a real API server, so a manifest that would not apply fails CI rather than
// an install.
//
// The API server checks what YAML linting cannot: that every kind and field
// exists, that a Deployment is valid, that a DeviceBinding passes its CRD's
// schema and CEL rules. With the RBAC applied, its authorizer also answers
// what the operator's ServiceAccount may actually do.
package manifests_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	authorizationv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	policyv1 "k8s.io/api/policy/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/intstr"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
)

// kustomizeVersion is the CLI run when $KUSTOMIZE does not name one. Keep in
// step with KUSTOMIZE_VERSION in the Makefile.
const kustomizeVersion = "v5.8.3"

const (
	operatorNamespace = "kubeassistant"
	serviceAccount    = "system:serviceaccount:kubeassistant:kubeassistant"
	fieldOwner        = "deploy-check"
)

var k8sClient client.Client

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
		return 1, errors.New("KUBEBUILDER_ASSETS is unset: run with `make test` or `make deploy-check`")
	}
	// No CRDs installed up front: config/default carries them, and applying
	// them is part of what is checked.
	testEnv := &envtest.Environment{}
	cfg, err := testEnv.Start()
	if err != nil {
		return 1, fmt.Errorf("starting envtest: %w", err)
	}
	defer func() { _ = testEnv.Stop() }()

	scheme := runtime.NewScheme()
	if err := clientgoscheme.AddToScheme(scheme); err != nil {
		return 1, err
	}
	k8sClient, err = client.New(cfg, client.Options{Scheme: scheme})
	if err != nil {
		return 1, err
	}
	return m.Run(), nil
}

// build runs kustomize build on a directory under config/.
func build(t *testing.T, dir string) []*unstructured.Unstructured {
	t.Helper()
	command := strings.Fields(os.Getenv("KUSTOMIZE"))
	if len(command) == 0 {
		command = []string{"go", "run", "sigs.k8s.io/kustomize/kustomize/v5@" + kustomizeVersion}
	}
	command = append(command, "build", filepath.Join("..", "..", "config", dir))
	var stdout, stderr bytes.Buffer
	cmd := exec.Command(command[0], command[1:]...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	require.NoError(t, cmd.Run(), "kustomize build config/%s: %s", dir, stderr.String())

	var objects []*unstructured.Unstructured
	decoder := utilyaml.NewYAMLOrJSONDecoder(&stdout, 4096)
	for {
		object := &unstructured.Unstructured{}
		err := decoder.Decode(&object.Object)
		if errors.Is(err, io.EOF) {
			return objects
		}
		require.NoError(t, err)
		if len(object.Object) > 0 {
			objects = append(objects, object)
		}
	}
}

func apply(t *testing.T, object *unstructured.Unstructured, opts ...client.ApplyOption) error {
	t.Helper()
	object = object.DeepCopy()
	object.SetManagedFields(nil)
	return k8sClient.Apply(context.Background(), client.ApplyConfigurationFromUnstructured(object),
		append([]client.ApplyOption{client.FieldOwner(fieldOwner), client.ForceOwnership}, opts...)...)
}

// install applies objects for real, CRDs first, then waits for the CRDs to be
// served.
func install(t *testing.T, objects []*unstructured.Unstructured) {
	t.Helper()
	ordered := slices.Clone(objects)
	slices.SortStableFunc(ordered, func(a, b *unstructured.Unstructured) int {
		return installOrder(a) - installOrder(b)
	})
	for _, object := range ordered {
		require.NoError(t, apply(t, object), "applying %s %s", object.GetKind(), object.GetName())
		if object.GetKind() == "CustomResourceDefinition" {
			awaitEstablished(t, object.GetName())
		}
	}
}

func installOrder(object *unstructured.Unstructured) int {
	switch object.GetKind() {
	case "Namespace":
		return 0
	case "CustomResourceDefinition":
		return 1
	default:
		return 2
	}
}

func awaitEstablished(t *testing.T, name string) {
	t.Helper()
	require.Eventually(t, func() bool {
		crd := &unstructured.Unstructured{}
		crd.SetAPIVersion("apiextensions.k8s.io/v1")
		crd.SetKind("CustomResourceDefinition")
		if err := k8sClient.Get(context.Background(), client.ObjectKey{Name: name}, crd); err != nil {
			return false
		}
		conditions, _, _ := unstructured.NestedSlice(crd.Object, "status", "conditions")
		for _, raw := range conditions {
			condition, _ := raw.(map[string]any)
			if condition["type"] == "Established" && condition["status"] == "True" {
				return true
			}
		}
		return false
	}, eventuallyTimeout, eventuallyTick, "CRD %s never became established", name)
}

func ensureNamespace(t *testing.T, name string) {
	t.Helper()
	err := k8sClient.Create(context.Background(), &corev1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: name}})
	if !apierrors.IsAlreadyExists(err) {
		require.NoError(t, err)
	}
}

func TestTheDefaultInstallAndTheSamplesApply(t *testing.T) {
	deploy := build(t, "default")
	samples := build(t, "samples")

	// Everything in config/default, as `kubectl apply --server-side` would
	// send it. A dry run of the namespaced objects alone would fail on their
	// namespace not existing, so the install is applied for real.
	install(t, deploy)

	// The samples land in namespaces an admin creates; their objects are
	// checked by a server-side dry run, which runs admission and validation
	// and stores nothing.
	for _, object := range samples {
		if object.GetNamespace() != "" {
			ensureNamespace(t, object.GetNamespace())
		}
	}
	for _, object := range samples {
		assert.NoError(t, apply(t, object, client.DryRunAll),
			"sample %s %s/%s", object.GetKind(), object.GetNamespace(), object.GetName())
	}
}

func TestTheDefaultInstallIsComplete(t *testing.T) {
	kinds := map[string]int{}
	for _, object := range build(t, "default") {
		kinds[object.GetKind()]++
	}
	assert.Equal(t, map[string]int{
		"Namespace": 1,
		// DeviceBinding, ClusterDeviceBinding, and mirroring's
		// HomeAssistantMirror, HomeAssistantDevice and
		// HomeAssistantEntityBinding.
		"CustomResourceDefinition": 5,
		"ServiceAccount":           1,
		"ClusterRole":              1,
		"ClusterRoleBinding":       1,
		"Role":                     1,
		"RoleBinding":              1,
		"Deployment":               1,
		"PodDisruptionBudget":      1,
	}, kinds)
}

func TestEveryGeneratedCRDIsInstalled(t *testing.T) {
	// config/crd lists its files by name, so a CRD `make generate` adds is
	// missing from the install until someone lists it too.
	generated, err := filepath.Glob(filepath.Join("..", "..", "config", "crd", "bases", "*.yaml"))
	require.NoError(t, err)
	require.NotEmpty(t, generated)
	var want []string
	for _, path := range generated {
		// controller-gen names each file <group>_<plural>.yaml.
		group, plural, _ := strings.Cut(strings.TrimSuffix(filepath.Base(path), ".yaml"), "_")
		want = append(want, plural+"."+group)
	}

	var installed []string
	for _, object := range build(t, "default") {
		if object.GetKind() == "CustomResourceDefinition" {
			installed = append(installed, object.GetName())
		}
	}
	assert.ElementsMatch(t, want, installed)
}

func TestTheInstallPinsTheRelease(t *testing.T) {
	container := operatorDeployment(t).Spec.Template.Spec.Containers[0]
	assert.Equal(t, "ghcr.io/taumatix/kubeassistant:v0.1.0", container.Image)
}

func TestADrainNeverTakesBothReplicas(t *testing.T) {
	deployment := operatorDeployment(t)
	var budget *policyv1.PodDisruptionBudget
	for _, object := range build(t, "default") {
		if object.GetKind() == "PodDisruptionBudget" {
			budget = &policyv1.PodDisruptionBudget{}
			require.NoError(t, runtime.DefaultUnstructuredConverter.FromUnstructured(object.Object, budget))
		}
	}
	require.NotNil(t, budget, "config/default has no PodDisruptionBudget")

	assert.Equal(t, intstr.FromInt32(1), *budget.Spec.MinAvailable)
	assert.Equal(t, deployment.Spec.Selector, budget.Spec.Selector,
		"the budget must select the operator's own pods")
	assert.Greater(t, *deployment.Spec.Replicas, int32(1),
		"with one replica, minAvailable 1 would block every drain")
}

func operatorDeployment(t *testing.T) *appsv1.Deployment {
	t.Helper()
	for _, object := range build(t, "default") {
		if object.GetKind() != "Deployment" {
			continue
		}
		deployment := &appsv1.Deployment{}
		require.NoError(t, runtime.DefaultUnstructuredConverter.FromUnstructured(object.Object, deployment))
		return deployment
	}
	t.Fatal("config/default has no Deployment")
	return nil
}

func TestTheOperatorRunsLockedDown(t *testing.T) {
	deployment := operatorDeployment(t)
	pod := deployment.Spec.Template.Spec
	require.Len(t, pod.Containers, 1)
	container := pod.Containers[0]

	assert.Equal(t, "kubeassistant", pod.ServiceAccountName)
	require.NotNil(t, pod.SecurityContext)
	require.NotNil(t, pod.SecurityContext.SeccompProfile)
	assert.Equal(t, corev1.SeccompProfileTypeRuntimeDefault, pod.SecurityContext.SeccompProfile.Type)
	assert.Equal(t, ptrTo(true), pod.SecurityContext.RunAsNonRoot)

	security := container.SecurityContext
	require.NotNil(t, security)
	assert.Equal(t, ptrTo(true), security.ReadOnlyRootFilesystem)
	assert.Equal(t, ptrTo(false), security.AllowPrivilegeEscalation)
	require.NotNil(t, security.Capabilities)
	assert.Equal(t, []corev1.Capability{"ALL"}, security.Capabilities.Drop)

	assert.False(t, container.Resources.Requests.Cpu().IsZero(), "no CPU request")
	assert.False(t, container.Resources.Requests.Memory().IsZero(), "no memory request")
	assert.True(t, strings.HasPrefix(container.Image, "ghcr.io/taumatix/kubeassistant:"), container.Image)
}

func TestTheOperatorElectsALeaderAndIsProbed(t *testing.T) {
	deployment := operatorDeployment(t)
	container := deployment.Spec.Template.Spec.Containers[0]

	assert.Contains(t, container.Args, "--leader-elect")
	require.NotNil(t, container.LivenessProbe)
	require.NotNil(t, container.ReadinessProbe)
	assert.Equal(t, "/healthz", container.LivenessProbe.HTTPGet.Path)
	assert.Equal(t, "/readyz", container.ReadinessProbe.HTTPGet.Path)
	assert.Equal(t, int32(8081), container.LivenessProbe.HTTPGet.Port.IntVal)
}

func TestBrokerCredentialsComeFromAnOptionalSecret(t *testing.T) {
	// Optional, so the shipped manifest also runs against an anonymous broker,
	// and never a literal value in the pod spec.
	container := operatorDeployment(t).Spec.Template.Spec.Containers[0]
	byName := map[string]corev1.EnvVar{}
	for _, env := range container.Env {
		byName[env.Name] = env
	}
	for _, name := range []string{"KUBEASSISTANT_BROKER_USERNAME", "KUBEASSISTANT_BROKER_PASSWORD"} {
		env, ok := byName[name]
		require.True(t, ok, "%s is not set", name)
		assert.Empty(t, env.Value, "%s carries a literal value", name)
		require.NotNil(t, env.ValueFrom)
		require.NotNil(t, env.ValueFrom.SecretKeyRef, "%s is not from a Secret", name)
		assert.Equal(t, "kubeassistant-broker", env.ValueFrom.SecretKeyRef.Name)
		assert.Equal(t, ptrTo(true), env.ValueFrom.SecretKeyRef.Optional)
	}
}

// can asks the API server's RBAC authorizer whether the operator's
// ServiceAccount may do verb on resource.
func can(t *testing.T, verb, group, resource, namespace string) bool {
	t.Helper()
	review := &authorizationv1.SubjectAccessReview{Spec: authorizationv1.SubjectAccessReviewSpec{
		User:   serviceAccount,
		Groups: []string{"system:serviceaccounts", "system:serviceaccounts:" + operatorNamespace, "system:authenticated"},
		ResourceAttributes: &authorizationv1.ResourceAttributes{
			Verb: verb, Group: group, Resource: resource, Namespace: namespace,
		},
	}}
	require.NoError(t, k8sClient.Create(context.Background(), review))
	return review.Status.Allowed
}

// canGetURL asks whether the operator's ServiceAccount may get a path that is
// not a resource.
func canGetURL(t *testing.T, path string) bool {
	t.Helper()
	review := &authorizationv1.SubjectAccessReview{Spec: authorizationv1.SubjectAccessReviewSpec{
		User:                  serviceAccount,
		Groups:                []string{"system:serviceaccounts", "system:serviceaccounts:" + operatorNamespace, "system:authenticated"},
		NonResourceAttributes: &authorizationv1.NonResourceAttributes{Verb: "get", Path: path},
	}}
	require.NoError(t, k8sClient.Create(context.Background(), review))
	return review.Status.Allowed
}

func TestTheOperatorMayDoWhatItNeedsAndNoMore(t *testing.T) {
	install(t, build(t, "default"))

	// Leader election, in its own namespace only.
	for _, verb := range []string{"get", "create", "update"} {
		assert.True(t, can(t, verb, "coordination.k8s.io", "leases", operatorNamespace), "leases %s", verb)
	}
	assert.False(t, can(t, "update", "coordination.k8s.io", "leases", "kube-system"),
		"may take over another namespace's leases")

	// The OpenAPI documents commands are typed from. No shipped rule grants
	// them; Kubernetes's own system:discovery role does, to every
	// authenticated identity.
	assert.True(t, canGetURL(t, "/openapi/v3"))
	assert.True(t, canGetURL(t, "/openapi/v3/apis/apps/v1"))

	// Its own API.
	assert.True(t, can(t, "watch", "kubeassistant.taumatix.dev", "devicebindings", ""))
	assert.True(t, can(t, "patch", "kubeassistant.taumatix.dev", "clusterdevicebindings/status", ""))

	// Mirroring: it creates and deletes the HomeAssistantDevices it mirrors,
	// and only reads the mirrors and entity bindings people write.
	for _, verb := range []string{"create", "delete", "watch"} {
		assert.True(t, can(t, verb, "kubeassistant.taumatix.dev", "homeassistantdevices", "home"),
			"homeassistantdevices %s", verb)
	}
	assert.True(t, can(t, "watch", "kubeassistant.taumatix.dev", "homeassistantmirrors", ""))
	assert.True(t, can(t, "patch", "kubeassistant.taumatix.dev", "homeassistantentitybindings/status", "home"))
	assert.False(t, can(t, "update", "kubeassistant.taumatix.dev", "homeassistantmirrors", ""),
		"may rewrite a mirror's spec")

	// Nothing on targets until an admin grants it, and never Secrets.
	assert.False(t, can(t, "list", "apps", "deployments", "home"))
	assert.False(t, can(t, "get", "", "secrets", "home"))
}

// config/mirror is config/default with mirroring on: the URL, and the token
// read from a file mounted from a Secret, never a value in the pod spec.
func TestTheMirrorInstallMountsTheTokenFromASecret(t *testing.T) {
	objects := build(t, "mirror")
	install(t, objects)

	var deployment *appsv1.Deployment
	for _, object := range objects {
		if object.GetKind() == "Deployment" {
			deployment = &appsv1.Deployment{}
			require.NoError(t, runtime.DefaultUnstructuredConverter.FromUnstructured(object.Object, deployment))
		}
	}
	require.NotNil(t, deployment, "config/mirror has no Deployment")
	pod := deployment.Spec.Template.Spec
	container := pod.Containers[0]

	assert.Contains(t, container.Args, "--leader-elect", "mirroring dropped leader election")
	assert.Contains(t, container.Args, "--ha-token-file=/var/run/secrets/kubeassistant/homeassistant/token")
	assert.True(t, slices.ContainsFunc(container.Args, func(a string) bool {
		return strings.HasPrefix(a, "--ha-url=http")
	}), "no --ha-url in %v", container.Args)
	assert.NotContains(t, container.Args, "--ha-control", "control is opt-in")
	for _, env := range container.Env {
		assert.NotContains(t, strings.ToLower(env.Name), "token", "the token reaches the pod as %s", env.Name)
	}

	require.Len(t, container.VolumeMounts, 1)
	mount := container.VolumeMounts[0]
	assert.True(t, mount.ReadOnly)
	assert.Equal(t, "/var/run/secrets/kubeassistant/homeassistant", mount.MountPath)
	require.Len(t, pod.Volumes, 1)
	secret := pod.Volumes[0].Secret
	require.NotNil(t, secret, "the token is not from a Secret")
	assert.Equal(t, "kubeassistant-homeassistant", secret.SecretName)
	assert.Nil(t, secret.Optional, "a missing token must stop the pod, not mirror nothing")
	assert.Equal(t, ptrTo(int32(0o400)), secret.DefaultMode)

	// Still locked down: the overlay must not loosen what config/default sets.
	assert.True(t, *container.SecurityContext.ReadOnlyRootFilesystem)
	assert.False(t, *container.SecurityContext.AllowPrivilegeEscalation)
}

func TestTheSampleGrantExposesDeploymentsInItsNamespaceOnly(t *testing.T) {
	// A DeviceBinding's targets are watched in its own namespace, so the
	// sample grants a Role there and nothing cluster-wide.
	install(t, build(t, "default"))
	var grant []*unstructured.Unstructured
	for _, object := range build(t, "samples") {
		switch object.GetKind() {
		case "Role", "RoleBinding":
			ensureNamespace(t, object.GetNamespace())
			grant = append(grant, object)
		case "ClusterRole", "ClusterRoleBinding":
			t.Errorf("the sample grants %s %s cluster-wide", object.GetKind(), object.GetName())
		}
	}
	require.NotEmpty(t, grant, "config/samples has no target grant")
	install(t, grant)

	for _, verb := range []string{"get", "list", "watch", "patch"} {
		assert.True(t, can(t, verb, "apps", "deployments", "home"), "deployments %s", verb)
	}
	assert.False(t, can(t, "list", "apps", "deployments", "kube-system"))
	assert.False(t, can(t, "delete", "apps", "deployments", "home"))
	assert.False(t, can(t, "get", "", "secrets", "home"))

	// The entity binding sample writes one ConfigMap, and only that one.
	assert.True(t, canNamed(t, "patch", "", "configmaps", "home", "weather"))
	assert.False(t, canNamed(t, "patch", "", "configmaps", "home", "other"))
	assert.False(t, can(t, "list", "", "configmaps", "home"))
}

// canNamed is can for one named object.
func canNamed(t *testing.T, verb, group, resource, namespace, name string) bool {
	t.Helper()
	review := &authorizationv1.SubjectAccessReview{Spec: authorizationv1.SubjectAccessReviewSpec{
		User:   serviceAccount,
		Groups: []string{"system:serviceaccounts", "system:serviceaccounts:" + operatorNamespace, "system:authenticated"},
		ResourceAttributes: &authorizationv1.ResourceAttributes{
			Verb: verb, Group: group, Resource: resource, Namespace: namespace, Name: name,
		},
	}}
	require.NoError(t, k8sClient.Create(context.Background(), review))
	return review.Status.Allowed
}

const (
	eventuallyTimeout = 30 * time.Second
	eventuallyTick    = 100 * time.Millisecond
)

func ptrTo[T any](v T) *T { return ptr.To(v) }
