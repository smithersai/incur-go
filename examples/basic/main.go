package main

import (
	"os"
	"strings"

	incur "github.com/smithersai/incur"
)

func main() {
	if err := newCLI().Serve(os.Args[1:]); err != nil {
		os.Exit(1)
	}
}

func newCLI() *incur.Cli {
	cli := incur.New("hello",
		incur.WithDescription("Example incur-go CLI"),
		incur.WithVersion("0.1.0"),
	)
	cli.Command("greet", &incur.CommandDef{
		Description: "Greet a person",
		ArgsSchema: &incur.JSONSchema{
			Type: "object",
			Properties: map[string]*incur.JSONSchema{
				"name": {Type: "string", Description: "Name to greet"},
			},
			Required: []string{"name"},
		},
		OptionsSchema: &incur.JSONSchema{
			Type: "object",
			Properties: map[string]*incur.JSONSchema{
				"shout": {Type: "boolean", Description: "Uppercase the greeting"},
			},
		},
		Handler: func(ctx *incur.CommandContext) (any, error) {
			message := "hello " + ctx.Args["name"].(string)
			if ctx.Options["shout"] == true {
				message = strings.ToUpper(message)
			}
			return map[string]any{"message": message}, nil
		},
	})
	return cli
}
