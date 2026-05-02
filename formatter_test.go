package incur

import (
	"encoding/json"
	"strings"
	"testing"

	toon "github.com/toon-format/toon-go"
)

func TestFormatValue_TOONDefaultAndScalar(t *testing.T) {
	got, err := FormatValue("hello world", "")
	if err != nil {
		t.Fatalf("FormatValue() error = %v", err)
	}
	if got != "hello world" {
		t.Fatalf("FormatValue() = %q, want %q", got, "hello world")
	}

	got, err = FormatValue(42, FormatTOON)
	if err != nil {
		t.Fatalf("FormatValue() error = %v", err)
	}
	if got != "42" {
		t.Fatalf("FormatValue() = %q, want %q", got, "42")
	}
}

func TestFormatValue_TOONObject(t *testing.T) {
	value := map[string]any{
		"message": "hello",
	}

	got, err := FormatValue(value, FormatTOON)
	if err != nil {
		t.Fatalf("FormatValue() error = %v", err)
	}
	if got != "message: hello" {
		t.Fatalf("FormatValue() = %q, want %q", got, "message: hello")
	}
}

func TestFormatValue_TOONRoundTrip(t *testing.T) {
	value := map[string]any{
		"ok": true,
		"data": map[string]any{
			"items": []int{1, 2, 3},
		},
		"meta": map[string]any{
			"command":  "list",
			"duration": "5ms",
		},
	}

	got, err := FormatValue(value, FormatTOON)
	if err != nil {
		t.Fatalf("FormatValue() error = %v", err)
	}

	decoded, err := toon.DecodeString(got)
	if err != nil {
		t.Fatalf("toon.DecodeString() error = %v", err)
	}

	gotJSON, err := json.Marshal(decoded)
	if err != nil {
		t.Fatalf("json.Marshal(decoded) error = %v", err)
	}

	wantEncoded, err := toon.Marshal(value)
	if err != nil {
		t.Fatalf("toon.Marshal(want) error = %v", err)
	}
	wantDecoded, err := toon.Decode(wantEncoded)
	if err != nil {
		t.Fatalf("toon.Decode(wantEncoded) error = %v", err)
	}
	wantJSON, err := json.Marshal(wantDecoded)
	if err != nil {
		t.Fatalf("json.Marshal(wantDecoded) error = %v", err)
	}

	if string(gotJSON) != string(wantJSON) {
		t.Fatalf("round trip mismatch\ngot  %s\nwant %s", gotJSON, wantJSON)
	}
}

func TestFormatValue_JSON(t *testing.T) {
	value := struct {
		Message string `json:"message"`
	}{
		Message: "hello",
	}

	got, err := FormatValue(value, FormatJSON)
	if err != nil {
		t.Fatalf("FormatValue() error = %v", err)
	}
	want := "{\n  \"message\": \"hello\"\n}"
	if got != want {
		t.Fatalf("FormatValue() = %q, want %q", got, want)
	}
}

func TestFormatValue_YAML(t *testing.T) {
	value := struct {
		Message string `json:"message"`
	}{
		Message: "hello",
	}

	got, err := FormatValue(value, FormatYAML)
	if err != nil {
		t.Fatalf("FormatValue() error = %v", err)
	}
	want := "message: hello\n"
	if got != want {
		t.Fatalf("FormatValue() = %q, want %q", got, want)
	}
}

func TestFormatValue_EmptyForNil(t *testing.T) {
	formats := []Format{FormatTOON, FormatJSON, FormatYAML, FormatMarkdown, FormatJSONL}
	for _, format := range formats {
		t.Run(string(format), func(t *testing.T) {
			got, err := FormatValue(nil, format)
			if err != nil {
				t.Fatalf("FormatValue() error = %v", err)
			}
			if got != "" {
				t.Fatalf("FormatValue() = %q, want empty string", got)
			}
		})
	}
}

func TestFormatValue_MarkdownFlatObject(t *testing.T) {
	value := map[string]any{
		"message": "hello",
		"status":  "ok",
	}

	got, err := FormatValue(value, FormatMarkdown)
	if err != nil {
		t.Fatalf("FormatValue() error = %v", err)
	}

	want := "| Key     | Value |\n|---------|-------|\n| message | hello |\n| status  | ok    |"
	if got != want {
		t.Fatalf("FormatValue() =\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatValue_MarkdownArrayOfObjects(t *testing.T) {
	value := map[string]any{
		"items": []map[string]any{
			{"name": "a", "state": "open"},
			{"name": "b", "state": "closed"},
		},
	}

	got, err := FormatValue(value, FormatMarkdown)
	if err != nil {
		t.Fatalf("FormatValue() error = %v", err)
	}

	want := "## items\n\n| name | state  |\n|------|--------|\n| a    | open   |\n| b    | closed |"
	if got != want {
		t.Fatalf("FormatValue() =\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatValue_MarkdownArrayOfObjectsWithMissingKeys(t *testing.T) {
	value := []map[string]any{
		{"a": 1},
		{"b": 2},
	}

	got, err := FormatValue(value, FormatMarkdown)
	if err != nil {
		t.Fatalf("FormatValue() error = %v", err)
	}

	want := "| a | b |\n|---|---|\n| 1 |   |\n|   | 2 |"
	if got != want {
		t.Fatalf("FormatValue() =\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatValue_MarkdownNestedObject(t *testing.T) {
	value := map[string]any{
		"config": map[string]any{
			"db": map[string]any{
				"host": "localhost",
				"port": 5432,
			},
		},
	}

	got, err := FormatValue(value, FormatMarkdown)
	if err != nil {
		t.Fatalf("FormatValue() error = %v", err)
	}

	want := "## config.db\n\n| Key  | Value     |\n|------|-----------|\n| host | localhost |\n| port | 5432      |"
	if got != want {
		t.Fatalf("FormatValue() =\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatValue_MarkdownTopLevelArrayOfScalars(t *testing.T) {
	got, err := FormatValue([]string{"x", "y", "z"}, FormatMarkdown)
	if err != nil {
		t.Fatalf("FormatValue() error = %v", err)
	}
	if got != "x,y,z" {
		t.Fatalf("FormatValue() = %q, want %q", got, "x,y,z")
	}
}

func TestFormatValue_MarkdownArrayOfScalarsUnderKey(t *testing.T) {
	value := map[string]any{
		"tags": []string{"a", "b", "c"},
	}

	got, err := FormatValue(value, FormatMarkdown)
	if err != nil {
		t.Fatalf("FormatValue() error = %v", err)
	}

	want := "## tags\n\na,b,c"
	if got != want {
		t.Fatalf("FormatValue() =\n%s\nwant:\n%s", got, want)
	}
}

func TestFormatValue_JSONLArray(t *testing.T) {
	value := []map[string]any{
		{"message": "hello"},
		{"message": "goodbye"},
	}

	got, err := FormatValue(value, FormatJSONL)
	if err != nil {
		t.Fatalf("FormatValue() error = %v", err)
	}

	want := strings.Join([]string{
		`{"message":"hello"}`,
		`{"message":"goodbye"}`,
	}, "\n")
	if got != want {
		t.Fatalf("FormatValue() = %q, want %q", got, want)
	}
}

func TestFormatValue_JSONLSingleValue(t *testing.T) {
	value := map[string]any{
		"message": "hello",
	}

	got, err := FormatValue(value, FormatJSONL)
	if err != nil {
		t.Fatalf("FormatValue() error = %v", err)
	}

	if got != `{"message":"hello"}` {
		t.Fatalf("FormatValue() = %q, want %q", got, `{"message":"hello"}`)
	}
}
