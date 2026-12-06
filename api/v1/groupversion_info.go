// Package v1 contains kubeassistant's stable API: the bindings that publish
// Kubernetes objects to Home Assistant over MQTT.
//
// A binding publishes objects that already exist -- a Deployment, a CronJob,
// a custom resource -- to Home Assistant, one device per matching object, and
// writes commands from Home Assistant back into the fields it maps. The
// mapping lives in the binding only; nothing is added to the target object.
//
// Changes within v1 are additive only; the README's Stability section lists
// the behaviours v1 pins.
// +kubebuilder:object:generate=true
// +groupName=kubeassistant.taumatix.dev
package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

var (
	// GroupVersion is the group and version of every type in this package.
	GroupVersion = schema.GroupVersion{Group: "kubeassistant.taumatix.dev", Version: "v1"}

	// SchemeBuilder registers this package's types with a runtime.Scheme.
	SchemeBuilder = runtime.NewSchemeBuilder(addKnownTypes)

	// AddToScheme adds this package's types to a runtime.Scheme.
	AddToScheme = SchemeBuilder.AddToScheme
)

func addKnownTypes(scheme *runtime.Scheme) error {
	scheme.AddKnownTypes(GroupVersion,
		&DeviceBinding{}, &DeviceBindingList{},
		&ClusterDeviceBinding{}, &ClusterDeviceBindingList{},
		&HomeAssistantMirror{}, &HomeAssistantMirrorList{},
		&HomeAssistantDevice{}, &HomeAssistantDeviceList{},
		&HomeAssistantEntityBinding{}, &HomeAssistantEntityBindingList{},
	)
	metav1.AddToGroupVersion(scheme, GroupVersion)
	return nil
}
