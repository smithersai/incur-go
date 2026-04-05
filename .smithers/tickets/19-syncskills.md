# 19: Skill Syncing (SyncSkills)

## Description

Port skill syncing from `src/SyncSkills.ts` to Go.

## Context

`sync()` is the main function that:
1. Collects command info from the command tree
2. Generates skill files via `Skill.split()`
3. Writes them to a temp directory
4. Optionally includes external SKILL.md files matched by glob patterns
5. Installs via `Agents.install()` (canonical copy + symlinks)
6. Removes stale skills from previous installs
7. Writes a metadata file (hash + skill names) for staleness detection

Staleness detection: `readHash()` reads the stored hash and compares against current command tree hash.

## Source Reference

- `src/SyncSkills.ts` (203 lines)

## Dependencies

- Ticket #16 (skill generation), #17 (agents)

## Tasks

1. Create `go/syncskills.go` with:
   - `func Sync(name string, commands map[string]*CommandEntry, opts SyncOptions) (*SyncResult, error)`
   - `func ReadHash(name string) string` — reads stored hash for staleness check
   - Internal: `collectEntries()`, `resolvePackageRoot()`, `writeMeta()`, `readMeta()`
2. Implement glob-based external skill inclusion (`filepath.Glob`)
3. Implement metadata storage at `~/.local/share/incur/<name>.json`
4. Write tests in `go/syncskills_test.go`

## Acceptance Criteria

- Sync generates and installs skill files correctly
- External skills are included via glob patterns
- Stale skills from previous installs are removed
- Hash-based staleness detection works
