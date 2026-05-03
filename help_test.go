package incur

import (
	"strings"
	"testing"
)

func TestHelpRedactShortSecrets(t *testing.T) {
	for _, secret := range []string{"x", "ab", "abc", "wxyz"} {
		t.Run(secret, func(t *testing.T) {
			out := FormatCommand("test", CommandHelpOptions{
				Env: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"SECRET": {Type: "string", Description: "a secret"},
					},
				},
				EnvSource:         map[string]string{"SECRET": secret},
				HideGlobalOptions: true,
			})
			value := fieldAfter(out, "set:")
			for _, ch := range secret {
				if strings.ContainsRune(value, ch) {
					t.Fatalf("redacted value %q leaks %q for secret %q", value, string(ch), secret)
				}
			}
		})
	}
}

func TestHelpFormatCommand(t *testing.T) {
	t.Run("formats leaf command with args and options", func(t *testing.T) {
		out := FormatCommand("gh pr list", CommandHelpOptions{
			Description: "List pull requests",
			Args: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"repo": {Type: "string", Description: "Repository in owner/repo format"},
				},
			},
			Options: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"state": {Type: "string", Default: "open", Description: "Filter by state"},
					"limit": {Type: "number", Default: 30, Description: "Max PRs to return"},
				},
				XOrder: []string{"state", "limit"},
			},
		})
		assertOutputContainsAll(t, out, []string{
			"gh pr list \u2014 List pull requests",
			"Usage: gh pr list [repo] [options]",
			"Arguments:",
			"repo  Repository in owner/repo format",
			"--state <string>  Filter by state (default: open)",
			"--limit <number>  Max PRs to return (default: 30)",
			"--token-count                       Print token count of output (instead of output)",
		})
	})

	t.Run("omits sections when no schemas", func(t *testing.T) {
		out := FormatCommand("tool ping", CommandHelpOptions{Description: "Health check"})
		assertOutputContainsAll(t, out, []string{"tool ping \u2014 Health check", "Usage: tool ping", "Global Options:"})
		assertOutputNotContains(t, out, []string{"\nArguments:\n", "\nOptions:\n"})
	})

	t.Run("formats optional args in brackets and required in angle brackets", func(t *testing.T) {
		out := FormatCommand("tool greet", CommandHelpOptions{
			Args: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"name":  {Type: "string", Description: "Name"},
					"title": {Type: "string", Description: "Title"},
				},
				Required: []string{"name"},
				XOrder:   []string{"name", "title"},
			},
		})
		assertOutputContainsAll(t, out, []string{"Usage: tool greet <name> [title]", "name   Name", "title  Title"})
	})

	t.Run("synopsis uses key names and expanded enum values", func(t *testing.T) {
		out := FormatCommand("tool run", CommandHelpOptions{
			Args: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"port":    {Type: "number", Description: "Port number"},
					"verbose": {Type: "boolean", Description: "Verbose"},
					"mode":    {Type: "string", Enum: []any{"fast", "slow"}, Description: "Mode"},
				},
				Required: []string{"port", "mode"},
				XOrder:   []string{"port", "verbose", "mode"},
			},
		})
		if !strings.Contains(out, "Usage: tool run <port> [verbose] <fast|slow>") {
			t.Fatalf("output =\n%s", out)
		}
	})

	t.Run("shows count type in help", func(t *testing.T) {
		out := FormatCommand("tool run", CommandHelpOptions{
			Options: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"verbose": {Type: "number", Default: 0, XCount: true, Description: "Verbosity level"},
				},
			},
			Alias: map[string]string{"verbose": "v"},
		})
		assertOutputContainsAll(t, out, []string{"--verbose, -v <count>", "Verbosity level"})
	})

	t.Run("omits value placeholders for boolean options", func(t *testing.T) {
		out := FormatCommand("tool deploy", CommandHelpOptions{
			Options: boolOptionSchema("dryRun", nil),
		})
		assertLine(t, out, "--dry-run", "  --dry-run  Preview without submitting.")
	})

	t.Run("omits value placeholders for aliased boolean options", func(t *testing.T) {
		out := FormatCommand("tool deploy", CommandHelpOptions{
			Options: boolOptionSchema("dryRun", nil),
			Alias:   map[string]string{"dryRun": "d"},
		})
		assertLine(t, out, "--dry-run", "  --dry-run, -d  Preview without submitting.")
	})

	t.Run("omits default false for boolean options", func(t *testing.T) {
		value := any(false)
		out := FormatCommand("tool deploy", CommandHelpOptions{
			Options: boolOptionSchema("dryRun", &value),
		})
		assertLine(t, out, "--dry-run", "  --dry-run  Preview without submitting.")
	})

	t.Run("shows default true for boolean options", func(t *testing.T) {
		value := any(true)
		out := FormatCommand("tool deploy", CommandHelpOptions{
			Options: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"watch": {Type: "boolean", Default: value, Description: "Watch for changes."},
				},
			},
		})
		assertLine(t, out, "--watch", "  --watch  Watch for changes. (default: true)")
	})

	t.Run("shows enum values for options", func(t *testing.T) {
		out := FormatCommand("tool deploy", CommandHelpOptions{
			Options: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"env": {Type: "string", Enum: []any{"staging", "production"}, Description: "Target environment"},
				},
			},
		})
		if !strings.Contains(out, "--env <staging|production>") {
			t.Fatalf("output =\n%s", out)
		}
	})

	t.Run("shows literal values for union literal options", func(t *testing.T) {
		out := FormatCommand("tool deploy", CommandHelpOptions{
			Options: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"level": {
						AnyOf: []*JSONSchema{
							{Const: "low"},
							{Const: "medium"},
							{Const: "high"},
						},
						Description: "Priority level",
					},
				},
			},
		})
		if !strings.Contains(out, "--level <low|medium|high>") {
			t.Fatalf("output =\n%s", out)
		}
	})

	t.Run("shows deprecated tag for deprecated options", func(t *testing.T) {
		out := FormatCommand("tool deploy", CommandHelpOptions{
			Description: "Deploy app",
			Options: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"zone":   {Type: "string", Description: "Availability zone", Deprecated: true},
					"region": {Type: "string", Description: "Target region"},
				},
				XOrder: []string{"zone", "region"},
			},
		})
		assertOutputContainsAll(t, out, []string{"[deprecated] Availability zone"})
		assertOutputNotContains(t, out, []string{"[deprecated] Target region"})
	})

	t.Run("shows config global options when flag name is set", func(t *testing.T) {
		out := FormatCommand("tool deploy", CommandHelpOptions{
			ConfigFlag: "config",
			Options: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"env": {Type: "string", Enum: []any{"staging", "production"}, Description: "Target environment"},
				},
			},
		})
		assertOutputContainsAll(t, out, []string{
			"--config <path>                     Load JSON option defaults from a file",
			"--no-config                         Disable JSON option defaults for this run",
		})
	})

	t.Run("shows aliases", func(t *testing.T) {
		out := FormatCommand("my-tool", CommandHelpOptions{
			Description: "A test CLI",
			Version:     "1.0.0",
			Aliases:     []string{"mt", "myt"},
			Args: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"url": {Type: "string", Description: "URL to fetch"},
				},
				Required: []string{"url"},
			},
		})
		assertOutputContainsAll(t, out, []string{"my-tool@1.0.0 \u2014 A test CLI", "Aliases: mt, myt", "url  URL to fetch"})
	})
}

func TestHelpFormatRoot(t *testing.T) {
	t.Run("formats root with command list", func(t *testing.T) {
		out := FormatRoot("gh", RootHelpOptions{
			Description: "GitHub CLI",
			Commands: []HelpCommand{
				{Name: "pr list", Description: "List pull requests"},
				{Name: "pr view", Description: "View a pull request"},
				{Name: "issue list", Description: "List issues"},
			},
		})
		assertOutputContainsAll(t, out, []string{
			"gh \u2014 GitHub CLI",
			"Usage: gh <command>",
			"pr list     List pull requests",
			"pr view     View a pull request",
			"issue list  List issues",
		})
	})

	t.Run("formats root with no description", func(t *testing.T) {
		out := FormatRoot("tool", RootHelpOptions{
			Commands: []HelpCommand{{Name: "ping", Description: "Health check"}},
		})
		assertOutputContainsAll(t, out, []string{"tool", "Usage: tool <command>", "ping  Health check"})
	})

	t.Run("shows aliases", func(t *testing.T) {
		out := FormatRoot("my-tool", RootHelpOptions{
			Description: "A test CLI",
			Version:     "1.0.0",
			Aliases:     []string{"mt", "myt"},
			Commands:    []HelpCommand{{Name: "fetch", Description: "Fetch a URL"}},
		})
		assertOutputContainsAll(t, out, []string{"my-tool@1.0.0 \u2014 A test CLI", "Aliases: mt, myt", "fetch  Fetch a URL"})
	})

	t.Run("shows config global options and integrations when root", func(t *testing.T) {
		out := FormatRoot("tool", RootHelpOptions{
			ConfigFlag: "config",
			Root:       true,
			Commands:   []HelpCommand{{Name: "ping", Description: "Health check"}},
		})
		assertOutputContainsAll(t, out, []string{
			"Integrations:",
			"completions  Generate shell completion script",
			"mcp add      Register as MCP server",
			"skills       Sync skill files to agents (add, list)",
			"--mcp                               Start as MCP stdio server",
			"--version                           Show version",
			"--config <path>                     Load JSON option defaults from a file",
		})
	})

	t.Run("integrates root command args with subcommands", func(t *testing.T) {
		out := FormatRoot("tool", RootHelpOptions{
			Description: "A tool with a default action",
			Root:        true,
			RootCommand: &CommandDef{
				ArgsSchema: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"query": {Type: "string", Description: "Search query"},
					},
				},
			},
			Commands: []HelpCommand{
				{Name: "info", Description: "Show info"},
				{Name: "version", Description: "Show version"},
			},
		})
		assertOutputContainsAll(t, out, []string{
			"tool \u2014 A tool with a default action",
			"Usage: tool [query] | <command>",
			"Arguments:",
			"query  Search query",
			"Commands:",
			"info     Show info",
			"version  Show version",
			"Integrations:",
			"Global Options:",
		})
		if strings.Count(out, "Usage:") != 1 {
			t.Fatalf("root help =\n%s\nwant one usage line", out)
		}
	})
}

func boolOptionSchema(name string, defaultValue *any) *JSONSchema {
	field := &JSONSchema{Type: "boolean", Description: "Preview without submitting."}
	if defaultValue != nil {
		field.Default = *defaultValue
	}
	return &JSONSchema{
		Type:       "object",
		Properties: map[string]*JSONSchema{name: field},
	}
}

func fieldAfter(output string, marker string) string {
	index := strings.Index(output, marker)
	if index == -1 {
		return ""
	}
	rest := strings.TrimSpace(output[index+len(marker):])
	return strings.Fields(rest)[0]
}

func assertLine(t *testing.T, output string, contains string, want string) {
	t.Helper()
	for _, line := range strings.Split(output, "\n") {
		if strings.Contains(line, contains) {
			if line != want {
				t.Fatalf("line = %q, want %q\n%s", line, want, output)
			}
			return
		}
	}
	t.Fatalf("no line containing %q in:\n%s", contains, output)
}

func assertOutputNotContains(t *testing.T, output string, values []string) {
	t.Helper()
	for _, value := range values {
		if strings.Contains(output, value) {
			t.Fatalf("output unexpectedly contains %q:\n%s", value, output)
		}
	}
}
