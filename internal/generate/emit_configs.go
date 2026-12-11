package generate

import (
	"bytes"
	"fmt"
	"go/format"
	"strings"
	"unicode/utf8"
)

// notExpressed marks a field type kubeassistant deliberately leaves out.
const notExpressed = ""

// goTypes maps every type a homeassistant-go config field has to the Go type
// kubeassistant exposes, or to notExpressed.
//
// A type missing from this table fails generation. Treating it as one more
// thing to leave out would let a type renamed upstream remove fields from the
// CRDs without a word, and the API server would then prune them from stored
// objects.
var goTypes = map[string]string{
	"*string":      "*string",
	"string":       "*string",
	"*ha.Template": "*string",
	"*ha.Icon":     "*string",
	// DeviceClass is the named string type each domain package declares.
	"DeviceClass":           "*string",
	"*bool":                 "*bool",
	"*int":                  "*int",
	"*float64":              "*float64",
	"[]string":              "[]string",
	"[]int":                 "[]int",
	"[]ha.MQTTAvailability": "[]Availability",

	// The device registry block belongs to the device, not to one of its
	// components. It comes from spec.device.
	"*ha.MQTTDeviceDetails": notExpressed,
	"ha.MQTTDeviceDetails":  notExpressed,
	// The origin is how the orphan sweep recognises what kubeassistant
	// published, so it is not a caller's to set.
	"*ha.DeviceOrigin": notExpressed,
	// An untyped map cannot be expressed in a structural schema without
	// x-kubernetes-preserve-unknown-fields, which this project does not use:
	// over a permissive map the API server cannot track Server-Side Apply
	// field ownership at useful granularity.
	"*map[string]any": notExpressed,
}

// goTypeFor returns the Go type kubeassistant exposes for a homeassistant-go
// field type, and false if the field is left out.
func goTypeFor(haGoType string) (goType string, ok bool) {
	goType = goTypes[haGoType]
	return goType, goType != notExpressed
}

// checkFieldTypes reports the first field whose type goTypes does not cover.
func checkFieldTypes(domains []Domain) error {
	for _, domain := range domains {
		for _, field := range domain.Fields {
			if _, known := goTypes[field.Type]; !known {
				return fmt.Errorf("%s option %q has the unrecognised type %s: "+
					"map it or leave it out explicitly in goTypes",
					domain.Name, field.JSONName, field.Type)
			}
		}
	}
	return nil
}

// EmitDomainConfigs renders one configuration struct per Home Assistant
// domain, plus the wire mapping each one needs.
//
// The struct and its ToMQTT method are generated together so they cannot
// drift: a field that exists on the type always has a wire name, and a wire
// name always has a field.
func EmitDomainConfigs(packageName string, domains []Domain) ([]byte, error) {
	if err := checkFieldTypes(domains); err != nil {
		return nil, err
	}
	out := &bytes.Buffer{}

	fmt.Fprintf(out, "// Code generated from homeassistant-go's MQTT configuration types. DO NOT EDIT.\n")
	fmt.Fprintf(out, "package %s\n\n", packageName)
	fmt.Fprintf(out, "import (\n\t\"encoding/json\"\n\t\"fmt\"\n)\n\n")

	writeAvailabilityType(out)

	for _, domain := range domains {
		fields := supportedFields(domain)
		writeConfigStruct(out, domain, fields)
		writeToMQTT(out, domain, fields)
	}

	writeSlotConfigUnion(out, domains)

	formatted, err := format.Source(out.Bytes())
	if err != nil {
		return nil, fmt.Errorf("formatting generated configs: %w", err)
	}
	return formatted, nil
}

// supportedField pairs a homeassistant-go field with the Go type it maps to.
type supportedField struct {
	Field
	GoType string
}

// supportedFields returns the fields kubeassistant can express, dropping the
// ones no typed schema can represent.
func supportedFields(domain Domain) []supportedField {
	var fields []supportedField
	for _, field := range domain.Fields {
		goType, ok := goTypeFor(field.Type)
		if !ok {
			continue
		}
		fields = append(fields, supportedField{Field: field, GoType: goType})
	}
	return fields
}

// DroppedFields reports the fields a domain declares that kubeassistant cannot
// express, so the gap is visible rather than silent.
func DroppedFields(domain Domain) []Field {
	var dropped []Field
	for _, field := range domain.Fields {
		if _, ok := goTypeFor(field.Type); !ok {
			dropped = append(dropped, field)
		}
	}
	return dropped
}

func writeAvailabilityType(out *bytes.Buffer) {
	out.WriteString(`// Availability is one MQTT topic Home Assistant watches to decide whether an
// entity is available.
type Availability struct {
	// Topic is the MQTT topic carrying availability updates.
	Topic string ` + "`json:\"topic\"`" + `
	// PayloadAvailable is the payload meaning online.
	// +optional
	PayloadAvailable *string ` + "`json:\"payloadAvailable,omitempty\"`" + `
	// PayloadNotAvailable is the payload meaning offline.
	// +optional
	PayloadNotAvailable *string ` + "`json:\"payloadNotAvailable,omitempty\"`" + `
	// ValueTemplate extracts availability from the topic's payload.
	// +optional
	ValueTemplate *string ` + "`json:\"valueTemplate,omitempty\"`" + `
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

`)
}

func writeConfigStruct(out *bytes.Buffer, domain Domain, fields []supportedField) {
	fmt.Fprintf(out, "// %sConfig is the Home Assistant MQTT configuration of a %s entity.\n",
		domain.GoName, domain.Name)
	fmt.Fprintf(out, "type %sConfig struct {\n", domain.GoName)
	for _, field := range fields {
		if doc := wrapDoc(field.Doc); doc != "" {
			fmt.Fprint(out, doc)
		}
		fmt.Fprintf(out, "\t// +optional\n")
		fmt.Fprintf(out, "\t%s %s `json:%q`\n", field.GoName, field.GoType,
			camelCase(field.JSONName)+",omitempty")
	}
	fmt.Fprintf(out, "}\n\n")
}

func writeToMQTT(out *bytes.Buffer, domain Domain, fields []supportedField) {
	fmt.Fprintf(out, "// ToMQTT renders the configuration with the keys Home Assistant expects.\n")
	fmt.Fprintf(out, "func (c *%sConfig) ToMQTT() map[string]any {\n", domain.GoName)
	fmt.Fprintf(out, "\tif c == nil {\n\t\treturn nil\n\t}\n")
	fmt.Fprintf(out, "\tout := map[string]any{}\n")
	for _, field := range fields {
		switch field.GoType {
		case "[]string", "[]int":
			fmt.Fprintf(out, "\tif len(c.%s) > 0 {\n\t\tout[%q] = c.%s\n\t}\n",
				field.GoName, field.JSONName, field.GoName)
		case "[]Availability":
			fmt.Fprintf(out, "\tif len(c.%s) > 0 {\n", field.GoName)
			fmt.Fprintf(out, "\t\tentries := make([]map[string]any, 0, len(c.%s))\n", field.GoName)
			fmt.Fprintf(out, "\t\tfor _, entry := range c.%s {\n\t\t\tentries = append(entries, entry.ToMQTT())\n\t\t}\n",
				field.GoName)
			fmt.Fprintf(out, "\t\tout[%q] = entries\n\t}\n", field.JSONName)
		default:
			fmt.Fprintf(out, "\tif c.%s != nil {\n\t\tout[%q] = *c.%s\n\t}\n",
				field.GoName, field.JSONName, field.GoName)
		}
	}
	fmt.Fprintf(out, "\treturn out\n}\n\n")
}

// writeSlotConfigUnion renders the discriminated union a slot uses to carry
// domain-specific configuration.
func writeSlotConfigUnion(out *bytes.Buffer, domains []Domain) {
	out.WriteString(`// DomainConfig carries the Home Assistant configuration for whichever domain
// a slot declares.
//
// It is a discriminated union rather than one flattened struct because the
// domains genuinely differ: a climate entity's options mean nothing to a
// camera. Only the field matching the slot's platform is read.
type DomainConfig struct {
`)
	for _, domain := range domains {
		fmt.Fprintf(out, "\t// %s configures a %q entity.\n", domain.GoName, domain.Name)
		fmt.Fprintf(out, "\t// +optional\n")
		fmt.Fprintf(out, "\t%s *%sConfig `json:%q`\n",
			domain.GoName, domain.GoName, camelCase(domain.Name)+",omitempty")
	}
	fmt.Fprintf(out, "}\n\n")

	fmt.Fprintf(out, "// ForPlatform renders the configuration for a platform, or nil if the union\n")
	fmt.Fprintf(out, "// carries nothing for it.\n")
	fmt.Fprintf(out, "func (d *DomainConfig) ForPlatform(platform Platform) map[string]any {\n")
	fmt.Fprintf(out, "\tif d == nil {\n\t\treturn nil\n\t}\n")
	fmt.Fprintf(out, "\tswitch platform {\n")
	for _, domain := range domains {
		fmt.Fprintf(out, "\tcase Platform%s:\n\t\treturn d.%s.ToMQTT()\n", domain.GoName, domain.GoName)
	}
	fmt.Fprintf(out, "\t}\n\treturn nil\n}\n\n")

	fmt.Fprintf(out, "// UnmarshalPlatform decodes raw configuration into the union member for a\n")
	fmt.Fprintf(out, "// platform.\n")
	fmt.Fprintf(out, "//\n")
	fmt.Fprintf(out, "// Instance overrides arrive as an unstructured map, since generated kinds\n")
	fmt.Fprintf(out, "// have no Go type. Decoding into the same struct the DeviceType uses keeps\n")
	fmt.Fprintf(out, "// both layers typed and means an unknown key fails here rather than being\n")
	fmt.Fprintf(out, "// carried silently onto the MQTT wire.\n")
	fmt.Fprintf(out, "func (d *DomainConfig) UnmarshalPlatform(platform Platform, data []byte) error {\n")
	fmt.Fprintf(out, "\tswitch platform {\n")
	for _, domain := range domains {
		fmt.Fprintf(out, "\tcase Platform%s:\n", domain.GoName)
		fmt.Fprintf(out, "\t\tvar config %sConfig\n", domain.GoName)
		fmt.Fprintf(out, "\t\tif err := json.Unmarshal(data, &config); err != nil {\n")
		fmt.Fprintf(out, "\t\t\treturn fmt.Errorf(\"decoding %s configuration: %%w\", err)\n", domain.Name)
		fmt.Fprintf(out, "\t\t}\n")
		fmt.Fprintf(out, "\t\td.%s = &config\n", domain.GoName)
		fmt.Fprintf(out, "\t\treturn nil\n")
	}
	fmt.Fprintf(out, "\t}\n")
	fmt.Fprintf(out, "\treturn fmt.Errorf(\"unknown platform %%q\", platform)\n")
	fmt.Fprintf(out, "}\n")
}

// wrapDoc renders a field's documentation as Go comment lines.
//
// The text comes from homeassistant-go, and it is what kubectl explain shows.
// It is truncated because some entries run long (a sensor's allowed device
// classes alone), and the same text lands in the generated CRD's OpenAPI
// schema where it counts against the object size limit.
func wrapDoc(doc string) string {
	doc = TruncateDoc(doc)
	if doc == "" {
		return ""
	}

	out := &bytes.Buffer{}
	for _, line := range wrapLines(doc, 74) {
		fmt.Fprintf(out, "\t// %s\n", line)
	}
	return out.String()
}

// TruncateDoc bounds one field's documentation to its first sentence and
// maxDocLength characters.
//
// It is exported so the OpenAPI schema and the Go type carry identical text:
// the same field documented two different ways would be a small lie that
// nobody notices until they compare kubectl explain against the source.
func TruncateDoc(doc string) string {
	if doc == "" {
		return ""
	}
	doc = strings.Join(strings.Fields(doc), " ")
	if sentence, _, found := strings.Cut(doc, ". "); found && len(sentence) > 20 {
		doc = sentence + "."
	}
	if len(doc) > maxDocLength {
		cut := maxDocLength
		for !utf8.RuneStart(doc[cut]) {
			cut--
		}
		doc = strings.TrimSpace(doc[:cut]) + "…"
	}
	return doc
}

// maxDocLength bounds one field's documentation: a thousand unbounded ones
// would put the generated CRD within reach of the API server's object size
// limit for no benefit.
const maxDocLength = 200

func wrapLines(text string, width int) []string {
	var lines []string
	var current string
	for _, word := range strings.Fields(text) {
		if current == "" {
			current = word
			continue
		}
		if len(current)+1+len(word) > width {
			lines = append(lines, current)
			current = word
			continue
		}
		current += " " + word
	}
	if current != "" {
		lines = append(lines, current)
	}
	return lines
}

// camelCase converts a Home Assistant snake_case key to the camelCase
// Kubernetes APIs use.
func camelCase(name string) string {
	parts := strings.Split(name, "_")
	out := parts[0]
	for _, part := range parts[1:] {
		if part == "" {
			continue
		}
		out += strings.ToUpper(part[:1]) + part[1:]
	}
	return out
}
