---
Title: "Codesign JavaScript User Guide"
Slug: "codesign-js-user-guide"
Short: "Run CPU/GPU codesign simulations, sweeps, and comparisons from explicit go-go-goja runtimes."
Topics:
- codesign
- javascript
- go-go-goja
- experiments
Commands:
- experiment
- experiment run
- experiment run-sweep
Flags:
- out
- events
IsTopLevel: false
IsTemplate: false
ShowPerDefault: true
SectionType: Tutorial
---

The `codesign` JavaScript API is the interactive workbench API for CPU/GPU codesign experiments. It builds `CodesignRun` and `CodesignSweep` specs, executes the deterministic Go simulator, writes artifacts, and computes comparison summaries.

This API is side-effectful by design: `run`, `runSweep`, and `writeArtifacts` execute simulations and may write files. For that reason, `require("codesign")` is not exposed while loading research project `.js` files. Use it in explicit go-go-goja REPLs, jsverbs scripts, workbench runtimes, xgoja-generated binaries, or CLI-backed experiment workflows where execution is expected.

## Generate an xgoja workbench host

The repository includes an xgoja/v2 provider package for both JavaScript modules and an example generated host. Use it when you want a standalone binary with `run`, `repl`, and `jsverbs` commands:

```bash
xgoja doctor -f examples/xgoja/researchctl-jsverbs/xgoja.yaml
xgoja gen-dts -f examples/xgoja/researchctl-jsverbs/xgoja.yaml --out /tmp/researchctl-jsverbs.d.ts
xgoja build -f examples/xgoja/researchctl-jsverbs/xgoja.yaml
./dist/researchctl-jsverbs verbs codesign run-canonical
```

This is an explicit workbench runtime, so it may expose `codesign`. Project `.js` loading remains restricted to the safe `researchctl` module.

## Build and run one experiment

A `CodesignRun` combines topology, workload, policy, and metrics. The fluent builder returns a plain run spec through `toSpec()` and can execute directly through `run()`.

```javascript
const codesign = require("codesign");

const run = codesign.runSpec("two-device break-even")
  .experiment("EXP-001")
  .backend("cpu-sim")
  .topology(t => t
    .cpu("cpu0", { speed: 1 })
    .accelerator("accel0", { speed: 10, setupNs: 500 }))
  .workload(w => w
    .fixed({ count: 100, interarrivalNs: 100 })
    .stage("infer", {
      computeUnits: 10000,
      supportedDevices: ["cpu0", "accel0"],
    }))
  .policy("min_finish_time")
  .metrics(m => m
    .latencyP95()
    .tasksByDevice()
    .deviceUtilization());

const result = run.run({ runId: "run-001" });
console.log(codesign.summarize(result));
```

The builder uses scoped callbacks so each part of the model has its own vocabulary. This keeps topology methods away from workload methods and makes fragments easy to compose.

## Validate before running

Validation catches missing experiment IDs, invalid devices, unsupported workload stages, and unknown metric types before the simulator starts.

```javascript
const validation = run.validate();
if (validation.issues.length > 0) {
  throw new Error(JSON.stringify(validation.issues, null, 2));
}
```

Use `codesign.validateRun(spec)` when the input is a plain object rather than a builder.

## Write artifacts

`writeArtifacts` writes the normalized run spec, run manifest, and optionally the full event stream. Use it when a workbench run should become evidence for a research graph.

```javascript
const result = codesign.run(run, { runId: "artifact-run" });
const written = codesign.writeArtifacts(run, result, {
  out: "artifacts",
  events: true,
  startedAt: "2026-07-01T12:00:00Z",
  projectId: "researchctl-codesign-study",
});

console.log(written.manifestPath);
console.log(written.manifest.configHash);
```

Manifests include workload type, device types, metrics, event count, config hash, and artifact references. Sweep-generated manifests also include `parentSweepId` and `sweptValues`.

## Use richer workloads

Workloads generate request arrivals. The simulator consumes workload requests through the Go workload registry, so new workload families do not require rewriting the simulator loop.

```javascript
codesign.runSpec("bursty traffic")
  .experiment("EXP-BURST")
  .backend("cpu-sim")
  .topology(t => t.cpu("cpu0").gpu("gpu0"))
  .workload(w => w
    .bursty({ bursts: 3, burstSize: 20, intraBurstInterarrivalNs: 10, gapNs: 5000 })
    .stage("infer", { computeUnits: 8000, supportedDevices: ["cpu0", "gpu0"] }))
  .policy("min_finish_time")
  .metrics(m => m.latencyP95().tasksByDevice());
```

| Workload | Use it when | Key options |
| --- | --- | --- |
| `fixed` | You need deterministic evenly spaced arrivals. | `count`, `interarrivalNs` |
| `poisson` | You want deterministic pseudo-random interarrival times. | `count`, `meanInterarrivalNs`, `seed` |
| `bursty` | You want request bursts separated by quiet periods. | `bursts`, `burstSize`, `intraBurstInterarrivalNs`, `gapNs` |
| `trace` | You already have explicit arrival timestamps. | `arrivalsNs` |
| `openLoop` | You want explicit externally paced arrivals. | `count`, `interarrivalNs` |
| `closedLoop` | You want deterministic client/request expansion with think time. | `clients`, `requestsPerClient`, `requests`, `thinkNs` |

## Run sweeps

Sweeps expand axes over a base run spec. They are useful for comparing sensitivity to accelerator speed, setup cost, request count, stage size, memory bandwidth, or policy options.

```javascript
const base = codesign.runSpec("offload base")
  .experiment("EXP-SWEEP")
  .backend("cpu-sim")
  .topology(t => t.cpu("cpu0").nvidiaBlackwell("gpu0", { speed: 20 }))
  .workload(w => w
    .fixed({ count: 100, interarrivalNs: 100 })
    .stage("infer", { computeUnits: 10000, bytesIn: 1024, supportedDevices: ["cpu0", "gpu0"] }))
  .policy("min_finish_time")
  .metrics(m => m.latencyP95().tasksByDevice().deviceUtilization());

const sweep = codesign.sweepSpec("offload-speed-sweep")
  .base(base)
  .axis("gpuSpeed", "topology.devices.gpu0.config.speed", [10, 20, 40])
  .axis("computeUnits", "workload.stages.infer.computeUnits", [5000, 10000]);

const sweepResult = sweep.run({ out: "artifacts", events: false });
console.log(sweepResult.cases.length); // 6
```

Supported sweep paths intentionally cover the common experiment knobs: `backend`, workload fields, named workload stage fields, policy config, and named device config.

## Compare sweep results

`compareMetric` turns sweep output into rows relative to a baseline case. Use `lowerIsBetter: true` for latency, duration, and memory pressure metrics. Use `lowerIsBetter: false` for throughput or score metrics where larger is better.

```javascript
const comparison = codesign.compareMetric(sweepResult, "latency_p95", {
  baselineCase: "case-001",
  lowerIsBetter: true,
});

for (const row of comparison.rows) {
  console.log(row.caseId, row.metricValue, row.improvement);
}

console.log(comparison.reductions.mean);
```

## Use device families and device-derived metrics

Device-family builders are presets over the same underlying device specs. They make notebooks more expressive while still producing plain `DeviceSpec` values.

```javascript
const run = codesign.runSpec("device families")
  .experiment("EXP-FAMILY")
  .backend("cpu-sim")
  .topology(t => t
    .cpu("cpu0", { speed: 1 })
    .appleMSeries("m3", { speed: 12 })
    .nvidiaBlackwell("b200", { speed: 80, bandwidthBytesPerNs: 8192 }))
  .workload(w => w
    .fixed({ count: 50, interarrivalNs: 100 })
    .stage("infer", { computeUnits: 12000, bytesIn: 4096, supportedDevices: ["cpu0", "m3", "b200"] }))
  .policy("min_finish_time")
  .metrics(m => m.taskTimeByDevice().deviceUtilization());
```

The current simulator remains a deterministic CPU-side model. Family names and config fields make studies readable and preserve provenance; they are not a substitute for a hardware backend.

## Extend with JavaScript callbacks

Callback devices, policies, and metrics are for workbench exploration before a concept deserves a Go implementation. Keep callbacks deterministic if you want reproducible artifacts.

```javascript
const callbackRun = codesign.runSpec("callback prototype")
  .experiment("EXP-CALLBACK")
  .backend("cpu-sim")
  .topology(t => t
    .cpu("cpu0")
    .jsDevice("js0", (phase, task, state, fallback) => ({
      startNs: fallback.startNs,
      durationNs: 1,
      finishNs: fallback.startNs + 1,
      score: fallback.startNs + 1,
    }), { speed: 100 }))
  .workload(w => w
    .fixed({ count: 2, interarrivalNs: 0 })
    .stage("infer", { computeUnits: 100, supportedDevices: ["cpu0", "js0"] }))
  .policyCallback("choose-js", () => "js0")
  .metrics(m => m.callback("completed", events => ({
    value: events.filter(e => e.eventType === "request_completed").length,
    unit: "requests",
  })));
```

Move callbacks into Go when they become part of the product runtime. Go implementations are easier to test, lint, document, and reuse from the CLI.

## Troubleshooting

| Problem | Cause | Solution |
| --- | --- | --- |
| `require("codesign")` fails in a project `.js` file | Project loading intentionally exposes only `researchctl`. | Run the script in an explicit workbench/jsverbs runtime, or use the CLI experiment commands. |
| `run()` reports validation issues | The spec is missing required fields or references an unknown device, policy, metric, or workload type. | Call `toSpec()` and inspect topology, workload stages, policy, and metrics. |
| A sweep path fails | Sweep path support is deliberate, not a generic object mutator. | Use supported paths such as `workload.count`, `workload.stages.<id>.computeUnits`, or `topology.devices.<id>.config.speed`. |
| Callback behavior is not reproducible | The callback uses randomness, time, or external state. | Pass a seed through config or move the behavior to a deterministic Go implementation. |
| Artifacts appear in the current directory | `sweep.run({ out: "" })` or `writeArtifacts({ out: "" })` falls back to `.`. | Pass an explicit output directory. |

## See Also

- `codesign-js-api-reference`
- `codesign-experiments`
- `researchctl-js-user-guide`
- `researchctl-js-api-reference`
