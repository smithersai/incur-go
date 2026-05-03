package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunUsage(t *testing.T) {
	var stderr bytes.Buffer
	code := run(nil, nil, &stderr)
	if code != 2 {
		t.Fatalf("run() code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "Usage: incur generate") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunGenerateMissingConfig(t *testing.T) {
	var stderr bytes.Buffer
	code := run([]string{"generate", filepath.Join(t.TempDir(), "missing.yaml")}, nil, &stderr)
	if code != 1 {
		t.Fatalf("run() code = %d, want 1", code)
	}
	if strings.TrimSpace(stderr.String()) == "" {
		t.Fatal("stderr is empty")
	}
}

func TestRunGenerate(t *testing.T) {
	dir := t.TempDir()
	args := filepath.Join(dir, "args.json")
	out := filepath.Join(dir, "generated.go")
	cfg := filepath.Join(dir, "incur.yaml")
	if err := os.WriteFile(args, []byte(`{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cfg, []byte("package: demo\noutput: "+out+"\ncommands:\n  - name: greet\n    args: "+args+"\n    handler: Greet\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var stderr bytes.Buffer
	code := run([]string{"generate", cfg}, nil, &stderr)
	if code != 0 {
		t.Fatalf("run() code = %d stderr=%s", code, stderr.String())
	}
	data, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("ReadFile(generated) error = %v", err)
	}
	if !strings.Contains(string(data), "type GreetArgs struct") {
		t.Fatalf("generated output = %s", data)
	}
}
