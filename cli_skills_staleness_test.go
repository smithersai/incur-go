package incur

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCliSkillsStalenessParity(t *testing.T) {
	t.Run("includes skills cta when stale", func(t *testing.T) {
		cli, cwd := syncedSkillCli(t, "test")
		cli.Command("status", &CommandDef{Description: "Status", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"status": "ok"}, nil
		}})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"ping"}, ServeOptions{Stdout: &out, Cwd: cwd}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"pong: true", "Skills are out of date:", "test skills add"})
	})

	t.Run("uses display name for direct alias invocation", func(t *testing.T) {
		restore := replaceArgs([]string{"/usr/local/bin/mc"})
		defer restore()
		t.Setenv("npm_config_user_agent", "")
		t.Setenv("npm_execpath", "")
		cli, cwd := syncedSkillCli(t, "my-cli", WithAliases("mc"))
		cli.Command("status", &CommandDef{Description: "Status", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"status": "ok"}, nil
		}})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"ping"}, ServeOptions{Stdout: &out, Cwd: cwd}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"mc skills add"})
		assertOutputNotContains(t, out.String(), []string{"npx my-cli skills add"})
	})

	t.Run("merges skills cta with command cta", func(t *testing.T) {
		cli, cwd := syncedSkillCli(t, "test")
		cli.Command("ping", &CommandDef{Description: "Health check", Handler: func(ctx *CommandContext) (any, error) {
			return ctx.OK(map[string]any{"pong": true}, ResultOptions{CTA: &CTABlock{Commands: []any{"status"}}}), nil
		}})
		cli.Command("changed", &CommandDef{Description: "Changed", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"changed": true}, nil
		}})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"ping"}, ServeOptions{Stdout: &out, Cwd: cwd}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"test status", "test skills add"})
	})

	t.Run("does not warn when hash matches first use or skills are missing", func(t *testing.T) {
		cli, cwd := syncedSkillCli(t, "test")
		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"ping"}, ServeOptions{Stdout: &out, Cwd: cwd}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputNotContains(t, out.String(), []string{"Skills are out of date"})

		firstUse := New("fresh")
		firstUse.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		}})
		out.Reset()
		if err := firstUse.ServeWithOptions([]string{"ping"}, ServeOptions{Stdout: &out, Cwd: t.TempDir()}); err != nil {
			t.Fatalf("first use error = %v", err)
		}
		assertOutputNotContains(t, out.String(), []string{"Skills are out of date"})

		cli.Command("changed", &CommandDef{Description: "Changed", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"changed": true}, nil
		}})
		for _, path := range readMeta("test").Paths {
			if err := os.RemoveAll(path); err != nil {
				t.Fatal(err)
			}
		}
		out.Reset()
		if err := cli.ServeWithOptions([]string{"ping"}, ServeOptions{Stdout: &out, Cwd: cwd}); err != nil {
			t.Fatalf("missing skills error = %v", err)
		}
		assertOutputNotContains(t, out.String(), []string{"Skills are out of date"})
	})

	t.Run("does not warn for builtins", func(t *testing.T) {
		cli, cwd := syncedSkillCli(t, "test")
		cli.Command("changed", &CommandDef{Description: "Changed", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"changed": true}, nil
		}})

		for _, argv := range [][]string{{"--help"}, {"--llms"}, {"--version"}, {"skills", "list"}} {
			var out bytes.Buffer
			if err := cli.ServeWithOptions(argv, ServeOptions{Stdout: &out, Cwd: cwd}); err != nil && !strings.Contains(strings.Join(argv, " "), "version") {
				t.Fatalf("ServeWithOptions(%v) error = %v", argv, err)
			}
			assertOutputNotContains(t, out.String(), []string{"Skills are out of date"})
		}

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"--mcp"}, ServeOptions{
			Stdin:  strings.NewReader(""),
			Stdout: &out,
			Cwd:    cwd,
		}); err != nil {
			t.Fatalf("ServeWithOptions(--mcp) error = %v", err)
		}
		assertOutputNotContains(t, out.String(), []string{"Skills are out of date"})
	})
}

func syncedSkillCli(t *testing.T, name string, opts ...Option) (*Cli, string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
	cwd := t.TempDir()
	global := false
	options := append([]Option{WithVersion("1.0.0")}, opts...)
	cli := New(name, options...)
	cli.Command("ping", &CommandDef{Description: "Health check", Handler: func(ctx *CommandContext) (any, error) {
		return map[string]any{"pong": true}, nil
	}})
	if _, err := Sync(name, cli.commands, SyncOptions{Global: &global, Cwd: cwd}); err != nil {
		t.Fatalf("Sync() error = %v", err)
	}
	return cli, cwd
}
