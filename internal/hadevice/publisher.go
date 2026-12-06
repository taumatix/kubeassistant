package hadevice

import (
	"context"
	"encoding/json"
	"fmt"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/mqttbroker"
)

// Availability payloads Home Assistant expects by default.
const (
	PayloadOnline  = "online"
	PayloadOffline = "offline"
)

// qosAtLeastOnce is used for every publish. Discovery configs and state must
// not be silently dropped.
const qosAtLeastOnce = 1

// Publisher serves Kubernetes-declared devices to Home Assistant.
type Publisher struct {
	broker mqttbroker.Broker
	prefix string
}

// NewPublisher returns a Publisher writing under the given MQTT discovery
// prefix, conventionally "homeassistant".
func NewPublisher(b mqttbroker.Broker, discoveryPrefix string) *Publisher {
	return &Publisher{broker: b, prefix: discoveryPrefix}
}

// ConfigTopic returns the device discovery topic,
// <discovery_prefix>/device/<object_id>/config.
func (p *Publisher) ConfigTopic(deviceID string) string {
	return p.prefix + "/device/" + deviceID + "/config"
}

// Publish announces the device to Home Assistant.
//
// removed names components that were present in a previous publish and are
// gone now, mapped to the platform they were published with. They are
// retracted using the two-publish protocol the Home Assistant documentation
// specifies: first a config carrying the removed components reduced to their
// platform with every survivor in full, then the config omitting them.
//
// A single empty payload is not an alternative: that removes the entire
// device, not one component of it.
func (p *Publisher) Publish(
	ctx context.Context,
	deviceID string,
	spec kubeassistantv1.DeviceSpec,
	removed map[string]kubeassistantv1.Platform,
) error {
	if len(removed) > 0 {
		if err := p.publishConfig(ctx, deviceID, RenderRemoval(deviceID, spec, removed)); err != nil {
			return fmt.Errorf("retracting components of %s: %w", deviceID, err)
		}
	}
	if err := p.publishConfig(ctx, deviceID, Render(deviceID, spec, nil)); err != nil {
		return fmt.Errorf("publishing %s: %w", deviceID, err)
	}
	return nil
}

func (p *Publisher) publishConfig(ctx context.Context, deviceID string, config Config) error {
	payload, err := json.Marshal(config)
	if err != nil {
		return fmt.Errorf("marshaling discovery config: %w", err)
	}
	// Retained, because Home Assistant reads discovery configs from retained
	// messages when it starts.
	return p.broker.Publish(ctx, p.ConfigTopic(deviceID), payload, qosAtLeastOnce, true)
}

// ReportOperatorAvailability publishes whether kubeassistant itself is running.
//
// Every served device lists this topic in its availability set, so one message
// marks all of them available or unavailable. The matching Last Will covers
// terminations that never run any shutdown code.
func (p *Publisher) ReportOperatorAvailability(ctx context.Context, online bool) error {
	payload := PayloadOffline
	if online {
		payload = PayloadOnline
	}
	return p.broker.Publish(ctx, OperatorAvailabilityTopic, []byte(payload), qosAtLeastOnce, true)
}

// ReportState publishes a component's state, retained so Home Assistant
// restores it after a restart.
func (p *Publisher) ReportState(ctx context.Context, deviceID, slot, state string) error {
	return p.broker.Publish(ctx, StateTopic(deviceID, slot), []byte(state), qosAtLeastOnce, true)
}

// ReportChannelState publishes the state of one control of a multi-control
// component, such as a climate slot's mode or target temperature.
func (p *Publisher) ReportChannelState(ctx context.Context, deviceID, slot, channel, state string) error {
	return p.broker.Publish(ctx, ChannelStateTopic(deviceID, slot, channel), []byte(state), qosAtLeastOnce, true)
}

// ReportAvailability publishes whether the device is online.
//
// This topic only ever changes on graceful transitions; the process dying is
// not its job. Every device also lists OperatorAvailabilityTopic, with
// availability_mode "all", and cmd/kubeassistant registers that topic as its
// MQTT Last Will. So an ungraceful termination -- SIGKILL, OOM kill, node
// loss, a dropped connection -- leaves this topic saying online and still
// makes every entity unavailable, through the Will. test/integration checks
// that against Home Assistant.
func (p *Publisher) ReportAvailability(ctx context.Context, deviceID string, online bool) error {
	payload := PayloadOffline
	if online {
		payload = PayloadOnline
	}
	return p.broker.Publish(ctx, AvailabilityTopic(deviceID), []byte(payload), qosAtLeastOnce, true)
}

// Delete removes the whole device from Home Assistant: an empty retained
// payload to the discovery topic, then the retained state and availability
// topics cleared so nothing lingers on the broker.
//
// components names the slots whose state topics to clear, with the platform
// each was published as, which decides its per-control topics. Nil clears the
// config and availability only, for a device whose slots are unknown.
func (p *Publisher) Delete(ctx context.Context, deviceID string, components map[string]kubeassistantv1.Platform) error {
	if err := p.broker.Publish(ctx, p.ConfigTopic(deviceID), nil, qosAtLeastOnce, true); err != nil {
		return fmt.Errorf("clearing discovery config for %s: %w", deviceID, err)
	}
	for slot, platform := range components {
		if err := p.ClearState(ctx, deviceID, slot, platform); err != nil {
			return err
		}
	}
	if err := p.broker.Publish(ctx, AvailabilityTopic(deviceID), nil, qosAtLeastOnce, true); err != nil {
		return fmt.Errorf("clearing availability topic for %s: %w", deviceID, err)
	}
	return nil
}

// ClearState clears a component's retained state: its plain state topic and
// that of each of its domain's named controls.
func (p *Publisher) ClearState(ctx context.Context, deviceID, slot string, platform kubeassistantv1.Platform) error {
	topics := []string{StateTopic(deviceID, slot)}
	for _, channel := range platform.Commands() {
		if channel != "" {
			topics = append(topics, ChannelStateTopic(deviceID, slot, channel))
		}
	}
	for _, topic := range topics {
		if err := p.broker.Publish(ctx, topic, nil, qosAtLeastOnce, true); err != nil {
			return fmt.Errorf("clearing %s: %w", topic, err)
		}
	}
	return nil
}
