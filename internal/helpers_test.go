package internal

import (
	"testing"
)

func TestToKebab(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		{"fooBar", "foo-bar"},
		{"fooBarBaz", "foo-bar-baz"},
		{"already-kebab", "already-kebab"},
		{"lowercase", "lowercase"},
		{"ABC", "-a-b-c"},
		{"", ""},
		{"a", "a"},
		{"A", "-a"},
		{"camelCase", "camel-case"},
	}
	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got := ToKebab(tt.input)
			if got != tt.want {
				t.Errorf("ToKebab(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestLevenshtein(t *testing.T) {
	tests := []struct {
		name string
		a, b string
		want int
	}{
		{"identical strings", "abc", "abc", 0},
		{"single insertion", "abc", "abcd", 1},
		{"single deletion", "abcd", "abc", 1},
		{"single substitution", "abc", "axc", 1},
		{"transposition counts as 2", "mpc", "mcp", 2},
		{"both empty", "", "", 0},
		{"first empty", "", "abc", 3},
		{"second empty", "abc", "", 3},
		{"kitten sitting", "kitten", "sitting", 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Levenshtein(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("Levenshtein(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
			}
		})
	}
}

func TestSuggest(t *testing.T) {
	commands := []string{"deploy", "status", "list", "create"}

	tests := []struct {
		name       string
		input      string
		candidates []string
		want       string
	}{
		{
			"returns closest match within threshold",
			"deplyo", commands, "deploy",
		},
		{
			"returns match for transposition",
			"mpc", []string{"mcp", "skills", "completions"}, "mcp",
		},
		{
			"returns empty when no match is close enough",
			"xyz", commands, "",
		},
		{
			"returns empty for empty candidates",
			"deploy", []string{}, "",
		},
		{
			"picks the closest among multiple candidates",
			"craete", []string{"list", "create", "delete"}, "create",
		},
		{
			"matches unambiguous prefix",
			"ski", []string{"mcp", "skills", "completions"}, "skills",
		},
		{
			"prefers shorter prefix match among ambiguous prefixes",
			"ski", []string{"skills", "skip"}, "skip",
		},
		{
			"prefix match beats fuzzy match",
			"iss", []string{"issue", "is", "miss"}, "issue",
		},
		{
			"contains match beats fuzzy match",
			"sue", []string{"issue", "use", "sum"}, "issue",
		},
		{
			"case-insensitive matching",
			"Deploy", []string{"deploy", "list"}, "deploy",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Suggest(tt.input, tt.candidates)
			if got != tt.want {
				t.Errorf("Suggest(%q, %v) = %q, want %q", tt.input, tt.candidates, got, tt.want)
			}
		})
	}
}
