package answers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"math/big"
	"sort"
	"strings"
)

// Query is the single tool the model gets. Every field is optional except the
// handle; with no fields it pages through the rows.
type Query struct {
	Handle     string      `json:"handle"`
	Table      string      `json:"table"`
	Where      []Cond      `json:"where"`
	GroupBy    []string    `json:"group_by"`
	Aggregates []Aggregate `json:"aggregates"`
	Select     []string    `json:"select"`
	Sort       []SortKey   `json:"sort"`
	Limit      *int        `json:"limit"`
	Offset     int         `json:"offset"`
	MaxBytes   int         `json:"max_bytes"`
}

// Cond is one ANDed predicate.
type Cond struct {
	Column string          `json:"column"`
	Op     string          `json:"op"`
	Value  json.RawMessage `json:"value"`
}

// Aggregate computes fn over a column. Output is named "fn(column)".
type Aggregate struct {
	Fn     string `json:"fn"`
	Column string `json:"column"`
}

// SortKey orders by a column or by an aggregate's output name.
type SortKey struct {
	Column string `json:"column"`
	Desc   bool   `json:"desc"`
}

func (t *Table) column(name string) (*Column, error) {
	if i, ok := t.byName[name]; ok {
		return t.Cols[i], nil
	}
	names := make([]string, 0, len(t.Cols))
	for _, c := range t.Cols {
		if len(names) == 40 {
			names = append(names, "...")
			break
		}
		names = append(names, c.Name)
	}
	return nil, fmt.Errorf("unknown column %q; columns are: %s", name, strings.Join(names, ", "))
}

func literal(raw json.RawMessage) (value, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return value{}, fmt.Errorf("value is required")
	}
	p := &scanner{b: raw}
	t := &Table{Rows: 1, byName: map[string]int{}, strID: map[string]int64{}}
	if err := p.cell(t, "v"); err != nil {
		return value{}, err
	}
	return t.at(t.Cols[0], 0), nil
}

type predicate func(row int) bool

func (t *Table) compile(c Cond) (predicate, error) {
	col, err := t.column(c.Column)
	if err != nil {
		return nil, err
	}
	switch c.Op {
	case "is_null":
		return func(r int) bool { return col.kind[r] <= kNull }, nil
	case "not_null":
		return func(r int) bool { return col.kind[r] > kNull }, nil
	case "in":
		var raws []json.RawMessage
		if err := json.Unmarshal(c.Value, &raws); err != nil {
			return nil, fmt.Errorf("op in needs an array value")
		}
		want := map[string]bool{}
		for _, raw := range raws {
			v, err := literal(raw)
			if err != nil {
				return nil, err
			}
			if err := t.checkType(col, v); err != nil {
				return nil, err
			}
			want[string(v.key(nil))] = true
		}
		var buf []byte
		return func(r int) bool {
			buf = t.at(col, r).key(buf[:0])
			return want[string(buf)]
		}, nil
	}

	v, err := literal(c.Value)
	if err != nil {
		return nil, fmt.Errorf("where %s: %w", c.Column, err)
	}
	if v.kind == kNull {
		return nil, fmt.Errorf("use op is_null or not_null to test %s for null", c.Column)
	}
	if v.kind == kJSON {
		return nil, fmt.Errorf("where %s: op %s needs a scalar value", c.Column, c.Op)
	}
	if err := t.checkType(col, v); err != nil {
		return nil, err
	}
	if c.Op == "contains" {
		if v.kind != kStr {
			return nil, fmt.Errorf("op contains needs a string value")
		}
		return func(r int) bool {
			k := col.kind[r]
			return (k == kStr || k == kJSON) && strings.Contains(t.strs[col.num[r]], v.str)
		}, nil
	}
	var test func(int) bool
	switch c.Op {
	case "eq":
		test = func(c int) bool { return c == 0 }
	case "ne":
		// Unlike SQL, a null is "not equal" to a value, so eq and ne partition the rows.
		return func(r int) bool { return compare(t.at(col, r), v) != 0 }, nil
	case "lt":
		test = func(c int) bool { return c < 0 }
	case "lte":
		test = func(c int) bool { return c <= 0 }
	case "gt":
		test = func(c int) bool { return c > 0 }
	case "gte":
		test = func(c int) bool { return c >= 0 }
	default:
		return nil, fmt.Errorf("unknown op %q; use eq, ne, lt, lte, gt, gte, contains, in, is_null, not_null", c.Op)
	}
	class := typeName(v)
	return func(r int) bool {
		cell := t.at(col, r)
		return typeName(cell) == class && test(compare(cell, v))
	}, nil
}

func typeName(v value) string {
	switch v.kind {
	case kFalse, kTrue:
		return "boolean"
	case kNum, kBig:
		return "number"
	case kStr:
		return "string"
	case kJSON:
		return "json"
	}
	return "null"
}

// checkType turns "amount" = "5" into an error instead of a silent empty answer.
func (t *Table) checkType(col *Column, v value) error {
	want := typeName(v)
	seen := map[string]bool{}
	for r := range col.kind {
		k := col.kind[r]
		name := typeName(value{kind: k})
		if name == want || (want == "string" && name == "json") {
			return nil
		}
		seen[name] = true
	}
	delete(seen, "null")
	have := make([]string, 0, len(seen))
	for name := range seen {
		have = append(have, name)
	}
	sort.Strings(have)
	if len(have) == 0 {
		return nil // column is entirely null: empty is the right answer
	}
	return fmt.Errorf("column %s holds %s, not %s", col.Name, strings.Join(have, "/"), want)
}

// accumulator sums exactly: int64 at a common scale, spilling to big.Rat.
type accumulator struct {
	n       int64
	sum     int64
	scale   uint8
	spill   *big.Rat
	best    value
	seen    map[string]struct{}
	nulls   int64
	started bool
}

func (a *accumulator) add(v value) {
	if v.rat == nil {
		sum, m, scale, ok := a.sum, v.num, a.scale, true
		if v.scale > scale {
			sum, ok = rescale(sum, scale, v.scale)
			scale = v.scale
		} else {
			m, ok = rescale(m, v.scale, scale)
		}
		if next := sum + m; ok && (next > sum) == (m > 0) {
			a.sum, a.scale = next, scale
			return
		}
	}
	if a.spill == nil {
		a.spill = new(big.Rat)
	}
	a.spill.Add(a.spill, v.asRat())
}

func (a *accumulator) total() *big.Rat {
	r := decimalRat(a.sum, a.scale)
	if a.spill != nil {
		r.Add(r, a.spill)
	}
	return r
}

func numberValue(r *big.Rat) value { return value{kind: kBig, rat: r, text: ratText(r)} }

type grid struct {
	cols    []string
	rows    int
	at      func(row, col int) value
	matched int
	nulls   map[string]int64
}

// Run executes the query and renders at most budget bytes, always ending on a
// row boundary.
func (t *Table) Run(q Query, budget int) ([]byte, error) {
	if q.Offset < 0 || (q.Limit != nil && *q.Limit < 0) {
		return nil, fmt.Errorf("offset and limit must not be negative")
	}
	preds := make([]predicate, len(q.Where))
	for i, c := range q.Where {
		p, err := t.compile(c)
		if err != nil {
			return nil, err
		}
		preds[i] = p
	}
	var match []int32
rows:
	for r := 0; r < t.Rows; r++ {
		for _, p := range preds {
			if !p(r) {
				continue rows
			}
		}
		match = append(match, int32(r))
	}

	var g grid
	var err error
	if len(q.GroupBy) > 0 || len(q.Aggregates) > 0 {
		if len(q.Select) > 0 {
			return nil, fmt.Errorf("select cannot be combined with group_by or aggregates")
		}
		g, err = t.aggregate(q, match)
	} else {
		g, err = t.project(q, match)
	}
	if err != nil {
		return nil, err
	}
	return render(q, g, budget)
}

func (t *Table) project(q Query, match []int32) (grid, error) {
	cols := t.Cols
	if len(q.Select) > 0 {
		cols = make([]*Column, len(q.Select))
		for i, name := range q.Select {
			c, err := t.column(name)
			if err != nil {
				return grid{}, err
			}
			cols[i] = c
		}
	}
	if len(q.Sort) > 0 {
		keys := make([]*Column, len(q.Sort))
		for i, s := range q.Sort {
			c, err := t.column(s.Column)
			if err != nil {
				return grid{}, err
			}
			keys[i] = c
		}
		sort.SliceStable(match, func(i, j int) bool {
			for k, c := range keys {
				if less, done := ordered(t.at(c, int(match[i])), t.at(c, int(match[j])), q.Sort[k].Desc); done {
					return less
				}
			}
			return false
		})
	}
	g := grid{rows: len(match), matched: len(match)}
	for _, c := range cols {
		g.cols = append(g.cols, c.Name)
	}
	g.at = func(r, c int) value { return t.at(cols[c], int(match[r])) }
	return g, nil
}

// ordered compares with nulls last in both directions.
func ordered(a, b value, desc bool) (less, done bool) {
	if a.isNull() || b.isNull() {
		return !a.isNull(), a.isNull() != b.isNull()
	}
	c := compare(a, b)
	if desc {
		c = -c
	}
	return c < 0, c != 0
}

func (t *Table) aggregate(q Query, match []int32) (grid, error) {
	g := grid{matched: len(match), nulls: map[string]int64{}}
	keys := make([]*Column, len(q.GroupBy))
	for i, name := range q.GroupBy {
		c, err := t.column(name)
		if err != nil {
			return g, err
		}
		keys[i] = c
		g.cols = append(g.cols, name)
	}
	aggs := q.Aggregates
	if len(aggs) == 0 {
		aggs = []Aggregate{{Fn: "count"}}
	}
	inputs := make([]*Column, len(aggs))
	for i, a := range aggs {
		switch a.Fn {
		case "count":
			if a.Column == "" {
				g.cols = append(g.cols, "count")
				continue
			}
		case "sum", "avg", "min", "max", "count_distinct":
		default:
			return g, fmt.Errorf("unknown fn %q; use count, sum, avg, min, max, count_distinct", a.Fn)
		}
		c, err := t.column(a.Column)
		if err != nil {
			return g, err
		}
		inputs[i] = c
		g.cols = append(g.cols, a.Fn+"("+a.Column+")")
	}

	type group struct {
		first int32
		acc   []accumulator
	}
	var groups []*group
	index := map[string]*group{}
	var buf []byte
	newGroup := func(first int32) *group {
		gr := &group{first: first, acc: make([]accumulator, len(aggs))}
		groups = append(groups, gr)
		return gr
	}
	if len(keys) == 0 {
		index[""] = newGroup(-1) // totals exist even for zero rows
	}
	for _, r := range match {
		buf = buf[:0]
		for _, c := range keys {
			buf = t.at(c, int(r)).key(buf)
		}
		gr := index[string(buf)]
		if gr == nil {
			gr = newGroup(r)
			index[string(buf)] = gr
		}
		for i := range aggs {
			acc := &gr.acc[i]
			if inputs[i] == nil {
				acc.n++
				continue
			}
			v := t.at(inputs[i], int(r))
			if v.isNull() {
				g.nulls[g.cols[len(keys)+i]]++
				continue
			}
			acc.n++
			switch aggs[i].Fn {
			case "sum", "avg":
				if !v.isNum() {
					return g, fmt.Errorf("%s(%s): row %d holds a %s, not a number", aggs[i].Fn, aggs[i].Column, r, typeName(v))
				}
				acc.add(v)
			case "min", "max":
				if !acc.started {
					acc.best, acc.started = v, true
					break
				}
				if typeName(v) != typeName(acc.best) {
					return g, fmt.Errorf("%s(%s): column mixes %s and %s", aggs[i].Fn, aggs[i].Column, typeName(acc.best), typeName(v))
				}
				if c := compare(v, acc.best); (aggs[i].Fn == "min" && c < 0) || (aggs[i].Fn == "max" && c > 0) {
					acc.best = v
				}
			case "count_distinct":
				if acc.seen == nil {
					acc.seen = map[string]struct{}{}
				}
				var kb [64]byte
				k := v.key(kb[:0])
				if _, ok := acc.seen[string(k)]; !ok {
					acc.seen[string(k)] = struct{}{}
				}
			}
		}
	}

	table := make([][]value, len(groups))
	for i, gr := range groups {
		row := make([]value, 0, len(g.cols))
		for _, c := range keys {
			row = append(row, t.at(c, int(gr.first)))
		}
		for j, a := range aggs {
			acc := &gr.acc[j]
			switch {
			case a.Fn == "count":
				row = append(row, value{kind: kNum, num: acc.n})
			case a.Fn == "count_distinct":
				row = append(row, value{kind: kNum, num: int64(len(acc.seen))})
			case acc.n == 0:
				row = append(row, value{kind: kNull})
			case a.Fn == "sum":
				row = append(row, numberValue(acc.total()))
			case a.Fn == "avg":
				total := acc.total()
				row = append(row, numberValue(total.Quo(total, new(big.Rat).SetInt64(acc.n))))
			default:
				row = append(row, acc.best)
			}
		}
		table[i] = row
	}
	if len(q.Sort) > 0 {
		pos := make([]int, len(q.Sort))
		for i, s := range q.Sort {
			pos[i] = -1
			for j, name := range g.cols {
				if name == s.Column {
					pos[i] = j
				}
			}
			if pos[i] < 0 {
				return g, fmt.Errorf("cannot sort by %q; output columns are: %s", s.Column, strings.Join(g.cols, ", "))
			}
		}
		sort.SliceStable(table, func(i, j int) bool {
			for k, p := range pos {
				if less, done := ordered(table[i][p], table[j][p], q.Sort[k].Desc); done {
					return less
				}
			}
			return false
		})
	}
	g.rows = len(table)
	g.at = func(r, c int) value { return table[r][c] }
	return g, nil
}

func render(q Query, g grid, budget int) ([]byte, error) {
	if q.MaxBytes > 0 {
		budget = q.MaxBytes
	}
	end := g.rows
	if q.Limit != nil && *q.Limit < end-q.Offset {
		end = q.Offset + *q.Limit
	}
	head := []byte(fmt.Sprintf(`{"matched_rows":%d,"output_rows":%d`, g.matched, g.rows))
	if len(g.nulls) > 0 {
		b, _ := json.Marshal(g.nulls)
		head = append(append(head, `,"nulls_skipped":`...), b...)
	}
	names, _ := json.Marshal(g.cols)
	head = append(append(append(head, `,"columns":`...), names...), `,"rows":[`...)

	const tail = 48 // room for ],"next_offset":N}
	out := head
	r := q.Offset
	for ; r < end; r++ {
		mark := len(out)
		if r > q.Offset {
			out = append(out, ',')
		}
		out = append(out, '[')
		for c := range g.cols {
			if c > 0 {
				out = append(out, ',')
			}
			out = g.at(r, c).appendJSON(out)
		}
		out = append(out, ']')
		if len(out)+tail > budget {
			if r == q.Offset {
				return nil, fmt.Errorf("output row %d needs %d bytes, over the %d byte budget; select fewer columns or raise max_bytes", r, len(out)+tail, budget)
			}
			out = out[:mark]
			break
		}
	}
	if len(out)+tail > budget {
		return nil, fmt.Errorf("the header alone exceeds the %d byte budget; select fewer columns or raise max_bytes", budget)
	}
	if r < end {
		return append(out, fmt.Sprintf(`],"next_offset":%d}`, r)...), nil
	}
	return append(out, `],"next_offset":null}`...), nil
}
