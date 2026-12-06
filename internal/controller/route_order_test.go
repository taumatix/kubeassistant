package controller

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/taumatix/kubeassistant/internal/hadevice"
	"github.com/taumatix/kubeassistant/internal/mqttbroker"
)

// routeObservingBroker records, whenever a discovery config is published or
// cleared, whether the router could take a command for that device then.
type routeObservingBroker struct {
	*mqttbroker.Fake
	router *CommandRouter

	mu sync.Mutex
	// routedAt maps "announce <device>" or "retract <device>" to whether the
	// device's replicas command had a route at that moment.
	routedAt map[string]bool
}

func (b *routeObservingBroker) Publish(ctx context.Context, topic string, payload []byte, qos byte, retain bool) error {
	prefix, suffix := testDiscoveryPrefix+"/device/", "/config"
	if strings.HasPrefix(topic, prefix) && strings.HasSuffix(topic, suffix) {
		deviceID := strings.TrimSuffix(strings.TrimPrefix(topic, prefix), suffix)
		_, routed := b.router.lookup(hadevice.Command{DeviceID: deviceID, Slot: "replicas"})
		event := "announce "
		if len(payload) == 0 {
			event = "retract "
		}
		b.mu.Lock()
		b.routedAt[event+deviceID] = routed
		b.mu.Unlock()
	}
	return b.Fake.Publish(ctx, topic, payload, qos, retain)
}

func (b *routeObservingBroker) wasRouted(t *testing.T, event string) bool {
	t.Helper()
	b.mu.Lock()
	defer b.mu.Unlock()
	routed, seen := b.routedAt[event]
	require.True(t, seen, "no %q was published", event)
	return routed
}

func newRouteObservingReconciler() (*BindingReconciler, *routeObservingBroker) {
	r, _ := newBindingReconciler(allowAll())
	broker := &routeObservingBroker{Fake: mqttbroker.NewFake(), router: r.Router, routedAt: map[string]bool{}}
	r.Publisher = hadevice.NewPublisher(broker, testDiscoveryPrefix)
	return r, broker
}

func TestADeviceIsRoutableBeforeItsConfigIsAnnounced(t *testing.T) {
	// Home Assistant may send a command the moment it reads the config.
	ns := newNamespace(t)
	createDeployment(t, ns, "jellyfin", map[string]string{"tier": "media"}, 1)
	b := replicasBinding(ns, "media", replicasEntities())
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, broker := newRouteObservingReconciler()

	reconcileBinding(t, r, client.ObjectKeyFromObject(b))

	assert.True(t, broker.wasRouted(t, "announce ns_"+ns+"_media_jellyfin"))
}

func TestARetractedDeviceKeepsItsRouteUntilItsConfigIsCleared(t *testing.T) {
	// Until the config is cleared, Home Assistant still shows the entity.
	ctx := context.Background()
	ns := newNamespace(t)
	deployment := createDeployment(t, ns, "jellyfin", map[string]string{"tier": "media"}, 1)
	b := replicasBinding(ns, "media", replicasEntities())
	require.NoError(t, k8sClient.Create(ctx, b))
	r, broker := newRouteObservingReconciler()
	deviceID := "ns_" + ns + "_media_jellyfin"
	reconcileBinding(t, r, client.ObjectKeyFromObject(b))

	deployment.Labels = map[string]string{"tier": "other"}
	require.NoError(t, k8sClient.Update(ctx, deployment))
	reconcileBinding(t, r, client.ObjectKeyFromObject(b))

	assert.True(t, broker.wasRouted(t, "retract "+deviceID))
	_, routed := r.Router.lookup(hadevice.Command{DeviceID: deviceID, Slot: "replicas"})
	assert.False(t, routed, "the route outlived the retraction")
}

func TestADeletedBindingKeepsItsRoutesUntilItsDevicesAreCleared(t *testing.T) {
	ctx := context.Background()
	ns := newNamespace(t)
	createDeployment(t, ns, "jellyfin", map[string]string{"tier": "media"}, 1)
	b := replicasBinding(ns, "media", replicasEntities())
	require.NoError(t, k8sClient.Create(ctx, b))
	r, broker := newRouteObservingReconciler()
	deviceID := "ns_" + ns + "_media_jellyfin"
	reconcileBinding(t, r, client.ObjectKeyFromObject(b))

	require.NoError(t, k8sClient.Delete(ctx, b))
	_, err := r.Reconcile(ctx, ctrl.Request{NamespacedName: client.ObjectKeyFromObject(b)})
	require.NoError(t, err)

	assert.True(t, broker.wasRouted(t, "retract "+deviceID))
	_, routed := r.Router.lookup(hadevice.Command{DeviceID: deviceID, Slot: "replicas"})
	assert.False(t, routed, "the route outlived the binding")
}

func TestACommandSentTheMomentTheConfigAppearsIsApplied(t *testing.T) {
	// Many targets widen the window an announce-then-route order leaves open:
	// every config is out before any route was registered.
	ctx := context.Background()
	server := startOperator(t)
	ns := newNamespace(t)
	const targets = 20
	for i := range targets {
		createDeployment(t, ns, fmt.Sprintf("app-%02d", i), map[string]string{"tier": "media"}, 1)
	}
	require.NoError(t, k8sClient.Create(ctx, replicasBinding(ns, "media", replicasEntities())))

	var first string
	require.Eventually(t, func() bool {
		for i := range targets {
			name := fmt.Sprintf("app-%02d", i)
			if _, ok := server.Retained(configTopic("ns_" + ns + "_media_" + name)); ok {
				first = name
				return true
			}
		}
		return false
	}, eventually, time.Millisecond, "no config was announced")

	// Sent once, as Home Assistant would.
	server.Publish(t, "kubeassistant/ns_"+ns+"_media_"+first+"/replicas/set", "2", false)

	require.Eventually(t, func() bool {
		deployment := &appsv1.Deployment{}
		require.NoError(t, k8sClient.Get(ctx, client.ObjectKey{Namespace: ns, Name: first}, deployment))
		return *deployment.Spec.Replicas == 2
	}, eventually, 50*time.Millisecond, "the command sent on the first config was dropped")
}
