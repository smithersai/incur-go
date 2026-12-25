package incur

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

// isolateAgentHome points every location the agent setup commands write to at a
// temporary home, so the tests neither read nor modify real agent configuration.
func isolateAgentHome(t *testing.T) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("uses POSIX symlinks and a shell script")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	t.Setenv("CODEX_HOME", "")
	t.Setenv("COMPLETE", "")
	return home
}

func writeSetupFile(t *testing.T, path string, content string, mode os.FileMode) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
}

func readSetupFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func assertSetupMissing(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("Lstat(%s) error = %v, want not exist", path, err)
	}
}

// fakeAddMCP installs an add-mcp stand-in on PATH that records each argument on
// its own line, then runs body. It returns the path of the recording.
func fakeAddMCP(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	record := filepath.Join(dir, "argv")
	t.Setenv("ADD_MCP_RECORD", record)
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	writeSetupFile(t, filepath.Join(dir, "add-mcp"), "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$ADD_MCP_RECORD\"\n"+body+"\n", 0o755)
	return record
}

func TestMCPAddCommand(t *testing.T) {
	const registered = `echo "✓ Claude Code: /home/me/.claude.json"; echo "✓ Cursor: /home/me/.cursor/mcp.json"`

	t.Run("forwards flags to add-mcp and merges Amp settings", func(t *testing.T) {
		home := isolateAgentHome(t)
		record := fakeAddMCP(t, registered)
		ampSettings := filepath.Join(home, ".config", "amp", "settings.json")
		writeSetupFile(t, ampSettings, `{
			"amp.theme": "dark",
			"amp.mcpServers": {
				"other": {"command": "other-bin", "args": ["serve"]},
				"tool": {"command": "outdated", "args": ["old"]}
			}
		}`, 0o644)

		var out bytes.Buffer
		err := New("tool").ServeWithOptions([]string{
			"mcp", "add", "--agent", "claude-code", "--agent=AMP", "--agent", "cursor",
			"-c", "npx tool --mcp", "--no-global", "--json",
		}, ServeOptions{Stdout: &out})
		if err != nil {
			t.Fatalf("mcp add error = %v", err)
		}

		// The command is a single argument, Amp is never delegated to add-mcp, and
		// --no-global must not leak a global install.
		wantArgs := "npx tool --mcp\n--name\ntool\n-y\n-a\nclaude-code\n-a\ncursor\n"
		if got := readSetupFile(t, record); got != wantArgs {
			t.Fatalf("add-mcp argv = %q, want %q", got, wantArgs)
		}

		var settings map[string]any
		if err := json.Unmarshal([]byte(readSetupFile(t, ampSettings)), &settings); err != nil {
			t.Fatal(err)
		}
		wantSettings := map[string]any{
			"amp.theme": "dark",
			"amp.mcpServers": map[string]any{
				"other": map[string]any{"command": "other-bin", "args": []any{"serve"}},
				"tool":  map[string]any{"command": "npx", "args": []any{"tool", "--mcp"}},
			},
		}
		if !reflect.DeepEqual(settings, wantSettings) {
			t.Fatalf("Amp settings = %#v, want %#v", settings, wantSettings)
		}

		human, payload, ok := strings.Cut(out.String(), "\n{")
		if !ok {
			t.Fatalf("output has no JSON payload: %s", out.String())
		}
		assertOutputContainsAll(t, human, []string{"Registered tool as MCP server", "Agents: Claude Code, Cursor, Amp"})
		var got map[string]any
		if err := json.Unmarshal([]byte("{"+payload), &got); err != nil {
			t.Fatalf("payload = %q: %v", payload, err)
		}
		want := map[string]any{"name": "tool", "command": "npx tool --mcp", "agents": []any{"Claude Code", "Cursor", "Amp"}}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("payload = %#v, want %#v", got, want)
		}
	})

	t.Run("installs configured command globally by default", func(t *testing.T) {
		home := isolateAgentHome(t)
		record := fakeAddMCP(t, registered)
		cli := New("tool", WithMCP(RegisterOptions{Command: "tool-server --mcp", Agents: []string{"claude-code"}}))

		if err := cli.ServeWithOptions([]string{"mcp", "add"}, ServeOptions{Stdout: &bytes.Buffer{}}); err != nil {
			t.Fatalf("mcp add error = %v", err)
		}
		wantArgs := "tool-server --mcp\n--name\ntool\n-y\n-g\n-a\nclaude-code\n"
		if got := readSetupFile(t, record); got != wantArgs {
			t.Fatalf("add-mcp argv = %q, want %q", got, wantArgs)
		}
		// Targeting another agent must not configure Amp as a side effect.
		assertSetupMissing(t, filepath.Join(home, ".config", "amp"))
	})

	t.Run("reports add-mcp failure for the requested agent", func(t *testing.T) {
		home := isolateAgentHome(t)
		fakeAddMCP(t, `echo "Unknown agent: nope" >&2; exit 3`)
		var out bytes.Buffer

		err := New("tool").ServeWithOptions([]string{"mcp", "add", "--agent", "nope", "--command=tool --mcp"}, ServeOptions{Stdout: &out})
		if err == nil || !strings.Contains(err.Error(), "Unknown agent: nope") {
			t.Fatalf("mcp add error = %v, want add-mcp stderr", err)
		}
		if strings.Contains(out.String(), "Registered") {
			t.Fatalf("failure reported as success: %s", out.String())
		}
		assertSetupMissing(t, filepath.Join(home, ".config", "amp"))
	})

	t.Run("incomplete flags register nothing", func(t *testing.T) {
		for _, flag := range []string{"--agent", "--command", "-c"} {
			t.Run(flag, func(t *testing.T) {
				home := isolateAgentHome(t)
				record := fakeAddMCP(t, registered)
				err := New("tool").ServeWithOptions([]string{"mcp", "add", flag}, ServeOptions{Stdout: &bytes.Buffer{}})
				if err == nil || !strings.Contains(err.Error(), flag) {
					t.Fatalf("mcp add %s error = %v, want error naming the flag", flag, err)
				}
				assertSetupMissing(t, record)
				assertSetupMissing(t, filepath.Join(home, ".config", "amp"))
			})
		}
	})
}

func TestRegisterAmpLeavesUnparseableSettingsUntouched(t *testing.T) {
	home := isolateAgentHome(t)
	path := filepath.Join(home, ".config", "amp", "settings.json")
	// Amp users hand-edit this file; one stray comment must not cost them all of it.
	const original = "{\n  // my settings\n  \"amp.theme\": \"dark\"\n}\n"
	writeSetupFile(t, path, original, 0o644)

	if ok, _ := RegisterAmp("tool", "npx tool --mcp"); ok {
		t.Fatal("RegisterAmp() ok = true, want false for unparseable settings")
	}
	if got := readSetupFile(t, path); got != original {
		t.Fatalf("settings overwritten: %q", got)
	}
}

func setupSkillsCLI(deployDescription string, opts ...Option) *Cli {
	handler := func(ctx *CommandContext) (any, error) { return nil, nil }
	cli := New("tool", opts...)
	cli.Command("deploy", &CommandDef{Description: deployDescription, Handler: handler})
	db := New("db", WithDescription("Manage databases"))
	db.Command("migrate", &CommandDef{Description: "Run migrations", Handler: handler})
	db.Command("seed", &CommandDef{Description: "Load seed data", Handler: handler})
	cli.Group("db", db)
	return cli
}

func serveSetup(t *testing.T, cli *Cli, argv ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := cli.ServeWithOptions(argv, ServeOptions{Stdout: &out}); err != nil {
		t.Fatalf("%v error = %v", argv, err)
	}
	return out.String()
}

func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	return names
}

func TestSkillsAddCommand(t *testing.T) {
	t.Run("global install links detected agents and refreshes on re-run", func(t *testing.T) {
		home := isolateAgentHome(t)
		cwd := t.TempDir()
		// The user keeps ~/.claude/skills in a dotfiles checkout at another depth, so
		// links must be relative to the real directory, not to the ~/.claude path.
		dotfiles := filepath.Join(home, "src", "dotfiles", "claude", "skills")
		writeSetupFile(t, filepath.Join(dotfiles, "mine", "SKILL.md"), "name: mine\n", 0o644)
		// A real directory left by an earlier copy-mode install.
		writeSetupFile(t, filepath.Join(dotfiles, "tool-deploy", "SKILL.md"), "outdated copy\n", 0o644)
		if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(dotfiles, filepath.Join(home, ".claude", "skills")); err != nil {
			t.Fatal(err)
		}
		canonical := filepath.Join(home, ".agents", "skills")
		writeSetupFile(t, filepath.Join(canonical, "unrelated", "SKILL.md"), "name: unrelated\n", 0o644)

		sync := WithSync(SyncOptions{Cwd: cwd})
		out := serveSetup(t, setupSkillsCLI("Ship version one", sync), "skills", "add")
		assertOutputContainsAll(t, out, []string{"✓ tool-db", "✓ tool-deploy", "2 skills synced"})

		linked := filepath.Join(home, ".claude", "skills", "tool-deploy")
		if info, err := os.Lstat(linked); err != nil || info.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("Lstat(%s) = %v, %v; want symlink", linked, info, err)
		}
		if got := readSetupFile(t, filepath.Join(linked, "SKILL.md")); !strings.Contains(got, "Ship version one") {
			t.Fatalf("skill read through agent link = %s", got)
		}
		if _, err := os.ReadDir(filepath.Join(cwd, ".agents")); !os.IsNotExist(err) {
			t.Fatalf("global install touched the project: %v", err)
		}

		// Upgrading the CLI replaces the whole skill, including files it no longer ships.
		leftover := filepath.Join(canonical, "tool-deploy", "leftover.md")
		writeSetupFile(t, leftover, "old reference\n", 0o644)
		upgraded := setupSkillsCLI("Ship version two", sync)
		serveSetup(t, upgraded, "skills", "add")
		got := readSetupFile(t, filepath.Join(linked, "SKILL.md"))
		if !strings.Contains(got, "Ship version two") || strings.Contains(got, "Ship version one") {
			t.Fatalf("skill after upgrade = %s", got)
		}
		assertSetupMissing(t, leftover)

		if got, want := dirNames(t, canonical), []string{"tool-db", "tool-deploy", "unrelated"}; !reflect.DeepEqual(got, want) {
			t.Fatalf("canonical skills = %v, want %v", got, want)
		}
		if got, want := dirNames(t, dotfiles), []string{"mine", "tool-db", "tool-deploy"}; !reflect.DeepEqual(got, want) {
			t.Fatalf("agent skills = %v, want %v", got, want)
		}
		if out := serveSetup(t, upgraded, "skills", "list"); !strings.Contains(out, "2 skills (2 installed)") {
			t.Fatalf("skills list = %s", out)
		}
	})

	for _, depthFlag := range [][]string{{"--depth", "2"}, {"--depth=2"}} {
		t.Run("project install with "+strings.Join(depthFlag, " "), func(t *testing.T) {
			home := isolateAgentHome(t)
			cwd := t.TempDir()
			if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
				t.Fatal(err)
			}
			argv := append([]string{"skills", "add", "--no-global"}, depthFlag...)
			serveSetup(t, setupSkillsCLI("Ship it", WithSync(SyncOptions{Cwd: cwd})), argv...)

			want := []string{"tool-db-migrate", "tool-db-seed", "tool-deploy"}
			for _, dir := range []string{".agents", ".claude"} {
				if got := dirNames(t, filepath.Join(cwd, dir, "skills")); !reflect.DeepEqual(got, want) {
					t.Fatalf("%s skills = %v, want %v", dir, got, want)
				}
				// A project install must leave the user's global agent setup alone.
				assertSetupMissing(t, filepath.Join(home, dir, "skills"))
			}
			body := readSetupFile(t, filepath.Join(cwd, ".claude", "skills", "tool-db-seed", "SKILL.md"))
			if !strings.Contains(body, "Load seed data") || strings.Contains(body, "Run migrations") {
				t.Fatalf("tool-db-seed skill = %s", body)
			}
		})
	}

	t.Run("invalid depth installs nothing", func(t *testing.T) {
		for _, args := range [][]string{{"--depth"}, {"--depth", "two"}, {"--depth=two"}} {
			home := isolateAgentHome(t)
			argv := append([]string{"skills", "add"}, args...)
			err := setupSkillsCLI("Ship it").ServeWithOptions(argv, ServeOptions{Stdout: &bytes.Buffer{}})
			if err == nil || !strings.Contains(err.Error(), "--depth") {
				t.Fatalf("%v error = %v, want error naming --depth", argv, err)
			}
			assertSetupMissing(t, filepath.Join(home, ".agents"))
		}
	})
}

func TestSyncInstallsIncludedSkillWithSupportingFiles(t *testing.T) {
	isolateAgentHome(t)
	cwd := t.TempDir()
	writeSetupFile(t, filepath.Join(cwd, "skills", "style-guide", "SKILL.md"), "---\nname: style-guide\n---\nHouse style\n", 0o644)
	writeSetupFile(t, filepath.Join(cwd, "skills", "style-guide", "references", "naming.md"), "Naming rules\n", 0o644)
	global := false

	cli := setupSkillsCLI("Ship it")
	if _, err := Sync("tool", cli.commands, SyncOptions{Cwd: cwd, Depth: 1, Global: &global, Agents: []Agent{}, Include: []string{"skills/*"}}); err != nil {
		t.Fatalf("Sync() error = %v", err)
	}

	installed := filepath.Join(cwd, ".agents", "skills")
	if got, want := dirNames(t, installed), []string{"style-guide", "tool-db", "tool-deploy"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("installed skills = %v, want %v", got, want)
	}
	if got := readSetupFile(t, filepath.Join(installed, "style-guide", "references", "naming.md")); got != "Naming rules\n" {
		t.Fatalf("supporting file = %q", got)
	}
}

func TestRemoveSkillOnlyTouchesRequestedSkillAndScope(t *testing.T) {
	home := isolateAgentHome(t)
	cwd := t.TempDir()
	if err := os.MkdirAll(filepath.Join(home, ".claude"), 0o755); err != nil {
		t.Fatal(err)
	}
	cli := setupSkillsCLI("Ship it", WithSync(SyncOptions{Cwd: cwd}))
	serveSetup(t, cli, "skills", "add")
	serveSetup(t, cli, "skills", "add", "--no-global")

	assertInstalled := func(root string, want []string) {
		t.Helper()
		for _, dir := range []string{".agents", ".claude"} {
			if got := dirNames(t, filepath.Join(root, dir, "skills")); !reflect.DeepEqual(got, want) {
				t.Fatalf("%s skills = %v, want %v", filepath.Join(root, dir), got, want)
			}
		}
	}

	global := false
	if err := RemoveSkill("tool-deploy", RemoveOptions{Cwd: cwd, Global: &global}); err != nil {
		t.Fatalf("project RemoveSkill() error = %v", err)
	}
	assertInstalled(cwd, []string{"tool-db"})
	assertInstalled(home, []string{"tool-db", "tool-deploy"})

	if err := RemoveSkill("tool-db", RemoveOptions{Cwd: cwd}); err != nil {
		t.Fatalf("global RemoveSkill() error = %v", err)
	}
	assertInstalled(home, []string{"tool-deploy"})
	assertInstalled(cwd, []string{"tool-db"})
}
