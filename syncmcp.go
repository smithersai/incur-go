// syncmcp.go implements MCP server registration with AI agent configurations.
package incur

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

// RegisterOptions configures MCP registration.
type RegisterOptions struct {
	// Command overrides the command agents run.
	Command string
	// Global installs globally unless explicitly false.
	Global *bool
	// Agents targets specific agent names.
	Agents []string
	// AddMCPBin overrides the add-mcp executable.
	AddMCPBin string
}

// RegisterResult describes registered MCP agents.
type RegisterResult struct {
	// Command is the command registered with agents.
	Command string
	// Agents are agent names reported as registered.
	Agents []string
}

// RegisterMCP registers name as an MCP server with supported agents.
func RegisterMCP(name string, opts RegisterOptions) (*RegisterResult, error) {
	command := opts.Command
	if command == "" {
		command = DetectPackageSpecifier(name) + " --mcp"
	}
	result := &RegisterResult{Command: command}

	ampOnly := len(opts.Agents) == 1 && strings.EqualFold(opts.Agents[0], "amp")
	if !ampOnly {
		args := []string{command, "--name", name, "-y"}
		if opts.Global == nil || *opts.Global {
			args = append(args, "-g")
		}
		for _, agent := range opts.Agents {
			if strings.EqualFold(agent, "amp") {
				continue
			}
			args = append(args, "-a", agent)
		}
		bin := opts.AddMCPBin
		if bin == "" {
			bin = "add-mcp"
		}
		cmd := exec.Command(bin, args...)
		var stdout bytes.Buffer
		var stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		if err := cmd.Run(); err != nil {
			if len(opts.Agents) != 0 && !containsFold(opts.Agents, "amp") {
				if stderr.Len() > 0 {
					return nil, NewIncurError(IncurErrorOptions{Code: "MCP_ADD_FAILED", Message: stderr.String(), Cause: err})
				}
				return nil, err
			}
		} else {
			result.Agents = append(result.Agents, parseRegisteredAgents(stdout.String())...)
		}
	}
	if len(opts.Agents) == 0 || containsFold(opts.Agents, "amp") {
		ampOK, ampErr := RegisterAmp(name, command)
		if ampErr != nil {
			return nil, ampErr
		}
		if ampOK {
			result.Agents = append(result.Agents, "Amp")
		}
	}
	return result, nil
}

// RegisterAmp writes Amp MCP settings directly.
func RegisterAmp(name, command string) (bool, error) {
	home, _ := os.UserHomeDir()
	configHome := os.Getenv("XDG_CONFIG_HOME")
	if configHome == "" {
		configHome = filepath.Join(home, ".config")
	}
	settingsPath := filepath.Join(configHome, "amp", "settings.json")
	settings := map[string]any{}
	if data, err := os.ReadFile(settingsPath); err == nil {
		if json.Unmarshal(data, &settings) != nil {
			return false, nil
		}
	}
	mcpServers, _ := settings["amp.mcpServers"].(map[string]any)
	if mcpServers == nil {
		mcpServers = map[string]any{}
		settings["amp.mcpServers"] = mcpServers
	}
	parts := strings.Fields(command)
	if len(parts) == 0 {
		return false, nil
	}
	mcpServers[name] = map[string]any{
		"command": parts[0],
		"args":    parts[1:],
	}
	if err := os.MkdirAll(filepath.Dir(settingsPath), 0o755); err != nil {
		return false, err
	}
	data, err := json.MarshalIndent(settings, "", "  ")
	if err != nil {
		return false, err
	}
	if err := os.WriteFile(settingsPath, data, 0o644); err != nil {
		return false, err
	}
	return true, nil
}

// DetectPackageSpecifier returns the command/package specifier for a CLI name.
func DetectPackageSpecifier(name string) string {
	bin := ""
	if len(os.Args) > 1 {
		bin = os.Args[1]
	} else if len(os.Args) > 0 {
		bin = os.Args[0]
	}
	if bin == "" {
		return name
	}
	idx := strings.Index(filepath.ToSlash(bin), "/node_modules/")
	if idx == -1 {
		return name
	}
	root := filepath.FromSlash(filepath.ToSlash(bin)[:idx])
	data, err := os.ReadFile(filepath.Join(root, "package.json"))
	if err != nil {
		return name
	}
	var pkg struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	if json.Unmarshal(data, &pkg) != nil {
		return name
	}
	spec := pkg.Dependencies[name]
	if spec == "" || len(pkg.Dependencies) != 1 {
		return name
	}
	if strings.HasPrefix(spec, "http://") || strings.HasPrefix(spec, "https://") || strings.HasPrefix(spec, "file:") {
		return spec
	}
	if spec[0] >= '0' && spec[0] <= '9' {
		return name + "@" + spec
	}
	return name
}

func containsFold(values []string, target string) bool {
	for _, value := range values {
		if strings.EqualFold(value, target) {
			return true
		}
	}
	return false
}

func parseRegisteredAgents(output string) []string {
	seen := map[string]struct{}{}
	out := []string{}
	add := func(name string) {
		name = strings.TrimSpace(name)
		if name == "" {
			return
		}
		if _, ok := seen[name]; ok {
			return
		}
		seen[name] = struct{}{}
		out = append(out, name)
	}
	for _, line := range strings.Split(output, "\n") {
		if !strings.Contains(line, "✓") && !strings.Contains(line, "✔") {
			continue
		}
		cleaned := strings.NewReplacer("│", "", "┃", "", "|", "").Replace(line)
		if i := strings.LastIndexAny(cleaned, "✓✔"); i != -1 {
			cleaned = cleaned[i+len("✓"):]
		}
		if i := strings.Index(cleaned, ":"); i != -1 {
			cleaned = cleaned[:i]
		}
		add(cleaned)
	}
	patterns := []*regexp.Regexp{
		regexp.MustCompile(`(?i)registered.*?(?:for|with)\s+([A-Za-z0-9 _-]+)`),
		regexp.MustCompile(`(?m)^\s*[✓✔]\s*([A-Za-z0-9 _-]+)`),
	}
	for _, pattern := range patterns {
		for _, match := range pattern.FindAllStringSubmatch(output, -1) {
			if len(match) < 2 {
				continue
			}
			name := strings.TrimSpace(match[1])
			add(name)
		}
	}
	return out
}
