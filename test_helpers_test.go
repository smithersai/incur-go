package incur

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func mustRequest(t *testing.T, method string, target string, body io.Reader) *http.Request {
	t.Helper()
	req, err := http.NewRequest(method, "http://localhost"+target, body)
	if err != nil {
		t.Fatal(err)
	}
	return req
}

func mustJSON(t *testing.T, value any) string {
	t.Helper()
	data, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(data))
}
