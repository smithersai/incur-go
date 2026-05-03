package incur

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestCliServeSchema(t *testing.T) {
	t.Run("returns command schema in toon format", func(t *testing.T) {
		cli := New("test")
		cli.Command("greet", &CommandDef{
			ArgsSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"name": {Type: "string", Description: "Name to greet"},
				},
				Required:             []string{"name"},
				AdditionalProperties: false,
			},
			OptionsSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"loud": {Type: "boolean", Default: false, Description: "Shout"},
				},
				Required:             []string{"loud"},
				AdditionalProperties: false,
			},
			OutputSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"message": {Type: "string"},
				},
				Required:             []string{"message"},
				AdditionalProperties: false,
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"message": "hello " + ctx.Args["name"].(string)}, nil
			},
		})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"greet", "--schema"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"args", "options", "output"})
		if strings.HasPrefix(strings.TrimSpace(out.String()), "{") {
			t.Fatalf("schema output = %s, want non-JSON default format", out.String())
		}
	})

	t.Run("returns command schema as JSON", func(t *testing.T) {
		cli := New("test")
		cli.Command("greet", &CommandDef{
			ArgsSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"name": {Type: "string", Description: "Name to greet"},
				},
				Required:             []string{"name"},
				AdditionalProperties: false,
			},
			OptionsSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"loud": {Type: "boolean", Default: false, Description: "Shout"},
				},
				Required:             []string{"loud"},
				AdditionalProperties: false,
			},
			OutputSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"message": {Type: "string"},
				},
				Required:             []string{"message"},
				AdditionalProperties: false,
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"message": "hello " + ctx.Args["name"].(string)}, nil
			},
		})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"greet", "--schema", "--format", "json"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}

		var got map[string]any
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatalf("json.Unmarshal() error = %v\noutput:\n%s", err, out.String())
		}
		if got["args"] == nil || got["options"] == nil || got["output"] == nil {
			t.Fatalf("schema = %#v, want args/options/output", got)
		}
	})

	t.Run("returns root command schema", func(t *testing.T) {
		cli := New("test", WithRootCommand(&CommandDef{
			ArgsSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"name": {Type: "string"},
				},
				Required: []string{"name"},
			},
			OutputSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"greeting": {Type: "string"},
				},
				Required: []string{"greeting"},
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"greeting": "hi " + ctx.Args["name"].(string)}, nil
			},
		}))

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"--schema", "--format", "json"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}

		var got map[string]any
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatalf("json.Unmarshal() error = %v\noutput:\n%s", err, out.String())
		}
		if got["args"] == nil || got["output"] == nil {
			t.Fatalf("schema = %#v, want args/output", got)
		}
	})

	t.Run("unknown command shows error", func(t *testing.T) {
		cli := New("test")
		cli.Command("greet", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{}, nil
		}})

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"nope", "--schema"}, ServeOptions{Stdout: &out})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want command error")
		}
		assertOutputContainsAll(t, out.String(), []string{"Error:", "'nope' is not a command"})
	})

	t.Run("unknown command suggests similar", func(t *testing.T) {
		cli := New("test")
		cli.Command("greet", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{}, nil
		}})

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"grete", "--schema"}, ServeOptions{Stdout: &out})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want command error")
		}
		assertOutputContainsAll(t, out.String(), []string{"Did you mean 'greet'?"})
	})

	t.Run("group shows available commands", func(t *testing.T) {
		cli := New("test")
		pr := New("pr", WithDescription("PR management"))
		pr.Command("list", &CommandDef{
			Description: "List PRs",
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"items": []any{}}, nil
			},
		})
		cli.Group("pr", pr)

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"pr", "--schema"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"test pr", "PR management", "list"})
	})

	t.Run("omits empty schema sections", func(t *testing.T) {
		cli := New("test")
		cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		}})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"ping", "--schema", "--format", "json"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		if strings.TrimSpace(out.String()) != "{}" {
			t.Fatalf("schema output = %s, want {}", out.String())
		}
	})
}
