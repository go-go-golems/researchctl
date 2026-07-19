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

The `codesign` JavaScript API has two explicit contexts. The authoritative CLI path loads one pure exported `RunSpec` and executes it through the immutable laboratory. Explicit REPL/jsverbs/workbench runtimes may additionally use direct simulator and comparison helpers for exploratory calculations.

Initialize and run the laboratory path:

```bash
researchctl lab init --project examples/projects/minimal.js
researchctl experiment run examples/lab/codesign-reference.js \
  --project examples/projects/minimal.js \
  --max-attempts 2 \
  --timeout 30s
```

## Native laboratory experiment program

The CLI program exports one builder and performs no execution or file output:

```javascript
const codesign = require("codesign");

module.exports = codesign.runSpec("offload compute=10000")
  .experiment("EXP-001")
  .backend("cpu-sim")
  .topology(t => t
    .cpu("cpu0", { speed: 1 })
    .accelerator("accel0", { speed: 10, setupNs: 500 }))
  .workload(w => w
    .fixed({ count: 100, interarrivalNs: 100 })
    .stage("infer", { computeUnits: 10000, supportedDevices: ["cpu0", "accel0"] }))
  .policy("min_finish_time")
  .metrics(m => m.latencyP95("latency_p95").tasksByDevice("tasks_by_device"));
```

The laboratory stages the program as a content-addressed input, assigns run/attempt/ledger identities, persists events and structured metrics, writes outputs under `.researchctl/artifacts/runs/<run>/<attempt>/`, verifies each digest and size, and records write-once terminal summaries. Use `lab runs list` and `lab runs show` rather than reading a mutable generated manifest.

## Exploratory direct execution

Direct `.run()`, `compareMetric`, callback devices, and YAML helpers remain available only in runtimes that explicitly select the full `codesign` module. They are useful for developing formulas and case tables but do not create authoritative laboratory evidence. Promote a chosen case into one exported specification before running the CLI.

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
| `researchctl experiment run foo.yaml` fails | YAML is not the native authoring input. | Export one builder from an `experiment.js` file. |
| The script returns an empty run spec | It executed work but did not export a builder/spec. | Assign one `codesign.runSpec(...)` builder to `module.exports`. |
| The laboratory database is missing | Execution never creates or migrates implicitly. | Run `researchctl lab init --project <project>` first. |
| `require("codesign")` fails in a project `.js` file | Project loading exposes only `researchctl`. | Keep execution specifications in a separate experiment file. |
| A callback type is unknown during native execution | Runtime-bound callbacks are exploratory prototype features. | Promote the callback implementation to a registered Go adapter before authoritative execution. |

## See also

- `codesign-js-api-reference`
- `codesign-experiments`
- `researchctl-js-user-guide`
- `researchctl-js-api-reference`
