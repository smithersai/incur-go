// syncskills.go implements skill syncing between the CLI and agent configurations.
package incur

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
)

// SyncOptions configures skill syncing.
type SyncOptions struct {
	// Cwd is the project working directory.
	Cwd string
	// Depth is the command grouping depth.
	Depth int
	// Description is the root skill description.
	Description string
	// Global installs globally unless explicitly false.
	Global *bool
	// Include contains glob patterns for external skill dirs/files.
	Include []string
	// RootCommand is an optional root command.
	RootCommand *CommandDef
	// Suggestions are example prompts shown after sync.
	Suggestions []string
	// Agents overrides detected agents.
	Agents []Agent
}

// SyncedSkill describes a synced skill.
type SyncedSkill struct {
	// Name is the skill name.
	Name string
	// Description describes the skill.
	Description string
	// Path is the canonical install path when available.
	Path string
}

// SyncResult is returned by Sync.
type SyncResult struct {
	// Skills are generated skill records.
	Skills []SyncedSkill
	// Paths are canonical install paths.
	Paths []string
	// Agents are agent-specific install records.
	Agents []AgentInstall
}

// ListedSkill describes a generated skill and whether it is installed.
type ListedSkill struct {
	// Name is the skill name.
	Name string
	// Description describes the skill.
	Description string
	// Installed indicates whether metadata says it is installed.
	Installed bool
}

type syncMeta struct {
	Hash  string   `json:"hash"`
	Names []string `json:"names"`
	Paths []string `json:"paths"`
}

// Sync generates skill files, installs them, and records metadata.
func Sync(name string, commands map[string]*CommandEntry, opts SyncOptions) (*SyncResult, error) {
	cwd := opts.Cwd
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	depth := opts.Depth
	if depth < 0 {
		depth = 1
	}

	infos, groups := collectEntriesFromMap(commands, opts.RootCommand)
	if opts.Description != "" {
		groups[name] = opts.Description
	}
	hash := Hash(infos)

	tmp, err := os.MkdirTemp("", "incur-skills-*")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(tmp)

	files := Split(name, infos, depth, groups)
	for _, file := range files {
		dir := filepath.Join(tmp, file.Dir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(file.Content), 0o644); err != nil {
			return nil, err
		}
	}
	if err := includeExternalSkills(tmp, cwd, opts.Include); err != nil {
		return nil, err
	}

	global := opts.Global
	install, err := InstallSkills(tmp, InstallOptions{Cwd: cwd, Global: global, Agents: opts.Agents})
	if err != nil {
		return nil, err
	}

	result := &SyncResult{Paths: install.Paths, Agents: install.Agents}
	for i, file := range files {
		skill := SyncedSkill{Name: file.Name, Description: file.Description}
		if i < len(install.Paths) {
			skill.Path = install.Paths[i]
		}
		result.Skills = append(result.Skills, skill)
	}

	meta := syncMeta{Hash: hash, Paths: install.Paths}
	for _, skill := range result.Skills {
		meta.Names = append(meta.Names, skill.Name)
	}
	if err := writeMeta(name, meta); err != nil {
		return nil, err
	}
	return result, nil
}

// ListSkills returns generated skills with installed status from metadata.
func ListSkills(name string, commands map[string]*CommandEntry, opts SyncOptions) ([]ListedSkill, error) {
	infos, groups := collectEntriesFromMap(commands, opts.RootCommand)
	depth := opts.Depth
	if depth < 0 {
		depth = 1
	}
	files := Split(name, infos, depth, groups)
	meta := readMeta(name)
	installed := map[string]struct{}{}
	for i, item := range meta.Names {
		if i >= len(meta.Paths) {
			continue
		}
		if _, err := os.Stat(meta.Paths[i]); err == nil {
			installed[item] = struct{}{}
		}
	}
	out := []ListedSkill{}
	for _, file := range files {
		_, ok := installed[file.Name]
		out = append(out, ListedSkill{Name: file.Name, Description: file.Description, Installed: ok})
	}
	return out, nil
}

// ReadHash reads the last synced command hash.
func ReadHash(name string) string {
	return readMeta(name).Hash
}

// HasInstalledSkills reports whether metadata and at least one installed path exist.
func HasInstalledSkills(name string, opts SyncOptions) bool {
	meta := readMeta(name)
	for _, path := range meta.Paths {
		if _, err := os.Stat(path); err == nil {
			return true
		}
	}
	return false
}

func collectEntriesFromMap(commands map[string]*CommandEntry, root *CommandDef) ([]CommandInfo, map[string]string) {
	out := []CommandInfo{}
	groups := map[string]string{}
	if root != nil {
		out = append(out, commandInfoFromDef("", root))
	}
	var walk func(prefix []string, entries map[string]*CommandEntry)
	walk = func(prefix []string, entries map[string]*CommandEntry) {
		for _, name := range canonicalCommandNames(entries) {
			entry := entries[name]
			path := append(append([]string{}, prefix...), name)
			if entry.Def != nil {
				out = append(out, commandInfoFromDef(strings.Join(path, " "), entry.Def))
			}
			if entry.Group != nil {
				if entry.Group.description != "" {
					groups[strings.Join(path, " ")] = entry.Group.description
				}
				walk(path, entry.Group.commands)
			}
		}
	}
	walk(nil, commands)
	return out, groups
}

func includeExternalSkills(dst string, cwd string, patterns []string) error {
	for _, pattern := range patterns {
		if !filepath.IsAbs(pattern) {
			pattern = filepath.Join(cwd, pattern)
		}
		matches, err := filepath.Glob(pattern)
		if err != nil {
			return err
		}
		for _, match := range matches {
			info, err := os.Stat(match)
			if err != nil {
				continue
			}
			name := sanitizeName(strings.TrimSuffix(filepath.Base(match), filepath.Ext(match)))
			target := filepath.Join(dst, name)
			if info.IsDir() {
				if err := copyDir(match, target); err != nil {
					return err
				}
			} else {
				if err := os.MkdirAll(target, 0o755); err != nil {
					return err
				}
				if err := copyFile(match, filepath.Join(target, "SKILL.md")); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func metaPath(name string) string {
	home, _ := os.UserHomeDir()
	dataHome := strings.TrimSpace(os.Getenv("XDG_DATA_HOME"))
	if dataHome == "" {
		dataHome = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(dataHome, "incur", sanitizeName(name)+".json")
}

func writeMeta(name string, meta syncMeta) error {
	path := metaPath(name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func readMeta(name string) syncMeta {
	data, err := os.ReadFile(metaPath(name))
	if err != nil {
		return syncMeta{}
	}
	var meta syncMeta
	if json.Unmarshal(data, &meta) != nil {
		return syncMeta{}
	}
	return meta
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
