package experimentservice

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-go-golems/researchctl/pkg/experimentplan"
	"github.com/go-go-golems/researchctl/pkg/lab"
)

func TestExecuteBoundsConcurrencyAndResumesTerminalRuns(t *testing.T) {
	plan := servicePlan(3, 2)
	firstID, _, _ := lab.ExecutionID(plan.Cases[0].Specification.CanonicalIdentity)
	fake := &fakeLaboratory{root: t.TempDir(), existing: map[string]*experimentplan.ExistingRun{key(firstID, 1): {RunID: "run-existing", SpecificationID: firstID, ReplicateIndex: 1, ProjectID: "PROJECT", ExperimentID: "EXP-1", Status: "succeeded", AttemptCount: 2}}, delay: 20 * time.Millisecond}
	result, err := Execute(context.Background(), fake, "PROJECT", plan, fakeRunner{}, Options{MaxAttempts: 2, Environment: json.RawMessage(`{"existing":"preserved"}`)})
	if err != nil {
		t.Fatal(err)
	}
	if result.Scheduled != 6 || result.Resumed != 1 || result.Executed != 5 || result.Failed != 0 {
		t.Fatalf("unexpected counts: %+v", result)
	}
	if fake.maximum > 2 {
		t.Fatalf("maximum concurrency %d exceeds policy", fake.maximum)
	}
	if result.Items[0].Disposition != "resumed" || result.Items[0].AttemptCount != 2 {
		t.Fatalf("existing run not resumed: %+v", result.Items[0])
	}
	if _, err := os.Stat(filepath.Join(fake.root, filepath.FromSlash(result.PlanArtifact))); err != nil {
		t.Fatalf("plan artifact missing: %v", err)
	}
	if len(fake.environments) != result.Executed {
		t.Fatalf("expected plan provenance on every executed run, got %d environments", len(fake.environments))
	}
	for _, environment := range fake.environments {
		var decoded struct {
			Existing string `json:"existing"`
			Plan     struct {
				SchemaVersion string `json:"schemaVersion"`
				PlanID        string `json:"planId"`
				PlanDigest    string `json:"planDigest"`
				PlanArtifact  string `json:"planArtifact"`
			} `json:"researchctlExperimentPlan"`
		}
		if err := json.Unmarshal(environment, &decoded); err != nil {
			t.Fatal(err)
		}
		if decoded.Existing != "preserved" || decoded.Plan.SchemaVersion != "researchctl-experiment-plan-provenance/v1" || decoded.Plan.PlanID != result.PlanID || decoded.Plan.PlanDigest != result.PlanDigest || decoded.Plan.PlanArtifact != result.PlanArtifact {
			t.Fatalf("unexpected durable plan provenance: %+v", decoded)
		}
	}
}

func TestExecuteFailFastStopsPendingWork(t *testing.T) {
	plan := servicePlan(5, 1)
	plan.Execution = experimentplan.ExecutionPolicy{MaxConcurrent: 1, FailFast: true}
	fake := &fakeLaboratory{root: t.TempDir(), existing: map[string]*experimentplan.ExistingRun{}, failAt: 1}
	result, err := Execute(context.Background(), fake, "PROJECT", plan, fakeRunner{}, Options{})
	if err == nil {
		t.Fatal("expected execution error")
	}
	if result.Executed != 1 || result.Failed != 1 {
		t.Fatalf("fail-fast executed unexpected work: %+v", result)
	}
	for _, item := range result.Items[1:] {
		if item.Disposition != "not-started" {
			t.Fatalf("pending item started after failure: %+v", item)
		}
	}
}

func TestExecuteContinuesAfterFailureWhenFailFastIsFalse(t *testing.T) {
	plan := servicePlan(4, 1)
	plan.Execution = experimentplan.ExecutionPolicy{MaxConcurrent: 1, FailFast: false}
	fake := &fakeLaboratory{root: t.TempDir(), existing: map[string]*experimentplan.ExistingRun{}, failAt: 1}
	result, err := Execute(context.Background(), fake, "PROJECT", plan, fakeRunner{}, Options{})
	if err == nil {
		t.Fatal("expected joined execution error")
	}
	if result.Executed != 4 || result.Failed != 1 {
		t.Fatalf("non-fail-fast plan did not finish remaining work: %+v", result)
	}
}

func TestExecuteRefusesActiveRunRecoveryGuess(t *testing.T) {
	plan := servicePlan(1, 1)
	id, _, _ := lab.ExecutionID(plan.Cases[0].Specification.CanonicalIdentity)
	fake := &fakeLaboratory{root: t.TempDir(), existing: map[string]*experimentplan.ExistingRun{key(id, 1): {RunID: "active-run", SpecificationID: id, ReplicateIndex: 1, ProjectID: "PROJECT", ExperimentID: "EXP-1", Status: "active"}}}
	if _, err := Execute(context.Background(), fake, "PROJECT", plan, fakeRunner{}, Options{}); err == nil || !strings.Contains(err.Error(), "explicit recovery") {
		t.Fatalf("expected explicit active-run recovery error, got %v", err)
	}
}

func TestInspectReportsPendingActiveAndTerminal(t *testing.T) {
	plan := servicePlan(3, 1)
	one, _, _ := lab.ExecutionID(plan.Cases[0].Specification.CanonicalIdentity)
	two, _, _ := lab.ExecutionID(plan.Cases[1].Specification.CanonicalIdentity)
	fake := &fakeLaboratory{root: t.TempDir(), existing: map[string]*experimentplan.ExistingRun{key(one, 1): {RunID: "one", SpecificationID: one, ReplicateIndex: 1, ProjectID: "PROJECT", ExperimentID: "EXP-1", Status: "active"}, key(two, 1): {RunID: "two", SpecificationID: two, ReplicateIndex: 1, ProjectID: "PROJECT", ExperimentID: "EXP-1", Status: "failed"}}}
	status, err := Inspect(context.Background(), fake, "PROJECT", plan)
	if err != nil {
		t.Fatal(err)
	}
	if status.Desired != 3 || status.Pending != 1 || status.Active != 1 || status.Terminal != 1 {
		t.Fatalf("unexpected status: %+v", status)
	}
}

type fakeLaboratory struct {
	root         string
	existing     map[string]*experimentplan.ExistingRun
	delay        time.Duration
	failAt       int
	mu           sync.Mutex
	active       int
	maximum      int
	calls        int
	environments []json.RawMessage
}

func (f *fakeLaboratory) ArtifactRoot() string { return f.root }
func (f *fakeLaboratory) FindPlanRun(_ context.Context, specificationID string, replicate int64) (*experimentplan.ExistingRun, error) {
	return f.existing[key(specificationID, replicate)], nil
}
func (f *fakeLaboratory) Execute(ctx context.Context, specification lab.SpecificationRecord, _, _ string, _ lab.Runner, options lab.ExecuteOptions) (*lab.ExecutionResult, error) {
	f.mu.Lock()
	f.calls++
	call := f.calls
	f.environments = append(f.environments, append(json.RawMessage(nil), options.Environment...))
	f.active++
	if f.active > f.maximum {
		f.maximum = f.active
	}
	f.mu.Unlock()
	defer func() { f.mu.Lock(); f.active--; f.mu.Unlock() }()
	select {
	case <-time.After(f.delay):
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	id, _, _ := lab.ExecutionID(specification.CanonicalIdentity)
	result := &lab.ExecutionResult{SpecificationID: id, RunID: "run-new", Status: "succeeded", Attempts: []lab.AttemptInfo{{ID: "attempt", Index: 1, Status: "succeeded"}}}
	if call == f.failAt {
		result.Status = "failed"
		return result, errors.New("fixture failure")
	}
	return result, nil
}

type fakeRunner struct{}

func (fakeRunner) Name() string    { return "fixture.runner" }
func (fakeRunner) Version() string { return "v1" }
func (fakeRunner) Domains() []lab.DomainVersion {
	return []lab.DomainVersion{{Domain: "fixture", SchemaVersion: "fixture/v1"}}
}
func (fakeRunner) Start(context.Context, lab.AttemptRequest, lab.ObservationSink) error { return nil }

func servicePlan(caseCount, replicates int) experimentplan.ExperimentPlan {
	cases := make([]experimentplan.ExperimentCase, caseCount)
	for index := range cases {
		factors, _ := json.Marshal(map[string]any{"case": index})
		identity := lab.ExecutionIdentity{SchemaVersion: lab.ExecutionSpecSchemaVersion, IdentityScheme: lab.ExecutionIdentityScheme, Domain: "fixture", DomainSchemaVersion: "fixture/v1", Inputs: []lab.ArtifactRef{}, DomainConfig: json.RawMessage(`{"operation":"echo"}`), RequestedMeasures: []lab.MeasureDefinition{}, Factors: factors}
		cases[index] = experimentplan.ExperimentCase{ID: string(rune('a' + index)), Specification: lab.SpecificationRecord{CanonicalIdentity: identity, DisplayName: "fixture"}, Factors: factors, Replicates: replicates}
	}
	return experimentplan.ExperimentPlan{SchemaVersion: experimentplan.SchemaVersion, ID: "service-plan", ExperimentID: "EXP-1", Cases: cases, Ordering: experimentplan.OrderingPolicy{Strategy: experimentplan.OrderingDeclared}, Execution: experimentplan.ExecutionPolicy{MaxConcurrent: 2}}
}

func key(id string, replicate int64) string { return fmt.Sprintf("%s/%d", id, replicate) }
