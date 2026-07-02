package experimentrun_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/codesign/artifacts"
	"github.com/go-go-golems/researchctl/pkg/research/experimentrun"
	researchspec "github.com/go-go-golems/researchctl/pkg/research/spec"
)

func TestStableEvidenceID(t *testing.T) {
	got := experimentrun.StableEvidenceID("EXP-001", "run:test/1")
	if got != "EVD-EXP-001-run-test-1" {
		t.Fatalf("bad id: %s", got)
	}
}

func TestPlanManifestImport(t *testing.T) {
	project, err := researchspec.ReadProject(filepath.Join("..", "..", "..", "testdata", "fixtures", "codesign_manifest_project", "project.yaml"))
	if err != nil {
		t.Fatalf("read project: %v", err)
	}
	manifest, err := artifacts.ReadManifest(filepath.Join("..", "..", "codesign", "artifacts", "testdata", "offload_breakeven_manifest.golden.yaml"))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	plan, err := experimentrun.PlanManifestImport(project, manifest, experimentrun.Options{ManifestPath: "experiments/EXP-001/runs/run-test/run_manifest.yaml"})
	if err != nil {
		t.Fatalf("plan import: %v", err)
	}
	if len(plan.Patches) != 2 {
		t.Fatalf("expected evidence and status patches, got %#v", plan.Patches)
	}
	if plan.Patches[0].Operation != "add-evidence" || plan.Patches[1].Operation != "update-experiment-status" {
		t.Fatalf("bad patch ops: %#v", plan.Patches)
	}
	evidence, ok := plan.Patches[0].Value.(researchspec.EvidenceSpec)
	if !ok {
		t.Fatalf("bad evidence value: %#v", plan.Patches[0].Value)
	}
	if evidence.ID == "" || len(evidence.Supports) != 1 || evidence.ArtifactRefs[0] == "" {
		t.Fatalf("bad evidence: %#v", evidence)
	}
}

func TestPlanManifestImportGolden(t *testing.T) {
	project, err := researchspec.ReadProject(filepath.Join("..", "..", "..", "testdata", "fixtures", "codesign_manifest_project", "project.yaml"))
	if err != nil {
		t.Fatalf("read project: %v", err)
	}
	manifest, err := artifacts.ReadManifest(filepath.Join("..", "..", "codesign", "artifacts", "testdata", "offload_breakeven_manifest.golden.yaml"))
	if err != nil {
		t.Fatalf("read manifest: %v", err)
	}
	plan, err := experimentrun.PlanManifestImport(project, manifest, experimentrun.Options{ManifestPath: "experiments/EXP-001/runs/run-test/run_manifest.yaml"})
	if err != nil {
		t.Fatalf("plan import: %v", err)
	}
	got, err := json.MarshalIndent(plan, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	golden, err := os.ReadFile(filepath.Join("testdata", "offload_breakeven_patch.golden.json"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	var gotJSON, goldenJSON any
	if err := json.Unmarshal(got, &gotJSON); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(golden, &goldenJSON); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotJSON, goldenJSON) {
		t.Fatalf("patch mismatch\nwant: %s\ngot: %s", string(golden), string(got))
	}
}

func TestPlanManifestImportMissingExperiment(t *testing.T) {
	project, err := researchspec.ReadProject(filepath.Join("..", "..", "..", "testdata", "fixtures", "codesign_manifest_project", "project.yaml"))
	if err != nil {
		t.Fatalf("read project: %v", err)
	}
	manifest := &artifacts.RunManifest{RunID: "run", ExperimentID: "EXP-MISSING", Backend: "cpu-sim"}
	if _, err := experimentrun.PlanManifestImport(project, manifest, experimentrun.Options{}); err == nil {
		t.Fatalf("expected missing experiment error")
	}
}
