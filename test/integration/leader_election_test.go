//go:build integration

package integration

import (
	"testing"

	"github.com/stretchr/testify/assert"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/hadevice"
)

// The shipped Deployment runs with --leader-elect, where the broker
// connection belongs to the leader's session rather than to the process. These
// repeat the reconnect tests in that mode, against the same real binary.

// leaderElected are the flags the shipped Deployment passes, with the Lease in
// a namespace this test's API server has. Each test has its own API server, so
// no Lease outlives its test.
var leaderElected = []string{"--leader-elect", "--leader-election-namespace", "default"}

func TestADroppedConnectionRecoversAvailabilityUnderLeaderElection(t *testing.T) {
	_, cfg, k8s := apiServer(t)
	proxy := newCuttableProxy(t, brokerURL(t))
	startOperator(t, cfg, "tcp://"+proxy.addr(), leaderElected...)
	h := newNamespacedHarness(t, k8s)
	h.bind(t, "droppedle", map[string]kubeassistantv1.BindingEntity{
		"replicas": replicasEntity("number.integration_droppedle_replicas"),
	})
	awaitAvailable(t, "number.integration_droppedle_replicas")

	proxy.cut(true)
	awaitUnavailable(t, "number.integration_droppedle_replicas")

	proxy.cut(false)
	awaitAvailable(t, "number.integration_droppedle_replicas")
}

func TestABrokerRestartIsRepublishedUnderLeaderElection(t *testing.T) {
	_, cfg, k8s := apiServer(t)
	startOperator(t, cfg, brokerURL(t), leaderElected...)
	h := newNamespacedHarness(t, k8s)
	h.bind(t, "forgottenle", map[string]kubeassistantv1.BindingEntity{
		"replicas": replicasEntity("number.integration_forgottenle_replicas"),
	})
	awaitAvailable(t, "number.integration_forgottenle_replicas")
	const deviceID = "ns_integration_forgottenle_forgottenle"

	restartBroker(t)

	assert.NotEmpty(t, awaitRetainedOnBroker(t, "homeassistant/device/"+deviceID+"/config"))
	assert.Equal(t, "online", awaitRetainedOnBroker(t, hadevice.AvailabilityTopic(deviceID)))
	assert.Equal(t, "online", awaitRetainedOnBroker(t, hadevice.OperatorAvailabilityTopic))
	assert.Equal(t, "1", awaitAvailable(t, "number.integration_forgottenle_replicas"))
}
