package mqttbroker

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestADeferredPublishWaitsForTheConnection(t *testing.T) {
	deferred := NewDeferred()
	fake := NewFake()

	published := make(chan error, 1)
	go func() {
		published <- deferred.Publish(context.Background(), "t", []byte("p"), 1, true)
	}()

	select {
	case err := <-published:
		t.Fatalf("published with no connection (%v)", err)
	case <-time.After(50 * time.Millisecond):
	}

	deferred.Connect(fake)
	require.NoError(t, <-published)
	retained, ok := fake.Retained("t")
	assert.True(t, ok)
	assert.Equal(t, "p", string(retained))
}

func TestADeferredSubscribeReachesTheConnection(t *testing.T) {
	deferred := NewDeferred()
	fake := NewFake()
	deferred.Connect(fake)

	var got []string
	_, err := deferred.Subscribe(context.Background(), "a/+", func(m Message) error {
		got = append(got, m.Topic)
		return nil
	})
	require.NoError(t, err)
	require.NoError(t, fake.Inject(context.Background(), Message{Topic: "a/b"}))
	assert.Equal(t, []string{"a/b"}, got)
}

func TestWaitingForADeferredConnectionEndsWithTheContext(t *testing.T) {
	// A replica that never leads never connects; its callers must still be
	// able to stop.
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	err := NewDeferred().Publish(ctx, "t", nil, 1, false)
	assert.ErrorIs(t, err, context.Canceled)
	_, err = NewDeferred().Subscribe(ctx, "t", func(Message) error { return nil })
	assert.ErrorIs(t, err, context.Canceled)
}

func TestADeferredBrokerConnectsOnce(t *testing.T) {
	deferred := NewDeferred()
	deferred.Connect(NewFake())
	assert.Panics(t, func() { deferred.Connect(NewFake()) })
}
