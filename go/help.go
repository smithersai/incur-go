// help.go implements help text generation for commands and subcommands.
package incur

import (
	"fmt"
	"sort"
	"strings"

	helpers "github.com/wevm/incur-go/internal"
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
	// Description is shown in the header.
	Description string
	// Version is shown in the header when set.
	Version string
	// Commands are listed as subcommands.
	Commands []HelpCommand
	// Root is an optional root command.
	Root *CommandDef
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
	// HideGlobalOptions hides global flags.
	HideGlobalOptions bool
	// ConfigFlag is the configured config flag.
	ConfigFlag string
}

// FormatRoot formats root or group help text.
func FormatRoot(name string, opts RootHelpOptions) string {
	lines := []string{headerLine(name, opts.Description, opts.Version), ""}
	usage := name
	if len(opts.Commands) > 0 {
		usage += " <command>"
	}
	lines = append(lines, "Usage: "+usage, "")

	if len(opts.Commands) > 0 {
		lines = append(lines, "Commands:")
		lines = append(lines, commandRows(opts.Commands)...)
		lines = append(lines, "")
	}

	if opts.Root != nil {
		cmd := FormatCommand(name, CommandHelpOptions{
			Description:       opts.Root.Description,
			Version:           opts.Version,
			Args:              opts.Root.ArgsSchema,
			Env:               opts.Root.EnvSchema,
			Options:           opts.Root.OptionsSchema,
			Alias:             opts.Root.Alias,
			Hint:              opts.Root.Hint,
			Examples:          opts.Root.Examples,
			HideGlobalOptions: true,
		})
		lines = append(lines, strings.TrimSpace(cmd), "")
	}

	lines = append(lines, builtinCommandRows()...)
	if !opts.HideGlobalOptions {
		lines = append(lines, globalOptionRows("")...)
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

// FormatCommand formats leaf command help text.
func FormatCommand(name string, opts CommandHelpOptions) string {
	lines := []string{headerLine(name, opts.Description, opts.Version), ""}
	usage := opts.Usage
	if usage == "" {
		usage = usageLine(name, opts.Args)
	}
	lines = append(lines, "Usage: "+usage, "")

	if len(opts.Aliases) > 0 {
		lines = append(lines, "Aliases: "+strings.Join(opts.Aliases, ", "), "")
	}
	if len(opts.Commands) > 0 {
		lines = append(lines, "Commands:")
		lines = append(lines, commandRows(opts.Commands)...)
		lines = append(lines, "")
	}
	if opts.Args != nil && len(opts.Args.Properties) > 0 {
		lines = append(lines, "Arguments:")
		lines = append(lines, schemaRows(opts.Args, nil, nil, false)...)
		lines = append(lines, "")
	}
	if opts.Options != nil && len(opts.Options.Properties) > 0 {
		lines = append(lines, "Options:")
		lines = append(lines, schemaRows(opts.Options, opts.Alias, nil, true)...)
		lines = append(lines, "")
	}
	if opts.Env != nil && len(opts.Env.Properties) > 0 {
		lines = append(lines, "Environment:")
		lines = append(lines, schemaRows(opts.Env, nil, opts.EnvSource, false)...)
		lines = append(lines, "")
	}
	if len(opts.Examples) > 0 {
		lines = append(lines, "Examples:")
		for _, example := range opts.Examples {
			if example.Description != "" {
				lines = append(lines, "  "+example.Description)
			}
			if example.Command != "" {
				lines = append(lines, "  "+example.Command)
			}
		}
		lines = append(lines, "")
	}
	if opts.Hint != "" {
		lines = append(lines, opts.Hint, "")
	}
	if !opts.HideGlobalOptions {
		lines = append(lines, globalOptionRows(opts.ConfigFlag)...)
	}
	return strings.TrimRight(strings.Join(lines, "\n"), "\n")
}

func headerLine(name, description, version string) string {
	header := name
	if version != "" {
		header += " " + version
	}
	if description != "" {
		header += " - " + description
	}
	return header
}

func usageLine(name string, args *JSONSchema) string {
	parts := []string{name}
	if args != nil {
		required := requiredSet(args)
		for _, key := range positionalArgKeys(args) {
			label := helpers.ToKebab(key)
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
	sort.Slice(commands, func(i, j int) bool { return commands[i].Name < commands[j].Name })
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
	parts := []string{}
	if schema.Description != "" {
		parts = append(parts, schema.Description)
	}
	if schema.Default != nil {
		parts = append(parts, fmt.Sprintf("(default: %v)", schema.Default))
	}
	if schema.Deprecated {
		parts = append(parts, "(deprecated)")
	}
	return strings.Join(parts, " ")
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

func builtinCommandRows() []string {
	return []string{
		"Built-in Commands:",
		"  completions  Generate shell completion script",
		"  mcp add      Register as MCP server",
		"  skills add   Sync skill files to agents",
		"  skills list  List skills",
		"",
	}
}

func globalOptionRows(configFlag string) []string {
	if configFlag == "" {
		configFlag = "--config"
	}
	return []string{
		"Global Options:",
		"  --filter-output <keys>              Filter output by key paths",
		"  --format <toon|json|yaml|md|jsonl>  Output format",
		"  --help, -h                          Show help",
		"  --json                              Output JSON",
		"  --llms, --llms-full                 Print LLM-readable manifest",
		"  --mcp                               Start as MCP stdio server",
		"  --schema                            Show JSON Schema for command",
		"  --token-count                       Print token count instead of output",
		"  --token-limit <n>                   Limit output to n tokens",
		"  --token-offset <n>                  Skip first n tokens",
		"  --full-output                       Show full output envelope",
		"  --version                           Show version",
		"  " + configFlag + " <path>                    Load config from path",
	}
}
