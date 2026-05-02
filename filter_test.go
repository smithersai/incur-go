package incur

import (
	"reflect"
	"testing"
)

func TestParseFilter(t *testing.T) {
	tests := []struct {
		name       string
		expression string
		want       []FilterPath
	}{
		{
			name:       "single key",
			expression: "foo",
			want: []FilterPath{
				{KeySegment{Key: "foo"}},
			},
		},
		{
			name:       "dot notation",
			expression: "bar.baz",
			want: []FilterPath{
				{KeySegment{Key: "bar"}, KeySegment{Key: "baz"}},
			},
		},
		{
			name:       "slice notation",
			expression: "items[0,3]",
			want: []FilterPath{
				{KeySegment{Key: "items"}, SliceSegment{Start: 0, End: 3}},
			},
		},
		{
			name:       "mixed keys and slices",
			expression: "a.b.c[0,10]",
			want: []FilterPath{
				{
					KeySegment{Key: "a"},
					KeySegment{Key: "b"},
					KeySegment{Key: "c"},
					SliceSegment{Start: 0, End: 10},
				},
			},
		},
		{
			name:       "multiple paths",
			expression: "name,age",
			want: []FilterPath{
				{KeySegment{Key: "name"}},
				{KeySegment{Key: "age"}},
			},
		},
		{
			name:       "nested and sliced paths",
			expression: "users.name,posts[0,5].title",
			want: []FilterPath{
				{KeySegment{Key: "users"}, KeySegment{Key: "name"}},
				{KeySegment{Key: "posts"}, SliceSegment{Start: 0, End: 5}, KeySegment{Key: "title"}},
			},
		},
		{
			name:       "slice followed by dot path",
			expression: "items[0,3].name",
			want: []FilterPath{
				{
					KeySegment{Key: "items"},
					SliceSegment{Start: 0, End: 3},
					KeySegment{Key: "name"},
				},
			},
		},
		{
			name:       "comma inside slice is not a separator",
			expression: "foo,items[0,3],bar",
			want: []FilterPath{
				{KeySegment{Key: "foo"}},
				{KeySegment{Key: "items"}, SliceSegment{Start: 0, End: 3}},
				{KeySegment{Key: "bar"}},
			},
		},
		{
			name:       "empty expression",
			expression: "",
			want:       []FilterPath{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseFilter(tt.expression)
			if err != nil {
				t.Fatalf("ParseFilter(%q) returned unexpected error: %v", tt.expression, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ParseFilter(%q) = %#v, want %#v", tt.expression, got, tt.want)
			}
		})
	}
}

func TestParseFilter_Errors(t *testing.T) {
	tests := []struct {
		name       string
		expression string
	}{
		{name: "unmatched opening bracket", expression: "items[0,3"},
		{name: "unmatched closing bracket", expression: "items[0,3]]"},
		{name: "missing end bound", expression: "items[0].name"},
		{name: "invalid start bound", expression: "items[a,3]"},
		{name: "invalid end bound", expression: "items[0,b]"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := ParseFilter(tt.expression); err == nil {
				t.Fatalf("ParseFilter(%q) expected error, got nil", tt.expression)
			}
		})
	}
}

func TestApplyFilter(t *testing.T) {
	t.Run("selects single top-level key", func(t *testing.T) {
		data := map[string]any{"name": "alice", "age": 30, "email": "alice@example.com"}
		got := ApplyFilter(data, mustParseFilter(t, "name"))
		want := "alice"
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ApplyFilter(...) = %#v, want %#v", got, want)
		}
	})

	t.Run("selects nested key with dot notation", func(t *testing.T) {
		data := map[string]any{
			"user":   map[string]any{"name": "alice", "email": "alice@example.com"},
			"status": "active",
		}
		got := ApplyFilter(data, mustParseFilter(t, "user.name"))
		want := map[string]any{
			"user": map[string]any{"name": "alice"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ApplyFilter(...) = %#v, want %#v", got, want)
		}
	})

	t.Run("slices array", func(t *testing.T) {
		data := map[string]any{
			"items": []any{1, 2, 3, 4, 5},
		}
		got := ApplyFilter(data, mustParseFilter(t, "items[0,3]"))
		want := map[string]any{
			"items": []any{1, 2, 3},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ApplyFilter(...) = %#v, want %#v", got, want)
		}
	})

	t.Run("selects nested field after slice", func(t *testing.T) {
		data := map[string]any{
			"users": []any{
				map[string]any{"name": "alice", "age": 30},
				map[string]any{"name": "bob", "age": 25},
				map[string]any{"name": "charlie", "age": 35},
			},
		}
		got := ApplyFilter(data, mustParseFilter(t, "users[0,2].name"))
		want := map[string]any{
			"users": []any{
				map[string]any{"name": "alice"},
				map[string]any{"name": "bob"},
			},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ApplyFilter(...) = %#v, want %#v", got, want)
		}
	})

	t.Run("multiple filter paths merged", func(t *testing.T) {
		data := map[string]any{"name": "alice", "age": 30, "email": "alice@example.com"}
		got := ApplyFilter(data, mustParseFilter(t, "name,age"))
		want := map[string]any{"name": "alice", "age": 30}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ApplyFilter(...) = %#v, want %#v", got, want)
		}
	})

	t.Run("returns object for single key with object value", func(t *testing.T) {
		data := map[string]any{
			"user":   map[string]any{"name": "alice"},
			"status": "ok",
		}
		got := ApplyFilter(data, mustParseFilter(t, "user"))
		want := map[string]any{
			"user": map[string]any{"name": "alice"},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ApplyFilter(...) = %#v, want %#v", got, want)
		}
	})

	t.Run("returns nil for missing key", func(t *testing.T) {
		data := map[string]any{"name": "alice"}
		got := ApplyFilter(data, mustParseFilter(t, "missing"))
		if got != nil {
			t.Errorf("ApplyFilter(...) = %#v, want nil", got)
		}
	})

	t.Run("applies filter to each element when data is array", func(t *testing.T) {
		data := []any{
			map[string]any{"name": "alice", "age": 30},
			map[string]any{"name": "bob", "age": 25},
		}
		got := ApplyFilter(data, mustParseFilter(t, "name"))
		want := []any{"alice", "bob"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ApplyFilter(...) = %#v, want %#v", got, want)
		}
	})

	t.Run("empty paths returns data unchanged", func(t *testing.T) {
		data := map[string]any{"foo": "bar"}
		got := ApplyFilter(data, []FilterPath{})
		if !reflect.DeepEqual(got, data) {
			t.Errorf("ApplyFilter(...) = %#v, want %#v", got, data)
		}
	})

	t.Run("slice supports negative bounds like JavaScript", func(t *testing.T) {
		data := map[string]any{
			"items": []any{1, 2, 3, 4, 5},
		}
		got := ApplyFilter(data, mustParseFilter(t, "items[-3,-1]"))
		want := map[string]any{
			"items": []any{3, 4},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ApplyFilter(...) = %#v, want %#v", got, want)
		}
	})

	t.Run("supports typed nested slices", func(t *testing.T) {
		data := map[string]any{
			"users": []map[string]any{
				{"name": "alice", "age": 30},
				{"name": "bob", "age": 25},
				{"name": "charlie", "age": 35},
			},
		}
		got := ApplyFilter(data, mustParseFilter(t, "users[0,2].name"))
		want := map[string]any{
			"users": []any{
				map[string]any{"name": "alice"},
				map[string]any{"name": "bob"},
			},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ApplyFilter(...) = %#v, want %#v", got, want)
		}
	})

	t.Run("supports typed top-level arrays", func(t *testing.T) {
		data := []map[string]any{
			{"name": "alice", "age": 30},
			{"name": "bob", "age": 25},
		}
		got := ApplyFilter(data, mustParseFilter(t, "name"))
		want := []any{"alice", "bob"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("ApplyFilter(...) = %#v, want %#v", got, want)
		}
	})
}

func mustParseFilter(t *testing.T, expression string) []FilterPath {
	t.Helper()
	paths, err := ParseFilter(expression)
	if err != nil {
		t.Fatalf("ParseFilter(%q) returned error: %v", expression, err)
	}
	return paths
}
