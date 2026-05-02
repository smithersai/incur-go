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
		command = name + " --mcp"
	}
	result := &RegisterResult{Command: command}

	args := []string{name, command}
	if opts.Global != nil && !*opts.Global {
		args = append(args, "--local")
	}
	for _, agent := range opts.Agents {
		args = append(args, "--agent", agent)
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
		ampOK, ampErr := RegisterAmp(name, command)
		if ampErr == nil && ampOK {
			result.Agents = append(result.Agents, "Amp")
			return result, nil
		}
		if stderr.Len() > 0 {
			return nil, NewIncurError(IncurErrorOptions{Code: "MCP_ADD_FAILED", Message: stderr.String(), Cause: err})
		}
		return nil, err
	}
	result.Agents = parseRegisteredAgents(stdout.String())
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
	if _, err := os.Stat(filepath.Dir(settingsPath)); err != nil {
		return false, nil
	}
	settings := map[string]any{}
	if data, err := os.ReadFile(settingsPath); err == nil {
		_ = json.Unmarshal(data, &settings)
	}
	mcpServers, _ := settings["mcpServers"].(map[string]any)
	if mcpServers == nil {
		mcpServers = map[string]any{}
		settings["mcpServers"] = mcpServers
	}
	mcpServers[name] = map[string]any{
		"command": command,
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
	return name
}

func parseRegisteredAgents(output string) []string {
	seen := map[string]struct{}{}
	out := []string{}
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
			if name == "" {
				continue
			}
			if _, ok := seen[name]; ok {
				continue
			}
			seen[name] = struct{}{}
			out = append(out, name)
		}
	}
	return out
}
