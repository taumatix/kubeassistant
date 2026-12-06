package mqttbroker

import (
	"context"
	"strings"
	"sync"
)

type subscription struct {
	filter string
	cb     func(Message) error
}

// Fake is an in-memory Broker: MQTT wildcard matching and retained-message
// replay, no network. It is the harness the statestream reader and the
// discovery publisher are developed against.
type Fake struct {
	mu        sync.Mutex
	subs      map[int]*subscription
	next      int
	retained  map[string][]byte
	published map[string][]Message
}

// NewFake returns an empty in-memory broker.
func NewFake() *Fake {
	return &Fake{
		subs:      map[int]*subscription{},
		retained:  map[string][]byte{},
		published: map[string][]Message{},
	}
}

// Subscribe registers cb and replays any retained message matching filter,
// mirroring what a real broker does on subscribe.
func (f *Fake) Subscribe(ctx context.Context, filter string, cb func(Message) error) (Unsubscribe, error) {
	f.mu.Lock()
	id := f.next
	f.next++
	f.subs[id] = &subscription{filter: filter, cb: cb}
	replay := make([]Message, 0, len(f.retained))
	for topic, payload := range f.retained {
		if Match(topic, filter) {
			replay = append(replay, Message{Topic: topic, Payload: payload, Retain: true})
		}
	}
	f.mu.Unlock()

	for _, m := range replay {
		if err := cb(m); err != nil {
			return nil, err
		}
	}

	return func(context.Context) error {
		f.mu.Lock()
		defer f.mu.Unlock()
		delete(f.subs, id)
		return nil
	}, nil
}

// Publish records the message, updates the retained set, and delivers it to
// matching subscribers. An empty retained payload clears the retained message,
// which is how Home Assistant discovery entries are removed.
func (f *Fake) Publish(ctx context.Context, topic string, payload []byte, qos byte, retain bool) error {
	f.mu.Lock()
	f.published[topic] = append(f.published[topic], Message{Topic: topic, Payload: payload, Retain: retain})
	if retain {
		if len(payload) == 0 {
			delete(f.retained, topic)
		} else {
			f.retained[topic] = payload
		}
	}
	f.mu.Unlock()
	return f.Inject(ctx, Message{Topic: topic, Payload: payload, Retain: retain})
}

// Inject delivers a message to matching subscribers without recording it as a
// publish, standing in for traffic that originates at Home Assistant.
func (f *Fake) Inject(ctx context.Context, m Message) error {
	f.mu.Lock()
	matched := make([]func(Message) error, 0, len(f.subs))
	for _, s := range f.subs {
		if Match(m.Topic, s.filter) {
			matched = append(matched, s.cb)
		}
	}
	f.mu.Unlock()

	for _, cb := range matched {
		if err := cb(m); err != nil {
			return err
		}
	}
	return nil
}

// Published returns every message published to topic, in order.
func (f *Fake) Published(topic string) []Message {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]Message(nil), f.published[topic]...)
}

// Retained returns the retained payload for topic, and whether one exists.
func (f *Fake) Retained(topic string) ([]byte, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	payload, ok := f.retained[topic]
	return payload, ok
}

// RetainedTopics returns every topic currently holding a retained message.
func (f *Fake) RetainedTopics() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	topics := make([]string, 0, len(f.retained))
	for topic := range f.retained {
		topics = append(topics, topic)
	}
	return topics
}

// Match reports whether topic matches an MQTT filter containing + (exactly one
// level) and # (the remainder) wildcards.
func Match(topic, filter string) bool {
	topicParts := strings.Split(topic, "/")
	filterParts := strings.Split(filter, "/")
	for i, seg := range filterParts {
		if seg == "#" {
			return true
		}
		if i >= len(topicParts) {
			return false
		}
		if seg != "+" && seg != topicParts[i] {
			return false
		}
	}
	return len(topicParts) == len(filterParts)
}
