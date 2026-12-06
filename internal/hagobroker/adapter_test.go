package hagobroker_test

import (
	"context"
	"fmt"
	"log/slog"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	hamqtt "github.com/taumatix/homeassistant-go/mqtt"
	"github.com/taumatix/homeassistant-go/mqtt/mqtttest"

	"github.com/taumatix/kubeassistant/internal/hagobroker"
	"github.com/taumatix/kubeassistant/internal/mqttbroker"
)

// burst is well past the 256 messages homeassistant-go queues per
// subscription, and below what the test broker itself will buffer.
const burst = 3000

const clientID = "adapter-test"

// connect returns an adapter over real clients on a real, in-process broker.
func connect(t *testing.T, server *mqtttest.Broker) *hagobroker.Broker {
	t.Helper()
	client := hamqtt.NewClient(hamqtt.WithBroker(server.URL()), hamqtt.WithClientID(clientID))
	require.NoError(t, client.Connect(context.Background(), nil))
	broker, err := hagobroker.Connect(context.Background(), client, hagobroker.Options{
		BrokerURL: server.URL(),
		ClientID:  clientID,
		Logger:    slog.New(slog.DiscardHandler),
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = broker.Close(ctx)
		_ = client.Close(ctx)
	})
	return broker
}

// onTwoProcessors pins GOMAXPROCS to what a pod with a small CPU limit gets.
// With every core of a development machine free, a lossy delivery queue
// usually keeps up and hides the loss.
func onTwoProcessors(t *testing.T) {
	t.Helper()
	previous := runtime.GOMAXPROCS(2)
	t.Cleanup(func() { runtime.GOMAXPROCS(previous) })
}

// retain plants count retained messages under prefix.
func retain(t *testing.T, server *mqtttest.Broker, prefix string, count int) {
	t.Helper()
	for i := range count {
		server.Publish(t, fmt.Sprintf("%s/%d", prefix, i), "payload", true)
	}
}

// topicSet records which topics a callback has seen.
type topicSet struct {
	mu   sync.Mutex
	seen map[string]string
}

func (s *topicSet) record(m mqttbroker.Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.seen == nil {
		s.seen = map[string]string{}
	}
	s.seen[m.Topic] = string(m.Payload)
	return nil
}

func (s *topicSet) len() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.seen)
}

func (s *topicSet) payload(topic string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.seen[topic]
}

func subscribe(
	t *testing.T,
	broker *hagobroker.Broker,
	filter string,
	cb func(mqttbroker.Message) error,
) mqttbroker.Unsubscribe {
	t.Helper()
	unsubscribe, err := broker.Subscribe(context.Background(), filter, cb)
	require.NoError(t, err)
	return unsubscribe
}

// assertEveryTopicArrives waits for want distinct topics and says how many
// actually arrived if they never all do.
func assertEveryTopicArrives(t *testing.T, received *topicSet, want int) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for received.len() < want && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	assert.Equal(t, want, received.len(), "distinct retained topics that reached the callback")
}

// assertEventuallyReceives republishes until the payload reaches received,
// so it does not depend on when a subscription is back in place.
func assertEventuallyReceives(t *testing.T, server *mqtttest.Broker, received *topicSet, topic, payload string) {
	t.Helper()
	assert.Eventually(t, func() bool {
		server.Publish(t, topic, payload, false)
		return received.payload(topic) == payload
	}, 15*time.Second, 50*time.Millisecond, "%q never arrived on %q", payload, topic)
}

// The orphan sweep and the statestream reader both depend on the two burst
// tests: the broker sends a retained message once, so one that is dropped on
// the way to the callback is not seen again until it next changes.

func TestASubscriberReceivesEveryTopicOfARetainedBurst(t *testing.T) {
	onTwoProcessors(t)
	server := mqtttest.New(t)
	retain(t, server, "burst", burst)
	broker := connect(t, server)

	received := &topicSet{}
	subscribe(t, broker, "burst/#", received.record)

	assertEveryTopicArrives(t, received, burst)
}

func TestASlowSubscriberReceivesEveryTopicOfARetainedBurst(t *testing.T) {
	server := mqtttest.New(t)
	retain(t, server, "burst", burst)
	broker := connect(t, server)

	received := &topicSet{}
	subscribe(t, broker, "burst/#", func(m mqttbroker.Message) error {
		time.Sleep(100 * time.Microsecond)
		return received.record(m)
	})

	assertEveryTopicArrives(t, received, burst)
}

func TestSubscriptionsAreRestoredAfterTheConnectionDrops(t *testing.T) {
	server := mqtttest.New(t)
	broker := connect(t, server)
	received := &topicSet{}
	subscribe(t, broker, "restored/+", received.record)
	assertEventuallyReceives(t, server, received, "restored/a", "before")

	server.KillConnection(t, clientID+hagobroker.ReaderSuffix)

	assertEventuallyReceives(t, server, received, "restored/a", "after")
}

func TestARefusedSubscriptionIsAnError(t *testing.T) {
	server := mqtttest.New(t)
	server.DenySubscribe("forbidden/#")
	broker := connect(t, server)

	_, err := broker.Subscribe(context.Background(), "forbidden/#", (&topicSet{}).record)

	assert.ErrorContains(t, err, "forbidden/#")
}

func TestUnsubscribingOneSubscriberLeavesAnotherOnTheSameFilter(t *testing.T) {
	server := mqtttest.New(t)
	broker := connect(t, server)
	leaving, staying := &topicSet{}, &topicSet{}
	unsubscribe := subscribe(t, broker, "shared/+", leaving.record)
	subscribe(t, broker, "shared/+", staying.record)

	require.NoError(t, unsubscribe(context.Background()))

	assertEventuallyReceives(t, server, staying, "shared/a", "still here")
	assert.Zero(t, leaving.len(), "an unsubscribed callback must not run")
}

func TestPublishesStillGoThroughTheLibraryClient(t *testing.T) {
	server := mqtttest.New(t)
	broker := connect(t, server)

	require.NoError(t, broker.Publish(context.Background(), "out/topic", []byte("hello"), 1, true))

	server.AwaitPayload(t, "out/topic", "hello")
}
