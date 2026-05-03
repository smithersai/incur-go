package incur

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestDetectPackageSpecifier(t *testing.T) {
	origArgs := append([]string{}, os.Args...)
	t.Cleanup(func() { os.Args = origArgs })

	t.Run("returns bare name without launch path", func(t *testing.T) {
		os.Args = []string{"test"}
		if got := DetectPackageSpecifier("my-cli"); got != "my-cli" {
			t.Fatalf("DetectPackageSpecifier() = %q", got)
		}
	})

	t.Run("returns bare name when no node_modules in path", func(t *testing.T) {
		os.Args = []string{"test", "/usr/local/bin/my-cli"}
		if got := DetectPackageSpecifier("my-cli"); got != "my-cli" {
			t.Fatalf("DetectPackageSpecifier() = %q", got)
		}
	})

	t.Run("returns bare name when package json is missing", func(t *testing.T) {
		root := t.TempDir()
		bin := filepath.Join(root, "node_modules", ".bin", "my-cli")
		if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
			t.Fatal(err)
		}
		os.Args = []string{"test", bin}
		if got := DetectPackageSpecifier("my-cli"); got != "my-cli" {
			t.Fatalf("DetectPackageSpecifier() = %q", got)
		}
	})

	t.Run("returns special dependency specifiers", func(t *testing.T) {
		cases := []struct {
			name string
			deps map[string]string
			want string
		}{
			{name: "https dep", deps: map[string]string{"my-cli": "https://pkg.pr.new/my-cli@abc123"}, want: "https://pkg.pr.new/my-cli@abc123"},
			{name: "file dep", deps: map[string]string{"my-cli": "file:../local-cli"}, want: "file:../local-cli"},
			{name: "pinned version", deps: map[string]string{"my-cli": "1.2.3"}, want: "my-cli@1.2.3"},
			{name: "range version", deps: map[string]string{"my-cli": "^1.0.0"}, want: "my-cli"},
			{name: "tag", deps: map[string]string{"my-cli": "latest"}, want: "my-cli"},
			{name: "multiple deps", deps: map[string]string{"my-cli": "1.0.0", "other": "2.0.0"}, want: "my-cli"},
			{name: "missing dep", deps: map[string]string{"other": "1.0.0"}, want: "my-cli"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				root := t.TempDir()
				bin := filepath.Join(root, "node_modules", ".bin", "my-cli")
				if err := os.MkdirAll(filepath.Dir(bin), 0o755); err != nil {
					t.Fatal(err)
				}
				data, err := json.Marshal(map[string]any{"dependencies": tc.deps})
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(root, "package.json"), data, 0o644); err != nil {
					t.Fatal(err)
				}
				os.Args = []string{"test", bin}
				if got := DetectPackageSpecifier("my-cli"); got != tc.want {
					t.Fatalf("DetectPackageSpecifier() = %q, want %q", got, tc.want)
				}
			})
		}
	})
}

func TestRegisterAmp(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

	ok, err := RegisterAmp("my-cli", "npx my-cli --mcp")
	if err != nil {
		t.Fatalf("RegisterAmp() error = %v", err)
	}
	if !ok {
		t.Fatal("RegisterAmp() ok = false")
	}

	path := filepath.Join(home, ".config", "amp", "settings.json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	var settings map[string]any
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	servers := settings["amp.mcpServers"].(map[string]any)
	server := servers["my-cli"].(map[string]any)
	if server["command"] != "npx" || !reflect.DeepEqual(server["args"], []any{"my-cli", "--mcp"}) {
		t.Fatalf("server = %#v", server)
	}
}

func TestRegisterAmpPreservesExistingSettings(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	configDir := filepath.Join(home, ".config", "amp")
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configDir, "settings.json"), []byte(`{"amp.theme":"dark"}`), 0o644); err != nil {
		t.Fatal(err)
	}

	if ok, err := RegisterAmp("my-cli", "npx my-cli --mcp"); err != nil || !ok {
		t.Fatalf("RegisterAmp() ok=%v err=%v", ok, err)
	}
	data, err := os.ReadFile(filepath.Join(configDir, "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	settings := map[string]any{}
	if err := json.Unmarshal(data, &settings); err != nil {
		t.Fatal(err)
	}
	if settings["amp.theme"] != "dark" {
		t.Fatalf("settings = %#v, want existing theme preserved", settings)
	}
	if settings["amp.mcpServers"].(map[string]any)["my-cli"] == nil {
		t.Fatalf("settings = %#v, want my-cli server", settings)
	}
}

func TestRegisterMCPAmpOnlySkipsAddMCP(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))

	result, err := RegisterMCP("my-cli", RegisterOptions{
		Command:   "npx my-cli --mcp",
		Agents:    []string{"amp"},
		AddMCPBin: filepath.Join(t.TempDir(), "missing-add-mcp"),
	})
	if err != nil {
		t.Fatalf("RegisterMCP() error = %v", err)
	}
	if result.Command != "npx my-cli --mcp" || !reflect.DeepEqual(result.Agents, []string{"Amp"}) {
		t.Fatalf("result = %#v", result)
	}
}

func TestParseRegisteredAgents(t *testing.T) {
	got := parseRegisteredAgents("│ ✓ Claude Code: ~/.claude.json │\n│ ✔ Cursor: ~/.cursor/mcp.json │\n")
	want := []string{"Claude Code", "Cursor"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("parseRegisteredAgents() = %#v, want %#v", got, want)
	}
}
