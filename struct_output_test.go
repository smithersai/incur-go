package incur

import (
	"bytes"
	"encoding/json"
	"math"
	"math/big"
	"reflect"
	"strings"
	"testing"
	"time"

	toon "github.com/toon-format/toon-go"
	"gopkg.in/yaml.v3"
)

type structOutputState string

type structOutputAudit struct {
	CreatedAt time.Time `json:"created_at"`
}

type structOutputRepo struct {
	structOutputAudit
	FullName string            `json:"full_name"`
	Token    string            `json:"-"`
	Note     string            `json:"note,omitempty"`
	State    structOutputState `json:"state"`
	ID       int64             `json:"id"`
}

type structOutputList struct {
	Total int                `json:"total"`
	Repos []structOutputRepo `json:"repos"`
}

func structOutputCli() *Cli {
	list := structOutputList{Total: 1, Repos: []structOutputRepo{{
		structOutputAudit: structOutputAudit{CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)},
		FullName:          "acme/app",
		Token:             "hidden-token",
		State:             "open",
		ID:                1<<53 + 1, // not representable as a float64
	}}}
	cli := New("test")
	cli.Command("repos", &CommandDef{Handler: func(*CommandContext) (any, error) { return list, nil }})
	cli.Command("watch", &CommandDef{StreamHandler: func(*CommandContext) (<-chan any, error) {
		items := make(chan any, 1)
		items <- list
		close(items)
		return items, nil
	}})
	return cli
}

func serveStructOutput(t *testing.T, argv ...string) string {
	t.Helper()
	var out bytes.Buffer
	if err := structOutputCli().ServeWithOptions(argv, ServeOptions{Stdout: &out}); err != nil {
		t.Fatalf("ServeWithOptions(%v) error = %v", argv, err)
	}
	return strings.TrimSpace(out.String())
}

func TestServe_StructOutputUsesJSONFieldsInEveryFormat(t *testing.T) {
	want := map[string]string{
		"toon": `total: 1
repos[1]{created_at,full_name,state,id}:
  "2026-01-02T03:04:05Z",acme/app,open,"9007199254740993"`,
		"yaml": `total: 1
repos:
    - created_at: "2026-01-02T03:04:05Z"
      full_name: acme/app
      state: open
      id: 9007199254740993`,
		"md": `## total

1

## repos

| created_at           | full_name | state | id               |
|----------------------|-----------|-------|------------------|
| 2026-01-02T03:04:05Z | acme/app  | open  | 9007199254740993 |`,
		"jsonl": `{"total":1,"repos":[{"created_at":"2026-01-02T03:04:05Z","full_name":"acme/app","state":"open","id":9007199254740993}]}`,
	}
	for format, text := range want {
		t.Run(format, func(t *testing.T) {
			if got := serveStructOutput(t, "repos", "--format", format); got != text {
				t.Errorf("output =\n%s\nwant:\n%s", got, text)
			}
		})
	}
	t.Run("default", func(t *testing.T) {
		if got := serveStructOutput(t, "repos"); got != want["toon"] {
			t.Errorf("output =\n%s\nwant:\n%s", got, want["toon"])
		}
	})
	t.Run("stream", func(t *testing.T) {
		if got := serveStructOutput(t, "watch"); got != want["toon"] {
			t.Errorf("output =\n%s\nwant:\n%s", got, want["toon"])
		}
	})
}

func TestServe_FilterOutputFindsStructFieldsByJSONName(t *testing.T) {
	for filter, want := range map[string]string{
		"total":                `1`,
		"repos[0,1].full_name": `{"repos":[{"full_name":"acme/app"}]}`,
		"repos[0,1].Token":     `{"repos":[{}]}`,
		"repos":                `{"repos":[{"created_at":"2026-01-02T03:04:05Z","full_name":"acme/app","state":"open","id":9007199254740993}]}`,
		"Total":                ``,
	} {
		t.Run(filter, func(t *testing.T) {
			if got := serveStructOutput(t, "repos", "--filter-output", filter, "--format", "jsonl"); got != want {
				t.Errorf("output = %s, want %s", got, want)
			}
		})
	}
	want := "repos[1]{created_at,full_name,state,id}:\n  \"2026-01-02T03:04:05Z\",acme/app,open,\"9007199254740993\""
	if got := serveStructOutput(t, "repos", "--filter-output", "repos"); got != want {
		t.Errorf("TOON output =\n%s\nwant:\n%s", got, want)
	}
}

type structOutputSecret struct{ value string }

func (s *structOutputSecret) MarshalJSON() ([]byte, error) { return []byte(`"***"`), nil }

type structOutputEdge struct {
	*structOutputAudit
	Quoted  int                          `json:"quoted,string"`
	Text    []string                     `json:"text"`
	Bytes   []byte                       `json:"bytes"`
	Raw     json.RawMessage              `json:"raw"`
	Float   float32                      `json:"float"`
	Secrets []structOutputSecret         `json:"secrets"`
	Nested  map[string]*structOutputEdge `json:"nested,omitempty"`
	Empty   struct{}                     `json:"empty"`
	List    []int                        `json:"list"`
	Took    time.Duration                `json:"took"`
	private string
}

func TestFormatValue_StructsDecodeToTheirJSONForm(t *testing.T) {
	edge := structOutputEdge{
		Text:    []string{"", "yes", "null", "12", "a: b, c", "# x", "two\nlines", " pad ", "<<", "<é>"},
		Bytes:   []byte("hi"),
		Raw:     json.RawMessage(`{"z":1,"a":[{"y":1.5},{"y":2}]}`),
		Float:   0.1,
		Secrets: []structOutputSecret{{"hidden-token"}},
		private: "hidden-token",
	}
	parent := edge
	parent.structOutputAudit = &structOutputAudit{CreatedAt: time.Date(2026, 1, 2, 3, 4, 5, 6, time.UTC)}
	parent.Nested = map[string]*structOutputEdge{"child": &edge, "none": nil}

	for name, value := range map[string]any{
		"value":         edge,
		"pointer":       &parent,
		"slice":         []structOutputEdge{edge, parent},
		"string keys":   map[structOutputState]structOutputEdge{"open": edge},
		"int keys":      map[int]structOutputEdge{7: edge},
		"nested in any": map[string]any{"rows": []any{1, []any{&parent}}},
	} {
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		var want any
		if err := json.Unmarshal(data, &want); err != nil {
			t.Fatal(err)
		}
		for format, decode := range map[Format]func([]byte) (any, error){
			FormatTOON: func(text []byte) (any, error) { return toon.Decode(text) },
			FormatYAML: func(text []byte) (any, error) {
				var out any
				err := yaml.Unmarshal(text, &out)
				return out, err
			},
		} {
			t.Run(name+"/"+string(format), func(t *testing.T) {
				text, err := FormatValue(value, format)
				if err != nil {
					t.Fatalf("FormatValue() error = %v", err)
				}
				got, err := decode([]byte(text))
				if err != nil {
					t.Fatalf("decode error = %v\n%s", err, text)
				}
				if gotJSON, wantJSON := mustJSON(t, got), mustJSON(t, want); gotJSON != wantJSON {
					t.Errorf("decoded = %s\nwant      %s\ntext:\n%s", gotJSON, wantJSON, text)
				}
			})
		}
	}
}

func TestFormatValue_StructIntegersKeepEveryDigit(t *testing.T) {
	huge, _ := new(big.Int).SetString("123456789012345678901234567890", 10)
	value := struct {
		Min  int64    `json:"min"`
		Max  uint64   `json:"max"`
		Huge *big.Int `json:"huge"`
	}{math.MinInt64, math.MaxUint64, huge}
	for _, format := range []Format{FormatTOON, FormatYAML, FormatMarkdown} {
		got, err := FormatValue(value, format)
		if err != nil {
			t.Fatalf("FormatValue(%s) error = %v", format, err)
		}
		assertOutputContainsAll(t, got, []string{"-9223372036854775808", "18446744073709551615", huge.String()})
	}
}

func TestFormatValue_StructConversionLeavesSiblingsAlone(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.FixedZone("", 3600))
	siblings := func(item any) map[string]any {
		return map[string]any{"at": at, "item": item, "ratio": math.NaN(), "took": time.Second}
	}
	for _, format := range []Format{FormatTOON, FormatYAML, FormatMarkdown} {
		want, err := FormatValue(siblings(map[string]any{"created_at": "now"}), format)
		if err != nil {
			t.Fatal(err)
		}
		got, err := FormatValue(siblings(struct {
			CreatedAt string `json:"created_at"`
		}{"now"}), format)
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("%s output =\n%s\nwant:\n%s", format, got, want)
		}
	}
}

func TestFormatValue_StructTextMatchesMapText(t *testing.T) {
	for _, text := range []string{"yes", "\n\nleading", "trailing\n", "a\n  b", "\t", "'\"", "2026-01-02"} {
		for _, format := range []Format{FormatTOON, FormatYAML, FormatMarkdown} {
			want, err := FormatValue(map[string]any{"text": []string{text}}, format)
			if err != nil {
				t.Fatal(err)
			}
			got, err := FormatValue(struct {
				Text []string `json:"text"`
			}{[]string{text}}, format)
			if err != nil || got != want {
				t.Errorf("FormatValue(%q, %s) = %q, %v; want %q", text, format, got, err, want)
			}
		}
	}
}

func TestFormatValue_StructWithoutJSONFormFails(t *testing.T) {
	value := struct {
		Ratio float64 `json:"ratio"`
		Token string  `json:"-"`
	}{math.NaN(), "hidden-token"}
	for _, format := range []Format{FormatTOON, FormatYAML, FormatMarkdown, FormatJSON, FormatJSONL} {
		if got, err := FormatValue(value, format); err == nil || got != "" {
			t.Errorf("FormatValue(%s) = %q, %v; want an error", format, got, err)
		}
	}
}

func TestApplyFilter_StructsKeepSourceAndPlainSiblings(t *testing.T) {
	filter := func(data any, expression string) any {
		t.Helper()
		paths, err := ParseFilter(expression)
		if err != nil {
			t.Fatal(err)
		}
		return ApplyFilter(data, paths)
	}
	repo := &structOutputRepo{FullName: "acme/app"}
	data := map[string]any{"repo": repo, "name": "x"}
	if got := mustJSON(t, filter(data, "repo.full_name")); got != `{"repo":{"full_name":"acme/app"}}` {
		t.Errorf("filtered = %s", got)
	}
	if !reflect.DeepEqual(data, map[string]any{"repo": repo, "name": "x"}) {
		t.Errorf("source changed: %#v", data)
	}
	// A value JSON cannot represent must not hide the fields that it can.
	data["repo"] = struct{ Ratio float64 }{math.NaN()}
	if got := filter(data, "name"); got != "x" {
		t.Errorf("filtered = %#v, want x", got)
	}
}

func TestStructOutputDetectsCyclesButAllowsSharedValues(t *testing.T) {
	object := map[string]any{"name": "demo"}
	object["self"] = object
	array := make([]any, 1)
	array[0] = array
	var ptr any
	ptr = &ptr
	paths, err := ParseFilter("name")
	if err != nil {
		t.Fatal(err)
	}
	for _, cycle := range []any{object, array, ptr} {
		for _, format := range []Format{FormatTOON, FormatYAML, FormatMarkdown} {
			if text, err := FormatValue(cycle, format); err == nil || text != "" {
				t.Errorf("%T cycle in %s returned %q, %v", cycle, format, text, err)
			}
		}
		if got := ApplyFilter(cycle, paths); got != nil {
			t.Errorf("filtered %T cycle returned %T", cycle, got)
		}
	}

	repo := &structOutputRepo{FullName: "acme/app"}
	shared := []any{repo, repo, nil}
	shared[2] = shared[:1]
	got, err := FormatValue(shared, FormatYAML)
	if err != nil || strings.Count(got, "full_name: acme/app") != 3 {
		t.Fatalf("shared references returned %q, %v", got, err)
	}
}

func TestStructOutputPreservesNamedStringKeys(t *testing.T) {
	data := map[structOutputState]string{"name": "demo"}
	paths, err := ParseFilter("name")
	if err != nil {
		t.Fatal(err)
	}
	if got := ApplyFilter(data, paths); got != "demo" {
		t.Errorf("filtered = %v, want demo", got)
	}
	if text, err := FormatValue(data, FormatMarkdown); err != nil || !strings.Contains(text, "demo") {
		t.Errorf("Markdown output = %q, %v", text, err)
	}
}
