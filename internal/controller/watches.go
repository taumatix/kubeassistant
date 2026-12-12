package controller

import (
	"context"
	"fmt"

	authorizationv1 "k8s.io/api/authorization/v1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/builder"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/handler"
	"sigs.k8s.io/controller-runtime/pkg/source"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
)

// SelfAccessReviewer asks the API server what the operator itself may do.
type SelfAccessReviewer struct {
	Client client.Client
}

// CanWatch implements AccessReviewer. It asks for list and watch, which is
// what the informer behind a target watch does, in namespace or, when
// namespace is empty, across the cluster.
func (s *SelfAccessReviewer) CanWatch(ctx context.Context, resource schema.GroupVersionResource, namespace string) (bool, string, error) {
	for _, verb := range []string{"list", "watch"} {
		review := &authorizationv1.SelfSubjectAccessReview{
			Spec: authorizationv1.SelfSubjectAccessReviewSpec{
				ResourceAttributes: &authorizationv1.ResourceAttributes{
					Namespace: namespace,
					Group:     resource.Group,
					Version:   resource.Version,
					Resource:  resource.Resource,
					Verb:      verb,
				},
			},
		}
		if err := s.Client.Create(ctx, review); err != nil {
			return false, "", err
		}
		if review.Status.Allowed {
			continue
		}
		if namespace == "" {
			return false, fmt.Sprintf(
				"the operator may not %s %s across the cluster; grant it get, list and watch on them "+
					"(and patch, for commands) in a ClusterRole bound to its service account",
				verb, resourceName(resource)), nil
		}
		return false, fmt.Sprintf(
			"the operator may not %s %s in namespace %s; grant it get, list and watch on them "+
				"(and patch, for commands) in a Role in that namespace bound to its service account",
			verb, resourceName(resource), namespace), nil
	}
	return true, "", nil
}

func resourceName(resource schema.GroupVersionResource) string {
	if resource.Group == "" {
		return resource.Resource
	}
	return resource.Resource + "." + resource.Group
}

// SetupWithManager registers the binding controller with its target watches,
// which list targets for it too, and, if resync is set, requeues every
// binding when it is triggered.
func (r *BindingReconciler) SetupWithManager(mgr ctrl.Manager, resync *Resync) error {
	watches, err := NewTargetWatches(mgr.GetConfig(), mgr.GetScheme(), mgr.GetRESTMapper())
	if err != nil {
		return err
	}
	if err := mgr.Add(watches); err != nil {
		return fmt.Errorf("registering the target watches: %w", err)
	}
	r.Watches = watches
	r.Targets = watches

	bld := ctrl.NewControllerManagedBy(mgr).
		For(&kubeassistantv1.DeviceBinding{}, builder.WithPredicates(ignoreCommandStatus())).
		Watches(&kubeassistantv1.ClusterDeviceBinding{}, &handler.EnqueueRequestForObject{},
			builder.WithPredicates(ignoreCommandStatus())).
		Watches(&corev1.Namespace{}, handler.EnqueueRequestsFromMapFunc(r.clusterBindingsWithNamespaceSelector)).
		WatchesRawSource(source.Channel(watches.Events(), handler.EnqueueRequestsFromMapFunc(
			func(ctx context.Context, target client.Object) []ctrl.Request {
				return r.bindingsOf(target.GetObjectKind().GroupVersionKind())(ctx, target)
			})))
	if resync != nil {
		bld = bld.WatchesRawSource(resync.source(mgr.GetCache()))
	}
	return bld.Named("binding").Complete(r)
}
