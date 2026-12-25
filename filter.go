// filter.go implements the output filtering DSL for selecting and transforming command output.
package incur

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// Segment is a single part of a filter path.
// Implementations are KeySegment and SliceSegment.
type Segment interface {
	isSegment()
}

// KeySegment selects a named key from an object.
type KeySegment struct {
	Key string
}

func (KeySegment) isSegment() {}

// SliceSegment selects a range from an array, equivalent to JavaScript
// Array.prototype.slice(start, end).
type SliceSegment struct {
	Start int
	End   int
}

func (SliceSegment) isSegment() {}

// FilterPath is an ordered list of segments to traverse.
type FilterPath []Segment

// ParseFilter parses a filter expression into one or more filter paths.
func ParseFilter(expression string) ([]FilterPath, error) {
	tokens := []string{}
	current := ""
	depth := 0

	// Split on commas, but commas inside [...] are part of slice bounds.
	for i := 0; i < len(expression); i++ {
		ch := expression[i]
		if ch == '[' {
			depth++
		} else if ch == ']' {
			depth--
			if depth < 0 {
				return nil, fmt.Errorf("filter parse error: unmatched closing bracket at position %d", i)
			}
		}

		if ch == ',' && depth == 0 {
			tokens = append(tokens, current)
			current = ""
			continue
		}
		current += string(ch)
	}
	if depth != 0 {
		return nil, fmt.Errorf("filter parse error: unmatched opening bracket")
	}
	if current != "" {
		tokens = append(tokens, current)
	}

	paths := make([]FilterPath, 0, len(tokens))
	for _, token := range tokens {
		path := FilterPath{}
		remaining := token

		for len(remaining) > 0 {
			bracketIdx := strings.IndexByte(remaining, '[')
			if bracketIdx == -1 {
				for _, part := range strings.Split(remaining, ".") {
					if part != "" {
						path = append(path, KeySegment{Key: part})
					}
				}
				break
			}

			before := remaining[:bracketIdx]
			for _, part := range strings.Split(before, ".") {
				if part != "" {
					path = append(path, KeySegment{Key: part})
				}
			}

			closeIdx := strings.IndexByte(remaining[bracketIdx:], ']')
			if closeIdx == -1 {
				return nil, fmt.Errorf("filter parse error: missing closing bracket in %q", token)
			}
			closeBracket := bracketIdx + closeIdx
			inner := remaining[bracketIdx+1 : closeBracket]

			start, end, err := parseSliceBounds(inner)
			if err != nil {
				return nil, fmt.Errorf("filter parse error: %w", err)
			}
			path = append(path, SliceSegment{Start: start, End: end})

			remaining = strings.TrimPrefix(remaining[closeBracket+1:], ".")
		}

		paths = append(paths, path)
	}

	return paths, nil
}

// ApplyFilter applies parsed filter paths to data and returns a filtered copy.
func ApplyFilter(data any, paths []FilterPath) any {
	if len(paths) == 0 {
		return data
	}
	// A value JSON cannot represent stays as it is; only its struct fields are out of reach.
	if form, err := jsonForm(data); err == nil {
		data = form
	} else if err == errJSONCycle {
		return nil // A cyclic array cannot be filtered item by item.
	}
	return applyFilter(data, paths)
}

func applyFilter(data any, paths []FilterPath) any {
	// Single key selecting a scalar returns the scalar directly.
	if len(paths) == 1 && len(paths[0]) == 1 {
		if key, ok := paths[0][0].(KeySegment); ok {
			if array, ok := asFilterArray(data); ok {
				out := make([]any, len(array))
				for i, item := range array {
					out[i] = applyFilter(item, paths)
				}
				return out
			}

			val, exists := getObjectValue(data, key.Key)
			if !exists {
				return nil
			}
			if !isObjectLike(val) {
				return val
			}
			return map[string]any{key.Key: val}
		}
	}

	if array, ok := asFilterArray(data); ok {
		out := make([]any, len(array))
		for i, item := range array {
			out[i] = applyFilter(item, paths)
		}
		return out
	}

	result := map[string]any{}
	for _, path := range paths {
		mergeFilter(result, data, path, 0)
	}
	return result
}

func parseSliceBounds(input string) (int, int, error) {
	parts := strings.Split(input, ",")
	if len(parts) != 2 {
		return 0, 0, fmt.Errorf("slice %q must be in [start,end] format", input)
	}

	start, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid slice start %q", parts[0])
	}
	end, err := strconv.Atoi(strings.TrimSpace(parts[1]))
	if err != nil {
		return 0, 0, fmt.Errorf("invalid slice end %q", parts[1])
	}

	return start, end, nil
}

func mergeFilter(target map[string]any, data any, segments []Segment, index int) {
	if index >= len(segments) || !isObjectLike(data) {
		return
	}

	segment := segments[index]
	keySegment, isKey := segment.(KeySegment)
	if !isKey {
		// Slice at root level is ignored; merge starts from object keys.
		return
	}

	val, ok := getObjectValue(data, keySegment.Key)
	if !ok {
		return
	}

	if index+1 >= len(segments) {
		target[keySegment.Key] = val
		return
	}

	if nextSlice, ok := segments[index+1].(SliceSegment); ok {
		array, ok := asFilterArray(val)
		if !ok {
			return
		}

		sliced := jsSlice(array, nextSlice.Start, nextSlice.End)
		if index+2 >= len(segments) {
			target[keySegment.Key] = sliced
			return
		}

		items := make([]any, len(sliced))
		for i, item := range sliced {
			sub := map[string]any{}
			mergeFilter(sub, item, segments, index+2)
			items[i] = sub
		}
		target[keySegment.Key] = items
		return
	}

	if !isObjectLike(val) {
		return
	}

	existing, ok := target[keySegment.Key].(map[string]any)
	if !ok {
		existing = map[string]any{}
		target[keySegment.Key] = existing
	}
	mergeFilter(existing, val, segments, index+1)
}

func getObjectValue(data any, key string) (any, bool) {
	if obj, ok := data.(map[string]any); ok {
		val, exists := obj[key]
		return val, exists
	}
	if obj, ok := data.(jsonObject); ok {
		return obj.get(key)
	}

	if obj := reflect.ValueOf(data); obj.IsValid() && obj.Kind() == reflect.Map && obj.Type().Key().Kind() == reflect.String {
		val := obj.MapIndex(reflect.ValueOf(key).Convert(obj.Type().Key()))
		if !val.IsValid() {
			return nil, false
		}
		return val.Interface(), true
	}

	array, ok := asFilterArray(data)
	if !ok {
		return nil, false
	}

	index, err := strconv.Atoi(key)
	if err != nil || index < 0 || index >= len(array) {
		return nil, false
	}
	return array[index], true
}

func isObjectLike(v any) bool {
	if v == nil {
		return false
	}
	if _, ok := v.(jsonObject); ok {
		return true
	}

	kind := reflect.ValueOf(v).Kind()
	switch kind {
	case reflect.Map, reflect.Slice, reflect.Array:
		return true
	default:
		return false
	}
}

func asFilterArray(v any) ([]any, bool) {
	if items, ok := v.([]any); ok {
		return items, true
	}
	if v == nil {
		return nil, false
	}

	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil, false
	}

	items := make([]any, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		items[i] = rv.Index(i).Interface()
	}
	return items, true
}

func jsSlice(values []any, start, end int) []any {
	size := len(values)
	from := start
	to := end

	if from < 0 {
		from = size + from
	}
	if to < 0 {
		to = size + to
	}

	if from < 0 {
		from = 0
	}
	if from > size {
		from = size
	}
	if to < 0 {
		to = 0
	}
	if to > size {
		to = size
	}
	if to < from {
		to = from
	}

	out := make([]any, to-from)
	copy(out, values[from:to])
	return out
}
