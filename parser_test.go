package incur

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestParse_Success(t *testing.T) {
	tests := []struct {
		name        string
		argv        []string
		opts        ParseOptions
		wantArgs    map[string]any
		wantOptions map[string]any
	}{
		{
			name: "basic positional args",
			argv: []string{"incur", "repo"},
			opts: ParseOptions{
				Args: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"repo": {Type: "string"},
						"name": {Type: "string"},
					},
					Required: []string{"repo", "name"},
				},
			},
			wantArgs: map[string]any{
				"repo": "incur",
				"name": "repo",
			},
			wantOptions: map[string]any{},
		},
		{
			name: "positional args do not reorder by required keys",
			argv: []string{"A", "B"},
			opts: ParseOptions{
				Args: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"first":  {Type: "string"},
						"second": {Type: "string"},
					},
					Required: []string{"second"},
				},
			},
			wantArgs: map[string]any{
				"first":  "A",
				"second": "B",
			},
			wantOptions: map[string]any{},
		},
		{
			name: "positional args follow x-order over required list order",
			argv: []string{"A", "B"},
			opts: ParseOptions{
				Args: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"first":  {Type: "string"},
						"second": {Type: "string"},
					},
					XOrder:   []string{"first", "second"},
					Required: []string{"second", "first"},
				},
			},
			wantArgs: map[string]any{
				"first":  "A",
				"second": "B",
			},
			wantOptions: map[string]any{},
		},
		{
			name: "long flags with equals and separated values",
			argv: []string{"--state=closed", "--limit", "10"},
			opts: ParseOptions{
				Options: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"state": {Type: "string"},
						"limit": {Type: "number"},
					},
				},
			},
			wantArgs: map[string]any{},
			wantOptions: map[string]any{
				"state": "closed",
				"limit": 10,
			},
		},
		{
			name: "negated boolean flag",
			argv: []string{"--no-verbose"},
			opts: ParseOptions{
				Options: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"verbose": {Type: "boolean"},
					},
				},
			},
			wantArgs: map[string]any{},
			wantOptions: map[string]any{
				"verbose": false,
			},
		},
		{
			name: "stacked short aliases",
			argv: []string{"-vDf", "json"},
			opts: ParseOptions{
				Options: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"verbose": {Type: "boolean"},
						"debug":   {Type: "boolean"},
						"format":  {Type: "string"},
					},
				},
				Alias: map[string]string{
					"verbose": "v",
					"debug":   "D",
					"format":  "f",
				},
			},
			wantArgs: map[string]any{},
			wantOptions: map[string]any{
				"verbose": true,
				"debug":   true,
				"format":  "json",
			},
		},
		{
			name: "count flags",
			argv: []string{"-vvv"},
			opts: ParseOptions{
				Options: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"verbose": {
							Type:    "number",
							Default: 0,
							XCount:  true,
						},
					},
				},
				Alias: map[string]string{
					"verbose": "v",
				},
			},
			wantArgs: map[string]any{},
			wantOptions: map[string]any{
				"verbose": 3,
			},
		},
		{
			name: "array collection",
			argv: []string{"--label", "bug", "--label", "feature"},
			opts: ParseOptions{
				Options: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"label": {
							Type: "array",
							Items: &JSONSchema{
								Type: "string",
							},
						},
					},
				},
			},
			wantArgs: map[string]any{},
			wantOptions: map[string]any{
				"label": []string{"bug", "feature"},
			},
		},
		{
			name: "boolean flag without value and kebab to camel",
			argv: []string{"--dry-run"},
			opts: ParseOptions{
				Options: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"dryRun": {Type: "boolean"},
					},
				},
			},
			wantArgs: map[string]any{},
			wantOptions: map[string]any{
				"dryRun": true,
			},
		},
		{
			name: "defaults are merged and argv wins",
			argv: []string{"--limit", "5"},
			opts: ParseOptions{
				Defaults: map[string]any{"limit": 10},
				Options: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"limit": {Type: "number"},
					},
				},
			},
			wantArgs: map[string]any{},
			wantOptions: map[string]any{
				"limit": 5,
			},
		},
		{
			name: "empty string numeric option coerces to zero",
			argv: []string{"--limit="},
			opts: ParseOptions{
				Options: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"limit": {Type: "number"},
					},
				},
			},
			wantArgs: map[string]any{},
			wantOptions: map[string]any{
				"limit": 0,
			},
		},
		{
			name: "empty string integer option coerces to zero",
			argv: []string{"--retries="},
			opts: ParseOptions{
				Options: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"retries": {Type: "integer"},
					},
				},
			},
			wantArgs: map[string]any{},
			wantOptions: map[string]any{
				"retries": 0,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.argv, tt.opts)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}

			if !reflect.DeepEqual(got.Args, tt.wantArgs) {
				t.Fatalf("Args = %#v, want %#v", got.Args, tt.wantArgs)
			}
			if !reflect.DeepEqual(got.Options, tt.wantOptions) {
				t.Fatalf("Options = %#v, want %#v", got.Options, tt.wantOptions)
			}
		})
	}
}

func TestParse_AnyOfCoercionChoosesMatchingBranch(t *testing.T) {
	schema := &JSONSchema{
		Type: "object",
		Properties: map[string]*JSONSchema{
			"value": {
				AnyOf: []*JSONSchema{
					{Type: "string", Const: "1"},
					{Type: "integer", Const: 2},
				},
			},
		},
	}

	tests := []struct {
		name string
		argv []string
		want any
	}{
		{name: "string const branch", argv: []string{"--value", "1"}, want: "1"},
		{name: "integer const branch", argv: []string{"--value", "2"}, want: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.argv, ParseOptions{Options: schema})
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if !reflect.DeepEqual(got.Options["value"], tt.want) {
				t.Fatalf("value = %#v, want %#v", got.Options["value"], tt.want)
			}
		})
	}
}

func TestParse_Errors(t *testing.T) {
	tests := []struct {
		name        string
		argv        []string
		opts        ParseOptions
		parseErr    bool
		validateErr bool
	}{
		{
			name: "unknown flag",
			argv: []string{"--unknown"},
			opts: ParseOptions{
				Options: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"state": {Type: "string"},
					},
				},
			},
			parseErr: true,
		},
		{
			name: "missing value",
			argv: []string{"--state"},
			opts: ParseOptions{
				Options: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"state": {Type: "string"},
					},
				},
			},
			parseErr: true,
		},
		{
			name: "missing required positional argument",
			argv: []string{},
			opts: ParseOptions{
				Args: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"name": {Type: "string"},
					},
					Required: []string{"name"},
				},
			},
			validateErr: true,
		},
		{
			name: "invalid defaults object type",
			argv: []string{},
			opts: ParseOptions{
				Defaults: 7,
				Options: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"limit": {Type: "number"},
					},
				},
			},
			parseErr: true,
		},
		{
			name: "unknown defaults key",
			argv: []string{},
			opts: ParseOptions{
				Defaults: map[string]any{"missing": true},
				Options: &JSONSchema{
					Type: "object",
					Properties: map[string]*JSONSchema{
						"limit": {Type: "number"},
					},
				},
			},
			parseErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.argv, tt.opts)
			if err == nil {
				t.Fatal("Parse() expected error")
			}

			var parseErr *ParseError
			var validationErr *ValidationError
			if tt.parseErr && !errors.As(err, &parseErr) {
				t.Fatalf("expected ParseError, got %T (%v)", err, err)
			}
			if tt.validateErr && !errors.As(err, &validationErr) {
				t.Fatalf("expected ValidationError, got %T (%v)", err, err)
			}
		})
	}
}

func TestParse_TypeScriptParityCases(t *testing.T) {
	t.Run("returns empty args and options when no schemas", func(t *testing.T) {
		got, err := Parse(nil, ParseOptions{})
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		if len(got.Args) != 0 || len(got.Options) != 0 {
			t.Fatalf("Parse() = %#v, want empty args/options", got)
		}
	})

	t.Run("parses flag value forms and short alias", func(t *testing.T) {
		options := &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{"state": {Type: "string"}}}
		cases := []struct {
			argv []string
			opts ParseOptions
			want string
		}{
			{argv: []string{"--state", "open"}, opts: ParseOptions{Options: options}, want: "open"},
			{argv: []string{"--state=closed"}, opts: ParseOptions{Options: options}, want: "closed"},
			{argv: []string{"-s", "open"}, opts: ParseOptions{Options: options, Alias: map[string]string{"state": "s"}}, want: "open"},
		}
		for _, tc := range cases {
			got, err := Parse(tc.argv, tc.opts)
			if err != nil {
				t.Fatalf("Parse(%v) error = %v", tc.argv, err)
			}
			if got.Options["state"] != tc.want {
				t.Fatalf("Parse(%v).Options[state] = %#v, want %q", tc.argv, got.Options["state"], tc.want)
			}
		}
	})

	t.Run("parses boolean long flags and values", func(t *testing.T) {
		options := &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{
			"dry":     {Type: "boolean"},
			"verbose": {Type: "boolean"},
		}}
		cases := []struct {
			argv []string
			key  string
			want bool
		}{
			{argv: []string{"--verbose"}, key: "verbose", want: true},
			{argv: []string{"--no-verbose"}, key: "verbose", want: false},
			{argv: []string{"--dry", "true"}, key: "dry", want: true},
		}
		for _, tc := range cases {
			got, err := Parse(tc.argv, ParseOptions{Options: options})
			if err != nil {
				t.Fatalf("Parse(%v) error = %v", tc.argv, err)
			}
			if got.Options[tc.key] != tc.want {
				t.Fatalf("Parse(%v).Options[%s] = %#v, want %v", tc.argv, tc.key, got.Options[tc.key], tc.want)
			}
		}
	})

	t.Run("applies defaults and allows omitted optional fields", func(t *testing.T) {
		got, err := Parse(nil, ParseOptions{Options: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"limit":   {Type: "number", Default: 30},
				"verbose": {Type: "boolean"},
			},
		}})
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		if !reflect.DeepEqual(got.Options, map[string]any{"limit": 30}) {
			t.Fatalf("Options = %#v, want limit default only", got.Options)
		}
	})

	t.Run("captures missing and invalid field metadata", func(t *testing.T) {
		_, err := Parse(nil, ParseOptions{Args: &JSONSchema{
			Type:       "object",
			Properties: map[string]*JSONSchema{"name": {Type: "string"}},
			Required:   []string{"name"},
		}})
		var validationErr *ValidationError
		if !errors.As(err, &validationErr) || len(validationErr.FieldErrors) != 1 {
			t.Fatalf("missing arg error = %T %#v", err, err)
		}
		if validationErr.FieldErrors[0].Path != "name" || validationErr.FieldErrors[0].Received != "undefined" {
			t.Fatalf("field error = %#v", validationErr.FieldErrors[0])
		}
		if validationErr.Message != "missing required argument <name>" {
			t.Fatalf("message = %q", validationErr.Message)
		}

		_, err = Parse([]string{"--state", "invalid"}, ParseOptions{Options: &JSONSchema{
			Type: "object",
			Properties: map[string]*JSONSchema{
				"state": {Type: "string", Enum: []any{"open", "closed"}},
			},
		}})
		if !errors.As(err, &validationErr) || len(validationErr.FieldErrors) != 1 {
			t.Fatalf("enum error = %T %#v", err, err)
		}
		if validationErr.FieldErrors[0].Path != "state" || validationErr.FieldErrors[0].Received != "invalid" {
			t.Fatalf("field error = %#v", validationErr.FieldErrors[0])
		}
		if !strings.Contains(validationErr.Message, "invalid value for option --state") {
			t.Fatalf("message = %q", validationErr.Message)
		}
	})

	t.Run("stacks short aliases", func(t *testing.T) {
		options := &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{
			"debug":   {Type: "boolean", Default: false},
			"format":  {Type: "string", Default: "text"},
			"verbose": {Type: "boolean", Default: false},
		}}
		alias := map[string]string{"verbose": "v", "debug": "D", "format": "f"}

		got, err := Parse([]string{"-vD"}, ParseOptions{Options: options, Alias: alias})
		if err != nil {
			t.Fatalf("Parse(-vD) error = %v", err)
		}
		if got.Options["verbose"] != true || got.Options["debug"] != true {
			t.Fatalf("Options = %#v, want verbose/debug true", got.Options)
		}

		got, err = Parse([]string{"-vDf", "json"}, ParseOptions{Options: options, Alias: alias})
		if err != nil {
			t.Fatalf("Parse(-vDf json) error = %v", err)
		}
		if got.Options["verbose"] != true || got.Options["debug"] != true || got.Options["format"] != "json" {
			t.Fatalf("Options = %#v, want stacked booleans plus format", got.Options)
		}
	})

	t.Run("rejects invalid stacked short aliases", func(t *testing.T) {
		options := &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{
			"format":  {Type: "string"},
			"verbose": {Type: "boolean", Default: false},
		}}
		alias := map[string]string{"format": "f", "verbose": "v"}
		for _, argv := range [][]string{{"-fv"}, {"-vf"}, {"-vx"}} {
			_, err := Parse(argv, ParseOptions{Options: options, Alias: alias})
			var parseErr *ParseError
			if !errors.As(err, &parseErr) {
				t.Fatalf("Parse(%v) error = %T %v, want ParseError", argv, err, err)
			}
		}
	})

	t.Run("detects arrays and count flags through defaults", func(t *testing.T) {
		options := &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{
			"debug":   {Type: "boolean", Default: false},
			"label":   {Type: "array", Items: &JSONSchema{Type: "string"}, Default: []any{}},
			"verbose": {Type: "number", Default: 0, XCount: true},
		}}
		got, err := Parse([]string{"--label", "bug", "--label", "fix", "-vvD"}, ParseOptions{
			Options: options,
			Alias:   map[string]string{"verbose": "v", "debug": "D"},
		})
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		want := map[string]any{"debug": true, "label": []string{"bug", "fix"}, "verbose": 2}
		if !reflect.DeepEqual(got.Options, want) {
			t.Fatalf("Options = %#v, want %#v", got.Options, want)
		}
	})

	t.Run("count defaults to zero and repeated long flags increment", func(t *testing.T) {
		options := &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{
			"verbose": {Type: "number", Default: 0, XCount: true},
		}}
		got, err := Parse(nil, ParseOptions{Options: options})
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		if got.Options["verbose"] != 0 {
			t.Fatalf("Options = %#v, want verbose 0", got.Options)
		}

		got, err = Parse([]string{"--verbose", "--verbose"}, ParseOptions{Options: options})
		if err != nil {
			t.Fatalf("Parse(repeated) error = %v", err)
		}
		if got.Options["verbose"] != 2 {
			t.Fatalf("Options = %#v, want verbose 2", got.Options)
		}
	})

	t.Run("parses positional args and options together", func(t *testing.T) {
		got, err := Parse([]string{"myrepo", "--limit", "5"}, ParseOptions{
			Args:    &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{"repo": {Type: "string"}}, Required: []string{"repo"}},
			Options: &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{"limit": {Type: "number"}}},
		})
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		if got.Args["repo"] != "myrepo" || got.Options["limit"] != 5 {
			t.Fatalf("Parse() = %#v", got)
		}
	})

	t.Run("config defaults normalize kebab keys and arrays", func(t *testing.T) {
		got, err := Parse(nil, ParseOptions{
			Defaults: map[string]any{"label": []string{"bug", "feature"}, "save-dev": true},
			Options: &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{
				"label":   {Type: "array", Items: &JSONSchema{Type: "string"}, Default: []any{}},
				"saveDev": {Type: "boolean", Default: false},
			}},
		})
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		want := map[string]any{"label": []string{"bug", "feature"}, "saveDev": true}
		if !reflect.DeepEqual(got.Options, want) {
			t.Fatalf("Options = %#v, want %#v", got.Options, want)
		}
	})

	t.Run("argv arrays replace config arrays", func(t *testing.T) {
		got, err := Parse([]string{"--label", "bug", "--label", "feature"}, ParseOptions{
			Defaults: map[string]any{"label": []any{"ops"}},
			Options: &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{
				"label": {Type: "array", Items: &JSONSchema{Type: "string"}, Default: []any{}},
			}},
		})
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		want := map[string]any{"label": []string{"bug", "feature"}}
		if !reflect.DeepEqual(got.Options, want) {
			t.Fatalf("Options = %#v, want %#v", got.Options, want)
		}
	})

	t.Run("argv overrides invalid config defaults", func(t *testing.T) {
		got, err := Parse([]string{"--limit", "5"}, ParseOptions{
			Defaults: map[string]any{"limit": "oops"},
			Options:  &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{"limit": {Type: "number"}}},
		})
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		if got.Options["limit"] != 5 {
			t.Fatalf("Options = %#v, want argv limit", got.Options)
		}
	})

	t.Run("invalid config defaults fail when argv does not override them", func(t *testing.T) {
		_, err := Parse(nil, ParseOptions{
			Defaults: map[string]any{"limit": "oops"},
			Options:  &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{"limit": {Type: "number"}}},
		})
		var validationErr *ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("Parse() error = %T %v, want ValidationError", err, err)
		}
	})

	t.Run("defaults without options schema", func(t *testing.T) {
		got, err := Parse(nil, ParseOptions{Defaults: map[string]any{}})
		if err != nil {
			t.Fatalf("Parse(empty defaults) error = %v", err)
		}
		if len(got.Options) != 0 {
			t.Fatalf("Options = %#v, want empty", got.Options)
		}
		_, err = Parse(nil, ParseOptions{Defaults: map[string]any{"limit": 10}})
		var parseErr *ParseError
		if !errors.As(err, &parseErr) {
			t.Fatalf("Parse(non-empty defaults) error = %T %v, want ParseError", err, err)
		}
	})
}

func TestParseEnv(t *testing.T) {
	schema := &JSONSchema{
		Type: "object",
		Properties: map[string]*JSONSchema{
			"PORT":  {Type: "number"},
			"TRIES": {Type: "integer"},
			"DEBUG": {Type: "boolean"},
			"NAME":  {Type: "string"},
		},
		Required: []string{"PORT", "TRIES", "DEBUG", "NAME"},
	}

	t.Run("coerces env values", func(t *testing.T) {
		got, err := ParseEnv(schema, map[string]string{
			"PORT":  "8080",
			"TRIES": "3",
			"DEBUG": "1",
			"NAME":  "incur",
		})
		if err != nil {
			t.Fatalf("ParseEnv() error = %v", err)
		}

		want := map[string]any{
			"PORT":  8080,
			"TRIES": 3,
			"DEBUG": true,
			"NAME":  "incur",
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("ParseEnv() = %#v, want %#v", got, want)
		}
	})

	t.Run("coerces empty numeric env values to zero", func(t *testing.T) {
		got, err := ParseEnv(schema, map[string]string{
			"PORT":  "",
			"TRIES": "",
			"DEBUG": "1",
			"NAME":  "incur",
		})
		if err != nil {
			t.Fatalf("ParseEnv() error = %v", err)
		}

		want := map[string]any{
			"PORT":  0,
			"TRIES": 0,
			"DEBUG": true,
			"NAME":  "incur",
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("ParseEnv() = %#v, want %#v", got, want)
		}
	})

	t.Run("returns ValidationError for invalid env values", func(t *testing.T) {
		_, err := ParseEnv(schema, map[string]string{
			"PORT":  "not-a-number",
			"TRIES": "3",
			"DEBUG": "1",
			"NAME":  "incur",
		})
		if err == nil {
			t.Fatal("ParseEnv() expected error")
		}

		var validationErr *ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("expected ValidationError, got %T (%v)", err, err)
		}
		if !strings.Contains(validationErr.Message, "invalid value for environment variable PORT") {
			t.Fatalf("ValidationError.Message = %q", validationErr.Message)
		}
	})

	t.Run("returns env-specific message for missing required values", func(t *testing.T) {
		_, err := ParseEnv(schema, map[string]string{
			"TRIES": "3",
			"DEBUG": "1",
			"NAME":  "incur",
		})
		if err == nil {
			t.Fatal("ParseEnv() expected error")
		}
		var validationErr *ValidationError
		if !errors.As(err, &validationErr) {
			t.Fatalf("expected ValidationError, got %T (%v)", err, err)
		}
		if validationErr.Message != "missing required environment variable PORT" {
			t.Fatalf("ValidationError.Message = %q", validationErr.Message)
		}
	})
}
