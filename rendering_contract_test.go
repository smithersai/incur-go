package incur

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"strings"
	"testing"
	"time"
)

func contractFormat(t *testing.T, value any, format Format) string {
	t.Helper()
	got, err := FormatValue(value, format)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func contractRender(r *Result, flags builtinFlags) (string, error) {
	var output bytes.Buffer
	err := New("app").writeResult(&output, r, flags, false, OutputPolicyAll, "team list", 1250*time.Microsecond, "tool")
	return output.String(), err
}

func contractStream(items ...any) *Result {
	stream := make(chan any, len(items))
	for _, item := range items {
		stream <- item
	}
	close(stream)
	return &Result{OK: true, Stream: stream}
}

func TestJSONLByteSliceStaysOneBase64Record(t *testing.T) {
	contractEqual(t, contractFormat(t, []byte{0, 1, 2}, FormatJSONL), `"AAEC"`)
}

func TestJSONLArrayPointerExpandsIntoRecordsWithoutTrailingSeparator(t *testing.T) {
	values := [3]any{false, nil, []int{1, 2}}
	contractEqual(t, contractFormat(t, &values, FormatJSONL), "false\nnull\n[1,2]")
}

func TestJSONLStringRecordsPreserveEmbeddedNewlinesAndJSONText(t *testing.T) {
	got := contractFormat(t, []string{"x\ny", `{"a":1}`}, FormatJSONL)
	contractEqual(t, got, `"x\ny"`+"\n"+`"{\"a\":1}"`)
}

func TestJSONLInvalidLaterRecordReportsIndexWithoutPartialOutput(t *testing.T) {
	got, err := FormatValue([]any{"good", math.Inf(1), "end"}, FormatJSONL)
	var unsupported *json.UnsupportedValueError
	if got != "" || !errors.As(err, &unsupported) || !strings.Contains(err.Error(), "jsonl line 1") {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestJSONMarshallingPreservesUnsupportedTypeCause(t *testing.T) {
	got, err := FormatValue(map[string]any{"bad": make(chan int)}, FormatJSON)
	var unsupported *json.UnsupportedTypeError
	if got != "" || !errors.As(err, &unsupported) || unsupported.Type.String() != "chan int" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestMarkdownColumnarNullDoesNotEraseZeroOrFalse(t *testing.T) {
	rows := []map[string]any{{"v": nil}, {"v": false}, {"v": 0}}
	got := contractFormat(t, rows, FormatMarkdown)
	contractEqual(t, got, "| v     |\n|-------|\n|       |\n| false |\n| 0     |")
}

func TestFormatterRejectsUnknownFormatRatherThanUsingDefault(t *testing.T) {
	got, err := FormatValue(42, Format("xml"))
	if got != "" || err == nil || err.Error() != `unsupported format "xml"` {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestAgentCTAForScalarKeepsFalsePayloadAndExternalCommand(t *testing.T) {
	r := &Result{OK: true, Data: false, CTA: &CTABlock{Commands: []any{map[string]any{"command": "other run", "prefix": false}}}}
	got, err := contractRender(r, builtinFlags{format: FormatJSONL})
	if err != nil {
		t.Fatal(err)
	}
	contractEqual(t, got, `{"cta":{"commands":[{"command":"other run"}],"description":"Suggested command:"},"data":false}`+"\n")
}

func TestAgentCTAMergeDoesNotReplaceCallerOwnedField(t *testing.T) {
	payload := map[string]any{"cta": "original", "id": 9}
	r := &Result{OK: true, Data: payload, CTA: &CTABlock{Commands: []any{"next"}}}
	got, err := contractRender(r, builtinFlags{format: FormatJSONL})
	if err != nil || !strings.Contains(got, `"command":"tool next"`) || strings.Contains(got, "original") {
		t.Fatalf("got %q, %v", got, err)
	}
	contractEqual(t, payload, map[string]any{"cta": "original", "id": 9})
}

func TestFullOutputFilterLeavesOriginalPayloadAvailableToOtherConsumers(t *testing.T) {
	r := &Result{OK: true, Data: map[string]any{"id": 3, "name": "demo"}}
	got, err := contractRender(r, builtinFlags{format: FormatJSONL, fullOutput: true, filter: "id"})
	if err != nil || strings.Contains(got, "demo") || !strings.Contains(got, "3") {
		t.Fatalf("got %q, %v", got, err)
	}
	contractEqual(t, r.Data, map[string]any{"id": 3, "name": "demo"})
}

func TestFailureIgnoresOutputFilterAndKeepsFieldDetails(t *testing.T) {
	r := &Result{Error: &CommandError{Code: "INVALID", Message: "fix it"}, Data: map[string]any{"path": "job.id"}}
	got, err := contractRender(r, builtinFlags{format: FormatJSONL, filter: "other"})
	if err == nil || err.Error() != "fix it" {
		t.Fatalf("expected failure, got %v", err)
	}
	contractEqual(t, got, `{"data":{"path":"job.id"},"error":{"code":"INVALID","message":"fix it"},"meta":{"command":"team list","duration":"1ms"},"ok":false}`+"\n")
}

func TestDeprecatedWarningsDeduplicateAliasesAndFollowEncounterOrder(t *testing.T) {
	cmd := &CommandDef{Alias: map[string]string{"legacyName": "l", "old": "o"}, OptionsSchema: contractObject(map[string]*JSONSchema{"legacyName": {Deprecated: true}, "old": {Deprecated: true}})}
	var output bytes.Buffer
	warnDeprecatedOptions(&output, cmd, []string{"-ool", "--old", "--legacy-name=value"}, true)
	contractEqual(t, output.String(), "Warning: --old is deprecated\nWarning: --legacy-name is deprecated\n")
}

func TestEmptyJSONLStreamEmitsOneCompletionRecord(t *testing.T) {
	got, err := contractRender(contractStream(), builtinFlags{format: FormatJSONL})
	if err != nil {
		t.Fatal(err)
	}
	contractEqual(t, got, `{"meta":{"command":"team list","duration":"1ms"},"type":"done"}`+"\n")
}

func TestBufferedJSONEmptyStreamReturnsArrayInsteadOfNull(t *testing.T) {
	got, err := contractRender(contractStream(), builtinFlags{format: FormatJSON, formatExplicit: true})
	if err != nil {
		t.Fatal(err)
	}
	contractEqual(t, got, "[]\n")
}

func TestJSONLStreamDistinguishesNullPayloadFromCompletion(t *testing.T) {
	got, err := contractRender(contractStream(nil), builtinFlags{format: FormatJSONL})
	if err != nil {
		t.Fatal(err)
	}
	contractEqual(t, got, `{"data":null,"type":"chunk"}`+"\n"+`{"meta":{"command":"team list","duration":"1ms"},"type":"done"}`+"\n")
}

func TestJSONLStreamMergesSequentialTerminalCTAsInOrder(t *testing.T) {
	first := Result{OK: true, CTA: &CTABlock{Commands: []any{"a"}}}
	second := &Result{OK: true, CTA: &CTABlock{Description: "Continue", Commands: []any{"b"}}}
	r := contractStream(first, second)
	got, err := contractRender(r, builtinFlags{format: FormatJSONL})
	if err != nil {
		t.Fatal(err)
	}
	contractEqual(t, got, `{"meta":{"command":"team list","cta":{"commands":[{"command":"tool a"},{"command":"tool b"}],"description":"Continue"},"duration":"1ms"},"type":"done"}`+"\n")
}

func TestStreamLastNonzeroExitCodeSurvivesEmptySuccess(t *testing.T) {
	r := contractStream(Result{OK: true, ExitCode: 2}, Result{OK: true, ExitCode: 7}, Result{OK: true})
	_, err := contractRender(r, builtinFlags{format: FormatJSONL})
	if err != nil || r.ExitCode != 7 {
		t.Fatalf("exit %d, %v", r.ExitCode, err)
	}
}

func TestStreamJSONLSerializationFailureStopsBeforeDone(t *testing.T) {
	got, err := contractRender(contractStream("ok", math.NaN(), "ignored"), builtinFlags{format: FormatJSONL})
	var unsupported *json.UnsupportedValueError
	if !errors.As(err, &unsupported) {
		t.Fatal(err)
	}
	contractEqual(t, got, `{"data":"ok","type":"chunk"}`+"\n")
}

func TestStreamRetryableFailureCarriesExitCodeAndStopsSuccessMetadata(t *testing.T) {
	failure := Result{Error: &CommandError{Code: "BUSY", Message: "retry", Retryable: true}, ExitCode: 23}
	got, err := contractRender(contractStream(failure, "ignored"), builtinFlags{format: FormatJSONL})
	var typed *IncurError
	if !errors.As(err, &typed) || !typed.Retryable || typed.ExitCode != 23 || typed.Code != "BUSY" {
		t.Fatalf("error %#v", err)
	}
	contractEqual(t, got, `{"error":{"code":"BUSY","message":"retry","retryable":true},"type":"error"}`+"\n")
}

func TestStreamStartupFailureDoesNotFallBackToOrdinaryHandler(t *testing.T) {
	cmd := &CommandDef{
		Handler: func(*CommandContext) (any, error) { return "wrong handler", nil },
		StreamHandler: func(*CommandContext) (<-chan any, error) {
			return nil, NewIncurError(IncurErrorOptions{Code: "OFFLINE", Message: "unavailable", ExitCode: 4})
		},
	}
	r := contractExecute(t, cmd, ExecuteOptions{})
	contractEqual(t, r, &Result{Error: &CommandError{Code: "OFFLINE", Message: "unavailable"}, ExitCode: 4})
}
