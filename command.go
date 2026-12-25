// command.go implements the command execution engine for incur CLIs.
package incur

import (
	"errors"
	"fmt"
	"strings"
)

// CommandHandler executes a command and returns either raw data or *Result.
type CommandHandler func(ctx *CommandContext) (any, error)

// StreamHandler executes a streaming command.
// Stream items may be payload values, Result terminal values, or errors.
type StreamHandler func(ctx *CommandContext) (<-chan any, error)

// Example documents a command invocation.
type Example struct {
	// Description explains the example.
	Description string
	// Command is the example command line.
	Command string
}

// CommandDef describes a leaf command.
type CommandDef struct {
	// Name is the command path or final command segment.
	Name string
	// Description is shown in help, completions, skills, and manifests.
	Description string
	// ArgsSchema validates positional arguments.
	ArgsSchema *JSONSchema
	// OptionsSchema validates named options.
	OptionsSchema *JSONSchema
	// EnvSchema validates environment variables.
	EnvSchema *JSONSchema
	// OutputSchema describes returned data.
	OutputSchema *JSONSchema
	// Format is the command-level default output format.
	Format Format
	// VarsSchema describes middleware vars produced before handler execution.
	VarsSchema *JSONSchema
	// Alias maps option names to short aliases.
	Alias map[string]string
	// Aliases are alternate command names.
	Aliases []string
	// Usage overrides generated usage text in help output.
	Usage string
	// Hint is shown after command help.
	Hint string
	// Examples are rendered in help and skills.
	Examples []Example
	// Middleware runs around this command after CLI-level middleware.
	Middleware []MiddlewareFunc
	// Handler executes a non-streaming command.
	Handler CommandHandler
	// StreamHandler executes a streaming command.
	StreamHandler StreamHandler
	// FetchHandler marks this command as a fetch gateway when set by OpenAPI/fetch integrations.
	FetchHandler any
	// FetchBasePath is prepended to fetch gateway request paths.
	FetchBasePath string
	// OutputPolicy controls when successful data is printed.
	OutputPolicy OutputPolicy
}

// ParseMode selects how Execute interprets input.
type ParseMode string

const (
	// ParseModeArgv parses both positional args and options from argv tokens.
	ParseModeArgv ParseMode = "argv"
	// ParseModeSplit uses positional args from Args and options from Options.
	ParseModeSplit ParseMode = "split"
	// ParseModeFlat splits Params into args and options by schema membership.
	ParseModeFlat ParseMode = "flat"
)

// ExecuteOptions configures command execution.
type ExecuteOptions struct {
	// Mode controls how inputs are parsed.
	Mode ParseMode
	// Argv is used by ParseModeArgv.
	Argv []string
	// Args is used by ParseModeSplit.
	Args []string
	// Options are raw options used by ParseModeSplit.
	Options map[string]any
	// Params are flat parameters used by ParseModeFlat.
	Params map[string]any
	// Defaults are option defaults from config files.
	Defaults any
	// EnvSource overrides process environment values.
	EnvSource map[string]string
	// EnvSchema is the CLI-level environment schema available to middleware.
	EnvSchema *JSONSchema
	// VarsSchema is the CLI-level vars schema available to middleware and handlers.
	VarsSchema *JSONSchema
	// Middlewares are CLI/group-level middleware.
	Middlewares []MiddlewareFunc
	// Agent indicates agent-oriented output mode.
	Agent bool
	// Command is the resolved command path.
	Command string
	// DisplayName is the invoked binary name.
	DisplayName string
	// Format is the selected output format.
	Format string
	// FormatExplicit indicates whether Format was set by the caller.
	FormatExplicit bool
	// Name is the root CLI name.
	Name string
	// Version is the CLI version.
	Version string
	// Vars contains initial middleware variables.
	Vars map[string]any
}

// CommandContext is passed to command handlers.
type CommandContext struct {
	// Agent indicates agent-oriented output mode.
	Agent bool
	// Args are parsed positional arguments.
	Args map[string]any
	// Argv contains raw command tokens before schema parsing.
	Argv []string
	// Options are parsed named options.
	Options map[string]any
	// Env is parsed environment data.
	Env map[string]any
	// Command is the resolved command path.
	Command string
	// DisplayName is the invoked binary name.
	DisplayName string
	// Format is the selected output format.
	Format string
	// FormatExplicit indicates whether Format was explicit.
	FormatExplicit bool
	// Name is the root CLI name.
	Name string
	// Version is the CLI version.
	Version string
	// Vars holds middleware-scoped variables.
	Vars map[string]any

	middleware *Context
}

// Set stores a handler-scoped variable.
func (ctx *CommandContext) Set(key string, value any) {
	if ctx.middleware != nil {
		ctx.middleware.Set(key, value)
	}
}

// Get returns a handler-scoped variable.
func (ctx *CommandContext) Get(key string) any {
	if ctx.middleware == nil {
		return nil
	}
	return ctx.middleware.Get(key)
}

// OK returns a successful structured result.
func (ctx *CommandContext) OK(data any, opts ...ResultOptions) *Result {
	result := &Result{OK: true, Data: data}
	if len(opts) > 0 {
		result.CTA = opts[0].CTA
		result.ExitCode = opts[0].ExitCode
	}
	return result
}

// Error returns an unsuccessful structured result.
func (ctx *CommandContext) Error(opts ErrorOpts) *Result {
	return (&Context{}).Error(opts)
}

// ResultOptions configures ctx.OK.
type ResultOptions struct {
	// CTA contains suggested follow-up commands.
	CTA *CTABlock
	// ExitCode overrides the process exit code.
	ExitCode int
}

// Execute parses inputs, runs middleware, invokes the command, and returns a result.
func Execute(cmd *CommandDef, opts ExecuteOptions) (*Result, error) {
	if cmd == nil {
		return resultFromError(NewIncurError(IncurErrorOptions{
			Code:    "COMMAND_NOT_FOUND",
			Message: "Command not found",
		})), nil
	}

	cliEnv, err := ParseEnv(opts.EnvSchema, opts.EnvSource)
	if err != nil {
		return resultFromError(err), nil
	}

	vars, err := parseVars(opts.VarsSchema, opts.Vars)
	if err != nil {
		return resultFromError(err), nil
	}

	parsed := ParseResult{Args: map[string]any{}, Options: map[string]any{}}
	if cmd.FetchHandler == nil {
		var err error
		parsed, err = parseCommandInput(cmd, opts)
		if err != nil {
			return resultFromError(err), nil
		}
	}

	env, err := ParseEnv(cmd.EnvSchema, opts.EnvSource)
	if err != nil {
		return resultFromError(err), nil
	}

	mwCtx := &Context{
		Agent:          opts.Agent,
		Command:        firstNonEmpty(opts.Command, cmd.Name),
		DisplayName:    opts.DisplayName,
		Env:            cliEnv,
		Format:         opts.Format,
		FormatExplicit: opts.FormatExplicit,
		Name:           opts.Name,
		Vars:           vars,
		Version:        opts.Version,
		vars:           vars,
	}
	cmdCtx := &CommandContext{
		Agent:          opts.Agent,
		Args:           parsed.Args,
		Argv:           append([]string{}, opts.Argv...),
		Options:        parsed.Options,
		Env:            env,
		Command:        mwCtx.Command,
		DisplayName:    opts.DisplayName,
		Format:         opts.Format,
		FormatExplicit: opts.FormatExplicit,
		Name:           opts.Name,
		Vars:           vars,
		Version:        opts.Version,
		middleware:     mwCtx,
	}

	middlewares := append([]MiddlewareFunc{}, opts.Middlewares...)
	middlewares = append(middlewares, cmd.Middleware...)

	if cmd.StreamHandler != nil {
		return executeStream(cmd, cmdCtx, mwCtx, middlewares)
	}

	var result *Result
	final := func() error {
		value, err := runCommandHandler(cmd, cmdCtx)
		if err != nil {
			result = resultFromError(err)
			return nil
		}
		result = normalizeResult(value)
		return nil
	}

	if err := ComposeMiddlewareWithContext(mwCtx, middlewares, final)(); err != nil {
		return resultFromError(err), nil
	}
	if mwCtx.result != nil {
		return mwCtx.result, nil
	}
	if result == nil {
		result = &Result{OK: true}
	}
	return result, nil
}

func parseVars(schema *JSONSchema, values map[string]any) (map[string]any, error) {
	raw := cloneMap(values)
	if schema == nil {
		return raw, nil
	}
	parsed, fieldErrs := validateObject(schema, raw, "")
	if len(fieldErrs) > 0 {
		return nil, validationErrorFromFields(fieldErrs)
	}
	return parsed, nil
}

func executeStream(cmd *CommandDef, cmdCtx *CommandContext, mwCtx *Context, middlewares []MiddlewareFunc) (*Result, error) {
	ready := make(chan struct{})    // closed once the handler has started or failed to start
	done := make(chan struct{})     // closed once the handler's channel is exhausted
	finished := make(chan struct{}) // closed once middleware has unwound
	var result *Result
	var mwErr error

	// failure is how middleware rejected the command, if it did. Call it only after finished.
	failure := func() *Result {
		if mwErr != nil {
			return resultFromError(mwErr)
		}
		return mwCtx.result
	}

	final := func() error {
		stream, err := cmd.StreamHandler(cmdCtx)
		if err != nil {
			result = resultFromError(err)
			close(ready)
			close(done)
			return nil
		}

		out := make(chan any)
		result = &Result{OK: true, Stream: out}
		close(ready)
		go func() {
			defer close(out)
			failed := false
			for item := range stream {
				// Consumers stop at the first error. Drain later items without
				// blocking the producer or middleware on an unread output.
				if failed {
					continue
				}
				if itemResult, ok := streamResultItem(item); ok && !itemResult.OK {
					failed = true
				}
				out <- item
			}
			close(done)
			// Middleware can still fail the command after next returns, so the stream
			// stays open until it has. Consumers stop reading at the first error.
			<-finished
			if failed {
				return
			}
			if result := failure(); result != nil {
				result.cause = mwErr
				out <- result
			}
		}()
		<-done
		return nil
	}

	go func() {
		defer close(finished)
		mwErr = ComposeMiddlewareWithContext(mwCtx, middlewares, final)()
	}()

	select {
	case <-ready:
		return result, nil
	case <-finished:
	}
	// An empty stream can finish before the select runs, and then both are closed.
	select {
	case <-ready:
		return result, nil
	default:
	}
	if result := failure(); result != nil {
		return result, nil
	}
	return &Result{OK: true}, nil
}

func runCommandHandler(cmd *CommandDef, ctx *CommandContext) (any, error) {
	if cmd.FetchHandler != nil {
		return runFetchCommand(cmd, ctx)
	}
	if cmd.Handler == nil {
		return map[string]any{}, nil
	}
	return cmd.Handler(ctx)
}

func parseCommandInput(cmd *CommandDef, opts ExecuteOptions) (ParseResult, error) {
	mode := opts.Mode
	if mode == "" {
		mode = ParseModeArgv
	}

	switch mode {
	case ParseModeArgv:
		return Parse(opts.Argv, ParseOptions{
			Args:     cmd.ArgsSchema,
			Options:  cmd.OptionsSchema,
			Alias:    cmd.Alias,
			Defaults: opts.Defaults,
		})
	case ParseModeSplit:
		return parseSplit(cmd, opts)
	case ParseModeFlat:
		args, options := splitParams(cmd, opts.Params)
		return parseStructured(cmd, args, options, opts.Defaults)
	default:
		return ParseResult{}, NewParseError(ParseErrorOptions{
			Message: fmt.Sprintf("Unknown parse mode: %s", mode),
		})
	}
}

func parseSplit(cmd *CommandDef, opts ExecuteOptions) (ParseResult, error) {
	rawArgs := map[string]any{}
	keys := positionalArgKeys(cmd.ArgsSchema)
	for i, value := range opts.Args {
		if i >= len(keys) {
			break
		}
		rawArgs[keys[i]] = coerceToSchema(value, propertySchema(cmd.ArgsSchema, keys[i]), coerceModeArgv)
	}
	return parseStructured(cmd, rawArgs, opts.Options, opts.Defaults)
}

func parseStructured(cmd *CommandDef, rawArgs map[string]any, rawOptions map[string]any, defaults any) (ParseResult, error) {
	if rawArgs == nil {
		rawArgs = map[string]any{}
	}
	if rawOptions == nil {
		rawOptions = map[string]any{}
	}

	args := map[string]any{}
	if cmd.ArgsSchema != nil {
		var fieldErrs []FieldError
		args, fieldErrs = validateObject(cmd.ArgsSchema, rawArgs, "")
		if len(fieldErrs) > 0 {
			return ParseResult{}, argumentValidationErrorFromFields(fieldErrs)
		}
	}

	names := createOptionNames(cmd.OptionsSchema, cmd.Alias)
	rawDefaults, err := normalizeOptionDefaults(defaults, cmd.OptionsSchema, names)
	if err != nil {
		return ParseResult{}, err
	}
	merged := map[string]any{}
	for k, v := range rawDefaults {
		merged[k] = cloneValue(v)
	}
	for k, v := range rawOptions {
		name, ok := normalizeOptionName(k, names)
		if ok {
			merged[name] = coerceToSchema(v, propertySchema(cmd.OptionsSchema, name), coerceModeArgv)
			continue
		}
		merged[k] = v
	}

	options := map[string]any{}
	if cmd.OptionsSchema != nil {
		var fieldErrs []FieldError
		options, fieldErrs = validateObject(cmd.OptionsSchema, merged, "")
		if len(fieldErrs) > 0 {
			return ParseResult{}, optionValidationErrorFromFields(fieldErrs)
		}
	}

	return ParseResult{Args: args, Options: options}, nil
}

func splitParams(cmd *CommandDef, params map[string]any) (map[string]any, map[string]any) {
	args := map[string]any{}
	options := map[string]any{}
	if params == nil {
		return args, options
	}

	argKeys := map[string]struct{}{}
	if cmd.ArgsSchema != nil {
		for name := range cmd.ArgsSchema.Properties {
			argKeys[name] = struct{}{}
		}
	}
	optionKeys := map[string]struct{}{}
	if cmd.OptionsSchema != nil {
		for name := range cmd.OptionsSchema.Properties {
			optionKeys[name] = struct{}{}
		}
	}

	for key, value := range params {
		if _, ok := argKeys[key]; ok {
			args[key] = coerceToSchema(value, propertySchema(cmd.ArgsSchema, key), coerceModeArgv)
			continue
		}
		if _, ok := optionKeys[key]; ok {
			options[key] = coerceToSchema(value, propertySchema(cmd.OptionsSchema, key), coerceModeArgv)
			continue
		}
		options[key] = value
	}
	return args, options
}

func normalizeResult(value any) *Result {
	if value == nil {
		return &Result{OK: true}
	}
	if result, ok := value.(*Result); ok {
		if result != nil {
			return result
		}
		return &Result{OK: true}
	}
	if result, ok := value.(Result); ok {
		return &result
	}
	return &Result{OK: true, Data: value}
}

func resultFromError(err error) *Result {
	if err == nil {
		return &Result{OK: true}
	}

	var incurErr *IncurError
	if errors.As(err, &incurErr) {
		return &Result{
			OK: false,
			Error: &CommandError{
				Code:      firstNonEmpty(incurErr.Code, "ERROR"),
				Message:   incurErr.Message,
				Retryable: incurErr.Retryable,
			},
			ExitCode: incurErr.ExitCode,
		}
	}

	var validationErr *ValidationError
	if errors.As(err, &validationErr) {
		return &Result{
			OK: false,
			Error: &CommandError{
				Code:    "VALIDATION_ERROR",
				Message: validationErr.Message,
			},
			Data: map[string]any{"fieldErrors": validationErr.FieldErrors},
		}
	}

	var parseErr *ParseError
	if errors.As(err, &parseErr) {
		return &Result{
			OK: false,
			Error: &CommandError{
				Code:    "PARSE_ERROR",
				Message: parseErr.Message,
			},
		}
	}

	return &Result{
		OK: false,
		Error: &CommandError{
			Code:    "UNKNOWN",
			Message: err.Error(),
		},
	}
}

func resultEnvelope(result *Result, full bool) any {
	if result == nil {
		return nil
	}
	if result.OK && !full {
		return result.Data
	}
	envelope := map[string]any{"ok": result.OK}
	if result.OK {
		if result.Data != nil {
			envelope["data"] = result.Data
		}
	} else if result.Error != nil {
		envelope["error"] = commandErrorEnvelope(result.Error)
		if result.Data != nil {
			envelope["data"] = result.Data
		}
	}
	if result.CTA != nil {
		envelope["cta"] = result.CTA
	}
	return envelope
}

func commandErrorEnvelope(err *CommandError) map[string]any {
	if err == nil {
		return nil
	}
	out := map[string]any{
		"code":    err.Code,
		"message": err.Message,
	}
	if err.Retryable {
		out["retryable"] = true
	}
	return out
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}
