# 14: MCP Server

## Description

Port the MCP (Model Context Protocol) server from `src/Mcp.ts` to Go using the `mcp-go` library.

## Context

The MCP server exposes CLI commands as MCP tools over stdio transport. Each command becomes a tool with its merged args+options schema as the input schema, and optional output schema.

Key functions:
- `serve()` — starts stdio MCP server, registers all commands as tools
- `callTool()` — executes a tool call: parse params, run middleware, execute command, format result
- `collectTools()` — recursively collects leaf commands from the command tree as tool entries

Streaming commands send progress notifications per chunk, then return buffered result.

## Source Reference

- `src/Mcp.ts` (211 lines)

## Dependencies

- `github.com/mark3labs/mcp-go`
- Ticket #09 (command execution), #07 (schema)

## Tasks

1. Create `go/mcp.go` with:
   - `type ToolEntry struct` — Name, Description, InputSchema, OutputSchema, Command, Middlewares
   - `func ServeMCP(name, version string, commands map[string]*CommandEntry, opts MCPOptions) error`
   - `func CollectTools(commands map[string]*CommandEntry, prefix []string) []ToolEntry`
   - `func CallTool(tool *ToolEntry, params map[string]any, opts CallToolOptions) (*ToolResult, error)`
2. Integrate with `mcp-go` library's `Server` type
3. Handle streaming: buffer chunks, send progress notifications, return aggregated result
4. Write tests in `go/mcp_test.go`

## Acceptance Criteria

- MCP server starts over stdio and registers all commands as tools
- Tool calls parse flat params, split into args/options, execute command
- Streaming commands send progress notifications
- Error results set `isError: true`
