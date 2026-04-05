# 22: Config File Support

## Description

Port config file loading and JSON Schema generation for config files from `src/Cli.ts` and `src/internal/configSchema.ts` to Go.

## Context

incur supports loading option defaults from a JSON config file:
- Ordered file path search (first existing file wins)
- `~` expansion for home dir
- Optional `--config <path>` flag to override
- Custom loader function support
- Config values merge as defaults (argv takes precedence)

Additionally, a config schema can be generated for IDE autocomplete in JSON config files.

## Source Reference

- Config loading in `src/Cli.ts` serveImpl (~50 lines)
- `src/internal/configSchema.ts` (67 lines)

## Tasks

1. Add config loading to `go/incur.go`:
   - Search ordered file paths
   - Parse JSON config
   - Merge as option defaults per command
   - Support `~` home dir expansion
2. Create config schema generation in `go/schema.go` or dedicated file:
   - `func ConfigSchemaFromCli(cli *Cli) map[string]any`
   - Builds JSON Schema with `options` and `commands` properties
3. Wire up `--config` flag in Serve()
4. Write tests

## Acceptance Criteria

- Config files are discovered and loaded correctly
- Option defaults from config merge properly (argv wins)
- `--config` flag overrides auto-discovery
- Config schema generation produces valid JSON Schema
