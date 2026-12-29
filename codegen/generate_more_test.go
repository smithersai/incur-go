package codegen

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadConfigDefaultsAndJSON(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "incur.json")
	if err := os.WriteFile(path, []byte(`{"commands":[{"name":"ping"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(path)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	if cfg.Package != "main" || cfg.Output != "incur_generated.go" || len(cfg.Commands) != 1 {
		t.Fatalf("config = %#v", cfg)
	}
	if cfg.BaseDir != dir {
		t.Fatalf("BaseDir = %q, want %q", cfg.BaseDir, dir)
	}
}

func TestGenerateSourceTypes(t *testing.T) {
	dir := t.TempDir()
	schema := filepath.Join(dir, "schema.json")
	if err := os.WriteFile(schema, []byte(`{
		"type": "object",
		"properties": {
			"id": { "type": "integer" },
			"price": { "type": "number" },
			"enabled": { "type": "boolean" },
			"name": { "type": "string" },
			"optional": { "type": "string" },
			"nullable": { "type": ["string", "null"] },
			"tags": { "type": "array", "items": { "type": "string" } },
			"meta": { "type": "object", "properties": { "host": { "type": "string" } } },
			"mode": { "type": "string", "enum": ["fast", "safe"] }
		},
		"required": ["id", "price", "enabled", "name", "tags", "meta", "mode"]
	}`), 0o644); err != nil {
		t.Fatal(err)
	}
	src, err := GenerateSource(&Config{
		Package: "demo",
		Commands: []CommandConfig{{
			Name:    "run",
			Args:    schema,
			Options: schema,
			Output:  schema,
			Handler: "Run",
		}},
	})
	if err != nil {
		t.Fatalf("GenerateSource() error = %v", err)
	}
	text := string(src)
	for _, want := range []string{
		"Id       int",
		"Price    float64",
		"Enabled  bool",
		"Name     string",
		"Optional *string",
		"Nullable *string",
		"Tags     []string",
		"type RunArgsMeta struct",
		"type RunArgsMode string",
		"RunArgsModeFast",
		"RunArgsModeSafe",
		"OptionsSchema:",
		"OutputSchema:",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("generated source missing %q:\n%s", want, text)
		}
	}
}

func TestGenerateSourceWithoutSchemas(t *testing.T) {
	src, err := GenerateSource(&Config{
		Package: "demo",
		Commands: []CommandConfig{{
			Name:        "ping",
			Description: "Ping",
		}},
	})
	if err != nil {
		t.Fatalf("GenerateSource() error = %v", err)
	}
	text := string(src)
	if strings.Contains(text, "mustSchema") {
		t.Fatalf("generated source includes mustSchema unexpectedly:\n%s", text)
	}
	if !strings.Contains(text, "PingHandler") {
		t.Fatalf("generated source missing default handler:\n%s", text)
	}
}

func TestGenerateResolvesRelativePathsFromConfigDir(t *testing.T) {
	dir := t.TempDir()
	other := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "args.json"), []byte(`{"type":"object","properties":{"name":{"type":"string"}}}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfgPath := filepath.Join(dir, "incur.yaml")
	if err := os.WriteFile(cfgPath, []byte("package: demo\noutput: generated.go\ncommands:\n  - name: greet\n    args: args.json\n    handler: Greet\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadConfig() error = %v", err)
	}
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(other); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })

	if err := Generate(cfg); err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "generated.go")); err != nil {
		t.Fatalf("generated file missing next to config: %v", err)
	}
	if _, err := os.Stat(filepath.Join(other, "generated.go")); !os.IsNotExist(err) {
		t.Fatalf("generated file unexpectedly written to cwd: %v", err)
	}
}

func TestGenerateSourceRejectsInvalidGeneratedGo(t *testing.T) {
	if _, err := GenerateSource(&Config{Package: "123bad", Commands: []CommandConfig{{Name: "ping"}}}); err == nil {
		t.Fatal("GenerateSource() error = nil, want invalid package error")
	}
	if _, err := GenerateSource(&Config{Package: "demo", Commands: []CommandConfig{{Name: "ping", Handler: "not valid"}}}); err == nil {
		t.Fatal("GenerateSource() error = nil, want format error")
	}
}

func TestGenerateWritesDefaultOutput(t *testing.T) {
	dir := t.TempDir()
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(cwd) })

	if err := Generate(&Config{Package: "demo", Commands: []CommandConfig{{Name: "ping"}}}); err != nil {
		t.Fatalf("Generate() error = %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "incur_generated.go")); err != nil {
		t.Fatalf("generated file missing: %v", err)
	}
}

func TestGeneratedZeroValuesKeepRequiredKeys(t *testing.T) {
	schema := filepath.Join(t.TempDir(), "schema.json")
	if err := os.WriteFile(schema, []byte(`{
		"type": "object",
		"properties": {
			"enabled": { "type": "boolean" },
			"count": { "type": "integer" },
			"name": { "type": "string" },
			"nullable": { "type": ["string", "null"] },
			"limits": {
				"type": "object",
				"properties": { "max": { "type": "integer" } },
				"required": ["max"]
			},
			"-": { "type": "boolean" },
			"note": { "type": "string" },
			"tags": { "type": "array", "items": { "type": "string" } },
			"profile": {
				"type": "object",
				"properties": { "email": { "type": "string" } },
				"required": ["email"]
			}
		},
		"required": ["enabled", "count", "name", "nullable", "limits", "-"]
	}`), 0o644); err != nil {
		t.Fatal(err)
	}
	src, err := GenerateSource(&Config{
		Package:  "main",
		Commands: []CommandConfig{{Name: "run", Output: schema, Handler: "Run"}},
	})
	if err != nil {
		t.Fatalf("GenerateSource() error = %v", err)
	}
	// Compile the generated type so the assertion exercises encoding/json
	// with the actual field types and tags emitted by GenerateSource.
	dir := filepath.Dir(schema)
	generated := filepath.Join(dir, "generated.go")
	if err := os.WriteFile(generated, src, 0o600); err != nil {
		t.Fatal(err)
	}
	consumer := filepath.Join(dir, "consumer.go")
	const program = `package main
import (
 "encoding/json"
 "os"
 incur "github.com/smithersai/incur"
)
func Run(*incur.CommandContext) (any, error) { return RunOutput{}, nil }
func main() {
 if err := json.NewEncoder(os.Stdout).Encode(RunOutput{}); err != nil { panic(err) }
}
`
	if err := os.WriteFile(consumer, []byte(program), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "run", "-buildvcs=false", "-mod=readonly", generated, consumer)
	data, err := cmd.Output()
	if err != nil {
		if status, ok := err.(*exec.ExitError); ok {
			t.Logf("compiler output: %s", status.Stderr)
		}
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(data, &got); err != nil {
		t.Fatal(err)
	}
	// The optional note, tags and profile are unset, so they are left out.
	want := map[string]any{
		"enabled":  false,
		"count":    0.0,
		"name":     "",
		"nullable": nil,
		"limits":   map[string]any{"max": 0.0},
		"-":        false,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("zero RunOutput = %s, want %#v\n%s", data, want, src)
	}
}

func TestConfigPath(t *testing.T) {
	if got := ConfigPath("/tmp/project", "incur.yaml"); got != filepath.Join("/tmp/project", "incur.yaml") {
		t.Fatalf("ConfigPath() = %q", got)
	}
	// A rooted path without a drive letter is not absolute on Windows.
	abs := filepath.Join(t.TempDir(), "incur.yaml")
	if got := ConfigPath("/tmp/project", abs); got != abs {
		t.Fatalf("ConfigPath(abs) = %q", got)
	}
}
