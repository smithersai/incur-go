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
	"strings"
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

// GenerateCommands converts an OpenAPI 3 document to incur command definitions.
//
// spec is anything that marshals to an OpenAPI document: the result of
// LoadOpenAPI or ParseOpenAPI, a json.RawMessage, or a document type from
// another library such as *openapi3.T from kin-openapi. References to other
// files that spec has not resolved itself are read relative to the working
// directory, or to the document if spec comes from LoadOpenAPI.
func GenerateCommands(spec json.Marshaler, handler http.Handler, opts OpenAPIOptions) (map[string]*CommandDef, error) {
	operations, err := readOpenAPIOperations(spec)
	if err != nil {
		return nil, err
	}
	commands := map[string]*CommandDef{}
	for _, op := range operations {
		name := op.id
		if name == "" {
			name = fallbackOperationName(op.method, op.path)
		}
		if opts.Prefix != "" {
			name = opts.Prefix + " " + name
		}
		args, options := schemasFromOperation(op)
		layout := requestLayoutFromOperation(op)
		commands[name] = &CommandDef{
			Name:          name,
			Description:   firstNonEmpty(op.summary, op.detail),
			ArgsSchema:    args,
			OptionsSchema: options,
			Handler: func(ctx *CommandContext) (any, error) {
				return callOpenAPIHandler(handler, op.method, op.path, ctx, opts, layout)
			},
		}
	}
	return commands, nil
}

func schemasFromOperation(op openAPIOperation) (*JSONSchema, *JSONSchema) {
	args := &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{}, Required: []string{}, XOrder: []string{}}
	options := &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{}, Required: []string{}}
	for _, param := range op.parameters {
		if param.description != "" {
			param.schema.Description = param.description
		}
		if param.in == "path" {
			args.Properties[param.name] = param.schema
			args.Required = append(args.Required, param.name)
			args.XOrder = append(args.XOrder, param.name)
			continue
		}
		options.Properties[param.name] = param.schema
		if param.required {
			options.Required = append(options.Required, param.name)
		}
	}
	if op.body != nil {
		for key, field := range op.body.Properties {
			options.Properties[key] = field
		}
		options.Required = append(options.Required, op.body.Required...)
	}
	if len(args.Properties) == 0 {
		args = nil
	}
	if len(options.Properties) == 0 {
		options = nil
	}
	return args, options
}

func requestLayoutFromOperation(op openAPIOperation) openAPIRequestLayout {
	layout := openAPIRequestLayout{
		Query:  map[string]struct{}{},
		Header: map[string]struct{}{},
		Body:   map[string]struct{}{},
	}
	for _, param := range op.parameters {
		switch param.in {
		case "query":
			layout.Query[param.name] = struct{}{}
		case "header":
			layout.Header[param.name] = struct{}{}
		}
	}
	if op.body != nil {
		for key := range op.body.Properties {
			layout.Body[key] = struct{}{}
		}
	}
	return layout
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
