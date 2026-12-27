package incur

import (
	"strings"
	"testing"
)

func BenchmarkParseBatch(b *testing.B) {
	opts := batchOptions()
	argv := []string{"-vdvl", "first", "--label=second", "--limit", "-12"}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Parse(argv, opts); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseValidationDiagnostics(b *testing.B) {
	opts := batchOptions()
	opts.Options.Properties["label"].Items.Type = "integer"
	argv := []string{"--label=bad", "--label=2", "--label=invalid", "--limit=none"}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Parse(argv, opts); err == nil {
			b.Fatal("expected validation error")
		}
	}
}

func BenchmarkParseEnvSparse(b *testing.B) {
	const name = "JOB_NAME"
	schema := &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{name: {Type: "string"}}}
	source := map[string]string{name: "batch"}
	for i := 0; i < 256; i++ {
		source[strings.Repeat("A", i+1)] = "unused"
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := ParseEnv(schema, source); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParseArrayDefaults(b *testing.B) {
	opts := batchOptions()
	opts.Defaults = map[string]any{"label": make([]string, 128), "dry-run": "true"}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Parse(nil, opts); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFilterWindow(b *testing.B) {
	paths, err := ParseFilter("rows[-16,1024].name")
	if err != nil {
		b.Fatal(err)
	}
	rows := make([]map[string]string, 1024)
	for i := range rows {
		rows[i] = map[string]string{"name": "row", "detail": "omitted"}
	}
	data := map[string]any{"rows": rows}
	b.ReportAllocs()
	for b.Loop() {
		ApplyFilter(data, paths)
	}
}

func BenchmarkFormatStructBatch(b *testing.B) {
	type row struct {
		ID    int    `json:"id"`
		Label string `json:"label"`
	}
	rows := make([]row, 64)
	for i := range rows {
		rows[i] = row{i, "multi\nline"}
	}
	for _, format := range []Format{FormatJSONL, FormatMarkdown, FormatYAML, FormatTOON} {
		b.Run(string(format), func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := FormatValue(rows, format); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
