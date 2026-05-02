package incur

import (
	"errors"
	"reflect"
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
	})
}
