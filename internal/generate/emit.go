package generate

import (
	"bytes"
	"fmt"
	"go/format"
	"strings"
)

// EmitPlatforms renders the Go source declaring every Home Assistant domain
// kubeassistant supports.
//
// The enum marker is generated too, so the CRD's validation and the Go
// constants cannot disagree: both come from the same list, which came from
// homeassistant-go, which took it from Home Assistant's code.
func EmitPlatforms(packageName string, domains []Domain) ([]byte, error) {
	out := &bytes.Buffer{}

	fmt.Fprintf(out, "// Code generated from homeassistant-go's MQTT configuration types. DO NOT EDIT.\n")
	fmt.Fprintf(out, "package %s\n\n", packageName)

	writePlatformType(out, domains)
	writePlatformConstants(out, domains)
	writeCommandTable(out, domains)
	writeReadOnlyPlatforms(out, domains)
	writePlatformMethods(out)

	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("formatting generated source: %w\n%s", err, out.String())
	}
	return formatted, nil
}

func writePlatformType(out *bytes.Buffer, domains []Domain) {
	names := make([]string, 0, len(domains))
	for _, domain := range domains {
		names = append(names, domain.Name)
	}

	fmt.Fprintf(out, "// Platform is a Home Assistant domain.\n")
	fmt.Fprintf(out, "//\n")
	fmt.Fprintf(out, "// The list is derived from homeassistant-go, whose configuration types are generated\n")
	fmt.Fprintf(out, "// from Home Assistant's code, so it follows what Home Assistant accepts as of\n")
	fmt.Fprintf(out, "// the release pinned in UPSTREAM.md.\n")
	fmt.Fprintf(out, "// +kubebuilder:validation:Enum=%s\n", strings.Join(names, ";"))
	fmt.Fprintf(out, "type Platform string\n\n")
}

func writePlatformConstants(out *bytes.Buffer, domains []Domain) {
	fmt.Fprintf(out, "const (\n")
	for _, domain := range domains {
		fmt.Fprintf(out, "\t// Platform%s is Home Assistant's %q domain.\n", domain.GoName, domain.Name)
		fmt.Fprintf(out, "\tPlatform%s Platform = %q\n", domain.GoName, domain.Name)
	}
	fmt.Fprintf(out, ")\n\n")
}

func writeCommandTable(out *bytes.Buffer, domains []Domain) {
	fmt.Fprintf(out, "// platformCommands lists the independent control channels of each domain.\n")
	fmt.Fprintf(out, "//\n")
	fmt.Fprintf(out, "// A domain is not simply controllable or not. climate has no plain command\n")
	fmt.Fprintf(out, "// topic at all, but ten named ones; cover has a plain topic and a tilt one.\n")
	fmt.Fprintf(out, "// An empty channel name is a domain's plain command topic.\n")
	fmt.Fprintf(out, "var platformCommands = map[Platform][]string{\n")
	for _, domain := range domains {
		if !domain.Controllable() {
			continue
		}
		names := make([]string, 0, len(domain.Commands))
		for _, command := range domain.Commands {
			names = append(names, fmt.Sprintf("%q", command.Name))
		}
		fmt.Fprintf(out, "\tPlatform%s: {%s},\n", domain.GoName, strings.Join(names, ", "))
	}
	fmt.Fprintf(out, "}\n\n")
}

func writePlatformMethods(out *bytes.Buffer) {
	out.WriteString(`// Controllable reports whether Home Assistant can send this domain a command.
//
// It decides whether a slot of this platform gets a desired value in spec as
// well as an observed one in status, and whether its discovery config
// advertises a command topic. Deriving both from one place is what stops them
// disagreeing.
func (p Platform) Controllable() bool { return len(platformCommands[p]) > 0 }

// Commands returns the domain's control channel names. An empty string is the
// domain's plain command topic.
func (p Platform) Commands() []string {
	commands := platformCommands[p]
	out := make([]string, len(commands))
	copy(out, commands)
	return out
}

// SingleChannel reports whether the domain has exactly one unnamed control, so
// a slot's desired value can be a plain string rather than a structure.
func (p Platform) SingleChannel() bool {
	commands := platformCommands[p]
	return len(commands) == 1 && commands[0] == ""
}

// Known reports whether the platform is one Home Assistant defines.
func (p Platform) Known() bool {
	if _, controllable := platformCommands[p]; controllable {
		return true
	}
	for _, known := range readOnlyPlatforms {
		if p == known {
			return true
		}
	}
	return false
}
`)
}

// writeReadOnlyPlatforms lists the domains with no controls, so Known can
// recognise them without a second table repeating every domain.
func writeReadOnlyPlatforms(out *bytes.Buffer, domains []Domain) {
	fmt.Fprintf(out, "// readOnlyPlatforms are the domains Home Assistant never sends commands to.\n")
	fmt.Fprintf(out, "var readOnlyPlatforms = []Platform{\n")
	for _, domain := range domains {
		if domain.Controllable() {
			continue
		}
		fmt.Fprintf(out, "\tPlatform%s,\n", domain.GoName)
	}
	fmt.Fprintf(out, "}\n\n")
}
