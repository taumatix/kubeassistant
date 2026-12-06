package mqttbroker

import (
	"context"
	"sync"
)

// Deferred is a Broker whose connection is made later, by whichever replica
// wins leader election.
//
// Everything that publishes or subscribes is wired before the manager starts,
// and only the leader may connect: a standby holding a connection would carry
// a Last Will that marks the leader's devices offline when the standby dies.
// Publish and Subscribe wait for Connect, or for their context to end.
type Deferred struct {
	connected chan struct{}
	once      sync.Once
	broker    Broker
}

// NewDeferred returns a Deferred with no connection yet.
func NewDeferred() *Deferred {
	return &Deferred{connected: make(chan struct{})}
}

// Connect hands over the connection. It may be called once: a process that
// loses leadership exits rather than leading again.
func (d *Deferred) Connect(b Broker) {
	connected := false
	d.once.Do(func() {
		d.broker = b
		close(d.connected)
		connected = true
	})
	if !connected {
		panic("mqttbroker: Deferred connected twice")
	}
}

func (d *Deferred) wait(ctx context.Context) (Broker, error) {
	select {
	case <-d.connected:
		return d.broker, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Subscribe waits for the connection, then subscribes on it.
func (d *Deferred) Subscribe(ctx context.Context, filter string, cb func(Message) error) (Unsubscribe, error) {
	b, err := d.wait(ctx)
	if err != nil {
		return nil, err
	}
	return b.Subscribe(ctx, filter, cb)
}

// Publish waits for the connection, then publishes on it.
func (d *Deferred) Publish(ctx context.Context, topic string, payload []byte, qos byte, retain bool) error {
	b, err := d.wait(ctx)
	if err != nil {
		return err
	}
	return b.Publish(ctx, topic, payload, qos, retain)
}

var _ Broker = (*Deferred)(nil)
