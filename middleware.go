// middleware.go defines middleware types and chain composition for command execution.
package incur

// Context is shared state available to middleware handlers.
type Context struct {
	// Agent indicates whether output is being consumed by an agent.
	Agent bool
	// Command is the resolved command path.
	Command string
	// DisplayName is the invoked binary name (e.g. alias).
	DisplayName string
	// Env holds parsed CLI-level environment variables.
	Env map[string]any
	// Format is the resolved output format (e.g. "toon", "json").
	Format string
	// FormatExplicit indicates whether the output format was explicitly requested.
	FormatExplicit bool
	// Name is the CLI name.
	Name string
	// Version is the CLI version string.
	Version string
	// Vars holds middleware-scoped variables.
	Vars map[string]any

	vars   map[string]any
	result *Result
}

// MiddlewareFunc wraps command execution with before/after behavior.
type MiddlewareFunc func(ctx *Context, next func() error) error

// CTABlock represents suggested follow-up commands for a result.
type CTABlock struct {
	// Commands is a list of suggested commands.
	Commands []any `json:"commands"`
	// Description is an optional human-readable CTA label.
	Description string `json:"description,omitempty"`
}

// CommandError is the structured error envelope for command results.
type CommandError struct {
	// Code is a machine-readable error code.
	Code string `json:"code"`
	// Message is a human-readable error message.
	Message string `json:"message"`
	// Retryable indicates whether retrying may succeed.
	Retryable bool `json:"retryable,omitempty"`
}

// Result is the normalized output shape used by command execution.
type Result struct {
	// OK indicates successful execution.
	OK bool
	// Data is the successful payload when OK is true.
	Data any
	// Error contains structured error information when OK is false.
	Error *CommandError
	// CTA contains optional command suggestions.
	CTA *CTABlock
	// Stream is an optional stream payload for streaming commands.
	Stream <-chan any
	// ExitCode is an optional process exit override for error results.
	ExitCode int
	// cause is the error middleware returned after a stream, kept so callers can match it.
	cause error
}

// ErrorOpts configures a middleware error result.
type ErrorOpts struct {
	// Code is a machine-readable error code.
	Code string
	// Message is a human-readable error message.
	Message string
	// Retryable indicates whether retrying may succeed.
	Retryable bool
	// CTA contains optional command suggestions.
	CTA *CTABlock
	// ExitCode overrides the default exit code when non-zero.
	ExitCode int
}

// ComposeMiddleware composes middleware around a final command function.
// The first middleware in the slice is the outermost wrapper.
func ComposeMiddleware(middlewares []MiddlewareFunc, final func() error) func() error {
	return ComposeMiddlewareWithContext(&Context{}, middlewares, final)
}

// ComposeMiddlewareWithContext composes middleware around a final command
// function using the provided context.
func ComposeMiddlewareWithContext(ctx *Context, middlewares []MiddlewareFunc, final func() error) func() error {
	if ctx == nil {
		ctx = &Context{}
	}
	if final == nil {
		final = func() error { return nil }
	}

	composed := func() error {
		if ctx.result != nil {
			return nil
		}
		return final()
	}

	for i := len(middlewares) - 1; i >= 0; i-- {
		mw := middlewares[i]
		next := composed
		composed = func() error {
			if ctx.result != nil {
				return nil
			}
			if mw == nil {
				return next()
			}
			return mw(ctx, func() error {
				if ctx.result != nil {
					return nil
				}
				return next()
			})
		}
	}

	return composed
}

// Set stores a middleware-scoped variable for downstream handlers.
func (ctx *Context) Set(key string, value any) {
	if ctx.vars == nil {
		if ctx.Vars != nil {
			ctx.vars = ctx.Vars
		} else {
			ctx.vars = map[string]any{}
		}
	}
	if ctx.Vars == nil {
		ctx.Vars = ctx.vars
	}
	ctx.vars[key] = value
	ctx.Vars[key] = value
}

// Get returns a middleware-scoped variable set by upstream handlers.
func (ctx *Context) Get(key string) any {
	vars := ctx.vars
	if vars == nil {
		vars = ctx.Vars
	}
	if vars == nil {
		return nil
	}
	return vars[key]
}

// Error creates and stores an error result that can short-circuit middleware.
func (ctx *Context) Error(opts ErrorOpts) *Result {
	result := &Result{
		OK: false,
		Error: &CommandError{
			Code:      opts.Code,
			Message:   opts.Message,
			Retryable: opts.Retryable,
		},
		CTA:      opts.CTA,
		ExitCode: opts.ExitCode,
	}
	ctx.result = result
	return result
}
