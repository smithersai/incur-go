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

func dereferenceWalk(node any, root any, cache map[string]any) (any, error) {
	switch value := node.(type) {
	case []any:
		out := make([]any, len(value))
		for i, item := range value {
			next, err := dereferenceWalk(item, root, cache)
			if err != nil {
				return nil, err
			}
			out[i] = next
		}
		return out, nil
	case map[string]any:
		if ref, ok := value["$ref"].(string); ok && strings.HasPrefix(ref, "#") {
			if cached, ok := cache[ref]; ok {
				return cached, nil
			}
			resolved, err := resolvePointer(root, ref)
			if err != nil {
				return nil, err
			}
			if _, ok := resolved.(map[string]any); !ok {
				next, err := dereferenceWalk(resolved, root, cache)
				if err != nil {
					return nil, err
				}
				cache[ref] = next
				return next, nil
			}
			placeholder := map[string]any{}
			cache[ref] = placeholder
			next, err := dereferenceWalk(resolved, root, cache)
			if err != nil {
				return nil, err
			}
			nextMap, ok := next.(map[string]any)
			if !ok {
				cache[ref] = next
				return next, nil
			}
			for key, value := range nextMap {
				placeholder[key] = value
			}
			return placeholder, nil
		}
		out := map[string]any{}
		for key, item := range value {
			next, err := dereferenceWalk(item, root, cache)
			if err != nil {
				return nil, err
			}
			out[key] = next
		}
		return out, nil
	default:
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
