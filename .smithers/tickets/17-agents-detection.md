# 17: Agent Detection and Skill Installation

## Description

Port agent detection, skill installation (with symlinks), and skill removal from `src/internal/agents.ts` to Go.

## Context

incur detects which AI agents are installed on the system by checking for config directories (e.g., `~/.claude`, `~/.cursor`, `~/.config/amp`). Agents are categorized as:
- **Universal**: use `.agents/skills/` as project skills dir
- **Non-universal**: have their own skills dir (e.g., `.claude/skills/`, `.windsurf/skills/`)

Skill installation copies files to the canonical `.agents/skills/` location, then creates symlinks from each non-universal agent's dir to the canonical location. Falls back to copy if symlink fails (Windows).

## Source Reference

- `src/internal/agents.ts` (357 lines)

## Tasks

1. Create `go/agents.go` with:
   - `type Agent struct` — Name, GlobalSkillsDir, ProjectSkillsDir, Universal, Detect func
   - `var AllAgents []Agent` — all 20+ agent definitions
   - `func DetectAgents() []Agent` — returns agents installed on system
   - `func InstallSkills(sourceDir string, opts InstallOptions) (*InstallResult, error)`
   - `func RemoveSkill(name string, opts RemoveOptions) error`
2. Port all agent definitions with correct paths for each platform
3. Implement symlink creation with fallback to copy
4. Implement recursive skill discovery (`discoverSkills`)
5. Write tests in `go/agents_test.go`

## Acceptance Criteria

- All 20+ agents from the TS version are defined
- Detection checks `os.Stat` on the expected directories
- Symlinks are created correctly (relative paths)
- Copy fallback works when symlinks fail
- Skill removal cleans up canonical + agent directories
