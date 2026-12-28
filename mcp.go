// mcp.go implements the Model Context Protocol server over stdio and HTTP transports.
package incur

import (
	"bufio"
	"bytes"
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
	// EnvSchema is the CLI-level environment schema.
	EnvSchema *JSONSchema
	// VarsSchema is the CLI-level vars schema.
	VarsSchema *JSONSchema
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

type progressFunc func(progress int, chunk any) error

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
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
	server := mcpServer{name: name, version: version, commands: commands, cli: opts.Cli}
	encoder := json.NewEncoder(writer)
	scanner := bufio.NewScanner(reader)
	scanner.Buffer(make([]byte, 0, 64*1024), 10*1024*1024)
	for scanner.Scan() {
		line := bytes.TrimSpace(scanner.Bytes())
		if len(line) == 0 {
			continue
		}
		req, resp := decodeRPCRequest(line)
		if resp == nil {
			resp = server.dispatch(req, encoder)
		}
		if resp != nil {
			if err := encoder.Encode(resp); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}

func rpcErrorResponse(id any, code int, message string) map[string]any {
	return map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"error":   map[string]any{"code": code, "message": message},
	}
}

// Decode exactly one request. Keep numeric IDs intact when echoing them.
func decodeRPCRequest(data []byte) (rpcRequest, map[string]any) {
	var req rpcRequest
	if !json.Valid(data) {
		return req, rpcErrorResponse(nil, -32700, "parse error")
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	err := decoder.Decode(&req)
	switch req.ID.(type) {
	case nil, string, json.Number:
	default:
		return req, rpcErrorResponse(nil, -32600, "invalid request")
	}
	if err != nil || req.JSONRPC != "2.0" || req.Method == "" {
		return req, rpcErrorResponse(req.ID, -32600, "invalid request")
	}
	return req, nil
}

type mcpServer struct {
	name, version string
	commands      map[string]*CommandEntry
	cli           *Cli
	registry      *toolRegistry
}

func (s *mcpServer) tools() *toolRegistry {
	if s.registry == nil {
		commands := s.commands
		var middlewares []MiddlewareFunc
		if s.cli != nil {
			commands, middlewares = s.cli.commands, s.cli.middlewares
		}
		s.registry = newToolRegistry(commands, nil, middlewares)
	}
	return s.registry
}

func (s *mcpServer) dispatch(req rpcRequest, notifications *json.Encoder) map[string]any {
	if req.ID == nil || strings.HasPrefix(req.Method, "notifications/") {
		return nil
	}

	resp := map[string]any{"jsonrpc": "2.0", "id": req.ID}
	switch req.Method {
	case "initialize":
		resp["result"] = map[string]any{
			"protocolVersion": "2024-11-05",
			"serverInfo":      map[string]any{"name": s.name, "version": s.version},
			"capabilities":    map[string]any{"tools": map[string]any{}},
		}
	case "tools/list":
		items := []map[string]any{}
		for _, tool := range s.tools().entries {
			items = append(items, map[string]any{
				"name":        tool.Name,
				"description": tool.Description,
				"inputSchema": schemaToMap(tool.InputSchema),
			})
		}
		resp["result"] = map[string]any{"tools": items}
	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
			Meta      struct {
				ProgressToken any `json:"progressToken"`
			} `json:"_meta"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil || params.Name == "" {
			return rpcErrorResponse(req.ID, -32602, "invalid tool parameters")
		}
		var arguments map[string]any
		if params.Arguments != nil && (json.Unmarshal(params.Arguments, &arguments) != nil || arguments == nil) {
			return rpcErrorResponse(req.ID, -32602, "tool arguments must be an object")
		}
		tool, ok := s.tools().byName[params.Name]
		if !ok {
			return rpcErrorResponse(req.ID, -32602, "unknown tool: "+params.Name)
		}
		if tool == nil {
			return rpcErrorResponse(req.ID, -32602, "ambiguous tool: "+params.Name)
		}
		opts := CallToolOptions{Name: s.name, Version: s.version, Middlewares: tool.Middlewares}
		if s.cli != nil {
			opts.EnvSchema = s.cli.envSchema
			opts.VarsSchema = s.cli.varsSchema
		}
		var progress progressFunc
		if notifications != nil && params.Meta.ProgressToken != nil {
			progress = func(progress int, chunk any) error {
				message, err := json.Marshal(chunk)
				if err != nil {
					return err
				}
				return notifications.Encode(map[string]any{
					"jsonrpc": "2.0",
					"method":  "notifications/progress",
					"params": map[string]any{
						"progressToken": params.Meta.ProgressToken,
						"progress":      progress,
						"message":       string(message),
					},
				})
			}
		}
		result, err := callTool(tool, arguments, opts, progress)
		if err != nil {
			return rpcErrorResponse(req.ID, -32000, err.Error())
		}
		resp["result"] = result
	case "ping":
		resp["result"] = map[string]any{}
	default:
		return rpcErrorResponse(req.ID, -32601, "method not found")
	}
	return resp
}

// CollectTools recursively collects leaf commands with unambiguous MCP names.
func CollectTools(commands map[string]*CommandEntry, prefix []string) []ToolEntry {
	return newToolRegistry(commands, prefix, nil).entries
}

type toolRegistry struct {
	entries []ToolEntry
	byName  map[string]*ToolEntry
}

func newToolRegistry(commands map[string]*CommandEntry, prefix []string, middlewares []MiddlewareFunc) *toolRegistry {
	all := collectToolsWithMiddleware(commands, prefix, middlewares)
	byName := make(map[string]*ToolEntry, len(all))
	for i := range all {
		name := all[i].Name
		if _, seen := byName[name]; seen {
			// A nil entry keeps the name ambiguous even if more commands collide.
			byName[name] = nil
			continue
		}
		byName[name] = &all[i]
	}
	entries := make([]ToolEntry, 0, len(byName))
	for _, tool := range all {
		if byName[tool.Name] != nil {
			entries = append(entries, tool)
		}
	}
	return &toolRegistry{entries: entries, byName: byName}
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
	return callTool(tool, params, opts, nil)
}

func callTool(tool *ToolEntry, params map[string]any, opts CallToolOptions, progress progressFunc) (*ToolResult, error) {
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
		EnvSchema:   opts.EnvSchema,
		VarsSchema:  opts.VarsSchema,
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
	if result != nil && !result.OK {
		message := "error"
		if result.Error != nil && result.Error.Message != "" {
			message = result.Error.Message
		}
		return &ToolResult{
			Content: []ToolContent{{Type: "text", Text: message}},
			IsError: true,
		}, nil
	}
	if result != nil && result.Stream != nil {
		chunks := []any{}
		count := 0
		for chunk := range result.Stream {
			if streamResult, ok := streamResultItem(chunk); ok {
				mergeStreamResult(result, streamResult)
				if streamResult.OK {
					continue
				}
				message := "error"
				if streamResult.Error != nil && streamResult.Error.Message != "" {
					message = streamResult.Error.Message
				}
				return &ToolResult{
					Content: []ToolContent{{Type: "text", Text: message}},
					IsError: true,
				}, nil
			}
			chunks = append(chunks, chunk)
			count++
			if progress != nil {
				if err := progress(count, chunk); err != nil {
					return nil, err
				}
			}
		}
		value = chunks
	} else {
		value = resultEnvelope(result, !result.OK)
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return &ToolResult{
		Content: []ToolContent{{Type: "text", Text: string(data)}},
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
