# 08: Middleware System

## Description

Port the middleware system from `src/middleware.ts` and the middleware composition in `src/internal/command.ts` to idiomatic Go.

## Context

TypeScript middleware signature: `(context, next) => Promise<void>`
Go middleware signature: `func(ctx *Context, next func() error) error`

The context carries: `Agent` (bool), `Command` (string), `DisplayName`, `Env` (map), `Format`, `FormatExplicit`, `Name`, `Version`, and typed `Vars` (set by upstream middleware via `ctx.Set()`).

Middleware is composed via `reduceRight` — wrapping each handler around the next. The Go equivalent builds the chain by iterating middleware in reverse and wrapping.

For streaming commands, middleware "after" phase runs after the output channel closes (handled via goroutine coordination).

## Source Reference

- `src/middleware.ts` (69 lines) — types and factory
- `src/internal/command.ts` lines 170-228 — middleware composition and streaming coordination

## Tasks

1. Create `go/middleware.go` with:
   - `type Context struct` — Agent, Command, DisplayName, Env, Format, FormatExplicit, Name, Version, vars (unexported map + Set/Get methods)
   - `type MiddlewareFunc func(ctx *Context, next func() error) error`
   - `func ComposeMiddleware(middlewares []MiddlewareFunc, final func() error) func() error`
   - `func (ctx *Context) Set(key string, value any)`
   - `func (ctx *Context) Get(key string) any`
   - `func (ctx *Context) Error(opts ErrorOpts) *Result` — helper for returning error results from middleware
2. Implement chain composition: iterate in reverse, each wrapping the next
3. Write tests in `go/middleware_test.go`:
   - Single middleware runs before and after
   - Multiple middleware run in correct order
   - `ctx.Set()` / `ctx.Get()` passes data downstream
   - `ctx.Error()` short-circuits the chain

## Acceptance Criteria

- Middleware chain runs in correct order (first registered = outermost)
- `next()` proceeds to inner middleware / command
- Context vars are accessible downstream
- Error short-circuit works
