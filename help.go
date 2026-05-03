// help.go implements help text generation for commands and subcommands.
package incur

import (
	"fmt"
	"sort"
	"strings"

	helpers "github.com/smithersai/incur/internal"
)

// HelpCommand is a command row in root help output.
type HelpCommand struct {
	// Name is the command name.
	Name string
	// Description is the command description.
	Description string
}

// RootHelpOptions configures FormatRoot.
type RootHelpOptions struct {
	// Aliases are executable aliases.
	Aliases []string
	// ConfigFlag is the configured config flag.
	ConfigFlag string
	// Description is shown in the header.
	Description string
	// Version is shown in the header when set.
	Version string
	// Commands are listed as subcommands.
	Commands []HelpCommand
	// Root shows root-only integrations and global flags.
	Root bool
	// RootCommand is an optional root command.
	RootCommand *CommandDef
	// EnvSource provides current env values for root command display.
	EnvSource map[string]string
	// HideGlobalOptions hides global flags.
	HideGlobalOptions bool
}

// CommandHelpOptions configures FormatCommand.
type CommandHelpOptions struct {
	// Description is shown in the header.
	Description string
	// Version is shown in the header when set.
	Version string
	// Args is the positional arg schema.
	Args *JSONSchema
	// Env is the env schema.
	Env *JSONSchema
	// EnvSource provides current env values for display.
	EnvSource map[string]string
	// Options is the named option schema.
	Options *JSONSchema
	// Alias maps option names to short aliases.
	Alias map[string]string
	// Aliases are executable aliases.
	Aliases []string
	// Usage overrides generated usage.
	Usage string
	// Hint is shown after tables.
	Hint string
	// Examples are command examples.
	Examples []Example
	// Commands are nested commands shown after usage.
	Commands []HelpCommand
	// Root shows root-only integrations and global flags.
	Root bool
	// HideGlobalOptions hides global flags.
	HideGlobalOptions bool
	// ConfigFlag is the configured config flag.
	ConfigFlag string
}

// FormatRoot formats root or group help text.
func FormatRoot(name string, opts RootHelpOptions) string {
	description := opts.Description
	if description == "" && opts.RootCommand != nil {
		description = opts.RootCommand.Description
	}
	lines := []string{headerLine(name, description, opts.Version), ""}
	if opts.RootCommand != nil {
		commandOptions := opts.RootCommand.OptionsSchema
		commandAlias := opts.RootCommand.Alias
		if opts.RootCommand.FetchHandler != nil && commandOptions == nil {
			commandOptions = fetchOptionsSchema()
			commandAlias = fetchOptionAliases()
		}
		usage := opts.RootCommand.Usage
		if usage == "" {
			usage = usageLine(name, opts.RootCommand.ArgsSchema)
			if commandOptions != nil && len(commandOptions.Properties) > 0 {
				usage += " [options]"
			}
			if len(opts.Commands) > 0 {
				usage += " | <command>"
			}
		}
		lines = append(lines, "Usage: "+usage)

		if len(opts.Aliases) > 0 {
			lines = append(lines, "Aliases: "+strings.Join(opts.Aliases, ", "))
		}
		if opts.RootCommand.ArgsSchema != nil && len(opts.RootCommand.ArgsSchema.Properties) > 0 {
			lines = append(lines, "", "Arguments:")
			lines = append(lines, argumentRows(opts.RootCommand.ArgsSchema)...)
		}
		if commandOptions != nil && len(commandOptions.Properties) > 0 {
			lines = append(lines, "", "Options:")
			lines = append(lines, optionRows(commandOptions, commandAlias)...)
		}
		if len(opts.RootCommand.Examples) > 0 {
			lines = append(lines, "", "Examples:")
			width := 0
			for _, example := range opts.RootCommand.Examples {
				cmd := name
				if example.Command != "" {
					cmd += " " + example.Command
				}
				if len(cmd) > width {
					width = len(cmd)
				}
			}
			for _, example := range opts.RootCommand.Examples {
				cmd := name
				if example.Command != "" {
					cmd += " " + example.Command
				}
				if example.Description != "" {
					lines = append(lines, fmt.Sprintf("  %-*s  # %s", width, cmd, example.Description))
				} else {
					lines = append(lines, "  "+cmd)
				}
			}
		}
		if opts.RootCommand.Hint != "" {
			lines = append(lines, "", opts.RootCommand.Hint)
		}
		if len(opts.Commands) > 0 {
			lines = append(lines, "", "Commands:")
			lines = append(lines, commandRows(opts.Commands)...)
		}
		if opts.Root {
			lines = append(lines, integrationRows()...)
		}
		if !opts.HideGlobalOptions {
			lines = append(lines, globalOptionRows(opts.Root, opts.ConfigFlag)...)
		}
		if opts.RootCommand.EnvSchema != nil && len(opts.RootCommand.EnvSchema.Properties) > 0 {
			lines = append(lines, "", "Environment Variables:")
			lines = append(lines, envRows(opts.RootCommand.EnvSchema, opts.EnvSource)...)
		}
		return strings.TrimRight(strings.Join(lines, "\n"), "\n")
	}

	lines = append(lines, "Usage: "+name+" <command>")

	if len(opts.Aliases) > 0 {
		lines = append(lines, "Aliases: "+strings.Join(opts.Aliases, ", "))
	}
	if len(opts.Commands) > 0 {
		lines = append(lines, "", "Commands:")
		lines = append(lines, commandRows(opts.Commands)...)
	}
	if opts.Root {
		lines = append(lines, integrationRows()...)
	}
	if !opts.HideGlobalOptions {
		lines = append(lines, globalOptionRows(opts.Root, opts.ConfigFlag)...)
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// FormatCommand formats leaf command help text.
func FormatCommand(name string, opts CommandHelpOptions) string {
	lines := []string{headerLine(name, opts.Description, opts.Version), ""}
	usage := opts.Usage
	if usage == "" {
		usage = usageLine(name, opts.Args)
		if opts.Options != nil && len(opts.Options.Properties) > 0 {
			usage += " [options]"
		}
		if len(opts.Commands) > 0 {
			usage += " | <command>"
		}
	}
	lines = append(lines, "Usage: "+usage)

	if len(opts.Aliases) > 0 {
		lines = append(lines, "Aliases: "+strings.Join(opts.Aliases, ", "))
	}
	if opts.Args != nil && len(opts.Args.Properties) > 0 {
		lines = append(lines, "", "Arguments:")
		lines = append(lines, argumentRows(opts.Args)...)
	}
	if opts.Options != nil && len(opts.Options.Properties) > 0 {
		lines = append(lines, "", "Options:")
		lines = append(lines, optionRows(opts.Options, opts.Alias)...)
	}
	if len(opts.Examples) > 0 {
		lines = append(lines, "", "Examples:")
		width := 0
		for _, example := range opts.Examples {
			cmd := name
			if example.Command != "" {
				cmd += " " + example.Command
			}
			if len(cmd) > width {
				width = len(cmd)
			}
		}
		for _, example := range opts.Examples {
			cmd := name
			if example.Command != "" {
				cmd += " " + example.Command
			}
			if example.Description != "" {
				lines = append(lines, fmt.Sprintf("  %-*s  # %s", width, cmd, example.Description))
			} else {
				lines = append(lines, "  "+cmd)
			}
		}
	}
	if opts.Hint != "" {
		lines = append(lines, "", opts.Hint)
	}
	if len(opts.Commands) > 0 {
		lines = append(lines, "", "Commands:")
		lines = append(lines, commandRows(opts.Commands)...)
	}
	if !opts.HideGlobalOptions {
		lines = append(lines, globalOptionRows(opts.Root, opts.ConfigFlag)...)
	}
	if opts.Env != nil && len(opts.Env.Properties) > 0 {
		lines = append(lines, "", "Environment Variables:")
		lines = append(lines, envRows(opts.Env, opts.EnvSource)...)
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

func headerLine(name, description, version string) string {
	header := name
	if version != "" {
		header += "@" + version
	}
	if description != "" {
		header += " \u2014 " + description
	}
	return header
}

func usageLine(name string, args *JSONSchema) string {
	parts := []string{name}
	if args != nil {
		required := requiredSet(args)
		for _, key := range positionalArgKeys(args) {
			field := propertySchema(args, key)
			label := key
			if values := enumValues(field); len(values) > 0 {
				label = strings.Join(values, "|")
			}
			if _, ok := required[key]; ok {
				parts = append(parts, "<"+label+">")
			} else {
				parts = append(parts, "["+label+"]")
			}
		}
	}
	return strings.Join(parts, " ")
}

func commandRows(commands []HelpCommand) []string {
	width := 0
	for _, cmd := range commands {
		if len(cmd.Name) > width {
			width = len(cmd.Name)
		}
	}
	rows := []string{}
	for _, cmd := range commands {
		if cmd.Description == "" {
			rows = append(rows, "  "+cmd.Name)
			continue
		}
		rows = append(rows, fmt.Sprintf("  %-*s  %s", width, cmd.Name, cmd.Description))
	}
	return rows
}

func argumentRows(schema *JSONSchema) []string {
	keys := orderedPropertyKeys(schema)
	width := 0
	for _, key := range keys {
		if len(key) > width {
			width = len(key)
		}
	}
	rows := []string{}
	for _, key := range keys {
		desc := ""
		if field := propertySchema(schema, key); field != nil {
			desc = field.Description
		}
		rows = append(rows, fmt.Sprintf("  %-*s  %s", width, key, desc))
	}
	return rows
}

func optionRows(schema *JSONSchema, alias map[string]string) []string {
	type row struct {
		flag string
		desc string
	}
	rows := []row{}
	for _, key := range orderedPropertyKeys(schema) {
		field := propertySchema(schema, key)
		typ := typeLabel(field)
		flag := "--" + helpers.ToKebab(key)
		if short := alias[key]; short != "" {
			flag += ", -" + short
		}
		if typ != "boolean" {
			flag += " <" + typ + ">"
		}
		desc := optionDescription(field)
		rows = append(rows, row{flag: flag, desc: desc})
	}
	width := 0
	for _, row := range rows {
		if len(row.flag) > width {
			width = len(row.flag)
		}
	}
	out := []string{}
	for _, row := range rows {
		out = append(out, fmt.Sprintf("  %-*s  %s", width, row.flag, row.desc))
	}
	return out
}

func envRows(schema *JSONSchema, source map[string]string) []string {
	keys := orderedPropertyKeys(schema)
	width := 0
	for _, key := range keys {
		if len(key) > width {
			width = len(key)
		}
	}
	rows := []string{}
	for _, key := range keys {
		field := propertySchema(schema, key)
		parts := []string{}
		if field != nil && field.Description != "" {
			parts = append(parts, field.Description)
		}
		meta := []string{}
		if source != nil {
			if value, ok := source[key]; ok {
				meta = append(meta, "set: "+redact(value))
			}
		}
		if field != nil && field.Default != nil {
			meta = append(meta, fmt.Sprintf("default: %v", field.Default))
		}
		desc := strings.Join(parts, " ")
		if len(meta) > 0 {
			if desc != "" {
				desc += " "
			}
			desc += "(" + strings.Join(meta, ", ") + ")"
		}
		rows = append(rows, fmt.Sprintf("  %-*s  %s", width, key, desc))
	}
	return rows
}

func schemaRows(schema *JSONSchema, alias map[string]string, env map[string]string, flags bool) []string {
	required := requiredSet(schema)
	type row struct {
		name string
		typ  string
		desc string
	}
	rows := []row{}
	for _, key := range orderedPropertyKeys(schema) {
		field := propertySchema(schema, key)
		name := key
		if flags {
			name = "--" + helpers.ToKebab(key)
			if short := alias[key]; short != "" {
				name += ", -" + short
			}
		}
		if !flags {
			if _, ok := required[key]; ok {
				name = "<" + name + ">"
			} else {
				name = "[" + name + "]"
			}
		}
		typ := typeLabel(field)
		desc := fieldDescription(field)
		if env != nil {
			if value, ok := env[key]; ok {
				if desc != "" {
					desc += " "
				}
				desc += "(current: " + value + ")"
			}
		}
		rows = append(rows, row{name: name, typ: typ, desc: desc})
	}
	nameW, typeW := 0, 0
	for _, row := range rows {
		if len(row.name) > nameW {
			nameW = len(row.name)
		}
		if len(row.typ) > typeW {
			typeW = len(row.typ)
		}
	}
	out := []string{}
	for _, row := range rows {
		line := fmt.Sprintf("  %-*s  %-*s", nameW, row.name, typeW, row.typ)
		if row.desc != "" {
			line += "  " + row.desc
		}
		out = append(out, strings.TrimRight(line, " "))
	}
	return out
}

func typeLabel(schema *JSONSchema) string {
	if schema == nil {
		return "any"
	}
	if schema.XCount {
		return "count"
	}
	if values := enumValues(schema); len(values) > 0 {
		return strings.Join(values, "|")
	}
	types := schemaTypes(schema)
	if len(types) == 0 {
		return "any"
	}
	if hasType(schema, "array") && schema.Items != nil {
		return typeLabel(schema.Items) + "[]"
	}
	return strings.Join(types, "|")
}

func fieldDescription(schema *JSONSchema) string {
	if schema == nil {
		return ""
	}
	return optionDescription(schema)
}

func optionDescription(schema *JSONSchema) string {
	if schema == nil {
		return ""
	}
	parts := []string{}
	if schema.Deprecated {
		parts = append(parts, "[deprecated]")
	}
	if schema.Description != "" {
		parts = append(parts, schema.Description)
	}
	if schema.Default != nil && !(hasType(schema, "boolean") && schema.Default == false) {
		parts = append(parts, fmt.Sprintf("(default: %v)", schema.Default))
	}
	return strings.Join(parts, " ")
}

func redact(value string) string {
	if len(value) <= 4 {
		return "****"
	}
	return "****" + value[len(value)-4:]
}

func requiredSet(schema *JSONSchema) map[string]struct{} {
	required := map[string]struct{}{}
	if schema == nil {
		return required
	}
	for _, key := range schema.Required {
		required[key] = struct{}{}
	}
	return required
}

func integrationRows() []string {
	return []string{
		"",
		"Integrations:",
		"  completions  Generate shell completion script",
		"  mcp add      Register as MCP server",
		"  skills       Sync skill files to agents (add, list)",
	}
}

func globalOptionRows(root bool, configFlag string) []string {
	configFlag = strings.TrimPrefix(configFlag, "--")
	flags := []struct {
		flag string
		desc string
	}{}
	if configFlag != "" {
		flags = append(flags, struct {
			flag string
			desc string
		}{"--" + configFlag + " <path>", "Load JSON option defaults from a file"})
	}
	flags = append(flags,
		struct {
			flag string
			desc string
		}{"--filter-output <keys>", "Filter output by key paths (e.g. foo,bar.baz,a[0,3])"},
		struct {
			flag string
			desc string
		}{"--format <toon|json|yaml|md|jsonl>", "Output format"},
		struct {
			flag string
			desc string
		}{"--help", "Show help"},
		struct {
			flag string
			desc string
		}{"--llms, --llms-full", "Print LLM-readable manifest"},
	)
	if root {
		flags = append(flags, struct {
			flag string
			desc string
		}{"--mcp", "Start as MCP stdio server"})
	}
	if configFlag != "" {
		flags = append(flags, struct {
			flag string
			desc string
		}{"--no-" + configFlag, "Disable JSON option defaults for this run"})
	}
	flags = append(flags,
		struct {
			flag string
			desc string
		}{"--schema", "Show JSON Schema for command"},
		struct {
			flag string
			desc string
		}{"--token-count", "Print token count of output (instead of output)"},
		struct {
			flag string
			desc string
		}{"--token-limit <n>", "Limit output to n tokens"},
		struct {
			flag string
			desc string
		}{"--token-offset <n>", "Skip first n tokens of output"},
		struct {
			flag string
			desc string
		}{"--full-output", "Show full output envelope"},
	)
	if root {
		flags = append(flags, struct {
			flag string
			desc string
		}{"--version", "Show version"})
	}
	sort.Slice(flags, func(i, j int) bool { return flags[i].flag < flags[j].flag })
	width := 0
	for _, item := range flags {
		if len(item.flag) > width {
			width = len(item.flag)
		}
	}
	lines := []string{"", "Global Options:"}
	for _, item := range flags {
		lines = append(lines, fmt.Sprintf("  %-*s  %s", width, item.flag, item.desc))
	}
	return lines
}
