// Package testbroker starts an in-process MQTT broker that can require
// credentials and TLS, for tests of how kubeassistant connects.
//
// homeassistant-go's mqtttest broker accepts every client on plain TCP, which
// is right for testing what is published and wrong for testing whether a
// connection authenticates. This is mochi-mqtt, the broker mqtttest wraps,
// configured the way a production broker is.
package testbroker

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"log/slog"
	"net"
	"testing"
	"time"

	mochi "github.com/mochi-mqtt/server/v2"
	"github.com/mochi-mqtt/server/v2/hooks/auth"
	"github.com/mochi-mqtt/server/v2/listeners"
	"github.com/mochi-mqtt/server/v2/packets"
	"github.com/stretchr/testify/require"

	"github.com/taumatix/kubeassistant/internal/mqttbroker"
)

// Options says what the broker requires of a client.
type Options struct {
	// Username and Password are the only credentials accepted. Empty accepts
	// every client, anonymous included.
	Username, Password string
	// TLS, when set, makes the listener speak TLS with this configuration.
	TLS *tls.Config
}

// Broker is a running broker.
type Broker struct {
	server *mochi.Server
	url    string
}

// New starts a broker on a free port and stops it when the test ends.
func New(t testing.TB, opts Options) *Broker {
	t.Helper()
	server := mochi.New(&mochi.Options{
		InlineClient: true,
		Logger:       slog.New(slog.NewTextHandler(io.Discard, nil)),
	})

	if opts.Username != "" {
		require.NoError(t, server.AddHook(new(auth.Hook), &auth.Options{
			Ledger: &auth.Ledger{Auth: auth.AuthRules{{
				Username: auth.RString(opts.Username),
				Password: auth.RString(opts.Password),
				Allow:    true,
			}}},
		}))
	} else {
		require.NoError(t, server.AddHook(new(auth.AllowHook), nil))
	}

	address := freeAddress(t)
	require.NoError(t, server.AddListener(listeners.NewTCP(listeners.Config{
		ID:        "testbroker",
		Address:   address,
		TLSConfig: opts.TLS,
	})))
	go func() { _ = server.Serve() }()
	t.Cleanup(func() { _ = server.Close() })

	scheme := "tcp"
	if opts.TLS != nil {
		scheme = "mqtts"
	}
	waitForListener(t, address)
	return &Broker{server: server, url: fmt.Sprintf("%s://%s", scheme, address)}
}

// URL is the broker's address, with mqtts as the scheme when it speaks TLS.
func (b *Broker) URL() string { return b.url }

// Publish sends a message from the broker itself, as another client would.
func (b *Broker) Publish(t testing.TB, topic, payload string, retain bool) {
	t.Helper()
	require.NoError(t, b.server.Publish(topic, []byte(payload), retain, 1))
}

// Await waits for a message on topic, published by any client, and returns
// its payload.
func (b *Broker) Await(t testing.TB, topic string, within time.Duration) string {
	t.Helper()
	received := make(chan string, 1)
	const subscriptionID = 1
	require.NoError(t, b.server.Subscribe(topic, subscriptionID,
		func(_ *mochi.Client, _ packets.Subscription, pk packets.Packet) {
			select {
			case received <- string(pk.Payload):
			default:
			}
		}))
	defer func() { _ = b.server.Unsubscribe(topic, subscriptionID) }()
	select {
	case payload := <-received:
		return payload
	case <-time.After(within):
		t.Fatalf("nothing published on %s within %s", topic, within)
		return ""
	}
}

// AssertBothWays proves a client's connections are both up: the read side by a
// message from the broker reaching it, the publishing side by a message from it
// reaching the broker. topic must be unique to the test.
func (b *Broker) AssertBothWays(t testing.TB, client mqttbroker.Broker, topic string) {
	t.Helper()
	ctx := context.Background()

	received := make(chan string, 1)
	_, err := client.Subscribe(ctx, topic+"/in", func(m mqttbroker.Message) error {
		select {
		case received <- string(m.Payload):
		default:
		}
		return nil
	})
	require.NoError(t, err)
	b.Publish(t, topic+"/in", "to the reader", false)
	select {
	case payload := <-received:
		require.Equal(t, "to the reader", payload)
	case <-time.After(5 * time.Second):
		t.Fatal("the read connection received nothing")
	}

	stop := make(chan struct{})
	defer close(stop)
	go func() {
		// Repeated until the subscription Await makes has seen one.
		for {
			_ = client.Publish(ctx, topic+"/out", []byte("from the publisher"), 1, false)
			select {
			case <-stop:
				return
			case <-time.After(50 * time.Millisecond):
			}
		}
	}()
	require.Equal(t, "from the publisher", b.Await(t, topic+"/out", 5*time.Second))
}

func freeAddress(t testing.TB) string {
	t.Helper()
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := listener.Addr().String()
	require.NoError(t, listener.Close())
	return address
}

func waitForListener(t testing.TB, address string) {
	t.Helper()
	require.Eventually(t, func() bool {
		conn, err := net.Dial("tcp", address)
		if err != nil {
			return false
		}
		_ = conn.Close()
		return true
	}, 5*time.Second, 10*time.Millisecond, "broker never listened on %s", address)
}
