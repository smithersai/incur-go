# 05: Output Formatter

## Description

Port the output formatter from `src/Formatter.ts` to Go, supporting TOON, JSON, YAML, Markdown, and JSONL output formats.

## Context

The formatter serializes command output to the requested format. TOON is the default (token-efficient). The Markdown formatter renders:
- Scalars as plain text
- Flat objects as key-value tables
- Arrays of objects as columnar tables
- Nested objects with `##` headings

## Source Reference

- `src/Formatter.ts` (108 lines)

## Dependencies

- `github.com/toon-format/toon-go` for TOON encoding
- `gopkg.in/yaml.v3` for YAML
- Standard `encoding/json` for JSON

## Tasks

1. Create `go/formatter.go` with:
   - `type Format string` with constants: `FormatTOON`, `FormatJSON`, `FormatYAML`, `FormatMarkdown`, `FormatJSONL`
   - `func FormatValue(value any, format Format) (string, error)`
2. Implement each format:
   - **TOON**: use `toon-go` `Marshal()` for objects, `fmt.Sprint()` for scalars
   - **JSON**: `json.MarshalIndent(value, "", "  ")`
   - **YAML**: `yaml.Marshal(value)`
   - **Markdown**: port the recursive `formatMarkdown()` function with table rendering
   - **JSONL**: one JSON object per line (for arrays)
3. Port the Markdown table helpers: `table()`, `kvTable()`, `columnarTable()`
4. Write tests in `go/formatter_test.go`

## Acceptance Criteria

- All 5 formats produce correct output
- Markdown tables are aligned with proper padding
- TOON output matches the TypeScript library's encoding
- Scalars, flat objects, nested objects, and arrays of objects all render correctly
