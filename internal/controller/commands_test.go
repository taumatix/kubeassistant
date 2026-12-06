package controller

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"

	"github.com/go-logr/logr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/taumatix/kubeassistant/internal/mqttbroker"
)

// refusingBroker refuses the first refusals subscriptions, as a broker does
// with a SUBACK failure code.
type refusingBroker struct {
	*mqttbroker.Fake
	refusals atomic.Int32
}

func (b *refusingBroker) Subscribe(
	ctx context.Context, filter string, cb func(mqttbroker.Message) error,
) (mqttbroker.Unsubscribe, error) {
	if b.refusals.Add(-1) >= 0 {
		return nil, errors.New("SUBACK reason codes [145]")
	}
	return b.Fake.Subscribe(ctx, filter, cb)
}

func TestARefusedCommandSubscriptionIsRetried(t *testing.T) {
	broker := &refusingBroker{Fake: mqttbroker.NewFake()}
	broker.refusals.Store(2)
	router := NewCommandRouter(nil, nil, nil)

	unsubscribe, err := subscribeCommands(context.Background(), router, broker, time.Millisecond, logr.Discard())
	require.NoError(t, err)
	require.NotNil(t, unsubscribe)
	assert.Less(t, broker.refusals.Load(), int32(0), "never subscribed after the refusals")
}

func TestRetryingACommandSubscriptionStopsWithTheContext(t *testing.T) {
	broker := &refusingBroker{Fake: mqttbroker.NewFake()}
	broker.refusals.Store(1 << 20)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, err := subscribeCommands(ctx, NewCommandRouter(nil, nil, nil), broker, time.Millisecond, logr.Discard())
	assert.ErrorIs(t, err, context.DeadlineExceeded)
}
