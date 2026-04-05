# 10: Core Cli Type and Serve

## Description

Port the core `Cli` type, `New()` constructor, command registration, and `Serve()` from `src/Cli.ts` to Go.

## Context

This is the main user-facing API. In TypeScript, `Cli.create()` returns a `Cli` object with `.command()`, `.use()`, `.serve()`, and `.fetch()` methods. In Go, we use a struct with methods.

`Serve()` is the big function — it handles:
- Built-in flag extraction (`--help`, `--version`, `--format`, `--mcp`, `--llms`, `--schema`, `--verbose`, `--json`, `--filter-output`, `--token-limit`, `--token-offset`, `--token-count`, `--config`)
- MCP mode (delegates to mcp.Serve)
- Shell completions (via COMPLETE env var)
- Skills staleness check
- `--llms` / `--llms-full` manifest output
- `--schema` JSON Schema output
- `--help` / `--version` output
- Config file loading
- Command resolution (walk command tree)
- Command execution with middleware
- Output formatting and writing to stdout
- Token limiting/pagination

## Source Reference

- `src/Cli.ts` lines 150-309 — create() and the Cli object
- `src/Cli.ts` lines 447-900+ — serveImpl() (the big one)

## Dependencies

- Ticket #02 (errors), #04 (parser), #05 (formatter), #06 (filter), #07 (schema), #08 (middleware), #09 (command execution)

## Tasks

1. Create `go/incur.go` with:
   - `type Cli struct` — unexported fields: name, description, version, commands (map), middlewares, rootDef, rootOptions, configEnabled, outputPolicy, env/vars schemas, aliases, etc.
   - `func New(name string, opts ...Option) *Cli`
   - Option functions: `WithDescription()`, `WithVersion()`, `WithMiddleware()`, `WithEnv()`, `WithVars()`, `WithConfig()`, `WithFormat()`, `WithOutputPolicy()`, `WithAliases()`, `WithMCP()`, `WithSync()`
   - `func (c *Cli) Command(name string, def *CommandDef) *Cli`
   - `func (c *Cli) Group(name string, sub *Cli) *Cli`
   - `func (c *Cli) Use(mw MiddlewareFunc) *Cli`
   - `func (c *Cli) Serve(argv []string) error` — with `ServeOptions` for testing overrides
   - `func (c *Cli) Name() string` — public accessor
2. Implement `Serve()`:
   - Built-in flag extraction
   - Command tree walking and resolution
   - Dispatch to: help, version, schema, llms, completions, mcp, or command execution
   - Output formatting, filtering, token limiting
   - Human vs agent mode detection (`term.IsTerminal()`)
3. Implement config file loading: search ordered file paths, parse JSON, merge defaults
4. Write tests in `go/incur_test.go`

## Acceptance Criteria

- `New()` creates a CLI with commands registered via `Command()` and `Group()`
- `Serve()` parses argv, resolves commands, runs them, and writes formatted output
- Built-in flags (`--help`, `--version`, `--format`, `--json`, `--mcp`, `--llms`, etc.) all work
- Config file defaults merge correctly
- Human mode shows readable errors, agent mode shows structured output
