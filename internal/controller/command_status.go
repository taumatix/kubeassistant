package controller

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"k8s.io/apimachinery/pkg/api/equality"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/log"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
)

const (
	// maxCommandStatuses is how many commands a binding's status keeps. It matches the MaxItems of
	// status.commands.
	maxCommandStatuses = 16
	// maxPayloadChars is how much of a payload status.commands keeps.
	maxPayloadChars = 128
)

// mergeCommands puts entry first, drops an earlier entry for the same control of the same device,
// and keeps the newest maxCommandStatuses.
func mergeCommands(existing []kubeassistantv1.ReceivedCommand, entry kubeassistantv1.ReceivedCommand) []kubeassistantv1.ReceivedCommand {
	merged := make([]kubeassistantv1.ReceivedCommand, 0, min(len(existing)+1, maxCommandStatuses))
	merged = append(merged, entry)
	for _, c := range existing {
		if c.DeviceID == entry.DeviceID && c.Control == entry.Control {
			continue
		}
		merged = append(merged, c)
	}
	return slices.Clip(merged[:min(len(merged), maxCommandStatuses)])
}

// cutPayload shortens a payload to maxPayloadChars characters, never in the middle of one.
func cutPayload(payload string) string {
	runes := []rune(payload)
	if len(runes) <= maxPayloadChars {
		return payload
	}
	return string(runes[:maxPayloadChars])
}

// record puts the outcome of a command into status.commands of the binding that published its
// control. A failure to write it is logged and nothing more: the command itself has been handled.
func (r *CommandRouter) record(ctx context.Context, route Route, payload, reason, message string) {
	if r.Client == nil || route.Binding == nil {
		return
	}
	logger := log.FromContext(ctx)
	if err := r.recordCommand(ctx, route, payload, reason, message); err != nil {
		logger.Error(err, "recording a command in the binding's status",
			"binding", client.ObjectKeyFromObject(route.Binding))
	}
}

func (r *CommandRouter) recordCommand(ctx context.Context, route Route, payload, reason, message string) error {
	key := types.NamespacedName{Namespace: route.Binding.GetNamespace(), Name: route.Binding.GetName()}
	lock, _ := r.statusLocks.LoadOrStore(key, &sync.Mutex{})
	lock.(*sync.Mutex).Lock()
	defer lock.(*sync.Mutex).Unlock()

	gvk := route.Binding.GetObjectKind().GroupVersionKind()
	current := &unstructured.Unstructured{}
	current.SetGroupVersionKind(gvk)
	if err := r.Client.Get(ctx, key, current); err != nil {
		return fmt.Errorf("reading the binding: %w", err)
	}
	var existing []kubeassistantv1.ReceivedCommand
	if raw, found, err := unstructured.NestedSlice(current.Object, "status", "commands"); err != nil {
		return fmt.Errorf("reading status.commands: %w", err)
	} else if found {
		for _, item := range raw {
			var entry kubeassistantv1.ReceivedCommand
			fields, ok := item.(map[string]any)
			if !ok {
				continue
			}
			if err := runtime.DefaultUnstructuredConverter.FromUnstructured(fields, &entry); err != nil {
				return fmt.Errorf("reading an entry of status.commands: %w", err)
			}
			existing = append(existing, entry)
		}
	}

	control := route.Control.Slot
	if route.Control.Channel != "" {
		control += "/" + route.Control.Channel
	}
	entry := kubeassistantv1.ReceivedCommand{
		DeviceID: route.Command.DeviceID,
		Control:  control,
		Target:   kubeassistantv1.BoundObject{Namespace: route.Namespace, Name: route.Name},
		Payload:  cutPayload(payload),
		Time:     metav1.Now(),
		Reason:   reason,
		Message:  cutPayload(message),
	}
	merged := mergeCommands(existing, entry)

	encoded := make([]any, 0, len(merged))
	for i := range merged {
		item, err := runtime.DefaultUnstructuredConverter.ToUnstructured(&merged[i])
		if err != nil {
			return fmt.Errorf("encoding a command: %w", err)
		}
		encoded = append(encoded, item)
	}
	patch := &unstructured.Unstructured{Object: map[string]any{}}
	patch.SetGroupVersionKind(gvk)
	patch.SetName(key.Name)
	if key.Namespace != "" {
		patch.SetNamespace(key.Namespace)
	}
	if err := unstructured.SetNestedSlice(patch.Object, encoded, "status", "commands"); err != nil {
		return fmt.Errorf("building the status patch: %w", err)
	}
	return r.Client.Status().Apply(ctx, client.ApplyConfigurationFromUnstructured(patch),
		client.FieldOwner(ManagerCommands), client.ForceOwnership)
}

// ignoreCommandStatus drops an update to a binding that only changed status.commands. Each command
// Home Assistant sends writes there, and a reconcile per command would list the targets and publish
// every config again.
func ignoreCommandStatus() predicate.Predicate {
	return predicate.Funcs{
		UpdateFunc: func(e event.UpdateEvent) bool {
			oldStripped, newStripped := withoutCommands(e.ObjectOld), withoutCommands(e.ObjectNew)
			if oldStripped == nil || newStripped == nil {
				return true
			}
			return !equality.Semantic.DeepEqual(oldStripped, newStripped)
		},
	}
}

// withoutCommands is a copy of a binding with status.commands and the fields that change with every
// write cleared, or nil for an object that is not a binding.
func withoutCommands(object client.Object) client.Object {
	switch b := object.(type) {
	case *kubeassistantv1.DeviceBinding:
		c := b.DeepCopy()
		c.Status.Commands, c.ResourceVersion, c.ManagedFields = nil, "", nil
		return c
	case *kubeassistantv1.ClusterDeviceBinding:
		c := b.DeepCopy()
		c.Status.Commands, c.ResourceVersion, c.ManagedFields = nil, "", nil
		return c
	}
	return nil
}
