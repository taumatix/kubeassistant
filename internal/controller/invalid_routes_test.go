package controller

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/hadevice"
)

// A binding edited into an invalid state keeps its devices on Home Assistant, but must stop writing
// through the paths it no longer accepts: someone fixing a misspelt path would otherwise watch the
// binding refuse it while commands still land on the old field.
func assertDropsRoutes(t *testing.T, invalidate func(*kubeassistantv1.DeviceBinding)) {
	t.Helper()
	command := hadevice.Command{DeviceID: "d", Slot: "replicas"}
	b := replicasBinding(newNamespace(t), "media", replicasEntities())
	invalidate(b)
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, _ := newBindingReconciler(allowAll())
	key := client.ObjectKeyFromObject(b)
	r.Router.Set(key, map[hadevice.Command]Route{command: {Name: "x"}})

	_, current := reconcileBinding(t, r, key)

	ready := findCondition(t, current.Status.Conditions, kubeassistantv1.ConditionReady)
	require.Equal(t, metav1.ConditionFalse, ready.Status, ready.Message)
	_, routed := r.Router.lookup(command)
	assert.False(t, routed, "the binding is %s and still routes commands", ready.Reason)
}

func TestInvalidPathDropsRoutes(t *testing.T) {
	assertDropsRoutes(t, func(b *kubeassistantv1.DeviceBinding) {
		b.Spec.Entities = map[string]kubeassistantv1.BindingEntity{
			"replicas": {Platform: kubeassistantv1.PlatformNumber, Path: ".spec.replicaz"},
		}
	})
}

func TestInvalidEntitiesDropRoutes(t *testing.T) {
	assertDropsRoutes(t, func(b *kubeassistantv1.DeviceBinding) {
		b.Spec.Entities = map[string]kubeassistantv1.BindingEntity{
			"hvac": {Platform: kubeassistantv1.PlatformClimate, Path: ".spec.replicas"},
		}
	})
}

func TestInvalidSelectorDropsRoutes(t *testing.T) {
	assertDropsRoutes(t, func(b *kubeassistantv1.DeviceBinding) {
		b.Spec.Target.Selector = metav1.LabelSelector{MatchExpressions: []metav1.LabelSelectorRequirement{
			{Key: "tier", Operator: "Bogus", Values: []string{"x"}},
		}}
	})
}

func TestACommandWaitsForTheBindingToBeFixed(t *testing.T) {
	ctx := context.Background()
	server := startOperator(t)
	ns := newNamespace(t)
	createDeployment(t, ns, "jellyfin", map[string]string{"tier": "media"}, 1)
	b := replicasBinding(ns, "media", map[string]kubeassistantv1.BindingEntity{
		"replicas": {Platform: kubeassistantv1.PlatformNumber, Path: ".spec.replicas"},
	})
	require.NoError(t, k8sClient.Create(ctx, b))
	deviceID := "ns_" + ns + "_media_jellyfin"
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/replicas/state", "1")
	server.Publish(t, "kubeassistant/"+deviceID+"/replicas/set", "3", false)
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/replicas/state", "3")

	edit := func(path kubeassistantv1.FieldPath) {
		require.Eventually(t, func() bool {
			current := &kubeassistantv1.DeviceBinding{}
			if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(b), current); err != nil {
				return false
			}
			current.Spec.Entities = map[string]kubeassistantv1.BindingEntity{
				"replicas": {Platform: kubeassistantv1.PlatformNumber, Path: path},
			}
			return k8sClient.Update(ctx, current) == nil
		}, eventually, 50*time.Millisecond)
	}
	awaitReady := func(reason string) {
		require.Eventually(t, func() bool {
			current := &kubeassistantv1.DeviceBinding{}
			if err := k8sClient.Get(ctx, client.ObjectKeyFromObject(b), current); err != nil {
				return false
			}
			for _, c := range current.Status.Conditions {
				if c.Type == kubeassistantv1.ConditionReady && c.Reason == reason {
					return true
				}
			}
			return false
		}, eventually, 50*time.Millisecond, "Ready never had reason %s", reason)
	}
	replicas := func() int32 {
		d := &appsv1.Deployment{}
		require.NoError(t, k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: "jellyfin"}, d))
		return *d.Spec.Replicas
	}

	edit(".spec.replicaz")
	awaitReady(ReasonInvalidPath)
	server.Publish(t, "kubeassistant/"+deviceID+"/replicas/set", "5", false)
	require.Never(t, func() bool { return replicas() != 3 }, time.Second, 50*time.Millisecond,
		"a command was written through the path the binding now refuses")

	edit(".spec.replicas")
	awaitReady(kubeassistantv1.ReasonPublished)
	server.Publish(t, "kubeassistant/"+deviceID+"/replicas/set", "4", false)
	require.Eventually(t, func() bool { return replicas() == 4 }, eventually, 50*time.Millisecond,
		"the fixed binding did not take commands again")
}
