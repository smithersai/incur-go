package incur

import (
	"errors"
	"reflect"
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

func TestSchemaValidate_JSONSchemaConstraints(t *testing.T) {
	t.Run("nil schema type helpers are safe", func(t *testing.T) {
		var schema *JSONSchema
		if schema.IsBooleanField("missing") {
			t.Fatal("IsBooleanField() = true, want false")
		}
		if hasType(nil, "string") {
			t.Fatal("hasType(nil) = true, want false")
		}
		if types := schemaTypes(nil); len(types) != 0 {
			t.Fatalf("schemaTypes(nil) = %#v, want empty", types)
		}
	})

	t.Run("additional properties false rejects unknown keys", func(t *testing.T) {
		schema := &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"name": {Type: "string"},
			},
			AdditionalProperties: false,
		}
		fieldErrs, err := Validate(schema, map[string]any{"name": "Ada", "extra": true})
		if err == nil {
			t.Fatal("Validate() error = nil, want validation error")
		}
		if len(fieldErrs) != 1 || fieldErrs[0].Path != "extra" || fieldErrs[0].Message != "Unrecognized key" {
			t.Fatalf("fieldErrs = %#v", fieldErrs)
		}
	})

	t.Run("anyOf enforces branch constraints", func(t *testing.T) {
		schema := &JSONSchema{AnyOf: []*JSONSchema{
			{Const: "open"},
			{Const: "closed"},
		}}
		wrapper := &JSONSchema{
			Type:       "object",
			Properties: map[string]*JSONSchema{"state": schema},
		}
		if _, err := Validate(wrapper, map[string]any{"state": "open"}); err != nil {
			t.Fatalf("Validate(valid anyOf) error = %v", err)
		}
		fieldErrs, err := Validate(wrapper, map[string]any{"state": "pending"})
		if err == nil {
			t.Fatal("Validate(invalid anyOf) error = nil, want validation error")
		}
		if len(fieldErrs) != 1 || fieldErrs[0].Path != "state" || fieldErrs[0].Expected != "anyOf" {
			t.Fatalf("fieldErrs = %#v", fieldErrs)
		}
	})
}

func TestSchemaToMapParity(t *testing.T) {
	t.Run("converts scalar schemas", func(t *testing.T) {
		cases := []struct {
			name   string
			schema *JSONSchema
			want   map[string]any
		}{
			{name: "string", schema: &JSONSchema{Type: "string"}, want: map[string]any{"type": "string"}},
			{name: "number", schema: &JSONSchema{Type: "number"}, want: map[string]any{"type": "number"}},
			{name: "boolean", schema: &JSONSchema{Type: "boolean"}, want: map[string]any{"type": "boolean"}},
			{name: "bigint as string", schema: &JSONSchema{Type: "string"}, want: map[string]any{"type": "string"}},
			{name: "date as string", schema: &JSONSchema{Type: "string"}, want: map[string]any{"type": "string"}},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				if got := schemaToMap(tc.schema); !reflect.DeepEqual(got, tc.want) {
					t.Fatalf("schemaToMap() = %#v, want %#v", got, tc.want)
				}
			})
		}
	})

	t.Run("converts enum array default description and deprecated", func(t *testing.T) {
		schema := &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{
			"state": {Type: "string", Enum: []any{"open", "closed"}, Default: "open", Description: "Filter state"},
			"tags":  {Type: "array", Items: &JSONSchema{Type: "string"}},
			"zone":  {Type: "string", Description: "Availability zone", Deprecated: true},
		}, Required: []string{"state"}, AdditionalProperties: false}
		got := schemaToMap(schema)
		props := got["properties"].(map[string]any)
		state := props["state"].(map[string]any)
		if state["default"] != "open" || state["description"] != "Filter state" {
			t.Fatalf("state schema = %#v", state)
		}
		tags := props["tags"].(map[string]any)
		items := tags["items"].(map[string]any)
		if tags["type"] != "array" || items["type"] != "string" {
			t.Fatalf("tags schema = %#v", tags)
		}
		zone := props["zone"].(map[string]any)
		if zone["deprecated"] != true {
			t.Fatalf("zone schema = %#v", zone)
		}
	})

	t.Run("full object with optional default and description", func(t *testing.T) {
		schema := &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"limit": {Type: "number", Description: "Max items"},
				"name":  {Type: "string", Description: "User name"},
				"state": {Type: "string", Enum: []any{"open", "closed"}, Default: "open", Description: "Filter state"},
			},
			Required:             []string{"name", "state"},
			AdditionalProperties: false,
		}
		got := schemaToMap(schema)
		if got["type"] != "object" || got["additionalProperties"] != false {
			t.Fatalf("schema = %#v", got)
		}
		required := got["required"].([]any)
		if len(required) != 2 || required[0] != "name" || required[1] != "state" {
			t.Fatalf("required = %#v", required)
		}
	})
}
