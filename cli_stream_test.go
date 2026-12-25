package incur

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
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

func TestCliStreamOutcome(t *testing.T) {
	errCommit := errors.New("commit failed")
	returnsError := func(ctx *Context, next func() error) error {
		if err := next(); err != nil {
			return err
		}
		return errCommit
	}
	setsError := func(ctx *Context, next func() error) error {
		if err := next(); err != nil {
			return err
		}
		ctx.Error(ErrorOpts{Code: "COMMIT", Message: "commit failed", ExitCode: 7})
		return nil
	}
	formats := [][]string{nil, {"--format", "jsonl"}, {"--format", "json"}, {"--format", "json", "--full-output"}}

	t.Run("chunks after an ok result are kept in every format", func(t *testing.T) {
		for _, format := range formats {
			t.Run(strings.Join(format, " "), func(t *testing.T) {
				out, err := serveStream(t, streamingCli(), append([]string{"stream-ok-first"}, format...)...)
				if err != nil {
					t.Fatalf("ServeWithOptions() error = %v", err)
				}
				assertOutputContainsAll(t, out, []string{"first", "second"})
			})
		}
	})

	for _, mw := range []struct {
		name     string
		run      MiddlewareFunc
		exitCode int
	}{
		{name: "returned error", run: returnsError},
		{name: "ctx error", run: setsError, exitCode: 7},
	} {
		// "stream-empty" can finish before Execute returns, so it covers that ordering too.
		for _, command := range []string{"stream", "stream-empty"} {
			t.Run("middleware "+mw.name+" after "+command+" fails the command", func(t *testing.T) {
				cli := streamingCli(WithMiddleware(mw.run))
				for _, format := range formats {
					out, err := serveStream(t, cli, append([]string{command}, format...)...)
					var incurErr *IncurError
					if mw.exitCode == 0 && !errors.Is(err, errCommit) {
						t.Errorf("%v: error = %v, want the middleware's own error", format, err)
					}
					if mw.exitCode != 0 && (!errors.As(err, &incurErr) || incurErr.ExitCode != mw.exitCode) {
						t.Errorf("%v: error = %v, want exit code %d", format, err, mw.exitCode)
					}
					assertOutcomeFailed(t, out, "commit failed")
				}

				body := fetchBody(t, cli, httptest.NewRequest(http.MethodGet, "/"+command, nil))
				assertOutcomeFailed(t, body, `"type":"error"`)

				call := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"` + command + `"}}`
				body = fetchBody(t, cli, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(call)))
				assertOutcomeFailed(t, body, `"isError": true`)
			})
		}
	}

	t.Run("middleware error before the stream prevents it", func(t *testing.T) {
		cli := streamingCli(WithMiddleware(func(ctx *Context, next func() error) error { return errCommit }))
		out, err := serveStream(t, cli, "stream", "--format", "jsonl")
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want middleware error")
		}
		assertOutcomeFailed(t, out, "commit failed")
		assertOutputNotContains(t, out, []string{"hello"})
	})

	t.Run("middleware that returns before the stream ends still fails it", func(t *testing.T) {
		started, returned := make(chan struct{}), make(chan struct{})
		def := &CommandDef{StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
			ch := make(chan any)
			go func() {
				defer close(ch)
				ch <- 1
				close(started)
				<-returned
				ch <- 2
			}()
			return ch, nil
		}}
		chunks, failures := executeAndCollect(t, def, func(ctx *Context, next func() error) error {
			defer close(returned)
			go func() { _ = next() }()
			<-started
			return errCommit
		})
		if chunks != 2 || len(failures) != 1 || failures[0].Error.Message != "commit failed" {
			t.Fatalf("chunks = %d, failures = %v, want 2 chunks then commit failed", chunks, failures)
		}
	})

	t.Run("middleware finishes when a caller stops at the first error", func(t *testing.T) {
		finished := make(chan struct{})
		mw := func(ctx *Context, next func() error) error {
			defer close(finished)
			return next()
		}
		cli := streamingCli(WithMiddleware(mw))
		cli.Command("failed", &CommandDef{StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
			ch := make(chan any, 2)
			ch <- errCommit
			ch <- "late chunk"
			close(ch)
			return ch, nil
		}})
		out, err := serveStream(t, cli, "failed", "--format", "jsonl")
		if err == nil {
			t.Fatal("missing stream error")
		}
		assertOutcomeFailed(t, out, "commit failed")
		assertOutputNotContains(t, out, []string{"late chunk"})
		select {
		case <-finished:
		case <-time.After(5 * time.Second):
			t.Fatal("middleware blocked after the stream failed")
		}
	})

	t.Run("yielded error is the only error when middleware also fails", func(t *testing.T) {
		chunks, failures := executeAndCollect(t, streamingCli().commands["stream-error"].Def, returnsError)
		if chunks != 1 || len(failures) != 1 || failures[0].Error.Code != "STREAM_ERR" {
			t.Fatalf("chunks = %d, failures = %v, want 1 chunk then STREAM_ERR", chunks, failures)
		}
	})
}

func assertOutcomeFailed(t *testing.T, out string, want string) {
	t.Helper()
	assertOutputContainsAll(t, out, []string{"commit failed", want})
	assertOutputNotContains(t, out, []string{`"type":"done"`, `"ok": true`})
}

// serveStream fails the test, rather than stalling the suite, when a stream never finishes.
func serveStream(t *testing.T, cli *Cli, argv ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	done := make(chan error, 1)
	go func() { done <- cli.ServeWithOptions(argv, ServeOptions{Stdout: &out}) }()
	select {
	case err := <-done:
		return out.String(), err
	case <-time.After(5 * time.Second):
		t.Fatalf("ServeWithOptions(%v) did not return", argv)
		return "", nil
	}
}

// executeAndCollect reads a stream to its end, counting chunks and keeping every failed result.
func executeAndCollect(t *testing.T, def *CommandDef, mw MiddlewareFunc) (int, []*Result) {
	t.Helper()
	result, err := Execute(def, ExecuteOptions{Middlewares: []MiddlewareFunc{mw}})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	chunks := 0
	failures := []*Result{}
	for item := range result.Stream {
		if failure, ok := streamResultItem(item); ok {
			failures = append(failures, failure)
			continue
		}
		chunks++
	}
	return chunks, failures
}

func fetchBody(t *testing.T, cli *Cli, req *http.Request) string {
	t.Helper()
	response := cli.Fetch(req)
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	return string(body)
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
	cli.Command("stream-ok-first", &CommandDef{StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
		ch := make(chan any, 3)
		ch <- "first"
		ch <- ctx.OK(nil)
		ch <- "second"
		close(ch)
		return ch, nil
	}})
	cli.Command("stream-empty", &CommandDef{StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
		ch := make(chan any)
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
