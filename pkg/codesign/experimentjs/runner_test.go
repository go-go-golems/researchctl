package experimentjs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunFileExecutesJavaScriptExperiment(t *testing.T) {
	tmp := t.TempDir()
	entry := filepath.Join(tmp, "experiment.js")
	outDir := filepath.Join(tmp, "out")
	writeFile(t, entry, `
const codesign = require("codesign");
const ctx = codesign.context();
if (!ctx.out || !ctx.events || ctx.projectId !== "PROJ" || ctx.runId !== "stable-run") {
  throw new Error("bad context: " + JSON.stringify(ctx));
}
const run = codesign.runSpec("simple js experiment")
  .experiment("EXP-JS-RUNNER")
  .backend("cpu-sim")
  .topology(t => t.cpu("cpu0", { speed: 1 }))
  .workload(w => w.fixed({ count: 2, interarrivalNs: 0 }).stage("infer", { computeUnits: 10, supportedDevices: ["cpu0"] }))
  .policy("first_available")
  .metrics(m => m.requestCount("requests"));
const result = run.run({ runId: ctx.runId });
codesign.writeArtifacts(run, result, { out: ctx.out, events: ctx.events, projectId: ctx.projectId });
`)

	res, err := RunFile(context.Background(), Options{EntryPath: entry, OutDir: outDir, Events: true, ProjectID: "PROJ", RunID: "stable-run"})
	if err != nil {
		t.Fatalf("RunFile: %v", err)
	}
	if res.Context.Out == "" || !strings.HasSuffix(res.Entry, "experiment.js") || res.ProgramManifestPath != "program/program_manifest.yaml" {
		t.Fatalf("bad result: %#v", res)
	}
	if _, err := os.Stat(filepath.Join(outDir, filepath.FromSlash(res.ProgramManifestPath))); err != nil {
		t.Fatalf("expected program manifest: %v", err)
	}
	base := filepath.Join(outDir, "experiments", "EXP-JS-RUNNER", "runs", "stable-run_cpu-sim")
	for _, name := range []string{"run.yaml", "run_manifest.yaml", "events.yaml"} {
		if _, err := os.Stat(filepath.Join(base, name)); err != nil {
			t.Fatalf("expected %s: %v", name, err)
		}
	}
}

func TestRunFileSupportsRelativeRequireAndCallbacks(t *testing.T) {
	tmp := t.TempDir()
	if err := os.MkdirAll(filepath.Join(tmp, "lib"), 0o755); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(tmp, "lib", "devices.js"), `
function fastDevice(id) {
  return t => t.jsDevice(id, (phase, task, state, fallback) => ({
    startNs: fallback.startNs,
    durationNs: 1,
    finishNs: fallback.startNs + 1,
    score: fallback.startNs + 1,
  }), { speed: 100 });
}
module.exports = { fastDevice };
`)
	entry := filepath.Join(tmp, "callback-experiment.js")
	outDir := filepath.Join(tmp, "out")
	writeFile(t, entry, `
const codesign = require("codesign");
const { fastDevice } = require("./lib/devices");
const ctx = codesign.context();
codesign.registerSource("./lib/devices.js");
codesign.registerCallbackSource("device", "js0", "./lib/devices.js:fastDevice");
const run = codesign.runSpec("callback js experiment")
  .experiment("EXP-JS-CALLBACK")
  .backend("cpu-sim")
  .topology(t => t.use(fastDevice("js0")))
  .workload(w => w.fixed({ count: 3, interarrivalNs: 0 }).stage("infer", { computeUnits: 100, supportedDevices: ["js0"] }))
  .policy("first_available")
  .metrics(m => m.callback("completed", events => ({ value: events.filter(e => e.eventType === "request_completed").length, unit: "requests" })));
const result = run.run({ runId: "callback-run" });
if (result.metrics[0].value !== 3) throw new Error("bad callback metric");
codesign.writeArtifacts(run, result, { out: ctx.out });
`)

	res, err := RunFile(context.Background(), Options{EntryPath: entry, OutDir: outDir})
	if err != nil {
		t.Fatalf("RunFile callback: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "experiments", "EXP-JS-CALLBACK", "runs", "callback-run_cpu-sim", "run.yaml")); err != nil {
		t.Fatalf("expected callback run artifact: %v", err)
	}
	manifest, err := os.ReadFile(filepath.Join(outDir, filepath.FromSlash(res.ProgramManifestPath)))
	if err != nil {
		t.Fatalf("read program manifest: %v", err)
	}
	if !strings.Contains(string(manifest), "CodesignProgramManifest") || !strings.Contains(string(manifest), "fastDevice") {
		t.Fatalf("bad program manifest:\n%s", string(manifest))
	}
}

func TestRunFileRejectsNonJavaScriptInput(t *testing.T) {
	tmp := t.TempDir()
	path := filepath.Join(tmp, "run.yaml")
	writeFile(t, path, "kind: CodesignRun\n")
	_, err := RunFile(context.Background(), Options{EntryPath: path, OutDir: tmp})
	if err == nil || !strings.Contains(err.Error(), "only accepts .js") {
		t.Fatalf("expected .js rejection, got %v", err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
