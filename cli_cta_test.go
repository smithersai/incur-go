package incur

import (
	"bytes"
	"encoding/json"
	"reflect"
	"testing"
)

func TestCliCTAFormattingParity(t *testing.T) {
	t.Run("string shorthand commands are prefixed", func(t *testing.T) {
		cli := New("test")
		cli.Command("list", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.OK(map[string]any{"items": []any{}}, ResultOptions{
				CTA: &CTABlock{Commands: []any{"get 1", "get 2"}},
			}), nil
		}})
		parsed := serveJSONMap(t, cli, []string{"list", "--full-output", "--format", "json"})
		cta := metaCTA(t, parsed)
		want := map[string]any{
			"description": "Suggested commands:",
			"commands": []any{
				map[string]any{"command": "test get 1"},
				map[string]any{"command": "test get 2"},
			},
		}
		if !reflect.DeepEqual(cta, want) {
			t.Fatalf("cta = %#v, want %#v", cta, want)
		}
	})

	t.Run("object commands preserve descriptions", func(t *testing.T) {
		cli := New("test")
		cli.Command("list", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.OK(map[string]any{"items": []any{}}, ResultOptions{
				CTA: &CTABlock{Commands: []any{map[string]any{"command": "get 1", "description": "View item 1"}}},
			}), nil
		}})
		cta := metaCTA(t, serveJSONMap(t, cli, []string{"list", "--full-output", "--format", "json"}))
		want := []any{map[string]any{"command": "test get 1", "description": "View item 1"}}
		if !reflect.DeepEqual(cta["commands"], want) {
			t.Fatalf("commands = %#v, want %#v", cta["commands"], want)
		}
	})

	t.Run("args and options are folded into command", func(t *testing.T) {
		cli := New("test")
		cli.Command("create", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.OK(map[string]any{"id": 1}, ResultOptions{
				CTA: &CTABlock{Commands: []any{map[string]any{
					"command":     "get",
					"args":        map[string]any{"id": 1},
					"options":     map[string]any{"limit": 10},
					"description": "View the item",
				}}},
			}), nil
		}})
		cta := metaCTA(t, serveJSONMap(t, cli, []string{"create", "--full-output", "--format", "json"}))
		want := []any{map[string]any{"command": "test get 1 --limit 10", "description": "View the item"}}
		if !reflect.DeepEqual(cta["commands"], want) {
			t.Fatalf("commands = %#v, want %#v", cta["commands"], want)
		}
	})

	t.Run("boolean args and options render placeholders", func(t *testing.T) {
		cli := New("test")
		cli.Command("list", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.OK(map[string]any{"items": []any{}}, ResultOptions{
				CTA: &CTABlock{Commands: []any{map[string]any{
					"command": "get",
					"args":    map[string]any{"id": true},
					"options": map[string]any{"format": true},
				}}},
			}), nil
		}})
		cta := metaCTA(t, serveJSONMap(t, cli, []string{"list", "--full-output", "--format", "json"}))
		want := []any{map[string]any{"command": "test get <id> --format <format>"}}
		if !reflect.DeepEqual(cta["commands"], want) {
			t.Fatalf("commands = %#v, want %#v", cta["commands"], want)
		}
	})

	t.Run("custom description and empty commands", func(t *testing.T) {
		cli := New("test")
		cli.Command("create", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.OK(map[string]any{"id": 1}, ResultOptions{
				CTA: &CTABlock{Description: "View the created item:", Commands: []any{"get 1"}},
			}), nil
		}})
		cta := metaCTA(t, serveJSONMap(t, cli, []string{"create", "--full-output", "--format", "json"}))
		if cta["description"] != "View the created item:" {
			t.Fatalf("description = %#v", cta["description"])
		}

		cli = New("test")
		cli.Command("noop", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.OK(map[string]any{"done": true}, ResultOptions{CTA: &CTABlock{Commands: []any{}}}), nil
		}})
		parsed := serveJSONMap(t, cli, []string{"noop", "--full-output", "--format", "json"})
		meta := parsed["meta"].(map[string]any)
		if _, ok := meta["cta"]; ok {
			t.Fatalf("meta.cta = %#v, want omitted", meta["cta"])
		}
	})

	t.Run("dynamic cta list can be built from result data", func(t *testing.T) {
		cli := New("test")
		cli.Command("list", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			items := []map[string]any{{"id": 1}, {"id": 2}}
			commands := make([]any, 0, len(items))
			for _, item := range items {
				commands = append(commands, map[string]any{
					"command":     "get",
					"args":        map[string]any{"id": item["id"]},
					"description": "View item",
				})
			}
			return ctx.OK(map[string]any{"items": items}, ResultOptions{CTA: &CTABlock{Commands: commands}}), nil
		}})
		cta := metaCTA(t, serveJSONMap(t, cli, []string{"list", "--full-output", "--format", "json"}))
		want := []any{
			map[string]any{"command": "test get 1", "description": "View item"},
			map[string]any{"command": "test get 2", "description": "View item"},
		}
		if !reflect.DeepEqual(cta["commands"], want) {
			t.Fatalf("commands = %#v, want %#v", cta["commands"], want)
		}
	})

	t.Run("error cta is included in full output meta", func(t *testing.T) {
		cli := New("test")
		cli.Command("fail", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.Error(ErrorOpts{
				Code:    "NOT_AUTHENTICATED",
				Message: "Not logged in",
				CTA: &CTABlock{
					Description: "Authenticate to continue:",
					Commands:    []any{"auth login"},
				},
			}), nil
		}})
		parsed := serveJSONMapAllowError(t, cli, []string{"fail", "--full-output", "--format", "json"})
		if parsed["ok"] != false {
			t.Fatalf("ok = %#v, want false", parsed["ok"])
		}
		cta := metaCTA(t, parsed)
		want := map[string]any{
			"description": "Authenticate to continue:",
			"commands":    []any{map[string]any{"command": "test auth login"}},
		}
		if !reflect.DeepEqual(cta, want) {
			t.Fatalf("cta = %#v, want %#v", cta, want)
		}
	})

	t.Run("error cta is rendered in human output", func(t *testing.T) {
		cli := New("test")
		cli.Command("fail", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.Error(ErrorOpts{
				Code:    "NOT_AUTHENTICATED",
				Message: "Not logged in",
				CTA: &CTABlock{
					Description: "Authenticate to continue:",
					Commands:    []any{"auth login"},
				},
			}), nil
		}})
		human := true
		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"fail"}, ServeOptions{Stdout: &out, Human: &human})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want auth error")
		}
		assertOutputContainsAll(t, out.String(), []string{"Error: Not logged in", "Authenticate to continue:", "test auth login"})
	})

	t.Run("errors without cta omit meta cta", func(t *testing.T) {
		cli := New("test")
		cli.Command("fail", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.Error(ErrorOpts{Code: "FAILED", Message: "failed"}), nil
		}})
		parsed := serveJSONMapAllowError(t, cli, []string{"fail", "--full-output", "--format", "json"})
		meta := parsed["meta"].(map[string]any)
		if _, ok := meta["cta"]; ok {
			t.Fatalf("meta.cta = %#v, want omitted", meta["cta"])
		}

		cli = New("test")
		cli.Command("boom", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return nil, assertErr("boom")
		}})
		parsed = serveJSONMapAllowError(t, cli, []string{"boom", "--full-output", "--format", "json"})
		meta = parsed["meta"].(map[string]any)
		if _, ok := meta["cta"]; ok {
			t.Fatalf("thrown meta.cta = %#v, want omitted", meta["cta"])
		}
	})
}

func serveJSONMap(t *testing.T, cli *Cli, argv []string) map[string]any {
	t.Helper()
	parsed := serveJSONMapAllowError(t, cli, argv)
	if parsed["ok"] == false {
		t.Fatalf("ServeWithOptions(%v) returned error envelope: %#v", argv, parsed)
	}
	return parsed
}

func serveJSONMapAllowError(t *testing.T, cli *Cli, argv []string) map[string]any {
	t.Helper()
	var out bytes.Buffer
	_ = cli.ServeWithOptions(argv, ServeOptions{Stdout: &out})
	parsed := map[string]any{}
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("json.Unmarshal(%q) error = %v", out.String(), err)
	}
	return parsed
}

func metaCTA(t *testing.T, parsed map[string]any) map[string]any {
	t.Helper()
	meta, ok := parsed["meta"].(map[string]any)
	if !ok {
		t.Fatalf("meta = %#v", parsed["meta"])
	}
	cta, ok := meta["cta"].(map[string]any)
	if !ok {
		t.Fatalf("meta.cta = %#v", meta["cta"])
	}
	return cta
}
