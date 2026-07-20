package labprogress

import (
	"strings"
	"testing"
	"time"
)

func TestEnvelopeValidation(t *testing.T) {
	valid := Envelope{SchemaVersion: SchemaVersionV1, Type: "rag.preparation.workflow.progress/v1", OccurredAt: time.Now().UTC(), WorkflowID: "rag-prep-123", Counts: Counts{Ready: 2, Succeeded: 3, Failed: 1, Total: 6}}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}
	invalid := valid
	invalid.Counts.Total = 7
	if err := invalid.Validate(); err == nil || !strings.Contains(err.Error(), "does not equal") {
		t.Fatalf("error=%v", err)
	}
}
