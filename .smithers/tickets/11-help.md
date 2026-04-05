# 11: Help Text Generation

## Description

Port help text generation from `src/Help.ts` to Go.

## Context

Two main functions:
- `formatRoot()` — help for a router CLI or command group (lists subcommands)
- `formatCommand()` — help for a leaf command (shows args, options, env vars, examples, usage patterns)

Help text includes:
- Header with name, version, description
- Synopsis line
- Aliases
- Commands table (for routers)
- Arguments table with type, required, description
- Options table with flag, type, default, description
- Environment variables table with current values from env
- Usage patterns
- Examples
- Hints
- Global options section (built-in flags)

## Source Reference

- `src/Help.ts` (~300 lines)

## Dependencies

- Ticket #07 (schema) for introspecting field types

## Tasks

1. Create `go/help.go` with:
   - `func FormatRoot(name string, opts RootHelpOptions) string`
   - `func FormatCommand(name string, opts CommandHelpOptions) string`
   - Options structs with all the fields from the TS version
2. Port the table formatting: padded columns for commands, args, options, env
3. Port the global options section (built-in flags like `--format`, `--help`, `--version`, etc.)
4. Port the schema introspection for rendering types, defaults, and descriptions
5. Write tests in `go/help_test.go`

## Acceptance Criteria

- Router help shows subcommands in aligned columns
- Command help shows args, options, env tables correctly
- Examples render in code blocks
- Global options section shows all built-in flags
