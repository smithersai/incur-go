// schema.go provides JSON Schema utilities for command validation and codegen.
package incur

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// LoadSchema loads a JSON or YAML schema file from disk.
func LoadSchema(path string) (*JSONSchema, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return ParseSchema(data)
}

// ParseSchema parses a JSON or YAML schema document.
func ParseSchema(data []byte) (*JSONSchema, error) {
	var schema JSONSchema
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("schema is empty")
	}

	if json.Valid(trimmed) {
		if err := json.Unmarshal(trimmed, &schema); err != nil {
			return nil, err
		}
		return &schema, nil
	}

	if err := yaml.Unmarshal(trimmed, &schema); err != nil {
		return nil, err
	}
	return &schema, nil
}

// IsBooleanField reports whether name resolves to a boolean property.
func (s *JSONSchema) IsBooleanField(name string) bool {
	return hasType(propertySchema(s, name), "boolean")
}

// IsArrayField reports whether name resolves to an array property.
func (s *JSONSchema) IsArrayField(name string) bool {
	return hasType(propertySchema(s, name), "array")
}

// IsCountField reports whether name resolves to a count flag property.
func (s *JSONSchema) IsCountField(name string) bool {
	field := propertySchema(s, name)
	return field != nil && field.XCount
}

// RequiredFields returns required field names in schema order.
func (s *JSONSchema) RequiredFields() []string {
	if s == nil {
		return nil
	}
	out := make([]string, len(s.Required))
	copy(out, s.Required)
	return out
}

// PropertyNames returns property names in deterministic schema order.
func (s *JSONSchema) PropertyNames() []string {
	return orderedPropertyKeys(s)
}

// EnumValues returns enum values for a property as strings.
func (s *JSONSchema) EnumValues(name string) []string {
	field := propertySchema(s, name)
	if field == nil {
		return nil
	}
	out := enumValues(field)
	sort.Strings(out)
	return out
}

// ResolveType returns a human-readable JSON Schema type for a property.
func (s *JSONSchema) ResolveType(name string) string {
	field := propertySchema(s, name)
	if field == nil {
		return ""
	}
	if field.XCount {
		return "count"
	}
	types := schemaTypes(field)
	if len(types) == 0 {
		return ""
	}
	if len(types) == 1 {
		return types[0]
	}
	return strings.Join(types, " | ")
}

// Validate validates data against schema and returns field-level errors.
func Validate(schema *JSONSchema, data map[string]any) ([]FieldError, error) {
	if schema == nil {
		return nil, nil
	}
	if data == nil {
		data = map[string]any{}
	}
	_, fieldErrs := validateObject(schema, data, "")
	if len(fieldErrs) == 0 {
		return nil, nil
	}
	return fieldErrs, validationErrorFromFields(fieldErrs)
}

// ConfigSchemaFromCli builds a JSON Schema for command config files.
func ConfigSchemaFromCli(cli *Cli) map[string]any {
	root := map[string]any{
		"$schema": "https://json-schema.org/draft/2020-12/schema",
		"type":    "object",
		"properties": map[string]any{
			"commands": map[string]any{
				"type":                 "object",
				"additionalProperties": true,
			},
			"options": map[string]any{
				"type":                 "object",
				"additionalProperties": true,
			},
		},
	}
	if cli == nil {
		return root
	}

	props := root["properties"].(map[string]any)
	if cli.rootDef != nil && cli.rootDef.OptionsSchema != nil {
		props["options"] = schemaToMap(cli.rootDef.OptionsSchema)
	}

	commandProps := map[string]any{}
	for _, entry := range cli.commands {
		collectConfigSchema(commandProps, "", entry)
	}
	props["commands"] = map[string]any{
		"type":                 "object",
		"properties":           commandProps,
		"additionalProperties": true,
	}
	return root
}

func collectConfigSchema(out map[string]any, prefix string, entry *CommandEntry) {
	if entry == nil {
		return
	}
	name := entry.Name
	if prefix != "" {
		name = prefix + " " + entry.Name
	}
	if entry.Def != nil && entry.Def.OptionsSchema != nil {
		out[name] = schemaToMap(entry.Def.OptionsSchema)
	}
	if entry.Group != nil {
		for _, child := range entry.Group.commands {
			collectConfigSchema(out, name, child)
		}
	}
}

func schemaToMap(schema *JSONSchema) map[string]any {
	if schema == nil {
		return nil
	}
	data, err := json.Marshal(schema)
	if err != nil {
		return nil
	}
	out := map[string]any{}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil
	}
	return out
}

func enumValues(schema *JSONSchema) []string {
	if schema == nil {
		return nil
	}
	out := []string{}
	for _, value := range schema.Enum {
		out = append(out, fmt.Sprint(value))
	}
	if schema.Const != nil {
		out = append(out, fmt.Sprint(schema.Const))
	}
	for _, branch := range schema.AnyOf {
		out = append(out, enumValues(branch)...)
	}
	return out
}
