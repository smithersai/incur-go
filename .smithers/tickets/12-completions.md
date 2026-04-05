# 12: Shell Completions

## Description

Port shell completion generation from `src/Completions.ts` to Go.

## Context

Two parts:
1. **Registration scripts**: shell-specific hook scripts that call the binary with `COMPLETE=<shell>` env var on tab press
2. **Completion logic**: walk the command tree to the cursor position, suggest subcommands, options, or positional arg hints

Supported shells: bash, zsh, fish, nushell.

Output formats are shell-specific:
- bash: `\013`-separated values (`\001` suffix for noSpace)
- zsh: `value:description` newline-separated
- fish: `value\tdescription` newline-separated
- nushell: JSON array

## Source Reference

- `src/Completions.ts` (289 lines)

## Tasks

1. Create `go/completions.go` with:
   - `type Shell string` with constants
   - `type Candidate struct` — Value, Description, NoSpace
   - `func Register(shell Shell, name string) string` — returns shell hook script
   - `func Complete(commands map[string]*CommandEntry, root *CommandDef, argv []string, index int) []Candidate`
   - `func FormatCandidates(shell Shell, candidates []Candidate) string`
2. Port all four shell registration script templates
3. Port the completion walker: resolve scope from argv tokens, suggest options when `-` prefix, suggest subcommands otherwise, handle enum values for option completions
4. Write tests in `go/completions_test.go`

## Acceptance Criteria

- Registration scripts are valid for each shell
- Completion walks command tree correctly
- Option suggestions include kebab-case flags and short aliases
- Enum-typed options suggest possible values
