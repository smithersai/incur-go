package incur

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCliServe_CommandConfigAndFormats(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "config.json")
	if err := os.WriteFile(configPath, []byte(`{"commands":{"greet":{"shout":true}}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	cli := New("app", WithDescription("Test app"), WithVersion("1.0.0"), WithConfig(configPath))
	cli.Command("greet", &CommandDef{
		Description: "Greet someone",
		ArgsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"name": {Type: "string"},
			},
			Required: []string{"name"},
		},
		OptionsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"shout": {Type: "boolean"},
			},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			message := "hello " + ctx.Args["name"].(string)
			if ctx.Options["shout"] == true {
				message = strings.ToUpper(message)
			}
			return map[string]any{"message": message}, nil
		},
	})

	var out bytes.Buffer
	err := cli.ServeWithOptions([]string{"greet", "alice", "--json"}, ServeOptions{Stdout: &out, Cwd: dir})
	if err != nil {
		t.Fatalf("ServeWithOptions() error = %v", err)
	}
	if !strings.Contains(out.String(), `"message": "HELLO ALICE"`) {
		t.Fatalf("output = %s", out.String())
	}

	out.Reset()
	if err := cli.ServeWithOptions([]string{"--help"}, ServeOptions{Stdout: &out}); err != nil {
		t.Fatalf("help error = %v", err)
	}
	if !strings.Contains(out.String(), "greet") || !strings.Contains(out.String(), "Global Options:") {
		t.Fatalf("help output = %s", out.String())
	}

	out.Reset()
	if err := cli.ServeWithOptions([]string{"--llms"}, ServeOptions{Stdout: &out}); err != nil {
		t.Fatalf("llms error = %v", err)
	}
	if !strings.Contains(out.String(), "| Command | Description |") {
		t.Fatalf("llms output = %s", out.String())
	}
}

func TestCliServe_BuiltInFlagsAndNestedCommands(t *testing.T) {
	dir := t.TempDir()
	defaultConfig := filepath.Join(dir, "default.json")
	overrideConfig := filepath.Join(dir, "override.json")
	if err := os.WriteFile(defaultConfig, []byte(`{"commands":{"repo status":{"limit":1}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(overrideConfig, []byte(`{"commands":{"repo status":{"limit":2}}}`), 0o644); err != nil {
		t.Fatal(err)
	}

	cli := New("app", WithVersion("2.0.0"), WithConfig(defaultConfig))
	cli.Command("repo status", &CommandDef{
		Description: "Show repo status",
		OptionsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"limit": {Type: "integer"},
			},
		},
		OutputSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"items": {Type: "array", Items: &JSONSchema{Type: "string"}},
			},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			limit := ctx.Options["limit"].(int)
			items := []string{"one", "two", "three"}
			return map[string]any{"items": items[:limit], "count": len(items)}, nil
		},
	})

	var out bytes.Buffer
	if err := cli.ServeWithOptions([]string{"--version"}, ServeOptions{Stdout: &out}); err != nil {
		t.Fatalf("version error = %v", err)
	}
	if strings.TrimSpace(out.String()) != "2.0.0" {
		t.Fatalf("version output = %q", out.String())
	}

	out.Reset()
	if err := cli.ServeWithOptions([]string{"--help", "--version"}, ServeOptions{Stdout: &out}); err != nil {
		t.Fatalf("help/version error = %v", err)
	}
	if !strings.Contains(out.String(), "Usage: app <command>") || strings.TrimSpace(out.String()) == "2.0.0" {
		t.Fatalf("help/version output = %q", out.String())
	}

	out.Reset()
	if err := cli.ServeWithOptions([]string{"repo", "status", "--schema", "--format", "json"}, ServeOptions{Stdout: &out}); err != nil {
		t.Fatalf("schema error = %v", err)
	}
	if !strings.Contains(out.String(), `"options"`) || !strings.Contains(out.String(), `"output"`) {
		t.Fatalf("schema output = %s", out.String())
	}

	out.Reset()
	if err := cli.ServeWithOptions([]string{"repo", "status", "--format", "json", "--filter-output", "items"}, ServeOptions{Stdout: &out, Cwd: dir}); err != nil {
		t.Fatalf("filter error = %v", err)
	}
	if !strings.Contains(out.String(), `"one"`) || strings.Contains(out.String(), `"two"`) {
		t.Fatalf("filter output = %s", out.String())
	}

	out.Reset()
	if err := cli.ServeWithOptions([]string{"repo", "status", "--config", overrideConfig, "--format=json"}, ServeOptions{Stdout: &out, Cwd: dir}); err != nil {
		t.Fatalf("config override error = %v", err)
	}
	if !strings.Contains(out.String(), `"two"`) {
		t.Fatalf("config override output = %s", out.String())
	}

	out.Reset()
	if err := cli.ServeWithOptions([]string{"repo", "status", "--token-count"}, ServeOptions{Stdout: &out, Cwd: dir}); err != nil {
		t.Fatalf("token-count error = %v", err)
	}
	if strings.TrimSpace(out.String()) == "" {
		t.Fatalf("token-count output empty")
	}
}
