package mqttbroker

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// collect subscribes to filter and returns a pointer to the messages received.
func collect(t *testing.T, f *Fake, filter string) *[]Message {
	t.Helper()
	got := &[]Message{}
	_, err := f.Subscribe(context.Background(), filter, func(m Message) error {
		*got = append(*got, m)
		return nil
	})
	require.NoError(t, err)
	return got
}

func TestFakeMatchesSingleLevelWildcard(t *testing.T) {
	f := NewFake()
	ctx := context.Background()
	got := collect(t, f, "ha/+/+/+")

	// mqtt_statestream topic shape: <base>/<domain>/<object_id>/<field>.
	require.NoError(t, f.Inject(ctx, Message{Topic: "ha/light/kitchen/state", Payload: []byte(`"on"`)}))
	// Neither deeper nor shallower topics may match a three-level filter.
	require.NoError(t, f.Inject(ctx, Message{Topic: "ha/light/kitchen/state/extra"}))
	require.NoError(t, f.Inject(ctx, Message{Topic: "ha/light/kitchen"}))

	require.Len(t, *got, 1)
	assert.Equal(t, `"on"`, string((*got)[0].Payload))
}

func TestFakeMatchesMultiLevelWildcard(t *testing.T) {
	assert.True(t, Match("homeassistant/device/garage/config", "homeassistant/#"),
		"# must match the remainder of a topic")
	assert.False(t, Match("other/device/garage/config", "homeassistant/#"),
		"# must not match across a differing prefix")
}

func TestFakeReplaysRetainedOnSubscribe(t *testing.T) {
	f := NewFake()
	ctx := context.Background()
	require.NoError(t, f.Publish(ctx, "homeassistant/device/garage/config", []byte(`{"dev":{}}`), 1, true))

	got := collect(t, f, "homeassistant/device/+/config")

	require.Len(t, *got, 1, "retained messages must be replayed on subscribe")
	assert.True(t, (*got)[0].Retain, "replayed message must be flagged retained")
}

func TestFakeEmptyRetainedPayloadClearsRetention(t *testing.T) {
	// Home Assistant removes a discovery entry when its retained config topic
	// is cleared, so the fake must model clearing rather than storing empty.
	f := NewFake()
	ctx := context.Background()
	topic := "homeassistant/device/garage/config"

	require.NoError(t, f.Publish(ctx, topic, []byte(`{"dev":{}}`), 1, true))
	_, retained := f.Retained(topic)
	require.True(t, retained, "config was not retained")

	require.NoError(t, f.Publish(ctx, topic, nil, 1, true))
	_, retained = f.Retained(topic)
	assert.False(t, retained, "empty retained payload did not clear the retained message")
}

func TestFakeUnsubscribeStopsDelivery(t *testing.T) {
	f := NewFake()
	ctx := context.Background()

	count := 0
	unsubscribe, err := f.Subscribe(ctx, "ha/#", func(Message) error {
		count++
		return nil
	})
	require.NoError(t, err)

	require.NoError(t, f.Inject(ctx, Message{Topic: "ha/a/b/c"}))
	require.NoError(t, unsubscribe(ctx))
	require.NoError(t, f.Inject(ctx, Message{Topic: "ha/a/b/c"}))

	assert.Equal(t, 1, count)
}

func TestFakeRecordsPublishOrder(t *testing.T) {
	// The two-phase component removal protocol is asserted by publish order,
	// so the fake must preserve it.
	f := NewFake()
	ctx := context.Background()
	topic := "homeassistant/device/garage/config"

	for _, payload := range []string{"first", "second"} {
		require.NoError(t, f.Publish(ctx, topic, []byte(payload), 1, true))
	}

	msgs := f.Published(topic)
	require.Len(t, msgs, 2)
	assert.Equal(t, "first", string(msgs[0].Payload))
	assert.Equal(t, "second", string(msgs[1].Payload))
}
