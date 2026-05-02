// tokens.go implements token counting, limiting, and pagination.
package incur

import (
	"sync"
	"unicode/utf8"

	tiktoken "github.com/pkoukk/tiktoken-go"
)

var tokenEncoding struct {
	once sync.Once
	enc  *tiktoken.Tiktoken
}

// EstimateTokenCount estimates LLM token count for text.
func EstimateTokenCount(text string) int {
	if enc := getTokenEncoding(); enc != nil {
		return len(enc.EncodeOrdinary(text))
	}
	return estimateTokenCountFallback(text)
}

// SliceByTokens returns a token-window approximation of text.
func SliceByTokens(text string, offset int, limit int) string {
	if enc := getTokenEncoding(); enc != nil {
		if offset < 0 {
			offset = 0
		}
		if limit < 0 {
			limit = 0
		}
		if limit == 0 {
			return ""
		}
		tokens := enc.EncodeOrdinary(text)
		if offset >= len(tokens) {
			return ""
		}
		end := offset + limit
		if end > len(tokens) {
			end = len(tokens)
		}
		return enc.Decode(tokens[offset:end])
	}
	return sliceByTokensFallback(text, offset, limit)
}

func getTokenEncoding() *tiktoken.Tiktoken {
	tokenEncoding.once.Do(func() {
		enc, err := tiktoken.GetEncoding("cl100k_base")
		if err == nil {
			tokenEncoding.enc = enc
		}
	})
	return tokenEncoding.enc
}

func estimateTokenCountFallback(text string) int {
	if text == "" {
		return 0
	}
	count := 0
	inToken := false
	for _, r := range text {
		if r == ' ' || r == '\n' || r == '\t' || r == '\r' {
			if inToken {
				inToken = false
			}
			continue
		}
		if !inToken {
			count++
			inToken = true
		}
	}
	if count == 0 && utf8.RuneCountInString(text) > 0 {
		return 1
	}
	return count
}

func sliceByTokensFallback(text string, offset int, limit int) string {
	if offset < 0 {
		offset = 0
	}
	if limit < 0 {
		limit = 0
	}
	if text == "" || limit == 0 {
		return ""
	}

	type span struct {
		start int
		end   int
	}
	spans := []span{}
	inToken := false
	start := 0
	for i, r := range text {
		if r == ' ' || r == '\n' || r == '\t' || r == '\r' {
			if inToken {
				spans = append(spans, span{start: start, end: i})
				inToken = false
			}
			continue
		}
		if !inToken {
			start = i
			inToken = true
		}
	}
	if inToken {
		spans = append(spans, span{start: start, end: len(text)})
	}
	if offset >= len(spans) {
		return ""
	}
	endToken := offset + limit
	if endToken > len(spans) {
		endToken = len(spans)
	}
	startByte := spans[offset].start
	endByte := spans[endToken-1].end
	return text[startByte:endByte]
}
