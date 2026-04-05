# 06: Output Filter DSL

## Description

Port the output filter expression parser and applier from `src/Filter.ts` to Go.

## Context

Filter expressions select subsets of output data. Syntax:
- `name` — select a key
- `users.name` — nested key
- `posts[0,5].title` — array slice then key
- `a,b,c` — multiple paths (comma-separated, but commas inside `[]` are slice bounds)

The parser produces `[]FilterPath` where each path is `[]Segment`. A segment is either `{Key: "name"}` or `{Start: 0, End: 5}`.

The applier recursively traverses data and builds a filtered copy.

## Source Reference

- `src/Filter.ts` (127 lines)

## Tasks

1. Create `go/filter.go` with:
   - `type Segment` — either `KeySegment{Key string}` or `SliceSegment{Start, End int}`
   - `type FilterPath []Segment`
   - `func ParseFilter(expression string) ([]FilterPath, error)`
   - `func ApplyFilter(data any, paths []FilterPath) any`
2. Port the comma-aware tokenizer (track bracket depth)
3. Port the recursive `merge()` function for applying paths to nested data
4. Write tests in `go/filter_test.go`

## Acceptance Criteria

- `ParseFilter("users.name,posts[0,5].title")` produces correct paths
- `ApplyFilter` correctly selects, slices, and nests data
- Single-key scalar selection returns the scalar directly
- Array data maps the filter across elements
