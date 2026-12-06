// Package generate derives kubeassistant's platform surface from
// homeassistant-go.
//
// homeassistant-go's MQTT discovery types are themselves generated from Home
// Assistant's own code, so deriving from them keeps kubeassistant in step with
// Home Assistant without a second extraction and without a hand-maintained
// list that silently falls behind.
//
// It parses source rather than using reflection, because reflection discards
// doc comments, and they say what each option defaults to and accepts.
// Carrying that through is what makes kubectl explain useful on a generated
// kind.
package generate

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"regexp"
	"sort"
	"strings"

	"golang.org/x/tools/go/packages"
)

const (
	// domainPackages matches homeassistant-go's one package per entity domain.
	domainPackages = "./domains/..."
	// configType is a domain package's MQTT discovery config. A domain without
	// one cannot be discovered over MQTT.
	configType = "Config"
	// domainConstant is Home Assistant's name for a package's domain.
	domainConstant = "Domain"
)

// Domain is one Home Assistant domain and what kubeassistant needs to know
// about it.
type Domain struct {
	// Name is the Home Assistant domain, for example "binary_sensor".
	Name string
	// GoName is Name as a Go identifier, for example "BinarySensor". It
	// prefixes the types and constants kubeassistant generates.
	GoName string
	// Commands are the independent control channels the domain exposes,
	// derived from its command topics.
	//
	// This is a list rather than a boolean because rich domains do not have
	// one control. climate has no plain command_topic at all: it has
	// mode_command_topic, temperature_command_topic, fan_mode_command_topic
	// and more, each a separate thing a user can set. cover has a plain
	// command topic and a tilt one. Treating every domain as single-channel
	// would silently make all but one of climate's controls unreachable.
	Commands []Command
	// Fields are the configuration options the domain accepts.
	Fields []Field
}

// Controllable reports whether Home Assistant can send this domain any command.
func (d Domain) Controllable() bool { return len(d.Commands) > 0 }

// SingleChannel reports whether the domain has exactly one unnamed control, so
// its desired value can be a plain string rather than a structure.
func (d Domain) SingleChannel() bool {
	return len(d.Commands) == 1 && d.Commands[0].Name == ""
}

// Command is one control channel of a domain.
type Command struct {
	// Name distinguishes the channel, for example "mode" or "temperature".
	// It is empty for a domain's plain command_topic.
	Name string
	// TopicField is the homeassistant-go field holding the topic, for example
	// "ModeCommandTopic".
	TopicField string
}

// Field is one configuration option.
type Field struct {
	// GoName is the field name in homeassistant-go.
	GoName string
	// JSONName is the key Home Assistant expects on the wire.
	JSONName string
	// Doc describes the option, from homeassistant-go's doc comment.
	Doc string
	// Type is the field's Go type as written, for example "*string".
	Type string
}

// LoadDomains reads every domain with an MQTT discovery config from the
// homeassistant-go source at haGoPath.
func LoadDomains(haGoPath string) ([]Domain, error) {
	cfg := &packages.Config{
		Mode: packages.NeedSyntax | packages.NeedTypes | packages.NeedName | packages.NeedTypesInfo,
		Dir:  haGoPath,
	}
	pkgs, err := packages.Load(cfg, domainPackages)
	if err != nil {
		return nil, fmt.Errorf("loading homeassistant-go: %w", err)
	}

	var domains []Domain
	for _, pkg := range pkgs {
		if len(pkg.Errors) > 0 {
			return nil, fmt.Errorf("loading %s: %v", pkg.PkgPath, pkg.Errors[0])
		}
		structType, ok := configStruct(pkg.Syntax)
		if !ok {
			continue
		}
		name, err := domainName(pkg.Types)
		if err != nil {
			return nil, err
		}
		domains = append(domains, newDomain(name, structType))
	}

	if len(domains) == 0 {
		return nil, fmt.Errorf("no domain with a %s type found in %s", configType, haGoPath)
	}
	sort.Slice(domains, func(i, j int) bool { return domains[i].Name < domains[j].Name })
	for i := 1; i < len(domains); i++ {
		if domains[i].Name == domains[i-1].Name {
			return nil, fmt.Errorf("two packages declare the domain %q", domains[i].Name)
		}
	}
	return domains, nil
}

// configStruct finds a domain package's MQTT discovery config.
func configStruct(files []*ast.File) (*ast.StructType, bool) {
	for _, file := range files {
		for _, decl := range file.Decls {
			genDecl, ok := decl.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range genDecl.Specs {
				typeSpec, ok := spec.(*ast.TypeSpec)
				if !ok || typeSpec.Name.Name != configType {
					continue
				}
				structType, ok := typeSpec.Type.(*ast.StructType)
				return structType, ok
			}
		}
	}
	return nil, false
}

// domainName reads the package's Domain constant, which is Home Assistant's
// own spelling. A package name cannot be turned back into it: it has no
// underscores, and "switches" is the "switch" domain.
func domainName(pkg *types.Package) (string, error) {
	declared, ok := pkg.Scope().Lookup(domainConstant).(*types.Const)
	if !ok || declared.Val().Kind() != constant.String {
		return "", fmt.Errorf("%s has a %s type but no string constant %s",
			pkg.Path(), configType, domainConstant)
	}
	return constant.StringVal(declared.Val()), nil
}

func newDomain(name string, structType *ast.StructType) Domain {
	fields := collectFields(structType)
	return Domain{
		Name:   name,
		GoName: pascalCase(name),
		// Control channels are derived from homeassistant-go rather than listed by hand,
		// so a domain cannot be miscategorised as Home Assistant adds them.
		Commands: collectCommands(fields),
		Fields:   fields,
	}
}

// commandTopicKey ends the wire key of every control channel's topic.
const commandTopicKey = "command_topic"

// collectCommands finds a domain's control channels.
//
// Matching the suffix rather than the exact key is what catches climate,
// which has only prefixed command topics.
func collectCommands(fields []Field) []Command {
	var commands []Command
	for _, field := range fields {
		prefix, found := strings.CutSuffix(field.JSONName, commandTopicKey)
		if !found {
			continue
		}
		commands = append(commands, Command{
			Name:       strings.TrimSuffix(prefix, "_"),
			TopicField: field.GoName,
		})
	}
	sort.Slice(commands, func(i, j int) bool { return commands[i].Name < commands[j].Name })
	return commands
}

func collectFields(structType *ast.StructType) []Field {
	var fields []Field
	for _, field := range structType.Fields.List {
		if len(field.Names) == 0 || !field.Names[0].IsExported() {
			continue
		}
		wireName := jsonName(field)
		fields = append(fields, Field{
			GoName:   field.Names[0].Name,
			JSONName: wireName,
			Doc:      docText(field, wireName),
			Type:     typeString(field.Type),
		})
	}
	return fields
}

// jsonName extracts the wire key from a struct tag, falling back to the snake
// cased field name when there is no tag.
func jsonName(field *ast.Field) string {
	if field.Tag == nil {
		return SnakeCase(field.Names[0].Name)
	}
	tag := strings.Trim(field.Tag.Value, "`")
	const key = `json:"`
	start := strings.Index(tag, key)
	if start < 0 {
		return SnakeCase(field.Names[0].Name)
	}
	rest := tag[start+len(key):]
	end := strings.Index(rest, `"`)
	if end < 0 {
		return SnakeCase(field.Names[0].Name)
	}
	name, _, _ := strings.Cut(rest[:end], ",")
	if name == "" {
		return SnakeCase(field.Names[0].Name)
	}
	return name
}

// requiredSentence is homeassistant-go saying Home Assistant requires an
// option. Every field kubeassistant generates is optional, because it fills in
// the required topics itself.
var requiredSentence = regexp.MustCompile(`(^| )Required\.`)

// docText flattens a field's doc comment to what it says about the option.
//
// Each comment opens with `Name is the "key" option.`, which only repeats the
// field. What follows -- a description, allowed values, a default -- is kept;
// when nothing follows, the option is named by its wire key, which the
// camelCase field name hides.
func docText(field *ast.Field, wireName string) string {
	var doc string
	if field.Doc != nil {
		doc = strings.Join(strings.Fields(field.Doc.Text()), " ")
	}
	doc = strings.TrimPrefix(doc, fmt.Sprintf("%s is the %q option.", field.Names[0].Name, wireName))
	doc = strings.TrimSpace(requiredSentence.ReplaceAllString(doc, ""))
	if doc == "" {
		return fmt.Sprintf("Home Assistant's %q option.", wireName)
	}
	return doc
}

func typeString(expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return "*" + typeString(t.X)
	case *ast.ArrayType:
		return "[]" + typeString(t.Elt)
	case *ast.SelectorExpr:
		return typeString(t.X) + "." + t.Sel.Name
	case *ast.MapType:
		return "map[" + typeString(t.Key) + "]" + typeString(t.Value)
	default:
		return "any"
	}
}

// pascalCase turns a Home Assistant domain into the Go identifier
// kubeassistant uses for it: "binary_sensor" becomes "BinarySensor".
func pascalCase(name string) string {
	camel := camelCase(name)
	if camel == "" {
		return ""
	}
	return strings.ToUpper(camel[:1]) + camel[1:]
}

// SnakeCase converts a Go identifier to the snake_case Home Assistant uses.
//
// The acronym handling matters: "HVACMode" must become "hvac_mode", not
// "h_v_a_c_mode".
func SnakeCase(name string) string {
	var out []rune
	runes := []rune(name)
	for i, r := range runes {
		if r >= 'A' && r <= 'Z' {
			previousIsLower := i > 0 && runes[i-1] >= 'a' && runes[i-1] <= 'z'
			previousIsDigit := i > 0 && runes[i-1] >= '0' && runes[i-1] <= '9'
			nextIsLower := i+1 < len(runes) && runes[i+1] >= 'a' && runes[i+1] <= 'z'
			startsNewWord := previousIsLower || previousIsDigit || (i > 0 && nextIsLower)
			if startsNewWord {
				out = append(out, '_')
			}
			out = append(out, r+('a'-'A'))
			continue
		}
		out = append(out, r)
	}
	return string(out)
}
