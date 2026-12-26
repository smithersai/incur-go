package incur

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

func TestFilterUnicodeKeys(t *testing.T) {
	data := map[string]any{"café": "open", "注文": []any{map[string]any{"品名": "tea"}, map[string]any{"品名": "milk"}}}
	paths, err := ParseFilter("café,注文[0,1].品名")
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{"café": "open", "注文": []any{map[string]any{"品名": "tea"}}}
	if got := ApplyFilter(data, paths); !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func FuzzFilterKeyRoundTrip(f *testing.F) {
	for _, key := range []string{"hello", "café", "注文", "🍵", "e\u0301", "with space"} {
		f.Add(key)
	}
	f.Fuzz(func(t *testing.T, key string) {
		if key == "" || strings.ContainsAny(key, ".,[]") {
			t.Skip()
		}
		paths, err := ParseFilter(key)
		if err != nil || len(paths) != 1 || len(paths[0]) != 1 || paths[0][0] != (KeySegment{Key: key}) {
			t.Fatalf("key %q became %#v (%v)", key, paths, err)
		}
	})
}

func BenchmarkParseFilter(b *testing.B) {
	for _, tc := range []struct{ name, expr string }{{"scalar", "name"}, {"mixed", "name,orders[0,10].total,café"}, {"long", strings.Repeat("注文", 128) + ".amount"}} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := ParseFilter(tc.expr); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// Compare the slice implementation with an independent per-index membership
// test, including extreme negative offsets and reversed intervals.
func FuzzFilterSlice(f *testing.F) {
	f.Add("café", -3, -1)
	f.Add("items", 2, 0)
	f.Add("orders", math.MinInt, math.MaxInt)
	f.Fuzz(func(t *testing.T, text string, start, end int) {
		if len(text) > 4096 {
			t.Skip()
		}
		input := make([]any, len(text))
		var want []byte
		for i := range input {
			input[i] = text[i]
			afterStart := (start >= 0 && i >= start) || (start < 0 && i-len(text) >= start)
			beforeEnd := (end >= 0 && i < end) || (end < 0 && i-len(text) < end)
			if afterStart && beforeEnd {
				want = append(want, text[i])
			}
		}
		got := jsSlice(input, start, end)
		if len(got) != len(want) {
			t.Fatalf("slice [%d,%d] length %d, want %d", start, end, len(got), len(want))
		}
		for i, v := range got {
			if v != want[i] {
				t.Fatalf("item %d = %v, want %v", i, v, want[i])
			}
		}
	})
}
