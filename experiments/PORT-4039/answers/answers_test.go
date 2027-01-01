package answers

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"math/rand/v2"
	"reflect"
	"sort"
	"strings"
	"testing"

	"github.com/smithersai/incur"
)

type reply struct {
	Matched int                 `json:"matched_rows"`
	Output  int                 `json:"output_rows"`
	Nulls   map[string]int      `json:"nulls_skipped"`
	Columns []string            `json:"columns"`
	Rows    [][]json.RawMessage `json:"rows"`
	Next    *int                `json:"next_offset"`
}

func parseOne(t *testing.T, src string) *Table {
	t.Helper()
	s, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	return s.Tables[0]
}

func ask(t *testing.T, tab *Table, query string, budget int) reply {
	t.Helper()
	var q Query
	if err := json.Unmarshal([]byte(query), &q); err != nil {
		t.Fatal(err)
	}
	b, err := tab.Run(q, budget)
	if err != nil {
		t.Fatalf("%s: %v", query, err)
	}
	var r reply
	if err := json.Unmarshal(b, &r); err != nil {
		t.Fatalf("%v in %s", err, b)
	}
	return r
}

func rowsText(r reply) string {
	b, _ := json.Marshal(r.Rows)
	return string(b)
}

func TestSourceTextSurvives(t *testing.T) {
	src := `[{"n":1.50,"big":123456789012345678901234567890,"e":1e3,"neg":-0,"s":"\u00e9<\"\n","a":[1, {"b":2}],"o":{},"z":null}]`
	got := rowsText(ask(t, parseOne(t, src), `{}`, 1<<20))
	want := `[[1.50,123456789012345678901234567890,1e3,-0,"é<\"\n",[1,{"b":2}],{},null]]`
	var a, b any
	_ = json.Unmarshal([]byte(got), &a)
	_ = json.Unmarshal([]byte(want), &b)
	if !reflect.DeepEqual(a, b) || !strings.Contains(got, "1.50,123456789012345678901234567890,1e3,-0") {
		t.Fatalf("got %s", got)
	}
}

func TestSumsAreExactWhereFloatsAreNot(t *testing.T) {
	tab := parseOne(t, `[0.1,0.2,1e-20,9007199254740993,9223372036854775807,9223372036854775807]`)
	got := rowsText(ask(t, tab, `{"aggregates":[{"fn":"sum","column":"$value"}]}`, 4096))
	if got != "[[18455751272964292607.30000000000000000001]]" {
		t.Fatalf("got %s", got)
	}
	tab = parseOne(t, `[999999999999999999,999999999999999999,999999999999999999,999999999999999999,999999999999999999,999999999999999999,999999999999999999,999999999999999999,999999999999999999,999999999999999999,0.5]`)
	got = rowsText(ask(t, tab, `{"aggregates":[{"fn":"sum","column":"$value"}]}`, 4096))
	if got != "[[9999999999999999990.5]]" {
		t.Fatalf("int64 overflow: got %s", got)
	}
}

func TestEqualNumbersGroupTogether(t *testing.T) {
	r := ask(t, parseOne(t, `[1000,1000.0,1e3,1.0e3,"1000",null]`), `{"group_by":["$value"]}`, 4096)
	if got := rowsText(r); got != `[[1000,4],["1000",1],[null,1]]` {
		t.Fatalf("got %s", got)
	}
}

func TestNestedAndDottedKeysStayApart(t *testing.T) {
	r := ask(t, parseOne(t, `{"items":[{"a.b":1,"a":{"b":2}}],"total":7}`), `{}`, 4096)
	if !reflect.DeepEqual(r.Columns, []string{`a\.b`, "a.b"}) || rowsText(r) != "[[1,2]]" {
		t.Fatalf("%v %s", r.Columns, rowsText(r))
	}
}

func TestUnfaithfulShapesAreRefused(t *testing.T) {
	wide := make([]string, maxColumns+1)
	for i := range wide {
		wide[i] = fmt.Sprintf(`"k%d":1`, i)
	}
	for name, src := range map[string]string{
		"not json": "hello", "no array": `{"a":1}`, "duplicate key": `[{"a":1,"a":2}]`,
		"huge exponent": `[1e999999999]`, "too wide": `[{` + strings.Join(wide, ",") + `}]`,
		"deep":     `[` + strings.Repeat(`{"a":`, 100) + "1" + strings.Repeat("}", 100) + `]`,
		"bad utf8": "[\"\xff\"]", "duplicate table": `{"a":[1],"a":[2]}`,
	} {
		if _, err := Parse([]byte(src)); !errors.Is(err, ErrShape) {
			t.Errorf("%s: got %v", name, err)
		}
	}
}

func TestWrongQuestionsFailLoudly(t *testing.T) {
	tab := parseOne(t, `[{"amount":5,"mixed":1,"name":"x"},{"amount":6,"mixed":"y","name":"z"}]`)
	for query, want := range map[string]string{
		`{"where":[{"column":"amuont","op":"eq","value":5}]}`:    "unknown column",
		`{"where":[{"column":"amount","op":"eq","value":"5"}]}`:  "holds number, not string",
		`{"where":[{"column":"amount","op":"like","value":5}]}`:  "unknown op",
		`{"where":[{"column":"amount","op":"eq","value":null}]}`: "is_null",
		`{"where":[{"column":"amount","op":"eq"}]}`:              "value is required",
		`{"aggregates":[{"fn":"sum","column":"mixed"}]}`:         "not a number",
		`{"aggregates":[{"fn":"max","column":"mixed"}]}`:         "mixes",
		`{"aggregates":[{"fn":"median","column":"amount"}]}`:     "unknown fn",
		`{"group_by":["name"],"sort":[{"column":"amount"}]}`:     "cannot sort by",
		`{"group_by":["name"],"select":["name"]}`:                "cannot be combined",
		`{"offset":-1}`:    "negative",
		`{"max_bytes":40}`: "budget",
	} {
		var q Query
		if err := json.Unmarshal([]byte(query), &q); err != nil {
			t.Fatal(err)
		}
		if out, err := tab.Run(q, 4096); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %s, %v", query, out, err)
		}
	}
}

func TestNullsAreCountedNotHidden(t *testing.T) {
	tab := parseOne(t, `[{"a":1},{"a":null},{}]`)
	r := ask(t, tab, `{"aggregates":[{"fn":"sum","column":"a"},{"fn":"count"}]}`, 4096)
	if rowsText(r) != "[[1,3]]" || r.Nulls["sum(a)"] != 2 {
		t.Fatalf("%s %v", rowsText(r), r.Nulls)
	}
	eq := ask(t, tab, `{"where":[{"column":"a","op":"eq","value":1}]}`, 4096)
	ne := ask(t, tab, `{"where":[{"column":"a","op":"ne","value":1}]}`, 4096)
	if eq.Matched+ne.Matched != 3 {
		t.Fatalf("eq and ne must partition: %d %d", eq.Matched, ne.Matched)
	}
}

// randomRows returns JSON rows and the decoded form used by the oracle.
func randomRows(r *rand.Rand, n int) (string, []map[string]any) {
	nums := []string{"0", "0.10", "-3", "2.5", "1e2", "100", "99.99", "9007199254740993", "-0.01", "12345678901234567890"}
	strs := []string{`"a"`, `"b"`, `"\u00e9"`, `""`, `"a,b"`, `"[\"x\"]"`}
	parts := make([]string, n)
	for i := range parts {
		var f []string
		if r.IntN(8) > 0 {
			f = append(f, `"g":`+strs[r.IntN(len(strs))])
		}
		switch r.IntN(8) {
		case 0:
		case 1:
			f = append(f, `"v":null`)
		default:
			f = append(f, `"v":`+nums[r.IntN(len(nums))])
		}
		parts[i] = "{" + strings.Join(append(f, fmt.Sprintf(`"i":%d`, i)), ",") + "}"
	}
	src := "[" + strings.Join(parts, ",") + "]"
	dec := json.NewDecoder(strings.NewReader(src))
	dec.UseNumber()
	var rows []map[string]any
	if err := dec.Decode(&rows); err != nil {
		panic(err)
	}
	return src, rows
}

func rat(v any) *big.Rat {
	n, ok := v.(json.Number)
	if !ok {
		return nil
	}
	r, _ := new(big.Rat).SetString(n.String())
	return r
}

// oracleSums is a deliberately naive second implementation.
func oracleSums(rows []map[string]any, min *big.Rat) map[string]string {
	sums := map[string]*big.Rat{}
	for _, row := range rows {
		v := rat(row["v"])
		if v == nil || v.Cmp(min) < 0 {
			continue
		}
		k, _ := json.Marshal(row["g"])
		if sums[string(k)] == nil {
			sums[string(k)] = new(big.Rat)
		}
		sums[string(k)].Add(sums[string(k)], v)
	}
	out := map[string]string{}
	for k, v := range sums {
		out[k] = v.RatString()
	}
	return out
}

func engineSums(t *testing.T, tab *Table, min string) map[string]string {
	r := ask(t, tab, `{"where":[{"column":"v","op":"gte","value":`+min+`}],"group_by":["g"],"aggregates":[{"fn":"sum","column":"v"}]}`, 1<<20)
	out := map[string]string{}
	for _, row := range r.Rows {
		v, _ := new(big.Rat).SetString(string(row[1]))
		var g any
		_ = json.Unmarshal(row[0], &g)
		k, _ := json.Marshal(g)
		out[string(k)] = v.RatString()
	}
	return out
}

func TestDifferentialAgainstNaiveOracle(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for trial := 0; trial < 300; trial++ {
		src, rows := randomRows(r, 40+r.IntN(80))
		tab := parseOne(t, src)
		min := []string{"-5", "0", "0.1", "100", "9007199254740993"}[r.IntN(5)]
		m, _ := new(big.Rat).SetString(min)
		if got, want := engineSums(t, tab, min), oracleSums(rows, m); !reflect.DeepEqual(got, want) {
			t.Fatalf("trial %d: got %v want %v\n%s", trial, got, want, src)
		}

		// Sort by v descending, nulls last, ties in source order.
		order := append([]map[string]any(nil), rows...)
		sort.SliceStable(order, func(i, j int) bool {
			a, b := rat(order[i]["v"]), rat(order[j]["v"])
			if a == nil || b == nil {
				return a != nil && b == nil
			}
			return a.Cmp(b) > 0
		})
		got := ask(t, tab, `{"select":["i"],"sort":[{"column":"v","desc":true}]}`, 1<<20)
		for i, row := range got.Rows {
			if string(row[0]) != order[i]["i"].(json.Number).String() {
				t.Fatalf("trial %d: sort differs at %d", trial, i)
			}
		}
	}
}

// Negative control: the oracle must notice one altered cell and one lost row.
func TestOracleDetectsDamage(t *testing.T) {
	src, rows := randomRows(rand.New(rand.NewPCG(3, 4)), 200)
	tab := parseOne(t, src)
	low := big.NewRat(-100, 1)
	want := oracleSums(rows, low)
	if !reflect.DeepEqual(engineSums(t, tab, "-100"), want) {
		t.Fatal("undamaged table must agree")
	}
	c := tab.Cols[tab.byName["v"]]
	for i := range c.kind {
		if c.kind[i] == kNum && c.num[i] > 0 {
			c.num[i]++
			if reflect.DeepEqual(engineSums(t, tab, "-100"), want) {
				t.Fatal("altered cell went unnoticed")
			}
			c.kind[i] = kNull
			if reflect.DeepEqual(engineSums(t, tab, "-100"), want) {
				t.Fatal("lost value went unnoticed")
			}
			return
		}
	}
	t.Fatal("no numeric cell to damage")
}

func TestPagesReassembleExactlyWithinBudget(t *testing.T) {
	src, _ := randomRows(rand.New(rand.NewPCG(5, 6)), 1000)
	tab := parseOne(t, src)
	whole := ask(t, tab, `{}`, 1<<20)
	var rows [][]json.RawMessage
	pages := 0
	for next := 0; ; pages++ {
		b, err := tab.Run(Query{Offset: next}, 700)
		if err != nil {
			t.Fatal(err)
		}
		if len(b) > 700 {
			t.Fatalf("page is %d bytes", len(b))
		}
		var r reply
		_ = json.Unmarshal(b, &r)
		rows = append(rows, r.Rows...)
		if r.Next == nil {
			break
		}
		next = *r.Next
	}
	if pages < 10 || !reflect.DeepEqual(rows, whole.Rows) {
		t.Fatalf("%d pages, %d of %d rows", pages, len(rows), len(whole.Rows))
	}
}

// --- proxy in front of the real, unmodified incur MCP server ---

type session struct {
	t   *testing.T
	in  io.Writer
	out *bufio.Reader
	id  int
}

func serve(cli *incur.Cli, in io.Reader, out io.Writer) {
	_ = cli.ServeWithOptions([]string{"--mcp"}, incur.ServeOptions{Stdin: in, Stdout: out})
}

func start(t *testing.T, cli *incur.Cli, opts *Options) *session {
	cr, cw := io.Pipe()
	or, ow := io.Pipe()
	done := make(chan struct{})
	if opts == nil {
		go func() { serve(cli, cr, ow); ow.Close(); close(done) }()
	} else {
		sr, sw := io.Pipe()
		tr, tw := io.Pipe()
		go func() { serve(cli, sr, tw); tw.Close() }()
		go func() { _ = Proxy(cr, ow, sw, tr, *opts); ow.Close(); close(done) }()
	}
	t.Cleanup(func() { cw.Close(); <-done })
	return &session{t: t, in: cw, out: bufio.NewReader(or)}
}

func (s *session) raw(method, params string) string {
	s.t.Helper()
	s.id++
	if _, err := fmt.Fprintf(s.in, `{"jsonrpc":"2.0","id":%d,"method":%q,"params":%s}`+"\n", s.id, method, params); err != nil {
		s.t.Fatal(err)
	}
	line, err := s.out.ReadString('\n')
	if err != nil {
		s.t.Fatal(err)
	}
	return line
}

func (s *session) call(name, args string) callResult {
	s.t.Helper()
	var m struct{ Result callResult }
	line := s.raw("tools/call", fmt.Sprintf(`{"name":%q,"arguments":%s}`, name, args))
	if err := json.Unmarshal([]byte(line), &m); err != nil || len(m.Result.Content) != 1 {
		s.t.Fatalf("%v in %.300s", err, line)
	}
	return m.Result
}

func testCLI(extra ...string) *incur.Cli {
	cli := incur.New("t")
	add := func(name string, h func() (any, error)) {
		cli.Command(name, &incur.CommandDef{Handler: func(*incur.CommandContext) (any, error) { return h() }})
	}
	rows := func(n int) []any {
		out := make([]any, n)
		for i := range out {
			out[i] = map[string]any{"i": i, "text": strings.Repeat("é", 20)}
		}
		return out
	}
	add("small", func() (any, error) { return rows(3), nil })
	add("large", func() (any, error) { return rows(2000), nil })
	add("prose", func() (any, error) { return strings.Repeat("word ", 5000), nil })
	add("fail", func() (any, error) { return nil, errors.New(strings.Repeat("no ", 5000)) })
	add("fat", func() (any, error) {
		return []any{map[string]any{"blob": strings.Repeat("x", 50000), "i": 1}}, nil
	})
	for _, name := range extra {
		add(name, func() (any, error) { return rows(2000), nil })
	}
	return cli
}

func TestProxyLeavesOtherTrafficByteIdentical(t *testing.T) {
	direct := start(t, testCLI(), nil)
	proxied := start(t, testCLI(), &Options{Budget: 4096})
	direct.raw("tools/list", "{}")
	proxied.raw("tools/list", "{}")
	for _, c := range [][2]string{
		{"initialize", "{}"}, {"ping", "{}"}, {"nonsense", "{}"},
		{"tools/call", `{"name":"small"}`}, {"tools/call", `{"name":"prose"}`},
		{"tools/call", `{"name":"fail"}`}, {"tools/call", `{"name":"missing"}`},
	} {
		if a, b := direct.raw(c[0], c[1]), proxied.raw(c[0], c[1]); a != b {
			t.Errorf("%v differs:\n%.200s\n%.200s", c, a, b)
		}
	}
}

func TestProxyWithholdsOnlyAfterOfferingTheTool(t *testing.T) {
	s := start(t, testCLI(), &Options{Budget: 4096})
	if r := s.call("large", "{}"); len(r.Content[0].Text) < 50000 {
		t.Fatal("result withheld from a client that was never offered the tool")
	}
	s.raw("tools/list", "{}")
	if r := s.call("large", "{}"); len(r.Content[0].Text) > 4096 {
		t.Fatalf("summary is %d bytes", len(r.Content[0].Text))
	}
}

func TestProxyStandsAsideOnNameCollision(t *testing.T) {
	s := start(t, testCLI(ToolName), &Options{Budget: 4096})
	if list := s.raw("tools/list", "{}"); strings.Count(list, ToolName) != 1 {
		t.Fatal("tool offered twice")
	}
	if r := s.call(ToolName, "{}"); len(r.Content[0].Text) < 50000 {
		t.Fatal("the server's own tool was shadowed")
	}
}

func TestEveryProxyReplyIsBoundedAndNothingIsUnreachable(t *testing.T) {
	s := start(t, testCLI(), &Options{Budget: 4096})
	s.raw("tools/list", "{}")
	s.call("fat", "{}")
	r := s.call(ToolName, `{"handle":"r1"}`)
	if !r.IsError || !strings.Contains(r.Content[0].Text, "max_bytes") || len(r.Content[0].Text) > 4096 {
		t.Fatalf("%.200s", r.Content[0].Text)
	}
	r = s.call(ToolName, `{"handle":"r1","max_bytes":60000}`)
	if r.IsError || !strings.Contains(r.Content[0].Text, strings.Repeat("x", 50000)) {
		t.Fatal("explicit override must return the oversized row")
	}
	if r = s.call(ToolName, `{"handle":"r1","wehre":[]}`); !r.IsError {
		t.Fatal("a misspelt field must not be ignored")
	}
}

func TestEvictedHandleSaysSo(t *testing.T) {
	s := start(t, testCLI(), &Options{Budget: 4096, MaxStore: 1})
	s.raw("tools/list", "{}")
	s.call("large", "{}")
	s.call("large", "{}")
	if r := s.call(ToolName, `{"handle":"r1"}`); !r.IsError || !strings.Contains(r.Content[0].Text, "evicted") {
		t.Fatalf("%.200s", r.Content[0].Text)
	}
	if r := s.call(ToolName, `{"handle":"r2","aggregates":[{"fn":"count"}]}`); r.IsError || !strings.Contains(r.Content[0].Text, "[[2000]]") {
		t.Fatalf("%.200s", r.Content[0].Text)
	}
}

func TestSummaryBudgetHoldsForManyTables(t *testing.T) {
	var b bytes.Buffer
	b.WriteString("{")
	for i := 0; i < 30; i++ {
		if i > 0 {
			b.WriteString(",")
		}
		fmt.Fprintf(&b, `"t%d":[{"a":"%s","b":1}]`, i, strings.Repeat("z", 50))
	}
	b.WriteString("}")
	s, err := Parse(b.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	out, err := s.Summary("r1", ToolName, 6000)
	if err != nil || len(out) > 6000 || strings.Count(string(out), `"rows":1`) != 30 {
		t.Fatalf("%d bytes, %v", len(out), err)
	}
	if _, err := s.Summary("r1", ToolName, 1000); !errors.Is(err, ErrShape) {
		t.Fatal("an unfittable summary must be refused, not trimmed")
	}
}
