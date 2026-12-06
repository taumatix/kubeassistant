package controller

import (
	"context"
	"fmt"
	"sync"

	"sigs.k8s.io/controller-runtime/pkg/client"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
)

// DeviceSet is the device ids this process has published and not retracted.
//
// A binding records its devices in status after publishing them, so for a
// moment a device exists on the broker and in no status. The orphan sweep
// consults this set as well, or a sweep landing in that moment would retract a
// device that was just announced.
type DeviceSet struct {
	mu  sync.Mutex
	ids map[string]bool
}

// NewDeviceSet returns an empty set.
func NewDeviceSet() *DeviceSet { return &DeviceSet{ids: map[string]bool{}} }

// Add records a device as published.
func (s *DeviceSet) Add(deviceID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ids[deviceID] = true
}

// Remove records a device as retracted.
func (s *DeviceSet) Remove(deviceID string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.ids, deviceID)
}

// Contains reports whether a device is published.
func (s *DeviceSet) Contains(deviceID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.ids[deviceID]
}

func (s *DeviceSet) addTo(ids map[string]bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id := range s.ids {
		ids[id] = true
	}
}

// BindingInventory accounts for devices from binding statuses and from what
// this process has just published.
type BindingInventory struct {
	Reader client.Reader
	// Published may be nil.
	Published *DeviceSet
}

// +kubebuilder:rbac:groups=kubeassistant.taumatix.dev,resources=devicebindings;clusterdevicebindings,verbs=get;list;watch

// KnownDevices implements Inventory.
func (i *BindingInventory) KnownDevices(ctx context.Context) (map[string]bool, int, error) {
	namespaced := &kubeassistantv1.DeviceBindingList{}
	if err := i.Reader.List(ctx, namespaced); err != nil {
		return nil, 0, fmt.Errorf("listing DeviceBindings: %w", err)
	}
	cluster := &kubeassistantv1.ClusterDeviceBindingList{}
	if err := i.Reader.List(ctx, cluster); err != nil {
		return nil, 0, fmt.Errorf("listing ClusterDeviceBindings: %w", err)
	}

	ids := map[string]bool{}
	for _, binding := range namespaced.Items {
		for _, device := range binding.Status.Devices {
			ids[device.DeviceID] = true
		}
	}
	for _, binding := range cluster.Items {
		for _, device := range binding.Status.Devices {
			ids[device.DeviceID] = true
		}
	}
	if i.Published != nil {
		i.Published.addTo(ids)
	}
	return ids, len(namespaced.Items) + len(cluster.Items), nil
}
