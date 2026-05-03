package incur

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"
	"strings"

	toon "github.com/toon-format/toon-go"
	"gopkg.in/yaml.v3"
)

// Format is the output format used by FormatValue.
type Format string

const (
	// FormatTOON encodes values with TOON.
	FormatTOON Format = "toon"
	// FormatJSON encodes values as pretty JSON.
	FormatJSON Format = "json"
	// FormatYAML encodes values as YAML.
	FormatYAML Format = "yaml"
	// FormatMarkdown encodes values as Markdown.
	FormatMarkdown Format = "md"
	// FormatJSONL encodes values as JSON Lines.
	FormatJSONL Format = "jsonl"
)

type mdEntry struct {
	key   string
	value any
}

// FormatValue serializes a value into the requested output format.
func FormatValue(value any, format Format) (string, error) {
	if value == nil {
		return "", nil
	}
	if format == "" {
		format = FormatTOON
	}

	switch format {
	case FormatTOON:
		if isScalar(value) {
			return fmt.Sprint(value), nil
		}
		data, err := toon.Marshal(value)
		if err != nil {
			return "", fmt.Errorf("format toon: %w", err)
		}
		return string(data), nil
	case FormatJSON:
		if s, ok := value.(string); ok {
			trimmed := strings.TrimSpace(s)
			if strings.HasPrefix(trimmed, "{") || strings.HasPrefix(trimmed, "[") {
				var parsed any
				if err := json.Unmarshal([]byte(s), &parsed); err == nil {
					value = parsed
				}
			}
		}
		data, err := json.MarshalIndent(value, "", "  ")
		if err != nil {
			return "", fmt.Errorf("format json: %w", err)
		}
		return string(data), nil
	case FormatYAML:
		data, err := yaml.Marshal(value)
		if err != nil {
			return "", fmt.Errorf("format yaml: %w", err)
		}
		return string(data), nil
	case FormatMarkdown:
		return formatMarkdown(value, nil), nil
	case FormatJSONL:
		return formatJSONL(value)
	default:
		return "", fmt.Errorf("unsupported format %q", format)
	}
}

func formatJSONL(value any) (string, error) {
	if items, ok := asArray(value); ok {
		lines := make([]string, len(items))
		for i, item := range items {
			data, err := json.Marshal(item)
			if err != nil {
				return "", fmt.Errorf("format jsonl line %d: %w", i, err)
			}
			lines[i] = string(data)
		}
		return strings.Join(lines, "\n"), nil
	}

	data, err := json.Marshal(value)
	if err != nil {
		return "", fmt.Errorf("format jsonl: %w", err)
	}
	return string(data), nil
}

func formatMarkdown(value any, path []string) string {
	if isScalar(value) {
		if len(path) == 0 {
			return stringify(value)
		}
		return fmt.Sprintf("## %s\n\n%s", strings.Join(path, "."), stringify(value))
	}

	if items, ok := asArray(value); ok {
		if isArrayOfObjects(items) {
			t := columnarTable(items)
			if len(path) == 0 {
				return t
			}
			return fmt.Sprintf("## %s\n\n%s", strings.Join(path, "."), t)
		}
		return formatMarkdown(stringify(value), path)
	}

	entries, ok := asObjectEntries(value)
	if !ok {
		if len(path) == 0 {
			return stringify(value)
		}
		return fmt.Sprintf("## %s\n\n%s", strings.Join(path, "."), stringify(value))
	}

	if len(path) == 0 && isFlat(entries) {
		return kvTable(entries)
	}

	needsHeadings := len(path) > 0 || len(entries) > 1 || hasNonScalar(entries)
	if needsHeadings {
		sections := make([]string, len(entries))
		for i, entry := range entries {
			childPath := append(append([]string{}, path...), entry.key)
			if isScalar(entry.value) {
				sections[i] = fmt.Sprintf("## %s\n\n%s", strings.Join(childPath, "."), stringify(entry.value))
				continue
			}

			if items, ok := asArray(entry.value); ok {
				if isArrayOfObjects(items) {
					sections[i] = fmt.Sprintf("## %s\n\n%s", strings.Join(childPath, "."), columnarTable(items))
					continue
				}
				sections[i] = fmt.Sprintf("## %s\n\n%s", strings.Join(childPath, "."), stringify(entry.value))
				continue
			}

			nested, ok := asObjectEntries(entry.value)
			if ok {
				if isFlat(nested) {
					sections[i] = fmt.Sprintf("## %s\n\n%s", strings.Join(childPath, "."), kvTable(nested))
				} else {
					sections[i] = formatMarkdown(entry.value, childPath)
				}
				continue
			}

			sections[i] = fmt.Sprintf("## %s\n\n%s", strings.Join(childPath, "."), stringify(entry.value))
		}
		return strings.Join(sections, "\n\n")
	}

	return kvTable(entries)
}

func table(headers []string, rows [][]string) string {
	widths := make([]int, len(headers))
	for i, h := range headers {
		widths[i] = len(h)
		for _, row := range rows {
			if i >= len(row) {
				continue
			}
			if len(row[i]) > widths[i] {
				widths[i] = len(row[i])
			}
		}
	}

	pad := func(v string, i int) string {
		if i >= len(widths) {
			return v
		}
		if len(v) >= widths[i] {
			return v
		}
		return v + strings.Repeat(" ", widths[i]-len(v))
	}

	headerCells := make([]string, len(headers))
	for i, h := range headers {
		headerCells[i] = pad(h, i)
	}
	headerRow := fmt.Sprintf("| %s |", strings.Join(headerCells, " | "))

	sepCells := make([]string, len(widths))
	for i, width := range widths {
		sepCells[i] = strings.Repeat("-", width+2)
	}
	sep := fmt.Sprintf("|%s|", strings.Join(sepCells, "|"))

	body := make([]string, len(rows))
	for i, row := range rows {
		cells := make([]string, len(headers))
		for j := range headers {
			if j < len(row) {
				cells[j] = pad(row[j], j)
				continue
			}
			cells[j] = pad("", j)
		}
		body[i] = fmt.Sprintf("| %s |", strings.Join(cells, " | "))
	}

	return fmt.Sprintf("%s\n%s\n%s", headerRow, sep, strings.Join(body, "\n"))
}

func kvTable(entries []mdEntry) string {
	rows := make([][]string, len(entries))
	for i, entry := range entries {
		rows[i] = []string{entry.key, stringify(entry.value)}
	}
	return table([]string{"Key", "Value"}, rows)
}

func columnarTable(items []any) string {
	keys := []string{}
	seen := map[string]bool{}
	for _, item := range items {
		entries, ok := asObjectEntries(item)
		if !ok {
			continue
		}
		for _, entry := range entries {
			if seen[entry.key] {
				continue
			}
			seen[entry.key] = true
			keys = append(keys, entry.key)
		}
	}

	rows := make([][]string, len(items))
	for i, item := range items {
		entries, _ := asObjectEntries(item)
		vals := map[string]any{}
		for _, entry := range entries {
			vals[entry.key] = entry.value
		}

		row := make([]string, len(keys))
		for j, key := range keys {
			val, ok := vals[key]
			if !ok || isNullish(val) {
				row[j] = ""
				continue
			}
			row[j] = stringify(val)
		}
		rows[i] = row
	}

	return table(keys, rows)
}

func isNullish(value any) bool {
	if value == nil {
		return true
	}

	v := reflect.ValueOf(value)
	for v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return true
		}
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Map, reflect.Slice, reflect.Func:
		return v.IsNil()
	default:
		return false
	}
}

func isScalar(value any) bool {
	if value == nil {
		return true
	}

	v := reflect.ValueOf(value)
	for v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return true
		}
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Array, reflect.Map, reflect.Slice, reflect.Struct:
		return false
	default:
		return true
	}
}

func isFlat(entries []mdEntry) bool {
	for _, entry := range entries {
		if !isScalar(entry.value) {
			return false
		}
	}
	return true
}

func hasNonScalar(entries []mdEntry) bool {
	for _, entry := range entries {
		if !isScalar(entry.value) {
			return true
		}
	}
	return false
}

func isArrayOfObjects(items []any) bool {
	if len(items) == 0 {
		return false
	}

	for _, item := range items {
		if _, ok := asObjectEntries(item); !ok {
			return false
		}
	}
	return true
}

func asArray(value any) ([]any, bool) {
	if value == nil {
		return nil, false
	}

	v := reflect.ValueOf(value)
	for v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil, false
		}
		v = v.Elem()
	}

	if v.Kind() != reflect.Array && v.Kind() != reflect.Slice {
		return nil, false
	}
	if v.Kind() == reflect.Slice && v.Type().Elem().Kind() == reflect.Uint8 {
		return nil, false
	}

	items := make([]any, v.Len())
	for i := 0; i < v.Len(); i++ {
		items[i] = v.Index(i).Interface()
	}
	return items, true
}

func asObjectEntries(value any) ([]mdEntry, bool) {
	if value == nil {
		return nil, false
	}

	v := reflect.ValueOf(value)
	for v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil, false
		}
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String {
			return nil, false
		}

		keys := make([]string, 0, v.Len())
		for _, key := range v.MapKeys() {
			keys = append(keys, key.String())
		}
		sort.Strings(keys)

		entries := make([]mdEntry, len(keys))
		for i, key := range keys {
			entries[i] = mdEntry{
				key:   key,
				value: v.MapIndex(reflect.ValueOf(key)).Interface(),
			}
		}
		return entries, true
	case reflect.Struct:
		t := v.Type()
		entries := make([]mdEntry, 0, t.NumField())
		for i := 0; i < t.NumField(); i++ {
			f := t.Field(i)
			if f.PkgPath != "" {
				continue
			}

			name := f.Name
			tag, hasTag := f.Tag.Lookup("json")
			if hasTag {
				tagName := strings.Split(tag, ",")[0]
				if tagName == "-" {
					continue
				}
				if tagName != "" {
					name = tagName
				}
			}

			field := v.Field(i)
			if !field.CanInterface() {
				continue
			}
			entries = append(entries, mdEntry{key: name, value: field.Interface()})
		}
		return entries, true
	default:
		return nil, false
	}
}

func stringify(value any) string {
	if value == nil {
		return "null"
	}

	v := reflect.ValueOf(value)
	for v.Kind() == reflect.Interface || v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return "null"
		}
		v = v.Elem()
	}

	switch v.Kind() {
	case reflect.Array, reflect.Slice:
		items := make([]string, v.Len())
		for i := 0; i < v.Len(); i++ {
			items[i] = stringify(v.Index(i).Interface())
		}
		return strings.Join(items, ",")
	case reflect.Map, reflect.Struct:
		return "[object Object]"
	default:
		return fmt.Sprint(v.Interface())
	}
}
