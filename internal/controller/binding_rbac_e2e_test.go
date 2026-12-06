package controller

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/yaml"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
)

// These tests run the operator as a user RBAC restricts the way the README
// tells an admin to: the shipped ClusterRole for the operator's own kinds,
// and a Role granting Deployments in one namespace. They are what shows a
// namespaced grant is enough, since the suite's admin can do anything.

// grantShippedRole binds config/rbac/role.yaml, as generated, to user.
func grantShippedRole(t *testing.T, user string) {
	t.Helper()
	ctx := context.Background()
	raw, err := os.ReadFile(filepath.Join("..", "..", "config", "rbac", "role.yaml"))
	require.NoError(t, err)
	role := &rbacv1.ClusterRole{}
	require.NoError(t, yaml.Unmarshal(raw, role))
	role.Name = "kubeassistant-" + user
	require.NoError(t, k8sClient.Create(ctx, role))
	require.NoError(t, k8sClient.Create(ctx, &rbacv1.ClusterRoleBinding{
		ObjectMeta: metav1.ObjectMeta{Name: role.Name},
		RoleRef:    rbacv1.RoleRef{APIGroup: rbacv1.GroupName, Kind: "ClusterRole", Name: role.Name},
		Subjects:   []rbacv1.Subject{{APIGroup: rbacv1.GroupName, Kind: rbacv1.UserKind, Name: user}},
	}))
}

func awaitTargetWatched(t *testing.T, key client.ObjectKey) metav1.Condition {
	t.Helper()
	var watched metav1.Condition
	require.Eventually(t, func() bool {
		current := &kubeassistantv1.DeviceBinding{}
		require.NoError(t, k8sClient.Get(context.Background(), key, current))
		for _, c := range current.Status.Conditions {
			if c.Type == kubeassistantv1.ConditionTargetWatched {
				watched = c
				return true
			}
		}
		return false
	}, eventually, 50*time.Millisecond, "%s never reported TargetWatched", key)
	return watched
}

func TestANamespacedGrantIsEnoughForADeviceBindingInThatNamespace(t *testing.T) {
	ctx := context.Background()
	home := newNamespace(t)
	other := home + "-other"
	require.NoError(t, createNamespace(other))
	user := "kubeassistant-" + home
	grantShippedRole(t, user)
	grantDeployments(t, home, user)
	createDeployment(t, home, "jellyfin", map[string]string{"tier": "media"}, 1)
	createDeployment(t, other, "plex", map[string]string{"tier": "media"}, 1)

	server, watches := startOperatorAs(t, userConfig(t, user))

	// Published and commanded with nothing but the Role in home.
	allowed := replicasBinding(home, "media", replicasEntities())
	require.NoError(t, k8sClient.Create(ctx, allowed))
	deviceID := "ns_" + home + "_media_jellyfin"
	awaitRetained(t, server, configTopic(deviceID))
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/replicas/state", "1")
	assert.Equal(t, metav1.ConditionTrue, awaitTargetWatched(t, client.ObjectKeyFromObject(allowed)).Status)

	server.Publish(t, "kubeassistant/"+deviceID+"/replicas/set", "2", false)
	require.Eventually(t, func() bool {
		deployment := &appsv1.Deployment{}
		require.NoError(t, k8sClient.Get(ctx, client.ObjectKey{Namespace: home, Name: "jellyfin"}, deployment))
		return *deployment.Spec.Replicas == 2
	}, eventually, 50*time.Millisecond, "the command never reached spec.replicas")
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/replicas/state", "2")

	// The same binding in a namespace without the grant is reported.
	forbidden := replicasBinding(other, "media", replicasEntities())
	require.NoError(t, k8sClient.Create(ctx, forbidden))
	watched := awaitTargetWatched(t, client.ObjectKeyFromObject(forbidden))
	assert.Equal(t, metav1.ConditionFalse, watched.Status)
	assert.Equal(t, "Forbidden", watched.Reason)
	assert.Contains(t, watched.Message, "may not list deployments.apps in namespace "+other)
	_, published := server.Retained(configTopic("ns_" + other + "_media_plex"))
	assert.False(t, published)

	assert.Equal(t, []watchScope{{deploymentKind, home}}, watches.running(),
		"only home is watched; nothing across the cluster")

	// Deleting the last binding in home stops its informer.
	require.NoError(t, k8sClient.Delete(ctx, allowed))
	awaitCleared(t, server, configTopic(deviceID))
	require.Eventually(t, func() bool {
		return apierrors.IsNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(allowed), &kubeassistantv1.DeviceBinding{}))
	}, eventually, 50*time.Millisecond, "the finalizer was never released")
	require.Eventually(t, func() bool { return len(watches.running()) == 0 },
		eventually, 50*time.Millisecond, "the informer for home still runs: %v", watches.running())

	require.NoError(t, k8sClient.Delete(ctx, forbidden))
	require.Eventually(t, func() bool {
		return apierrors.IsNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(forbidden), &kubeassistantv1.DeviceBinding{}))
	}, eventually, 50*time.Millisecond, "a forbidden binding's finalizer was never released")
}

func TestAClusterBindingNeedsAClusterWideGrant(t *testing.T) {
	ctx := context.Background()
	home := newNamespace(t)
	user := "kubeassistant-" + home
	grantShippedRole(t, user)
	grantDeployments(t, home, user)
	_, watches := startOperatorAs(t, userConfig(t, user))

	b := &kubeassistantv1.ClusterDeviceBinding{
		ObjectMeta: metav1.ObjectMeta{Name: "media-" + home},
		Spec: kubeassistantv1.ClusterDeviceBindingSpec{
			Target: kubeassistantv1.ClusterBindingTarget{
				APIVersion: "apps/v1",
				Kind:       "Deployment",
				Selector:   metav1.LabelSelector{MatchLabels: map[string]string{"tier": "media"}},
			},
			Device:   kubeassistantv1.DeviceDetails{Name: "{{ .metadata.name }}"},
			Entities: replicasEntities(),
		},
	}
	require.NoError(t, k8sClient.Create(ctx, b))
	t.Cleanup(func() {
		require.NoError(t, k8sClient.Delete(ctx, b))
		require.Eventually(t, func() bool {
			return apierrors.IsNotFound(k8sClient.Get(ctx, client.ObjectKeyFromObject(b), &kubeassistantv1.ClusterDeviceBinding{}))
		}, eventually, 50*time.Millisecond)
	})

	var watched metav1.Condition
	require.Eventually(t, func() bool {
		current := &kubeassistantv1.ClusterDeviceBinding{}
		require.NoError(t, k8sClient.Get(ctx, client.ObjectKeyFromObject(b), current))
		for _, c := range current.Status.Conditions {
			if c.Type == kubeassistantv1.ConditionTargetWatched {
				watched = c
				return true
			}
		}
		return false
	}, eventually, 50*time.Millisecond)
	assert.Equal(t, "Forbidden", watched.Reason)
	assert.Contains(t, watched.Message, "may not list deployments.apps across the cluster")
	assert.Empty(t, watches.running(), "a forbidden cluster binding starts no informer")
}
