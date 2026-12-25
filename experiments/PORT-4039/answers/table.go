// Package answers keeps a large command result outside the model's context and
// lets the model ask exact questions about it in a bounded number of bytes.
package answers

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Cell kinds. Missing (key absent) and null (key present, JSON null) stay distinct.
const (
	kMissing uint8 = iota
	kNull
	kFalse
	kTrue
	kNum  // num * 10^-scale, chosen only when it reproduces the source text exactly
	kBig  // any other number: num indexes Table.bigs
	kStr  // num indexes Table.strs
	kJSON // array or empty object kept as source text: num indexes Table.strs
)

const (
	maxColumns  = 512
	maxExponent = 400 // refuse 1e999999999 rather than materialise it
	maxDepth    = 64
)

// ErrShape means the payload cannot be represented faithfully. Callers must
// forward the original instead of guessing.
var ErrShape = errors.New("result has no faithful table representation")

type bigNum struct {
	text  string
	rat   *big.Rat
	mant  int64
	scale uint8
	small bool // mant/scale are valid, so 1e3 groups with 1000
}

// Column is one flattened field ("customer.region").
type Column struct {
	Name  string
	kind  []uint8
	scale []uint8
	num   []int64
}

// Table is a columnar copy of one JSON array.
type Table struct {
	Path string
	Rows int
	Cols []*Column

	byName map[string]int
	strs   []string
	strID  map[string]int64
	bigs   []bigNum
}

// Snapshot is one captured command result.
type Snapshot struct {
	Tables []*Table
	// Rest is the document with every array replaced by {"$table": path}.
	Rest  []byte
	Bytes int
}

// Parse builds a Snapshot. The JSON is validated first, so the scanner below
// can assume well-formed input.
func Parse(src []byte) (*Snapshot, error) {
	if !json.Valid(src) {
		return nil, fmt.Errorf("%w: not JSON", ErrShape)
	}
	if !utf8.Valid(src) {
		return nil, fmt.Errorf("%w: not UTF-8", ErrShape)
	}
	p := &scanner{b: src}
	s := &Snapshot{Bytes: len(src)}
	var rest bytes.Buffer
	if err := p.document(s, "$", &rest, 0); err != nil {
		return nil, err
	}
	if len(s.Tables) == 0 {
		return nil, fmt.Errorf("%w: no array", ErrShape)
	}
	s.Rest = rest.Bytes()
	return s, nil
}

type scanner struct {
	b []byte
	i int
}

func (p *scanner) ws() {
	for p.i < len(p.b) {
		switch p.b[p.i] {
		case ' ', '\n', '\t', '\r':
			p.i++
		default:
			return
		}
	}
}

// next skips whitespace and reports whether it consumed c.
func (p *scanner) next(c byte) bool {
	p.ws()
	if p.i < len(p.b) && p.b[p.i] == c {
		p.i++
		return true
	}
	return false
}

func (p *scanner) rawString() []byte {
	p.ws()
	start := p.i
	p.i++
	for p.b[p.i] != '"' {
		if p.b[p.i] == '\\' {
			p.i++
		}
		p.i++
	}
	p.i++
	return p.b[start:p.i]
}

func unquote(raw []byte) (string, error) {
	if bytes.IndexByte(raw, '\\') < 0 {
		return string(raw[1 : len(raw)-1]), nil
	}
	var s string
	err := json.Unmarshal(raw, &s)
	return s, err
}

// skip returns the source text of the next value.
func (p *scanner) skip() []byte {
	p.ws()
	start := p.i
	depth := 0
	for p.i < len(p.b) {
		switch p.b[p.i] {
		case '"':
			p.rawString()
			if depth == 0 {
				return p.b[start:p.i]
			}
			continue
		case '[', '{':
			depth++
		case ']', '}':
			if depth == 0 {
				return p.b[start:p.i]
			}
			depth--
			if depth == 0 {
				p.i++
				return p.b[start:p.i]
			}
		case ',', ' ', '\n', '\t', '\r':
			if depth == 0 {
				return p.b[start:p.i]
			}
		}
		p.i++
	}
	return p.b[start:p.i]
}

func escapeKey(k string) string {
	return strings.ReplaceAll(strings.ReplaceAll(k, `\`, `\\`), ".", `\.`)
}

func (p *scanner) document(s *Snapshot, path string, rest *bytes.Buffer, depth int) error {
	if depth > maxDepth {
		return fmt.Errorf("%w: nested too deeply", ErrShape)
	}
	p.ws()
	switch p.b[p.i] {
	case '[':
		t, err := p.table(path)
		if err != nil {
			return err
		}
		for _, other := range s.Tables {
			if other.Path == path {
				return fmt.Errorf("%w: duplicate key %s", ErrShape, path)
			}
		}
		s.Tables = append(s.Tables, t)
		ref, _ := json.Marshal(map[string]string{"$table": path})
		rest.Write(ref)
	case '{':
		p.i++
		rest.WriteByte('{')
		for n := 0; !p.next('}'); n++ {
			if n > 0 {
				p.next(',')
				rest.WriteByte(',')
			}
			raw := p.rawString()
			key, err := unquote(raw)
			if err != nil {
				return err
			}
			p.next(':')
			rest.Write(raw)
			rest.WriteByte(':')
			if err := p.document(s, path+"."+escapeKey(key), rest, depth+1); err != nil {
				return err
			}
		}
		rest.WriteByte('}')
	default:
		rest.Write(p.skip())
	}
	return nil
}

func (p *scanner) table(path string) (*Table, error) {
	t := &Table{Path: path, byName: map[string]int{}, strID: map[string]int64{}}
	p.next('[')
	for !p.next(']') {
		if t.Rows > 0 {
			p.next(',')
		}
		t.Rows++
		p.ws()
		var err error
		if p.b[p.i] == '{' {
			err = p.object(t, "", 0)
		} else {
			err = p.cell(t, "$value")
		}
		if err != nil {
			return nil, err
		}
	}
	for _, c := range t.Cols {
		c.pad(t.Rows)
	}
	t.strID = nil // only needed while loading
	return t, nil
}

func (p *scanner) object(t *Table, prefix string, depth int) error {
	if depth > maxDepth {
		return fmt.Errorf("%w: nested too deeply", ErrShape)
	}
	p.next('{')
	for n := 0; !p.next('}'); n++ {
		if n > 0 {
			p.next(',')
		}
		key, err := unquote(p.rawString())
		if err != nil {
			return err
		}
		p.next(':')
		p.ws()
		name := prefix + escapeKey(key)
		if p.b[p.i] == '{' {
			mark := p.i
			p.i++
			empty := p.next('}')
			p.i = mark
			if !empty {
				if err := p.object(t, name+".", depth+1); err != nil {
					return err
				}
				continue
			}
		}
		if err := p.cell(t, name); err != nil {
			return err
		}
	}
	return nil
}

func (c *Column) pad(rows int) {
	for len(c.kind) < rows {
		c.kind = append(c.kind, kMissing)
		c.scale = append(c.scale, 0)
		c.num = append(c.num, 0)
	}
}

func (t *Table) intern(s string) int64 {
	id, ok := t.strID[s]
	if !ok {
		id = int64(len(t.strs))
		t.strs = append(t.strs, s)
		t.strID[s] = id
	}
	return id
}

func (p *scanner) cell(t *Table, name string) error {
	ci, ok := t.byName[name]
	if !ok {
		if len(t.Cols) == maxColumns {
			return fmt.Errorf("%w: more than %d columns", ErrShape, maxColumns)
		}
		ci = len(t.Cols)
		t.byName[name] = ci
		t.Cols = append(t.Cols, &Column{Name: name})
	}
	c := t.Cols[ci]
	if len(c.kind) == t.Rows {
		return fmt.Errorf("%w: duplicate key %s", ErrShape, name)
	}
	c.pad(t.Rows - 1)

	var kind, scale uint8
	var num int64
	switch p.b[p.i] {
	case '"':
		s, err := unquote(p.rawString())
		if err != nil {
			return err
		}
		kind, num = kStr, t.intern(s)
	case '[', '{':
		kind, num = kJSON, t.intern(string(p.skip()))
	case 'n':
		p.skip()
		kind = kNull
	case 't':
		p.skip()
		kind = kTrue
	case 'f':
		p.skip()
		kind = kFalse
	default:
		raw := p.skip()
		if m, sc, ok := exactDecimal(raw); ok {
			kind, num, scale = kNum, m, sc
			break
		}
		b, err := parseBig(string(raw))
		if err != nil {
			return err
		}
		kind, num = kBig, int64(len(t.bigs))
		t.bigs = append(t.bigs, b)
	}
	c.kind = append(c.kind, kind)
	c.scale = append(c.scale, scale)
	c.num = append(c.num, num)
	return nil
}

// exactDecimal accepts plain decimals that fit int64 and print back unchanged.
func exactDecimal(raw []byte) (int64, uint8, bool) {
	i, neg := 0, false
	if raw[0] == '-' {
		neg, i = true, 1
	}
	if len(raw)-i > 19 { // at most 18 digits plus a point: cannot overflow
		return 0, 0, false
	}
	var m int64
	digits := 0
	point := -1
	for ; i < len(raw); i++ {
		switch ch := raw[i]; {
		case ch == '.':
			point = digits
		case ch >= '0' && ch <= '9':
			m = m*10 + int64(ch-'0')
			digits++
		default:
			return 0, 0, false
		}
	}
	if digits > 18 || (neg && m == 0) { // -0 keeps its text
		return 0, 0, false
	}
	if neg {
		m = -m
	}
	if point < 0 {
		return m, 0, true
	}
	return m, uint8(digits - point), true
}

func parseBig(text string) (bigNum, error) {
	if e := strings.IndexAny(text, "eE"); e >= 0 {
		exp, err := strconv.Atoi(text[e+1:])
		if err != nil || exp > maxExponent || exp < -maxExponent {
			return bigNum{}, fmt.Errorf("%w: exponent out of range in %.40s", ErrShape, text)
		}
	}
	r, ok := new(big.Rat).SetString(text)
	if !ok {
		return bigNum{}, fmt.Errorf("%w: number %.40s", ErrShape, text)
	}
	b := bigNum{text: text, rat: r}
	if m, s, ok := exactDecimal([]byte(ratText(r))); ok {
		b.mant, b.scale, b.small = m, s, true
	}
	return b, nil
}

var pow10 = func() (p [19]int64) {
	p[0] = 1
	for i := 1; i < len(p); i++ {
		p[i] = p[i-1] * 10
	}
	return
}()

func decimalRat(m int64, scale uint8) *big.Rat {
	return new(big.Rat).SetFrac(big.NewInt(m), big.NewInt(pow10[scale]))
}

func decimalText(m int64, scale uint8) string {
	if scale == 0 {
		return strconv.FormatInt(m, 10)
	}
	sign := ""
	u := uint64(m)
	if m < 0 {
		sign, u = "-", uint64(-m)
	}
	d := strconv.FormatUint(u, 10)
	for len(d) <= int(scale) {
		d = "0" + d
	}
	return sign + d[:len(d)-int(scale)] + "." + d[len(d)-int(scale):]
}

// ratText prints exactly when the decimal terminates, else to 12 places.
func ratText(r *big.Rat) string {
	if r.IsInt() {
		return r.Num().String()
	}
	n, exact := r.FloatPrec()
	if !exact {
		n = 12
	}
	return r.FloatString(n)
}

// value is one comparable cell.
type value struct {
	kind  uint8
	num   int64
	scale uint8
	str   string
	rat   *big.Rat
	text  string // source text for kBig
}

func (t *Table) at(c *Column, row int) value {
	v := value{kind: c.kind[row], num: c.num[row], scale: c.scale[row]}
	switch v.kind {
	case kStr, kJSON:
		v.str = t.strs[v.num]
	case kBig:
		b := &t.bigs[v.num]
		v.text, v.rat = b.text, b.rat
		if b.small {
			v.num, v.scale = b.mant, b.scale
		}
	}
	return v
}

func (v value) isNum() bool  { return v.kind == kNum || v.kind == kBig }
func (v value) isNull() bool { return v.kind == kMissing || v.kind == kNull }

func (v value) asRat() *big.Rat {
	if v.rat != nil {
		return v.rat
	}
	return decimalRat(v.num, v.scale)
}

func (v value) appendJSON(b []byte) []byte {
	switch v.kind {
	case kFalse:
		return append(b, "false"...)
	case kTrue:
		return append(b, "true"...)
	case kNum:
		return append(b, decimalText(v.num, v.scale)...)
	case kBig:
		return append(b, v.text...)
	case kStr:
		return appendString(b, v.str)
	case kJSON:
		return append(b, v.str...)
	}
	return append(b, "null"...)
}

func appendString(b []byte, s string) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(s)
	return append(b, bytes.TrimRight(buf.Bytes(), "\n")...)
}

func rank(v value) int {
	switch v.kind {
	case kFalse:
		return 0
	case kTrue:
		return 1
	case kNum, kBig:
		return 2
	case kStr:
		return 3
	case kJSON:
		return 4
	}
	return 5 // nulls sort last
}

func compare(a, b value) int {
	if ra, rb := rank(a), rank(b); ra != rb {
		return ra - rb
	}
	switch {
	case a.isNum():
		if a.rat == nil && b.rat == nil {
			if a.scale == b.scale {
				switch {
				case a.num < b.num:
					return -1
				case a.num > b.num:
					return 1
				}
				return 0
			}
			if x, ok := rescale(a.num, a.scale, b.scale); ok && a.scale < b.scale {
				return compare(value{kind: kNum, num: x, scale: b.scale}, b)
			}
			if y, ok := rescale(b.num, b.scale, a.scale); ok && b.scale < a.scale {
				return compare(a, value{kind: kNum, num: y, scale: a.scale})
			}
		}
		return a.asRat().Cmp(b.asRat())
	case a.kind == kStr || a.kind == kJSON:
		return strings.Compare(a.str, b.str)
	}
	return 0
}

// rescale raises the scale of m, reporting false on overflow.
func rescale(m int64, from, to uint8) (int64, bool) {
	if to < from {
		return 0, false
	}
	f := pow10[to-from]
	if m > math.MaxInt64/f || m < math.MinInt64/f {
		return 0, false
	}
	return m * f, true
}

// key appends an identity for grouping: equal numbers share one key.
func (v value) key(b []byte) []byte {
	switch v.kind {
	case kNum, kBig:
		if v.kind == kBig {
			if m, s, ok := exactDecimal([]byte(ratText(v.rat))); !ok || decimalRat(m, s).Cmp(v.rat) != 0 {
				return append(append(append(b, 'B'), v.rat.RatString()...), 0)
			}
		}
		m, s := v.num, v.scale
		for s > 0 && m%10 == 0 {
			m, s = m/10, s-1
		}
		b = append(b, 'N', s)
		for i := 0; i < 8; i++ {
			b = append(b, byte(m>>(8*i)))
		}
		return b
	case kStr, kJSON:
		b = append(b, 'S'+v.kind-kStr)
		b = strconv.AppendInt(b, int64(len(v.str)), 10)
		return append(append(b, ':'), v.str...)
	case kMissing:
		return append(b, '0'+kNull) // absent and null group together
	}
	return append(b, '0'+v.kind)
}
