package incur

import (
	"bytes"
	"strings"
	"testing"
)

func TestCliBuiltinsParity(t *testing.T) {
	t.Run("completions help includes setup hint", func(t *testing.T) {
		cli := New("mycli")
		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"completions", "--help"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{
			"mycli completions",
			"Generate shell completion script",
			"Usage: mycli completions <bash|fish|nushell|zsh>",
			"Setup:",
			`eval "$(mycli completions bash)"`,
			"mycli completions fish | source",
			"see `mycli completions nushell`",
		})
	})

	t.Run("completions unknown shell uses single quoted message", func(t *testing.T) {
		cli := New("mycli")
		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"completions", "powershell"}, ServeOptions{Stdout: &out})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want invalid shell error")
		}
		assertOutputContainsAll(t, out.String(), []string{"Unknown shell 'powershell'", "bash, fish, nushell, zsh"})
	})

	t.Run("mcp add help shows options", func(t *testing.T) {
		cli := New("test")
		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"mcp", "add", "--help"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"test mcp add", "--command", "--no-global", "--agent", "-c"})
	})

	t.Run("mcp typo suggests add", func(t *testing.T) {
		cli := New("test")
		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"mcp", "addd"}, ServeOptions{Stdout: &out})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want command error")
		}
		assertOutputContainsAll(t, out.String(), []string{
			"Did you mean 'add'?",
			"test mcp add",
			"test mcp --help",
		})
	})

	t.Run("skills add help shows options", func(t *testing.T) {
		cli := New("test")
		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"skills", "add", "--help"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"test skills add", "--depth", "--no-global"})
	})

	t.Run("skills list help shows alias and description", func(t *testing.T) {
		cli := New("test")
		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"skills", "list", "--help"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"test skills list", "Aliases: ls", "List skills"})
	})

	t.Run("skills typo suggests add", func(t *testing.T) {
		cli := New("test")
		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"skills", "addd"}, ServeOptions{Stdout: &out})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want command error")
		}
		assertOutputContainsAll(t, out.String(), []string{
			"Did you mean 'add'?",
			"test skills add",
			"test skills --help",
		})
	})

	t.Run("skills list resolves alias and includes install count", func(t *testing.T) {
		t.Setenv("XDG_DATA_HOME", t.TempDir())
		cli := New("test")
		cli.Command("ping", &CommandDef{Description: "Health check", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		}})
		cli.Command("greet", &CommandDef{Description: "Say hello", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"hi": true}, nil
		}})

		var aliased bytes.Buffer
		if err := cli.ServeWithOptions([]string{"skills", "ls"}, ServeOptions{Stdout: &aliased}); err != nil {
			t.Fatalf("skills ls error = %v", err)
		}
		var canonical bytes.Buffer
		if err := cli.ServeWithOptions([]string{"skills", "list"}, ServeOptions{Stdout: &canonical}); err != nil {
			t.Fatalf("skills list error = %v", err)
		}
		if aliased.String() != canonical.String() {
			t.Fatalf("skills ls output = %q, want %q", aliased.String(), canonical.String())
		}
		assertOutputContainsAll(t, canonical.String(), []string{
			"✗",
			"test-greet",
			"test-ping",
			"Health check",
			"Say hello",
			"2 skills (0 installed)",
		})
		if strings.Contains(canonical.String(), "test\n") {
			t.Fatalf("skills list output = %q, want depth 1 generated skill names", canonical.String())
		}
	})
}
