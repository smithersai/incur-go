package incur

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
)

func TestGenerateCommandsFromOpenAPI(t *testing.T) {
	spec := &openapi3.T{
		OpenAPI: "3.0.0",
		Paths: openapi3.NewPaths(openapi3.WithPath("/users/{id}", &openapi3.PathItem{
			Get: &openapi3.Operation{
				OperationID: "get user",
				Summary:     "Get user",
				Parameters: openapi3.Parameters{
					&openapi3.ParameterRef{Value: &openapi3.Parameter{
						Name:     "id",
						In:       "path",
						Required: true,
						Schema:   &openapi3.SchemaRef{Value: &openapi3.Schema{Type: &openapi3.Types{"string"}}},
					}},
					&openapi3.ParameterRef{Value: &openapi3.Parameter{
						Name:   "active",
						In:     "query",
						Schema: &openapi3.SchemaRef{Value: &openapi3.Schema{Type: &openapi3.Types{"boolean"}}},
					}},
				},
			},
		})),
	}
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"path":"` + r.URL.Path + `","query":"` + r.URL.RawQuery + `"}`))
	})
	commands, err := GenerateCommands(spec, handler, OpenAPIOptions{})
	if err != nil {
		t.Fatalf("GenerateCommands() error = %v", err)
	}
	cmd := commands["get user"]
	if cmd == nil || cmd.ArgsSchema == nil || cmd.OptionsSchema == nil {
		t.Fatalf("command = %#v", cmd)
	}
	if got := cmd.ArgsSchema.ResolveType("id"); got != "string" {
		t.Fatalf("arg type = %q, want string", got)
	}
	if got := cmd.OptionsSchema.ResolveType("active"); got != "boolean" {
		t.Fatalf("option type = %q, want boolean", got)
	}
	result, err := Execute(cmd, ExecuteOptions{Mode: ParseModeFlat, Params: map[string]any{"id": "1", "active": true}})
	if err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if !strings.Contains(mustJSON(t, result.Data), `"/users/1"`) {
		t.Fatalf("data = %#v", result.Data)
	}
}

func TestOpenAPIIntegrationParity(t *testing.T) {
	spec := parityOpenAPISpec()
	handler := parityOpenAPIHandler()

	t.Run("generates command entries from spec", func(t *testing.T) {
		commands, err := GenerateCommands(spec, handler, OpenAPIOptions{})
		if err != nil {
			t.Fatalf("GenerateCommands() error = %v", err)
		}
		for _, name := range []string{"listUsers", "createUser", "getUser", "deleteUser", "healthCheck", "updateUser"} {
			if commands[name] == nil {
				t.Fatalf("command %q missing from %#v", name, commands)
			}
		}
		if commands["listUsers"].Description != "List users" {
			t.Fatalf("description = %q", commands["listUsers"].Description)
		}
		if commands["listUsers"].OptionsSchema.Properties["limit"].Description != "Max results" {
			t.Fatalf("limit schema = %#v", commands["listUsers"].OptionsSchema.Properties["limit"])
		}
	})

	t.Run("GET POST DELETE PUT and help through CLI", func(t *testing.T) {
		cli := openAPIParityCli(t, spec, handler)
		cases := []struct {
			name string
			argv []string
			want []string
		}{
			{name: "list", argv: []string{"api", "listUsers"}, want: []string{"Alice"}},
			{name: "get", argv: []string{"api", "getUser", "42"}, want: []string{"id: 42", "name: Alice"}},
			{name: "create", argv: []string{"api", "createUser", "--name", "Bob"}, want: []string{"created: true", "name: Bob"}},
			{name: "delete", argv: []string{"api", "deleteUser", "1"}, want: []string{"deleted: true", "id: 1"}},
			{name: "update", argv: []string{"api", "updateUser", "1", "--name", "Updated"}, want: []string{"id: 1", "name: Updated"}},
			{name: "health", argv: []string{"api", "healthCheck"}, want: []string{"ok: true"}},
			{name: "group help", argv: []string{"api", "--help"}, want: []string{"listUsers", "createUser", "getUser", "deleteUser", "healthCheck", "updateUser"}},
			{name: "command help", argv: []string{"api", "getUser", "--help"}, want: []string{"id", "Get a user by ID"}},
			{name: "create help", argv: []string{"api", "createUser", "--help"}, want: []string{"Options:", "--name", "--active"}},
			{name: "update help", argv: []string{"api", "updateUser", "--help"}, want: []string{"Arguments:", "id", "Options:", "--name", "--active"}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				var out strings.Builder
				if err := cli.ServeWithOptions(tc.argv, ServeOptions{Stdout: &out}); err != nil {
					t.Fatalf("ServeWithOptions(%v) error = %v\n%s", tc.argv, err, out.String())
				}
				assertOutputContainsAll(t, out.String(), tc.want)
			})
		}
	})

	t.Run("query and body coercion in JSON mode", func(t *testing.T) {
		cli := openAPIParityCli(t, spec, handler)
		var out strings.Builder
		if err := cli.ServeWithOptions([]string{"api", "listUsers", "--limit", "5", "--format", "json"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		var got map[string]any
		if err := json.Unmarshal([]byte(out.String()), &got); err != nil {
			t.Fatalf("json.Unmarshal() error = %v\n%s", err, out.String())
		}
		if got["limit"] != float64(5) {
			t.Fatalf("listUsers output = %#v", got)
		}

		out.Reset()
		if err := cli.ServeWithOptions([]string{"api", "updateUser", "1", "--name", "Updated", "--active", "true", "--format", "json"}, ServeOptions{Stdout: &out}); err != nil {
			t.Fatalf("ServeWithOptions(update) error = %v", err)
		}
		if err := json.Unmarshal([]byte(out.String()), &got); err != nil {
			t.Fatalf("json.Unmarshal(update) error = %v\n%s", err, out.String())
		}
		if got["id"] != float64(1) || got["name"] != "Updated" || got["active"] != true {
			t.Fatalf("update output = %#v", got)
		}
	})

	t.Run("missing required path param returns validation error", func(t *testing.T) {
		cli := openAPIParityCli(t, spec, handler)
		var out strings.Builder
		err := cli.ServeWithOptions([]string{"api", "getUser"}, ServeOptions{Stdout: &out})
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want validation error")
		}
		assertOutputContainsAll(t, out.String(), []string{"VALIDATION_ERROR"})
	})

	t.Run("non-2xx OpenAPI responses become command errors", func(t *testing.T) {
		errorHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(http.StatusLocked)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "resource locked"})
		})
		commands, err := GenerateCommands(&openapi3.T{
			OpenAPI: "3.0.0",
			Paths: openapi3.NewPaths(openapi3.WithPath("/locked", &openapi3.PathItem{
				Get: &openapi3.Operation{OperationID: "locked", Summary: "Locked"},
			})),
		}, errorHandler, OpenAPIOptions{})
		if err != nil {
			t.Fatalf("GenerateCommands() error = %v", err)
		}
		result, err := Execute(commands["locked"], ExecuteOptions{Mode: ParseModeFlat})
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		if result.OK || result.Error == nil || result.Error.Code != "HTTP_423" || result.Error.Message != "resource locked" {
			t.Fatalf("result = %#v, want HTTP error result", result)
		}
	})

	t.Run("non-GET operations preserve query params outside JSON body", func(t *testing.T) {
		spec := &openapi3.T{
			OpenAPI: "3.0.0",
			Paths: openapi3.NewPaths(openapi3.WithPath("/search", &openapi3.PathItem{
				Post: &openapi3.Operation{
					OperationID: "search",
					Parameters: openapi3.Parameters{&openapi3.ParameterRef{Value: &openapi3.Parameter{
						Name:   "limit",
						In:     "query",
						Schema: &openapi3.SchemaRef{Value: &openapi3.Schema{Type: &openapi3.Types{"number"}}},
					}}},
					RequestBody: &openapi3.RequestBodyRef{Value: &openapi3.RequestBody{Content: openapi3.Content{
						"application/json": &openapi3.MediaType{Schema: &openapi3.SchemaRef{Value: &openapi3.Schema{
							Type:       &openapi3.Types{"object"},
							Properties: openapi3.Schemas{"name": &openapi3.SchemaRef{Value: &openapi3.Schema{Type: &openapi3.Types{"string"}}}},
						}}},
					}}},
				},
			})),
		}
		handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			_ = json.NewEncoder(w).Encode(map[string]any{
				"limit": r.URL.Query().Get("limit"),
				"body":  body,
			})
		})
		commands, err := GenerateCommands(spec, handler, OpenAPIOptions{})
		if err != nil {
			t.Fatalf("GenerateCommands() error = %v", err)
		}
		result, err := Execute(commands["search"], ExecuteOptions{Mode: ParseModeFlat, Params: map[string]any{"limit": 5, "name": "Ada"}})
		if err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		data := result.Data.(map[string]any)
		body := data["body"].(map[string]any)
		if data["limit"] != "5" || body["name"] != "Ada" {
			t.Fatalf("data = %#v, want query limit and body name", data)
		}
		if _, ok := body["limit"]; ok {
			t.Fatalf("query param leaked into body: %#v", body)
		}
	})

	t.Run("base path prepends to generated request paths", func(t *testing.T) {
		prefixed := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			switch {
			case r.Method == http.MethodGet && r.URL.Path == "/api/users":
				limit := 0
				_, _ = fmt.Sscanf(r.URL.Query().Get("limit"), "%d", &limit)
				_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{{"name": "Alice"}}, "limit": limit})
			case r.Method == http.MethodGet && r.URL.Path == "/api/users/42":
				_ = json.NewEncoder(w).Encode(map[string]any{"id": 42, "name": "Alice"})
			case r.Method == http.MethodPost && r.URL.Path == "/api/users":
				var body map[string]any
				_ = json.NewDecoder(r.Body).Decode(&body)
				_ = json.NewEncoder(w).Encode(map[string]any{"created": true, "name": body["name"]})
			case r.Method == http.MethodGet && r.URL.Path == "/api/health":
				_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
			default:
				w.WriteHeader(http.StatusNotFound)
				_ = json.NewEncoder(w).Encode(map[string]any{"path": r.URL.Path})
			}
		})
		commands, err := GenerateCommands(spec, prefixed, OpenAPIOptions{BasePath: "/api"})
		if err != nil {
			t.Fatalf("GenerateCommands() error = %v", err)
		}
		api := New("api")
		for name, def := range commands {
			api.Command(name, def)
		}
		cli := New("test")
		cli.Group("api", api)

		cases := []struct {
			argv []string
			want []string
		}{
			{[]string{"api", "listUsers", "--limit", "5"}, []string{"Alice", "limit: 5"}},
			{[]string{"api", "getUser", "42"}, []string{"id: 42", "name: Alice"}},
			{[]string{"api", "createUser", "--name", "Bob"}, []string{"created: true", "name: Bob"}},
			{[]string{"api", "healthCheck"}, []string{"ok: true"}},
		}
		for _, tc := range cases {
			var out strings.Builder
			if err := cli.ServeWithOptions(tc.argv, ServeOptions{Stdout: &out}); err != nil {
				t.Fatalf("ServeWithOptions(%v) error = %v\n%s", tc.argv, err, out.String())
			}
			assertOutputContainsAll(t, out.String(), tc.want)
		}
	})
}

func openAPIParityCli(t *testing.T, spec *openapi3.T, handler http.Handler) *Cli {
	t.Helper()
	commands, err := GenerateCommands(spec, handler, OpenAPIOptions{})
	if err != nil {
		t.Fatalf("GenerateCommands() error = %v", err)
	}
	api := New("api")
	for name, def := range commands {
		api.Command(name, def)
	}
	cli := New("test", WithDescription("test"))
	cli.Group("api", api)
	return cli
}

func parityOpenAPISpec() *openapi3.T {
	stringSchema := func() *openapi3.SchemaRef {
		return &openapi3.SchemaRef{Value: &openapi3.Schema{Type: &openapi3.Types{"string"}}}
	}
	numberSchema := func(description string) *openapi3.SchemaRef {
		return &openapi3.SchemaRef{Value: &openapi3.Schema{Type: &openapi3.Types{"number"}, Description: description}}
	}
	booleanSchema := func() *openapi3.SchemaRef {
		return &openapi3.SchemaRef{Value: &openapi3.Schema{Type: &openapi3.Types{"boolean"}}}
	}
	userBody := &openapi3.RequestBodyRef{Value: &openapi3.RequestBody{Content: openapi3.Content{
		"application/json": &openapi3.MediaType{Schema: &openapi3.SchemaRef{Value: &openapi3.Schema{
			Type: &openapi3.Types{"object"},
			Properties: openapi3.Schemas{
				"name":   stringSchema(),
				"active": booleanSchema(),
			},
			Required: []string{"name"},
		}}},
	}}}

	idParam := func() *openapi3.ParameterRef {
		return &openapi3.ParameterRef{Value: &openapi3.Parameter{Name: "id", In: "path", Required: true, Description: "User ID", Schema: stringSchema()}}
	}

	return &openapi3.T{
		OpenAPI: "3.0.0",
		Paths: openapi3.NewPaths(
			openapi3.WithPath("/users", &openapi3.PathItem{
				Get: &openapi3.Operation{
					OperationID: "listUsers",
					Summary:     "List users",
					Parameters: openapi3.Parameters{&openapi3.ParameterRef{Value: &openapi3.Parameter{
						Name:        "limit",
						In:          "query",
						Description: "Max results",
						Schema:      numberSchema("Max results"),
					}}},
				},
				Post: &openapi3.Operation{OperationID: "createUser", Summary: "Create a user", RequestBody: userBody},
			}),
			openapi3.WithPath("/users/{id}", &openapi3.PathItem{
				Get:    &openapi3.Operation{OperationID: "getUser", Summary: "Get a user by ID", Parameters: openapi3.Parameters{idParam()}},
				Delete: &openapi3.Operation{OperationID: "deleteUser", Summary: "Delete a user", Parameters: openapi3.Parameters{idParam()}},
				Put:    &openapi3.Operation{OperationID: "updateUser", Summary: "Update a user", Parameters: openapi3.Parameters{idParam()}, RequestBody: userBody},
			}),
			openapi3.WithPath("/health", &openapi3.PathItem{
				Get: &openapi3.Operation{OperationID: "healthCheck", Summary: "Health check"},
			}),
		),
	}
}

func parityOpenAPIHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/users":
			limit := 0
			if raw := r.URL.Query().Get("limit"); raw != "" {
				_, _ = fmt.Sscanf(raw, "%d", &limit)
			}
			_ = json.NewEncoder(w).Encode(map[string]any{"items": []map[string]any{{"id": 1, "name": "Alice"}}, "limit": limit})
		case r.Method == http.MethodPost && r.URL.Path == "/users":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			_ = json.NewEncoder(w).Encode(map[string]any{"created": true, "name": body["name"]})
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/users/"):
			id := 0
			_, _ = fmt.Sscanf(strings.TrimPrefix(r.URL.Path, "/users/"), "%d", &id)
			_ = json.NewEncoder(w).Encode(map[string]any{"id": id, "name": "Alice"})
		case r.Method == http.MethodDelete && strings.HasPrefix(r.URL.Path, "/users/"):
			id := 0
			_, _ = fmt.Sscanf(strings.TrimPrefix(r.URL.Path, "/users/"), "%d", &id)
			_ = json.NewEncoder(w).Encode(map[string]any{"deleted": true, "id": id})
		case r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/users/"):
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			id := strings.TrimPrefix(r.URL.Path, "/users/")
			_ = json.NewEncoder(w).Encode(map[string]any{"id": 1, "name": body["name"], "active": body["active"], "pathId": id})
		case r.Method == http.MethodGet && r.URL.Path == "/health":
			_ = json.NewEncoder(w).Encode(map[string]any{"ok": true})
		default:
			w.WriteHeader(http.StatusNotFound)
			_ = json.NewEncoder(w).Encode(map[string]any{"error": "not found"})
		}
	})
}
