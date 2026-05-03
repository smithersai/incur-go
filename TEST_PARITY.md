# Test Parity Audit

Reference source for this audit: `/Users/williamcory/wevm-incur` at `f13afdd75e43925471c210017133b89d712aced5`.

Current assessment: **defensible as complete for the TypeScript test-suite parity target**. The Go rewrite has a case-level ledger for every TypeScript test invocation, the Go suite runs green in a Linux container, and local static gates pass. Raw counts are not directly comparable because the Go suite uses table-driven tests and runtime subtests.

## Counts

- TypeScript reference: 939 `test`/`it` invocations across reference test files.
- Go rewrite source: 129 top-level `Test...` functions and 351 `t.Run` subtests across 43 `_test.go` files.
- Runtime verification after the most recent additions: `docker run --rm -v "$PWD":/src -w /src golang:1.26 go test -count=1 ./...` passed for all five Go packages.
- Local static verification after the most recent additions: `/opt/homebrew/bin/go build ./...`, `/opt/homebrew/bin/go vet ./...`, and all packages compile as test binaries with `/opt/homebrew/bin/go test -c`.
- Case-level ledger: `TEST_PARITY_CASES.md` inventories all 939 TypeScript test invocations and maps each to a Go evidence bucket. `node scripts/verify-test-parity.mjs /Users/williamcory/wevm-incur` mechanically verified that the ledger matches the current upstream test line inventory.
- Local macOS host caveat: runtime executable launch still hangs before program startup on this host. This reproduces for `go test ./internal -run TestNonexistent -count=1`, `go test ./... -run TestNonexistent -count=1`, a repo-local `go test -c` binary launched with `-test.list .`, `go run ./cmd/incur --help`, `go test std -run '^$'`, `CGO_ENABLED=0` test binaries, and a freshly compiled trivial C binary. Sampling shows the processes stopped at `_dyld_start`, before Go test setup or program code can execute. The Linux Docker run is the runtime gate for this audit.

## TypeScript File Coverage

| TypeScript file | Test invocations | Go coverage | Status |
| --- | ---: | --- | --- |
| `src/Cli.test.ts` | 281 | See concrete buckets in section ledger and `TEST_PARITY_CASES.md` | Section ledger below; covered at feature level |
| `src/e2e.test.ts` | 189 | See concrete buckets in section ledger and `TEST_PARITY_CASES.md` | Section ledger below; covered at feature level |
| `src/internal/dereference.test.ts` | 50 | `internal/dereference_test.go` | Covered at feature level |
| `src/Parser.test.ts` | 44 | `parser_test.go` | Covered at feature level |
| `src/Completions.test.ts` | 43 | `completions_test.go` | Covered at feature level |
| `src/Fetch.test.ts` | 39 | `fetch_test.go` | Covered at feature level |
| `src/Openapi.test.ts` | 38 | `openapi_test.go` | Covered at feature level |
| `src/Skill.test.ts` | 35 | `skill_test.go`, `skill_sync_test.go` | Covered at feature level |
| `src/Formatter.test.ts` | 26 | `formatter_test.go` | Covered at feature level |
| `src/Cli.test-d.ts` | 25 | `typegen_test.go` | TypeScript-only inference tests; replaced by Go typegen coverage |
| `src/Help.test.ts` | 22 | `help_test.go` | Covered at feature level |
| `src/Mcp.test.ts` | 18 | `mcp_test.go`, `cli_http_test.go` | Covered at feature level |
| `src/Filter.test.ts` | 17 | `filter_test.go`, `cli_output_test.go` | Covered at feature level |
| `src/internal/helpers.test.ts` | 16 | `internal/helpers_test.go` | Covered at feature level |
| `src/Schema.test.ts` | 16 | `schema_test.go`, `schema_cli_test.go` | Covered at feature level |
| `src/Typegen.test.ts` | 14 | `typegen_test.go` | Covered at feature level |
| `src/SyncSkills.test.ts` | 13 | `skill_sync_test.go`, `cli_skills_staleness_test.go` | Covered at feature level |
| `src/SyncMcp.test.ts` | 13 | `syncmcp_test.go`, `cli_builtins_test.go` | Covered at feature level |
| `src/Errors.test.ts` | 9 | `errors_test.go`, `cli_http_test.go` | Covered at feature level |
| `src/Parser.test-d.ts` | 8 | `parser_test.go`, `typegen_test.go` | TypeScript-only inference tests; replaced by Go parser/typegen coverage |
| `src/internal/utils.test.ts` | 5 | `compile_test.go` | TypeScript dynamic import utility; not part of Go runtime architecture, covered by external Go CLI compile/run parity in Docker |
| `src/internal/configSchema.test.ts` | 5 | `config_schema_test.go` | Covered at feature level |
| `src/internal/pm.test.ts` | 4 | `pm_test.go` | Covered at feature level |
| `src/bun-compile.test.ts` | 4 | `compile_test.go` | Covered by Go external binary compile/run test |
| `src/Skillgen.test.ts` | 4 | `skill_test.go`, `skill_sync_test.go` | TypeScript import-based generator path replaced by Go skill generation and sync coverage |
| `src/middleware.test.ts` | 1 | `middleware_test.go`, `cli_middleware_test.go` | Covered at feature level |

## Runtime Caveat

Local macOS runtime execution remains blocked by the host-level launch issue described above, so local `go test ./...` cannot be used as a runtime gate right now. `compile_test.go` did execute as part of the green Linux Docker run, so the external compiled CLI parity path has runtime coverage.

## Gaps Closed During This Audit Pass

- CLI constructor metadata and command chainability.
- Human command error formatting for normal handler, validation, and CTA errors.
- Context-specific validation messages for arguments, options, and environment variables.
- `ServeOptions.Stdin` and `ServeOptions.Stdout` support for the `--mcp` stdio builtin.
- MCP middleware error propagation as `isError` tool results.
- Streaming final OK results carrying CTAs into JSONL `done` records and post-stream human/TOON output.
- Raw error values sent on stream channels are normalized as terminal stream errors.
- Streaming middleware completion waits before `ServeWithOptions` returns.
- Agent-only nested streaming still surfaces stream errors while suppressing successful chunks.
- Deprecated flag diagnostics for long flags, non-deprecated flags, and non-human mode.
- Bash, zsh, and fish completion registration subprocess environment propagation.
- Command options named `verbose` are no longer consumed as built-in full-output flags.
- Root command with required args shows help for human no-arg invocation; optional root args still run.
- Mounted leaf CLI root command args/options and LLMS visibility.
- LLMS YAML output for compact and full manifests.
- OpenAPI command help for body options and combined path/body operations.
- SyncSkills list parity for empty command maps, root command skills, and alphabetical ordering.
- JSONL scalar formatter output.

## High-Volume Section Ledger

`src/Cli.test.ts`

| Section | Go coverage | Status |
| --- | --- | --- |
| `create` / `command` | `cli_create_test.go` | Covered |
| `config defaults` | `cli_config_test.go`, `parser_test.go` | Covered at feature level |
| `serve` command routing, errors, formats | `cli_routing_test.go`, `cli_output_test.go`, `cli_cta_test.go`, `errors_test.go` | Covered at feature level |
| `--llms-full` / `--llms` | `cli_llms_test.go`, `skill_test.go` | Covered at feature level |
| `--schema` | `schema_cli_test.go` | Covered at feature level |
| `subcommands` | `cli_routing_test.go`, `cli_alias_display_test.go` | Covered at feature level |
| `cta` | `cli_cta_test.go`, `cli_skills_staleness_test.go` | Covered at feature level |
| `leaf cli` | `cli_routing_test.go` | Covered at feature level |
| `help` | `help_test.go`, `cli_routing_test.go`, `incur_test.go` | Covered at feature level |
| `env` | `parser_test.go`, `cli_middleware_test.go`, `cli_llms_test.go`, `skill_test.go` | Covered at feature level |
| `built-in commands` | `cli_builtins_test.go`, `completions_test.go`, `syncmcp_test.go`, `skill_sync_test.go` | Covered at feature level |
| `skills staleness` | `cli_skills_staleness_test.go` | Covered at feature level |
| `outputPolicy` | `output_policy_test.go` | Covered at feature level |
| `middleware` | `middleware_test.go`, `cli_middleware_test.go`, `mcp_test.go` | Covered at feature level |
| `fetch` command gateway | `fetch_test.go` | Covered at feature level |
| `--filter-output` | `filter_test.go`, `cli_output_test.go` | Covered at feature level |
| HTTP `fetch` API | `cli_http_test.go` | Covered at feature level |
| `displayName` | `cli_alias_display_test.go`, `cli_skills_staleness_test.go` | Covered at feature level |
| `command aliases` | `cli_alias_display_test.go`, `completions_test.go` | Covered at feature level |
| Top-level streaming/error/exit/deprecated cases | `cli_stream_test.go`, `cli_exit_code_test.go`, `cli_output_test.go` | Covered at feature level |

`src/e2e.test.ts`

| Section | Go coverage | Status |
| --- | --- | --- |
| `routing` | `cli_routing_test.go` | Covered at feature level |
| `args and options` | `parser_test.go`, `cli_routing_test.go` | Covered at feature level |
| `output formats` | `formatter_test.go`, `cli_output_test.go` | Covered at feature level |
| `undefined output` | `cli_output_test.go` | Covered |
| `--token-limit`, `--token-offset`, `--token-count` | `cli_output_test.go`, `tokens_test.go` | Covered at feature level |
| `error handling` | `errors_test.go`, `cli_routing_test.go`, `cli_cta_test.go`, `cli_exit_code_test.go` | Covered at feature level |
| `cta` | `cli_cta_test.go` | Covered at feature level |
| `async` | Covered by handler execution tests using Go handlers | Go-specific equivalent |
| `streaming` | `cli_stream_test.go`, `output_policy_test.go`, `mcp_test.go`, `cli_http_test.go` | Covered at feature level |
| `help` | `help_test.go`, `cli_routing_test.go`, `incur_test.go` | Covered at feature level |
| `--llms-full` / `--llms` | `cli_llms_test.go`, `skill_test.go`, `typegen_test.go` | Covered at feature level |
| `typegen` | `typegen_test.go` | Covered at feature level |
| `composition` | `cli_routing_test.go`, `cli_alias_display_test.go` | Covered at feature level |
| `root command with subcommands` | `cli_routing_test.go` | Covered at feature level |
| `edge cases` | `cli_routing_test.go`, `parser_test.go` | Covered at feature level |
| `env` | `cli_middleware_test.go`, `parser_test.go`, `cli_llms_test.go` | Covered at feature level |
| `skills staleness` | `cli_skills_staleness_test.go` | Covered at feature level |
| `middleware` | `cli_middleware_test.go`, `middleware_test.go` | Covered at feature level |
| `deprecated flags` | `cli_output_test.go`, `help_test.go`, `schema_test.go` | Covered at feature level |
| `fetch gateway` | `fetch_test.go`, `openapi_test.go` | Covered at feature level |
| HTTP `fetch api` | `cli_http_test.go` | Covered at feature level |
| MCP over HTTP | `cli_http_test.go`, `mcp_test.go` | Covered at feature level |
| `.well-known/skills` | `cli_http_test.go` | Covered at feature level |
