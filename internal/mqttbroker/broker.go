// Package mqttbroker is the narrow MQTT seam the rest of kubeassistant depends
// on instead of depending on homeassistant-go directly.
//
// Two things motivate the indirection. Units that only need "publish this,
// subscribe to that" stay testable without a network, against the in-memory
// Fake in this package. And the read path stays swappable: the design accepts
// mqtt_statestream as a trade-off and may later grow a Home Assistant
// WebSocket source, which should be an additive implementation rather than a
// reshaping of everything downstream.
package mqttbroker

import "context"

// Message is one MQTT message as delivered to a subscriber.
type Message struct {
	Topic   string
	Payload []byte
	// Retain reports whether the message was retained by the broker.
	//
	// From a real broker it is true only for a retained message replayed on
	// subscribe; a live delivery reports false even when it was published
	// retained. Production code does not branch on it; it exists so tests can
	// assert that discovery configs and state are published retained.
	Retain bool
}

// Unsubscribe cancels a subscription.
type Unsubscribe func(ctx context.Context) error

// Broker is the MQTT surface kubeassistant actually uses.
type Broker interface {
	// Subscribe registers cb for every message matching filter. Retained
	// messages already held by the broker are delivered on subscribe, which is
	// what makes discovery-config and state topics readable at startup.
	Subscribe(ctx context.Context, filter string, cb func(Message) error) (Unsubscribe, error)
	// Publish sends payload to topic. A nil or empty payload published with
	// retain clears the retained message, which is how Home Assistant discovery
	// entries are removed.
	Publish(ctx context.Context, topic string, payload []byte, qos byte, retain bool) error
}
