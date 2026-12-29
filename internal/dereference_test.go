package internal

import (
	"reflect"
	"testing"
)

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

func TestDereferenceReferenceParity(t *testing.T) {
	t.Run("resolves multiple refs to same target with shared identity", func(t *testing.T) {
		result := mustDereference(t, map[string]any{
			"components": map[string]any{"schemas": map[string]any{"Id": map[string]any{"type": "number"}}},
			"a":          map[string]any{"$ref": "#/components/schemas/Id"},
			"b":          map[string]any{"$ref": "#/components/schemas/Id"},
		}).(map[string]any)
		a := result["a"].(map[string]any)
		b := result["b"].(map[string]any)
		a["marker"] = "same"
		if b["marker"] != "same" {
			t.Fatalf("a and b do not share identity")
		}
	})

	t.Run("resolves refs in arrays", func(t *testing.T) {
		result := mustDereference(t, map[string]any{
			"components": map[string]any{"schemas": map[string]any{"Tag": map[string]any{"type": "string"}}},
			"items": []any{
				map[string]any{"$ref": "#/components/schemas/Tag"},
				map[string]any{"$ref": "#/components/schemas/Tag"},
			},
		}).(map[string]any)
		items := result["items"].([]any)
		assertDeepEqual(t, items[0], map[string]any{"type": "string"})
		assertDeepEqual(t, items[1], map[string]any{"type": "string"})
	})

	t.Run("handles deeply nested path", func(t *testing.T) {
		result := mustDereference(t, map[string]any{
			"a":   map[string]any{"b": map[string]any{"c": map[string]any{"d": map[string]any{"value": 42}}}},
			"ref": map[string]any{"$ref": "#/a/b/c/d"},
		}).(map[string]any)
		assertDeepEqual(t, result["ref"], map[string]any{"value": 42})
	})

	t.Run("handles JSON Pointer escaping", func(t *testing.T) {
		result := mustDereference(t, map[string]any{
			"a/b": map[string]any{"c~d": map[string]any{"value": "escaped"}},
			"ref": map[string]any{"$ref": "#/a~1b/c~0d"},
		}).(map[string]any)
		assertDeepEqual(t, result["ref"], map[string]any{"value": "escaped"})
	})

	t.Run("resolves root pointer forms", func(t *testing.T) {
		result := mustDereference(t, map[string]any{"type": "root", "self": map[string]any{"$ref": "#/"}}).(map[string]any)
		if result["self"].(map[string]any)["type"] != "root" {
			t.Fatalf("self = %#v, want root", result["self"])
		}
	})

	t.Run("passes primitives through unchanged", func(t *testing.T) {
		for _, value := range []any{"hello", 42, nil, true} {
			got := mustDereference(t, value)
			if got != value {
				t.Fatalf("Dereference(%#v) = %#v", value, got)
			}
		}
	})

	t.Run("does not mutate original object", func(t *testing.T) {
		spec := map[string]any{
			"components": map[string]any{"schemas": map[string]any{"User": map[string]any{"type": "object"}}},
			"ref":        map[string]any{"$ref": "#/components/schemas/User"},
		}
		_ = mustDereference(t, spec)
		assertDeepEqual(t, spec["ref"], map[string]any{"$ref": "#/components/schemas/User"})
	})

	t.Run("realistic OpenAPI shared parameter and request body refs", func(t *testing.T) {
		result := mustDereference(t, map[string]any{
			"paths": map[string]any{
				"/users/{id}": map[string]any{
					"get": map[string]any{
						"parameters": []any{map[string]any{"$ref": "#/components/parameters/UserId"}},
						"responses":  map[string]any{"200": map[string]any{"content": map[string]any{"application/json": map[string]any{"schema": map[string]any{"$ref": "#/components/schemas/User"}}}}},
					},
					"put": map[string]any{
						"parameters":  []any{map[string]any{"$ref": "#/components/parameters/UserId"}},
						"requestBody": map[string]any{"content": map[string]any{"application/json": map[string]any{"schema": map[string]any{"$ref": "#/components/schemas/UserInput"}}}},
					},
				},
			},
			"components": map[string]any{
				"parameters": map[string]any{"UserId": map[string]any{"name": "id", "in": "path", "required": true, "schema": map[string]any{"type": "number"}}},
				"schemas": map[string]any{
					"User":      map[string]any{"type": "object", "properties": map[string]any{"id": map[string]any{"type": "number"}, "name": map[string]any{"type": "string"}}},
					"UserInput": map[string]any{"type": "object", "properties": map[string]any{"name": map[string]any{"type": "string"}}, "required": []any{"name"}},
				},
			},
		}).(map[string]any)
		path := result["paths"].(map[string]any)["/users/{id}"].(map[string]any)
		getParam := path["get"].(map[string]any)["parameters"].([]any)[0].(map[string]any)
		putParam := path["put"].(map[string]any)["parameters"].([]any)[0].(map[string]any)
		getParam["marker"] = "same"
		if putParam["marker"] != "same" {
			t.Fatalf("GET and PUT parameters do not share identity")
		}
		bodySchema := path["put"].(map[string]any)["requestBody"].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)
		assertDeepEqual(t, bodySchema["properties"].(map[string]any)["name"], map[string]any{"type": "string"})
	})
}

func TestDereferenceTargetsAndChains(t *testing.T) {
	tests := []struct {
		name string
		spec map[string]any
		key  string
		want any
	}{
		{name: "string target", spec: map[string]any{"vals": map[string]any{"name": "Alice"}, "ref": map[string]any{"$ref": "#/vals/name"}}, want: "Alice"},
		{name: "number target", spec: map[string]any{"vals": map[string]any{"count": 42}, "ref": map[string]any{"$ref": "#/vals/count"}}, want: 42},
		{name: "null target", spec: map[string]any{"vals": map[string]any{"empty": nil}, "ref": map[string]any{"$ref": "#/vals/empty"}}, want: nil},
		{name: "array target", spec: map[string]any{"vals": map[string]any{"tags": []any{"a", "b", "c"}}, "ref": map[string]any{"$ref": "#/vals/tags"}}, want: []any{"a", "b", "c"}},
		{name: "empty array target", spec: map[string]any{"vals": map[string]any{"empty": []any{}}, "ref": map[string]any{"$ref": "#/vals/empty"}}, want: []any{}},
		{name: "empty object target", spec: map[string]any{"vals": map[string]any{"empty": map[string]any{}}, "ref": map[string]any{"$ref": "#/vals/empty"}}, want: map[string]any{}},
		{name: "boolean true target", spec: map[string]any{"vals": map[string]any{"flag": true}, "ref": map[string]any{"$ref": "#/vals/flag"}}, want: true},
		{name: "false target", spec: map[string]any{"vals": map[string]any{"flag": false}, "ref": map[string]any{"$ref": "#/vals/flag"}}, want: false},
		{name: "zero target", spec: map[string]any{"vals": map[string]any{"zero": 0}, "ref": map[string]any{"$ref": "#/vals/zero"}}, want: 0},
		{name: "empty string target", spec: map[string]any{"vals": map[string]any{"empty": ""}, "ref": map[string]any{"$ref": "#/vals/empty"}}, want: ""},
		{name: "array element by index", spec: map[string]any{"items": []any{map[string]any{"name": "first"}, map[string]any{"name": "second"}}, "ref": map[string]any{"$ref": "#/items/1"}}, want: map[string]any{"name": "second"}},
		{name: "chain of refs", spec: map[string]any{"a": map[string]any{"$ref": "#/b"}, "b": map[string]any{"$ref": "#/c"}, "c": map[string]any{"value": "end"}}, key: "a", want: map[string]any{"value": "end"}},
		{name: "chain to primitive", spec: map[string]any{"vals": map[string]any{"greeting": "hello"}, "b": map[string]any{"$ref": "#/vals/greeting"}, "a": map[string]any{"$ref": "#/b"}}, key: "a", want: "hello"},
		{name: "deep chain to array", spec: map[string]any{"a": map[string]any{"$ref": "#/b"}, "b": map[string]any{"$ref": "#/c"}, "c": []any{1, 2, 3}}, key: "a", want: []any{1, 2, 3}},
		{name: "combined pointer escaping", spec: map[string]any{"a~/b": map[string]any{"value": "complex"}, "ref": map[string]any{"$ref": "#/a~0~1b"}}, want: map[string]any{"value": "complex"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := mustDereference(t, tt.spec).(map[string]any)
			key := tt.key
			if key == "" {
				key = "ref"
			}
			assertDeepEqual(t, result[key], tt.want)
		})
	}
}

func TestDereferenceSpecialCases(t *testing.T) {
	t.Run("non-string ref is treated as normal object", func(t *testing.T) {
		result := mustDereference(t, map[string]any{"obj": map[string]any{"$ref": 123, "other": "value"}}).(map[string]any)
		assertDeepEqual(t, result["obj"], map[string]any{"$ref": 123, "other": "value"})
	})

	t.Run("non-local refs are preserved", func(t *testing.T) {
		result := mustDereference(t, map[string]any{
			"a": map[string]any{"$ref": "https://example.com/schema.json#/Foo"},
			"b": map[string]any{"$ref": "./other.yaml#/Bar"},
			"c": map[string]any{"$ref": "relative.json"},
		}).(map[string]any)
		if result["a"].(map[string]any)["$ref"] != "https://example.com/schema.json#/Foo" ||
			result["b"].(map[string]any)["$ref"] != "./other.yaml#/Bar" ||
			result["c"].(map[string]any)["$ref"] != "relative.json" {
			t.Fatalf("result = %#v, want preserved non-local refs", result)
		}
	})

	t.Run("ref with sibling properties drops siblings", func(t *testing.T) {
		result := mustDereference(t, map[string]any{
			"components": map[string]any{"schemas": map[string]any{"User": map[string]any{"type": "object"}}},
			"ref":        map[string]any{"$ref": "#/components/schemas/User", "description": "A user object"},
		}).(map[string]any)
		ref := result["ref"].(map[string]any)
		if ref["type"] != "object" {
			t.Fatalf("ref = %#v, want object", ref)
		}
		if _, ok := ref["description"]; ok {
			t.Fatalf("ref retained sibling description: %#v", ref)
		}
	})

	t.Run("allOf refs are resolved", func(t *testing.T) {
		result := mustDereference(t, map[string]any{
			"components": map[string]any{"schemas": map[string]any{"Name": map[string]any{"type": "string"}, "Age": map[string]any{"type": "number"}}},
			"root":       map[string]any{"allOf": []any{map[string]any{"$ref": "#/components/schemas/Name"}, map[string]any{"$ref": "#/components/schemas/Age"}}},
		}).(map[string]any)
		items := result["root"].(map[string]any)["allOf"].([]any)
		assertDeepEqual(t, items[0], map[string]any{"type": "string"})
		assertDeepEqual(t, items[1], map[string]any{"type": "number"})
	})

	t.Run("array of refs to different types", func(t *testing.T) {
		result := mustDereference(t, map[string]any{
			"vals": map[string]any{"str": "hello", "num": 42, "obj": map[string]any{"x": 1}, "arr": []any{1, 2}},
			"refs": []any{
				map[string]any{"$ref": "#/vals/str"},
				map[string]any{"$ref": "#/vals/num"},
				map[string]any{"$ref": "#/vals/obj"},
				map[string]any{"$ref": "#/vals/arr"},
			},
		}).(map[string]any)
		refs := result["refs"].([]any)
		assertDeepEqual(t, refs, []any{"hello", 42, map[string]any{"x": 1}, []any{1, 2}})
	})
}

func TestDereferenceCircularParity(t *testing.T) {
	t.Run("mutual circular refs", func(t *testing.T) {
		result := mustDereference(t, map[string]any{
			"components": map[string]any{"schemas": map[string]any{
				"A": map[string]any{"type": "object", "properties": map[string]any{"b": map[string]any{"$ref": "#/components/schemas/B"}}},
				"B": map[string]any{"type": "object", "properties": map[string]any{"a": map[string]any{"$ref": "#/components/schemas/A"}}},
			}},
			"root": map[string]any{"$ref": "#/components/schemas/A"},
		}).(map[string]any)
		root := result["root"].(map[string]any)
		root["marker"] = "same"
		back := root["properties"].(map[string]any)["b"].(map[string]any)["properties"].(map[string]any)["a"].(map[string]any)
		if back["marker"] != "same" {
			t.Fatalf("mutual circular ref did not point back to root")
		}
	})

	t.Run("triple circular refs", func(t *testing.T) {
		result := mustDereference(t, map[string]any{
			"components": map[string]any{"schemas": map[string]any{
				"A": map[string]any{"type": "A", "next": map[string]any{"$ref": "#/components/schemas/B"}},
				"B": map[string]any{"type": "B", "next": map[string]any{"$ref": "#/components/schemas/C"}},
				"C": map[string]any{"type": "C", "next": map[string]any{"$ref": "#/components/schemas/A"}},
			}},
			"root": map[string]any{"$ref": "#/components/schemas/A"},
		}).(map[string]any)
		root := result["root"].(map[string]any)
		root["marker"] = "same"
		back := root["next"].(map[string]any)["next"].(map[string]any)["next"].(map[string]any)
		if back["marker"] != "same" {
			t.Fatalf("triple circular ref did not point back to root")
		}
	})

	t.Run("circular ref inside array items", func(t *testing.T) {
		result := mustDereference(t, map[string]any{
			"components": map[string]any{"schemas": map[string]any{"Tree": map[string]any{
				"type":       "object",
				"properties": map[string]any{"children": map[string]any{"type": "array", "items": map[string]any{"$ref": "#/components/schemas/Tree"}}},
			}}},
			"root": map[string]any{"$ref": "#/components/schemas/Tree"},
		}).(map[string]any)
		root := result["root"].(map[string]any)
		root["marker"] = "same"
		items := root["properties"].(map[string]any)["children"].(map[string]any)["items"].(map[string]any)
		if items["marker"] != "same" {
			t.Fatalf("array item circular ref did not point back to root")
		}
	})

	t.Run("multiple independent circular cycles", func(t *testing.T) {
		result := mustDereference(t, map[string]any{
			"components": map[string]any{"schemas": map[string]any{
				"X": map[string]any{"type": "X", "self": map[string]any{"$ref": "#/components/schemas/X"}},
				"Y": map[string]any{"type": "Y", "self": map[string]any{"$ref": "#/components/schemas/Y"}},
			}},
			"refX": map[string]any{"$ref": "#/components/schemas/X"},
			"refY": map[string]any{"$ref": "#/components/schemas/Y"},
		}).(map[string]any)
		refX := result["refX"].(map[string]any)
		refY := result["refY"].(map[string]any)
		refX["marker"] = "x"
		refY["marker"] = "y"
		if refX["self"].(map[string]any)["marker"] != "x" ||
			refY["self"].(map[string]any)["marker"] != "y" ||
			refX["marker"] == refY["marker"] {
			t.Fatalf("cycles not independent: X=%#v Y=%#v", refX, refY)
		}
	})
}

func TestDereferenceCircularThroughAlias(t *testing.T) {
	// Slices are walked in order, so the start ref is always resolved first.
	for _, start := range []string{"#/1/Node", "#/1/NodeAlias"} {
		t.Run(start, func(t *testing.T) {
			newSpec := func() any {
				return []any{
					map[string]any{"$ref": start},
					map[string]any{
						"Node": map[string]any{
							"type":       "object",
							"properties": map[string]any{"child": map[string]any{"$ref": "#/1/NodeAlias"}},
						},
						"NodeAlias": map[string]any{"$ref": "#/1/Node"},
					},
				}
			}
			spec := newSpec()
			result := mustDereference(t, spec).([]any)
			assertDeepEqual(t, spec, newSpec())

			root := result[0].(map[string]any)
			child := root["properties"].(map[string]any)["child"].(map[string]any)
			if child["type"] != "object" {
				t.Fatalf("child type = %#v, want the full Node schema", child["type"])
			}
			alias := result[1].(map[string]any)["NodeAlias"].(map[string]any)
			root["marker"] = "same"
			if child["marker"] != "same" || alias["marker"] != "same" {
				t.Fatalf("child and alias do not share identity with root")
			}
		})
	}
}

func TestDereferenceAliasLoopWithoutTarget(t *testing.T) {
	result := mustDereference(t, map[string]any{
		"a": map[string]any{"$ref": "#/b"},
		"b": map[string]any{"$ref": "#/c"},
		"c": map[string]any{"$ref": "#/b"},
	})
	assertDeepEqual(t, result, map[string]any{
		"a": map[string]any{},
		"b": map[string]any{},
		"c": map[string]any{},
	})
}

func TestDereferenceArrayContainingItself(t *testing.T) {
	result := mustDereference(t, map[string]any{
		"items": []any{"leaf", map[string]any{"$ref": "#/items"}},
	}).(map[string]any)
	nested := result["items"].([]any)[1].([]any)
	if nested[0] != "leaf" {
		t.Fatalf("nested[0] = %#v, want leaf", nested[0])
	}
	nested[0] = "same"
	if nested[1].([]any)[0] != "same" {
		t.Fatalf("circular array does not point to itself")
	}
}

func mustDereference(t *testing.T, root any) any {
	t.Helper()
	result, err := Dereference(root)
	if err != nil {
		t.Fatalf("Dereference() error = %v", err)
	}
	return result
}

func assertDeepEqual(t *testing.T, got any, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got = %#v, want %#v", got, want)
	}
}
