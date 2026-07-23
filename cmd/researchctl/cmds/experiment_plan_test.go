package cmds

import (
	"encoding/json"
	"testing"
)

func TestRerunEnvironmentRecordsParentAndReason(t *testing.T) {
	got, err := rerunEnvironment(json.RawMessage(`{"inheritedEnvironmentVariables":["TOKEN"]}`), "run-parent", "REVIEW-REPEAT")
	if err != nil {
		t.Fatal(err)
	}
	var value map[string]any
	if err := json.Unmarshal(got, &value); err != nil {
		t.Fatal(err)
	}
	metadata, ok := value["researchctlRerun"].(map[string]any)
	if !ok || metadata["parentRunId"] != "run-parent" || metadata["reason"] != "REVIEW-REPEAT" {
		t.Fatalf("missing rerun custody: %#v", value)
	}
	if _, ok := value["inheritedEnvironmentVariables"]; !ok {
		t.Fatalf("runner environment was discarded: %#v", value)
	}
}
