// completions.go implements shell completion generation and scripts for bash, zsh, fish, and nushell.
package incur

import (
	"encoding/json"
	"fmt"
	"strings"

	helpers "github.com/smithersai/incur/internal"
)

// Shell is a supported shell name.
type Shell string

const (
	// ShellBash is bash.
	ShellBash Shell = "bash"
	// ShellFish is fish.
	ShellFish Shell = "fish"
	// ShellNushell is nushell.
	ShellNushell Shell = "nushell"
	// ShellZsh is zsh.
	ShellZsh Shell = "zsh"
)

// Candidate is a completion candidate.
type Candidate struct {
	// Value is the candidate value.
	Value string `json:"value"`
	// Description is optional shell-visible help text.
	Description string `json:"description,omitempty"`
	// NoSpace asks the shell not to append a space.
	NoSpace bool `json:"-"`
}

// Register generates a shell hook script.
func Register(shell Shell, name string) string {
	switch shell {
	case ShellBash:
		return bashRegister(name)
	case ShellZsh:
		return zshRegister(name)
	case ShellFish:
		return fishRegister(name)
	case ShellNushell:
		return nushellRegister(name)
	default:
		return ""
	}
}

// Complete computes completion candidates from the command tree.
func Complete(commands map[string]*CommandEntry, root *CommandDef, argv []string, index int) []Candidate {
	if index < 0 {
		index = 0
	}
	current := ""
	if index < len(argv) {
		current = argv[index]
	}

	scope := commands
	var leaf *CommandDef = root
	for i := 0; i < index && i < len(argv); i++ {
		token := argv[i]
		if strings.HasPrefix(token, "-") {
			continue
		}
		entry := lookupEntry(scope, token)
		if entry == nil {
			continue
		}
		if entry.Group != nil {
			scope = entry.Group.commands
			leaf = entry.Group.rootDef
			continue
		}
		if entry.Def != nil {
			scope = map[string]*CommandEntry{}
			leaf = entry.Def
			break
		}
	}

	if strings.HasPrefix(current, "-") {
		return completeOptions(leaf, current)
	}

	if index > 0 && leaf != nil {
		prev := argv[index-1]
		if strings.HasPrefix(prev, "-") {
			name := resolveOptionName(prev, leaf)
			if name != "" {
				values := leaf.OptionsSchema.EnumValues(name)
				if len(values) > 0 {
					out := []Candidate{}
					for _, value := range values {
						if strings.HasPrefix(value, current) {
							out = append(out, Candidate{Value: value})
						}
					}
					return out
				}
				if !leaf.OptionsSchema.IsBooleanField(name) && !leaf.OptionsSchema.IsCountField(name) {
					return nil
				}
			}
		}
	}

	out := []Candidate{}
	for _, name := range canonicalCommandNames(scope) {
		entry := scope[name]
		if !strings.HasPrefix(name, current) {
			continue
		}
		candidate := Candidate{Value: name, Description: entry.Description}
		if entry.Group != nil {
			candidate.NoSpace = true
			if candidate.Description == "" {
				candidate.Description = entry.Group.description
			}
		}
		if entry.Def != nil && candidate.Description == "" {
			candidate.Description = entry.Def.Description
		}
		out = append(out, candidate)
	}
	return out
}

// FormatCandidates formats completion candidates for a shell.
func FormatCandidates(shell Shell, candidates []Candidate) string {
	switch shell {
	case ShellBash:
		values := make([]string, len(candidates))
		for i, candidate := range candidates {
			values[i] = candidate.Value
			if candidate.NoSpace {
				values[i] += "\x01"
			}
		}
		return strings.Join(values, "\v")
	case ShellZsh:
		lines := make([]string, len(candidates))
		for i, candidate := range candidates {
			value := strings.ReplaceAll(candidate.Value, ":", "\\:")
			if candidate.Description != "" {
				value += ":" + candidate.Description
			}
			lines[i] = value
		}
		return strings.Join(lines, "\n")
	case ShellFish:
		lines := make([]string, len(candidates))
		for i, candidate := range candidates {
			if candidate.Description != "" {
				lines[i] = candidate.Value + "\t" + candidate.Description
			} else {
				lines[i] = candidate.Value
			}
		}
		return strings.Join(lines, "\n")
	case ShellNushell:
		data, _ := json.Marshal(candidates)
		return string(data)
	default:
		return ""
	}
}

func completeOptions(def *CommandDef, current string) []Candidate {
	if def == nil || def.OptionsSchema == nil {
		return nil
	}
	out := []Candidate{}
	for _, key := range orderedPropertyKeys(def.OptionsSchema) {
		field := propertySchema(def.OptionsSchema, key)
		flag := "--" + helpers.ToKebab(key)
		if strings.HasPrefix(flag, current) {
			out = append(out, Candidate{Value: flag, Description: completionDescription(field)})
		}
	}
	for name, short := range def.Alias {
		flag := "-" + short
		if strings.HasPrefix(flag, current) {
			out = append(out, Candidate{
				Value:       flag,
				Description: completionDescription(propertySchema(def.OptionsSchema, name)),
			})
		}
	}
	return out
}

func completionDescription(schema *JSONSchema) string {
	if schema == nil {
		return ""
	}
	return schema.Description
}

func resolveOptionName(token string, def *CommandDef) string {
	if def == nil || def.OptionsSchema == nil {
		return ""
	}
	if strings.HasPrefix(token, "--") {
		raw := strings.TrimPrefix(token, "--")
		if i := strings.IndexByte(raw, '='); i != -1 {
			raw = raw[:i]
		}
		for name := range def.OptionsSchema.Properties {
			if raw == name || raw == helpers.ToKebab(name) {
				return name
			}
		}
		return ""
	}
	if strings.HasPrefix(token, "-") && len(token) == 2 {
		short := strings.TrimPrefix(token, "-")
		for name, alias := range def.Alias {
			if alias == short {
				return name
			}
		}
	}
	return ""
}

func lookupEntry(commands map[string]*CommandEntry, name string) *CommandEntry {
	entry := commands[name]
	if entry == nil {
		return nil
	}
	if entry.AliasTarget != "" {
		return commands[entry.AliasTarget]
	}
	return entry
}

func isShell(shell Shell) bool {
	switch shell {
	case ShellBash, ShellFish, ShellNushell, ShellZsh:
		return true
	default:
		return false
	}
}

func shellArgsSchema() *JSONSchema {
	return &JSONSchema{
		Type: "object",
		Properties: map[string]*JSONSchema{
			"shell": {
				Type:        "string",
				Enum:        []any{"bash", "fish", "nushell", "zsh"},
				Description: "Shell to generate completions for",
			},
		},
		Required: []string{"shell"},
	}
}

func bashRegister(name string) string {
	id := safeShellID(name)
	return fmt.Sprintf(`_incur_complete_%s() {
  local IFS=$'\013'
  local _COMPLETE_INDEX=${COMP_CWORD}
  local _completions
  _completions=($(
    export COMPLETE="bash"
    export _COMPLETE_INDEX="$_COMPLETE_INDEX"
    "%s" -- "${COMP_WORDS[@]}"
  ))
  if [[ $? != 0 ]]; then
    unset COMPREPLY
    return
  fi
  local _nospace=false
  COMPREPLY=()
  for _c in "${_completions[@]}"; do
    if [[ "$_c" == *$'\001' ]]; then
      _nospace=true
      COMPREPLY+=("${_c%%$'\001'}")
    else
      COMPREPLY+=("$_c")
    fi
  done
  if [[ $_nospace == true ]]; then
    compopt -o nospace
  fi
}
complete -o default -o bashdefault -o nosort -F _incur_complete_%s %s`, id, name, id, name)
}

func zshRegister(name string) string {
	id := safeShellID(name)
	return fmt.Sprintf(`#compdef %s
_incur_complete_%s() {
  local -a completions
  completions=("${(@f)$(COMPLETE=zsh _COMPLETE_INDEX="$(( CURRENT - 1 ))" %s -- "${words[@]}")}")
  _describe 'values' completions
}
compdef _incur_complete_%s %s`, name, id, name, id, name)
}

func fishRegister(name string) string {
	return fmt.Sprintf(`complete --keep-order --exclusive --command %s --arguments "(COMPLETE=fish %s -- (commandline --current-process --tokenize --cut-at-cursor) (commandline --current-token))"`, name, name)
}

func nushellRegister(name string) string {
	id := safeShellID(name)
	return fmt.Sprintf(`# External completer for %s
let _incur_complete_%s = {|spans|
  COMPLETE=nushell %s -- ...$spans | from json
}`, name, id, name)
}

func safeShellID(name string) string {
	replacer := strings.NewReplacer("-", "_", ".", "_", "/", "_", " ", "_")
	return replacer.Replace(name)
}
