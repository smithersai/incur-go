// Command ledger is an ordinary CLI on the unmodified incur package.
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/smithersai/incur"
	"github.com/smithersai/incur/experiments/PORT-4039/fixture"
)

func main() {
	charges := incur.New("charges", incur.WithDescription("Charge commands"))
	charges.Command("list", &incur.CommandDef{
		Description: "List all charges, newest first",
		OptionsSchema: &incur.JSONSchema{Type: "object", Properties: map[string]*incur.JSONSchema{
			"rows":  {Type: "integer", Description: "How many charges exist"},
			"drift": {Type: "integer", Description: "New charges that arrive between executions"},
		}},
		Handler: func(ctx *incur.CommandContext) (any, error) {
			extra := intOption(ctx, "drift") * executions()
			list := fixture.Charges(intOption(ctx, "rows"), extra)
			out := make([]map[string]any, len(list))
			for i, c := range list {
				out[i] = map[string]any{
					"id": c.ID, "created": c.Created, "customer": c.Customer, "region": c.Region,
					"status": c.Status, "amount": c.Amount(), "note": c.Note,
				}
			}
			return out, nil
		},
	})
	cli := incur.New("ledger", incur.WithDescription("Synthetic billing CLI"))
	cli.Group("charges", charges)
	if err := cli.Serve(os.Args[1:]); err != nil {
		os.Exit(1)
	}
}

func intOption(ctx *incur.CommandContext, name string) int {
	n, _ := strconv.Atoi(fmt.Sprint(ctx.Options[name]))
	return n
}

// executions returns how many times the handler ran before, counted in the
// file named by LEDGER_RUNS so that it spans processes.
func executions() int {
	path := os.Getenv("LEDGER_RUNS")
	if path == "" {
		return 0
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return 0
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return 0
	}
	_, _ = f.WriteString(".")
	return int(info.Size())
}
