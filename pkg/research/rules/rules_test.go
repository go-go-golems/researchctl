package rules_test

import (
	"path/filepath"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/research/rules"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
)

func readFixture(t *testing.T, name string) *spec.ResearchProjectSpec {
	t.Helper()
	project, err := spec.ReadProject(filepath.Join("..", "..", "..", "testdata", "fixtures", name, "project.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return project
}

func TestDoneExperimentRule(t *testing.T) {
	ok, err := rules.CheckEntity(readFixture(t, "complete_done_project"), "EXP-DONE", nil)
	if err != nil {
		t.Fatalf("complete check: %v", err)
	}
	if !ok.OK || len(ok.Findings) != 0 {
		t.Fatalf("expected complete experiment, got %#v", ok)
	}
	fail, err := rules.CheckEntity(readFixture(t, "incomplete_done_project"), "EXP-TODO", nil)
	if err != nil {
		t.Fatalf("incomplete check: %v", err)
	}
	if fail.OK || len(fail.Findings) == 0 {
		t.Fatalf("expected failed experiment gate, got %#v", fail)
	}
}

func TestAcceptedDecisionRule(t *testing.T) {
	result, err := rules.CheckEntity(readFixture(t, "complete_done_project"), "DEC-DONE", nil)
	if err != nil {
		t.Fatalf("decision check: %v", err)
	}
	if !result.OK {
		t.Fatalf("expected accepted decision to pass: %#v", result.Findings)
	}
}

func TestResolvedHypothesisRule(t *testing.T) {
	ok, err := rules.CheckEntity(readFixture(t, "complete_done_project"), "H-DONE", nil)
	if err != nil {
		t.Fatalf("hypothesis check: %v", err)
	}
	if !ok.OK {
		t.Fatalf("expected resolved hypothesis: %#v", ok.Findings)
	}
	fail, err := rules.CheckEntity(readFixture(t, "incomplete_done_project"), "H-TODO", nil)
	if err != nil {
		t.Fatalf("incomplete hypothesis check: %v", err)
	}
	if fail.OK || len(fail.Findings) == 0 {
		t.Fatalf("expected unresolved hypothesis failure: %#v", fail)
	}
}

func TestDoneExperimentRuleAcceptsManifestMetrics(t *testing.T) {
	result, err := rules.CheckEntity(readFixture(t, "codesign_manifest_evidence_project"), "EXP-001", nil)
	if err != nil {
		t.Fatalf("manifest experiment check: %v", err)
	}
	if !result.OK {
		t.Fatalf("expected manifest-backed experiment to pass: %#v", result.Findings)
	}
}
