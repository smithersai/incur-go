# 02: Error Types

## Description

Port the error type hierarchy from `src/Errors.ts` to idiomatic Go error types.

## Context

TypeScript incur has four error types:
- `BaseError` — base with `shortMessage`, `details`, `.walk()` for cause chain traversal
- `IncurError` — adds `code`, `hint`, `retryable`, `exitCode`
- `ValidationError` — adds `fieldErrors` array
- `ParseError` — minimal, message-focused

In Go, use `errors.Is()` / `errors.As()` for cause chain traversal instead of `.walk()`. Implement the `error` interface on each type. Use `errors.Unwrap()` for cause chains.

## Source Reference

- `src/Errors.ts` — all four types (145 lines)

## Tasks

1. Create `go/errors.go` with:
   - `IncurError` struct: `Code`, `Message`, `Hint`, `Retryable`, `ExitCode`, `Cause`
   - `ValidationError` struct: `Message`, `FieldErrors`, `Cause`
   - `ParseError` struct: `Message`, `Cause`
   - `FieldError` struct: `Path`, `Expected`, `Received`, `Message`
2. Implement `error` interface (`Error() string`) on all types
3. Implement `Unwrap() error` on all types for `errors.Is()` / `errors.As()` support
4. Add `NewIncurError()`, `NewValidationError()`, `NewParseError()` constructors
5. Write table-driven tests in `go/errors_test.go`

## Acceptance Criteria

- All error types implement `error` and `Unwrap`
- `errors.Is()` and `errors.As()` work through cause chains
- Tests cover construction, Error() output, and cause chain traversal
