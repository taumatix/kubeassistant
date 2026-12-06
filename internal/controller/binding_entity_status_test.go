package controller

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"k8s.io/client-go/tools/events"
	"sigs.k8s.io/controller-runtime/pkg/client"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
)

// These tests read status.entities, which says, entity by entity, what the
// operator made of each path: so someone fixing a binding sees every broken
// path at once, not the first one.

func entityStatus(t *testing.T, b *kubeassistantv1.DeviceBinding, name string) kubeassistantv1.EntityStatus {
	t.Helper()
	for _, e := range b.Status.Entities {
		if e.Name == name {
			return e
		}
	}
	t.Fatalf("no entity %q in status %+v", name, b.Status.Entities)
	return kubeassistantv1.EntityStatus{}
}

func TestEveryEntityReportsItsFieldsSchemaType(t *testing.T) {
	ns := newNamespace(t)
	createDeployment(t, ns, "jellyfin", map[string]string{"tier": "media"}, 1)
	b := replicasBinding(ns, "media", map[string]kubeassistantv1.BindingEntity{
		"replicas": entity(kubeassistantv1.PlatformNumber, ".spec.replicas"),
		"ready":    entity(kubeassistantv1.PlatformSensor, ".status.readyReplicas"),
		"app":      entity(kubeassistantv1.PlatformSensor, `.metadata.labels["app"]`),
	})
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, _ := newBindingReconciler(allowAll())

	_, current := reconcileBinding(t, r, client.ObjectKeyFromObject(b))

	assert.Equal(t, []kubeassistantv1.EntityStatus{
		{Name: "app", Platform: kubeassistantv1.PlatformSensor, Fields: []kubeassistantv1.FieldStatus{
			{Path: `.metadata.labels["app"]`, Type: "string"},
		}},
		{Name: "ready", Platform: kubeassistantv1.PlatformSensor, Fields: []kubeassistantv1.FieldStatus{
			{Path: ".status.readyReplicas", Type: "integer"},
		}},
		{Name: "replicas", Platform: kubeassistantv1.PlatformNumber, Fields: []kubeassistantv1.FieldStatus{
			{Path: ".spec.replicas", Type: "integer", Writable: true},
		}},
	}, current.Status.Entities)
	assert.Equal(t, kubeassistantv1.ReasonPublished,
		findCondition(t, current.Status.Conditions, kubeassistantv1.ConditionReady).Reason)
}

func TestEveryInvalidPathIsReportedNotOnlyTheFirst(t *testing.T) {
	b := replicasBinding(newNamespace(t), "media", map[string]kubeassistantv1.BindingEntity{
		"replicas": entity(kubeassistantv1.PlatformNumber, ".spec.replicas"),
		"replicaz": entity(kubeassistantv1.PlatformNumber, ".spec.replicaz"),
		"template": entity(kubeassistantv1.PlatformText, ".spec.template"),
	})
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, _ := newBindingReconciler(allowAll())

	_, current := reconcileBinding(t, r, client.ObjectKeyFromObject(b))

	assert.Equal(t, kubeassistantv1.FieldStatus{Path: ".spec.replicas", Type: "integer", Writable: true},
		entityStatus(t, current, "replicas").Fields[0], "a valid entity beside invalid ones is reported valid")
	assert.Equal(t, kubeassistantv1.FieldStatus{
		Path: ".spec.replicaz", Writable: true,
		Reason: kubeassistantv1.ReasonInvalidPath, Message: "Deployment has no field .spec.replicaz",
	}, entityStatus(t, current, "replicaz").Fields[0])
	assert.Equal(t, kubeassistantv1.FieldStatus{
		Path: ".spec.template", Type: "object", Writable: true,
		Reason: kubeassistantv1.ReasonInvalidPath, Message: ".spec.template is an object, which a command cannot write",
	}, entityStatus(t, current, "template").Fields[0])

	ready := findCondition(t, current.Status.Conditions, kubeassistantv1.ConditionReady)
	assert.Equal(t, kubeassistantv1.ReasonInvalidPath, ready.Reason)
	assert.Equal(t, `2 entities have invalid paths: entity "replicaz": Deployment has no field .spec.replicaz; `+
		`entity "template": .spec.template is an object, which a command cannot write`, ready.Message)
}

func TestEachChannelIsReportedAsItsOwnField(t *testing.T) {
	b := replicasBinding(newNamespace(t), "media", map[string]kubeassistantv1.BindingEntity{
		"hvac": {Platform: kubeassistantv1.PlatformClimate, Channels: map[string]kubeassistantv1.FieldPath{
			"target_humidity": ".status.readyReplicas",
			"temperature":     ".spec.replicas",
		}},
	})
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, _ := newBindingReconciler(allowAll())

	_, current := reconcileBinding(t, r, client.ObjectKeyFromObject(b))

	assert.Equal(t, []kubeassistantv1.FieldStatus{
		{Channel: "target_humidity", Path: ".status.readyReplicas", Type: "integer"},
		{Channel: "temperature", Path: ".spec.replicas", Type: "integer", Writable: true},
	}, entityStatus(t, current, "hvac").Fields)
}

func TestAnEntityTheDomainCannotServeIsNamedInItsStatus(t *testing.T) {
	b := replicasBinding(newNamespace(t), "media", map[string]kubeassistantv1.BindingEntity{
		"hvac":     {Platform: kubeassistantv1.PlatformClimate, Path: ".spec.replicas"},
		"replicas": entity(kubeassistantv1.PlatformNumber, ".spec.replicas"),
	})
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, _ := newBindingReconciler(allowAll())

	_, current := reconcileBinding(t, r, client.ObjectKeyFromObject(b))

	hvac := entityStatus(t, current, "hvac")
	assert.Equal(t, kubeassistantv1.ReasonInvalidEntity, hvac.Reason)
	assert.Contains(t, hvac.Message, "climate has several controls")
	assert.Empty(t, entityStatus(t, current, "replicas").Reason)
	assert.Equal(t, kubeassistantv1.ReasonInvalidEntities,
		findCondition(t, current.Status.Conditions, kubeassistantv1.ConditionReady).Reason)
}

func TestAnUnpublishedSchemaIsReportedPerField(t *testing.T) {
	ns := newNamespace(t)
	b := replicasBinding(ns, "media", replicasEntities())
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, _ := newBindingReconciler(allowAll())
	r.Schemas = unpublishedSchemas{}

	_, current := reconcileBinding(t, r, client.ObjectKeyFromObject(b))

	require.NotEmpty(t, current.Status.Entities)
	for _, e := range current.Status.Entities {
		require.NotEmpty(t, e.Fields, e.Name)
		for _, f := range e.Fields {
			assert.Equal(t, kubeassistantv1.ReasonSchemaUnpublished, f.Reason, "%s %s", e.Name, f.Path)
			assert.Equal(t, "the API server publishes no schema for Deployment yet; checked again in 30s", f.Message)
		}
	}
}

func TestAReadyTransitionIsRecordedAsAnEvent(t *testing.T) {
	ns := newNamespace(t)
	createDeployment(t, ns, "jellyfin", map[string]string{"tier": "media"}, 1)
	b := replicasBinding(ns, "media", map[string]kubeassistantv1.BindingEntity{
		"replicas": entity(kubeassistantv1.PlatformNumber, ".spec.replicaz"),
	})
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, _ := newBindingReconciler(allowAll())
	recorder := events.NewFakeRecorder(10)
	r.Recorder = recorder
	key := client.ObjectKeyFromObject(b)

	reconcileBinding(t, r, key)
	reconcileBinding(t, r, key)
	assert.Equal(t, []string{
		"Warning InvalidPath " + `entity "replicas": Deployment has no field .spec.replicaz`,
	}, drain(recorder), "one event per transition, not per reconcile")

	current := &kubeassistantv1.DeviceBinding{}
	require.NoError(t, k8sClient.Get(context.Background(), key, current))
	current.Spec.Entities["replicas"] = entity(kubeassistantv1.PlatformNumber, ".spec.replicas")
	require.NoError(t, k8sClient.Update(context.Background(), current))

	reconcileBinding(t, r, key)
	assert.Equal(t, []string{"Normal Published 1 device(s) published"}, drain(recorder))
}

func drain(recorder *events.FakeRecorder) []string {
	var out []string
	for {
		select {
		case e := <-recorder.Events:
			out = append(out, e)
		default:
			return out
		}
	}
}
