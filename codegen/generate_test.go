package codegen

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateSource(t *testing.T) {
	dir := t.TempDir()
	args := filepath.Join(dir, "args.json")
	if err := os.WriteFile(args, []byte(`{
		"type": "object",
		"properties": {
			"name": { "type": "string" },
			"mode": { "type": "string", "enum": ["fast", "safe"] },
			"profile": {
				"type": "object",
				"properties": { "email": { "type": "string" } }
			},
			"items": {
				"type": "array",
				"items": {
					"type": "object",
					"properties": { "id": { "type": "integer" } }
				}
			}
		},
		"required": ["name"]
	}`), 0o644); err != nil {
		t.Fatal(err)
	}

	src, err := GenerateSource(&Config{
		Package: "demo",
		Commands: []CommandConfig{{
			Name:        "greet",
			Description: "Greet someone",
			Args:        args,
			Handler:     "Greet",
		}},
	})
	if err != nil {
		t.Fatalf("GenerateSource() error = %v", err)
	}
	text := string(src)
	for _, want := range []string{
		"type GreetArgs struct",
		"Name    string",
		"type GreetArgsMode string",
		"type GreetArgsProfile struct",
		"type GreetArgsItemsItem struct",
		"func RegisterCommands(cli *incur.Cli)",
		"ArgsSchema:",
		"Handler:",
		"Greet,",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("generated source missing %q:\n%s", want, text)
		}
	}
}
