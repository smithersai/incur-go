package incur

import (
	"bytes"
	"strings"
	"testing"
)

func TestOutputPolicy(t *testing.T) {
	t.Run("default all displays data in human mode", func(t *testing.T) {
		cli := New("test")
		cli.Command("ping", pongCommand(""))
		out, err := servePolicy(t, cli, []string{"ping"}, true)
		if err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		if !strings.Contains(out, "pong: true") {
			t.Fatalf("output = %q, want pong data", out)
		}
	})

	t.Run("agent-only on command suppresses data in human mode", func(t *testing.T) {
		cli := New("test")
		cli.Command("ping", pongCommand(OutputPolicyAgentOnly))
		out, err := servePolicy(t, cli, []string{"ping"}, true)
		if err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		if out != "" {
			t.Fatalf("output = %q, want empty", out)
		}
	})

	t.Run("agent-only on command outputs in explicit json mode", func(t *testing.T) {
		cli := New("test")
		cli.Command("ping", pongCommand(OutputPolicyAgentOnly))
		out, err := servePolicy(t, cli, []string{"ping", "--json"}, true)
		if err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		if !strings.Contains(out, `"pong"`) {
			t.Fatalf("output = %q, want JSON data", out)
		}
	})

	t.Run("agent-only on root CLI is inherited by commands", func(t *testing.T) {
		cli := New("test", WithOutputPolicy(OutputPolicyAgentOnly))
		cli.Command("ping", pongCommand(""))
		out, err := servePolicy(t, cli, []string{"ping"}, true)
		if err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		if out != "" {
			t.Fatalf("output = %q, want empty", out)
		}
	})

	t.Run("agent-only on group is inherited by child commands", func(t *testing.T) {
		cli := New("test")
		sub := New("sub", WithOutputPolicy(OutputPolicyAgentOnly))
		sub.Command("ping", pongCommand(""))
		cli.Group("sub", sub)
		out, err := servePolicy(t, cli, []string{"sub", "ping"}, true)
		if err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		if out != "" {
			t.Fatalf("output = %q, want empty", out)
		}
	})

	t.Run("command overrides group output policy", func(t *testing.T) {
		cli := New("test")
		sub := New("sub", WithOutputPolicy(OutputPolicyAgentOnly))
		sub.Command("ping", pongCommand(OutputPolicyAll))
		cli.Group("sub", sub)
		out, err := servePolicy(t, cli, []string{"sub", "ping"}, true)
		if err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		if !strings.Contains(out, "pong: true") {
			t.Fatalf("output = %q, want pong data", out)
		}
	})

	t.Run("agent-only suppresses streaming chunks in human mode", func(t *testing.T) {
		cli := New("test")
		cli.Command("stream", streamCommand(OutputPolicyAgentOnly))
		out, err := servePolicy(t, cli, []string{"stream"}, true)
		if err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		if out != "" {
			t.Fatalf("output = %q, want empty", out)
		}
	})

	t.Run("agent-only still shows errors in human mode", func(t *testing.T) {
		cli := New("test")
		cli.Command("fail", &CommandDef{
			OutputPolicy: OutputPolicyAgentOnly,
			Handler: func(ctx *CommandContext) (any, error) {
				return ctx.Error(ErrorOpts{Code: "FAILED", Message: "something broke"}), nil
			},
		})
		out, err := servePolicy(t, cli, []string{"fail"}, true)
		if err == nil {
			t.Fatalf("ServeWithOptions() error = nil, want error")
		}
		if !strings.Contains(out, "something broke") {
			t.Fatalf("output = %q, want error message", out)
		}
	})

	t.Run("agent-only still shows CTA in human mode", func(t *testing.T) {
		cli := New("test")
		cli.Command("ping", &CommandDef{
			OutputPolicy: OutputPolicyAgentOnly,
			Handler: func(ctx *CommandContext) (any, error) {
				return ctx.OK(map[string]any{"pong": true}, ResultOptions{
					CTA: &CTABlock{Commands: []any{"ping"}},
				}), nil
			},
		})
		out, err := servePolicy(t, cli, []string{"ping"}, true)
		if err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		if strings.Contains(out, "pong") || !strings.Contains(out, "ping") {
			t.Fatalf("output = %q, want CTA without data", out)
		}
	})

	t.Run("agent-only displays data when not human", func(t *testing.T) {
		cli := New("test")
		cli.Command("ping", pongCommand(OutputPolicyAgentOnly))
		out, err := servePolicy(t, cli, []string{"ping"}, false)
		if err != nil {
			t.Fatalf("ServeWithOptions() error = %v", err)
		}
		if !strings.Contains(out, "pong") {
			t.Fatalf("output = %q, want pong data", out)
		}
	})

	t.Run("all displays data regardless of human mode", func(t *testing.T) {
		cli := New("test")
		cli.Command("ping", pongCommand(OutputPolicyAll))
		human, err := servePolicy(t, cli, []string{"ping"}, true)
		if err != nil {
			t.Fatalf("ServeWithOptions(human) error = %v", err)
		}
		piped, err := servePolicy(t, cli, []string{"ping"}, false)
		if err != nil {
			t.Fatalf("ServeWithOptions(piped) error = %v", err)
		}
		if !strings.Contains(human, "pong") || !strings.Contains(piped, "pong") {
			t.Fatalf("human=%q piped=%q, want data in both", human, piped)
		}
	})

	t.Run("agent-only streaming suppresses when human and outputs when piped", func(t *testing.T) {
		cli := New("test")
		cli.Command("stream", streamCommand(OutputPolicyAgentOnly))
		human, err := servePolicy(t, cli, []string{"stream"}, true)
		if err != nil {
			t.Fatalf("ServeWithOptions(human) error = %v", err)
		}
		piped, err := servePolicy(t, cli, []string{"stream"}, false)
		if err != nil {
			t.Fatalf("ServeWithOptions(piped) error = %v", err)
		}
		if human != "" || !strings.Contains(piped, "step: 1") {
			t.Fatalf("human=%q piped=%q, want suppressed human and piped data", human, piped)
		}
	})

	t.Run("agent-only nested streaming still shows errors in human mode", func(t *testing.T) {
		cli := New("test")
		admin := New("admin", WithOutputPolicy(OutputPolicyAgentOnly))
		admin.Command("stream", &CommandDef{StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
			ch := make(chan any, 2)
			ch <- map[string]any{"step": 1}
			ch <- ctx.Error(ErrorOpts{Code: "STREAM_FAIL", Message: "stream failed"})
			close(ch)
			return ch, nil
		}})
		cli.Group("admin", admin)

		out, err := servePolicy(t, cli, []string{"admin", "stream"}, true)
		if err == nil {
			t.Fatal("ServeWithOptions() error = nil, want stream error")
		}
		if strings.Contains(out, "step: 1") || !strings.Contains(out, "stream failed") {
			t.Fatalf("output = %q, want error without suppressed chunk", out)
		}
	})
}

func pongCommand(policy OutputPolicy) *CommandDef {
	return &CommandDef{
		OutputPolicy: policy,
		Handler: func(ctx *CommandContext) (any, error) {
			return map[string]any{"pong": true}, nil
		},
	}
}

func streamCommand(policy OutputPolicy) *CommandDef {
	return &CommandDef{
		OutputPolicy: policy,
		StreamHandler: func(ctx *CommandContext) (<-chan any, error) {
			ch := make(chan any, 2)
			ch <- map[string]any{"step": 1}
			ch <- map[string]any{"step": 2}
			close(ch)
			return ch, nil
		},
	}
}

func servePolicy(t *testing.T, cli *Cli, argv []string, human bool) (string, error) {
	t.Helper()
	var out bytes.Buffer
	err := cli.ServeWithOptions(argv, ServeOptions{Stdout: &out, Human: &human})
	return out.String(), err
}
