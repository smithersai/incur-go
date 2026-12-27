// pm.go implements package-manager runner detection helpers.
package incur

import (
	"os"
	"path"
	"strings"
)

// DetectRunner detects the package runner command from npm environment values.
func DetectRunner(env map[string]string) string {
	// Only the product and executable identify the runner. Directory names
	// like /home/ubuntu also contain "bun". Keep pnpm precedence over Bun.
	product, _, _ := strings.Cut(envValue(env, "npm_config_user_agent"), "/")
	executable := path.Base(strings.ReplaceAll(envValue(env, "npm_execpath"), `\`, "/"))
	command, _, _ := strings.Cut(executable, ".")
	if product == "pnpm" || command == "pnpm" || command == "pnpx" {
		return "pnpx"
	}
	if product == "bun" || command == "bun" || command == "bunx" {
		return "bunx"
	}
	return "npx"
}

func envValue(env map[string]string, key string) string {
	if env != nil {
		return env[key]
	}
	return os.Getenv(key)
}
