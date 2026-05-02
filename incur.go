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

// ConfigOptions configures JSON config file loading.
type ConfigOptions struct {
	// Enabled enables config discovery and loading.
	Enabled bool
	// Files is the ordered list of config files to search.
	Files []string
	// Flag is the override flag name, defaulting to "--config".
	Flag string
}

// ServeOptions configures ServeWithOptions.
type ServeOptions struct {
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
	_ = stderr

	displayName := firstNonEmpty(opts.DisplayName, c.name)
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

	if flags.mcp {
		return ServeMCP(c.name, c.version, c.commands, MCPOptions{Cli: c})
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
		if handled, err := c.handleBuiltin(stdout, flags, displayName); handled || err != nil {
			return err
		}
	}

	if flags.llms || flags.llmsFull {
		commands, groups := c.collectSkillCommands(nil)
		if flags.llmsFull {
			if !flags.formatExplicit || flags.format == FormatMarkdown {
				_, _ = fmt.Fprintln(stdout, Generate(c.name, commands, groups))
			} else {
				_, _ = fmt.Fprintln(stdout, mustFormat(buildManifest(commands), flags.format))
			}
			return nil
		}
		if !flags.formatExplicit || flags.format == FormatMarkdown {
			_, _ = fmt.Fprintln(stdout, Index(c.name, commands, c.description))
		} else {
			_, _ = fmt.Fprintln(stdout, mustFormat(buildIndexManifest(commands), flags.format))
		}
		return nil
	}

	resolved := c.resolve(flags.filtered)
	if flags.schema {
		schema := commandSchema(resolved.entry)
		_, _ = fmt.Fprintln(stdout, mustFormat(schema, FormatJSON))
		return nil
	}

	if flags.version && !flags.help {
		if c.version != "" {
			_, _ = fmt.Fprintln(stdout, c.version)
		}
		return nil
	}

	if flags.help || resolved.entry == nil && len(flags.filtered) == 0 && c.rootDef == nil {
		if resolved.entry != nil && resolved.entry.Def != nil {
			_, _ = fmt.Fprintln(stdout, FormatCommand(displayName+" "+strings.Join(resolved.path, " "), CommandHelpOptions{
				Description: resolved.entry.Def.Description,
				Args:        resolved.entry.Def.ArgsSchema,
				Options:     resolved.entry.Def.OptionsSchema,
				Env:         resolved.entry.Def.EnvSchema,
				Alias:       resolved.entry.Def.Alias,
				Examples:    resolved.entry.Def.Examples,
				Hint:        resolved.entry.Def.Hint,
				Usage:       resolved.entry.Def.Usage,
				Version:     c.version,
			}))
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
		}))
		return nil
	}

	if resolved.entry == nil {
		return c.writeCommandNotFound(stdout, flags, displayName)
	}

	defaults, err := c.loadDefaults(flags, resolved.path, opts)
	if err != nil {
		return writeError(stdout, err, flags.format, flags.formatExplicit)
	}

	middlewares := resolved.middlewares
	result, err := Execute(resolved.entry.Def, ExecuteOptions{
		Mode:           ParseModeArgv,
		Argv:           resolved.rest,
		Defaults:       defaults,
		EnvSource:      opts.Env,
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
	return c.writeResult(stdout, result, flags, human, resolved.outputPolicy)
}

type resolvedCommand struct {
	entry        *CommandEntry
	path         []string
	rest         []string
	middlewares  []MiddlewareFunc
	outputPolicy OutputPolicy
}

func (c *Cli) resolve(argv []string) resolvedCommand {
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
			if current.rootDef != nil {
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
			return resolvedCommand{path: path, rest: argv[i:], middlewares: middlewares, outputPolicy: policy}
		}
		path = append(path, entry.Name)
		if entry.Group != nil {
			current = entry.Group
			middlewares = append(middlewares, current.middlewares...)
			if current.outputPolicy != "" {
				policy = current.outputPolicy
			}
			if i == len(argv)-1 && current.rootDef != nil {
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

	if current.rootDef != nil {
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

func (c *Cli) handleBuiltin(stdout io.Writer, flags builtinFlags, displayName string) (bool, error) {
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
				HideGlobalOptions: true,
			}))
			return true, nil
		}
		shell := Shell(flags.filtered[1])
		if !isShell(shell) {
			return true, writeError(stdout, NewIncurError(IncurErrorOptions{
				Code:    "INVALID_SHELL",
				Message: fmt.Sprintf("Unknown shell %q. Supported: bash, fish, nushell, zsh", shell),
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
		if sub == "" || flags.help {
			_, _ = fmt.Fprintln(stdout, FormatRoot(displayName+" skills", RootHelpOptions{
				Description: "Sync skill files to agents",
				Commands: []HelpCommand{
					{Name: "add", Description: "Sync skill files to agents"},
					{Name: "list", Description: "List skills"},
				},
				HideGlobalOptions: true,
			}))
			return true, nil
		}
		if sub == "list" || sub == "ls" {
			items, err := ListSkills(c.name, c.commands, c.sync)
			if err != nil {
				return true, err
			}
			if len(items) == 0 {
				_, _ = fmt.Fprintln(stdout, "No skills found.")
				return true, nil
			}
			for _, item := range items {
				marker := "x"
				if item.Installed {
					marker = "✓"
				}
				_, _ = fmt.Fprintf(stdout, "  %s %s\n", marker, item.Name)
			}
			return true, nil
		}
		if sub != "add" {
			return true, writeError(stdout, NewIncurError(IncurErrorOptions{
				Code:    "COMMAND_NOT_FOUND",
				Message: fmt.Sprintf("%q is not a command for %s skills", sub, c.name),
			}), flags.format, flags.formatExplicit)
		}
		result, err := Sync(c.name, c.commands, c.sync)
		if err != nil {
			return true, err
		}
		for _, skill := range result.Skills {
			_, _ = fmt.Fprintf(stdout, "  ✓ %s\n", skill.Name)
		}
		_, _ = fmt.Fprintf(stdout, "\n%d skill%s synced\n", len(result.Skills), plural(len(result.Skills)))
		return true, nil
	case "mcp":
		sub := ""
		if len(flags.filtered) > 1 {
			sub = flags.filtered[1]
		}
		if sub == "" || flags.help {
			_, _ = fmt.Fprintln(stdout, FormatRoot(displayName+" mcp", RootHelpOptions{
				Description:       "Register as MCP server",
				Commands:          []HelpCommand{{Name: "add", Description: "Register as MCP server"}},
				HideGlobalOptions: true,
			}))
			return true, nil
		}
		if sub != "add" {
			return true, writeError(stdout, NewIncurError(IncurErrorOptions{
				Code:    "COMMAND_NOT_FOUND",
				Message: fmt.Sprintf("%q is not a command for %s mcp", sub, c.name),
			}), flags.format, flags.formatExplicit)
		}
		result, err := RegisterMCP(c.name, c.mcp)
		if err != nil {
			return true, err
		}
		_, _ = fmt.Fprintf(stdout, "✓ Registered %s as MCP server\n", c.name)
		if len(result.Agents) > 0 {
			_, _ = fmt.Fprintf(stdout, "  Agents: %s\n", strings.Join(result.Agents, ", "))
		}
		return true, nil
	default:
		return false, nil
	}
}

func (c *Cli) writeCommandNotFound(stdout io.Writer, flags builtinFlags, displayName string) error {
	candidates := []string{}
	for _, name := range canonicalCommandNames(c.commands) {
		candidates = append(candidates, name)
	}
	candidates = append(candidates, "completions", "mcp", "skills")
	suggestion := suggestCommand(firstNonFlag(flags.filtered), candidates)
	message := "Command not found"
	if first := firstNonFlag(flags.filtered); first != "" {
		message = fmt.Sprintf("%q is not a command for %s", first, displayName)
		if suggestion != "" {
			message += fmt.Sprintf(". Did you mean %q?", suggestion)
		}
	}
	return writeError(stdout, NewIncurError(IncurErrorOptions{
		Code:    "COMMAND_NOT_FOUND",
		Message: message,
	}), flags.format, flags.formatExplicit)
}

func (c *Cli) writeResult(stdout io.Writer, result *Result, flags builtinFlags, human bool, policy OutputPolicy) error {
	if result == nil {
		return nil
	}
	renderData := true
	if result.OK && !flags.fullOutput && !flags.formatExplicit && human && policy == OutputPolicyAgentOnly {
		renderData = false
	}
	if result.Stream != nil {
		for item := range result.Stream {
			if !renderData {
				continue
			}
			text, err := FormatValue(item, flags.format)
			if err != nil {
				return err
			}
			_, _ = fmt.Fprintln(stdout, text)
		}
		return nil
	}

	value := resultEnvelope(result, flags.fullOutput || !result.OK)
	if result.OK && !renderData {
		value = nil
	}
	if flags.filter != "" && value != nil {
		paths, err := ParseFilter(flags.filter)
		if err != nil {
			return err
		}
		value = ApplyFilter(value, paths)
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
		_, _ = fmt.Fprintln(stdout, EstimateTokenCount(text))
		return nil
	}
	if flags.tokenLimit != nil || flags.tokenOffset != nil {
		offset := 0
		if flags.tokenOffset != nil {
			offset = *flags.tokenOffset
		}
		limit := EstimateTokenCount(text)
		if flags.tokenLimit != nil {
			limit = *flags.tokenLimit
		}
		text = SliceByTokens(text, offset, limit)
	}
	if strings.TrimSpace(text) != "" {
		_, _ = fmt.Fprintln(stdout, text)
	}
	if result.CTA != nil && result.OK && !flags.fullOutput {
		ctaText, err := FormatValue(map[string]any{"cta": result.CTA}, flags.format)
		if err == nil && ctaText != "" {
			_, _ = fmt.Fprintln(stdout, ctaText)
		}
	}
	if !result.OK {
		return errors.New(result.Error.Message)
	}
	return nil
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
		return nil, nil
	}
	cfgPath = expandPath(cfgPath, opts.Cwd)
	data, err := os.ReadFile(cfgPath)
	if err != nil {
		return nil, err
	}
	var cfg map[string]any
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return defaultsForPath(cfg, path), nil
}

func parseBuiltinFlags(argv []string, cfg ConfigOptions) (builtinFlags, error) {
	flags := builtinFlags{filtered: []string{}, format: FormatTOON}
	cfgFlag := cfg.Flag
	if cfgFlag == "" {
		cfgFlag = "--config"
	}
	for i := 0; i < len(argv); i++ {
		token := argv[i]
		switch {
		case token == "--full-output" || token == "--verbose":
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
			flags.formatExplicit = true
			i++
		case strings.HasPrefix(token, "--format="):
			flags.format = Format(strings.TrimPrefix(token, "--format="))
			flags.formatExplicit = true
		case token == cfgFlag:
			if i+1 >= len(argv) {
				return flags, NewParseError(ParseErrorOptions{Message: "Missing value for " + cfgFlag})
			}
			flags.configPath = argv[i+1]
			i++
		case strings.HasPrefix(token, cfgFlag+"="):
			flags.configPath = strings.TrimPrefix(token, cfgFlag+"=")
		case token == "--no-config":
			flags.noConfig = true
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

func defaultsForPath(cfg map[string]any, path []string) any {
	if len(path) == 0 {
		if options, ok := cfg["options"]; ok {
			return options
		}
		return cfg
	}
	commands, _ := cfg["commands"].(map[string]any)
	if commands == nil {
		return nil
	}
	if value, ok := commands[strings.Join(path, " ")]; ok {
		return value
	}
	node := any(commands)
	for _, part := range path {
		m, ok := node.(map[string]any)
		if !ok {
			return nil
		}
		node = m[part]
	}
	return node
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
	groups := map[string]string{}
	out := []CommandInfo{}
	if c.rootDef != nil {
		name := strings.Join(prefix, " ")
		if name == "" {
			name = c.name
		}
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
			children, childGroups := entry.Group.collectSkillCommands(path)
			out = append(out, children...)
			for k, v := range childGroups {
				groups[k] = v
			}
		}
	}
	return out, groups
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
	if input == "" {
		return ""
	}
	best := ""
	bestScore := 1 << 30
	for _, candidate := range candidates {
		score := levenshteinLocal(input, candidate)
		if strings.HasPrefix(candidate, input) {
			score -= 100
		}
		if score < bestScore {
			bestScore = score
			best = candidate
		}
	}
	if bestScore > len(input)+2 {
		return ""
	}
	return best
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
