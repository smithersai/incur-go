# 15: OpenAPI → Command Generation

## Description

Port OpenAPI-to-command generation from `src/Openapi.ts` to Go using `kin-openapi`.

## Context

Given an OpenAPI 3.x spec, this module generates command definitions for each operation:
- Path params → positional args
- Query params + request body properties → named options
- Operation ID → command name (fallback: `method_path`)
- Creates a handler that builds an HTTP request from args/options and calls a fetch handler

Uses `kin-openapi` instead of `@readme/openapi-parser` for `$ref` resolution.

## Source Reference

- `src/Openapi.ts` (206 lines)

## Dependencies

- `github.com/getkin/kin-openapi`
- Ticket #07 (schema), #13 (fetch)

## Tasks

1. Create `go/openapi.go` with:
   - `func GenerateCommands(spec *openapi3.T, handler http.Handler, opts OpenAPIOptions) (map[string]*CommandDef, error)`
   - Convert OpenAPI parameter schemas to JSON Schema for incur command definitions
   - Handle path param interpolation in generated handlers
   - Handle query param and body composition in generated handlers
   - Coerce string argv to number/boolean for path params
2. Write tests in `go/openapi_test.go` with a sample OpenAPI spec

## Acceptance Criteria

- Generates correct command definitions from an OpenAPI spec
- Path params become required args
- Query params and body fields become options
- Generated handlers build correct HTTP requests
- `$ref` pointers are resolved via kin-openapi's loader
