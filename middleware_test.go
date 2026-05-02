package incur

import (
	"reflect"
	"testing"
)

func TestComposeMiddleware_SingleMiddlewareRunsBeforeAndAfter(t *testing.T) {
	ctx := &Context{}
	order := []string{}

	middlewares := []MiddlewareFunc{
		func(ctx *Context, next func() error) error {
			order = append(order, "mw:before")
			if err := next(); err != nil {
				return err
			}
			order = append(order, "mw:after")
			return nil
		},
	}

	chain := ComposeMiddlewareWithContext(ctx, middlewares, func() error {
		order = append(order, "final")
		return nil
	})

	if err := chain(); err != nil {
		t.Fatalf("chain() returned error: %v", err)
	}

	want := []string{"mw:before", "final", "mw:after"}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
}

func TestComposeMiddleware_MultipleMiddlewareOrder(t *testing.T) {
	ctx := &Context{}
	order := []string{}

	middlewares := []MiddlewareFunc{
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
	}

	chain := ComposeMiddlewareWithContext(ctx, middlewares, func() error {
		order = append(order, "final")
		return nil
	})

	if err := chain(); err != nil {
		t.Fatalf("chain() returned error: %v", err)
	}

	want := []string{
		"mw1:before",
		"mw2:before",
		"final",
		"mw2:after",
		"mw1:after",
	}
	if !reflect.DeepEqual(order, want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
}

func TestContext_SetGetPassesDataDownstream(t *testing.T) {
	ctx := &Context{}
	var downstreamAuthed any
	var downstreamRole any

	middlewares := []MiddlewareFunc{
		func(ctx *Context, next func() error) error {
			ctx.Set("authed", true)
			return next()
		},
		func(ctx *Context, next func() error) error {
			downstreamAuthed = ctx.Get("authed")
			ctx.Set("role", "admin")
			return next()
		},
	}

	chain := ComposeMiddlewareWithContext(ctx, middlewares, func() error {
		downstreamRole = ctx.Get("role")
		return nil
	})

	if err := chain(); err != nil {
		t.Fatalf("chain() returned error: %v", err)
	}

	if downstreamAuthed != true {
		t.Fatalf("downstreamAuthed = %#v, want true", downstreamAuthed)
	}
	if downstreamRole != "admin" {
		t.Fatalf("downstreamRole = %#v, want \"admin\"", downstreamRole)
	}
	if got := ctx.Get("missing"); got != nil {
		t.Fatalf("ctx.Get(\"missing\") = %#v, want nil", got)
	}
}

func TestContext_ErrorShortCircuitsChain(t *testing.T) {
	ctx := &Context{}
	order := []string{}
	var shortCircuit *Result

	middlewares := []MiddlewareFunc{
		func(ctx *Context, next func() error) error {
			order = append(order, "mw1:before")
			shortCircuit = ctx.Error(ErrorOpts{
				Code:      "DENIED",
				Message:   "not allowed",
				Retryable: true,
				CTA: &CTABlock{
					Commands:    []any{"login"},
					Description: "Try:",
				},
				ExitCode: 42,
			})
			order = append(order, "mw1:after")
			// Even if called, next() should become a no-op once ctx.Error() is set.
			return next()
		},
		func(ctx *Context, next func() error) error {
			order = append(order, "mw2:before")
			return next()
		},
	}

	chain := ComposeMiddlewareWithContext(ctx, middlewares, func() error {
		order = append(order, "final")
		return nil
	})

	if err := chain(); err != nil {
		t.Fatalf("chain() returned error: %v", err)
	}

	wantOrder := []string{"mw1:before", "mw1:after"}
	if !reflect.DeepEqual(order, wantOrder) {
		t.Fatalf("order = %v, want %v", order, wantOrder)
	}

	if shortCircuit == nil {
		t.Fatal("shortCircuit = nil, want non-nil")
	}
	if shortCircuit.OK {
		t.Fatal("shortCircuit.OK = true, want false")
	}
	if shortCircuit.Error == nil {
		t.Fatal("shortCircuit.Error = nil, want non-nil")
	}
	if shortCircuit.Error.Code != "DENIED" {
		t.Fatalf("shortCircuit.Error.Code = %q, want %q", shortCircuit.Error.Code, "DENIED")
	}
	if shortCircuit.Error.Message != "not allowed" {
		t.Fatalf("shortCircuit.Error.Message = %q, want %q", shortCircuit.Error.Message, "not allowed")
	}
	if !shortCircuit.Error.Retryable {
		t.Fatal("shortCircuit.Error.Retryable = false, want true")
	}
	if shortCircuit.ExitCode != 42 {
		t.Fatalf("shortCircuit.ExitCode = %d, want 42", shortCircuit.ExitCode)
	}
	if shortCircuit.CTA == nil {
		t.Fatal("shortCircuit.CTA = nil, want non-nil")
	}
	if shortCircuit.CTA.Description != "Try:" {
		t.Fatalf("shortCircuit.CTA.Description = %q, want %q", shortCircuit.CTA.Description, "Try:")
	}
	if len(shortCircuit.CTA.Commands) != 1 || shortCircuit.CTA.Commands[0] != "login" {
		t.Fatalf("shortCircuit.CTA.Commands = %#v, want %#v", shortCircuit.CTA.Commands, []any{"login"})
	}
}
