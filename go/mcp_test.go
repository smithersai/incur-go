package incur

import (
	"encoding/json"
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
	if result.IsError || !strings.Contains(result.Content[0].Text, `"verbose": true`) {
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
	if !strings.Contains(result.Content[0].Text, `"n": 2`) {
		t.Fatalf("stream result = %#v", result)
	}
}
