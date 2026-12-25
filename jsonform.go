// jsonform.go gives TOON, YAML, Markdown and output filters the same view of Go structs as JSON output.
package incur

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strconv"
	"strings"
	"time"

	toon "github.com/toon-format/toon-go"
	"gopkg.in/yaml.v3"
)

// jsonObject is the encoding/json form of a struct, with its fields in order.
type jsonObject struct {
	raw     json.RawMessage
	entries []mdEntry
}

func (o jsonObject) MarshalJSON() ([]byte, error) { return o.raw, nil }

// MarshalYAML builds the mapping by hand, because yaml.v3 sorts map keys.
func (o jsonObject) MarshalYAML() (any, error) {
	var nodes []*yaml.Node
	var scalars []any
	var build func(value any) *yaml.Node
	build = func(value any) *yaml.Node {
		node := &yaml.Node{}
		switch value := value.(type) {
		case jsonObject:
			node.Kind = yaml.MappingNode
			for _, entry := range value.entries {
				node.Content = append(node.Content, build(entry.key), build(entry.value))
			}
		case []any:
			node.Kind = yaml.SequenceNode
			for _, item := range value {
				node.Content = append(node.Content, build(item))
			}
		default:
			if text, ok := value.(string); ok && strings.Contains(text, "\n") {
				node.SetString(text) // Encode cannot read back every multi-line string it writes.
				break
			}
			nodes, scalars = append(nodes, node), append(scalars, value)
		}
		return node
	}
	root := build(o)

	// Let yaml.v3 choose how to write each scalar, for example to quote "yes".
	var encoded yaml.Node
	if err := encoded.Encode(scalars); err != nil {
		return nil, err
	}
	for i, node := range nodes {
		*node = *encoded.Content[i]
		if text, ok := scalars[i].(string); ok {
			node.SetString(text) // "<<" would otherwise come back as a merge key.
		}
	}
	return root, nil
}

func (o jsonObject) get(key string) (any, bool) {
	for _, entry := range o.entries {
		if entry.key == key {
			return entry.value, true
		}
	}
	return nil, false
}

// toonValue swaps each jsonObject for the TOON encoder's own ordered object.
func toonValue(value any) any {
	switch value := value.(type) {
	case jsonObject:
		fields := make([]toon.Field, len(value.entries))
		for i, entry := range value.entries {
			fields[i] = toon.Field{Key: entry.key, Value: toonValue(entry.value)}
		}
		return toon.NewObject(fields...)
	case []any:
		items := make([]any, len(value))
		for i, item := range value {
			items[i] = toonValue(item)
		}
		return items
	case map[string]any:
		out := make(map[string]any, len(value))
		for key, item := range value {
			out[key] = toonValue(item)
		}
		return out
	default:
		return value
	}
}

// jsonForm replaces every struct in value with its encoding/json form.
// Values that hold no struct are returned unchanged.
func jsonForm(value any) (any, error) {
	form, changed, err := jsonPath{}.convert(reflect.ValueOf(value))
	if !changed {
		return value, err
	}
	return form, err
}

var errJSONCycle = errors.New("cycle in command output")

// Only track the current path. Independent branches may share a pointer, and
// a subslice may have the same first element as its parent but a shorter length.
type jsonVisit struct {
	typ    reflect.Type
	ptr    uintptr
	length int
}
type jsonPath map[jsonVisit]bool

// convert reports whether a struct was found. Copy containers only when
// replacing a child, preserving the types and formatting of all other values.
func (active jsonPath) convert(v reflect.Value) (any, bool, error) {
	switch v.Kind() {
	case reflect.Pointer, reflect.Slice, reflect.Map:
		if v.IsNil() {
			return nil, false, nil
		}
		visit := jsonVisit{typ: v.Type(), ptr: v.Pointer()}
		if v.Kind() == reflect.Slice {
			visit.length = v.Len()
		}
		if active[visit] {
			return nil, false, errJSONCycle
		}
		active[visit] = true
		defer delete(active, visit)
	}

	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		return active.convert(v.Elem())
	case reflect.Slice, reflect.Array:
		var items []any
		for i := 0; i < v.Len(); i++ {
			item, changed, err := active.convert(v.Index(i))
			if err != nil {
				return nil, false, err
			}
			if changed {
				if items == nil {
					items = make([]any, v.Len())
					for j := range i {
						items[j] = v.Index(j).Interface()
					}
				}
				items[i] = item
			} else if items != nil {
				items[i] = v.Index(i).Interface()
			}
		}
		return items, items != nil, nil
	case reflect.Map:
		var out map[string]any
		for iter := v.MapRange(); iter.Next(); {
			item, changed, err := active.convert(iter.Value())
			if err != nil {
				return nil, false, err
			}
			if !changed {
				continue
			}
			if v.Type().Key().Kind() != reflect.String {
				return marshalJSONForm(v) // JSON decides how other keys are spelled.
			}
			if out == nil {
				out = make(map[string]any, v.Len())
				for original := v.MapRange(); original.Next(); {
					out[original.Key().String()] = original.Value().Interface()
				}
			}
			out[iter.Key().String()] = item
		}
		return out, out != nil, nil
	case reflect.Struct:
		// The encoders already render time.Time as a timestamp.
		if v.Type() != reflect.TypeFor[time.Time]() && v.Type() != reflect.TypeFor[jsonObject]() {
			return marshalJSONForm(v)
		}
	}
	return nil, false, nil
}

func marshalJSONForm(v reflect.Value) (any, bool, error) {
	if v.CanAddr() {
		v = v.Addr() // Like encoding/json, honor MarshalJSON on pointer receivers.
	}
	data, err := json.Marshal(v.Interface())
	if err != nil {
		return nil, false, err
	}
	form, err := decodeJSONForm(data)
	return form, true, err
}

// decodeJSONForm decodes JSON without losing field order or integer digits.
func decodeJSONForm(data json.RawMessage) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	token, err := dec.Token()
	if err != nil {
		return nil, err
	}

	switch token := token.(type) {
	case json.Number:
		return decodeJSONNumber(token.String())
	case json.Delim:
		items := []any{}
		object := jsonObject{raw: data}
		for dec.More() {
			var key json.Token
			if token == '{' {
				if key, err = dec.Token(); err != nil {
					return nil, err
				}
			}
			var raw json.RawMessage
			if err := dec.Decode(&raw); err != nil {
				return nil, err
			}
			value, err := decodeJSONForm(raw)
			if err != nil {
				return nil, err
			}
			if token == '{' {
				object.entries = append(object.entries, mdEntry{key: key.(string), value: value})
			} else {
				items = append(items, value)
			}
		}
		if token == '{' {
			return object, nil
		}
		return items, nil
	default:
		return token, nil
	}
}

func decodeJSONNumber(text string) (any, error) {
	if strings.ContainsAny(text, ".eE") {
		return strconv.ParseFloat(text, 64)
	}
	if n, err := strconv.ParseInt(text, 10, 64); err == nil {
		return n, nil
	}
	if n, err := strconv.ParseUint(text, 10, 64); err == nil {
		return n, nil
	}
	return text, nil // Wider than any Go integer: keep the digits, as the TOON encoder does.
}
