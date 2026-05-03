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
