package incur

import (
	"strings"
	"testing"
)

func TestTypegenFromCli(t *testing.T) {
	t.Run("simple commands with args and options", func(t *testing.T) {
		cli := New("test")
		cli.Command("get", &CommandDef{
			ArgsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"id": {Type: "number"}},
				Required:   []string{"id"},
			},
			Handler: func(ctx *CommandContext) (any, error) { return map[string]any{}, nil },
		})
		cli.Command("list", &CommandDef{
			OptionsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"limit": {Type: "number"}},
				Required:   []string{"limit"},
			},
			Handler: func(ctx *CommandContext) (any, error) { return map[string]any{}, nil },
		})
		got, err := TypegenFromCli(cli)
		if err != nil {
			t.Fatalf("TypegenFromCli() error = %v", err)
		}
		want := "declare module 'incur' {\n" +
			"  interface Register {\n" +
			"    commands: {\n" +
			"      'get': { args: { id: number }; options: {} }\n" +
			"      'list': { args: {}; options: { limit: number } }\n" +
			"    }\n" +
			"  }\n" +
			"}\n"
		if got != want {
			t.Fatalf("typegen =\n%s\nwant:\n%s", got, want)
		}
	})

	t.Run("command with no args or options", func(t *testing.T) {
		cli := New("test")
		cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) { return map[string]any{}, nil }})
		got, err := TypegenFromCli(cli)
		if err != nil {
			t.Fatalf("TypegenFromCli() error = %v", err)
		}
		assertOutputContainsAll(t, got, []string{"'ping': { args: {}; options: {} }"})
	})

	t.Run("subcommands use full sorted path", func(t *testing.T) {
		cli := New("test")
		pr := New("pr")
		pr.Command("list", &CommandDef{
			OptionsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"state": {Type: "string"}},
				Required:   []string{"state"},
			},
		})
		pr.Command("create", &CommandDef{
			ArgsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"title": {Type: "string"}},
				Required:   []string{"title"},
			},
		})
		review := New("review")
		review.Command("approve", &CommandDef{
			ArgsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"id": {Type: "number"}},
				Required:   []string{"id"},
			},
		})
		pr.Group("review", review)
		cli.Group("pr", pr)
		cli.Command("ping", &CommandDef{})
		got, err := TypegenFromCli(cli)
		if err != nil {
			t.Fatalf("TypegenFromCli() error = %v", err)
		}
		assertOutputContainsAll(t, got, []string{
			"'ping': { args: {}; options: {} }",
			"'pr create': { args: { title: string }; options: {} }",
			"'pr list': { args: {}; options: { state: string } }",
			"'pr review approve': { args: { id: number }; options: {} }",
		})
		if !strings.Contains(got, "'ping':") || strings.Index(got, "'ping':") > strings.Index(got, "'pr create':") {
			t.Fatalf("commands not sorted:\n%s", got)
		}
	})

	t.Run("commands are sorted alphabetically", func(t *testing.T) {
		cli := New("test")
		cli.Command("zebra", &CommandDef{})
		cli.Command("alpha", &CommandDef{})
		cli.Command("middle", &CommandDef{})
		got, err := TypegenFromCli(cli)
		if err != nil {
			t.Fatalf("TypegenFromCli() error = %v", err)
		}
		alpha := strings.Index(got, "'alpha':")
		middle := strings.Index(got, "'middle':")
		zebra := strings.Index(got, "'zebra':")
		if !(alpha < middle && middle < zebra) {
			t.Fatalf("commands not sorted alphabetically:\n%s", got)
		}
	})

	t.Run("schema type coverage", func(t *testing.T) {
		cli := New("test")
		cli.Command("cmd", &CommandDef{
			OptionsSchema: &JSONSchema{
				Type:     "object",
				Required: []string{"state", "verbose", "tags", "mode", "values", "empty", "config"},
				Properties: map[string]*JSONSchema{
					"state":   {Type: "string", Enum: []any{"open", "closed", "merged"}},
					"verbose": {Type: "boolean"},
					"tags":    {Type: "array", Items: &JSONSchema{Type: "string"}},
					"mode":    {Type: "string", Const: "strict"},
					"values": {
						Type: "array",
						Items: &JSONSchema{AnyOf: []*JSONSchema{
							{Type: "string"},
							{Type: "number"},
						}},
					},
					"empty": {Type: "null"},
					"config": {
						Type:       "object",
						Required:   []string{"host", "port"},
						Properties: map[string]*JSONSchema{"host": {Type: "string"}, "port": {Type: "number"}},
					},
					"optional": {Type: "string"},
				},
			},
		})
		got, err := TypegenFromCli(cli)
		if err != nil {
			t.Fatalf("TypegenFromCli() error = %v", err)
		}
		assertOutputContainsAll(t, got, []string{
			`state: "open" | "closed" | "merged"`,
			"verbose: boolean",
			"tags: string[]",
			`mode: "strict"`,
			"values: (string | number)[]",
			"empty: null",
			"config: { host: string; port: number }",
			"optional?: string",
		})
	})

	t.Run("quotes non-identifier property names", func(t *testing.T) {
		cli := New("test")
		cli.Command("cmd", &CommandDef{
			OptionsSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"user-id": {Type: "string"},
					"2fa":     {Type: "boolean"},
				},
				Required: []string{"user-id"},
			},
		})
		got, err := TypegenFromCli(cli)
		if err != nil {
			t.Fatalf("TypegenFromCli() error = %v", err)
		}
		assertOutputContainsAll(t, got, []string{
			`"user-id": string`,
			`"2fa"?: boolean`,
		})
	})

	t.Run("nil cli returns error", func(t *testing.T) {
		if _, err := TypegenFromCli(nil); err == nil {
			t.Fatal("TypegenFromCli(nil) error = nil")
		}
	})
}
