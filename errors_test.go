package incur

import (
	"errors"
	"fmt"
	"testing"
)

// ---------------------------------------------------------------------------
// IncurError
// ---------------------------------------------------------------------------

func TestIncurError_Construction(t *testing.T) {
	tests := []struct {
		name      string
		opts      IncurErrorOptions
		wantCode  string
		wantMsg   string
		wantHint  string
		wantRetry bool
		wantExit  int
	}{
		{
			name: "minimal",
			opts: IncurErrorOptions{
				Code:    "NOT_FOUND",
				Message: "resource not found",
			},
			wantCode:  "NOT_FOUND",
			wantMsg:   "resource not found",
			wantHint:  "",
			wantRetry: false,
			wantExit:  0,
		},
		{
			name: "all fields",
			opts: IncurErrorOptions{
				Code:      "NOT_AUTHENTICATED",
				Message:   "you must log in",
				Hint:      "run `incur login`",
				Retryable: true,
				ExitCode:  42,
			},
			wantCode:  "NOT_AUTHENTICATED",
			wantMsg:   "you must log in",
			wantHint:  "run `incur login`",
			wantRetry: true,
			wantExit:  42,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewIncurError(tt.opts)
			if err.Code != tt.wantCode {
				t.Errorf("Code = %q, want %q", err.Code, tt.wantCode)
			}
			if err.Message != tt.wantMsg {
				t.Errorf("Message = %q, want %q", err.Message, tt.wantMsg)
			}
			if err.Hint != tt.wantHint {
				t.Errorf("Hint = %q, want %q", err.Hint, tt.wantHint)
			}
			if err.Retryable != tt.wantRetry {
				t.Errorf("Retryable = %v, want %v", err.Retryable, tt.wantRetry)
			}
			if err.ExitCode != tt.wantExit {
				t.Errorf("ExitCode = %d, want %d", err.ExitCode, tt.wantExit)
			}
		})
	}
}

func TestIncurError_Error(t *testing.T) {
	tests := []struct {
		name string
		opts IncurErrorOptions
		want string
	}{
		{
			name: "without cause",
			opts: IncurErrorOptions{Code: "ERR", Message: "something broke"},
			want: "something broke",
		},
		{
			name: "with cause",
			opts: IncurErrorOptions{
				Code:    "ERR",
				Message: "something broke",
				Cause:   fmt.Errorf("disk full"),
			},
			want: "something broke\n\nDetails: disk full",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewIncurError(tt.opts)
			if got := err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIncurError_Unwrap(t *testing.T) {
	t.Run("nil cause", func(t *testing.T) {
		err := NewIncurError(IncurErrorOptions{Code: "X", Message: "x"})
		if err.Unwrap() != nil {
			t.Error("expected nil Unwrap")
		}
	})

	t.Run("with cause", func(t *testing.T) {
		cause := fmt.Errorf("root cause")
		err := NewIncurError(IncurErrorOptions{Code: "X", Message: "x", Cause: cause})
		if err.Unwrap() != cause {
			t.Error("Unwrap did not return the cause")
		}
	})
}

func TestIncurError_ErrorsIs(t *testing.T) {
	root := fmt.Errorf("root")
	mid := NewIncurError(IncurErrorOptions{Code: "MID", Message: "mid", Cause: root})
	top := NewIncurError(IncurErrorOptions{Code: "TOP", Message: "top", Cause: mid})

	if !errors.Is(top, mid) {
		t.Error("errors.Is(top, mid) should be true")
	}
	if !errors.Is(top, root) {
		t.Error("errors.Is(top, root) should be true through chain")
	}
}

func TestIncurError_ErrorsAs(t *testing.T) {
	root := fmt.Errorf("root")
	mid := NewValidationError(ValidationErrorOptions{Message: "validation failed", Cause: root})
	top := NewIncurError(IncurErrorOptions{Code: "TOP", Message: "top", Cause: mid})

	var ve *ValidationError
	if !errors.As(top, &ve) {
		t.Fatal("errors.As should find ValidationError in chain")
	}
	if ve.Message != "validation failed" {
		t.Errorf("Message = %q, want %q", ve.Message, "validation failed")
	}
}

// ---------------------------------------------------------------------------
// ValidationError
// ---------------------------------------------------------------------------

func TestValidationError_Construction(t *testing.T) {
	tests := []struct {
		name           string
		opts           ValidationErrorOptions
		wantMsg        string
		wantFieldCount int
	}{
		{
			name:           "no field errors",
			opts:           ValidationErrorOptions{Message: "invalid input"},
			wantMsg:        "invalid input",
			wantFieldCount: 0,
		},
		{
			name: "with field errors",
			opts: ValidationErrorOptions{
				Message: "invalid input",
				FieldErrors: []FieldError{
					{Path: "name", Expected: "string", Received: "number", Message: "must be a string"},
					{Path: "age", Expected: "number", Received: "string", Message: "must be a number"},
				},
			},
			wantMsg:        "invalid input",
			wantFieldCount: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewValidationError(tt.opts)
			if err.Message != tt.wantMsg {
				t.Errorf("Message = %q, want %q", err.Message, tt.wantMsg)
			}
			if len(err.FieldErrors) != tt.wantFieldCount {
				t.Errorf("len(FieldErrors) = %d, want %d", len(err.FieldErrors), tt.wantFieldCount)
			}
		})
	}
}

func TestValidationError_FieldErrorContent(t *testing.T) {
	fe := FieldError{
		Path:     "email",
		Expected: "valid email",
		Received: "not-an-email",
		Message:  "invalid email address",
	}
	err := NewValidationError(ValidationErrorOptions{
		Message:     "validation failed",
		FieldErrors: []FieldError{fe},
	})
	got := err.FieldErrors[0]
	if got.Path != fe.Path {
		t.Errorf("Path = %q, want %q", got.Path, fe.Path)
	}
	if got.Expected != fe.Expected {
		t.Errorf("Expected = %q, want %q", got.Expected, fe.Expected)
	}
	if got.Received != fe.Received {
		t.Errorf("Received = %q, want %q", got.Received, fe.Received)
	}
	if got.Message != fe.Message {
		t.Errorf("Message = %q, want %q", got.Message, fe.Message)
	}
}

func TestValidationError_Error(t *testing.T) {
	tests := []struct {
		name string
		opts ValidationErrorOptions
		want string
	}{
		{
			name: "without cause",
			opts: ValidationErrorOptions{Message: "bad input"},
			want: "bad input",
		},
		{
			name: "with cause",
			opts: ValidationErrorOptions{
				Message: "bad input",
				Cause:   fmt.Errorf("schema mismatch"),
			},
			want: "bad input\n\nDetails: schema mismatch",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewValidationError(tt.opts)
			if got := err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestValidationError_Unwrap(t *testing.T) {
	t.Run("nil cause", func(t *testing.T) {
		err := NewValidationError(ValidationErrorOptions{Message: "x"})
		if err.Unwrap() != nil {
			t.Error("expected nil Unwrap")
		}
	})

	t.Run("with cause", func(t *testing.T) {
		cause := fmt.Errorf("root")
		err := NewValidationError(ValidationErrorOptions{Message: "x", Cause: cause})
		if err.Unwrap() != cause {
			t.Error("Unwrap did not return the cause")
		}
	})
}

func TestValidationError_ErrorsIs(t *testing.T) {
	root := fmt.Errorf("root")
	top := NewValidationError(ValidationErrorOptions{Message: "top", Cause: root})

	if !errors.Is(top, root) {
		t.Error("errors.Is should find root through ValidationError")
	}
}

func TestValidationError_ErrorsAs(t *testing.T) {
	inner := NewParseError(ParseErrorOptions{Message: "parse fail"})
	top := NewValidationError(ValidationErrorOptions{Message: "validation", Cause: inner})

	var pe *ParseError
	if !errors.As(top, &pe) {
		t.Fatal("errors.As should find ParseError in chain")
	}
	if pe.Message != "parse fail" {
		t.Errorf("Message = %q, want %q", pe.Message, "parse fail")
	}
}

// ---------------------------------------------------------------------------
// ParseError
// ---------------------------------------------------------------------------

func TestParseError_Construction(t *testing.T) {
	err := NewParseError(ParseErrorOptions{Message: "unknown flag --foo"})
	if err.Message != "unknown flag --foo" {
		t.Errorf("Message = %q, want %q", err.Message, "unknown flag --foo")
	}
}

func TestParseError_Error(t *testing.T) {
	tests := []struct {
		name string
		opts ParseErrorOptions
		want string
	}{
		{
			name: "without cause",
			opts: ParseErrorOptions{Message: "unknown flag"},
			want: "unknown flag",
		},
		{
			name: "with cause",
			opts: ParseErrorOptions{
				Message: "unknown flag",
				Cause:   fmt.Errorf("no such flag: --verbose"),
			},
			want: "unknown flag\n\nDetails: no such flag: --verbose",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := NewParseError(tt.opts)
			if got := err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestParseError_Unwrap(t *testing.T) {
	t.Run("nil cause", func(t *testing.T) {
		err := NewParseError(ParseErrorOptions{Message: "x"})
		if err.Unwrap() != nil {
			t.Error("expected nil Unwrap")
		}
	})

	t.Run("with cause", func(t *testing.T) {
		cause := fmt.Errorf("root")
		err := NewParseError(ParseErrorOptions{Message: "x", Cause: cause})
		if err.Unwrap() != cause {
			t.Error("Unwrap did not return the cause")
		}
	})
}

func TestParseError_ErrorsIs(t *testing.T) {
	root := fmt.Errorf("root")
	top := NewParseError(ParseErrorOptions{Message: "top", Cause: root})

	if !errors.Is(top, root) {
		t.Error("errors.Is should find root through ParseError")
	}
}

func TestParseError_ErrorsAs(t *testing.T) {
	inner := NewIncurError(IncurErrorOptions{Code: "INNER", Message: "inner"})
	top := NewParseError(ParseErrorOptions{Message: "parse", Cause: inner})

	var ie *IncurError
	if !errors.As(top, &ie) {
		t.Fatal("errors.As should find IncurError in chain")
	}
	if ie.Code != "INNER" {
		t.Errorf("Code = %q, want %q", ie.Code, "INNER")
	}
}

// ---------------------------------------------------------------------------
// error interface compliance (compile-time checks)
// ---------------------------------------------------------------------------

var (
	_ error = (*IncurError)(nil)
	_ error = (*ValidationError)(nil)
	_ error = (*ParseError)(nil)
)

// ---------------------------------------------------------------------------
// Deep chain traversal
// ---------------------------------------------------------------------------

func TestDeepChainTraversal(t *testing.T) {
	// Build a 3-level chain: ParseError -> ValidationError -> IncurError -> fmt.Errorf
	root := fmt.Errorf("disk full")
	l1 := NewIncurError(IncurErrorOptions{Code: "IO", Message: "io error", Cause: root})
	l2 := NewValidationError(ValidationErrorOptions{Message: "validation failed", Cause: l1})
	l3 := NewParseError(ParseErrorOptions{Message: "parse failed", Cause: l2})

	// errors.Is finds the root sentinel through the full chain
	if !errors.Is(l3, root) {
		t.Error("errors.Is should find root through 3-level chain")
	}

	// errors.As finds each intermediate type
	var ie *IncurError
	if !errors.As(l3, &ie) {
		t.Fatal("errors.As should find IncurError in 3-level chain")
	}
	if ie.Code != "IO" {
		t.Errorf("Code = %q, want %q", ie.Code, "IO")
	}

	var ve *ValidationError
	if !errors.As(l3, &ve) {
		t.Fatal("errors.As should find ValidationError in 3-level chain")
	}
	if ve.Message != "validation failed" {
		t.Errorf("Message = %q, want %q", ve.Message, "validation failed")
	}

	// Error() recursively expands causes via their own Error() methods
	want := "parse failed\n\nDetails: validation failed\n\nDetails: io error\n\nDetails: disk full"
	if got := l3.Error(); got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}
