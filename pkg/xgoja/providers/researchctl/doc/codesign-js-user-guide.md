---
Title: "Codesign JavaScript User Guide"
Slug: "codesign-js-user-guide"
Short: "Run CPU/GPU codesign simulations and comparisons from JavaScript experiment programs."
Topics:
- codesign
- javascript
- go-go-goja
- experiments
Commands:
- experiment
- experiment run
Flags:
- out
- events
IsTopLevel: false
IsTemplate: false
ShowPerDefault: true
SectionType: Tutorial
---

The `codesign` JavaScript API is the experiment-program API for CPU/GPU codesign simulations. A script builds one or more `RunSpec` values, runs them through the deterministic Go simulator, writes YAML artifacts, and optionally compares cases.

Use the CLI as the primary runner:

```bash
researchctl experiment run experiments-js/ch10-pipelining/pipelined-overlap.js \
  --out /tmp/researchctl-js-first/ch10-pipelining/pipelined-overlap \
  --events \
  --project-id researchctl-codesign-study
```

Project `.js` loading remains restricted to `require("researchctl")`; it must not execute simulations. Experiment `.js` files are explicit execution and may use `require("codesign")`.

## Minimal experiment program

```javascript
const codesign = require("codesign");
const ctx = codesign.context();

function buildRun(computeUnits) {
  return codesign.runSpec(`offload compute=${computeUnits}`)
    .experiment("EXP-OFFLOAD")
    .backend("cpu-sim")
    .topology(t => t
      .cpu("cpu0", { speed: 1 })
      .accelerator("accel0", { speed: 10, setupNs: 500 }))
    .workload(w => w
      .fixed({ count: 100, interarrivalNs: 100 })
      .stage("infer", { computeUnits, supportedDevices: ["cpu0", "accel0"] }))
    .policy("min_finish_time")
    .metrics(m => m.latencyP95("latency_p95").tasksByDevice("tasks_by_device"));
}

const run = buildRun(10000);
const validation = run.validate();
if (validation.issues.length) {
  throw new Error(JSON.stringify(validation.issues, null, 2));
}

const result = run.run({ runId: ctx.runId || "offload-10000" });
const written = codesign.writeArtifacts(run, result, {
  out: ctx.out,
  events: ctx.events,
  projectId: ctx.projectId,
});

codesign.writeYamlArtifact("experiment_summary", {
  experimentId: "EXP-OFFLOAD",
  runId: result.runId,
  metrics: result.metrics,
  artifacts: written,
}, { out: ctx.out, path: "experiment_summary.yaml" });
```

## YAML artifacts

`writeArtifacts` writes generated evidence:

```text
experiments/<experimentId>/runs/<runId>_<backend>/run.yaml
experiments/<experimentId>/runs/<runId>_<backend>/run_manifest.yaml
experiments/<experimentId>/runs/<runId>_<backend>/events.yaml   # when events:true
```

The runner also writes program provenance:

```text
program/program_manifest.yaml
```

`run.yaml` is a normalized data projection of the run. It is not the source of truth. The source of truth is the JavaScript program.

## Plain JavaScript loops for sweeps

There is no sweep builder API. Use ordinary loops.

```javascript
const cases = [];
for (const speed of [5, 10, 20]) {
  const run = buildRun({ speed });
  const result = run.run({ runId: `speed-${speed}` });
  codesign.writeArtifacts(run, result, { out: ctx.out, events: false, projectId: ctx.projectId });
  cases.push({
    caseId: `speed-${speed}`,
    runId: result.runId,
    values: { speed },
    metrics: result.metrics,
  });
}

const comparison = codesign.compareMetric({ sweepId: "speed-loop", cases }, "latency_p95", {
  baselineCase: "speed-5",
  lowerIsBetter: true,
});

codesign.writeYamlArtifact("experiment_summary", {
  cases,
  comparison,
}, { out: ctx.out, path: "experiment_summary.yaml" });
```

Loops are more expressive than a path-mutation sweep DSL and are callback-safe because every case runs in the same JavaScript runtime that registered its callbacks.

## Register callback provenance

Callback devices, policies, and metrics are functions. `run.yaml` can record `type: js_device` and `callbackId`, but it cannot record the function body. Register helper sources explicitly so `program_manifest.yaml` is useful.

```javascript
const { pipelinedDevice } = require("../lib/devices");
codesign.registerSource("../lib/devices.js");
codesign.registerCallbackSource("device", "pipe0", "../lib/devices.js:pipelinedDevice");
```

Then use the callback device:

```javascript
codesign.runSpec("pipelined overlap")
  .experiment("EXP-PIPE")
  .backend("cpu-sim")
  .topology(t => t.use(pipelinedDevice("pipe0", {
    speed: 20,
    bandwidthBytesPerNs: 8,
  })))
```

## Use YAML helpers from scripts

The runtime intentionally does not expose `fs`, `path`, `process`, or `crypto`. Use narrow Go-side helpers instead:

```javascript
const config = codesign.loadYaml("experiments-js/configs/case-table.yaml");
const yamlText = codesign.toYaml({ ok: true });
codesign.writeYamlArtifact("case_table", config, { out: ctx.out, path: "case_table.yaml" });
```

## Device families and callbacks

Device-family builders are presets over device specs:

```javascript
.topology(t => t
  .cpu("cpu0", { speed: 1 })
  .appleMSeries("m3", { speed: 12 })
  .nvidiaBlackwell("b200", { speed: 80, bandwidthBytesPerNs: 8192 }))
```

Use callbacks for exploratory formulas before promoting them to Go:

```javascript
.jsDevice("js0", (phase, task, state, fallback) => ({
  startNs: fallback.startNs,
  durationNs: 1,
  finishNs: fallback.startNs + 1,
  score: fallback.startNs + 1,
}), { speed: 100 })
```

Keep callbacks deterministic: no wall-clock time, no unseeded randomness, and no hidden external state.

## Troubleshooting

| Problem | Cause | Solution |
| --- | --- | --- |
| `researchctl experiment run foo.yaml` fails | YAML is no longer an authoring input. | Run an `experiment.js` program. |
| `require("codesign")` fails in a project `.js` file | Project loading exposes only `researchctl`. | Use `researchctl experiment run <experiment.js>`. |
| Callback artifacts are not reproducible | Source files were not registered. | Call `registerSource` and `registerCallbackSource`. |
| Artifacts appear in the current directory | No `--out` or `ctx.out` was provided. | Pass `--out` to the CLI and use `ctx.out` in scripts. |
| A comparison has missing metrics | A case row did not include the metric id. | Ensure every loop case pushes `metrics: result.metrics`. |

## See also

- `codesign-js-api-reference`
- `codesign-experiments`
- `researchctl-js-user-guide`
- `researchctl-js-api-reference`
