package incur

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestReferenceHopLimit(t *testing.T) {
	for _, count := range []int{maxOpenAPIRefHops, maxOpenAPIRefHops + 1} {
		t.Run(fmt.Sprint(count), func(t *testing.T) {
			schemas := make(map[string]any)
			for i := 1; i < count; i++ {
				schemas[fmt.Sprintf("S%d", i)] = map[string]string{"$ref": fmt.Sprintf("#/components/schemas/S%d", i+1)}
			}
			schemas[fmt.Sprintf("S%d", count)] = map[string]string{"type": "integer"}
			data, err := json.Marshal(schemas)
			if err != nil {
				t.Fatal(err)
			}
			doc := json.RawMessage(fmt.Sprintf(`{
				"openapi": "3.0.0",
				"paths": {"/": {"get": {"operationId": "list", "parameters": [
					{"name":"count","in":"query","schema":{"$ref":"#/components/schemas/S1"}}
				]}}},
				"components": {"schemas": %s}
			}`, data))
			cmd, err := GenerateCommands(doc, http.NotFoundHandler(), OpenAPIOptions{})
			if count > maxOpenAPIRefHops {
				if err == nil || !strings.Contains(err.Error(), "reference depth") || len(cmd) != 0 {
					t.Fatalf("expected explicit reference depth error without commands, got %v, %v", cmd, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := cmd["list"].OptionsSchema.ResolveType("count"); got != "integer" {
				t.Fatalf("count type = %q", got)
			}
		})
	}
}
