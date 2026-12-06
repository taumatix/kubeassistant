package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"sigs.k8s.io/controller-runtime/pkg/log"

	"github.com/taumatix/kubeassistant/internal/hadevice"
	"github.com/taumatix/kubeassistant/internal/mqttbroker"
)

// ErrNoBackingDevices is returned when the sweep finds discovery configs it
// owns but no bindings at all.
//
// That combination is far more likely to mean the informer cache had not
// synced than that every binding was genuinely deleted, and acting on it would
// delete every entity we serve from Home Assistant in one pass. The caller
// must say explicitly that an empty cluster is expected.
var ErrNoBackingDevices = fmt.Errorf(
	"refusing to sweep: found discovery configs owned by %s but no bindings; "+
		"this usually means the informer cache had not synced. "+
		"Set SweepOptions.AllowEmpty if the cluster is genuinely empty", hadevice.OriginName)

// RefusesToSweep reports whether the sweep must abort rather than act.
//
// The dangerous state is "we own retained configs, and the cluster appears to
// hold no bindings at all". Deleting on that reading turns a half-initialised
// informer cache into the removal of every entity we serve. Since a genuinely
// empty cluster is indistinguishable from an unsynced one from here, the
// caller has to say which it is.
func RefusesToSweep(ourConfigs, bindings int, allowEmpty bool) bool {
	return ourConfigs > 0 && bindings == 0 && !allowEmpty
}

// Inventory is what the cluster accounts for: the device ids something still
// backs, and how many bindings exist at all.
type Inventory interface {
	KnownDevices(ctx context.Context) (deviceIDs map[string]bool, bindings int, err error)
}

// SweepOptions configures the orphan sweep.
type SweepOptions struct {
	// DiscoveryPrefix is the MQTT discovery prefix to scan.
	DiscoveryPrefix string
	// Settle is how long to wait for the broker's burst of retained configs to
	// go quiet before deciding what exists. Retained messages arrive
	// asynchronously on subscribe, so sweeping immediately would treat configs
	// that simply had not arrived yet as absent.
	Settle time.Duration
	// AllowEmpty permits the sweep to proceed when no bindings exist.
	AllowEmpty bool
}

// Sweep clears retained discovery configs that kubeassistant published and
// that nothing in the cluster backs.
//
// Retained configs outlive the operator, so a binding deleted while
// kubeassistant is down leaves devices in Home Assistant that nothing in the
// cluster explains. This is the reconciliation for that.
//
// It must be called only after the informer cache has synced. Two safeguards
// back that up rather than replace it: configs whose origin is not ours are
// never touched -- zigbee2mqtt, ESPHome and Tasmota share this topic tree --
// and finding no bindings at all is refused unless AllowEmpty says otherwise.
func Sweep(
	ctx context.Context,
	inventory Inventory,
	broker mqttbroker.Broker,
	publisher *hadevice.Publisher,
	opts SweepOptions,
) (deleted []string, err error) {
	retained, err := collectRetainedConfigs(ctx, broker, opts)
	if err != nil {
		return nil, err
	}

	ours := map[string]bool{}
	for deviceID, payload := range retained {
		if ownedByUs(payload) {
			ours[deviceID] = true
		}
	}
	if len(ours) == 0 {
		return nil, nil
	}

	backed, bindings, err := inventory.KnownDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("listing known devices for sweep: %w", err)
	}
	if RefusesToSweep(len(ours), bindings, opts.AllowEmpty) {
		return nil, ErrNoBackingDevices
	}

	for deviceID := range ours {
		if backed[deviceID] {
			continue
		}
		if err := publisher.Delete(ctx, deviceID, nil); err != nil {
			return deleted, fmt.Errorf("clearing orphaned config for %s: %w", deviceID, err)
		}
		deleted = append(deleted, deviceID)
	}

	sort.Strings(deleted)
	if len(deleted) > 0 {
		log.FromContext(ctx).Info("swept orphaned discovery configs", "devices", deleted)
	}
	return deleted, nil
}

// collectRetainedConfigs subscribes to the device discovery tree and gathers
// retained payloads until the burst goes quiet.
func collectRetainedConfigs(
	ctx context.Context,
	broker mqttbroker.Broker,
	opts SweepOptions,
) (map[string][]byte, error) {
	var (
		mu       sync.Mutex
		configs  = map[string][]byte{}
		received int
	)

	filter := opts.DiscoveryPrefix + "/device/+/config"
	unsubscribe, err := broker.Subscribe(ctx, filter, func(m mqttbroker.Message) error {
		deviceID, ok := deviceIDFromConfigTopic(opts.DiscoveryPrefix, m.Topic)
		if !ok || len(m.Payload) == 0 {
			return nil
		}
		mu.Lock()
		configs[deviceID] = m.Payload
		received++
		mu.Unlock()
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("subscribing to discovery configs: %w", err)
	}
	defer func() { _ = unsubscribe(ctx) }()

	if err := waitQuiet(ctx, func() int {
		mu.Lock()
		defer mu.Unlock()
		return received
	}, opts.Settle); err != nil {
		return nil, err
	}

	mu.Lock()
	defer mu.Unlock()
	snapshot := make(map[string][]byte, len(configs))
	for deviceID, payload := range configs {
		snapshot[deviceID] = payload
	}
	return snapshot, nil
}

// waitQuiet blocks until count has stopped changing for the settle window.
func waitQuiet(ctx context.Context, count func() int, settle time.Duration) error {
	if settle <= 0 {
		return nil
	}
	last := count()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(settle):
		}
		if current := count(); current == last {
			return nil
		} else {
			last = current
		}
	}
}

// ownedByUs reports whether a discovery config carries our origin name.
//
// This is the guard that keeps the sweep from deleting devices belonging to
// zigbee2mqtt, ESPHome, Tasmota or any other publisher sharing the discovery
// tree. A config we cannot parse is treated as not ours, which errs toward
// leaving things alone.
func ownedByUs(payload []byte) bool {
	var config struct {
		Origin struct {
			Name string `json:"name"`
		} `json:"origin"`
	}
	if err := json.Unmarshal(payload, &config); err != nil {
		return false
	}
	return config.Origin.Name == hadevice.OriginName
}

// deviceIDFromConfigTopic extracts the object id from
// <prefix>/device/<object_id>/config.
func deviceIDFromConfigTopic(prefix, topic string) (string, bool) {
	rest, found := strings.CutPrefix(topic, prefix+"/device/")
	if !found {
		return "", false
	}
	deviceID, found := strings.CutSuffix(rest, "/config")
	if !found || deviceID == "" || strings.Contains(deviceID, "/") {
		return "", false
	}
	return deviceID, true
}
