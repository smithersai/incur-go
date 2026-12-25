package incur

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCompletionsComplete(t *testing.T) {
	t.Run("suggests subcommands at root", func(t *testing.T) {
		cli := makeCompletionCli()
		values := candidateValues(Complete(cli.commands, nil, []string{"mycli", ""}, 1))
		assertContainsAll(t, values, []string{"build", "test", "db"})
	})

	t.Run("filters subcommands by prefix", func(t *testing.T) {
		cli := makeCompletionCli()
		values := candidateValues(Complete(cli.commands, nil, []string{"mycli", "b"}, 1))
		assertEqualStrings(t, values, []string{"build"})
	})

	t.Run("suggests group subcommands", func(t *testing.T) {
		cli := makeCompletionCli()
		values := candidateValues(Complete(cli.commands, nil, []string{"mycli", "db", ""}, 2))
		assertContainsAll(t, values, []string{"migrate", "seed"})
	})

	t.Run("suggests options for leaf command", func(t *testing.T) {
		cli := makeCompletionCli()
		values := candidateValues(Complete(cli.commands, nil, []string{"mycli", "build", "--"}, 2))
		assertContainsAll(t, values, []string{"--target", "--watch", "--out-dir"})
	})

	t.Run("filters options by prefix", func(t *testing.T) {
		cli := makeCompletionCli()
		values := candidateValues(Complete(cli.commands, nil, []string{"mycli", "build", "--t"}, 2))
		assertEqualStrings(t, values, []string{"--target"})
	})

	t.Run("suggests short aliases", func(t *testing.T) {
		cli := makeCompletionCli()
		values := candidateValues(Complete(cli.commands, nil, []string{"mycli", "build", "-"}, 2))
		assertContainsAll(t, values, []string{"-w"})
	})

	t.Run("suggests enum values for options", func(t *testing.T) {
		cli := makeCompletionCli()
		values := candidateValues(Complete(cli.commands, nil, []string{"mycli", "build", "--target", ""}, 3))
		assertEqualStrings(t, values, []string{"es2020", "es2022", "esnext"})
	})

	t.Run("filters enum values by prefix", func(t *testing.T) {
		cli := makeCompletionCli()
		values := candidateValues(Complete(cli.commands, nil, []string{"mycli", "build", "--target", "es202"}, 3))
		assertEqualStrings(t, values, []string{"es2020", "es2022"})
	})

	t.Run("returns empty for non-enum option value", func(t *testing.T) {
		cli := makeCompletionCli()
		values := Complete(cli.commands, nil, []string{"mycli", "build", "--out-dir", ""}, 3)
		if len(values) != 0 {
			t.Fatalf("candidates = %#v, want empty", values)
		}
	})

	t.Run("includes descriptions", func(t *testing.T) {
		cli := makeCompletionCli()
		candidates := Complete(cli.commands, nil, []string{"mycli", ""}, 1)
		build := findCandidate(candidates, "build")
		if build == nil || build.Description != "Build the project" {
			t.Fatalf("build candidate = %#v, want description", build)
		}
	})

	t.Run("marks groups with noSpace", func(t *testing.T) {
		cli := makeCompletionCli()
		candidates := Complete(cli.commands, nil, []string{"mycli", ""}, 1)
		db := findCandidate(candidates, "db")
		build := findCandidate(candidates, "build")
		if db == nil || !db.NoSpace {
			t.Fatalf("db candidate = %#v, want NoSpace", db)
		}
		if build == nil || build.NoSpace {
			t.Fatalf("build candidate = %#v, want regular spacing", build)
		}
	})
}

func TestCompletionsFormatCandidates(t *testing.T) {
	candidates := []Candidate{
		{Value: "--target", Description: "Build target"},
		{Value: "--watch", Description: "Watch mode"},
	}

	tests := []struct {
		name  string
		shell Shell
		items []Candidate
		want  string
	}{
		{name: "bash values only", shell: ShellBash, items: candidates, want: "--target\v--watch"},
		{name: "zsh value description lines", shell: ShellZsh, items: candidates, want: "--target:Build target\n--watch:Watch mode"},
		{name: "fish tab descriptions", shell: ShellFish, items: candidates, want: "--target\tBuild target\n--watch\tWatch mode"},
		{name: "zsh escapes colons", shell: ShellZsh, items: []Candidate{{Value: "foo:bar"}}, want: `foo\:bar`},
		{name: "nushell omits absent description", shell: ShellNushell, items: []Candidate{{Value: "foo"}}, want: `[{"value":"foo"}]`},
		{name: "bash appends noSpace sentinel", shell: ShellBash, items: []Candidate{{Value: "db", NoSpace: true}, {Value: "build"}}, want: "db\x01\vbuild"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FormatCandidates(tt.shell, tt.items); got != tt.want {
				t.Fatalf("FormatCandidates() = %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("nushell outputs JSON records", func(t *testing.T) {
		got := FormatCandidates(ShellNushell, candidates)
		var records []map[string]string
		if err := json.Unmarshal([]byte(got), &records); err != nil {
			t.Fatalf("nushell JSON error = %v", err)
		}
		want := []map[string]string{
			{"value": "--target", "description": "Build target"},
			{"value": "--watch", "description": "Watch mode"},
		}
		if len(records) != len(want) || records[0]["value"] != want[0]["value"] || records[1]["description"] != want[1]["description"] {
			t.Fatalf("records = %#v, want %#v", records, want)
		}
	})
}

func TestCompletionsRegister(t *testing.T) {
	t.Run("bash generates complete script with nospace support", func(t *testing.T) {
		script := Register(ShellBash, "mycli")
		for _, want := range []string{
			"_incur_complete_mycli()",
			`export COMPLETE="bash"`,
			"complete -o default -o bashdefault -o nosort -F",
			`"mycli" -- "${COMP_WORDS[@]}"`,
			"compopt -o nospace",
		} {
			if !strings.Contains(script, want) {
				t.Fatalf("bash script missing %q:\n%s", want, script)
			}
		}
	})

	t.Run("bash exports completion env vars to the CLI subprocess", func(t *testing.T) {
		requireCompletionShell(t, "bash")
		dir := fakeCompletionCLIDir(t)
		output := runCompletionShell(t, "bash", []string{
			"-lc",
			`PATH=` + shellSingleQuote(dir) + `:$PATH
` + Register(ShellBash, "fake-cli") + `
COMP_WORDS=('fake-cli' 'build' '')
COMP_CWORD=2
_incur_complete_fake_cli
printf '%s' "${COMPREPLY[*]}"`,
		}, dir)
		if output != "bash:2" {
			t.Fatalf("output = %q, want %q", output, "bash:2")
		}
	})

	t.Run("zsh generates compdef script", func(t *testing.T) {
		script := Register(ShellZsh, "mycli")
		for _, want := range []string{
			"#compdef mycli",
			`COMPLETE=zsh`,
			`_COMPLETE_INDEX="$(( CURRENT - 1 ))"`,
			"compdef _incur_complete_mycli mycli",
			"_describe",
		} {
			if !strings.Contains(script, want) {
				t.Fatalf("zsh script missing %q:\n%s", want, script)
			}
		}
	})

	t.Run("zsh exports completion env vars to the CLI subprocess", func(t *testing.T) {
		requireCompletionShell(t, "zsh")
		dir := fakeCompletionCLIDir(t)
		output := runCompletionShell(t, "zsh", []string{
			"-lc",
			`compdef() { : }
_describe() { print -r -- "${(j:|:)${(@P)2}}" }
` + Register(ShellZsh, "fake-cli") + `
words=('fake-cli' 'build' '')
CURRENT=3
_incur_complete_fake_cli`,
		}, dir)
		if strings.TrimSpace(output) != "zsh:2" {
			t.Fatalf("output = %q, want %q", output, "zsh:2")
		}
	})

	t.Run("fish generates complete command", func(t *testing.T) {
		script := Register(ShellFish, "mycli")
		for _, want := range []string{
			"complete --keep-order --exclusive --command mycli",
			"COMPLETE=fish",
			"commandline --current-token",
		} {
			if !strings.Contains(script, want) {
				t.Fatalf("fish script missing %q:\n%s", want, script)
			}
		}
	})

	t.Run("fish passes completion env vars to the CLI subprocess", func(t *testing.T) {
		requireCompletionShell(t, "fish")
		dir := fakeCompletionCLIDir(t)
		output := runCompletionShell(t, "fish", []string{
			"-c",
			Register(ShellFish, "fake-cli") + `
complete --do-complete 'fake-cli '`,
		}, dir)
		if strings.TrimSpace(output) != "fish:missing" {
			t.Fatalf("output = %q, want %q", output, "fish:missing")
		}
	})

	t.Run("nushell generates external completer closure", func(t *testing.T) {
		script := Register(ShellNushell, "mycli")
		for _, want := range []string{
			"COMPLETE=nushell",
			"mycli -- ...$spans",
			"from json",
			"_incur_complete_mycli",
		} {
			if !strings.Contains(script, want) {
				t.Fatalf("nushell script missing %q:\n%s", want, script)
			}
		}
	})
}

func TestCompletionsBuiltInCommand(t *testing.T) {
	tests := []struct {
		name string
		argv []string
		want []string
	}{
		{name: "outputs bash hook script", argv: []string{"completions", "bash"}, want: []string{"_incur_complete_mycli()", `COMPLETE="bash"`}},
		{name: "outputs zsh hook script", argv: []string{"completions", "zsh"}, want: []string{"#compdef mycli"}},
		{name: "outputs fish hook script", argv: []string{"completions", "fish"}, want: []string{"complete --keep-order --exclusive --command mycli"}},
		{name: "outputs nushell hook script", argv: []string{"completions", "nushell"}, want: []string{"COMPLETE=nushell", "from json"}},
		{name: "shows help with --help", argv: []string{"completions", "--help"}, want: []string{"mycli completions", "Generate shell completion script", "bash", "zsh"}},
		{name: "shows help on missing shell argument", argv: []string{"completions"}, want: []string{"Generate shell completion script"}},
		{name: "errors on unknown shell", argv: []string{"completions", "powershell"}, want: []string{"Unknown shell", "powershell"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, _ := serveCompletionCli(t, makeCompletionCli(), tt.argv)
			for _, want := range tt.want {
				if !strings.Contains(output, want) {
					t.Fatalf("output missing %q:\n%s", want, output)
				}
			}
		})
	}
}

func TestCompletionsAliases(t *testing.T) {
	makeAliasedCli := func() *Cli {
		cli := New("my-tool", WithVersion("1.0.0"), WithDescription("A test CLI"), WithAliases("mt", "myt"))
		cli.Command("fetch", &CommandDef{
			Description: "Fetch a URL",
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"ok": true}, nil
			},
		})
		return cli
	}

	tests := []struct {
		name string
		argv []string
		env  map[string]string
		want []string
	}{
		{name: "completions fish outputs registration for all names", argv: []string{"completions", "fish"}, want: []string{"--command my-tool", "--command mt", "--command myt"}},
		{name: "completions bash outputs registration for all names", argv: []string{"completions", "bash"}, want: []string{"_incur_complete_my_tool()", "_incur_complete_mt()", "_incur_complete_myt()"}},
		{name: "completions zsh outputs registration for all names", argv: []string{"completions", "zsh"}, want: []string{"#compdef my-tool", "compdef _incur_complete_mt mt", "compdef _incur_complete_myt myt"}},
		{name: "COMPLETE env var registers all names", env: map[string]string{"COMPLETE": "fish"}, want: []string{"--command my-tool", "--command mt", "--command myt"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, _ := serveCompletionCli(t, makeAliasedCli(), tt.argv, tt.env)
			for _, want := range tt.want {
				if !strings.Contains(output, want) {
					t.Fatalf("output missing %q:\n%s", want, output)
				}
			}
		})
	}
}

func TestCompletionsServeIntegration(t *testing.T) {
	t.Run("COMPLETE=bash with no words outputs candidates or registration", func(t *testing.T) {
		output, _ := serveCompletionCli(t, makeCompletionCli(), []string{"--", ""}, map[string]string{"COMPLETE": "bash"})
		if strings.TrimSpace(output) == "" {
			t.Fatalf("output empty")
		}
	})

	t.Run("COMPLETE=bash with words outputs candidates", func(t *testing.T) {
		output, _ := serveCompletionCli(t, makeCompletionCli(), []string{"--", "mycli", ""}, map[string]string{
			"COMPLETE":        "bash",
			"_COMPLETE_INDEX": "1",
		})
		assertOutputContainsAll(t, output, []string{"build", "test", "db"})
	})

	t.Run("COMPLETE=bash includes built-in commands at root", func(t *testing.T) {
		output, _ := serveCompletionCli(t, makeCompletionCli(), []string{"--", "mycli", ""}, map[string]string{
			"COMPLETE":        "bash",
			"_COMPLETE_INDEX": "1",
		})
		assertOutputContainsAll(t, output, []string{"completions", "mcp", "skills"})
	})

	t.Run("COMPLETE=bash suggests skills subcommands", func(t *testing.T) {
		output, _ := serveCompletionCli(t, makeCompletionCli(), []string{"--", "mycli", "skills", ""}, map[string]string{
			"COMPLETE":        "bash",
			"_COMPLETE_INDEX": "2",
		})
		assertOutputContainsAll(t, output, []string{"add", "list", "ls"})
	})

	t.Run("COMPLETE=bash suggests mcp subcommand", func(t *testing.T) {
		output, _ := serveCompletionCli(t, makeCompletionCli(), []string{"--", "mycli", "mcp", ""}, map[string]string{
			"COMPLETE":        "bash",
			"_COMPLETE_INDEX": "2",
		})
		assertOutputContainsAll(t, output, []string{"add"})
	})

	t.Run("COMPLETE=zsh with words outputs zsh formatted candidates", func(t *testing.T) {
		output, _ := serveCompletionCli(t, makeCompletionCli(), []string{"--", "mycli", "build", "--"}, map[string]string{
			"COMPLETE":        "zsh",
			"_COMPLETE_INDEX": "2",
		})
		assertOutputContainsAll(t, output, []string{"--target", "Build target"})
	})

	t.Run("COMPLETE=fish with words outputs tab-separated candidates", func(t *testing.T) {
		output, _ := serveCompletionCli(t, makeCompletionCli(), []string{"--", "mycli", "build", "--"}, map[string]string{
			"COMPLETE":        "fish",
			"_COMPLETE_INDEX": "2",
		})
		assertOutputContainsAll(t, output, []string{"--target\tBuild target", "--watch\tWatch mode"})
	})
}

func makeCompletionCli() *Cli {
	cli := New("mycli", WithVersion("1.0.0"), WithDescription("A test CLI"))
	cli.Command("build", &CommandDef{
		Description: "Build the project",
		OptionsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"target": {
					Type:        "string",
					Enum:        []any{"es2020", "es2022", "esnext"},
					Default:     "esnext",
					Description: "Build target",
				},
				"watch": {
					Type:        "boolean",
					Default:     false,
					Description: "Watch mode",
				},
				"outDir": {
					Type:        "string",
					Description: "Output directory",
				},
			},
		},
		Alias: map[string]string{"watch": "w"},
		Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"target": ctx.Options["target"]}, nil
		},
	})
	cli.Command("test", &CommandDef{
		Description: "Run tests",
		ArgsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"pattern": {Type: "string"},
			},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pattern": ctx.Args["pattern"]}, nil
		},
	})
	db := New("db", WithDescription("Database commands"))
	db.Command("migrate", &CommandDef{
		Description: "Run migrations",
		Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"ok": true}, nil
		},
	})
	db.Command("seed", &CommandDef{
		Description: "Seed database",
		Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"ok": true}, nil
		},
	})
	cli.Group("db", db)
	return cli
}

func serveCompletionCli(t *testing.T, cli *Cli, argv []string, env ...map[string]string) (string, error) {
	t.Helper()
	for _, values := range env {
		for key, value := range values {
			t.Setenv(key, value)
		}
	}
	var out bytes.Buffer
	err := cli.ServeWithOptions(argv, ServeOptions{Stdout: &out})
	return out.String(), err
}

func requireCompletionShell(t *testing.T, shell string) {
	t.Helper()
	if _, err := exec.LookPath(shell); err != nil {
		t.Skipf("%s not available: %v", shell, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, shell, "-c", ":").Run(); err != nil {
		t.Skipf("%s not runnable: %v", shell, err)
	}
}

func fakeCompletionCLIDir(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "fake-cli")
	script := `#!/bin/sh
if [ -n "$COMPLETE" ]; then
  printf '%s' "$COMPLETE:${_COMPLETE_INDEX:-missing}"
else
  printf 'missing'
fi
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatalf("write fake CLI: %v", err)
	}
	return dir
}

func runCompletionShell(t *testing.T, shell string, args []string, dir string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, shell, args...)
	cmd.Env = append(os.Environ(), "PATH="+dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	stderr := bytes.Buffer{}
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if ctx.Err() == context.DeadlineExceeded {
		t.Fatalf("%s timed out", shell)
	}
	if err != nil {
		t.Fatalf("%s failed: %v\nstderr:\n%s\nstdout:\n%s", shell, err, stderr.String(), string(out))
	}
	return string(out)
}

func shellSingleQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", `'\''`) + "'"
}

func candidateValues(candidates []Candidate) []string {
	values := make([]string, len(candidates))
	for i, candidate := range candidates {
		values[i] = candidate.Value
	}
	return values
}

func findCandidate(candidates []Candidate, value string) *Candidate {
	for i := range candidates {
		if candidates[i].Value == value {
			return &candidates[i]
		}
	}
	return nil
}

func assertContainsAll(t *testing.T, values []string, want []string) {
	t.Helper()
	set := map[string]struct{}{}
	for _, value := range values {
		set[value] = struct{}{}
	}
	for _, value := range want {
		if _, ok := set[value]; !ok {
			t.Fatalf("values = %#v, missing %q", values, value)
		}
	}
}

func assertOutputContainsAll(t *testing.T, output string, want []string) {
	t.Helper()
	for _, value := range want {
		if !strings.Contains(output, value) {
			t.Fatalf("output missing %q:\n%s", value, output)
		}
	}
}

func assertEqualStrings(t *testing.T, got []string, want []string) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("got = %#v, want %#v", got, want)
	}
	for i := range got {
		if got[i] != want[i] {
			t.Fatalf("got = %#v, want %#v", got, want)
		}
	}
}
