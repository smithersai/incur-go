package incur

import "testing"

func TestCliCreateAndCommandParity(t *testing.T) {
	t.Run("new returns cli instance with name", func(t *testing.T) {
		cli := New("test")
		if cli.Name() != "test" {
			t.Fatalf("Name() = %q, want test", cli.Name())
		}
	})

	t.Run("accepts version and description options", func(t *testing.T) {
		cli := New("test", WithVersion("1.0.0"), WithDescription("A test CLI"))
		if cli.name != "test" || cli.version != "1.0.0" || cli.description != "A test CLI" {
			t.Fatalf("cli = %#v", cli)
		}
	})

	t.Run("registers a command and is chainable", func(t *testing.T) {
		cli := New("test")
		result := cli.Command("greet", &CommandDef{
			ArgsSchema: &JSONSchema{
				Type:       "object",
				Properties: map[string]*JSONSchema{"name": {Type: "string"}},
				Required:   []string{"name"},
			},
			Handler: func(ctx *CommandContext) (any, error) {
				return map[string]any{"message": "hello " + ctx.Args["name"].(string)}, nil
			},
		})
		if result != cli {
			t.Fatal("Command() did not return receiver")
		}
		if cli.commands["greet"] == nil {
			t.Fatal("greet command was not registered")
		}
	})
}
