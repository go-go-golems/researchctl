package cmds_test

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/researchctl/cmd/researchctl/cmds"
)

func execute(args ...string) (string, error) {
	root := cmds.NewRootCommand()
	buf := &bytes.Buffer{}
	root.SetOut(buf)
	root.SetErr(buf)
	root.SetArgs(args)
	err := root.Execute()
	return buf.String(), err
}

func TestValidateCommandValidFixture(t *testing.T) {
	out, err := execute("validate", "../../../testdata/fixtures/valid_minimal_project/project.yaml", "--output", "json")
	if err != nil {
		t.Fatalf("validate failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, `"issues": []`) && !strings.Contains(out, `"issues": null`) {
		t.Fatalf("expected issues output, got %s", out)
	}
}

func TestValidateCommandInvalidFixture(t *testing.T) {
	out, err := execute("validate", "../../../testdata/fixtures/invalid_missing_reference/project.yaml", "--output", "json")
	if err == nil {
		t.Fatalf("expected validation failure")
	}
	if !strings.Contains(out, "missing_reference") {
		t.Fatalf("expected missing_reference, got %s", out)
	}
}

func TestExportCommand(t *testing.T) {
	out, err := execute("export", "../../../testdata/fixtures/valid_minimal_project/project.yaml", "--format", "json")
	if err != nil {
		t.Fatalf("export failed: %v", err)
	}
	if !strings.Contains(out, `"kind": "ResearchProject"`) {
		t.Fatalf("bad export: %s", out)
	}
}

func TestStatusCommand(t *testing.T) {
	out, err := execute("status", "--project", "../../../testdata/fixtures/valid_simulation_sprint/project.yaml", "--output", "json")
	if err != nil {
		t.Fatalf("status failed: %v", err)
	}
	if !strings.Contains(out, `"id": "PRJ-SIMULATION-SPRINT"`) || !strings.Contains(out, `"experiments": 1`) {
		t.Fatalf("bad status: %s", out)
	}
}

func TestApplyDryRunCommand(t *testing.T) {
	out, err := execute("apply", "../../../testdata/fixtures/valid_simulation_sprint/project.yaml", "--dry-run", "--out", t.TempDir(), "--output", "json")
	if err != nil {
		t.Fatalf("apply dry-run failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, `"path": "research/project.yaml"`) || !strings.Contains(out, `"action": "create"`) {
		t.Fatalf("bad dry-run: %s", out)
	}
}

func TestApplyWritesFiles(t *testing.T) {
	root := t.TempDir()
	out, err := execute("apply", "../../../testdata/fixtures/valid_minimal_project/project.yaml", "--out", root, "--output", "json")
	if err != nil {
		t.Fatalf("apply failed: %v\n%s", err, out)
	}
	if _, err := os.Stat(filepath.Join(root, "research", "project.yaml")); err != nil {
		t.Fatalf("expected project.yaml: %v", err)
	}
}

func TestCheckDoneCommandCompleteAndIncomplete(t *testing.T) {
	out, err := execute("check-done", "EXP-DONE", "--project", "../../../testdata/fixtures/complete_done_project/project.yaml", "--output", "json")
	if err != nil {
		t.Fatalf("check-done complete failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, `"ok": true`) {
		t.Fatalf("expected ok check: %s", out)
	}

	out, err = execute("check-done", "EXP-TODO", "--project", "../../../testdata/fixtures/incomplete_done_project/project.yaml", "--output", "json")
	if err == nil {
		t.Fatalf("expected incomplete check to fail")
	}
	if !strings.Contains(out, `"ok": false`) || !strings.Contains(out, "experiment must be done") {
		t.Fatalf("expected actionable failure, got %s", out)
	}
}

func TestRenderCommand(t *testing.T) {
	out, err := execute("render", "RPT-DONE", "--project", "../../../testdata/fixtures/complete_done_project/project.yaml")
	if err != nil {
		t.Fatalf("render failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "# Done report") || !strings.Contains(out, "## Hypotheses") {
		t.Fatalf("bad render: %s", out)
	}
}

func TestServeCommandIsRegistered(t *testing.T) {
	out, err := execute("serve", "--help")
	if err != nil {
		t.Fatalf("serve help failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, "Serve the local researchctl web workbench") || !strings.Contains(out, "--session-db") {
		t.Fatalf("bad serve help: %s", out)
	}
}

func TestExperimentRunCommandRunsJavaScriptExperiment(t *testing.T) {
	root := t.TempDir()
	script := filepath.Join(root, "experiment.js")
	if err := os.WriteFile(script, []byte(`
const codesign = require("codesign");
const ctx = codesign.context();
const run = codesign.runSpec("cli js experiment")
  .experiment("EXP-CLI-JS")
  .backend("cpu-sim")
  .topology(t => t.cpu("cpu0", { speed: 1 }))
  .workload(w => w.fixed({ count: 2, interarrivalNs: 0 }).stage("infer", { computeUnits: 10, supportedDevices: ["cpu0"] }))
  .policy("first_available")
  .metrics(m => m.requestCount("requests"));
const result = run.run({ runId: ctx.runId || "cli-run" });
codesign.writeArtifacts(run, result, { out: ctx.out, events: ctx.events, projectId: ctx.projectId });
`), 0o644); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(root, "out")
	out, err := execute("experiment", "run", script, "--out", outDir, "--run-id", "run-test", "--project-id", "PROJ", "--events", "--output", "json")
	if err != nil {
		t.Fatalf("experiment run failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, `"entry"`) || !strings.Contains(out, `"runId": "run-test"`) {
		t.Fatalf("bad experiment run output: %s", out)
	}
	base := filepath.Join(outDir, "experiments", "EXP-CLI-JS", "runs", "run-test_cpu-sim")
	if _, err := os.Stat(filepath.Join(base, "run_manifest.yaml")); err != nil {
		t.Fatalf("expected manifest: %v", err)
	}
	if _, err := os.Stat(filepath.Join(base, "events.yaml")); err != nil {
		t.Fatalf("expected events: %v", err)
	}
}

func TestExperimentRunCommandRejectsYAML(t *testing.T) {
	out, err := execute("experiment", "run", "../../../testdata/codesign/valid_two_device/run.yaml", "--out", t.TempDir(), "--output", "json")
	if err == nil {
		t.Fatalf("expected YAML experiment input to be rejected")
	}
	if !strings.Contains(out, "only accepts .js") {
		t.Fatalf("expected .js rejection, got %s", out)
	}
}

func TestExperimentLegacyRunSweepAndScaffoldCommandsAreAbsent(t *testing.T) {
	out, err := execute("experiment", "--help")
	if err != nil {
		t.Fatalf("experiment help failed: %v\n%s", err, out)
	}
	if strings.Contains(out, "run-sweep") || strings.Contains(out, "scaffold-run") {
		t.Fatalf("legacy commands should be absent, got help: %s", out)
	}
}

func TestLaboratoryImportWalkingSkeleton(t *testing.T) {
	database := filepath.Join(t.TempDir(), "lab.sqlite")
	project := "../../../testdata/fixtures/valid_minimal_project/project.yaml"
	runExport := "../../../ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/fixtures/lab-contracts/v1/run-export.codesign.json"

	out, err := execute("lab", "migrate", "--project", project, "--database", database, "--dry-run", "--output", "json")
	if err != nil || !strings.Contains(out, `"pending": [`) {
		t.Fatalf("migration dry-run failed: %v\n%s", err, out)
	}
	if _, err := os.Stat(database); !os.IsNotExist(err) {
		t.Fatalf("migration dry-run created database: %v", err)
	}
	out, err = execute("lab", "init", "--project", project, "--database", database, "--output", "json")
	if err != nil || !strings.Contains(out, `"applied": true`) {
		t.Fatalf("lab init failed: %v\n%s", err, out)
	}
	if out, err = execute("experiment", "import-run", runExport, "--project", project, "--database", database, "--experiment", "EXP-MISSING", "--dry-run", "--output", "json"); err == nil {
		t.Fatalf("missing experiment unexpectedly accepted:\n%s", out)
	}
	alternateProjectData, err := os.ReadFile(project)
	if err != nil {
		t.Fatal(err)
	}
	alternateProject := filepath.Join(t.TempDir(), "project.yaml")
	alternateProjectData = bytes.Replace(alternateProjectData, []byte("PRJ-MINIMAL"), []byte("PRJ-ALTERNATE"), 1)
	if err := os.WriteFile(alternateProject, alternateProjectData, 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err = execute("lab", "status", "--project", alternateProject, "--database", database, "--output", "json"); err == nil {
		t.Fatalf("mismatched project ownership unexpectedly accepted:\n%s", out)
	}

	out, err = execute("experiment", "import-run", runExport, "--project", project, "--database", database, "--experiment", "EXP-001", "--dry-run", "--output", "json")
	if err != nil || !strings.Contains(out, `"runs": 1`) || !strings.Contains(out, `"ok": true`) {
		t.Fatalf("import dry-run failed: %v\n%s", err, out)
	}
	out, err = execute("lab", "status", "--project", project, "--database", database, "--output", "json")
	if err != nil || !strings.Contains(out, `"lab_runs": 0`) {
		t.Fatalf("dry-run mutated lab: %v\n%s", err, out)
	}
	out, err = execute("experiment", "import-run", runExport, "--project", project, "--database", database, "--experiment", "EXP-001", "--output", "json")
	if err != nil || !strings.Contains(out, `"runId": "run_01JZ0000000000000000000000"`) {
		t.Fatalf("import failed: %v\n%s", err, out)
	}
	out, err = execute("experiment", "import-run", runExport, "--project", project, "--database", database, "--experiment", "EXP-001", "--output", "json")
	if err != nil || !strings.Contains(out, `"reused": true`) {
		t.Fatalf("idempotent reimport failed: %v\n%s", err, out)
	}
	out, err = execute("lab", "runs", "list", "--project", project, "--database", database, "--output", "json")
	if err != nil || !strings.Contains(out, `"attemptCount": 2`) {
		t.Fatalf("run list failed: %v\n%s", err, out)
	}
	out, err = execute("lab", "runs", "show", "run_01JZ0000000000000000000000", "--project", project, "--database", database, "--output", "json")
	if err != nil || !strings.Contains(out, `"externalRunId": "run-test"`) {
		t.Fatalf("run show failed: %v\n%s", err, out)
	}
}

func TestExperimentImportManifestCommand(t *testing.T) {
	out, err := execute("experiment", "import-manifest", "../../../testdata/fixtures/codesign_manifest_project/project.yaml", "../../../pkg/codesign/artifacts/testdata/offload_breakeven_manifest.golden.yaml", "--dry-run", "--output", "json")
	if err != nil {
		t.Fatalf("import manifest failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, `"operation": "add-evidence"`) || !strings.Contains(out, `"operation": "update-experiment-status"`) {
		t.Fatalf("bad import manifest output: %s", out)
	}
}
