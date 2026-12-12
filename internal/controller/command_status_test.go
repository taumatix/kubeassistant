package controller

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
)

// commandsOf reads status.commands of a binding as the API server holds it.
func commandsOf(t *testing.T, ns, name string) []kubeassistantv1.ReceivedCommand {
	t.Helper()
	b := &kubeassistantv1.DeviceBinding{}
	require.NoError(t, k8sClient.Get(context.Background(), client.ObjectKey{Namespace: ns, Name: name}, b))
	return b.Status.Commands
}

func awaitCommand(t *testing.T, ns, name, control, reason string) kubeassistantv1.ReceivedCommand {
	t.Helper()
	var found kubeassistantv1.ReceivedCommand
	require.Eventually(t, func() bool {
		for _, c := range commandsOf(t, ns, name) {
			if c.Control == control && c.Reason == reason {
				found = c
				return true
			}
		}
		return false
	}, eventually, 50e6, "no %s entry for %s in status.commands: %+v", reason, control, commandsOf(t, ns, name))
	return found
}

func TestACommandIsRecordedInTheBindingStatus(t *testing.T) {
	ctx := context.Background()
	server := startOperator(t)
	ns := newNamespace(t)
	createDeployment(t, ns, "jellyfin", map[string]string{"tier": "media"}, 1)
	require.NoError(t, k8sClient.Create(ctx, replicasBinding(ns, "media", map[string]kubeassistantv1.BindingEntity{
		"replicas": {Platform: kubeassistantv1.PlatformNumber, Path: ".spec.replicas"},
		"paused":   {Platform: kubeassistantv1.PlatformSwitch, Path: ".spec.paused"},
	})))
	deviceID := "ns_" + ns + "_media_jellyfin"
	awaitRetainedPayload(t, server, "kubeassistant/"+deviceID+"/replicas/state", "1")

	server.Publish(t, "kubeassistant/"+deviceID+"/replicas/set", "2.5", false)
	refused := awaitCommand(t, ns, "media", "replicas", ReasonCommandRefused)
	assert.Equal(t, deviceID, refused.DeviceID)
	assert.Equal(t, "jellyfin", refused.Target.Name)
	assert.Equal(t, ns, refused.Target.Namespace)
	assert.Equal(t, "2.5", refused.Payload)
	assert.Contains(t, refused.Message, `"2.5" is not an integer`)
	assert.False(t, refused.Time.IsZero())

	// A later command for the same control replaces its entry.
	server.Publish(t, "kubeassistant/"+deviceID+"/replicas/set", "3", false)
	written := awaitCommand(t, ns, "media", "replicas", kubeassistantv1.ReasonWritten)
	assert.Equal(t, "3", written.Payload)
	assert.Empty(t, written.Message)

	server.Publish(t, "kubeassistant/"+deviceID+"/paused/set", "ON", false)
	awaitCommand(t, ns, "media", "paused", kubeassistantv1.ReasonWritten)

	commands := commandsOf(t, ns, "media")
	require.Len(t, commands, 2, "one entry per control: %+v", commands)
	assert.Equal(t, "paused", commands[0].Control, "newest first")
	assert.Equal(t, "replicas", commands[1].Control)
}

func TestMergeCommandsReplacesTheSameControlAndKeepsTheNewest(t *testing.T) {
	var list []kubeassistantv1.ReceivedCommand
	for i := range 20 {
		list = mergeCommands(list, kubeassistantv1.ReceivedCommand{DeviceID: "d", Control: fmt.Sprintf("c%02d", i)})
	}
	require.Len(t, list, maxCommandStatuses)
	assert.Equal(t, "c19", list[0].Control, "newest first")
	assert.Equal(t, "c04", list[len(list)-1].Control, "the oldest four fell off")

	list = mergeCommands(list, kubeassistantv1.ReceivedCommand{DeviceID: "d", Control: "c10", Reason: "again"})
	require.Len(t, list, maxCommandStatuses)
	assert.Equal(t, "c10", list[0].Control)
	assert.Equal(t, "again", list[0].Reason)

	other := mergeCommands(list, kubeassistantv1.ReceivedCommand{DeviceID: "e", Control: "c10"})
	assert.Equal(t, "e", other[0].DeviceID, "the same control name on another device is its own entry")
	assert.Equal(t, "d", other[1].DeviceID)
}

func TestCommandPayloadsAreCut(t *testing.T) {
	assert.Equal(t, "short", cutPayload("short"))
	long := strings.Repeat("é", 300)
	cut := cutPayload(long)
	assert.LessOrEqual(t, len([]rune(cut)), maxPayloadChars)
	assert.True(t, strings.HasPrefix(long, cut), "cut at a character, not in the middle of one")
}

func TestRecordingACommandDoesNotWakeTheBindingReconciler(t *testing.T) {
	old := &kubeassistantv1.DeviceBinding{ObjectMeta: metav1.ObjectMeta{Name: "media", ResourceVersion: "1"}}
	onlyCommands := old.DeepCopy()
	onlyCommands.ResourceVersion = "2"
	onlyCommands.Status.Commands = []kubeassistantv1.ReceivedCommand{{DeviceID: "d", Control: "replicas"}}
	conditions := old.DeepCopy()
	conditions.ResourceVersion = "3"
	conditions.Status.Conditions = []metav1.Condition{{Type: "Ready"}}
	specChange := old.DeepCopy()
	specChange.Generation = 2

	p := ignoreCommandStatus()
	assert.False(t, p.Update(event.UpdateEvent{ObjectOld: old, ObjectNew: onlyCommands}), "only status.commands changed")
	assert.True(t, p.Update(event.UpdateEvent{ObjectOld: old, ObjectNew: conditions}), "other status still counts")
	assert.True(t, p.Update(event.UpdateEvent{ObjectOld: old, ObjectNew: specChange}))
	assert.True(t, p.Create(event.CreateEvent{Object: old}))
	assert.True(t, p.Delete(event.DeleteEvent{Object: old}))

	cluster := &kubeassistantv1.ClusterDeviceBinding{}
	clusterNew := cluster.DeepCopy()
	clusterNew.Status.Commands = onlyCommands.Status.Commands
	assert.False(t, p.Update(event.UpdateEvent{ObjectOld: cluster, ObjectNew: clusterNew}))
}
