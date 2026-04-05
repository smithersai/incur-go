package internal

import (
	"strings"
	"unicode"
)

// ToKebab converts a camelCase string to kebab-case.
func ToKebab(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsUpper(r) {
			b.WriteByte('-')
			b.WriteRune(unicode.ToLower(r))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Levenshtein computes the Levenshtein edit distance between two strings.
func Levenshtein(a, b string) int {
	m := len(a)
	n := len(b)

	dp := make([]int, n+1)
	for i := range dp {
		dp[i] = i
	}

	for i := 1; i <= m; i++ {
		prev := dp[0]
		dp[0] = i
		for j := 1; j <= n; j++ {
			tmp := dp[j]
			if a[i-1] == b[j-1] {
				dp[j] = prev
			} else {
				dp[j] = 1 + min(prev, dp[j], dp[j-1])
			}
			prev = tmp
		}
	}
	return dp[n]
}

// Suggest finds the closest match from candidates using tiered scoring:
// prefix match (best) -> contains match -> fuzzy match within threshold.
// Returns empty string if no match is found.
func Suggest(input string, candidates []string) string {
	lower := strings.ToLower(input)

	var threshold int
	if len(input) <= 4 {
		threshold = 2
	} else {
		threshold = len(input) / 2
	}

	best := ""
	bestScore := int(^uint(0) >> 1) // max int

	for _, c := range candidates {
		lc := strings.ToLower(c)
		dist := Levenshtein(lower, lc)

		var score int
		if strings.HasPrefix(lc, lower) && lc != lower {
			// prefix match — best tier
			score = dist
		} else if strings.Contains(lc, lower) {
			// contains match — middle tier
			score = 100 + dist
		} else if dist <= threshold {
			// fuzzy match — last tier
			score = 200 + dist
		} else {
			continue
		}

		if score < bestScore {
			bestScore = score
			best = c
		}
	}
	return best
}
