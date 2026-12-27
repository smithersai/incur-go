package incur

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func batchOptions() ParseOptions {
	return ParseOptions{
		Options: &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{
			"dryRun":  {Type: "boolean"},
			"limit":   {Type: "integer"},
			"verbose": {Type: "integer", XCount: true},
			"label":   {Type: "array", Items: &JSONSchema{Type: "string"}},
		}},
		Alias: map[string]string{"dryRun": "d", "verbose": "v", "label": "l"},
	}
}

func TestParseMixedInputs(t *testing.T) {
	t.Run("stacked count and boolean before a value alias", func(t *testing.T) {
		got, err := Parse([]string{"-vdvl", "--literal", "--verbose", "--label=a=b"}, batchOptions())
		want := map[string]any{"verbose": 3, "dryRun": true, "label": []string{"--literal", "a=b"}}
		if err != nil || !reflect.DeepEqual(got.Options, want) {
			t.Fatalf("got %#v, %v", got, err)
		}
	})
	t.Run("explicit false and zero override typed defaults", func(t *testing.T) {
		type name string
		opts := batchOptions()
		opts.Defaults = map[name]string{"dry-run": "true", "limit": "5"}
		got, err := Parse([]string{"--no-dry-run", "--limit=0"}, opts)
		if err != nil || got.Options["dryRun"] != false || got.Options["limit"] != 0 {
			t.Fatalf("got %#v, %v", got, err)
		}
	})
	t.Run("last scalar wins across aliases and spellings", func(t *testing.T) {
		got, err := Parse([]string{"--no-dry-run", "-d", "--dryRun=false", "--dry-run"}, batchOptions())
		if err != nil || got.Options["dryRun"] != true {
			t.Fatalf("got %#v, %v", got, err)
		}
	})
	t.Run("unknown flag inside a stack discards the partial result", func(t *testing.T) {
		got, err := Parse([]string{"--limit=8", "-vdz"}, batchOptions())
		if err == nil || !strings.Contains(err.Error(), "-z") || got.Options != nil || got.Args != nil {
			t.Fatalf("got %#v, %v", got, err)
		}
	})
	t.Run("missing value names the final alias in a stack", func(t *testing.T) {
		_, err := Parse([]string{"-vdl"}, batchOptions())
		if err == nil || !strings.Contains(err.Error(), "Missing value for flag: -l") {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("invalid array values retain their original indices", func(t *testing.T) {
		opts := batchOptions()
		opts.Options.Properties["label"].Items.Type = "integer"
		_, err := Parse([]string{"--label=1", "-l", "bad", "--label=3", "-l", "wrong"}, opts)
		var v *ValidationError
		if !errors.As(err, &v) || len(v.FieldErrors) != 2 || v.FieldErrors[0].Path != "label.1" || v.FieldErrors[1].Path != "label.3" {
			t.Fatalf("got %#v", err)
		}
	})
	t.Run("invalid negation of an integer is a validation error", func(t *testing.T) {
		_, err := Parse([]string{"--no-limit"}, batchOptions())
		var v *ValidationError
		if !errors.As(err, &v) || len(v.FieldErrors) != 1 || v.FieldErrors[0].Expected != "integer" {
			t.Fatalf("got %#v", err)
		}
	})
	t.Run("result mutations cannot corrupt nested schema defaults", func(t *testing.T) {
		opts := batchOptions()
		opts.Options.Properties["job"] = &JSONSchema{Type: "object", Default: map[string]any{"ids": []any{1, 2}}}
		first, err := Parse(nil, opts)
		if err != nil {
			t.Fatal(err)
		}
		first.Options["job"].(map[string]any)["ids"].([]any)[0] = 99
		next, err := Parse(nil, opts)
		if err != nil || !reflect.DeepEqual(next.Options["job"], map[string]any{"ids": []any{1, 2}}) {
			t.Fatalf("got %#v, %v", next, err)
		}
	})
	t.Run("integer overflow does not silently select a default", func(t *testing.T) {
		opts := batchOptions()
		opts.Defaults = map[string]int{"limit": 1}
		_, err := Parse([]string{"--limit=9223372036854775808"}, opts)
		var v *ValidationError
		if !errors.As(err, &v) || len(v.FieldErrors) != 1 || v.FieldErrors[0].Path != "limit" {
			t.Fatalf("got %#v", err)
		}
	})
}

func TestParseEnvSourceIsolation(t *testing.T) {
	const key = "INCUR_TEST_BATCH_NAME"
	schema := &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{key: {Type: "string", Default: "fallback"}}}
	t.Setenv(key, "a=b=c")
	t.Run("nil source reads the full value after the first equals", func(t *testing.T) {
		got, err := ParseEnv(schema, nil)
		if err != nil || !reflect.DeepEqual(got, map[string]any{key: "a=b=c"}) {
			t.Fatalf("got %#v, %v", got, err)
		}
	})
	t.Run("explicit source never falls back to ambient variables", func(t *testing.T) {
		got, err := ParseEnv(schema, map[string]string{"OTHER": "other"})
		if err != nil || !reflect.DeepEqual(got, map[string]any{key: "fallback"}) {
			t.Fatalf("got %#v, %v", got, err)
		}
	})
	t.Run("present empty value overrides schema default", func(t *testing.T) {
		got, err := ParseEnv(schema, map[string]string{key: ""})
		if err != nil || got[key] != "" {
			t.Fatalf("got %#v, %v", got, err)
		}
	})
}
