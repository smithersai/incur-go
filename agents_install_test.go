package incur

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInstallSkillsKeepsSkillWhenAgentDirAliasesCanonical(t *testing.T) {
	for _, global := range []bool{true, false} {
		name := "project"
		if global {
			name = "global"
		}
		t.Run(name, func(t *testing.T) {
			home := isolateAgentHome(t)
			root := home
			if !global {
				root = t.TempDir()
			}
			canonical := filepath.Join(root, ".agents", "skills")
			aliased := filepath.Join(root, ".claude", "skills")
			for _, dir := range []string{canonical, filepath.Dir(aliased), filepath.Join(home, ".claude")} {
				if err := os.MkdirAll(dir, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink(canonical, aliased); err != nil {
				t.Fatal(err)
			}
			source := t.TempDir()
			writeSetupFile(t, filepath.Join(source, "deploy", "SKILL.md"), "name: deploy\n", 0o644)

			if _, err := InstallSkills(source, InstallOptions{Cwd: root, Global: &global}); err != nil {
				t.Fatalf("InstallSkills() error = %v", err)
			}
			for _, dir := range []string{canonical, aliased} {
				if got := readSetupFile(t, filepath.Join(dir, "deploy", "SKILL.md")); got != "name: deploy\n" {
					t.Fatalf("%s skill = %q", dir, got)
				}
			}
		})
	}
}

func TestInstallSkillsFromCanonicalDir(t *testing.T) {
	t.Run("in place leaves skill unchanged", func(t *testing.T) {
		home := isolateAgentHome(t)
		canonical := filepath.Join(home, ".agents", "skills")
		writeSetupFile(t, filepath.Join(canonical, "deploy", "SKILL.md"), "name: deploy\n", 0o644)
		writeSetupFile(t, filepath.Join(canonical, "deploy", "references", "env.md"), "staging\n", 0o644)

		result, err := InstallSkills(canonical, InstallOptions{Agents: []Agent{}})
		if err != nil || len(result.Paths) != 1 {
			t.Fatalf("InstallSkills() = %#v, %v; want one path", result, err)
		}
		if got := readSetupFile(t, filepath.Join(canonical, "deploy", "SKILL.md")); got != "name: deploy\n" {
			t.Fatalf("SKILL.md = %q", got)
		}
		if got := readSetupFile(t, filepath.Join(canonical, "deploy", "references", "env.md")); got != "staging\n" {
			t.Fatalf("supporting file = %q", got)
		}
	})

	t.Run("refuses to delete another source", func(t *testing.T) {
		home := isolateAgentHome(t)
		canonical := filepath.Join(home, ".agents", "skills")
		writeSetupFile(t, filepath.Join(canonical, "old", "SKILL.md"), "name: new\n", 0o644)
		writeSetupFile(t, filepath.Join(canonical, "new", "SKILL.md"), "name: other\n", 0o644)

		_, err := InstallSkills(canonical, InstallOptions{Agents: []Agent{}})
		if err == nil || !strings.Contains(err.Error(), "would delete") {
			t.Fatalf("InstallSkills() error = %v, want overlap error", err)
		}
		if got := readSetupFile(t, filepath.Join(canonical, "new", "SKILL.md")); got != "name: other\n" {
			t.Fatalf("overlapping source = %q", got)
		}
	})
}

func TestInstallSkillsPreservesExecutableBit(t *testing.T) {
	home := isolateAgentHome(t)
	source := t.TempDir()
	writeSetupFile(t, filepath.Join(source, "deploy", "SKILL.md"), "name: deploy\n", 0o644)
	writeSetupFile(t, filepath.Join(source, "deploy", "scripts", "run.sh"), "#!/bin/sh\n", 0o755)

	if _, err := InstallSkills(source, InstallOptions{Agents: []Agent{}}); err != nil {
		t.Fatalf("InstallSkills() error = %v", err)
	}
	installed := filepath.Join(home, ".agents", "skills", "deploy")
	for path, want := range map[string]bool{"SKILL.md": false, filepath.Join("scripts", "run.sh"): true} {
		info, err := os.Stat(filepath.Join(installed, path))
		if err != nil {
			t.Fatal(err)
		}
		if got := info.Mode()&0o100 != 0; got != want {
			t.Fatalf("%s mode = %v, want executable %v", path, info.Mode(), want)
		}
	}
}

func TestInstallSkillsSourceRoot(t *testing.T) {
	t.Run("missing or non-directory source is an error", func(t *testing.T) {
		isolateAgentHome(t)
		file := filepath.Join(t.TempDir(), "file")
		writeSetupFile(t, file, "", 0o644)
		t.Chdir(t.TempDir())
		for _, source := range []string{file, file + "-missing", ""} {
			if _, err := InstallSkills(source, InstallOptions{Agents: []Agent{}}); err == nil {
				t.Fatalf("InstallSkills(%s) error = nil, want error", source)
			}
		}
	})

	t.Run("symlinked source is followed", func(t *testing.T) {
		home := isolateAgentHome(t)
		source := t.TempDir()
		writeSetupFile(t, filepath.Join(source, "deploy", "SKILL.md"), "name: deploy\n", 0o644)
		link := filepath.Join(t.TempDir(), "link")
		if err := os.Symlink(source, link); err != nil {
			t.Fatal(err)
		}

		if _, err := InstallSkills(link, InstallOptions{Agents: []Agent{}}); err != nil {
			t.Fatalf("InstallSkills() error = %v", err)
		}
		if got := readSetupFile(t, filepath.Join(home, ".agents", "skills", "deploy", "SKILL.md")); got != "name: deploy\n" {
			t.Fatalf("installed skill = %q", got)
		}
	})
}

func TestInstallSkillsKeepsAgentSource(t *testing.T) {
	home := isolateAgentHome(t)
	source := filepath.Join(home, ".claude", "skills", "deploy")
	writeSetupFile(t, filepath.Join(source, "SKILL.md"), "name: deploy\n", 0o644)
	writeSetupFile(t, filepath.Join(source, "notes.md"), "keep\n", 0o644)
	if _, err := InstallSkills(source, InstallOptions{}); err != nil {
		t.Fatal(err)
	}
	if got := readSetupFile(t, filepath.Join(source, "notes.md")); got != "keep\n" {
		t.Fatalf("source notes = %q", got)
	}
}

func TestInstallSkillsKeepsWorkingCopyOnFailedCopy(t *testing.T) {
	home := isolateAgentHome(t)
	base := filepath.Join(home, ".agents", "skills")
	installed := filepath.Join(base, "deploy", "SKILL.md")
	writeSetupFile(t, installed, "old version\n", 0o644)
	source := t.TempDir()
	writeSetupFile(t, filepath.Join(source, "deploy", "SKILL.md"), "name: deploy\n", 0o644)
	if err := os.Symlink("missing", filepath.Join(source, "deploy", "notes.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := InstallSkills(source, InstallOptions{}); err == nil {
		t.Fatal("expected an error copying a missing file")
	}
	if got := readSetupFile(t, installed); got != "old version\n" {
		t.Fatalf("installed skill = %q", got)
	}
	if got := dirNames(t, base); len(got) != 1 {
		t.Fatalf("unexpected staging files: %v", got)
	}
}

func TestInstallSkillsRejectsCopyIntoSource(t *testing.T) {
	isolateAgentHome(t)
	source := t.TempDir()
	cwd := filepath.Join(source, "deploy")
	writeSetupFile(t, filepath.Join(cwd, "SKILL.md"), "name: deploy\n", 0o644)
	global := false
	if _, err := InstallSkills(source, InstallOptions{Cwd: cwd, Global: &global}); err == nil || !strings.Contains(err.Error(), "inside source") {
		t.Fatalf("InstallSkills() error = %v, want nested destination error", err)
	}
}
