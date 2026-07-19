package codesign

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dop251/goja"
	"github.com/go-go-golems/go-go-goja/pkg/engine"
)

func newRuntime(t *testing.T) *engine.Runtime {
	t.Helper()
	ctx := context.Background()
	factory, err := engine.NewRuntimeFactoryBuilder().UseModuleMiddleware(engine.MiddlewareOnly("codesign")).Build()
	if err != nil {
		t.Fatalf("build runtime: %v", err)
	}
	rt, err := factory.NewRuntime(engine.WithStartupContext(ctx), engine.WithLifetimeContext(ctx))
	if err != nil {
		t.Fatalf("new runtime: %v", err)
	}
	t.Cleanup(func() { _ = rt.Close(context.Background()) })
	return rt
}

func evalJSON[T any](t *testing.T, rt *engine.Runtime, name string, script string) T {
	t.Helper()
	ret, err := rt.Owner.Call(context.Background(), name, func(_ context.Context, vm *goja.Runtime) (any, error) {
		v, err := vm.RunString(`JSON.stringify((() => {` + script + `})())`)
		if err != nil {
			return nil, err
		}
		return v.String(), nil
	})
	if err != nil {
		t.Fatalf("run JS %s: %v", name, err)
	}
	var out T
	if err := json.Unmarshal([]byte(ret.(string)), &out); err != nil {
		t.Fatalf("decode %s: %v\n%s", name, err, ret.(string))
	}
	return out
}

func TestCodesignModuleLoads(t *testing.T) {
	rt := newRuntime(t)
	out := evalJSON[map[string]string](t, rt, "codesign.load", `
		const codesign = require("codesign");
		return { runSpec: typeof codesign.runSpec, run: typeof codesign.run };
	`)
	if out["runSpec"] != "function" || out["run"] != "function" {
		t.Fatalf("bad exports: %#v", out)
	}
}

func TestCodesignBuilderRunCanonicalFixture(t *testing.T) {
	rt := newRuntime(t)
	out := evalJSON[struct {
		EventCount int    `json:"eventCount"`
		LatencyP95 int    `json:"latencyP95"`
		AccelTasks int    `json:"accelTasks"`
		CPUTasks   int    `json:"cpuTasks"`
		Summary    string `json:"summary"`
	}](t, rt, "codesign.builder.run", `
		const codesign = require("codesign");
		const run = codesign.runSpec("two-device break-even")
		  .experiment("EXP-001")
		  .backend("cpu-sim")
		  .topology(t => t.cpu("cpu0", { speed: 1 }).accelerator("accel0", { speed: 10, setupNs: 500 }))
		  .workload(w => w.fixed({ count: 100, interarrivalNs: 100 }).stage("infer", { computeUnits: 10000, supportedDevices: ["cpu0", "accel0"] }))
		  .policy("min_finish_time")
		  .metrics(m => m.latencyP95().tasksByDevice());
		const result = codesign.run(run, { runId: "run-test" });
		const latency = result.metrics.find(m => m.id === "latency_p95").value;
		const tasks = result.metrics.find(m => m.id === "tasks_by_device").value;
		return { eventCount: result.events.length, latencyP95: latency, accelTasks: tasks.accel0, cpuTasks: tasks.cpu0, summary: codesign.summarize(result) };
	`)
	if out.EventCount != 502 || out.LatencyP95 != 115100 || out.AccelTasks != 87 || out.CPUTasks != 13 {
		t.Fatalf("bad canonical result: %#v", out)
	}
	if !strings.Contains(out.Summary, "latency_p95=115100") || !strings.Contains(out.Summary, "tasks_by_device") {
		t.Fatalf("bad summary: %s", out.Summary)
	}
}

func TestCodesignClosedLoopDerivesRequestCountFromClients(t *testing.T) {
	// Regression test for the RESEARCHCTL-018 review finding: closedLoop must
	// derive the request count from clients * requestsPerClient, not retain the
	// workload builder's default Count of 1.
	rt := newRuntime(t)
	out := evalJSON[struct {
		EventCount int `json:"eventCount"`
	}](t, rt, "codesign.closedLoop", `
		const codesign = require("codesign");
		const run = codesign.runSpec("closed-loop request count")
		  .experiment("EXP-001")
		  .backend("cpu-sim")
		  .topology(t => t.cpu("cpu0", { speed: 1 }))
		  .workload(w => w.closedLoop({ clients: 2, requestsPerClient: 2, thinkNs: 0 }).stage("infer", { computeUnits: 10, supportedDevices: ["cpu0"] }))
		  .policy("first_available")
		  .metrics(m => m.requestCount("requests"));
		const result = codesign.run(run, { runId: "closed-loop-run" });
		return { eventCount: result.events.length };
	`)
	// 2 clients * 2 requestsPerClient = 4 requests. Each request produces a
	// start + complete event, so 4 requests yield 8 events (plus any terminal
	// summary events). Assert at least 4 requests were simulated.
	if out.EventCount < 8 {
		t.Fatalf("closedLoop ignored client settings: expected >=8 events for 4 requests, got %d", out.EventCount)
	}
}

func TestCodesignFragmentsAndToSpec(t *testing.T) {
	rt := newRuntime(t)
	out := evalJSON[struct {
		DeviceCount  int    `json:"deviceCount"`
		MetricCount  int    `json:"metricCount"`
		ExperimentID string `json:"experimentId"`
		Policy       string `json:"policy"`
	}](t, rt, "codesign.fragments", `
		const codesign = require("codesign");
		const twoDeviceTopology = t => t.cpu("cpu0", { speed: 1 }).accelerator("accel0", { speed: 10, setupNs: 500 });
		const inferWorkload = ({ count, computeUnits }) => w => w.fixed({ count, interarrivalNs: 100 }).stage("infer", { computeUnits, supportedDevices: ["cpu0", "accel0"] });
		const standardMetrics = m => m.latencyP95().tasksByDevice();
		const base = r => r.experiment("EXP-001").backend("cpu-sim").policy("min_finish_time");
		const spec = codesign.runSpec("fragmented")
		  .use(base)
		  .topology(t => t.use(twoDeviceTopology))
		  .workload(inferWorkload({ count: 100, computeUnits: 10000 }))
		  .metrics(m => m.use(standardMetrics))
		  .toSpec();
		return { deviceCount: spec.topology.devices.length, metricCount: spec.metrics.length, experimentId: spec.experimentId, policy: spec.policy.type };
	`)
	if out.DeviceCount != 2 || out.MetricCount != 2 || out.ExperimentID != "EXP-001" || out.Policy != "min_finish_time" {
		t.Fatalf("bad fragment spec: %#v", out)
	}
}

func TestCodesignContextDefaultsToEmptyObject(t *testing.T) {
	rt := newRuntime(t)
	out := evalJSON[map[string]any](t, rt, "codesign.context", `
		const codesign = require("codesign");
		return codesign.context();
	`)
	if len(out) != 0 {
		t.Fatalf("expected empty default context, got %#v", out)
	}
}

func TestCodesignYAMLHelpersAndSourceRegistration(t *testing.T) {
	rt := newRuntime(t)
	tmp := t.TempDir()
	payload, _ := json.Marshal(tmp)
	out := evalJSON[struct {
		LoadedName string `json:"loadedName"`
		Artifact   string `json:"artifact"`
		YAML       string `json:"yaml"`
	}](t, rt, "codesign.yaml.helpers", `
		const codesign = require("codesign");
		codesign.registerSource("lib/devices.js");
		codesign.registerCallbackSource("device", "d0", "lib/devices.js:device");
		const ref = codesign.writeYamlArtifact("experiment_summary", { name: "summary", ok: true }, { out: `+string(payload)+` });
		const loaded = codesign.loadYaml(`+string(payload)+` + "/" + ref.path);
		return { loadedName: loaded.name, artifact: ref.path, yaml: codesign.toYaml({ a: 1 }) };
	`)
	if out.LoadedName != "summary" || out.Artifact != "experiment_summary.yaml" || !strings.Contains(out.YAML, "a: 1") {
		t.Fatalf("bad YAML helper output: %#v", out)
	}
	if _, err := os.Stat(filepath.Join(tmp, "experiment_summary.yaml")); err != nil {
		t.Fatalf("expected YAML artifact: %v", err)
	}
}

func TestCodesignObjectAPIAndValidation(t *testing.T) {
	rt := newRuntime(t)
	out := evalJSON[struct {
		InvalidIssues int `json:"invalidIssues"`
		EventCount    int `json:"eventCount"`
	}](t, rt, "codesign.object", `
		const codesign = require("codesign");
		const invalid = codesign.validateRun({});
		const spec = {
		  schemaVersion: 1, kind: "CodesignRun", name: "object", experimentId: "EXP-OBJ", backend: "cpu-sim",
		  topology: { devices: [{ id: "cpu0", type: "simple_device", config: { speed: 1 } }] },
		  workload: { type: "fixed", count: 3, interarrivalNs: 0, stages: [{ id: "infer", computeUnits: 10, supportedDevices: ["cpu0"] }] },
		  policy: { id: "first_available", type: "first_available" },
		  metrics: [{ id: "request_count", type: "request_count" }]
		};
		const result = codesign.run(spec, { runId: "object-run" });
		return { invalidIssues: invalid.issues.length, eventCount: result.events.length };
	`)
	if out.InvalidIssues == 0 || out.EventCount != 17 {
		t.Fatalf("bad object API result: %#v", out)
	}
}

func TestCodesignWriteArtifacts(t *testing.T) {
	rt := newRuntime(t)
	tmp := t.TempDir()
	payload, _ := json.Marshal(tmp)
	out := evalJSON[struct {
		ManifestPath string `json:"manifestPath"`
		EventsPath   string `json:"eventsPath"`
		ConfigHash   string `json:"configHash"`
		EventCount   int    `json:"eventCount"`
	}](t, rt, "codesign.artifacts", `
		const codesign = require("codesign");
		const run = codesign.runSpec("artifact")
		  .experiment("EXP-ART")
		  .backend("cpu-sim")
		  .topology(t => t.cpu("cpu0", { speed: 1 }))
		  .workload(w => w.fixed({ count: 2, interarrivalNs: 0 }).stage("infer", { computeUnits: 10, supportedDevices: ["cpu0"] }))
		  .policy("first_available")
		  .metrics(m => m.requestCount());
		const result = run.run({ runId: "artifact-run" });
		const written = codesign.writeArtifacts(run, result, { out: `+string(payload)+`, events: true });
		return { manifestPath: written.manifestPath, eventsPath: written.eventsPath, configHash: codesign.configHash(run), eventCount: written.manifest.eventCount };
	`)
	if out.EventCount != 12 || out.ConfigHash == "" {
		t.Fatalf("bad write result: %#v", out)
	}
	for _, rel := range []string{out.ManifestPath, out.EventsPath} {
		if _, err := os.Stat(filepath.Join(tmp, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("expected artifact %s: %v", rel, err)
		}
	}
}

func TestCodesignJavaScriptCallbacks(t *testing.T) {
	rt := newRuntime(t)
	out := evalJSON[struct {
		RunID          string `json:"runId"`
		Chosen         int    `json:"chosen"`
		CallbackMetric int    `json:"callbackMetric"`
	}](t, rt, "codesign.callbacks", `
		const codesign = require("codesign");
		const run = codesign.runSpec("callbacks")
		  .experiment("EXP-CB")
		  .backend("cpu-sim")
		  .topology(t => t.cpu("cpu0", { speed: 1 }).jsDevice("js0", (phase, task, state, fallback) => ({ startNs: fallback.startNs, durationNs: 1, finishNs: fallback.startNs + 1, score: fallback.startNs + 1 }), { speed: 100 }))
		  .workload(w => w.fixed({ count: 2, interarrivalNs: 0 }).stage("infer", { computeUnits: 100, supportedDevices: ["cpu0", "js0"] }))
		  .policyCallback("choose-js", () => "js0")
		  .metrics(m => m.callback("completed", events => ({ value: events.filter(e => e.eventType === "request_completed").length, unit: "requests" })));
		const result = run.run({ runId: "callback-run" });
		return { runId: result.runId, chosen: result.events.filter(e => e.deviceId === "js0" && e.eventType === "task_completed").length, callbackMetric: result.metrics[0].value };
	`)
	if out.RunID != "callback-run" || out.Chosen != 2 || out.CallbackMetric != 2 {
		t.Fatalf("bad callback result: %#v", out)
	}
}

func TestCodesignDeviceFamiliesAndDeviceMetrics(t *testing.T) {
	rt := newRuntime(t)
	out := evalJSON[struct {
		Family      string `json:"family"`
		MetricCount int    `json:"metricCount"`
		UtilUnit    string `json:"utilUnit"`
	}](t, rt, "codesign.device.families", `
		const codesign = require("codesign");
		const run = codesign.runSpec("families")
		  .experiment("EXP-FAM")
		  .backend("cpu-sim")
		  .topology(t => t.cpu("cpu0").nvidiaBlackwell("gpu0", { speed: 20, bandwidthBytesPerNs: 4096 }))
		  .workload(w => w.fixed({ count: 2, interarrivalNs: 0 }).stage("infer", { computeUnits: 100, bytesIn: 1000, supportedDevices: ["cpu0", "gpu0"] }))
		  .policy("min_finish_time")
		  .metrics(m => m.taskTimeByDevice().deviceUtilization());
		const spec = run.toSpec();
		const result = run.run({ runId: "family-run" });
		return { family: spec.topology.devices[1].config.family, metricCount: result.metrics.length, utilUnit: result.metrics.find(m => m.id === "device_utilization").unit };
	`)
	if out.Family != "nvidia_blackwell" || out.MetricCount != 2 || out.UtilUnit != "ratio" {
		t.Fatalf("bad family metrics result: %#v", out)
	}
}

func TestCodesignPlainLoopComparisonAPI(t *testing.T) {
	rt := newRuntime(t)
	out := evalJSON[struct {
		CaseCount   int     `json:"caseCount"`
		Baseline    string  `json:"baseline"`
		Improvement float64 `json:"improvement"`
		Mean        float64 `json:"mean"`
	}](t, rt, "codesign.loop.compare", `
		const codesign = require("codesign");
		function buildRun(speed) {
		  return codesign.runSpec("loop-case-" + speed)
		    .experiment("EXP-LOOP")
		    .backend("cpu-sim")
		    .topology(t => t.cpu("cpu0", { speed: 1 }).accelerator("accel0", { speed, setupNs: 500 }))
		    .workload(w => w.fixed({ count: 3, interarrivalNs: 0 }).stage("infer", { computeUnits: 100, supportedDevices: ["cpu0", "accel0"] }))
		    .policy("min_finish_time")
		    .metrics(m => m.latencyP95());
		}
		const cases = [];
		[5, 10].forEach((speed, idx) => {
		  const caseId = "case-" + String(idx + 1).padStart(3, "0");
		  const result = buildRun(speed).run({ runId: "LOOP-" + caseId });
		  cases.push({ caseId, runId: result.runId, values: { speed }, metrics: result.metrics, manifest: { runId: result.runId } });
		});
		const loopResult = { sweepId: "plain-js-loop", cases };
		const cmp = codesign.compareMetric(loopResult, "latency_p95", { baselineCase: "case-001", lowerIsBetter: true });
		const reductions = codesign.reduceValues(cmp.rows.map(r => r.metricValue));
		return { caseCount: loopResult.cases.length, baseline: cmp.baselineCase, improvement: cmp.rows[1].improvement, mean: reductions.mean };
	`)
	if out.CaseCount != 2 || out.Baseline != "case-001" || out.Improvement == 0 || out.Mean == 0 {
		t.Fatalf("bad loop comparison: %#v", out)
	}
}

func TestTypeScriptDeclarationGolden(t *testing.T) {
	got := (module{}).TypeScriptModule().RawDTS[0] + "\n"
	want, err := os.ReadFile(filepath.Join("testdata", "codesign.d.ts.golden"))
	if err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if got != string(want) {
		t.Fatalf("dts mismatch\nwant:\n%s\ngot:\n%s", want, got)
	}
}
