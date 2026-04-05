# 13: HTTP / Fetch Handler

## Description

Port the HTTP handler from `src/Fetch.ts` and the `fetch()` method on Cli from `src/Cli.ts` to Go using `net/http`.

## Context

Two layers:
1. **Fetch utilities** (`Fetch.ts`): Parse curl-style argv into structured fetch input, build `Request` objects, parse responses, handle NDJSON streaming
2. **CLI fetch handler** (`Cli.ts` `fetchImpl`): Mount the command tree as an HTTP handler where URL paths map to commands, query params/body map to options, and responses are JSON

In Go, this becomes an `http.Handler` that the user can mount on any router.

## Source Reference

- `src/Fetch.ts` (170 lines) — parseArgv, buildRequest, parseResponse, parseStreamingResponse
- `src/Cli.ts` `fetchImpl()` — HTTP request → command resolution → execute → JSON response

## Dependencies

- Ticket #09 (command execution)

## Tasks

1. Create `go/fetch.go` with:
   - `type FetchInput struct` — Path, Method, Headers, Body, Query
   - `type FetchOutput struct` — Data, Headers, OK, Status
   - `func ParseArgv(argv []string) *FetchInput` — curl-style flag parsing
   - `func BuildRequest(input *FetchInput) (*http.Request, error)`
   - `func ParseResponse(resp *http.Response) (*FetchOutput, error)`
   - `func ParseStreamingResponse(resp *http.Response) (<-chan any, error)` — NDJSON via bufio.Scanner
   - `func (c *Cli) Handler() http.Handler` — returns an http.Handler for the command tree
   - `func (c *Cli) Fetch(req *http.Request) *http.Response` — or integrate as Handler
2. Implement HTTP routing: path segments → command resolution, query → options, body → options
3. Implement MCP-over-HTTP detection (check path/headers for MCP protocol)
4. Write tests in `go/fetch_test.go`

## Acceptance Criteria

- `ParseArgv` handles `--method`, `--body`/`--data`, `--header`, positionals as path segments
- `Handler()` routes HTTP requests to the correct command
- JSON responses include `ok`, `data`, `error` fields
- NDJSON streaming works via channel
