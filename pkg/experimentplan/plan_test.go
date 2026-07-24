package experimentplan

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/lab"
)

func TestCanonicalIgnoresJSONObjectOrder(t *testing.T) {
	left := fixturePlan()
	right := fixturePlan()
	left.Cases[0].Factors = json.RawMessage(`{"size":10,"mode":"fast"}`)
	left.Cases[0].Specification.CanonicalIdentity.Factors = json.RawMessage(`{"mode":"fast","size":10}`)
	right.Cases[0].Factors = json.RawMessage(`{"mode":"fast","size":10}`)
	right.Cases[0].Specification.CanonicalIdentity.Factors = json.RawMessage(`{"size":10,"mode":"fast"}`)
	leftBytes, leftDigest, err := Canonical(left)
	if err != nil {
		t.Fatal(err)
	}
	rightBytes, rightDigest, err := Canonical(right)
	if err != nil {
		t.Fatal(err)
	}
	if leftDigest != rightDigest || !bytes.Equal(leftBytes, rightBytes) {
		t.Fatalf("canonical plans differ:\n%s\n%s", leftBytes, rightBytes)
	}
}

func TestNormalizeRejectsZeroConcurrency(t *testing.T) {
	plan := fixturePlan()
	plan.Execution.MaxConcurrent = 0
	_, err := Normalize(plan)
	if err == nil || !strings.Contains(err.Error(), "EXPERIMENT_PLAN_CONCURRENCY") {
		t.Fatalf("expected explicit zero concurrency to fail, got %v", err)
	}
}

func TestDecodeRejectsUnknownAndInvalidFields(t *testing.T) {
	payload, _, err := Canonical(fixturePlan())
	if err != nil {
		t.Fatal(err)
	}
	payload = bytes.Replace(payload, []byte(`"id":"fixture-plan"`), []byte(`"id":"fixture-plan","mystery":true`), 1)
	if _, err := DecodeBytes(payload); err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("expected unknown field error, got %v", err)
	}

	plan := fixturePlan()
	plan.Cases = append(plan.Cases, plan.Cases[0])
	plan.Cases[1].ID = plan.Cases[0].ID
	issues := Validate(plan)
	if !hasIssue(issues, "EXPERIMENT_PLAN_DUPLICATE_CASE") || !hasIssue(issues, "EXPERIMENT_PLAN_DUPLICATE_SPECIFICATION") {
		t.Fatalf("missing duplicate issues: %#v", issues)
	}
	plan = fixturePlan()
	plan.Cases[0].Replicates = 0
	if !hasIssue(Validate(plan), "EXPERIMENT_PLAN_REPLICATES") {
		t.Fatal("missing replicate issue")
	}
	plan = fixturePlan()
	plan.Cases[0].Factors = json.RawMessage(`{"different":true}`)
	if !hasIssue(Validate(plan), "EXPERIMENT_PLAN_FACTOR_MISMATCH") {
		t.Fatal("missing factor mismatch issue")
	}
}

func TestExpandDeclaredBlockedAndRandomized(t *testing.T) {
	plan := fixturePlan()
	plan.Cases = append(plan.Cases, fixtureCase("second", 2, 20))
	declared, err := Expand(plan)
	if err != nil {
		t.Fatal(err)
	}
	if got := scheduleKeys(declared); !reflect.DeepEqual(got, []string{"first/1", "first/2", "first/3", "second/1", "second/2"}) {
		t.Fatalf("declared order: %v", got)
	}
	plan.Ordering.Strategy = OrderingBlocked
	blocked, err := Expand(plan)
	if err != nil {
		t.Fatal(err)
	}
	if got := scheduleKeys(blocked); !reflect.DeepEqual(got, []string{"first/1", "second/1", "first/2", "second/2", "first/3"}) {
		t.Fatalf("blocked order: %v", got)
	}
	seed := int64(42)
	plan.Ordering = OrderingPolicy{Strategy: OrderingRandomized, Seed: &seed}
	one, err := Expand(plan)
	if err != nil {
		t.Fatal(err)
	}
	two, err := Expand(plan)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(scheduleKeys(one), scheduleKeys(two)) || reflect.DeepEqual(scheduleKeys(one), scheduleKeys(declared)) {
		t.Fatalf("randomized order is not reproducible and distinct: %v / %v", scheduleKeys(one), scheduleKeys(two))
	}
}

func TestRandomizedRequiresSeed(t *testing.T) {
	plan := fixturePlan()
	plan.Ordering = OrderingPolicy{Strategy: OrderingRandomized}
	if !hasIssue(Validate(plan), "EXPERIMENT_PLAN_ORDERING_SEED") {
		t.Fatal("expected explicit seed issue")
	}
}

func fixturePlan() ExperimentPlan {
	return ExperimentPlan{SchemaVersion: SchemaVersion, ID: "fixture-plan", ExperimentID: "EXP-001", Cases: []ExperimentCase{fixtureCase("first", 3, 10)}, Ordering: OrderingPolicy{Strategy: OrderingDeclared}, Execution: ExecutionPolicy{MaxConcurrent: 2}}
}

func fixtureCase(id string, replicates, delay int) ExperimentCase {
	factors, _ := json.Marshal(map[string]any{"delayMs": delay})
	identity := lab.ExecutionIdentity{SchemaVersion: lab.ExecutionSpecSchemaVersion, IdentityScheme: lab.ExecutionIdentityScheme, Domain: "fixture", DomainSchemaVersion: "fixture/v1", Inputs: []lab.ArtifactRef{}, DomainConfig: json.RawMessage(`{"operation":"sleep"}`), RequestedMeasures: []lab.MeasureDefinition{{Name: "fixture.elapsed", ValueKind: "number", Unit: "ms", Required: true}}, Factors: factors}
	return ExperimentCase{ID: id, Specification: lab.SpecificationRecord{CanonicalIdentity: identity, DisplayName: id}, Factors: factors, Replicates: replicates}
}

func hasIssue(issues []Issue, code string) bool {
	for _, issue := range issues {
		if issue.Code == code {
			return true
		}
	}
	return false
}

func scheduleKeys(schedule []DesiredRun) []string {
	result := make([]string, len(schedule))
	for index, item := range schedule {
		result[index] = fmt.Sprintf("%s/%d", item.CaseID, item.ReplicateIndex)
	}
	return result
}
