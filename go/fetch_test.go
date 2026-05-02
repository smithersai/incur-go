package incur

import (
	"net/http"
	"strings"
	"testing"
)

func TestFetchUtilitiesAndHandler(t *testing.T) {
	input := ParseArgv([]string{"users/1", "--method", "post", "--header", "X-Test: yes", "--body", `{"name":"alice"}`})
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
