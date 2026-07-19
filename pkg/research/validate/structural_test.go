package validate_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/research/spec"
	"github.com/go-go-golems/researchctl/pkg/research/validate"
)

func TestValidFixturesPass(t *testing.T) {
	for _, name := range []string{"valid_minimal_project", "valid_simulation_sprint"} {
		t.Run(name, func(t *testing.T) {
			project := mustRead(t, name)
			result := validate.ValidateProject(project)
			if !result.OK() {
				t.Fatalf("expected valid fixture, got %#v", result.Issues)
			}
		})
	}
}

func TestUnknownReviewRuleTypeWarnsButDoesNotFail(t *testing.T) {
	project := mustRead(t, "valid_plugin_defined_rule")
	result := validate.ValidateProject(project)
	if !result.OK() {
		t.Fatalf("unknown plugin-defined rule type should warn, not fail: %#v", result.Issues)
	}
	if !hasCode(result, "unknown_review_rule_type") {
		t.Fatalf("expected unknown_review_rule_type warning, got %#v", result.Issues)
	}
	for _, issue := range result.Issues {
		if issue.Code == "unknown_review_rule_type" && issue.Severity != validate.SeverityWarning {
			t.Fatalf("expected warning severity, got %#v", issue)
		}
	}
}

func TestInvalidFixturesFailWithExpectedCodes(t *testing.T) {
	tests := []struct {
		fixture string
		code    string
	}{
		{fixture: "invalid_duplicate_ids", code: "duplicate_id"},
		{fixture: "invalid_missing_reference", code: "missing_reference"},
		{fixture: "invalid_status", code: "invalid_status"},
		{fixture: "invalid_cycle", code: "dependency_cycle"},
	}
	for _, tt := range tests {
		t.Run(tt.fixture, func(t *testing.T) {
			project := mustRead(t, tt.fixture)
			result := validate.ValidateProject(project)
			if result.OK() {
				t.Fatalf("expected invalid fixture")
			}
			if !hasCode(result, tt.code) {
				t.Fatalf("expected code %q in %#v", tt.code, result.Issues)
			}
		})
	}
}

func TestInvalidFixtureGoldenOutputs(t *testing.T) {
	for _, fixture := range []string{"invalid_duplicate_ids", "invalid_missing_reference", "invalid_status", "invalid_cycle"} {
		t.Run(fixture, func(t *testing.T) {
			project := mustRead(t, fixture)
			result := validate.ValidateProject(project)
			got, err := json.MarshalIndent(result, "", "  ")
			if err != nil {
				t.Fatalf("marshal result: %v", err)
			}
			got = append(got, '\n')
			goldenPath := filepath.Join("..", "..", "..", "testdata", "fixtures", fixture, "validation.golden.json")
			want, err := os.ReadFile(goldenPath)
			if err != nil {
				t.Fatalf("read golden: %v", err)
			}
			if string(got) != string(want) {
				t.Fatalf("validation output mismatch\nwant:\n%s\ngot:\n%s", want, got)
			}
		})
	}
}

func TestReferenceTargetKindsAreValidated(t *testing.T) {
	project := &spec.ResearchProjectSpec{
		SchemaVersion: spec.SupportedSchemaVersion,
		Kind:          spec.KindResearchProject,
		ID:            "PRJ-WRONG-REFERENCE",
		Name:          "Wrong reference kind",
		Goals: []spec.GoalSpec{{
			ID:       "GOAL-1",
			Title:    "A goal is not a hypothesis",
			Status:   spec.StatusPlanned,
			Priority: spec.PriorityP1,
		}},
		Experiments: []spec.ExperimentSpec{{
			ID:         "EXP-1",
			Title:      "Experiment with an invalid hypothesis reference",
			Status:     spec.StatusPlanned,
			Priority:   spec.PriorityP1,
			Hypotheses: []spec.ID{"GOAL-1"},
		}},
	}

	result := validate.ValidateProject(project)
	if !hasCode(result, "invalid_reference_kind") {
		t.Fatalf("expected invalid_reference_kind, got %#v", result.Issues)
	}
}

func TestProjectSchemaV2RequiresStableProjectID(t *testing.T) {
	project := &spec.ResearchProjectSpec{SchemaVersion: spec.SupportedSchemaVersion, Kind: spec.KindResearchProject, Name: "missing id"}
	if result := validate.ValidateProject(project); !hasCode(result, "required_project_id") {
		t.Fatalf("expected required_project_id, got %#v", result.Issues)
	}
	project.ID = "project-lowercase"
	if result := validate.ValidateProject(project); !hasCode(result, "invalid_project_id") {
		t.Fatalf("expected invalid_project_id, got %#v", result.Issues)
	}
	project.ID = "PRJ-STABLE-ID"
	project.SchemaVersion = 1
	if result := validate.ValidateProject(project); !hasCode(result, "unsupported_schema_version") {
		t.Fatalf("expected schema v1 hard cutover, got %#v", result.Issues)
	}
}

func TestNilProjectFails(t *testing.T) {
	result := validate.ValidateProject(nil)
	if result.OK() || !hasCode(result, "nil_project") {
		t.Fatalf("expected nil_project error, got %#v", result.Issues)
	}
}

func mustRead(t *testing.T, fixture string) *spec.ResearchProjectSpec {
	t.Helper()
	project, err := spec.ReadProject(filepath.Join("..", "..", "..", "testdata", "fixtures", fixture, "project.yaml"))
	if err != nil {
		t.Fatalf("read fixture %s: %v", fixture, err)
	}
	return project
}

func hasCode(result validate.Result, code string) bool {
	for _, issue := range result.Issues {
		if issue.Code == code {
			return true
		}
	}
	return false
}
