package incur

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func contractObject(fields map[string]*JSONSchema, required ...string) *JSONSchema {
	return &JSONSchema{Type: "object", Properties: fields, Required: required}
}

func contractEqual(t *testing.T, got, want any) {
	t.Helper()
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
}

func parsedContract(t *testing.T, argv []string, opts ParseOptions) ParseResult {
	t.Helper()
	got, err := Parse(argv, opts)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func contractFields(t *testing.T, err error) []FieldError {
	t.Helper()
	var invalid *ValidationError
	if !errors.As(err, &invalid) || len(invalid.FieldErrors) == 0 {
		t.Fatalf("expected field errors, got %v", err)
	}
	return invalid.FieldErrors
}

func TestPositionalSparseOrderSkipsDuplicatesAndStaleKeys(t *testing.T) {
	schema := contractObject(map[string]*JSONSchema{"zone": {Type: "string"}, "branch": {Type: "string"}, "app": {Type: "string"}})
	schema.XOrder = []string{"removed", "zone", "zone"}
	got := parsedContract(t, []string{"eu", "web", "main"}, ParseOptions{Args: schema})
	contractEqual(t, got.Args, map[string]any{"zone": "eu", "app": "web", "branch": "main"})
}

func TestPositionalsFallbackToRequiredOrderWhenEveryFieldRequired(t *testing.T) {
	schema := contractObject(map[string]*JSONSchema{"source": {Type: "string"}, "dest": {Type: "string"}}, "source", "dest")
	got := parsedContract(t, []string{"local", "remote"}, ParseOptions{Args: schema})
	contractEqual(t, got.Args, map[string]any{"source": "local", "dest": "remote"})
}

func TestLoneDashRemainsAStdinOperandBetweenFlags(t *testing.T) {
	opts := batchOptions()
	opts.Args = contractObject(map[string]*JSONSchema{"input": {Type: "string"}}, "input")
	got := parsedContract(t, []string{"-d", "-", "--limit", "-4"}, opts)
	contractEqual(t, got.Args["input"], "-")
	contractEqual(t, got.Options, map[string]any{"dryRun": true, "limit": -4})
}

func TestBooleanSwitchLeavesNextPositionalLiteralUntouched(t *testing.T) {
	opts := batchOptions()
	opts.Args = contractObject(map[string]*JSONSchema{"name": {Type: "string"}})
	got := parsedContract(t, []string{"--dry-run", "false"}, opts)
	contractEqual(t, got.Args["name"], "false")
	contractEqual(t, got.Options["dryRun"], true)
}

func TestArrayOptionPreservesEmptyElementsAndDuplicateOrder(t *testing.T) {
	got := parsedContract(t, []string{"--label=", "-l", "x", "--label=x", "--label", ""}, batchOptions())
	contractEqual(t, got.Options["label"], []string{"", "x", "x", ""})
}

func TestBooleanArrayCoercesEachElementIndependently(t *testing.T) {
	opts := batchOptions()
	opts.Options.Properties["label"].Items.Type = "boolean"
	got := parsedContract(t, []string{"--label=TRUE", "-l", "0", "--label=1", "--label=False"}, opts)
	contractEqual(t, got.Options["label"], []any{true, false, true, false})
}

func TestNumberOptionAcceptsSignedScientificNotation(t *testing.T) {
	opts := batchOptions()
	opts.Options.Properties["limit"].Type = "number"
	contractEqual(t, parsedContract(t, []string{"--limit", "-1.25e-2"}, opts).Options["limit"], -0.0125)
}

func TestIntegerOptionRejectsFractionalConfigWithoutTruncation(t *testing.T) {
	opts := batchOptions()
	opts.Defaults = map[string]any{"limit": 1.75}
	_, err := Parse(nil, opts)
	f := contractFields(t, err)[0]
	contractEqual(t, []string{f.Path, f.Expected, f.Received}, []string{"limit", "integer", "number"})
}

func TestArrayItemsAloneInferRepeatableOption(t *testing.T) {
	opts := ParseOptions{Options: contractObject(map[string]*JSONSchema{"id": {Items: &JSONSchema{Type: "integer"}}})}
	contractEqual(t, parsedContract(t, []string{"--id=007", "--id=10"}, opts).Options["id"], []any{7, 10})
}

func TestNumericEnumAcceptsJSONNumbersAfterIntegerCoercion(t *testing.T) {
	opts := batchOptions()
	opts.Options.Properties["limit"].Enum = []any{float64(3), float64(6)}
	contractEqual(t, parsedContract(t, []string{"--limit=6"}, opts).Options["limit"], 6)
}

func TestEnumDiagnosticsPreserveDeclarationOrderAndOffendingValue(t *testing.T) {
	opts := batchOptions()
	opts.Options.Properties["limit"].Enum = []any{10, 1, 3}
	_, err := Parse([]string{"--limit=2"}, opts)
	f := contractFields(t, err)[0]
	contractEqual(t, []string{f.Expected, f.Received}, []string{"10, 1, 3", "2"})
}

func TestFalseConstCannotBeBypassedByPositiveSwitch(t *testing.T) {
	opts := batchOptions()
	opts.Options.Properties["dryRun"].Const = false
	_, err := Parse([]string{"-d"}, opts)
	f := contractFields(t, err)[0]
	contractEqual(t, []string{f.Expected, f.Received}, []string{"false", "true"})
	if !strings.Contains(f.Message, "--dry-run") {
		t.Fatal(f)
	}
}

func TestRequiredOptionCanBeSatisfiedByZeroSchemaDefault(t *testing.T) {
	opts := batchOptions()
	opts.Options.Required = []string{"limit"}
	opts.Options.Properties["limit"].Default = 0
	contractEqual(t, parsedContract(t, nil, opts).Options["limit"], 0)
}

func TestUnionDiagnosticsDeduplicateAndSortJSONSchemaTypes(t *testing.T) {
	opts := batchOptions()
	opts.Options.Properties["limit"].Type = []any{"null", "integer", "null"}
	_, err := Parse([]string{"--limit=abc"}, opts)
	contractEqual(t, contractFields(t, err)[0].Expected, "integer | null")
}

func TestAnyOfReportsOneFailureAtTheOptionNotAtEachBranch(t *testing.T) {
	opts := ParseOptions{Options: contractObject(map[string]*JSONSchema{"mode": {AnyOf: []*JSONSchema{{Type: "string", Const: "auto"}, {Type: "integer", Const: 5}}}})}
	_, err := Parse([]string{"--mode=bad"}, opts)
	fields := contractFields(t, err)
	if len(fields) != 1 || fields[0].Path != "mode" || !strings.Contains(fields[0].Message, "at least one schema") {
		t.Fatal(fields)
	}
}

func TestArgumentErrorsPrecedeInvalidConfigDefaults(t *testing.T) {
	opts := ParseOptions{Args: contractObject(map[string]*JSONSchema{"id": {Type: "integer"}}, "id"), Defaults: "invalid"}
	_, err := Parse(nil, opts)
	contractEqual(t, contractFields(t, err)[0].Message, "missing required argument <id>")
}

func TestUnknownEqualsOptionExcludesValueFromDiagnostic(t *testing.T) {
	_, err := Parse([]string{"--unknown=private=value"}, batchOptions())
	var parse *ParseError
	if !errors.As(err, &parse) || parse.Message != "Unknown flag: --unknown" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestShortAliasIsNotAConfigProperty(t *testing.T) {
	opts := batchOptions()
	opts.Defaults = map[string]bool{"d": true}
	_, err := Parse(nil, opts)
	if err == nil || err.Error() != "Unknown config option: d" {
		t.Fatal(err)
	}
}

func TestNoSchemaDefaultErrorSelectsLexicallyFirstKey(t *testing.T) {
	_, err := Parse(nil, ParseOptions{Defaults: map[string]int{"z": 0, "b": 1, "a": 2}})
	if err == nil || err.Error() != "Unknown config option: a" {
		t.Fatal(err)
	}
}

func TestEnvOnlyValidatesDeclaredKeysEvenForClosedSchema(t *testing.T) {
	schema := contractObject(map[string]*JSONSchema{"PORT": {Type: "integer"}})
	schema.AdditionalProperties = false
	got, err := ParseEnv(schema, map[string]string{"PORT": "81", "EXTRA": "other"})
	if err != nil {
		t.Fatal(err)
	}
	contractEqual(t, got, map[string]any{"PORT": 81})
}

func TestEnvValidationOrdersMissingAndInvalidFieldsBySchema(t *testing.T) {
	schema := contractObject(map[string]*JSONSchema{"PORT": {Type: "integer"}, "USER": {Type: "string"}}, "USER")
	schema.XOrder = []string{"USER"}
	_, err := ParseEnv(schema, map[string]string{"PORT": "bad"})
	fields := contractFields(t, err)
	if len(fields) != 2 || fields[0].Message != "missing required environment variable USER" || !strings.Contains(fields[1].Message, "environment variable PORT") {
		t.Fatal(fields)
	}
}

func TestEnvBooleanAndArgvBooleanHaveDistinctCaseRules(t *testing.T) {
	schema := contractObject(map[string]*JSONSchema{"debug": {Type: "boolean"}})
	env, err := ParseEnv(schema, map[string]string{"debug": "TRUE"})
	if err != nil {
		t.Fatal(err)
	}
	contractEqual(t, env["debug"], false)
	contractEqual(t, parsedContract(t, []string{"--debug=TRUE"}, ParseOptions{Options: schema}).Options["debug"], true)
}
