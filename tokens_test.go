package incur

import (
	"strings"
	"testing"
)

func TestTokens(t *testing.T) {
	text := "one two three four"
	if got := EstimateTokenCount(text); got != 4 {
		t.Fatalf("EstimateTokenCount() = %d, want 4", got)
	}
	if got := strings.TrimSpace(SliceByTokens(text, 1, 2)); got != "two three" {
		t.Fatalf("SliceByTokens() = %q", got)
	}
}
