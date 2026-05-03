package incur

import (
	"bytes"
	"strings"
	"testing"
)

func TestCliRoutingAndCommandNotFoundParity(t *testing.T) {
	t.Run("top-level command and nested group command", func(t *testing.T) {
		cli := New("app")
		cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		}})
		deploy := New("deploy", WithDescription("Deployment commands"))
		deploy.Command("status", &CommandDef{
			ArgsSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"deployId": {Type: "string"},
				},
				Required: []string{"deployId"},
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"deployId": ctx.Args["deployId"], "progress": 75, "status": "running"}, nil
			},
		})
		project := New("project", WithDescription("Manage projects"))
		project.Group("deploy", deploy)
		cli.Group("project", project)

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"ping"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ping error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"pong: true"})

		out.Reset()
		if err := cli.ServeWithOptions([]string{"project", "deploy", "status", "d-456"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("nested error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"deployId: d-456", "status: running", "progress: 75"})
	})

	t.Run("unknown top-level command includes CTA", func(t *testing.T) {
		cli := New("app")
		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"nonexistent"}, ServeOptions{Stdout: &out})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want command error")
		}
		assertOutputContainsAll(t, out.String(), []string{
			"code: COMMAND_NOT_FOUND",
			"message: 'nonexistent' is not a command for 'app'.",
			"cta:",
			"app --help",
			"see all available commands",
		})
	})

	t.Run("unknown top-level command renders human CTA", func(t *testing.T) {
		cli := New("app")
		human := true
		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"nonexistent"}, ServeOptions{Stdout: &out, Human: &human})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want command error")
		}
		assertOutputContainsAll(t, out.String(), []string{
			"Error: 'nonexistent' is not a command for 'app'.",
			"Suggested command:",
			"app --help  # see all available commands",
		})
	})

	t.Run("unknown subcommand uses group parent and suggestion", func(t *testing.T) {
		cli := New("app")
		pr := New("pr", WithDescription("PR management"))
		pr.Command("list", &CommandDef{Handler: func(ctx *CommandContext) (any, error) { return map[string]any{}, nil }})
		pr.Command("create", &CommandDef{Handler: func(ctx *CommandContext) (any, error) { return map[string]any{}, nil }})
		cli.Group("pr", pr)

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"pr", "craete"}, ServeOptions{Stdout: &out})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want command error")
		}
		assertOutputContainsAll(t, out.String(), []string{
			"message: 'craete' is not a command for 'app pr'. Did you mean 'create'?",
			"app pr create",
			"app pr --help",
		})
	})

	t.Run("group without subcommand shows help", func(t *testing.T) {
		cli := New("app")
		pr := New("pr", WithDescription("PR management"))
		pr.Command("list", &CommandDef{Handler: func(ctx *CommandContext) (any, error) { return map[string]any{}, nil }})
		pr.Command("create", &CommandDef{Handler: func(ctx *CommandContext) (any, error) { return map[string]any{}, nil }})
		cli.Group("pr", pr)

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"pr"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		if strings.Contains(out.String(), "COMMAND_NOT_FOUND") {
			t.Fatalf("group output = %s, want help", out.String())
		}
		assertOutputContainsAll(t, out.String(), []string{"app pr", "PR management", "Commands:", "create", "list"})
	})

	t.Run("root command runs alongside subcommands", func(t *testing.T) {
		cli := New("tool",
			WithDescription("A tool with a default action"),
			WithRootCommand(&CommandDef{
				ArgsSchema: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"query": {Type: "string", Description: "Search query"},
					},
				},
				Handler: func(ctx *CommandContext) (any, error) {
					query := any(nil)
					if ctx.Args["query"] != nil {
						query = ctx.Args["query"]
					}
					return map[string]any{"default": true, "query": query}, nil
				},
			}),
		)
		cli.Command("info", &CommandDef{
			Description: "Show info",
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"info": true}, nil
			},
		})
		cli.Command("version", &CommandDef{
			Description: "Show version",
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"version": "1.0.0"}, nil
			},
		})

		var out bytes.Buffer
		if err := cli.ServeWithOptions(nil, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("root command error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"default: true", "query: null"})

		human := true
		out.Reset()
		if err := cli.ServeWithOptions(nil, ServeOptions{Stdout: &out, Human: &human}); err != nil {
			t.Fatalf("root command human error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"default: true", "query: null"})

		out.Reset()
		if err := cli.ServeWithOptions([]string{"hello"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("root command arg error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"default: true", "query: hello"})

		out.Reset()
		if err := cli.ServeWithOptions([]string{"info"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("subcommand error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"info: true"})
		assertOutputNotContains(t, out.String(), []string{"default: true"})

		out.Reset()
		if err := cli.ServeWithOptions([]string{"--help"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("root help error = %v", err)
		}
		help := out.String()
		assertOutputContainsAll(t, help, []string{
			"tool \u2014 A tool with a default action",
			"Usage: tool [query] | <command>",
			"Arguments:",
			"query  Search query",
			"Commands:",
			"info     Show info",
			"version  Show version",
		})
		if strings.Count(help, "Usage:") != 1 {
			t.Fatalf("help =\n%s\nwant one usage line", help)
		}

		out.Reset()
		if err := cli.ServeWithOptions([]string{"info", "--help"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("subcommand help error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"tool info", "Show info"})
		assertOutputNotContains(t, out.String(), []string{"Commands:"})
	})

	t.Run("human root command with required args shows help when args are missing", func(t *testing.T) {
		cli := New("fetcher",
			WithDescription("Fetch URLs"),
			WithRootCommand(&CommandDef{
				ArgsSchema: &JSONSchema{
					Type:       "object",
					Properties: map[string]*JSONSchema{"url": {Type: "string", Description: "URL to fetch"}},
					Required:   []string{"url"},
				},
				Handler: func(ctx *CommandContext) (any, error) {
					return map[string]any{"url": ctx.Args["url"]}, nil
				},
			}),
		)
		human := true
		var out bytes.Buffer
		if err := cli.ServeWithOptions(nil, ServeOptions{Stdout: &out, Human: &human}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"Usage: fetcher <url>", "Arguments:", "url  URL to fetch"})
		assertOutputNotContains(t, out.String(), []string{"Error:"})
	})

	t.Run("mounted leaf cli with args options and llms manifest", func(t *testing.T) {
		config := New("config", WithDescription("Configuration command"), WithRootCommand(&CommandDef{
			ArgsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"key": {Type: "string"}},
			},
			OptionsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"verbose": {Type: "boolean", Default: false}},
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"key": ctx.Args["key"], "verbose": ctx.Options["verbose"]}, nil
			},
		}))
		cli := New("app")
		cli.Group("config", config)

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"config", "apiUrl", "--verbose"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("mounted leaf error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"key: apiUrl", "verbose: true"})

		out.Reset()
		if err := cli.ServeWithOptions([]string{"--llms-full"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("llms error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"app config", "Configuration command"})
	})
}

func TestCliEdgeCasesParity(t *testing.T) {
	cli := New("app")
	cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
		return map[string]any{"pong": true}, nil
	}})
	cli.Command("config", &CommandDef{
		ArgsSchema: &JSONSchema{
			Type:       "object",
			Properties: map[string]*JSONSchema{"key": {Type: "string"}},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			if ctx.Args["key"] != nil {
				return map[string]any{"key": ctx.Args["key"], "value": "set"}, nil
			}
			return map[string]any{"apiUrl": "https://api.example.com", "timeout": 30, "debug": false}, nil
		},
	})
	project := New("project")
	project.Command("list", &CommandDef{
		OptionsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"limit": {Type: "number", Default: 20},
				"sort":  {Type: "string", Enum: []any{"name", "created"}, Default: "name"},
			},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			limit := 0
			switch value := ctx.Options["limit"].(type) {
			case int:
				limit = value
			case float64:
				limit = int(value)
			}
			items := []any{
				map[string]any{"id": "p1", "name": "Alpha", "archived": false},
				map[string]any{"id": "p2", "name": "Beta", "archived": false},
			}
			return map[string]any{"items": items[:limit], "total": limit}, nil
		},
	})
	project.Command("get", &CommandDef{
		ArgsSchema: &JSONSchema{
			Type:       "object",
			Properties: map[string]*JSONSchema{"id": {Type: "string"}},
			Required:   []string{"id"},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"id": ctx.Args["id"], "name": "Alpha", "description": "Main project"}, nil
		},
	})
	project.Command("delete", &CommandDef{
		ArgsSchema: &JSONSchema{
			Type:       "object",
			Properties: map[string]*JSONSchema{"id": {Type: "string"}},
			Required:   []string{"id"},
		},
		OptionsSchema: &JSONSchema{
			Type:       "object",
			Properties: map[string]*JSONSchema{"force": {Type: "boolean", Default: false}},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"id": ctx.Args["id"], "deleted": ctx.Options["force"]}, nil
		},
	})
	deploy := New("deploy")
	deploy.Command("create", &CommandDef{
		ArgsSchema: &JSONSchema{
			Type:       "object",
			Properties: map[string]*JSONSchema{"env": {Type: "string"}},
			Required:   []string{"env"},
		},
		OptionsSchema: &JSONSchema{
			Type:       "object",
			Properties: map[string]*JSONSchema{"branch": {Type: "string", Default: "main"}},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			env := ctx.Args["env"].(string)
			return map[string]any{"deployId": "d-123", "url": "https://" + env + ".example.com", "status": "pending"}, nil
		},
	})
	project.Group("deploy", deploy)
	cli.Group("project", project)

	t.Run("command with only options", func(t *testing.T) {
		got := serveJSONMap(t, cli, []string{"project", "list", "--limit", "1", "--format", "json"})
		if got["total"] != float64(1) || len(got["items"].([]any)) != 1 {
			t.Fatalf("list output = %#v", got)
		}
	})

	t.Run("command with only args", func(t *testing.T) {
		got := serveJSONMap(t, cli, []string{"project", "get", "p1", "--format", "json"})
		if got["id"] != "p1" || got["name"] != "Alpha" {
			t.Fatalf("get output = %#v", got)
		}
	})

	t.Run("command with no schemas", func(t *testing.T) {
		got := serveJSONMap(t, cli, []string{"ping", "--format", "json"})
		if got["pong"] != true {
			t.Fatalf("ping output = %#v", got)
		}
	})

	t.Run("optional arg can be omitted", func(t *testing.T) {
		got := serveJSONMap(t, cli, []string{"config", "--format", "json"})
		if got["apiUrl"] != "https://api.example.com" || got["debug"] != false {
			t.Fatalf("config output = %#v", got)
		}
	})

	t.Run("boolean flag passes through", func(t *testing.T) {
		got := serveJSONMap(t, cli, []string{"project", "delete", "p1", "--force", "--format", "json"})
		if got["id"] != "p1" || got["deleted"] != true {
			t.Fatalf("delete output = %#v", got)
		}
	})

	t.Run("command option named verbose is parsed by the command", func(t *testing.T) {
		local := New("test")
		local.Command("run", &CommandDef{
			OptionsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"verbose": {Type: "boolean", Default: false}},
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return ctx.Options, nil
			},
		})
		got := serveJSONMap(t, local, []string{"run", "--verbose", "--format", "json"})
		if got["verbose"] != true {
			t.Fatalf("verbose output = %#v", got)
		}
	})

	t.Run("human validation messages identify arguments and options", func(t *testing.T) {
		human := true
		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"project", "get"}, ServeOptions{Stdout: &out, Human: &human})
		if err == nil {
			t.Fatal("ServeWithOptions(missing arg) error = nil, want validation error")
		}
		assertOutputContainsAll(t, out.String(), []string{"Error: missing required argument <id>"})

		out.Reset()
		err = cli.ServeWithOptions([]string{"project", "list", "--sort", "invalid"}, ServeOptions{Stdout: &out, Human: &human})
		if err == nil {
			t.Fatal("ServeWithOptions(invalid option) error = nil, want validation error")
		}
		assertOutputContainsAll(t, out.String(), []string{"Error: invalid value for option --sort"})
	})

	t.Run("global flag order does not matter", func(t *testing.T) {
		got := serveJSONMap(t, cli, []string{"--format", "json", "project", "deploy", "create", "prod", "--branch", "release", "--full-output"})
		if got["ok"] != true {
			t.Fatalf("full output = %#v", got)
		}
		data := got["data"].(map[string]any)
		meta := got["meta"].(map[string]any)
		if data["url"] != "https://prod.example.com" || meta["command"] != "project deploy create" {
			t.Fatalf("full output = %#v", got)
		}
	})

	t.Run("empty argv on router shows help", func(t *testing.T) {
		var out bytes.Buffer
		if err := cli.ServeWithOptions(nil, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"Usage: app <command>", "Commands:"})
	})
}
