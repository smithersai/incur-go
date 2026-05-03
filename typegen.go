// typegen.go implements TypeScript declaration generation for registered commands.
package incur

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// TypegenFromCli generates a TypeScript module augmentation for a CLI's commands.
func TypegenFromCli(cli *Cli) (string, error) {
	if cli == nil {
		return "", fmt.Errorf("nil cli")
	}
	entries := collectTypegenEntries(cli.commands, nil)
	lines := []string{"declare module 'incur' {", "  interface Register {", "    commands: {"}
	for _, entry := range entries {
		lines = append(lines, fmt.Sprintf("      '%s': { args: %s; options: %s }", entry.Name, typegenSchemaToType(entry.Args), typegenSchemaToType(entry.Options)))
	}
	lines = append(lines, "    }", "  }", "}", "")
	return strings.Join(lines, "\n"), nil
}

type typegenEntry struct {
	Name    string
	Args    *JSONSchema
	Options *JSONSchema
}

func collectTypegenEntries(commands map[string]*CommandEntry, prefix []string) []typegenEntry {
	out := []typegenEntry{}
	for _, name := range canonicalCommandNames(commands) {
		entry := commands[name]
		path := append(append([]string{}, prefix...), name)
		if entry.Def != nil {
			out = append(out, typegenEntry{
				Name:    strings.Join(path, " "),
				Args:    entry.Def.ArgsSchema,
				Options: entry.Def.OptionsSchema,
			})
		}
		if entry.Group != nil {
			out = append(out, collectTypegenEntries(entry.Group.commands, path)...)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func typegenSchemaToType(schema *JSONSchema) string {
	if schema == nil || len(schema.Properties) == 0 {
		return "{}"
	}
	required := requiredSet(schema)
	parts := []string{}
	for _, key := range orderedPropertyKeys(schema) {
		optional := "?"
		if _, ok := required[key]; ok {
			optional = ""
		}
		parts = append(parts, fmt.Sprintf("%s%s: %s", typegenPropertyName(key), optional, typegenResolveType(propertySchema(schema, key), schema.Defs)))
	}
	if len(parts) == 0 {
		return "{}"
	}
	return "{ " + strings.Join(parts, "; ") + " }"
}

func typegenResolveType(schema *JSONSchema, defs map[string]*JSONSchema) string {
	if schema == nil {
		return "unknown"
	}
	if schema.Ref != "" {
		name := strings.TrimPrefix(schema.Ref, "#/$defs/")
		if resolved := defs[name]; resolved != nil {
			return typegenResolveType(resolved, defs)
		}
		return "unknown"
	}
	if schema.Const != nil {
		return typegenLiteral(schema.Const)
	}
	if len(schema.Enum) > 0 {
		values := make([]string, len(schema.Enum))
		for i, value := range schema.Enum {
			values[i] = typegenLiteral(value)
		}
		return strings.Join(values, " | ")
	}
	if len(schema.AnyOf) > 0 {
		types := make([]string, len(schema.AnyOf))
		for i, branch := range schema.AnyOf {
			types[i] = typegenResolveType(branch, defs)
		}
		return strings.Join(types, " | ")
	}

	types := schemaTypes(schema)
	if len(types) > 1 {
		values := make([]string, len(types))
		for i, typ := range types {
			values[i] = typegenResolveType(&JSONSchema{
				Type:       typ,
				Properties: schema.Properties,
				Required:   schema.Required,
				Items:      schema.Items,
				Defs:       schema.Defs,
			}, defs)
		}
		return strings.Join(values, " | ")
	}
	if len(types) == 0 {
		return "unknown"
	}

	switch types[0] {
	case "string":
		return "string"
	case "number", "integer":
		return "number"
	case "boolean":
		return "boolean"
	case "null":
		return "null"
	case "array":
		itemType := "unknown"
		if schema.Items != nil {
			itemType = typegenResolveType(schema.Items, defs)
		}
		if strings.Contains(itemType, " | ") {
			return "(" + itemType + ")[]"
		}
		return itemType + "[]"
	case "object":
		if len(schema.Properties) == 0 {
			return "{}"
		}
		required := requiredSet(schema)
		parts := []string{}
		for _, key := range orderedPropertyKeys(schema) {
			optional := "?"
			if _, ok := required[key]; ok {
				optional = ""
			}
			parts = append(parts, fmt.Sprintf("%s%s: %s", typegenPropertyName(key), optional, typegenResolveType(propertySchema(schema, key), schema.Defs)))
		}
		return "{ " + strings.Join(parts, "; ") + " }"
	default:
		return "unknown"
	}
}

func typegenPropertyName(key string) string {
	if isTypeScriptIdentifier(key) {
		return key
	}
	return typegenLiteral(key)
}

func isTypeScriptIdentifier(value string) bool {
	if value == "" {
		return false
	}
	for i, r := range value {
		if i == 0 {
			if r != '_' && r != '$' && (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') {
				return false
			}
			continue
		}
		if r != '_' && r != '$' && (r < 'A' || r > 'Z') && (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return false
		}
	}
	return true
}

func typegenLiteral(value any) string {
	data, err := json.Marshal(value)
	if err != nil {
		return "unknown"
	}
	return string(data)
}
