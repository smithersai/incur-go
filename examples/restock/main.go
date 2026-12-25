// Command restock lets an agent place purchase orders safely. The agent plans an
// order, submits exactly that plan, and can retry without ordering twice. The same
// rules hold on the command line, over HTTP, and over MCP.
package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"slices"
	"strconv"

	incur "github.com/smithersai/incur"
)

// exitStalePlan lets a script tell "plan again" apart from other failures.
const exitStalePlan = 3

func main() {
	cli := newCLI()

	// serve is not a command, because every command is also an HTTP route and an
	// MCP tool, and remote callers should not be able to start servers.
	if len(os.Args) > 1 && os.Args[1] == "serve" {
		addr := "127.0.0.1:8080"
		if len(os.Args) > 2 {
			addr = os.Args[2]
		}
		log.Printf("listening on http://%s", addr)
		log.Fatal(http.ListenAndServe(addr, cli.Handler()))
	}

	if err := cli.Serve(os.Args[1:]); err != nil {
		os.Exit(exitCode(err))
	}
}

// exitCode returns the exit code a command chose, or 1.
func exitCode(err error) int {
	var failure *incur.IncurError
	if errors.As(err, &failure) && failure.ExitCode != 0 {
		return failure.ExitCode
	}
	return 1
}

func newCLI() *incur.Cli {
	stock := incur.New("stock", incur.WithDescription("See and update stock levels"))
	stock.Command("list", &incur.CommandDef{
		Description: "List items and what is on order",
		OptionsSchema: object(nil, map[string]*incur.JSONSchema{
			"low": {Type: "boolean", Description: "Only items that need reordering"},
		}),
		EnvSchema: dataEnv(),
		Handler:   listStock,
	})
	stock.Command("receive", &incur.CommandDef{
		Description: "Add a delivery to stock",
		ArgsSchema: object([]string{"sku", "quantity"}, map[string]*incur.JSONSchema{
			"sku":      {Type: "string", Description: "Item code from stock list"},
			"quantity": {Type: "integer", Description: "Units delivered"},
		}),
		EnvSchema: dataEnv(),
		Handler:   receiveStock,
	})

	orders := incur.New("order", incur.WithDescription("Plan and submit purchase orders"))
	orders.Command("plan", &incur.CommandDef{
		Description: "Draft an order for a supplier's low items without placing it",
		ArgsSchema: object([]string{"supplier"}, map[string]*incur.JSONSchema{
			"supplier": {Type: "string", Description: "Supplier from stock list"},
		}),
		EnvSchema: dataEnv(),
		Handler:   planOrder,
	})
	orders.Command("submit", &incur.CommandDef{
		Description: "Place a planned order; safe to repeat with the same plan",
		ArgsSchema: object([]string{"supplier", "planId"}, map[string]*incur.JSONSchema{
			"supplier": {Type: "string", Description: "Supplier the plan is for"},
			"planId":   {Type: "string", Description: "planId from order plan"},
		}),
		EnvSchema: dataEnv(),
		Handler:   submitOrder,
	})

	return incur.New("restock",
		incur.WithDescription("Reorder cafe supplies"),
		incur.WithVersion("0.1.0"),
	).Group("stock", stock).Group("order", orders)
}

// object builds a schema whose required properties are also in positional order.
func object(required []string, properties map[string]*incur.JSONSchema) *incur.JSONSchema {
	return &incur.JSONSchema{Type: "object", Properties: properties, Required: required, XOrder: required}
}

// dataEnv is declared on each command, not with WithEnv, so --help lists it.
func dataEnv() *incur.JSONSchema {
	return object([]string{"RESTOCK_DATA"}, map[string]*incur.JSONSchema{
		"RESTOCK_DATA": {Type: "string", Description: "Directory for the stock and order file"},
	})
}

func open(ctx *incur.CommandContext) store {
	return store{dir: ctx.Env["RESTOCK_DATA"].(string)}
}

func listStock(ctx *incur.CommandContext) (any, error) {
	w, err := open(ctx).read()
	if err != nil {
		return nil, err
	}
	// Rows are maps because a struct's json tags are ignored by TOON and YAML.
	items := []map[string]any{}
	next := []any{}
	for _, it := range w.Items {
		if it.low() && !slices.Contains(next, any("order plan "+it.Supplier)) {
			next = append(next, "order plan "+it.Supplier)
		}
		if ctx.Options["low"] == true && !it.low() {
			continue
		}
		items = append(items, map[string]any{
			"sku": it.SKU, "name": it.Name, "supplier": it.Supplier,
			"onHand": it.OnHand, "onOrder": it.OnOrder, "reorderPoint": it.ReorderPoint,
		})
	}
	return ctx.OK(map[string]any{"items": items}, incur.ResultOptions{
		CTA: &incur.CTABlock{Description: "Reorder low items:", Commands: next},
	}), nil
}

func receiveStock(ctx *incur.CommandContext) (any, error) {
	sku, quantity := ctx.Args["sku"].(string), ctx.Args["quantity"].(int)
	if quantity < 1 {
		return nil, incur.NewValidationError(incur.ValidationErrorOptions{
			Message: "quantity must be 1 or more",
			FieldErrors: []incur.FieldError{{
				Path: "quantity", Expected: "1 or more", Received: strconv.Itoa(quantity),
				Message: "quantity must be 1 or more",
			}},
		})
	}
	var received item
	err := open(ctx).update(func(w *warehouse) (err error) {
		received, err = w.receive(sku, quantity)
		return err
	})
	if err != nil {
		return nil, err
	}
	return map[string]any{"sku": received.SKU, "onHand": received.OnHand, "onOrder": received.OnOrder}, nil
}

func planOrder(ctx *incur.CommandContext) (any, error) {
	w, err := open(ctx).read()
	if err != nil {
		return nil, err
	}
	draft, err := w.plan(ctx.Args["supplier"].(string))
	if err != nil {
		return nil, err
	}
	if len(draft.Lines) == 0 {
		return map[string]any{"supplier": draft.Supplier, "message": "Nothing is low, so there is nothing to order."}, nil
	}
	return ctx.OK(orderData(draft), incur.ResultOptions{CTA: &incur.CTABlock{
		Description: "Place this order:",
		Commands:    []any{"order submit " + draft.Supplier + " " + draft.PlanID},
	}}), nil
}

func submitOrder(ctx *incur.CommandContext) (any, error) {
	supplier, planID := ctx.Args["supplier"].(string), ctx.Args["planId"].(string)
	var placed order
	var repeated bool
	err := open(ctx).update(func(w *warehouse) (err error) {
		placed, repeated, err = w.submit(supplier, planID)
		return err
	})
	if errors.Is(err, errStalePlan) {
		planAgain := "order plan " + supplier
		return ctx.Error(incur.ErrorOpts{
			Code: "STALE_PLAN",
			// MCP callers get this message and nothing else: no code and no
			// suggested command. So the message itself has to say what to do next.
			Message:  fmt.Sprintf("Plan %s does not match current %s stock, so nothing was ordered. Run `%s` and submit the new planId.", planID, supplier, planAgain),
			ExitCode: exitStalePlan,
			CTA:      &incur.CTABlock{Description: "Plan again:", Commands: []any{planAgain}},
		}), nil
	}
	if err != nil {
		return nil, err
	}
	data := orderData(placed)
	data["orderId"] = placed.ID
	data["alreadySubmitted"] = repeated
	return data, nil
}

func orderData(o order) map[string]any {
	lines := []map[string]any{}
	for _, line := range o.Lines {
		lines = append(lines, map[string]any{"sku": line.SKU, "quantity": line.Quantity, "costCents": line.CostCents})
	}
	return map[string]any{"planId": o.PlanID, "supplier": o.Supplier, "lines": lines, "totalCents": o.TotalCents}
}
