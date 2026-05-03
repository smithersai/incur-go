package incur

import "fmt"

// FieldError represents a single field-level validation error.
type FieldError struct {
	// Path is the field path that failed validation (e.g. "user.email").
	Path string `json:"path"`
	// Expected is the expected value or type.
	Expected string `json:"expected"`
	// Received is the value that was actually received.
	Received string `json:"received"`
	// Message is a human-readable validation message.
	Message string `json:"message"`
}

// IncurError is the primary CLI error type with a machine-readable code,
// optional hint, retryable flag, and configurable exit code.
type IncurError struct {
	// Code is a machine-readable error code (e.g. "NOT_AUTHENTICATED").
	Code string
	// Message is a short, human-readable error message.
	Message string
	// Hint is an optional actionable hint for the user.
	Hint string
	// Retryable indicates whether the operation can be retried.
	Retryable bool
	// ExitCode, when non-zero, overrides the default exit code of 1.
	ExitCode int
	// cause is the underlying error, if any.
	cause error
}

// IncurErrorOptions holds the parameters for constructing an IncurError.
type IncurErrorOptions struct {
	Code      string
	Message   string
	Hint      string
	Retryable bool
	ExitCode  int
	Cause     error
}

// NewIncurError constructs an IncurError from the given options.
func NewIncurError(opts IncurErrorOptions) *IncurError {
	return &IncurError{
		Code:      opts.Code,
		Message:   opts.Message,
		Hint:      opts.Hint,
		Retryable: opts.Retryable,
		ExitCode:  opts.ExitCode,
		cause:     opts.Cause,
	}
}

// Error returns a human-readable representation. When a cause is present,
// its message is appended as a "Details:" section, mirroring the TypeScript
// BaseError behavior.
func (e *IncurError) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s\n\nDetails: %s", e.Message, e.cause.Error())
	}
	return e.Message
}

// Unwrap returns the underlying cause, enabling errors.Is/errors.As chain
// traversal.
func (e *IncurError) Unwrap() error {
	return e.cause
}

// ValidationError represents a validation failure, optionally carrying
// per-field error details.
type ValidationError struct {
	// Message is a short, human-readable error message.
	Message string
	// FieldErrors holds per-field validation error details.
	FieldErrors []FieldError
	// cause is the underlying error, if any.
	cause error
}

// ValidationErrorOptions holds the parameters for constructing a
// ValidationError.
type ValidationErrorOptions struct {
	Message     string
	FieldErrors []FieldError
	Cause       error
}

// NewValidationError constructs a ValidationError from the given options.
func NewValidationError(opts ValidationErrorOptions) *ValidationError {
	return &ValidationError{
		Message:     opts.Message,
		FieldErrors: opts.FieldErrors,
		cause:       opts.Cause,
	}
}

// Error returns a human-readable representation. When a cause is present,
// its message is appended as a "Details:" section.
func (e *ValidationError) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s\n\nDetails: %s", e.Message, e.cause.Error())
	}
	return e.Message
}

// Unwrap returns the underlying cause, enabling errors.Is/errors.As chain
// traversal.
func (e *ValidationError) Unwrap() error {
	return e.cause
}

// ParseError represents an argument-parsing failure (unknown flags, missing
// values, etc.).
type ParseError struct {
	// Message is a short, human-readable error message.
	Message string
	// cause is the underlying error, if any.
	cause error
}

// ParseErrorOptions holds the parameters for constructing a ParseError.
type ParseErrorOptions struct {
	Message string
	Cause   error
}

// NewParseError constructs a ParseError from the given options.
func NewParseError(opts ParseErrorOptions) *ParseError {
	return &ParseError{
		Message: opts.Message,
		cause:   opts.Cause,
	}
}

// Error returns a human-readable representation. When a cause is present,
// its message is appended as a "Details:" section.
func (e *ParseError) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s\n\nDetails: %s", e.Message, e.cause.Error())
	}
	return e.Message
}

// Unwrap returns the underlying cause, enabling errors.Is/errors.As chain
// traversal.
func (e *ParseError) Unwrap() error {
	return e.cause
}
