package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// BindingFinalizer holds a binding until the devices it published are
// retracted. Without it, deleting a binding while the operator is down would
// leave its devices in Home Assistant with nothing in the cluster to explain
// them.
const BindingFinalizer = "kubeassistant.taumatix.dev/retract-devices"

// Condition types set on a binding.
const (
	// ConditionReady reports whether every matching object is published.
	ConditionReady = "Ready"
	// ConditionTargetWatched reports whether the operator watches the target
	// kind. False with reason Forbidden means its RBAC does not reach the kind,
	// which only the cluster admin can change.
	ConditionTargetWatched = "TargetWatched"
)

// Reasons a binding's conditions, entities and events carry. They are part of
// the API: a reason keeps its meaning, and new ones are only added.
const (
	// ReasonPublished is a Ready binding: every matching object is published.
	ReasonPublished = "Published"
	// ReasonWatching is a watched target kind.
	ReasonWatching = "Watching"
	// ReasonInvalidEntities is a binding with an entity its platform cannot
	// serve; the entity's own status carries ReasonInvalidEntity.
	ReasonInvalidEntities = "InvalidEntities"
	// ReasonInvalidEntity is an entity its platform cannot serve, such as a
	// plain path on a domain that has only named controls.
	ReasonInvalidEntity = "InvalidEntity"
	// ReasonInvalidPath is a path the target kind's published schema does not
	// declare, or a writable path to an object or a list.
	ReasonInvalidPath = "InvalidPath"
	// ReasonSchemaUnpublished is a path not checked yet, because the API
	// server publishes no schema for the target kind; usual for a moment
	// after its CRD is installed. The binding publishes meanwhile.
	ReasonSchemaUnpublished = "SchemaUnpublished"
	// ReasonSecretRefused is a binding targeting Secrets.
	ReasonSecretRefused = "SecretRefused"
	// ReasonKindNotFound is a target kind the API server does not serve.
	ReasonKindNotFound = "KindNotFound"
	// ReasonClusterScopedKind is a DeviceBinding targeting a cluster-scoped
	// kind, which needs a ClusterDeviceBinding.
	ReasonClusterScopedKind = "ClusterScopedKind"
	// ReasonForbidden is a target the operator's RBAC does not let it read
	// or write.
	ReasonForbidden = "Forbidden"
	// ReasonWatchFailed is an informer on the target kind that did not start.
	ReasonWatchFailed = "WatchFailed"
	// ReasonInvalidSelector is a label or namespace selector that does not
	// parse.
	ReasonInvalidSelector = "InvalidSelector"
	// ReasonRenderFailed is an object whose device could not be rendered,
	// for example a device name template naming a missing field.
	ReasonRenderFailed = "RenderFailed"
	// ReasonCommandRefused is a command whose payload does not convert to the
	// target field's type. Recorded as an event.
	ReasonCommandRefused = "CommandRefused"
	// ReasonCommandFailed is a command the API server rejected. Recorded as
	// an event.
	ReasonCommandFailed = "CommandFailed"

	// ReasonDisconnected is an entity binding that cannot write because the
	// operator is not connected to Home Assistant. The target keeps its values.
	ReasonDisconnected = "Disconnected"
	// ReasonTargetNotFound is an entity binding whose target object, or whose
	// kind, does not exist.
	ReasonTargetNotFound = "TargetNotFound"
	// ReasonTargetUnreadable is a target the operator could not read for a
	// reason other than the two above.
	ReasonTargetUnreadable = "TargetUnreadable"
	// ReasonWriteFailed is a patch of the target that the API server rejected.
	ReasonWriteFailed = "WriteFailed"
	// ReasonFieldsNotWritten is an entity binding with at least one field in
	// its status that carries a reason.
	ReasonFieldsNotWritten = "FieldsNotWritten"
	// ReasonWritten is an entity binding that is Ready: every field follows
	// Home Assistant.
	ReasonWritten = "Written"
	// ReasonEntityNotFound is a field whose entity Home Assistant does not
	// have.
	ReasonEntityNotFound = "EntityNotFound"
	// ReasonAttributeRedacted is a field naming an attribute that is never
	// copied out of Home Assistant, such as a camera's access token.
	ReasonAttributeRedacted = "AttributeRedacted"
	// ReasonNotConvertible is a field whose Home Assistant value does not
	// convert to the type of the target field.
	ReasonNotConvertible = "NotConvertible"
)

// FieldPath names one field of the target object: `.`-separated keys, with
// `["a.b"]` for a key that contains a dot, such as a label or annotation key.
// List elements cannot be addressed.
// +kubebuilder:validation:MaxLength=256
// +kubebuilder:validation:Pattern=`^\.[^.\[\]"]+(\.[^.\[\]"]+|\["[^"]+"\])*$`
type FieldPath string

// BindingTarget selects the objects a DeviceBinding publishes.
// +kubebuilder:validation:XValidation:rule="!(self.apiVersion == 'v1' && self.kind == 'Secret')",message="a Secret cannot be a target: MQTT would put its data on a broker every Home Assistant client can read"
type BindingTarget struct {
	// APIVersion of the target kind, for example apps/v1.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	APIVersion string `json:"apiVersion"`
	// Kind of the target objects, for example Deployment.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=63
	Kind string `json:"kind"`
	// Selector picks objects by label. {} selects every object of the kind.
	Selector metav1.LabelSelector `json:"selector"`
}

// ClusterBindingTarget selects the objects a ClusterDeviceBinding publishes,
// across namespaces or of a cluster-scoped kind.
// +kubebuilder:validation:XValidation:rule="!(self.apiVersion == 'v1' && self.kind == 'Secret')",message="a Secret cannot be a target: MQTT would put its data on a broker every Home Assistant client can read"
type ClusterBindingTarget struct {
	// APIVersion of the target kind, for example apps/v1.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	APIVersion string `json:"apiVersion"`
	// Kind of the target objects, for example Deployment.
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=63
	Kind string `json:"kind"`
	// Selector picks objects by label. {} selects every object of the kind.
	Selector metav1.LabelSelector `json:"selector"`
	// NamespaceSelector picks the namespaces whose objects are published.
	// Unset selects every namespace. It is ignored for a cluster-scoped kind.
	// +optional
	NamespaceSelector *metav1.LabelSelector `json:"namespaceSelector,omitempty"`
}

// BindingEntity maps fields of the target object to one Home Assistant
// entity.
//
// +kubebuilder:validation:XValidation:rule="has(self.path) != has(self.channels)",message="set exactly one of path or channels"
// +kubebuilder:validation:XValidation:rule=`(has(self.readOnly) && self.readOnly) || self.platform in ['binary_sensor', 'camera', 'device_tracker', 'device_trigger', 'event', 'image', 'sensor', 'tag'] || (has(self.path) && !(self.path == '.status' || self.path.startsWith('.status.') || self.path.startsWith('.status[') || self.path == '.metadata' || self.path.startsWith('.metadata.') || self.path.startsWith('.metadata['))) || (has(self.channels) && self.channels.exists(k, !(self.channels[k] == '.status' || self.channels[k].startsWith('.status.') || self.channels[k].startsWith('.status[') || self.channels[k] == '.metadata' || self.channels[k].startsWith('.metadata.') || self.channels[k].startsWith('.metadata['))))`,message="a controllable entity needs a path outside .status and .metadata, or readOnly: true"
type BindingEntity struct {
	// Platform is the Home Assistant domain of the entity.
	Platform Platform `json:"platform"`

	ComponentConfig `json:",inline"`

	// Options is the full Home Assistant configuration for this entity's
	// domain. Only the field matching Platform is read.
	// +optional
	Options *DomainConfig `json:"options,omitempty"`

	// Path is the field whose value is the entity's state, and which a
	// command from Home Assistant writes.
	// +optional
	Path FieldPath `json:"path,omitempty"`

	// Channels replaces Path for a domain with several controls, such as
	// climate: it maps each control name, as Home Assistant spells it
	// (mode, temperature, fan_mode), to a field.
	// +optional
	// +kubebuilder:validation:MaxProperties=16
	Channels map[string]FieldPath `json:"channels,omitempty"`

	// ReadOnly publishes a controllable domain without accepting its
	// commands. A path under .status or .metadata is always read-only.
	// +optional
	ReadOnly bool `json:"readOnly,omitempty"`
}

// DeviceBindingSpec maps objects of one kind in the binding's namespace to
// Home Assistant devices.
type DeviceBindingSpec struct {
	// Target selects the objects to publish, one device each.
	Target BindingTarget `json:"target"`
	// Device describes each device. Every string is a Go template over the
	// object, for example "{{ .metadata.name }}".
	Device DeviceDetails `json:"device"`
	// Entities are the device's entities, keyed by a name unique within the
	// binding.
	// +kubebuilder:validation:MinProperties=1
	// +kubebuilder:validation:MaxProperties=64
	// +kubebuilder:validation:XValidation:rule="self.all(k, k.matches('^[A-Za-z0-9_-]{1,64}$'))",message="entity names are 1 to 64 letters, digits, '_' or '-': they appear in MQTT topics"
	Entities map[string]BindingEntity `json:"entities"`
}

// ClusterDeviceBindingSpec maps objects of one kind, across namespaces or
// cluster-scoped, to Home Assistant devices.
type ClusterDeviceBindingSpec struct {
	// Target selects the objects to publish, one device each.
	Target ClusterBindingTarget `json:"target"`
	// Device describes each device. Every string is a Go template over the
	// object, for example "{{ .metadata.name }}".
	Device DeviceDetails `json:"device"`
	// Entities are the device's entities, keyed by a name unique within the
	// binding.
	// +kubebuilder:validation:MinProperties=1
	// +kubebuilder:validation:MaxProperties=64
	// +kubebuilder:validation:XValidation:rule="self.all(k, k.matches('^[A-Za-z0-9_-]{1,64}$'))",message="entity names are 1 to 64 letters, digits, '_' or '-': they appear in MQTT topics"
	Entities map[string]BindingEntity `json:"entities"`
}

// BoundObject names a published object.
type BoundObject struct {
	// Namespace is empty for a cluster-scoped object.
	// +optional
	Namespace string `json:"namespace,omitempty"`
	Name      string `json:"name"`
}

// BoundDevice is one device a binding published.
type BoundDevice struct {
	// DeviceID is the MQTT discovery object id.
	DeviceID string `json:"deviceID"`
	// Target is the object the device represents.
	Target BoundObject `json:"target"`
}

// EntityStatus is one entity of a binding, as the operator understood it.
type EntityStatus struct {
	// Name is the entity's key in spec.entities.
	Name     string   `json:"name"`
	Platform Platform `json:"platform"`
	// Reason is why the entity is invalid as a whole, such as
	// InvalidEntity; empty when it is not.
	// +optional
	Reason string `json:"reason,omitempty"`
	// +optional
	Message string `json:"message,omitempty"`
	// Fields are the entity's paths: its path, or one per channel.
	// +optional
	// +listType=atomic
	// +kubebuilder:validation:MaxItems=16
	Fields []FieldStatus `json:"fields,omitempty"`
}

// FieldStatus is one path of an entity, checked against the target kind's
// published schema.
type FieldStatus struct {
	// Channel is the named control the path serves; empty for path.
	// +optional
	Channel string `json:"channel,omitempty"`
	Path    string `json:"path"`
	// Type is the field's type in the schema: integer, number, boolean,
	// string, int-or-string, object or array. Empty when the schema does not
	// say, or was not read.
	// +optional
	Type string `json:"type,omitempty"`
	// Writable is a path Home Assistant commands write.
	// +optional
	Writable bool `json:"writable,omitempty"`
	// Reason is why the path is invalid or unchecked, such as InvalidPath or
	// SchemaUnpublished; empty when it is fine.
	// +optional
	Reason string `json:"reason,omitempty"`
	// +optional
	Message string `json:"message,omitempty"`
}

// ReceivedCommand is the last command Home Assistant sent to one control of one device: what was
// asked, when, and whether it was written.
type ReceivedCommand struct {
	// DeviceID is the device the command was for.
	DeviceID string `json:"deviceID"`
	// Control is the entity's name in spec.entities, followed by "/" and the channel for an entity
	// with channels.
	Control string `json:"control"`
	// Target is the object the device represents.
	Target BoundObject `json:"target"`
	// Payload is what Home Assistant sent, cut to 128 characters.
	// +optional
	Payload string `json:"payload,omitempty"`
	// Time is when the operator handled the command.
	Time metav1.Time `json:"time"`
	// Reason is Written when the target was patched, CommandRefused when the payload does not fit
	// the field, and CommandFailed when reading or writing the target failed.
	Reason string `json:"reason"`
	// Message says what was wrong; empty when the command was written.
	// +optional
	Message string `json:"message,omitempty"`
}

// DeviceBindingStatus records what a binding published, so a device whose
// object stopped matching, or was deleted while the operator was down, can be
// retracted.
type DeviceBindingStatus struct {
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`

	// Devices are the devices currently published.
	// +optional
	// +listType=map
	// +listMapKey=deviceID
	Devices []BoundDevice `json:"devices,omitempty"`

	// Components maps each entity last published to its platform. An entity
	// removed from spec is retracted from every device, and the removal
	// payload must still name its platform.
	// +optional
	Components map[string]string `json:"components,omitempty"`

	// Entities says what the operator made of each entity of spec.entities
	// at observedGeneration: every path checked against the target kind's
	// published schema, with its type and why it is invalid.
	// +optional
	// +listType=map
	// +listMapKey=name
	// +kubebuilder:validation:MaxItems=64
	Entities []EntityStatus `json:"entities,omitempty"`

	// Commands are the most recent commands from Home Assistant, one per control, newest first. At
	// most 16 are kept; a command for a control already listed replaces its entry.
	// +optional
	// +listType=map
	// +listMapKey=deviceID
	// +listMapKey=control
	// +kubebuilder:validation:MaxItems=16
	Commands []ReceivedCommand `json:"commands,omitempty"`

	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=hadb
// +kubebuilder:printcolumn:name="Kind",type=string,JSONPath=`.spec.target.kind`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Watched",type=string,JSONPath=`.status.conditions[?(@.type=="TargetWatched")].status`

// DeviceBinding publishes objects of one kind in its namespace to Home
// Assistant, one device per object.
//
// It acts with the operator's permissions, not its author's: creating one
// reads, and through commands writes, any field of any kind the operator can
// reach in this namespace.
type DeviceBinding struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   DeviceBindingSpec   `json:"spec,omitempty"`
	Status DeviceBindingStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// DeviceBindingList is a list of DeviceBinding.
type DeviceBindingList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []DeviceBinding `json:"items"`
}

// +kubebuilder:object:root=true
// +kubebuilder:resource:scope=Cluster,shortName=hacdb
// +kubebuilder:subresource:status
// +kubebuilder:printcolumn:name="Kind",type=string,JSONPath=`.spec.target.kind`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`
// +kubebuilder:printcolumn:name="Watched",type=string,JSONPath=`.status.conditions[?(@.type=="TargetWatched")].status`

// ClusterDeviceBinding publishes objects of one kind across namespaces, or of
// a cluster-scoped kind, to Home Assistant, one device per object.
type ClusterDeviceBinding struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ClusterDeviceBindingSpec `json:"spec,omitempty"`
	Status DeviceBindingStatus      `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// ClusterDeviceBindingList is a list of ClusterDeviceBinding.
type ClusterDeviceBindingList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ClusterDeviceBinding `json:"items"`
}
