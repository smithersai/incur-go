// jsonform.go gives TOON, YAML, Markdown and output filters the same view of Go structs as JSON output.
package incur

import (
	"bytes"
	"encoding/json"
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
	return jsonFormOf(reflect.ValueOf(value))
}

func jsonFormOf(v reflect.Value) (any, error) {
	if !v.IsValid() {
		return nil, nil
	}
	if !holdsStruct(v) {
		return v.Interface(), nil
	}

	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		return jsonFormOf(v.Elem())
	case reflect.Slice, reflect.Array:
		items := make([]any, v.Len())
		for i := range items {
			item, err := jsonFormOf(v.Index(i))
			if err != nil {
				return nil, err
			}
			items[i] = item
		}
		return items, nil
	case reflect.Map:
		if v.Type().Key().Kind() != reflect.String {
			break // JSON decides how other keys are spelled.
		}
		out := make(map[string]any, v.Len())
		for iter := v.MapRange(); iter.Next(); {
			item, err := jsonFormOf(iter.Value())
			if err != nil {
				return nil, err
			}
			out[iter.Key().String()] = item
		}
		return out, nil
	}

	if v.CanAddr() {
		v = v.Addr() // Like encoding/json, honor MarshalJSON on pointer receivers.
	}
	data, err := json.Marshal(v.Interface())
	if err != nil {
		return nil, err
	}
	return decodeJSONForm(data)
}

// holdsStruct reports whether v contains a struct that still needs converting.
// The encoders already render time.Time as a timestamp, so it does not count.
func holdsStruct(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.Interface, reflect.Pointer:
		return holdsStruct(v.Elem())
	case reflect.Slice, reflect.Array:
		for i := 0; i < v.Len(); i++ {
			if holdsStruct(v.Index(i)) {
				return true
			}
		}
	case reflect.Map:
		for iter := v.MapRange(); iter.Next(); {
			if holdsStruct(iter.Value()) {
				return true
			}
		}
	case reflect.Struct:
		return v.Type() != reflect.TypeFor[time.Time]() && v.Type() != reflect.TypeFor[jsonObject]()
	}
	return false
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
