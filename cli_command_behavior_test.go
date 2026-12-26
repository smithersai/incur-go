package incur

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestSpaceSeparatedCommandExtendsMountedGroup(t *testing.T) {
	reply := func(name string) *CommandDef {
		return &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"ran": name}, nil
		}}
	}
	guarded := []string{}
	project := New("project", WithAliases("proj"), WithMiddleware(func(ctx *Context, next func() error) error {
		guarded = append(guarded, ctx.Command)
		return next()
	}))
	project.Command("list", reply("list"))

	cli := New("app")
	cli.Group("project", project)
	cli.Command("project archive", reply("archive"))
	cli.Command("proj restore", reply("restore"))

	for _, name := range []string{"list", "archive", "restore"} {
		out, err := serveCommandFixture(t, cli, false, "", "project", name, "--json")
		if err != nil {
			t.Fatalf("project %s error = %v\n%s", name, err, out)
		}
		if got := decodeCommandFixture(t, out); got["ran"] != name {
			t.Fatalf("project %s output = %#v", name, got)
		}
	}
	want := []string{"project list", "project archive", "project restore"}
	if !reflect.DeepEqual(guarded, want) {
		t.Fatalf("group middleware saw %#v, want %#v", guarded, want)
	}
}

func TestAliasInvocationLoadsCanonicalConfigSection(t *testing.T) {
	dir := t.TempDir()
	writeCommandFixtureFile(t, dir, "app.json", `{"commands":{"project":{"commands":{"list":{"options":{"limit":25}}}}}}`)

	project := New("project", WithAliases("proj"))
	project.Command("list", &CommandDef{
		Aliases: []string{"ls"},
		OptionsSchema: &JSONSchema{
			Type:       "object",
			Properties: map[string]*JSONSchema{"limit": {Type: "integer", Default: 10}},
		},
		Handler: func(ctx *CommandContext) (any, error) { return ctx.Options, nil },
	})
	cli := New("app", WithConfig("app.json"))
	cli.Group("project", project)

	out, err := serveCommandFixture(t, cli, false, dir, "proj", "ls", "--full-output", "--json")
	if err != nil {
		t.Fatalf("ServeWithOptions() error = %v\n%s", err, out)
	}
	got := decodeCommandFixture(t, out)
	if !reflect.DeepEqual(got["data"], map[string]any{"limit": float64(25)}) {
		t.Fatalf("data = %#v, want the config limit", got["data"])
	}
	if meta := got["meta"].(map[string]any); meta["command"] != "project list" {
		t.Fatalf("meta.command = %#v, want the canonical path", meta["command"])
	}
}

func TestSchemaDoesNotTreatUnknownSubcommandAsGroupArgument(t *testing.T) {
	config := New("config", WithRootCommand(&CommandDef{
		ArgsSchema: &JSONSchema{
			Type:       "object",
			Properties: map[string]*JSONSchema{"key": {Type: "string"}},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"key": ctx.Args["key"]}, nil
		},
	}))
	config.Command("reset", &CommandDef{})
	cli := New("app")
	cli.Group("config", config)

	out, err := serveCommandFixture(t, cli, false, "", "config", "region", "--json")
	if err != nil {
		t.Fatalf("run error = %v\n%s", err, out)
	}
	if got := decodeCommandFixture(t, out); got["key"] != "region" {
		t.Fatalf("run output = %#v, want region passed to the group's own command", got)
	}

	out, err = serveCommandFixture(t, cli, false, "", "config", "region", "--schema", "--json")
	var incurErr *IncurError
	if !errors.As(err, &incurErr) || incurErr.Code != "COMMAND_NOT_FOUND" {
		t.Fatalf("schema error = %T %v, want COMMAND_NOT_FOUND", err, err)
	}
	if !strings.Contains(out, "'region' is not a command for 'app config'.") {
		t.Fatalf("schema output = %q", out)
	}
}

func TestBooleanArgvTurnsOffConfigDefault(t *testing.T) {
	dir := t.TempDir()
	writeCommandFixtureFile(t, dir, "test.json", `{"commands":{"echo":{"options":{"upper":true}}}}`)
	cli := createConfigCli("")

	for _, tc := range []struct {
		argv []string
		want bool
	}{
		{argv: []string{"echo", "--json"}, want: true},
		{argv: []string{"echo", "--no-upper", "--json"}, want: false},
		{argv: []string{"echo", "--upper=false", "--json"}, want: false},
	} {
		out, err := serveCommandFixture(t, cli, false, dir, tc.argv...)
		if err != nil {
			t.Fatalf("%v error = %v\n%s", tc.argv, err, out)
		}
		if got := decodeCommandFixture(t, out); got["upper"] != tc.want {
			t.Fatalf("%v upper = %#v, want %v", tc.argv, got["upper"], tc.want)
		}
	}

	out, err := serveCommandFixture(t, cli, false, dir, "echo", "--upper=maybe", "--json")
	assertIncurExit(t, err, "VALIDATION_ERROR", 1)
	if !strings.Contains(out, "invalid value for option --upper") {
		t.Fatalf("invalid boolean output = %s", out)
	}
}

func TestParseKeepsOptionValuesThatLookLikeSyntax(t *testing.T) {
	got, err := Parse(
		[]string{"--query=status=open&sort=name", "--offset", "-5", "inbox", "--ratio=-0.25"},
		ParseOptions{
			Args: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"mailbox": {Type: "string"}},
				Required:   []string{"mailbox"},
			},
			Options: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"offset": {Type: "integer"},
					"query":  {Type: "string"},
					"ratio":  {Type: "number"},
				},
			},
		},
	)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	want := ParseResult{
		Args:    map[string]any{"mailbox": "inbox"},
		Options: map[string]any{"offset": -5, "query": "status=open&sort=name", "ratio": -0.25},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Parse() = %#v, want %#v", got, want)
	}
}

func TestParseCoercesIntegerArrayAndLocatesBadItem(t *testing.T) {
	opts := ParseOptions{
		Options: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"ids": {Type: "array", Items: &JSONSchema{Type: "integer"}},
			},
		},
		Alias: map[string]string{"ids": "i"},
	}

	got, err := Parse([]string{"--ids", "3", "-i", "14", "--ids=15"}, opts)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if want := []any{3, 14, 15}; !reflect.DeepEqual(got.Options["ids"], want) {
		t.Fatalf("ids = %#v, want %#v", got.Options["ids"], want)
	}

	_, err = Parse([]string{"--ids", "3", "--ids", "x9"}, opts)
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) || len(validationErr.FieldErrors) != 1 {
		t.Fatalf("Parse(bad item) error = %T %v, want one field error", err, err)
	}
	field := validationErr.FieldErrors[0]
	if field.Path != "ids.1" || field.Expected != "integer" || field.Received != "string" {
		t.Fatalf("field error = %#v, want ids.1 integer/string", field)
	}
}

func TestValidationEnvelopeReportsEveryInvalidOption(t *testing.T) {
	ran := false
	cli := New("app")
	cli.Command("list", &CommandDef{
		OptionsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"maxItems": {Type: "integer"},
				"state":    {Type: "string", Enum: []any{"open", "closed"}},
			},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			ran = true
			return nil, nil
		},
	})

	out, err := serveCommandFixture(t, cli, false, "", "list", "--max-items", "many", "--state", "archived", "--json")
	assertIncurExit(t, err, "VALIDATION_ERROR", 1)
	if ran {
		t.Fatal("handler ran with invalid options")
	}
	var envelope struct {
		OK   bool `json:"ok"`
		Data struct {
			FieldErrors []FieldError `json:"fieldErrors"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &envelope); err != nil {
		t.Fatalf("json.Unmarshal() error = %v\n%s", err, out)
	}
	want := []FieldError{
		{
			Path:     "maxItems",
			Expected: "integer",
			Received: "string",
			Message:  "invalid value for option --max-items: Expected integer, received string",
		},
		{
			Path:     "state",
			Expected: "open, closed",
			Received: "archived",
			Message:  "invalid value for option --state: Value must be one of enum values",
		},
	}
	if envelope.OK || !reflect.DeepEqual(envelope.Data.FieldErrors, want) {
		t.Fatalf("envelope = %#v, want field errors %#v", envelope, want)
	}
}

func TestMissingExplicitConfigStopsBeforeCommand(t *testing.T) {
	dir := t.TempDir()
	writeCommandFixtureFile(t, dir, "app.json", `{"commands":{"deploy":{"options":{"region":"auto"}}}}`)

	ran := []string{}
	cli := New("app", WithConfig("app.json"), WithMiddleware(func(ctx *Context, next func() error) error {
		ran = append(ran, "middleware")
		return next()
	}))
	cli.Command("deploy", &CommandDef{
		OptionsSchema: &JSONSchema{
			Type:       "object",
			Properties: map[string]*JSONSchema{"region": {Type: "string"}},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			ran = append(ran, "handler")
			return ctx.Options, nil
		},
	})

	out, err := serveCommandFixture(t, cli, false, dir, "deploy", "--config", "missing.json", "--json")
	var incurErr *IncurError
	if !errors.As(err, &incurErr) || incurErr.Code != "CONFIG_NOT_FOUND" {
		t.Fatalf("error = %T %v, want CONFIG_NOT_FOUND", err, err)
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("error = %v, want it to wrap os.ErrNotExist", err)
	}
	if len(ran) != 0 {
		t.Fatalf("ran = %#v, want nothing after the config error", ran)
	}
	failure := decodeCommandFixture(t, out)["error"].(map[string]any)
	if want := "Config file not found: " + filepath.Join(dir, "missing.json"); failure["message"] != want {
		t.Fatalf("message = %#v, want %q", failure["message"], want)
	}
}

func TestAgentArrayResultWithCTAStaysOneDocument(t *testing.T) {
	cli := New("app")
	cli.Command("list", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
		return ctx.OK([]string{"alpha", "beta"}, ResultOptions{
			CTA: &CTABlock{Commands: []any{"get alpha"}},
		}), nil
	}})

	out, err := serveCommandFixture(t, cli, false, "", "list", "--json")
	if err != nil {
		t.Fatalf("ServeWithOptions() error = %v\n%s", err, out)
	}
	want := map[string]any{
		"data": []any{"alpha", "beta"},
		"cta": map[string]any{
			"description": "Suggested command:",
			"commands":    []any{map[string]any{"command": "app get alpha"}},
		},
	}
	if got := decodeCommandFixture(t, out); !reflect.DeepEqual(got, want) {
		t.Fatalf("output = %#v, want %#v", got, want)
	}
}

func TestFilterOutputKeepsFailureEnvelopeOnTerminal(t *testing.T) {
	cli := New("app")
	cli.Command("sync", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
		return ctx.Error(ErrorOpts{
			Code:      "RATE_LIMITED",
			Message:   "try again later",
			Retryable: true,
			ExitCode:  4,
			CTA:       &CTABlock{Commands: []any{"status"}},
		}), nil
	}})

	out, err := serveCommandFixture(t, cli, true, "", "sync", "--filter-output", "id", "--json")
	assertIncurExit(t, err, "RATE_LIMITED", 4)
	got := decodeCommandFixture(t, out)
	wantError := map[string]any{"code": "RATE_LIMITED", "message": "try again later", "retryable": true}
	if got["ok"] != false || !reflect.DeepEqual(got["error"], wantError) {
		t.Fatalf("envelope = %#v, want error %#v", got, wantError)
	}
	wantCommands := []any{map[string]any{"command": "app status"}}
	if cta := metaCTA(t, got); !reflect.DeepEqual(cta["commands"], wantCommands) {
		t.Fatalf("cta = %#v, want %#v", cta["commands"], wantCommands)
	}
}

// serveCommandFixture keeps the host's completion and skill-sync state out of the result.
func serveCommandFixture(t *testing.T, cli *Cli, human bool, cwd string, argv ...string) (string, error) {
	t.Helper()
	t.Setenv("COMPLETE", "")
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	var out bytes.Buffer
	err := cli.ServeWithOptions(argv, ServeOptions{
		Stdout:      &out,
		Stderr:      io.Discard,
		Cwd:         cwd,
		DisplayName: cli.Name(),
		Human:       &human,
	})
	return out.String(), err
}

func decodeCommandFixture(t *testing.T, out string) map[string]any {
	t.Helper()
	got := map[string]any{}
	if err := json.Unmarshal([]byte(out), &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v\n%s", err, out)
	}
	return got
}

func writeCommandFixtureFile(t *testing.T, dir string, name string, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestTokenCountPreservesCommandFailure(t *testing.T) {
	cli := New("app")
	cli.Command("status", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
		return ctx.Error(ErrorOpts{Code: "UNAVAILABLE", Message: "no data", ExitCode: 7}), nil
	}})
	out, err := serveCommandFixture(t, cli, false, "", "status", "--json", "--token-count")
	assertIncurExit(t, err, "UNAVAILABLE", 7)
	if n, e := strconv.Atoi(strings.TrimSpace(out)); e != nil || n <= 0 {
		t.Fatalf("expected only a positive count, got %q", out)
	}
}
