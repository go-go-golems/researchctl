package labsqlite

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/codesign/labrunner"
	"github.com/go-go-golems/researchctl/pkg/experimentplan"
	"github.com/go-go-golems/researchctl/pkg/experimentservice"
	"github.com/go-go-golems/researchctl/pkg/lab"
)

func TestExperimentPlanExecutesSixRunsPreservesRetriesAndResumes(t *testing.T) {
	laboratory, store, base := newCodesignLaboratory(t)
	defer func() { _ = store.Close() }()
	plan := experimentplan.ExperimentPlan{SchemaVersion: experimentplan.SchemaVersion, ID: "sqlite-six-run-plan", ExperimentID: "EXP-001", Ordering: experimentplan.OrderingPolicy{Strategy: experimentplan.OrderingBlocked}, Execution: experimentplan.ExecutionPolicy{MaxConcurrent: 2}, Cases: []experimentplan.ExperimentCase{
		planCase(t, base, "short", 10),
		planCase(t, base, "long", 50),
	}}
	runner := &failFirstRunner{delegate: labrunner.New()}
	result, err := experimentservice.Execute(context.Background(), laboratory, "PRJ-EXECUTION", plan, runner, experimentservice.Options{MaxAttempts: 2, Environment: labrunner.Environment()})
	if err != nil {
		t.Fatal(err)
	}
	if result.Scheduled != 6 || result.Executed != 6 || result.Resumed != 0 || result.Failed != 0 {
		t.Fatalf("unexpected first execution: %+v", result)
	}
	attempts := 0
	for _, item := range result.Items {
		attempts += item.AttemptCount
		if item.Status != "succeeded" || item.RunID == "" {
			t.Fatalf("run did not succeed: %+v", item)
		}
	}
	if attempts != 7 {
		t.Fatalf("retry was counted as a replicate or lost: got %d attempts for 6 runs", attempts)
	}
	if _, err := os.Stat(filepath.Join(store.ArtifactRoot(), filepath.FromSlash(result.PlanArtifact))); err != nil {
		t.Fatalf("canonical plan artifact missing: %v", err)
	}
	for _, item := range result.Items {
		exported, exportErr := laboratory.ExportRun(context.Background(), item.RunID)
		if exportErr != nil {
			t.Fatal(exportErr)
		}
		for _, attempt := range exported.Attempts {
			var environment struct {
				Plan struct {
					PlanID       string `json:"planId"`
					PlanDigest   string `json:"planDigest"`
					PlanArtifact string `json:"planArtifact"`
				} `json:"researchctlExperimentPlan"`
			}
			if err := json.Unmarshal(attempt.Environment, &environment); err != nil {
				t.Fatal(err)
			}
			if environment.Plan.PlanID != result.PlanID || environment.Plan.PlanDigest != result.PlanDigest || environment.Plan.PlanArtifact != result.PlanArtifact {
				t.Fatalf("attempt lacks durable plan provenance: %+v", environment.Plan)
			}
		}
	}

	resumed, err := experimentservice.Execute(context.Background(), laboratory, "PRJ-EXECUTION", plan, labrunner.New(), experimentservice.Options{MaxAttempts: 1, Environment: labrunner.Environment()})
	if err != nil {
		t.Fatal(err)
	}
	if resumed.Executed != 0 || resumed.Resumed != 6 {
		t.Fatalf("resume created duplicate runs: %+v", resumed)
	}
	runs, err := store.ListRuns(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 6 {
		t.Fatalf("got %d laboratory runs, want 6", len(runs))
	}
	status, err := experimentservice.Inspect(context.Background(), laboratory, "PRJ-EXECUTION", plan)
	if err != nil {
		t.Fatal(err)
	}
	if status.Terminal != 6 || status.Pending != 0 || status.Active != 0 {
		t.Fatalf("unexpected plan status: %+v", status)
	}
}

func TestExperimentPlanResumesAfterPartialCompletion(t *testing.T) {
	laboratory, store, base := newCodesignLaboratory(t)
	defer func() { _ = store.Close() }()
	short := planCase(t, base, "short", 10)
	long := planCase(t, base, "long", 50)
	short.Replicates = 2
	partial := experimentplan.ExperimentPlan{SchemaVersion: experimentplan.SchemaVersion, ID: "partial", ExperimentID: "EXP-001", Cases: []experimentplan.ExperimentCase{short}, Ordering: experimentplan.OrderingPolicy{Strategy: experimentplan.OrderingDeclared}, Execution: experimentplan.ExecutionPolicy{MaxConcurrent: 1}}
	first, err := experimentservice.Execute(context.Background(), laboratory, "PRJ-EXECUTION", partial, labrunner.New(), experimentservice.Options{MaxAttempts: 1, Environment: labrunner.Environment()})
	if err != nil || first.Executed != 2 {
		t.Fatalf("partial execution failed: result=%+v err=%v", first, err)
	}
	short.Replicates = 3
	full := experimentplan.ExperimentPlan{SchemaVersion: experimentplan.SchemaVersion, ID: "full", ExperimentID: "EXP-001", Cases: []experimentplan.ExperimentCase{short, long}, Ordering: experimentplan.OrderingPolicy{Strategy: experimentplan.OrderingDeclared}, Execution: experimentplan.ExecutionPolicy{MaxConcurrent: 2}}
	resumed, err := experimentservice.Execute(context.Background(), laboratory, "PRJ-EXECUTION", full, labrunner.New(), experimentservice.Options{MaxAttempts: 1, Environment: labrunner.Environment()})
	if err != nil {
		t.Fatal(err)
	}
	if resumed.Resumed != 2 || resumed.Executed != 4 || resumed.Scheduled != 6 {
		t.Fatalf("partial resume did not reconcile exact identities: %+v", resumed)
	}
}

func planCase(t *testing.T, base lab.SpecificationRecord, id string, delay int) experimentplan.ExperimentCase {
	t.Helper()
	factors, err := json.Marshal(map[string]any{"delayMs": delay})
	if err != nil {
		t.Fatal(err)
	}
	base.ID = ""
	base.IdentityScheme = ""
	base.DisplayName = "codesign " + id
	base.CanonicalIdentity.Factors = factors
	return experimentplan.ExperimentCase{ID: id, Specification: base, Factors: factors, Replicates: 3}
}
