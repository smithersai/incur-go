// skill.go implements skill file generation for AI agent discovery.
package incur

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// CommandInfo is command metadata used by skill and LLM manifests.
type CommandInfo struct {
	// Name is the full command path.
	Name string
	// Description describes the command.
	Description string
	// ArgsSchema describes positional args.
	ArgsSchema *JSONSchema
	// EnvSchema describes env vars.
	EnvSchema *JSONSchema
	// OptionsSchema describes named options.
	OptionsSchema *JSONSchema
	// OutputSchema describes output.
	OutputSchema *JSONSchema
	// Hint provides extra usage guidance.
	Hint string
	// Examples are usage examples.
	Examples []Example
}

// SkillFile is a generated skill file.
type SkillFile struct {
	// Dir is the skill directory name.
	Dir string
	// Name is the skill name.
	Name string
	// Description is a short description.
	Description string
	// Content is Markdown content.
	Content string
}

// Index renders a compact LLM command index.
func Index(name string, commands []CommandInfo, description string) string {
	lines := []string{
		frontmatter(name, description, name),
		"# " + name,
		"",
	}
	if description != "" {
		lines = append(lines, description, "")
	}
	lines = append(lines, "| Command | Description |", "|---|---|")
	for _, cmd := range sortedCommands(commands) {
		lines = append(lines, fmt.Sprintf("| `%s %s` | %s |", name, cmd.Name, escapePipe(cmd.Description)))
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// Generate renders a full Markdown skill document.
func Generate(name string, commands []CommandInfo, groups map[string]string) string {
	lines := []string{
		frontmatter(name, "", name),
		"# " + name,
		"",
	}
	for _, cmd := range sortedCommands(commands) {
		if desc := groups[cmd.Name]; desc != "" {
			lines = append(lines, "## "+cmd.Name, "", desc, "")
		}
		lines = append(lines, "## "+cmd.Name)
		if cmd.Description != "" {
			lines = append(lines, "", cmd.Description)
		}
		lines = append(lines, "", "```sh", name+" "+cmd.Name, "```", "")
		appendSchemaSection := func(title string, schema *JSONSchema) {
			if schema == nil || len(schema.Properties) == 0 {
				return
			}
			lines = append(lines, "### "+title, "")
			lines = append(lines, schemaMarkdownTable(schema)...)
			lines = append(lines, "")
		}
		appendSchemaSection("Arguments", cmd.ArgsSchema)
		appendSchemaSection("Options", cmd.OptionsSchema)
		appendSchemaSection("Environment", cmd.EnvSchema)
		appendSchemaSection("Output", cmd.OutputSchema)
		if len(cmd.Examples) > 0 {
			lines = append(lines, "### Examples", "")
			for _, example := range cmd.Examples {
				if example.Description != "" {
					lines = append(lines, example.Description, "")
				}
				if example.Command != "" {
					lines = append(lines, "```sh", example.Command, "```", "")
				}
			}
		}
		if cmd.Hint != "" {
			lines = append(lines, "### Hint", "", cmd.Hint, "")
		}
	}
	return strings.TrimSpace(strings.Join(lines, "\n"))
}

// Split splits commands into skill files grouped by command depth.
func Split(name string, commands []CommandInfo, depth int, groups map[string]string) []SkillFile {
	if depth <= 0 {
		depth = 1
	}
	buckets := map[string][]CommandInfo{}
	for _, cmd := range commands {
		parts := strings.Fields(cmd.Name)
		keyParts := parts
		if len(keyParts) > depth {
			keyParts = keyParts[:depth]
		}
		key := strings.Join(keyParts, "-")
		if key == "" {
			key = name
		}
		buckets[key] = append(buckets[key], cmd)
	}
	keys := make([]string, 0, len(buckets))
	for key := range buckets {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	files := make([]SkillFile, 0, len(keys))
	for _, key := range keys {
		skillName := name
		if key != name {
			skillName += "-" + key
		}
		description := groups[strings.ReplaceAll(key, "-", " ")]
		files = append(files, SkillFile{
			Dir:         skillName,
			Name:        skillName,
			Description: description,
			Content:     Generate(skillName, buckets[key], groups),
		})
	}
	return files
}

// Hash returns a stable hash of command metadata for staleness checks.
func Hash(commands []CommandInfo) string {
	type hashCommand struct {
		Name        string         `json:"name"`
		Description string         `json:"description,omitempty"`
		Args        map[string]any `json:"args,omitempty"`
		Env         map[string]any `json:"env,omitempty"`
		Options     map[string]any `json:"options,omitempty"`
		Output      map[string]any `json:"output,omitempty"`
	}
	items := []hashCommand{}
	for _, cmd := range sortedCommands(commands) {
		items = append(items, hashCommand{
			Name:        cmd.Name,
			Description: cmd.Description,
			Args:        schemaToMap(cmd.ArgsSchema),
			Env:         schemaToMap(cmd.EnvSchema),
			Options:     schemaToMap(cmd.OptionsSchema),
			Output:      schemaToMap(cmd.OutputSchema),
		})
	}
	data, _ := json.Marshal(items)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func sortedCommands(commands []CommandInfo) []CommandInfo {
	out := append([]CommandInfo{}, commands...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func frontmatter(name, description, command string) string {
	lines := []string{
		"---",
		"name: " + yamlString(name),
	}
	if description != "" {
		lines = append(lines, "description: "+yamlString(description))
	}
	if command != "" {
		lines = append(lines, "requires_bin: "+yamlString(command), "command: "+yamlString(command))
	}
	lines = append(lines, "---")
	return strings.Join(lines, "\n")
}

func schemaMarkdownTable(schema *JSONSchema) []string {
	lines := []string{"| Name | Type | Description |", "|---|---|---|"}
	for _, key := range orderedPropertyKeys(schema) {
		field := propertySchema(schema, key)
		lines = append(lines, fmt.Sprintf("| `%s` | `%s` | %s |", key, typeLabel(field), escapePipe(fieldDescription(field))))
		if field != nil && len(field.Properties) > 0 {
			for _, nested := range nestedSchemaRows(key, field) {
				lines = append(lines, nested)
			}
		}
	}
	return lines
}

func nestedSchemaRows(prefix string, schema *JSONSchema) []string {
	lines := []string{}
	for _, key := range orderedPropertyKeys(schema) {
		field := propertySchema(schema, key)
		name := prefix + "." + key
		lines = append(lines, fmt.Sprintf("| `%s` | `%s` | %s |", name, typeLabel(field), escapePipe(fieldDescription(field))))
		if field != nil && len(field.Properties) > 0 {
			lines = append(lines, nestedSchemaRows(name, field)...)
		}
	}
	return lines
}

func yamlString(value string) string {
	value = strings.ReplaceAll(value, `"`, `\"`)
	return `"` + value + `"`
}

func escapePipe(value string) string {
	return strings.ReplaceAll(value, "|", "\\|")
}
