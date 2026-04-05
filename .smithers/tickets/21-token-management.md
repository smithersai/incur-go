# 21: Token Counting and Pagination

## Description

Port token counting, limiting, and pagination from the TypeScript codebase to Go.

## Context

incur uses `tokenx` for LLM token counting to support `--token-limit`, `--token-offset`, and `--token-count` flags. These allow agents to paginate large outputs.

In Go, use `tiktoken-go` for token estimation.

## Source Reference

- Token-related code in `src/Cli.ts` serveImpl: `estimateTokenCount()`, `sliceByTokens()`
- `tokenx` npm package

## Dependencies

- `github.com/pkoukk/tiktoken-go`

## Tasks

1. Add token functions in `go/incur.go` or a dedicated `go/tokens.go`:
   - `func EstimateTokenCount(text string) int`
   - `func SliceByTokens(text string, offset, limit int) string`
2. Integrate with `--token-limit`, `--token-offset`, `--token-count` flag handling in `Serve()`
3. Write tests in `go/tokens_test.go`

## Acceptance Criteria

- Token count estimation works for typical CLI output
- Slicing by token offset/limit produces correct substrings
- `--token-count` prints the count instead of the output
- `--token-limit` and `--token-offset` paginate correctly
