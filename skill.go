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
	lines := []string{"# " + name}
	if description != "" {
		lines = append(lines, "", description)
	}
	lines = append(lines, "")
	lines = append(lines, "| Command | Description |", "|---------|-------------|")
	for _, cmd := range commands {
		lines = append(lines, fmt.Sprintf("| `%s` | %s |", commandSignature(name, cmd), escapePipe(cmd.Description)))
	}
	lines = append(lines, "", fmt.Sprintf("Run `%s --llms-full` for full manifest. Run `%s <command> --schema` for argument details.", name, name))
	return strings.Join(lines, "\n")
}

// Generate renders a full Markdown skill document.
func Generate(name string, commands []CommandInfo, groups map[string]string) string {
	if len(groups) == 0 {
		sections := make([]string, len(commands))
		for i, cmd := range commands {
			sections[i] = renderCommandBody(name, cmd, 1)
		}
		return strings.Join(sections, "\n\n")
	}

	sections := []string{"# " + name}
	lastGroup := ""
	for _, cmd := range commands {
		segment := ""
		if cmd.Name != "" {
			segment = strings.Fields(cmd.Name)[0]
		}
		if segment != lastGroup {
			lastGroup = segment
			if segment != "" {
				heading := "## " + name + " " + segment
				if desc := groups[segment]; desc != "" {
					heading += "\n\n" + desc
				}
				sections = append(sections, heading)
			}
		}
		level := 2
		if segment != "" {
			level = 3
		}
		sections = append(sections, renderCommandBody(name, cmd, level))
	}
	return strings.Join(sections, "\n\n")
}

// Split splits commands into skill files grouped by command depth.
func Split(name string, commands []CommandInfo, depth int, groups map[string]string) []SkillFile {
	if groups == nil {
		groups = map[string]string{}
	}
	if depth == 0 {
		content, description := renderGroup(name, name, commands, groups, name)
		return []SkillFile{{Dir: "", Name: slugify(name), Description: description, Content: content}}
	}

	buckets := map[string][]CommandInfo{}
	for _, cmd := range commands {
		key := slugify(name)
		if cmd.Name != "" {
			parts := strings.Fields(cmd.Name)
			keyParts := parts
			if len(keyParts) > depth {
				keyParts = keyParts[:depth]
			}
			key = strings.Join(keyParts, "-")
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
		cmds := buckets[key]
		first := cmds[0]
		prefix := ""
		if first.Name != "" {
			parts := strings.Fields(first.Name)
			if len(parts) > depth {
				parts = parts[:depth]
			}
			prefix = strings.Join(parts, " ")
		}
		title := name
		if prefix != "" {
			title += " " + prefix
		}
		content, description := renderGroup(name, title, cmds, groups, firstNonEmpty(prefix, name))
		files = append(files, SkillFile{
			Dir:         key,
			Name:        slugify(title),
			Description: description,
			Content:     content,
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
	for _, cmd := range commands {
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
	return hex.EncodeToString(sum[:])[:16]
}

func commandSignature(cli string, cmd CommandInfo) string {
	base := cli
	if cmd.Name != "" {
		base += " " + cmd.Name
	}
	if cmd.ArgsSchema == nil {
		return base
	}
	parts := []string{base}
	required := requiredSet(cmd.ArgsSchema)
	for _, key := range orderedPropertyKeys(cmd.ArgsSchema) {
		if _, ok := required[key]; ok {
			parts = append(parts, "<"+key+">")
		} else {
			parts = append(parts, "["+key+"]")
		}
	}
	return strings.Join(parts, " ")
}

func renderGroup(cli string, title string, cmds []CommandInfo, groups map[string]string, prefix string) (string, string) {
	groupDesc := ""
	if prefix != "" {
		groupDesc = groups[prefix]
	}
	fallbackDesc := ""
	if len(cmds) == 1 {
		fallbackDesc = cmds[0].Description
	}
	desc := firstNonEmpty(groupDesc, fallbackDesc)
	description := ""
	if desc != "" {
		description = strings.TrimSuffix(desc, ".") + fmt.Sprintf(". Run `%s --help` for usage details.", title)
	} else {
		description = fmt.Sprintf("Run `%s --help` for usage details.", title)
	}

	fm := []string{
		"---",
		"name: " + yamlScalar(slugify(title)),
		"description: " + yamlScalar(description),
		"requires_bin: " + yamlScalar(cli),
		"command: " + yamlScalar(title),
		"---",
	}
	bodies := make([]string, len(cmds))
	for i, cmd := range cmds {
		bodies[i] = renderCommandBody(cli, cmd, 1)
	}
	return strings.Join(fm, "\n") + "\n\n" + strings.Join(bodies, "\n\n---\n\n"), description
}

func renderCommandBody(cli string, cmd CommandInfo, level int) string {
	fullName := cli
	if cmd.Name != "" {
		fullName += " " + cmd.Name
	}
	prefix := strings.Repeat("#", level)
	sections := []string{prefix + " " + fullName}
	if cmd.Description != "" {
		sections[0] += "\n\n" + cmd.Description
	}
	sub := strings.Repeat("#", level+1)

	if cmd.ArgsSchema != nil && len(cmd.ArgsSchema.Properties) > 0 {
		sections = append(sections, sub+" Arguments\n\n"+argumentMarkdownTable(cmd.ArgsSchema))
	}
	if cmd.EnvSchema != nil && len(cmd.EnvSchema.Properties) > 0 {
		sections = append(sections, sub+" Environment Variables\n\n"+envMarkdownTable(cmd.EnvSchema))
	}
	if cmd.OptionsSchema != nil && len(cmd.OptionsSchema.Properties) > 0 {
		sections = append(sections, sub+" Options\n\n"+optionsMarkdownTable(cmd.OptionsSchema))
	}
	if cmd.OutputSchema != nil {
		if table := outputMarkdownTable(cmd.OutputSchema, ""); table != "" {
			sections = append(sections, sub+" Output\n\n"+table)
		} else {
			sections = append(sections, sub+" Output\n\nType: `"+skillTypeName(cmd.OutputSchema)+"`")
		}
	}
	if len(cmd.Examples) > 0 {
		lines := []string{}
		for _, example := range cmd.Examples {
			item := ""
			if example.Description != "" {
				item += "# " + example.Description + "\n"
			}
			item += cli
			if example.Command != "" {
				item += " " + example.Command
			}
			lines = append(lines, item)
		}
		sections = append(sections, sub+" Examples\n\n```sh\n"+strings.Join(lines, "\n\n")+"\n```")
	}
	if cmd.Hint != "" {
		sections = append(sections, "> "+cmd.Hint)
	}
	return strings.Join(sections, "\n\n")
}

func argumentMarkdownTable(schema *JSONSchema) string {
	lines := []string{"| Name | Type | Required | Description |", "|------|------|----------|-------------|"}
	required := requiredSet(schema)
	for _, key := range orderedPropertyKeys(schema) {
		field := propertySchema(schema, key)
		req := "no"
		if _, ok := required[key]; ok {
			req = "yes"
		}
		lines = append(lines, fmt.Sprintf("| `%s` | `%s` | %s | %s |", key, skillTypeName(field), req, escapePipe(schemaDescription(field))))
	}
	return strings.Join(lines, "\n")
}

func envMarkdownTable(schema *JSONSchema) string {
	lines := []string{"| Name | Type | Required | Default | Description |", "|------|------|----------|---------|-------------|"}
	required := requiredSet(schema)
	for _, key := range orderedPropertyKeys(schema) {
		field := propertySchema(schema, key)
		req := "no"
		if _, ok := required[key]; ok {
			req = "yes"
		}
		lines = append(lines, fmt.Sprintf("| `%s` | `%s` | %s | %s | %s |", key, skillTypeName(field), req, markdownDefault(field), escapePipe(schemaDescription(field))))
	}
	return strings.Join(lines, "\n")
}

func optionsMarkdownTable(schema *JSONSchema) string {
	lines := []string{"| Flag | Type | Default | Description |", "|------|------|---------|-------------|"}
	for _, key := range orderedPropertyKeys(schema) {
		field := propertySchema(schema, key)
		desc := schemaDescription(field)
		if field != nil && field.Deprecated {
			desc = "**Deprecated.** " + desc
		}
		lines = append(lines, fmt.Sprintf("| `--%s` | `%s` | %s | %s |", key, skillTypeName(field), markdownDefault(field), escapePipe(desc)))
	}
	return strings.Join(lines, "\n")
}

func outputMarkdownTable(schema *JSONSchema, prefix string) string {
	if schema == nil || !hasType(schema, "object") || len(schema.Properties) == 0 {
		return ""
	}
	lines := []string{"| Field | Type | Required | Description |", "|-------|------|----------|-------------|"}
	lines = append(lines, outputMarkdownRows(schema, prefix)...)
	return strings.Join(lines, "\n")
}

func outputMarkdownRows(schema *JSONSchema, prefix string) []string {
	required := requiredSet(schema)
	lines := []string{}
	for _, key := range orderedPropertyKeys(schema) {
		field := propertySchema(schema, key)
		name := key
		if prefix != "" {
			name = prefix + "." + key
		}
		req := "no"
		if _, ok := required[key]; ok {
			req = "yes"
		}
		lines = append(lines, fmt.Sprintf("| `%s` | `%s` | %s | %s |", name, skillTypeName(field), req, escapePipe(schemaDescription(field))))
		if field == nil {
			continue
		}
		if hasType(field, "object") && len(field.Properties) > 0 {
			lines = append(lines, outputMarkdownRows(field, name)...)
		}
		if hasType(field, "array") && field.Items != nil && hasType(field.Items, "object") && len(field.Items.Properties) > 0 {
			lines = append(lines, outputMarkdownRows(field.Items, name+"[]")...)
		}
	}
	return lines
}

func schemaDescription(schema *JSONSchema) string {
	if schema == nil {
		return ""
	}
	return schema.Description
}

func markdownDefault(schema *JSONSchema) string {
	if schema == nil || schema.Default == nil {
		return ""
	}
	return "`" + fmt.Sprint(schema.Default) + "`"
}

func skillTypeName(schema *JSONSchema) string {
	if schema == nil {
		return "unknown"
	}
	types := schemaTypes(schema)
	if len(types) == 0 {
		return "unknown"
	}
	if len(types) == 1 {
		if types[0] == "integer" {
			return "number"
		}
		return types[0]
	}
	return strings.Join(types, "|")
}

func slugify(value string) string {
	value = strings.ToLower(value)
	var b strings.Builder
	lastDash := false
	for _, r := range value {
		if r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-' {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	return strings.Trim(b.String(), "-")
}

func yamlScalar(value string) string {
	if value == "" {
		return `""`
	}
	if strings.Contains(value, ": ") || strings.ContainsAny(value, "\n#\"'") || strings.HasPrefix(value, " ") || strings.HasSuffix(value, " ") {
		return yamlQuoted(value)
	}
	return value
}

func yamlQuoted(value string) string {
	value = strings.ReplaceAll(value, `"`, `\"`)
	return `"` + value + `"`
}

func escapePipe(value string) string {
	return strings.ReplaceAll(value, "|", "\\|")
}
