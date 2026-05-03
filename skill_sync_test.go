package incur

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSkillGenerateSplitHashAndInstall(t *testing.T) {
	cmds := []CommandInfo{{
		Name:        "auth status",
		Description: "Show auth status",
		OptionsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"verbose": {Type: "boolean", Description: "Verbose output"},
			},
		},
	}}
	if got := Index("tool", cmds, "Tool CLI"); !strings.Contains(got, "auth status") {
		t.Fatalf("Index() = %s", got)
	}
	files := Split("tool", cmds, 1, nil)
	if len(files) != 1 || !strings.Contains(files[0].Content, "Verbose output") {
		t.Fatalf("files = %#v", files)
	}
	firstHash := Hash(cmds)
	secondHash := Hash(cmds)
	if firstHash != secondHash {
		t.Fatalf("Hash() not stable")
	}

	src := t.TempDir()
	skillDir := filepath.Join(src, "tool-auth")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("name: tool-auth\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	global := false
	result, err := InstallSkills(src, InstallOptions{Cwd: t.TempDir(), Global: &global})
	if err != nil {
		t.Fatalf("InstallSkills() error = %v", err)
	}
	if len(result.Paths) != 1 {
		t.Fatalf("install result = %#v", result)
	}
}

func TestSkillInstallSanitizesDangerousNames(t *testing.T) {
	cwd := t.TempDir()
	base := filepath.Join(cwd, ".agents", "skills")
	keep := filepath.Join(base, "keep", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(keep), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keep, []byte("name: keep\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	src := t.TempDir()
	skillDir := filepath.Join(src, "danger")
	if err := os.MkdirAll(skillDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("name: .\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	global := false
	result, err := InstallSkills(src, InstallOptions{Cwd: cwd, Global: &global})
	if err != nil {
		t.Fatalf("InstallSkills() error = %v", err)
	}
	if len(result.Paths) != 1 || filepath.Base(result.Paths[0]) != "skill" {
		t.Fatalf("install result = %#v, want sanitized skill path", result)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("existing skill was removed: %v", err)
	}
	if err := RemoveSkill(".", RemoveOptions{Cwd: cwd, Global: &global}); err != nil {
		t.Fatalf("RemoveSkill() error = %v", err)
	}
	if _, err := os.Stat(keep); err != nil {
		t.Fatalf("RemoveSkill removed base contents: %v", err)
	}
}

func TestSyncSkills(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cwd := t.TempDir()
	cli := New("tool")
	cli.Command("status", &CommandDef{Description: "Show status", Handler: func(ctx *CommandContext) (any, error) { return nil, nil }})
	global := false
	result, err := Sync("tool", cli.commands, SyncOptions{Cwd: cwd, Global: &global})
	if err != nil {
		t.Fatalf("Sync() error = %v", err)
	}
	if len(result.Skills) == 0 || ReadHash("tool") == "" {
		t.Fatalf("sync result = %#v hash=%q", result, ReadHash("tool"))
	}
}

func TestSyncSkillsParity(t *testing.T) {
	t.Run("generates skill files and installs to canonical location", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
		cwd := t.TempDir()
		global := false

		cli := New("test", WithDescription("A test CLI"))
		cli.Command("ping", &CommandDef{Description: "Health check", Handler: func(ctx *CommandContext) (any, error) { return map[string]any{"pong": true}, nil }})
		cli.Command("greet", &CommandDef{Description: "Say hello", Handler: func(ctx *CommandContext) (any, error) { return map[string]any{"hi": true}, nil }})

		result, err := Sync("test", cli.commands, SyncOptions{Description: "A test CLI", Depth: 1, Global: &global, Cwd: cwd})
		if err != nil {
			t.Fatalf("Sync() error = %v", err)
		}
		names := []string{}
		for _, skill := range result.Skills {
			names = append(names, skill.Name)
		}
		if strings.Join(names, ",") != "test-greet,test-ping" {
			t.Fatalf("skill names = %#v", names)
		}
		for _, path := range result.Paths {
			content, err := os.ReadFile(filepath.Join(path, "SKILL.md"))
			if err != nil {
				t.Fatalf("installed skill missing at %s: %v", path, err)
			}
			assertOutputContainsAll(t, string(content), []string{"---", "name:", "description:"})
		}
	})

	t.Run("custom depth zero creates a single skill", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
		global := false
		cli := New("test")
		cli.Command("ping", &CommandDef{Description: "Ping", Handler: func(ctx *CommandContext) (any, error) { return nil, nil }})
		cli.Command("pong", &CommandDef{Description: "Pong", Handler: func(ctx *CommandContext) (any, error) { return nil, nil }})

		result, err := Sync("test", cli.commands, SyncOptions{Depth: 0, Global: &global, Cwd: t.TempDir()})
		if err != nil {
			t.Fatalf("Sync() error = %v", err)
		}
		if len(result.Skills) != 1 {
			t.Fatalf("skills = %#v, want one skill", result.Skills)
		}
	})

	t.Run("writes and reads 16 character hash from XDG data home", func(t *testing.T) {
		home := t.TempDir()
		dataHome := filepath.Join(home, "xdg")
		t.Setenv("HOME", home)
		t.Setenv("XDG_DATA_HOME", dataHome)
		global := false
		cli := New("hash-test")
		cli.Command("ping", &CommandDef{Description: "Health check", Handler: func(ctx *CommandContext) (any, error) { return nil, nil }})

		if _, err := Sync("hash-test", cli.commands, SyncOptions{Global: &global, Cwd: t.TempDir()}); err != nil {
			t.Fatalf("Sync() error = %v", err)
		}
		hash := ReadHash("hash-test")
		if len(hash) != 16 {
			t.Fatalf("ReadHash() = %q, want 16 characters", hash)
		}
		if _, err := os.Stat(filepath.Join(dataHome, "incur", "hash-test.json")); err != nil {
			t.Fatalf("metadata not written under XDG_DATA_HOME: %v", err)
		}
	})

	t.Run("read hash returns empty string when no hash exists", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
		if got := ReadHash("nonexistent"); got != "" {
			t.Fatalf("ReadHash() = %q, want empty string", got)
		}
	})

	t.Run("list installed status follows recorded paths", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
		global := false
		cwd := t.TempDir()
		cli := New("test")
		cli.Command("ping", &CommandDef{Description: "Ping", Handler: func(ctx *CommandContext) (any, error) { return nil, nil }})

		synced, err := Sync("test", cli.commands, SyncOptions{Global: &global, Cwd: cwd})
		if err != nil {
			t.Fatalf("Sync() error = %v", err)
		}
		list, err := ListSkills("test", cli.commands, SyncOptions{Global: &global, Cwd: cwd})
		if err != nil {
			t.Fatalf("ListSkills() error = %v", err)
		}
		if len(list) != 1 || !list[0].Installed {
			t.Fatalf("list = %#v, want installed skill", list)
		}
		if err := os.RemoveAll(synced.Paths[0]); err != nil {
			t.Fatal(err)
		}
		list, err = ListSkills("test", cli.commands, SyncOptions{Global: &global, Cwd: cwd})
		if err != nil {
			t.Fatalf("ListSkills() error = %v", err)
		}
		if len(list) != 1 || list[0].Installed {
			t.Fatalf("list = %#v, want missing skill marked not installed", list)
		}
	})

	t.Run("list returns empty for cli with no commands", func(t *testing.T) {
		list, err := ListSkills("empty", map[string]*CommandEntry{}, SyncOptions{Depth: 1})
		if err != nil {
			t.Fatalf("ListSkills() error = %v", err)
		}
		if len(list) != 0 {
			t.Fatalf("list = %#v, want empty", list)
		}
	})

	t.Run("list includes root command skill", func(t *testing.T) {
		cli := New("test", WithRootCommand(&CommandDef{
			Description: "A test CLI",
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"ok": true}, nil
			},
		}))
		cli.Command("ping", &CommandDef{Description: "Health check", Handler: func(ctx *CommandContext) (any, error) { return nil, nil }})

		list, err := ListSkills("test", cli.commands, SyncOptions{Description: "A test CLI", Depth: 1, RootCommand: cli.rootDef})
		if err != nil {
			t.Fatalf("ListSkills() error = %v", err)
		}
		names := []string{}
		for _, skill := range list {
			names = append(names, skill.Name)
		}
		if !containsString(names, "test") || !containsString(names, "test-ping") {
			t.Fatalf("names = %#v", names)
		}
	})

	t.Run("list results are sorted alphabetically", func(t *testing.T) {
		cli := New("test")
		cli.Command("zebra", &CommandDef{Description: "Z command", Handler: func(ctx *CommandContext) (any, error) { return nil, nil }})
		cli.Command("alpha", &CommandDef{Description: "A command", Handler: func(ctx *CommandContext) (any, error) { return nil, nil }})
		cli.Command("middle", &CommandDef{Description: "M command", Handler: func(ctx *CommandContext) (any, error) { return nil, nil }})

		list, err := ListSkills("test", cli.commands, SyncOptions{Depth: 1})
		if err != nil {
			t.Fatalf("ListSkills() error = %v", err)
		}
		names := []string{}
		for _, skill := range list {
			names = append(names, skill.Name)
		}
		if strings.Join(names, ",") != "test-alpha,test-middle,test-zebra" {
			t.Fatalf("names = %#v", names)
		}
	})

	t.Run("sync returns unquoted descriptions from frontmatter", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		t.Setenv("XDG_DATA_HOME", filepath.Join(home, "data"))
		global := false
		search := New("search", WithDescription("Search items. Use key: value for precision"))
		search.Command("list", &CommandDef{Description: "List results", Handler: func(ctx *CommandContext) (any, error) { return nil, nil }})
		cli := New("app")
		cli.Group("search", search)

		result, err := Sync("app", cli.commands, SyncOptions{Depth: 1, Global: &global, Cwd: t.TempDir()})
		if err != nil {
			t.Fatalf("Sync() error = %v", err)
		}
		if len(result.Skills) != 1 || result.Skills[0].Description != "Search items. Use key: value for precision. Run `app search --help` for usage details." {
			t.Fatalf("skills = %#v", result.Skills)
		}
	})
}
