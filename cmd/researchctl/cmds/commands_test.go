package cmds_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/researchctl/cmd/researchctl/cmds"
	"github.com/go-go-golems/researchctl/pkg/lab"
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

func TestExperimentDoesNotRegisterRetiredDomainCommand(t *testing.T) {
	root := cmds.NewRootCommand()
	experiment, _, err := root.Find([]string{"experiment"})
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]bool{"run": true, "execute-spec": true, "validate-plan": true, "explain-plan": true, "run-plan": true, "plan-status": true, "rerun": true, "import-run": true}
	for _, command := range experiment.Commands() {
		if !expected[command.Name()] {
			t.Fatalf("unexpected domain-specific experiment command %q", command.Name())
		}
		delete(expected, command.Name())
	}
	if len(expected) != 0 {
		t.Fatalf("missing generic experiment commands: %#v", expected)
	}
}

func TestExperimentRegistersGenericExecuteSpecCommand(t *testing.T) {
	root := cmds.NewRootCommand()
	command, _, err := root.Find([]string{"experiment", "execute-spec"})
	if err != nil {
		t.Fatal(err)
	}
	if command == nil || command.Name() != "execute-spec" {
		t.Fatalf("command = %#v", command)
	}
	for _, flag := range []string{"runner-command", "runner-arg", "runner-name", "runner-version", "runner-cancel-grace", "secret-env", "experiment-id", "max-attempts", "timeout"} {
		if command.Flags().Lookup(flag) == nil {
			t.Fatalf("execute-spec is missing --%s", flag)
		}
	}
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

func TestExportCommandRejectsUnsupportedFormat(t *testing.T) {
	_, err := execute("export", "../../../testdata/fixtures/valid_minimal_project/project.yaml", "--format", "toml")
	if err == nil {
		t.Fatalf("expected unsupported format to be rejected")
	}
	if !strings.Contains(err.Error(), "unsupported export format") || !strings.Contains(err.Error(), "toml") {
		t.Fatalf("expected unsupported-format error mentioning toml, got: %v", err)
	}
}

func TestExportCommandDefaultsToYAML(t *testing.T) {
	out, err := execute("export", "../../../testdata/fixtures/valid_minimal_project/project.yaml")
	if err != nil {
		t.Fatalf("export failed: %v", err)
	}
	if !strings.Contains(out, "kind: ResearchProject") {
		t.Fatalf("expected YAML output, got: %s", out)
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

func TestAnalysisCommandsAndClosedSpecValidation(t *testing.T) {
	root := cmds.NewRootCommand()
	analysis, _, err := root.Find([]string{"analysis"})
	if err != nil {
		t.Fatal(err)
	}
	expected := map[string]bool{"validate": true, "run": true, "show": true, "render": true}
	for _, command := range analysis.Commands() {
		delete(expected, command.Name())
	}
	if len(expected) > 0 {
		t.Fatalf("missing analysis commands: %#v", expected)
	}
	path := filepath.Join(t.TempDir(), "analysis.js")
	if err := os.WriteFile(path, []byte(`module.exports={schemaVersion:"researchctl-analysis-spec/v1",id:"fixture",groupBy:[],reducers:[{name:"runs",kind:"count"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := execute("analysis", "validate", path, "--output", "json")
	if err != nil {
		t.Fatalf("analysis validate: %v\n%s", err, out)
	}
	if !strings.Contains(out, `"valid": true`) || !strings.Contains(out, `"sourceDigest": "sha256:`) {
		t.Fatalf("bad analysis validation: %s", out)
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

func TestExperimentRunCommandRunsThroughLaboratory(t *testing.T) {
	root := t.TempDir()
	projectData, err := os.ReadFile("../../../testdata/fixtures/valid_minimal_project/project.yaml")
	if err != nil {
		t.Fatal(err)
	}
	projectPath := filepath.Join(root, "project.yaml")
	if err := os.WriteFile(projectPath, projectData, 0o644); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(root, "experiment.js")
	if err := os.WriteFile(script, []byte(`
const codesign = require("codesign");
module.exports = codesign.runSpec("cli laboratory experiment")
  .experiment("EXP-001")
  .backend("cpu-sim")
  .topology(t => t.cpu("cpu0", { speed: 1 }))
  .workload(w => w.fixed({ count: 2, interarrivalNs: 0 }).stage("infer", { computeUnits: 10, supportedDevices: ["cpu0"] }))
  .policy("first_available")
  .metrics(m => m.requestCount("requests").tasksByDevice("tasks_by_device"));
`), 0o644); err != nil {
		t.Fatal(err)
	}
	database := filepath.Join(root, ".researchctl", "lab.sqlite")
	if out, err := execute("lab", "init", "--project", projectPath, "--database", database, "--output", "json"); err != nil {
		t.Fatalf("lab init failed: %v\n%s", err, out)
	}
	out, err := execute("experiment", "run", script, "--project", projectPath, "--database", database, "--output", "json")
	if err != nil {
		t.Fatalf("experiment run failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, `"status": "succeeded"`) || !strings.Contains(out, `"valueKind": "object"`) || !strings.Contains(out, `"tasks_by_device"`) {
		t.Fatalf("bad laboratory experiment output: %s", out)
	}
	if !strings.Contains(out, `"uri": "runs/run_`) || !strings.Contains(out, `"kind": "codesign-events"`) {
		t.Fatalf("expected project-local verified artifacts: %s", out)
	}
	status, err := execute("lab", "status", "--project", projectPath, "--database", database, "--output", "json")
	if err != nil || !strings.Contains(status, `"lab_runs": 1`) || !strings.Contains(status, `"lab_run_attempts": 1`) {
		t.Fatalf("bad laboratory status: %v\n%s", err, status)
	}
}

func TestExperimentExecuteSpecCommandRunsGenericWorker(t *testing.T) {
	root := t.TempDir()
	projectData, err := os.ReadFile("../../../testdata/fixtures/valid_minimal_project/project.yaml")
	if err != nil {
		t.Fatal(err)
	}
	projectPath := filepath.Join(root, "project.yaml")
	if err := os.WriteFile(projectPath, projectData, 0o644); err != nil {
		t.Fatal(err)
	}
	database := filepath.Join(root, ".researchctl", "lab.sqlite")
	if out, err := execute("lab", "init", "--project", projectPath, "--database", database, "--output", "json"); err != nil {
		t.Fatalf("lab init failed: %v\n%s", err, out)
	}
	identity := lab.ExecutionIdentity{
		SchemaVersion: lab.ExecutionSpecSchemaVersion, IdentityScheme: lab.ExecutionIdentityScheme,
		Domain: "echo", DomainSchemaVersion: "echo/v1", Inputs: []lab.ArtifactRef{},
		DomainConfig:      json.RawMessage(`{"message":"cli"}`),
		RequestedMeasures: []lab.MeasureDefinition{{Name: "echo.count", ValueKind: "number", Unit: "items", Required: true}},
		Factors:           json.RawMessage(`{}`),
	}
	id, _, err := lab.ExecutionID(identity)
	if err != nil {
		t.Fatal(err)
	}
	specification := lab.SpecificationRecord{ID: id, IdentityScheme: lab.ExecutionIdentityScheme, CanonicalIdentity: identity, DisplayName: "CLI echo", Provenance: json.RawMessage(`{}`), Labels: map[string]string{}}
	specificationJSON, err := json.Marshal(specification)
	if err != nil {
		t.Fatal(err)
	}
	specificationPath := filepath.Join(root, "specification.json")
	if err := os.WriteFile(specificationPath, specificationJSON, 0o644); err != nil {
		t.Fatal(err)
	}
	worker := filepath.Join(root, "echo.sh")
	workerScript := `#!/bin/sh
cat >/dev/null
printf '%s\n' \
'{"type":"hello","hello":{"protocolVersion":"researchctl-runner-stdio/v1","runner":{"name":"echo","resolvedVersion":"echo/v1"},"domains":[{"domain":"echo","schemaVersion":"echo/v1"}]}}' \
'{"type":"metric","metric":{"name":"echo.count","value":1,"numericProjection":1,"unit":"items"}}' \
'{"type":"complete","complete":{"status":"succeeded","payload":{"ok":true}}}'
`
	if err := os.WriteFile(worker, []byte(workerScript), 0o755); err != nil {
		t.Fatal(err)
	}
	out, err := execute("experiment", "execute-spec", specificationPath,
		"--project", projectPath, "--database", database, "--experiment-id", "EXP-001",
		"--runner-command", worker, "--runner-name", "echo", "--runner-version", "echo/v1", "--output", "json")
	if err != nil {
		t.Fatalf("execute-spec failed: %v\n%s", err, out)
	}
	if !strings.Contains(out, `"status": "succeeded"`) || !strings.Contains(out, `"echo.count"`) {
		t.Fatalf("unexpected execute-spec output: %s", out)
	}
}

func TestExperimentRunCommandRejectsYAML(t *testing.T) {
	out, err := execute("experiment", "run", "../../../testdata/codesign/valid_two_device/run.yaml", "--project", "../../../testdata/fixtures/valid_minimal_project/project.yaml", "--output", "json")
	if err == nil {
		t.Fatalf("expected YAML experiment input to be rejected")
	}
	if !strings.Contains(out, "only accepts .js") {
		t.Fatalf("expected .js rejection, got %s", out)
	}
}

func TestExperimentRunUsesLaboratoryFlagsOnly(t *testing.T) {
	out, err := execute("experiment", "run", "--help")
	if err != nil {
		t.Fatal(err)
	}
	for _, removed := range []string{"--out ", "--events", "--run-id", "--project-id", "--strict "} {
		if strings.Contains(out, removed) {
			t.Fatalf("legacy runner flag %s should be absent:\n%s", removed, out)
		}
	}
	for _, required := range []string{"--project", "--database", "--max-attempts", "--timeout"} {
		if !strings.Contains(out, required) {
			t.Fatalf("laboratory runner flag %s is missing:\n%s", required, out)
		}
	}
}

func TestExperimentPlanRunnerExposesCancellationGrace(t *testing.T) {
	out, err := execute("experiment", "run-plan", "--help")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "--runner-cancel-grace") {
		t.Fatalf("plan runner cancellation grace is missing:\n%s", out)
	}
}

func TestHelpLoadsScraperWorkflowRunnerGuide(t *testing.T) {
	out, err := execute("help", "researchctl-scraper-workflow-runner")
	if err != nil {
		t.Fatal(err)
	}
	for _, expected := range []string{"Run Scraper Workflow V3 experiments", "workflow.retries", "scraper-workflow-execution/v2", "workflow-observations/v1", "runner-cancel-grace"} {
		if !strings.Contains(out, expected) {
			t.Fatalf("runner guide is missing %q:\n%s", expected, out)
		}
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
	out, err = execute("lab", "runs", "follow", "run_01JZ0000000000000000000000", "--project", project, "--database", database, "--interval", "1ms")
	if err != nil || !strings.Contains(out, `"schemaVersion":"researchctl-lab-follow/v1"`) {
		t.Fatalf("run follow failed: %v\n%s", err, out)
	}
}

func TestExperimentPlanValidationExplanationAndHelp(t *testing.T) {
	plan := "../../../examples/lab/experiment-plan.js"
	out, err := execute("experiment", "validate-plan", plan, "--output", "json")
	if err != nil || !strings.Contains(out, `"valid": true`) || !strings.Contains(out, `"caseCount": 2`) {
		t.Fatalf("validate plan failed: %v\n%s", err, out)
	}
	out, err = execute("experiment", "explain-plan", plan, "--output", "json")
	if err != nil || !strings.Contains(out, `"runCount": 6`) || !strings.Contains(out, `"planDigest": "sha256:`) {
		t.Fatalf("explain plan failed: %v\n%s", err, out)
	}
	out, err = execute("help", "researchctl-experiment-plans")
	if err != nil || !strings.Contains(out, "Run reproducible experiment plans") || !strings.Contains(out, "Create an explicit child rerun") {
		t.Fatalf("plan help missing: %v\n%s", err, out)
	}
}
