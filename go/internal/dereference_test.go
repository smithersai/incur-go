package internal

import "testing"

func TestDereference(t *testing.T) {
	spec := map[string]any{
		"components": map[string]any{
			"schemas": map[string]any{
				"Name": map[string]any{"type": "string"},
				"User": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"name": map[string]any{"$ref": "#/components/schemas/Name"},
					},
				},
			},
		},
		"root": map[string]any{"$ref": "#/components/schemas/User"},
	}
	result, err := Dereference(spec)
	if err != nil {
		t.Fatalf("Dereference() error = %v", err)
	}
	root := result.(map[string]any)["root"].(map[string]any)
	props := root["properties"].(map[string]any)
	name := props["name"].(map[string]any)
	if name["type"] != "string" {
		t.Fatalf("name ref = %#v", name)
	}
	if _, ok := spec["root"].(map[string]any)["type"]; ok {
		t.Fatalf("Dereference mutated original")
	}
}

func TestDereferenceCircular(t *testing.T) {
	spec := map[string]any{
		"components": map[string]any{
			"schemas": map[string]any{
				"Node": map[string]any{
					"type": "object",
					"properties": map[string]any{
						"child": map[string]any{"$ref": "#/components/schemas/Node"},
					},
				},
			},
		},
		"root": map[string]any{"$ref": "#/components/schemas/Node"},
	}
	result, err := Dereference(spec)
	if err != nil {
		t.Fatalf("Dereference() error = %v", err)
	}
	root := result.(map[string]any)["root"].(map[string]any)
	child := root["properties"].(map[string]any)["child"]
	root["marker"] = "same"
	if child.(map[string]any)["marker"] != "same" {
		t.Fatalf("circular child does not point to root")
	}
}

func TestDereferenceMissing(t *testing.T) {
	_, err := Dereference(map[string]any{"ref": map[string]any{"$ref": "#/missing"}})
	if err == nil {
		t.Fatalf("Dereference() error = nil, want error")
	}
}
