// Package hagobroker adapts MQTT to the mqttbroker seam: publishing through
// homeassistant-go's client, subscribing over a connection of its own.
//
// Keeping the adapter this thin is the point: everything above it is testable
// against an in-memory broker, and the real MQTT clients appear only here. See
// reader.go for why subscribing does not go through homeassistant-go.
package hagobroker

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"

	hamqtt "github.com/taumatix/homeassistant-go/mqtt"

	"github.com/taumatix/kubeassistant/internal/mqttbroker"
)

// ReaderSuffix is appended to the client id to name the read connection: a
// broker disconnects the earlier of two connections sharing one id.
const ReaderSuffix = "-reader"

// Options configures the read connection.
type Options struct {
	// BrokerURL is the same broker the publishing client is connected to.
	BrokerURL string
	// ClientID is the publishing client's id; ReaderSuffix is appended.
	ClientID string
	// Logger receives the read connection's diagnostics. Nil discards them.
	Logger *slog.Logger
	// Credentials authenticate the read connection, and with Dial the
	// publishing one too. Nil connects anonymously.
	Credentials *Credentials
}

// DialOptions configures both connections.
type DialOptions struct {
	Options
	// DiscoveryPrefix is where Home Assistant reads discovery configs.
	DiscoveryPrefix string
	// Will is published by the broker if the publishing connection is lost
	// without a DISCONNECT. Nil sets none.
	Will *hamqtt.Will
	// OnConnectionUp is called on every connection of the publishing client,
	// the first and each reconnect. Nil calls nothing.
	OnConnectionUp func()
}

// Broker publishes through a homeassistant-go client and subscribes over its
// own connection.
type Broker struct {
	publisher *hamqtt.Client
	reader    *reader
	// ownsPublisher is set when Dial made the publishing client, so Close
	// closes it too.
	ownsPublisher bool
}

// Dial opens both connections with the same broker, credentials and transport.
// ctx bounds only the initial connects. Close closes both.
//
// TLS follows the URL's scheme (mqtts, ssl or tls) and trusts the system's
// certificate authorities: homeassistant-go v1.0.0 accepts no TLS
// configuration, so the read connection takes none either, and the two cannot
// disagree about whom to trust. See TrustCAFile for a private CA.
func Dial(ctx context.Context, opts DialOptions) (*Broker, error) {
	clientOptions := []hamqtt.Option{
		hamqtt.WithBroker(opts.BrokerURL),
		hamqtt.WithClientID(opts.ClientID),
		hamqtt.WithDiscoveryPrefix(opts.DiscoveryPrefix),
	}
	if opts.Logger != nil {
		clientOptions = append(clientOptions, hamqtt.WithLogger(opts.Logger))
	}
	if opts.Will != nil {
		clientOptions = append(clientOptions, hamqtt.WithWill(*opts.Will))
	}
	if opts.OnConnectionUp != nil {
		clientOptions = append(clientOptions, hamqtt.WithOnConnectionUp(opts.OnConnectionUp))
	}
	publisher := hamqtt.NewClient(clientOptions...)

	// A nil *Credentials in the interface would be a non-nil authenticator
	// that panics on first use.
	var authenticator hamqtt.AuthenticatorInterface
	if opts.Credentials != nil {
		authenticator = opts.Credentials
	}
	if err := publisher.Connect(ctx, authenticator); err != nil {
		return nil, fmt.Errorf("opening the publishing connection: %w", err)
	}

	broker, err := Connect(ctx, publisher, opts.Options)
	if err != nil {
		closing, cancel := context.WithTimeout(context.WithoutCancel(ctx), closeAbandonedTimeout)
		defer cancel()
		_ = publisher.Close(closing)
		return nil, err
	}
	broker.ownsPublisher = true
	return broker, nil
}

// closeAbandonedTimeout bounds closing a connection after its pair failed.
const closeAbandonedTimeout = 5 * time.Second

// Connect opens the read connection and pairs it with an already connected
// publishing client. ctx bounds only the initial connect. The caller closes
// both: Close for the read connection, and the client itself.
func Connect(ctx context.Context, publisher *hamqtt.Client, opts Options) (*Broker, error) {
	broker, err := url.Parse(opts.BrokerURL)
	if err != nil {
		return nil, fmt.Errorf("invalid broker URL: %w", err)
	}
	log := opts.Logger
	if log == nil {
		log = slog.New(slog.DiscardHandler)
	}
	reader, err := dialReader(ctx, broker, opts.ClientID+ReaderSuffix, opts.Credentials, log)
	if err != nil {
		return nil, fmt.Errorf("opening the read connection: %w", err)
	}
	return &Broker{publisher: publisher, reader: reader}, nil
}

// Subscribe registers cb for messages matching filter. Every message the broker
// sends reaches it, one at a time and in order; a callback that returns an
// error is logged.
//
// Retain is true on a retained message replayed on subscribe, as MQTT sends it.
func (b *Broker) Subscribe(
	ctx context.Context,
	filter string,
	cb func(mqttbroker.Message) error,
) (mqttbroker.Unsubscribe, error) {
	return b.reader.subscribe(ctx, filter, cb)
}

// Publish sends payload to topic.
func (b *Broker) Publish(ctx context.Context, topic string, payload []byte, qos byte, retain bool) error {
	return b.publisher.Publish(ctx, topic, payload, qos, retain)
}

// Close disconnects the read connection, and the publishing one if Dial made
// it. ctx bounds the wait.
func (b *Broker) Close(ctx context.Context) error {
	readerErr := b.reader.close(ctx)
	if !b.ownsPublisher {
		return readerErr
	}
	return errors.Join(readerErr, b.publisher.Close(ctx))
}

// Broker satisfies the seam the rest of kubeassistant depends on.
var _ mqttbroker.Broker = (*Broker)(nil)
