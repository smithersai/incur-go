// openapi_structs.go reads OpenAPI documents modeled as Go structs.
package incur

import (
	"encoding/json"
	"reflect"
	"strings"
)

// openAPIStructRoot returns the root object of a document modeled the way
// kin-openapi's *openapi3.T is, or false if spec has another shape. Marshaling
// such a document would discard the references it has already resolved, whose
// files may be out of reach, so its fields are read directly instead.
func openAPIStructRoot(spec json.Marshaler) (map[string]any, bool) {
	value := reflect.ValueOf(spec)
	if value.Kind() != reflect.Pointer || value.IsNil() || value.Elem().Kind() != reflect.Struct {
		return nil, false
	}
	reader := &openAPIStructReader{types: map[reflect.Type]*openAPIStructType{}, seen: map[uintptr]map[string]any{}}
	paths, ok := value.Elem().Type().FieldByName("Paths")
	if !ok || paths.Type.Kind() != reflect.Pointer || !reader.typeOf(paths.Type).hasMap {
		return nil, false
	}
	root, ok := reader.value(value).(map[string]any)
	return root, ok
}

type openAPIStructReader struct {
	types map[reflect.Type]*openAPIStructType
	// seen holds the objects converted so far, by address, so shared and
	// recursive structs stay shared.
	seen map[uintptr]map[string]any
}

// openAPIStructType describes a struct type, or a pointer to one.
type openAPIStructType struct {
	hasMap bool  // a pointer type with a Map method returning its entries
	ref    []int // for references: the field holding the $ref
	target []int // for references: the field holding the object it resolved to
	schema []int // for additionalProperties, a flag or a schema: the schema
	fields []openAPIStructField
}

type openAPIStructField struct {
	name  string
	index []int
}

func (r *openAPIStructReader) typeOf(typ reflect.Type) *openAPIStructType {
	if known := r.types[typ]; known != nil {
		return known
	}
	out := &openAPIStructType{}
	r.types[typ] = out
	if typ.Kind() == reflect.Pointer {
		if method, ok := typ.MethodByName("Map"); ok {
			out.hasMap = method.Type.NumIn() == 1 && method.Type.NumOut() == 1 && method.Type.Out(0).Kind() == reflect.Map
		}
		return out
	}

	ref, hasRef := typ.FieldByName("Ref")
	target, hasTarget := typ.FieldByName("Value")
	if hasRef && hasTarget && ref.Type.Kind() == reflect.String && target.Type.Kind() == reflect.Pointer {
		out.ref, out.target = ref.Index, target.Index
		return out
	}
	_, hasFlag := typ.FieldByName("Has")
	if schema, ok := typ.FieldByName("Schema"); ok && hasFlag {
		out.schema = schema.Index
		return out
	}
	for _, field := range reflect.VisibleFields(typ) {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if field.IsExported() && name != "" && name != "-" {
			out.fields = append(out.fields, openAPIStructField{name: name, index: field.Index})
		}
	}
	return out
}

// value converts value to the types encoding/json produces. Untyped values
// such as defaults are returned unchanged.
func (r *openAPIStructReader) value(value reflect.Value) any {
	switch value.Kind() {
	case reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		if value.IsNil() {
			return nil
		}
	}

	switch value.Kind() {
	case reflect.Bool:
		return value.Bool()
	case reflect.String:
		return value.String()
	case reflect.Slice:
		items := make([]any, value.Len())
		for i := range items {
			items[i] = r.value(value.Index(i))
		}
		return items
	case reflect.Map:
		entries := make(map[string]any, value.Len())
		for iter := value.MapRange(); iter.Next(); {
			entries[iter.Key().String()] = r.value(iter.Value())
		}
		return entries
	case reflect.Pointer:
		if value.Elem().Kind() != reflect.Struct {
			return r.value(value.Elem())
		}
		if r.typeOf(value.Type()).hasMap {
			return r.value(value.MethodByName("Map").Call(nil)[0])
		}
		if object, ok := r.seen[value.Pointer()]; ok {
			return object
		}
		return r.object(value.Elem())
	case reflect.Struct:
		return r.object(value)
	default:
		return value.Interface()
	}
}

func (r *openAPIStructReader) object(value reflect.Value) any {
	typ := r.typeOf(value.Type())
	if typ.ref != nil {
		if target := value.FieldByIndex(typ.target); !target.IsNil() {
			return r.value(target)
		}
		if ref := value.FieldByIndex(typ.ref).String(); ref != "" {
			return map[string]any{"$ref": ref}
		}
		return "" // not an object, so it is reported as invalid
	}
	if typ.schema != nil {
		return r.value(value.FieldByIndex(typ.schema))
	}

	object := map[string]any{}
	if value.CanAddr() {
		r.seen[value.Addr().Pointer()] = object
	}
	for _, field := range typ.fields {
		if fieldValue := value.FieldByIndex(field.index); !fieldValue.IsZero() {
			object[field.name] = r.value(fieldValue)
		}
	}
	return object
}
