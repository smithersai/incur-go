# Incur → Go Migration

## Overview

Migrate **incur** — a TypeScript CLI framework for building agent-friendly CLIs — to idiomatic Go. The Go port lives in a new top-level `go/` directory alongside the existing TypeScript source. The Go module is `github.com/wevm/incur-go`.

## What incur Does

incur lets developers define CLI commands with typed schemas for args, options, env vars, and output. A single command definition can be served as:

1. **CLI** — parse argv, run command, write structured output to stdout
2. **HTTP / Fetch** — mount commands behind an HTTP server (net/http)
3. **MCP** — expose commands as Model Context Protocol tools over stdio or HTTP

Additional capabilities:
- **Output formats**: TOON (default, 60% fewer tokens than JSON), JSON, YAML, Markdown, JSONL
- **Token management**: token counting, limiting, pagination via `--token-limit` / `--token-offset`
- **Shell completions**: bash, zsh, fish, nushell
- **Skill files**: generate Markdown documentation that AI agents discover
- **OpenAPI integration**: auto-generate commands from an OpenAPI spec
- **Config files**: load option defaults from JSON config
- **Middleware**: before/after hooks that run around every command

## Architecture Decisions

### 1. Schema System — JSON Schema + Codegen (replaces Zod)

TypeScript incur uses Zod for runtime validation and compile-time type inference. Go has no equivalent library. Instead:

- **Runtime**: JSON Schema validation via a library like `santhosh-tekuri/jsonschema` or `xeipuuv/gojsonschema`
- **Compile-time**: Code generation (inspired by **sqlc**) reads JSON Schema definitions and generates Go structs, validation functions, and command bindings
- A `incur generate` CLI command reads a schema definition file and writes `.go` files
- Users define commands in a declarative format (JSON, YAML, or Go DSL) and run codegen

### 2. Generics — Codegen (replaces TypeScript phantom generics)

TypeScript tracks registered commands through phantom generic parameters. Go generics (1.18+) cannot replicate this. Instead:

- The codegen step produces typed `Args`, `Options`, and `Output` structs per command
- The generated code wires everything together with concrete types — no `interface{}` in user-facing APIs
- Runtime command registration uses a builder/options pattern, but generated code provides full type safety

### 3. Private State — Unexported Struct Fields (replaces WeakMap)

TypeScript uses 6 `WeakMap`s to attach private metadata to `Cli` objects without exposing it on the type. The purpose is encapsulation — keeping internal state (command registry, middlewares, root definition, config flag, output policy) hidden from consumers while allowing the framework to access it.

In Go, this is solved canonically:

- The `Cli` struct has **unexported fields** (lowercase): `commands`, `middlewares`, `rootDef`, `rootOptions`, `configEnabled`, `outputPolicy`
- Public methods on `*Cli` access these fields internally
- No WeakMap-like indirection needed — Go's visibility rules (`exported` vs `unexported`) provide the same encapsulation
- GC behavior is a non-issue since the Cli struct owns its data directly (no weak references needed)

### 4. Middleware — `func(ctx, next)` Chain (idiomatic Go)

TypeScript composes middleware via `reduceRight` over closures. Go equivalent:

```go
type MiddlewareFunc func(ctx *Context, next func() error) error
```

This is the standard Go middleware pattern (similar to `net/http` middleware). The chain is built by wrapping each handler around the next. Context carries typed vars via a `sync.Map` or generated accessor methods.

### 5. Streaming — Channels + Goroutines (replaces AsyncGenerator)

TypeScript commands can return `AsyncGenerator<T>` for streaming output. In Go:

- Commands return `(<-chan T, error)` for streaming, or `(T, error)` for single values
- Middleware wraps the channel in a goroutine, running "after" hooks when the channel closes
- NDJSON streaming uses `bufio.Scanner` over `io.Reader`
- The `Promise.race` pattern for returning a stream while deferring middleware becomes: start a goroutine for the middleware chain, return the channel immediately, goroutine blocks on channel close then runs after-hooks

### 6. Sentinel Pattern — Result Type (idiomatic Go)

TypeScript uses `Symbol.for('incur.sentinel')` to tag ok/error results. In Go:

```go
type Result struct {
    OK    bool
    Data  any
    Error *CommandError
    CTA   *CTABlock
}
```

Commands return `(Result, error)` or use `ctx.OK(data)` / `ctx.Error(...)` helper methods. No sentinel symbols needed — Go's type system handles this directly.

### 7. Node.js API Mappings

| Node.js | Go |
|---|---|
| `fs/promises` | `os`, `io/fs` |
| `path` | `path/filepath` |
| `os.homedir()` | `os.UserHomeDir()` |
| `os.tmpdir()` | `os.TempDir()` |
| `crypto.createHash('sha256')` | `crypto/sha256` |
| `child_process.execFile` | `os/exec` |
| `process.argv` | `os.Args` |
| `process.env` | `os.Getenv()` |
| `process.exit` | `os.Exit()` |
| `process.stdout.isTTY` | `golang.org/x/term` `IsTerminal()` |
| `process.stdin/stdout` | `os.Stdin` / `os.Stdout` |
| `Request/Response/Headers` | `net/http` |
| `URL/URLSearchParams` | `net/url` |
| `TextDecoder` | Native UTF-8 strings |
| Dynamic `import()` | Not applicable — codegen replaces this |

### 8. External Libraries

| npm Package | Go Replacement |
|---|---|
| `zod` | JSON Schema + codegen (see #1) |
| `@modelcontextprotocol/sdk` | `github.com/mark3labs/mcp-go` |
| `@readme/openapi-parser` | `github.com/getkin/kin-openapi` |
| `tokenx` | `github.com/pkoukk/tiktoken-go` |
| `yaml` | `gopkg.in/yaml.v3` |
| `@toon-format/toon` | `github.com/toon-format/toon-go` |

### 9. CLI Chaining — Functional Options Pattern (replaces fluent chaining)

TypeScript uses `cli.command(...).command(...).use(...)` with method chaining. In Go:

```go
cli := incur.New("mycli",
    incur.WithDescription("My CLI tool"),
    incur.WithVersion("1.0.0"),
    incur.WithMiddleware(authMiddleware),
)
cli.Command("list", listCmd)
cli.Command("get", getCmd)
cli.Group("users", usersCli)
```

Builder methods mutate the receiver and don't return for chaining. Commands are registered via `Command()` / `Group()` methods. This is idiomatic Go (see `cobra`, `urfave/cli`).

### 10. Shell Completions — cobra-style or built-in

Generate bash/zsh/fish/nushell completion scripts that call back into the binary with a `COMPLETE` env var. Port the existing script templates directly — they're just string constants. The completion logic (walking the command tree, suggesting options) is straightforward Go.

### 11. Package Structure

```
go/
├── cmd/incur/          # CLI binary for codegen
├── incur.go            # Core Cli type, New(), Command(), Serve(), Fetch()
├── command.go          # Command execution engine
├── parser.go           # Argv/option/env parsing
├── middleware.go        # Middleware types and chain composition
├── formatter.go         # Output formatting (TOON, JSON, YAML, Markdown, JSONL)
├── filter.go           # Output filtering DSL
├── help.go             # Help text generation
├── completions.go      # Shell completion generation + scripts
├── mcp.go              # MCP server (stdio + HTTP)
├── fetch.go            # HTTP/Fetch handler
├── openapi.go          # OpenAPI → command generation
├── skill.go            # Skill file generation
├── schema.go           # JSON Schema utilities
├── errors.go           # Error types (IncurError, ValidationError, ParseError)
├── agents.go           # Agent detection and skill installation
├── syncmcp.go          # MCP server registration with agents
├── syncskills.go       # Skill syncing
├── codegen/            # Code generation from schemas
│   ├── generate.go
│   └── templates/
├── internal/
│   ├── helpers.go      # isRecord, toKebab, levenshtein, suggest
│   └── pm.go           # Package manager detection (not needed in Go?)
└── *_test.go           # Tests colocated
```

### 12. No Multi-Runtime Compat Needed

The TypeScript codebase has Deno/Bun compatibility shims (e.g., `Proxy` for `Deno.env`). None of this applies to Go. Drop all of it.

### 13. Codegen DX (inspired by sqlc)

Users write a config file (e.g., `incur.yaml`) that points to JSON Schema files and command definitions:

```yaml
version: "1"
commands:
  - name: "list"
    args: "./schemas/list-args.json"
    options: "./schemas/list-options.json"
    output: "./schemas/list-output.json"
    description: "List all items"
```

Run `incur generate` and it produces:
- Typed Go structs for args, options, output
- Command registration code
- Validation functions

### 14. Symlink-Based Skill Installation

Port directly using `os.Symlink()`. The fallback-to-copy pattern for Windows uses `os.Link()` or file copy. The agent detection logic (checking `~/.claude`, `~/.cursor`, etc.) maps 1:1.

## What NOT to Port

- TypeScript type-level features (phantom generics, declaration merging, template literal types) — replaced by codegen
- `importCli()` dynamic import pattern — replaced by codegen
- `Typegen.ts` TypeScript declaration generation — Go equivalent is the codegen step
- Deno/Bun runtime compatibility
- npm/pnpm/bun package manager detection (Go has `go install`)
- The `Register` module augmentation pattern

## Testing Strategy

- Use standard `testing` package
- Table-driven tests for parser, formatter, filter
- `testify` for assertions if needed, but standard library preferred
- Snapshot tests: compare output strings against golden files
- Integration tests: compile a test CLI binary and run it as a subprocess
