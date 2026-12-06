package controller

import (
	"context"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	"k8s.io/utils/ptr"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/config"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	"github.com/taumatix/homeassistant-go/mqtt/mqtttest"

	"github.com/taumatix/kubeassistant/internal/hadevice"
	"github.com/taumatix/kubeassistant/internal/hagobroker"
)

// replica is one operator process: a manager running SetupOperator with leader
// election on, as cmd/kubeassistant runs it.
type replica struct {
	mgr   ctrl.Manager
	dials atomic.Int32
	stop  func(t *testing.T)
}

func startReplica(t *testing.T, server *mqtttest.Broker, leaseNamespace, name string) *replica {
	t.Helper()
	r := &replica{}
	options := WithLeaderElection(ctrl.Options{
		Scheme:                 k8sClient.Scheme(),
		Metrics:                metricsserver.Options{BindAddress: "0"},
		HealthProbeBindAddress: "0",
		Controller:             config.Controller{SkipNameValidation: ptr.To(true)},
	}, leaseNamespace)
	// Short, so a standby notices a released lease quickly.
	options.LeaseDuration = ptr.To(3 * time.Second)
	options.RenewDeadline = ptr.To(2 * time.Second)
	options.RetryPeriod = ptr.To(200 * time.Millisecond)
	mgr, err := ctrl.NewManager(cfg, options)
	require.NoError(t, err)
	require.NoError(t, SetupOperator(mgr, OperatorOptions{
		Dial: func(ctx context.Context, onConnectionUp func()) (ConnectedBroker, error) {
			r.dials.Add(1)
			return hagobroker.Dial(ctx, hagobroker.DialOptions{
				Options:         hagobroker.Options{BrokerURL: server.URL(), ClientID: "replica-" + name},
				DiscoveryPrefix: testDiscoveryPrefix,
				Will:            OperatorWill(),
				OnConnectionUp:  onConnectionUp,
			})
		},
		DiscoveryPrefix: testDiscoveryPrefix,
		Sweep:           SweepOptions{Settle: 100 * time.Millisecond},
		Log:             logr.Discard(),
	}))
	r.mgr = mgr

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- mgr.Start(ctx) }()
	stopped := false
	r.stop = func(t *testing.T) {
		t.Helper()
		if stopped {
			return
		}
		stopped = true
		cancel()
		select {
		case err := <-done:
			assert.NoError(t, err)
		case <-time.After(30 * time.Second):
			t.Fatal("the manager did not stop")
		}
	}
	t.Cleanup(func() { r.stop(t) })
	return r
}

func (r *replica) elected() bool {
	select {
	case <-r.mgr.Elected():
		return true
	default:
		return false
	}
}

func lastPublished(server *mqtttest.Broker, topic string) string {
	payload, _ := server.Published(topic)
	return payload
}

func TestOnlyTheLeaderTouchesTheBrokerAndAStandbyTakesOver(t *testing.T) {
	ctx := context.Background()
	server := mqtttest.New(t)
	ns := newNamespace(t)

	a := startReplica(t, server, ns, "a")
	require.Eventually(t, a.elected, eventually, 20*time.Millisecond, "a never led")
	b := startReplica(t, server, ns, "b")
	c := startReplica(t, server, ns, "c")
	awaitRetainedPayload(t, server, hadevice.OperatorAvailabilityTopic, hadevice.PayloadOnline)

	// The leader publishes and takes commands.
	createDeployment(t, ns, "jellyfin", map[string]string{"tier": "media"}, 1)
	binding := replicasBinding(ns, "media", replicasEntities())
	require.NoError(t, k8sClient.Create(ctx, binding))
	deviceID := "ns_" + ns + "_media_jellyfin"
	awaitRetained(t, server, configTopic(deviceID))
	sendCommandUntil(t, server, deviceID, "2", func() bool { return replicasOf(t, ns, "jellyfin") == 2 })

	// The standbys hold no connection: nothing to publish with, no Last Will
	// to fire, no subscription to take a command twice.
	assert.False(t, b.elected())
	assert.False(t, c.elected())
	assert.Equal(t, int32(1), a.dials.Load())
	assert.Zero(t, b.dials.Load())
	assert.Zero(t, c.dials.Load())

	// A standby stopping says nothing about availability.
	c.stop(t)
	assert.Equal(t, hadevice.PayloadOnline, lastPublished(server, hadevice.OperatorAvailabilityTopic))
	assert.Zero(t, c.dials.Load())

	// The leader stopping hands over: b connects, reports online and serves.
	a.stop(t)
	require.Eventually(t, b.elected, eventually, 20*time.Millisecond, "b never took over")
	require.Eventually(t, func() bool { return b.dials.Load() == 1 }, eventually, 20*time.Millisecond)
	awaitRetainedPayload(t, server, hadevice.OperatorAvailabilityTopic, hadevice.PayloadOnline)

	sendCommandUntil(t, server, deviceID, "3", func() bool { return replicasOf(t, ns, "jellyfin") == 3 })
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/replicas/state", "3")

	// And retracts: the binding's finalizer is released by the new leader.
	require.NoError(t, k8sClient.Delete(ctx, binding))
	awaitCleared(t, server, configTopic(deviceID))
}

func TestTheLeaderReportsOfflineWhenItStopsAndNoOneTakesOver(t *testing.T) {
	server := mqtttest.New(t)
	ns := newNamespace(t)

	a := startReplica(t, server, ns, "a")
	awaitRetainedPayload(t, server, hadevice.OperatorAvailabilityTopic, hadevice.PayloadOnline)

	a.stop(t)
	awaitRetainedPayload(t, server, hadevice.OperatorAvailabilityTopic, hadevice.PayloadOffline)
}

// sendCommandUntil publishes a replicas command until done says it landed. A
// command is not retained, so one sent before the new leader has subscribed is
// lost, as it would be from Home Assistant.
func sendCommandUntil(t *testing.T, server *mqtttest.Broker, deviceID, payload string, done func() bool) {
	t.Helper()
	require.Eventually(t, func() bool {
		server.Publish(t, "kubeassistant/"+deviceID+"/replicas/set", payload, false)
		return done()
	}, eventually, 250*time.Millisecond, "the command %s never landed", payload)
}

func replicasOf(t *testing.T, namespace, name string) int32 {
	t.Helper()
	deployment := &appsv1.Deployment{}
	require.NoError(t, k8sClient.Get(context.Background(),
		client.ObjectKey{Namespace: namespace, Name: name}, deployment))
	return *deployment.Spec.Replicas
}
