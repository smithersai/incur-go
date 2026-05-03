package incur

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestCliDisplayNameAndAliasParity(t *testing.T) {
	t.Run("display name detects configured executable alias", func(t *testing.T) {
		restore := replaceArgs([]string{"/usr/local/bin/mc"})
		defer restore()

		cli := New("my-cli", WithAliases("mc"))
		cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.OK(map[string]any{"displayName": ctx.DisplayName}), nil
		}})

		parsed := serveDataJSON(t, cli, []string{"ping", "--json"})
		if parsed["displayName"] != "mc" {
			t.Fatalf("displayName = %#v, want mc", parsed["displayName"])
		}
	})

	t.Run("display name falls back to canonical name", func(t *testing.T) {
		restore := replaceArgs([]string{"/usr/local/bin/not-my-cli"})
		defer restore()

		cli := New("my-cli", WithAliases("mc"))
		cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.OK(map[string]any{"displayName": ctx.DisplayName}), nil
		}})

		parsed := serveDataJSON(t, cli, []string{"ping", "--json"})
		if parsed["displayName"] != "my-cli" {
			t.Fatalf("displayName = %#v, want my-cli", parsed["displayName"])
		}
	})

	t.Run("display name falls back when argv is empty", func(t *testing.T) {
		restore := replaceArgs([]string{})
		defer restore()

		cli := New("my-cli", WithAliases("mc"))
		cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.OK(map[string]any{"displayName": ctx.DisplayName}), nil
		}})

		parsed := serveDataJSON(t, cli, []string{"ping", "--json"})
		if parsed["displayName"] != "my-cli" {
			t.Fatalf("displayName = %#v, want my-cli", parsed["displayName"])
		}
	})

	t.Run("display name reaches middleware root command and CTA", func(t *testing.T) {
		restore := replaceArgs([]string{"/usr/local/bin/mc"})
		defer restore()

		var middlewareDisplayName string
		cli := New("my-cli",
			WithAliases("mc"),
			WithMiddleware(func(ctx *Context, next func() error) error {
				middlewareDisplayName = ctx.DisplayName
				return next()
			}),
			WithRootCommand(&CommandDef{Handler: func(ctx *CommandContext) (any, error) {
				return ctx.OK(map[string]any{"displayName": ctx.DisplayName}, ResultOptions{
					CTA: &CTABlock{Commands: []any{"login"}},
				}), nil
			}}),
		)

		parsed := serveJSONMap(t, cli, []string{"--json", "--full-output"})
		if middlewareDisplayName != "mc" {
			t.Fatalf("middleware displayName = %q, want mc", middlewareDisplayName)
		}
		data := parsed["data"].(map[string]any)
		if data["displayName"] != "mc" {
			t.Fatalf("data = %#v", data)
		}
		cta := metaCTA(t, parsed)
		commands := cta["commands"].([]any)
		if commands[0].(map[string]any)["command"] != "mc login" {
			t.Fatalf("cta = %#v", cta)
		}
	})

	t.Run("command aliases resolve and command help shows aliases", func(t *testing.T) {
		cli := New("gh")
		cli.Command("extension", &CommandDef{
			Aliases:     []string{"extensions", "ext"},
			Description: "Manage extensions",
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"result": "ok"}, nil
			},
		})

		for _, alias := range []string{"extension", "extensions", "ext"} {
			var out bytes.Buffer
			if err := cli.ServeWithOptions([]string{alias}, ServeOptions{Stdout: &out}); err != nil {
				t.Fatalf("%s error = %v", alias, err)
			}
			if !strings.Contains(out.String(), "result: ok") {
				t.Fatalf("%s output = %q", alias, out.String())
			}
		}

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"extension", "--help"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("help error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"Aliases: extensions, ext"})
	})

	t.Run("root help hides command aliases", func(t *testing.T) {
		cli := New("gh")
		cli.Command("extension", &CommandDef{
			Aliases:     []string{"extensions", "ext"},
			Description: "Manage extensions",
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"result": "ok"}, nil
			},
		})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"--help"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("help error = %v", err)
		}
		help := out.String()
		if !strings.Contains(help, "extension") {
			t.Fatalf("help output = %q, want canonical command", help)
		}
		names := helpCommandNames(help)
		if strings.Join(names, ",") != "extension" {
			t.Fatalf("help command names = %#v, want canonical command only", names)
		}
	})

	t.Run("aliases work inside command groups", func(t *testing.T) {
		repo := New("repo", WithDescription("Manage repos"))
		repo.Command("list", &CommandDef{
			Aliases:     []string{"ls"},
			Description: "List repos",
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"repos": []any{}}, nil
			},
		})
		cli := New("gh")
		cli.Group("repo", repo)

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"repo", "ls"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("alias error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"repos"})
	})

	t.Run("did-you-mean suggests canonical command for aliases", func(t *testing.T) {
		cli := New("gh")
		cli.Command("extension", &CommandDef{
			Aliases: []string{"extensions", "ext"},
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"result": "ok"}, nil
			},
		})

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"exten"}, ServeOptions{Stdout: &out})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want suggestion")
		}
		if !strings.Contains(strings.ToLower(out.String()), "did you mean 'extension'") {
			t.Fatalf("output = %q, want canonical suggestion", out.String())
		}
	})

	t.Run("mounted CLI aliases register as command aliases", func(t *testing.T) {
		update := New("update", WithAliases("upgrade"), WithDescription("Update packages"))
		update.Command("", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"result": "updated"}, nil
		}})
		cli := New("pkg")
		cli.Group("update", update)

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"upgrade"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("mounted alias error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"result: updated"})
	})
}

func replaceArgs(args []string) func() {
	saved := os.Args
	os.Args = args
	return func() { os.Args = saved }
}

func helpCommandNames(help string) []string {
	commands := []string{}
	inCommands := false
	for _, line := range strings.Split(help, "\n") {
		switch strings.TrimSpace(line) {
		case "Commands:":
			inCommands = true
			continue
		case "Integrations:", "Global Options:":
			inCommands = false
		}
		if !inCommands || strings.TrimSpace(line) == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) > 0 {
			commands = append(commands, fields[0])
		}
	}
	return commands
}

func serveDataJSON(t *testing.T, cli *Cli, argv []string) map[string]any {
	t.Helper()
	var out bytes.Buffer
	if err := cli.ServeWithOptions(argv, ServeOptions{Stdout: &out}); err != nil {
		t.Fatalf("ServeWithOptions(%v) error = %v", argv, err)
	}
	parsed := map[string]any{}
	if err := json.Unmarshal(out.Bytes(), &parsed); err != nil {
		t.Fatalf("json.Unmarshal(%q) error = %v", out.String(), err)
	}
	return parsed
}
