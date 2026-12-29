package internal

import (
	"fmt"
	"strconv"
	"strings"
)

// Dereference resolves local JSON Pointer $ref values in root without mutating it.
func Dereference(root any) (any, error) {
	cache := map[string]any{}
	return dereferenceWalk(root, root, cache)
}

// Resolve a chain of local aliases before allocating its output. Every alias
// must see the same container while its children are being populated.
func dereferenceWalk(node any, root any, cache map[string]any) (any, error) {
	var aliases map[string]struct{}
	for {
		obj, ok := node.(map[string]any)
		if !ok {
			break
		}
		ref, ok := obj["$ref"].(string)
		if !ok || !strings.HasPrefix(ref, "#") {
			break
		}
		if cached, ok := cache[ref]; ok {
			for alias := range aliases {
				cache[alias] = cached
			}
			return cached, nil
		}
		if _, seen := aliases[ref]; seen {
			// A cycle made only of references has no concrete fields.
			node = map[string]any{}
			break
		}
		if aliases == nil {
			aliases = make(map[string]struct{})
		}
		aliases[ref] = struct{}{}
		resolved, err := resolvePointer(root, ref)
		if err != nil {
			return nil, err
		}
		node = resolved
	}

	remember := func(v any) {
		for alias := range aliases {
			cache[alias] = v
		}
	}
	switch value := node.(type) {
	case []any:
		out := make([]any, len(value))
		remember(out)
		for i, item := range value {
			next, err := dereferenceWalk(item, root, cache)
			if err != nil {
				return nil, err
			}
			out[i] = next
		}
		return out, nil
	case map[string]any:
		out := make(map[string]any, len(value))
		remember(out)
		for key, item := range value {
			next, err := dereferenceWalk(item, root, cache)
			if err != nil {
				return nil, err
			}
			out[key] = next
		}
		return out, nil
	default:
		remember(node)
		return node, nil
	}
}

func resolvePointer(root any, pointer string) (any, error) {
	fragment := strings.TrimPrefix(pointer, "#")
	if fragment == "" || fragment == "/" {
		return root, nil
	}
	parts := strings.Split(strings.TrimPrefix(fragment, "/"), "/")
	current := root
	for _, raw := range parts {
		part := strings.ReplaceAll(strings.ReplaceAll(raw, "~1", "/"), "~0", "~")
		switch node := current.(type) {
		case map[string]any:
			value, ok := node[part]
			if !ok {
				return nil, fmt.Errorf("cannot resolve $ref %q: %q not found", pointer, part)
			}
			current = value
		case []any:
			index, err := strconv.Atoi(part)
			if err != nil || index < 0 || index >= len(node) {
				return nil, fmt.Errorf("cannot resolve $ref %q: array index %q not found", pointer, part)
			}
			current = node[index]
		default:
			return nil, fmt.Errorf("cannot resolve $ref %q: path segment %q not found", pointer, part)
		}
	}
	return current, nil
}
