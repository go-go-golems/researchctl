package spec

import (
	"encoding/json"
	"testing"
)

func TestEmbeddedSchemasAreValidJSON(t *testing.T) {
	for name, raw := range map[string][]byte{"domain": DomainSchemaJSON, "query trace": QueryTraceSchemaJSON} {
		var value map[string]any
		if err := json.Unmarshal(raw, &value); err != nil {
			t.Fatalf("%s schema is invalid JSON: %v", name, err)
		}
		if value["$schema"] == nil || value["$id"] == nil {
			t.Fatalf("%s schema is missing identity fields", name)
		}
	}
}
