package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Labels on every HomeAssistantDevice, naming the mirror that created it and
// the Home Assistant device it mirrors.
const (
	LabelMirror   = "kubeassistant.taumatix.dev/mirror"
	LabelDeviceID = "kubeassistant.taumatix.dev/device-id"
)

// ConditionConnected reports whether the operator holds a live connection to
// Home Assistant. While it is False nothing is created or deleted, and status
// keeps the last known values.
const ConditionConnected = "Connected"

// HomeAssistantID is a Home Assistant registry id: a device, area or label
// id, or an integration domain.
// +kubebuilder:validation:MinLength=1
// +kubebuilder:validation:MaxLength=128
// +kubebuilder:validation:Pattern=`^[A-Za-z0-9_.-]+$`
type HomeAssistantID string

// EntityID names a Home Assistant entity, domain.object_id.
// +kubebuilder:validation:MaxLength=255
// +kubebuilder:validation:Pattern=`^[a-z0-9_]+\.[a-z0-9_]+$`
type EntityID string

// MirrorSelector picks Home Assistant devices. Every list that is set must
// match; within a list, any value does. An empty selector picks every device.
type MirrorSelector struct {
	// DeviceIDs are device registry ids.
	// +optional
	// +kubebuilder:validation:MaxItems=256
	DeviceIDs []HomeAssistantID `json:"deviceIDs,omitempty"`
	// Areas are area ids, for example living_room.
	// +optional
	// +kubebuilder:validation:MaxItems=64
	Areas []HomeAssistantID `json:"areas,omitempty"`
	// Integrations are integration domains, for example hue or zha.
	// +optional
	// +kubebuilder:validation:MaxItems=64
	Integrations []HomeAssistantID `json:"integrations,omitempty"`
	// Labels are Home Assistant label ids.
	// +optional
	// +kubebuilder:validation:MaxItems=64
	Labels []HomeAssistantID `json:"labels,omitempty"`
}

// HomeAssistantMirrorSpec selects the devices to mirror.
type HomeAssistantMirrorSpec struct {
	// Selector picks the devices. {} picks every device.
	Selector MirrorSelector `json:"selector"`
	// Control lets the mirrored devices' spec.entities operate them. It also
	// needs the operator's --ha-control flag.
	// +optional
	Control bool `json:"control,omitempty"`
}

// HomeAssistantMirrorStatus reports what the mirror holds.
type HomeAssistantMirrorStatus struct {
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// Devices is how many HomeAssistantDevice objects the mirror owns.
	// +optional
	Devices int32 `json:"devices,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=hamirror
// +kubebuilder:printcolumn:name="Devices",type=integer,JSONPath=`.status.devices`
// +kubebuilder:printcolumn:name="Control",type=boolean,JSONPath=`.spec.control`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`

// HomeAssistantMirror mirrors Home Assistant devices into its namespace, one
// HomeAssistantDevice each.
//
// Creating one reads every device the operator's Home Assistant token can
// see; with control, editing the devices it creates operates them.
type HomeAssistantMirror struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   HomeAssistantMirrorSpec   `json:"spec,omitempty"`
	Status HomeAssistantMirrorStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// HomeAssistantMirrorList is a list of HomeAssistantMirror.
type HomeAssistantMirrorList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []HomeAssistantMirror `json:"items"`
}

// EntityCommand is what to ask of one entity. It is sent once, when it
// changes.
// +kubebuilder:validation:XValidation:rule="has(self.state) || has(self.service)",message="set state or service"
type EntityCommand struct {
	// State is the state to reach: on or off, a number's value, a climate's
	// HVAC mode, a cover's open or closed. It is mapped to the domain's
	// service.
	// +optional
	// +kubebuilder:validation:MaxLength=255
	State string `json:"state,omitempty"`
	// Service names the service outright, without its domain, for example
	// set_cover_position.
	// +optional
	// +kubebuilder:validation:MaxLength=64
	// +kubebuilder:validation:Pattern=`^[a-z0-9_]+$`
	Service string `json:"service,omitempty"`
	// Data is the service data. Each value is read as JSON when it parses, so
	// "128" is a number and "[255, 0, 0]" a list, and as a string otherwise.
	// +optional
	// +kubebuilder:validation:MaxProperties=32
	Data map[string]string `json:"data,omitempty"`
}

// HomeAssistantDeviceSpec names the mirrored device and holds commands for its
// entities.
type HomeAssistantDeviceSpec struct {
	// DeviceID is the Home Assistant device registry id. The operator sets it.
	// +kubebuilder:validation:XValidation:rule="self == oldSelf",message="deviceID is immutable"
	DeviceID HomeAssistantID `json:"deviceID"`
	// Entities are commands, keyed by entity id. A command is sent when its
	// entry changes, not reconciled: Home Assistant stays free to change the
	// entity afterwards.
	// +optional
	// +kubebuilder:validation:MaxProperties=128
	// +kubebuilder:validation:XValidation:rule="self.all(k, k.matches('^[a-z0-9_]+[.][a-z0-9_]+$'))",message="keys are entity ids, domain.object_id"
	Entities map[string]EntityCommand `json:"entities,omitempty"`
}

// MirroredEntity is one entity of a mirrored device.
type MirroredEntity struct {
	EntityID EntityID `json:"entityID"`
	// Name is the entity's name in Home Assistant.
	// +optional
	Name string `json:"name,omitempty"`
	// Category is config or diagnostic, empty for a primary entity.
	// +optional
	Category string `json:"category,omitempty"`
	// State is the entity's state; absent when Home Assistant reports none.
	// +optional
	State string `json:"state,omitempty"`
	// Attributes are the state's attributes: a string as is, anything else
	// as JSON. Access tokens are left out and tokens in URLs redacted.
	// +optional
	Attributes map[string]string `json:"attributes,omitempty"`
	// LastChanged is when the state last changed, as Home Assistant reports
	// it.
	// +optional
	LastChanged string `json:"lastChanged,omitempty"`
}

// CommandStatus records the command last handled for an entity.
type CommandStatus struct {
	EntityID EntityID `json:"entityID"`
	// Hash identifies the spec entry handled. The entry is sent again only
	// when it changes.
	Hash string `json:"hash"`
	// Service is the call made, domain.service.
	// +optional
	Service string `json:"service,omitempty"`
	// Error is why the command was not sent, or Home Assistant's refusal.
	// +optional
	Error string `json:"error,omitempty"`
	// Time is when the command was handled.
	Time metav1.Time `json:"time"`
}

// HomeAssistantDeviceStatus is the device as Home Assistant knows it.
type HomeAssistantDeviceStatus struct {
	// ObservedGeneration is the spec generation whose commands were handled.
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +optional
	Name string `json:"name,omitempty"`
	// +optional
	Manufacturer string `json:"manufacturer,omitempty"`
	// +optional
	Model string `json:"model,omitempty"`
	// +optional
	SWVersion string `json:"swVersion,omitempty"`
	// +optional
	HWVersion string `json:"hwVersion,omitempty"`
	// +optional
	SerialNumber string `json:"serialNumber,omitempty"`
	// Area is the area's name.
	// +optional
	Area string `json:"area,omitempty"`
	// +optional
	Integrations []string `json:"integrations,omitempty"`
	// +optional
	Labels []string `json:"labels,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=entityID
	Entities []MirroredEntity `json:"entities,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=entityID
	Commands []CommandStatus `json:"commands,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=hadevice
// +kubebuilder:printcolumn:name="Name",type=string,JSONPath=`.status.name`
// +kubebuilder:printcolumn:name="Area",type=string,JSONPath=`.status.area`
// +kubebuilder:printcolumn:name="Connected",type=string,JSONPath=`.status.conditions[?(@.type=="Connected")].status`

// HomeAssistantDevice is a Home Assistant device mirrored into Kubernetes by a
// HomeAssistantMirror, which creates and deletes it.
type HomeAssistantDevice struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   HomeAssistantDeviceSpec   `json:"spec,omitempty"`
	Status HomeAssistantDeviceStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// HomeAssistantDeviceList is a list of HomeAssistantDevice.
type HomeAssistantDeviceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []HomeAssistantDevice `json:"items"`
}

// EntityBindingTarget names one object in the binding's namespace.
// +kubebuilder:validation:XValidation:rule="!(self.apiVersion == 'v1' && self.kind == 'Secret')",message="a Secret cannot be a target"
type EntityBindingTarget struct {
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	APIVersion string `json:"apiVersion"`
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=63
	Kind string `json:"kind"`
	// +kubebuilder:validation:MinLength=1
	// +kubebuilder:validation:MaxLength=253
	Name string `json:"name"`
}

// EntityBindingField writes one Home Assistant value into one field.
// +kubebuilder:validation:XValidation:rule="!(self.path == '.status' || self.path.startsWith('.status.') || self.path.startsWith('.status['))",message="a .status path is not written by an apply to the object"
// +kubebuilder:validation:XValidation:rule="!(self.path == '.metadata' || self.path.startsWith('.metadata.')) || self.path.startsWith('.metadata.labels[') || self.path.startsWith('.metadata.annotations[')",message="under .metadata only labels and annotations can be written"
type EntityBindingField struct {
	EntityID EntityID `json:"entityID"`
	// Attribute reads one of the entity's attributes instead of its state.
	// +optional
	// +kubebuilder:validation:MaxLength=255
	Attribute string `json:"attribute,omitempty"`
	// Path is the field written.
	Path FieldPath `json:"path"`
}

// HomeAssistantEntityBindingSpec writes Home Assistant values into an object.
type HomeAssistantEntityBindingSpec struct {
	Target EntityBindingTarget `json:"target"`
	// +kubebuilder:validation:MinItems=1
	// +kubebuilder:validation:MaxItems=64
	Fields []EntityBindingField `json:"fields"`
}

// EntityBindingFieldStatus is one field of a HomeAssistantEntityBinding, as
// the operator last handled it.
type EntityBindingFieldStatus struct {
	EntityID EntityID `json:"entityID"`
	// +optional
	Attribute string    `json:"attribute,omitempty"`
	Path      FieldPath `json:"path"`
	// Type is what the target kind's schema declares for the path: string,
	// integer, number, boolean, int-or-string, object or array. Empty when the
	// kind publishes no schema or says nothing about the path.
	// +optional
	Type string `json:"type,omitempty"`
	// Value is the value last written, as JSON, cut to 256 bytes. It is kept
	// while the entity is unavailable.
	// +optional
	// +kubebuilder:validation:MaxLength=256
	Value string `json:"value,omitempty"`
	// WrittenAt is when Value was written. It moves only when the value does.
	// +optional
	WrittenAt *metav1.Time `json:"writtenAt,omitempty"`
	// Reason is why the field is not following Home Assistant: one of
	// EntityNotFound, AttributeRedacted, InvalidPath and NotConvertible. Empty
	// when it is.
	// +optional
	Reason string `json:"reason,omitempty"`
	// Message says more about Reason.
	// +optional
	Message string `json:"message,omitempty"`
}

// HomeAssistantEntityBindingStatus reports the last write.
type HomeAssistantEntityBindingStatus struct {
	// +optional
	ObservedGeneration int64 `json:"observedGeneration,omitempty"`
	// +optional
	// +listType=map
	// +listMapKey=type
	Conditions []metav1.Condition `json:"conditions,omitempty"`
	// Fields has one entry for each field of the spec, in its order.
	// +optional
	// +listType=atomic
	Fields []EntityBindingFieldStatus `json:"fields,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:shortName=haeb
// +kubebuilder:printcolumn:name="Kind",type=string,JSONPath=`.spec.target.kind`
// +kubebuilder:printcolumn:name="Target",type=string,JSONPath=`.spec.target.name`
// +kubebuilder:printcolumn:name="Ready",type=string,JSONPath=`.status.conditions[?(@.type=="Ready")].status`

// HomeAssistantEntityBinding writes Home Assistant entity states or
// attributes into fields of an object in its namespace.
//
// It writes with the operator's permissions, not its author's.
type HomeAssistantEntityBinding struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   HomeAssistantEntityBindingSpec   `json:"spec,omitempty"`
	Status HomeAssistantEntityBindingStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// HomeAssistantEntityBindingList is a list of HomeAssistantEntityBinding.
type HomeAssistantEntityBindingList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []HomeAssistantEntityBinding `json:"items"`
}
