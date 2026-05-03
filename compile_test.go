package incur

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCompiledFixtureParity(t *testing.T) {
	dir := t.TempDir()
	repo, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(dir, "test-cli")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module compilefixture\n\ngo 1.25.0\n\nrequire github.com/smithersai/incur v0.0.0\nreplace github.com/smithersai/incur => "+repo+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if sums, err := os.ReadFile(filepath.Join(repo, "go.sum")); err == nil {
		if err := os.WriteFile(filepath.Join(dir, "go.sum"), sums, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(`package main

import (
	"os"
	"strings"

	"github.com/smithersai/incur"
)

func main() {
	cli := incur.New("test-cli", incur.WithVersion("1.0.0"), incur.WithDescription("Go compile test fixture."))
	cli.Command("ping", &incur.CommandDef{
		Description: "Health check",
		Handler: func(ctx *incur.CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		},
	})
	cli.Command("echo", &incur.CommandDef{
		Description: "Echo a message",
		ArgsSchema: &incur.JSONSchema{
			Type: "object",
			Properties: map[string]*incur.JSONSchema{"message": {Type: "string", Description: "Message"}},
			Required: []string{"message"},
		},
		OptionsSchema: &incur.JSONSchema{
			Type: "object",
			Properties: map[string]*incur.JSONSchema{"upper": {Type: "boolean", Default: false, Description: "Uppercase"}},
		},
		Alias: map[string]string{"upper": "u"},
		Handler: func(ctx *incur.CommandContext) (any, error) {
			msg := ctx.Args["message"].(string)
			if ctx.Options["upper"].(bool) {
				msg = strings.ToUpper(msg)
			}
			return map[string]any{"result": msg}, nil
		},
	})
	if err := cli.Serve(os.Args[1:]); err != nil {
		os.Exit(1)
	}
}
`), 0o644); err != nil {
		t.Fatal(err)
	}

	build := exec.Command("go", "build", "-mod=mod", "-o", bin, ".")
	build.Dir = dir
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build error = %v\n%s", err, out)
	}

	cases := []struct {
		name string
		argv []string
		want []string
	}{
		{name: "runs ping command", argv: []string{"ping"}, want: []string{"pong: true"}},
		{name: "runs command with args and options", argv: []string{"echo", "hello", "--upper"}, want: []string{"result: HELLO"}},
		{name: "shows help", argv: []string{"--help"}, want: []string{"test-cli", "ping", "echo"}},
		{name: "shows version", argv: []string{"--version"}, want: []string{"1.0.0"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(bin, tc.argv...)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("%s %v error = %v\n%s", bin, tc.argv, err, out)
			}
			for _, want := range tc.want {
				if !strings.Contains(string(out), want) {
					t.Fatalf("output = %q, want %q", out, want)
				}
			}
		})
	}
}
