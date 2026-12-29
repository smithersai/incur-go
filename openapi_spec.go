// openapi_spec.go loads OpenAPI 3 documents and resolves their references.
package incur

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
)

// maxOpenAPIRefHops bounds how many references one lookup may follow, so
// references that only point at each other terminate.
const maxOpenAPIRefHops = 100

// OpenAPISpec is an OpenAPI 3 document read by LoadOpenAPI or ParseOpenAPI.
type OpenAPISpec struct {
	data     []byte
	location *url.URL
}

// LoadOpenAPI reads a JSON or YAML OpenAPI 3 document from a file or an
// http(s) URL. References to other files are resolved relative to the document.
func LoadOpenAPI(source string) (*OpenAPISpec, error) {
	location := &url.URL{Path: filepath.ToSlash(source)}
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		parsed, err := url.Parse(source)
		if err != nil {
			return nil, err
		}
		location = parsed
	}
	data, err := readOpenAPILocation(location)
	if err != nil {
		return nil, err
	}
	spec, err := ParseOpenAPI(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", source, err)
	}
	spec.location = location
	return spec, nil
}

// ParseOpenAPI parses a JSON or YAML OpenAPI 3 document. References to other
// files are resolved relative to the working directory; use LoadOpenAPI to
// resolve them relative to the document.
func ParseOpenAPI(data []byte) (*OpenAPISpec, error) {
	root, err := decodeOpenAPI(data)
	if err != nil {
		return nil, err
	}
	if _, ok := root.(map[string]any); !ok {
		return nil, fmt.Errorf("openapi: document must be an object")
	}
	encoded, err := json.Marshal(root)
	if err != nil {
		return nil, err
	}
	return &OpenAPISpec{data: encoded}, nil
}

// MarshalJSON returns the document as JSON.
func (s *OpenAPISpec) MarshalJSON() ([]byte, error) {
	if s == nil || s.data == nil {
		return []byte("null"), nil
	}
	return s.data, nil
}

// decodeOpenAPI decodes JSON or YAML into the types encoding/json produces.
func decodeOpenAPI(data []byte) (any, error) {
	var root any
	if json.Valid(data) {
		err := json.Unmarshal(data, &root)
		return root, err
	}
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		return nil, err
	}
	keepYAMLText(&document)
	var decoded any
	if err := document.Decode(&decoded); err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(decoded)
	if err != nil {
		return nil, fmt.Errorf("openapi: YAML document has no JSON equivalent: %w", err)
	}
	err = json.Unmarshal(encoded, &root)
	return root, err
}

// keepYAMLText makes YAML scalars that JSON has no type for decode as strings:
// unquoted dates, and mapping keys such as the response code 200.
func keepYAMLText(node *yaml.Node) {
	if node.Kind == yaml.ScalarNode && node.ShortTag() == "!!timestamp" {
		node.Tag = "!!str"
	}
	for i, child := range node.Content {
		isKey := node.Kind == yaml.MappingNode && i%2 == 0
		if isKey && child.Kind == yaml.ScalarNode && child.ShortTag() != "!!merge" {
			child.Tag = "!!str"
		}
		keepYAMLText(child)
	}
}

// openAPIFields lists the fields of each kind of OpenAPI object that hold
// further objects: directly, in a list ("[]"), or in a map ("{}"). Only these
// positions can hold references; examples, defaults and extensions cannot.
// Kinds that references can target are named after their components section.
var openAPIFields = map[string][]openAPIField{
	"document": {
		{"components", "components"},
		{"paths", "{}pathItems"},
	},
	"components": {
		{"callbacks", "{}callbacks"},
		{"examples", "{}examples"},
		{"headers", "{}headers"},
		{"parameters", "{}parameters"},
		{"requestBodies", "{}requestBodies"},
		{"responses", "{}responses"},
		{"schemas", "{}schemas"},
		{"securitySchemes", "{}securitySchemes"},
	},
	"pathItems": {
		{"connect", "operation"},
		{"delete", "operation"},
		{"get", "operation"},
		{"head", "operation"},
		{"options", "operation"},
		{"parameters", "[]parameters"},
		{"patch", "operation"},
		{"post", "operation"},
		{"put", "operation"},
		{"trace", "operation"},
	},
	"operation": {
		{"callbacks", "{}callbacks"},
		{"parameters", "[]parameters"},
		{"requestBody", "requestBodies"},
		{"responses", "{}responses"},
	},
	"parameters": {
		{"content", "{}mediaType"},
		{"examples", "{}examples"},
		{"schema", "schemas"},
	},
	"headers": {
		{"examples", "{}examples"},
		{"schema", "schemas"},
	},
	"requestBodies": {
		{"content", "{}mediaType"},
	},
	"responses": {
		{"content", "{}mediaType"},
		{"headers", "{}headers"},
		{"links", "{}links"},
	},
	"mediaType": {
		{"examples", "{}examples"},
		{"schema", "schemas"},
	},
	"schemas": {
		{"additionalProperties", "schemas"},
		{"allOf", "[]schemas"},
		{"anyOf", "[]schemas"},
		{"items", "schemas"},
		{"not", "schemas"},
		{"oneOf", "[]schemas"},
		{"properties", "{}schemas"},
	},
}

type openAPIField struct {
	name string
	kind string
}

type openAPIDocument struct {
	location *url.URL
	root     any
}

// openAPINode is an object together with the document its references are
// relative to. fields is nil for references that never reach an object.
type openAPINode struct {
	fields map[string]any
	doc    *openAPIDocument
}

func (n openAPINode) id() uintptr {
	return reflect.ValueOf(n.fields).Pointer()
}

type openAPIResolver struct {
	docs    map[string]*openAPIDocument
	checked map[uintptr]bool
}

// openOpenAPI decodes spec into its root object. The root has nil fields when
// spec is nil or marshals to null.
func openOpenAPI(spec json.Marshaler) (*openAPIResolver, openAPINode, error) {
	resolver := &openAPIResolver{docs: map[string]*openAPIDocument{}, checked: map[uintptr]bool{}}
	doc := &openAPIDocument{location: &url.URL{}}
	fields, ok := openAPIStructRoot(spec)
	if !ok {
		data, err := json.Marshal(spec)
		if err != nil {
			return nil, openAPINode{}, err
		}
		if err := json.Unmarshal(data, &fields); err != nil {
			return nil, openAPINode{}, err
		}
	}
	if loaded, ok := spec.(*OpenAPISpec); ok && loaded != nil && loaded.location != nil {
		doc.location = openAPILocation(&url.URL{}, loaded.location)
		resolver.docs[doc.location.String()] = doc
	}
	doc.root = fields
	return resolver, openAPINode{fields: fields, doc: doc}, nil
}

// check reports the first reference below node that does not resolve.
func (r *openAPIResolver) check(kind string, node openAPINode) error {
	if node.fields == nil || r.checked[node.id()] {
		return nil
	}
	r.checked[node.id()] = true
	if kind == "callbacks" {
		return r.checkEach("pathItems", node.fields, node.doc)
	}
	if kind == "parameters" && node.fields["schema"] != nil && node.fields["content"] != nil {
		return fmt.Errorf("openapi: parameter %v cannot have both schema and content", node.fields["name"])
	}

	for _, field := range openAPIFields[kind] {
		value := node.fields[field.name]
		if value == nil {
			continue
		}
		if childKind, ok := strings.CutPrefix(field.kind, "{}"); ok {
			children, ok := value.(map[string]any)
			if !ok {
				return fmt.Errorf("openapi: %s must be an object", field.name)
			}
			if err := r.checkEach(childKind, children, node.doc); err != nil {
				return err
			}
		} else if childKind, ok := strings.CutPrefix(field.kind, "[]"); ok {
			children, ok := value.([]any)
			if !ok {
				return fmt.Errorf("openapi: %s must be a list", field.name)
			}
			for _, child := range children {
				if err := r.checkValue(childKind, child, node.doc); err != nil {
					return err
				}
			}
		} else if err := r.checkValue(field.kind, value, node.doc); err != nil {
			return err
		}
	}
	return nil
}

func (r *openAPIResolver) checkEach(kind string, children map[string]any, doc *openAPIDocument) error {
	for _, name := range slices.Sorted(maps.Keys(children)) {
		if (kind == "pathItems" || kind == "responses") && isOpenAPIExtension(name) {
			continue
		}
		if kind == "pathItems" && children[name] == nil {
			continue
		}
		if err := r.checkValue(kind, children[name], doc); err != nil {
			return fmt.Errorf("%w (in %s)", err, name)
		}
	}
	return nil
}

func (r *openAPIResolver) checkValue(kind string, value any, doc *openAPIDocument) error {
	node, err := r.resolve(kind, value, doc)
	if err != nil {
		return err
	}
	return r.check(kind, node)
}

// resolve returns the object value stands for, following references.
func (r *openAPIResolver) resolve(kind string, value any, doc *openAPIDocument) (openAPINode, error) {
	hops := 0
	return r.follow(kind, value, doc, &hops)
}

func (r *openAPIResolver) follow(kind string, value any, doc *openAPIDocument, hops *int) (openAPINode, error) {
	var seen map[uintptr]bool
	for {
		if _, ok := value.(bool); ok && kind == "schemas" {
			return openAPINode{doc: doc}, nil
		}
		if value == nil && kind == "mediaType" {
			return openAPINode{doc: doc}, nil // "application/json:" without a body in YAML
		}
		fields, ok := value.(map[string]any)
		if !ok {
			return openAPINode{}, fmt.Errorf("openapi: invalid entry for %s: value must be an object", kind)
		}
		ref, ok := fields["$ref"].(string)
		if !ok || ref == "" || kind == "pathItems" && hasOwnPathFields(fields) {
			return openAPINode{fields: fields, doc: doc}, nil
		}
		// A pure alias cycle has no concrete fields. A long acyclic chain
		// may still point to a real schema, so never silently erase its type.
		id := reflect.ValueOf(fields).Pointer()
		if seen[id] {
			return openAPINode{doc: doc}, nil
		}
		if *hops++; *hops > maxOpenAPIRefHops {
			return openAPINode{}, fmt.Errorf("openapi: reference depth exceeds %d", maxOpenAPIRefHops)
		}
		if seen == nil {
			seen = make(map[uintptr]bool)
		}
		seen[id] = true
		var err error
		if value, doc, err = r.lookup(kind, ref, doc, hops); err != nil {
			return openAPINode{}, fmt.Errorf("openapi: cannot resolve $ref %q: %w", ref, err)
		}
	}
}

// lookup finds the value ref points to and the document that contains it.
func (r *openAPIResolver) lookup(kind string, ref string, doc *openAPIDocument, hops *int) (any, *openAPIDocument, error) {
	target, err := url.Parse(ref)
	if err != nil {
		return nil, nil, err
	}
	pointer := target.Fragment
	target.Fragment, target.RawFragment = "", ""
	if target.String() != "" {
		opened, err := r.open(openAPILocation(doc.location, target))
		if errors.Is(err, fs.ErrNotExist) && doc.location.Path == "" {
			return nil, nil, fmt.Errorf("%w (use LoadOpenAPI to resolve files relative to the document)", err)
		}
		if err != nil {
			return nil, nil, err
		}
		doc = opened
	}
	if pointer == "" {
		return doc.root, doc, nil
	}
	if !strings.HasPrefix(pointer, "/") {
		return nil, nil, fmt.Errorf("fragment must start with \"/\"")
	}

	tokens := strings.Split(pointer[1:], "/")
	if len(tokens) == 3 && tokens[0] == "components" && kind != "" && tokens[1] != kind {
		return nil, nil, fmt.Errorf("expected a reference to %s", kind)
	}
	value := doc.root
	for _, token := range tokens {
		token = strings.NewReplacer("~1", "/", "~0", "~").Replace(token)
		var found bool
		switch parent := value.(type) {
		case map[string]any:
			if _, ok := parent["$ref"].(string); ok {
				node, err := r.follow("", parent, doc, hops)
				if err != nil {
					return nil, nil, err
				}
				parent, doc = node.fields, node.doc
			}
			value, found = parent[token]
		case []any:
			if index, err := strconv.Atoi(token); err == nil && index >= 0 && index < len(parent) {
				value, found = parent[index], true
			}
		}
		if !found || value == nil {
			return nil, nil, fmt.Errorf("%q not found", token)
		}
	}
	return value, doc, nil
}

func (r *openAPIResolver) open(location *url.URL) (*openAPIDocument, error) {
	key := location.String()
	if doc := r.docs[key]; doc != nil {
		return doc, nil
	}
	data, err := readOpenAPILocation(location)
	if err != nil {
		return nil, err
	}
	root, err := decodeOpenAPI(data)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", key, err)
	}
	doc := &openAPIDocument{location: location, root: root}
	r.docs[key] = doc
	return doc, nil
}

// openAPILocation resolves ref against the location of the document using it.
func openAPILocation(base *url.URL, ref *url.URL) *url.URL {
	if base.Host != "" {
		return base.ResolveReference(ref)
	}
	if ref.Scheme != "" || ref.Host != "" || path.IsAbs(ref.Path) || filepath.IsAbs(ref.Path) {
		return ref
	}
	return &url.URL{Scheme: base.Scheme, Path: path.Join(path.Dir(base.Path), ref.Path)}
}

func readOpenAPILocation(location *url.URL) ([]byte, error) {
	if location.Host == "" {
		return os.ReadFile(filepath.FromSlash(location.Path))
	}
	resp, err := http.Get(location.String())
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode > 399 {
		return nil, fmt.Errorf("GET %s: %s", location, resp.Status)
	}
	return io.ReadAll(resp.Body)
}

// hasOwnPathFields reports whether a path item defines anything beside its
// $ref. OpenAPI leaves that combination undefined; the item's own fields win.
func hasOwnPathFields(item map[string]any) bool {
	for field := range item {
		if field != "$ref" && !isOpenAPIExtension(field) {
			return true
		}
	}
	return false
}

func isOpenAPIExtension(name string) bool {
	return strings.HasPrefix(name, "x-")
}

// openAPIReader converts resolved OpenAPI objects, keeping the first error.
type openAPIReader struct {
	*openAPIResolver
	err error
}

// openAPIValue reads a field that must have type T when it is present.
func openAPIValue[T any](r *openAPIReader, node openAPINode, field string) T {
	value, ok := node.fields[field].(T)
	if !ok && node.fields[field] != nil && r.err == nil {
		r.err = fmt.Errorf("openapi: %s has unexpected type %T, want %T", field, node.fields[field], value)
	}
	return value
}

func (r *openAPIReader) object(kind string, value any, doc *openAPIDocument) openAPINode {
	if value == nil {
		return openAPINode{doc: doc}
	}
	node, err := r.resolve(kind, value, doc)
	if err != nil && r.err == nil {
		r.err = err
	}
	return node
}

func (r *openAPIReader) strings(node openAPINode, field string) []string {
	items := openAPIValue[[]any](r, node, field)
	out := make([]string, len(items))
	for i, item := range items {
		text, ok := item.(string)
		if !ok && r.err == nil {
			r.err = fmt.Errorf("openapi: %s must contain only strings, got %T", field, item)
		}
		out[i] = text
	}
	return out
}

// schema converts a schema and everything nested in it. In a schema that
// contains itself, only the first occurrence of each nested schema is expanded;
// later ones keep their type and description but not their fields.
func (r *openAPIReader) schema(value any, doc *openAPIDocument) *JSONSchema {
	expansion := &openAPIExpansion{open: map[uintptr]bool{}}
	out := r.expand(value, doc, expansion)
	if expansion.recursive {
		out = r.expand(value, doc, &openAPIExpansion{open: map[uintptr]bool{}, once: true})
	}
	return out
}

// openAPIExpansion tracks the schemas being expanded: the enclosing ones, or
// every one seen so far when once is set.
type openAPIExpansion struct {
	open      map[uintptr]bool
	once      bool
	recursive bool
}

func (r *openAPIReader) expand(value any, doc *openAPIDocument, expansion *openAPIExpansion) *JSONSchema {
	node := r.object("schemas", value, doc)
	if node.fields == nil {
		return &JSONSchema{}
	}
	out := &JSONSchema{
		Type:        r.schemaType(node),
		Description: openAPIValue[string](r, node, "description"),
		Default:     node.fields["default"],
		Enum:        append([]any{}, openAPIValue[[]any](r, node, "enum")...),
		Required:    r.strings(node, "required"),
		Format:      openAPIValue[string](r, node, "format"),
		Deprecated:  openAPIValue[bool](r, node, "deprecated"),
	}

	if expansion.open[node.id()] {
		expansion.recursive = true
		return out
	}
	expansion.open[node.id()] = true
	if !expansion.once {
		defer delete(expansion.open, node.id())
	}
	if items := node.fields["items"]; items != nil {
		out.Items = r.expand(items, node.doc, expansion)
	}
	properties := openAPIValue[map[string]any](r, node, "properties")
	for _, name := range slices.Sorted(maps.Keys(properties)) {
		if expansion.recursive && !expansion.once {
			break
		}
		if out.Properties == nil {
			out.Properties = map[string]*JSONSchema{}
		}
		out.Properties[name] = r.expand(properties[name], node.doc, expansion)
	}
	return out
}

// schemaType returns a type name, a list of type names, or nil.
func (r *openAPIReader) schemaType(node openAPINode) any {
	if _, isList := node.fields["type"].([]any); !isList {
		if name := openAPIValue[string](r, node, "type"); name != "" {
			return name
		}
		return nil
	}
	switch names := r.strings(node, "type"); len(names) {
	case 0:
		return nil
	case 1:
		return names[0]
	default:
		return names
	}
}

type openAPIParameter struct {
	name        string
	in          string
	description string
	required    bool
	schema      *JSONSchema
}

func (r *openAPIReader) parameters(node openAPINode) []openAPIParameter {
	out := []openAPIParameter{}
	for _, value := range openAPIValue[[]any](r, node, "parameters") {
		parameter := r.object("parameters", value, node.doc)
		if parameter.fields == nil {
			continue
		}
		out = append(out, openAPIParameter{
			name:        openAPIValue[string](r, parameter, "name"),
			in:          openAPIValue[string](r, parameter, "in"),
			description: openAPIValue[string](r, parameter, "description"),
			required:    openAPIValue[bool](r, parameter, "required"),
			schema:      r.schema(parameter.fields["schema"], parameter.doc),
		})
	}
	return out
}

// jsonBody returns the schema of an operation's JSON request body, or nil.
func (r *openAPIReader) jsonBody(operation openAPINode) *JSONSchema {
	body := r.object("requestBodies", operation.fields["requestBody"], operation.doc)
	content := openAPIValue[map[string]any](r, body, "content")
	for _, mediaType := range []string{"application/json", "application/*", "*/*"} {
		if value, ok := content[mediaType]; ok {
			media := r.object("mediaType", value, body.doc)
			return r.schema(media.fields["schema"], media.doc)
		}
	}
	return nil
}

type openAPIOperation struct {
	path       string
	method     string
	id         string
	summary    string
	detail     string
	parameters []openAPIParameter
	body       *JSONSchema
}

// readOpenAPIOperations lists the operations of spec in path and method order.
func readOpenAPIOperations(spec json.Marshaler) ([]openAPIOperation, error) {
	resolver, root, err := openOpenAPI(spec)
	if err != nil {
		return nil, fmt.Errorf("openapi: %w", err)
	}
	if root.fields["paths"] == nil {
		return nil, nil
	}
	if err := resolver.check("document", root); err != nil {
		return nil, err
	}

	reader := &openAPIReader{openAPIResolver: resolver}
	paths := openAPIValue[map[string]any](reader, root, "paths")
	operations := []openAPIOperation{}
	for _, path := range slices.Sorted(maps.Keys(paths)) {
		if isOpenAPIExtension(path) {
			continue
		}
		item := reader.object("pathItems", paths[path], root.doc)
		for _, method := range []string{
			http.MethodDelete, http.MethodGet, http.MethodHead, http.MethodOptions,
			http.MethodPatch, http.MethodPost, http.MethodPut,
		} {
			value := item.fields[strings.ToLower(method)]
			if value == nil {
				continue
			}
			operation := reader.object("operation", value, item.doc)
			operations = append(operations, openAPIOperation{
				path:       path,
				method:     method,
				id:         openAPIValue[string](reader, operation, "operationId"),
				summary:    openAPIValue[string](reader, operation, "summary"),
				detail:     openAPIValue[string](reader, operation, "description"),
				parameters: append(reader.parameters(item), reader.parameters(operation)...),
				body:       reader.jsonBody(operation),
			})
		}
	}
	return operations, reader.err
}
