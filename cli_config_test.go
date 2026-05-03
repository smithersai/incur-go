package incur

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCliConfigDefaultsParity(t *testing.T) {
	t.Run("auto-loads named config and ignores missing file", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "test.json"), []byte(`{"commands":{"echo":{"options":{"prefix":"cfg","upper":true}}}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		got := runConfigCliJSON(t, createConfigCli(""), []string{"echo", "--json"}, dir)
		if got["prefix"] != "cfg" || got["upper"] != true {
			t.Fatalf("config output = %#v", got)
		}

		got = runConfigCliJSON(t, createConfigCli(""), []string{"echo", "--json"}, t.TempDir())
		if got["prefix"] != "" || got["upper"] != false {
			t.Fatalf("missing config output = %#v", got)
		}
	})

	t.Run("root options coexist with subcommand keys", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "test.json"), []byte(`{"options":{"rootValue":"cfg-root"},"commands":{"echo":{"options":{"prefix":"cfg"}}}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		root := runConfigCliJSON(t, createConfigCli(""), []string{"--json"}, dir)
		if root["rootValue"] != "cfg-root" {
			t.Fatalf("root output = %#v", root)
		}
		echo := runConfigCliJSON(t, createConfigCli(""), []string{"echo", "--json"}, dir)
		if echo["prefix"] != "cfg" || echo["upper"] != false {
			t.Fatalf("echo output = %#v", echo)
		}
	})

	t.Run("walks nested command sections in config tree", func(t *testing.T) {
		dir := t.TempDir()
		raw := `{"commands":{"project":{"commands":{"list":{"options":{"label":["cfg"],"limit":25}}}}}}`
		if err := os.WriteFile(filepath.Join(dir, "test.json"), []byte(raw), 0o644); err != nil {
			t.Fatal(err)
		}
		got := runConfigCliJSON(t, createConfigCli(""), []string{"project", "list", "--json"}, dir)
		if got["limit"] != float64(25) && got["limit"] != 25 {
			t.Fatalf("project list output = %#v", got)
		}
		labels := got["label"].([]any)
		if len(labels) != 1 || labels[0] != "cfg" {
			t.Fatalf("project list labels = %#v", labels)
		}
	})

	t.Run("explicit config path and no-config precedence", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "one.json"), []byte(`{"commands":{"echo":{"options":{"prefix":"one"}}}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "two.json"), []byte(`{"commands":{"echo":{"options":{"prefix":"two"}}}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		first := runConfigCliJSON(t, createConfigCli("config"), []string{"echo", "--config", "one.json", "--no-config", "--json"}, dir)
		if first["prefix"] != "" {
			t.Fatalf("first output = %#v", first)
		}
		second := runConfigCliJSON(t, createConfigCli("config"), []string{"echo", "--config", "one.json", "--no-config", "--config=two.json", "--json"}, dir)
		if second["prefix"] != "two" {
			t.Fatalf("second output = %#v", second)
		}
	})

	t.Run("custom flag name and no flag", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "custom.json"), []byte(`{"commands":{"echo":{"options":{"prefix":"custom"}}}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		got := runConfigCliJSON(t, createConfigCli("settings"), []string{"echo", "--settings", "custom.json", "--json"}, dir)
		if got["prefix"] != "custom" {
			t.Fatalf("custom flag output = %#v", got)
		}
		got = runConfigCliJSON(t, createConfigCli("settings"), []string{"echo", "--no-settings", "--json"}, dir)
		if got["prefix"] != "" {
			t.Fatalf("no settings output = %#v", got)
		}
	})

	t.Run("config without flag does not reserve config option", func(t *testing.T) {
		cli := New("test", WithConfigOptions(ConfigOptions{}))
		cli.Command("echo", &CommandDef{
			OptionsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"config": {Type: "string", Default: ""}},
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return ctx.Options, nil
			},
		})
		got := runConfigCliJSON(t, cli, []string{"echo", "--config", "my-value", "--json"}, t.TempDir())
		if got["config"] != "my-value" {
			t.Fatalf("config option output = %#v", got)
		}
	})

	t.Run("built-in commands ignore invalid config and help hides unset config flag", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "test.json"), []byte("{ invalid"), 0o644); err != nil {
			t.Fatal(err)
		}

		var out bytes.Buffer
		if err := createConfigCli("config").ServeWithOptions([]string{"--help"}, ServeOptions{Stdout: &out, Cwd: dir}); err != nil {
			t.Fatalf("help error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"Global Options:", "--config <path>", "--no-config"})

		noFlag := New("test", WithConfigOptions(ConfigOptions{}))
		noFlag.Command("echo", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"ok": true}, nil
		}})
		out.Reset()
		if err := noFlag.ServeWithOptions([]string{"--help"}, ServeOptions{Stdout: &out, Cwd: dir}); err != nil {
			t.Fatalf("help without flag error = %v", err)
		}
		assertOutputNotContains(t, out.String(), []string{"--config <path>", "--no-config"})
	})

	t.Run("files list order tilde expansion and explicit override", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		dir := t.TempDir()
		configDir := filepath.Join(home, ".config", "test-incur-files-tilde")
		if err := os.MkdirAll(configDir, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, ".testrc.json"), []byte(`{"commands":{"echo":{"options":{"prefix":"rc"}}}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(configDir, "config.json"), []byte(`{"commands":{"echo":{"options":{"prefix":"home"}}}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "override.json"), []byte(`{"commands":{"echo":{"options":{"prefix":"override"}}}}`), 0o644); err != nil {
			t.Fatal(err)
		}

		cli := createConfigCli("config")
		cli.config.Files = []string{"missing.json", ".testrc.json", "~/.config/test-incur-files-tilde/config.json"}
		got := runConfigCliJSON(t, cli, []string{"echo", "--json"}, dir)
		if got["prefix"] != "rc" {
			t.Fatalf("files list output = %#v", got)
		}
		got = runConfigCliJSON(t, cli, []string{"echo", "--config", "override.json", "--json"}, dir)
		if got["prefix"] != "override" {
			t.Fatalf("override output = %#v", got)
		}
	})

	t.Run("files empty disables auto discovery", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "test.json"), []byte(`{"commands":{"echo":{"options":{"prefix":"should-not-load"}}}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		cli := createConfigCli("")
		WithConfigOptions(ConfigOptions{Files: []string{}})(cli)
		got := runConfigCliJSON(t, cli, []string{"echo", "--json"}, dir)
		if got["prefix"] != "" {
			t.Fatalf("empty files output = %#v", got)
		}
	})

	t.Run("custom loader replaces JSON parsing", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "test.ini"), []byte("prefix=ini-value\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		cli := createConfigCli("")
		WithConfigOptions(ConfigOptions{
			Files:  []string{"test.ini"},
			Loader: iniConfigLoader,
		})(cli)
		got := runConfigCliJSON(t, cli, []string{"echo", "--json"}, dir)
		if got["prefix"] != "ini-value" {
			t.Fatalf("loader output = %#v", got)
		}
	})

	t.Run("loader with empty files receives empty path and no-config skips it", func(t *testing.T) {
		calls := []string{}
		cli := createConfigCli("config")
		WithConfigOptions(ConfigOptions{
			Files: []string{},
			Flag:  "config",
			Loader: func(path string) (map[string]any, error) {
				calls = append(calls, path)
				return map[string]any{"commands": map[string]any{"echo": map[string]any{"options": map[string]any{"prefix": "from-loader"}}}}, nil
			},
		})(cli)
		got := runConfigCliJSON(t, cli, []string{"echo", "--json"}, t.TempDir())
		if got["prefix"] != "from-loader" || len(calls) != 1 || calls[0] != "" {
			t.Fatalf("loader output = %#v calls=%#v", got, calls)
		}
		got = runConfigCliJSON(t, cli, []string{"echo", "--no-config", "--json"}, t.TempDir())
		if got["prefix"] != "" || len(calls) != 1 {
			t.Fatalf("no-config output = %#v calls=%#v", got, calls)
		}
	})

	t.Run("loader nil result and errors", func(t *testing.T) {
		cli := createConfigCli("")
		WithConfigOptions(ConfigOptions{
			Files:  []string{},
			Loader: func(path string) (map[string]any, error) { return nil, nil },
		})(cli)
		got := runConfigCliJSON(t, cli, []string{"echo", "--json"}, t.TempDir())
		if got["prefix"] != "" {
			t.Fatalf("nil loader output = %#v", got)
		}

		cli = createConfigCli("")
		WithConfigOptions(ConfigOptions{
			Files:  []string{},
			Loader: func(path string) (map[string]any, error) { return nil, assertErr("Remote config server unreachable") },
		})(cli)
		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"echo"}, ServeOptions{Stdout: &out, Cwd: t.TempDir()})
		if err == nil || !strings.Contains(out.String(), "Remote config server unreachable") {
			t.Fatalf("loader error = %v output=%s", err, out.String())
		}
	})

	t.Run("explicit config path is forwarded to loader", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "custom.dat"), []byte("prefix=custom-loader\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		cli := createConfigCli("config")
		WithConfigOptions(ConfigOptions{
			Flag:   "config",
			Loader: iniConfigLoader,
		})(cli)
		got := runConfigCliJSON(t, cli, []string{"echo", "--config", "custom.dat", "--json"}, dir)
		if got["prefix"] != "custom-loader" {
			t.Fatalf("explicit loader output = %#v", got)
		}
	})

	t.Run("no flag disables auto discovery without prior flag", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "test.json"), []byte(`{"commands":{"echo":{"options":{"prefix":"auto-loaded"}}}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		got := runConfigCliJSON(t, createConfigCli("config"), []string{"echo", "--no-config", "--json"}, dir)
		if got["prefix"] != "" || got["upper"] != false {
			t.Fatalf("no-config output = %#v", got)
		}
	})

	t.Run("camelCase config keys are accepted", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "test.json"), []byte(`{"commands":{"echo":{"options":{"save-dev":true}}}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		cli := New("test", WithConfig())
		cli.Command("echo", &CommandDef{
			OptionsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"saveDev": {Type: "boolean", Default: false}},
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return ctx.Options, nil
			},
		})
		got := runConfigCliJSON(t, cli, []string{"echo", "--json"}, dir)
		if got["saveDev"] != true {
			t.Fatalf("camelCase output = %#v", got)
		}
	})

	t.Run("subcommand namespaces do not become root defaults", func(t *testing.T) {
		dir := t.TempDir()
		raw := `{"commands":{"echo":{"options":{"prefix":"child"}},"project":{"commands":{"list":{"options":{"limit":50}}}}}}`
		if err := os.WriteFile(filepath.Join(dir, "test.json"), []byte(raw), 0o644); err != nil {
			t.Fatal(err)
		}
		got := runConfigCliJSON(t, createConfigCli(""), []string{"--json"}, dir)
		if got["rootValue"] != "root-default" {
			t.Fatalf("root defaults output = %#v", got)
		}
	})

	t.Run("config errors are rendered", func(t *testing.T) {
		dir := t.TempDir()
		cli := createConfigCli("config")
		cases := []struct {
			name string
			file string
			body string
			argv []string
			want string
		}{
			{name: "missing", argv: []string{"echo", "--config", "missing.json"}, want: "Config file not found"},
			{name: "invalid json", file: "test.json", body: "{ invalid", argv: []string{"echo"}, want: "Invalid JSON config file"},
			{name: "top level not object", file: "test.json", body: `["bad"]`, argv: []string{"echo"}, want: "expected a top-level object"},
			{name: "selected section not object", file: "test.json", body: `{"commands":{"echo":true}}`, argv: []string{"echo"}, want: "Invalid config section for 'echo'"},
			{name: "invalid option value", file: "test.json", body: `{"commands":{"echo":{"options":{"upper":"nope"}}}}`, argv: []string{"echo"}, want: "VALIDATION_ERROR"},
			{name: "missing value", argv: []string{"echo", "--config"}, want: "Missing value for flag"},
			{name: "empty value", argv: []string{"echo", "--config="}, want: "Missing value for flag"},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if tc.file != "" {
					if err := os.WriteFile(filepath.Join(dir, tc.file), []byte(tc.body), 0o644); err != nil {
						t.Fatal(err)
					}
					defer os.Remove(filepath.Join(dir, tc.file))
				}
				var out bytes.Buffer
				err := cli.ServeWithOptions(tc.argv, ServeOptions{Stdout: &out, Cwd: dir})
				if err == nil {
					t.Fatal("ServeWithOptions() error = nil, want config error")
				}
				if !strings.Contains(out.String(), tc.want) {
					t.Fatalf("output = %s, want %q", out.String(), tc.want)
				}
			})
		}
	})

	t.Run("argv overrides invalid config values", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "test.json"), []byte(`{"commands":{"echo":{"options":{"prefix":123}}}}`), 0o644); err != nil {
			t.Fatal(err)
		}
		got := runConfigCliJSON(t, createConfigCli(""), []string{"echo", "--prefix", "cli", "--json"}, dir)
		if got["prefix"] != "cli" || got["upper"] != false {
			t.Fatalf("argv override output = %#v", got)
		}
	})
}

func createConfigCli(flag string) *Cli {
	cli := New("test", WithConfig())
	if flag != "" {
		WithConfigFlag(flag)(cli)
	}
	cli.Command("", &CommandDef{
		OptionsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"rootValue": {Type: "string", Default: "root-default"},
			},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			return ctx.Options, nil
		},
	})
	cli.Command("echo", &CommandDef{
		OptionsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"prefix": {Type: "string", Default: ""},
				"upper":  {Type: "boolean", Default: false},
			},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			return ctx.Options, nil
		},
	})
	cli.Command("project list", &CommandDef{
		OptionsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"label": {Type: "array", Items: &JSONSchema{Type: "string"}, Default: []any{}},
				"limit": {Type: "number", Default: 10},
			},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			return ctx.Options, nil
		},
	})
	return cli
}

func runConfigCliJSON(t *testing.T, cli *Cli, argv []string, cwd string) map[string]any {
	t.Helper()
	var out bytes.Buffer
	if err := cli.ServeWithOptions(argv, ServeOptions{Stdout: &out, Cwd: cwd}); err != nil {
		t.Fatalf("ServeWithOptions(%v) error = %v\n%s", argv, err, out.String())
	}
	var got map[string]any
	if err := json.Unmarshal(out.Bytes(), &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v\n%s", err, out.String())
	}
	return got
}

func iniConfigLoader(path string) (map[string]any, error) {
	if path == "" {
		return nil, nil
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	options := map[string]any{}
	for _, line := range strings.Split(string(raw), "\n") {
		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		options[strings.TrimSpace(key)] = strings.TrimSpace(value)
	}
	return map[string]any{"commands": map[string]any{"echo": map[string]any{"options": options}}}, nil
}
