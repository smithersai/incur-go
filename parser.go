// parser.go implements argv, option, and environment variable parsing.
package incur

import (
	"fmt"
	"math"
	"math/big"
	"os"
	"reflect"
	"sort"
	"strconv"
	"strings"

	helpers "github.com/smithersai/incur/internal"
)

// JSONSchema represents a JSON Schema object used for parsing and validation.
type JSONSchema struct {
	// Schema is the JSON Schema dialect URI.
	Schema string `json:"$schema,omitempty"`
	// Title is an optional human-readable schema title.
	Title string `json:"title,omitempty"`
	// Type is the JSON Schema type ("string", "number", "boolean", "array", "object"), or an array of types.
	Type any `json:"type,omitempty"`
	// Properties maps object property names to child schemas.
	Properties map[string]*JSONSchema `json:"properties,omitempty"`
	// Required lists required object property names.
	Required []string `json:"required,omitempty"`
	// Items is the schema for array items.
	Items *JSONSchema `json:"items,omitempty"`
	// Enum is the list of allowed values.
	Enum []any `json:"enum,omitempty"`
	// Default is the default value used when a field is omitted.
	Default any `json:"default,omitempty"`
	// Description is the schema description.
	Description string `json:"description,omitempty"`
	// Const is a single fixed value the field must equal.
	Const any `json:"const,omitempty"`
	// AnyOf stores alternate schema branches.
	AnyOf []*JSONSchema `json:"anyOf,omitempty"`
	// Ref is a JSON Schema $ref value.
	Ref string `json:"$ref,omitempty"`
	// Defs stores JSON Schema $defs.
	Defs map[string]*JSONSchema `json:"$defs,omitempty"`
	// Format is the JSON Schema format.
	Format string `json:"format,omitempty"`
	// Deprecated marks a schema as deprecated.
	Deprecated bool `json:"deprecated,omitempty"`
	// AdditionalProperties controls object keys outside Properties.
	AdditionalProperties any `json:"additionalProperties,omitempty"`
	// XCount marks a numeric option as a count flag.
	XCount bool `json:"x-count,omitempty"`
	// XOrder is an optional custom field order used for positional argument assignment.
	XOrder []string `json:"x-order,omitempty"`
}

// ParseOptions configures Parse behavior.
type ParseOptions struct {
	// Args is the schema for positional arguments.
	Args *JSONSchema
	// Options is the schema for named options/flags.
	Options *JSONSchema
	// Alias maps option names to one-character short aliases.
	Alias map[string]string
	// Defaults provides config-backed option defaults.
	Defaults any
}

// ParseResult is the parsed result of argv tokens.
type ParseResult struct {
	// Args are parsed positional argument values.
	Args map[string]any
	// Options are parsed named option values.
	Options map[string]any
}

type optionNames struct {
	aliasToName map[string]string
	kebabToName map[string]string
	known       map[string]struct{}
}

type coerceMode string

const (
	coerceModeArgv coerceMode = "argv"
	coerceModeEnv  coerceMode = "env"
)

// Parse parses argv tokens against positional arg and option schemas.
func Parse(argv []string, opts ParseOptions) (ParseResult, error) {
	names := createOptionNames(opts.Options, opts.Alias)
	positionals := []string{}
	rawArgvOptions := map[string]any{}

	i := 0
	for i < len(argv) {
		token := argv[i]

		if strings.HasPrefix(token, "--no-") && len(token) > 5 {
			name, ok := normalizeOptionName(token[5:], names)
			if !ok {
				return ParseResult{}, NewParseError(ParseErrorOptions{
					Message: fmt.Sprintf("Unknown flag: %s", token),
				})
			}
			rawArgvOptions[name] = false
			i++
			continue
		}

		if strings.HasPrefix(token, "--") {
			eq := strings.IndexByte(token, '=')
			if eq != -1 {
				raw := token[2:eq]
				name, ok := normalizeOptionName(raw, names)
				if !ok {
					return ParseResult{}, NewParseError(ParseErrorOptions{
						Message: fmt.Sprintf("Unknown flag: --%s", raw),
					})
				}
				setOption(rawArgvOptions, name, token[eq+1:], opts.Options)
				i++
				continue
			}

			name, ok := normalizeOptionName(token[2:], names)
			if !ok {
				return ParseResult{}, NewParseError(ParseErrorOptions{
					Message: fmt.Sprintf("Unknown flag: %s", token),
				})
			}

			if isCountOption(name, opts.Options) {
				rawArgvOptions[name] = toCount(rawArgvOptions[name]) + 1
				i++
				continue
			}

			if isBooleanOption(name, opts.Options) {
				rawArgvOptions[name] = true
				i++
				continue
			}

			if i+1 >= len(argv) {
				return ParseResult{}, NewParseError(ParseErrorOptions{
					Message: fmt.Sprintf("Missing value for flag: %s", token),
				})
			}
			setOption(rawArgvOptions, name, argv[i+1], opts.Options)
			i += 2
			continue
		}

		if strings.HasPrefix(token, "-") && !strings.HasPrefix(token, "--") && len(token) >= 2 {
			chars := token[1:]
			for j := 0; j < len(chars); j++ {
				short := string(chars[j])
				name, ok := names.aliasToName[short]
				if !ok {
					return ParseResult{}, NewParseError(ParseErrorOptions{
						Message: fmt.Sprintf("Unknown flag: -%s", short),
					})
				}

				isLast := j == len(chars)-1
				if !isLast {
					if isCountOption(name, opts.Options) {
						rawArgvOptions[name] = toCount(rawArgvOptions[name]) + 1
						continue
					}
					if isBooleanOption(name, opts.Options) {
						rawArgvOptions[name] = true
						continue
					}
					return ParseResult{}, NewParseError(ParseErrorOptions{
						Message: fmt.Sprintf("Non-boolean flag -%s must be last in a stacked alias", short),
					})
				}

				if isCountOption(name, opts.Options) {
					rawArgvOptions[name] = toCount(rawArgvOptions[name]) + 1
					continue
				}
				if isBooleanOption(name, opts.Options) {
					rawArgvOptions[name] = true
					continue
				}
				if i+1 >= len(argv) {
					return ParseResult{}, NewParseError(ParseErrorOptions{
						Message: fmt.Sprintf("Missing value for flag: -%s", short),
					})
				}
				setOption(rawArgvOptions, name, argv[i+1], opts.Options)
				i++
			}
			i++
			continue
		}

		positionals = append(positionals, token)
		i++
	}

	rawArgs := map[string]any{}
	if opts.Args != nil {
		keys := positionalArgKeys(opts.Args)
		for j, key := range keys {
			if j >= len(positionals) {
				break
			}
			rawArgs[key] = coerceToSchema(positionals[j], propertySchema(opts.Args, key), coerceModeArgv)
		}
	}

	parsedArgs := map[string]any{}
	if opts.Args != nil {
		var fieldErrs []FieldError
		parsedArgs, fieldErrs = validateObject(opts.Args, rawArgs, "")
		if len(fieldErrs) > 0 {
			return ParseResult{}, argumentValidationErrorFromFields(fieldErrs)
		}
	}

	rawDefaults, err := normalizeOptionDefaults(opts.Defaults, opts.Options, names)
	if err != nil {
		return ParseResult{}, err
	}

	if opts.Options != nil {
		for name, value := range rawArgvOptions {
			rawArgvOptions[name] = coerceToSchema(value, propertySchema(opts.Options, name), coerceModeArgv)
		}
	}

	merged := map[string]any{}
	for k, v := range rawDefaults {
		merged[k] = cloneValue(v)
	}
	for k, v := range rawArgvOptions {
		merged[k] = v
	}

	parsedOptions := map[string]any{}
	if opts.Options != nil {
		var fieldErrs []FieldError
		parsedOptions, fieldErrs = validateObject(opts.Options, merged, "")
		if len(fieldErrs) > 0 {
			return ParseResult{}, optionValidationErrorFromFields(fieldErrs)
		}
	}

	return ParseResult{
		Args:    parsedArgs,
		Options: parsedOptions,
	}, nil
}

// ParseEnv parses environment variable values through a schema.
func ParseEnv(schema *JSONSchema, source map[string]string) (map[string]any, error) {
	if schema == nil {
		return map[string]any{}, nil
	}

	if source == nil {
		source = map[string]string{}
		for _, kv := range os.Environ() {
			parts := strings.SplitN(kv, "=", 2)
			key := parts[0]
			value := ""
			if len(parts) == 2 {
				value = parts[1]
			}
			source[key] = value
		}
	}

	raw := map[string]any{}
	for _, key := range orderedPropertyKeys(schema) {
		value, ok := source[key]
		if !ok {
			continue
		}
		raw[key] = coerceToSchema(value, propertySchema(schema, key), coerceModeEnv)
	}

	parsed, fieldErrs := validateObject(schema, raw, "")
	if len(fieldErrs) > 0 {
		return nil, envValidationErrorFromFields(fieldErrs)
	}
	return parsed, nil
}

func createOptionNames(schema *JSONSchema, alias map[string]string) optionNames {
	out := optionNames{
		aliasToName: map[string]string{},
		kebabToName: map[string]string{},
		known:       map[string]struct{}{},
	}

	for name, short := range alias {
		out.aliasToName[short] = name
	}

	if schema == nil {
		return out
	}

	for name := range schema.Properties {
		out.known[name] = struct{}{}
		kebab := helpers.ToKebab(name)
		if kebab != name {
			out.kebabToName[kebab] = name
		}
	}
	return out
}

func normalizeOptionName(raw string, names optionNames) (string, bool) {
	name := raw
	if mapped, ok := names.kebabToName[raw]; ok {
		name = mapped
	}
	_, ok := names.known[name]
	return name, ok
}

func normalizeOptionDefaults(defaults any, schema *JSONSchema, names optionNames) (map[string]any, error) {
	if defaults == nil {
		return map[string]any{}, nil
	}

	rawDefaults, ok := mapStringAny(defaults)
	if !ok {
		return nil, NewParseError(ParseErrorOptions{
			Message: "Invalid config section: expected an object of option defaults",
		})
	}

	if schema == nil {
		if len(rawDefaults) == 0 {
			return map[string]any{}, nil
		}
		keys := sortedKeys(rawDefaults)
		return nil, NewParseError(ParseErrorOptions{
			Message: fmt.Sprintf("Unknown config option: %s", keys[0]),
		})
	}

	normalized := map[string]any{}
	for rawName, value := range rawDefaults {
		name, exists := normalizeOptionName(rawName, names)
		if !exists {
			return nil, NewParseError(ParseErrorOptions{
				Message: fmt.Sprintf("Unknown config option: %s", rawName),
			})
		}
		normalized[name] = coerceToSchema(value, propertySchema(schema, name), coerceModeArgv)
	}
	return normalized, nil
}

func mapStringAny(value any) (map[string]any, bool) {
	if value == nil {
		return map[string]any{}, true
	}

	if m, ok := value.(map[string]any); ok {
		out := map[string]any{}
		for k, v := range m {
			out[k] = v
		}
		return out, true
	}

	rv := reflect.ValueOf(value)
	if rv.Kind() != reflect.Map || rv.Type().Key().Kind() != reflect.String {
		return nil, false
	}

	out := map[string]any{}
	iter := rv.MapRange()
	for iter.Next() {
		out[iter.Key().String()] = iter.Value().Interface()
	}
	return out, true
}

func isBooleanOption(name string, schema *JSONSchema) bool {
	return hasType(propertySchema(schema, name), "boolean")
}

func isCountOption(name string, schema *JSONSchema) bool {
	field := propertySchema(schema, name)
	return field != nil && field.XCount
}

func isArrayOption(name string, schema *JSONSchema) bool {
	return hasType(propertySchema(schema, name), "array")
}

func setOption(raw map[string]any, name string, value string, schema *JSONSchema) {
	if !isArrayOption(name, schema) {
		raw[name] = value
		return
	}

	if existing, ok := raw[name]; ok {
		switch values := existing.(type) {
		case []string:
			raw[name] = append(values, value)
			return
		case []any:
			raw[name] = append(values, value)
			return
		}
	}
	raw[name] = []string{value}
}

func toCount(value any) int {
	switch n := value.(type) {
	case int:
		return n
	case int8:
		return int(n)
	case int16:
		return int(n)
	case int32:
		return int(n)
	case int64:
		return int(n)
	case uint:
		return int(n)
	case uint8:
		return int(n)
	case uint16:
		return int(n)
	case uint32:
		return int(n)
	case uint64:
		return int(n)
	case float32:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}

func coerceToSchema(value any, schema *JSONSchema, mode coerceMode) any {
	if schema == nil {
		return value
	}

	if len(schema.AnyOf) > 0 {
		for _, branch := range schema.AnyOf {
			coerced := coerceToSchema(value, branch, mode)
			if _, errs := validateValue(branch, coerced, ""); len(errs) == 0 {
				return coerced
			}
		}
	}

	if hasType(schema, "array") {
		values, ok := asSlice(value)
		if !ok {
			return value
		}
		coerced := make([]any, 0, len(values))
		for _, item := range values {
			coerced = append(coerced, coerceToSchema(item, schema.Items, mode))
		}
		if allStrings(coerced) {
			out := make([]string, len(coerced))
			for i := range coerced {
				out[i] = coerced[i].(string)
			}
			return out
		}
		return coerced
	}

	if hasType(schema, "integer") {
		if n, ok := coerceInt(value); ok {
			return n
		}
		return value
	}

	if hasType(schema, "number") {
		if n, ok := coerceNumber(value); ok {
			return n
		}
		return value
	}

	if hasType(schema, "boolean") {
		if b, ok := coerceBool(value, mode); ok {
			return b
		}
		return value
	}

	return value
}

func coerceBool(value any, mode coerceMode) (bool, bool) {
	switch v := value.(type) {
	case bool:
		return v, true
	case string:
		if mode == coerceModeEnv {
			return v == "true" || v == "1", true
		}
		switch strings.ToLower(v) {
		case "true", "1":
			return true, true
		case "false", "0":
			return false, true
		default:
			return false, false
		}
	default:
		return false, false
	}
}

func coerceInt(value any) (int, bool) {
	switch v := value.(type) {
	case int:
		return v, true
	case int8:
		return int(v), true
	case int16:
		return int(v), true
	case int32:
		return int(v), true
	case int64:
		return int(v), true
	case uint:
		return int(v), true
	case uint8:
		return int(v), true
	case uint16:
		return int(v), true
	case uint32:
		return int(v), true
	case uint64:
		return int(v), true
	case float32:
		if float32(int(v)) == v {
			return int(v), true
		}
	case float64:
		if float64(int(v)) == v {
			return int(v), true
		}
	case string:
		if strings.TrimSpace(v) == "" {
			return 0, true
		}
		n, err := strconv.Atoi(v)
		if err == nil {
			return n, true
		}
	}
	return 0, false
}

func coerceNumber(value any) (any, bool) {
	switch v := value.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return value, true
	case string:
		if strings.TrimSpace(v) == "" {
			return 0, true
		}
		if n, err := strconv.Atoi(v); err == nil {
			return n, true
		}
		n, err := strconv.ParseFloat(v, 64)
		if err == nil && isNumber(n) {
			// ParseFloat validates signs and separators. Above the safe integer
			// range, recover decimal digits from the original token before
			// rounding can merge adjacent unsigned IDs.
			if n >= 1<<53 {
				digits := strings.ReplaceAll(strings.TrimPrefix(v, "+"), "_", "")
				if u, err := strconv.ParseUint(digits, 10, 64); err == nil {
					return u, true
				}
			}
			return n, true
		}
	}
	return nil, false
}

func validateObject(schema *JSONSchema, input map[string]any, path string) (map[string]any, []FieldError) {
	if schema == nil {
		return cloneMap(input), nil
	}

	out := map[string]any{}
	errs := []FieldError{}

	required := map[string]struct{}{}
	for _, name := range schema.Required {
		required[name] = struct{}{}
	}

	if additionalPropertiesDisallowed(schema) {
		for _, name := range sortedKeys(input) {
			if _, ok := schema.Properties[name]; ok {
				continue
			}
			fieldPath := name
			if path != "" {
				fieldPath = path + "." + name
			}
			errs = append(errs, FieldError{
				Path:     fieldPath,
				Expected: "no additional properties",
				Received: receivedType(input[name]),
				Message:  "Unrecognized key",
			})
		}
	}

	for _, name := range orderedPropertyKeys(schema) {
		field := propertySchema(schema, name)
		value, ok := input[name]
		fieldPath := name
		if path != "" {
			fieldPath = path + "." + name
		}

		if !ok {
			if field != nil && field.Default != nil {
				out[name] = cloneValue(field.Default)
				continue
			}
			if _, isRequired := required[name]; isRequired {
				errs = append(errs, FieldError{
					Path:     fieldPath,
					Expected: expectedType(field),
					Received: "undefined",
					Message:  "Required",
				})
			}
			continue
		}

		validated, fieldErrs := validateValue(field, value, fieldPath)
		if len(fieldErrs) > 0 {
			errs = append(errs, fieldErrs...)
			continue
		}
		out[name] = validated
	}

	return out, errs
}

func validateValue(schema *JSONSchema, value any, path string) (any, []FieldError) {
	if schema == nil {
		return value, nil
	}

	types := directSchemaTypes(schema)
	if len(types) > 0 && !matchesAnyType(value, types) {
		received := receivedType(value)
		expected := strings.Join(types, " | ")
		return nil, []FieldError{{
			Path:     path,
			Expected: expected,
			Received: received,
			Message:  fmt.Sprintf("Expected %s, received %s", expected, received),
		}}
	}

	if schema.Const != nil && !valueEqual(value, schema.Const) {
		return nil, []FieldError{{
			Path:     path,
			Expected: fmt.Sprintf("%v", schema.Const),
			Received: fmt.Sprintf("%v", value),
			Message:  "Value does not match const",
		}}
	}

	if len(schema.Enum) > 0 {
		matched := false
		for _, candidate := range schema.Enum {
			if valueEqual(value, candidate) {
				matched = true
				break
			}
		}
		if !matched {
			expected := make([]string, 0, len(schema.Enum))
			for _, candidate := range schema.Enum {
				expected = append(expected, fmt.Sprintf("%v", candidate))
			}
			return nil, []FieldError{{
				Path:     path,
				Expected: strings.Join(expected, ", "),
				Received: fmt.Sprintf("%v", value),
				Message:  "Value must be one of enum values",
			}}
		}
	}

	if len(schema.AnyOf) > 0 {
		validated, fieldErrs := validateAnyOf(schema, value, path)
		if len(fieldErrs) > 0 {
			return nil, fieldErrs
		}
		value = validated
	}

	if directHasType(schema, "array") {
		values, ok := asSlice(value)
		if !ok {
			return value, nil
		}

		itemErrs := []FieldError{}
		out := make([]any, 0, len(values))
		for i, item := range values {
			nextPath := fmt.Sprintf("%s.%d", path, i)
			validated, errs := validateValue(schema.Items, item, nextPath)
			if len(errs) > 0 {
				itemErrs = append(itemErrs, errs...)
				continue
			}
			out = append(out, validated)
		}
		if len(itemErrs) > 0 {
			return nil, itemErrs
		}
		if allStrings(out) {
			stringsOut := make([]string, len(out))
			for i := range out {
				stringsOut[i] = out[i].(string)
			}
			return stringsOut, nil
		}
		return out, nil
	}

	if directHasType(schema, "object") {
		m, ok := value.(map[string]any)
		if !ok {
			return value, nil
		}
		return validateObject(schema, m, path)
	}

	return value, nil
}

func additionalPropertiesDisallowed(schema *JSONSchema) bool {
	value, ok := schema.AdditionalProperties.(bool)
	return ok && !value
}

func validateAnyOf(schema *JSONSchema, value any, path string) (any, []FieldError) {
	for _, branch := range schema.AnyOf {
		validated, errs := validateValue(branch, value, path)
		if len(errs) == 0 {
			return validated, nil
		}
	}

	expected := expectedType(schema)
	if expected == "" {
		expected = "anyOf"
	}
	return nil, []FieldError{{
		Path:     path,
		Expected: expected,
		Received: receivedType(value),
		Message:  "Value must match at least one schema",
	}}
}

func validationErrorFromFields(fieldErrs []FieldError) error {
	messages := make([]string, 0, len(fieldErrs))
	for _, fieldErr := range fieldErrs {
		if fieldErr.Message != "" {
			messages = append(messages, fieldErr.Message)
		}
	}
	message := "Validation failed"
	if len(messages) > 0 {
		message = strings.Join(messages, "; ")
	}
	return NewValidationError(ValidationErrorOptions{
		Message:     message,
		FieldErrors: fieldErrs,
	})
}

func argumentValidationErrorFromFields(fieldErrs []FieldError) error {
	return validationErrorFromFields(contextualFieldErrors(fieldErrs, "argument", func(path string) string {
		return "<" + path + ">"
	}))
}

func optionValidationErrorFromFields(fieldErrs []FieldError) error {
	return validationErrorFromFields(contextualFieldErrors(fieldErrs, "option", func(path string) string {
		return "--" + helpers.ToKebab(path)
	}))
}

func envValidationErrorFromFields(fieldErrs []FieldError) error {
	return validationErrorFromFields(contextualFieldErrors(fieldErrs, "environment variable", func(path string) string {
		return path
	}))
}

func contextualFieldErrors(fieldErrs []FieldError, noun string, label func(string) string) []FieldError {
	next := make([]FieldError, 0, len(fieldErrs))
	for _, fieldErr := range fieldErrs {
		updated := fieldErr
		name := label(fieldErr.Path)
		if fieldErr.Received == "undefined" && fieldErr.Message == "Required" {
			updated.Message = "missing required " + noun + " " + name
		} else {
			message := fieldErr.Message
			if message == "" {
				message = "invalid value"
			}
			updated.Message = "invalid value for " + noun + " " + name + ": " + message
		}
		next = append(next, updated)
	}
	return next
}

func propertySchema(schema *JSONSchema, name string) *JSONSchema {
	if schema == nil || schema.Properties == nil {
		return nil
	}
	return schema.Properties[name]
}

func positionalArgKeys(schema *JSONSchema) []string {
	if schema == nil || len(schema.Properties) == 0 {
		return nil
	}

	out := []string{}
	seen := map[string]struct{}{}

	for _, name := range schema.XOrder {
		if _, ok := schema.Properties[name]; !ok {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		out = append(out, name)
		seen[name] = struct{}{}
	}

	if len(out) == 0 && len(schema.Required) == len(schema.Properties) {
		for _, name := range schema.Required {
			if _, ok := schema.Properties[name]; !ok {
				continue
			}
			if _, ok := seen[name]; ok {
				continue
			}
			out = append(out, name)
			seen[name] = struct{}{}
		}
	}

	remaining := []string{}
	for name := range schema.Properties {
		if _, ok := seen[name]; ok {
			continue
		}
		remaining = append(remaining, name)
	}
	sort.Strings(remaining)
	out = append(out, remaining...)
	return out
}

func orderedPropertyKeys(schema *JSONSchema) []string {
	if schema == nil || len(schema.Properties) == 0 {
		return nil
	}

	out := []string{}
	seen := map[string]struct{}{}

	for _, name := range schema.XOrder {
		if _, ok := schema.Properties[name]; !ok {
			continue
		}
		if _, ok := seen[name]; ok {
			continue
		}
		out = append(out, name)
		seen[name] = struct{}{}
	}

	remaining := []string{}
	for name := range schema.Properties {
		if _, ok := seen[name]; ok {
			continue
		}
		remaining = append(remaining, name)
	}
	sort.Strings(remaining)
	out = append(out, remaining...)
	return out
}

func schemaTypes(schema *JSONSchema) []string {
	if schema == nil {
		return nil
	}

	types := directSchemaTypes(schema)
	typeSet := map[string]struct{}{}
	for _, name := range types {
		typeSet[name] = struct{}{}
	}
	for _, branch := range schema.AnyOf {
		for _, name := range schemaTypes(branch) {
			typeSet[name] = struct{}{}
		}
	}

	out := make([]string, 0, len(typeSet))
	for name := range typeSet {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

func directSchemaTypes(schema *JSONSchema) []string {
	if schema == nil {
		return nil
	}

	typeSet := map[string]struct{}{}
	addType := func(name string) {
		if name == "" {
			return
		}
		typeSet[name] = struct{}{}
	}

	switch t := schema.Type.(type) {
	case string:
		addType(t)
	case []string:
		for _, name := range t {
			addType(name)
		}
	case []any:
		for _, raw := range t {
			name, ok := raw.(string)
			if ok {
				addType(name)
			}
		}
	}

	if len(typeSet) == 0 {
		if len(schema.Properties) > 0 {
			addType("object")
		}
		if schema.Items != nil {
			addType("array")
		}
	}

	types := make([]string, 0, len(typeSet))
	for name := range typeSet {
		types = append(types, name)
	}
	sort.Strings(types)
	return types
}

func hasType(schema *JSONSchema, target string) bool {
	for _, name := range schemaTypes(schema) {
		if name == target {
			return true
		}
	}
	return false
}

func directHasType(schema *JSONSchema, target string) bool {
	for _, name := range directSchemaTypes(schema) {
		if name == target {
			return true
		}
	}
	return false
}

func matchesAnyType(value any, types []string) bool {
	for _, typ := range types {
		if matchesType(value, typ) {
			return true
		}
	}
	return false
}

func matchesType(value any, typ string) bool {
	switch typ {
	case "string":
		_, ok := value.(string)
		return ok
	case "boolean":
		_, ok := value.(bool)
		return ok
	case "number":
		return isNumber(value)
	case "integer":
		return isInteger(value)
	case "array":
		_, ok := asSlice(value)
		return ok
	case "object":
		_, ok := value.(map[string]any)
		return ok
	case "null":
		return value == nil
	default:
		return true
	}
}

func isNumber(value any) bool {
	switch v := value.(type) {
	case int, int8, int16, int32, int64:
		return true
	case uint, uint8, uint16, uint32, uint64:
		return true
	case float32:
		return isNumber(float64(v))
	case float64:
		return !math.IsNaN(v) && !math.IsInf(v, 0)
	default:
		return false
	}
}

func isInteger(value any) bool {
	switch v := value.(type) {
	case int, int8, int16, int32, int64:
		return true
	case uint, uint8, uint16, uint32, uint64:
		return true
	case float32:
		return float32(int(v)) == v
	case float64:
		return float64(int(v)) == v
	default:
		return false
	}
}

func expectedType(schema *JSONSchema) string {
	types := schemaTypes(schema)
	if len(types) == 0 {
		return ""
	}
	return strings.Join(types, " | ")
}

func receivedType(value any) string {
	if value == nil {
		return "null"
	}
	switch value.(type) {
	case string:
		return "string"
	case bool:
		return "boolean"
	case int, int8, int16, int32, int64:
		return "integer"
	case uint, uint8, uint16, uint32, uint64:
		return "integer"
	case float32, float64:
		if !isNumber(value) {
			return fmt.Sprint(value)
		}
		return "number"
	default:
		if _, ok := asSlice(value); ok {
			return "array"
		}
		if _, ok := value.(map[string]any); ok {
			return "object"
		}
		return reflect.TypeOf(value).String()
	}
}

func valueEqual(a, b any) bool {
	if isNumber(a) && isNumber(b) {
		return exactNumber(a).Cmp(exactNumber(b)) == 0
	}
	return reflect.DeepEqual(a, b)
}

// exactNumber preserves every bit of the finite numbers accepted by isNumber.
// Converting both operands to float64 would merge adjacent integers above 2^53.
func exactNumber(value any) *big.Rat {
	v := reflect.ValueOf(value)
	switch v.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return new(big.Rat).SetInt64(v.Int())
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return new(big.Rat).SetUint64(v.Uint())
	default:
		return new(big.Rat).SetFloat64(v.Float())
	}
}

func asSlice(value any) ([]any, bool) {
	if value == nil {
		return nil, false
	}

	switch values := value.(type) {
	case []any:
		return values, true
	case []string:
		out := make([]any, len(values))
		for i := range values {
			out[i] = values[i]
		}
		return out, true
	case []int:
		out := make([]any, len(values))
		for i := range values {
			out[i] = values[i]
		}
		return out, true
	case []bool:
		out := make([]any, len(values))
		for i := range values {
			out[i] = values[i]
		}
		return out, true
	}

	rv := reflect.ValueOf(value)
	if rv.Kind() != reflect.Slice && rv.Kind() != reflect.Array {
		return nil, false
	}
	out := make([]any, rv.Len())
	for i := 0; i < rv.Len(); i++ {
		out[i] = rv.Index(i).Interface()
	}
	return out, true
}

func allStrings(values []any) bool {
	for _, value := range values {
		if _, ok := value.(string); !ok {
			return false
		}
	}
	return len(values) > 0
}

func cloneMap(input map[string]any) map[string]any {
	out := map[string]any{}
	for k, v := range input {
		out[k] = cloneValue(v)
	}
	return out
}

func cloneValue(value any) any {
	switch v := value.(type) {
	case map[string]any:
		return cloneMap(v)
	case []any:
		out := make([]any, len(v))
		for i := range v {
			out[i] = cloneValue(v[i])
		}
		return out
	case []string:
		out := make([]string, len(v))
		copy(out, v)
		return out
	case []int:
		out := make([]int, len(v))
		copy(out, v)
		return out
	case []bool:
		out := make([]bool, len(v))
		copy(out, v)
		return out
	default:
		return value
	}
}

func sortedKeys(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for key := range m {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
