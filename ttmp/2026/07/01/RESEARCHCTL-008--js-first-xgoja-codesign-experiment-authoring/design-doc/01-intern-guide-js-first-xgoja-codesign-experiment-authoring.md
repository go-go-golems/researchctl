---
Title: 'Intern Guide: JS-first xgoja codesign experiment authoring'
Ticket: RESEARCHCTL-008
Status: active
Topics:
    - cpu-gpu-codesign
    - go-go-goja
    - xgoja
    - javascript-bindings
    - experiments
    - simulation
    - implementation-guide
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ../../../../../../../../../../code/wesen/go-go-golems/go-go-parc/Projects/2026/07/01/ARTICLE - Researchctl API - Implementation and Usage Deep Dive.md
      Note: Obsidian deep dive explaining the research graph API and the side-effect boundary
    - Path: ../../../../../../../../../../code/wesen/go-go-golems/go-go-parc/Projects/2026/07/01/ARTICLE - Researchctl Codesign API - Implementation and Usage Deep Dive.md
      Note: Obsidian deep dive explaining the codesign runtime implementation and usage model
    - Path: examples/jsverbs/codesign.js
      Note: Existing executable examples that prove the codesign module surface
    - Path: examples/xgoja/researchctl-jsverbs/README.md
      Note: Current xgoja host usage guide and safety-boundary statement
    - Path: examples/xgoja/researchctl-jsverbs/xgoja.yaml
      Note: |-
        Current standalone generated-host spec selecting both runtime modules and run/repl/jsverbs commands
        Current generated host spec used by JS-first experiments
    - Path: pkg/codesign/artifacts/manifest.go
      Note: Run manifest and configHash layer; needs program-provenance extension for JS-first callback experiments
    - Path: pkg/codesign/simulator/simulator.go
      Note: Deterministic simulator loop shared by YAML, JS, jsverbs, REPL, and xgoja host execution
    - Path: pkg/gojamodules/codesign/builders.go
      Note: Fluent run/sweep builder grammar used by experiment programs
    - Path: pkg/gojamodules/codesign/callbacks.go
      Note: JavaScript callback devices, policies, and metrics; the customization mechanism that avoids Go edits during exploration
    - Path: pkg/gojamodules/codesign/module.go
      Note: codesign module exports used by JS-first experiment programs
    - Path: pkg/xgoja/providers/researchctl/researchctl.go
      Note: |-
        xgoja provider that exposes require("researchctl") and require("codesign") to generated hosts
        xgoja provider exposing researchctl and codesign runtime modules
    - Path: ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/scripts/fixtures/02-pipelined-overlap.js
      Note: |-
        Proof fixture: standalone JS-first xgoja experiment defining a custom pipelined jsDevice
        Standalone JS-first proof fixture for custom jsDevice experiments
ExternalSources: []
Summary: |
    A JS-first architecture and implementation guide for replacing hand-authored
    CodesignRun/CodesignSweep YAML as the primary experiment authoring model.
    The guide explains why xgoja-generated hosts should become the standalone
    execution vehicle, how project graph JS remains side-effect-free, how
    experiment JS scripts can define custom devices/policies/metrics without Go
    edits, what artifact provenance must be added for callback reproducibility,
    and how an intern should structure the first experiment library and scripts.
LastUpdated: 2026-07-01T00:00:00Z
WhatFor: Onboard interns to the JS-first xgoja experiment-authoring architecture
WhenToUse: Read before writing new codesign experiments, callback devices, or xgoja hosts
---


# Intern Guide: JS-first xgoja codesign experiment authoring

## Executive summary

We are taking over a system whose initial design treated YAML as the canonical
experiment format and JavaScript as a convenience layer. That design was
reasonable before the JavaScript APIs and xgoja provider existed. It is no
longer the best center of gravity. The repository now has a `researchctl` xgoja
provider that exposes both `require("researchctl")` and `require("codesign")`
to generated standalone hosts, and the `codesign` module can define callback
devices, callback policies, callback metrics, sweeps, comparisons, and artifact
writers directly from JavaScript.

The updated architecture should therefore be **JS-first for experiment
authoring**. Use JavaScript programs as the source of truth for exploratory
codesign experiments, especially experiments that need custom devices or custom
metrics. Keep YAML/JSON as normalized generated artifacts, optional legacy
inputs, and simple smoke-test fixtures. Do not embed JavaScript functions inside
YAML. Do not expose `codesign` during research project loading. The boundary is:
project graph JavaScript is declarative and side-effect-free; experiment
JavaScript is explicit execution.

The practical result is a cleaner workflow:

```text
project.js                      experiment.js
require("researchctl")          require("codesign")
side-effect-free graph          side-effectful run/sweep/artifact program
        │                                  │
        ▼                                  ▼
ResearchProjectSpec              RunResult + artifacts
        │                                  │
        └──────────── evidence links ◀────┘
```

The proof fixture in this ticket,
`scripts/fixtures/02-pipelined-overlap.js`, already demonstrates the new model:
a standalone xgoja host runs a JavaScript file that defines a custom
transfer/compute-overlap `jsDevice`, compares it against the built-in serial
`bandwidth_device`, writes artifacts, and reports a 1.2× latency improvement —
without adding a Go device.

## 1. The problem with the old YAML-first center

The old path was:

```text
CodesignRun YAML -> researchctl experiment run -> artifacts
CodesignSweep YAML -> researchctl experiment run-sweep -> artifacts
```

This path is still valid for simple built-in experiments. It is not ideal for
our next phase, because the next phase is not mostly about static data. It is
about inventing and testing cost formulas, policies, reductions, goodput
metrics, and experiment families.

YAML can already represent the data parts of a run: devices, workloads,
policies, metrics, stages, and sweeps. The hard limit is that YAML cannot
naturally represent **functions**. The most important new capabilities are
function-valued:

- `topology(t => t.jsDevice(...))` for experimental device timing formulas.
- `.policyCallback(...)` for experimental scheduling policies.
- `metrics(m => m.callback(...))` for custom event-stream metrics.
- JavaScript fragments for generated experiment families.
- JavaScript comparison and post-processing code.

We could embed JavaScript source strings into YAML, but that creates a worse
format: a data file that secretly contains executable programs. JS-first keeps
programs in program files and keeps generated artifacts as artifacts.

## 2. New architecture at a glance

The new architecture has three layers.

```text
┌──────────────────────────────────────────────────────────────────────┐
│ Research graph layer                                                  │
│                                                                      │
│ project.js or project.yaml                                           │
│ - goals, questions, hypotheses, work packages                         │
│ - experiments and expected artifacts                                  │
│ - evidence and decisions                                              │
│ - side-effect-free loading                                            │
│ - require("researchctl") only when JS is used                         │
└──────────────────────────────┬───────────────────────────────────────┘
                               │ references scripts/artifacts
                               ▼
┌──────────────────────────────────────────────────────────────────────┐
│ Experiment program layer                                              │
│                                                                      │
│ experiments/**/*.js                                                   │
│ - require("codesign")                                                 │
│ - define topologies/workloads/devices/policies/metrics                │
│ - define callback devices and metrics                                 │
│ - run single experiments and sweeps                                   │
│ - compare and summarize results                                      │
│ - write artifacts                                                     │
└──────────────────────────────┬───────────────────────────────────────┘
                               │ writes normalized evidence
                               ▼
┌──────────────────────────────────────────────────────────────────────┐
│ Artifact layer                                                        │
│                                                                      │
│ artifacts/**                                                          │
│ - normalized run.yaml or run.json                                     │
│ - run_manifest.json                                                   │
│ - events.jsonl                                                        │
│ - sweep summaries                                                     │
│ - program provenance (script hashes and host/module metadata)          │
└──────────────────────────────────────────────────────────────────────┘
```

This is not a rejection of the Go simulator. The Go simulator remains the
execution kernel. The change is only the authoring layer: we stop hand-authoring
most experiments as YAML and instead author them as JavaScript programs that
call into the same Go runtime.

## 3. What xgoja adds

xgoja builds standalone goja binaries from a declarative `xgoja.yaml` spec. The
repository now has a provider package at
`pkg/xgoja/providers/researchctl/researchctl.go`. That provider registers two
runtime modules:

```go
var runtimeModuleNames = []string{
    "researchctl",
    "codesign",
}
```

The current example host is `examples/xgoja/researchctl-jsverbs/xgoja.yaml`.
It selects both modules:

```yaml
runtime:
  modules:
    - provider: researchctl
      name: researchctl
      as: researchctl
    - provider: researchctl
      name: codesign
      as: codesign
```

It also selects three command surfaces:

```yaml
commands:
  - id: run
    type: builtin.run
    name: run
  - id: repl
    type: builtin.repl
    name: repl
  - id: verbs
    type: builtin.jsverbs
    name: verbs
    sources: [examples]
```

The generated binary currently exists at `./dist/researchctl-jsverbs` and
supports:

```bash
./dist/researchctl-jsverbs run <file.js>
./dist/researchctl-jsverbs repl
./dist/researchctl-jsverbs verbs ...
./dist/researchctl-jsverbs types
./dist/researchctl-jsverbs modules
```

The `run` command executes a JavaScript file in a fresh xgoja runtime and adds
the script's directory to module resolution roots. That is the key detail for
experiment programs: a script can `require("./lib/devices")` or
`require("../lib/metrics")` without packaging everything into one file.

## 4. Preserve the safety boundary

The two Obsidian deep dives make the boundary clear:

- The `researchctl` API builds a research graph. It should not execute
  experiments while loading a project.
- The `codesign` API runs experiments and writes artifacts. It is
  side-effectful by design.

Do not blur that boundary while moving to JS-first experiments.

Correct:

```javascript
// project.js
const { project } = require("researchctl");

module.exports = project("Codesign study")
  .experiment("Pipelined overlap", e => e
    .id("EXP-PIPELINE")
    .config("experiments/ch10/pipelined-overlap.js")
    .expectsArtifact("codesign_manifest")
    .metric("latency_p95", { unit: "ns" }));
```

Correct:

```javascript
// experiments/ch10/pipelined-overlap.js
const codesign = require("codesign");
// define, run, write artifacts
```

Incorrect:

```javascript
// project.js — do not do this
const codesign = require("codesign");
const result = codesign.run(...); // side effect during project loading
```

Project loading remains safe. Experiment execution is explicit.

## 5. The JS-first experiment program pattern

A JS-first experiment program should be an ordinary script with four explicit
phases.

```text
1. Define reusable fragments
2. Build run/sweep specs
3. Execute and compare
4. Write artifacts and provenance
```

Pseudocode:

```javascript
const codesign = require("codesign");
const { pipelinedDevice } = require("../lib/devices");
const { goodputMetric } = require("../lib/metrics");
const { writeExperimentArtifacts } = require("../lib/artifacts");

const base = codesign.runSpec("experiment name")
  .experiment("EXP-ID")
  .backend("cpu-sim")
  .topology(t => t.use(pipelinedDevice("pipe0", params)))
  .workload(w => /* workload */)
  .policy("first_available")
  .metrics(m => m.latencyP95().callback("goodput", goodputMetric(params)));

const result = base.run({ runId: "stable-run-id" });
writeExperimentArtifacts(base, result, { out, program: __filename });
```

This keeps experiment logic visible and composable. It also makes custom devices
first-class without Go edits.

## 6. Recommended repository layout

Use a dedicated experiment-program tree. The exact root can be adjusted, but the
shape should separate reusable fragments from chapter-specific experiments.

```text
experiments-js/
  README.md
  xgoja.yaml                         # optional dedicated host spec
  lib/
    devices.js                       # jsDevice fragments: pipelined/divergence/access pattern
    metrics.js                       # callback metrics: goodput, idle fraction, tail summaries
    policies.js                      # policyCallback fragments: admission, SJF, adaptive routing
    workloads.js                     # workload fragments: poisson/bursty/trace presets
    sweeps.js                        # helper functions for common axes and comparisons
    artifacts.js                     # provenance-aware artifact writer wrapper
  ch05-storage/
    gds-direct-vs-staged.js
    compression-tradeoff.js
  ch09-arithmetic-intensity/
    kernel-fusion.js
    precision-sweep.js
  ch10-pipelining/
    pipelined-overlap.js
    warp-specialization-sketch.js
  ch15-serving/
    speculative-decoding.js
    parallelism-strategies.js
  ch17-disaggregation/
    disaggregated-pd.js
    pool-sizing.js
  ch18-kv-cache/
    kv-transfer-overlap.js
  ch19-adaptive/
    adaptive-batching.js
```

The current ticket proof fixture is smaller, but it should evolve toward this
shape.

## 7. Device customization without Go

The main reason for JS-first authoring is custom devices. The current built-in
Go devices are:

- `simple_device`: `setupNs + ceil(computeUnits / speed)`
- `bandwidth_device`: `setupNs + ceil(bytes / bandwidth) + ceil(compute / speed)`

Those are sufficient for roofline and placement experiments. They are not
sufficient for overlap, divergence, coalescing waste, or occupancy. JS callback
devices fill that gap.

A reusable pipelined-device fragment should return a topology fragment:

```javascript
function pipelinedDevice(id, cfg) {
  const speed = cfg.speed;
  const bandwidthBytesPerNs = cfg.bandwidthBytesPerNs;
  const setupNs = cfg.setupNs ?? 0;

  return t => t.jsDevice(id, (phase, task, state, fallback) => {
    const transfer = Math.ceil((task.bytesIn + task.bytesOut) / bandwidthBytesPerNs);
    const compute = Math.ceil(task.computeUnits / speed);
    const duration = setupNs + Math.max(transfer, compute);
    return {
      startNs: fallback.startNs,
      durationNs: duration,
      finishNs: fallback.startNs + duration,
      score: fallback.startNs + duration,
    };
  }, cfg);
}

module.exports = { pipelinedDevice };
```

An experiment uses it like this:

```javascript
.topology(t => t.use(pipelinedDevice("pipe0", {
  speed: 20,
  bandwidthBytesPerNs: 8,
  setupNs: 0,
})))
```

This is the right place to validate a formula. Do not move the device into Go
until the formula stabilizes and multiple scripts depend on it.

## 8. Example proof fixture from this ticket

The proof fixture is
`scripts/fixtures/02-pipelined-overlap.js`. It builds two runs:

1. A serial baseline using the built-in `bandwidth_device`.
2. A pipelined treatment using `jsDevice` with `duration = max(transfer,
   compute)`.

The script writes artifacts and prints a JSON summary. Running it through the
current xgoja host:

```bash
bash ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/scripts/02-run-js-first-pipelined-smoke.sh
```

Observed output:

```json
{
  "experiment": "js-first-pipelined-overlap",
  "serialLatency": 12000,
  "pipelineLatency": 10000,
  "improvement": 1.2,
  "artifactRoot": "/tmp/researchctl-008-js-first-pipelined"
}
```

The exact improvement is determined by the chosen stage parameters and count.
The important property is architectural: a standalone script can introduce a
custom timing formula, run it, and write normal codesign artifacts without
changing Go.

## 9. Artifact and provenance requirements

JS-first experiments introduce a new reproducibility issue. A normal
`run.yaml` or `run_manifest.json` captures the data part of a run, but it does
not capture the JavaScript function body of a `jsDevice`, `js_policy`, or
`js_metric`. A normalized run spec that says `type: js_device` with a callback
ID is not enough.

Therefore JS-first artifacts must include **program provenance**.

Minimum artifact bundle:

```text
artifacts/<study>/<experiment>/
  program/
    entry.js                         # copied script, or source ref + hash
    source_manifest.json             # local dependency list + hashes
  runs/
    <run-id>_cpu-sim/
      run.yaml
      run_manifest.json
      events.jsonl
  experiment_summary.json            # optional script-produced comparison summary
```

Minimum `source_manifest.json` fields:

```json
{
  "schemaVersion": 1,
  "kind": "CodesignProgramManifest",
  "entry": "experiments-js/ch10/pipelined-overlap.js",
  "entryHash": "sha256:...",
  "localSources": [
    { "path": "experiments-js/lib/devices.js", "hash": "sha256:..." },
    { "path": "experiments-js/lib/metrics.js", "hash": "sha256:..." }
  ],
  "xgojaHost": {
    "binary": "dist/researchctl-jsverbs",
    "selectedModules": ["researchctl", "codesign"]
  },
  "callbacks": [
    { "kind": "device", "id": "pipe0", "source": "experiments-js/lib/devices.js:pipelinedDevice" }
  ]
}
```

This is the largest implementation gap in the JS-first architecture. The
current `codesign.writeArtifacts` writes run artifacts but does not know which
script and helper files defined the callbacks. A first implementation can add a
small JS helper that copies files and computes hashes. A later Go-level helper
could expose this as a first-class `codesign.writeProgramArtifacts(...)` API.

## 10. Proposed helper library

Start with JavaScript helpers rather than Go changes. The first helper layer
should live under `experiments-js/lib/` and should stay small.

### `lib/devices.js`

Exports topology fragments:

```javascript
module.exports = {
  pipelinedDevice,
  divergenceDevice,
  accessPatternDevice,
  multiSlotDeviceSketch,
};
```

### `lib/metrics.js`

Exports callback metrics:

```javascript
module.exports = {
  goodputMetric,
  requestLatencySummary,
  taskCountByStage,
  idleFractionSketch,
};
```

### `lib/policies.js`

Exports policy callbacks:

```javascript
module.exports = {
  shortestJobFirstPolicy,
  admissionControlPolicy,
  adaptiveParallelismPolicy,
};
```

### `lib/workloads.js`

Exports workload fragments:

```javascript
module.exports = {
  poissonServingLoad,
  burstyServingLoad,
  fixedKernelLoad,
};
```

### `lib/artifacts.js`

Wraps `codesign.writeArtifacts` and writes program provenance:

```javascript
function writeRunWithProgramProvenance(run, result, options) {
  const written = codesign.writeArtifacts(run, result, options);
  // copy entry script and helper files
  // compute sha256 hashes
  // write source_manifest.json
  return written;
}
```

If xgoja's current runtime modules do not expose filesystem/hash helpers, the
first version can shell out through the host script wrapper or rely on a Go
provider addition later. The architecture does not require this helper on day
one, but reproducible callback experiments require it before results become
review evidence.

## 11. JS-first experiment template

Every experiment script should follow this template.

```javascript
const codesign = require("codesign");
const { deviceFragment } = require("../lib/devices");
const { metricFragment } = require("../lib/metrics");

const EXPERIMENT_ID = "EXP-...";
const OUT = process.env.OUT || "artifacts/..."; // if process/env is exposed by host

function buildRun(params) {
  return codesign.runSpec(params.name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.use(deviceFragment("dev0", params.device)))
    .workload(w => w
      .poisson({ count: params.count, meanInterarrivalNs: params.meanInterarrivalNs, seed: params.seed })
      .stage("infer", params.stage))
    .policy(params.policy ?? "first_available")
    .metrics(m => m
      .latencyP95("latency_p95")
      .deviceUtilization("device_utilization")
      .callback("custom_metric", metricFragment(params.metric)));
}

function main() {
  const run = buildRun({ /* parameters */ });
  const validation = run.validate();
  if (validation.issues.length) throw new Error(JSON.stringify(validation.issues, null, 2));

  const result = run.run({ runId: "stable-run-id" });
  const written = codesign.writeArtifacts(run, result, { out: OUT, events: true, projectId: "..." });
  console.log(JSON.stringify({ written, summary: codesign.summarize(result) }, null, 2));
}

main();
```

The template uses stable IDs. It validates before running. It writes events for
important experiments. It prints a machine-readable summary for scripts and CI.

## 12. xgoja host strategy

There are two possible host strategies.

### Strategy A: continue using `dist/researchctl-jsverbs`

This is adequate now. It already exposes `run`, `repl`, `verbs`, and both
modules. It is good for proof scripts and first experiments.

Commands:

```bash
xgoja doctor -f examples/xgoja/researchctl-jsverbs/xgoja.yaml
xgoja build -f examples/xgoja/researchctl-jsverbs/xgoja.yaml
./dist/researchctl-jsverbs run experiments-js/ch10/pipelined-overlap.js
```

### Strategy B: create a dedicated `researchctl-experiments` host

This is better once experiments become their own tree. The host spec can embed
experiment scripts as sources and expose a `verbs` command for named studies.

```yaml
schema: xgoja/v2
name: researchctl-experiments
providers:
  - id: researchctl
    import: github.com/go-go-golems/researchctl/pkg/xgoja/providers/researchctl
runtime:
  modules:
    - { provider: researchctl, name: codesign, as: codesign }
    - { provider: researchctl, name: researchctl, as: researchctl }
sources:
  - id: experiments
    kind: jsverbs
    from: { dir: ./experiments-js }
commands:
  - { id: run, type: builtin.run, name: run }
  - { id: repl, type: builtin.repl, name: repl }
  - id: verbs
    type: builtin.jsverbs
    name: experiments
    sources: [experiments]
artifacts:
  - id: binary
    type: binary
    output: dist/researchctl-experiments
    sources: [experiments]
```

Do Strategy A first. Move to Strategy B when the scripts become a maintained
experiment suite.

## 13. Migration from current YAML artifacts

Do not bulk-convert every old YAML fixture immediately. Use this migration
policy:

- Leave validated YAML fixtures in place as historical artifacts.
- For each new experiment, write JS-first.
- For each old experiment that needs custom callbacks or generated sweeps,
  rewrite it as JS when you touch it.
- If an existing YAML baseline is useful, copy its numbers into a JS fragment
  or add `codesign.readRun` later.

Optional future helper APIs:

```javascript
codesign.readRun(path);
codesign.readSweep(path);
codesign.writeRun(path, spec);
codesign.writeSweep(path, spec);
codesign.fromRunSpec(spec);
codesign.fromSweepSpec(spec);
```

These are migration conveniences, not prerequisites for JS-first work.

## 14. Research graph integration

The research graph should reference experiment programs rather than pretending
that every experiment has a static YAML config.

Example:

```javascript
.experiment("Measure pipelined transfer/compute overlap", e => e
  .id("EXP-PIPELINE-OVERLAP")
  .status("planned")
  .tests("H-PIPELINE-OVERLAP")
  .config("experiments-js/ch10/pipelined-overlap.js")
  .runbook("experiments-js/ch10/README.md")
  .expectsArtifact("codesign_manifest", { required: true })
  .expectsArtifact("codesign_program_manifest", { required: true })
  .metric("latency_p95", { unit: "ns", required: true })
  .success("Pipelined treatment lowers latency versus serial bandwidth_device baseline"))
```

This keeps the graph side-effect-free while acknowledging the real experiment
source: the JS program. Evidence then points to the manifest and the program
manifest.

## 15. What an intern should implement first

Implement this in small steps.

### Step 1 — Create `experiments-js/lib/devices.js`

Move the pipelined callback from the ticket fixture into a reusable
`pipelinedDevice` fragment. Add `divergenceDevice` and `accessPatternDevice`
after the first script passes.

### Step 2 — Create one canonical experiment script

Create `experiments-js/ch10/pipelined-overlap.js` based on the ticket fixture.
It should compare serial vs pipelined and write artifacts under
`artifacts/js-first/ch10/pipelined-overlap`.

### Step 3 — Add a program-provenance helper

Start simple. Copy the entry script to the artifact directory and write a JSON
manifest with the entry path and a SHA256 hash. Add local dependency hashes in a
second iteration.

### Step 4 — Add a jsverbs command wrapper

Convert the canonical script into a jsverb so it can run as:

```bash
./dist/researchctl-jsverbs verbs experiments pipelined-overlap --out artifacts/...
```

Keep the plain `run <file.js>` path working.

### Step 5 — Update the research graph

Add/modify experiment nodes so `.config(...)` points to the JS program, and add
`codesign_program_manifest` as an expected artifact.

## 16. What not to implement yet

Do not implement these until the first canonical JS-first experiment is working
and reviewed:

- Inline JavaScript embedded in YAML configs.
- Go promotion of pipelined/divergence/access-pattern devices.
- A large custom xgoja host before the current generated host is insufficient.
- A complex provenance graph walker that parses all CommonJS dependencies.
- Automatic evidence import that mutates the graph without review.

The first goal is to validate the authoring model with one or two real
experiments. Then standardize.

## 17. Validation commands

Run these from the repository root:

```bash
# Confirm the current generated host exists and exposes run/repl/verbs.
bash ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/scripts/01-source-review-and-xgoja-surface.sh

# Run the JS-first proof experiment.
bash ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/scripts/02-run-js-first-pipelined-smoke.sh

# Run ticket validation.
bash ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/scripts/03-validate-ticket.sh
```

Expected smoke result:

```text
serialLatency: 12000
pipelineLatency: 10000
improvement: 1.2
```

The exact values are fixture-specific. The important result is that the JS
script-defined `jsDevice` executes through the xgoja host and writes normal
codesign artifacts.

## 18. File reference map

| Concern | File |
| --- | --- |
| xgoja provider registration | `pkg/xgoja/providers/researchctl/researchctl.go` |
| xgoja example host spec | `examples/xgoja/researchctl-jsverbs/xgoja.yaml` |
| xgoja example usage | `examples/xgoja/researchctl-jsverbs/README.md` |
| codesign JS module exports | `pkg/gojamodules/codesign/module.go` |
| codesign fluent builders | `pkg/gojamodules/codesign/builders.go` |
| JS callback device/policy/metric bridge | `pkg/gojamodules/codesign/callbacks.go` |
| simulator execution loop | `pkg/codesign/simulator/simulator.go` |
| run artifacts and config hash | `pkg/codesign/artifacts/manifest.go` |
| jsverbs examples | `examples/jsverbs/codesign.js`, `examples/jsverbs/research.js` |
| current xgoja help source | `pkg/xgoja/providers/researchctl/doc/*.md` |
| codesign Obsidian deep dive | `/home/manuel/code/wesen/go-go-golems/go-go-parc/Projects/2026/07/01/ARTICLE - Researchctl Codesign API - Implementation and Usage Deep Dive.md` |
| researchctl Obsidian deep dive | `/home/manuel/code/wesen/go-go-golems/go-go-parc/Projects/2026/07/01/ARTICLE - Researchctl API - Implementation and Usage Deep Dive.md` |
| ticket proof fixture | `ttmp/2026/07/01/RESEARCHCTL-008--.../scripts/fixtures/02-pipelined-overlap.js` |

## 19. Decision records

### Decision 1 — JS-first experiment authoring

**Status:** proposed for implementation.

**Context.** The codesign JS API and xgoja provider now exist. The next
experiments need custom functions more than static configuration.

**Decision.** Author new exploratory codesign experiments as JavaScript programs
executed by xgoja-generated hosts. Treat YAML/JSON as generated normalized
artifacts or legacy input, not the primary source.

**Consequences.** Custom devices/policies/metrics can be iterated without Go
changes. Artifact provenance must record program source hashes because callback
logic is outside normalized run specs.

### Decision 2 — Keep project graph loading side-effect-free

**Status:** accepted.

**Context.** `require("codesign")` can execute simulations and write files.

**Decision.** Continue exposing only `require("researchctl")` during project
loading. Use explicit xgoja `run`, `repl`, or `verbs` contexts for experiment
execution.

**Consequences.** Project graphs remain safe to validate/render/apply. Experiment
scripts become explicit executable artifacts referenced by graph nodes.

### Decision 3 — Provenance before review evidence

**Status:** proposed.

**Context.** Callback source code is not captured by a normal run manifest.

**Decision.** A JS-first experiment should not become reviewed evidence unless
its artifact directory includes program provenance: entry script path/hash,
local helper path/hashes, host/module info, and callback IDs.

**Consequences.** Early smoke runs can be lightweight, but formal evidence needs
one additional manifest.

## 20. Closing guidance for the intern

Use JavaScript because the next phase is about experiment design, not static
configuration. Keep scripts small. Factor repeated devices and metrics into
`experiments-js/lib/`. Validate every run before execution. Write events for
important runs. Write program provenance for callback experiments before using
them as evidence. Keep project graph files declarative and side-effect-free.

When a JavaScript callback becomes stable and broadly reused, then consider a Go
implementation. Until then, the JS-first xgoja path is the fastest and most
truthful way to do the research.
