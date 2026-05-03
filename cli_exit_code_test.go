package incur

import (
	"bytes"
	"errors"
	"testing"
)

func TestCliExitCodeParity(t *testing.T) {
	t.Run("handler error result uses custom exit code", func(t *testing.T) {
		cli := New("test")
		cli.Command("fail", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.Error(ErrorOpts{Code: "CUSTOM", Message: "custom failure", ExitCode: 7}), nil
		}})

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"fail"}, ServeOptions{Stdout: &out})
		assertIncurExit(t, err, "CUSTOM", 7)
	})

	t.Run("handler error result defaults exit code to one", func(t *testing.T) {
		cli := New("test")
		cli.Command("fail", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.Error(ErrorOpts{Code: "DEFAULT", Message: "default failure"}), nil
		}})

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"fail"}, ServeOptions{Stdout: &out})
		assertIncurExit(t, err, "DEFAULT", 1)
	})

	t.Run("middleware error result uses custom exit code", func(t *testing.T) {
		cli := New("test", WithMiddleware(func(ctx *Context, next func() error) error {
			ctx.Error(ErrorOpts{Code: "MIDDLEWARE", Message: "blocked", ExitCode: 9})
			return nil
		}))
		cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		}})

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"ping"}, ServeOptions{Stdout: &out})
		assertIncurExit(t, err, "MIDDLEWARE", 9)
	})

	t.Run("thrown incur error keeps custom exit code", func(t *testing.T) {
		cli := New("test")
		cli.Command("fail", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return nil, NewIncurError(IncurErrorOptions{Code: "THROWN", Message: "thrown failure", ExitCode: 11})
		}})

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"fail"}, ServeOptions{Stdout: &out})
		assertIncurExit(t, err, "THROWN", 11)
	})

	t.Run("streaming error result uses custom exit code", func(t *testing.T) {
		cli := New("test")
		cli.Command("stream", &CommandDef{StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
			ch := make(chan any, 2)
			ch <- map[string]any{"step": 1}
			ch <- ctx.Error(ErrorOpts{Code: "STREAM", Message: "stream failed", ExitCode: 13})
			close(ch)
			return ch, nil
		}})

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"stream", "--format", "jsonl"}, ServeOptions{Stdout: &out})
		assertIncurExit(t, err, "STREAM", 13)
	})
}

func assertIncurExit(t *testing.T, err error, code string, exitCode int) {
	t.Helper()
	if err == nil {
		t.Fatalf("ServeWithOptions() error = nil, want %s", code)
	}
	var incurErr *IncurError
	if !errors.As(err, &incurErr) {
		t.Fatalf("error = %T %v, want *IncurError", err, err)
	}
	if incurErr.Code != code || incurErr.ExitCode != exitCode {
		t.Fatalf("error = %#v, want code %q exit %d", incurErr, code, exitCode)
	}
}
