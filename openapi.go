// openapi.go implements automatic command generation from OpenAPI specifications.
package incur

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sort"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
)

// OpenAPIOptions configures command generation.
type OpenAPIOptions struct {
	// Prefix is prepended to generated command names.
	Prefix string
	// BasePath is prepended to generated request paths.
	BasePath string
	// BaseURL is used when generated handlers create outbound requests.
	BaseURL string
}

type openAPIRequestLayout struct {
	Query  map[string]struct{}
	Header map[string]struct{}
	Body   map[string]struct{}
}

// GenerateCommands converts an OpenAPI spec to incur command definitions.
func GenerateCommands(spec *openapi3.T, handler http.Handler, opts OpenAPIOptions) (map[string]*CommandDef, error) {
	if spec == nil || spec.Paths == nil {
		return map[string]*CommandDef{}, nil
	}
	loader := openapi3.NewLoader()
	loader.IsExternalRefsAllowed = true
	if err := loader.ResolveRefsIn(spec, nil); err != nil {
		return nil, err
	}
	commands := map[string]*CommandDef{}
	for path, item := range spec.Paths.Map() {
		ops := map[string]*openapi3.Operation{
			http.MethodGet:     item.Get,
			http.MethodPost:    item.Post,
			http.MethodPut:     item.Put,
			http.MethodPatch:   item.Patch,
			http.MethodDelete:  item.Delete,
			http.MethodHead:    item.Head,
			http.MethodOptions: item.Options,
		}
		methods := make([]string, 0, len(ops))
		for method, op := range ops {
			if op != nil {
				methods = append(methods, method)
			}
		}
		sort.Strings(methods)
		for _, method := range methods {
			op := ops[method]
			name := op.OperationID
			if name == "" {
				name = fallbackOperationName(method, path)
			}
			if opts.Prefix != "" {
				name = opts.Prefix + " " + name
			}
			args, options := schemasFromOperation(path, item, op)
			operationPath := path
			operationMethod := method
			layout := requestLayoutFromOperation(item, op)
			commands[name] = &CommandDef{
				Name:          name,
				Description:   firstNonEmpty(op.Summary, op.Description),
				ArgsSchema:    args,
				OptionsSchema: options,
				Handler: func(ctx *CommandContext) (any, error) {
					return callOpenAPIHandler(handler, operationMethod, operationPath, ctx, opts, layout)
				},
			}
		}
	}
	return commands, nil
}

func schemasFromOperation(path string, item *openapi3.PathItem, op *openapi3.Operation) (*JSONSchema, *JSONSchema) {
	args := &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{}, Required: []string{}, XOrder: []string{}}
	options := &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{}, Required: []string{}}
	addParam := func(param *openapi3.Parameter) {
		if param == nil {
			return
		}
		schema := fromOpenAPISchemaRef(param.Schema)
		if param.Description != "" {
			schema.Description = param.Description
		}
		if param.In == "path" {
			args.Properties[param.Name] = schema
			args.Required = append(args.Required, param.Name)
			args.XOrder = append(args.XOrder, param.Name)
			return
		}
		options.Properties[param.Name] = schema
		if param.Required {
			options.Required = append(options.Required, param.Name)
		}
	}
	for _, ref := range item.Parameters {
		if ref != nil {
			addParam(ref.Value)
		}
	}
	for _, ref := range op.Parameters {
		if ref != nil {
			addParam(ref.Value)
		}
	}
	if op.RequestBody != nil && op.RequestBody.Value != nil {
		if media := op.RequestBody.Value.Content.Get("application/json"); media != nil {
			bodySchema := fromOpenAPISchemaRef(media.Schema)
			for key, field := range bodySchema.Properties {
				options.Properties[key] = field
			}
			options.Required = append(options.Required, bodySchema.Required...)
		}
	}
	if len(args.Properties) == 0 {
		args = nil
	}
	if len(options.Properties) == 0 {
		options = nil
	}
	return args, options
}

func requestLayoutFromOperation(item *openapi3.PathItem, op *openapi3.Operation) openAPIRequestLayout {
	layout := openAPIRequestLayout{
		Query:  map[string]struct{}{},
		Header: map[string]struct{}{},
		Body:   map[string]struct{}{},
	}
	addParam := func(param *openapi3.Parameter) {
		if param == nil {
			return
		}
		switch param.In {
		case "query":
			layout.Query[param.Name] = struct{}{}
		case "header":
			layout.Header[param.Name] = struct{}{}
		}
	}
	for _, ref := range item.Parameters {
		if ref != nil {
			addParam(ref.Value)
		}
	}
	for _, ref := range op.Parameters {
		if ref != nil {
			addParam(ref.Value)
		}
	}
	if op.RequestBody != nil && op.RequestBody.Value != nil {
		if media := op.RequestBody.Value.Content.Get("application/json"); media != nil {
			bodySchema := fromOpenAPISchemaRef(media.Schema)
			for key := range bodySchema.Properties {
				layout.Body[key] = struct{}{}
			}
		}
	}
	return layout
}

func fromOpenAPISchemaRef(ref *openapi3.SchemaRef) *JSONSchema {
	if ref == nil || ref.Value == nil {
		return &JSONSchema{}
	}
	s := ref.Value
	out := &JSONSchema{
		Type:        openAPIType(s.Type),
		Description: s.Description,
		Default:     s.Default,
		Enum:        make([]any, len(s.Enum)),
		Properties:  map[string]*JSONSchema{},
		Required:    append([]string{}, s.Required...),
		Format:      s.Format,
		Deprecated:  s.Deprecated,
	}
	copy(out.Enum, s.Enum)
	if s.Items != nil {
		out.Items = fromOpenAPISchemaRef(s.Items)
	}
	for key, child := range s.Properties {
		out.Properties[key] = fromOpenAPISchemaRef(child)
	}
	if len(out.Properties) == 0 {
		out.Properties = nil
	}
	return out
}

func openAPIType(types *openapi3.Types) any {
	if types == nil {
		return nil
	}
	values := types.Slice()
	if len(values) == 0 {
		return nil
	}
	if len(values) == 1 {
		return values[0]
	}
	return values
}

func callOpenAPIHandler(handler http.Handler, method string, path string, ctx *CommandContext, opts OpenAPIOptions, layout openAPIRequestLayout) (any, error) {
	if handler == nil {
		return nil, fmt.Errorf("nil OpenAPI handler")
	}
	for key, value := range ctx.Args {
		path = strings.ReplaceAll(path, "{"+key+"}", url.PathEscape(fmt.Sprint(value)))
	}
	if opts.BasePath != "" {
		path = "/" + strings.Trim(strings.TrimRight(opts.BasePath, "/")+"/"+strings.TrimLeft(path, "/"), "/")
	}
	u := path
	if opts.BaseURL != "" {
		u = strings.TrimRight(opts.BaseURL, "/") + "/" + strings.TrimLeft(path, "/")
	}
	query := url.Values{}
	headers := http.Header{}
	body := map[string]any{}
	for key, value := range ctx.Options {
		if value == nil {
			continue
		}
		if _, ok := layout.Header[key]; ok {
			headers.Set(key, fmt.Sprint(value))
			continue
		}
		if _, ok := layout.Query[key]; ok {
			query.Set(key, fmt.Sprint(value))
			continue
		}
		if _, ok := layout.Body[key]; ok || len(layout.Body) == 0 {
			body[key] = value
		}
	}
	if len(query) > 0 {
		separator := "?"
		if strings.Contains(u, "?") {
			separator = "&"
		}
		u += separator + query.Encode()
	}
	if method == http.MethodGet || method == http.MethodDelete || method == http.MethodHead {
		req := httptest.NewRequest(method, u, nil)
		req.Header = headers
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return parseRecorder(rec)
	}
	data, _ := json.Marshal(body)
	req := httptest.NewRequest(method, u, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	for key, values := range headers {
		for _, value := range values {
			req.Header.Add(key, value)
		}
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return parseRecorder(rec)
}

func parseRecorder(rec *httptest.ResponseRecorder) (any, error) {
	resp := rec.Result()
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var value any
	if json.Unmarshal(data, &value) == nil {
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return value, nil
		}
		return nil, NewIncurError(IncurErrorOptions{
			Code:    fmt.Sprintf("HTTP_%d", resp.StatusCode),
			Message: openAPIErrorMessage(resp.StatusCode, value),
		})
	}
	text := string(data)
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return text, nil
	}
	return nil, NewIncurError(IncurErrorOptions{
		Code:    fmt.Sprintf("HTTP_%d", resp.StatusCode),
		Message: openAPIErrorMessage(resp.StatusCode, text),
	})
}

func openAPIErrorMessage(status int, value any) string {
	if m, ok := value.(map[string]any); ok {
		for _, key := range []string{"message", "error"} {
			if message, ok := m[key].(string); ok && strings.TrimSpace(message) != "" {
				return message
			}
		}
	}
	if text, ok := value.(string); ok && strings.TrimSpace(text) != "" {
		return text
	}
	return fmt.Sprintf("HTTP %d", status)
}

func fallbackOperationName(method string, path string) string {
	path = strings.Trim(path, "/")
	path = strings.NewReplacer("{", "", "}", "", "/", " ").Replace(path)
	if path == "" {
		return strings.ToLower(method)
	}
	return strings.ToLower(method) + " " + path
}
