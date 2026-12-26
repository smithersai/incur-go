package incur_test

import (
	"bytes"
	"context"
	"errors"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestIncurCLIProcess(t *testing.T) {
	binary := buildIncurCLI(t)
	const usage = "Usage: incur gen [incur.yaml]\n       incur generate [incur.yaml]\n"
	const defaultOutput = "incur_generated.go"

	t.Run("gen uses the default config and generates command bindings", func(t *testing.T) {
		dir := t.TempDir()
		writeIncurFixture(t, dir, "incur.yaml", `commands:
  - name: greet
    description: Greet someone
    args: schemas/args.json
    options: schemas/options.json
    output: schemas/output.json
    handler: Greet
`)
		writeIncurFixture(t, dir, "schemas/args.json", `{"type":"object","properties":{"name":{"type":"string"}},"required":["name"]}`)
		writeIncurFixture(t, dir, "schemas/options.json", `{"type":"object","properties":{"shout":{"type":"boolean"}}}`)
		writeIncurFixture(t, dir, "schemas/output.json", `{"type":"object","properties":{"message":{"type":"string"}},"required":["message"]}`)

		checkIncurProcess(t, binary, dir, []string{"gen"}, 0, "", "")
		source := readIncurArtifact(t, dir, defaultOutput)
		if _, err := parser.ParseFile(token.NewFileSet(), defaultOutput, source, parser.SkipObjectResolution); err != nil {
			t.Fatalf("generated source does not parse: %v", err)
		}
		for _, want := range []string{
			"package main", "type GreetArgs struct", "type GreetOptions struct", "type GreetOutput struct",
			"func RegisterCommands(cli *incur.Cli)", `cli.Command("greet",`,
			"ArgsSchema:", "OptionsSchema:", "OutputSchema:", "Greet,", `"Greet someone"`,
			`\"name\"`, `\"shout\"`, `\"message\"`,
		} {
			if !strings.Contains(source, want) {
				t.Errorf("generated source missing %q:\n%s", want, source)
			}
		}
	})

	t.Run("generate resolves paths from an explicit config in another directory", func(t *testing.T) {
		dir := t.TempDir()
		configDir := filepath.Join(dir, "config files")
		writeIncurFixture(t, configDir, "greet.yaml", `package: demo
output: generated/greet.go
commands:
  - name: greet
    args: schemas/args.json
    handler: Greet
`)
		writeIncurFixture(t, configDir, "schemas/args.json", `{"type":"object","properties":{"fromConfig":{"type":"string"}}}`)
		writeIncurFixture(t, dir, "schemas/args.json", `{"type":"object","properties":{"fromCaller":{"type":"string"}}}`)
		writeIncurFixture(t, dir, "incur.yaml", "default config is deliberately invalid: [")
		if err := os.Mkdir(filepath.Join(configDir, "generated"), 0o755); err != nil {
			t.Fatal(err)
		}

		checkIncurProcess(t, binary, dir, []string{"generate", filepath.Join("config files", "greet.yaml")}, 0, "", "")
		source := readIncurArtifact(t, configDir, "generated/greet.go")
		if !strings.Contains(source, "package demo") || !strings.Contains(source, `json:"fromConfig,omitempty"`) || strings.Contains(source, "fromCaller") {
			t.Fatalf("generated source = %s", source)
		}
		assertNoIncurArtifact(t, dir, "generated/greet.go")
		assertNoIncurArtifact(t, dir, defaultOutput)
	})

	t.Run("regeneration is stable and replaces stale output after a schema change", func(t *testing.T) {
		dir := t.TempDir()
		writeIncurFixture(t, dir, "incur.yaml", "commands:\n  - name: greet\n    args: args.json\n    handler: Greet\n")
		writeIncurFixture(t, dir, "args.json", `{"type":"object","properties":{"name":{"type":"string"}}}`)

		checkIncurProcess(t, binary, dir, []string{"generate"}, 0, "", "")
		original := readIncurArtifact(t, dir, defaultOutput)
		checkIncurProcess(t, binary, dir, []string{"gen", filepath.Join(dir, "incur.yaml")}, 0, "", "")
		if got := readIncurArtifact(t, dir, defaultOutput); got != original {
			t.Fatalf("regeneration changed output with identical inputs:\n%s\nwant:\n%s", got, original)
		}

		writeIncurFixture(t, dir, "args.json", `{"type":"object","properties":{"recipient":{"type":"string"}}}`)
		checkIncurProcess(t, binary, dir, []string{"generate"}, 0, "", "")
		got := readIncurArtifact(t, dir, defaultOutput)
		if !strings.Contains(got, `json:"recipient,omitempty"`) || strings.Contains(got, `json:"name,omitempty"`) {
			t.Fatalf("regenerated source = %s", got)
		}
	})

	t.Run("help goes to stdout without reading a config", func(t *testing.T) {
		dir := t.TempDir()
		for _, arg := range []string{"--help", "-h", "help"} {
			checkIncurProcess(t, binary, dir, []string{arg}, 0, usage, "")
		}
		assertNoIncurArtifact(t, dir, defaultOutput)
	})

	t.Run("invalid invocations emit usage on stderr and exit two", func(t *testing.T) {
		dir := t.TempDir()
		checkIncurProcess(t, binary, dir, nil, 2, "", usage)
		checkIncurProcess(t, binary, dir, []string{"unknown-command"}, 2, "", usage)
		assertNoIncurArtifact(t, dir, defaultOutput)
	})

	t.Run("missing default config reports its filename", func(t *testing.T) {
		dir := t.TempDir()
		checkIncurProcess(t, binary, dir, []string{"gen"}, 1, "", "incur.yaml")
		assertNoIncurArtifact(t, dir, defaultOutput)
	})

	t.Run("malformed configuration fails before generating", func(t *testing.T) {
		dir := t.TempDir()
		writeIncurFixture(t, dir, "invalid.yaml", "commands: [\n")
		checkIncurProcess(t, binary, dir, []string{"generate", "invalid.yaml"}, 1, "", "yaml:")
		assertNoIncurArtifact(t, dir, defaultOutput)
	})

	t.Run("missing schema preserves a previously generated file", func(t *testing.T) {
		dir := t.TempDir()
		writeIncurFixture(t, dir, "incur.yaml", "commands:\n  - name: ping\n    handler: Ping\n")
		checkIncurProcess(t, binary, dir, []string{"gen"}, 0, "", "")
		original := readIncurArtifact(t, dir, defaultOutput)
		writeIncurFixture(t, dir, "incur.yaml", `commands:
  - name: ping
    handler: Ping
  - name: greet
    args: missing-schema.json
    handler: Greet
`)

		checkIncurProcess(t, binary, dir, []string{"gen"}, 1, "", "missing-schema.json")
		if got := readIncurArtifact(t, dir, defaultOutput); got != original {
			t.Fatalf("failed generation changed existing output:\n%s\nwant:\n%s", got, original)
		}
	})

	t.Run("invalid schema fails without creating output", func(t *testing.T) {
		dir := t.TempDir()
		writeIncurFixture(t, dir, "incur.yaml", "commands:\n  - name: greet\n    args: args.json\n    handler: Greet\n")
		writeIncurFixture(t, dir, "args.json", `{"type":"object","properties":[]}`)
		checkIncurProcess(t, binary, dir, []string{"gen"}, 1, "", "cannot unmarshal array")
		assertNoIncurArtifact(t, dir, defaultOutput)
	})

	t.Run("an output directory in place of a file is a write error", func(t *testing.T) {
		dir := t.TempDir()
		writeIncurFixture(t, dir, "incur.yaml", "output: generated.go\ncommands:\n  - name: ping\n    handler: Ping\n")
		writeIncurFixture(t, dir, "generated.go/keep.txt", "keep me\n")

		checkIncurProcess(t, binary, dir, []string{"generate"}, 1, "", "generated.go")
		if got := readIncurArtifact(t, dir, "generated.go/keep.txt"); got != "keep me\n" {
			t.Fatalf("output directory contents changed: %q", got)
		}
		assertNoIncurArtifact(t, dir, defaultOutput)
	})
}

func buildIncurCLI(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	binary := filepath.Join(dir, "incur"+suffix)
	goBinary := filepath.Join(runtime.GOROOT(), "bin", "go"+suffix)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, goBinary, "build", "-p=2", "-buildvcs=false", "-mod=readonly", "-o", binary, "./cmd/incur")
	cmd.WaitDelay = 5 * time.Second
	cmd.Env = []string{
		"GOENV=off", "GOTOOLCHAIN=local", "GOWORK=off",
		"GOPROXY=off", "GONOPROXY=none", "GOVCS=*:off",
	}
	for _, name := range []string{"PATH", "CGO_ENABLED", "HOME", "USERPROFILE", "LOCALAPPDATA", "SYSTEMROOT", "GOPATH", "GOMODCACHE", "GOCACHE", "GOTMPDIR", "TMPDIR"} {
		if value, ok := os.LookupEnv(name); ok {
			cmd.Env = append(cmd.Env, name+"="+value)
		}
	}
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build ./cmd/incur: %v\n%s", err, out)
	}
	return binary
}

func checkIncurProcess(t *testing.T, binary, dir string, args []string, wantCode int, wantStdout, wantStderr string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = dir
	cmd.Env = []string{"HOME=" + dir, "USERPROFILE=" + dir, "TMPDIR=" + dir}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("incur %q: %v", args, ctx.Err())
	}
	code := 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			t.Fatalf("could not run incur %q: %v", args, err)
		}
		code = exit.ExitCode()
	}
	stderrMatches := stderr.Len() == 0
	if wantStderr != "" {
		stderrMatches = strings.Contains(stderr.String(), wantStderr)
	}
	if code != wantCode || stdout.String() != wantStdout || !stderrMatches {
		t.Fatalf("incur %q exited %d, stdout %q, stderr %q\nwant exit %d, stdout %q, stderr matching %q",
			args, code, stdout.String(), stderr.String(), wantCode, wantStdout, wantStderr)
	}
}

func writeIncurFixture(t *testing.T, dir, name, contents string) {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readIncurArtifact(t *testing.T, dir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func assertNoIncurArtifact(t *testing.T, dir, name string) {
	t.Helper()
	if _, err := os.Lstat(filepath.Join(dir, name)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected %q to be absent, stat returned %v", name, err)
	}
}
