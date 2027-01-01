package answers

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
)

// ToolName is added to the server's own tools.
const ToolName = "result_query"

// Options tunes the proxy. Budget bounds every reply the proxy authors, and is
// the size above which a command result is captured. A BPE token covers at
// least one byte, so Budget bytes is also at most Budget tokens for any
// byte-level tokenizer, with no tokenizer installed or downloaded.
type Options struct {
	Budget   int
	MaxStore int // bytes of source JSON kept across snapshots; oldest evicted first
}

const toolDescription = "Ask exact questions about a large result another tool returned as a handle. " +
	"Filters (ANDed), then groups/aggregates, then sorts, then pages. Sums are exact decimals. " +
	"Reads a frozen snapshot; it never re-runs the command. " +
	"Aggregate outputs are named like sum(amount) and can be sorted by that name. " +
	"If next_offset is not null, repeat with that offset to continue."

const toolSchema = `{"type":"object","required":["handle"],"properties":{` +
	`"handle":{"type":"string"},` +
	`"table":{"type":"string","description":"Needed only if the handle has several tables"},` +
	`"where":{"type":"array","items":{"type":"object","required":["column","op"],"properties":{"column":{"type":"string"},"op":{"enum":["eq","ne","lt","lte","gt","gte","contains","in","is_null","not_null"]},"value":{}}}},` +
	`"group_by":{"type":"array","items":{"type":"string"}},` +
	`"aggregates":{"type":"array","items":{"type":"object","required":["fn"],"properties":{"fn":{"enum":["count","sum","avg","min","max","count_distinct"]},"column":{"type":"string"}}}},` +
	`"select":{"type":"array","items":{"type":"string"}},` +
	`"sort":{"type":"array","items":{"type":"object","required":["column"],"properties":{"column":{"type":"string"},"desc":{"type":"boolean"}}}},` +
	`"limit":{"type":"integer"},"offset":{"type":"integer"},"max_bytes":{"type":"integer","description":"Override the reply size limit"}}}`

type message struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method,omitempty"`
	Params  json.RawMessage `json:"params,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   json.RawMessage `json:"error,omitempty"`
}

type content struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

type callResult struct {
	Content []content `json:"content"`
	IsError bool      `json:"isError,omitempty"`
}

type proxy struct {
	opts Options

	mu      sync.Mutex // guards everything below and serialises client writes
	client  io.Writer
	pending map[string]string // request id -> method
	offered bool              // the client has been told the tool exists
	snaps   map[string]*Snapshot
	order   []string
	stored  int
	next    int
}

// Proxy relays MCP stdio between a client and an unmodified server. It returns
// when the server closes its output.
func Proxy(clientIn io.Reader, clientOut io.Writer, serverIn io.WriteCloser, serverOut io.Reader, opts Options) error {
	if opts.Budget <= 0 {
		opts.Budget = 8192
	}
	if opts.MaxStore <= 0 {
		opts.MaxStore = 512 << 20
	}
	p := &proxy{opts: opts, client: clientOut, pending: map[string]string{}, snaps: map[string]*Snapshot{}}

	go func() {
		defer serverIn.Close()
		in := bufio.NewReader(clientIn)
		for {
			line, err := in.ReadBytes('\n')
			if len(bytes.TrimSpace(line)) > 0 && !p.fromClient(line) {
				if _, werr := serverIn.Write(line); werr != nil {
					return
				}
			}
			if err != nil {
				return
			}
		}
	}()

	out := bufio.NewReaderSize(serverOut, 1<<20)
	for {
		line, err := out.ReadBytes('\n')
		if len(bytes.TrimSpace(line)) > 0 {
			if werr := p.fromServer(line); werr != nil {
				return werr
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

// fromClient reports whether the proxy answered the request itself.
func (p *proxy) fromClient(line []byte) bool {
	var m message
	if json.Unmarshal(line, &m) != nil || len(m.ID) == 0 {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if m.Method == "tools/call" && p.offered {
		var call struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if json.Unmarshal(m.Params, &call) == nil && call.Name == ToolName {
			text, err := p.query(call.Arguments)
			res := callResult{Content: []content{{Type: "text", Text: string(text)}}}
			if err != nil {
				msg := err.Error()
				if len(msg) > p.opts.Budget {
					msg = msg[:p.opts.Budget]
				}
				res = callResult{Content: []content{{Type: "text", Text: msg}}, IsError: true}
			}
			_ = p.reply(m.ID, res)
			return true
		}
	}
	if m.Method == "tools/list" || m.Method == "tools/call" {
		p.pending[string(m.ID)] = m.Method
	}
	return false
}

func (p *proxy) query(raw json.RawMessage) ([]byte, error) {
	var q Query
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields() // a misspelt filter must not widen the answer
	if err := dec.Decode(&q); err != nil {
		return nil, fmt.Errorf("invalid query: %w", err)
	}
	s, ok := p.snaps[q.Handle]
	if !ok {
		return nil, fmt.Errorf("handle %q is unknown or was evicted; run the original command again", q.Handle)
	}
	t, err := s.table(q.Table)
	if err != nil {
		return nil, err
	}
	return t.Run(q, p.opts.Budget)
}

func (p *proxy) reply(id json.RawMessage, result any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(map[string]any{"jsonrpc": "2.0", "id": id, "result": result}); err != nil {
		return err
	}
	_, err := p.client.Write(buf.Bytes())
	return err
}

func (p *proxy) fromServer(line []byte) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if len(p.pending) > 0 {
		var m message
		if json.Unmarshal(line, &m) == nil && len(m.ID) > 0 && m.Method == "" {
			method := p.pending[string(m.ID)]
			delete(p.pending, string(m.ID))
			if len(m.Result) > 0 {
				if method == "tools/list" {
					if r, ok := p.offer(m.Result); ok {
						return p.reply(m.ID, r)
					}
				}
				if method == "tools/call" && p.offered && len(line) > p.opts.Budget {
					if r, ok := p.capture(m.Result); ok {
						return p.reply(m.ID, r)
					}
				}
			}
		}
	}
	_, err := p.client.Write(line) // byte-identical pass-through
	return err
}

// offer appends the query tool unless the server already uses its name.
func (p *proxy) offer(raw json.RawMessage) (json.RawMessage, bool) {
	var list map[string]json.RawMessage
	var tools []json.RawMessage
	if json.Unmarshal(raw, &list) != nil || json.Unmarshal(list["tools"], &tools) != nil || len(list["nextCursor"]) > 0 {
		return nil, false
	}
	for _, t := range tools {
		var named struct{ Name string }
		if json.Unmarshal(t, &named) != nil || named.Name == ToolName {
			p.offered = false
			return nil, false
		}
	}
	desc, _ := json.Marshal(toolDescription)
	tools = append(tools, json.RawMessage(fmt.Sprintf(`{"name":%q,"description":%s,"inputSchema":%s}`, ToolName, desc, toolSchema)))
	list["tools"], _ = json.Marshal(tools)
	out, err := json.Marshal(list)
	if err != nil {
		return nil, false
	}
	p.offered = true
	return out, true
}

// capture replaces a large successful JSON result with a summary. Anything it
// cannot represent faithfully is left alone.
func (p *proxy) capture(raw json.RawMessage) (*callResult, bool) {
	var fields map[string]json.RawMessage
	var r callResult
	if json.Unmarshal(raw, &fields) != nil || json.Unmarshal(raw, &r) != nil {
		return nil, false
	}
	for k := range fields {
		if k != "content" && k != "isError" {
			return nil, false
		}
	}
	if r.IsError || len(r.Content) != 1 || r.Content[0].Type != "text" || len(r.Content[0].Text) <= p.opts.Budget {
		return nil, false
	}
	s, err := Parse([]byte(r.Content[0].Text))
	if err != nil {
		return nil, false
	}
	handle := fmt.Sprintf("r%d", p.next+1)
	text, err := s.Summary(handle, ToolName, p.opts.Budget)
	if err != nil {
		return nil, false
	}
	p.next++
	p.snaps[handle] = s
	p.order = append(p.order, handle)
	p.stored += s.Bytes
	for p.stored > p.opts.MaxStore && len(p.order) > 1 {
		old := p.order[0]
		p.order = p.order[1:]
		p.stored -= p.snaps[old].Bytes
		delete(p.snaps, old)
	}
	return &callResult{Content: []content{{Type: "text", Text: string(text)}}}, true
}
