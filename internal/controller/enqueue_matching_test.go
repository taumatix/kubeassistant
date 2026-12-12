package controller

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

func toUnstructured(t *testing.T, deployment *appsv1.Deployment) *unstructured.Unstructured {
	t.Helper()
	content, err := runtime.DefaultUnstructuredConverter.ToUnstructured(deployment)
	require.NoError(t, err)
	u := &unstructured.Unstructured{Object: content}
	u.SetAPIVersion("apps/v1")
	u.SetKind("Deployment")
	return u
}

func bindingSelecting(t *testing.T, namespace, name string, labels map[string]string) {
	t.Helper()
	b := replicasBinding(namespace, name, replicasEntities())
	b.Spec.Target.Selector = metav1.LabelSelector{MatchLabels: labels}
	require.NoError(t, k8sClient.Create(context.Background(), b))
}

// A change to one Deployment used to enqueue every binding of its kind in the namespace, each of
// which then listed its targets and published every device again. Only a binding whose selector
// matches the object can have anything to do about it.
func TestATargetEventEnqueuesOnlyTheBindingsThatSelectIt(t *testing.T) {
	ns := newNamespace(t)
	bindingSelecting(t, ns, "media", map[string]string{"tier": "media"})
	bindingSelecting(t, ns, "backup", map[string]string{"tier": "backup"})
	bindingSelecting(t, ns, "everything", nil)
	r, _ := newBindingReconciler(allowAll())
	target := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "jellyfin", Labels: map[string]string{"tier": "media"}}}

	requests := r.bindingsOf(schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"})(context.Background(), toUnstructured(t, target))

	var got []string
	for _, request := range requests {
		got = append(got, request.Name)
	}
	assert.ElementsMatch(t, []string{"media", "everything"}, got, "the backup binding does not select this Deployment")
}

func TestABindingWithAnInvalidSelectorIsStillEnqueued(t *testing.T) {
	ns := newNamespace(t)
	b := replicasBinding(ns, "broken", replicasEntities())
	b.Spec.Target.Selector = metav1.LabelSelector{MatchExpressions: []metav1.LabelSelectorRequirement{{Key: "tier", Operator: "Bogus", Values: []string{"x"}}}}
	require.NoError(t, k8sClient.Create(context.Background(), b))
	r, _ := newBindingReconciler(allowAll())
	target := &appsv1.Deployment{ObjectMeta: metav1.ObjectMeta{Namespace: ns, Name: "jellyfin"}}

	requests := r.bindingsOf(schema.GroupVersionKind{Group: "apps", Version: "v1", Kind: "Deployment"})(context.Background(), toUnstructured(t, target))

	require.Len(t, requests, 1, "its reconcile is what reports InvalidSelector")
	assert.Equal(t, client.ObjectKeyFromObject(b).Name, requests[0].Name)
}
