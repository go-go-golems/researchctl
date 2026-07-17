package spec

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

func TestRealTTCGoldenExecutionIdentity(t *testing.T) {
	data, err := os.ReadFile("testdata/researchctl-execution-specification.json")
	if err != nil {
		t.Fatal(err)
	}
	var record lab.SpecificationRecord
	if err := json.Unmarshal(data, &record); err != nil {
		t.Fatal(err)
	}
	if err := lab.ValidateExecutionIdentity(record.CanonicalIdentity); err != nil {
		t.Fatalf("golden identity is invalid: %v", err)
	}
	id, _, err := lab.ExecutionID(record.CanonicalIdentity)
	if err != nil {
		t.Fatal(err)
	}
	var expected struct {
		SchemaVersion   string `json:"schemaVersion"`
		SpecificationID string `json:"specificationId"`
	}
	expectedData, err := os.ReadFile("testdata/expected-identity.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(expectedData, &expected); err != nil {
		t.Fatal(err)
	}
	if expected.SchemaVersion != DomainSchemaVersion || id != expected.SpecificationID || record.ID != id {
		t.Fatalf("golden identity mismatch: schema=%s computed=%s expected=%s record=%s", expected.SchemaVersion, id, expected.SpecificationID, record.ID)
	}
}
