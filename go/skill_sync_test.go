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
	if Hash(cmds) != Hash(cmds) {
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
