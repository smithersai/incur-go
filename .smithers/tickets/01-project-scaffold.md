# 01: Go Module Scaffold and Project Structure

## Description

Create the Go module at `go/` with the correct directory layout, `go.mod`, and initial dependencies. This is the foundation every other ticket builds on.

## Context

The TypeScript incur is a single-package project. The Go port should be a single Go module (`github.com/wevm/incur-go`) with flat package layout plus an `internal/` package for private helpers and a `cmd/incur/` for the codegen CLI binary.

Reference: `PROMPT.md` section "Package Structure"

## Tasks

1. Create `go/` directory with `go.mod` for `github.com/wevm/incur-go`
2. Add initial `go get` dependencies:
   - `github.com/toon-format/toon-go`
   - `github.com/mark3labs/mcp-go`
   - `github.com/getkin/kin-openapi`
   - `github.com/pkoukk/tiktoken-go`
   - `gopkg.in/yaml.v3`
   - `golang.org/x/term`
3. Create stub files for each planned source file (just package declarations):
   - `incur.go`, `command.go`, `parser.go`, `middleware.go`, `formatter.go`
   - `filter.go`, `help.go`, `completions.go`, `mcp.go`, `fetch.go`
   - `openapi.go`, `skill.go`, `schema.go`, `errors.go`
   - `agents.go`, `syncmcp.go`, `syncskills.go`
   - `internal/helpers.go`
   - `cmd/incur/main.go`
4. Add a `Makefile` with `build`, `test`, `generate`, and `lint` targets
5. Add a basic `README.md` in `go/` pointing back to the main README

## Acceptance Criteria

- `cd go && go build ./...` succeeds
- `cd go && go test ./...` runs (with zero tests is fine)
- All stub files exist with correct package declarations
- `go.mod` has all listed dependencies
