package incur

import (
	"errors"
	"fmt"
	"testing"
)

func contractExecute(t *testing.T, cmd *CommandDef, opts ExecuteOptions) *Result {
	t.Helper()
	result, err := Execute(cmd, opts)
	if err != nil || result == nil {
		t.Fatalf("Execute returned %#v, %v", result, err)
	}
	return result
}

func contractFailure(t *testing.T, r *Result, code string) {
	t.Helper()
	if r.OK || r.Error == nil || r.Error.Code != code {
		t.Fatalf("expected %s, got %#v", code, r)
	}
}

func contractEcho() *CommandDef {
	return &CommandDef{
		ArgsSchema:    contractObject(map[string]*JSONSchema{"id": {Type: "integer"}}),
		OptionsSchema: batchOptions().Options,
		Handler:       func(ctx *CommandContext) (any, error) { return ParseResult{Args: ctx.Args, Options: ctx.Options}, nil },
	}
}

func TestExecuteMissingDefinitionIsStructuredFailure(t *testing.T) {
	r := contractExecute(t, nil, ExecuteOptions{Argv: []string{"--unknown"}})
	contractFailure(t, r, "COMMAND_NOT_FOUND")
	contractEqual(t, r.Error.Message, "Command not found")
}

func TestExecuteRejectsUnrecognizedModeBeforeRunningHandler(t *testing.T) {
	cmd := &CommandDef{Handler: func(*CommandContext) (any, error) { t.Fatal("unexpected dispatch"); return nil, nil }}
	r := contractExecute(t, cmd, ExecuteOptions{Mode: "form"})
	contractFailure(t, r, "PARSE_ERROR")
	contractEqual(t, r.Error.Message, "Unknown parse mode: form")
}

func TestExecuteSplitKeepsNegativeArgumentOutOfFlagParser(t *testing.T) {
	r := contractExecute(t, contractEcho(), ExecuteOptions{Mode: ParseModeSplit, Args: []string{"-7"}, Argv: []string{"--unknown"}, Options: map[string]any{"dry-run": "1"}})
	contractEqual(t, r.Data, ParseResult{Args: map[string]any{"id": -7}, Options: map[string]any{"dryRun": true}})
}

func TestExecuteSplitNormalizesOptionBeforeOverridingConfig(t *testing.T) {
	r := contractExecute(t, contractEcho(), ExecuteOptions{Mode: ParseModeSplit, Defaults: map[string]any{"dryRun": true, "limit": "8"}, Options: map[string]any{"dry-run": "false"}})
	contractEqual(t, r.Data, ParseResult{Args: map[string]any{}, Options: map[string]any{"dryRun": false, "limit": 8}})
}

func TestExecuteSplitArgumentsFollowCustomOrder(t *testing.T) {
	cmd := contractEcho()
	cmd.ArgsSchema.Properties["zone"] = &JSONSchema{Type: "string"}
	cmd.ArgsSchema.XOrder = []string{"zone", "id"}
	r := contractExecute(t, cmd, ExecuteOptions{Mode: ParseModeSplit, Args: []string{"west", "03"}})
	contractEqual(t, r.Data, ParseResult{Args: map[string]any{"zone": "west", "id": 3}, Options: map[string]any{}})
}

func TestExecuteFlatArgumentWinsNameCollisionWithOption(t *testing.T) {
	cmd := contractEcho()
	cmd.OptionsSchema.Properties["id"] = &JSONSchema{Type: "string", Default: "default"}
	r := contractExecute(t, cmd, ExecuteOptions{Mode: ParseModeFlat, Params: map[string]any{"id": "41"}})
	contractEqual(t, r.Data, ParseResult{Args: map[string]any{"id": 41}, Options: map[string]any{"id": "default"}})
}

func TestExecuteFlatAcceptsKebabOptionAlongsideCanonicalArgument(t *testing.T) {
	r := contractExecute(t, contractEcho(), ExecuteOptions{Mode: ParseModeFlat, Params: map[string]any{"id": "2", "dry-run": "true"}})
	contractEqual(t, r.Data, ParseResult{Args: map[string]any{"id": 2}, Options: map[string]any{"dryRun": true}})
}

func TestExecuteFlatClosedSchemaReportsAdditionalKeysInOrder(t *testing.T) {
	cmd := contractEcho()
	cmd.OptionsSchema.AdditionalProperties = false
	r := contractExecute(t, cmd, ExecuteOptions{Mode: ParseModeFlat, Params: map[string]any{"z": true, "id": "1", "a": false}})
	contractFailure(t, r, "VALIDATION_ERROR")
	fields := r.Data.(map[string]any)["fieldErrors"].([]FieldError)
	if len(fields) != 2 || fields[0].Path != "a" || fields[1].Path != "z" || fields[0].Expected != "no additional properties" {
		t.Fatal(fields)
	}
}

func TestExecuteFlatNullableOptionExplicitNullBeatsDefault(t *testing.T) {
	cmd := contractEcho()
	cmd.OptionsSchema.Properties["limit"].Type = []string{"integer", "null"}
	r := contractExecute(t, cmd, ExecuteOptions{Mode: ParseModeFlat, Params: map[string]any{"limit": nil}, Defaults: map[string]int{"limit": 7}})
	contractEqual(t, r.Data, ParseResult{Args: map[string]any{}, Options: map[string]any{"limit": nil}})
}

func TestExecuteStructuredRejectsNestedUnknownKeyAtOriginalIndex(t *testing.T) {
	cmd := contractEcho()
	row := contractObject(map[string]*JSONSchema{"name": {Type: "string"}})
	row.AdditionalProperties = false
	cmd.OptionsSchema.Properties["rows"] = &JSONSchema{Type: "array", Items: row}
	rows := []any{map[string]any{"name": "ok"}, map[string]any{"other": 7}}
	r := contractExecute(t, cmd, ExecuteOptions{Mode: ParseModeSplit, Options: map[string]any{"rows": rows}})
	contractFailure(t, r, "VALIDATION_ERROR")
	fields := r.Data.(map[string]any)["fieldErrors"].([]FieldError)
	contractEqual(t, fields[0].Path, "rows.1.other")
}

func TestExecuteStructuredValidatesNestedDefaultsWithoutMutatingParams(t *testing.T) {
	cmd := contractEcho()
	cmd.OptionsSchema.Properties["job"] = contractObject(map[string]*JSONSchema{"retry": {Type: "integer", Default: 3}})
	job := map[string]any{}
	r := contractExecute(t, cmd, ExecuteOptions{Mode: ParseModeFlat, Params: map[string]any{"job": job}})
	contractEqual(t, r.Data, ParseResult{Args: map[string]any{}, Options: map[string]any{"job": map[string]any{"retry": 3}}})
	contractEqual(t, job, map[string]any{})
}

func TestExecuteTypedArrayCoercionDoesNotModifyCallerStorage(t *testing.T) {
	cmd := contractEcho()
	cmd.OptionsSchema.Properties["label"].Items.Type = "integer"
	labels := []string{"03", "09"}
	r := contractExecute(t, cmd, ExecuteOptions{Mode: ParseModeSplit, Options: map[string]any{"label": labels}})
	contractEqual(t, r.Data, ParseResult{Args: map[string]any{}, Options: map[string]any{"label": []any{3, 9}}})
	contractEqual(t, labels, []string{"03", "09"})
}

func TestExecuteCopiesRawArgvBeforeHandingItToCommand(t *testing.T) {
	argv := []string{"original"}
	cmd := &CommandDef{Handler: func(c *CommandContext) (any, error) { c.Argv[0] = "changed"; return c.Argv, nil }}
	r := contractExecute(t, cmd, ExecuteOptions{Argv: argv})
	contractEqual(t, r.Data, []string{"changed"})
	contractEqual(t, argv, []string{"original"})
}

func TestExecuteClonesNestedInitialVarsAcrossCalls(t *testing.T) {
	opts := ExecuteOptions{Vars: map[string]any{"job": map[string]any{"items": []string{"first"}}}}
	cmd := &CommandDef{Handler: func(c *CommandContext) (any, error) {
		items := c.Get("job").(map[string]any)["items"].([]string)
		original := items[0]
		items[0] = "changed"
		return original, nil
	}}
	for range 2 {
		contractEqual(t, contractExecute(t, cmd, opts).Data, "first")
	}
}

func TestExecuteInvalidInitialVarsStopBeforeArgvAndMiddleware(t *testing.T) {
	opts := ExecuteOptions{VarsSchema: contractObject(map[string]*JSONSchema{"attempt": {Type: "integer"}}), Vars: map[string]any{"attempt": "wrong"}, Argv: []string{"--bad"},
		Middlewares: []MiddlewareFunc{func(*Context, func() error) error { t.Fatal("unexpected middleware"); return nil }}}
	r := contractExecute(t, contractEcho(), opts)
	contractFailure(t, r, "VALIDATION_ERROR")
	fields := r.Data.(map[string]any)["fieldErrors"].([]FieldError)
	contractEqual(t, fields[0].Path, "attempt")
}

func TestExecuteMiddlewareAndHandlerParseSameEnvKeyIndependently(t *testing.T) {
	cmd := &CommandDef{EnvSchema: contractObject(map[string]*JSONSchema{"VALUE": {Type: "integer"}}),
		Handler: func(c *CommandContext) (any, error) { return []any{c.Get("raw"), c.Env["VALUE"]}, nil }}
	opts := ExecuteOptions{EnvSchema: contractObject(map[string]*JSONSchema{"VALUE": {Type: "string"}}), EnvSource: map[string]string{"VALUE": "007"},
		Middlewares: []MiddlewareFunc{func(c *Context, next func() error) error { c.Set("raw", c.Env["VALUE"]); return next() }}}
	contractEqual(t, contractExecute(t, cmd, opts).Data, []any{"007", 7})
}

func TestExecuteHandlerSetVisibleDuringMiddlewareUnwind(t *testing.T) {
	var observed any
	mw := func(c *Context, next func() error) error { err := next(); observed = c.Get("status"); return err }
	cmd := &CommandDef{Handler: func(c *CommandContext) (any, error) { c.Set("status", "committed"); return nil, nil }}
	r := contractExecute(t, cmd, ExecuteOptions{Middlewares: []MiddlewareFunc{mw}})
	if !r.OK || observed != "committed" {
		t.Fatalf("result %#v, observation %v", r, observed)
	}
}

func TestExecuteBlankCommandPathFallsBackToDefinition(t *testing.T) {
	cmd := &CommandDef{Name: "project list", Handler: func(c *CommandContext) (any, error) { return c.Command, nil }}
	contractEqual(t, contractExecute(t, cmd, ExecuteOptions{Command: "  "}).Data, "project list")
}

func TestExecuteTypedNilResultBecomesQuietSuccess(t *testing.T) {
	cmd := &CommandDef{Handler: func(*CommandContext) (any, error) { return (*Result)(nil), nil }}
	contractEqual(t, contractExecute(t, cmd, ExecuteOptions{}), &Result{OK: true})
}

func TestExecuteResultByValueRetainsExitCodeAndCTA(t *testing.T) {
	value := Result{OK: true, Data: false, ExitCode: 8, CTA: &CTABlock{Commands: []any{"retry"}}}
	cmd := &CommandDef{Handler: func(*CommandContext) (any, error) { return value, nil }}
	contractEqual(t, contractExecute(t, cmd, ExecuteOptions{}), &value)
}

func TestExecuteWrappedIncurErrorOverridesPartialData(t *testing.T) {
	failure := NewIncurError(IncurErrorOptions{Code: "BUSY", Message: "later", Retryable: true, ExitCode: 17})
	cmd := &CommandDef{Handler: func(*CommandContext) (any, error) { return "partial", fmt.Errorf("outer: %w", failure) }}
	r := contractExecute(t, cmd, ExecuteOptions{})
	contractEqual(t, r, &Result{Error: &CommandError{Code: "BUSY", Message: "later", Retryable: true}, ExitCode: 17})
}

func TestExecuteWrappedValidationErrorKeepsFieldMetadata(t *testing.T) {
	fields := []FieldError{{Path: "id", Expected: "integer", Received: "string", Message: "bad id"}}
	failure := &ValidationError{Message: "rejected", FieldErrors: fields}
	cmd := &CommandDef{Handler: func(*CommandContext) (any, error) { return nil, fmt.Errorf("outer: %w", failure) }}
	r := contractExecute(t, cmd, ExecuteOptions{})
	contractFailure(t, r, "VALIDATION_ERROR")
	contractEqual(t, r.Data, map[string]any{"fieldErrors": fields})
	contractEqual(t, r.Error.Message, "rejected")
}

func TestExecuteWrappedParseErrorKeepsPublicMessage(t *testing.T) {
	failure := NewParseError(ParseErrorOptions{Message: "bad payload", Cause: errors.New("inner")})
	cmd := &CommandDef{Handler: func(*CommandContext) (any, error) { return nil, fmt.Errorf("outer: %w", failure) }}
	r := contractExecute(t, cmd, ExecuteOptions{})
	contractFailure(t, r, "PARSE_ERROR")
	contractEqual(t, r.Error.Message, "bad payload")
}

func TestExecuteMiddlewareReturningWithoutNextProducesEmptySuccess(t *testing.T) {
	cmd := &CommandDef{Handler: func(*CommandContext) (any, error) { t.Fatal("handler should not run"); return nil, nil }}
	opts := ExecuteOptions{Middlewares: []MiddlewareFunc{func(*Context, func() error) error { return nil }}}
	contractEqual(t, contractExecute(t, cmd, opts), &Result{OK: true})
}
