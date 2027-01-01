// Command stock is the checked example used by the incur-go videos.
package main

import (
	"os"

	"github.com/smithersai/incur"
)

var onHand = map[string]int{"bolt": 3, "nut": 40}

func main() {
	if err := newCLI(nil).Serve(os.Args[1:]); err != nil {
		os.Exit(1)
	}
}

// newCLI builds the CLI. onCall, when set, runs inside the handler (tests only).
func newCLI(onCall func()) *incur.Cli {
	cli := incur.New("stock",
		incur.WithDescription("Track shop stock"),
		incur.WithVersion("0.1.0"))

	cli.Command("check", &incur.CommandDef{
		Description: "Check one item",
		ArgsSchema: &incur.JSONSchema{
			Type: "object",
			Properties: map[string]*incur.JSONSchema{
				"sku": {Type: "string", Description: "Item to check"},
			},
			Required: []string{"sku"},
		},
		OptionsSchema: &incur.JSONSchema{
			Type: "object",
			Properties: map[string]*incur.JSONSchema{
				"min": {
					Type: "integer", Default: 5,
					Description: "Reorder below this",
				},
			},
		},
		Handler: func(ctx *incur.CommandContext) (any, error) {
			if onCall != nil {
				onCall()
			}
			return check(ctx)
		},
	})
	return cli
}

func check(ctx *incur.CommandContext) (any, error) {
	sku := ctx.Args["sku"].(string)
	qty, ok := onHand[sku]
	if !ok {
		return ctx.Error(incur.ErrorOpts{
			Code: "UNKNOWN_SKU", Message: "no item named " + sku,
		}), nil
	}
	low := qty < toInt(ctx.Options["min"])
	return map[string]any{"sku": sku, "onHand": qty, "low": low}, nil
}

// toInt accepts the integer shapes argv, JSON and schema defaults can produce.
func toInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	}
	return 0
}
