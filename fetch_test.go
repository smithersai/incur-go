package incur

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestFetchParseArgv(t *testing.T) {
	tests := []struct {
		name    string
		argv    []string
		check   func(*testing.T, *FetchInput)
		wantErr string
	}{
		{
			name: "bare tokens become path segments",
			argv: []string{"users", "list"},
			check: func(t *testing.T, input *FetchInput) {
				if input.Path != "/users/list" {
					t.Fatalf("Path = %q, want /users/list", input.Path)
				}
			},
		},
		{
			name: "empty argv becomes root path",
			argv: []string{},
			check: func(t *testing.T, input *FetchInput) {
				if input.Path != "/" {
					t.Fatalf("Path = %q, want /", input.Path)
				}
			},
		},
		{
			name: "single token",
			argv: []string{"health"},
			check: func(t *testing.T, input *FetchInput) {
				if input.Path != "/health" {
					t.Fatalf("Path = %q, want /health", input.Path)
				}
			},
		},
		{
			name: "default method is GET",
			argv: []string{"users"},
			check: func(t *testing.T, input *FetchInput) {
				if input.Method != http.MethodGet {
					t.Fatalf("Method = %q, want GET", input.Method)
				}
			},
		},
		{
			name: "-X sets method",
			argv: []string{"users", "-X", "POST"},
			check: func(t *testing.T, input *FetchInput) {
				if input.Method != http.MethodPost {
					t.Fatalf("Method = %q, want POST", input.Method)
				}
			},
		},
		{
			name: "--method sets method",
			argv: []string{"users", "--method", "DELETE"},
			check: func(t *testing.T, input *FetchInput) {
				if input.Method != http.MethodDelete {
					t.Fatalf("Method = %q, want DELETE", input.Method)
				}
			},
		},
		{
			name: "default POST when body present",
			argv: []string{"users", "--body", `{"name":"Eve"}`},
			check: func(t *testing.T, input *FetchInput) {
				if input.Method != http.MethodPost {
					t.Fatalf("Method = %q, want POST", input.Method)
				}
			},
		},
		{
			name: "-d sets body",
			argv: []string{"users", "-d", `{"name":"Bob"}`},
			check: func(t *testing.T, input *FetchInput) {
				if input.Body != `{"name":"Bob"}` || input.Method != http.MethodPost {
					t.Fatalf("Body/Method = %q/%q, want body and POST", input.Body, input.Method)
				}
			},
		},
		{
			name: "--data sets body",
			argv: []string{"users", "--data", `{"x":1}`},
			check: func(t *testing.T, input *FetchInput) {
				if input.Body != `{"x":1}` {
					t.Fatalf("Body = %q, want JSON body", input.Body)
				}
			},
		},
		{
			name: "explicit method overrides body default",
			argv: []string{"users", "-X", "PUT", "-d", `{"name":"Bob"}`},
			check: func(t *testing.T, input *FetchInput) {
				if input.Method != http.MethodPut {
					t.Fatalf("Method = %q, want PUT", input.Method)
				}
			},
		},
		{
			name: "-H sets header",
			argv: []string{"users", "-H", "X-Api-Key: secret"},
			check: func(t *testing.T, input *FetchInput) {
				if input.Headers["X-Api-Key"] != "secret" {
					t.Fatalf("Header = %q, want secret", input.Headers["X-Api-Key"])
				}
			},
		},
		{
			name: "--header sets header",
			argv: []string{"users", "--header", "Authorization: Bearer tok"},
			check: func(t *testing.T, input *FetchInput) {
				if input.Headers["Authorization"] != "Bearer tok" {
					t.Fatalf("Header = %q, want bearer token", input.Headers["Authorization"])
				}
			},
		},
		{
			name: "multiple headers",
			argv: []string{"users", "-H", "X-A: 1", "-H", "X-B: 2"},
			check: func(t *testing.T, input *FetchInput) {
				if input.Headers["X-A"] != "1" || input.Headers["X-B"] != "2" {
					t.Fatalf("Headers = %#v, want both headers", input.Headers)
				}
			},
		},
		{
			name: "unknown long flags become query params",
			argv: []string{"users", "--limit", "5", "--sort", "name"},
			check: func(t *testing.T, input *FetchInput) {
				if input.Query["limit"] != "5" || input.Query["sort"] != "name" {
					t.Fatalf("Query = %#v, want limit and sort", input.Query)
				}
			},
		},
		{
			name: "--key=value becomes query param",
			argv: []string{"users", "--limit=5"},
			check: func(t *testing.T, input *FetchInput) {
				if input.Query["limit"] != "5" {
					t.Fatalf("Query = %#v, want limit=5", input.Query)
				}
			},
		},
		{name: "--method as last token errors", argv: []string{"users", "--method"}, wantErr: "missing value for --method"},
		{name: "-X as last token errors", argv: []string{"users", "-X"}, wantErr: "missing value for -X"},
		{name: "--header as last token errors", argv: []string{"users", "--header"}, wantErr: "missing value for --header"},
		{name: "--limit as last token errors", argv: []string{"users", "--limit"}, wantErr: "missing value for --limit"},
		{
			name: "unknown short flag does not swallow next token",
			argv: []string{"users", "-z", "create"},
			check: func(t *testing.T, input *FetchInput) {
				if input.Path != "/users/create" {
					t.Fatalf("Path = %q, want /users/create", input.Path)
				}
			},
		},
		{
			name: "mixed tokens flags and query params",
			argv: []string{"users", "42", "--limit", "5", "-X", "POST", "-d", `{"x":1}`, "-H", "Auth: tok"},
			check: func(t *testing.T, input *FetchInput) {
				if input.Path != "/users/42" ||
					input.Method != http.MethodPost ||
					input.Body != `{"x":1}` ||
					input.Query["limit"] != "5" ||
					input.Headers["Auth"] != "tok" {
					t.Fatalf("Input = %#v, want mixed parse result", input)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input, err := ParseArgv(tt.argv)
			if tt.wantErr != "" {
				if err == nil || err.Error() != tt.wantErr {
					t.Fatalf("ParseArgv() error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseArgv() error = %v", err)
			}
			tt.check(t, input)
		})
	}
}

func TestFetchBuildRequest(t *testing.T) {
	t.Run("builds GET request with path", func(t *testing.T) {
		req := mustBuildFetchRequest(t, []string{"users"})
		if req.Method != http.MethodGet || req.URL.Path != "/users" {
			t.Fatalf("request = %s %s, want GET /users", req.Method, req.URL.Path)
		}
	})

	t.Run("builds request with query params", func(t *testing.T) {
		req := mustBuildFetchRequest(t, []string{"users", "--limit", "5"})
		if req.URL.Query().Get("limit") != "5" {
			t.Fatalf("query = %s, want limit=5", req.URL.RawQuery)
		}
	})

	t.Run("builds POST request with body", func(t *testing.T) {
		req := mustBuildFetchRequest(t, []string{"users", "-X", "POST", "-d", `{"name":"Bob"}`})
		if req.Method != http.MethodPost {
			t.Fatalf("Method = %q, want POST", req.Method)
		}
	})

	t.Run("builds request with headers", func(t *testing.T) {
		req := mustBuildFetchRequest(t, []string{"users", "-H", "X-Api-Key: secret"})
		if req.Header.Get("X-Api-Key") != "secret" {
			t.Fatalf("header = %q, want secret", req.Header.Get("X-Api-Key"))
		}
	})
}

func TestFetchParseResponse(t *testing.T) {
	tests := []struct {
		name   string
		resp   *http.Response
		wantOK bool
		status int
		data   any
	}{
		{
			name:   "parses JSON response",
			resp:   responseWithBody(200, "application/json", `{"ok":true}`),
			wantOK: true,
			status: 200,
			data:   map[string]any{"ok": true},
		},
		{
			name:   "parses text response",
			resp:   responseWithBody(200, "text/plain", "hello world"),
			wantOK: true,
			status: 200,
			data:   "hello world",
		},
		{
			name:   "error status is not ok",
			resp:   responseWithBody(404, "application/json", `{"message":"not found"}`),
			wantOK: false,
			status: 404,
			data:   map[string]any{"message": "not found"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			output, err := ParseResponse(tt.resp)
			if err != nil {
				t.Fatalf("ParseResponse() error = %v", err)
			}
			if output.OK != tt.wantOK || output.Status != tt.status || !reflect.DeepEqual(output.Data, tt.data) {
				t.Fatalf("ParseResponse() = %#v, want ok=%v status=%d data=%#v", output, tt.wantOK, tt.status, tt.data)
			}
		})
	}
}

func TestFetchRoundTrip(t *testing.T) {
	app := testFetchApp()

	tests := []struct {
		name   string
		argv   []string
		status int
		data   any
	}{
		{
			name:   "GET /users",
			argv:   []string{"users"},
			status: 200,
			data: map[string]any{
				"users": []any{map[string]any{"id": float64(1), "name": "Alice"}},
				"limit": float64(10),
			},
		},
		{
			name:   "GET /users with limit",
			argv:   []string{"users", "--limit", "5"},
			status: 200,
			data: map[string]any{
				"users": []any{map[string]any{"id": float64(1), "name": "Alice"}},
				"limit": float64(5),
			},
		},
		{name: "GET /users/:id", argv: []string{"users", "42"}, status: 200, data: map[string]any{"id": float64(42), "name": "Alice"}},
		{name: "POST /users with body", argv: []string{"users", "-X", "POST", "-d", `{"name":"Bob"}`}, status: 201, data: map[string]any{"created": true, "name": "Bob"}},
		{name: "POST /users with implicit method", argv: []string{"users", "--body", `{"name":"Eve"}`}, status: 201, data: map[string]any{"created": true, "name": "Eve"}},
		{name: "DELETE /users/:id", argv: []string{"users", "1", "--method", "DELETE"}, status: 200, data: map[string]any{"deleted": true, "id": float64(1)}},
		{name: "GET /health", argv: []string{"health"}, status: 200, data: map[string]any{"ok": true}},
		{name: "GET /error is 404", argv: []string{"error"}, status: 404, data: map[string]any{"message": "not found"}},
		{name: "GET /text returns plain text", argv: []string{"text"}, status: 200, data: "hello world"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			res := app.ServeHTTP(mustBuildFetchRequest(t, tt.argv))
			output, err := ParseResponse(res)
			if err != nil {
				t.Fatalf("ParseResponse() error = %v", err)
			}
			if output.Status != tt.status || !reflect.DeepEqual(output.Data, tt.data) {
				t.Fatalf("output = %#v, want status=%d data=%#v", output, tt.status, tt.data)
			}
		})
	}

	t.Run("custom headers pass through", func(t *testing.T) {
		req := mustBuildFetchRequest(t, []string{"users", "-H", "X-Custom: hello"})
		if req.Header.Get("X-Custom") != "hello" {
			t.Fatalf("header = %q, want hello", req.Header.Get("X-Custom"))
		}
		output, err := ParseResponse(app.ServeHTTP(req))
		if err != nil {
			t.Fatalf("ParseResponse() error = %v", err)
		}
		if !output.OK {
			t.Fatalf("output.OK = false, want true")
		}
	})

	t.Run("streaming NDJSON response", func(t *testing.T) {
		res := app.ServeHTTP(mustBuildFetchRequest(t, []string{"stream"}))
		if !IsStreamingResponse(res) {
			t.Fatalf("IsStreamingResponse() = false, want true")
		}
		stream, err := ParseStreamingResponse(res)
		if err != nil {
			t.Fatalf("ParseStreamingResponse() error = %v", err)
		}
		chunks := []any{}
		for chunk := range stream {
			chunks = append(chunks, chunk)
		}
		want := []any{
			map[string]any{"progress": float64(1)},
			map[string]any{"progress": float64(2)},
		}
		if !reflect.DeepEqual(chunks, want) {
			t.Fatalf("chunks = %#v, want %#v", chunks, want)
		}
	})
}

func TestFetchUtilitiesAndHandler(t *testing.T) {
	input := mustParseFetch(t, []string{"users", "1", "--method", "post", "--header", "X-Test: yes", "--body", `{"name":"alice"}`})
	req, err := BuildRequest(input)
	if err != nil {
		t.Fatalf("BuildRequest() error = %v", err)
	}
	if req.Method != http.MethodPost || req.Header.Get("X-Test") != "yes" {
		t.Fatalf("request = %#v headers=%v", req, req.Header)
	}

	cli := New("api")
	cli.Command("users", &CommandDef{
		ArgsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"id": {Type: "string"},
			},
			Required: []string{"id"},
		},
		Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"id": ctx.Args["id"]}, nil
		},
	})
	resp := cli.Fetch(mustRequest(t, "GET", "/users/123", nil))
	output, err := ParseResponse(resp)
	if err != nil {
		t.Fatalf("ParseResponse() error = %v", err)
	}
	if output.Status != 200 || !strings.Contains(mustJSON(t, output.Data), `"id":"123"`) {
		t.Fatalf("output = %#v", output)
	}

	resp = cli.Fetch(mustRequest(t, "POST", "/mcp", strings.NewReader(`{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`)))
	output, err = ParseResponse(resp)
	if err != nil {
		t.Fatalf("ParseResponse(mcp) error = %v", err)
	}
	if output.Status != 200 || !strings.Contains(mustJSON(t, output.Data), `"tools"`) {
		t.Fatalf("mcp output = %#v", output)
	}
}

type fetchTestApp struct {
	handler http.Handler
}

func (app fetchTestApp) ServeHTTP(req *http.Request) *http.Response {
	rec := httptest.NewRecorder()
	app.handler.ServeHTTP(rec, req)
	return rec.Result()
}

func testFetchApp() fetchTestApp {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		segments := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
		if r.URL.Path == "/users" && r.Method == http.MethodGet {
			limit := 10
			if raw := r.URL.Query().Get("limit"); raw != "" {
				if n, err := strconv.Atoi(raw); err == nil {
					limit = n
				}
			}
			writeFetchJSON(w, 200, map[string]any{
				"users": []map[string]any{{"id": 1, "name": "Alice"}},
				"limit": limit,
			})
			return
		}
		if r.URL.Path == "/users" && r.Method == http.MethodPost {
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			writeFetchJSON(w, 201, map[string]any{"created": true, "name": body["name"]})
			return
		}
		if len(segments) == 2 && segments[0] == "users" && r.Method == http.MethodGet {
			id, _ := strconv.Atoi(segments[1])
			writeFetchJSON(w, 200, map[string]any{"id": id, "name": "Alice"})
			return
		}
		if len(segments) == 2 && segments[0] == "users" && r.Method == http.MethodDelete {
			id, _ := strconv.Atoi(segments[1])
			writeFetchJSON(w, 200, map[string]any{"deleted": true, "id": id})
			return
		}
		switch r.URL.Path {
		case "/health":
			writeFetchJSON(w, 200, map[string]any{"ok": true})
		case "/error":
			writeFetchJSON(w, 404, map[string]any{"message": "not found"})
		case "/text":
			w.WriteHeader(200)
			_, _ = w.Write([]byte("hello world"))
		case "/stream":
			w.Header().Set("Content-Type", "application/x-ndjson")
			w.WriteHeader(200)
			_, _ = w.Write([]byte("{\"progress\":1}\n{\"progress\":2}\n"))
		default:
			writeFetchJSON(w, 404, map[string]any{"message": "not found"})
		}
	})
	return fetchTestApp{handler: handler}
}

func mustParseFetch(t *testing.T, argv []string) *FetchInput {
	t.Helper()
	input, err := ParseArgv(argv)
	if err != nil {
		t.Fatalf("ParseArgv(%v) error = %v", argv, err)
	}
	return input
}

func mustBuildFetchRequest(t *testing.T, argv []string) *http.Request {
	t.Helper()
	req, err := BuildRequest(mustParseFetch(t, argv))
	if err != nil {
		t.Fatalf("BuildRequest() error = %v", err)
	}
	return req
}

func responseWithBody(status int, contentType string, body string) *http.Response {
	header := http.Header{}
	if contentType != "" {
		header.Set("Content-Type", contentType)
	}
	return &http.Response{
		StatusCode: status,
		Header:     header,
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func writeFetchJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}
