# 07: JSON Schema Utilities

## Description

Create JSON Schema utility types and functions that replace Zod's role in the codebase.

## Context

TypeScript incur uses Zod for schema validation and `z.toJSONSchema()` to convert schemas for help text, skill generation, and MCP tool schemas. In Go, we work with JSON Schema directly.

This module provides:
- JSON Schema struct types for representing schemas in Go
- Validation of data against a JSON Schema
- Schema introspection (is this field boolean? array? enum? required?)
- JSON Schema generation from Go struct definitions (for codegen output)

## Source Reference

- `src/Schema.ts` (9 lines — thin wrapper)
- Usage across: `Skill.ts`, `Help.ts`, `Typegen.ts`, `Completions.ts`, `Mcp.ts`, `configSchema.ts`
- Zod introspection patterns in `Parser.ts`: `isBooleanOption()`, `isCountOption()`, `isArrayOption()`, `unwrap()`

## Tasks

1. Create `go/schema.go` with:
   - `type JSONSchema struct` — represents a JSON Schema object with `Type`, `Properties`, `Required`, `Items`, `Enum`, `Default`, `Description`, `Const`, `AnyOf`, `Ref`, `Defs`, `Format`, `Deprecated`
   - `func LoadSchema(path string) (*JSONSchema, error)` — load from file
   - `func ParseSchema(data []byte) (*JSONSchema, error)` — parse from bytes
   - `func (s *JSONSchema) IsBooleanField(name string) bool`
   - `func (s *JSONSchema) IsArrayField(name string) bool`
   - `func (s *JSONSchema) IsCountField(name string) bool` — check for custom `x-count` extension
   - `func (s *JSONSchema) RequiredFields() []string`
   - `func (s *JSONSchema) PropertyNames() []string`
   - `func (s *JSONSchema) EnumValues(name string) []string`
   - `func (s *JSONSchema) ResolveType(name string) string` — returns "string", "number", "boolean", "array", "object"
   - `func Validate(schema *JSONSchema, data map[string]any) ([]FieldError, error)`
2. Write tests in `go/schema_test.go`

## Acceptance Criteria

- Can load and parse JSON Schema files
- Field introspection correctly identifies boolean, array, count, enum fields
- Validation produces `FieldError` slices matching the TS `ValidationError.fieldErrors` shape
- Schema properties can be iterated for help text generation
