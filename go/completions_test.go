package incur

import (
	"strings"
	"testing"
)

func TestCompletions_RegisterCompleteFormat(t *testing.T) {
	if got := Register(ShellBash, "tool"); !strings.Contains(got, "complete") {
		t.Fatalf("Register(bash) = %q", got)
	}
	cli := New("tool")
	cli.Command("build", &CommandDef{
		Description: "Build project",
		OptionsSchema: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"target": {Type: "string", Enum: []any{"dev", "prod"}},
				"watch":  {Type: "boolean", Description: "Watch files"},
			},
		},
		Alias: map[string]string{"watch": "w"},
	})
	candidates := Complete(cli.commands, nil, []string{"tool", "build", "--"}, 2)
	if len(candidates) < 2 {
		t.Fatalf("option candidates = %#v", candidates)
	}
	values := Complete(cli.commands, nil, []string{"tool", "build", "--target", "p"}, 3)
	if len(values) != 1 || values[0].Value != "prod" {
		t.Fatalf("enum candidates = %#v", values)
	}
	if got := FormatCandidates(ShellFish, []Candidate{{Value: "build", Description: "Build"}}); got != "build\tBuild" {
		t.Fatalf("FormatCandidates(fish) = %q", got)
	}
}
