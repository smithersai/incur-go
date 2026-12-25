package incur

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func generateOpenAPI(t *testing.T, spec json.Marshaler) map[string]*CommandDef {
	t.Helper()
	commands, err := GenerateCommands(spec, http.NotFoundHandler(), OpenAPIOptions{})
	if err != nil {
		t.Fatalf("GenerateCommands() error = %v", err)
	}
	return commands
}

func writeOpenAPIFiles(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := t.TempDir()
	for name, data := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// foreignSpec stands in for an OpenAPI document type from another library.
type foreignSpec struct{ document string }

func (s *foreignSpec) MarshalJSON() ([]byte, error) {
	if s == nil {
		return []byte("null"), nil
	}
	return []byte(s.document), nil
}

func TestGenerateCommandsAcceptsAnyMarshaler(t *testing.T) {
	document := `{"openapi":"3.0.0","paths":{"/a":{"get":{"operationId":"a","parameters":[{"name":"n","in":"query","required":true,"schema":{"type":"integer","default":5}}]}}}}`
	parsed := mustParseOpenAPI(t, document)
	want := generateOpenAPI(t, parsed)["a"].OptionsSchema
	if want.ResolveType("n") != "integer" || want.Properties["n"].Default != float64(5) || !reflect.DeepEqual(want.Required, []string{"n"}) {
		t.Fatalf("options schema = %#v", want)
	}
	for name, spec := range map[string]json.Marshaler{
		"raw JSON":     json.RawMessage(document),
		"foreign type": &foreignSpec{document: document},
	} {
		if got := generateOpenAPI(t, spec)["a"].OptionsSchema; !reflect.DeepEqual(got, want) {
			t.Fatalf("%s: options schema = %#v, want %#v", name, got, want)
		}
	}

	for name, spec := range map[string]json.Marshaler{
		"nil":               nil,
		"nil foreign":       (*foreignSpec)(nil),
		"nil parsed":        (*OpenAPISpec)(nil),
		"no paths":          json.RawMessage(`{"openapi":"3.0.0","components":{"schemas":{"A":{"$ref":"#/missing"}}}}`),
		"empty paths":       json.RawMessage(`{"paths":{}}`),
		"null path":         json.RawMessage(`{"paths":{"/a":null}}`),
		"extension in path": json.RawMessage(`{"paths":{"x-note":"text"}}`),
	} {
		if got := generateOpenAPI(t, spec); got == nil || len(got) != 0 {
			t.Fatalf("%s: commands = %#v, want empty", name, got)
		}
	}
}

// The struct types below have the shape of kin-openapi's document types.
type (
	structSpec struct {
		Paths      *structPaths      `json:"paths"`
		Components *structComponents `json:"components,omitempty"`
	}
	structPaths      struct{ items map[string]*structPathItem }
	structComponents struct {
		Schemas map[string]*structSchemaRef `json:"schemas,omitempty"`
	}
	structPathItem struct {
		Ref string           `json:"$ref,omitempty"`
		Get *structOperation `json:"get,omitempty"`
	}
	structOperation struct {
		OperationID string                         `json:"operationId,omitempty"`
		Parameters  []*structParameter             `json:"parameters,omitempty"`
		Responses   map[string]*structHeaderHolder `json:"responses,omitempty"`
	}
	structHeaderHolder struct {
		Headers map[string]*structHeader `json:"headers,omitempty"`
	}
	structHeader    struct{ structParameter }
	structParameter struct {
		Name   string           `json:"name,omitempty"`
		In     string           `json:"in,omitempty"`
		Schema *structSchemaRef `json:"schema,omitempty"`
	}
	structSchemaRef struct {
		Ref   string
		Value *structSchema
	}
	structSchema struct {
		Type                 *[]string                   `json:"type,omitempty"`
		Default              any                         `json:"default,omitempty"`
		Properties           map[string]*structSchemaRef `json:"properties,omitempty"`
		AdditionalProperties structAdditional            `json:"additionalProperties,omitempty"`
	}
	structAdditional struct {
		Has    *bool
		Schema *structSchemaRef
	}
)

func (p *structPaths) Map() map[string]*structPathItem { return p.items }

func (s *structSpec) MarshalJSON() ([]byte, error) { panic("resolved references would be lost") }

func TestGenerateCommandsFromStructDocument(t *testing.T) {
	document := func(schema *structSchemaRef) *structSpec {
		return &structSpec{
			Paths: &structPaths{items: map[string]*structPathItem{
				"/none": nil,
				"/a": {Ref: "elsewhere.yaml", Get: &structOperation{
					OperationID: "a",
					Parameters:  []*structParameter{{Name: "n", In: "query", Schema: schema}},
				}},
			}},
			Components: &structComponents{Schemas: map[string]*structSchemaRef{
				"Known": {Value: &structSchema{Type: &[]string{"boolean"}}},
			}},
		}
	}
	number := &structSchema{Type: &[]string{"integer"}, Default: 1000000}
	recursive := &structSchema{Type: &[]string{"object"}}
	recursive.Properties = map[string]*structSchemaRef{"self": {Ref: "#/components/schemas/Gone", Value: recursive}}

	for _, tc := range []struct {
		name   string
		schema *structSchemaRef
		want   *JSONSchema
	}{
		{"inline", &structSchemaRef{Value: number}, &JSONSchema{Type: "integer", Default: 1000000}},
		{"already resolved", &structSchemaRef{Ref: "out-of-reach.yaml#/Number", Value: number}, &JSONSchema{Type: "integer", Default: 1000000}},
		{"unresolved", &structSchemaRef{Ref: "#/components/schemas/Known"}, &JSONSchema{Type: "boolean"}},
		{"recursive", &structSchemaRef{Value: recursive}, &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{"self": {Type: "object"}}}},
	} {
		got := generateOpenAPI(t, document(tc.schema))["a"].OptionsSchema.Properties["n"]
		if got.Default != tc.want.Default || mustJSON(t, got) != mustJSON(t, tc.want) {
			t.Fatalf("%s: schema = %s, want %s", tc.name, mustJSON(t, got), mustJSON(t, tc.want))
		}
	}

	dangling := &structSchemaRef{Ref: "#/components/schemas/Gone"}
	inHeader := document(nil)
	inHeader.Paths.items["/a"].Get.Responses = map[string]*structHeaderHolder{
		"200": {Headers: map[string]*structHeader{"X-Next": {structParameter{Schema: dangling}}}},
	}
	for name, spec := range map[string]*structSpec{
		"dangling":                        document(dangling),
		"dangling in additional property": document(&structSchemaRef{Value: &structSchema{AdditionalProperties: structAdditional{Schema: dangling}}}),
		"dangling in header":              inHeader,
		"empty reference":                 document(&structSchemaRef{}),
	} {
		if commands, err := GenerateCommands(spec, nil, OpenAPIOptions{}); err == nil {
			t.Fatalf("%s: GenerateCommands() = %#v, want error", name, commands)
		}
	}
}

func TestOpenAPISchemaConversion(t *testing.T) {
	spec := mustParseOpenAPI(t, `
openapi: 3.0.0
paths:
  /things/{thing-id}:
    parameters:
      - {name: thing-id, in: path, required: true, schema: {type: string}}
    post:
      description: used without a summary
      parameters:
        - {name: X-Trace, in: header, schema: {type: string}}
        - {name: since, in: query, schema: {type: string, format: date, default: 2024-01-02}}
        - {name: kind, in: query, schema: {type: [string, "null"], enum: [a, 1, true], deprecated: true}}
        - {name: bare, in: query}
      requestBody:
        content:
          application/*:
            schema:
              required: [tags]
              properties:
                tags: {type: array, items: {type: string}}
                200: {type: [integer]}
          "*/*": {schema: {properties: {ignored: {type: string}}}}
      responses:
        200: {description: ok}
`)
	command := generateOpenAPI(t, spec)["post things thing-id"]
	if command == nil || command.Description != "used without a summary" {
		t.Fatalf("command = %#v", command)
	}
	wantArgs := &JSONSchema{
		Type:       "object",
		Properties: map[string]*JSONSchema{"thing-id": {Type: "string", Enum: []any{}, Required: []string{}}},
		Required:   []string{"thing-id"},
		XOrder:     []string{"thing-id"},
	}
	if !reflect.DeepEqual(command.ArgsSchema, wantArgs) {
		t.Fatalf("args = %#v", command.ArgsSchema)
	}
	wantOptions := &JSONSchema{
		Type: "object",
		Properties: map[string]*JSONSchema{
			"X-Trace": {Type: "string", Enum: []any{}, Required: []string{}},
			"since":   {Type: "string", Enum: []any{}, Required: []string{}, Format: "date", Default: "2024-01-02"},
			"kind":    {Type: []string{"string", "null"}, Enum: []any{"a", float64(1), true}, Required: []string{}, Deprecated: true},
			"bare":    {},
			"tags":    {Type: "array", Enum: []any{}, Required: []string{}, Items: &JSONSchema{Type: "string", Enum: []any{}, Required: []string{}}},
			"200":     {Type: "integer", Enum: []any{}, Required: []string{}},
		},
		Required: []string{"tags"},
	}
	if !reflect.DeepEqual(command.OptionsSchema, wantOptions) {
		t.Fatalf("options = %s", mustJSON(t, command.OptionsSchema))
	}
}

func TestParseOpenAPIYAML(t *testing.T) {
	yamlSpec := mustParseOpenAPI(t, `
x-common: &common {description: shared, deprecated: true}
components:
paths:
  /unused:
  /a:
    get:
    post:
      operationId: a
      parameters:
        - {name: day, in: query, schema: {<<: *common, type: string, default: 2024-01-02, enum: [2024-01-02T10:00:00Z, yes, 0x10, 1000000, .5, ~]}}
      requestBody: {content: {application/json: }}
      responses: {200: {description: ok}, default: {description: other}}
`)
	jsonSpec := mustParseOpenAPI(t, `{"paths":{"/a":{"post":{"operationId":"a","parameters":[{"name":"day","in":"query","schema":{
		"description":"shared","deprecated":true,"type":"string","default":"2024-01-02",
		"enum":["2024-01-02T10:00:00Z","yes",16,1000000,0.5,null]}}]}}}}`)
	got, want := generateOpenAPI(t, yamlSpec)["a"].OptionsSchema, generateOpenAPI(t, jsonSpec)["a"].OptionsSchema
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("options from YAML = %s, want %s", mustJSON(t, got), mustJSON(t, want))
	}
}

func TestOpenAPIInternalReferences(t *testing.T) {
	commands := generateOpenAPI(t, mustParseOpenAPI(t, `
openapi: 3.0.0
paths:
  /users/{id}:
    get:
      operationId: getUser
      parameters:
        - $ref: "#/components/parameters/Id"
        - $ref: "#/components/parameters/Alias"
  /reuse:
    post:
      operationId: reuse
      parameters:
        - $ref: "#/paths/~1users~1%7Bid%7D/get/parameters/1"
      requestBody:
        content:
          application/json:
            schema:
              example: {$ref: "#/not/a/reference"}
              properties:
                city: {$ref: "#/components/schemas/UserAlias/properties/address/properties/city"}
  /alias:
    $ref: "#/paths/~1users~1{id}"
  /own:
    $ref: "#/paths/~1reuse"
    get: {operationId: own}
components:
  parameters:
    Id: {name: id, in: path, required: true, schema: {$ref: "#/components/schemas/Id"}}
    Alias: {$ref: "#/components/parameters/Verbose"}
    Verbose: {name: verbose, in: query, schema: {type: boolean}}
  schemas:
    Id: {type: integer}
    UserAlias: {$ref: "#/components/schemas/User"}
    User: {properties: {address: {$ref: "#/components/schemas/Address"}}}
    Address: {properties: {city: {type: string, description: City name}}}
    Loop: {$ref: "#/components/schemas/Loop"}
`))
	if got := commands["getUser"].ArgsSchema.ResolveType("id"); got != "integer" {
		t.Fatalf("id type = %q", got)
	}
	reuse := commands["reuse"].OptionsSchema
	if !reuse.IsBooleanField("verbose") || reuse.Properties["city"].Description != "City name" {
		t.Fatalf("reuse options = %s", mustJSON(t, reuse))
	}
	if len(commands) != 3 || commands["own"] == nil {
		t.Fatalf("commands = %#v, want getUser, reuse and own", commands)
	}
}

func TestOpenAPIReferenceErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		spec string
		want string
	}{
		{"dangling in unused response", `{"paths":{"/a":{"get":{"responses":{"200":{"$ref":"#/components/responses/Gone"}}}}}}`, `"#/components/responses/Gone": "components" not found`},
		{"dangling in unused component", `{"paths":{},"components":{"schemas":{"A":{"allOf":[{"$ref":"#/components/schemas/B"}]}}}}`, `"B" not found`},
		{"wrong kind of component", `{"paths":{"/a":{"get":{"parameters":[{"$ref":"#/components/schemas/A"}]}}},"components":{"schemas":{"A":{}}}}`, "expected a reference to parameters"},
		{"bad list index", `{"paths":{"/a":{"parameters":[{"$ref":"#/paths/~1a/parameters/7"}]}}}`, `"7" not found`},
		{"bad fragment", `{"paths":{"/a":{"parameters":[{"$ref":"#Id"}]}}}`, "fragment must start with"},
		{"null schema property", `{"paths":{"/a":{"parameters":[{"schema":{"properties":{"b":null}}}]}}}`, "value must be an object"},
		{"schema and content", `{"paths":{"/a":{"parameters":[{"name":"p","schema":{},"content":{}}]}}}`, "cannot have both schema and content"},
		{"parameters not a list", `{"paths":{"/a":{"get":{"parameters":{}}}}}`, "parameters must be a list"},
		{"paths not an object", `{"paths":[]}`, "paths must be an object"},
		{"mistyped description", `{"paths":{"/a":{"get":{"summary":7}}}}`, "summary has unexpected type float64, want string"},
		{"mistyped required", `{"paths":{"/a":{"get":{"parameters":[{"name":"p","in":"query","schema":{"required":[1]}}]}}}}`, "required must contain only strings"},
		{"missing file", `{"paths":{"/a":{"$ref":"no-such-file.yaml"}}}`, "use LoadOpenAPI"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			commands, err := GenerateCommands(json.RawMessage(tc.spec), nil, OpenAPIOptions{})
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("GenerateCommands() = %v, %v, want error containing %q", commands, err, tc.want)
			}
		})
	}

	for name, document := range map[string]string{
		"empty":        "",
		"list":         "[]",
		"broken YAML":  "paths: [",
		"infinity":     "paths: {}\nx-limit: .inf",
		"repeated key": "paths: {}\npaths: {}",
	} {
		if spec, err := ParseOpenAPI([]byte(document)); err == nil {
			t.Fatalf("%s: ParseOpenAPI() = %#v, want error", name, spec)
		}
	}
}

func TestOpenAPIRecursiveSchemas(t *testing.T) {
	commands := generateOpenAPI(t, mustParseOpenAPI(t, `
openapi: 3.0.0
paths:
  /nodes:
    post:
      operationId: createNode
      requestBody:
        content:
          application/json: {schema: {$ref: "#/components/schemas/Node"}}
components:
  schemas:
    Node:
      type: object
      description: A node
      properties:
        name: {type: string}
        children: {type: array, items: {$ref: "#/components/schemas/Node"}}
`))
	children := commands["createNode"].OptionsSchema.Properties["children"]
	nested := children.Items
	if children.Type != "array" || nested == nil || nested.Type != "object" || nested.Description != "A node" || nested.Properties != nil {
		t.Fatalf("children = %s", mustJSON(t, children))
	}

	// Every schema refers to every other one, so expanding each path through
	// them would never finish.
	schemas := map[string]any{}
	names := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I", "J", "K", "L", "M", "N", "O", "P"}
	for _, name := range names {
		properties := map[string]any{}
		for _, other := range names {
			properties[other] = map[string]any{"$ref": "#/components/schemas/" + other}
		}
		schemas[name] = map[string]any{"type": "object", "properties": properties}
	}
	document, err := json.Marshal(map[string]any{
		"paths": map[string]any{"/a": map[string]any{"post": map[string]any{
			"operationId": "dense",
			"requestBody": map[string]any{"content": map[string]any{"application/json": map[string]any{
				"schema": map[string]any{"$ref": "#/components/schemas/A"},
			}}},
		}}},
		"components": map[string]any{"schemas": schemas},
	})
	if err != nil {
		t.Fatal(err)
	}
	dense := generateOpenAPI(t, json.RawMessage(document))["dense"].OptionsSchema
	if len(dense.Properties) != len(names) || dense.ResolveType("P") != "object" {
		t.Fatalf("dense options = %d properties", len(dense.Properties))
	}
}

func TestLoadOpenAPIResolvesOtherFiles(t *testing.T) {
	files := map[string]string{
		"spec/openapi.yaml": `
paths:
  /users:
    $ref: paths/users.yaml
components:
  parameters:
    Limit: {name: limit, in: query, schema: {type: integer}}
`,
		"spec/paths/users.yaml": `
post:
  operationId: createUser
  parameters:
    - $ref: "../openapi.yaml#/components/parameters/Limit"
  requestBody:
    content:
      application/json:
        schema: {$ref: "../../shared/user schema.json#/User"}
`,
		"shared/user schema.json": `{"User":{"properties":{"name":{"$ref":"#/Name"}}},"Name":{"type":"string","description":"Full name"}}`,
	}
	assertCreateUser := func(t *testing.T, spec *OpenAPISpec, err error) {
		t.Helper()
		if err != nil {
			t.Fatalf("LoadOpenAPI() error = %v", err)
		}
		options := generateOpenAPI(t, spec)["createUser"].OptionsSchema
		if options.ResolveType("limit") != "integer" || options.Properties["name"].Description != "Full name" {
			t.Fatalf("options = %s", mustJSON(t, options))
		}
	}

	dir := writeOpenAPIFiles(t, files)
	t.Run("absolute path", func(t *testing.T) {
		spec, err := LoadOpenAPI(filepath.Join(dir, "spec", "openapi.yaml"))
		assertCreateUser(t, spec, err)
	})
	t.Run("relative path", func(t *testing.T) {
		t.Chdir(filepath.Join(dir, "shared"))
		spec, err := LoadOpenAPI(filepath.Join("..", "spec", "openapi.yaml"))
		assertCreateUser(t, spec, err)
	})
	t.Run("URL", func(t *testing.T) {
		server := httptest.NewServer(http.FileServer(http.Dir(dir)))
		defer server.Close()
		spec, err := LoadOpenAPI(server.URL + "/spec/openapi.yaml")
		assertCreateUser(t, spec, err)

		if _, err := LoadOpenAPI(server.URL + "/spec/gone.yaml"); err == nil || !strings.Contains(err.Error(), "404") {
			t.Fatalf("LoadOpenAPI() error = %v, want 404", err)
		}
	})
	t.Run("other documents resolve from the working directory", func(t *testing.T) {
		t.Chdir(filepath.Join(dir, "spec"))
		options := generateOpenAPI(t, json.RawMessage(`{"paths":{"/users":{"$ref":"paths/users.yaml"}}}`))["createUser"].OptionsSchema
		if options.ResolveType("limit") != "integer" {
			t.Fatalf("options = %s", mustJSON(t, options))
		}
	})
	t.Run("missing", func(t *testing.T) {
		if _, err := LoadOpenAPI(filepath.Join(dir, "gone.yaml")); !os.IsNotExist(err) {
			t.Fatalf("LoadOpenAPI() error = %v, want not exist", err)
		}
	})
}
