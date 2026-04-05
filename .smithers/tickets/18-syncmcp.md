# 18: MCP Server Registration (SyncMcp)

## Description

Port MCP server registration with AI agents from `src/SyncMcp.ts` to Go.

## Context

Registers the CLI as an MCP server by:
1. Running `add-mcp` CLI tool (via `os/exec`) for supported agents
2. Directly writing to Amp's `settings.json` for Amp support
3. Parsing stdout from `add-mcp` to detect which agents were registered

## Source Reference

- `src/SyncMcp.ts` (133 lines)

## Tasks

1. Create `go/syncmcp.go` with:
   - `func RegisterMCP(name string, opts RegisterOptions) (*RegisterResult, error)`
   - `func RegisterAmp(name, command string) (bool, error)` — direct config write
2. Implement `add-mcp` execution via `os/exec`
3. Parse registration output to extract agent names
4. Write tests in `go/syncmcp_test.go`

## Acceptance Criteria

- Registration calls `add-mcp` with correct arguments
- Amp config is written correctly to `~/.config/amp/settings.json`
- Result includes list of registered agents and the command
