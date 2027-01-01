package main

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/smithersai/incur"
)

const callLine = `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"check","arguments":{"sku":"bolt","min":5}}}`

func viaArgv(t testing.TB, cli *incur.Cli) map[string]any {
	var out bytes.Buffer
	argv := []string{"check", "bolt", "--min", "5", "--json"}
	if err := cli.ServeWithOptions(argv, incur.ServeOptions{Stdout: &out}); err != nil {
		t.Fatal(err)
	}
	return decode(t, out.Bytes())
}

func viaHTTP(t testing.TB, cli *incur.Cli) map[string]any {
	resp := cli.Fetch(httptest.NewRequest("GET", "/check/bolt?min=5", nil))
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != 200 {
		t.Fatalf("status %d: %s", resp.StatusCode, raw)
	}
	return decode(t, raw)["data"].(map[string]any)
}

func viaMCP(t testing.TB, cli *incur.Cli) map[string]any {
	var out bytes.Buffer
	err := incur.ServeMCP("stock", "0.1.0", nil, incur.MCPOptions{
		Cli: cli, Reader: strings.NewReader(callLine + "\n"), Writer: &out,
	})
	if err != nil {
		t.Fatal(err)
	}
	var reply struct {
		Result incur.ToolResult `json:"result"`
	}
	if err := json.Unmarshal(out.Bytes(), &reply); err != nil {
		t.Fatal(err)
	}
	return decode(t, []byte(reply.Result.Content[0].Text))
}

func decode(t testing.TB, raw []byte) map[string]any {
	var v map[string]any
	if err := json.Unmarshal(raw, &v); err != nil {
		t.Fatalf("%v: %s", err, raw)
	}
	return v
}

// All three entry points must return the same data for the same request.
func TestThreeDoorsAgree(t *testing.T) {
	want := map[string]any{"sku": "bolt", "onHand": 3.0, "low": true}
	for name, door := range doors {
		if got := door(t, newCLI(nil)); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: got %v want %v", name, got, want)
		}
	}
}

var doors = map[string]func(testing.TB, *incur.Cli) map[string]any{
	"argv": viaArgv, "http": viaHTTP, "mcp": viaMCP,
}

// The stack is captured inside the handler, so it is the path actually taken.
func TestObservedStacks(t *testing.T) {
	entry := map[string]string{"argv": "ServeWithOptions", "http": "ServeHTTP", "mcp": "ServeMCP"}
	for name, door := range doors {
		var stack []string
		cli := newCLI(func() {
			pcs := make([]uintptr, 64)
			frames := runtime.CallersFrames(pcs[:runtime.Callers(2, pcs)])
			for {
				f, more := frames.Next()
				if strings.Contains(f.Function, "smithersai/incur") {
					stack = append(stack, f.Function[strings.LastIndex(f.Function, "/")+1:]+" "+filepath.Base(f.File))
				}
				if !more {
					break
				}
			}
		})
		door(t, cli)
		all := strings.Join(stack, "\n")
		t.Logf("%s, innermost first:\n%s", name, all)
		for _, want := range []string{"incur.runCommandHandler", "incur.Execute "} {
			if !strings.Contains(all, want) {
				t.Errorf("%s: %q not on stack", name, want)
			}
		}
		if name != "http" && !strings.Contains(all, entry[name]) {
			t.Errorf("%s: %q not on stack", name, entry[name])
		}
	}
}

func TestBadInputNeverReachesHandler(t *testing.T) {
	called := false
	var out bytes.Buffer
	bad := strings.Replace(callLine, `"min":5`, `"min":"lots"`, 1)
	err := incur.ServeMCP("stock", "0.1.0", nil, incur.MCPOptions{
		Cli: newCLI(func() { called = true }), Reader: strings.NewReader(bad + "\n"), Writer: &out,
	})
	if err != nil || called || !strings.Contains(out.String(), `"isError":true`) {
		t.Fatalf("err=%v called=%v out=%s", err, called, out.String())
	}
}

func BenchmarkDoor(b *testing.B) {
	for _, name := range []string{"argv", "http", "mcp"} {
		cli := newCLI(nil)
		b.Run(name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				doors[name](b, cli)
			}
		})
	}
}
