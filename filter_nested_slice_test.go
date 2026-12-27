package incur

import (
	"fmt"
	"math"
	"reflect"
	"testing"
)

// Exercise the filter grammar and projection together. As in verify/filter_slice.smt2,
// compare each row's index to each bound independently of jsSlice.
func FuzzFilterNestedProjection(f *testing.F) {
	f.Add(uint8(4), -3, -1)
	f.Add(uint8(0), -1, 0)
	f.Add(uint8(5), 3, 1)
	f.Add(uint8(8), math.MinInt, math.MaxInt)
	f.Fuzz(func(t *testing.T, count uint8, start, end int) {
		users := make([]map[string]string, count)
		want := make([]any, 0)
		for i := range users {
			name := fmt.Sprintf("user-%d", i)
			users[i] = map[string]string{"name": name, "role": "member"}
			position := func(bound int) int {
				if bound < 0 {
					return i - len(users)
				}
				return i
			}
			if start <= position(start) && position(end) < end {
				want = append(want, map[string]any{"name": name})
			}
		}
		path := fmt.Sprintf("users[%d,%d].name", start, end)
		data := map[string]any{"users": users, "other": true}
		got := ApplyFilter(data, mustParseFilter(t, path))
		if !reflect.DeepEqual(got, map[string]any{"users": want}) {
			t.Fatalf("%s on %d rows returned %#v, want users %#v", path, count, got, want)
		}
	})
}
