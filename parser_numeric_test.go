package incur

import (
	"errors"
	"math"
	"testing"
)

func TestNumericConstraints(t *testing.T) {
	const boundary int64 = 1 << 53
	for _, tc := range []struct {
		name             string
		value, candidate any
		match            bool
	}{
		{"adjacent signed", boundary + 1, boundary, false},
		{"adjacent unsigned", uint64(math.MaxUint64), uint64(math.MaxUint64 - 1), false},
		{"mixed rounded", boundary + 1, float64(boundary), false},
		{"mixed upper bound", float64(1 << 64), uint64(math.MaxUint64), false},
		{"exact large integer", boundary + 1, uint64(boundary + 1), true},
		{"exact float", float64(boundary), boundary, true},
		{"small integer", int8(-7), float32(-7), true},
		{"fraction", float32(1.5), 1.5, true},
		{"string", "7", 7, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, schema := range []*JSONSchema{{Const: tc.candidate}, {Enum: []any{tc.candidate}}} {
				_, errs := validateValue(schema, tc.value, "id")
				if (len(errs) == 0) != tc.match {
					t.Errorf("value %v, schema %+v, want match %t, got errors %v", tc.value, schema, tc.match, errs)
				}
			}
		})
	}
}

func TestNonFiniteNumbers(t *testing.T) {
	schema := &JSONSchema{Type: "number"}
	opts := ParseOptions{Options: &JSONSchema{Type: "object", Properties: map[string]*JSONSchema{"amount": schema}}}
	for _, raw := range []string{"NaN", "+Inf", "-Infinity"} {
		_, err := Parse([]string{"--amount=" + raw}, opts)
		var validation *ValidationError
		if !errors.As(err, &validation) || len(validation.FieldErrors) != 1 || validation.FieldErrors[0].Path != "amount" {
			t.Errorf("%q: got %v, want amount validation error", raw, err)
		}
	}
	for _, value := range []any{math.NaN(), math.Inf(1), float32(math.Inf(-1)), float32(math.NaN())} {
		if _, errs := validateValue(schema, value, "amount"); len(errs) == 0 {
			t.Errorf("accepted %T(%v)", value, value)
		}
	}
}
