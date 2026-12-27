package incur

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

// Seeds run under plain go test. To explore further, run one target at a time:
//
//	go test -run='^$' -fuzz='^FuzzAliasStack$' -fuzztime=30s .

// fuzzDecimal renders integral parser results exactly, so rounding shows up as different digits.
func fuzzDecimal(value any) string {
	if n, ok := value.(float64); ok {
		return strconv.FormatFloat(n, 'f', 0, 64)
	}
	return fmt.Sprint(value)
}

func fuzzRejectsField(t *testing.T, argv []string, opts ParseOptions, path string) {
	t.Helper()
	got, err := Parse(argv, opts)
	var invalid *ValidationError
	if !errors.As(err, &invalid) || len(invalid.FieldErrors) != 1 || invalid.FieldErrors[0].Path != path {
		t.Fatalf("replay argv %q: got %#v, %v, want one validation error at %q", argv, got, err, path)
	}
}

// Every spelling of an unsigned ID keeps all its digits and never matches its neighbor.
func FuzzUnsignedNumberPrecision(f *testing.F) {
	f.Add(uint64(0), uint8(2), true, true)
	f.Add(uint64(1<<53-1), uint8(0), false, true)
	f.Add(uint64(1<<53+1), uint8(0), true, true)
	f.Add(uint64(math.MaxInt64), uint8(1), false, true)
	f.Add(uint64(1<<63), uint8(3), false, false)
	f.Add(uint64(math.MaxUint64-1), uint8(1), true, true)

	f.Fuzz(func(t *testing.T, id uint64, zeros uint8, plus, grouped bool) {
		want := strconv.FormatUint(id, 10)
		raw := strings.Repeat("0", int(zeros%8)) + want
		if grouped {
			raw = strings.Join(strings.Split(raw, ""), "_")
		}
		if plus {
			raw = "+" + raw
		}
		argv := []string{"--id=" + raw}
		field := &JSONSchema{Type: "number", Const: id}
		opts := ParseOptions{Options: contractObject(map[string]*JSONSchema{"id": field})}

		got, err := Parse(argv, opts)
		if err != nil || fuzzDecimal(got.Options["id"]) != want {
			t.Fatalf("replay argv %q, const %d: got %#v, %v, want %s", argv, id, got.Options["id"], err, want)
		}
		field.Const = id ^ 1
		fuzzRejectsField(t, argv, opts, "id")
	})
}

// Integers are exact inside the native int range and rejected outside it, however the flag is spelled.
func FuzzIntegerOptionRange(f *testing.F) {
	f.Add(uint64(0), true)
	f.Add(uint64(1<<53+1), true)
	f.Add(uint64(math.MaxInt), false)
	f.Add(uint64(math.MaxInt)+1, false)
	f.Add(uint64(math.MaxInt)+1, true)
	f.Add(uint64(math.MaxInt)+2, true)
	f.Add(uint64(math.MaxUint64), false)

	f.Fuzz(func(t *testing.T, magnitude uint64, negative bool) {
		raw := strconv.FormatUint(magnitude, 10)
		want, limit := raw, uint64(math.MaxInt)
		if negative {
			raw = "-" + raw
			limit++ // Two's complement has one extra negative value.
			if magnitude != 0 {
				want = raw
			}
		}
		opts := ParseOptions{
			Options: contractObject(map[string]*JSONSchema{"maxItems": {Type: "integer"}}),
			Alias:   map[string]string{"maxItems": "n"},
		}
		for _, argv := range [][]string{{"--max-items=" + raw}, {"--maxItems", raw}, {"-n", raw}} {
			if magnitude > limit {
				fuzzRejectsField(t, argv, opts, "maxItems")
				continue
			}
			got, err := Parse(argv, opts)
			value, ok := got.Options["maxItems"].(int)
			if err != nil || !ok || strconv.Itoa(value) != want {
				t.Fatalf("replay argv %q: got %#v, %v, want int %s", argv, got.Options["maxItems"], err, want)
			}
		}
	})
}

// A stack holds switches and at most one trailing value alias, which consumes exactly one token.
func FuzzAliasStack(f *testing.F) {
	f.Add("v", "")
	f.Add("dvvd", "")
	f.Add("l", "-v")
	f.Add("vvdl", "--no-dry-run")
	f.Add("vlv", "unused")
	f.Add("ll", "unused")
	f.Add("dzl", "unused")
	f.Add("vz", "unused")

	f.Fuzz(func(t *testing.T, input, value string) {
		// Keep readable seeds and fold every other rune into the alias alphabet; z is undeclared.
		stack := strings.Map(func(r rune) rune {
			if strings.ContainsRune("vdlz", r) {
				return r
			}
			return rune("vdlz"[r&3])
		}, input)
		if stack == "" {
			t.Skip("a lone dash is a positional")
		}
		stop := strings.IndexAny(stack, "lz")
		takesValue := stop == len(stack)-1 && stack[stop] == 'l'
		argv := []string{"--verbose", "--no-dry-run", "-" + stack}
		if takesValue {
			argv = append(argv, value)
		}
		argv = append(argv, "tail")
		opts := batchOptions()
		opts.Args = contractObject(map[string]*JSONSchema{"input": {Type: "string"}})
		got, err := Parse(argv, opts)

		if stop >= 0 && !takesValue {
			want := "Unknown flag: -z"
			if stack[stop] == 'l' {
				want = "Non-boolean flag -l must be last in a stacked alias"
			}
			var parse *ParseError
			if !errors.As(err, &parse) || parse.Message != want || got.Args != nil || got.Options != nil {
				t.Fatalf("replay argv %q: got %#v, %v, want only error %q", argv, got, err, want)
			}
			return
		}

		want := ParseResult{
			Args: map[string]any{"input": "tail"},
			Options: map[string]any{
				"verbose": 1 + strings.Count(stack, "v"),
				"dryRun":  strings.Contains(stack, "d"),
			},
		}
		if takesValue {
			want.Options["label"] = []string{value}
		}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("replay argv %q: got %#v, %v, want %#v", argv, got, err, want)
		}
	})
}
