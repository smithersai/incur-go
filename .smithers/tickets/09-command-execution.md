# 09: Command Execution Engine

## Description

Port the unified command execution engine from `src/internal/command.ts` to Go.

## Context

The execute function is the core of incur — it takes a command definition, parses input (argv, HTTP params, or MCP params depending on mode), runs middleware, invokes the command handler, and returns a `Result`.

Three parse modes:
- `argv` — CLI mode: both args and options from argv tokens
- `split` — HTTP mode: args from URL path segments, options from body/query
- `flat` — MCP mode: all params from a flat map, split by schema shapes

The function also handles streaming (AsyncGenerator → channel), sentinel results (ok/error), and middleware coordination for streams.

## Source Reference

- `src/internal/command.ts` (434 lines)

## Dependencies

- Ticket #02 (errors), #04 (parser), #07 (schema), #08 (middleware)

## Tasks

1. Create `go/command.go` with:
   - `type CommandDef struct` — Name, Description, ArgsSchema, OptionsSchema, EnvSchema, OutputSchema, Aliases, Handler, Middleware
   - `type CommandHandler func(ctx *CommandContext) (any, error)` — for sync commands
   - `type StreamHandler func(ctx *CommandContext) (<-chan any, error)` — for streaming commands
   - `type CommandContext struct` — Agent, Args, Options, Env, DisplayName, Format, FormatExplicit, Name, Version, Vars, OK/Error helpers
   - `type Result struct` — OK bool, Data any, Error *CommandError, CTA *CTABlock, Stream <-chan any, ExitCode int
   - `type ParseMode string` — `ParseModeArgv`, `ParseModeSplit`, `ParseModeFlat`
   - `func Execute(cmd *CommandDef, opts ExecuteOptions) (*Result, error)`
2. Implement the three parse modes
3. Implement streaming: detect if handler returns a channel, wrap with middleware goroutine coordination
4. Implement `splitParams()` for MCP mode
5. Write tests in `go/command_test.go`

## Acceptance Criteria

- Execute works in all three parse modes
- Streaming commands return a channel and middleware after-hooks run on close
- Errors are properly wrapped as Result with correct codes
- ValidationError from parsing is caught and returned as Result
