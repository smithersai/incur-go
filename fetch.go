// fetch.go implements the HTTP/Fetch handler for serving commands over HTTP.
package incur

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"time"
)

// FetchInput is a curl-style request description.
type FetchInput struct {
	// Path is the URL path or full URL.
	Path string
	// Method is the HTTP method.
	Method string
	// Headers are request headers.
	Headers map[string]string
	// Body is the request body.
	Body string
	// Query is query string data.
	Query map[string]string

	bodySet bool
}

// FetchOutput is a parsed HTTP response.
type FetchOutput struct {
	// Data is the parsed response body.
	Data any
	// Headers are response headers.
	Headers map[string]string
	// OK reports 2xx status.
	OK bool
	// Status is the HTTP status code.
	Status int
}

// ParseArgv parses curl-style fetch argv.
func ParseArgv(argv []string) (*FetchInput, error) {
	input := &FetchInput{Headers: map[string]string{}, Query: map[string]string{}}
	segments := []string{}
	for i := 0; i < len(argv); i++ {
		token := argv[i]
		switch token {
		case "--method", "-X":
			if i+1 >= len(argv) {
				return nil, fmt.Errorf("missing value for %s", token)
			}
			input.Method = strings.ToUpper(argv[i+1])
			i++
		case "--header", "-H":
			if i+1 >= len(argv) {
				return nil, fmt.Errorf("missing value for %s", token)
			}
			key, value, ok := strings.Cut(argv[i+1], ":")
			if ok {
				input.Headers[strings.TrimSpace(key)] = strings.TrimSpace(value)
			}
			i++
		case "--body", "--data", "-d":
			if i+1 >= len(argv) {
				return nil, fmt.Errorf("missing value for %s", token)
			}
			input.Body = argv[i+1]
			input.bodySet = true
			i++
		case "--query":
			if i+1 >= len(argv) {
				return nil, fmt.Errorf("missing value for %s", token)
			}
			key, value, ok := strings.Cut(argv[i+1], "=")
			if ok {
				input.Query[key] = value
			}
			i++
		default:
			if strings.HasPrefix(token, "--") {
				raw := strings.TrimPrefix(token, "--")
				if key, value, ok := strings.Cut(raw, "="); ok {
					input.Query[key] = value
					continue
				}
				if i+1 >= len(argv) {
					return nil, fmt.Errorf("missing value for %s", token)
				}
				input.Query[raw] = argv[i+1]
				i++
				continue
			}
			if strings.HasPrefix(token, "-") && len(token) == 2 {
				continue
			}
			segments = append(segments, token)
		}
	}
	if len(segments) == 0 {
		input.Path = "/"
	} else {
		input.Path = "/" + strings.Join(segments, "/")
	}
	if input.Method == "" {
		input.Method = http.MethodGet
		if input.bodySet {
			input.Method = http.MethodPost
		}
	}
	return input, nil
}

// BuildRequest builds an http.Request from FetchInput.
func BuildRequest(input *FetchInput) (*http.Request, error) {
	if input == nil {
		input = &FetchInput{}
	}
	method := input.Method
	if method == "" {
		method = http.MethodGet
	}
	rawURL := input.Path
	if rawURL == "" {
		rawURL = "/"
	}
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "http://localhost" + "/" + strings.TrimLeft(rawURL, "/")
	}
	u, err := url.Parse(rawURL)
	if err != nil {
		return nil, err
	}
	q := u.Query()
	for key, value := range input.Query {
		q.Set(key, value)
	}
	u.RawQuery = q.Encode()
	req, err := http.NewRequest(method, u.String(), strings.NewReader(input.Body))
	if err != nil {
		return nil, err
	}
	for key, value := range input.Headers {
		req.Header.Set(key, value)
	}
	if input.bodySet && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

func runFetchCommand(cmd *CommandDef, ctx *CommandContext) (any, error) {
	input, err := ParseArgv(ctx.Argv)
	if err != nil {
		return nil, err
	}
	if cmd.FetchBasePath != "" && !strings.HasPrefix(input.Path, "http://") && !strings.HasPrefix(input.Path, "https://") {
		input.Path = "/" + strings.Trim(strings.TrimRight(cmd.FetchBasePath, "/")+"/"+strings.TrimLeft(input.Path, "/"), "/")
	}
	req, err := BuildRequest(input)
	if err != nil {
		return nil, err
	}
	resp, err := callFetchCommandHandler(cmd.FetchHandler, req)
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, fmt.Errorf("fetch handler returned nil response")
	}
	if IsStreamingResponse(resp) && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		stream, err := ParseStreamingResponse(resp)
		if err != nil {
			return nil, err
		}
		return &Result{OK: true, Stream: stream}, nil
	}
	output, err := ParseResponse(resp)
	if err != nil {
		return nil, err
	}
	if output != nil && !output.OK {
		return ctx.Error(ErrorOpts{
			Code:    fmt.Sprintf("HTTP_%d", output.Status),
			Message: fetchErrorMessage(output),
		}), nil
	}
	if output == nil {
		return nil, nil
	}
	return output.Data, nil
}

func callFetchCommandHandler(handler any, req *http.Request) (*http.Response, error) {
	switch h := handler.(type) {
	case http.Handler:
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec.Result(), nil
	case func(http.ResponseWriter, *http.Request):
		rec := httptest.NewRecorder()
		h(rec, req)
		return rec.Result(), nil
	case func(*http.Request) (*http.Response, error):
		return h(req)
	case func(*http.Request) *http.Response:
		return h(req), nil
	default:
		return nil, fmt.Errorf("unsupported fetch handler %T", handler)
	}
}

func fetchErrorMessage(output *FetchOutput) string {
	if output == nil {
		return "HTTP request failed"
	}
	if m, ok := output.Data.(map[string]any); ok {
		for _, key := range []string{"message", "error"} {
			if value, ok := m[key].(string); ok && value != "" {
				return value
			}
		}
	}
	if text, ok := output.Data.(string); ok && strings.TrimSpace(text) != "" {
		return text
	}
	return fmt.Sprintf("HTTP %d", output.Status)
}

func fetchOptionsSchema() *JSONSchema {
	return &JSONSchema{
		Type:   "object",
		XOrder: []string{"method", "header", "body", "data"},
		Properties: map[string]*JSONSchema{
			"method": {Type: "string", Description: "HTTP method"},
			"header": {Type: "string", Description: "Request header in 'Name: value' form"},
			"body":   {Type: "string", Description: "Request body"},
			"data":   {Type: "string", Description: "Request body"},
		},
	}
}

func fetchOptionAliases() map[string]string {
	return map[string]string{
		"method": "X",
		"header": "H",
		"data":   "d",
	}
}

// ParseResponse parses an HTTP response body as JSON when possible.
func ParseResponse(resp *http.Response) (*FetchOutput, error) {
	if resp == nil {
		return nil, nil
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var body any
	if len(bytes.TrimSpace(data)) > 0 {
		if json.Unmarshal(data, &body) != nil {
			body = string(data)
		}
	}
	headers := map[string]string{}
	for key, values := range resp.Header {
		headers[key] = strings.Join(values, ", ")
	}
	return &FetchOutput{Data: body, Headers: headers, OK: resp.StatusCode >= 200 && resp.StatusCode < 300, Status: resp.StatusCode}, nil
}

// IsStreamingResponse reports whether a response is newline-delimited JSON.
func IsStreamingResponse(resp *http.Response) bool {
	if resp == nil {
		return false
	}
	ct := resp.Header.Get("Content-Type")
	return strings.Contains(ct, "application/x-ndjson") || strings.Contains(ct, "application/jsonl")
}

// ParseStreamingResponse parses an NDJSON response into a channel.
// If scanning fails, the last item is the error, following the command stream contract.
func ParseStreamingResponse(resp *http.Response) (<-chan any, error) {
	out := make(chan any)
	if resp == nil {
		close(out)
		return out, nil
	}
	go func() {
		defer close(out)
		defer resp.Body.Close()
		scanner := bufio.NewScanner(resp.Body)
		for scanner.Scan() {
			line := bytes.TrimSpace(scanner.Bytes())
			if len(line) == 0 {
				continue
			}
			var value any
			if json.Unmarshal(line, &value) == nil {
				out <- value
			} else {
				out <- string(line)
			}
		}
		if err := scanner.Err(); err != nil {
			out <- err
		}
	}()
	return out, nil
}

// Handler returns an HTTP handler for the command tree.
func (c *Cli) Handler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if c.handleWellKnownSkills(w, r) {
			return
		}
		if isMCPHTTPRequest(r) {
			c.handleMCPHTTP(w, r)
			return
		}
		start := time.Now()
		path := strings.Trim(r.URL.Path, "/")
		tokens := []string{}
		if path != "" {
			tokens = strings.Split(path, "/")
		}
		resolved := c.resolve(tokens)
		if resolved.entry == nil || resolved.entry.Def == nil {
			command := "/"
			message := "No root command defined."
			if resolved.errorToken != "" {
				command = resolved.errorToken
				parent := c.name
				if len(resolved.path) > 0 {
					parent += " " + strings.Join(resolved.path, " ")
				}
				message = fmt.Sprintf("'%s' is not a command for '%s'.", resolved.errorToken, parent)
				if resolved.group != nil {
					if suggestion := suggestCommand(resolved.errorToken, canonicalCommandNames(resolved.group.commands)); suggestion != "" {
						message += fmt.Sprintf(" Did you mean '%s'?", suggestion)
					}
				}
			}
			result := &Result{OK: false, Error: &CommandError{Code: "COMMAND_NOT_FOUND", Message: message}}
			writeJSON(w, http.StatusNotFound, httpEnvelope(result, command, time.Since(start), c.name))
			return
		}

		command := c.httpCommandName(resolved)
		options, err := httpCommandOptions(r)
		if err != nil {
			writeJSON(w, http.StatusBadRequest, httpEnvelope(resultFromError(err), command, time.Since(start), c.name))
			return
		}
		result, err := Execute(resolved.entry.Def, ExecuteOptions{
			Mode:        ParseModeSplit,
			Args:        resolved.rest,
			Options:     options,
			EnvSchema:   c.envSchema,
			VarsSchema:  c.varsSchema,
			Middlewares: resolved.middlewares,
			Agent:       true,
			Command:     command,
			DisplayName: c.name,
			Name:        c.name,
			Version:     c.version,
			Format:      string(FormatJSON),
		})
		if err != nil {
			result = resultFromError(err)
		}
		if result != nil && result.Stream != nil {
			writeNDJSONStream(w, result, command)
			return
		}
		writeJSON(w, httpStatus(result), httpEnvelope(result, command, time.Since(start), c.name))
	})
}

func readRequestBody(r *http.Request) ([]byte, error) {
	if r.Body == nil {
		return nil, nil
	}
	return io.ReadAll(r.Body)
}

func httpCommandOptions(r *http.Request) (map[string]any, error) {
	options := map[string]any{}
	for key, values := range r.URL.Query() {
		if len(values) == 1 {
			options[key] = values[0]
		} else {
			items := make([]any, len(values))
			for i := range values {
				items[i] = values[i]
			}
			options[key] = items
		}
	}
	body, err := readRequestBody(r)
	if err != nil {
		return nil, NewParseError(ParseErrorOptions{Message: "Could not read request body.", Cause: err})
	}
	if len(bytes.TrimSpace(body)) == 0 {
		return options, nil
	}
	var parsed map[string]any
	if err := json.Unmarshal(body, &parsed); err != nil || parsed == nil {
		return nil, NewParseError(ParseErrorOptions{Message: "Request body must be a JSON object.", Cause: err})
	}
	for key, value := range parsed {
		options[key] = value
	}
	return options, nil
}

// Fetch runs the CLI HTTP handler against req and returns a response.
func (c *Cli) Fetch(req *http.Request) *http.Response {
	rec := httptest.NewRecorder()
	c.Handler().ServeHTTP(rec, req)
	return rec.Result()
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	data, _ := json.MarshalIndent(value, "", "  ")
	_, _ = w.Write(data)
}

func (c *Cli) handleWellKnownSkills(w http.ResponseWriter, r *http.Request) bool {
	path := strings.Trim(r.URL.Path, "/")
	segments := []string{}
	if path != "" {
		segments = strings.Split(path, "/")
	}
	if len(segments) < 2 || segments[0] != ".well-known" || segments[1] != "skills" {
		return false
	}
	if r.Method != http.MethodGet {
		http.NotFound(w, r)
		return true
	}

	files := c.wellKnownSkillFiles()
	if len(segments) == 3 && segments[2] == "index.json" {
		items := []map[string]any{}
		for _, file := range files {
			items = append(items, map[string]any{
				"name":        wellKnownSkillName(file),
				"description": file.Description,
				"files":       []string{"SKILL.md"},
			})
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "public, max-age=300")
		w.WriteHeader(http.StatusOK)
		data, _ := json.MarshalIndent(map[string]any{"skills": items}, "", "  ")
		_, _ = w.Write(data)
		return true
	}

	if len(segments) == 4 && segments[3] == "SKILL.md" {
		for _, file := range files {
			if wellKnownSkillName(file) != segments[2] {
				continue
			}
			w.Header().Set("Content-Type", "text/markdown")
			w.Header().Set("Cache-Control", "public, max-age=300")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(file.Content))
			return true
		}
	}

	http.NotFound(w, r)
	return true
}

func (c *Cli) wellKnownSkillFiles() []SkillFile {
	opts := c.syncOptionsForBuiltin(nil, nil)
	infos, groups := collectEntriesFromMap(c.commands, opts.RootCommand)
	if opts.Description != "" {
		groups[c.name] = opts.Description
	}
	return Split(c.name, infos, opts.Depth, groups)
}

func wellKnownSkillName(file SkillFile) string {
	if file.Dir != "" {
		return file.Dir
	}
	return file.Name
}

func (c *Cli) httpCommandName(resolved resolvedCommand) string {
	if len(resolved.path) == 0 && resolved.entry != nil && resolved.entry.Def == c.rootDef {
		return c.name
	}
	return strings.Join(resolved.path, " ")
}

func httpEnvelope(result *Result, command string, duration time.Duration, displayName string) map[string]any {
	envelope := map[string]any{
		"ok": result != nil && result.OK,
		"meta": map[string]any{
			"command":  command,
			"duration": formatDuration(duration),
		},
	}
	if result == nil {
		return envelope
	}
	meta := envelope["meta"].(map[string]any)
	if cta := formatCTA(result.CTA, displayName); cta != nil {
		meta["cta"] = cta
	}
	if result.OK {
		if result.Data != nil {
			envelope["data"] = result.Data
		}
		return envelope
	}
	if result.Error != nil {
		envelope["error"] = result.Error
	}
	if result.Data != nil {
		envelope["data"] = result.Data
	}
	return envelope
}

func httpStatus(result *Result) int {
	if result == nil || result.OK {
		return http.StatusOK
	}
	if result.Error == nil {
		return http.StatusInternalServerError
	}
	switch result.Error.Code {
	case "COMMAND_NOT_FOUND":
		return http.StatusNotFound
	case "VALIDATION_ERROR", "PARSE_ERROR":
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}

func writeNDJSONStream(w http.ResponseWriter, result *Result, command string) {
	w.Header().Set("Content-Type", "application/x-ndjson")
	w.WriteHeader(http.StatusOK)
	enc := json.NewEncoder(w)
	for item := range result.Stream {
		if streamResult, ok := streamResultItem(item); ok {
			mergeStreamResult(result, streamResult)
			if streamResult.OK {
				continue
			}
			errorBody := map[string]any{
				"type":  "error",
				"ok":    false,
				"error": streamResult.Error,
			}
			_ = enc.Encode(errorBody)
			return
		}
		_ = enc.Encode(map[string]any{"type": "chunk", "data": item})
	}
	_ = enc.Encode(map[string]any{"type": "done", "ok": true, "meta": map[string]any{"command": command}})
}

func isMCPHTTPRequest(r *http.Request) bool {
	if r == nil {
		return false
	}
	if strings.Trim(r.URL.Path, "/") == "mcp" {
		return true
	}
	return strings.Contains(strings.ToLower(r.Header.Get("Accept")), "text/event-stream") &&
		strings.Contains(strings.ToLower(r.Header.Get("Content-Type")), "application/json")
}

func (c *Cli) handleMCPHTTP(w http.ResponseWriter, r *http.Request) {
	data, err := readRequestBody(r)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, rpcErrorResponse(nil, -32700, "parse error"))
		return
	}
	req, invalid := decodeRPCRequest(data)
	if invalid != nil {
		writeJSON(w, http.StatusBadRequest, invalid)
		return
	}
	server := mcpServer{name: c.name, version: c.version, cli: c}
	resp := server.dispatch(req, nil)
	if resp == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	if req.Method == "initialize" {
		w.Header().Set("mcp-session-id", "incur-session")
	}
	writeJSON(w, http.StatusOK, resp)
}
