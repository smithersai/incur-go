package incur

import (
	"encoding/json"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func FuzzParseRepeatedLabels(f *testing.F) {
	f.Add("a=b", "-v", "")
	f.Add("東京", "--label=x", "a\nb")
	f.Fuzz(func(t *testing.T, a, b, c string) {
		got, err := Parse([]string{"--label=" + a, "-l", b, "--label", c}, batchOptions())
		if err != nil || !reflect.DeepEqual(got.Options, map[string]any{"label": []string{a, b, c}}) {
			t.Fatalf("got %#v, %v", got, err)
		}
	})
}

func FuzzParseCountStack(f *testing.F) {
	f.Add(uint8(2), uint8(4), true)
	f.Add(uint8(0), uint8(0), false)
	f.Fuzz(func(t *testing.T, left, right uint8, final bool) {
		stack := "-" + strings.Repeat("v", int(left)) + "d" + strings.Repeat("v", int(right))
		got, err := Parse([]string{stack, "--verbose", "--dry-run=" + strconv.FormatBool(final)}, batchOptions())
		want := map[string]any{"dryRun": final, "verbose": int(left) + int(right) + 1}
		if err != nil || !reflect.DeepEqual(got.Options, want) {
			t.Fatalf("got %#v, %v", got, err)
		}
	})
}

func FuzzParseIntegerSources(f *testing.F) {
	f.Add(-1)
	f.Add(0)
	f.Fuzz(func(t *testing.T, n int) {
		opts := batchOptions()
		text := strconv.Itoa(n)
		env, err := ParseEnv(opts.Options, map[string]string{"limit": text})
		if err != nil || env["limit"] != n {
			t.Fatalf("env %#v, %v", env, err)
		}
		got, err := Parse([]string{"--limit", text}, opts)
		if err != nil || !reflect.DeepEqual(got.Options, env) {
			t.Fatalf("argv %#v, %v", got, err)
		}
		opts.Defaults = map[string]string{"limit": text}
		got, err = Parse(nil, opts)
		if err != nil || !reflect.DeepEqual(got.Options, env) {
			t.Fatalf("defaults %#v, %v", got, err)
		}
	})
}

func FuzzFormatJSONLRecords(f *testing.F) {
	f.Add("\n\r", "🍵", "\x00")
	f.Add("", "{}", "\"")
	f.Fuzz(func(t *testing.T, a, b, c string) {
		if !utf8.ValidString(a) || !utf8.ValidString(b) || !utf8.ValidString(c) {
			t.Skip()
		}
		input := []string{a, b, c}
		out, err := FormatValue(input, FormatJSONL)
		lines := strings.Split(out, "\n")
		if err != nil || len(lines) != len(input) {
			t.Fatalf("output %q, %v", out, err)
		}
		for i, line := range lines {
			var got string
			if err := json.Unmarshal([]byte(line), &got); err != nil || got != input[i] {
				t.Fatalf("line %d: %q, %v", i, got, err)
			}
		}
	})
}

// The slice properties below exercise the laws in verify/filter_partition.smt2.
func sliceFixture(n uint8) []any {
	items := make([]any, int(n))
	for i := range items {
		items[i] = i
	}
	return items
}

func FuzzSlicePartition(f *testing.F) {
	f.Add(uint8(9), -2)
	f.Add(uint8(0), 10)
	f.Fuzz(func(t *testing.T, n uint8, pivot int) {
		items := sliceFixture(n)
		left, right := jsSlice(items, 0, pivot), jsSlice(items, pivot, len(items))
		if !slices.Equal(append(left, right...), items) {
			t.Fatalf("pivot %d failed to partition %d items", pivot, n)
		}
	})
}

func FuzzSliceRelativeBounds(f *testing.F) {
	f.Add(uint8(9), uint8(6), uint8(1))
	f.Fuzz(func(t *testing.T, n, a, b uint8) {
		items := sliceFixture(n)
		// Relative positions must be strictly negative. A relative zero would mean the beginning.
		start, end := -1-int(a), -1-int(b)
		got := jsSlice(items, start, end)
		want := jsSlice(items, max(0, len(items)+start), max(0, len(items)+end))
		if !slices.Equal(got, want) {
			t.Fatalf("relative slice %v, absolute %v", got, want)
		}
	})
}

func FuzzSliceComposition(f *testing.F) {
	f.Add(uint8(10), -8, -1, uint8(1), uint8(3))
	f.Add(uint8(2), 1, 0, uint8(4), uint8(1))
	f.Fuzz(func(t *testing.T, n uint8, start, end int, a, b uint8) {
		items := sliceFixture(n)
		window := jsSlice(items, start, end)
		got := jsSlice(window, int(a), int(b))
		base := len(jsSlice(items, 0, start))
		want := jsSlice(items, base+min(int(a), len(window)), base+min(int(b), len(window)))
		if !slices.Equal(got, want) {
			t.Fatalf("nested %v, flattened %v", got, want)
		}
	})
}
