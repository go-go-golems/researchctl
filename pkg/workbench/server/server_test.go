package server_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-go-golems/researchctl/pkg/workbench/server"
	"github.com/rs/zerolog"
)

func newTestServer(t *testing.T) *server.Server {
	t.Helper()

	workspace := t.TempDir()
	workbench, err := server.New(context.Background(), server.Config{
		Workspace:     workspace,
		ArtifactsDir:  filepath.Join(workspace, "artifacts"),
		SessionDBPath: filepath.Join(workspace, ".researchctl", "workbench.sqlite"),
		Logger:        zerolog.Nop(),
	})
	if err != nil {
		t.Fatalf("new workbench server: %v", err)
	}
	t.Cleanup(func() { _ = workbench.Close() })
	return workbench
}

func TestHealthReturnsNormalizedPaths(t *testing.T) {
	workbench := newTestServer(t)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/workbench/health", nil)
	workbench.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var payload server.HealthResponse
	if err := json.NewDecoder(rec.Body).Decode(&payload); err != nil {
		t.Fatalf("decode health: %v", err)
	}
	if !payload.OK || payload.Workspace == "" || payload.ArtifactsDir == "" || payload.SessionDBPath == "" {
		t.Fatalf("incomplete health response: %#v", payload)
	}
	if !filepath.IsAbs(payload.Workspace) || !filepath.IsAbs(payload.ArtifactsDir) || !filepath.IsAbs(payload.SessionDBPath) {
		t.Fatalf("expected absolute paths: %#v", payload)
	}
}

func TestREPLSessionUsesLocalProtobufJSONHandlerAndWorkbenchModules(t *testing.T) {
	workbench := newTestServer(t)

	createRec := httptest.NewRecorder()
	createReq := httptest.NewRequest(http.MethodPost, "/api/sessions", nil)
	workbench.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create session: status %d body %s", createRec.Code, createRec.Body.String())
	}

	var createPayload map[string]any
	if err := json.NewDecoder(createRec.Body).Decode(&createPayload); err != nil {
		t.Fatalf("decode create response: %v", err)
	}
	if _, ok := createPayload["schemaVersion"]; !ok {
		t.Fatalf("expected protobuf JSON schemaVersion in create response, got %s", createRec.Body.String())
	}
	session, ok := createPayload["session"].(map[string]any)
	if !ok {
		t.Fatalf("expected session object, got %#v", createPayload)
	}
	sessionID, ok := session["id"].(string)
	if !ok || sessionID == "" {
		t.Fatalf("expected session id, got %#v", session)
	}

	source := `const researchctl = require("researchctl"); const codesign = require("codesign"); typeof researchctl.project + ":" + typeof codesign.runSpec`
	body := bytes.NewBufferString(`{"schemaVersion":1,"source":` + strconvQuote(source) + `}`)
	evalRec := httptest.NewRecorder()
	evalReq := httptest.NewRequest(http.MethodPost, "/api/sessions/"+sessionID+"/evaluate", body)
	evalReq.Header.Set("Content-Type", "application/json")
	workbench.ServeHTTP(evalRec, evalReq)
	if evalRec.Code != http.StatusOK {
		t.Fatalf("evaluate: status %d body %s", evalRec.Code, evalRec.Body.String())
	}
	if !strings.Contains(evalRec.Body.String(), `"schemaVersion"`) {
		t.Fatalf("expected protobuf JSON evaluate response, got %s", evalRec.Body.String())
	}
	if !strings.Contains(evalRec.Body.String(), "function:function") {
		t.Fatalf("expected both workbench modules to be available, got %s", evalRec.Body.String())
	}
}

func TestFileReadWriteAndUnsafePathRejection(t *testing.T) {
	workbench := newTestServer(t)

	writeRec := httptest.NewRecorder()
	writeReq := httptest.NewRequest(http.MethodPost, "/api/workbench/files/write", strings.NewReader(`{"path":"notes/example.txt","content":"hello"}`))
	workbench.ServeHTTP(writeRec, writeReq)
	if writeRec.Code != http.StatusOK {
		t.Fatalf("write file: status %d body %s", writeRec.Code, writeRec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(workbench.Config().Workspace, "notes", "example.txt")); err != nil {
		t.Fatalf("expected written file: %v", err)
	}

	readRec := httptest.NewRecorder()
	readReq := httptest.NewRequest(http.MethodPost, "/api/workbench/files/read", strings.NewReader(`{"path":"notes/example.txt"}`))
	workbench.ServeHTTP(readRec, readReq)
	if readRec.Code != http.StatusOK || !strings.Contains(readRec.Body.String(), "hello") {
		t.Fatalf("read file: status %d body %s", readRec.Code, readRec.Body.String())
	}

	unsafeRec := httptest.NewRecorder()
	unsafeReq := httptest.NewRequest(http.MethodPost, "/api/workbench/files/read", strings.NewReader(`{"path":"../outside.txt"}`))
	workbench.ServeHTTP(unsafeRec, unsafeReq)
	if unsafeRec.Code != http.StatusBadRequest {
		t.Fatalf("expected unsafe path rejection, got %d body %s", unsafeRec.Code, unsafeRec.Body.String())
	}

	outside := t.TempDir()
	if err := os.WriteFile(filepath.Join(outside, "secret.txt"), []byte("not in the workspace"), 0o644); err != nil {
		t.Fatalf("write outside fixture: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(workbench.Config().Workspace, "outside")); err != nil {
		t.Fatalf("create escaping symlink: %v", err)
	}
	symlinkRec := postJSON(workbench, "/api/workbench/files/read", `{"path":"outside/secret.txt"}`)
	if symlinkRec.Code != http.StatusBadRequest {
		t.Fatalf("expected escaping symlink rejection, got %d body %s", symlinkRec.Code, symlinkRec.Body.String())
	}
}

func TestProjectEndpointsAndLoaderSafety(t *testing.T) {
	workbench := newTestServer(t)
	projectSource := `const { project } = require("researchctl");
module.exports = project("PRJ-WORKBENCH", "Workbench project")
  .goal("Keep the workbench observable", g => g.id("GOAL-1"))
  .report("Workbench report", r => r.id("RPT-1").includes("GOAL-1").block("summary"));`
	projectPath := filepath.Join(workbench.Config().Workspace, "project.js")
	if err := os.WriteFile(projectPath, []byte(projectSource), 0o644); err != nil {
		t.Fatalf("write project fixture: %v", err)
	}

	validateRec := postJSON(workbench, "/api/workbench/projects/validate", `{"path":"project.js"}`)
	if validateRec.Code != http.StatusOK || (!strings.Contains(validateRec.Body.String(), `"issues":[]`) && !strings.Contains(validateRec.Body.String(), `"issues":null`)) {
		t.Fatalf("validate project: status %d body %s", validateRec.Code, validateRec.Body.String())
	}

	statusRec := postJSON(workbench, "/api/workbench/projects/status", `{"path":"project.js"}`)
	if statusRec.Code != http.StatusOK || !strings.Contains(statusRec.Body.String(), `"goals":1`) {
		t.Fatalf("status project: status %d body %s", statusRec.Code, statusRec.Body.String())
	}

	renderRec := postJSON(workbench, "/api/workbench/projects/render", `{"path":"project.js","reportId":"RPT-1"}`)
	if renderRec.Code != http.StatusOK || !strings.Contains(renderRec.Body.String(), "# Workbench report") {
		t.Fatalf("render project: status %d body %s", renderRec.Code, renderRec.Body.String())
	}

	planRec := postJSON(workbench, "/api/workbench/projects/apply-plan", `{"path":"project.js","out":"generated"}`)
	if planRec.Code != http.StatusOK || !strings.Contains(planRec.Body.String(), `"path":"research/project.yaml"`) {
		t.Fatalf("apply plan: status %d body %s", planRec.Code, planRec.Body.String())
	}

	inlineBody := `{"source":` + strconvQuote(projectSource) + `,"sourceKind":"inline"}`
	inlineRec := postJSON(workbench, "/api/workbench/projects/validate", inlineBody)
	if inlineRec.Code != http.StatusOK || (!strings.Contains(inlineRec.Body.String(), `"issues":[]`) && !strings.Contains(inlineRec.Body.String(), `"issues":null`)) {
		t.Fatalf("validate inline project: status %d body %s", inlineRec.Code, inlineRec.Body.String())
	}

	invalidKindRec := postJSON(workbench, "/api/workbench/projects/validate", `{"source":"{}","sourceKind":"../../outside"}`)
	if invalidKindRec.Code != http.StatusBadRequest || !strings.Contains(invalidKindRec.Body.String(), "unsupported inline project source kind") {
		t.Fatalf("expected unsupported inline source kind rejection, got status %d body %s", invalidKindRec.Code, invalidKindRec.Body.String())
	}

	blockedSource := `const codesign = require("codesign"); module.exports = {};`
	blockedBody := `{"source":` + strconvQuote(blockedSource) + `,"sourceKind":"js"}`
	blockedRec := postJSON(workbench, "/api/workbench/projects/validate", blockedBody)
	if blockedRec.Code != http.StatusBadRequest || !strings.Contains(blockedRec.Body.String(), "Invalid module") {
		t.Fatalf("expected codesign to be unavailable during project validation, got status %d body %s", blockedRec.Code, blockedRec.Body.String())
	}
}

func TestExperimentAndArtifactEndpoints(t *testing.T) {
	workbench := newTestServer(t)
	projectSource := `const { project } = require("researchctl");
module.exports = project("PRJ-WORKBENCH-EXPERIMENT", "Experiment project")
  .hypothesis("Simulator result supports the claim", h => h.id("H-1").testedBy("EXP-1"))
  .experiment("Run the simulator", e => e.id("EXP-1").status("planned").tests("H-1").metric("latency_p95", { required: true }).metric("tasks_by_device", { required: true }));`
	projectPath := filepath.Join(workbench.Config().Workspace, "experiment.project.js")
	if err := os.WriteFile(projectPath, []byte(projectSource), 0o644); err != nil {
		t.Fatalf("write project fixture: %v", err)
	}

	scaffoldRec := postJSON(workbench, "/api/workbench/experiments/scaffold-run", `{"path":"experiment.project.js","experimentId":"EXP-1","out":"generated"}`)
	if scaffoldRec.Code != http.StatusOK || !strings.Contains(scaffoldRec.Body.String(), `"experimentId":"EXP-1"`) {
		t.Fatalf("scaffold run: status %d body %s", scaffoldRec.Code, scaffoldRec.Body.String())
	}
	if _, err := os.Stat(filepath.Join(workbench.Config().Workspace, "generated", "experiments", "EXP-1", "run.yaml")); err != nil {
		t.Fatalf("expected scaffolded run: %v", err)
	}

	manifestPath := filepath.Join(workbench.Config().Workspace, "artifacts", "manifest.yaml")
	if err := os.MkdirAll(filepath.Dir(manifestPath), 0o755); err != nil {
		t.Fatalf("mkdir manifest dir: %v", err)
	}
	manifest := `schemaVersion: 1
runId: run-ui
experimentId: EXP-1
backend: cpu-sim
workloadType: fixed
startedAt: "2026-07-01T00:00:00Z"
eventCount: 2
metrics:
  - id: latency_p95
    value: 10
    unit: ns
  - id: tasks_by_device
    value:
      cpu0: 1
    unit: tasks
configHash: abc
`
	if err := os.WriteFile(manifestPath, []byte(manifest), 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	importRec := postJSON(workbench, "/api/workbench/experiments/import-manifest-plan", `{"path":"experiment.project.js","manifestPath":"artifacts/manifest.yaml"}`)
	if importRec.Code != http.StatusOK || !strings.Contains(importRec.Body.String(), `"operation":"add-evidence"`) {
		t.Fatalf("import manifest plan: status %d body %s", importRec.Code, importRec.Body.String())
	}

	eventsPath := filepath.Join(workbench.Config().Workspace, "artifacts", "events.yaml")
	eventsYAML := `- runId: run-ui
  eventId: evt-0
  eventType: run_started
  tsNs: 0
- runId: run-ui
  eventId: evt-1
  eventType: run_finished
  tsNs: 10
`
	if err := os.WriteFile(eventsPath, []byte(eventsYAML), 0o644); err != nil {
		t.Fatalf("write events: %v", err)
	}
	eventsRec := httptest.NewRecorder()
	eventsReq := httptest.NewRequest(http.MethodGet, "/api/workbench/artifacts/events?path=artifacts/events.yaml", nil)
	workbench.ServeHTTP(eventsRec, eventsReq)
	if eventsRec.Code != http.StatusOK || !strings.Contains(eventsRec.Body.String(), "run_finished") {
		t.Fatalf("events read: status %d body %s", eventsRec.Code, eventsRec.Body.String())
	}
}

func postJSON(handler http.Handler, path string, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(rec, req)
	return rec
}

func strconvQuote(s string) string {
	b, err := json.Marshal(s)
	if err != nil {
		panic(err)
	}
	return string(b)
}
