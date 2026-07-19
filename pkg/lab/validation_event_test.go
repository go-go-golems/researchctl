package lab

import "testing"

func TestEventTypePatternAllowsVersionedNamespace(t *testing.T) {
	for _, value := range []string{"rag.query.progress/v1", "rag.phase.progress/v1"} {
		if !eventTypePattern.MatchString(value) {
			t.Fatalf("event type %q rejected", value)
		}
	}
	if eventTypePattern.MatchString("rag query progress/v1") {
		t.Fatal("unsafe event type accepted")
	}
}
