package incur

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestCliLLMSParity(t *testing.T) {
	t.Run("llms-full JSON scopes to leaf command", func(t *testing.T) {
		cli := New("test")
		cli.Command("ping", &CommandDef{Description: "Health check", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		}})
		cli.Command("greet", &CommandDef{Description: "Greet someone", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{}, nil
		}})

		manifest := serveManifestJSON(t, cli, []string{"--llms-full", "--format", "json", "ping"})
		commands := manifest["commands"].([]any)
		if len(commands) != 1 || commands[0].(map[string]any)["name"] != "ping" {
			t.Fatalf("commands = %#v", commands)
		}
	})

	t.Run("llms-full JSON scopes to group", func(t *testing.T) {
		pr := New("pr", WithDescription("PR management"))
		pr.Command("list", &CommandDef{Description: "List PRs", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{}, nil
		}})
		pr.Command("create", &CommandDef{Description: "Create PR", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{}, nil
		}})
		cli := New("test")
		cli.Group("pr", pr)
		cli.Command("ping", &CommandDef{Description: "Health check", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{}, nil
		}})

		manifest := serveManifestJSON(t, cli, []string{"--llms-full", "--format", "json", "pr"})
		commands := manifest["commands"].([]any)
		if len(commands) != 2 {
			t.Fatalf("commands = %#v, want 2", commands)
		}
		for _, raw := range commands {
			name := raw.(map[string]any)["name"].(string)
			if !strings.HasPrefix(name, "pr ") {
				t.Fatalf("command name = %q, want pr prefix", name)
			}
		}
	})

	t.Run("llms markdown scopes to subtree and uses scoped command prefix", func(t *testing.T) {
		auth := New("auth", WithDescription("Authentication"))
		auth.Command("login", &CommandDef{Description: "Log in", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{}, nil
		}})
		auth.Command("logout", &CommandDef{Description: "Log out", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{}, nil
		}})
		cli := New("test")
		cli.Group("auth", auth)
		cli.Command("ping", &CommandDef{Description: "Health check", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{}, nil
		}})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"auth", "--llms"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"# test auth", "test auth login", "test auth logout"})
		assertOutputNotContains(t, out.String(), []string{"ping", "auth auth"})
		for _, argv := range [][]string{{"auth", "--llms-full"}, {"auth", "login", "--llms-full"}} {
			full := serveSetup(t, cli, argv...)
			assertOutputContainsAll(t, full, []string{"# test auth login"})
			assertOutputNotContains(t, full, []string{"auth auth"})
		}
	})

	t.Run("llms includes root command and hints", func(t *testing.T) {
		cli := New("my-cli",
			WithDescription("Fetch URLs"),
			WithRootCommand(&CommandDef{
				Description: "Fetch URLs",
				ArgsSchema: &JSONSchema{
					Type:       "object",
					Properties: map[string]*JSONSchema{"url": {Type: "string", Description: "URL to fetch"}},
					Required:   []string{"url"},
				},
				OptionsSchema: &JSONSchema{
					Type:       "object",
					Properties: map[string]*JSONSchema{"objective": {Type: "string", Description: "Narrow content"}},
				},
				OutputSchema: &JSONSchema{Type: "string", Description: "Page content"},
				Handler:      func(ctx *CommandContext) (any, error) { return ctx.Args["url"], nil },
			}),
		)
		cli.Command("auth", &CommandDef{Description: "Auth commands", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{}, nil
		}})
		cli.Command("deploy", &CommandDef{
			Description: "Deploy the app",
			Hint:        "Always confirm before deploying to production",
			Handler:     func(ctx *CommandContext) (any, error) { return map[string]any{}, nil },
		})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"--llms"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("--llms error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"| `my-cli <url>` | Fetch URLs |", "| `my-cli auth` | Auth commands |"})

		out.Reset()
		if err := cli.ServeWithOptions([]string{"--llms-full"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("--llms-full error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{
			"# my-cli",
			"| `url` | `string` | yes | URL to fetch |",
			"| `--objective` | `string` |  | Narrow content |",
			"Always confirm before deploying to production",
		})
		assertOutputNotContains(t, out.String(), []string{"# my-cli \n"})
	})

	t.Run("llms-full JSON includes env schema and examples while llms JSON stays compact", func(t *testing.T) {
		cli := New("test")
		cli.Command("deploy", &CommandDef{
			Description: "Deploy the app",
			EnvSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"TOKEN": {Type: "string", Description: "Auth token"}},
				Required:   []string{"TOKEN"},
			},
			Examples: []Example{{Description: "Deploy production", Command: "deploy --env production"}},
			Handler:  func(ctx *CommandContext) (any, error) { return map[string]any{}, nil },
		})

		full := serveManifestJSON(t, cli, []string{"--llms-full", "--format", "json"})
		command := full["commands"].([]any)[0].(map[string]any)
		schema := command["schema"].(map[string]any)
		if schema["env"] == nil {
			t.Fatalf("full manifest command = %#v, want schema.env", command)
		}
		examples := command["examples"].([]any)
		if examples[0].(map[string]any)["description"] != "Deploy production" {
			t.Fatalf("examples = %#v", examples)
		}

		compact := serveManifestJSON(t, cli, []string{"--llms", "--format", "json"})
		command = compact["commands"].([]any)[0].(map[string]any)
		if command["schema"] != nil || command["examples"] != nil {
			t.Fatalf("compact manifest command = %#v, want no schema/examples", command)
		}
	})

	t.Run("llms and llms-full support yaml output", func(t *testing.T) {
		cli := New("app")
		cli.Command("ping", &CommandDef{Description: "Health check", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		}})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"--llms-full", "--format", "yaml"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("--llms-full yaml error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"version: incur.v1", "commands:"})

		out.Reset()
		if err := cli.ServeWithOptions([]string{"--llms", "--format", "yaml"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("--llms yaml error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"version: incur.v1", "commands:"})
		assertOutputNotContains(t, out.String(), []string{"schema:"})
	})
}

func serveManifestJSON(t *testing.T, cli *Cli, argv []string) map[string]any {
	t.Helper()
	var out bytes.Buffer
	if err := cli.ServeWithOptions(argv, ServeOptions{Stdout: &out}); err != nil {
		t.Fatalf("ServeWithOptions(%v) error = %v", argv, err)
	}
	manifest := map[string]any{}
	if err := json.Unmarshal(out.Bytes(), &manifest); err != nil {
		t.Fatalf("json.Unmarshal(%q) error = %v", out.String(), err)
	}
	return manifest
}
