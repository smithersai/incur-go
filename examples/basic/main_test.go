package main

import (
	"bytes"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	incur "github.com/smithersai/incur"
)

func TestExampleCLIProcess(t *testing.T) {
	binary := filepath.Join(t.TempDir(), "hello")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.CommandContext(t.Context(), "go", "build", "-buildvcs=false", "-mod=readonly", "-o", binary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build failed with %v\n%s", err, out)
	}

	t.Setenv("COMPLETE", "")
	out, err := exec.CommandContext(t.Context(), binary, "greet", "Ada").CombinedOutput()
	if err != nil || !bytes.Contains(out, []byte("hello Ada")) {
		t.Fatalf("greet Ada returned %v with output %q", err, out)
	}

	out, err = exec.CommandContext(t.Context(), binary, "nonexistent").CombinedOutput()
	exit, ok := err.(*exec.ExitError)
	if !ok || exit.ExitCode() != 1 || bytes.Count(out, []byte("'nonexistent' is not a command")) != 1 {
		t.Fatalf("expected exit 1 and one diagnostic, got %v with output %q", err, out)
	}
}

func TestExampleCLI(t *testing.T) {
	var out bytes.Buffer
	if err := newCLI().ServeWithOptions([]string{"greet", "Ada"}, incur.ServeOptions{Stdout: &out}); err != nil {
		t.Fatalf("ServeWithOptions() error = %v", err)
	}
	if !strings.Contains(out.String(), "message: hello Ada") {
		t.Fatalf("output = %s", out.String())
	}

	out.Reset()
	if err := newCLI().ServeWithOptions([]string{"greet", "Ada", "--shout"}, incur.ServeOptions{Stdout: &out}); err != nil {
		t.Fatalf("ServeWithOptions(shout) error = %v", err)
	}
	if !strings.Contains(out.String(), "message: HELLO ADA") {
		t.Fatalf("output = %s", out.String())
	}
}
