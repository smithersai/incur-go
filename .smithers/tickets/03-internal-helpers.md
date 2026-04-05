# 03: Internal Helpers

## Description

Port the internal helper functions from `src/internal/helpers.ts` to Go.

## Context

These are small utility functions used across the codebase:
- `isRecord(value)` — check if value is a plain object (in Go: check if value is `map[string]any`)
- `toKebab(value)` — convert camelCase to kebab-case
- `levenshtein(a, b)` — compute edit distance between two strings
- `suggest(input, candidates)` — find closest match from candidates using prefix, contains, and fuzzy matching with tiered scoring

## Source Reference

- `src/internal/helpers.ts` (60 lines)

## Tasks

1. Create `go/internal/helpers.go` with:
   - `ToKebab(s string) string`
   - `Levenshtein(a, b string) int`
   - `Suggest(input string, candidates []string) string` (returns empty string if no match)
2. Write table-driven tests in `go/internal/helpers_test.go`
3. Port the tiered scoring logic exactly: prefix match (best) → contains match → fuzzy match within threshold

## Acceptance Criteria

- `ToKebab("fooBar")` → `"foo-bar"`
- `Levenshtein("kitten", "sitting")` → `3`
- `Suggest("lis", ["list", "get", "delete"])` → `"list"`
- All edge cases from the TS tests ported
