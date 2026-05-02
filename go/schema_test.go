package incur

import (
	"errors"
	"testing"
)

func TestSchema_ParseIntrospectValidate(t *testing.T) {
	schema, err := ParseSchema([]byte(`{
		"type": "object",
		"properties": {
			"name": { "type": "string", "description": "User name" },
			"mode": { "type": "string", "enum": ["fast", "safe"] },
			"tags": { "type": "array", "items": { "type": "string" } },
			"verbose": { "type": "integer", "x-count": true }
		},
		"required": ["name"]
	}`))
	if err != nil {
		t.Fatalf("ParseSchema() error = %v", err)
	}

	if got := schema.ResolveType("name"); got != "string" {
		t.Fatalf("ResolveType(name) = %q, want string", got)
	}
	if !schema.IsArrayField("tags") {
		t.Fatalf("IsArrayField(tags) = false, want true")
	}
	if !schema.IsCountField("verbose") {
		t.Fatalf("IsCountField(verbose) = false, want true")
	}
	if got := schema.EnumValues("mode"); len(got) != 2 || got[0] != "fast" || got[1] != "safe" {
		t.Fatalf("EnumValues(mode) = %#v", got)
	}

	fieldErrs, err := Validate(schema, map[string]any{"mode": "slow"})
	if err == nil {
		t.Fatalf("Validate() error = nil, want validation error")
	}
	var validation *ValidationError
	if !errors.As(err, &validation) {
		t.Fatalf("Validate() error = %T, want *ValidationError", err)
	}
	if len(fieldErrs) != 2 {
		t.Fatalf("fieldErrs length = %d, want 2", len(fieldErrs))
	}
}
