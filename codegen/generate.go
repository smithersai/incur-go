// Package codegen implements code generation from JSON Schema definitions,
// producing typed Go structs, validation functions, and command bindings.
package codegen

import (
	"bytes"
	"fmt"
	"go/format"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/smithersai/incur"
	"gopkg.in/yaml.v3"
)

// Config is an incur generate configuration file.
type Config struct {
	// Package is the generated Go package name.
	Package string `json:"package" yaml:"package"`
	// Output is the generated Go filename.
	Output string `json:"output" yaml:"output"`
	// Commands lists command definitions.
	Commands []CommandConfig `json:"commands" yaml:"commands"`
	// BaseDir resolves relative schema and output paths. It is set by LoadConfig.
	BaseDir string `json:"-" yaml:"-"`
}

// CommandConfig describes a generated command.
type CommandConfig struct {
	// Name is the command name.
	Name string `json:"name" yaml:"name"`
	// Description is the command description.
	Description string `json:"description" yaml:"description"`
	// Args is a JSON Schema path for positional args.
	Args string `json:"args" yaml:"args"`
	// Options is a JSON Schema path for options.
	Options string `json:"options" yaml:"options"`
	// Output is a JSON Schema path for output.
	Output string `json:"output" yaml:"output"`
	// Handler is the handler function name.
	Handler string `json:"handler" yaml:"handler"`
}

// LoadConfig loads an incur YAML config file.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	if cfg.Package == "" {
		cfg.Package = "main"
	}
	if cfg.Output == "" {
		cfg.Output = "incur_generated.go"
	}
	cfg.BaseDir = filepath.Dir(path)
	return &cfg, nil
}

// Generate reads schemas and writes generated Go code.
func Generate(config *Config) error {
	if config == nil {
		return fmt.Errorf("nil config")
	}
	code, err := GenerateSource(config)
	if err != nil {
		return err
	}
	out := config.Output
	if out == "" {
		out = "incur_generated.go"
	}
	out = ConfigPath(config.BaseDir, out)
	return os.WriteFile(out, code, 0o644)
}

// GenerateSource generates Go source for config.
func GenerateSource(config *Config) ([]byte, error) {
	if config == nil {
		return nil, fmt.Errorf("nil config")
	}
	pkg := config.Package
	if pkg == "" {
		pkg = "main"
	}
	if !validGoIdentifier(pkg) || token.Lookup(pkg).IsKeyword() {
		return nil, fmt.Errorf("invalid package name %q", pkg)
	}
	var b bytes.Buffer
	fmt.Fprintf(&b, "package %s\n\n", pkg)
	fmt.Fprintf(&b, "import incur \"github.com/smithersai/incur\"\n\n")

	for _, cmd := range config.Commands {
		base := exportedName(cmd.Name)
		for _, part := range []struct {
			suffix string
			path   string
		}{
			{"Args", cmd.Args},
			{"Options", cmd.Options},
			{"Output", cmd.Output},
		} {
			if part.path == "" {
				continue
			}
			schema, err := incur.LoadSchema(ConfigPath(config.BaseDir, part.path))
			if err != nil {
				return nil, err
			}
			writeStruct(&b, base+part.suffix, schema, map[string]bool{})
			b.WriteString("\n")
		}
	}

	usesSchemas := false
	for _, cmd := range config.Commands {
		if cmd.Args != "" || cmd.Options != "" || cmd.Output != "" {
			usesSchemas = true
			break
		}
	}
	if usesSchemas {
		b.WriteString("func mustSchema(raw string) *incur.JSONSchema {\n")
		b.WriteString("\tschema, err := incur.ParseSchema([]byte(raw))\n")
		b.WriteString("\tif err != nil { panic(err) }\n")
		b.WriteString("\treturn schema\n")
		b.WriteString("}\n\n")
	}

	b.WriteString("func RegisterCommands(cli *incur.Cli) {\n")
	for _, cmd := range config.Commands {
		handler := cmd.Handler
		if handler == "" {
			handler = exportedName(cmd.Name) + "Handler"
		}
		fmt.Fprintf(&b, "\tcli.Command(%q, &incur.CommandDef{\n", cmd.Name)
		fmt.Fprintf(&b, "\t\tDescription: %q,\n", cmd.Description)
		if cmd.Args != "" {
			raw, err := os.ReadFile(ConfigPath(config.BaseDir, cmd.Args))
			if err != nil {
				return nil, err
			}
			fmt.Fprintf(&b, "\t\tArgsSchema: mustSchema(%s),\n", strconv.Quote(string(raw)))
		}
		if cmd.Options != "" {
			raw, err := os.ReadFile(ConfigPath(config.BaseDir, cmd.Options))
			if err != nil {
				return nil, err
			}
			fmt.Fprintf(&b, "\t\tOptionsSchema: mustSchema(%s),\n", strconv.Quote(string(raw)))
		}
		if cmd.Output != "" {
			raw, err := os.ReadFile(ConfigPath(config.BaseDir, cmd.Output))
			if err != nil {
				return nil, err
			}
			fmt.Fprintf(&b, "\t\tOutputSchema: mustSchema(%s),\n", strconv.Quote(string(raw)))
		}
		fmt.Fprintf(&b, "\t\tHandler: %s,\n", handler)
		b.WriteString("\t})\n")
	}
	b.WriteString("}\n")

	formatted, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("format generated source: %w", err)
	}
	return formatted, nil
}

func writeStruct(b *bytes.Buffer, name string, schema *incur.JSONSchema, seen map[string]bool) {
	if seen[name] {
		return
	}
	seen[name] = true
	if schema != nil {
		for _, key := range schema.PropertyNames() {
			field := schema.Properties[key]
			nestedName := name + exportedName(key)
			if isObjectSchema(field) {
				writeStruct(b, nestedName, field, seen)
				b.WriteString("\n")
			}
			if isArrayObjectSchema(field) {
				writeStruct(b, nestedName+"Item", field.Items, seen)
				b.WriteString("\n")
			}
			if len(field.Enum) > 0 && enumIsString(field.Enum) {
				writeEnum(b, nestedName, field.Enum, seen)
				b.WriteString("\n")
			}
		}
	}
	fmt.Fprintf(b, "type %s struct {\n", name)
	if schema != nil {
		required := map[string]struct{}{}
		for _, key := range schema.Required {
			required[key] = struct{}{}
		}
		for _, key := range schema.PropertyNames() {
			field := schema.Properties[key]
			_, isRequired := required[key]
			fmt.Fprintf(b, "\t%s %s `json:%q`\n", exportedName(key), goFieldType(name, key, field, isRequired), jsonFieldTag(key, field, isRequired))
		}
	}
	b.WriteString("}\n")
}

// jsonFieldTag returns the json tag value for a property. A required property is
// always written, even when it holds a zero value such as false or 0.
func jsonFieldTag(key string, schema *incur.JSONSchema, required bool) string {
	switch {
	case required && key == "-":
		return "-," // A bare "-" would tell encoding/json to skip the field.
	case required:
		return key
	case isObjectSchema(schema):
		// omitempty never drops a struct, so an unset object needs omitzero.
		return key + ",omitempty,omitzero"
	default:
		return key + ",omitempty"
	}
}

func writeEnum(b *bytes.Buffer, name string, values []any, seen map[string]bool) {
	if seen[name] {
		return
	}
	seen[name] = true
	fmt.Fprintf(b, "type %s string\n\nconst (\n", name)
	for _, value := range values {
		label := exportedName(fmt.Sprint(value))
		fmt.Fprintf(b, "\t%s%s %s = %q\n", name, label, name, fmt.Sprint(value))
	}
	b.WriteString(")\n")
}

func goFieldType(parent string, key string, schema *incur.JSONSchema, required bool) string {
	if schema == nil {
		return "any"
	}
	name := parent + exportedName(key)
	typ := goTypeWithName(name, schema)
	if !required && scalarPointerType(typ) {
		return "*" + typ
	}
	if includesNull(schema) && scalarPointerType(typ) {
		return "*" + typ
	}
	return typ
}

func goType(schema *incur.JSONSchema) string {
	return goTypeWithName("", schema)
}

func goTypeWithName(name string, schema *incur.JSONSchema) string {
	if schema == nil {
		return "any"
	}
	if len(schema.Enum) > 0 && enumIsString(schema.Enum) && name != "" {
		return name
	}
	for _, typ := range schemaTypesLocal(schema) {
		switch typ {
		case "string":
			return "string"
		case "integer":
			return "int"
		case "number":
			return "float64"
		case "boolean":
			return "bool"
		case "array":
			if schema.Items != nil {
				if isObjectSchema(schema.Items) && name != "" {
					return "[]" + name + "Item"
				}
				return "[]" + goType(schema.Items)
			}
			return "[]any"
		case "object":
			if name != "" && len(schema.Properties) > 0 {
				return name
			}
			return "map[string]any"
		}
	}
	return "any"
}

func isObjectSchema(schema *incur.JSONSchema) bool {
	if schema == nil {
		return false
	}
	for _, typ := range schemaTypesLocal(schema) {
		if typ == "object" && len(schema.Properties) > 0 {
			return true
		}
	}
	return false
}

func isArrayObjectSchema(schema *incur.JSONSchema) bool {
	return schema != nil && schema.Items != nil && isObjectSchema(schema.Items)
}

func enumIsString(values []any) bool {
	if len(values) == 0 {
		return false
	}
	for _, value := range values {
		if _, ok := value.(string); !ok {
			return false
		}
	}
	return true
}

func includesNull(schema *incur.JSONSchema) bool {
	for _, typ := range schemaTypesLocal(schema) {
		if typ == "null" {
			return true
		}
	}
	return false
}

func scalarPointerType(typ string) bool {
	switch typ {
	case "string", "int", "float64", "bool":
		return true
	default:
		return false
	}
}

func schemaTypesLocal(schema *incur.JSONSchema) []string {
	if schema == nil {
		return nil
	}
	switch t := schema.Type.(type) {
	case string:
		return []string{t}
	case []string:
		return t
	case []any:
		out := []string{}
		for _, value := range t {
			if s, ok := value.(string); ok {
				out = append(out, s)
			}
		}
		return out
	default:
		if schema.Items != nil {
			return []string{"array"}
		}
		if len(schema.Properties) > 0 {
			return []string{"object"}
		}
		return nil
	}
}

func exportedName(value string) string {
	var words []string
	var current []rune
	flush := func() {
		if len(current) == 0 {
			return
		}
		words = append(words, string(current))
		current = nil
	}
	for _, r := range value {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			current = append(current, r)
			continue
		}
		flush()
	}
	flush()

	var b strings.Builder
	for _, part := range words {
		runes := []rune(part)
		if len(runes) == 0 {
			continue
		}
		b.WriteRune(unicode.ToUpper(runes[0]))
		for _, r := range runes[1:] {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				b.WriteRune(r)
			}
		}
	}
	out := b.String()
	if out == "" {
		out = "Generated"
	}
	if !validGoIdentifier(out) || token.Lookup(out).IsKeyword() {
		out = "Generated" + out
	}
	return out
}

func validGoIdentifier(value string) bool {
	if value == "" {
		return false
	}
	for i, r := range value {
		if i == 0 {
			if r != '_' && !unicode.IsLetter(r) {
				return false
			}
			continue
		}
		if r != '_' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// ConfigPath resolves a config file path relative to cwd.
func ConfigPath(cwd, path string) string {
	if filepath.IsAbs(path) || cwd == "" {
		return path
	}
	return filepath.Join(cwd, path)
}
