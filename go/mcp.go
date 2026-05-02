// mcp.go implements the Model Context Protocol server over stdio and HTTP transports.
package incur

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
)

// ToolEntry is an MCP tool backed by an incur command.
type ToolEntry struct {
	// Name is the MCP-safe tool name.
	Name string
	// Command is the full incur command path.
	Command string
	// Description describes the tool.
	Description string
	// InputSchema is the merged args/options JSON Schema.
	InputSchema *JSONSchema
	// OutputSchema describes the result payload.
	OutputSchema *JSONSchema
	// Def is the command definition.
	Def *CommandDef
	// Middlewares are middleware inherited from the command path.
	Middlewares []MiddlewareFunc
}

// MCPOptions configures ServeMCP.
type MCPOptions struct {
	// Cli is the backing CLI.
	Cli *Cli
	// Reader overrides stdin.
	Reader io.Reader
	// Writer overrides stdout.
	Writer io.Writer
}

// CallToolOptions configures CallTool.
type CallToolOptions struct {
	// Params are flat MCP tool arguments.
	Params map[string]any
	// Name is the root CLI name.
	Name string
	// Version is the CLI version.
	Version string
	// Middlewares are inherited middleware.
	Middlewares []MiddlewareFunc
}

// ToolResult is an MCP tool call result.
type ToolResult struct {
	// Content is MCP text content.
	Content []ToolContent `json:"content"`
	// IsError marks failed command calls.
	IsError bool `json:"isError,omitempty"`
}

// ToolContent is an MCP content item.
type ToolContent struct {
	// Type is usually "text".
	Type string `json:"type"`
	// Text is content text.
	Text string `json:"text"`
}

// ServeMCP serves a minimal MCP-compatible JSON-RPC stdio server.
func ServeMCP(name, version string, commands map[string]*CommandEntry, opts MCPOptions) error {
	reader := opts.Reader
	if reader == nil {
		reader = os.Stdin
	}
	writer := opts.Writer
	if writer == nil {
		writer = os.Stdout
	}
	tools := CollectTools(commands, nil)
	toolMap := map[string]ToolEntry{}
	for _, tool := range tools {
		toolMap[tool.Name] = tool
	}

	scanner := bufio.NewScanner(reader)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req struct {
			JSONRPC string          `json:"jsonrpc"`
			ID      any             `json:"id"`
			Method  string          `json:"method"`
			Params  json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			continue
		}
		var result any
		var rpcErr any
		switch req.Method {
		case "initialize":
			result = map[string]any{
				"protocolVersion": "2024-11-05",
				"serverInfo": map[string]any{
					"name":    name,
					"version": version,
				},
				"capabilities": map[string]any{"tools": map[string]any{}},
			}
		case "tools/list":
			list := []map[string]any{}
			for _, tool := range tools {
				list = append(list, map[string]any{
					"name":        tool.Name,
					"description": tool.Description,
					"inputSchema": schemaToMap(tool.InputSchema),
				})
			}
			result = map[string]any{"tools": list}
		case "tools/call":
			var params struct {
				Name      string         `json:"name"`
				Arguments map[string]any `json:"arguments"`
			}
			_ = json.Unmarshal(req.Params, &params)
			tool, ok := toolMap[params.Name]
			if !ok {
				rpcErr = map[string]any{"code": -32602, "message": "unknown tool"}
				break
			}
			call, err := CallTool(&tool, params.Arguments, CallToolOptions{Name: name, Version: version, Middlewares: tool.Middlewares})
			if err != nil {
				rpcErr = map[string]any{"code": -32000, "message": err.Error()}
				break
			}
			result = call
		default:
			rpcErr = map[string]any{"code": -32601, "message": "method not found"}
		}
		resp := map[string]any{"jsonrpc": "2.0", "id": req.ID}
		if rpcErr != nil {
			resp["error"] = rpcErr
		} else {
			resp["result"] = result
		}
		data, _ := json.Marshal(resp)
		_, _ = fmt.Fprintln(writer, string(data))
	}
	return scanner.Err()
}

// CollectTools recursively collects leaf commands as MCP tools.
func CollectTools(commands map[string]*CommandEntry, prefix []string) []ToolEntry {
	return collectToolsWithMiddleware(commands, prefix, nil)
}

func collectToolsWithMiddleware(commands map[string]*CommandEntry, prefix []string, middlewares []MiddlewareFunc) []ToolEntry {
	out := []ToolEntry{}
	for _, name := range canonicalCommandNames(commands) {
		entry := commands[name]
		path := append(append([]string{}, prefix...), name)
		if entry.Def != nil {
			full := strings.Join(path, " ")
			out = append(out, ToolEntry{
				Name:         strings.ReplaceAll(full, " ", "_"),
				Command:      full,
				Description:  entry.Def.Description,
				InputSchema:  mergeInputSchemas(entry.Def.ArgsSchema, entry.Def.OptionsSchema),
				OutputSchema: entry.Def.OutputSchema,
				Def:          entry.Def,
				Middlewares:  append([]MiddlewareFunc{}, middlewares...),
			})
		}
		if entry.Group != nil {
			nextMiddlewares := append(append([]MiddlewareFunc{}, middlewares...), entry.Group.middlewares...)
			out = append(out, collectToolsWithMiddleware(entry.Group.commands, path, nextMiddlewares)...)
		}
	}
	return out
}

// CallTool executes a tool call.
func CallTool(tool *ToolEntry, params map[string]any, opts CallToolOptions) (*ToolResult, error) {
	if tool == nil {
		return nil, fmt.Errorf("nil tool")
	}
	middlewares := append([]MiddlewareFunc{}, opts.Middlewares...)
	if len(middlewares) == 0 {
		middlewares = append(middlewares, tool.Middlewares...)
	}
	result, err := Execute(tool.Def, ExecuteOptions{
		Mode:        ParseModeFlat,
		Params:      params,
		Middlewares: middlewares,
		Agent:       true,
		Command:     tool.Command,
		Name:        opts.Name,
		Version:     opts.Version,
		Format:      string(FormatJSON),
	})
	if err != nil {
		return nil, err
	}
	var value any
	if result != nil && result.Stream != nil {
		chunks := []any{}
		for chunk := range result.Stream {
			chunks = append(chunks, chunk)
		}
		value = chunks
	} else {
		value = resultEnvelope(result, !result.OK)
	}
	text, err := FormatValue(value, FormatJSON)
	if err != nil {
		return nil, err
	}
	return &ToolResult{
		Content: []ToolContent{{Type: "text", Text: text}},
		IsError: !result.OK,
	}, nil
}

func mergeInputSchemas(args *JSONSchema, options *JSONSchema) *JSONSchema {
	schema := &JSONSchema{
		Type:       "object",
		Properties: map[string]*JSONSchema{},
		Required:   []string{},
	}
	if args != nil {
		for _, key := range orderedPropertyKeys(args) {
			schema.Properties[key] = propertySchema(args, key)
		}
		schema.Required = append(schema.Required, args.Required...)
	}
	if options != nil {
		for _, key := range orderedPropertyKeys(options) {
			schema.Properties[key] = propertySchema(options, key)
		}
		schema.Required = append(schema.Required, options.Required...)
	}
	return schema
}
