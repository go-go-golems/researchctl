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
	if !strings.Contains(out, `"experiments": 1`) {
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

func TestExperimentRunCommand(t *testing.T) {
	root := t.TempDir()
	out, err := execute("experiment", "run", "../../../testdata/codesign/valid_two_device/run.yaml", "--out", root, "--run-id", "run-test", "--events", "--output", "json")
	if err != nil {
		t.Fatalf("experiment run failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, `"manifestPath"`) || !strings.Contains(out, `"runId": "run-test"`) {
		t.Fatalf("bad experiment run output: %s", out)
	}
	if _, err := os.Stat(filepath.Join(root, "experiments", "EXP-001", "runs", "run-test_cpu-sim", "run_manifest.json")); err != nil {
		t.Fatalf("expected manifest: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "experiments", "EXP-001", "runs", "run-test_cpu-sim", "events.jsonl")); err != nil {
		t.Fatalf("expected events: %v", err)
	}
}

func TestExperimentRunCommandInvalidSpec(t *testing.T) {
	out, err := execute("experiment", "run", "../../../testdata/codesign/invalid_missing_root/run.yaml", "--out", t.TempDir(), "--output", "json")
	if err == nil {
		t.Fatalf("expected invalid run spec error")
	}
	if !strings.Contains(out, "unsupported_schema_version") {
		t.Fatalf("expected validation output, got %s", out)
	}
}

func TestExperimentScaffoldRunCommand(t *testing.T) {
	root := t.TempDir()
	out, err := execute("experiment", "scaffold-run", "../../../testdata/fixtures/valid_simulation_sprint/project.yaml", "EXP-001", "--out", root, "--output", "json")
	if err != nil {
		t.Fatalf("scaffold run failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, `"experimentId": "EXP-001"`) {
		t.Fatalf("bad scaffold output: %s", out)
	}
	if _, err := os.Stat(filepath.Join(root, "experiments", "EXP-001", "run.yaml")); err != nil {
		t.Fatalf("expected scaffolded run spec: %v", err)
	}
}

func TestExperimentImportManifestCommand(t *testing.T) {
	out, err := execute("experiment", "import-manifest", "../../../testdata/fixtures/codesign_manifest_project/project.yaml", "../../../pkg/codesign/artifacts/testdata/offload_breakeven_manifest.golden.json", "--dry-run", "--output", "json")
	if err != nil {
		t.Fatalf("import manifest failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, `"operation": "add-evidence"`) || !strings.Contains(out, `"operation": "update-experiment-status"`) {
		t.Fatalf("bad import manifest output: %s", out)
	}
}
