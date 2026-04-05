# 23: Integration Tests and Example CLI

## Description

Create an integration test suite and example CLI that exercises the full incur-go library.

## Context

The TypeScript codebase has extensive e2e tests (`src/e2e.test.ts`) that compile a test CLI and run it as a subprocess, checking stdout output. Port the same approach to Go.

Also create an example CLI (like the npm example in `examples/npm/`) that demonstrates all features.

## Tasks

1. Create `go/example_test.go` with an in-process test CLI that registers commands and calls Serve()
2. Create `go/testdata/` with golden files for snapshot testing
3. Test scenarios:
   - Basic command execution
   - Positional args and named options
   - `--help` output
   - `--version` output
   - `--format json`, `--format yaml`, `--format toon`
   - `--json` shorthand
   - `--filter-output` with various expressions
   - Error handling (unknown command, missing args, validation errors)
   - Middleware execution order
   - Streaming output
   - Config file loading
   - Shell completions
   - `--llms` and `--llms-full` output
   - `--schema` output
   - `--token-limit` and `--token-count`
   - Command groups and nested commands
   - Sub-CLI mounting
4. Create `go/examples/` with a sample CLI

## Acceptance Criteria

- All test scenarios pass
- Golden file snapshots match expected output
- Example CLI compiles and runs
- Coverage of all major code paths
