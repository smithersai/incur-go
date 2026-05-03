package incur

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
)

func TestCliMiddlewareEnvAndVarsParity(t *testing.T) {
	t.Run("middleware runs around handler in order", func(t *testing.T) {
		order := []string{}
		cli := New("test",
			WithMiddleware(
				func(ctx *Context, next func() error) error {
					order = append(order, "mw1:before")
					if err := next(); err != nil {
						return err
					}
					order = append(order, "mw1:after")
					return nil
				},
				func(ctx *Context, next func() error) error {
					order = append(order, "mw2:before")
					if err := next(); err != nil {
						return err
					}
					order = append(order, "mw2:after")
					return nil
				},
			),
		)
		cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			order = append(order, "handler")
			return map[string]any{"pong": true}, nil
		}})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"ping"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"pong: true"})
		want := []string{"mw1:before", "mw2:before", "handler", "mw2:after", "mw1:after"}
		if !reflect.DeepEqual(order, want) {
			t.Fatalf("order = %#v, want %#v", order, want)
		}
	})

	t.Run("group middleware only runs for group commands", func(t *testing.T) {
		order := []string{}
		admin := New("admin", WithMiddleware(func(ctx *Context, next func() error) error {
			order = append(order, "admin-mw")
			return next()
		}))
		admin.Command("reset", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"reset": true}, nil
		}})

		cli := New("test", WithMiddleware(func(ctx *Context, next func() error) error {
			order = append(order, "root-mw")
			return next()
		}))
		cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		}})
		cli.Group("admin", admin)

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"admin", "reset"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("group command error = %v", err)
		}
		if !reflect.DeepEqual(order, []string{"root-mw", "admin-mw"}) {
			t.Fatalf("group order = %#v", order)
		}

		order = nil
		out.Reset()
		if err := cli.ServeWithOptions([]string{"ping"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("root command error = %v", err)
		}
		if !reflect.DeepEqual(order, []string{"root-mw"}) {
			t.Fatalf("root order = %#v", order)
		}
	})

	t.Run("vars defaults flow through middleware set to handler", func(t *testing.T) {
		cli := New("test",
			WithVars(&JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"requestId": {Type: "string", Default: "default-id"},
					"user":      {Type: "string", Default: "anon"},
				},
			}),
			WithMiddleware(func(ctx *Context, next func() error) error {
				ctx.Set("user", "alice")
				return next()
			}),
		)
		cli.Command("whoami", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"user": ctx.Get("user"), "requestId": ctx.Vars["requestId"]}, nil
		}})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"whoami"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"user: alice", "requestId: default-id"})
	})

	t.Run("middleware does not run for help", func(t *testing.T) {
		ran := false
		cli := New("test", WithMiddleware(func(ctx *Context, next func() error) error {
			ran = true
			return next()
		}))
		cli.Command("ping", &CommandDef{Description: "Ping", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		}})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"--help"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("root help error = %v", err)
		}
		if err := cli.ServeWithOptions([]string{"ping", "--help"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("command help error = %v", err)
		}
		if ran {
			t.Fatal("middleware ran for help")
		}
	})

	t.Run("middleware does not run for llms or version", func(t *testing.T) {
		ran := false
		cli := New("test", WithVersion("1.0.0"), WithMiddleware(func(ctx *Context, next func() error) error {
			ran = true
			return next()
		}))
		cli.Command("ping", &CommandDef{Description: "Ping", Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		}})

		var out bytes.Buffer
		for _, argv := range [][]string{{"--llms"}, {"--version"}} {
			out.Reset()
			if err := cli.ServeWithOptions(argv, ServeOptions{Stdout: &out}); err != nil {
				t.Fatalf("ServeWithOptions(%v) error = %v", argv, err)
			}
		}
		if ran {
			t.Fatal("middleware ran for built-in output")
		}
	})

	t.Run("middleware receives parsed CLI env", func(t *testing.T) {
		var captured map[string]any
		cli := New("test",
			WithEnv(&JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"API_TOKEN": {Type: "string"},
					"API_URL":   {Type: "string", Default: "https://api.example.com"},
				},
				Required: []string{"API_TOKEN"},
			}),
			WithMiddleware(func(ctx *Context, next func() error) error {
				captured = ctx.Env
				return next()
			}),
		)
		cli.Command("deploy", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"ok": true}, nil
		}})

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"deploy"}, ServeOptions{
			Stdout: &out,
			Env:    map[string]string{"API_TOKEN": "secret-123"},
		})
		if err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		want := map[string]any{"API_TOKEN": "secret-123", "API_URL": "https://api.example.com"}
		if !reflect.DeepEqual(captured, want) {
			t.Fatalf("captured env = %#v, want %#v", captured, want)
		}
	})

	t.Run("command env is parsed and passed to handler", func(t *testing.T) {
		cli := New("test")
		cli.Command("auth", &CommandDef{
			EnvSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"TOKEN": {Type: "string"},
					"PORT":  {Type: "number", Default: 3000},
					"DEBUG": {Type: "boolean", Default: false},
				},
				Required: []string{"TOKEN"},
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return ctx.Env, nil
			},
		})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"auth"}, ServeOptions{
			Stdout: &out,
			Env:    map[string]string{"TOKEN": "secret", "DEBUG": "true"},
		}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"TOKEN: secret", "PORT: 3000", "DEBUG: true"})

		out.Reset()
		err := cli.ServeWithOptions([]string{"auth"}, ServeOptions{Stdout: &out, Env: map[string]string{}})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want command env validation error")
		}
		assertOutputContainsAll(t, out.String(), []string{"VALIDATION_ERROR", "TOKEN"})
	})

	t.Run("command env help and human validation match env-specific messages", func(t *testing.T) {
		cli := New("test")
		cli.Command("deploy", &CommandDef{
			EnvSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"API_TOKEN": {Type: "string", Description: "Auth token"},
					"API_URL":   {Type: "string", Description: "API URL", Default: "https://api.example.com"},
				},
				Required: []string{"API_TOKEN"},
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"ok": true}, nil
			},
		})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"deploy", "--help"}, ServeOptions{
			Stdout: &out,
			Env:    map[string]string{"API_TOKEN": "secret-123"},
		}); err != nil {
			t.Fatalf("ServeWithOptions(help) error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{
			"Environment Variables:",
			"API_TOKEN",
			"Auth token (set: ****-123)",
			"API_URL",
			"API URL (default: https://api.example.com)",
		})

		t.Setenv("API_TOKEN", "process-secret")
		out.Reset()
		if err := cli.ServeWithOptions([]string{"deploy", "--help"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions(process env help) error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"Auth token (set: ****cret)"})

		human := true
		out.Reset()
		err := cli.ServeWithOptions([]string{"deploy"}, ServeOptions{Stdout: &out, Env: map[string]string{}, Human: &human})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want env validation error")
		}
		assertOutputContainsAll(t, out.String(), []string{"Error: missing required environment variable API_TOKEN"})
	})

	t.Run("CLI env validation stops before middleware", func(t *testing.T) {
		ran := false
		cli := New("test",
			WithEnv(&JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"API_TOKEN": {Type: "string"}},
				Required:   []string{"API_TOKEN"},
			}),
			WithMiddleware(func(ctx *Context, next func() error) error {
				ran = true
				return next()
			}),
		)
		cli.Command("deploy", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"ok": true}, nil
		}})

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"deploy"}, ServeOptions{Stdout: &out, Env: map[string]string{}})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want env validation error")
		}
		if ran {
			t.Fatal("middleware ran after CLI env validation failed")
		}
		assertOutputContainsAll(t, out.String(), []string{"VALIDATION_ERROR", "missing required environment variable API_TOKEN"})
	})

	t.Run("CLI env validation runs without middleware", func(t *testing.T) {
		cli := New("test", WithEnv(&JSONSchema{
			Type:       "object",
			Properties: map[string]*JSONSchema{"API_TOKEN": {Type: "string"}},
			Required:   []string{"API_TOKEN"},
		}))
		cli.Command("deploy", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"ok": true}, nil
		}})

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"deploy"}, ServeOptions{Stdout: &out, Env: map[string]string{}})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want env validation error")
		}
		assertOutputContainsAll(t, out.String(), []string{"VALIDATION_ERROR", "missing required environment variable API_TOKEN"})
	})

	t.Run("per-command middleware receives parsed CLI env", func(t *testing.T) {
		var captured map[string]any
		cli := New("test", WithEnv(&JSONSchema{
			Type:       "object",
			Properties: map[string]*JSONSchema{"API_TOKEN": {Type: "string"}},
			Required:   []string{"API_TOKEN"},
		}))
		cli.Command("deploy", &CommandDef{
			Middleware: []MiddlewareFunc{func(ctx *Context, next func() error) error {
				captured = ctx.Env
				return next()
			}},
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"ok": true}, nil
			},
		})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"deploy"}, ServeOptions{
			Stdout: &out,
			Env:    map[string]string{"API_TOKEN": "from-cmd-mw"},
		}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		want := map[string]any{"API_TOKEN": "from-cmd-mw"}
		if !reflect.DeepEqual(captured, want) {
			t.Fatalf("captured env = %#v, want %#v", captured, want)
		}
	})

	t.Run("middleware context exposes command agent and format metadata", func(t *testing.T) {
		var captured *Context
		var runCaptured *CommandContext
		human := true
		cli := New("test", WithMiddleware(func(ctx *Context, next func() error) error {
			copied := *ctx
			captured = &copied
			return next()
		}))
		cli.Command("deploy", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			copied := *ctx
			runCaptured = &copied
			return map[string]any{"ok": true}, nil
		}})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"deploy", "--format", "json"}, ServeOptions{
			Stdout: &out,
			Human:  &human,
		}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		if captured == nil {
			t.Fatal("middleware did not run")
		}
		if captured.Agent || captured.Command != "deploy" || captured.Format != "json" || !captured.FormatExplicit {
			t.Fatalf("captured context = %#v", captured)
		}
		if runCaptured == nil {
			t.Fatal("handler did not run")
		}
		if runCaptured.Format != "json" || !runCaptured.FormatExplicit {
			t.Fatalf("run context = %#v", runCaptured)
		}
	})

	t.Run("middleware short circuit prevents handler", func(t *testing.T) {
		ran := false
		cli := New("test", WithMiddleware(func(ctx *Context, next func() error) error {
			return nil
		}))
		cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			ran = true
			return map[string]any{"pong": true}, nil
		}})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"ping"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		if ran || out.String() != "" {
			t.Fatalf("ran=%v output=%q, want short-circuited empty output", ran, out.String())
		}
	})

	t.Run("middleware returned errors become command errors", func(t *testing.T) {
		cli := New("test", WithMiddleware(func(ctx *Context, next func() error) error {
			return NewIncurError(IncurErrorOptions{Code: "MW_FAIL", Message: "middleware failed"})
		}))
		cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		}})

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"ping"}, ServeOptions{Stdout: &out})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want middleware error")
		}
		assertOutputContainsAll(t, out.String(), []string{"MW_FAIL", "middleware failed"})
	})

	t.Run("middleware errors after next become command errors", func(t *testing.T) {
		cli := New("test", WithMiddleware(func(ctx *Context, next func() error) error {
			if err := next(); err != nil {
				return err
			}
			return errors.New("after-error")
		}))
		cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		}})

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"ping"}, ServeOptions{Stdout: &out})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want middleware error")
		}
		assertOutputContainsAll(t, out.String(), []string{"after-error"})
	})

	t.Run("per-command middleware error prevents handler", func(t *testing.T) {
		ran := false
		cli := New("test")
		cli.Command("guarded", &CommandDef{
			Middleware: []MiddlewareFunc{func(ctx *Context, next func() error) error {
				return errors.New("blocked")
			}},
			Handler: func(ctx *CommandContext) (any, error) {
				ran = true
				return map[string]any{"ok": true}, nil
			},
		})

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"guarded"}, ServeOptions{Stdout: &out})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want middleware error")
		}
		if ran {
			t.Fatal("handler ran after per-command middleware error")
		}
		assertOutputContainsAll(t, out.String(), []string{"blocked"})
	})

	t.Run("middleware ctx error short circuits with CTA", func(t *testing.T) {
		ran := false
		cli := New("test", WithMiddleware(func(ctx *Context, next func() error) error {
			ctx.Error(ErrorOpts{
				Code:    "AUTH",
				Message: "Not authenticated",
				CTA: &CTABlock{
					Description: "Log in:",
					Commands:    []any{map[string]any{"command": "auth login", "description": "Log in"}},
				},
			})
			return nil
		}))
		cli.Command("deploy", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			ran = true
			return map[string]any{"ok": true}, nil
		}})

		var out bytes.Buffer
		err := cli.ServeWithOptions([]string{"deploy"}, ServeOptions{Stdout: &out})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want auth error")
		}
		if ran {
			t.Fatal("handler ran after middleware ctx error")
		}
		assertOutputContainsAll(t, out.String(), []string{"AUTH", "Not authenticated", "Log in:"})
	})

	t.Run("per-command middleware composes after root and group middleware", func(t *testing.T) {
		order := []string{}
		cli := New("test", WithMiddleware(func(ctx *Context, next func() error) error {
			order = append(order, "root:before")
			if err := next(); err != nil {
				return err
			}
			order = append(order, "root:after")
			return nil
		}))
		admin := New("admin", WithMiddleware(func(ctx *Context, next func() error) error {
			order = append(order, "group:before")
			if err := next(); err != nil {
				return err
			}
			order = append(order, "group:after")
			return nil
		}))
		admin.Command("status", &CommandDef{
			Middleware: []MiddlewareFunc{func(ctx *Context, next func() error) error {
				order = append(order, "command:before")
				if err := next(); err != nil {
					return err
				}
				order = append(order, "command:after")
				return nil
			}},
			Handler: func(ctx *CommandContext) (any, error) {
				order = append(order, "handler")
				return map[string]any{"ok": true}, nil
			},
		})
		cli.Group("admin", admin)

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"admin", "status"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		want := []string{"root:before", "group:before", "command:before", "handler", "command:after", "group:after", "root:after"}
		if !reflect.DeepEqual(order, want) {
			t.Fatalf("order = %#v, want %#v", order, want)
		}
	})

	t.Run("middleware wraps streaming handlers", func(t *testing.T) {
		order := []string{}
		cli := New("test", WithMiddleware(func(ctx *Context, next func() error) error {
			order = append(order, "before")
			if err := next(); err != nil {
				return err
			}
			order = append(order, "after")
			return nil
		}))
		cli.Command("stream", &CommandDef{StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
			order = append(order, "handler")
			ch := make(chan any, 2)
			order = append(order, "chunk1")
			ch <- map[string]any{"n": 1}
			order = append(order, "chunk2")
			ch <- map[string]any{"n": 2}
			close(ch)
			return ch, nil
		}})

		var out bytes.Buffer
		if err := cli.ServeWithOptions([]string{"stream"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		assertOutputContainsAll(t, out.String(), []string{"n: 1", "n: 2"})
		want := []string{"before", "handler", "chunk1", "chunk2", "after"}
		if !reflect.DeepEqual(order, want) {
			t.Fatalf("order = %#v, want %#v", order, want)
		}
	})
}
