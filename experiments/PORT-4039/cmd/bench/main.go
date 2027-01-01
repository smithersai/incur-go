// Command bench answers the same four questions about the same command result
// through every design, as real subprocesses, and checks each answer against
// totals computed directly from the fixture.
//
// The "agent" is a script that asks well-formed questions and never misreads.
// It bounds what each design permits; it does not measure any language model.
package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/smithersai/incur"
	"github.com/smithersai/incur/experiments/PORT-4039/fixture"
)

var (
	bin   = flag.String("bin", "", "directory holding ledger and incur-answers")
	sizes = flag.String("rows", "20,2000,100000", "result sizes")
	reps  = flag.Int("reps", 5, "latency repetitions (median reported)")
	paged = flag.Int("paged", 2000, "rows for the full token-paging runs")
)

func must[T any](v T, err error) T {
	if err != nil {
		fmt.Fprintln(os.Stderr, "bench:", err)
		os.Exit(1)
	}
	return v
}

func tokens(s string) int { return incur.EstimateTokenCount(s) }

func money(cents int64) string { return fmt.Sprintf("%d.%02d", cents/100, cents%100) }

// norm gives numbers one spelling so 12.5 and 12.50 compare equal.
func norm(s string) string {
	s = strings.Trim(s, `"`)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(strings.TrimRight(s, "0"), ".")
	}
	return s
}

// truth answers the four questions with plain loops.
func truth(list []fixture.Charge) [4]string {
	sum, n := map[string]int64{}, map[string]int{}
	seen := map[string]bool{}
	var big []fixture.Charge
	for _, c := range list {
		seen[c.Customer] = true
		if c.Status == "failed" {
			sum[c.Region] += c.Cents
			n[c.Region]++
			if c.Cents >= 99000 {
				big = append(big, c)
			}
		}
	}
	names := make([]string, 0, len(sum))
	for r := range sum {
		names = append(names, r)
	}
	sort.Slice(names, func(i, j int) bool { return sum[names[i]] > sum[names[j]] })
	var q [4]string
	for i, r := range names {
		if i < 3 {
			q[0] += fmt.Sprintf("%s,%s,%d;", r, norm(money(sum[r])), n[r])
		}
	}
	mid := list[len(list)/2]
	q[1] = fmt.Sprintf("%s,%s,%s,%s;", norm(money(mid.Cents)), mid.Customer, mid.Region, mid.Status)
	q[2] = fmt.Sprintf("%d;", len(seen))
	sort.SliceStable(big, func(i, j int) bool { return big[i].Cents > big[j].Cents })
	for _, c := range big {
		q[3] += fmt.Sprintf("%d,%s;", c.ID, norm(money(c.Cents)))
	}
	return q
}

func score(got, want [4]string) string {
	n := 0
	for i := range got {
		if got[i] == want[i] {
			n++
		}
	}
	return fmt.Sprintf("%d/4", n)
}

type client struct {
	cmd *exec.Cmd
	in  io.WriteCloser
	out *bufio.Reader
	id  int
}

func dial(argv ...string) *client {
	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stderr = os.Stderr
	in := must(cmd.StdinPipe())
	out := must(cmd.StdoutPipe())
	must(0, cmd.Start())
	c := &client{cmd: cmd, in: in, out: bufio.NewReaderSize(out, 1<<20)}
	c.rpc("initialize", "{}")
	return c
}

func (c *client) close() { _ = c.in.Close(); _ = c.cmd.Wait() }

// peakMemory reads the process high-water mark, where the platform has one.
func (c *client) peakMemory() string {
	b, err := os.ReadFile(fmt.Sprintf("/proc/%d/status", c.cmd.Process.Pid))
	if err != nil {
		return "unmeasured"
	}
	for _, line := range strings.Split(string(b), "\n") {
		if f := strings.Fields(line); len(f) == 3 && f[0] == "VmHWM:" {
			kb, _ := strconv.Atoi(f[1])
			return fmt.Sprintf("%d MiB", kb/1024)
		}
	}
	return "unmeasured"
}

func (c *client) rpc(method, params string) (json.RawMessage, time.Duration) {
	c.id++
	begin := time.Now()
	must(fmt.Fprintf(c.in, `{"jsonrpc":"2.0","id":%d,"method":%q,"params":%s}`+"\n", c.id, method, params))
	line := must(c.out.ReadBytes('\n'))
	took := time.Since(begin)
	var m struct{ Result json.RawMessage }
	must(0, json.Unmarshal(line, &m))
	return m.Result, took
}

func (c *client) call(name, args string) (string, time.Duration) {
	raw, took := c.rpc("tools/call", fmt.Sprintf(`{"name":%q,"arguments":%s}`, name, args))
	var r struct {
		IsError bool
		Content []struct{ Text string }
	}
	must(0, json.Unmarshal(raw, &r))
	if r.IsError || len(r.Content) != 1 {
		must(0, fmt.Errorf("%s %s: %.300s", name, args, raw))
	}
	return r.Content[0].Text, took
}

func runsFile() string {
	f := must(os.CreateTemp("", "runs-"))
	_ = f.Close()
	return f.Name()
}

func executions(path string) int64 { return must(os.Stat(path)).Size() }

func median(d []time.Duration) time.Duration {
	sort.Slice(d, func(i, j int) bool { return d[i] < d[j] })
	return d[len(d)/2]
}

func row(cols ...any) {
	for i := range cols {
		cols[i] = fmt.Sprint(cols[i])
	}
	s := make([]string, len(cols))
	for i, c := range cols {
		s[i] = c.(string)
	}
	fmt.Println("| " + strings.Join(s, " | ") + " |")
}

func ms(d time.Duration) string { return fmt.Sprintf("%.1f ms", float64(d.Microseconds())/1000) }

type record struct {
	Amount                                  json.Number
	Customer, Region, Status, Created, Note string
	ID                                      json.Number
}

// readAll plays a perfect reader that has every row in context.
func readAll(rows []record) [4]string {
	list := make([]fixture.Charge, 0, len(rows))
	for _, r := range rows {
		id, _ := strconv.ParseInt(r.ID.String(), 10, 64)
		amount, _ := strconv.ParseFloat(r.Amount.String(), 64)
		list = append(list, fixture.Charge{ID: id, Customer: r.Customer, Region: r.Region, Status: r.Status, Cents: int64(amount*100 + 0.5)})
	}
	if len(list) == 0 {
		return [4]string{}
	}
	return truth(list)
}

func queries(mid int64) [4]string {
	return [4]string{
		`{"handle":"r1","where":[{"column":"status","op":"eq","value":"failed"}],"group_by":["region"],"aggregates":[{"fn":"sum","column":"amount"},{"fn":"count"}],"sort":[{"column":"sum(amount)","desc":true}],"limit":3}`,
		fmt.Sprintf(`{"handle":"r1","where":[{"column":"id","op":"eq","value":%d}],"select":["amount","customer","region","status"]}`, mid),
		`{"handle":"r1","aggregates":[{"fn":"count_distinct","column":"customer"}]}`,
		`{"handle":"r1","where":[{"column":"status","op":"eq","value":"failed"},{"column":"amount","op":"gte","value":990}],"select":["id","amount"],"sort":[{"column":"amount","desc":true}]}`,
	}
}

type page struct {
	Rows [][]json.RawMessage
	Next *int `json:"next_offset"`
}

func flat(p page) string {
	var b strings.Builder
	for _, r := range p.Rows {
		for i, c := range r {
			if i > 0 {
				b.WriteByte(',')
			}
			b.WriteString(norm(string(c)))
		}
		b.WriteByte(';')
	}
	return b.String()
}

func mcp(n int, list []fixture.Charge) {
	want := truth(list)
	args := fmt.Sprintf(`{"rows":%d}`, n)
	ledger, answers := filepath.Join(*bin, "ledger"), filepath.Join(*bin, "incur-answers")

	// Today: the whole result is the reply.
	runs := runsFile()
	os.Setenv("LEDGER_RUNS", runs)
	today := dial(ledger, "--mcp")
	tools, _ := today.rpc("tools/list", "{}")
	base := tokens(string(tools))
	text, _ := today.call("charges_list", args)
	var rows []record
	must(0, json.Unmarshal([]byte(text), &rows))
	row("MCP today: whole result", n, base+tokens(args)+tokens(text), 1, executions(runs), score(readAll(rows), want), "")
	todayText := text
	var lat []time.Duration
	for i := 0; i < *reps; i++ {
		_, d := today.call("charges_list", args)
		lat = append(lat, d)
	}
	today.close()
	todayLat := median(lat)

	// Best on the current stack: same snapshot, whole rows, no query language.
	runs = runsFile()
	os.Setenv("LEDGER_RUNS", runs)
	c := dial(answers, "--", ledger, "--mcp")
	tools, _ = c.rpc("tools/list", "{}")
	withTool := tokens(string(tools))
	text, _ = c.call("charges_list", args)
	first := text
	if first == todayText {
		row("Proxy: small result", n, withTool+tokens(args)+tokens(text), 1, executions(runs), score(readAll(rows), want), "byte-identical pass-through")
		c.close()
		return
	}
	spent, calls := withTool+tokens(args)+tokens(text), 1
	rows = rows[:0]
	for next := 0; ; {
		q := fmt.Sprintf(`{"handle":"r1","offset":%d,"select":["id","amount","customer","region","status","created","note"]}`, next)
		text, _ = c.call("result_query", q)
		spent += tokens(q) + tokens(text)
		calls++
		var p page
		must(0, json.Unmarshal([]byte(text), &p))
		for _, r := range p.Rows {
			rows = append(rows, record{ID: json.Number(r[0]), Amount: json.Number(r[1]), Customer: norm(string(r[2])), Region: norm(string(r[3])), Status: norm(string(r[4]))})
		}
		if p.Next == nil {
			break
		}
		next = *p.Next
	}
	row("Improved paging: frozen whole-row pages", n, spent, calls, executions(runs), score(readAll(rows), want), "")
	c.close()

	// Fundamentally different: ask the result.
	runs = runsFile()
	os.Setenv("LEDGER_RUNS", runs)
	c = dial(answers, "--", ledger, "--mcp")
	c.rpc("tools/list", "{}")
	text, _ = c.call("charges_list", args)
	memory := c.peakMemory()
	spent, calls = withTool+tokens(args)+tokens(text), 1
	var got [4]string
	qs := queries(list[len(list)/2].ID)
	largest := len(text)
	for i, q := range qs {
		// Follow next_offset, as the tool description says to.
		for next := 0; ; {
			ask := q
			if next > 0 {
				ask = fmt.Sprintf(`%s,"offset":%d}`, strings.TrimSuffix(q, "}"), next)
			}
			text, _ = c.call("result_query", ask)
			spent += tokens(ask) + tokens(text)
			calls++
			largest = max(largest, len(text))
			var p page
			must(0, json.Unmarshal([]byte(text), &p))
			got[i] += flat(p)
			if p.Next == nil {
				break
			}
			next = *p.Next
		}
	}
	row("Queryable snapshot", n, spent, calls, executions(runs), score(got, want), fmt.Sprintf("largest reply %d bytes", largest))

	// Negative control: one failed charge nudged by a cent must be caught.
	bad := append([]fixture.Charge(nil), list...)
	for i := range bad {
		if bad[i].Status == "failed" && strings.HasPrefix(want[0], bad[i].Region) {
			bad[i].Cents++
			break
		}
	}
	if score(got, truth(bad)) == "4/4" {
		must(0, fmt.Errorf("negative control failed: a changed cent went unnoticed"))
	}

	lat = nil
	var ask []time.Duration
	for i := 0; i < *reps; i++ {
		text, d := c.call("charges_list", args)
		lat = append(lat, d)
		var h struct{ Handle string }
		must(0, json.Unmarshal([]byte(text), &h))
		for _, q := range qs {
			_, d := c.call("result_query", strings.Replace(q, `"r1"`, strconv.Quote(h.Handle), 1))
			ask = append(ask, d)
		}
	}
	worst := ask[0]
	for _, d := range ask {
		worst = max(worst, d)
	}
	c.close()
	latency = append(latency, []any{n, ms(todayLat), ms(median(lat)), ms(median(ask)), ms(worst), memory})
}

var latency [][]any

func run(env []string, name string, argv ...string) string {
	cmd := exec.Command(name, argv...)
	cmd.Env = append(os.Environ(), env...)
	cmd.Stderr = os.Stderr
	return string(must(cmd.Output()))
}

var footer = regexp.MustCompile(`
\[truncated: showing tokens (\d+)–(\d+) of (\d+)\]
$`)

// tokenPages follows the footer until the end, as today's CLI invites.
func tokenPages(n, drift, limit int) (text string, spent, calls int, runs string) {
	runs = runsFile()
	for offset := 0; ; {
		argv := []string{"charges", "list", "--rows", fmt.Sprint(n), "--drift", fmt.Sprint(drift), "--token-limit", fmt.Sprint(limit), "--token-offset", fmt.Sprint(offset)}
		out := run([]string{"LEDGER_RUNS=" + runs}, filepath.Join(*bin, "ledger"), argv...)
		spent += tokens(out) + tokens(strings.Join(argv, " "))
		calls++
		m := footer.FindStringSubmatchIndex(out)
		if m == nil {
			return text + out, spent, calls, runs
		}
		text += out[:m[0]]
		end, total := out[m[4]:m[5]], out[m[6]:m[7]]
		if end == total {
			return text, spent, calls, runs
		}
		offset = must(strconv.Atoi(end))
	}
}

// toonRows reads the tabular rows the fixture produces; other lines are damage.
func toonRows(text string) (rows []record, damaged int) {
	lines := strings.Split(strings.TrimSpace(text), "\n")
	for _, line := range lines[1:] {
		f, err := csv.NewReader(strings.NewReader(strings.TrimSpace(line))).Read()
		if err != nil || len(f) != 7 || len(f[3]) != 16 || len(f[1]) != 20 {
			damaged++
			continue
		}
		rows = append(rows, record{Amount: json.Number(f[0]), Customer: f[2], ID: json.Number(f[3]), Region: f[5], Status: f[6]})
	}
	return
}

func cli(n int) {
	const limit = 4000
	list := fixture.Charges(n, 0)
	want := truth(list)

	text, spent, calls, runs := tokenPages(n, 0, limit)
	rows, _ := toonRows(text)
	row("CLI today: --token-limit pages", n, spent, calls, executions(runs), score(readAll(rows), want), "quiet data")

	text, spent, calls, runs = tokenPages(n, 3, limit)
	rows, damaged := toonRows(text)
	best := "0/4"
	var note string
	for k := int64(0); k < executions(runs); k++ {
		at := fixture.Charges(n, int(3*k))
		best = max(best, score(readAll(rows), truth(at))) // credit any single moment
	}
	ids := map[string]int{}
	for _, r := range rows {
		ids[r.ID.String()]++
	}
	dup, missing := 0, 0
	for _, k := range ids {
		dup += k - 1
	}
	for _, c := range list {
		if ids[fmt.Sprint(c.ID)] == 0 {
			missing++
		}
	}
	note = fmt.Sprintf("3 new rows per run: %d duplicated, %d of the original rows lost, %d damaged lines", dup, missing, damaged)
	row("CLI today: --token-limit pages", n, spent, calls, executions(runs), best, note)

	args := []string{"charges", "list", "--rows", fmt.Sprint(n), "--filter-output", "id,amount,customer,region,status"}
	out := run([]string{"LEDGER_RUNS=" + runsFile()}, filepath.Join(*bin, "ledger"), args...)
	rows = rows[:0]
	for _, line := range strings.Split(strings.TrimSpace(out), "\n")[1:] {
		f := must(csv.NewReader(strings.NewReader(strings.TrimSpace(line))).Read())
		rows = append(rows, record{Amount: json.Number(f[0]), Customer: f[1], ID: json.Number(f[2]), Region: f[3], Status: f[4]})
	}
	row("CLI today: --filter-output projection", n, tokens(out)+tokens(strings.Join(args, " ")), 1, 1, score(readAll(rows), want), "")

	// Strong control: an agent that has a shell and jq.
	if _, err := exec.LookPath("jq"); err != nil {
		return
	}
	mid := list[len(list)/2].ID
	progs := []string{
		`map(select(.status=="failed"))|group_by(.region)|map([.[0].region,(map(.amount)|add),length])|sort_by(-.[1])[:3][]`,
		fmt.Sprintf(`.[]|select(.id==%d)|[.amount,.customer,.region,.status]`, mid),
		`[[.[].customer]|unique|length]`,
		`map(select(.status=="failed" and .amount>=990))|sort_by(-.amount)[]|[.id,.amount]`,
	}
	runs = runsFile()
	var got, rounded [4]string
	spent = 0
	for i, prog := range progs {
		line := fmt.Sprintf(`%s charges list --rows %d --json | jq -c '%s'`, filepath.Join(*bin, "ledger"), n, prog)
		out := run([]string{"LEDGER_RUNS=" + runs}, "sh", "-c", line)
		spent += tokens(out) + tokens(strings.ReplaceAll(line, *bin+"/", ""))
		for _, l := range strings.Split(strings.TrimSpace(out), "\n") {
			var r []json.RawMessage
			if json.Unmarshal([]byte(l), &r) != nil {
				continue
			}
			got[i] += flat(page{Rows: [][]json.RawMessage{r}})
			for j, c := range r {
				if f, err := strconv.ParseFloat(string(c), 64); err == nil && strings.Contains(string(c), ".") {
					r[j] = json.RawMessage(strconv.FormatFloat(f, 'f', 2, 64))
				}
			}
			rounded[i] += flat(page{Rows: [][]json.RawMessage{r}})
		}
	}
	row("Shell agent today: --json piped to jq", n, spent, 4, executions(runs), score(got, want), "after rounding to cents: "+score(rounded, want))
}

func offline(n int) {
	empty := must(os.MkdirTemp("", "nocache-"))
	dead := []string{"TIKTOKEN_CACHE_DIR=" + empty, "HTTPS_PROXY=http://127.0.0.1:9", "https_proxy=http://127.0.0.1:9"}
	for _, format := range []string{"toon", "json", "jsonl"} {
		for _, e := range []struct {
			name string
			env  []string
		}{{"tokenizer cached", nil}, {"no network", dead}} {
			out := run(e.env, filepath.Join(*bin, "ledger"), "charges", "list", "--rows", fmt.Sprint(n), "--format", format, "--token-limit", "500")
			out = strings.TrimSuffix(out, "\n")
			body := footer.ReplaceAllString(out+"\n", "")
			row(format, e.name, 500, tokens(body))
		}
	}
}

func main() {
	flag.Parse()
	if tokens("unbelievableness{}") < 2 {
		must(0, fmt.Errorf("the cl100k tokenizer is unavailable, so token counts would be wrong; set TIKTOKEN_CACHE_DIR"))
	}
	fmt.Println("## Four questions, one result")
	fmt.Println()
	row("Design", "Rows", "Tokens in context", "Calls", "Command executions", "Correct", "Note")
	row("---", "---", "---", "---", "---", "---", "---")
	for _, s := range strings.Split(*sizes, ",") {
		n := must(strconv.Atoi(s))
		mcp(n, fixture.Charges(n, 0))
	}
	cli(*paged)
	fmt.Println("\n## Latency (median)")
	fmt.Println()
	row("Rows", "Today: call", "Proxy: call and summary", "Proxy: one question", "Proxy: slowest question", "Proxy: peak memory, one result")
	row("---", "---", "---", "---", "---", "---")
	for _, l := range latency {
		row(l...)
	}
	fmt.Println("\n## --token-limit 500: tokens actually returned")
	fmt.Println()
	row("Format", "Tokenizer", "Asked for", "Got")
	row("---", "---", "---", "---")
	offline(*paged)
}
