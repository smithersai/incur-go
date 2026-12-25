package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	incur "github.com/smithersai/incur"
)

// TestREADME runs every command shown in README.md and compares its output.
func TestREADME(t *testing.T) {
	t.Setenv("RESTOCK_DATA", t.TempDir())
	readme, err := os.ReadFile("README.md")
	if err != nil {
		t.Fatal(err)
	}
	duration := regexp.MustCompile(`duration: \d+ms`)
	ran := 0
	for _, block := range regexp.MustCompile("(?s)```console\n(.*?)```").FindAllStringSubmatch(string(readme), -1) {
		for _, step := range strings.Split("\n"+block[1], "\n$ restock ")[1:] {
			command, want, _ := strings.Cut(step, "\n")
			var out bytes.Buffer
			_ = newCLI().ServeWithOptions(strings.Fields(command), incur.ServeOptions{Stdout: &out})
			got := duration.ReplaceAllString(out.String(), "duration: 0ms")
			if strings.TrimSpace(got) != strings.TrimSpace(want) {
				t.Errorf("restock %s\ngot:\n%s\nwant:\n%s", command, got, want)
			}
			ran++
		}
	}
	if ran == 0 {
		t.Error("found no commands in README.md")
	}
}

// reply is what a caller can learn from one command, whichever way it was sent.
type reply struct {
	data    map[string]any
	message string // the error message, empty on success
	code    string // the error code, which MCP does not send
}

// TestStalePlanOnEveryTransport checks that the rules, and enough advice to
// recover, reach callers however they connect.
func TestStalePlanOnEveryTransport(t *testing.T) {
	transports := map[string]struct {
		call      func(t *testing.T, args ...string) reply
		staleCode string
	}{
		"command line":  {callCLI, "STALE_PLAN"},
		"http":          {callHTTP, "STALE_PLAN"},
		"mcp stdio":     {callMCPStdio, ""},
		"mcp over http": {callMCPOverHTTP, ""},
	}
	for name, transport := range transports {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("RESTOCK_DATA", dir)
			call := transport.call

			old := call(t, "order", "plan", "calder-tea").data["planId"].(string)
			if got := call(t, "stock", "receive", "ASSAM-250", "60"); got.data["onHand"] != 70.0 {
				t.Fatalf("receive = %+v, want 70 on hand", got)
			}

			stale := call(t, "order", "submit", "calder-tea", old)
			if stale.code != transport.staleCode || !strings.Contains(stale.message, "`order plan calder-tea`") {
				t.Fatalf("stale submit = %+v, want code %q and the command that recovers", stale, transport.staleCode)
			}
			if orders := savedOrders(t, dir); len(orders) != 0 {
				t.Fatalf("stale submit placed %+v", orders)
			}

			// Do what the message says, then repeat the submit as a retry would.
			planID := call(t, "order", "plan", "calder-tea").data["planId"].(string)
			first := call(t, "order", "submit", "calder-tea", planID)
			again := call(t, "order", "submit", "calder-tea", planID)
			if first.data["orderId"] != "PO-1001" || first.data["alreadySubmitted"] != false {
				t.Fatalf("first submit = %+v", first)
			}
			if again.data["orderId"] != "PO-1001" || again.data["alreadySubmitted"] != true {
				t.Fatalf("repeated submit = %+v", again)
			}
			orders := savedOrders(t, dir)
			if len(orders) != 1 || len(orders[0].Lines) != 1 || orders[0].Lines[0].SKU != "EARL-GREY-50" {
				t.Fatalf("orders = %+v, want one order for Earl Grey only", orders)
			}
		})
	}
}

func TestConcurrentSubmitsPlaceOneOrder(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("RESTOCK_DATA", dir)
	planID := callCLI(t, "order", "plan", "calder-tea").data["planId"].(string)

	replies := make([]reply, 8)
	var wg sync.WaitGroup
	for i := range replies {
		wg.Go(func() { replies[i] = callCLI(t, "order", "submit", "calder-tea", planID) })
	}
	wg.Wait()

	placed := 0
	for _, got := range replies {
		if got.data["orderId"] != "PO-1001" {
			t.Errorf("submit = %+v, want PO-1001", got)
		}
		if got.data["alreadySubmitted"] == false {
			placed++
		}
	}
	if orders := savedOrders(t, dir); placed != 1 || len(orders) != 1 {
		t.Errorf("%d submits placed an order and %d were saved, want 1 and 1", placed, len(orders))
	}
}

func TestSameNeedLaterIsANewOrder(t *testing.T) {
	w, err := store{dir: t.TempDir()}.read()
	if err != nil {
		t.Fatal(err)
	}
	before := append([]item{}, w.Items...)
	first, err := w.plan("calder-tea")
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := w.submit("calder-tea", first.PlanID); err != nil {
		t.Fatal(err)
	}

	w.Items = before // Everything arrived and sold down to the same levels.
	second, err := w.plan("calder-tea")
	if err != nil {
		t.Fatal(err)
	}
	placed, repeated, err := w.submit("calder-tea", second.PlanID)
	if err != nil || repeated || placed.ID != "PO-1002" {
		t.Fatalf("submit = %+v, repeated %v, error %v; want a new PO-1002", placed, repeated, err)
	}
}

func TestFailuresSayWhatToDo(t *testing.T) {
	dir := t.TempDir()
	lock := store{dir: dir}.path() + ".lock"
	busy := func(t *testing.T) {
		if err := os.WriteFile(lock, nil, 0o600); err != nil {
			t.Fatal(err)
		}
		wait := lockWait
		lockWait = 20 * time.Millisecond
		t.Cleanup(func() { lockWait = wait; _ = os.Remove(lock) })
	}
	tests := []struct {
		name, command, code, advice string
		exit                        int
		setup                       func(*testing.T)
	}{
		{"stale plan", "order submit calder-tea plan_old", "STALE_PLAN", "`order plan calder-tea`", 3, nil},
		{"nothing to order", "order submit fenwick-dairy plan_old", "STALE_PLAN", "`order plan fenwick-dairy`", 3, nil},
		{"busy", "stock receive CUP-12OZ 5", "STORE_BUSY", "delete " + lock, 75, busy},
		{"unknown supplier", "order plan calder", "UNKNOWN_SUPPLIER", "alder-paper, calder-tea, fenwick-dairy", 1, nil},
		{"unknown item", "stock receive ASSAM 5", "UNKNOWN_SKU", "`stock list`", 1, nil},
		{"bad quantity", "stock receive CUP-12OZ 0", "VALIDATION_ERROR", "1 or more", 1, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.setup != nil {
				test.setup(t)
			}
			var out bytes.Buffer
			err := newCLI().ServeWithOptions(append(strings.Fields(test.command), "--json"),
				incur.ServeOptions{Stdout: &out, Env: map[string]string{"RESTOCK_DATA": dir}})
			var result struct {
				Error struct {
					Code, Message string
					Retryable     bool
				}
			}
			if jsonErr := json.Unmarshal(out.Bytes(), &result); jsonErr != nil {
				t.Fatalf("%v in %s", jsonErr, out.String())
			}
			if result.Error.Code != test.code || !strings.Contains(result.Error.Message, test.advice) {
				t.Errorf("error = %+v, want %s advising %q", result.Error, test.code, test.advice)
			}
			if got := exitCode(err); got != test.exit {
				t.Errorf("exit code = %d, want %d", got, test.exit)
			}
			if want := test.code == "STORE_BUSY"; result.Error.Retryable != want {
				t.Errorf("retryable = %v, want %v", result.Error.Retryable, want)
			}
		})
	}
	if _, err := os.Stat(store{dir: dir}.path()); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("a failed command wrote the warehouse file: %v", err)
	}
}

func savedOrders(t *testing.T, dir string) []order {
	t.Helper()
	w, err := store{dir: dir}.read()
	if err != nil {
		t.Fatal(err)
	}
	return w.Orders
}

func callCLI(t *testing.T, args ...string) reply {
	var out bytes.Buffer
	_ = newCLI().ServeWithOptions(append(args, "--json", "--full-output"), incur.ServeOptions{Stdout: &out})
	return parseEnvelope(t, out.Bytes())
}

func callHTTP(t *testing.T, args ...string) reply {
	request := httptest.NewRequest(http.MethodPost, "/"+strings.Join(args, "/"), nil)
	return parseEnvelope(t, fetch(t, request))
}

func callMCPStdio(t *testing.T, args ...string) reply {
	var out bytes.Buffer
	if err := newCLI().ServeWithOptions([]string{"--mcp"}, incur.ServeOptions{
		Stdin: bytes.NewReader(append(toolCall(t, args), '\n')), Stdout: &out,
	}); err != nil {
		t.Error(err)
	}
	return parseToolResult(t, out.Bytes())
}

func callMCPOverHTTP(t *testing.T, args ...string) reply {
	request := httptest.NewRequest(http.MethodPost, "/mcp", bytes.NewReader(toolCall(t, args)))
	return parseToolResult(t, fetch(t, request))
}

func fetch(t *testing.T, request *http.Request) []byte {
	var body bytes.Buffer
	response := newCLI().Fetch(request)
	defer response.Body.Close()
	if _, err := body.ReadFrom(response.Body); err != nil {
		t.Error(err)
	}
	return body.Bytes()
}

// toolCall turns command words into a tools/call request for the same command.
func toolCall(t *testing.T, args []string) []byte {
	names := map[string][]string{
		"order_plan":    {"supplier"},
		"order_submit":  {"supplier", "planId"},
		"stock_receive": {"sku", "quantity"},
	}
	tool := args[0] + "_" + args[1]
	arguments := map[string]any{}
	for i, name := range names[tool] {
		arguments[name] = args[2+i]
		if number, err := strconv.Atoi(args[2+i]); err == nil {
			arguments[name] = number
		}
	}
	request, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": 1, "method": "tools/call",
		"params": map[string]any{"name": tool, "arguments": arguments},
	})
	if err != nil {
		t.Error(err)
	}
	return request
}

func parseEnvelope(t *testing.T, body []byte) reply {
	var envelope struct {
		Data  map[string]any
		Error struct{ Code, Message string }
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		t.Errorf("%v in %s", err, body)
	}
	return reply{data: envelope.Data, message: envelope.Error.Message, code: envelope.Error.Code}
}

func parseToolResult(t *testing.T, body []byte) reply {
	var response struct {
		Result struct {
			Content []struct{ Text string }
			IsError bool
		}
	}
	if err := json.Unmarshal(body, &response); err != nil || len(response.Result.Content) != 1 {
		t.Errorf("unexpected tool reply (%v): %s", err, body)
		return reply{}
	}
	text := response.Result.Content[0].Text
	if response.Result.IsError {
		return reply{message: text}
	}
	var data map[string]any
	if err := json.Unmarshal([]byte(text), &data); err != nil {
		t.Errorf("%v in %s", err, text)
	}
	return reply{data: data}
}
