package controller

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/taumatix/kubeassistant/internal/hadevice"
	"github.com/taumatix/kubeassistant/internal/mqttbroker"
)

// closableFake is the in-memory broker with the Close a real connection has.
type closableFake struct {
	*mqttbroker.Fake

	mu sync.Mutex
	// availabilityAtClose is the last availability published before Close.
	availabilityAtClose   string
	closedWithLiveContext bool
	closed                bool
}

func (f *closableFake) Close(ctx context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.closed = true
	f.closedWithLiveContext = ctx.Err() == nil
	f.availabilityAtClose = lastPayload(f.Published(hadevice.OperatorAvailabilityTopic))
	return nil
}

func lastPayload(messages []mqttbroker.Message) string {
	if len(messages) == 0 {
		return ""
	}
	return string(messages[len(messages)-1].Payload)
}

func newSession(dial func(context.Context) (ConnectedBroker, error)) (*Session, *mqttbroker.Deferred) {
	deferred := mqttbroker.NewDeferred()
	return &Session{
		Dial: func(ctx context.Context, _ func()) (ConnectedBroker, error) {
			if dial == nil {
				return nil, errors.New("no dial")
			}
			return dial(ctx)
		},
		Broker:          deferred,
		DiscoveryPrefix: testDiscoveryPrefix,
	}, deferred
}

// countingTrigger counts resync triggers.
type countingTrigger struct{ count atomic.Int32 }

func (c *countingTrigger) Trigger() { c.count.Add(1) }

// reconnectingSession is a running Session over the fake whose connection-up
// callback the test calls, as the MQTT client does on every (re)connection.
// The first call happens during the dial, as it does for real.
func reconnectingSession(t *testing.T) (fake *closableFake, connectionUp func(), resync *countingTrigger, stop func()) {
	t.Helper()
	fake = &closableFake{Fake: mqttbroker.NewFake()}
	resync = &countingTrigger{}
	ups := make(chan func(), 1)
	session := &Session{
		Dial: func(_ context.Context, onConnectionUp func()) (ConnectedBroker, error) {
			ups <- onConnectionUp
			onConnectionUp()
			return fake, nil
		},
		Broker:          mqttbroker.NewDeferred(),
		DiscoveryPrefix: testDiscoveryPrefix,
		Resync:          resync,
	}
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- session.Start(ctx) }()
	up := <-ups
	require.Eventually(t, func() bool { return len(onlines(fake)) == 1 }, time.Second, 5*time.Millisecond)
	stopped := false
	stop = func() {
		if !stopped {
			stopped = true
			cancel()
			require.NoError(t, <-done)
		}
	}
	t.Cleanup(stop)
	return fake, up, resync, stop
}

func onlines(fake *closableFake) []string {
	var out []string
	for _, payload := range payloads(fake.Published(hadevice.OperatorAvailabilityTopic)) {
		if payload == hadevice.PayloadOnline {
			out = append(out, payload)
		}
	}
	return out
}

func TestAReconnectReportsTheOperatorOnlineAgainRetained(t *testing.T) {
	// The broker fires the Last Will on any dropped connection, not only a
	// dead process; without this one network blip leaves every entity
	// unavailable until a restart.
	fake, connectionUp, _, _ := reconnectingSession(t)

	connectionUp()

	assert.Len(t, onlines(fake), 2)
	retained, ok := fake.Retained(hadevice.OperatorAvailabilityTopic)
	require.True(t, ok)
	assert.Equal(t, hadevice.PayloadOnline, string(retained), "online must replace the Will's retained offline")
}

func TestEveryReconnectResyncsButTheFirstConnection(t *testing.T) {
	// A reconnect may be to a restarted broker that forgot every retained
	// config and state; the first connection reconciles anyway.
	_, connectionUp, resync, _ := reconnectingSession(t)
	assert.Zero(t, resync.count.Load())

	connectionUp()
	connectionUp()

	assert.Equal(t, int32(2), resync.count.Load())
}

func TestAReconnectDuringShutdownDoesNotUndoOffline(t *testing.T) {
	fake, connectionUp, resync, stop := reconnectingSession(t)
	stop()

	connectionUp()

	retained, _ := fake.Retained(hadevice.OperatorAvailabilityTopic)
	assert.Equal(t, hadevice.PayloadOffline, string(retained))
	assert.Zero(t, resync.count.Load())
}

func TestASessionRunsOnTheLeaderOnly(t *testing.T) {
	session, _ := newSession(nil)
	assert.True(t, session.NeedLeaderElection())
}

func TestASessionReportsOnlineBeforeAnythingElseCanPublish(t *testing.T) {
	fake := &closableFake{Fake: mqttbroker.NewFake()}
	session, deferred := newSession(func(context.Context) (ConnectedBroker, error) { return fake, nil })

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() { _ = session.Start(ctx) }()

	// The first thing through the shared broker finds online already there.
	require.NoError(t, deferred.Publish(ctx, "first/through/the/deferred", []byte("x"), 1, false))
	assert.Equal(t, []string{hadevice.PayloadOnline},
		payloads(fake.Published(hadevice.OperatorAvailabilityTopic)))
}

func TestASessionReportsOfflineAndDisconnectsWhenItStops(t *testing.T) {
	// A DISCONNECT is what stops the broker publishing the Last Will, and it
	// needs a context that outlives the one that just ended.
	fake := &closableFake{Fake: mqttbroker.NewFake()}
	session, _ := newSession(func(context.Context) (ConnectedBroker, error) { return fake, nil })

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- session.Start(ctx) }()
	require.Eventually(t, func() bool {
		return len(fake.Published(hadevice.OperatorAvailabilityTopic)) == 1
	}, time.Second, 5*time.Millisecond)

	cancel()
	require.NoError(t, <-done)

	fake.mu.Lock()
	defer fake.mu.Unlock()
	assert.True(t, fake.closed)
	assert.True(t, fake.closedWithLiveContext)
	assert.Equal(t, hadevice.PayloadOffline, fake.availabilityAtClose)
}

func TestASessionThatCannotConnectStopsTheOperator(t *testing.T) {
	// Returning the error ends the manager, so the pod restarts and says why,
	// rather than holding the lease and publishing nothing.
	session, deferred := newSession(func(context.Context) (ConnectedBroker, error) {
		return nil, errors.New("not authorized")
	})

	err := session.Start(context.Background())
	require.ErrorContains(t, err, "not authorized")

	waiting, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	assert.ErrorIs(t, deferred.Publish(waiting, "t", nil, 1, false), context.DeadlineExceeded,
		"the deferred broker connected to nothing")
}

func TestASessionBoundsItsDial(t *testing.T) {
	session, _ := newSession(func(ctx context.Context) (ConnectedBroker, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	})
	session.DialTimeout = 10 * time.Millisecond

	err := session.Start(context.Background())
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}

func payloads(messages []mqttbroker.Message) []string {
	out := make([]string, 0, len(messages))
	for _, m := range messages {
		out = append(out, string(m.Payload))
	}
	return out
}
