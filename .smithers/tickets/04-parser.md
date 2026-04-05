# 04: Argv and Environment Parser

## Description

Port the CLI argument/option/env parser from `src/Parser.ts` to Go.

## Context

The parser is a multi-pass tokenizer:
1. **Pass 1**: Classify argv tokens into positionals and raw option values. Handles `--flag=value`, `--no-flag` negation, `-abc` stacked short aliases, count flags (`-vvv`), array collection (`-f a -f b`).
2. **Pass 2**: Assign positionals to arg schema keys in order.
3. **Pass 3**: Coerce raw strings to typed values (number, boolean) based on the schema, then validate through the schema.

Also includes `parseEnv()` for environment variable parsing against a schema.

In Go, schemas are represented as JSON Schema objects (parsed into structs). Coercion inspects the schema type to convert strings.

## Source Reference

- `src/Parser.ts` (326 lines) — full parser with coercion, env parsing, kebab-to-camel normalization

## Tasks

1. Create `go/parser.go` with:
   - `type ParseOptions struct` — arg schema, option schema, aliases, defaults
   - `type ParseResult struct` — `Args map[string]any`, `Options map[string]any`
   - `func Parse(argv []string, opts ParseOptions) (ParseResult, error)`
   - `func ParseEnv(schema *JSONSchema, source map[string]string) (map[string]any, error)`
2. Implement token classification: `--flag=value`, `--no-flag`, `-abc` stacking, count flags
3. Implement kebab-to-camel normalization for option names
4. Implement type coercion from string based on JSON Schema `type` field
5. Implement array collection for array-typed options
6. Write tests in `go/parser_test.go` covering:
   - Basic positional args
   - Long flags with `=` and space-separated values
   - `--no-` negation
   - Stacked short aliases
   - Count flags
   - Array collection
   - Boolean flags (no value needed)
   - Unknown flag errors
   - Missing value errors
   - Env var parsing with type coercion

## Acceptance Criteria

- Parser handles all flag syntaxes from the TypeScript version
- Coercion converts string argv to correct Go types based on schema
- Errors are `ParseError` or `ValidationError` as appropriate
- Table-driven tests cover all flag patterns
