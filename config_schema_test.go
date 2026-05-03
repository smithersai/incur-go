package incur

import (
	"reflect"
	"sort"
	"testing"
)

func TestConfigSchemaFromCli(t *testing.T) {
	t.Run("generates schema for root options and leaf commands", func(t *testing.T) {
		cli := New("test", WithRootCommand(&CommandDef{
			OptionsSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"verbose": {Type: "boolean", Default: false},
				},
				AdditionalProperties: false,
			},
		}))
		cli.Command("echo", &CommandDef{
			OptionsSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"prefix": {Type: "string", Default: ""},
					"upper":  {Type: "boolean", Default: false},
				},
				AdditionalProperties: false,
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return ctx.Options, nil
			},
		})

		schema := ConfigSchemaFromCli(cli)
		props := schema["properties"].(map[string]any)
		if props["$schema"] == nil || props["options"] == nil || props["commands"] == nil {
			t.Fatalf("schema properties = %#v, want $schema/options/commands", props)
		}
		echo := commandConfigSchema(t, schema, "echo")
		echoProps := echo["properties"].(map[string]any)
		if echoProps["options"] == nil {
			t.Fatalf("echo schema = %#v, want options", echo)
		}
		if schema["additionalProperties"] != false || echo["additionalProperties"] != false {
			t.Fatalf("schema is not strict: %#v %#v", schema, echo)
		}
	})

	t.Run("generates schema for nested command groups", func(t *testing.T) {
		project := New("project")
		project.Command("list", &CommandDef{
			OptionsSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"label": {Type: "array", Items: &JSONSchema{Type: "string"}, Default: []any{}},
					"limit": {Type: "number", Default: 10},
				},
				AdditionalProperties: false,
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return ctx.Options, nil
			},
		})
		cli := New("test")
		cli.Group("project", project)

		projectSchema := commandConfigSchema(t, ConfigSchemaFromCli(cli), "project")
		props := projectSchema["properties"].(map[string]any)
		commands := props["commands"].(map[string]any)
		children := commands["properties"].(map[string]any)
		list := children["list"].(map[string]any)
		listProps := list["properties"].(map[string]any)
		if listProps["options"] == nil {
			t.Fatalf("list schema = %#v, want options", list)
		}
	})

	t.Run("returns schema with only $schema for cli with no commands", func(t *testing.T) {
		got := ConfigSchemaFromCli(New("test"))
		want := map[string]any{
			"type":                 "object",
			"additionalProperties": false,
			"properties": map[string]any{
				"$schema": map[string]any{"type": "string"},
			},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("ConfigSchemaFromCli() = %#v, want %#v", got, want)
		}
	})

	t.Run("skips fetch gateway commands", func(t *testing.T) {
		cli := New("test")
		cli.Command("echo", &CommandDef{
			OptionsSchema: &JSONSchema{
				Type: "object",
				Properties: map[string]*JSONSchema{
					"prefix": {Type: "string", Default: ""},
				},
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return ctx.Options, nil
			},
		})
		cli.Command("api", &CommandDef{Description: "API gateway", FetchHandler: true})

		commands := ConfigSchemaFromCli(cli)["properties"].(map[string]any)["commands"].(map[string]any)
		keys := sortedAnyKeys(commands["properties"].(map[string]any))
		if !reflect.DeepEqual(keys, []string{"echo"}) {
			t.Fatalf("command keys = %#v, want echo only", keys)
		}
	})

	t.Run("includes commands without options as empty objects", func(t *testing.T) {
		cli := New("test")
		cli.Command("ping", &CommandDef{Handler: func(ctx *CommandContext) (any, error) {
			return "pong", nil
		}})

		ping := commandConfigSchema(t, ConfigSchemaFromCli(cli), "ping")
		if _, ok := ping["properties"]; ok {
			t.Fatalf("ping schema = %#v, want no properties", ping)
		}
		if ping["type"] != "object" || ping["additionalProperties"] != false {
			t.Fatalf("ping schema = %#v, want strict empty object", ping)
		}
	})
}

func commandConfigSchema(t *testing.T, schema map[string]any, name string) map[string]any {
	t.Helper()
	props := schema["properties"].(map[string]any)
	commands := props["commands"].(map[string]any)
	commandProps := commands["properties"].(map[string]any)
	item, ok := commandProps[name].(map[string]any)
	if !ok {
		t.Fatalf("command %q missing from %#v", name, commandProps)
	}
	return item
}

func sortedAnyKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
