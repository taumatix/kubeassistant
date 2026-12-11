// Code generated from homeassistant-go's MQTT configuration types. DO NOT EDIT.
package v1

import (
	"encoding/json"
	"fmt"
)

// Availability is one MQTT topic Home Assistant watches to decide whether an
// entity is available.
type Availability struct {
	// Topic is the MQTT topic carrying availability updates.
	Topic string `json:"topic"`
	// PayloadAvailable is the payload meaning online.
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// PayloadNotAvailable is the payload meaning offline.
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// ValueTemplate extracts availability from the topic's payload.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
}

// ToMQTT renders the availability entry as Home Assistant expects it.
func (a Availability) ToMQTT() map[string]any {
	out := map[string]any{"topic": a.Topic}
	if a.PayloadAvailable != nil {
		out["payload_available"] = *a.PayloadAvailable
	}
	if a.PayloadNotAvailable != nil {
		out["payload_not_available"] = *a.PayloadNotAvailable
	}
	if a.ValueTemplate != nil {
		out["value_template"] = *a.ValueTemplate
	}
	return out
}

// AlarmControlPanelConfig is the Home Assistant MQTT configuration of a alarm_control_panel entity.
type AlarmControlPanelConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Home Assistant's "code" option.
	// +optional
	Code *string `json:"code,omitempty"`
	// If set, the code is required to arm the alarm.
	// +optional
	CodeArmRequired *bool `json:"codeArmRequired,omitempty"`
	// If set, the code is required to disarm the alarm.
	// +optional
	CodeDisarmRequired *bool `json:"codeDisarmRequired,omitempty"`
	// If set, the code is required to manually trigger the alarm.
	// +optional
	CodeTriggerRequired *bool `json:"codeTriggerRequired,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to command_topic.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// Entity.AlarmArmAway publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// The payload sent when an "arm away" command is issued.
	// +optional
	PayloadArmAway *string `json:"payloadArmAway,omitempty"`
	// The payload sent when an "arm custom bypass" command is issued.
	// +optional
	PayloadArmCustomBypass *string `json:"payloadArmCustomBypass,omitempty"`
	// The payload sent when an "arm home" command is issued.
	// +optional
	PayloadArmHome *string `json:"payloadArmHome,omitempty"`
	// The payload sent when an "arm night" command is issued.
	// +optional
	PayloadArmNight *string `json:"payloadArmNight,omitempty"`
	// The payload sent when an "arm vacation" command is issued.
	// +optional
	PayloadArmVacation *string `json:"payloadArmVacation,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// Entity.AlarmDisarm publishes it.
	// +optional
	PayloadDisarm *string `json:"payloadDisarm,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// The payload sent when a "trigger alarm" command is issued.
	// +optional
	PayloadTrigger *string `json:"payloadTrigger,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// The features that the entity supports.
	// +optional
	SupportedFeatures []string `json:"supportedFeatures,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *AlarmControlPanelConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.Code != nil {
		out["code"] = *c.Code
	}
	if c.CodeArmRequired != nil {
		out["code_arm_required"] = *c.CodeArmRequired
	}
	if c.CodeDisarmRequired != nil {
		out["code_disarm_required"] = *c.CodeDisarmRequired
	}
	if c.CodeTriggerRequired != nil {
		out["code_trigger_required"] = *c.CodeTriggerRequired
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.PayloadArmAway != nil {
		out["payload_arm_away"] = *c.PayloadArmAway
	}
	if c.PayloadArmCustomBypass != nil {
		out["payload_arm_custom_bypass"] = *c.PayloadArmCustomBypass
	}
	if c.PayloadArmHome != nil {
		out["payload_arm_home"] = *c.PayloadArmHome
	}
	if c.PayloadArmNight != nil {
		out["payload_arm_night"] = *c.PayloadArmNight
	}
	if c.PayloadArmVacation != nil {
		out["payload_arm_vacation"] = *c.PayloadArmVacation
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadDisarm != nil {
		out["payload_disarm"] = *c.PayloadDisarm
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadTrigger != nil {
		out["payload_trigger"] = *c.PayloadTrigger
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if len(c.SupportedFeatures) > 0 {
		out["supported_features"] = c.SupportedFeatures
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// BinarySensorConfig is the Home Assistant MQTT configuration of a binary_sensor entity.
type BinarySensorConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Allowed: "battery", "battery_charging", "carbon_monoxide", "cold",
	// "connectivity", "door", "garage_door", "gas", "glass_break", "heat",
	// "light", "lock", "moisture", "motion", "moving", "occupancy", "o…
	// +optional
	DeviceClass *string `json:"deviceClass,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Home Assistant's "entity_category" option.
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "expire_after" option.
	// +optional
	ExpireAfter *int `json:"expireAfter,omitempty"`
	// Default: false
	// +optional
	ForceUpdate *bool `json:"forceUpdate,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// For sensors that only send "on" state updates (like PIRs), this variable
	// sets a delay in seconds after which the sensor’s state will be updated
	// back to "off".
	// +optional
	OffDelay *int `json:"offDelay,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// The payload that represents the "off" state.
	// +optional
	PayloadOff *string `json:"payloadOff,omitempty"`
	// The payload that represents the "on" state.
	// +optional
	PayloadOn *string `json:"payloadOn,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *BinarySensorConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.DeviceClass != nil {
		out["device_class"] = *c.DeviceClass
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if c.ExpireAfter != nil {
		out["expire_after"] = *c.ExpireAfter
	}
	if c.ForceUpdate != nil {
		out["force_update"] = *c.ForceUpdate
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.OffDelay != nil {
		out["off_delay"] = *c.OffDelay
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadOff != nil {
		out["payload_off"] = *c.PayloadOff
	}
	if c.PayloadOn != nil {
		out["payload_on"] = *c.PayloadOn
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// ButtonConfig is the Home Assistant MQTT configuration of a button entity.
type ButtonConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to command_topic.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// Entity.Press publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Allowed: "identify", "restart", "update".
	// +optional
	DeviceClass *string `json:"deviceClass,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// The payload to send when the button is triggered.
	// +optional
	PayloadPress *string `json:"payloadPress,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *ButtonConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.DeviceClass != nil {
		out["device_class"] = *c.DeviceClass
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadPress != nil {
		out["payload_press"] = *c.PayloadPress
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// CameraConfig is the Home Assistant MQTT configuration of a camera entity.
type CameraConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Select the encoding of the received image data.
	// +optional
	ImageEncoding *string `json:"imageEncoding,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// NewDevice defaults it to <base>/image.
	// +optional
	Topic *string `json:"topic,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *CameraConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.ImageEncoding != nil {
		out["image_encoding"] = *c.ImageEncoding
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Topic != nil {
		out["topic"] = *c.Topic
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// ClimateConfig is the Home Assistant MQTT configuration of a climate entity.
type ClimateConfig struct {
	// Only Home Assistant renders templates: with it set, Entity skips
	// action_topic when reading state.
	// +optional
	ActionTemplate *string `json:"actionTemplate,omitempty"`
	// Over MQTT, Entity reads the "hvac_action" attribute from it.
	// +optional
	ActionTopic *string `json:"actionTopic,omitempty"`
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// current_humidity_topic when reading state.
	// +optional
	CurrentHumidityTemplate *string `json:"currentHumidityTemplate,omitempty"`
	// Over MQTT, Entity reads the "current_humidity" attribute from it.
	// +optional
	CurrentHumidityTopic *string `json:"currentHumidityTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// current_temperature_topic when reading state.
	// +optional
	CurrentTemperatureTemplate *string `json:"currentTemperatureTemplate,omitempty"`
	// Over MQTT, Entity reads the "current_temperature" attribute from it.
	// +optional
	CurrentTemperatureTopic *string `json:"currentTemperatureTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to fan_mode_command_topic.
	// +optional
	FanModeCommandTemplate *string `json:"fanModeCommandTemplate,omitempty"`
	// Entity.SetFanMode publishes to it.
	// +optional
	FanModeCommandTopic *string `json:"fanModeCommandTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// fan_mode_state_topic when reading state.
	// +optional
	FanModeStateTemplate *string `json:"fanModeStateTemplate,omitempty"`
	// Over MQTT, Entity reads the "fan_mode" attribute from it.
	// +optional
	FanModeStateTopic *string `json:"fanModeStateTopic,omitempty"`
	// List of fan modes this climate is capable of running at.
	// +optional
	FanModes []string `json:"fanModes,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// The device initializes with this target temperature.
	// +optional
	Initial *float64 `json:"initial,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// The maximum target humidity that can be set.
	// +optional
	MaxHumidity *float64 `json:"maxHumidity,omitempty"`
	// The maximum target temperature that can be set.
	// +optional
	MaxTemp *float64 `json:"maxTemp,omitempty"`
	// The minimum target humidity that can be set.
	// +optional
	MinHumidity *float64 `json:"minHumidity,omitempty"`
	// The minimum target temperature that can be set.
	// +optional
	MinTemp *float64 `json:"minTemp,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to mode_command_topic.
	// +optional
	ModeCommandTemplate *string `json:"modeCommandTemplate,omitempty"`
	// Entity.SetHVACMode publishes to it.
	// +optional
	ModeCommandTopic *string `json:"modeCommandTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// mode_state_topic when reading state.
	// +optional
	ModeStateTemplate *string `json:"modeStateTemplate,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	ModeStateTopic *string `json:"modeStateTopic,omitempty"`
	// Allowed: "off", "heat", "cool", "heat_cool", "auto", "dry", "fan_only".
	// +optional
	Modes []string `json:"modes,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// The payload that represents the "off" state.
	// +optional
	PayloadOff *string `json:"payloadOff,omitempty"`
	// The payload that represents the "on" state.
	// +optional
	PayloadOn *string `json:"payloadOn,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to power_command_topic.
	// +optional
	PowerCommandTemplate *string `json:"powerCommandTemplate,omitempty"`
	// Entity.TurnOff publishes to it.
	// +optional
	PowerCommandTopic *string `json:"powerCommandTopic,omitempty"`
	// The precision in degrees the thermostat is working at.
	// +optional
	Precision *float64 `json:"precision,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to preset_mode_command_topic.
	// +optional
	PresetModeCommandTemplate *string `json:"presetModeCommandTemplate,omitempty"`
	// Entity.SetPresetMode publishes to it.
	// +optional
	PresetModeCommandTopic *string `json:"presetModeCommandTopic,omitempty"`
	// Over MQTT, Entity reads the "preset_mode" attribute from it.
	// +optional
	PresetModeStateTopic *string `json:"presetModeStateTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// preset_mode_state_topic when reading state.
	// +optional
	PresetModeValueTemplate *string `json:"presetModeValueTemplate,omitempty"`
	// Over MQTT, Entity reports it as the "preset_modes" attribute.
	// +optional
	PresetModes []string `json:"presetModes,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to swing_horizontal_mode_command_topic.
	// +optional
	SwingHorizontalModeCommandTemplate *string `json:"swingHorizontalModeCommandTemplate,omitempty"`
	// Entity.SetSwingHorizontalMode publishes to it.
	// +optional
	SwingHorizontalModeCommandTopic *string `json:"swingHorizontalModeCommandTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// swing_horizontal_mode_state_topic when reading state.
	// +optional
	SwingHorizontalModeStateTemplate *string `json:"swingHorizontalModeStateTemplate,omitempty"`
	// Over MQTT, Entity reads the "swing_horizontal_mode" attribute from it.
	// +optional
	SwingHorizontalModeStateTopic *string `json:"swingHorizontalModeStateTopic,omitempty"`
	// List of horizontal swing modes this climate is capable of running at.
	// +optional
	SwingHorizontalModes []string `json:"swingHorizontalModes,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to swing_mode_command_topic.
	// +optional
	SwingModeCommandTemplate *string `json:"swingModeCommandTemplate,omitempty"`
	// Entity.SetSwingMode publishes to it.
	// +optional
	SwingModeCommandTopic *string `json:"swingModeCommandTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// swing_mode_state_topic when reading state.
	// +optional
	SwingModeStateTemplate *string `json:"swingModeStateTemplate,omitempty"`
	// Over MQTT, Entity reads the "swing_mode" attribute from it.
	// +optional
	SwingModeStateTopic *string `json:"swingModeStateTopic,omitempty"`
	// List of swing modes this climate is capable of running at.
	// +optional
	SwingModes []string `json:"swingModes,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to target_humidity_command_topic.
	// +optional
	TargetHumidityCommandTemplate *string `json:"targetHumidityCommandTemplate,omitempty"`
	// Entity.SetHumidity publishes to it.
	// +optional
	TargetHumidityCommandTopic *string `json:"targetHumidityCommandTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// target_humidity_state_topic when reading state.
	// +optional
	TargetHumidityStateTemplate *string `json:"targetHumidityStateTemplate,omitempty"`
	// Over MQTT, Entity reads the "humidity" attribute from it.
	// +optional
	TargetHumidityStateTopic *string `json:"targetHumidityStateTopic,omitempty"`
	// The target temperature step in degrees Celsius or Fahrenheit.
	// +optional
	TempStep *float64 `json:"tempStep,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to temperature_command_topic.
	// +optional
	TemperatureCommandTemplate *string `json:"temperatureCommandTemplate,omitempty"`
	// Entity.SetTemperature publishes to it.
	// +optional
	TemperatureCommandTopic *string `json:"temperatureCommandTopic,omitempty"`
	// Home Assistant's "temperature_high_command_template" option.
	// +optional
	TemperatureHighCommandTemplate *string `json:"temperatureHighCommandTemplate,omitempty"`
	// Entity.SetTemperatureRange publishes to it.
	// +optional
	TemperatureHighCommandTopic *string `json:"temperatureHighCommandTopic,omitempty"`
	// Home Assistant's "temperature_high_state_template" option.
	// +optional
	TemperatureHighStateTemplate *string `json:"temperatureHighStateTemplate,omitempty"`
	// The library does not use it: it reports a value only a setter with several
	// parameters sets, which is not decoded yet.
	// +optional
	TemperatureHighStateTopic *string `json:"temperatureHighStateTopic,omitempty"`
	// Home Assistant's "temperature_low_command_template" option.
	// +optional
	TemperatureLowCommandTemplate *string `json:"temperatureLowCommandTemplate,omitempty"`
	// Entity.SetTemperatureRange publishes to it.
	// +optional
	TemperatureLowCommandTopic *string `json:"temperatureLowCommandTopic,omitempty"`
	// Home Assistant's "temperature_low_state_template" option.
	// +optional
	TemperatureLowStateTemplate *string `json:"temperatureLowStateTemplate,omitempty"`
	// The library does not use it: it reports a value only a setter with several
	// parameters sets, which is not decoded yet.
	// +optional
	TemperatureLowStateTopic *string `json:"temperatureLowStateTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// temperature_state_topic when reading state.
	// +optional
	TemperatureStateTemplate *string `json:"temperatureStateTemplate,omitempty"`
	// Over MQTT, Entity reads the "temperature" attribute from it.
	// +optional
	TemperatureStateTopic *string `json:"temperatureStateTopic,omitempty"`
	// This determines the native unit of measurement the MQTT device works with.
	// +optional
	TemperatureUnit *string `json:"temperatureUnit,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// It applies to every state topic without a template of its own; Entity
	// skips those topics when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *ClimateConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if c.ActionTemplate != nil {
		out["action_template"] = *c.ActionTemplate
	}
	if c.ActionTopic != nil {
		out["action_topic"] = *c.ActionTopic
	}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CurrentHumidityTemplate != nil {
		out["current_humidity_template"] = *c.CurrentHumidityTemplate
	}
	if c.CurrentHumidityTopic != nil {
		out["current_humidity_topic"] = *c.CurrentHumidityTopic
	}
	if c.CurrentTemperatureTemplate != nil {
		out["current_temperature_template"] = *c.CurrentTemperatureTemplate
	}
	if c.CurrentTemperatureTopic != nil {
		out["current_temperature_topic"] = *c.CurrentTemperatureTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if c.FanModeCommandTemplate != nil {
		out["fan_mode_command_template"] = *c.FanModeCommandTemplate
	}
	if c.FanModeCommandTopic != nil {
		out["fan_mode_command_topic"] = *c.FanModeCommandTopic
	}
	if c.FanModeStateTemplate != nil {
		out["fan_mode_state_template"] = *c.FanModeStateTemplate
	}
	if c.FanModeStateTopic != nil {
		out["fan_mode_state_topic"] = *c.FanModeStateTopic
	}
	if len(c.FanModes) > 0 {
		out["fan_modes"] = c.FanModes
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.Initial != nil {
		out["initial"] = *c.Initial
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.MaxHumidity != nil {
		out["max_humidity"] = *c.MaxHumidity
	}
	if c.MaxTemp != nil {
		out["max_temp"] = *c.MaxTemp
	}
	if c.MinHumidity != nil {
		out["min_humidity"] = *c.MinHumidity
	}
	if c.MinTemp != nil {
		out["min_temp"] = *c.MinTemp
	}
	if c.ModeCommandTemplate != nil {
		out["mode_command_template"] = *c.ModeCommandTemplate
	}
	if c.ModeCommandTopic != nil {
		out["mode_command_topic"] = *c.ModeCommandTopic
	}
	if c.ModeStateTemplate != nil {
		out["mode_state_template"] = *c.ModeStateTemplate
	}
	if c.ModeStateTopic != nil {
		out["mode_state_topic"] = *c.ModeStateTopic
	}
	if len(c.Modes) > 0 {
		out["modes"] = c.Modes
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadOff != nil {
		out["payload_off"] = *c.PayloadOff
	}
	if c.PayloadOn != nil {
		out["payload_on"] = *c.PayloadOn
	}
	if c.PowerCommandTemplate != nil {
		out["power_command_template"] = *c.PowerCommandTemplate
	}
	if c.PowerCommandTopic != nil {
		out["power_command_topic"] = *c.PowerCommandTopic
	}
	if c.Precision != nil {
		out["precision"] = *c.Precision
	}
	if c.PresetModeCommandTemplate != nil {
		out["preset_mode_command_template"] = *c.PresetModeCommandTemplate
	}
	if c.PresetModeCommandTopic != nil {
		out["preset_mode_command_topic"] = *c.PresetModeCommandTopic
	}
	if c.PresetModeStateTopic != nil {
		out["preset_mode_state_topic"] = *c.PresetModeStateTopic
	}
	if c.PresetModeValueTemplate != nil {
		out["preset_mode_value_template"] = *c.PresetModeValueTemplate
	}
	if len(c.PresetModes) > 0 {
		out["preset_modes"] = c.PresetModes
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.SwingHorizontalModeCommandTemplate != nil {
		out["swing_horizontal_mode_command_template"] = *c.SwingHorizontalModeCommandTemplate
	}
	if c.SwingHorizontalModeCommandTopic != nil {
		out["swing_horizontal_mode_command_topic"] = *c.SwingHorizontalModeCommandTopic
	}
	if c.SwingHorizontalModeStateTemplate != nil {
		out["swing_horizontal_mode_state_template"] = *c.SwingHorizontalModeStateTemplate
	}
	if c.SwingHorizontalModeStateTopic != nil {
		out["swing_horizontal_mode_state_topic"] = *c.SwingHorizontalModeStateTopic
	}
	if len(c.SwingHorizontalModes) > 0 {
		out["swing_horizontal_modes"] = c.SwingHorizontalModes
	}
	if c.SwingModeCommandTemplate != nil {
		out["swing_mode_command_template"] = *c.SwingModeCommandTemplate
	}
	if c.SwingModeCommandTopic != nil {
		out["swing_mode_command_topic"] = *c.SwingModeCommandTopic
	}
	if c.SwingModeStateTemplate != nil {
		out["swing_mode_state_template"] = *c.SwingModeStateTemplate
	}
	if c.SwingModeStateTopic != nil {
		out["swing_mode_state_topic"] = *c.SwingModeStateTopic
	}
	if len(c.SwingModes) > 0 {
		out["swing_modes"] = c.SwingModes
	}
	if c.TargetHumidityCommandTemplate != nil {
		out["target_humidity_command_template"] = *c.TargetHumidityCommandTemplate
	}
	if c.TargetHumidityCommandTopic != nil {
		out["target_humidity_command_topic"] = *c.TargetHumidityCommandTopic
	}
	if c.TargetHumidityStateTemplate != nil {
		out["target_humidity_state_template"] = *c.TargetHumidityStateTemplate
	}
	if c.TargetHumidityStateTopic != nil {
		out["target_humidity_state_topic"] = *c.TargetHumidityStateTopic
	}
	if c.TempStep != nil {
		out["temp_step"] = *c.TempStep
	}
	if c.TemperatureCommandTemplate != nil {
		out["temperature_command_template"] = *c.TemperatureCommandTemplate
	}
	if c.TemperatureCommandTopic != nil {
		out["temperature_command_topic"] = *c.TemperatureCommandTopic
	}
	if c.TemperatureHighCommandTemplate != nil {
		out["temperature_high_command_template"] = *c.TemperatureHighCommandTemplate
	}
	if c.TemperatureHighCommandTopic != nil {
		out["temperature_high_command_topic"] = *c.TemperatureHighCommandTopic
	}
	if c.TemperatureHighStateTemplate != nil {
		out["temperature_high_state_template"] = *c.TemperatureHighStateTemplate
	}
	if c.TemperatureHighStateTopic != nil {
		out["temperature_high_state_topic"] = *c.TemperatureHighStateTopic
	}
	if c.TemperatureLowCommandTemplate != nil {
		out["temperature_low_command_template"] = *c.TemperatureLowCommandTemplate
	}
	if c.TemperatureLowCommandTopic != nil {
		out["temperature_low_command_topic"] = *c.TemperatureLowCommandTopic
	}
	if c.TemperatureLowStateTemplate != nil {
		out["temperature_low_state_template"] = *c.TemperatureLowStateTemplate
	}
	if c.TemperatureLowStateTopic != nil {
		out["temperature_low_state_topic"] = *c.TemperatureLowStateTopic
	}
	if c.TemperatureStateTemplate != nil {
		out["temperature_state_template"] = *c.TemperatureStateTemplate
	}
	if c.TemperatureStateTopic != nil {
		out["temperature_state_topic"] = *c.TemperatureStateTopic
	}
	if c.TemperatureUnit != nil {
		out["temperature_unit"] = *c.TemperatureUnit
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// CoverConfig is the Home Assistant MQTT configuration of a cover entity.
type CoverConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Allowed: 0, 100. Over MQTT, Entity reports it as the
	// "closed_tilt_positions" attribute.
	// +optional
	ClosedTiltPositions []int `json:"closedTiltPositions,omitempty"`
	// Entity.CloseCover publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Allowed: "awning", "blind", "curtain", "damper", "door", "garage", "gate",
	// "shade", "shutter", "window".
	// +optional
	DeviceClass *string `json:"deviceClass,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Over MQTT, Entity reports it as the "open_tilt_position" attribute.
	// +optional
	OpenTiltPosition *int `json:"openTiltPosition,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload sent when a "close" command is issued.
	// +optional
	PayloadClose *string `json:"payloadClose,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Entity.OpenCover publishes it.
	// +optional
	PayloadOpen *string `json:"payloadOpen,omitempty"`
	// Entity.StopCover publishes it.
	// +optional
	PayloadStop *string `json:"payloadStop,omitempty"`
	// The payload sent when a "stop tilt" command is issued.
	// +optional
	PayloadStopTilt *string `json:"payloadStopTilt,omitempty"`
	// Default: 0
	// +optional
	PositionClosed *int `json:"positionClosed,omitempty"`
	// Default: 100
	// +optional
	PositionOpen *int `json:"positionOpen,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// position_topic when reading state.
	// +optional
	PositionTemplate *string `json:"positionTemplate,omitempty"`
	// Over MQTT, Entity reads the "current_position" attribute from it.
	// +optional
	PositionTopic *string `json:"positionTopic,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to set_position_topic.
	// +optional
	SetPositionTemplate *string `json:"setPositionTemplate,omitempty"`
	// Entity.SetPosition publishes to it.
	// +optional
	SetPositionTopic *string `json:"setPositionTopic,omitempty"`
	// The payload received at the state topic that represents the "closed"
	// state.
	// +optional
	StateClosed *string `json:"stateClosed,omitempty"`
	// The payload received at the state topic that represents the "closing"
	// state.
	// +optional
	StateClosing *string `json:"stateClosing,omitempty"`
	// The payload received at the state topic that represents the "open" state.
	// +optional
	StateOpen *string `json:"stateOpen,omitempty"`
	// The payload received at the state topic that represents the "opening"
	// state.
	// +optional
	StateOpening *string `json:"stateOpening,omitempty"`
	// The payload received at the state topic that represents the "stopped"
	// state (for covers that do not report "open"/"closed" state).
	// +optional
	StateStopped *string `json:"stateStopped,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// The value that will be sent to the "tilt command topic" when the cover
	// tilt is closed.
	// +optional
	TiltClosedValue *int `json:"tiltClosedValue,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to tilt_command_topic.
	// +optional
	TiltCommandTemplate *string `json:"tiltCommandTemplate,omitempty"`
	// Entity.SetTiltPosition publishes to it.
	// +optional
	TiltCommandTopic *string `json:"tiltCommandTopic,omitempty"`
	// Over MQTT, Entity reports it as the "tilt_end_angle" attribute.
	// +optional
	TiltEndAngle *int `json:"tiltEndAngle,omitempty"`
	// The maximum tilt value.
	// +optional
	TiltMax *int `json:"tiltMax,omitempty"`
	// The minimum tilt value.
	// +optional
	TiltMin *int `json:"tiltMin,omitempty"`
	// The value that will be sent to the "tilt command topic" when the cover
	// tilt is opened.
	// +optional
	TiltOpenedValue *int `json:"tiltOpenedValue,omitempty"`
	// Default: false
	// +optional
	TiltOptimistic *bool `json:"tiltOptimistic,omitempty"`
	// Over MQTT, Entity reports it as the "tilt_start_angle" attribute.
	// +optional
	TiltStartAngle *int `json:"tiltStartAngle,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// tilt_status_topic when reading state.
	// +optional
	TiltStatusTemplate *string `json:"tiltStatusTemplate,omitempty"`
	// Over MQTT, Entity reads the "current_tilt_position" attribute from it.
	// +optional
	TiltStatusTopic *string `json:"tiltStatusTopic,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *CoverConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if len(c.ClosedTiltPositions) > 0 {
		out["closed_tilt_positions"] = c.ClosedTiltPositions
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.DeviceClass != nil {
		out["device_class"] = *c.DeviceClass
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.OpenTiltPosition != nil {
		out["open_tilt_position"] = *c.OpenTiltPosition
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadClose != nil {
		out["payload_close"] = *c.PayloadClose
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadOpen != nil {
		out["payload_open"] = *c.PayloadOpen
	}
	if c.PayloadStop != nil {
		out["payload_stop"] = *c.PayloadStop
	}
	if c.PayloadStopTilt != nil {
		out["payload_stop_tilt"] = *c.PayloadStopTilt
	}
	if c.PositionClosed != nil {
		out["position_closed"] = *c.PositionClosed
	}
	if c.PositionOpen != nil {
		out["position_open"] = *c.PositionOpen
	}
	if c.PositionTemplate != nil {
		out["position_template"] = *c.PositionTemplate
	}
	if c.PositionTopic != nil {
		out["position_topic"] = *c.PositionTopic
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.SetPositionTemplate != nil {
		out["set_position_template"] = *c.SetPositionTemplate
	}
	if c.SetPositionTopic != nil {
		out["set_position_topic"] = *c.SetPositionTopic
	}
	if c.StateClosed != nil {
		out["state_closed"] = *c.StateClosed
	}
	if c.StateClosing != nil {
		out["state_closing"] = *c.StateClosing
	}
	if c.StateOpen != nil {
		out["state_open"] = *c.StateOpen
	}
	if c.StateOpening != nil {
		out["state_opening"] = *c.StateOpening
	}
	if c.StateStopped != nil {
		out["state_stopped"] = *c.StateStopped
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.TiltClosedValue != nil {
		out["tilt_closed_value"] = *c.TiltClosedValue
	}
	if c.TiltCommandTemplate != nil {
		out["tilt_command_template"] = *c.TiltCommandTemplate
	}
	if c.TiltCommandTopic != nil {
		out["tilt_command_topic"] = *c.TiltCommandTopic
	}
	if c.TiltEndAngle != nil {
		out["tilt_end_angle"] = *c.TiltEndAngle
	}
	if c.TiltMax != nil {
		out["tilt_max"] = *c.TiltMax
	}
	if c.TiltMin != nil {
		out["tilt_min"] = *c.TiltMin
	}
	if c.TiltOpenedValue != nil {
		out["tilt_opened_value"] = *c.TiltOpenedValue
	}
	if c.TiltOptimistic != nil {
		out["tilt_optimistic"] = *c.TiltOptimistic
	}
	if c.TiltStartAngle != nil {
		out["tilt_start_angle"] = *c.TiltStartAngle
	}
	if c.TiltStatusTemplate != nil {
		out["tilt_status_template"] = *c.TiltStatusTemplate
	}
	if c.TiltStatusTopic != nil {
		out["tilt_status_topic"] = *c.TiltStatusTopic
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// DateConfig is the Home Assistant MQTT configuration of a date entity.
type DateConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to command_topic.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// Entity.SetValue publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *DateConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// DatetimeConfig is the Home Assistant MQTT configuration of a datetime entity.
type DatetimeConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to command_topic.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// Entity.SetValue publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Home Assistant's "timezone" option.
	// +optional
	Timezone *string `json:"timezone,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *DatetimeConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.Timezone != nil {
		out["timezone"] = *c.Timezone
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// DeviceTrackerConfig is the Home Assistant MQTT configuration of a device_tracker entity.
type DeviceTrackerConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// Default: "home"
	// +optional
	PayloadHome *string `json:"payloadHome,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Default: "not_home"
	// +optional
	PayloadNotHome *string `json:"payloadNotHome,omitempty"`
	// Default: "None"
	// +optional
	PayloadReset *string `json:"payloadReset,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Allowed: "gps", "router", "bluetooth", "bluetooth_le".
	// +optional
	SourceType *string `json:"sourceType,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *DeviceTrackerConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadHome != nil {
		out["payload_home"] = *c.PayloadHome
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadNotHome != nil {
		out["payload_not_home"] = *c.PayloadNotHome
	}
	if c.PayloadReset != nil {
		out["payload_reset"] = *c.PayloadReset
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.SourceType != nil {
		out["source_type"] = *c.SourceType
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// DeviceTriggerConfig is the Home Assistant MQTT configuration of a device_trigger entity.
type DeviceTriggerConfig struct {
	// Home Assistant's "automation_type" option.
	// +optional
	AutomationType *string `json:"automationType,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "payload" option.
	// +optional
	Payload *string `json:"payload,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Home Assistant's "subtype" option.
	// +optional
	Subtype *string `json:"subtype,omitempty"`
	// Home Assistant's "topic" option.
	// +optional
	Topic *string `json:"topic,omitempty"`
	// Home Assistant's "type" option.
	// +optional
	Type *string `json:"type,omitempty"`
	// Home Assistant's "value_template" option.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *DeviceTriggerConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if c.AutomationType != nil {
		out["automation_type"] = *c.AutomationType
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Payload != nil {
		out["payload"] = *c.Payload
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Subtype != nil {
		out["subtype"] = *c.Subtype
	}
	if c.Topic != nil {
		out["topic"] = *c.Topic
	}
	if c.Type != nil {
		out["type"] = *c.Type
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	return out
}

// EventConfig is the Home Assistant MQTT configuration of a event entity.
type EventConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Allowed: "doorbell", "button", "motion".
	// +optional
	DeviceClass *string `json:"deviceClass,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Over MQTT, Entity reports it as the "event_types" attribute.
	// +optional
	EventTypes []string `json:"eventTypes,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *EventConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.DeviceClass != nil {
		out["device_class"] = *c.DeviceClass
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.EventTypes) > 0 {
		out["event_types"] = c.EventTypes
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// FanConfig is the Home Assistant MQTT configuration of a fan entity.
type FanConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to command_topic.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// Entity.TurnOff publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to direction_command_topic.
	// +optional
	DirectionCommandTemplate *string `json:"directionCommandTemplate,omitempty"`
	// Entity.SetDirection publishes to it.
	// +optional
	DirectionCommandTopic *string `json:"directionCommandTopic,omitempty"`
	// Over MQTT, Entity reads the "direction" attribute from it.
	// +optional
	DirectionStateTopic *string `json:"directionStateTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// direction_state_topic when reading state.
	// +optional
	DirectionValueTemplate *string `json:"directionValueTemplate,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// Home Assistant's "oscillation_command_template" option.
	// +optional
	OscillationCommandTemplate *string `json:"oscillationCommandTemplate,omitempty"`
	// The library does not use it: a boolean over payloads the config chooses,
	// which no setter can pick between.
	// +optional
	OscillationCommandTopic *string `json:"oscillationCommandTopic,omitempty"`
	// Over MQTT, Entity watches it but does not decode its payload.
	// +optional
	OscillationStateTopic *string `json:"oscillationStateTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// oscillation_state_topic when reading state.
	// +optional
	OscillationValueTemplate *string `json:"oscillationValueTemplate,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// The payload that represents the "off" state.
	// +optional
	PayloadOff *string `json:"payloadOff,omitempty"`
	// The payload that represents the "on" state.
	// +optional
	PayloadOn *string `json:"payloadOn,omitempty"`
	// The payload that represents the oscillation "off" state.
	// +optional
	PayloadOscillationOff *string `json:"payloadOscillationOff,omitempty"`
	// The payload that represents the oscillation "on" state.
	// +optional
	PayloadOscillationOn *string `json:"payloadOscillationOn,omitempty"`
	// A special payload that resets the fan speed percentage state attribute to
	// unknown when received at the percentage state topic.
	// +optional
	PayloadResetPercentage *string `json:"payloadResetPercentage,omitempty"`
	// A special payload that resets the fan preset mode state attribute to
	// unknown when received at the preset mode state topic.
	// +optional
	PayloadResetPresetMode *string `json:"payloadResetPresetMode,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to percentage_command_topic.
	// +optional
	PercentageCommandTemplate *string `json:"percentageCommandTemplate,omitempty"`
	// Entity.SetPercentage publishes to it.
	// +optional
	PercentageCommandTopic *string `json:"percentageCommandTopic,omitempty"`
	// Over MQTT, Entity reads the "percentage" attribute from it.
	// +optional
	PercentageStateTopic *string `json:"percentageStateTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// percentage_state_topic when reading state.
	// +optional
	PercentageValueTemplate *string `json:"percentageValueTemplate,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to preset_mode_command_topic.
	// +optional
	PresetModeCommandTemplate *string `json:"presetModeCommandTemplate,omitempty"`
	// Entity.SetPresetMode publishes to it.
	// +optional
	PresetModeCommandTopic *string `json:"presetModeCommandTopic,omitempty"`
	// Over MQTT, Entity reads the "preset_mode" attribute from it.
	// +optional
	PresetModeStateTopic *string `json:"presetModeStateTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// preset_mode_state_topic when reading state.
	// +optional
	PresetModeValueTemplate *string `json:"presetModeValueTemplate,omitempty"`
	// Over MQTT, Entity reports it as the "preset_modes" attribute.
	// +optional
	PresetModes []string `json:"presetModes,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// The maximum of numeric output range (representing 100 %).
	// +optional
	SpeedRangeMax *int `json:"speedRangeMax,omitempty"`
	// The minimum of numeric output range (off not included, so speed_range_min
	// - 1 represents 0 %).
	// +optional
	SpeedRangeMin *int `json:"speedRangeMin,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	StateValueTemplate *string `json:"stateValueTemplate,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *FanConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.DirectionCommandTemplate != nil {
		out["direction_command_template"] = *c.DirectionCommandTemplate
	}
	if c.DirectionCommandTopic != nil {
		out["direction_command_topic"] = *c.DirectionCommandTopic
	}
	if c.DirectionStateTopic != nil {
		out["direction_state_topic"] = *c.DirectionStateTopic
	}
	if c.DirectionValueTemplate != nil {
		out["direction_value_template"] = *c.DirectionValueTemplate
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.OscillationCommandTemplate != nil {
		out["oscillation_command_template"] = *c.OscillationCommandTemplate
	}
	if c.OscillationCommandTopic != nil {
		out["oscillation_command_topic"] = *c.OscillationCommandTopic
	}
	if c.OscillationStateTopic != nil {
		out["oscillation_state_topic"] = *c.OscillationStateTopic
	}
	if c.OscillationValueTemplate != nil {
		out["oscillation_value_template"] = *c.OscillationValueTemplate
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadOff != nil {
		out["payload_off"] = *c.PayloadOff
	}
	if c.PayloadOn != nil {
		out["payload_on"] = *c.PayloadOn
	}
	if c.PayloadOscillationOff != nil {
		out["payload_oscillation_off"] = *c.PayloadOscillationOff
	}
	if c.PayloadOscillationOn != nil {
		out["payload_oscillation_on"] = *c.PayloadOscillationOn
	}
	if c.PayloadResetPercentage != nil {
		out["payload_reset_percentage"] = *c.PayloadResetPercentage
	}
	if c.PayloadResetPresetMode != nil {
		out["payload_reset_preset_mode"] = *c.PayloadResetPresetMode
	}
	if c.PercentageCommandTemplate != nil {
		out["percentage_command_template"] = *c.PercentageCommandTemplate
	}
	if c.PercentageCommandTopic != nil {
		out["percentage_command_topic"] = *c.PercentageCommandTopic
	}
	if c.PercentageStateTopic != nil {
		out["percentage_state_topic"] = *c.PercentageStateTopic
	}
	if c.PercentageValueTemplate != nil {
		out["percentage_value_template"] = *c.PercentageValueTemplate
	}
	if c.PresetModeCommandTemplate != nil {
		out["preset_mode_command_template"] = *c.PresetModeCommandTemplate
	}
	if c.PresetModeCommandTopic != nil {
		out["preset_mode_command_topic"] = *c.PresetModeCommandTopic
	}
	if c.PresetModeStateTopic != nil {
		out["preset_mode_state_topic"] = *c.PresetModeStateTopic
	}
	if c.PresetModeValueTemplate != nil {
		out["preset_mode_value_template"] = *c.PresetModeValueTemplate
	}
	if len(c.PresetModes) > 0 {
		out["preset_modes"] = c.PresetModes
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.SpeedRangeMax != nil {
		out["speed_range_max"] = *c.SpeedRangeMax
	}
	if c.SpeedRangeMin != nil {
		out["speed_range_min"] = *c.SpeedRangeMin
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.StateValueTemplate != nil {
		out["state_value_template"] = *c.StateValueTemplate
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// HumidifierConfig is the Home Assistant MQTT configuration of a humidifier entity.
type HumidifierConfig struct {
	// Only Home Assistant renders templates: with it set, Entity skips
	// action_topic when reading state.
	// +optional
	ActionTemplate *string `json:"actionTemplate,omitempty"`
	// Over MQTT, Entity reads the "action" attribute from it.
	// +optional
	ActionTopic *string `json:"actionTopic,omitempty"`
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to command_topic.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// Entity.TurnOff publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// current_humidity_topic when reading state.
	// +optional
	CurrentHumidityTemplate *string `json:"currentHumidityTemplate,omitempty"`
	// Over MQTT, Entity reads the "current_humidity" attribute from it.
	// +optional
	CurrentHumidityTopic *string `json:"currentHumidityTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Allowed: "humidifier", "dehumidifier", null.
	// +optional
	DeviceClass *string `json:"deviceClass,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// The maximum target humidity that can be set.
	// +optional
	MaxHumidity *float64 `json:"maxHumidity,omitempty"`
	// The minimum target humidity that can be set.
	// +optional
	MinHumidity *float64 `json:"minHumidity,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to mode_command_topic.
	// +optional
	ModeCommandTemplate *string `json:"modeCommandTemplate,omitempty"`
	// Entity.SetMode publishes to it.
	// +optional
	ModeCommandTopic *string `json:"modeCommandTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// mode_state_topic when reading state.
	// +optional
	ModeStateTemplate *string `json:"modeStateTemplate,omitempty"`
	// Over MQTT, Entity reads the "mode" attribute from it.
	// +optional
	ModeStateTopic *string `json:"modeStateTopic,omitempty"`
	// Over MQTT, Entity reports it as the "available_modes" attribute.
	// +optional
	Modes []string `json:"modes,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// The payload that represents the "off" state.
	// +optional
	PayloadOff *string `json:"payloadOff,omitempty"`
	// The payload that represents the "on" state.
	// +optional
	PayloadOn *string `json:"payloadOn,omitempty"`
	// Default: "None"
	// +optional
	PayloadResetHumidity *string `json:"payloadResetHumidity,omitempty"`
	// Default: "None"
	// +optional
	PayloadResetMode *string `json:"payloadResetMode,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	StateValueTemplate *string `json:"stateValueTemplate,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to target_humidity_command_topic.
	// +optional
	TargetHumidityCommandTemplate *string `json:"targetHumidityCommandTemplate,omitempty"`
	// Entity.SetHumidity publishes to it.
	// +optional
	TargetHumidityCommandTopic *string `json:"targetHumidityCommandTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// target_humidity_state_topic when reading state.
	// +optional
	TargetHumidityStateTemplate *string `json:"targetHumidityStateTemplate,omitempty"`
	// Over MQTT, Entity reads the "humidity" attribute from it.
	// +optional
	TargetHumidityStateTopic *string `json:"targetHumidityStateTopic,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *HumidifierConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if c.ActionTemplate != nil {
		out["action_template"] = *c.ActionTemplate
	}
	if c.ActionTopic != nil {
		out["action_topic"] = *c.ActionTopic
	}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.CurrentHumidityTemplate != nil {
		out["current_humidity_template"] = *c.CurrentHumidityTemplate
	}
	if c.CurrentHumidityTopic != nil {
		out["current_humidity_topic"] = *c.CurrentHumidityTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.DeviceClass != nil {
		out["device_class"] = *c.DeviceClass
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.MaxHumidity != nil {
		out["max_humidity"] = *c.MaxHumidity
	}
	if c.MinHumidity != nil {
		out["min_humidity"] = *c.MinHumidity
	}
	if c.ModeCommandTemplate != nil {
		out["mode_command_template"] = *c.ModeCommandTemplate
	}
	if c.ModeCommandTopic != nil {
		out["mode_command_topic"] = *c.ModeCommandTopic
	}
	if c.ModeStateTemplate != nil {
		out["mode_state_template"] = *c.ModeStateTemplate
	}
	if c.ModeStateTopic != nil {
		out["mode_state_topic"] = *c.ModeStateTopic
	}
	if len(c.Modes) > 0 {
		out["modes"] = c.Modes
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadOff != nil {
		out["payload_off"] = *c.PayloadOff
	}
	if c.PayloadOn != nil {
		out["payload_on"] = *c.PayloadOn
	}
	if c.PayloadResetHumidity != nil {
		out["payload_reset_humidity"] = *c.PayloadResetHumidity
	}
	if c.PayloadResetMode != nil {
		out["payload_reset_mode"] = *c.PayloadResetMode
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.StateValueTemplate != nil {
		out["state_value_template"] = *c.StateValueTemplate
	}
	if c.TargetHumidityCommandTemplate != nil {
		out["target_humidity_command_template"] = *c.TargetHumidityCommandTemplate
	}
	if c.TargetHumidityCommandTopic != nil {
		out["target_humidity_command_topic"] = *c.TargetHumidityCommandTopic
	}
	if c.TargetHumidityStateTemplate != nil {
		out["target_humidity_state_template"] = *c.TargetHumidityStateTemplate
	}
	if c.TargetHumidityStateTopic != nil {
		out["target_humidity_state_topic"] = *c.TargetHumidityStateTopic
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// ImageConfig is the Home Assistant MQTT configuration of a image entity.
type ImageConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// The content type or the image data that is received at the image topic.
	// +optional
	ContentType *string `json:"contentType,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Select the encoding of the received image data.
	// +optional
	ImageEncoding *string `json:"imageEncoding,omitempty"`
	// The library does not use it: carries image bytes or their URL, which have
	// no state representation.
	// +optional
	ImageTopic *string `json:"imageTopic,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Home Assistant's "url_template" option.
	// +optional
	UrlTemplate *string `json:"urlTemplate,omitempty"`
	// NewDevice defaults it to <base>/url unless image_topic is set.
	// +optional
	UrlTopic *string `json:"urlTopic,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *ImageConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.ContentType != nil {
		out["content_type"] = *c.ContentType
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.ImageEncoding != nil {
		out["image_encoding"] = *c.ImageEncoding
	}
	if c.ImageTopic != nil {
		out["image_topic"] = *c.ImageTopic
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.UrlTemplate != nil {
		out["url_template"] = *c.UrlTemplate
	}
	if c.UrlTopic != nil {
		out["url_topic"] = *c.UrlTopic
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// InfraredConfig is the Home Assistant MQTT configuration of a infrared entity.
type InfraredConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Only in the emitter variant.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// Only in the emitter variant.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Only in the emitter variant.
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Allowed: "emitter", "receiver".
	// +optional
	Schema *string `json:"schema,omitempty"`
	// Only in the receiver variant.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Only in the receiver variant.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *InfraredConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.Schema != nil {
		out["schema"] = *c.Schema
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// LawnMowerConfig is the Home Assistant MQTT configuration of a lawn_mower entity.
type LawnMowerConfig struct {
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	ActivityStateTopic *string `json:"activityStateTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// activity_state_topic when reading state.
	// +optional
	ActivityValueTemplate *string `json:"activityValueTemplate,omitempty"`
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to dock_command_topic.
	// +optional
	DockCommandTemplate *string `json:"dockCommandTemplate,omitempty"`
	// Entity.Dock publishes to it.
	// +optional
	DockCommandTopic *string `json:"dockCommandTopic,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to pause_command_topic.
	// +optional
	PauseCommandTemplate *string `json:"pauseCommandTemplate,omitempty"`
	// Entity.Pause publishes to it.
	// +optional
	PauseCommandTopic *string `json:"pauseCommandTopic,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to start_mowing_command_topic.
	// +optional
	StartMowingCommandTemplate *string `json:"startMowingCommandTemplate,omitempty"`
	// Entity.StartMowing publishes to it.
	// +optional
	StartMowingCommandTopic *string `json:"startMowingCommandTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to stop_command_topic.
	// +optional
	StopCommandTemplate *string `json:"stopCommandTemplate,omitempty"`
	// Entity.Stop publishes to it.
	// +optional
	StopCommandTopic *string `json:"stopCommandTopic,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *LawnMowerConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if c.ActivityStateTopic != nil {
		out["activity_state_topic"] = *c.ActivityStateTopic
	}
	if c.ActivityValueTemplate != nil {
		out["activity_value_template"] = *c.ActivityValueTemplate
	}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.DockCommandTemplate != nil {
		out["dock_command_template"] = *c.DockCommandTemplate
	}
	if c.DockCommandTopic != nil {
		out["dock_command_topic"] = *c.DockCommandTopic
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.PauseCommandTemplate != nil {
		out["pause_command_template"] = *c.PauseCommandTemplate
	}
	if c.PauseCommandTopic != nil {
		out["pause_command_topic"] = *c.PauseCommandTopic
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.StartMowingCommandTemplate != nil {
		out["start_mowing_command_template"] = *c.StartMowingCommandTemplate
	}
	if c.StartMowingCommandTopic != nil {
		out["start_mowing_command_topic"] = *c.StartMowingCommandTopic
	}
	if c.StopCommandTemplate != nil {
		out["stop_command_template"] = *c.StopCommandTemplate
	}
	if c.StopCommandTopic != nil {
		out["stop_command_topic"] = *c.StopCommandTopic
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// LightConfig is the Home Assistant MQTT configuration of a light entity.
type LightConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Only in the template variant.
	// +optional
	BlueTemplate *string `json:"blueTemplate,omitempty"`
	// Flag that defines if light supports brightness when the RGB, RGBW, or
	// RGBWW color mode is supported.
	// +optional
	Brightness *bool `json:"brightness,omitempty"`
	// Only in the basic variant.
	// +optional
	BrightnessCommandTemplate *string `json:"brightnessCommandTemplate,omitempty"`
	// Only in the basic variant.
	// +optional
	BrightnessCommandTopic *string `json:"brightnessCommandTopic,omitempty"`
	// Defines the maximum brightness value (i.e., 100%) of the maximum
	// brightness.
	// +optional
	BrightnessScale *int `json:"brightnessScale,omitempty"`
	// Only in the basic variant.
	// +optional
	BrightnessStateTopic *string `json:"brightnessStateTopic,omitempty"`
	// Only in the template variant.
	// +optional
	BrightnessTemplate *string `json:"brightnessTemplate,omitempty"`
	// Only in the basic variant.
	// +optional
	BrightnessValueTemplate *string `json:"brightnessValueTemplate,omitempty"`
	// The MQTT topic subscribed to receive color mode updates.
	// +optional
	ColorModeStateTopic *string `json:"colorModeStateTopic,omitempty"`
	// Only in the basic variant.
	// +optional
	ColorModeValueTemplate *string `json:"colorModeValueTemplate,omitempty"`
	// Only in the basic variant.
	// +optional
	ColorTempCommandTemplate *string `json:"colorTempCommandTemplate,omitempty"`
	// Only in the basic variant.
	// +optional
	ColorTempCommandTopic *string `json:"colorTempCommandTopic,omitempty"`
	// Default: false
	// +optional
	ColorTempKelvin *bool `json:"colorTempKelvin,omitempty"`
	// Only in the basic variant.
	// +optional
	ColorTempStateTopic *string `json:"colorTempStateTopic,omitempty"`
	// Only in the template variant.
	// +optional
	ColorTempTemplate *string `json:"colorTempTemplate,omitempty"`
	// Only in the basic variant.
	// +optional
	ColorTempValueTemplate *string `json:"colorTempValueTemplate,omitempty"`
	// Only in the template variant.
	// +optional
	CommandOffTemplate *string `json:"commandOffTemplate,omitempty"`
	// Only in the template variant.
	// +optional
	CommandOnTemplate *string `json:"commandOnTemplate,omitempty"`
	// Entity.TurnOff publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Flag that defines if the light supports effects.
	// +optional
	Effect *bool `json:"effect,omitempty"`
	// Only in the basic variant.
	// +optional
	EffectCommandTemplate *string `json:"effectCommandTemplate,omitempty"`
	// Only in the basic variant.
	// +optional
	EffectCommandTopic *string `json:"effectCommandTopic,omitempty"`
	// The list of effects the light supports.
	// +optional
	EffectList []string `json:"effectList,omitempty"`
	// Only in the basic variant.
	// +optional
	EffectStateTopic *string `json:"effectStateTopic,omitempty"`
	// Only in the template variant.
	// +optional
	EffectTemplate *string `json:"effectTemplate,omitempty"`
	// Only in the basic variant.
	// +optional
	EffectValueTemplate *string `json:"effectValueTemplate,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Enable the flash feature for this light.
	// +optional
	Flash *bool `json:"flash,omitempty"`
	// The duration, in seconds, of a "long" flash.
	// +optional
	FlashTimeLong *int `json:"flashTimeLong,omitempty"`
	// The duration, in seconds, of a "short" flash.
	// +optional
	FlashTimeShort *int `json:"flashTimeShort,omitempty"`
	// Only in the template variant.
	// +optional
	GreenTemplate *string `json:"greenTemplate,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Only in the basic variant.
	// +optional
	HsCommandTemplate *string `json:"hsCommandTemplate,omitempty"`
	// Only in the basic variant.
	// +optional
	HsCommandTopic *string `json:"hsCommandTopic,omitempty"`
	// Only in the basic variant.
	// +optional
	HsStateTopic *string `json:"hsStateTopic,omitempty"`
	// Only in the basic variant.
	// +optional
	HsValueTemplate *string `json:"hsValueTemplate,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// The maximum color temperature in Kelvin.
	// +optional
	MaxKelvin *int `json:"maxKelvin,omitempty"`
	// Home Assistant's "max_mireds" option.
	// +optional
	MaxMireds *int `json:"maxMireds,omitempty"`
	// The minimum color temperature in Kelvin.
	// +optional
	MinKelvin *int `json:"minKelvin,omitempty"`
	// Home Assistant's "min_mireds" option.
	// +optional
	MinMireds *int `json:"minMireds,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Defines when the payload "on" is sent.
	// +optional
	OnCommandType *string `json:"onCommandType,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// The payload that represents the "off" state.
	// +optional
	PayloadOff *string `json:"payloadOff,omitempty"`
	// The payload that represents the "on" state.
	// +optional
	PayloadOn *string `json:"payloadOn,omitempty"`
	// Allowed: 0, 1, 2. Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Only in the template variant.
	// +optional
	RedTemplate *string `json:"redTemplate,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Only in the basic variant.
	// +optional
	RgbCommandTemplate *string `json:"rgbCommandTemplate,omitempty"`
	// Only in the basic variant.
	// +optional
	RgbCommandTopic *string `json:"rgbCommandTopic,omitempty"`
	// Only in the basic variant.
	// +optional
	RgbStateTopic *string `json:"rgbStateTopic,omitempty"`
	// Only in the basic variant.
	// +optional
	RgbValueTemplate *string `json:"rgbValueTemplate,omitempty"`
	// Only in the basic variant.
	// +optional
	RgbwCommandTemplate *string `json:"rgbwCommandTemplate,omitempty"`
	// Only in the basic variant.
	// +optional
	RgbwCommandTopic *string `json:"rgbwCommandTopic,omitempty"`
	// Only in the basic variant.
	// +optional
	RgbwStateTopic *string `json:"rgbwStateTopic,omitempty"`
	// Only in the basic variant.
	// +optional
	RgbwValueTemplate *string `json:"rgbwValueTemplate,omitempty"`
	// Only in the basic variant.
	// +optional
	RgbwwCommandTemplate *string `json:"rgbwwCommandTemplate,omitempty"`
	// Only in the basic variant.
	// +optional
	RgbwwCommandTopic *string `json:"rgbwwCommandTopic,omitempty"`
	// Only in the basic variant.
	// +optional
	RgbwwStateTopic *string `json:"rgbwwStateTopic,omitempty"`
	// Only in the basic variant.
	// +optional
	RgbwwValueTemplate *string `json:"rgbwwValueTemplate,omitempty"`
	// Allowed: "basic", "json", "template".
	// +optional
	Schema *string `json:"schema,omitempty"`
	// Only in the template variant.
	// +optional
	StateTemplate *string `json:"stateTemplate,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Only in the basic variant.
	// +optional
	StateValueTemplate *string `json:"stateValueTemplate,omitempty"`
	// Only in the json variant.
	// +optional
	SupportedColorModes []string `json:"supportedColorModes,omitempty"`
	// Enable the transition feature for this light.
	// +optional
	Transition *bool `json:"transition,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
	// Only in the basic variant.
	// +optional
	WhiteCommandTopic *string `json:"whiteCommandTopic,omitempty"`
	// Defines the maximum white level (i.e., 100%) of the maximum.
	// +optional
	WhiteScale *int `json:"whiteScale,omitempty"`
	// Only in the basic variant.
	// +optional
	XyCommandTemplate *string `json:"xyCommandTemplate,omitempty"`
	// Only in the basic variant.
	// +optional
	XyCommandTopic *string `json:"xyCommandTopic,omitempty"`
	// Only in the basic variant.
	// +optional
	XyStateTopic *string `json:"xyStateTopic,omitempty"`
	// Only in the basic variant.
	// +optional
	XyValueTemplate *string `json:"xyValueTemplate,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *LightConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.BlueTemplate != nil {
		out["blue_template"] = *c.BlueTemplate
	}
	if c.Brightness != nil {
		out["brightness"] = *c.Brightness
	}
	if c.BrightnessCommandTemplate != nil {
		out["brightness_command_template"] = *c.BrightnessCommandTemplate
	}
	if c.BrightnessCommandTopic != nil {
		out["brightness_command_topic"] = *c.BrightnessCommandTopic
	}
	if c.BrightnessScale != nil {
		out["brightness_scale"] = *c.BrightnessScale
	}
	if c.BrightnessStateTopic != nil {
		out["brightness_state_topic"] = *c.BrightnessStateTopic
	}
	if c.BrightnessTemplate != nil {
		out["brightness_template"] = *c.BrightnessTemplate
	}
	if c.BrightnessValueTemplate != nil {
		out["brightness_value_template"] = *c.BrightnessValueTemplate
	}
	if c.ColorModeStateTopic != nil {
		out["color_mode_state_topic"] = *c.ColorModeStateTopic
	}
	if c.ColorModeValueTemplate != nil {
		out["color_mode_value_template"] = *c.ColorModeValueTemplate
	}
	if c.ColorTempCommandTemplate != nil {
		out["color_temp_command_template"] = *c.ColorTempCommandTemplate
	}
	if c.ColorTempCommandTopic != nil {
		out["color_temp_command_topic"] = *c.ColorTempCommandTopic
	}
	if c.ColorTempKelvin != nil {
		out["color_temp_kelvin"] = *c.ColorTempKelvin
	}
	if c.ColorTempStateTopic != nil {
		out["color_temp_state_topic"] = *c.ColorTempStateTopic
	}
	if c.ColorTempTemplate != nil {
		out["color_temp_template"] = *c.ColorTempTemplate
	}
	if c.ColorTempValueTemplate != nil {
		out["color_temp_value_template"] = *c.ColorTempValueTemplate
	}
	if c.CommandOffTemplate != nil {
		out["command_off_template"] = *c.CommandOffTemplate
	}
	if c.CommandOnTemplate != nil {
		out["command_on_template"] = *c.CommandOnTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.Effect != nil {
		out["effect"] = *c.Effect
	}
	if c.EffectCommandTemplate != nil {
		out["effect_command_template"] = *c.EffectCommandTemplate
	}
	if c.EffectCommandTopic != nil {
		out["effect_command_topic"] = *c.EffectCommandTopic
	}
	if len(c.EffectList) > 0 {
		out["effect_list"] = c.EffectList
	}
	if c.EffectStateTopic != nil {
		out["effect_state_topic"] = *c.EffectStateTopic
	}
	if c.EffectTemplate != nil {
		out["effect_template"] = *c.EffectTemplate
	}
	if c.EffectValueTemplate != nil {
		out["effect_value_template"] = *c.EffectValueTemplate
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if c.Flash != nil {
		out["flash"] = *c.Flash
	}
	if c.FlashTimeLong != nil {
		out["flash_time_long"] = *c.FlashTimeLong
	}
	if c.FlashTimeShort != nil {
		out["flash_time_short"] = *c.FlashTimeShort
	}
	if c.GreenTemplate != nil {
		out["green_template"] = *c.GreenTemplate
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.HsCommandTemplate != nil {
		out["hs_command_template"] = *c.HsCommandTemplate
	}
	if c.HsCommandTopic != nil {
		out["hs_command_topic"] = *c.HsCommandTopic
	}
	if c.HsStateTopic != nil {
		out["hs_state_topic"] = *c.HsStateTopic
	}
	if c.HsValueTemplate != nil {
		out["hs_value_template"] = *c.HsValueTemplate
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.MaxKelvin != nil {
		out["max_kelvin"] = *c.MaxKelvin
	}
	if c.MaxMireds != nil {
		out["max_mireds"] = *c.MaxMireds
	}
	if c.MinKelvin != nil {
		out["min_kelvin"] = *c.MinKelvin
	}
	if c.MinMireds != nil {
		out["min_mireds"] = *c.MinMireds
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.OnCommandType != nil {
		out["on_command_type"] = *c.OnCommandType
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadOff != nil {
		out["payload_off"] = *c.PayloadOff
	}
	if c.PayloadOn != nil {
		out["payload_on"] = *c.PayloadOn
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.RedTemplate != nil {
		out["red_template"] = *c.RedTemplate
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.RgbCommandTemplate != nil {
		out["rgb_command_template"] = *c.RgbCommandTemplate
	}
	if c.RgbCommandTopic != nil {
		out["rgb_command_topic"] = *c.RgbCommandTopic
	}
	if c.RgbStateTopic != nil {
		out["rgb_state_topic"] = *c.RgbStateTopic
	}
	if c.RgbValueTemplate != nil {
		out["rgb_value_template"] = *c.RgbValueTemplate
	}
	if c.RgbwCommandTemplate != nil {
		out["rgbw_command_template"] = *c.RgbwCommandTemplate
	}
	if c.RgbwCommandTopic != nil {
		out["rgbw_command_topic"] = *c.RgbwCommandTopic
	}
	if c.RgbwStateTopic != nil {
		out["rgbw_state_topic"] = *c.RgbwStateTopic
	}
	if c.RgbwValueTemplate != nil {
		out["rgbw_value_template"] = *c.RgbwValueTemplate
	}
	if c.RgbwwCommandTemplate != nil {
		out["rgbww_command_template"] = *c.RgbwwCommandTemplate
	}
	if c.RgbwwCommandTopic != nil {
		out["rgbww_command_topic"] = *c.RgbwwCommandTopic
	}
	if c.RgbwwStateTopic != nil {
		out["rgbww_state_topic"] = *c.RgbwwStateTopic
	}
	if c.RgbwwValueTemplate != nil {
		out["rgbww_value_template"] = *c.RgbwwValueTemplate
	}
	if c.Schema != nil {
		out["schema"] = *c.Schema
	}
	if c.StateTemplate != nil {
		out["state_template"] = *c.StateTemplate
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.StateValueTemplate != nil {
		out["state_value_template"] = *c.StateValueTemplate
	}
	if len(c.SupportedColorModes) > 0 {
		out["supported_color_modes"] = c.SupportedColorModes
	}
	if c.Transition != nil {
		out["transition"] = *c.Transition
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	if c.WhiteCommandTopic != nil {
		out["white_command_topic"] = *c.WhiteCommandTopic
	}
	if c.WhiteScale != nil {
		out["white_scale"] = *c.WhiteScale
	}
	if c.XyCommandTemplate != nil {
		out["xy_command_template"] = *c.XyCommandTemplate
	}
	if c.XyCommandTopic != nil {
		out["xy_command_topic"] = *c.XyCommandTopic
	}
	if c.XyStateTopic != nil {
		out["xy_state_topic"] = *c.XyStateTopic
	}
	if c.XyValueTemplate != nil {
		out["xy_value_template"] = *c.XyValueTemplate
	}
	return out
}

// LockConfig is the Home Assistant MQTT configuration of a lock entity.
type LockConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Over MQTT, Entity reports it as the "code_format" attribute.
	// +optional
	CodeFormat *string `json:"codeFormat,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to command_topic.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// Entity.Lock publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload sent when a "lock" command is issued.
	// +optional
	PayloadLock *string `json:"payloadLock,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Entity.Open publishes it.
	// +optional
	PayloadOpen *string `json:"payloadOpen,omitempty"`
	// Default: "None"
	// +optional
	PayloadReset *string `json:"payloadReset,omitempty"`
	// The payload sent when an "unlock" command is issued.
	// +optional
	PayloadUnlock *string `json:"payloadUnlock,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// The payload received at the state topic that represents the "jammed"
	// state.
	// +optional
	StateJammed *string `json:"stateJammed,omitempty"`
	// The payload received at the state topic that represents the "locked"
	// state.
	// +optional
	StateLocked *string `json:"stateLocked,omitempty"`
	// The payload received at the state topic that represents the "locking"
	// state.
	// +optional
	StateLocking *string `json:"stateLocking,omitempty"`
	// The payload received at the state topic that represents the "open" state.
	// +optional
	StateOpen *string `json:"stateOpen,omitempty"`
	// The payload received at the state topic that represents the "opening"
	// state.
	// +optional
	StateOpening *string `json:"stateOpening,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// The payload received at the state topic that represents the "unlocked"
	// state.
	// +optional
	StateUnlocked *string `json:"stateUnlocked,omitempty"`
	// The payload received at the state topic that represents the "unlocking"
	// state.
	// +optional
	StateUnlocking *string `json:"stateUnlocking,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *LockConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CodeFormat != nil {
		out["code_format"] = *c.CodeFormat
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadLock != nil {
		out["payload_lock"] = *c.PayloadLock
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadOpen != nil {
		out["payload_open"] = *c.PayloadOpen
	}
	if c.PayloadReset != nil {
		out["payload_reset"] = *c.PayloadReset
	}
	if c.PayloadUnlock != nil {
		out["payload_unlock"] = *c.PayloadUnlock
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.StateJammed != nil {
		out["state_jammed"] = *c.StateJammed
	}
	if c.StateLocked != nil {
		out["state_locked"] = *c.StateLocked
	}
	if c.StateLocking != nil {
		out["state_locking"] = *c.StateLocking
	}
	if c.StateOpen != nil {
		out["state_open"] = *c.StateOpen
	}
	if c.StateOpening != nil {
		out["state_opening"] = *c.StateOpening
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.StateUnlocked != nil {
		out["state_unlocked"] = *c.StateUnlocked
	}
	if c.StateUnlocking != nil {
		out["state_unlocking"] = *c.StateUnlocking
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// NotifyConfig is the Home Assistant MQTT configuration of a notify entity.
type NotifyConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Home Assistant's "command_template" option.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// NewDevice defaults it to <base>/set.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *NotifyConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// NumberConfig is the Home Assistant MQTT configuration of a number entity.
type NumberConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to command_topic.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// Entity.SetValue publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Allowed: "absolute_humidity", "apparent_power", "aqi", "area",
	// "atmospheric_pressure", "battery", "blood_glucose_concentration",
	// "carbon_monoxide", "carbon_dioxide", "conductivity", "current", "data_r…
	// +optional
	DeviceClass *string `json:"deviceClass,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Over MQTT, Entity reports it as the "max" attribute.
	// +optional
	Max *float64 `json:"max,omitempty"`
	// Over MQTT, Entity reports it as the "min" attribute.
	// +optional
	Min *float64 `json:"min,omitempty"`
	// Allowed: "auto", "box", "slider".
	// +optional
	Mode *string `json:"mode,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Default: "None"
	// +optional
	PayloadReset *string `json:"payloadReset,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Step value. Smallest value 0.001. Over MQTT, Entity reports it as the
	// "step" attribute. Default: 1.0
	// +optional
	Step *float64 `json:"step,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Defines the unit of measurement, if any.
	// +optional
	UnitOfMeasurement *string `json:"unitOfMeasurement,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *NumberConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.DeviceClass != nil {
		out["device_class"] = *c.DeviceClass
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Max != nil {
		out["max"] = *c.Max
	}
	if c.Min != nil {
		out["min"] = *c.Min
	}
	if c.Mode != nil {
		out["mode"] = *c.Mode
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadReset != nil {
		out["payload_reset"] = *c.PayloadReset
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.Step != nil {
		out["step"] = *c.Step
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.UnitOfMeasurement != nil {
		out["unit_of_measurement"] = *c.UnitOfMeasurement
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// SceneConfig is the Home Assistant MQTT configuration of a scene entity.
type SceneConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Entity.TurnOn publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// The payload that represents the "on" state.
	// +optional
	PayloadOn *string `json:"payloadOn,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *SceneConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadOn != nil {
		out["payload_on"] = *c.PayloadOn
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// SelectConfig is the Home Assistant MQTT configuration of a select entity.
type SelectConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to command_topic.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// Entity.SetOption publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// Over MQTT, Entity reports it as the "options" attribute.
	// +optional
	Options []string `json:"options,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *SelectConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if len(c.Options) > 0 {
		out["options"] = c.Options
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// SensorConfig is the Home Assistant MQTT configuration of a sensor entity.
type SensorConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Allowed: "date", "enum", "timestamp", "uptime", "absolute_humidity",
	// "apparent_power", "aqi", "area", "atmospheric_pressure", "battery",
	// "blood_glucose_concentration", "carbon_monoxide", "carbon_dioxi…
	// +optional
	DeviceClass *string `json:"deviceClass,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Home Assistant's "entity_category" option.
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "expire_after" option.
	// +optional
	ExpireAfter *int `json:"expireAfter,omitempty"`
	// Default: false
	// +optional
	ForceUpdate *bool `json:"forceUpdate,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "last_reset_value_template" option.
	// +optional
	LastResetValueTemplate *string `json:"lastResetValueTemplate,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Over MQTT, Entity reports it as the "options" attribute.
	// +optional
	Options []string `json:"options,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Allowed: "measurement", "measurement_angle", "total", "total_increasing".
	// +optional
	StateClass *string `json:"stateClass,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Home Assistant's "suggested_display_precision" option.
	// +optional
	SuggestedDisplayPrecision *int `json:"suggestedDisplayPrecision,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Defines the unit of measurement, if any.
	// +optional
	UnitOfMeasurement *string `json:"unitOfMeasurement,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *SensorConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.DeviceClass != nil {
		out["device_class"] = *c.DeviceClass
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if c.ExpireAfter != nil {
		out["expire_after"] = *c.ExpireAfter
	}
	if c.ForceUpdate != nil {
		out["force_update"] = *c.ForceUpdate
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.LastResetValueTemplate != nil {
		out["last_reset_value_template"] = *c.LastResetValueTemplate
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if len(c.Options) > 0 {
		out["options"] = c.Options
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.StateClass != nil {
		out["state_class"] = *c.StateClass
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.SuggestedDisplayPrecision != nil {
		out["suggested_display_precision"] = *c.SuggestedDisplayPrecision
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.UnitOfMeasurement != nil {
		out["unit_of_measurement"] = *c.UnitOfMeasurement
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// SirenConfig is the Home Assistant MQTT configuration of a siren entity.
type SirenConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Home Assistant's "available_tones" option.
	// +optional
	AvailableTones []string `json:"availableTones,omitempty"`
	// Home Assistant's "command_off_template" option.
	// +optional
	CommandOffTemplate *string `json:"commandOffTemplate,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to command_topic.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// Entity.TurnOff publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// The payload that represents the "off" state.
	// +optional
	PayloadOff *string `json:"payloadOff,omitempty"`
	// The payload that represents the "on" state.
	// +optional
	PayloadOn *string `json:"payloadOn,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// The incoming payload that represents the "off" state.
	// +optional
	StateOff *string `json:"stateOff,omitempty"`
	// The incoming payload that represents the "on" state.
	// +optional
	StateOn *string `json:"stateOn,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	StateValueTemplate *string `json:"stateValueTemplate,omitempty"`
	// Default: true
	// +optional
	SupportDuration *bool `json:"supportDuration,omitempty"`
	// Default: true
	// +optional
	SupportVolumeSet *bool `json:"supportVolumeSet,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *SirenConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if len(c.AvailableTones) > 0 {
		out["available_tones"] = c.AvailableTones
	}
	if c.CommandOffTemplate != nil {
		out["command_off_template"] = *c.CommandOffTemplate
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadOff != nil {
		out["payload_off"] = *c.PayloadOff
	}
	if c.PayloadOn != nil {
		out["payload_on"] = *c.PayloadOn
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.StateOff != nil {
		out["state_off"] = *c.StateOff
	}
	if c.StateOn != nil {
		out["state_on"] = *c.StateOn
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.StateValueTemplate != nil {
		out["state_value_template"] = *c.StateValueTemplate
	}
	if c.SupportDuration != nil {
		out["support_duration"] = *c.SupportDuration
	}
	if c.SupportVolumeSet != nil {
		out["support_volume_set"] = *c.SupportVolumeSet
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// SwitchConfig is the Home Assistant MQTT configuration of a switch entity.
type SwitchConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to command_topic.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// Entity.TurnOff publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Allowed: "outlet", "switch".
	// +optional
	DeviceClass *string `json:"deviceClass,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// The payload that represents the "off" state.
	// +optional
	PayloadOff *string `json:"payloadOff,omitempty"`
	// The payload that represents the "on" state.
	// +optional
	PayloadOn *string `json:"payloadOn,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// The incoming payload that represents the "off" state.
	// +optional
	StateOff *string `json:"stateOff,omitempty"`
	// The incoming payload that represents the "on" state.
	// +optional
	StateOn *string `json:"stateOn,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *SwitchConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.DeviceClass != nil {
		out["device_class"] = *c.DeviceClass
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadOff != nil {
		out["payload_off"] = *c.PayloadOff
	}
	if c.PayloadOn != nil {
		out["payload_on"] = *c.PayloadOn
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.StateOff != nil {
		out["state_off"] = *c.StateOff
	}
	if c.StateOn != nil {
		out["state_on"] = *c.StateOn
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// TagConfig is the Home Assistant MQTT configuration of a tag entity.
type TagConfig struct {
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Home Assistant's "topic" option.
	// +optional
	Topic *string `json:"topic,omitempty"`
	// Home Assistant's "value_template" option.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *TagConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Topic != nil {
		out["topic"] = *c.Topic
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	return out
}

// TextConfig is the Home Assistant MQTT configuration of a text entity.
type TextConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to command_topic.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// Entity.SetValue publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Over MQTT, Entity reports it as the "max" attribute.
	// +optional
	Max *int `json:"max,omitempty"`
	// Over MQTT, Entity reports it as the "min" attribute.
	// +optional
	Min *int `json:"min,omitempty"`
	// Allowed: "text", "password".
	// +optional
	Mode *string `json:"mode,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// A valid regex pattern.
	// +optional
	Pattern *string `json:"pattern,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *TextConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Max != nil {
		out["max"] = *c.Max
	}
	if c.Min != nil {
		out["min"] = *c.Min
	}
	if c.Mode != nil {
		out["mode"] = *c.Mode
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.Pattern != nil {
		out["pattern"] = *c.Pattern
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// TimeConfig is the Home Assistant MQTT configuration of a time entity.
type TimeConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to command_topic.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// Entity.SetValue publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *TimeConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// UpdateConfig is the Home Assistant MQTT configuration of a update entity.
type UpdateConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Entity.Install publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Allowed: "firmware". Over MQTT, Entity reports it as the "device_class"
	// attribute.
	// +optional
	DeviceClass *string `json:"deviceClass,omitempty"`
	// Over MQTT, Entity reports it as the "display_precision" attribute.
	// +optional
	DisplayPrecision *int `json:"displayPrecision,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "latest_version_template" option.
	// +optional
	LatestVersionTemplate *string `json:"latestVersionTemplate,omitempty"`
	// The library does not use it: the latest version is reported in the state
	// document.
	// +optional
	LatestVersionTopic *string `json:"latestVersionTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// Entity.Install publishes it.
	// +optional
	PayloadInstall *string `json:"payloadInstall,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Over MQTT, Entity reports it as the "release_summary" attribute.
	// +optional
	ReleaseSummary *string `json:"releaseSummary,omitempty"`
	// Over MQTT, Entity reports it as the "release_url" attribute.
	// +optional
	ReleaseUrl *string `json:"releaseUrl,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Over MQTT, Entity reports it as the "title" attribute.
	// +optional
	Title *string `json:"title,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *UpdateConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.DeviceClass != nil {
		out["device_class"] = *c.DeviceClass
	}
	if c.DisplayPrecision != nil {
		out["display_precision"] = *c.DisplayPrecision
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.LatestVersionTemplate != nil {
		out["latest_version_template"] = *c.LatestVersionTemplate
	}
	if c.LatestVersionTopic != nil {
		out["latest_version_topic"] = *c.LatestVersionTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadInstall != nil {
		out["payload_install"] = *c.PayloadInstall
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.ReleaseSummary != nil {
		out["release_summary"] = *c.ReleaseSummary
	}
	if c.ReleaseUrl != nil {
		out["release_url"] = *c.ReleaseUrl
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.Title != nil {
		out["title"] = *c.Title
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// VacuumConfig is the Home Assistant MQTT configuration of a vacuum entity.
type VacuumConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Home Assistant's "clean_segments_command_template" option.
	// +optional
	CleanSegmentsCommandTemplate *string `json:"cleanSegmentsCommandTemplate,omitempty"`
	// The library does not use it: not offered yet.
	// +optional
	CleanSegmentsCommandTopic *string `json:"cleanSegmentsCommandTopic,omitempty"`
	// Entity.CleanSpot publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Over MQTT, Entity reports it as the "fan_speed_list" attribute.
	// +optional
	FanSpeedList []string `json:"fanSpeedList,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// Entity.CleanSpot publishes it.
	// +optional
	PayloadCleanSpot *string `json:"payloadCleanSpot,omitempty"`
	// Entity.Locate publishes it.
	// +optional
	PayloadLocate *string `json:"payloadLocate,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Entity.Pause publishes it.
	// +optional
	PayloadPause *string `json:"payloadPause,omitempty"`
	// Entity.ReturnToBase publishes it.
	// +optional
	PayloadReturnToBase *string `json:"payloadReturnToBase,omitempty"`
	// Entity.Start publishes it.
	// +optional
	PayloadStart *string `json:"payloadStart,omitempty"`
	// Entity.Stop publishes it.
	// +optional
	PayloadStop *string `json:"payloadStop,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// The library does not use it: not offered yet.
	// +optional
	SendCommandTopic *string `json:"sendCommandTopic,omitempty"`
	// Entity.SetFanSpeed publishes to it.
	// +optional
	SetFanSpeedTopic *string `json:"setFanSpeedTopic,omitempty"`
	// The library does not use it: carries a JSON document, which is not decoded
	// yet.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// The features that the entity supports.
	// +optional
	SupportedFeatures []string `json:"supportedFeatures,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *VacuumConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CleanSegmentsCommandTemplate != nil {
		out["clean_segments_command_template"] = *c.CleanSegmentsCommandTemplate
	}
	if c.CleanSegmentsCommandTopic != nil {
		out["clean_segments_command_topic"] = *c.CleanSegmentsCommandTopic
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.FanSpeedList) > 0 {
		out["fan_speed_list"] = c.FanSpeedList
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadCleanSpot != nil {
		out["payload_clean_spot"] = *c.PayloadCleanSpot
	}
	if c.PayloadLocate != nil {
		out["payload_locate"] = *c.PayloadLocate
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadPause != nil {
		out["payload_pause"] = *c.PayloadPause
	}
	if c.PayloadReturnToBase != nil {
		out["payload_return_to_base"] = *c.PayloadReturnToBase
	}
	if c.PayloadStart != nil {
		out["payload_start"] = *c.PayloadStart
	}
	if c.PayloadStop != nil {
		out["payload_stop"] = *c.PayloadStop
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.SendCommandTopic != nil {
		out["send_command_topic"] = *c.SendCommandTopic
	}
	if c.SetFanSpeedTopic != nil {
		out["set_fan_speed_topic"] = *c.SetFanSpeedTopic
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if len(c.SupportedFeatures) > 0 {
		out["supported_features"] = c.SupportedFeatures
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// ValveConfig is the Home Assistant MQTT configuration of a valve entity.
type ValveConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to command_topic.
	// +optional
	CommandTemplate *string `json:"commandTemplate,omitempty"`
	// Entity.SetPosition publishes to it.
	// +optional
	CommandTopic *string `json:"commandTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Allowed: "water", "gas".
	// +optional
	DeviceClass *string `json:"deviceClass,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload sent when a "close" command is issued.
	// +optional
	PayloadClose *string `json:"payloadClose,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// Entity.OpenValve publishes it.
	// +optional
	PayloadOpen *string `json:"payloadOpen,omitempty"`
	// Entity.StopValve publishes it.
	// +optional
	PayloadStop *string `json:"payloadStop,omitempty"`
	// Default: 0
	// +optional
	PositionClosed *int `json:"positionClosed,omitempty"`
	// Default: 100
	// +optional
	PositionOpen *int `json:"positionOpen,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Set this option if the valve reports the position or supports setting the
	// position.
	// +optional
	ReportsPosition *bool `json:"reportsPosition,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// The payload received at the state topic that represents the "closed"
	// state.
	// +optional
	StateClosed *string `json:"stateClosed,omitempty"`
	// The payload received at the state topic that represents the "closing"
	// state.
	// +optional
	StateClosing *string `json:"stateClosing,omitempty"`
	// The payload received at the state topic that represents the "open" state.
	// +optional
	StateOpen *string `json:"stateOpen,omitempty"`
	// The payload received at the state topic that represents the "opening"
	// state.
	// +optional
	StateOpening *string `json:"stateOpening,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	StateTopic *string `json:"stateTopic,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// state_topic when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *ValveConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CommandTemplate != nil {
		out["command_template"] = *c.CommandTemplate
	}
	if c.CommandTopic != nil {
		out["command_topic"] = *c.CommandTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.DeviceClass != nil {
		out["device_class"] = *c.DeviceClass
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadClose != nil {
		out["payload_close"] = *c.PayloadClose
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadOpen != nil {
		out["payload_open"] = *c.PayloadOpen
	}
	if c.PayloadStop != nil {
		out["payload_stop"] = *c.PayloadStop
	}
	if c.PositionClosed != nil {
		out["position_closed"] = *c.PositionClosed
	}
	if c.PositionOpen != nil {
		out["position_open"] = *c.PositionOpen
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.ReportsPosition != nil {
		out["reports_position"] = *c.ReportsPosition
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.StateClosed != nil {
		out["state_closed"] = *c.StateClosed
	}
	if c.StateClosing != nil {
		out["state_closing"] = *c.StateClosing
	}
	if c.StateOpen != nil {
		out["state_open"] = *c.StateOpen
	}
	if c.StateOpening != nil {
		out["state_opening"] = *c.StateOpening
	}
	if c.StateTopic != nil {
		out["state_topic"] = *c.StateTopic
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// WaterHeaterConfig is the Home Assistant MQTT configuration of a water_heater entity.
type WaterHeaterConfig struct {
	// Home Assistant's "availability" option.
	// +optional
	Availability []Availability `json:"availability,omitempty"`
	// Allowed: "all", "any", "latest".
	// +optional
	AvailabilityMode *string `json:"availabilityMode,omitempty"`
	// Home Assistant's "availability_template" option.
	// +optional
	AvailabilityTemplate *string `json:"availabilityTemplate,omitempty"`
	// Topic to receive the availability payload on.
	// +optional
	AvailabilityTopic *string `json:"availabilityTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// current_temperature_topic when reading state.
	// +optional
	CurrentTemperatureTemplate *string `json:"currentTemperatureTemplate,omitempty"`
	// Over MQTT, Entity reads the "current_temperature" attribute from it.
	// +optional
	CurrentTemperatureTopic *string `json:"currentTemperatureTopic,omitempty"`
	// Home Assistant's "default_entity_id" option.
	// +optional
	DefaultEntityId *string `json:"defaultEntityId,omitempty"`
	// Default: true
	// +optional
	EnabledByDefault *bool `json:"enabledByDefault,omitempty"`
	// Default: "utf-8"
	// +optional
	Encoding *string `json:"encoding,omitempty"`
	// Allowed: "config", "diagnostic".
	// +optional
	EntityCategory *string `json:"entityCategory,omitempty"`
	// A URL to a picture to be assigned.
	// +optional
	EntityPicture *string `json:"entityPicture,omitempty"`
	// Home Assistant's "group" option.
	// +optional
	Group []string `json:"group,omitempty"`
	// Home Assistant's "icon" option.
	// +optional
	Icon *string `json:"icon,omitempty"`
	// The device initializes with this target temperature.
	// +optional
	Initial *float64 `json:"initial,omitempty"`
	// Home Assistant's "json_attributes_template" option.
	// +optional
	JsonAttributesTemplate *string `json:"jsonAttributesTemplate,omitempty"`
	// The library does not use it: extra attributes in a JSON document, which is
	// not offered yet.
	// +optional
	JsonAttributesTopic *string `json:"jsonAttributesTopic,omitempty"`
	// The maximum target temperature that can be set.
	// +optional
	MaxTemp *float64 `json:"maxTemp,omitempty"`
	// The minimum target temperature that can be set.
	// +optional
	MinTemp *float64 `json:"minTemp,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to mode_command_topic.
	// +optional
	ModeCommandTemplate *string `json:"modeCommandTemplate,omitempty"`
	// Entity.SetOperationMode publishes to it.
	// +optional
	ModeCommandTopic *string `json:"modeCommandTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// mode_state_topic when reading state.
	// +optional
	ModeStateTemplate *string `json:"modeStateTemplate,omitempty"`
	// Over MQTT, Entity reads the entity state from it.
	// +optional
	ModeStateTopic *string `json:"modeStateTopic,omitempty"`
	// Over MQTT, Entity reports it as the "operation_list" attribute.
	// +optional
	Modes []string `json:"modes,omitempty"`
	// Home Assistant's "name" option.
	// +optional
	Name *string `json:"name,omitempty"`
	// Default: false
	// +optional
	Optimistic *bool `json:"optimistic,omitempty"`
	// The payload that indicates the device is available (defaults to 'online').
	// +optional
	PayloadAvailable *string `json:"payloadAvailable,omitempty"`
	// The payload that indicates the device is not available (defaults to
	// 'offline').
	// +optional
	PayloadNotAvailable *string `json:"payloadNotAvailable,omitempty"`
	// The payload that represents the "off" state.
	// +optional
	PayloadOff *string `json:"payloadOff,omitempty"`
	// The payload that represents the "on" state.
	// +optional
	PayloadOn *string `json:"payloadOn,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to power_command_topic.
	// +optional
	PowerCommandTemplate *string `json:"powerCommandTemplate,omitempty"`
	// Entity.TurnOff publishes to it.
	// +optional
	PowerCommandTopic *string `json:"powerCommandTopic,omitempty"`
	// The precision in degrees the thermostat is working at.
	// +optional
	Precision *float64 `json:"precision,omitempty"`
	// Default: 0
	// +optional
	Qos *int `json:"qos,omitempty"`
	// Default: false
	// +optional
	Retain *bool `json:"retain,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity refuses to
	// publish to temperature_command_topic.
	// +optional
	TemperatureCommandTemplate *string `json:"temperatureCommandTemplate,omitempty"`
	// Entity.SetTemperature publishes to it.
	// +optional
	TemperatureCommandTopic *string `json:"temperatureCommandTopic,omitempty"`
	// Only Home Assistant renders templates: with it set, Entity skips
	// temperature_state_topic when reading state.
	// +optional
	TemperatureStateTemplate *string `json:"temperatureStateTemplate,omitempty"`
	// Over MQTT, Entity reads the "temperature" attribute from it.
	// +optional
	TemperatureStateTopic *string `json:"temperatureStateTopic,omitempty"`
	// This determines the native unit of measurement the MQTT device works with.
	// +optional
	TemperatureUnit *string `json:"temperatureUnit,omitempty"`
	// Home Assistant's "unique_id" option.
	// +optional
	UniqueId *string `json:"uniqueId,omitempty"`
	// It applies to every state topic without a template of its own; Entity
	// skips those topics when reading state.
	// +optional
	ValueTemplate *string `json:"valueTemplate,omitempty"`
	// Default: true
	// +optional
	VisibleByDefault *bool `json:"visibleByDefault,omitempty"`
}

// ToMQTT renders the configuration with the keys Home Assistant expects.
func (c *WaterHeaterConfig) ToMQTT() map[string]any {
	if c == nil {
		return nil
	}
	out := map[string]any{}
	if len(c.Availability) > 0 {
		entries := make([]map[string]any, 0, len(c.Availability))
		for _, entry := range c.Availability {
			entries = append(entries, entry.ToMQTT())
		}
		out["availability"] = entries
	}
	if c.AvailabilityMode != nil {
		out["availability_mode"] = *c.AvailabilityMode
	}
	if c.AvailabilityTemplate != nil {
		out["availability_template"] = *c.AvailabilityTemplate
	}
	if c.AvailabilityTopic != nil {
		out["availability_topic"] = *c.AvailabilityTopic
	}
	if c.CurrentTemperatureTemplate != nil {
		out["current_temperature_template"] = *c.CurrentTemperatureTemplate
	}
	if c.CurrentTemperatureTopic != nil {
		out["current_temperature_topic"] = *c.CurrentTemperatureTopic
	}
	if c.DefaultEntityId != nil {
		out["default_entity_id"] = *c.DefaultEntityId
	}
	if c.EnabledByDefault != nil {
		out["enabled_by_default"] = *c.EnabledByDefault
	}
	if c.Encoding != nil {
		out["encoding"] = *c.Encoding
	}
	if c.EntityCategory != nil {
		out["entity_category"] = *c.EntityCategory
	}
	if c.EntityPicture != nil {
		out["entity_picture"] = *c.EntityPicture
	}
	if len(c.Group) > 0 {
		out["group"] = c.Group
	}
	if c.Icon != nil {
		out["icon"] = *c.Icon
	}
	if c.Initial != nil {
		out["initial"] = *c.Initial
	}
	if c.JsonAttributesTemplate != nil {
		out["json_attributes_template"] = *c.JsonAttributesTemplate
	}
	if c.JsonAttributesTopic != nil {
		out["json_attributes_topic"] = *c.JsonAttributesTopic
	}
	if c.MaxTemp != nil {
		out["max_temp"] = *c.MaxTemp
	}
	if c.MinTemp != nil {
		out["min_temp"] = *c.MinTemp
	}
	if c.ModeCommandTemplate != nil {
		out["mode_command_template"] = *c.ModeCommandTemplate
	}
	if c.ModeCommandTopic != nil {
		out["mode_command_topic"] = *c.ModeCommandTopic
	}
	if c.ModeStateTemplate != nil {
		out["mode_state_template"] = *c.ModeStateTemplate
	}
	if c.ModeStateTopic != nil {
		out["mode_state_topic"] = *c.ModeStateTopic
	}
	if len(c.Modes) > 0 {
		out["modes"] = c.Modes
	}
	if c.Name != nil {
		out["name"] = *c.Name
	}
	if c.Optimistic != nil {
		out["optimistic"] = *c.Optimistic
	}
	if c.PayloadAvailable != nil {
		out["payload_available"] = *c.PayloadAvailable
	}
	if c.PayloadNotAvailable != nil {
		out["payload_not_available"] = *c.PayloadNotAvailable
	}
	if c.PayloadOff != nil {
		out["payload_off"] = *c.PayloadOff
	}
	if c.PayloadOn != nil {
		out["payload_on"] = *c.PayloadOn
	}
	if c.PowerCommandTemplate != nil {
		out["power_command_template"] = *c.PowerCommandTemplate
	}
	if c.PowerCommandTopic != nil {
		out["power_command_topic"] = *c.PowerCommandTopic
	}
	if c.Precision != nil {
		out["precision"] = *c.Precision
	}
	if c.Qos != nil {
		out["qos"] = *c.Qos
	}
	if c.Retain != nil {
		out["retain"] = *c.Retain
	}
	if c.TemperatureCommandTemplate != nil {
		out["temperature_command_template"] = *c.TemperatureCommandTemplate
	}
	if c.TemperatureCommandTopic != nil {
		out["temperature_command_topic"] = *c.TemperatureCommandTopic
	}
	if c.TemperatureStateTemplate != nil {
		out["temperature_state_template"] = *c.TemperatureStateTemplate
	}
	if c.TemperatureStateTopic != nil {
		out["temperature_state_topic"] = *c.TemperatureStateTopic
	}
	if c.TemperatureUnit != nil {
		out["temperature_unit"] = *c.TemperatureUnit
	}
	if c.UniqueId != nil {
		out["unique_id"] = *c.UniqueId
	}
	if c.ValueTemplate != nil {
		out["value_template"] = *c.ValueTemplate
	}
	if c.VisibleByDefault != nil {
		out["visible_by_default"] = *c.VisibleByDefault
	}
	return out
}

// DomainConfig carries the Home Assistant configuration for whichever domain
// a slot declares.
//
// It is a discriminated union rather than one flattened struct because the
// domains genuinely differ: a climate entity's options mean nothing to a
// camera. Only the field matching the slot's platform is read.
type DomainConfig struct {
	// AlarmControlPanel configures a "alarm_control_panel" entity.
	// +optional
	AlarmControlPanel *AlarmControlPanelConfig `json:"alarmControlPanel,omitempty"`
	// BinarySensor configures a "binary_sensor" entity.
	// +optional
	BinarySensor *BinarySensorConfig `json:"binarySensor,omitempty"`
	// Button configures a "button" entity.
	// +optional
	Button *ButtonConfig `json:"button,omitempty"`
	// Camera configures a "camera" entity.
	// +optional
	Camera *CameraConfig `json:"camera,omitempty"`
	// Climate configures a "climate" entity.
	// +optional
	Climate *ClimateConfig `json:"climate,omitempty"`
	// Cover configures a "cover" entity.
	// +optional
	Cover *CoverConfig `json:"cover,omitempty"`
	// Date configures a "date" entity.
	// +optional
	Date *DateConfig `json:"date,omitempty"`
	// Datetime configures a "datetime" entity.
	// +optional
	Datetime *DatetimeConfig `json:"datetime,omitempty"`
	// DeviceTracker configures a "device_tracker" entity.
	// +optional
	DeviceTracker *DeviceTrackerConfig `json:"deviceTracker,omitempty"`
	// DeviceTrigger configures a "device_trigger" entity.
	// +optional
	DeviceTrigger *DeviceTriggerConfig `json:"deviceTrigger,omitempty"`
	// Event configures a "event" entity.
	// +optional
	Event *EventConfig `json:"event,omitempty"`
	// Fan configures a "fan" entity.
	// +optional
	Fan *FanConfig `json:"fan,omitempty"`
	// Humidifier configures a "humidifier" entity.
	// +optional
	Humidifier *HumidifierConfig `json:"humidifier,omitempty"`
	// Image configures a "image" entity.
	// +optional
	Image *ImageConfig `json:"image,omitempty"`
	// Infrared configures a "infrared" entity.
	// +optional
	Infrared *InfraredConfig `json:"infrared,omitempty"`
	// LawnMower configures a "lawn_mower" entity.
	// +optional
	LawnMower *LawnMowerConfig `json:"lawnMower,omitempty"`
	// Light configures a "light" entity.
	// +optional
	Light *LightConfig `json:"light,omitempty"`
	// Lock configures a "lock" entity.
	// +optional
	Lock *LockConfig `json:"lock,omitempty"`
	// Notify configures a "notify" entity.
	// +optional
	Notify *NotifyConfig `json:"notify,omitempty"`
	// Number configures a "number" entity.
	// +optional
	Number *NumberConfig `json:"number,omitempty"`
	// Scene configures a "scene" entity.
	// +optional
	Scene *SceneConfig `json:"scene,omitempty"`
	// Select configures a "select" entity.
	// +optional
	Select *SelectConfig `json:"select,omitempty"`
	// Sensor configures a "sensor" entity.
	// +optional
	Sensor *SensorConfig `json:"sensor,omitempty"`
	// Siren configures a "siren" entity.
	// +optional
	Siren *SirenConfig `json:"siren,omitempty"`
	// Switch configures a "switch" entity.
	// +optional
	Switch *SwitchConfig `json:"switch,omitempty"`
	// Tag configures a "tag" entity.
	// +optional
	Tag *TagConfig `json:"tag,omitempty"`
	// Text configures a "text" entity.
	// +optional
	Text *TextConfig `json:"text,omitempty"`
	// Time configures a "time" entity.
	// +optional
	Time *TimeConfig `json:"time,omitempty"`
	// Update configures a "update" entity.
	// +optional
	Update *UpdateConfig `json:"update,omitempty"`
	// Vacuum configures a "vacuum" entity.
	// +optional
	Vacuum *VacuumConfig `json:"vacuum,omitempty"`
	// Valve configures a "valve" entity.
	// +optional
	Valve *ValveConfig `json:"valve,omitempty"`
	// WaterHeater configures a "water_heater" entity.
	// +optional
	WaterHeater *WaterHeaterConfig `json:"waterHeater,omitempty"`
}

// ForPlatform renders the configuration for a platform, or nil if the union
// carries nothing for it.
func (d *DomainConfig) ForPlatform(platform Platform) map[string]any {
	if d == nil {
		return nil
	}
	switch platform {
	case PlatformAlarmControlPanel:
		return d.AlarmControlPanel.ToMQTT()
	case PlatformBinarySensor:
		return d.BinarySensor.ToMQTT()
	case PlatformButton:
		return d.Button.ToMQTT()
	case PlatformCamera:
		return d.Camera.ToMQTT()
	case PlatformClimate:
		return d.Climate.ToMQTT()
	case PlatformCover:
		return d.Cover.ToMQTT()
	case PlatformDate:
		return d.Date.ToMQTT()
	case PlatformDatetime:
		return d.Datetime.ToMQTT()
	case PlatformDeviceTracker:
		return d.DeviceTracker.ToMQTT()
	case PlatformDeviceTrigger:
		return d.DeviceTrigger.ToMQTT()
	case PlatformEvent:
		return d.Event.ToMQTT()
	case PlatformFan:
		return d.Fan.ToMQTT()
	case PlatformHumidifier:
		return d.Humidifier.ToMQTT()
	case PlatformImage:
		return d.Image.ToMQTT()
	case PlatformInfrared:
		return d.Infrared.ToMQTT()
	case PlatformLawnMower:
		return d.LawnMower.ToMQTT()
	case PlatformLight:
		return d.Light.ToMQTT()
	case PlatformLock:
		return d.Lock.ToMQTT()
	case PlatformNotify:
		return d.Notify.ToMQTT()
	case PlatformNumber:
		return d.Number.ToMQTT()
	case PlatformScene:
		return d.Scene.ToMQTT()
	case PlatformSelect:
		return d.Select.ToMQTT()
	case PlatformSensor:
		return d.Sensor.ToMQTT()
	case PlatformSiren:
		return d.Siren.ToMQTT()
	case PlatformSwitch:
		return d.Switch.ToMQTT()
	case PlatformTag:
		return d.Tag.ToMQTT()
	case PlatformText:
		return d.Text.ToMQTT()
	case PlatformTime:
		return d.Time.ToMQTT()
	case PlatformUpdate:
		return d.Update.ToMQTT()
	case PlatformVacuum:
		return d.Vacuum.ToMQTT()
	case PlatformValve:
		return d.Valve.ToMQTT()
	case PlatformWaterHeater:
		return d.WaterHeater.ToMQTT()
	}
	return nil
}

// UnmarshalPlatform decodes raw configuration into the union member for a
// platform.
//
// Instance overrides arrive as an unstructured map, since generated kinds
// have no Go type. Decoding into the same struct the DeviceType uses keeps
// both layers typed and means an unknown key fails here rather than being
// carried silently onto the MQTT wire.
func (d *DomainConfig) UnmarshalPlatform(platform Platform, data []byte) error {
	switch platform {
	case PlatformAlarmControlPanel:
		var config AlarmControlPanelConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding alarm_control_panel configuration: %w", err)
		}
		d.AlarmControlPanel = &config
		return nil
	case PlatformBinarySensor:
		var config BinarySensorConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding binary_sensor configuration: %w", err)
		}
		d.BinarySensor = &config
		return nil
	case PlatformButton:
		var config ButtonConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding button configuration: %w", err)
		}
		d.Button = &config
		return nil
	case PlatformCamera:
		var config CameraConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding camera configuration: %w", err)
		}
		d.Camera = &config
		return nil
	case PlatformClimate:
		var config ClimateConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding climate configuration: %w", err)
		}
		d.Climate = &config
		return nil
	case PlatformCover:
		var config CoverConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding cover configuration: %w", err)
		}
		d.Cover = &config
		return nil
	case PlatformDate:
		var config DateConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding date configuration: %w", err)
		}
		d.Date = &config
		return nil
	case PlatformDatetime:
		var config DatetimeConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding datetime configuration: %w", err)
		}
		d.Datetime = &config
		return nil
	case PlatformDeviceTracker:
		var config DeviceTrackerConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding device_tracker configuration: %w", err)
		}
		d.DeviceTracker = &config
		return nil
	case PlatformDeviceTrigger:
		var config DeviceTriggerConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding device_trigger configuration: %w", err)
		}
		d.DeviceTrigger = &config
		return nil
	case PlatformEvent:
		var config EventConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding event configuration: %w", err)
		}
		d.Event = &config
		return nil
	case PlatformFan:
		var config FanConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding fan configuration: %w", err)
		}
		d.Fan = &config
		return nil
	case PlatformHumidifier:
		var config HumidifierConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding humidifier configuration: %w", err)
		}
		d.Humidifier = &config
		return nil
	case PlatformImage:
		var config ImageConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding image configuration: %w", err)
		}
		d.Image = &config
		return nil
	case PlatformInfrared:
		var config InfraredConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding infrared configuration: %w", err)
		}
		d.Infrared = &config
		return nil
	case PlatformLawnMower:
		var config LawnMowerConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding lawn_mower configuration: %w", err)
		}
		d.LawnMower = &config
		return nil
	case PlatformLight:
		var config LightConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding light configuration: %w", err)
		}
		d.Light = &config
		return nil
	case PlatformLock:
		var config LockConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding lock configuration: %w", err)
		}
		d.Lock = &config
		return nil
	case PlatformNotify:
		var config NotifyConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding notify configuration: %w", err)
		}
		d.Notify = &config
		return nil
	case PlatformNumber:
		var config NumberConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding number configuration: %w", err)
		}
		d.Number = &config
		return nil
	case PlatformScene:
		var config SceneConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding scene configuration: %w", err)
		}
		d.Scene = &config
		return nil
	case PlatformSelect:
		var config SelectConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding select configuration: %w", err)
		}
		d.Select = &config
		return nil
	case PlatformSensor:
		var config SensorConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding sensor configuration: %w", err)
		}
		d.Sensor = &config
		return nil
	case PlatformSiren:
		var config SirenConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding siren configuration: %w", err)
		}
		d.Siren = &config
		return nil
	case PlatformSwitch:
		var config SwitchConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding switch configuration: %w", err)
		}
		d.Switch = &config
		return nil
	case PlatformTag:
		var config TagConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding tag configuration: %w", err)
		}
		d.Tag = &config
		return nil
	case PlatformText:
		var config TextConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding text configuration: %w", err)
		}
		d.Text = &config
		return nil
	case PlatformTime:
		var config TimeConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding time configuration: %w", err)
		}
		d.Time = &config
		return nil
	case PlatformUpdate:
		var config UpdateConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding update configuration: %w", err)
		}
		d.Update = &config
		return nil
	case PlatformVacuum:
		var config VacuumConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding vacuum configuration: %w", err)
		}
		d.Vacuum = &config
		return nil
	case PlatformValve:
		var config ValveConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding valve configuration: %w", err)
		}
		d.Valve = &config
		return nil
	case PlatformWaterHeater:
		var config WaterHeaterConfig
		if err := json.Unmarshal(data, &config); err != nil {
			return fmt.Errorf("decoding water_heater configuration: %w", err)
		}
		d.WaterHeater = &config
		return nil
	}
	return fmt.Errorf("unknown platform %q", platform)
}
