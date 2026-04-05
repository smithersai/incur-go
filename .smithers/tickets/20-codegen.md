# 20: Code Generation CLI (sqlc-inspired)

## Description

Create the `incur generate` CLI tool that reads schema definitions and generates typed Go code.

## Context

This replaces all the TypeScript type-level features (phantom generics, Zod inference, declaration merging). Inspired by sqlc's DX:
1. User writes a config file (`incur.yaml`) defining commands with JSON Schema references
2. User runs `go run github.com/wevm/incur-go/cmd/incur generate`
3. Tool generates Go source files with typed structs and registration code

Generated code includes:
- Typed `Args`, `Options`, `Output` structs per command (from JSON Schema)
- Validation functions
- A `RegisterCommands(cli *incur.Cli)` function that wires everything up
- Typed handler signatures

## Tasks

1. Create `go/cmd/incur/main.go` with `generate` subcommand
2. Create `go/codegen/generate.go` with:
   - `type Config struct` — parsed from `incur.yaml`
   - `type CommandConfig struct` — Name, Description, Args/Options/Output schema paths, Handler name
   - `func Generate(config *Config) error` — reads schemas, produces Go source
3. Create Go templates in `go/codegen/templates/`:
   - Struct template (JSON Schema → Go struct)
   - Command registration template
   - Handler signature template
   - Validation function template
4. Support JSON Schema types → Go type mapping:
   - `string` → `string`
   - `number`/`integer` → `float64`/`int`
   - `boolean` → `bool`
   - `array` → slice
   - `object` → struct (recursive)
   - `enum` → string with constants
   - nullable → pointer
5. Write tests in `go/codegen/generate_test.go`

## Acceptance Criteria

- `incur generate` reads `incur.yaml` and produces valid Go source
- Generated structs match the JSON Schema
- Generated code compiles without errors
- `RegisterCommands()` correctly registers all commands on a Cli
- Handles nested objects, arrays, enums, optional/nullable fields
