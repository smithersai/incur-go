// agents.go implements agent detection and skill installation for AI coding assistants.
package incur

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Agent describes an AI coding assistant skill location.
type Agent struct {
	// Name is the display name.
	Name string
	// GlobalSkillsDir is the absolute global skills directory.
	GlobalSkillsDir string
	// ProjectSkillsDir is the project-relative skills directory.
	ProjectSkillsDir string
	// Universal means the agent uses .agents/skills directly.
	Universal bool
	// Detect checks whether the agent is installed.
	Detect func() bool
}

// AgentInstall describes a per-agent skill install.
type AgentInstall struct {
	// Agent is the display name.
	Agent string
	// Path is the installed skill path.
	Path string
	// Mode is "symlink" or "copy".
	Mode string
}

// InstallOptions configures InstallSkills.
type InstallOptions struct {
	// Agents overrides detected agents.
	Agents []Agent
	// Cwd is the working directory for project installs.
	Cwd string
	// Global installs globally unless explicitly false.
	Global *bool
}

// InstallResult is returned by InstallSkills.
type InstallResult struct {
	// Paths are canonical installed skill paths.
	Paths []string
	// Agents are non-universal agent install details.
	Agents []AgentInstall
}

// RemoveOptions configures RemoveSkill.
type RemoveOptions struct {
	// Cwd is the working directory for project installs.
	Cwd string
	// Global removes globally unless explicitly false.
	Global *bool
}

// AllAgents returns all known agent definitions.
func AllAgents() []Agent {
	home, _ := os.UserHomeDir()
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		configHome = filepath.Join(home, ".config")
	}
	claudeHome := strings.TrimSpace(os.Getenv("CLAUDE_CONFIG_DIR"))
	if claudeHome == "" {
		claudeHome = filepath.Join(home, ".claude")
	}
	codexHome := strings.TrimSpace(os.Getenv("CODEX_HOME"))
	if codexHome == "" {
		codexHome = filepath.Join(home, ".codex")
	}

	exists := func(path string) func() bool {
		return func() bool {
			_, err := os.Stat(path)
			return err == nil
		}
	}

	return []Agent{
		{Name: "Amp", GlobalSkillsDir: filepath.Join(configHome, "agents", "skills"), ProjectSkillsDir: ".agents/skills", Universal: true, Detect: exists(filepath.Join(configHome, "amp"))},
		{Name: "Cline", GlobalSkillsDir: filepath.Join(home, ".agents", "skills"), ProjectSkillsDir: ".agents/skills", Universal: true, Detect: exists(filepath.Join(home, ".cline"))},
		{Name: "Codex", GlobalSkillsDir: filepath.Join(codexHome, "skills"), ProjectSkillsDir: ".agents/skills", Universal: true, Detect: exists(codexHome)},
		{Name: "Cursor", GlobalSkillsDir: filepath.Join(home, ".cursor", "skills"), ProjectSkillsDir: ".agents/skills", Universal: true, Detect: exists(filepath.Join(home, ".cursor"))},
		{Name: "Gemini CLI", GlobalSkillsDir: filepath.Join(home, ".gemini", "skills"), ProjectSkillsDir: ".agents/skills", Universal: true, Detect: exists(filepath.Join(home, ".gemini"))},
		{Name: "GitHub Copilot", GlobalSkillsDir: filepath.Join(home, ".copilot", "skills"), ProjectSkillsDir: ".agents/skills", Universal: true, Detect: exists(filepath.Join(home, ".copilot"))},
		{Name: "Kimi CLI", GlobalSkillsDir: filepath.Join(configHome, "agents", "skills"), ProjectSkillsDir: ".agents/skills", Universal: true, Detect: exists(filepath.Join(home, ".kimi"))},
		{Name: "OpenCode", GlobalSkillsDir: filepath.Join(configHome, "opencode", "skills"), ProjectSkillsDir: ".agents/skills", Universal: true, Detect: exists(filepath.Join(configHome, "opencode"))},
		{Name: "Claude Code", GlobalSkillsDir: filepath.Join(claudeHome, "skills"), ProjectSkillsDir: ".claude/skills", Universal: false, Detect: exists(claudeHome)},
		{Name: "Windsurf", GlobalSkillsDir: filepath.Join(home, ".codeium", "windsurf", "skills"), ProjectSkillsDir: ".windsurf/skills", Universal: false, Detect: exists(filepath.Join(home, ".codeium", "windsurf"))},
		{Name: "Continue", GlobalSkillsDir: filepath.Join(home, ".continue", "skills"), ProjectSkillsDir: ".continue/skills", Universal: false, Detect: exists(filepath.Join(home, ".continue"))},
		{Name: "Roo", GlobalSkillsDir: filepath.Join(home, ".roo", "skills"), ProjectSkillsDir: ".roo/skills", Universal: false, Detect: exists(filepath.Join(home, ".roo"))},
		{Name: "Kilo", GlobalSkillsDir: filepath.Join(home, ".kilocode", "skills"), ProjectSkillsDir: ".kilocode/skills", Universal: false, Detect: exists(filepath.Join(home, ".kilocode"))},
		{Name: "Goose", GlobalSkillsDir: filepath.Join(configHome, "goose", "skills"), ProjectSkillsDir: ".goose/skills", Universal: false, Detect: exists(filepath.Join(configHome, "goose"))},
		{Name: "Augment", GlobalSkillsDir: filepath.Join(home, ".augment", "skills"), ProjectSkillsDir: ".augment/skills", Universal: false, Detect: exists(filepath.Join(home, ".augment"))},
		{Name: "Trae", GlobalSkillsDir: filepath.Join(home, ".trae", "skills"), ProjectSkillsDir: ".trae/skills", Universal: false, Detect: exists(filepath.Join(home, ".trae"))},
		{Name: "Junie", GlobalSkillsDir: filepath.Join(home, ".junie", "skills"), ProjectSkillsDir: ".junie/skills", Universal: false, Detect: exists(filepath.Join(home, ".junie"))},
		{Name: "Crush", GlobalSkillsDir: filepath.Join(configHome, "crush", "skills"), ProjectSkillsDir: ".crush/skills", Universal: false, Detect: exists(filepath.Join(configHome, "crush"))},
		{Name: "Kiro CLI", GlobalSkillsDir: filepath.Join(home, ".kiro", "skills"), ProjectSkillsDir: ".kiro/skills", Universal: false, Detect: exists(filepath.Join(home, ".kiro"))},
		{Name: "Qwen Code", GlobalSkillsDir: filepath.Join(home, ".qwen", "skills"), ProjectSkillsDir: ".qwen/skills", Universal: false, Detect: exists(filepath.Join(home, ".qwen"))},
		{Name: "OpenHands", GlobalSkillsDir: filepath.Join(home, ".openhands", "skills"), ProjectSkillsDir: ".openhands/skills", Universal: false, Detect: exists(filepath.Join(home, ".openhands"))},
	}
}

// DetectAgents returns installed agents.
func DetectAgents() []Agent {
	out := []Agent{}
	for _, agent := range AllAgents() {
		if agent.Detect != nil && agent.Detect() {
			out = append(out, agent)
		}
	}
	return out
}

// Detect is an alias for DetectAgents.
func Detect() []Agent {
	return DetectAgents()
}

// InstallSkills installs skill directories and links non-universal agents.
func InstallSkills(sourceDir string, opts InstallOptions) (*InstallResult, error) {
	isGlobal := true
	if opts.Global != nil {
		isGlobal = *opts.Global
	}
	cwd := opts.Cwd
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	home, _ := os.UserHomeDir()
	base := cwd
	if isGlobal {
		base = home
	}
	canonicalBase := filepath.Join(base, ".agents", "skills")
	agents := opts.Agents
	if agents == nil {
		agents = DetectAgents()
	}

	result := &InstallResult{}
	skills, err := discoverSkills(sourceDir)
	if err != nil {
		return nil, err
	}
	if len(skills) == 0 {
		return result, nil
	}
	if err := os.MkdirAll(canonicalBase, 0o755); err != nil {
		return nil, err
	}
	resolvedBase, err := resolveSkillDir(canonicalBase)
	if err != nil {
		return nil, err
	}
	canonicalInfo, err := os.Stat(resolvedBase)
	if err != nil {
		return nil, err
	}
	sources, err := skillSourceDirs(skills)
	if err != nil {
		return nil, err
	}

	// Check the entire batch before replacing anything: a renamed skill
	// could otherwise overwrite a later skill's source.
	for i, skill := range skills {
		// Do not recursively copy the staging directory into itself.
		if rel, err := filepath.Rel(skill.dir, resolvedBase); !skill.root && err == nil && filepath.IsLocal(rel) {
			return nil, fmt.Errorf("cannot install inside source skill %s", skill.dir)
		}
		target, err := skillChildDir(canonicalBase, skill.name)
		if err != nil {
			return nil, err
		}
		if source := sources.at(target); source != "" {
			if source != skill.dir {
				return nil, fmt.Errorf("installing %q would delete source directory %s", skill.name, source)
			}
			skills[i].inPlace = true
		}
		skills[i].target = target
	}
	for _, skill := range skills {
		canonicalDir := skill.target
		if !skill.inPlace {
			if err := replaceSkill(skill, canonicalBase); err != nil {
				return nil, err
			}
		}
		result.Paths = append(result.Paths, canonicalDir)

		for _, agent := range agents {
			if agent.Universal {
				continue
			}
			agentSkillsDir := agent.GlobalSkillsDir
			if !isGlobal {
				agentSkillsDir = filepath.Join(cwd, agent.ProjectSkillsDir)
			}
			agentDir, err := skillChildDir(agentSkillsDir, skill.name)
			if err != nil {
				continue
			}
			// The agent may use a symlink to the shared skills directory.
			if info, err := os.Stat(agentSkillsDir); err == nil && os.SameFile(info, canonicalInfo) {
				continue
			}
			if sources.at(agentDir) != "" {
				continue
			}
			if err := rmForce(agentDir); err != nil {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(agentDir), 0o755); err != nil {
				continue
			}
			rel, err := filepath.Rel(resolveParent(filepath.Dir(agentDir)), resolveParent(canonicalDir))
			if err == nil && os.Symlink(rel, agentDir) == nil {
				result.Agents = append(result.Agents, AgentInstall{Agent: agent.Name, Path: agentDir, Mode: "symlink"})
				continue
			}
			if copyDir(canonicalDir, agentDir) == nil {
				result.Agents = append(result.Agents, AgentInstall{Agent: agent.Name, Path: agentDir, Mode: "copy"})
			}
		}
	}
	return result, nil
}

// RemoveSkill removes a skill from canonical and agent-specific directories.
func RemoveSkill(name string, opts RemoveOptions) error {
	isGlobal := true
	if opts.Global != nil {
		isGlobal = *opts.Global
	}
	cwd := opts.Cwd
	if cwd == "" {
		cwd, _ = os.Getwd()
	}
	home, _ := os.UserHomeDir()
	base := cwd
	if isGlobal {
		base = home
	}
	if dir, err := skillChildDir(filepath.Join(base, ".agents", "skills"), name); err == nil {
		if err := rmForce(dir); err != nil {
			return err
		}
	}
	for _, agent := range DetectAgents() {
		if agent.Universal {
			continue
		}
		dir := agent.GlobalSkillsDir
		if !isGlobal {
			dir = filepath.Join(cwd, agent.ProjectSkillsDir)
		}
		target, err := skillChildDir(dir, name)
		if err != nil {
			continue
		}
		if err := rmForce(target); err != nil {
			return err
		}
	}
	return nil
}

type discoveredSkill struct {
	name    string
	dir     string
	root    bool
	target  string
	inPlace bool
}

// Record each source and its ancestors once. Compare file identities to
// account for symlinked parents and case-insensitive filesystems.
type skillSources map[string]os.FileInfo

func skillSourceDirs(skills []discoveredSkill) (skillSources, error) {
	dirs := make(skillSources)
	for _, skill := range skills {
		for dir := skill.dir; dirs[dir] == nil; dir = filepath.Dir(dir) {
			info, err := os.Stat(dir)
			if err != nil {
				return nil, err
			}
			dirs[dir] = info
		}
	}
	return dirs, nil
}

func (dirs skillSources) at(target string) string {
	// Removing a symlink removes only the link, so do not follow the leaf.
	info, err := os.Lstat(target)
	if err == nil && info.IsDir() {
		for dir, source := range dirs {
			if os.SameFile(info, source) {
				return dir
			}
		}
	}
	return ""
}

func replaceSkill(skill discoveredSkill, base string) error {
	// Finish copying before removing a working installation.
	tmp, err := os.MkdirTemp(base, ".install-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	staged := filepath.Join(tmp, "skill")
	if skill.root {
		err = copyFile(filepath.Join(skill.dir, "SKILL.md"), filepath.Join(staged, "SKILL.md"))
	} else {
		err = copyDir(skill.dir, staged)
	}
	if err != nil {
		return err
	}
	if err := rmForce(skill.target); err != nil {
		return err
	}
	return os.Rename(staged, skill.target)
}

func resolveSkillDir(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}

func discoverSkills(rootDir string) ([]discoveredSkill, error) {
	if rootDir == "" {
		return nil, fmt.Errorf("missing skill source directory")
	}
	out := []discoveredSkill{}
	// WalkDir does not follow a symlink at its root.
	root, err := resolveSkillDir(rootDir)
	if err != nil {
		return nil, err
	}
	err = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			if path == root {
				return fmt.Errorf("skill source is not a directory: %s", rootDir)
			}
			return nil
		}
		skillPath := filepath.Join(path, "SKILL.md")
		if _, err := os.Stat(skillPath); err != nil {
			return nil
		}
		name := filepath.Base(path)
		if path == root {
			name = filepath.Base(rootDir)
		}
		if data, err := os.ReadFile(skillPath); err == nil {
			if match := regexp.MustCompile(`(?m)^name:\s*"?([^"\n]+)"?`).FindSubmatch(data); len(match) > 1 {
				name = string(match[1])
			}
		}
		out = append(out, discoveredSkill{name: sanitizeName(name), dir: path, root: path == root})
		return filepath.SkipDir
	})
	sort.Slice(out, func(i, j int) bool { return out[i].name < out[j].name })
	return out, err
}

func sanitizeName(name string) string {
	name = strings.TrimSpace(name)
	var b strings.Builder
	lastDash := false
	for _, r := range name {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '-' || r == '.' {
			b.WriteRune(r)
			lastDash = false
			continue
		}
		if r == '/' || r == '\\' || unicode.IsSpace(r) {
			if !lastDash {
				b.WriteByte('-')
				lastDash = true
			}
			continue
		}
		if !lastDash {
			b.WriteByte('-')
			lastDash = true
		}
	}
	name = b.String()
	for strings.Contains(name, "..") {
		name = strings.ReplaceAll(name, "..", ".")
	}
	name = strings.Trim(name, ".- ")
	if len(name) > 255 {
		name = name[:255]
		name = strings.Trim(name, ".- ")
	}
	if name == "" || name == "." || name == ".." {
		return "skill"
	}
	return name
}

func skillChildDir(base, name string) (string, error) {
	cleanBase := filepath.Clean(base)
	cleanName := sanitizeName(name)
	target := filepath.Join(cleanBase, cleanName)
	rel, err := filepath.Rel(cleanBase, target)
	if err != nil {
		return "", err
	}
	if rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("unsafe skill path %q under %q", name, base)
	}
	return target, nil
}

func rmForce(path string) error {
	return os.RemoveAll(path)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	info, err := in.Stat()
	if err != nil {
		return err
	}
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	closeErr := out.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func copyDir(src, dst string) error {
	return filepath.WalkDir(src, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		return copyFile(path, target)
	})
}

func resolveParent(dir string) string {
	if real, err := filepath.EvalSymlinks(dir); err == nil {
		return real
	}
	parent := filepath.Dir(dir)
	if parent == dir {
		return dir
	}
	if real, err := filepath.EvalSymlinks(parent); err == nil {
		return filepath.Join(real, filepath.Base(dir))
	}
	return dir
}
