package incur

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func TestCliStreamingOutputParity(t *testing.T) {
	t.Run("default streams toon per chunk even with full output", func(t *testing.T) {
		for _, argv := range [][]string{{"stream"}, {"stream", "--full-output"}} {
			var out bytes.Buffer
			if err := streamingCli().ServeWithOptions(argv, ServeOptions{Stdout: &out}); err != nil {
				t.Fatalf("ServeWithOptions(%v) error = %v", argv, err)
			}
			assertOutputContainsAll(t, out.String(), []string{"content: hello", "content: world"})
			assertOutputNotContains(t, out.String(), []string{"ok: true", "meta:"})
		}
	})

	t.Run("format json buffers all chunks", func(t *testing.T) {
		var out bytes.Buffer
		if err := streamingCli().ServeWithOptions([]string{"stream", "--format", "json"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		var chunks []map[string]string
		if err := json.Unmarshal(out.Bytes(), &chunks); err != nil {
			t.Fatalf("json.Unmarshal() error = %v\n%s", err, out.String())
		}
		if len(chunks) != 2 || chunks[0]["content"] != "hello" || chunks[1]["content"] != "world" {
			t.Fatalf("chunks = %#v", chunks)
		}
	})

	t.Run("format json with full output buffers envelope", func(t *testing.T) {
		var out bytes.Buffer
		if err := streamingCli().ServeWithOptions([]string{"stream", "--full-output", "--format", "json"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		var envelope map[string]any
		if err := json.Unmarshal(out.Bytes(), &envelope); err != nil {
			t.Fatalf("json.Unmarshal() error = %v\n%s", err, out.String())
		}
		if envelope["ok"] != true || envelope["data"] == nil {
			t.Fatalf("envelope = %#v", envelope)
		}
		meta := envelope["meta"].(map[string]any)
		if meta["command"] != "stream" {
			t.Fatalf("meta = %#v", meta)
		}
	})

	t.Run("format jsonl emits chunk and done records", func(t *testing.T) {
		var out bytes.Buffer
		if err := streamingCli().ServeWithOptions([]string{"stream", "--format", "jsonl"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		lines := strings.Split(strings.TrimSpace(out.String()), "\n")
		if len(lines) != 3 {
			t.Fatalf("lines = %#v", lines)
		}
		records := []map[string]any{}
		for _, line := range lines {
			var record map[string]any
			if err := json.Unmarshal([]byte(line), &record); err != nil {
				t.Fatalf("json.Unmarshal(%q) error = %v", line, err)
			}
			records = append(records, record)
		}
		if records[0]["type"] != "chunk" || records[1]["type"] != "chunk" || records[2]["type"] != "done" {
			t.Fatalf("records = %#v", records)
		}
	})

	t.Run("ok cta is included in jsonl done record", func(t *testing.T) {
		var out bytes.Buffer
		if err := streamingCli().ServeWithOptions([]string{"stream-ok", "--format", "jsonl"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{`"type":"done"`, `"cta"`, `"command":"app ping"`})
	})

	t.Run("ok cta is printed after incremental stream", func(t *testing.T) {
		var out bytes.Buffer
		if err := streamingCli().ServeWithOptions([]string{"stream-ok"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"n: 1", "n: 2", "Suggested command:", "app ping"})
	})

	t.Run("plain text streams as lines and jsonl chunks", func(t *testing.T) {
		var out bytes.Buffer
		if err := streamingCli().ServeWithOptions([]string{"stream-text"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		if strings.TrimSpace(out.String()) != "hello\nworld" {
			t.Fatalf("stream text output = %q", out.String())
		}

		out.Reset()
		if err := streamingCli().ServeWithOptions([]string{"stream-text", "--format", "jsonl"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions(jsonl) error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{`"type":"chunk"`, `"data":"hello"`, `"type":"done"`})
	})

	t.Run("streaming respects CLI default json and jsonl formats", func(t *testing.T) {
		for _, tc := range []struct {
			format Format
			want   []string
			omit   []string
		}{
			{format: FormatJSON, want: []string{`"content": "hello"`, `"content": "world"`}, omit: []string{"content: hello"}},
			{format: FormatJSONL, want: []string{`"type":"chunk"`, `"content":"hello"`, `"type":"done"`}},
		} {
			t.Run(string(tc.format), func(t *testing.T) {
				var out bytes.Buffer
				if err := streamingCli(WithFormat(tc.format)).ServeWithOptions([]string{"stream"}, ServeOptions{Stdout: &out}); err != nil {
					t.Fatalf("ServeWithOptions() error = %v", err)
				}
				assertOutputContainsAll(t, out.String(), tc.want)
				assertOutputNotContains(t, out.String(), tc.omit)
			})
		}
	})

	t.Run("yielded error stops incremental jsonl and buffered streams", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			argv []string
			want []string
		}{
			{name: "incremental", argv: []string{"stream-error"}, want: []string{"STREAM_ERR", "mid-stream failure"}},
			{name: "jsonl", argv: []string{"stream-error", "--format", "jsonl"}, want: []string{`"type":"error"`, "STREAM_ERR"}},
			{name: "json", argv: []string{"stream-error", "--format", "json"}, want: []string{"STREAM_ERR", "mid-stream failure"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var out bytes.Buffer
				err := streamingCli().ServeWithOptions(tc.argv, ServeOptions{Stdout: &out})
				if err == nil {
					t.Fatalf("ServeWithOptions(%v) error = nil, want stream error", tc.argv)
				}
				assertOutputContainsAll(t, out.String(), tc.want)
			})
		}
	})

	t.Run("raw stream error stops incremental jsonl and buffered streams", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			argv []string
			want []string
		}{
			{name: "incremental", argv: []string{"stream-raw-error"}, want: []string{"generator exploded"}},
			{name: "jsonl", argv: []string{"stream-raw-error", "--format", "jsonl"}, want: []string{`"type":"error"`, "generator exploded"}},
			{name: "json", argv: []string{"stream-raw-error", "--format", "json"}, want: []string{"generator exploded"}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				var out bytes.Buffer
				err := streamingCli().ServeWithOptions(tc.argv, ServeOptions{Stdout: &out})
				if err == nil {
					t.Fatalf("ServeWithOptions(%v) error = nil, want stream error", tc.argv)
				}
				assertOutputContainsAll(t, out.String(), tc.want)
			})
		}
	})
}

func streamingCli(opts ...Option) *Cli {
	cli := New("app", opts...)
	cli.Command("stream", &CommandDef{StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
		ch := make(chan any, 2)
		ch <- map[string]any{"content": "hello"}
		ch <- map[string]any{"content": "world"}
		close(ch)
		return ch, nil
	}})
	cli.Command("stream-text", &CommandDef{StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
		ch := make(chan any, 2)
		ch <- "hello"
		ch <- "world"
		close(ch)
		return ch, nil
	}})
	cli.Command("stream-ok", &CommandDef{StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
		ch := make(chan any, 3)
		ch <- map[string]any{"n": 1}
		ch <- map[string]any{"n": 2}
		ch <- ctx.OK(nil, ResultOptions{CTA: &CTABlock{Commands: []any{"ping"}}})
		close(ch)
		return ch, nil
	}})
	cli.Command("stream-error", &CommandDef{StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
		ch := make(chan any, 2)
		ch <- map[string]any{"step": 1}
		ch <- ctx.Error(ErrorOpts{Code: "STREAM_ERR", Message: "mid-stream failure"})
		close(ch)
		return ch, nil
	}})
	cli.Command("stream-raw-error", &CommandDef{StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
		ch := make(chan any, 2)
		ch <- map[string]any{"step": 1}
		ch <- errors.New("generator exploded")
		close(ch)
		return ch, nil
	}})
	return cli
}
