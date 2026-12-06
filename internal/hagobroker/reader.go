package hagobroker

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net/url"
	"slices"
	"sync"
	"time"

	"github.com/eclipse/paho.golang/autopaho"
	"github.com/eclipse/paho.golang/paho"

	"github.com/taumatix/kubeassistant/internal/mqttbroker"
)

// The read path has its own connection because it may drop nothing.
//
// homeassistant-go delivers Subscribe callbacks through a queue of 256 messages
// per subscription and drops the oldest when it is full. A burst of retained
// messages overruns it even with a callback that only writes to a map, once
// GOMAXPROCS is as low as a pod's CPU limit makes it. The broker sends a
// retained message once, so a dropped one leaves a status stale, or an orphaned
// discovery config unswept, until it next changes. v1.0.0 has no public way to
// subscribe without that queue.
//
// Here a callback runs on the connection's receive path. A slow one holds
// messages back instead of losing them, so a callback must not wait for another
// message from the same connection.

const (
	keepAliveSeconds      = 20
	sessionExpirySeconds  = 60
	subscribeTimeout      = 10 * time.Second
	maxReconnectBackoff   = 30 * time.Second
	firstResubscribeDelay = time.Second
	maxResubscribeDelay   = 30 * time.Second
	subscribeQoS          = 1
)

type registration struct {
	id     uint64
	filter string
	cb     func(mqttbroker.Message) error
}

type reader struct {
	log  *slog.Logger
	cm   *autopaho.ConnectionManager
	stop context.CancelFunc

	mu            sync.Mutex
	next          uint64
	registrations []registration
	// connections counts connections made, so a resubscribe retry for an
	// earlier one knows it has been superseded.
	connections uint64
}

// dialReader connects the read side. ctx bounds only the initial connect; the
// connection lives until close.
func dialReader(
	ctx context.Context,
	broker *url.URL,
	clientID string,
	credentials *Credentials,
	log *slog.Logger,
) (*reader, error) {
	lifetime, stop := context.WithCancel(context.WithoutCancel(ctx))
	r := &reader{log: log, stop: stop}
	var attempts lastError

	// The connection-up handler can run before NewConnection returns, so it
	// takes the manager it is handed rather than reading r.cm.
	cm, err := autopaho.NewConnection(lifetime, autopaho.ClientConfig{
		ServerUrls:            []*url.URL{broker},
		TlsCfg:                &tls.Config{MinVersion: tls.VersionTLS12},
		KeepAlive:             keepAliveSeconds,
		SessionExpiryInterval: sessionExpirySeconds,
		ReconnectBackoff: func(attempt int) time.Duration {
			return min(time.Duration(attempt)*time.Second, maxReconnectBackoff)
		},
		OnConnectionUp: func(cm *autopaho.ConnectionManager, _ *paho.Connack) {
			// The first connection has nothing to restore. Trying anyway would
			// race the first Subscribe and send its filter twice. Counted here
			// rather than in the goroutine so the order cannot be lost.
			if connection := r.newConnection(); connection > 1 {
				go r.restore(lifetime, cm, connection)
			}
		},
		OnConnectError: func(err error) {
			attempts.set(err)
			log.Warn("mqtt: read connection attempt failed", "error", err)
		},
		// Built on every attempt, so the password is read when it is needed
		// and a rotated one is picked up on reconnect.
		ConnectPacketBuilder: func(connect *paho.Connect, _ *url.URL) (*paho.Connect, error) {
			if credentials == nil {
				return connect, nil
			}
			password, err := credentials.password()
			if err != nil {
				return nil, err
			}
			connect.UsernameFlag = true
			connect.Username = credentials.Username
			if credentials.Password != nil {
				connect.PasswordFlag = true
				connect.Password = []byte(password)
			}
			return connect, nil
		},
		ClientConfig: paho.ClientConfig{
			ClientID:          clientID,
			OnPublishReceived: []func(paho.PublishReceived) (bool, error){r.dispatch},
			OnClientError: func(err error) {
				log.Warn("mqtt: read connection error", "error", err)
			},
		},
	})
	if err != nil {
		stop()
		return nil, err
	}
	if err := cm.AwaitConnection(ctx); err != nil {
		stop()
		return nil, attempts.wrap(err)
	}
	r.cm = cm
	return r, nil
}

// lastError keeps the most recent failed connection attempt. autopaho retries
// a refused CONNECT until the caller gives up, so without it the caller's error
// would read "context deadline exceeded" rather than "not authorized".
type lastError struct {
	mu  sync.Mutex
	err error
}

func (l *lastError) set(err error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.err = err
}

func (l *lastError) wrap(err error) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.err == nil {
		return err
	}
	return fmt.Errorf("%w (last attempt: %w)", err, l.err)
}

func (r *reader) dispatch(received paho.PublishReceived) (bool, error) {
	message := mqttbroker.Message{
		Topic:   received.Packet.Topic,
		Payload: received.Packet.Payload,
		Retain:  received.Packet.Retain,
	}
	for _, subscriber := range r.matching(message.Topic) {
		if err := subscriber.cb(message); err != nil {
			r.log.Error("mqtt: subscription callback failed", "topic", message.Topic, "error", err)
		}
	}
	return true, nil
}

func (r *reader) matching(topic string) []registration {
	r.mu.Lock()
	defer r.mu.Unlock()
	var matched []registration
	for _, candidate := range r.registrations {
		if mqttbroker.Match(topic, candidate.filter) {
			matched = append(matched, candidate)
		}
	}
	return matched
}

func (r *reader) subscribe(
	ctx context.Context,
	filter string,
	cb func(mqttbroker.Message) error,
) (mqttbroker.Unsubscribe, error) {
	// Registered first: retained messages follow the SUBACK at once.
	id := r.register(filter, cb)

	ctx, cancel := context.WithTimeout(ctx, subscribeTimeout)
	defer cancel()
	if err := sendSubscribe(ctx, r.cm, []string{filter}); err != nil {
		r.unregister(id)
		return nil, err
	}

	return func(ctx context.Context) error {
		if r.unregister(id) {
			return nil
		}
		if _, err := r.cm.Unsubscribe(ctx, &paho.Unsubscribe{Topics: []string{filter}}); err != nil {
			return fmt.Errorf("unsubscribing from %q: %w", filter, err)
		}
		return nil
	}, nil
}

func (r *reader) register(filter string, cb func(mqttbroker.Message) error) uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.next++
	r.registrations = append(r.registrations, registration{id: r.next, filter: filter, cb: cb})
	return r.next
}

// unregister removes one registration and reports whether its filter is still
// wanted, or was already gone, so there is nothing to tell the broker.
func (r *reader) unregister(id uint64) (keepFilter bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	index := slices.IndexFunc(r.registrations, func(c registration) bool { return c.id == id })
	if index < 0 {
		return true
	}
	filter := r.registrations[index].filter
	r.registrations = slices.Delete(r.registrations, index, index+1)
	return slices.ContainsFunc(r.registrations, func(c registration) bool { return c.filter == filter })
}

// filters returns every filter currently wanted, once each.
func (r *reader) filters() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	filters := make([]string, 0, len(r.registrations))
	for _, candidate := range r.registrations {
		filters = append(filters, candidate.filter)
	}
	slices.Sort(filters)
	return slices.Compact(filters)
}

// restore subscribes every wanted filter on a connection that has just come up,
// retrying until it works or a newer connection takes over. Giving up would
// leave the operator connected and deaf.
func (r *reader) restore(lifetime context.Context, cm *autopaho.ConnectionManager, connection uint64) {
	for delay := firstResubscribeDelay; ; delay = min(delay*2, maxResubscribeDelay) {
		filters := r.filters()
		if len(filters) == 0 {
			return
		}
		ctx, cancel := context.WithTimeout(lifetime, subscribeTimeout)
		err := sendSubscribe(ctx, cm, filters)
		cancel()
		if err == nil || lifetime.Err() != nil {
			return
		}
		r.log.Error("mqtt: resubscribing failed; these topics are not being received",
			"topics", filters, "error", err, "retry_in", delay)
		select {
		case <-lifetime.Done():
			return
		case <-time.After(delay):
		}
		if r.superseded(connection) {
			return
		}
	}
}

func (r *reader) newConnection() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.connections++
	return r.connections
}

func (r *reader) superseded(connection uint64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.connections != connection
}

// sendSubscribe sends one SUBSCRIBE. A refusal in the SUBACK is an error.
func sendSubscribe(ctx context.Context, cm *autopaho.ConnectionManager, filters []string) error {
	packet := &paho.Subscribe{}
	for _, filter := range filters {
		packet.Subscriptions = append(packet.Subscriptions,
			paho.SubscribeOptions{Topic: filter, QoS: subscribeQoS})
	}
	suback, err := cm.Subscribe(ctx, packet)
	if err != nil {
		var reasons []byte
		if suback != nil {
			reasons = suback.Reasons
		}
		return fmt.Errorf("subscribing to %q (SUBACK reason codes %v): %w", filters, reasons, err)
	}
	return nil
}

// close disconnects within ctx and releases the connection either way.
func (r *reader) close(ctx context.Context) error {
	defer r.stop()
	if err := r.cm.Disconnect(ctx); err != nil {
		return fmt.Errorf("disconnecting the read connection: %w", err)
	}
	return nil
}
