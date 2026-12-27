package incur

import "testing"

func TestDetectRunner(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want string
	}{
		{
			name: "detects pnpm from user agent",
			env:  map[string]string{"npm_config_user_agent": "pnpm/10.0.0 node/v22.0.0"},
			want: "pnpx",
		},
		{
			name: "detects bun from user agent",
			env:  map[string]string{"npm_config_user_agent": "bun/1.0.0"},
			want: "bunx",
		},
		{
			name: "detects pnpm from exec path",
			env:  map[string]string{"npm_execpath": "/usr/local/lib/node_modules/pnpm/bin/pnpm.cjs"},
			want: "pnpx",
		},
		{
			name: "falls back to npx",
			env:  map[string]string{},
			want: "npx",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DetectRunner(tc.env); got != tc.want {
				t.Fatalf("DetectRunner() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestDetectRunnerPrecedenceAndExecPath(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
		want string
	}{
		{
			name: "detects bun from exec path",
			env:  map[string]string{"npm_execpath": "/home/dev/.bun/bin/bun"},
			want: "bunx",
		},
		{
			name: "prefers pnpm exec path over bun user agent",
			env: map[string]string{
				"npm_config_user_agent": "bun/1.0.0",
				"npm_execpath":          "/usr/local/lib/node_modules/pnpm/bin/pnpm.cjs",
			},
			want: "pnpx",
		},
		{
			name: "prefers pnpm user agent over bun exec path",
			env: map[string]string{
				"npm_config_user_agent": "pnpm/10.0.0 node/v22.0.0",
				"npm_execpath":          "/home/dev/.bun/bin/bun",
			},
			want: "pnpx",
		},
		{
			name: "falls back to npx for npm",
			env: map[string]string{
				"npm_config_user_agent": "npm/10.0.0 node/v22.0.0",
				"npm_execpath":          "/usr/local/lib/node_modules/npm/bin/npm-cli.js",
			},
			want: "npx",
		},
		{
			name: "ignores bun in the ubuntu home directory",
			env: map[string]string{
				"npm_config_user_agent": "npm/10.8.2 node/v20",
				"npm_execpath":          "/home/ubuntu/.nvm/versions/node/v20/lib/node_modules/npm/bin/npm-cli.js",
			},
			want: "npx",
		},
		{
			name: "ignores pnpm and bun in directory names without a user agent",
			env:  map[string]string{"npm_execpath": "/home/ubuntu/pnpm-tools/npm-cli.js"},
			want: "npx",
		},
		{
			name: "Windows pnpm executable",
			env:  map[string]string{"npm_execpath": `C:\Tools\pnpm.cmd`},
			want: "pnpx",
		},
		{
			name: "falls back to npx for yarn",
			env:  map[string]string{"npm_config_user_agent": "yarn/1.22.0 npm/? node/v22.0.0"},
			want: "npx",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := DetectRunner(tc.env); got != tc.want {
				t.Fatalf("DetectRunner() = %q, want %q", got, tc.want)
			}
		})
	}
}
