package incur

import (
	"bytes"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
)

func TestMCPCollectAndCallTool(t *testing.T) {
	cli := New("tool")
	cli.Command("repo status", &CommandDef{
		Description: "Show status",
		OptionsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"verbose": {Type: "boolean"},
			},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"verbose": ctx.Options["verbose"]}, nil
		},
	})
	tools := CollectTools(cli.commands, nil)
	if len(tools) != 1 || tools[0].Name != "repo_status" {
		t.Fatalf("tools = %#v", tools)
	}
	result, err := CallTool(&tools[0], map[string]any{"verbose": true}, CallToolOptions{Name: "tool"})
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}
	if result.IsError || !strings.Contains(result.Content[0].Text, `"verbose":true`) {
		t.Fatalf("result = %#v", result)
	}

	var out strings.Builder
	err = ServeMCP("tool", "1.0.0", cli.commands, MCPOptions{
		Reader: strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}` + "\n"),
		Writer: &out,
	})
	if err != nil {
		t.Fatalf("ServeMCP() error = %v", err)
	}
	var response map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &response); err != nil {
		t.Fatalf("invalid json response: %v", err)
	}
	if response["result"] == nil {
		t.Fatalf("response = %#v", response)
	}
}

func TestMCPCallToolStreaming(t *testing.T) {
	ch := make(chan any, 2)
	ch <- map[string]any{"n": 1}
	ch <- map[string]any{"n": 2}
	close(ch)
	tool := &ToolEntry{
		Name:    "stream",
		Command: "stream",
		Def: &CommandDef{
			StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
				return ch, nil
			},
		},
	}
	result, err := CallTool(tool, nil, CallToolOptions{Name: "tool"})
	if err != nil {
		t.Fatalf("CallTool() error = %v", err)
	}
	if !strings.Contains(result.Content[0].Text, `"n":2`) {
		t.Fatalf("stream result = %#v", result)
	}
}

func TestMCPStreamingProgressNotifications(t *testing.T) {
	cli := New("test-cli")
	cli.Command("stream", &CommandDef{
		StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
			ch := make(chan any, 2)
			ch <- map[string]any{"content": "hello"}
			ch <- map[string]any{"content": "world"}
			close(ch)
			return ch, nil
		},
	})

	responses := runMCPSession(t, cli, []map[string]any{
		{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{}},
		{
			"jsonrpc": "2.0",
			"id":      2,
			"method":  "tools/call",
			"params": map[string]any{
				"name":      "stream",
				"arguments": map[string]any{},
				"_meta":     map[string]any{"progressToken": "tok-1"},
			},
		},
	})
	progress := []map[string]any{}
	var call map[string]any
	for _, response := range responses {
		if response["method"] == "notifications/progress" {
			progress = append(progress, response)
			continue
		}
		if response["id"] == float64(2) {
			call = response
		}
	}
	if len(progress) != 2 {
		t.Fatalf("progress = %#v", progress)
	}
	first := progress[0]["params"].(map[string]any)
	second := progress[1]["params"].(map[string]any)
	if first["progressToken"] != "tok-1" || first["progress"] != float64(1) || first["message"] != `{"content":"hello"}` {
		t.Fatalf("first progress = %#v", first)
	}
	if second["progressToken"] != "tok-1" || second["progress"] != float64(2) || second["message"] != `{"content":"world"}` {
		t.Fatalf("second progress = %#v", second)
	}
	if textContent(t, call) != `[{"content":"hello"},{"content":"world"}]` {
		t.Fatalf("call response = %#v", call)
	}
}

func TestMCPProtocolParity(t *testing.T) {
	cli := New("test-cli")
	cli.Command("ping", &CommandDef{
		Description: "Health check",
		Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		},
	})
	cli.Command("echo", &CommandDef{
		Description: "Echo a message",
		ArgsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"message": {Type: "string", Description: "Message to echo"},
			},
			Required: []string{"message"},
		},
		OptionsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"upper": {Type: "boolean", Default: false, Description: "Uppercase output"},
			},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			msg := ctx.Args["message"].(string)
			if ctx.Options["upper"] == true {
				msg = strings.ToUpper(msg)
			}
			return map[string]any{"result": msg}, nil
		},
	})
	cli.Command("fail", &CommandDef{
		Description: "Always fails",
		Handler: func(ctx *CommandContext) (any, error) {
			return ctx.Error(ErrorOpts{Code: "BOOM", Message: "it broke"}), nil
		},
	})

	t.Run("initialize responds with server info", func(t *testing.T) {
		responses := runMCPSession(t, cli, []map[string]any{{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "initialize",
			"params": map[string]any{
				"protocolVersion": "2024-11-05",
				"capabilities":    map[string]any{},
				"clientInfo":      map[string]any{"name": "test-client", "version": "1.0.0"},
			},
		}})
		result := responses[0]["result"].(map[string]any)
		if result["protocolVersion"] != "2024-11-05" {
			t.Fatalf("initialize result = %#v", result)
		}
		server := result["serverInfo"].(map[string]any)
		if server["name"] != "test-cli" || server["version"] != "1.0.0" {
			t.Fatalf("serverInfo = %#v", server)
		}
	})

	t.Run("initialize accepts newer protocol version", func(t *testing.T) {
		responses := runMCPSession(t, cli, []map[string]any{{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "initialize",
			"params": map[string]any{
				"protocolVersion": "2025-03-26",
				"capabilities":    map[string]any{},
				"clientInfo":      map[string]any{"name": "test-client", "version": "1.0.0"},
			},
		}})
		result := responses[0]["result"].(map[string]any)
		if result["protocolVersion"] != "2024-11-05" {
			t.Fatalf("initialize result = %#v", result)
		}
	})

	t.Run("malformed json returns parse error", func(t *testing.T) {
		var out strings.Builder
		err := ServeMCP("test-cli", "1.0.0", cli.commands, MCPOptions{
			Reader: strings.NewReader("{not-json}\n"),
			Writer: &out,
		})
		if err != nil {
			t.Fatalf("ServeMCP() error = %v", err)
		}
		var response map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &response); err != nil {
			t.Fatalf("response is not json: %v\n%s", err, out.String())
		}
		rpcErr := response["error"].(map[string]any)
		if rpcErr["code"] != float64(-32700) {
			t.Fatalf("response = %#v", response)
		}
	})

	t.Run("non-object json returns invalid request", func(t *testing.T) {
		var out strings.Builder
		err := ServeMCP("test-cli", "1.0.0", cli.commands, MCPOptions{
			Reader: strings.NewReader("[]\n"),
			Writer: &out,
		})
		if err != nil {
			t.Fatalf("ServeMCP() error = %v", err)
		}
		var response map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &response); err != nil {
			t.Fatalf("response is not json: %v\n%s", err, out.String())
		}
		rpcErr := response["error"].(map[string]any)
		if rpcErr["code"] != float64(-32600) {
			t.Fatalf("response = %#v", response)
		}
	})

	t.Run("invalid request without id returns invalid request", func(t *testing.T) {
		var out strings.Builder
		err := ServeMCP("test-cli", "1.0.0", cli.commands, MCPOptions{
			Reader: strings.NewReader("{}\n"),
			Writer: &out,
		})
		if err != nil {
			t.Fatalf("ServeMCP() error = %v", err)
		}
		var response map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &response); err != nil {
			t.Fatalf("response is not json: %v\n%s", err, out.String())
		}
		rpcErr := response["error"].(map[string]any)
		if response["id"] != nil || rpcErr["code"] != float64(-32600) {
			t.Fatalf("response = %#v", response)
		}
	})

	t.Run("structurally invalid request returns invalid request with id", func(t *testing.T) {
		var out strings.Builder
		err := ServeMCP("test-cli", "1.0.0", cli.commands, MCPOptions{
			Reader: strings.NewReader(`{"jsonrpc":"2.0","id":9,"method":1}` + "\n"),
			Writer: &out,
		})
		if err != nil {
			t.Fatalf("ServeMCP() error = %v", err)
		}
		var response map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &response); err != nil {
			t.Fatalf("response is not json: %v\n%s", err, out.String())
		}
		rpcErr := response["error"].(map[string]any)
		if response["id"] != float64(9) || rpcErr["code"] != float64(-32600) {
			t.Fatalf("response = %#v", response)
		}
	})

	t.Run("wrong jsonrpc version returns invalid request", func(t *testing.T) {
		var out strings.Builder
		err := ServeMCP("test-cli", "1.0.0", cli.commands, MCPOptions{
			Reader: strings.NewReader(`{"jsonrpc":"1.0","id":10,"method":"ping"}` + "\n"),
			Writer: &out,
		})
		if err != nil {
			t.Fatalf("ServeMCP() error = %v", err)
		}
		var response map[string]any
		if err := json.Unmarshal([]byte(strings.TrimSpace(out.String())), &response); err != nil {
			t.Fatalf("response is not json: %v\n%s", err, out.String())
		}
		rpcErr := response["error"].(map[string]any)
		if response["id"] != float64(10) || rpcErr["code"] != float64(-32600) {
			t.Fatalf("response = %#v", response)
		}
	})

	t.Run("tools/list returns all leaf commands", func(t *testing.T) {
		responses := runMCPSession(t, cli, []map[string]any{
			{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{}},
			{"jsonrpc": "2.0", "id": 2, "method": "tools/list", "params": map[string]any{}},
		})
		result := responses[1]["result"].(map[string]any)
		tools := result["tools"].([]any)
		names := make([]string, 0, len(tools))
		for _, raw := range tools {
			tool := raw.(map[string]any)
			names = append(names, tool["name"].(string))
			if tool["name"] == "echo" {
				schema := tool["inputSchema"].(map[string]any)
				props := schema["properties"].(map[string]any)
				if props["message"] == nil || props["upper"] == nil {
					t.Fatalf("echo schema = %#v", schema)
				}
			}
		}
		if !reflect.DeepEqual(names, []string{"echo", "fail", "ping"}) {
			t.Fatalf("tool names = %#v", names)
		}
	})

	t.Run("notifications are ignored and ping returns empty object", func(t *testing.T) {
		responses := runMCPSession(t, cli, []map[string]any{
			{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{}},
			{"jsonrpc": "2.0", "method": "notifications/initialized"},
			{"jsonrpc": "2.0", "id": 2, "method": "ping"},
		})
		if len(responses) != 2 {
			t.Fatalf("responses = %#v, want initialize and ping only", responses)
		}
		if !reflect.DeepEqual(responses[1]["result"], map[string]any{}) {
			t.Fatalf("ping result = %#v", responses[1]["result"])
		}
	})

	t.Run("tools/call with args options defaults and errors", func(t *testing.T) {
		responses := runMCPSession(t, cli, []map[string]any{
			{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{}},
			{"jsonrpc": "2.0", "id": 2, "method": "tools/call", "params": map[string]any{"name": "echo", "arguments": map[string]any{"message": "hello", "upper": true}}},
			{"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": map[string]any{"name": "echo", "arguments": map[string]any{"message": "hi"}}},
			{"jsonrpc": "2.0", "id": 4, "method": "tools/call", "params": map[string]any{"name": "fail", "arguments": map[string]any{}}},
			{"jsonrpc": "2.0", "id": 5, "method": "tools/call", "params": map[string]any{"name": "nope", "arguments": map[string]any{}}},
		})
		if textContent(t, responses[1]) != `{"result":"HELLO"}` {
			t.Fatalf("echo upper response = %#v", responses[1])
		}
		if textContent(t, responses[2]) != `{"result":"hi"}` {
			t.Fatalf("echo default response = %#v", responses[2])
		}
		fail := responses[3]["result"].(map[string]any)
		if fail["isError"] != true || textContent(t, responses[3]) != "it broke" {
			t.Fatalf("fail response = %#v", responses[3])
		}
		errObj := responses[4]["error"].(map[string]any)
		if !strings.Contains(errObj["message"].(string), "nope") {
			t.Fatalf("unknown tool error = %#v", errObj)
		}
	})

	t.Run("unknown method returns JSON-RPC error", func(t *testing.T) {
		responses := runMCPSession(t, cli, []map[string]any{
			{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{}},
			{"jsonrpc": "2.0", "id": 2, "method": "unknown/method"},
		})
		errObj := responses[1]["error"].(map[string]any)
		if errObj["code"] != float64(-32601) {
			t.Fatalf("unknown method response = %#v", responses[1])
		}
	})
}

func TestCliServeMCPUsesServeOptionsIO(t *testing.T) {
	cli := New("app", WithVersion("1.2.3"))
	cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
		return map[string]any{"pong": true}, nil
	}})

	var out bytes.Buffer
	input := `{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}` + "\n"
	if err := cli.ServeWithOptions([]string{"--mcp"}, ServeOptions{
		Stdin:  strings.NewReader(input),
		Stdout: &out,
	}); err != nil {
		t.Fatalf("ServeWithOptions(--mcp) error = %v", err)
	}
	response := decodeMCPLine(t, out.String())
	result := response["result"].(map[string]any)
	server := result["serverInfo"].(map[string]any)
	if server["name"] != "app" || server["version"] != "1.2.3" {
		t.Fatalf("serverInfo = %#v", server)
	}
}

func TestMCPToolCallsUseMiddlewareAndEnv(t *testing.T) {
	cli := New("test-cli",
		WithEnv(&JSONSchema{Type: "object", Properties: map[string]*JSONSchema{"APP_TOKEN": {Type: "string", Default: "fallback-token"}}}),
		WithVars(&JSONSchema{Type: "object", Properties: map[string]*JSONSchema{"root": {Type: "string", Default: "none"}, "group": {Type: "string", Default: "none"}}}),
	)
	cli.Use(func(ctx *Context, next func() error) error {
		ctx.Set("root", ctx.Env["APP_TOKEN"])
		return next()
	})
	admin := New("admin")
	admin.Use(func(ctx *Context, next func() error) error {
		ctx.Set("group", "admin")
		return next()
	})
	admin.Command("status", &CommandDef{
		Description: "Admin status",
		EnvSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"MY_VAR": {Type: "string", Default: "default-val"},
			},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{
				"env":   ctx.Env["MY_VAR"],
				"group": ctx.Get("group"),
				"root":  ctx.Get("root"),
			}, nil
		},
	})
	cli.Group("admin", admin)

	responses := runMCPSession(t, cli, []map[string]any{
		{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{}},
		{"jsonrpc": "2.0", "id": 2, "method": "tools/call", "params": map[string]any{"name": "admin_status", "arguments": map[string]any{}}},
	})
	if textContent(t, responses[1]) != `{"env":"default-val","group":"admin","root":"fallback-token"}` {
		t.Fatalf("tool response = %#v", responses[1])
	}
}

func TestMCPMiddlewareErrorBlocksToolCall(t *testing.T) {
	cli := New("test-cli", WithMiddleware(func(ctx *Context, next func() error) error {
		ctx.Error(ErrorOpts{Code: "BLOCKED", Message: "blocked by middleware"})
		return nil
	}))
	cli.Command("ping", &CommandDef{
		Description: "Health check",
		Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		},
	})

	responses := runMCPSession(t, cli, []map[string]any{
		{"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": map[string]any{}},
		{"jsonrpc": "2.0", "id": 2, "method": "tools/call", "params": map[string]any{"name": "ping", "arguments": map[string]any{}}},
	})
	result := responses[1]["result"].(map[string]any)
	if result["isError"] != true || textContent(t, responses[1]) != "blocked by middleware" {
		t.Fatalf("tool response = %#v", responses[1])
	}
}

func runMCPSession(t *testing.T, cli *Cli, messages []map[string]any) []map[string]any {
	t.Helper()
	var input strings.Builder
	for _, msg := range messages {
		data, err := json.Marshal(msg)
		if err != nil {
			t.Fatalf("json.Marshal() error = %v", err)
		}
		input.WriteString(string(data))
		input.WriteByte('\n')
	}

	var out strings.Builder
	if err := ServeMCP(cli.name, "1.0.0", cli.commands, MCPOptions{Cli: cli, Reader: strings.NewReader(input.String()), Writer: &out}); err != nil {
		t.Fatalf("ServeMCP() error = %v", err)
	}
	responses := []map[string]any{}
	for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var response map[string]any
		if err := json.Unmarshal([]byte(line), &response); err != nil {
			t.Fatalf("json.Unmarshal(%q) error = %v", line, err)
		}
		responses = append(responses, response)
	}
	return responses
}

func decodeMCPLine(t *testing.T, line string) map[string]any {
	t.Helper()
	var response map[string]any
	if err := json.Unmarshal([]byte(strings.TrimSpace(line)), &response); err != nil {
		t.Fatalf("json.Unmarshal(%q) error = %v", line, err)
	}
	return response
}

func textContent(t *testing.T, response map[string]any) string {
	t.Helper()
	result := response["result"].(map[string]any)
	content := result["content"].([]any)
	first := content[0].(map[string]any)
	return first["text"].(string)
}

func TestMCPAmbiguousToolNames(t *testing.T) {
	cli := New("test")
	var calls []string
	for _, path := range []string{"project get", "project_get", "project list"} {
		cli.Command(path, &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			calls = append(calls, ctx.Command)
			return ctx.Command, nil
		}})
	}
	tools := CollectTools(cli.commands, nil)
	if len(tools) != 1 || tools[0].Name != "project_list" {
		t.Fatalf("CollectTools() = %#v", tools)
	}

	messages := []map[string]any{
		{"jsonrpc": "2.0", "id": 1, "method": "tools/list"},
		{"jsonrpc": "2.0", "id": 2, "method": "tools/call", "params": map[string]any{"name": "project_get"}},
		{"jsonrpc": "2.0", "id": 3, "method": "tools/call", "params": map[string]any{"name": "project_list"}},
	}
	responses := runMCPSession(t, cli, messages)
	if len(responses) != len(messages) {
		t.Fatalf("stdio responses = %#v", responses)
	}
	for i, message := range messages {
		status, _, body := mcpHTTPJSON(t, cli, message, "")
		if status != 200 || !reflect.DeepEqual(body, responses[i]) {
			t.Fatalf("message %d: HTTP %d %#v, stdio %#v", i, status, body, responses[i])
		}
	}
	listed := responses[0]["result"].(map[string]any)["tools"].([]any)
	if len(listed) != 1 || listed[0].(map[string]any)["name"] != "project_list" {
		t.Fatalf("listed tools = %#v", listed)
	}
	failure := responses[1]["error"].(map[string]any)
	if failure["code"] != float64(-32602) || !strings.Contains(failure["message"].(string), "ambiguous") {
		t.Fatalf("ambiguous call = %#v", responses[1])
	}
	if !reflect.DeepEqual(calls, []string{"project list", "project list"}) || textContent(t, responses[2]) != `"project list"` {
		t.Fatalf("calls = %v, unique tool response = %#v", calls, responses[2])
	}
}

func TestMCPRejectsInvalidRequestsAcrossTransports(t *testing.T) {
	cli := New("test")
	cli.Command("run", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
		t.Fatal("invalid request executed run")
		return nil, nil
	}})
	for _, tc := range []struct {
		name   string
		body   string
		status int
		code   float64
		id     any
	}{
		{"wrong version", `{"jsonrpc":"1.0","id":"a","method":"tools/call","params":{"name":"run"}}`, 400, -32600, "a"},
		{"missing method", `{"jsonrpc":"2.0"}`, 400, -32600, nil},
		{"invalid method", `{"jsonrpc":"2.0","id":1,"method":1}`, 400, -32600, float64(1)},
		{"trailing data", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"run"}} {}`, 400, -32700, nil},
		{"array arguments", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"run","arguments":[]}}`, 200, -32602, float64(1)},
		{"null arguments", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"run","arguments":null}}`, 200, -32602, float64(1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			err := ServeMCP(cli.name, cli.version, cli.commands, MCPOptions{Reader: strings.NewReader(tc.body), Writer: &out})
			if err != nil {
				t.Fatal(err)
			}
			stdio := decodeMCPLine(t, out.String())
			status, body := fetchJSONMap(t, cli, "POST", "/mcp", tc.body)
			if status != tc.status || !reflect.DeepEqual(body, stdio) {
				t.Fatalf("HTTP %d %#v, stdio %#v", status, body, stdio)
			}
			failure, ok := body["error"].(map[string]any)
			if !ok || failure["code"] != tc.code || body["id"] != tc.id || body["result"] != nil {
				t.Fatalf("response = %#v", body)
			}
		})
	}
}
