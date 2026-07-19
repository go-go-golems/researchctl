package filesystem_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/research/filesystem"
	"github.com/go-go-golems/researchctl/pkg/research/spec"
)

func fixture(t *testing.T) *spec.ResearchProjectSpec {
	t.Helper()
	p, err := spec.ReadProject(filepath.Join("..", "..", "..", "testdata", "fixtures", "valid_simulation_sprint", "project.yaml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return p
}

func TestBuildPlanDryRunPaths(t *testing.T) {
	plan, err := filesystem.BuildPlan(fixture(t), filesystem.Options{RootDir: t.TempDir()})
	if err != nil {
		t.Fatalf("build plan: %v", err)
	}
	want := map[string]bool{
		"research/project.yaml":    true,
		"research/hypotheses.yaml": true,
		"experiments/EXP-001_copy-vs-compute-break-even-simulation/experiment.yaml":        true,
		"experiments/EXP-001_copy-vs-compute-break-even-simulation/runbook.md":             true,
		"research/decisions/DEC-001_start-with-cpu-simulation-before-hardware-backends.md": true,
		"research/sources/SRC-001_cpu-gpu-codesign-architecture-context.md":                true,
		"research/reports/RPT-001_sprint-summary.md":                                       true,
		"research/views/VIEW-001_sprint-board.md":                                          true,
	}
	for _, f := range plan.Files {
		delete(want, f.Path)
		if f.Action != filesystem.ActionCreate {
			t.Fatalf("expected create for %s, got %s", f.Path, f.Action)
		}
	}
	if len(want) != 0 {
		t.Fatalf("missing paths: %#v", want)
	}
}

func TestBuildPlanSanitizesIDPathSegments(t *testing.T) {
	project := &spec.ResearchProjectSpec{
		SchemaVersion: spec.SupportedSchemaVersion,
		Kind:          spec.KindResearchProject,
		ID:            "PRJ-PATH-SAFETY",
		Name:          "path safety",
		Experiments: []spec.ExperimentSpec{{
			ID:       "../EXP-001",
			Title:    "Path traversal attempt",
			Status:   spec.StatusPlanned,
			Priority: spec.PriorityP1,
		}},
	}
	plan, err := filesystem.BuildPlan(project, filesystem.Options{RootDir: t.TempDir()})
	if err != nil {
		t.Fatalf("build plan: %v", err)
	}
	for _, f := range plan.Files {
		if filepath.IsAbs(f.Path) || strings.Contains(f.Path, "..") {
			t.Fatalf("unsafe generated path: %s", f.Path)
		}
	}
}

func TestBuildPlanRejectsCollidingGeneratedPaths(t *testing.T) {
	// safeIDSegment collapses both "EXP.A" and "EXP-A" to "EXP-A", so two
	// distinct valid entity IDs must not silently produce the same experiment
	// directory and overwrite each other on apply.
	project := &spec.ResearchProjectSpec{
		SchemaVersion: spec.SupportedSchemaVersion,
		Kind:          spec.KindResearchProject,
		ID:            "PRJ-COLLISION",
		Name:          "collision",
		Experiments: []spec.ExperimentSpec{{
			ID:       "EXP.A",
			Title:    "First experiment",
			Status:   spec.StatusPlanned,
			Priority: spec.PriorityP1,
		}, {
			ID:       "EXP-A",
			Title:    "First experiment",
			Status:   spec.StatusPlanned,
			Priority: spec.PriorityP1,
		}},
	}
	_, err := filesystem.BuildPlan(project, filesystem.Options{RootDir: t.TempDir()})
	if err == nil {
		t.Fatalf("expected a duplicate-path error for colliding experiment IDs")
	}
	if !strings.Contains(err.Error(), "duplicate generated path") || !strings.Contains(err.Error(), "EXP-A") {
		t.Fatalf("expected duplicate-path error mentioning EXP-A, got: %v", err)
	}
}

func TestExecuteCreatesAndSecondPlanSkips(t *testing.T) {
	root := t.TempDir()
	plan, err := filesystem.BuildPlan(fixture(t), filesystem.Options{RootDir: root})
	if err != nil {
		t.Fatalf("build plan: %v", err)
	}
	res, err := filesystem.Execute(context.Background(), plan)
	if err != nil {
		t.Fatalf("execute: %v", err)
	}
	if len(res.Written) == 0 {
		t.Fatalf("expected writes")
	}
	second, err := filesystem.BuildPlan(fixture(t), filesystem.Options{RootDir: root})
	if err != nil {
		t.Fatalf("second plan: %v", err)
	}
	for _, f := range second.Files {
		if f.Action != filesystem.ActionSkipExisting {
			t.Fatalf("expected skip for %s, got %s", f.Path, f.Action)
		}
	}
}

func TestHandAuthoredConflictAndForce(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "research", "project.yaml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("hand authored\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	plan, err := filesystem.BuildPlan(fixture(t), filesystem.Options{RootDir: root})
	if err != nil {
		t.Fatalf("build plan: %v", err)
	}
	if plan.Files[0].Action != filesystem.ActionConflict {
		t.Fatalf("expected conflict, got %s", plan.Files[0].Action)
	}
	if _, err := filesystem.Execute(context.Background(), plan); err == nil {
		t.Fatalf("expected conflict execute error")
	}
	forced, err := filesystem.BuildPlan(fixture(t), filesystem.Options{RootDir: root, Force: true})
	if err != nil {
		t.Fatalf("forced plan: %v", err)
	}
	if forced.Files[0].Action != filesystem.ActionUpdateForced {
		t.Fatalf("expected forced update, got %s", forced.Files[0].Action)
	}
}

func TestGeneratedFileUpdates(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "research", "project.yaml")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("# "+filesystem.GeneratedMarker+"\nold: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	plan, err := filesystem.BuildPlan(fixture(t), filesystem.Options{RootDir: root})
	if err != nil {
		t.Fatalf("build plan: %v", err)
	}
	if plan.Files[0].Action != filesystem.ActionUpdateGenerated {
		t.Fatalf("expected generated update, got %s", plan.Files[0].Action)
	}
}
