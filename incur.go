// Package incur provides a CLI framework for building agent-friendly command-line tools.
// It supports multiple output formats, MCP integration, HTTP serving, and shell completions.
package incur

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	helpers "github.com/smithersai/incur/internal"
	"golang.org/x/term"
)

// OutputPolicy controls whether successful output is printed for humans, agents, or both.
type OutputPolicy string

const (
	// OutputPolicyAgentOnly prints command data for non-TTY/agent consumers by default.
	OutputPolicyAgentOnly OutputPolicy = "agent-only"
	// OutputPolicyAll prints command data for every consumer.
	OutputPolicyAll OutputPolicy = "all"
)

// Option configures a Cli.
type Option func(*Cli)

// Cli is the root command router and command execution surface.
type Cli struct {
	name         string
	description  string
	version      string
	aliases      []string
	commands     map[string]*CommandEntry
	middlewares  []MiddlewareFunc
	rootDef      *CommandDef
	rootOptions  *JSONSchema
	envSchema    *JSONSchema
	varsSchema   *JSONSchema
	config       ConfigOptions
	sync         SyncOptions
	mcp          RegisterOptions
	defaultFmt   Format
	outputPolicy OutputPolicy
}

// CommandEntry is a registered command tree node.
type CommandEntry struct {
	// Name is the canonical segment name.
	Name string
	// Description is shown in help, skills, and completions.
	Description string
	// Def is set for leaf commands.
	Def *CommandDef
	// Group is set for command groups.
	Group *Cli
	// AliasTarget points to the canonical command name when this is an alias entry.
	AliasTarget string
}

// ConfigLoader loads command config defaults from an optional path.
type ConfigLoader func(path string) (map[string]any, error)

// ConfigOptions configures config file loading.
type ConfigOptions struct {
	// Enabled enables config discovery and loading.
	Enabled bool
	// Files is the ordered list of config files to search.
	Files []string
	// Flag is the override flag name, defaulting to "--config".
	Flag string
	// Loader replaces JSON file parsing when set.
	Loader ConfigLoader
}

// ServeOptions configures ServeWithOptions.
type ServeOptions struct {
	// Stdin provides input for streaming built-ins such as --mcp.
	Stdin io.Reader
	// Stdout receives normal command output.
	Stdout io.Writer
	// Stderr receives diagnostics.
	Stderr io.Writer
	// Env overrides process environment values.
	Env map[string]string
	// Cwd overrides the current working directory for config discovery.
	Cwd string
	// DisplayName overrides the rendered command name.
	DisplayName string
	// Human overrides TTY detection for readable human output.
	Human *bool
}

type builtinFlags struct {
	filtered       []string
	format         Format
	formatExplicit bool
	fullOutput     bool
	help           bool
	version        bool
	llms           bool
	llmsFull       bool
	mcp            bool
	schema         bool
	filter         string
	tokenLimit     *int
	tokenOffset    *int
	tokenCount     bool
	configPath     string
	noConfig       bool
}

// New creates a CLI.
func New(name string, opts ...Option) *Cli {
	cli := &Cli{
		name:       name,
		commands:   map[string]*CommandEntry{},
		defaultFmt: FormatTOON,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(cli)
		}
	}
	return cli
}

// WithDescription sets the CLI description.
func WithDescription(description string) Option {
	return func(c *Cli) { c.description = description }
}

// WithVersion sets the CLI version.
func WithVersion(version string) Option {
	return func(c *Cli) { c.version = version }
}

// WithAliases sets executable aliases for help and completions.
func WithAliases(aliases ...string) Option {
	return func(c *Cli) { c.aliases = append([]string{}, aliases...) }
}

// WithMiddleware appends CLI-level middleware.
func WithMiddleware(middlewares ...MiddlewareFunc) Option {
	return func(c *Cli) { c.middlewares = append(c.middlewares, middlewares...) }
}

// WithEnv sets the CLI-level environment schema.
func WithEnv(schema *JSONSchema) Option {
	return func(c *Cli) { c.envSchema = schema }
}

// WithVars sets the CLI-level middleware vars schema.
func WithVars(schema *JSONSchema) Option {
	return func(c *Cli) { c.varsSchema = schema }
}

// WithConfig enables config files and sets optional search paths.
func WithConfig(files ...string) Option {
	return func(c *Cli) {
		c.config.Enabled = true
		c.config.Files = append([]string{}, files...)
		if len(c.config.Files) == 0 {
			c.config.Files = []string{c.name + ".json"}
		}
		if c.config.Flag == "" {
			c.config.Flag = "--config"
		}
	}
}

// WithConfigFlag changes the config override flag.
func WithConfigFlag(flag string) Option {
	return func(c *Cli) {
		c.config.Enabled = true
		c.config.Flag = flag
	}
}

// WithConfigOptions enables config loading with explicit options.
func WithConfigOptions(opts ConfigOptions) Option {
	return func(c *Cli) {
		c.config = opts
		c.config.Enabled = true
		if c.config.Files == nil {
			c.config.Files = []string{c.name + ".json"}
		}
	}
}

// WithFormat sets the default output format.
func WithFormat(format Format) Option {
	return func(c *Cli) { c.defaultFmt = format }
}

// WithOutputPolicy sets the default output policy.
func WithOutputPolicy(policy OutputPolicy) Option {
	return func(c *Cli) { c.outputPolicy = policy }
}

// WithRootCommand sets the root command definition.
func WithRootCommand(def *CommandDef) Option {
	return func(c *Cli) {
		c.rootDef = def
		if def != nil {
			c.rootOptions = def.OptionsSchema
		}
	}
}

// WithMCP configures MCP registration defaults.
func WithMCP(opts RegisterOptions) Option {
	return func(c *Cli) { c.mcp = opts }
}

// WithSync configures skill syncing defaults.
func WithSync(opts SyncOptions) Option {
	return func(c *Cli) { c.sync = opts }
}

// Name returns the CLI name.
func (c *Cli) Name() string {
	if c == nil {
		return ""
	}
	return c.name
}

func (c *Cli) detectDisplayName() string {
	if c == nil {
		return ""
	}
	for _, raw := range []string{argAt(0), argAt(1)} {
		base := filepath.Base(raw)
		if base == c.name || containsString(c.aliases, base) {
			return base
		}
	}
	return c.name
}

func argAt(index int) string {
	if index < 0 || index >= len(os.Args) {
		return ""
	}
	return os.Args[index]
}

func containsString(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

// Command registers a leaf command. Space-separated names create nested groups.
func (c *Cli) Command(name string, def *CommandDef) *Cli {
	if c == nil {
		return c
	}
	if def == nil {
		def = &CommandDef{}
	}
	parts := splitCommandName(name)
	if len(parts) == 0 {
		c.rootDef = def
		c.rootOptions = def.OptionsSchema
		return c
	}
	if len(parts) > 1 {
		group := c.ensureGroup(parts[0])
		group.Command(strings.Join(parts[1:], " "), def)
		return c
	}

	segment := parts[0]
	def.Name = firstNonEmpty(def.Name, segment)
	entry := &CommandEntry{
		Name:        segment,
		Description: def.Description,
		Def:         def,
	}
	c.commands[segment] = entry
	for _, alias := range def.Aliases {
		if alias != "" {
			c.commands[alias] = &CommandEntry{Name: alias, AliasTarget: segment}
		}
	}
	return c
}

// Group registers a sub-CLI.
func (c *Cli) Group(name string, sub *Cli) *Cli {
	if c == nil {
		return c
	}
	parts := splitCommandName(name)
	if len(parts) == 0 {
		return c
	}
	if len(parts) > 1 {
		group := c.ensureGroup(parts[0])
		group.Group(strings.Join(parts[1:], " "), sub)
		return c
	}
	if sub == nil {
		sub = New(parts[0])
	}
	sub.name = firstNonEmpty(sub.name, parts[0])
	c.commands[parts[0]] = &CommandEntry{
		Name:        parts[0],
		Description: sub.description,
		Group:       sub,
	}
	for _, alias := range sub.aliases {
		if alias != "" {
			c.commands[alias] = &CommandEntry{Name: alias, AliasTarget: parts[0]}
		}
	}
	return c
}

// Use appends CLI-level middleware.
func (c *Cli) Use(mw MiddlewareFunc) *Cli {
	if c != nil && mw != nil {
		c.middlewares = append(c.middlewares, mw)
	}
	return c
}

// Serve executes the CLI with argv and writes to standard streams.
func (c *Cli) Serve(argv []string) error {
	return c.ServeWithOptions(argv, ServeOptions{})
}

// ServeWithOptions executes the CLI with testable IO/environment overrides.
func (c *Cli) ServeWithOptions(argv []string, opts ServeOptions) error {
	if c == nil {
		return fmt.Errorf("nil cli")
	}
	stdout := opts.Stdout
	if stdout == nil {
		stdout = os.Stdout
	}
	stderr := opts.Stderr
	if stderr == nil {
		stderr = os.Stderr
	}

	displayName := opts.DisplayName
	if displayName == "" {
		displayName = c.detectDisplayName()
	}
	flags, err := parseBuiltinFlags(argv, c.config)
	if err != nil {
		return writeError(stdout, err, FormatTOON, false)
	}
	if flags.format == "" {
		flags.format = c.defaultFmt
	}
	if flags.format == "" {
		flags.format = FormatTOON
	}
	human := false
	if opts.Human != nil {
		human = *opts.Human
	} else if file, ok := stdout.(*os.File); ok {
		human = term.IsTerminal(int(file.Fd()))
	}
	envSource := helpEnvSource(opts.Env)

	if flags.mcp {
		return ServeMCP(c.name, c.version, c.commands, MCPOptions{Cli: c, Reader: opts.Stdin, Writer: stdout})
	}

	if shell := os.Getenv("COMPLETE"); shell != "" {
		words := flags.filtered
		if i := indexOf(words, "--"); i != -1 {
			words = words[i+1:]
		}
		if len(words) == 0 {
			names := append([]string{c.name}, c.aliases...)
			lines := make([]string, 0, len(names))
			for _, name := range names {
				lines = append(lines, Register(Shell(shell), name))
			}
			_, _ = fmt.Fprintln(stdout, strings.Join(lines, "\n"))
			return nil
		}
		index := len(words) - 1
		if raw := os.Getenv("_COMPLETE_INDEX"); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil {
				index = n
			}
		}
		candidates := Complete(c.commands, c.rootDef, words, index)
		addBuiltinCompletions(&candidates, words, index)
		out := FormatCandidates(Shell(shell), candidates)
		if out != "" {
			_, _ = fmt.Fprintln(stdout, out)
		}
		return nil
	}

	if len(flags.filtered) > 0 {
		if handled, err := c.handleBuiltin(stdout, flags, displayName, human); handled || err != nil {
			return err
		}
	}

	if flags.llms || flags.llmsFull {
		commands, groups, scopedName, scopedDescription := c.collectSkillScope(flags.filtered)
		if flags.llmsFull {
			if !flags.formatExplicit || flags.format == FormatMarkdown {
				_, _ = fmt.Fprintln(stdout, Generate(scopedName, commands, groups))
			} else {
				_, _ = fmt.Fprintln(stdout, mustFormat(buildManifest(commands), flags.format))
			}
			return nil
		}
		if !flags.formatExplicit || flags.format == FormatMarkdown {
			_, _ = fmt.Fprintln(stdout, Index(scopedName, commands, scopedDescription))
		} else {
			_, _ = fmt.Fprintln(stdout, mustFormat(buildIndexManifest(commands), flags.format))
		}
		return nil
	}

	resolved := c.resolve(flags.filtered)
	if flags.schema {
		resolved = c.resolveForSchema(flags.filtered)
		if resolved.errorToken != "" {
			return c.writeSchemaCommandNotFound(stdout, resolved, displayName)
		}
		if resolved.group != nil && resolved.entry == nil {
			_, _ = fmt.Fprintln(stdout, c.formatGroupHelp(displayName, resolved))
			return nil
		}
		if resolved.entry == nil {
			_, _ = fmt.Fprintln(stdout, FormatRoot(displayName, RootHelpOptions{
				Aliases:     c.aliases,
				ConfigFlag:  c.config.Flag,
				Description: c.description,
				Version:     c.version,
				Commands:    collectHelpCommands(c.commands),
				Root:        true,
				RootCommand: c.rootDef,
				EnvSource:   envSource,
			}))
			return nil
		}
		schema := commandSchema(resolved.entry)
		_, _ = fmt.Fprintln(stdout, mustFormat(schema, flags.format))
		return nil
	}

	if flags.version && !flags.help {
		if c.version != "" {
			_, _ = fmt.Fprintln(stdout, c.version)
		}
		return nil
	}

	if flags.help || resolved.entry == nil && len(flags.filtered) == 0 && c.rootDef == nil {
		if len(flags.filtered) == 0 {
			_, _ = fmt.Fprintln(stdout, FormatRoot(displayName, RootHelpOptions{
				Aliases:     c.aliases,
				ConfigFlag:  c.config.Flag,
				Description: c.description,
				Version:     c.version,
				Commands:    collectHelpCommands(c.commands),
				Root:        true,
				RootCommand: c.rootDef,
				EnvSource:   envSource,
			}))
			return nil
		}
		if resolved.entry != nil && resolved.entry.Def != nil {
			options := resolved.entry.Def.OptionsSchema
			alias := resolved.entry.Def.Alias
			if resolved.entry.Def.FetchHandler != nil && options == nil {
				options = fetchOptionsSchema()
				alias = fetchOptionAliases()
			}
			_, _ = fmt.Fprintln(stdout, FormatCommand(displayName+" "+strings.Join(resolved.path, " "), CommandHelpOptions{
				Description: resolved.entry.Def.Description,
				Args:        resolved.entry.Def.ArgsSchema,
				Options:     options,
				Env:         resolved.entry.Def.EnvSchema,
				EnvSource:   envSource,
				Alias:       alias,
				Aliases:     resolved.entry.Def.Aliases,
				Examples:    resolved.entry.Def.Examples,
				Hint:        resolved.entry.Def.Hint,
				Usage:       resolved.entry.Def.Usage,
				Version:     c.version,
			}))
			return nil
		}
		if resolved.group != nil && resolved.errorToken == "" && len(resolved.path) > 0 {
			_, _ = fmt.Fprintln(stdout, c.formatGroupHelp(displayName, resolved))
			return nil
		}
		_, _ = fmt.Fprintln(stdout, FormatRoot(displayName, RootHelpOptions{
			Aliases:     c.aliases,
			ConfigFlag:  c.config.Flag,
			Description: c.description,
			Version:     c.version,
			Commands:    collectHelpCommands(c.commands),
			Root:        true,
			RootCommand: c.rootDef,
			EnvSource:   envSource,
		}))
		return nil
	}

	if resolved.group != nil && resolved.errorToken == "" && resolved.entry == nil {
		_, _ = fmt.Fprintln(stdout, c.formatGroupHelp(displayName, resolved))
		return nil
	}

	if resolved.entry == nil {
		return c.writeCommandNotFound(stdout, flags, displayName, resolved, human)
	}

	if human && len(flags.filtered) == 0 && len(resolved.path) == 0 && resolved.entry.Def == c.rootDef && hasRequiredArgs(c.rootDef.ArgsSchema) {
		_, _ = fmt.Fprintln(stdout, FormatRoot(displayName, RootHelpOptions{
			Aliases:     c.aliases,
			ConfigFlag:  c.config.Flag,
			Description: c.description,
			Version:     c.version,
			Commands:    collectHelpCommands(c.commands),
			Root:        true,
			RootCommand: c.rootDef,
			EnvSource:   envSource,
		}))
		return nil
	}

	defaults, err := c.loadDefaults(flags, resolved.path, opts)
	if err != nil {
		return writeError(stdout, err, flags.format, flags.formatExplicit)
	}

	if !flags.formatExplicit && resolved.entry != nil && resolved.entry.Def != nil && resolved.entry.Def.Format != "" {
		flags.format = resolved.entry.Def.Format
	}
	warnDeprecatedOptions(stderr, resolved.entry.Def, resolved.rest, human)

	start := time.Now()
	middlewares := resolved.middlewares
	result, err := Execute(resolved.entry.Def, ExecuteOptions{
		Mode:           ParseModeArgv,
		Argv:           resolved.rest,
		Defaults:       defaults,
		EnvSource:      opts.Env,
		EnvSchema:      c.envSchema,
		VarsSchema:     c.varsSchema,
		Middlewares:    middlewares,
		Agent:          !human,
		Command:        strings.Join(resolved.path, " "),
		DisplayName:    displayName,
		Format:         string(flags.format),
		FormatExplicit: flags.formatExplicit,
		Name:           c.name,
		Version:        c.version,
	})
	if err != nil {
		return err
	}
	c.attachSkillsStaleCTA(result, displayName)
	return c.writeResult(stdout, result, flags, human, resolved.outputPolicy, strings.Join(resolved.path, " "), time.Since(start), displayName)
}

type resolvedCommand struct {
	entry        *CommandEntry
	path         []string
	rest         []string
	middlewares  []MiddlewareFunc
	outputPolicy OutputPolicy
	group        *Cli
	errorToken   string
}

func (c *Cli) resolve(argv []string) resolvedCommand {
	return c.resolveWithOptions(argv, true)
}

func (c *Cli) resolveForSchema(argv []string) resolvedCommand {
	return c.resolveWithOptions(argv, false)
}

func (c *Cli) resolveWithOptions(argv []string, rootFallback bool) resolvedCommand {
	middlewares := append([]MiddlewareFunc{}, c.middlewares...)
	policy := c.outputPolicy
	if policy == "" {
		policy = OutputPolicyAll
	}
	if len(argv) == 0 {
		if c.rootDef != nil {
			entryPolicy := c.rootDef.OutputPolicy
			if entryPolicy == "" {
				entryPolicy = policy
			}
			return resolvedCommand{
				entry:        &CommandEntry{Name: c.name, Def: c.rootDef, Description: c.rootDef.Description},
				path:         nil,
				rest:         nil,
				middlewares:  middlewares,
				outputPolicy: entryPolicy,
			}
		}
		return resolvedCommand{middlewares: middlewares, outputPolicy: policy}
	}

	current := c
	path := []string{}
	for i, token := range argv {
		if strings.HasPrefix(token, "-") {
			break
		}
		entry := current.lookup(token)
		if entry == nil {
			if current.rootDef != nil && rootFallback {
				if current.rootDef.FetchHandler != nil {
					if suggestion := suggestCommand(token, canonicalCommandNames(current.commands)); suggestion != "" {
						return resolvedCommand{path: path, rest: argv[i:], middlewares: middlewares, outputPolicy: policy, group: current, errorToken: token}
					}
				}
				entryPolicy := current.rootDef.OutputPolicy
				if entryPolicy == "" {
					entryPolicy = policy
				}
				return resolvedCommand{
					entry:        &CommandEntry{Name: current.name, Def: current.rootDef, Description: current.rootDef.Description},
					path:         path,
					rest:         argv[i:],
					middlewares:  middlewares,
					outputPolicy: entryPolicy,
				}
			}
			return resolvedCommand{path: path, rest: argv[i:], middlewares: middlewares, outputPolicy: policy, group: current, errorToken: token}
		}
		path = append(path, entry.Name)
		if entry.Group != nil {
			current = entry.Group
			middlewares = append(middlewares, current.middlewares...)
			if current.outputPolicy != "" {
				policy = current.outputPolicy
			}
			if i == len(argv)-1 && current.rootDef != nil && rootFallback {
				entryPolicy := current.rootDef.OutputPolicy
				if entryPolicy == "" {
					entryPolicy = policy
				}
				return resolvedCommand{
					entry:        &CommandEntry{Name: current.name, Def: current.rootDef, Description: current.rootDef.Description},
					path:         path,
					middlewares:  middlewares,
					outputPolicy: entryPolicy,
				}
			}
			continue
		}
		entryPolicy := entry.Def.OutputPolicy
		if entryPolicy == "" {
			entryPolicy = policy
		}
		return resolvedCommand{entry: entry, path: path, rest: argv[i+1:], middlewares: middlewares, outputPolicy: entryPolicy}
	}

	if current.rootDef != nil && (rootFallback || len(path) == 0) {
		entryPolicy := current.rootDef.OutputPolicy
		if entryPolicy == "" {
			entryPolicy = policy
		}
		return resolvedCommand{
			entry:        &CommandEntry{Name: current.name, Def: current.rootDef, Description: current.rootDef.Description},
			path:         path,
			rest:         argv[len(path):],
			middlewares:  middlewares,
			outputPolicy: entryPolicy,
		}
	}
	if len(path) > 0 {
		return resolvedCommand{path: path, rest: argv[len(path):], middlewares: middlewares, outputPolicy: policy, group: current}
	}
	return resolvedCommand{path: path, rest: argv[len(path):], middlewares: middlewares, outputPolicy: policy}
}

func (c *Cli) lookup(name string) *CommandEntry {
	if c == nil {
		return nil
	}
	entry := c.commands[name]
	if entry == nil {
		return nil
	}
	if entry.AliasTarget != "" {
		if target := c.commands[entry.AliasTarget]; target != nil {
			return target
		}
	}
	return entry
}

func (c *Cli) ensureGroup(name string) *Cli {
	entry := c.lookup(name)
	if entry != nil && entry.Group != nil {
		return entry.Group
	}
	group := New(name)
	c.commands[name] = &CommandEntry{Name: name, Group: group}
	return group
}

func (c *Cli) handleBuiltin(stdout io.Writer, flags builtinFlags, displayName string, human bool) (bool, error) {
	if len(flags.filtered) == 0 {
		return false, nil
	}
	first := flags.filtered[0]
	switch first {
	case "completions":
		if flags.help || len(flags.filtered) < 2 {
			_, _ = fmt.Fprintln(stdout, FormatCommand(displayName+" completions", CommandHelpOptions{
				Description:       "Generate shell completion script",
				Args:              shellArgsSchema(),
				Hint:              completionSetupHint(displayName),
				HideGlobalOptions: true,
			}))
			return true, nil
		}
		shell := Shell(flags.filtered[1])
		if !isShell(shell) {
			return true, writeError(stdout, NewIncurError(IncurErrorOptions{
				Code:    "INVALID_SHELL",
				Message: fmt.Sprintf("Unknown shell '%s'. Supported: bash, fish, nushell, zsh", shell),
			}), flags.format, flags.formatExplicit)
		}
		names := append([]string{c.name}, c.aliases...)
		lines := []string{}
		for _, name := range names {
			lines = append(lines, Register(shell, name))
		}
		_, _ = fmt.Fprintln(stdout, strings.Join(lines, "\n"))
		return true, nil
	case "skills", "skill":
		sub := ""
		if len(flags.filtered) > 1 {
			sub = flags.filtered[1]
		}
		if sub == "" {
			_, _ = fmt.Fprintln(stdout, FormatRoot(displayName+" skills", RootHelpOptions{
				Description: "Sync skill files to agents",
				Aliases:     []string{"skill"},
				Commands: []HelpCommand{
					{Name: "add", Description: "Sync skill files to agents"},
					{Name: "list", Description: "List skills"},
				},
			}))
			return true, nil
		}
		if sub == "list" || sub == "ls" {
			if flags.help {
				_, _ = fmt.Fprintln(stdout, FormatCommand(displayName+" skills list", CommandHelpOptions{
					Description:       "List skills",
					Aliases:           []string{"ls"},
					HideGlobalOptions: true,
				}))
				return true, nil
			}
			items, err := ListSkills(c.name, c.commands, c.syncOptionsForBuiltin(nil, nil))
			if err != nil {
				return true, err
			}
			if len(items) == 0 {
				_, _ = fmt.Fprintln(stdout, "No skills found.")
				return true, nil
			}
			width := 0
			installed := 0
			for _, item := range items {
				if len(item.Name) > width {
					width = len(item.Name)
				}
				if item.Installed {
					installed++
				}
			}
			for _, item := range items {
				marker := "✗"
				if item.Installed {
					marker = "✓"
				}
				padding := ""
				if item.Description != "" {
					padding = strings.Repeat(" ", width-len(item.Name)) + "  " + item.Description
				}
				_, _ = fmt.Fprintf(stdout, "  %s %s%s\n", marker, item.Name, padding)
			}
			_, _ = fmt.Fprintf(stdout, "\n%d skill%s (%d installed)\n", len(items), plural(len(items)), installed)
			return true, nil
		}
		if sub != "add" {
			return true, writeBuiltinCommandNotFound(stdout, flags, displayName, "skills", sub, []string{"add", "list", "ls"}, human)
		}
		if flags.help {
			_, _ = fmt.Fprintln(stdout, FormatCommand(displayName+" skills add", CommandHelpOptions{
				Description:       "Sync skill files to agents",
				Options:           skillsAddOptionsSchema(),
				HideGlobalOptions: true,
			}))
			return true, nil
		}
		opts, err := parseSkillsAddOptions(flags.filtered[2:], c.syncOptionsForBuiltin(nil, nil))
		if err != nil {
			return true, err
		}
		result, err := Sync(c.name, c.commands, opts)
		if err != nil {
			return true, err
		}
		width := 0
		for _, skill := range result.Skills {
			if len(skill.Name) > width {
				width = len(skill.Name)
			}
		}
		for _, skill := range result.Skills {
			padding := ""
			if skill.Description != "" {
				padding = strings.Repeat(" ", width-len(skill.Name)) + "  " + skill.Description
			}
			_, _ = fmt.Fprintf(stdout, "  ✓ %s%s\n", skill.Name, padding)
		}
		_, _ = fmt.Fprintf(stdout, "\n%d skill%s synced\n", len(result.Skills), plural(len(result.Skills)))
		if len(opts.Suggestions) > 0 {
			_, _ = fmt.Fprintf(stdout, "\nYour agent can now use %s. Try asking:\n", c.name)
			for _, suggestion := range opts.Suggestions {
				_, _ = fmt.Fprintf(stdout, "  %q\n", suggestion)
			}
		}
		_, _ = fmt.Fprintf(stdout, "\nRun `%s --help` to see the full command reference.\n", c.name)
		if flags.fullOutput || flags.formatExplicit {
			payload := map[string]any{"skills": result.Paths}
			if flags.fullOutput && len(result.Agents) > 0 {
				payload["agents"] = result.Agents
			}
			text, err := FormatValue(payload, flags.format)
			if err != nil {
				return true, err
			}
			_, _ = fmt.Fprintln(stdout, text)
		}
		return true, nil
	case "mcp":
		sub := ""
		if len(flags.filtered) > 1 {
			sub = flags.filtered[1]
		}
		if sub == "" {
			_, _ = fmt.Fprintln(stdout, FormatRoot(displayName+" mcp", RootHelpOptions{
				Description: "Register as MCP server",
				Commands:    []HelpCommand{{Name: "add", Description: "Register as MCP server"}},
			}))
			return true, nil
		}
		if sub != "add" {
			return true, writeBuiltinCommandNotFound(stdout, flags, displayName, "mcp", sub, []string{"add"}, human)
		}
		if flags.help {
			_, _ = fmt.Fprintln(stdout, FormatCommand(displayName+" mcp add", CommandHelpOptions{
				Description:       "Register as MCP server",
				Options:           mcpAddOptionsSchema(),
				Alias:             map[string]string{"command": "c"},
				HideGlobalOptions: true,
			}))
			return true, nil
		}
		opts, err := parseMCPAddOptions(flags.filtered[2:], c.mcp)
		if err != nil {
			return true, err
		}
		result, err := RegisterMCP(c.name, opts)
		if err != nil {
			return true, err
		}
		_, _ = fmt.Fprintf(stdout, "✓ Registered %s as MCP server\n", c.name)
		if len(result.Agents) > 0 {
			_, _ = fmt.Fprintf(stdout, "  Agents: %s\n", strings.Join(result.Agents, ", "))
		}
		_, _ = fmt.Fprintf(stdout, "\nAgents can now use %s tools.\n", c.name)
		if len(c.sync.Suggestions) > 0 {
			_, _ = fmt.Fprintln(stdout, "\nTry asking:")
			for _, suggestion := range c.sync.Suggestions {
				_, _ = fmt.Fprintf(stdout, "  %q\n", suggestion)
			}
		}
		if flags.fullOutput || flags.formatExplicit {
			text, err := FormatValue(map[string]any{
				"name":    c.name,
				"command": result.Command,
				"agents":  result.Agents,
			}, flags.format)
			if err != nil {
				return true, err
			}
			_, _ = fmt.Fprintln(stdout, text)
		}
		return true, nil
	default:
		return false, nil
	}
}

func completionSetupHint(name string) string {
	rows := [][3]string{
		{"bash", fmt.Sprintf("eval \"$(%s completions bash)\"", name), "# add to ~/.bashrc"},
		{"fish", fmt.Sprintf("%s completions fish | source", name), "# add to ~/.config/fish/config.fish"},
		{"nushell", fmt.Sprintf("see `%s completions nushell`", name), "# add to config.nu"},
		{"zsh", fmt.Sprintf("eval \"$(%s completions zsh)\"", name), "# add to ~/.zshrc"},
	}
	shellWidth := 0
	commandWidth := 0
	for _, row := range rows {
		if len(row[0]) > shellWidth {
			shellWidth = len(row[0])
		}
		if len(row[1]) > commandWidth {
			commandWidth = len(row[1])
		}
	}
	lines := []string{"Setup:"}
	for _, row := range rows {
		lines = append(lines, fmt.Sprintf("  %-*s  %-*s  %s", shellWidth, row[0], commandWidth, row[1], row[2]))
	}
	return strings.Join(lines, "\n")
}

func skillsAddOptionsSchema() *JSONSchema {
	return &JSONSchema{
		Type:   "object",
		XOrder: []string{"depth", "noGlobal"},
		Properties: map[string]*JSONSchema{
			"depth":    {Type: "number", Description: "Grouping depth for skill files (default: 1)"},
			"noGlobal": {Type: "boolean", Description: "Install to project instead of globally"},
		},
	}
}

func mcpAddOptionsSchema() *JSONSchema {
	return &JSONSchema{
		Type:   "object",
		XOrder: []string{"agent", "command", "noGlobal"},
		Properties: map[string]*JSONSchema{
			"agent":    {Type: "string", Description: "Target a specific agent (e.g. claude-code, cursor)"},
			"command":  {Type: "string", Description: `Override the command agents will run (e.g. "pnpm my-cli --mcp")`},
			"noGlobal": {Type: "boolean", Description: "Install to project instead of globally"},
		},
	}
}

func (c *Cli) syncOptionsForBuiltin(depth *int, global *bool) SyncOptions {
	opts := c.sync
	if opts.Depth <= 0 {
		opts.Depth = 1
	}
	if depth != nil {
		opts.Depth = *depth
	}
	if global != nil {
		opts.Global = global
	}
	if opts.Description == "" {
		opts.Description = c.description
	}
	if opts.RootCommand == nil {
		opts.RootCommand = c.rootDef
	}
	return opts
}

func parseSkillsAddOptions(argv []string, opts SyncOptions) (SyncOptions, error) {
	for i := 0; i < len(argv); i++ {
		token := argv[i]
		switch {
		case token == "--depth":
			if i+1 >= len(argv) {
				return opts, NewParseError(ParseErrorOptions{Message: "Missing value for flag: --depth"})
			}
			depth, err := strconv.Atoi(argv[i+1])
			if err != nil {
				return opts, NewParseError(ParseErrorOptions{Message: "Invalid value for --depth"})
			}
			opts.Depth = depth
			i++
		case strings.HasPrefix(token, "--depth="):
			depth, err := strconv.Atoi(strings.TrimPrefix(token, "--depth="))
			if err != nil {
				return opts, NewParseError(ParseErrorOptions{Message: "Invalid value for --depth"})
			}
			opts.Depth = depth
		case token == "--no-global":
			global := false
			opts.Global = &global
		}
	}
	return opts, nil
}

func parseMCPAddOptions(argv []string, opts RegisterOptions) (RegisterOptions, error) {
	for i := 0; i < len(argv); i++ {
		token := argv[i]
		switch {
		case token == "--command" || token == "-c":
			if i+1 >= len(argv) {
				return opts, NewParseError(ParseErrorOptions{Message: "Missing value for flag: " + token})
			}
			opts.Command = argv[i+1]
			i++
		case strings.HasPrefix(token, "--command="):
			opts.Command = strings.TrimPrefix(token, "--command=")
		case token == "--agent":
			if i+1 >= len(argv) {
				return opts, NewParseError(ParseErrorOptions{Message: "Missing value for flag: --agent"})
			}
			opts.Agents = append(opts.Agents, argv[i+1])
			i++
		case strings.HasPrefix(token, "--agent="):
			opts.Agents = append(opts.Agents, strings.TrimPrefix(token, "--agent="))
		case token == "--no-global":
			global := false
			opts.Global = &global
		}
	}
	return opts, nil
}

func writeBuiltinCommandNotFound(stdout io.Writer, flags builtinFlags, displayName string, builtin string, token string, candidates []string, human bool) error {
	suggestion := suggestCommand(token, candidates)
	message := fmt.Sprintf("'%s' is not a command for '%s %s'.", token, displayName, builtin)
	if suggestion != "" {
		message += fmt.Sprintf(" Did you mean '%s'?", suggestion)
	}

	ctaCommands := []map[string]any{}
	if suggestion != "" {
		corrected := append([]string{}, flags.filtered...)
		for i, value := range corrected {
			if value == token {
				corrected[i] = suggestion
				break
			}
		}
		ctaCommands = append(ctaCommands, map[string]any{"command": displayName + " " + strings.Join(corrected, " ")})
	}
	ctaCommands = append(ctaCommands, map[string]any{
		"command":     displayName + " " + builtin + " --help",
		"description": "see all available commands",
	})
	ctaDescription := "Suggested command:"
	if len(ctaCommands) != 1 {
		ctaDescription = "Suggested commands:"
	}

	if human && !flags.fullOutput && !flags.formatExplicit {
		_, _ = fmt.Fprintf(stdout, "Error: %s\n\n%s\n", message, formatHumanCta(ctaDescription, ctaCommands))
		return errors.New(message)
	}

	text, err := FormatValue(map[string]any{
		"code":    "COMMAND_NOT_FOUND",
		"message": message,
		"cta": map[string]any{
			"description": ctaDescription,
			"commands":    ctaCommands,
		},
	}, flags.format)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintln(stdout, text)
	return errors.New(message)
}

func (c *Cli) formatGroupHelp(displayName string, resolved resolvedCommand) string {
	name := displayName
	if len(resolved.path) > 0 {
		name += " " + strings.Join(resolved.path, " ")
	}
	return FormatRoot(name, RootHelpOptions{
		ConfigFlag:  c.config.Flag,
		Description: resolved.group.description,
		Commands:    collectHelpCommands(resolved.group.commands),
	})
}

func (c *Cli) writeSchemaCommandNotFound(stdout io.Writer, resolved resolvedCommand, displayName string) error {
	parent := displayName
	if len(resolved.path) > 0 {
		parent += " " + strings.Join(resolved.path, " ")
	}
	candidates := []string{}
	if resolved.group != nil {
		candidates = canonicalCommandNames(resolved.group.commands)
	}
	suggestion := suggestCommand(resolved.errorToken, candidates)
	message := fmt.Sprintf("'%s' is not a command for '%s'.", resolved.errorToken, parent)
	if suggestion != "" {
		message += fmt.Sprintf(" Did you mean '%s'?", suggestion)
	}
	_, _ = fmt.Fprintf(stdout, "Error: %s\n", message)
	return NewIncurError(IncurErrorOptions{
		Code:    "COMMAND_NOT_FOUND",
		Message: message,
	})
}

func (c *Cli) writeCommandNotFound(stdout io.Writer, flags builtinFlags, displayName string, resolved resolvedCommand, human bool) error {
	parent := displayName
	commands := c.commands
	if resolved.group != nil {
		commands = resolved.group.commands
		if len(resolved.path) > 0 {
			parent += " " + strings.Join(resolved.path, " ")
		}
	}
	candidates := []string{}
	for _, name := range canonicalCommandNames(commands) {
		candidates = append(candidates, name)
	}
	if len(resolved.path) == 0 {
		candidates = append(candidates, "completions", "mcp", "skills")
	}
	token := resolved.errorToken
	if token == "" {
		token = firstNonFlag(flags.filtered)
	}
	suggestion := suggestCommand(token, candidates)
	message := "Command not found"
	if token != "" {
		message = fmt.Sprintf("'%s' is not a command for '%s'.", token, parent)
		if suggestion != "" {
			message += fmt.Sprintf(" Did you mean '%s'?", suggestion)
		}
	}

	ctaCommands := []map[string]any{}
	if suggestion != "" {
		corrected := append([]string{}, flags.filtered...)
		for i, value := range corrected {
			if value == token {
				corrected[i] = suggestion
				break
			}
		}
		ctaCommands = append(ctaCommands, map[string]any{"command": displayName + " " + strings.Join(corrected, " ")})
	}
	helpCommand := parent + " --help"
	ctaCommands = append(ctaCommands, map[string]any{"command": helpCommand, "description": "see all available commands"})
	ctaDescription := "Suggested command:"
	if len(ctaCommands) != 1 {
		ctaDescription = "Suggested commands:"
	}
	cta := map[string]any{
		"description": ctaDescription,
		"commands":    ctaCommands,
	}

	if human && !flags.fullOutput && !flags.formatExplicit {
		_, _ = fmt.Fprintf(stdout, "Error: %s\n\n%s\n", message, formatHumanCta(ctaDescription, ctaCommands))
		return errors.New(message)
	}

	payload := map[string]any{
		"code":    "COMMAND_NOT_FOUND",
		"message": message,
		"cta":     cta,
	}
	if flags.fullOutput {
		payload = map[string]any{
			"ok":    false,
			"error": map[string]any{"code": "COMMAND_NOT_FOUND", "message": message},
			"meta": map[string]any{
				"command":  token,
				"cta":      cta,
				"duration": "0ms",
			},
		}
	}
	text, err := FormatValue(payload, flags.format)
	if err != nil {
		return err
	}
	_, _ = fmt.Fprintln(stdout, text)
	return errors.New(message)
}

func formatHumanCta(description string, commands []map[string]any) string {
	lines := []string{description}
	for _, command := range commands {
		line := "  " + fmt.Sprint(command["command"])
		if desc, ok := command["description"].(string); ok && desc != "" {
			line += "  # " + desc
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func formatHumanCtaBlock(cta *CTABlock, displayName string) string {
	formatted := formatCTA(cta, displayName)
	if formatted == nil {
		return ""
	}
	description, _ := formatted["description"].(string)
	commands, _ := formatted["commands"].([]map[string]any)
	if description == "" || len(commands) == 0 {
		return ""
	}
	return formatHumanCta(description, commands)
}

func (c *Cli) writeResult(stdout io.Writer, result *Result, flags builtinFlags, human bool, policy OutputPolicy, command string, duration time.Duration, displayName string) error {
	if result == nil {
		return nil
	}
	renderData := true
	if result.OK && !flags.fullOutput && !flags.formatExplicit && human && policy == OutputPolicyAgentOnly {
		renderData = false
	}
	if result.Stream != nil {
		if flags.format == FormatJSONL {
			for item := range result.Stream {
				if streamResult, ok := streamResultItem(item); ok {
					mergeStreamResult(result, streamResult)
					if streamResult.OK {
						continue
					}
					text, err := FormatValue(map[string]any{"type": "error", "error": streamResult.Error}, FormatJSONL)
					if err != nil {
						return err
					}
					_, _ = fmt.Fprintln(stdout, text)
					if err := errorFromResult(streamResult); err != nil {
						return err
					}
					return errors.New("stream error")
				}
				if !renderData {
					continue
				}
				text, err := FormatValue(map[string]any{"type": "chunk", "data": item}, FormatJSONL)
				if err != nil {
					return err
				}
				_, _ = fmt.Fprintln(stdout, text)
			}
			if renderData {
				done := map[string]any{
					"type": "done",
					"meta": resultMeta(command, duration, result.CTA, displayName),
				}
				text, err := FormatValue(done, FormatJSONL)
				if err != nil {
					return err
				}
				_, _ = fmt.Fprintln(stdout, text)
			}
			return waitStreamDone(result)
		}
		if flags.formatExplicit && flags.format == FormatJSON {
			chunks := []any{}
			var streamErr *Result
			for item := range result.Stream {
				if streamResult, ok := streamResultItem(item); ok {
					mergeStreamResult(result, streamResult)
					if !streamResult.OK {
						streamErr = streamResult
					}
					break
				}
				if renderData {
					chunks = append(chunks, item)
				}
			}
			if streamErr != nil {
				value := resultEnvelope(streamErr, true)
				if envelope, ok := value.(map[string]any); ok {
					envelope["meta"] = map[string]any{
						"command":  command,
						"duration": formatDuration(duration),
					}
				}
				text, err := FormatValue(value, flags.format)
				if err != nil {
					return err
				}
				if strings.TrimSpace(text) != "" {
					_, _ = fmt.Fprintln(stdout, text)
				}
				if err := errorFromResult(streamErr); err != nil {
					return err
				}
				return errors.New("stream error")
			}
			value := any(chunks)
			if flags.fullOutput {
				value = map[string]any{
					"ok":   true,
					"data": chunks,
					"meta": map[string]any{
						"command":  command,
						"duration": formatDuration(duration),
					},
				}
			}
			text, err := FormatValue(value, flags.format)
			if err != nil {
				return err
			}
			if strings.TrimSpace(text) != "" {
				_, _ = fmt.Fprintln(stdout, text)
			}
			return waitStreamDone(result)
		}
		for item := range result.Stream {
			if streamResult, ok := streamResultItem(item); ok {
				mergeStreamResult(result, streamResult)
				if streamResult.OK {
					continue
				}
				text, err := FormatValue(resultEnvelope(streamResult, true), flags.format)
				if err != nil {
					return err
				}
				_, _ = fmt.Fprintln(stdout, text)
				if err := errorFromResult(streamResult); err != nil {
					return err
				}
				return errors.New("stream error")
			}
			if !renderData {
				continue
			}
			text, err := FormatValue(item, flags.format)
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintln(stdout, text)
		}
		if result.CTA != nil && result.OK && !flags.fullOutput && renderData {
			if cta := formatCTA(result.CTA, displayName); cta != nil {
				ctaText, err := FormatValue(map[string]any{"cta": cta}, flags.format)
				if err == nil && ctaText != "" {
					_, _ = fmt.Fprintln(stdout, ctaText)
				}
			}
		}
		return waitStreamDone(result)
	}

	renderResult := *result
	if flags.filter != "" && renderResult.OK && renderResult.Data != nil {
		paths, err := ParseFilter(flags.filter)
		if err != nil {
			return err
		}
		renderResult.Data = ApplyFilter(renderResult.Data, paths)
	}

	full := flags.fullOutput || !renderResult.OK
	value := resultEnvelope(&renderResult, full)
	if full {
		if envelope, ok := value.(map[string]any); ok {
			meta := resultMeta(command, duration, result.CTA, displayName)
			if result.CTA != nil {
				delete(envelope, "cta")
			}
			envelope["meta"] = meta
		}
	}
	if human && !flags.fullOutput && !flags.formatExplicit && !renderResult.OK {
		message := "command failed"
		if renderResult.Error != nil && renderResult.Error.Message != "" {
			message = renderResult.Error.Message
		}
		_, _ = fmt.Fprintf(stdout, "Error: %s\n", message)
		if text := formatHumanCtaBlock(result.CTA, displayName); text != "" {
			_, _ = fmt.Fprintf(stdout, "\n%s\n", text)
		}
		return errorFromResult(&renderResult)
	}
	if renderResult.OK && !renderData {
		value = nil
	}
	cta := formatCTA(result.CTA, displayName)
	mergedCTA := false
	if !human && !full && renderResult.OK && cta != nil {
		value = mergeCTAValue(value, cta)
		mergedCTA = true
	}
	text := ""
	if value != nil {
		var err error
		text, err = FormatValue(value, flags.format)
		if err != nil {
			return err
		}
	}
	if flags.tokenCount {
		text = ""
		if base := resultOutputBase(&renderResult); base != nil {
			var err error
			text, err = FormatValue(base, flags.format)
			if err != nil {
				return err
			}
		}
		_, _ = fmt.Fprintln(stdout, EstimateTokenCount(text))
		return nil
	}
	if flags.tokenLimit != nil || flags.tokenOffset != nil {
		if flags.fullOutput {
			baseText := ""
			if base := resultOutputBase(&renderResult); base != nil {
				var err error
				baseText, err = FormatValue(base, flags.format)
				if err != nil {
					return err
				}
			}
			truncated := truncateTokenText(baseText, flags.tokenLimit, flags.tokenOffset)
			if truncated.Truncated {
				envelope := map[string]any{"ok": renderResult.OK}
				if renderResult.OK {
					envelope["data"] = truncated.Text
				} else {
					envelope["error"] = truncated.Text
				}
				meta := resultMeta(command, duration, result.CTA, displayName)
				if truncated.NextOffset != nil {
					meta["nextOffset"] = *truncated.NextOffset
				}
				envelope["meta"] = meta
				var err error
				text, err = FormatValue(envelope, flags.format)
				if err != nil {
					return err
				}
			}
		} else {
			text = truncateTokenText(text, flags.tokenLimit, flags.tokenOffset).Text
		}
	}
	if strings.TrimSpace(text) != "" {
		_, _ = fmt.Fprintln(stdout, text)
	}
	if result.CTA != nil && result.OK && !flags.fullOutput && !mergedCTA {
		if cta == nil {
			return nil
		}
		ctaText, err := FormatValue(map[string]any{"cta": cta}, flags.format)
		if err == nil && ctaText != "" {
			_, _ = fmt.Fprintln(stdout, ctaText)
		}
	}
	if !result.OK {
		return errorFromResult(result)
	}
	return nil
}

func errorFromResult(result *Result) error {
	if result == nil || result.OK {
		return nil
	}
	message := "command failed"
	code := "ERROR"
	retryable := false
	if result.Error != nil {
		if result.Error.Message != "" {
			message = result.Error.Message
		}
		if result.Error.Code != "" {
			code = result.Error.Code
		}
		retryable = result.Error.Retryable
	}
	exitCode := result.ExitCode
	if exitCode == 0 {
		exitCode = 1
	}
	return NewIncurError(IncurErrorOptions{
		Code:      code,
		Message:   message,
		Retryable: retryable,
		ExitCode:  exitCode,
	})
}

func waitStreamDone(result *Result) error {
	if result == nil || result.done == nil {
		return nil
	}
	if err, ok := <-result.done; ok && err != nil {
		return err
	}
	return nil
}

func streamResultItem(item any) (*Result, bool) {
	switch value := item.(type) {
	case *Result:
		return value, value != nil
	case Result:
		return &value, true
	case error:
		return resultFromError(value), true
	default:
		return nil, false
	}
}

func mergeStreamResult(result *Result, item *Result) {
	if result == nil || item == nil {
		return
	}
	if item.CTA != nil {
		if result.CTA == nil {
			result.CTA = item.CTA
		} else {
			result.CTA.Commands = append(result.CTA.Commands, item.CTA.Commands...)
			if result.CTA.Description == "" {
				result.CTA.Description = item.CTA.Description
			}
		}
	}
	if item.ExitCode != 0 {
		result.ExitCode = item.ExitCode
	}
}

type tokenTruncation struct {
	Text       string
	Truncated  bool
	NextOffset *int
}

func truncateTokenText(text string, limit *int, offset *int) tokenTruncation {
	if limit == nil && offset == nil {
		return tokenTruncation{Text: text}
	}
	total := EstimateTokenCount(text)
	start := 0
	if offset != nil {
		start = *offset
	}
	end := total
	if limit != nil {
		end = start + *limit
	}
	if start == 0 && end >= total {
		return tokenTruncation{Text: text}
	}
	actualEnd := end
	if actualEnd > total {
		actualEnd = total
	}
	count := end - start
	if count < 0 {
		count = 0
	}
	sliced := SliceByTokens(text, start, count)
	out := fmt.Sprintf("%s\n[truncated: showing tokens %d\u2013%d of %d]", sliced, start, actualEnd, total)
	truncated := tokenTruncation{Text: out, Truncated: true}
	if actualEnd < total {
		next := actualEnd
		truncated.NextOffset = &next
	}
	return truncated
}

func resultOutputBase(result *Result) any {
	if result == nil {
		return nil
	}
	if result.OK {
		return result.Data
	}
	if result.Error != nil {
		return result.Error
	}
	return nil
}

func mergeCTAValue(value any, cta map[string]any) any {
	if cta == nil {
		return value
	}
	if value == nil {
		return map[string]any{"cta": cta}
	}
	if m, ok := value.(map[string]any); ok {
		out := cloneMap(m)
		out["cta"] = cta
		return out
	}
	return map[string]any{"data": value, "cta": cta}
}

func resultMeta(command string, duration time.Duration, cta *CTABlock, displayName string) map[string]any {
	meta := map[string]any{
		"command":  command,
		"duration": formatDuration(duration),
	}
	if formatted := formatCTA(cta, displayName); formatted != nil {
		meta["cta"] = formatted
	}
	return meta
}

func warnDeprecatedOptions(stderr io.Writer, def *CommandDef, argv []string, human bool) {
	if !human || stderr == nil || def == nil || def.OptionsSchema == nil {
		return
	}
	deprecated := map[string]string{}
	for name, short := range def.Alias {
		field := propertySchema(def.OptionsSchema, name)
		if field != nil && field.Deprecated {
			deprecated[short] = helpers.ToKebab(name)
		}
	}
	for _, name := range def.OptionsSchema.PropertyNames() {
		field := propertySchema(def.OptionsSchema, name)
		if field != nil && field.Deprecated {
			kebab := helpers.ToKebab(name)
			deprecated["-"+kebab] = kebab
		}
	}
	warned := map[string]struct{}{}
	for _, token := range argv {
		if strings.HasPrefix(token, "--") {
			name := strings.TrimPrefix(token, "--")
			if i := strings.IndexByte(name, '='); i != -1 {
				name = name[:i]
			}
			if kebab, ok := deprecated["-"+name]; ok {
				if _, seen := warned[kebab]; !seen {
					_, _ = fmt.Fprintf(stderr, "Warning: --%s is deprecated\n", kebab)
					warned[kebab] = struct{}{}
				}
			}
			continue
		}
		if strings.HasPrefix(token, "-") && !strings.HasPrefix(token, "--") {
			for _, short := range strings.TrimPrefix(token, "-") {
				kebab, ok := deprecated[string(short)]
				if !ok {
					continue
				}
				if _, seen := warned[kebab]; seen {
					continue
				}
				_, _ = fmt.Fprintf(stderr, "Warning: --%s is deprecated\n", kebab)
				warned[kebab] = struct{}{}
			}
		}
	}
}

func formatCTA(cta *CTABlock, displayName string) map[string]any {
	if cta == nil || len(cta.Commands) == 0 {
		return nil
	}
	commands := []map[string]any{}
	for _, raw := range cta.Commands {
		command := formatCTACommand(raw, displayName)
		if command != nil {
			commands = append(commands, command)
		}
	}
	if len(commands) == 0 {
		return nil
	}
	description := cta.Description
	if description == "" {
		description = "Suggested command:"
		if len(commands) != 1 {
			description = "Suggested commands:"
		}
	}
	return map[string]any{"description": description, "commands": commands}
}

func formatCTACommand(raw any, displayName string) map[string]any {
	switch value := raw.(type) {
	case string:
		return map[string]any{"command": strings.TrimSpace(displayName + " " + value)}
	case map[string]any:
		return formatCTACommandMap(value, displayName)
	case map[string]string:
		m := map[string]any{}
		for key, value := range value {
			m[key] = value
		}
		return formatCTACommandMap(m, displayName)
	default:
		return map[string]any{"command": strings.TrimSpace(displayName + " " + fmt.Sprint(value))}
	}
}

func formatCTACommandMap(value map[string]any, displayName string) map[string]any {
	rawCommand, _ := value["command"].(string)
	command := strings.TrimSpace(rawCommand)
	prefix := true
	if rawPrefix, ok := value["prefix"].(bool); ok {
		prefix = rawPrefix
	}
	if prefix {
		command = strings.TrimSpace(displayName + " " + rawCommand)
	}
	parts := []string{command}
	parts = appendCTAArgs(parts, value["args"])
	parts = appendCTAOptions(parts, value["options"])
	out := map[string]any{"command": strings.Join(parts, " ")}
	if description, ok := value["description"].(string); ok && description != "" {
		out["description"] = description
	}
	return out
}

func appendCTAArgs(parts []string, raw any) []string {
	args, ok := raw.(map[string]any)
	if !ok {
		return parts
	}
	for _, key := range sortedKeys(args) {
		value := args[key]
		if _, ok := value.(bool); ok {
			parts = append(parts, "<"+key+">")
			continue
		}
		parts = append(parts, fmt.Sprint(value))
	}
	return parts
}

func appendCTAOptions(parts []string, raw any) []string {
	options, ok := raw.(map[string]any)
	if !ok {
		return parts
	}
	for _, key := range sortedKeys(options) {
		value := options[key]
		name := helpers.ToKebab(key)
		parts = append(parts, "--"+name)
		if _, ok := value.(bool); ok {
			parts = append(parts, "<"+name+">")
			continue
		}
		parts = append(parts, fmt.Sprint(value))
	}
	return parts
}

func formatDuration(duration time.Duration) string {
	ms := duration.Milliseconds()
	if ms < 0 {
		ms = 0
	}
	return fmt.Sprintf("%dms", ms)
}

func helpEnvSource(source map[string]string) map[string]string {
	if source != nil {
		return source
	}
	out := map[string]string{}
	for _, kv := range os.Environ() {
		parts := strings.SplitN(kv, "=", 2)
		key := parts[0]
		value := ""
		if len(parts) == 2 {
			value = parts[1]
		}
		out[key] = value
	}
	return out
}

func hasRequiredArgs(schema *JSONSchema) bool {
	return schema != nil && len(schema.Required) > 0
}

func (c *Cli) attachSkillsStaleCTA(result *Result, displayName string) {
	if c == nil || result == nil || !result.OK {
		return
	}
	stored := ReadHash(c.name)
	if stored == "" {
		return
	}
	opts := c.syncOptionsForBuiltin(nil, nil)
	if !HasInstalledSkills(c.name, opts) {
		return
	}
	infos, _ := collectEntriesFromMap(c.commands, opts.RootCommand)
	if Hash(infos) == stored {
		return
	}
	command := map[string]any{
		"command":     "skills add",
		"description": "sync outdated skills",
	}
	if os.Getenv("npm_config_user_agent") != "" || os.Getenv("npm_execpath") != "" {
		command["command"] = DetectRunner(nil) + " " + DetectPackageSpecifier(c.name) + " skills add"
		command["prefix"] = false
	}
	if result.CTA == nil {
		result.CTA = &CTABlock{
			Description: "Skills are out of date:",
			Commands:    []any{command},
		}
		return
	}
	result.CTA.Commands = append(result.CTA.Commands, command)
}

func (c *Cli) loadDefaults(flags builtinFlags, path []string, opts ServeOptions) (any, error) {
	if !c.config.Enabled || flags.noConfig {
		return nil, nil
	}
	cfgPath := flags.configPath
	if cfgPath == "" {
		for _, file := range c.config.Files {
			candidate := expandPath(file, opts.Cwd)
			if _, err := os.Stat(candidate); err == nil {
				cfgPath = candidate
				break
			}
		}
	}
	if cfgPath == "" {
		if c.config.Loader != nil && len(c.config.Files) == 0 {
			cfg, err := c.config.Loader("")
			if err != nil {
				return nil, err
			}
			if cfg == nil {
				return nil, nil
			}
			return defaultsForPath(cfg, path)
		}
		return nil, nil
	}
	cfgPath = expandPath(cfgPath, opts.Cwd)
	if c.config.Loader != nil {
		cfg, err := c.config.Loader(cfgPath)
		if err != nil {
			return nil, err
		}
		if cfg == nil {
			return nil, nil
		}
		return defaultsForPath(cfg, path)
	}
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, NewIncurError(IncurErrorOptions{Code: "CONFIG_NOT_FOUND", Message: "Config file not found: " + cfgPath, Cause: err})
		}
		return nil, err
	}
	var raw any
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, NewIncurError(IncurErrorOptions{Code: "INVALID_CONFIG", Message: "Invalid JSON config file: " + cfgPath, Cause: err})
	}
	cfg, ok := raw.(map[string]any)
	if !ok {
		return nil, NewIncurError(IncurErrorOptions{Code: "INVALID_CONFIG", Message: "Invalid config file: expected a top-level object"})
	}
	return defaultsForPath(cfg, path)
}

func parseBuiltinFlags(argv []string, cfg ConfigOptions) (builtinFlags, error) {
	flags := builtinFlags{filtered: []string{}}
	cfgFlag := cfg.Flag
	if !cfg.Enabled {
		cfgFlag = ""
	}
	if cfgFlag != "" && !strings.HasPrefix(cfgFlag, "--") {
		cfgFlag = "--" + cfgFlag
	}
	noCfgFlag := "--no-" + strings.TrimPrefix(cfgFlag, "--")
	for i := 0; i < len(argv); i++ {
		token := argv[i]
		switch {
		case token == "--full-output":
			flags.fullOutput = true
		case token == "--llms":
			flags.llms = true
		case token == "--llms-full":
			flags.llmsFull = true
		case token == "--mcp":
			flags.mcp = true
		case token == "--help" || token == "-h":
			flags.help = true
		case token == "--version":
			flags.version = true
		case token == "--schema":
			flags.schema = true
		case token == "--json":
			flags.format = FormatJSON
			flags.formatExplicit = true
		case token == "--format":
			if i+1 >= len(argv) {
				return flags, NewParseError(ParseErrorOptions{Message: "Missing value for --format"})
			}
			flags.format = Format(argv[i+1])
			if !isFormat(flags.format) {
				return flags, NewParseError(ParseErrorOptions{Message: "Unsupported format: " + argv[i+1]})
			}
			flags.formatExplicit = true
			i++
		case strings.HasPrefix(token, "--format="):
			flags.format = Format(strings.TrimPrefix(token, "--format="))
			if !isFormat(flags.format) {
				return flags, NewParseError(ParseErrorOptions{Message: "Unsupported format: " + strings.TrimPrefix(token, "--format=")})
			}
			flags.formatExplicit = true
		case cfgFlag != "" && token == cfgFlag:
			if i+1 >= len(argv) {
				return flags, NewParseError(ParseErrorOptions{Message: "Missing value for flag: " + cfgFlag})
			}
			flags.configPath = argv[i+1]
			if flags.configPath == "" {
				return flags, NewParseError(ParseErrorOptions{Message: "Missing value for flag: " + cfgFlag})
			}
			flags.noConfig = false
			i++
		case cfgFlag != "" && strings.HasPrefix(token, cfgFlag+"="):
			flags.configPath = strings.TrimPrefix(token, cfgFlag+"=")
			if flags.configPath == "" {
				return flags, NewParseError(ParseErrorOptions{Message: "Missing value for flag: " + cfgFlag})
			}
			flags.noConfig = false
		case cfgFlag != "" && token == noCfgFlag:
			flags.noConfig = true
			flags.configPath = ""
		case token == "--filter-output":
			if i+1 >= len(argv) {
				return flags, NewParseError(ParseErrorOptions{Message: "Missing value for --filter-output"})
			}
			flags.filter = argv[i+1]
			i++
		case token == "--token-count":
			flags.tokenCount = true
		case token == "--token-limit":
			n, err := parseNonNegativeFlag(argv, &i, "--token-limit")
			if err != nil {
				return flags, err
			}
			flags.tokenLimit = &n
		case strings.HasPrefix(token, "--token-limit="):
			n, err := strconv.Atoi(strings.TrimPrefix(token, "--token-limit="))
			if err != nil || n < 0 {
				return flags, NewParseError(ParseErrorOptions{Message: "Invalid value for --token-limit"})
			}
			flags.tokenLimit = &n
		case token == "--token-offset":
			n, err := parseNonNegativeFlag(argv, &i, "--token-offset")
			if err != nil {
				return flags, err
			}
			flags.tokenOffset = &n
		case strings.HasPrefix(token, "--token-offset="):
			n, err := strconv.Atoi(strings.TrimPrefix(token, "--token-offset="))
			if err != nil || n < 0 {
				return flags, NewParseError(ParseErrorOptions{Message: "Invalid value for --token-offset"})
			}
			flags.tokenOffset = &n
		default:
			flags.filtered = append(flags.filtered, token)
		}
	}
	return flags, nil
}

func isFormat(format Format) bool {
	switch format {
	case FormatTOON, FormatJSON, FormatYAML, FormatMarkdown, FormatJSONL:
		return true
	default:
		return false
	}
}

func parseNonNegativeFlag(argv []string, i *int, name string) (int, error) {
	if *i+1 >= len(argv) {
		return 0, NewParseError(ParseErrorOptions{Message: "Missing value for " + name})
	}
	n, err := strconv.Atoi(argv[*i+1])
	if err != nil || n < 0 {
		return 0, NewParseError(ParseErrorOptions{Message: "Invalid value for " + name})
	}
	*i = *i + 1
	return n, nil
}

func writeError(stdout io.Writer, err error, format Format, formatExplicit bool) error {
	result := resultFromError(err)
	text, fmtErr := FormatValue(resultEnvelope(result, true), format)
	if fmtErr != nil {
		return fmtErr
	}
	_, _ = fmt.Fprintln(stdout, text)
	return err
}

func defaultsForPath(cfg map[string]any, path []string) (any, error) {
	if len(path) == 0 {
		if options, ok := cfg["options"]; ok {
			return options, nil
		}
		return nil, nil
	}
	commands, _ := cfg["commands"].(map[string]any)
	if commands == nil {
		return nil, nil
	}
	commandPath := strings.Join(path, " ")
	if value, ok := commands[commandPath]; ok {
		return configOptions(commandPath, value)
	}
	node := any(commands)
	for _, part := range path {
		m, ok := node.(map[string]any)
		if !ok {
			return nil, NewParseError(ParseErrorOptions{Message: "Invalid config section for '" + commandPath + "': expected an object"})
		}
		if value, ok := m[part]; ok {
			node = value
			continue
		}
		children, _ := m["commands"].(map[string]any)
		if children == nil {
			return nil, nil
		}
		value, ok := children[part]
		if !ok {
			return nil, nil
		}
		node = value
	}
	return configOptions(commandPath, node)
}

func configOptions(commandPath string, value any) (any, error) {
	m, ok := value.(map[string]any)
	if !ok {
		return nil, NewParseError(ParseErrorOptions{Message: "Invalid config section for '" + commandPath + "': expected an object"})
	}
	if options, ok := m["options"]; ok {
		return options, nil
	}
	if _, ok := m["commands"]; ok {
		return nil, nil
	}
	return value, nil
}

func expandPath(path string, cwd string) string {
	if path == "" {
		return path
	}
	if strings.HasPrefix(path, "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			path = filepath.Join(home, strings.TrimPrefix(path, "~/"))
		}
	}
	if !filepath.IsAbs(path) && cwd != "" {
		path = filepath.Join(cwd, path)
	}
	return path
}

func splitCommandName(name string) []string {
	return strings.Fields(name)
}

func collectHelpCommands(commands map[string]*CommandEntry) []HelpCommand {
	names := canonicalCommandNames(commands)
	out := make([]HelpCommand, 0, len(names))
	for _, name := range names {
		entry := commands[name]
		desc := entry.Description
		if entry.Def != nil {
			desc = entry.Def.Description
		}
		if entry.Group != nil {
			desc = entry.Group.description
		}
		out = append(out, HelpCommand{Name: name, Description: desc})
	}
	return out
}

func canonicalCommandNames(commands map[string]*CommandEntry) []string {
	names := []string{}
	for name, entry := range commands {
		if entry == nil || entry.AliasTarget != "" {
			continue
		}
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func (c *Cli) collectSkillCommands(prefix []string) ([]CommandInfo, map[string]string) {
	return c.collectSkillCommandsWithRoot(prefix, true)
}

func (c *Cli) collectSkillCommandsWithRoot(prefix []string, includeRoot bool) ([]CommandInfo, map[string]string) {
	groups := map[string]string{}
	out := []CommandInfo{}
	if includeRoot && c.rootDef != nil {
		name := strings.Join(prefix, " ")
		out = append(out, commandInfoFromDef(name, c.rootDef))
	}
	for _, name := range canonicalCommandNames(c.commands) {
		entry := c.commands[name]
		if entry.Def != nil {
			path := append(append([]string{}, prefix...), name)
			out = append(out, commandInfoFromDef(strings.Join(path, " "), entry.Def))
			continue
		}
		if entry.Group != nil {
			path := append(append([]string{}, prefix...), name)
			if entry.Group.description != "" {
				groups[strings.Join(path, " ")] = entry.Group.description
			}
			children, childGroups := entry.Group.collectSkillCommandsWithRoot(path, true)
			out = append(out, children...)
			for k, v := range childGroups {
				groups[k] = v
			}
		}
	}
	return out, groups
}

func (c *Cli) collectSkillScope(tokens []string) ([]CommandInfo, map[string]string, string, string) {
	current := c
	prefix := []string{}
	description := c.description
	for _, token := range tokens {
		if strings.HasPrefix(token, "-") {
			break
		}
		entry := current.lookup(token)
		if entry == nil {
			break
		}
		if entry.Group != nil {
			prefix = append(prefix, entry.Name)
			current = entry.Group
			description = current.description
			continue
		}
		path := append(append([]string{}, prefix...), entry.Name)
		return []CommandInfo{commandInfoFromDef(strings.Join(path, " "), entry.Def)}, map[string]string{}, scopedSkillName(c.name, prefix), description
	}
	commands, groups := current.collectSkillCommandsWithRoot(prefix, len(prefix) == 0)
	return commands, groups, scopedSkillName(c.name, prefix), description
}

func scopedSkillName(name string, prefix []string) string {
	if len(prefix) == 0 {
		return name
	}
	return name + " " + strings.Join(prefix, " ")
}

func commandInfoFromDef(name string, def *CommandDef) CommandInfo {
	return CommandInfo{
		Name:          name,
		Description:   def.Description,
		ArgsSchema:    def.ArgsSchema,
		EnvSchema:     def.EnvSchema,
		OptionsSchema: def.OptionsSchema,
		OutputSchema:  def.OutputSchema,
		Hint:          def.Hint,
		Examples:      def.Examples,
	}
}

func commandSchema(entry *CommandEntry) map[string]any {
	out := map[string]any{}
	if entry == nil || entry.Def == nil {
		return out
	}
	if entry.Def.ArgsSchema != nil {
		out["args"] = schemaToMap(entry.Def.ArgsSchema)
	}
	if entry.Def.EnvSchema != nil {
		out["env"] = schemaToMap(entry.Def.EnvSchema)
	}
	if entry.Def.OptionsSchema != nil {
		out["options"] = schemaToMap(entry.Def.OptionsSchema)
	}
	if entry.Def.OutputSchema != nil {
		out["output"] = schemaToMap(entry.Def.OutputSchema)
	}
	return out
}

func buildIndexManifest(commands []CommandInfo) map[string]any {
	items := make([]map[string]any, 0, len(commands))
	for _, cmd := range commands {
		item := map[string]any{"name": cmd.Name}
		if cmd.Description != "" {
			item["description"] = cmd.Description
		}
		items = append(items, item)
	}
	return map[string]any{"version": "incur.v1", "commands": items}
}

func buildManifest(commands []CommandInfo) map[string]any {
	items := make([]map[string]any, 0, len(commands))
	for _, cmd := range commands {
		item := map[string]any{"name": cmd.Name}
		if cmd.Description != "" {
			item["description"] = cmd.Description
		}
		schema := map[string]any{}
		if cmd.ArgsSchema != nil {
			schema["args"] = schemaToMap(cmd.ArgsSchema)
		}
		if cmd.EnvSchema != nil {
			schema["env"] = schemaToMap(cmd.EnvSchema)
		}
		if cmd.OptionsSchema != nil {
			schema["options"] = schemaToMap(cmd.OptionsSchema)
		}
		if cmd.OutputSchema != nil {
			schema["output"] = schemaToMap(cmd.OutputSchema)
		}
		if len(schema) > 0 {
			item["schema"] = schema
		}
		if len(cmd.Examples) > 0 {
			examples := make([]map[string]any, 0, len(cmd.Examples))
			for _, example := range cmd.Examples {
				item := map[string]any{}
				if example.Description != "" {
					item["description"] = example.Description
				}
				if example.Command != "" {
					item["command"] = example.Command
				}
				examples = append(examples, item)
			}
			item["examples"] = examples
		}
		items = append(items, item)
	}
	return map[string]any{"version": "incur.v1", "commands": items}
}

func mustFormat(value any, format Format) string {
	out, err := FormatValue(value, format)
	if err != nil {
		return err.Error()
	}
	return out
}

func addBuiltinCompletions(candidates *[]Candidate, words []string, index int) {
	current := ""
	if index >= 0 && index < len(words) {
		current = words[index]
	}
	nonFlags := []string{}
	for i := 0; i < index && i < len(words); i++ {
		if !strings.HasPrefix(words[i], "-") {
			nonFlags = append(nonFlags, words[i])
		}
	}
	if len(nonFlags) <= 1 {
		for _, candidate := range []Candidate{
			{Value: "completions", Description: "Generate shell completion script"},
			{Value: "mcp", Description: "Register as MCP server", NoSpace: true},
			{Value: "skills", Description: "Sync skill files to agents", NoSpace: true},
		} {
			if strings.HasPrefix(candidate.Value, current) && !hasCandidate(*candidates, candidate.Value) {
				*candidates = append(*candidates, candidate)
			}
		}
		return
	}
	if len(nonFlags) == 2 {
		parent := nonFlags[1]
		var values []Candidate
		switch parent {
		case "skills", "skill":
			values = []Candidate{
				{Value: "add", Description: "Sync skill files to agents"},
				{Value: "list", Description: "List skills"},
				{Value: "ls", Description: "List skills"},
			}
		case "mcp":
			values = []Candidate{{Value: "add", Description: "Register as MCP server"}}
		}
		for _, candidate := range values {
			if strings.HasPrefix(candidate.Value, current) && !hasCandidate(*candidates, candidate.Value) {
				*candidates = append(*candidates, candidate)
			}
		}
	}
}

func hasCandidate(candidates []Candidate, value string) bool {
	for _, candidate := range candidates {
		if candidate.Value == value {
			return true
		}
	}
	return false
}

func indexOf(values []string, target string) int {
	for i, value := range values {
		if value == target {
			return i
		}
	}
	return -1
}

func firstNonFlag(values []string) string {
	for _, value := range values {
		if !strings.HasPrefix(value, "-") {
			return value
		}
	}
	return ""
}

func suggestCommand(input string, candidates []string) string {
	return helpers.Suggest(input, candidates)
}

func levenshteinLocal(a, b string) int {
	if a == b {
		return 0
	}
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 0
			if a[i-1] != b[j-1] {
				cost = 1
			}
			cur[j] = minInt(cur[j-1]+1, prev[j]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}

func minInt(values ...int) int {
	out := values[0]
	for _, value := range values[1:] {
		if value < out {
			out = value
		}
	}
	return out
}

func plural(n int) string {
	if n == 1 {
		return ""
	}
	return "s"
}
