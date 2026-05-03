// pm.go implements package-manager runner detection helpers.
package incur

import (
	"os"
	"strings"
)

// DetectRunner detects the package runner command from npm environment values.
func DetectRunner(env map[string]string) string {
	userAgent := envValue(env, "npm_config_user_agent")
	execPath := envValue(env, "npm_execpath")
	if strings.Contains(userAgent, "pnpm") || strings.Contains(execPath, "pnpm") {
		return "pnpx"
	}
	if strings.Contains(userAgent, "bun") || strings.Contains(execPath, "bun") {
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
