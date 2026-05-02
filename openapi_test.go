package incur

import (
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
