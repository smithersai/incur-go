package answers

import (
	"encoding/json"
	"fmt"
)

const maxShownValues = 8

type columnSummary struct {
	Name   string            `json:"name"`
	Type   string            `json:"type"`
	Nulls  int               `json:"nulls,omitempty"`
	Values []json.RawMessage `json:"values,omitempty"`
	Min    json.RawMessage   `json:"min,omitempty"`
	Max    json.RawMessage   `json:"max,omitempty"`
}

type tableSummary struct {
	Table   string          `json:"table"`
	Rows    int             `json:"rows"`
	Columns []columnSummary `json:"columns"`
	Sample  json.RawMessage `json:"first_row,omitempty"`
}

type summary struct {
	Handle string          `json:"handle"`
	Notice string          `json:"notice"`
	Bytes  int             `json:"full_result_bytes"`
	Rest   json.RawMessage `json:"document,omitempty"`
	Tables []tableSummary  `json:"tables"`
}

func (t *Table) summarize(c *Column) columnSummary {
	s := columnSummary{Name: c.Name}
	types := map[string]bool{}
	distinct := map[string]value{}
	var order []string
	var lo, hi value
	started := false
	var buf []byte
	for r := range c.kind {
		v := t.at(c, r)
		if v.isNull() {
			s.Nulls++
			continue
		}
		if name := typeName(v); !types[name] {
			types[name] = true
			if s.Type != "" {
				s.Type += "|"
			}
			s.Type += name
		}
		if len(distinct) <= maxShownValues {
			buf = v.key(buf[:0])
			if _, ok := distinct[string(buf)]; !ok {
				distinct[string(buf)] = v
				order = append(order, string(buf))
			}
		}
		if !started {
			lo, hi, started = v, v, true
		} else if compare(v, lo) < 0 {
			lo = v
		} else if compare(v, hi) > 0 {
			hi = v
		}
	}
	if s.Type == "" {
		s.Type = "null"
		return s
	}
	short := func(v value) json.RawMessage {
		b := v.appendJSON(nil)
		if len(b) > 60 {
			return nil
		}
		return b
	}
	if len(distinct) <= maxShownValues {
		for _, k := range order {
			b := short(distinct[k])
			if b == nil {
				s.Values = nil
				break
			}
			s.Values = append(s.Values, b)
		}
	}
	if s.Values == nil && s.Type != "json" {
		s.Min, s.Max = short(lo), short(hi)
	}
	return s
}

// Summary describes the snapshot in at most budget bytes, or fails. It never
// silently omits a table or a column.
func (s *Snapshot) Summary(handle, tool string, budget int) ([]byte, error) {
	out := summary{Handle: handle, Bytes: s.Bytes, Notice: fmt.Sprintf(
		"The result is too large to show. This is a summary, not the data. Nothing was dropped: ask %s with this handle for exact filters, totals, top-N or rows. Do not re-run the command to see more.", tool)}
	if len(s.Rest) > 0 && s.Rest[0] == '{' {
		if _, isRoot := s.table("$"); isRoot != nil {
			out.Rest = s.Rest
		}
	}
	for _, t := range s.Tables {
		ts := tableSummary{Table: t.Path, Rows: t.Rows, Columns: []columnSummary{}}
		for _, c := range t.Cols {
			ts.Columns = append(ts.Columns, t.summarize(c))
		}
		if t.Rows > 0 {
			one := 1
			if b, err := t.Run(Query{Limit: &one}, 1200); err == nil {
				var row struct{ Rows []json.RawMessage }
				if json.Unmarshal(b, &row) == nil && len(row.Rows) == 1 {
					ts.Sample = row.Rows[0]
				}
			}
		}
		out.Tables = append(out.Tables, ts)
	}
	// Shed convenience, in order, before giving up.
	for step := 0; step < 3; step++ {
		b, err := json.Marshal(out)
		if err != nil {
			return nil, err
		}
		if len(b) <= budget {
			return b, nil
		}
		for i := range out.Tables {
			if step == 0 {
				out.Tables[i].Sample = nil
				continue
			}
			for j := range out.Tables[i].Columns {
				c := &out.Tables[i].Columns[j]
				c.Values, c.Min, c.Max = nil, nil, nil
			}
		}
	}
	return nil, fmt.Errorf("%w: summary exceeds %d bytes", ErrShape, budget)
}

func (s *Snapshot) table(path string) (*Table, error) {
	if path == "" && len(s.Tables) == 1 {
		return s.Tables[0], nil
	}
	names := make([]string, len(s.Tables))
	for i, t := range s.Tables {
		if t.Path == path {
			return t, nil
		}
		names[i] = t.Path
	}
	return nil, fmt.Errorf("choose a table: %q", names)
}
