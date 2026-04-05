# 16: Skill File Generation

## Description

Port skill file generation from `src/Skill.ts` to Go.

## Context

Skill files are Markdown documents that describe CLI commands for AI agent discovery. Three main functions:
- `index()` — compact command index table (for `--llms`)
- `generate()` — full Markdown with args/options/output/examples tables (for `--llms-full`)
- `split()` — splits commands into multiple files grouped by depth (for `skills add`)
- `hash()` — SHA256-based staleness detection hash

Each command renders with: heading, description, arguments table, env vars table, options table, output table (nested objects expanded inline), examples, hint.

Skill files have YAML frontmatter: `name`, `description`, `requires_bin`, `command`.

## Source Reference

- `src/Skill.ts` (297 lines)

## Dependencies

- Ticket #07 (schema), `crypto/sha256`

## Tasks

1. Create `go/skill.go` with:
   - `type CommandInfo struct` — Name, Description, ArgsSchema, EnvSchema, OptionsSchema, OutputSchema, Hint, Examples
   - `type SkillFile struct` — Dir, Content
   - `func Index(name string, commands []CommandInfo, description string) string`
   - `func Generate(name string, commands []CommandInfo, groups map[string]string) string`
   - `func Split(name string, commands []CommandInfo, depth int, groups map[string]string) []SkillFile`
   - `func Hash(commands []CommandInfo) string`
2. Port Markdown rendering: tables with aligned columns for args, options, env, output
3. Port nested output schema expansion (`schemaToTable`)
4. Port YAML frontmatter generation
5. Write tests in `go/skill_test.go`

## Acceptance Criteria

- `Index()` produces a compact command table
- `Generate()` produces full Markdown with all sections
- `Split()` correctly groups by depth
- `Hash()` produces consistent SHA256-based hashes
- Output matches the TypeScript version's format
