package incur

import (
	"reflect"
	"testing"
)

func TestExecute_ParseModesAndMiddleware(t *testing.T) {
	cmd := &CommandDef{
		ArgsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"name": {Type: "string"},
			},
			Required: []string{"name"},
		},
		OptionsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"count": {Type: "integer"},
			},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{
				"name":  ctx.Args["name"],
				"count": ctx.Options["count"],
				"mw":    ctx.Get("mw"),
			}, nil
		},
	}
	mw := func(ctx *Context, next func() error) error {
		ctx.Set("mw", "ok")
		return next()
	}

	result, err := Execute(cmd, ExecuteOptions{
		Mode:        ParseModeArgv,
		Argv:        []string{"alice", "--count", "3"},
		Middlewares: []MiddlewareFunc{mw},
	})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !result.OK {
		t.Fatalf("Execute() OK = false: %#v", result.Error)
	}
	want := map[string]any{"name": "alice", "count": 3, "mw": "ok"}
	if !reflect.DeepEqual(result.Data, want) {
		t.Fatalf("result.Data = %#v, want %#v", result.Data, want)
	}

	result, err = Execute(cmd, ExecuteOptions{
		Mode:    ParseModeFlat,
		Params:  map[string]any{"name": "bob", "count": "4"},
		Command: "hello",
	})
	if err != nil {
		t.Fatalf("Execute(flat) error = %v", err)
	}
	got := result.Data.(map[string]any)
	if got["name"] != "bob" || got["count"] != 4 {
		t.Fatalf("flat result = %#v", got)
	}
}

func TestExecute_ValidationErrorBecomesResult(t *testing.T) {
	result, err := Execute(&CommandDef{
		ArgsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"name": {Type: "string"},
			},
			Required: []string{"name"},
		},
		Handler: func(ctx *CommandContext) (any, error) { return nil, nil },
	}, ExecuteOptions{Mode: ParseModeArgv})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if result.OK || result.Error == nil || result.Error.Code != "VALIDATION_ERROR" {
		t.Fatalf("result = %#v, want validation error result", result)
	}
}

func TestExecute_StreamMiddlewareAfterRunsAfterDrain(t *testing.T) {
	after := make(chan struct{})
	cmd := &CommandDef{
		StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
			ch := make(chan any, 1)
			ch <- map[string]any{"n": 1}
			close(ch)
			return ch, nil
		},
	}
	mw := func(ctx *Context, next func() error) error {
		if err := next(); err != nil {
			return err
		}
		close(after)
		return nil
	}
	result, err := Execute(cmd, ExecuteOptions{Middlewares: []MiddlewareFunc{mw}})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	for range result.Stream {
	}
	<-after
}
