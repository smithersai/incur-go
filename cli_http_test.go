package incur

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
	"testing/iotest"
)

func TestCliHTTPHandlerParity(t *testing.T) {
	t.Run("GET command returns full envelope", func(t *testing.T) {
		cli := New("test")
		cli.Command("health", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"ok": true}, nil
		}})
		status, body := fetchJSONMap(t, cli, "GET", "/health", "")
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200", status)
		}
		assertHTTPBody(t, body, true, "health")
		data := body["data"].(map[string]any)
		if data["ok"] != true {
			t.Fatalf("data = %#v", data)
		}
	})

	t.Run("unknown command returns 404 envelope with suggestion", func(t *testing.T) {
		cli := New("test")
		cli.Command("health", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{}, nil
		}})
		status, body := fetchJSONMap(t, cli, "GET", "/helath", "")
		if status != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", status)
		}
		assertHTTPBody(t, body, false, "helath")
		errorBody := body["error"].(map[string]any)
		if errorBody["code"] != "COMMAND_NOT_FOUND" || !strings.Contains(errorBody["message"].(string), "Did you mean 'health'?") {
			t.Fatalf("error = %#v", errorBody)
		}
	})

	t.Run("root command and missing root command", func(t *testing.T) {
		cli := New("test", WithRootCommand(&CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"root": true}, nil
		}}))
		status, body := fetchJSONMap(t, cli, "GET", "/", "")
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200", status)
		}
		assertHTTPBody(t, body, true, "test")

		cli = New("test")
		status, body = fetchJSONMap(t, cli, "GET", "/", "")
		if status != http.StatusNotFound {
			t.Fatalf("status = %d, want 404", status)
		}
		assertHTTPBody(t, body, false, "/")
		errorBody := body["error"].(map[string]any)
		if errorBody["message"] != "No root command defined." {
			t.Fatalf("error = %#v", errorBody)
		}
	})

	t.Run("query body and trailing path parse as options and args", func(t *testing.T) {
		cli := New("test")
		cli.Command("users", &CommandDef{
			ArgsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"id": {Type: "number"}},
				Required:   []string{"id"},
			},
			OptionsSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"limit": {Type: "number", Default: 10},
					"name":  {Type: "string"},
				},
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"id": ctx.Args["id"], "limit": ctx.Options["limit"], "name": ctx.Options["name"]}, nil
			},
		})
		status, body := fetchJSONMap(t, cli, "POST", "/users/42?limit=5", `{"name":"Bob"}`)
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200", status)
		}
		data := body["data"].(map[string]any)
		if data["id"] != float64(42) || data["limit"] != float64(5) || data["name"] != "Bob" {
			t.Fatalf("data = %#v", data)
		}
	})

	t.Run("nested command and validation or thrown errors", func(t *testing.T) {
		users := New("users")
		users.Command("list", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"users": []any{}}, nil
		}})
		users.Command("get", &CommandDef{
			ArgsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"id": {Type: "number"}},
				Required:   []string{"id"},
			},
			Handler: func(ctx *CommandContext) (any, error) { return map[string]any{"id": ctx.Args["id"]}, nil },
		})
		users.Command("fail", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return nil, assertErr("boom")
		}})
		users.Command("locked", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return nil, NewIncurError(IncurErrorOptions{Code: "LOCKED", Message: "resource locked"})
		}})
		cli := New("test")
		cli.Group("users", users)

		status, body := fetchJSONMap(t, cli, "GET", "/users/list", "")
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200", status)
		}
		assertHTTPBody(t, body, true, "users list")

		status, body = fetchJSONMap(t, cli, "GET", "/users/get", "")
		if status != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", status)
		}
		errorBody := body["error"].(map[string]any)
		if errorBody["code"] != "VALIDATION_ERROR" {
			t.Fatalf("validation error = %#v", errorBody)
		}

		status, body = fetchJSONMap(t, cli, "GET", "/users/fail", "")
		if status != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", status)
		}
		errorBody = body["error"].(map[string]any)
		if errorBody["code"] != "UNKNOWN" || errorBody["message"] != "boom" {
			t.Fatalf("thrown error = %#v", errorBody)
		}

		status, body = fetchJSONMap(t, cli, "GET", "/users/locked", "")
		if status != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", status)
		}
		errorBody = body["error"].(map[string]any)
		if errorBody["code"] != "LOCKED" || errorBody["message"] != "resource locked" {
			t.Fatalf("IncurError = %#v", errorBody)
		}
	})

	t.Run("streaming response emits NDJSON wrappers", func(t *testing.T) {
		cli := New("test")
		cli.Command("stream", &CommandDef{StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
			ch := make(chan any, 2)
			ch <- map[string]any{"progress": 1}
			ch <- map[string]any{"progress": 2}
			close(ch)
			return ch, nil
		}})
		res := cli.Fetch(mustRequest(t, "GET", "/stream", nil))
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK || !strings.Contains(res.Header.Get("Content-Type"), "application/x-ndjson") {
			t.Fatalf("response = %d %q", res.StatusCode, res.Header.Get("Content-Type"))
		}
		raw, _ := io.ReadAll(res.Body)
		lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
		if len(lines) != 3 {
			t.Fatalf("lines = %#v", lines)
		}
		first := map[string]any{}
		if err := json.Unmarshal([]byte(lines[0]), &first); err != nil {
			t.Fatalf("json.Unmarshal(first) error = %v", err)
		}
		done := map[string]any{}
		if err := json.Unmarshal([]byte(lines[2]), &done); err != nil {
			t.Fatalf("json.Unmarshal(done) error = %v", err)
		}
		if first["type"] != "chunk" || done["type"] != "done" {
			t.Fatalf("first=%#v done=%#v", first, done)
		}
	})

	t.Run("streaming response stops on yielded error", func(t *testing.T) {
		cli := New("test")
		cli.Command("stream-error", &CommandDef{StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
			ch := make(chan any, 2)
			ch <- map[string]any{"n": 1}
			ch <- ctx.Error(ErrorOpts{Code: "STREAM_FAIL", Message: "broke mid-stream"})
			close(ch)
			return ch, nil
		}})
		res := cli.Fetch(mustRequest(t, "GET", "/stream-error", nil))
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK || !strings.Contains(res.Header.Get("Content-Type"), "application/x-ndjson") {
			t.Fatalf("response = %d %q", res.StatusCode, res.Header.Get("Content-Type"))
		}
		raw, _ := io.ReadAll(res.Body)
		lines := strings.Split(strings.TrimSpace(string(raw)), "\n")
		if len(lines) != 2 {
			t.Fatalf("lines = %#v", lines)
		}
		chunk := map[string]any{}
		if err := json.Unmarshal([]byte(lines[0]), &chunk); err != nil {
			t.Fatalf("json.Unmarshal(chunk) error = %v", err)
		}
		errorLine := map[string]any{}
		if err := json.Unmarshal([]byte(lines[1]), &errorLine); err != nil {
			t.Fatalf("json.Unmarshal(errorLine) error = %v", err)
		}
		if chunk["type"] != "chunk" || errorLine["type"] != "error" || errorLine["ok"] != false {
			t.Fatalf("chunk=%#v error=%#v", chunk, errorLine)
		}
		errorBody := errorLine["error"].(map[string]any)
		if errorBody["code"] != "STREAM_FAIL" || errorBody["message"] != "broke mid-stream" {
			t.Fatalf("error = %#v", errorBody)
		}
	})

	t.Run("middleware vars env retryable and cta flow through HTTP", func(t *testing.T) {
		var capturedEnv map[string]any
		cli := New("test",
			WithEnv(&JSONSchema{Type: "object", Properties: map[string]*JSONSchema{"APP_TOKEN": {Type: "string", Default: "fallback"}}}),
			WithVars(&JSONSchema{Type: "object", Properties: map[string]*JSONSchema{"user": {Type: "string", Default: "anonymous"}}}),
			WithMiddleware(func(ctx *Context, next func() error) error {
				capturedEnv = ctx.Env
				ctx.Set("user", "alice")
				return next()
			}),
		)
		cli.Command("whoami", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"user": ctx.Get("user")}, nil
		}})
		cli.Command("rate-limit", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.Error(ErrorOpts{Code: "RATE_LIMITED", Message: "slow down", Retryable: true}), nil
		}})
		cli.Command("done", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.OK(map[string]any{"id": 1}, ResultOptions{CTA: &CTABlock{Description: "Suggested commands:", Commands: []any{"list"}}}), nil
		}})

		status, body := fetchJSONMap(t, cli, "GET", "/whoami", "")
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200", status)
		}
		if body["data"].(map[string]any)["user"] != "alice" {
			t.Fatalf("body = %#v", body)
		}
		if capturedEnv["APP_TOKEN"] != "fallback" {
			t.Fatalf("capturedEnv = %#v", capturedEnv)
		}

		status, body = fetchJSONMap(t, cli, "GET", "/rate-limit", "")
		if status != http.StatusInternalServerError {
			t.Fatalf("status = %d, want 500", status)
		}
		if body["error"].(map[string]any)["retryable"] != true {
			t.Fatalf("error = %#v", body["error"])
		}

		status, body = fetchJSONMap(t, cli, "GET", "/done", "")
		if status != http.StatusOK {
			t.Fatalf("status = %d, want 200", status)
		}
		cta := body["meta"].(map[string]any)["cta"].(map[string]any)
		commands := cta["commands"].([]any)
		if commands[0].(map[string]any)["command"] != "test list" {
			t.Fatalf("cta = %#v", cta)
		}
	})

	t.Run("mcp over http mirrors stdio tool calls", func(t *testing.T) {
		cli := New("app", WithVersion("3.5.0"))
		cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		}})
		cli.Command("echo", &CommandDef{
			ArgsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"message": {Type: "string"}},
				Required:   []string{"message"},
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"result": []any{ctx.Args["message"]}}, nil
			},
		})
		cli.Command("explode", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return ctx.Error(ErrorOpts{Code: "BOOM", Message: "kaboom"}), nil
		}})
		cli.Command("stream", &CommandDef{StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
			ch := make(chan any, 2)
			ch <- map[string]any{"content": "hello"}
			ch <- map[string]any{"content": "world"}
			close(ch)
			return ch, nil
		}})
		project := New("project")
		project.Command("get", &CommandDef{
			ArgsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"id": {Type: "string"}},
				Required:   []string{"id"},
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"id": ctx.Args["id"], "name": "Alpha"}, nil
			},
		})
		cli.Group("project", project)

		status, headers, body := mcpHTTPJSON(t, cli, map[string]any{
			"jsonrpc": "2.0",
			"id":      1,
			"method":  "initialize",
			"params": map[string]any{
				"protocolVersion": "2025-03-26",
				"capabilities":    map[string]any{},
				"clientInfo":      map[string]any{"name": "test-client", "version": "1.0.0"},
			},
		}, "")
		if status != http.StatusOK {
			t.Fatalf("initialize status = %d", status)
		}
		sessionID := headers.Get("mcp-session-id")
		if sessionID == "" {
			t.Fatalf("mcp-session-id header missing")
		}
		result := body["result"].(map[string]any)
		server := result["serverInfo"].(map[string]any)
		capabilities := result["capabilities"].(map[string]any)
		if server["name"] != "app" || server["version"] != "3.5.0" || capabilities["tools"] == nil {
			t.Fatalf("initialize result = %#v", result)
		}

		status, _, _ = mcpHTTPJSON(t, cli, map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}, sessionID)
		if status != http.StatusAccepted {
			t.Fatalf("notification status = %d", status)
		}

		status, _, body = mcpHTTPJSON(t, cli, map[string]any{"jsonrpc": "2.0", "id": 20, "method": "ping"}, sessionID)
		if status != http.StatusOK || len(body["result"].(map[string]any)) != 0 {
			t.Fatalf("ping status=%d body=%#v", status, body)
		}

		status, _, body = mcpHTTPJSON(t, cli, map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/list", "params": map[string]any{}}, sessionID)
		if status != http.StatusOK {
			t.Fatalf("tools/list status = %d", status)
		}
		tools := body["result"].(map[string]any)["tools"].([]any)
		names := make([]string, 0, len(tools))
		for _, raw := range tools {
			names = append(names, raw.(map[string]any)["name"].(string))
		}
		for _, want := range []string{"echo", "explode", "ping", "project_get", "stream"} {
			if !containsString(names, want) {
				t.Fatalf("tool names = %#v, missing %q", names, want)
			}
		}

		status, _, body = mcpHTTPJSON(t, cli, map[string]any{
			"jsonrpc": "2.0",
			"id":      3,
			"method":  "tools/call",
			"params":  map[string]any{"name": "echo", "arguments": map[string]any{"message": "hello"}},
		}, sessionID)
		if status != http.StatusOK {
			t.Fatalf("tools/call status = %d", status)
		}
		echo := map[string]any{}
		if err := json.Unmarshal([]byte(mcpHTTPText(t, body)), &echo); err != nil {
			t.Fatalf("json.Unmarshal(echo) error = %v", err)
		}
		if echo["result"].([]any)[0] != "hello" {
			t.Fatalf("echo = %#v", echo)
		}

		status, _, body = mcpHTTPJSON(t, cli, map[string]any{
			"jsonrpc": "2.0",
			"id":      4,
			"method":  "tools/call",
			"params":  map[string]any{"name": "project_get", "arguments": map[string]any{"id": "p1"}},
		}, sessionID)
		if status != http.StatusOK {
			t.Fatalf("nested status = %d", status)
		}
		projectResult := map[string]any{}
		if err := json.Unmarshal([]byte(mcpHTTPText(t, body)), &projectResult); err != nil {
			t.Fatalf("json.Unmarshal(projectResult) error = %v", err)
		}
		if projectResult["id"] != "p1" || projectResult["name"] != "Alpha" {
			t.Fatalf("projectResult = %#v", projectResult)
		}

		status, _, body = mcpHTTPJSON(t, cli, map[string]any{
			"jsonrpc": "2.0",
			"id":      5,
			"method":  "tools/call",
			"params":  map[string]any{"name": "explode", "arguments": map[string]any{}},
		}, sessionID)
		if status != http.StatusOK {
			t.Fatalf("error status = %d", status)
		}
		toolResult := body["result"].(map[string]any)
		if toolResult["isError"] != true || mcpHTTPText(t, body) != "kaboom" {
			t.Fatalf("error result = %#v", toolResult)
		}

		status, _, body = mcpHTTPJSON(t, cli, map[string]any{
			"jsonrpc": "2.0",
			"id":      6,
			"method":  "tools/call",
			"params":  map[string]any{"name": "stream", "arguments": map[string]any{}},
		}, sessionID)
		if status != http.StatusOK {
			t.Fatalf("stream status = %d", status)
		}
		chunks := []map[string]any{}
		if err := json.Unmarshal([]byte(mcpHTTPText(t, body)), &chunks); err != nil {
			t.Fatalf("json.Unmarshal(chunks) error = %v", err)
		}
		if len(chunks) != 2 || chunks[0]["content"] != "hello" || chunks[1]["content"] != "world" {
			t.Fatalf("chunks = %#v", chunks)
		}

		status, body = fetchJSONMap(t, cli, "GET", "/ping", "")
		if status != http.StatusOK || body["data"].(map[string]any)["pong"] != true {
			t.Fatalf("regular fetch status=%d body=%#v", status, body)
		}
	})

	t.Run("well-known skills endpoint serves index and skill files", func(t *testing.T) {
		cli := New("app")
		cli.Command("ping", &CommandDef{
			Description: "Health check",
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"pong": true}, nil
			},
		})

		res := cli.Fetch(mustRequest(t, "GET", "/.well-known/skills/index.json", nil))
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "application/json" || res.Header.Get("Cache-Control") != "public, max-age=300" {
			t.Fatalf("index response = %d %q %q", res.StatusCode, res.Header.Get("Content-Type"), res.Header.Get("Cache-Control"))
		}
		index := map[string]any{}
		if err := json.NewDecoder(res.Body).Decode(&index); err != nil {
			t.Fatalf("json.Decode(index) error = %v", err)
		}
		skills := index["skills"].([]any)
		if len(skills) != 1 {
			t.Fatalf("skills = %#v", skills)
		}
		skill := skills[0].(map[string]any)
		files := skill["files"].([]any)
		if skill["name"] != "ping" || skill["description"] != "Health check. Run `app ping --help` for usage details." || files[0] != "SKILL.md" {
			t.Fatalf("skill = %#v", skill)
		}

		res = cli.Fetch(mustRequest(t, "GET", "/.well-known/skills/ping/SKILL.md", nil))
		defer res.Body.Close()
		if res.StatusCode != http.StatusOK || res.Header.Get("Content-Type") != "text/markdown" || res.Header.Get("Cache-Control") != "public, max-age=300" {
			t.Fatalf("skill response = %d %q %q", res.StatusCode, res.Header.Get("Content-Type"), res.Header.Get("Cache-Control"))
		}
		raw, _ := io.ReadAll(res.Body)
		content := string(raw)
		assertOutputContainsAll(t, content, []string{
			"name: app-ping",
			"description: Health check. Run `app ping --help` for usage details.",
			"requires_bin: app",
			"command: app ping",
			"# app ping",
			"Health check",
		})

		for _, target := range []string{"/.well-known/skills/unknown/SKILL.md", "/.well-known/skills/bad-path"} {
			res = cli.Fetch(mustRequest(t, "GET", target, nil))
			res.Body.Close()
			if res.StatusCode != http.StatusNotFound {
				t.Fatalf("%s status = %d, want 404", target, res.StatusCode)
			}
		}
	})
}

func fetchJSONMap(t *testing.T, cli *Cli, method string, target string, body string) (int, map[string]any) {
	t.Helper()
	var reader io.Reader
	if body != "" {
		reader = strings.NewReader(body)
	}
	req := mustRequest(t, method, target, reader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	res := cli.Fetch(req)
	defer res.Body.Close()
	data := map[string]any{}
	if err := json.NewDecoder(res.Body).Decode(&data); err != nil {
		t.Fatalf("json.Decode() error = %v", err)
	}
	return res.StatusCode, data
}

func assertHTTPBody(t *testing.T, body map[string]any, ok bool, command string) {
	t.Helper()
	if body["ok"] != ok {
		t.Fatalf("ok = %#v, want %v in %#v", body["ok"], ok, body)
	}
	meta, ok := body["meta"].(map[string]any)
	if !ok {
		t.Fatalf("meta = %#v", body["meta"])
	}
	if meta["command"] != command {
		t.Fatalf("meta.command = %#v, want %q", meta["command"], command)
	}
	if _, ok := meta["duration"].(string); !ok {
		t.Fatalf("meta.duration = %#v", meta["duration"])
	}
}

func mcpHTTPJSON(t *testing.T, cli *Cli, body map[string]any, sessionID string) (int, http.Header, map[string]any) {
	t.Helper()
	req := mustRequest(t, http.MethodPost, "/mcp", strings.NewReader(mustJSON(t, body)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if sessionID != "" {
		req.Header.Set("mcp-session-id", sessionID)
	}
	res := cli.Fetch(req)
	defer res.Body.Close()
	raw, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("io.ReadAll() error = %v", err)
	}
	decoded := map[string]any{}
	if strings.TrimSpace(string(raw)) != "" {
		if err := json.Unmarshal(raw, &decoded); err != nil {
			t.Fatalf("json.Unmarshal(%q) error = %v", string(raw), err)
		}
	}
	return res.StatusCode, res.Header, decoded
}

func mcpHTTPText(t *testing.T, body map[string]any) string {
	t.Helper()
	result := body["result"].(map[string]any)
	content := result["content"].([]any)
	first := content[0].(map[string]any)
	return first["text"].(string)
}

type assertErr string

func (e assertErr) Error() string {
	return string(e)
}

func TestHTTPCommandBodyValidationBeforeExecution(t *testing.T) {
	for _, tc := range []struct {
		name string
		body io.Reader
		want string
	}{
		{"empty", nil, "query"},
		{"blank", strings.NewReader(" \n"), "query"},
		{"object overrides query", strings.NewReader(`{"name":"body"}`), "body"},
		{"malformed", strings.NewReader(`{"name":`), ""},
		{"trailing data", strings.NewReader(`{} {}`), ""},
		{"array", strings.NewReader(`[]`), ""},
		{"null", strings.NewReader(`null`), ""},
		{"read failure after valid object", io.MultiReader(strings.NewReader(`{"name":"partial"}`), iotest.ErrReader(io.ErrUnexpectedEOF)), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cli := New("test")
			called := false
			cli.Command("update", &CommandDef{
				OptionsSchema: &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{"name": {Type: "string"}}},
				Handler: func(ctx *CommandContext) (any, error) {
					called = true
					return ctx.Options["name"], nil
				},
			})
			resp := cli.Fetch(mustRequest(t, "POST", "/update?name=query", tc.body))
			defer resp.Body.Close()
			var body map[string]any
			if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
				t.Fatal(err)
			}
			assertHTTPBody(t, body, tc.want != "", "update")
			if tc.want == "" {
				failure, ok := body["error"].(map[string]any)
				if called || resp.StatusCode != 400 || !ok || failure["code"] != "PARSE_ERROR" {
					t.Fatalf("called = %v, response = %d %#v", called, resp.StatusCode, body)
				}
			} else if !called || resp.StatusCode != 200 || body["data"] != tc.want {
				t.Fatalf("called = %v, response = %d %#v", called, resp.StatusCode, body)
			}
		})
	}
}
