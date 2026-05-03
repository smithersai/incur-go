package incur

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestCliOutputFormatsParity(t *testing.T) {
	t.Run("default toon json shorthand and yaml", func(t *testing.T) {
		cli := outputFormatCli(FormatTOON, "")

		cases := []struct {
			name string
			argv []string
			want []string
		}{
			{name: "toon", argv: []string{"ping"}, want: []string{"pong: true"}},
			{name: "format json", argv: []string{"ping", "--format", "json"}, want: []string{"\"pong\": true"}},
			{name: "json shorthand", argv: []string{"ping", "--json"}, want: []string{"\"pong\": true"}},
			{name: "yaml", argv: []string{"ping", "--format", "yaml"}, want: []string{"pong: true"}},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var out bytes.Buffer
				if err := cli.ServeWithOptions(tc.argv, ServeOptions{Stdout: &out}); err != nil {
					t.Fatalf("ServeWithOptions() error = %v", err)
				}
				assertOutputContainsAll(t, out.String(), tc.want)
			})
		}
	})

	t.Run("CLI and command default formats", func(t *testing.T) {
		cases := []struct {
			name     string
			cliFmt   Format
			cmdFmt   Format
			argv     []string
			wantJSON bool
			wantYAML bool
			wantTOON bool
		}{
			{name: "cli default json", cliFmt: FormatJSON, argv: []string{"ping"}, wantJSON: true},
			{name: "command default json", cmdFmt: FormatJSON, argv: []string{"ping"}, wantJSON: true},
			{name: "command overrides cli", cliFmt: FormatYAML, cmdFmt: FormatJSON, argv: []string{"ping"}, wantJSON: true},
			{name: "flag overrides command", cmdFmt: FormatJSON, argv: []string{"ping", "--format", "yaml"}, wantYAML: true},
			{name: "toon default", argv: []string{"ping"}, wantTOON: true},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var out bytes.Buffer
				if err := outputFormatCli(tc.cliFmt, tc.cmdFmt).ServeWithOptions(tc.argv, ServeOptions{Stdout: &out}); err != nil {
					t.Fatalf("ServeWithOptions() error = %v", err)
				}
				text := out.String()
				switch {
				case tc.wantJSON && !strings.Contains(text, "\"pong\": true"):
					t.Fatalf("output = %s, want JSON", text)
				case tc.wantYAML && strings.TrimSpace(text) != "pong: true":
					t.Fatalf("output = %s, want YAML-ish mapping", text)
				case tc.wantTOON && strings.TrimSpace(text) != "pong: true":
					t.Fatalf("output = %s, want TOON", text)
				}
			})
		}
	})

	t.Run("full output includes metadata", func(t *testing.T) {
		cli := outputFormatCli("", "")
		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"ping", "--full-output", "--format", "json"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		var got map[string]any
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatalf("json.Unmarshal() error = %v\n%s", err, out.String())
		}
		if got["ok"] != true {
			t.Fatalf("full output = %#v", got)
		}
		meta := got["meta"].(map[string]any)
		if meta["command"] != "ping" || !strings.HasSuffix(meta["duration"].(string), "ms") {
			t.Fatalf("meta = %#v", meta)
		}
	})

	t.Run("nil output is quiet unless full output is requested", func(t *testing.T) {
		cli := New("test")
		cli.Command("noop", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return nil, nil
		}})
		for _, argv := range [][]string{{"noop"}, {"noop", "--format", "json"}, {"noop", "--format", "yaml"}} {
			var out bytes.Buffer
			if err := cli.ServeWithOptions(argv, ServeOptions{Stdout: &out}); err != nil {
				t.Fatalf("ServeWithOptions(%v) error = %v", argv, err)
			}
			if strings.TrimSpace(out.String()) != "" {
				t.Fatalf("ServeWithOptions(%v) output = %q, want empty", argv, out.String())
			}
		}

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"noop", "--full-output", "--format", "json"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("full-output error = %v", err)
		}
		got := map[string]any{}
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatalf("json.Unmarshal() error = %v\n%s", err, out.String())
		}
		if got["ok"] != true || got["data"] != nil || got["meta"] == nil {
			t.Fatalf("full output = %#v", got)
		}
	})

	t.Run("nested command path in full output metadata", func(t *testing.T) {
		cli := New("app")
		cli.Command("project deploy status", &CommandDef{
			ArgsSchema: &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{"deployId": {Type: "string"}}, Required: []string{"deployId"}},
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"deployId": ctx.Args["deployId"], "progress": 75, "status": "running"}, nil
			},
		})
		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"project", "deploy", "status", "d-1", "--full-output", "--format", "json"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		var got map[string]any
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatalf("json.Unmarshal() error = %v\n%s", err, out.String())
		}
		meta := got["meta"].(map[string]any)
		if meta["command"] != "project deploy status" {
			t.Fatalf("meta command = %#v", meta["command"])
		}
	})

	t.Run("invalid format returns parse error output", func(t *testing.T) {
		cli := outputFormatCli("", "")
		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"ping", "--format", "xml"}, ServeOptions{Stdout: &out})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want unsupported format")
		}
		assertOutputContainsAll(t, strings.ToLower(out.String()), []string{"unsupported format", "xml"})
	})

	t.Run("invalid token flags return parse errors without NaN", func(t *testing.T) {
		cli := outputFormatCli("", "")
		cases := [][]string{
			{"ping", "--token-limit", "foo", "--json"},
			{"ping", "--token-offset", "foo", "--json"},
		}
		for _, argv := range cases {
			t.Run(strings.Join(argv[1:3], " "), func(t *testing.T) {
				var out bytes.Buffer
				err := cli.ServeWithOptions(argv, ServeOptions{Stdout: &out})
				if err == nil {
					t.Fatalf("ServeWithOptions(%v) error = nil, want parse error", argv)
				}
				if strings.Contains(out.String(), "NaN") {
					t.Fatalf("output = %q, want no NaN", out.String())
				}
				assertOutputContainsAll(t, strings.ToLower(out.String()), []string{"invalid value"})
			})
		}
	})

	t.Run("deprecated flags emit warnings only in human mode", func(t *testing.T) {
		cli := New("app")
		cli.Command("deploy", &CommandDef{
			OptionsSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"zone":   {Type: "string", Description: "Availability zone", Deprecated: true},
					"region": {Type: "string", Description: "Target region"},
				},
			},
			Alias: map[string]string{"zone": "z"},
			Handler: func(ctx *CommandContext) (any, error) {
				return ctx.Options, nil
			},
		})
		human := true
		var out bytes.Buffer
		var stderr bytes.Buffer
		if err := cli.ServeWithOptions([]string{"deploy", "-z", "us-east-1"}, ServeOptions{Stdout: &out, Stderr: &stderr, Human: &human}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		if stderr.String() != "Warning: --zone is deprecated\n" {
			t.Fatalf("stderr = %q", stderr.String())
		}

		out.Reset()
		stderr.Reset()
		if err := cli.ServeWithOptions([]string{"deploy", "--zone", "us-east-1"}, ServeOptions{Stdout: &out, Stderr: &stderr, Human: &human}); err != nil {
			t.Fatalf("ServeWithOptions(long) error = %v", err)
		}
		if stderr.String() != "Warning: --zone is deprecated\n" {
			t.Fatalf("long stderr = %q", stderr.String())
		}

		out.Reset()
		stderr.Reset()
		if err := cli.ServeWithOptions([]string{"deploy", "--region", "us-east-1"}, ServeOptions{Stdout: &out, Stderr: &stderr, Human: &human}); err != nil {
			t.Fatalf("ServeWithOptions(non-deprecated) error = %v", err)
		}
		if stderr.String() != "" {
			t.Fatalf("non-deprecated stderr = %q", stderr.String())
		}

		agent := false
		out.Reset()
		stderr.Reset()
		if err := cli.ServeWithOptions([]string{"deploy", "-z", "us-east-1"}, ServeOptions{Stdout: &out, Stderr: &stderr, Human: &agent}); err != nil {
			t.Fatalf("ServeWithOptions(agent) error = %v", err)
		}
		if stderr.String() != "" {
			t.Fatalf("agent stderr = %q", stderr.String())
		}
	})

	t.Run("filter output selects keys scalars nested slices and json", func(t *testing.T) {
		cli := New("test")
		cli.Command("user", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"name": "alice", "age": 30, "email": "alice@example.com"}, nil
		}})
		cli.Command("greet", &CommandDef{
			ArgsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"name": {Type: "string"}},
				Required:   []string{"name"},
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"message": "hello " + ctx.Args["name"].(string)}, nil
			},
		})
		cli.Command("profile", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"user": map[string]any{"name": "alice", "email": "a@b.com"}, "status": "active"}, nil
		}})
		cli.Command("list", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"items": []any{1, 2, 3, 4, 5}}, nil
		}})

		cases := []struct {
			name string
			argv []string
			want []string
		}{
			{name: "selects keys", argv: []string{"user", "--filter-output", "name,age"}, want: []string{"name: alice", "age: 30"}},
			{name: "single scalar", argv: []string{"greet", "world", "--filter-output", "message"}, want: []string{"hello world"}},
			{name: "nested key", argv: []string{"profile", "--filter-output", "user.name"}, want: []string{"user:", "  name: alice"}},
			{name: "array slice", argv: []string{"list", "--filter-output", "items[0,3]"}, want: []string{"items[3]: 1,2,3"}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var out bytes.Buffer
				if err := cli.ServeWithOptions(tc.argv, ServeOptions{Stdout: &out}); err != nil {
					t.Fatalf("ServeWithOptions() error = %v", err)
				}
				assertOutputContainsAll(t, out.String(), tc.want)
			})
		}

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"user", "--filter-output", "name,age", "--format", "json"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		got := map[string]any{}
		if err := json.Unmarshal(out.Bytes(), &got); err != nil {
			t.Fatalf("json.Unmarshal() error = %v\n%s", err, out.String())
		}
		if got["name"] != "alice" || got["age"] != float64(30) || got["email"] != nil {
			t.Fatalf("filtered json = %#v", got)
		}
	})

	t.Run("token limit offset count and full output metadata", func(t *testing.T) {
		cli := outputFormatCli("", "")

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"ping", "--token-limit", "1000"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("token-limit error = %v", err)
		}
		if strings.Contains(out.String(), "[truncated:") || !strings.Contains(out.String(), "pong: true") {
			t.Fatalf("token-limit output = %q", out.String())
		}

		out.Reset()
		if err := cli.ServeWithOptions([]string{"ping", "--token-offset", "1000"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("token-offset error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"[truncated: showing tokens 1000"})

		out.Reset()
		if err := cli.ServeWithOptions([]string{"ping", "--token-offset", "1", "--token-limit", "1"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("token pagination error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"[truncated: showing tokens 1"})

		out.Reset()
		if err := cli.ServeWithOptions([]string{"ping", "--token-count"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("token-count error = %v", err)
		}
		if strings.TrimSpace(out.String()) == "" || strings.TrimSpace(out.String()) == "0" {
			t.Fatalf("token-count output = %q", out.String())
		}

		out.Reset()
		if err := cli.ServeWithOptions([]string{"ping", "--filter-output", "pong", "--token-count"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("filtered token-count error = %v", err)
		}
		if strings.TrimSpace(out.String()) != "1" {
			t.Fatalf("filtered token-count output = %q", out.String())
		}

		out.Reset()
		if err := cli.ServeWithOptions([]string{"ping", "--full-output", "--format", "json", "--token-limit", "2"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("full-output token-limit error = %v", err)
		}
		full := map[string]any{}
		if err := json.Unmarshal(out.Bytes(), &full); err != nil {
			t.Fatalf("json.Unmarshal() error = %v\n%s", err, out.String())
		}
		meta := full["meta"].(map[string]any)
		if meta["nextOffset"] == nil || !strings.Contains(full["data"].(string), "[truncated:") {
			t.Fatalf("full-output token-limit = %#v", full)
		}

		out.Reset()
		if err := cli.ServeWithOptions([]string{"ping", "--full-output", "--format", "json", "--token-limit", "10000"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("full-output untruncated token-limit error = %v", err)
		}
		full = map[string]any{}
		if err := json.Unmarshal(out.Bytes(), &full); err != nil {
			t.Fatalf("json.Unmarshal() error = %v\n%s", err, out.String())
		}
		meta = full["meta"].(map[string]any)
		if meta["nextOffset"] != nil {
			t.Fatalf("full-output meta = %#v", meta)
		}
	})
}

func outputFormatCli(cliFormat Format, commandFormat Format) *Cli {
	options := []Option{}
	if cliFormat != "" {
		options = append(options, WithFormat(cliFormat))
	}
	cli := New("test", options...)
	cli.Command("ping", &CommandDef{
		Format: commandFormat,
		Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		},
	})
	return cli
}
