package binding

import (
	"fmt"
	"sort"
	"strings"
	"text/template"

	kubeassistantv1 "github.com/taumatix/kubeassistant/api/v1"
	"github.com/taumatix/kubeassistant/internal/fieldpath"
)

// NamespacedDeviceID is the discovery object id of an object published by a
// DeviceBinding: ns_<namespace>_<binding>_<object>.
func NamespacedDeviceID(namespace, binding, object string) string {
	return "ns_" + idPart(namespace) + "_" + idPart(binding) + "_" + idPart(object)
}

// ClusterDeviceID is the discovery object id of an object published by a
// ClusterDeviceBinding: cluster_<binding>_<namespace>_<object>, or
// cluster_<binding>_<object> for a cluster-scoped object.
func ClusterDeviceID(binding, namespace, object string) string {
	if namespace == "" {
		return "cluster_" + idPart(binding) + "_" + idPart(object)
	}
	return "cluster_" + idPart(binding) + "_" + idPart(namespace) + "_" + idPart(object)
}

// idPart makes a Kubernetes name safe for a discovery object id, which allows
// letters, digits, '-' and '_'. A name never holds '_', so '_' separates the
// parts; it may hold '.', which becomes "__". A name never holds two dots in a
// row nor starts or ends with one, so the id still names exactly one object.
func idPart(name string) string { return strings.ReplaceAll(name, ".", "__") }

// Control is one field an entity publishes and, if writable, accepts commands
// for.
type Control struct {
	Slot string
	// Channel is the named control of a multi-control domain, or "".
	Channel  string
	Path     fieldpath.Path
	Platform kubeassistantv1.Platform
	Payloads Payloads
	Writable bool
}

// Controls are a binding's controls in a stable order.
type Controls []Control

// Writable returns the controls that accept commands.
func (c Controls) Writable() []Control {
	var out []Control
	for _, control := range c {
		if control.Writable {
			out = append(out, control)
		}
	}
	return out
}

// State is one value to publish to a control's state topic.
type State struct {
	Slot    string
	Channel string
	Payload string
}

// Rendered is what a binding makes of one object.
type Rendered struct {
	Spec     kubeassistantv1.DeviceSpec
	Controls Controls
	// States are the values present in the object, in a stable order. An
	// absent field has none, so Home Assistant shows the entity as unknown.
	States []State
}

// CompileControls validates a binding's entities and resolves their paths.
//
// It does not depend on any object, so a binding whose entities are wrong is
// wrong for every target and can be reported once.
func CompileControls(entities map[string]kubeassistantv1.BindingEntity) (Controls, error) {
	slots := make([]string, 0, len(entities))
	for slot := range entities {
		slots = append(slots, slot)
	}
	sort.Strings(slots)

	var controls Controls
	for _, slot := range slots {
		entity := entities[slot]
		compiled, err := compileEntity(slot, entity)
		if err != nil {
			return nil, fmt.Errorf("entity %q: %w", slot, err)
		}
		controls = append(controls, compiled...)
	}
	return controls, nil
}

func compileEntity(slot string, entity kubeassistantv1.BindingEntity) ([]Control, error) {
	platform := entity.Platform
	commands := platform.Commands()
	payloads := PayloadsFor(platform, entity.Options)

	control := func(channel string, raw kubeassistantv1.FieldPath) (Control, error) {
		path, err := fieldpath.Parse(string(raw))
		if err != nil {
			return Control{}, err
		}
		return Control{
			Slot: slot, Channel: channel, Path: path, Platform: platform, Payloads: payloads,
			Writable: platform.Controllable() && !entity.ReadOnly && !path.ReadOnly(),
		}, nil
	}

	switch {
	case entity.Path != "" && len(entity.Channels) > 0:
		return nil, fmt.Errorf("set exactly one of path or channels")
	case entity.Path != "":
		if platform.Controllable() && !contains(commands, "") {
			return nil, fmt.Errorf("%s has several controls and no plain one; map them with channels: %s",
				platform, strings.Join(commands, ", "))
		}
		c, err := control("", entity.Path)
		if err != nil {
			return nil, err
		}
		return []Control{c}, nil
	case len(entity.Channels) > 0:
		channels := make([]string, 0, len(entity.Channels))
		for channel := range entity.Channels {
			channels = append(channels, channel)
		}
		sort.Strings(channels)

		out := make([]Control, 0, len(channels))
		for _, channel := range channels {
			if channel == "" || !contains(commands, channel) {
				return nil, fmt.Errorf("%s has no control %q; its named controls are: %s",
					platform, channel, strings.Join(named(commands), ", "))
			}
			c, err := control(channel, entity.Channels[channel])
			if err != nil {
				return nil, fmt.Errorf("channel %q: %w", channel, err)
			}
			out = append(out, c)
		}
		return out, nil
	default:
		return nil, fmt.Errorf("set exactly one of path or channels")
	}
}

// Render makes one object into a device: the device block templated over the
// object, the entities, and the values to publish.
func Render(
	details kubeassistantv1.DeviceDetails,
	entities map[string]kubeassistantv1.BindingEntity,
	object map[string]any,
) (Rendered, error) {
	controls, err := CompileControls(entities)
	if err != nil {
		return Rendered{}, err
	}

	device, err := renderDetails(details, object)
	if err != nil {
		return Rendered{}, err
	}

	spec := kubeassistantv1.DeviceSpec{Device: device, Components: map[string]kubeassistantv1.Component{}}
	for slot, entity := range entities {
		spec.Components[slot] = kubeassistantv1.Component{
			Platform:        entity.Platform,
			ComponentConfig: entity.ComponentConfig,
			Options:         entity.Options,
		}
	}

	var states []State
	for _, control := range controls {
		component := spec.Components[control.Slot]
		if component.Platform.Controllable() {
			if component.Channels == nil {
				component.Channels = map[string]bool{}
			}
			component.Channels[control.Channel] = control.Writable
			spec.Components[control.Slot] = component
		}
		if value, found := control.Path.Get(object); found {
			states = append(states, State{
				Slot: control.Slot, Channel: control.Channel,
				Payload: EncodeState(value, control.Payloads),
			})
		}
	}

	return Rendered{Spec: spec, Controls: controls, States: states}, nil
}

func renderDetails(details kubeassistantv1.DeviceDetails, object map[string]any) (kubeassistantv1.DeviceDetails, error) {
	var err error
	field := func(name, text string) string {
		if err != nil || text == "" {
			return ""
		}
		var out string
		out, err = execute(name, text, object)
		return out
	}

	rendered := kubeassistantv1.DeviceDetails{
		Name:            field("name", details.Name),
		Manufacturer:    field("manufacturer", details.Manufacturer),
		Model:           field("model", details.Model),
		SoftwareVersion: field("softwareVersion", details.SoftwareVersion),
		SerialNumber:    field("serialNumber", details.SerialNumber),
		SuggestedArea:   field("suggestedArea", details.SuggestedArea),
	}
	if err != nil {
		return kubeassistantv1.DeviceDetails{}, err
	}
	if strings.TrimSpace(rendered.Name) == "" {
		return kubeassistantv1.DeviceDetails{}, fmt.Errorf("the device name rendered empty")
	}
	return rendered, nil
}

// execute renders one device field. A missing key is an error rather than
// "<no value>", which would otherwise become a device's name in Home
// Assistant.
func execute(name, text string, object map[string]any) (string, error) {
	tmpl, err := template.New(name).Option("missingkey=error").Parse(text)
	if err != nil {
		return "", fmt.Errorf("device %s: %w", name, err)
	}
	var out strings.Builder
	if err := tmpl.Execute(&out, object); err != nil {
		return "", fmt.Errorf("device %s: %w", name, err)
	}
	return out.String(), nil
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func named(commands []string) []string {
	out := make([]string, 0, len(commands))
	for _, command := range commands {
		if command != "" {
			out = append(out, command)
		}
	}
	return out
}
