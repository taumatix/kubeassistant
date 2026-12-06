package v1

// Platform, its constants and its methods are generated from homeassistant-go into
// zz_generated_platforms.go. Regenerate with `make generate-platforms`.

// DeviceDetails is the Home Assistant device registry block.
type DeviceDetails struct {
	// Name is the device name shown in Home Assistant.
	// +kubebuilder:validation:MinLength=1
	Name string `json:"name"`
	// +optional
	Manufacturer string `json:"manufacturer,omitempty"`
	// +optional
	Model string `json:"model,omitempty"`
	// +optional
	SoftwareVersion string `json:"softwareVersion,omitempty"`
	// +optional
	SerialNumber string `json:"serialNumber,omitempty"`
	// +optional
	SuggestedArea string `json:"suggestedArea,omitempty"`
}

// ComponentConfig is the Home Assistant entity configuration common to every
// domain.
type ComponentConfig struct {
	// +optional
	Name string `json:"name,omitempty"`
	// +optional
	DeviceClass string `json:"deviceClass,omitempty"`
	// +optional
	UnitOfMeasurement string `json:"unitOfMeasurement,omitempty"`
	// +optional
	StateClass string `json:"stateClass,omitempty"`
	// +optional
	Icon string `json:"icon,omitempty"`
	// +optional
	EntityCategory string `json:"entityCategory,omitempty"`
}

// Component is one entity inside a rendered device.
type Component struct {
	// Platform is the Home Assistant domain this entity belongs to.
	Platform Platform `json:"platform"`

	ComponentConfig `json:",inline"`

	// Options is the full Home Assistant configuration for this component's
	// domain. Only the field matching Platform is read.
	//
	// The common fields above win on a clash: they are the shorthand, and a
	// value set twice should resolve the same way every time.
	// +optional
	Options *DomainConfig `json:"options,omitempty"`

	// Channels restricts the controls announced to those listed, each mapped
	// to whether it accepts commands. Nil announces every control of the
	// domain, all accepting commands. The domain's plain control is "".
	//
	// A control nothing feeds, or that cannot be written, must not get a
	// command topic: Home Assistant would offer a control that goes nowhere.
	// +optional
	Channels map[string]bool `json:"channels,omitempty"`
}

// DeviceSpec is one device as rendered for MQTT discovery: what a binding
// makes of one matching object.
type DeviceSpec struct {
	// Device is the Home Assistant device registry block.
	Device DeviceDetails `json:"device"`
	// Components are the entities this device exposes, keyed by slot name.
	// +optional
	Components map[string]Component `json:"components,omitempty"`
}
