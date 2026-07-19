---
Title: 'Hard Cutover Guide: JS-only codesign experiment authoring with YAML artifacts'
Ticket: RESEARCHCTL-009
Status: active
Topics:
    - cpu-gpu-codesign
    - go-go-goja
    - xgoja
    - javascript-bindings
    - experiments
    - simulation
    - refactor
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: cmd/researchctl/cmds/experiment.go
      Note: Old YAML-centered experiment CLI to replace with experiment.js runner
    - Path: experiments-js/SHARED-BRIEF.md
      Note: Current JS-first experiment constraints to turn into product contract
    - Path: pkg/codesign/artifacts/manifest.go
      Note: Artifact writer to convert from mixed YAML/JSON to YAML-only outputs
    - Path: pkg/codesign/spec/types.go
      Note: RunSpec internal IR and current YAML codec boundaries
    - Path: pkg/codesign/sweeps/sweeps.go
      Note: Old sweep path that uses built-in registry and should leave the user surface
    - Path: pkg/gojamodules/codesign/builders.go
      Note: JavaScript run builder and callback registration surface
    - Path: pkg/gojamodules/codesign/callbacks.go
      Note: Callback-aware registry proving JS callbacks need runtime provenance
    - Path: ttmp/2026/07/01/RESEARCHCTL-009--hard-cutover-codesign-experiments-to-js-only-authoring/scripts/01-source-evidence.sh
      Note: Ticket evidence script reproducing line-numbered code references
ExternalSources: []
Summary: |
    Design and implementation guide for hard-cutting codesign experiment
    authoring from hand-authored YAML run/sweep specs to JavaScript-only
    experiment programs, while preserving YAML as the generated artifact format.
LastUpdated: 2026-07-01T00:00:00Z
WhatFor: Guide interns through the hard JS-only cutover for researchctl codesign experiments
WhenToUse: Read before changing experiment CLI commands, artifact writers, sweep execution, or xgoja/codesign runtime APIs
---


# Hard Cutover Guide: JS-only codesign experiment authoring with YAML artifacts

## Executive summary

The codesign experiment system should hard-cut from hand-authored YAML run and sweep specifications to JavaScript-only experiment programs. The new user contract should be:

```bash
researchctl experiment run experiments-js/<group>/<experiment>.js
```

A JavaScript experiment program is the source of truth. It builds one or more `RunSpec` values, runs the simulator, compares results, writes artifacts, and prints a machine-readable summary. Sweeps are plain JavaScript loops, not YAML `CodesignSweep` files. The previous `run <run-spec.yaml>`, `run-sweep <sweep-spec.yaml>`, and `scaffold-run` commands should be removed rather than kept as compatibility paths.

This is a hard cutover, not a compatibility layer. The key distinction is that **YAML remains the artifact format, not the authoring format**. Generated evidence should remain human-readable YAML: `run.yaml`, `run_manifest.yaml`, `program_manifest.yaml`, `events.yaml`, and `experiment_summary.yaml`. JavaScript programs may also load YAML artifacts through explicit Go-side helper APIs, but users should not author executable experiment definitions as YAML.

The reason is simple: the important experiment behavior is now function-valued. The current JavaScript API can define callback devices, callback policies, callback metrics, generated experiment families, and custom comparisons. YAML can represent the data projection of a run, but it cannot naturally represent those functions. Embedding JavaScript strings inside YAML would create a confusing format: a data file that secretly contains executable code. A `.js` file is the correct place for a program.

## Problem statement and scope

### Current problem

The repository currently has two competing experiment authoring models.

1. The older CLI path reads YAML or JSON run specs and executes them with the built-in simulator registry.
2. The newer xgoja path runs JavaScript files that can build runs, register callback devices and metrics, and write artifacts.

The split causes ambiguity for authors and creates a real correctness issue for sweeps that involve JavaScript callbacks. A callback device, callback policy, or callback metric exists only in the goja runtime that registered it. A generated YAML `RunSpec` can say `type: js_device` and name a `callbackId`, but it cannot carry the callback function body. Therefore a YAML run spec is not sufficient evidence for a callback experiment.

### Desired target

The target state is:

```text
Authoring source of truth:        experiment.js
Internal simulator IR:            codesignspec.RunSpec structs
Generated durable artifacts:      YAML files
Sweep mechanism:                  ordinary JavaScript loops
Project graph config pointer:     path to experiment.js
No compatibility leftovers:       no hand-authored run.yaml or sweep.yaml entrypoints
```

### In scope

- Replace the public `researchctl experiment run` command so it accepts `.js` experiment programs.
- Remove YAML run/sweep/scaffold authoring commands.
- Keep `RunSpec` as the internal typed representation passed to the Go simulator.
- Keep YAML for generated artifacts.
- Add program provenance for JavaScript experiments.
- Replace Go `CodesignSweep` execution for user-facing sweeps with plain JavaScript loops.
- Add YAML artifact read/write helpers that JavaScript experiments can call explicitly.
- Update tests, docs, and examples to describe JavaScript-only experiment authoring.

### Out of scope

- Removing the Go simulator.
- Removing built-in device, policy, metric, workload, or registry interfaces.
- Removing the project graph API.
- Promoting every JavaScript callback device to Go.
- Maintaining old `run <run-spec.yaml>` or `run-sweep <sweep-spec.yaml>` behavior.

## Current-state analysis with evidence

The current code already contains most of the JS-first runtime, but the old CLI and artifact surfaces still expose YAML as an authoring format.

### The CLI still centers hand-authored YAML

`cmd/researchctl/cmds/experiment.go` exposes YAML-oriented commands:

- `experiment.go:37` declares `Use: "run <run-spec.yaml>"`.
- `experiment.go:41` calls `codesignspec.ReadRun(args[0])`.
- `experiment.go:49` builds only the built-in registry with `builtin.NewRegistry()`.
- `experiment.go:80` declares `Use: "run-sweep <sweep-spec.yaml>"`.
- `experiment.go:84` calls `sweeps.ReadSweep(args[0])`.
- `experiment.go:136` declares `Use: "scaffold-run <project> <experiment-id>"`.
- `experiment.go:158` writes a starter YAML file through `codesignspec.WriteRunYAML`.

This is the old entrypoint. It cannot run a JS callback experiment because it never executes the JavaScript file that registered the callback.

### `RunSpec` is useful, but its YAML reader/writer is mixed into the same package

`pkg/codesign/spec/types.go` defines the core serializable run model:

- `types.go:21` defines `type RunSpec struct`.
- `types.go:34` defines `TopologySpec`.
- `types.go:38` defines `DeviceSpec`.
- `types.go:44` defines `WorkloadSpec`.
- `types.go:52` defines `StageSpec`.
- `types.go:148` defines `ValidateRun`.

Those structs are not the problem. They are the simulator's internal intermediate representation. The problem is that the same package also makes the IR a public file authoring format:

- `types.go:94` defines `ReadRun(path string)`.
- `types.go:110` defines `DecodeRunYAML`.
- `types.go:120` defines `DecodeRunJSON`.
- `types.go:130` defines `WriteRunYAML`.

The cutover should preserve the structs and validation logic, while demoting file decoding from public command input to artifact tooling.

### The current artifact writer is mixed-format

`pkg/codesign/artifacts/manifest.go` currently writes a YAML run spec and a JSON manifest:

- `manifest.go:32` defines `RunManifest` with JSON and YAML tags.
- `manifest.go:156` defines `WriteRunArtifacts`.
- `manifest.go:166` hardcodes `run.yaml`.
- `manifest.go:168` writes the run spec.
- `manifest.go:172` hardcodes `run_manifest.json`.
- `manifest.go:204` calls `codesignspec.WriteRunYAML`.

The new artifact contract should be consistent YAML: `run.yaml`, `run_manifest.yaml`, `program_manifest.yaml`, `events.yaml`, and optional summary YAML files.

### Go sweep execution bypasses the JavaScript callback registry

`pkg/codesign/sweeps/sweeps.go` defines YAML/JSON sweep specs and executes them with the built-in registry:

- `sweeps.go:21` defines `type SweepSpec struct`.
- `sweeps.go:63` defines `ReadSweep(path string)`.
- `sweeps.go:73` uses YAML unmarshalling for non-JSON sweep files.
- `sweeps.go:123` defines `Execute`.
- `sweeps.go:128` calls `builtin.NewRegistry()`.

By contrast, the JavaScript `codesign.run(...)` path uses the callback-aware module registry:

- `pkg/gojamodules/codesign/api.go:32` defines `run(...)`.
- `api.go:54` calls `m.registry()`.
- `pkg/gojamodules/codesign/callbacks.go:41` defines `moduleRuntime.registry()` and registers `js_device`, `js_policy`, and `js_metric`.

This is the most important correctness finding. A sweep that mutates a `RunSpec` containing `js_device` cannot be executed by a registry that only knows built-ins. Therefore the old sweep package is the wrong user-facing abstraction for JS-first experiments.

### The JavaScript API already exposes the correct function-valued surface

The JS module exports the right functions today:

- `pkg/gojamodules/codesign/module.go:28` exports `runSpec`.
- `module.go:29` exports `sweepSpec`.
- `module.go:35` exports `run`.
- `module.go:38` exports `writeArtifacts`.

The builder exposes function-valued extension points:

- `pkg/gojamodules/codesign/builders.go:38` exposes `policyCallback`.
- `builders.go:100` exposes `jsDevice`.
- `builders.go:300` exposes callback metrics.

The callback registry creates runtime devices, policies, and metrics from callback functions:

- `pkg/gojamodules/codesign/callbacks.go:14` names `js_device`, `js_policy`, and `js_metric`.
- `callbacks.go:41` registers the callback types into a registry.
- `callbacks.go:117` implements `callbackDevice.Estimate`.
- `callbacks.go:169` implements `callbackPolicy.Choose`.
- `callbacks.go:193` implements `callbackMetric.Compute`.

This is the surface the hard cutover should make primary.

### The xgoja provider already exposes the required modules

`pkg/xgoja/providers/researchctl/researchctl.go` registers both runtime modules:

- `researchctl.go:17` defines `runtimeModuleNames`.
- `researchctl.go:18-20` include `researchctl` and `codesign`.
- `researchctl.go:22` defines provider registration.

The current generated host proves that a standalone binary can execute experiment programs. The hard cutover should move that capability behind `researchctl experiment run <experiment.js>` so users do not need to remember which generated host to call.

### The experiment tree already follows JS-first constraints

`experiments-js/SHARED-BRIEF.md` documents the current experimental practice:

- It runs scripts with `./dist/researchctl-jsverbs run <file.js>`.
- It confirms the runtime has no `fs`, `path`, `process`, or `crypto`.
- It requires all file output through `codesign.writeArtifacts`.
- It lists the `codesign.runSpec(...)` API and callback extension points.
- It states that sweeps and generated experiment families are part of the JS-first workflow.

The hard cutover should turn this convention into the single supported product path.

## Proposed architecture

### High-level architecture

```text
┌────────────────────────────────────────────────────────────────────┐
│ Research project graph                                              │
│                                                                    │
│ project.js / project.yaml                                           │
│ - goals, questions, hypotheses                                      │
│ - experiment nodes                                                  │
│ - config path points to experiments-js/.../*.js                     │
│ - no experiment execution during project loading                    │
└───────────────────────────┬────────────────────────────────────────┘
                            │ references
                            ▼
┌────────────────────────────────────────────────────────────────────┐
│ JavaScript experiment program                                       │
│                                                                    │
│ experiment.js                                                       │
│ - require("codesign")                                               │
│ - builds RunSpec objects                                            │
│ - registers jsDevice / policyCallback / metric callbacks            │
│ - runs one or many runs                                             │
│ - sweeps by ordinary loops                                          │
│ - writes YAML artifacts and provenance                              │
└───────────────────────────┬────────────────────────────────────────┘
                            │ calls
                            ▼
┌────────────────────────────────────────────────────────────────────┐
│ Go simulator kernel                                                 │
│                                                                    │
│ codesignspec.RunSpec                                                │
│ registry.Device / Policy / Metric / Workload                        │
│ simulator.Run                                                       │
│ event stream + metric results                                       │
└───────────────────────────┬────────────────────────────────────────┘
                            │ writes
                            ▼
┌────────────────────────────────────────────────────────────────────┐
│ YAML artifact bundle                                                │
│                                                                    │
│ run.yaml                                                            │
│ run_manifest.yaml                                                   │
│ program_manifest.yaml                                               │
│ events.yaml                                                         │
│ experiment_summary.yaml                                             │
└────────────────────────────────────────────────────────────────────┘
```

The simulator remains Go. The authoring layer becomes JavaScript. YAML becomes generated evidence.

### New command contract

Replace the old commands with one primary command:

```bash
researchctl experiment run experiments-js/ch10-pipelining/pipelined-overlap.js \
  --out /tmp/researchctl-js-first/ch10-pipelining/pipelined-overlap \
  --events
```

The command should execute the JavaScript file in a goja/xgoja runtime with `require("codesign")` available. It should not parse the file as YAML. It should not accept a `.yaml` file. If the path does not end in `.js`, fail with a clear error.

Suggested flags:

```text
--out DIR          Artifact output root passed into the experiment runtime
--events           Ask artifact writers to persist events.yaml
--project-id ID    Optional project id for manifests
--run-id ID        Optional seed/stable id override for one-run scripts
--strict           Fail if the script does not write a program manifest
```

The script should receive those values through a controlled host API, not through unrestricted `process.env` or `fs`.

### Runtime context API

Because the current goja runtime intentionally has no `process`, `fs`, `path`, or `crypto`, the CLI should provide a narrow context object through the `codesign` module:

```javascript
const codesign = require("codesign");
const ctx = codesign.context();

// ctx = {
//   entry: "experiments-js/ch10-pipelining/pipelined-overlap.js",
//   out: "/tmp/researchctl-js-first/ch10-pipelining/pipelined-overlap",
//   events: true,
//   projectId: "RESEARCHCTL-...",
//   runId: "optional-run-id"
// }
```

This avoids exposing a general process API while still letting scripts honor CLI options.

### JavaScript experiment template

```javascript
const codesign = require("codesign");
const { pipelinedDevice } = require("../lib/devices");
const { goodputMetric } = require("../lib/metrics");

const ctx = codesign.context();
const EXPERIMENT_ID = "EXP-PIPELINED-OVERLAP";

function buildRun(params) {
  return codesign.runSpec(params.name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.use(pipelinedDevice("pipe0", params.device)))
    .workload(w => w
      .fixed({ count: params.count, interarrivalNs: 0 })
      .stage("infer", params.stage))
    .policy("first_available")
    .metrics(m => m
      .latencyP95("latency_p95")
      .tasksByDevice("tasks_by_device")
      .callback("goodput", goodputMetric({ sloNs: params.sloNs })));
}

function runCase(caseId, params) {
  const run = buildRun(params);
  const validation = run.validate();
  if (validation.issues.length) {
    throw new Error("invalid run " + caseId + ": " + JSON.stringify(validation.issues, null, 2));
  }

  const result = run.run({ runId: `${EXPERIMENT_ID}-${caseId}` });
  const written = codesign.writeArtifacts(run, result, {
    out: ctx.out,
    events: ctx.events,
    projectId: ctx.projectId,
  });
  return { caseId, run, result, written };
}

function main() {
  const rows = [];
  for (const computeUnits of [500, 1000, 2000, 4000, 8000]) {
    rows.push(runCase(`cu-${computeUnits}`, {
      name: `pipelined overlap cu=${computeUnits}`,
      count: 50,
      sloNs: 10000,
      device: { speed: 20, bandwidthBytesPerNs: 8, setupNs: 0 },
      stage: { computeUnits, bytesIn: 1000, supportedDevices: ["pipe0"] },
    }));
  }

  const summary = {
    schemaVersion: 1,
    kind: "CodesignExperimentSummary",
    experimentId: EXPERIMENT_ID,
    cases: rows.map(r => ({ caseId: r.caseId, metrics: r.result.metrics })),
  };
  codesign.writeYamlArtifact("experiment_summary", summary, { out: ctx.out });
  console.log(codesign.toYaml(summary));
}

main();
```

This is the replacement for both YAML runs and YAML sweeps.

### Sweeps as plain JavaScript loops

The new rule is: a sweep is just a loop that builds and runs cases. Do not use a YAML `CodesignSweep` file. Do not rely on path mutation strings like `topology.devices.accel0.config.speed`.

Old mental model:

```yaml
kind: CodesignSweep
base: ...
axes:
  - name: speed
    path: topology.devices.accel0.config.speed
    values: [5, 10, 20]
```

New mental model:

```javascript
const speeds = [5, 10, 20];
const cases = [];

for (const speed of speeds) {
  const run = buildRun({ speed });
  const result = run.run({ runId: `EXP-SPEED-speed-${speed}` });
  cases.push({ speed, result });
}
```

This is clearer, more expressive, and callback-safe. It also avoids the need to maintain a path mutation DSL for every future `RunSpec` field.

### YAML artifact contract

All generated artifacts should be YAML unless there is a deliberate exception documented in the artifact writer. The target bundle is:

```text
<out>/experiments/<experiment-id>/
  program/
    entry.js
    program_manifest.yaml
  runs/
    <run-id>_<backend>/
      run.yaml
      run_manifest.yaml
      events.yaml           # only when events requested
  experiment_summary.yaml   # optional, script-produced
```

#### `run.yaml`

A normalized data projection of the `RunSpec` value. It is not intended to be hand-authored, but it is useful for review.

```yaml
schemaVersion: 1
kind: CodesignRun
name: pipelined overlap cu=2000
experimentId: EXP-PIPELINED-OVERLAP
backend: cpu-sim
topology:
  devices:
    - id: pipe0
      type: js_device
      config:
        speed: 20
        bandwidthBytesPerNs: 8
        setupNs: 0
        callbackId: pipe0
workload:
  type: fixed
  count: 50
  interarrivalNs: 0
  stages:
    - id: infer
      computeUnits: 2000
      bytesIn: 1000
      supportedDevices: [pipe0]
policy:
  id: first_available
  type: first_available
metrics:
  - id: latency_p95
    type: latency_p95
```

#### `run_manifest.yaml`

The manifest records what happened, not the source program.

```yaml
schemaVersion: 1
kind: CodesignRunManifest
runId: EXP-PIPELINED-OVERLAP-cu-2000
experimentId: EXP-PIPELINED-OVERLAP
projectId: RESEARCHCTL-009
backend: cpu-sim
workloadType: fixed
deviceTypes:
  pipe0: js_device
startedAt: "2026-07-01T00:00:00Z"
eventCount: 150
metrics:
  - id: latency_p95
    value: 6000
    unit: ns
configHash: sha256:...
artifacts:
  - type: run_spec
    path: experiments/EXP-PIPELINED-OVERLAP/runs/EXP-PIPELINED-OVERLAP-cu-2000_cpu-sim/run.yaml
  - type: program_manifest
    path: experiments/EXP-PIPELINED-OVERLAP/program/program_manifest.yaml
```

#### `program_manifest.yaml`

This is mandatory for callback experiments. It captures the source that `run.yaml` cannot represent.

```yaml
schemaVersion: 1
kind: CodesignProgramManifest
entry:
  path: experiments-js/ch10-pipelining/pipelined-overlap.js
  hash: sha256:...
localSources:
  - path: experiments-js/lib/devices.js
    hash: sha256:...
  - path: experiments-js/lib/metrics.js
    hash: sha256:...
xgojaHost:
  binary: researchctl
  command: experiment run
  selectedModules: [codesign]
callbacks:
  - kind: device
    id: pipe0
    source: experiments-js/lib/devices.js:pipelinedDevice
  - kind: metric
    id: goodput
    source: experiments-js/lib/metrics.js:goodputMetric
```

#### `events.yaml`

For consistency with the user requirement, event output should be YAML as well. The simplest implementation is a YAML sequence:

```yaml
- runId: EXP-PIPELINED-OVERLAP-cu-2000
  eventId: evt-001
  eventType: request_arrived
  tsNs: 0
  requestId: req-0
- runId: EXP-PIPELINED-OVERLAP-cu-2000
  eventId: evt-002
  eventType: task_completed
  tsNs: 6000
  requestId: req-0
  taskId: req-0.infer
  deviceId: pipe0
```

If event files become too large, a YAML document stream is acceptable as long as the file remains YAML:

```yaml
---
runId: ...
eventType: request_arrived
---
runId: ...
eventType: task_completed
```

Do not keep `events.jsonl` as a compatibility artifact in the hard cutover.

### YAML loading from JavaScript

The runtime currently has no `fs`, so JavaScript cannot load arbitrary YAML files directly. Add narrow Go-side helpers to the `codesign` module:

```typescript
export function loadYaml(path: string): unknown;
export function writeYamlArtifact(type: string, value: unknown, options?: { out?: string; path?: string }): ArtifactRef;
export function toYaml(value: unknown): string;
```

Suggested semantics:

- `loadYaml(path)` reads a YAML file from an allowed path. For initial implementation, allow paths under the repository root, the experiment script directory, or the configured artifact root. Do not expose general filesystem traversal during project graph loading.
- `writeYamlArtifact(type, value, options)` writes a script-owned YAML artifact under the output root and returns an artifact reference.
- `toYaml(value)` returns a string for summaries printed to stdout or copied into reports.

These helpers support the user's requirement that YAML artifacts remain loadable from JavaScript while preserving the narrow side-effect surface.

## What to keep, refactor, and remove

### Keep

- `pkg/codesign/spec.RunSpec`, `TopologySpec`, `WorkloadSpec`, `StageSpec`, `PolicySpec`, and `MetricSpec` as the internal simulator IR.
- `pkg/codesign/spec.ValidateRun`.
- `pkg/codesign/registry` interfaces and factories.
- `pkg/codesign/simulator` execution loop.
- Built-in devices, workloads, policies, and metrics.
- `pkg/gojamodules/codesign` builder API.
- `jsDevice`, `policyCallback`, and callback metrics.
- xgoja provider registration for `researchctl` and `codesign`.
- The safety boundary: project graph load is side-effect-free; experiment execution is explicit.

### Refactor

- `researchctl experiment run` should execute JavaScript instead of reading YAML.
- `artifacts.WriteRunArtifacts` should emit YAML manifests and YAML event files.
- The JS `writeArtifacts` API should write program provenance and YAML artifacts.
- The JS module should expose a controlled runtime context and YAML helpers.
- Documentation should describe `experiment.js` as the only authoring format.
- Tests should execute representative `.js` experiments rather than YAML run fixtures.

### Remove

- Public `experiment run <run-spec.yaml>` input path.
- Public `experiment run-sweep <sweep-spec.yaml>` input path.
- `experiment scaffold-run` YAML generator.
- User-facing `CodesignSweep` YAML documentation.
- Compatibility examples that teach hand-authored `run.yaml` as a starting point.
- JSON artifacts (`run_manifest.json`, summary JSON, `events.jsonl`) from the codesign artifact bundle.

## Decision records

### Decision: JavaScript is the only experiment authoring format

- **Context:** The system now supports callback devices, callback policies, callback metrics, reusable JS fragments, and generated experiment families. YAML cannot represent functions without embedding code strings.
- **Options considered:** Keep YAML primary; keep dual YAML and JS paths; embed JS strings in YAML; hard-cut to JS-only authoring.
- **Decision:** Hard-cut to JS-only authoring for codesign experiments.
- **Rationale:** A `.js` file is the natural representation of function-valued experiment logic. It avoids two centers of gravity and eliminates the callback provenance ambiguity of `js_device` in YAML.
- **Consequences:** Users must write experiments as JavaScript. `RunSpec` remains the internal IR. Generated YAML artifacts remain readable for review, but not canonical source.
- **Status:** proposed.

### Decision: Sweeps are JavaScript loops

- **Context:** The current Go sweep engine mutates paths in a `RunSpec` and executes with the built-in registry. It cannot run JS callbacks because those callbacks live in the goja runtime.
- **Options considered:** Fix `sweeps.Execute` to accept a callback-aware registry; keep YAML sweeps only for built-ins; replace sweeps with JS loops.
- **Decision:** Replace user-facing sweeps with plain JavaScript loops.
- **Rationale:** Loops are simpler, callback-safe, and more expressive than a path mutation DSL. They also reduce the API surface that interns must learn.
- **Consequences:** The old `CodesignSweep` type can be deleted or made internal test scaffolding. Comparison helpers can remain as JS-callable functions over arrays of run results.
- **Status:** proposed.

### Decision: YAML remains the artifact format

- **Context:** The user explicitly wants YAML instead of JSON for artifacts and notes that YAML artifacts can also be loaded from JavaScript.
- **Options considered:** JSON artifacts; mixed YAML run plus JSON manifest; YAML-only artifacts.
- **Decision:** Use YAML for generated artifacts: `run.yaml`, `run_manifest.yaml`, `program_manifest.yaml`, `events.yaml`, and summaries.
- **Rationale:** YAML is human-readable for review and matches the user's preference. The important change is not YAML removal; it is YAML demotion from authored executable input to generated evidence.
- **Consequences:** Artifact writer and tests must switch away from JSON manifests and JSONL event streams. Hashing should be based on canonical Go values, not raw YAML bytes, so formatting changes do not alter config identity.
- **Status:** proposed.

### Decision: Keep `RunSpec` as internal IR

- **Context:** The simulator, registry, devices, policies, and metrics already depend on typed Go structs. Removing them would create unnecessary churn.
- **Options considered:** Remove `RunSpec`; replace it with dynamic JS objects; keep it as typed IR.
- **Decision:** Keep `RunSpec` and related structs as the typed internal boundary.
- **Rationale:** The structs provide validation, type names, tests, and a stable simulator contract. The problem is user-authored YAML files, not the structs.
- **Consequences:** JavaScript builders still lower to `RunSpec`. Generated `run.yaml` is a projection of this IR. The package should stop presenting `ReadRun` as the public command input path.
- **Status:** proposed.

### Decision: Program provenance is mandatory for callback experiments

- **Context:** `run.yaml` can record `type: js_device` and `callbackId`, but not the callback function body.
- **Options considered:** Trust script paths; embed callback source into `run.yaml`; write a separate program manifest.
- **Decision:** Write a separate `program_manifest.yaml` with entry/helper hashes and callback source references.
- **Rationale:** The program manifest records exactly which JS source files defined the behavior without turning `run.yaml` into a code container.
- **Consequences:** The runner or artifact layer must know the entry file and local dependencies. Initial dependency discovery can be conservative and explicit; later work can parse `require(...)` calls.
- **Status:** proposed.

## Implementation guide for interns

### Phase 1: Add an in-process JavaScript experiment runner

Create a small runner package rather than shelling out to `dist/researchctl-jsverbs`.

Suggested package:

```text
pkg/codesign/experimentjs/
  runner.go
  context.go
  provenance.go
  yaml.go
```

Pseudocode:

```go
type RunOptions struct {
    EntryPath string
    OutDir string
    Events bool
    ProjectID string
    RunID string
    Strict bool
}

type RunResult struct {
    EntryPath string
    Summary any
    Artifacts []artifacts.ArtifactRef
}

func RunFile(ctx context.Context, opts RunOptions) (*RunResult, error) {
    if filepath.Ext(opts.EntryPath) != ".js" {
        return nil, fmt.Errorf("codesign experiments must be JavaScript files")
    }

    vm := goja.New()
    installRequireWithScriptDir(vm, filepath.Dir(opts.EntryPath))
    installCodesignModule(vm, Context{
        Entry: opts.EntryPath,
        Out: opts.OutDir,
        Events: opts.Events,
        ProjectID: opts.ProjectID,
        RunID: opts.RunID,
    })

    _, err := vm.RunProgram(compiledEntry)
    if err != nil {
        return nil, err
    }

    manifest, err := WriteProgramManifest(opts)
    if err != nil {
        return nil, err
    }
    if opts.Strict && manifest == nil {
        return nil, fmt.Errorf("program manifest was not written")
    }
    return collectRunResult(vm), nil
}
```

Use the existing xgoja provider and go-go-goja module registration model as the reference. The implementation can reuse module loaders already registered by `pkg/xgoja/providers/researchctl/researchctl.go`.

### Phase 2: Replace the CLI surface

Edit `cmd/researchctl/cmds/experiment.go`.

New command set:

```text
researchctl experiment run <experiment.js>
researchctl experiment import-manifest <project> <manifest.yaml> --dry-run
```

Remove:

```text
researchctl experiment run-sweep <sweep-spec.yaml>
researchctl experiment scaffold-run <project> <experiment-id>
```

New `run` pseudocode:

```go
func NewExperimentRunCommand() *cobra.Command {
    var outDir string
    var writeEvents bool
    var projectID string
    var runID string
    var strict bool

    cmd := &cobra.Command{
        Use: "run <experiment.js>",
        Short: "Run a JavaScript codesign experiment program",
        Args: cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            if filepath.Ext(args[0]) != ".js" {
                return fmt.Errorf("experiment run only accepts .js experiment programs")
            }
            result, err := experimentjs.RunFile(cmd.Context(), experimentjs.RunOptions{
                EntryPath: args[0],
                OutDir: outDir,
                Events: writeEvents,
                ProjectID: projectID,
                RunID: runID,
                Strict: strict,
            })
            if err != nil {
                return err
            }
            return writeOutput(cmd.OutOrStdout(), "yaml", result)
        },
    }
    return cmd
}
```

Do not keep a hidden branch that detects `.yaml` and runs the old path. The user explicitly requested a hard cutover.

### Phase 3: Convert artifacts to YAML-only

Refactor `pkg/codesign/artifacts/manifest.go`.

Current mixed artifact names:

```text
run.yaml
run_manifest.json
events.jsonl
```

Target names:

```text
run.yaml
run_manifest.yaml
events.yaml
program_manifest.yaml
experiment_summary.yaml
```

Suggested functions:

```go
func WriteRunYAML(path string, run *codesignspec.RunSpec) error
func WriteManifestYAML(path string, manifest RunManifest) error
func ReadManifestYAML(path string) (*RunManifest, error)
func WriteEventsYAML(path string, stream events.Stream) error
func WriteYAMLArtifact(path string, value any) error
```

Update `WriteRunArtifacts` so it appends artifact refs with YAML paths only.

Hashing note: keep `ConfigHash(runSpec)` as a canonical hash over the Go value. It can still internally use deterministic JSON marshaling or a canonical YAML encoder. That is not a user-facing JSON artifact. If using JSON internally feels confusing, rename it to `CanonicalConfigHash` and document that it is representation-independent.

### Phase 4: Add program provenance

The runner knows the entry file. It should write `program_manifest.yaml` once per experiment output root.

Minimum implementation:

1. Hash the entry file.
2. Hash explicitly declared local sources.
3. Record selected runtime modules.
4. Record callback ids registered during execution.

Add JS API for explicit source registration:

```javascript
codesign.registerSource("experiments-js/lib/devices.js");
codesign.registerCallbackSource("device", "pipe0", "experiments-js/lib/devices.js:pipelinedDevice");
```

This avoids needing a full JavaScript dependency parser on day one. Later, the runner can parse `require(...)` calls conservatively and auto-register local sources.

Go-side structure:

```go
type ProgramManifest struct {
    SchemaVersion int `yaml:"schemaVersion"`
    Kind string `yaml:"kind"`
    Entry SourceRef `yaml:"entry"`
    LocalSources []SourceRef `yaml:"localSources,omitempty"`
    Runtime RuntimeRef `yaml:"runtime"`
    Callbacks []CallbackRef `yaml:"callbacks,omitempty"`
}

type SourceRef struct {
    Path string `yaml:"path"`
    Hash string `yaml:"hash"`
}

type CallbackRef struct {
    Kind string `yaml:"kind"`
    ID string `yaml:"id"`
    Source string `yaml:"source"`
}
```

### Phase 5: Replace sweep docs and helpers

Remove user-facing docs for `CodesignSweep` YAML. Keep or rewrite comparison helpers.

A useful JS helper is not a sweep spec; it is an iterator utility:

```javascript
function runCases(cases, buildRun, options) {
  const rows = [];
  for (const c of cases) {
    const run = buildRun(c);
    const result = run.run({ runId: c.runId });
    const written = codesign.writeArtifacts(run, result, options);
    rows.push({ case: c, result, written });
  }
  return rows;
}
```

Place this under `experiments-js/lib/sweeps.js` or expose a small `codesign.runCases` helper. The helper should not introduce path mutation or YAML input.

### Phase 6: Update tests

Tests should prove the new contract:

1. `researchctl experiment run fixture.js` runs successfully.
2. Passing `fixture.yaml` fails with a clear error.
3. A fixture with `jsDevice` writes `run.yaml`, `run_manifest.yaml`, `program_manifest.yaml`, and optionally `events.yaml`.
4. `program_manifest.yaml` contains the entry script hash and registered callback ids.
5. A plain JS loop can run three cases and write three run directories plus one summary YAML.
6. Old `run-sweep` and `scaffold-run` commands are absent from help output.

Suggested fixture tree:

```text
testdata/codesign-js/
  simple-run.js
  callback-device-run.js
  loop-sweep.js
  lib/devices.js
```

### Phase 7: Update documentation

Update these docs:

- `cmd/researchctl/doc/codesign-experiments.md`
- `cmd/researchctl/doc/codesign-js-user-guide.md`
- `cmd/researchctl/doc/codesign-js-api-reference.md`
- `examples/xgoja/researchctl-jsverbs/README.md` or replace it with a `researchctl experiment run` guide
- `experiments-js/SHARED-BRIEF.md`

Remove docs that teach YAML experiment authoring. If a doc needs to explain `run.yaml`, state that it is generated evidence, not a hand-authored input.

## API reference after cutover

### CLI

```text
researchctl experiment run <experiment.js>
  --out <dir>
  --events
  --project-id <id>
  --run-id <id>
  --strict
```

### JavaScript `codesign` additions

```typescript
export interface RuntimeContext {
  entry: string;
  out: string;
  events: boolean;
  projectId?: string;
  runId?: string;
}

export function context(): RuntimeContext;
export function loadYaml(path: string): unknown;
export function toYaml(value: unknown): string;
export function writeYamlArtifact(type: string, value: unknown, options?: { out?: string; path?: string }): ArtifactRef;
export function registerSource(path: string): void;
export function registerCallbackSource(kind: "device" | "policy" | "metric", id: string, source: string): void;
```

### Existing JavaScript API to keep

```typescript
codesign.runSpec(name)
  .experiment(id)
  .backend("cpu-sim")
  .topology(t => t.bandwidthDevice(...) | t.jsDevice(...) | t.use(...))
  .workload(w => w.fixed(...) | w.poisson(...) | w.trace(...) | w.stage(...))
  .policy("first_available" | "min_finish_time" | ...)
  .policyCallback(id, fn)
  .metrics(m => m.latencyP95(...) | m.callback(...))
  .validate()
  .toSpec()
  .run({ runId });

codesign.writeArtifacts(run, result, { out, events, projectId });
codesign.compareMetric(rows, metricId, options);
codesign.reduceValues(values);
```

### API to remove or stop exporting

```typescript
codesign.sweepSpec(...);       // replace with loops
codesign.runSweep(...);        // replace with loops
codesign.expandSweep(...);     // replace with loops
```

If these remain internally for tests during a short branch, do not document them and remove before merge.

## Migration instructions for existing experiments

Existing JS experiments under `experiments-js/` are already close to the target. The migration is mainly wrapper and artifact cleanup.

For each experiment:

1. Replace hardcoded output roots with `const ctx = codesign.context();` and `ctx.out`.
2. Replace any `console.log(JSON.stringify(summary, null, 2))` with YAML output if the CLI expects YAML summaries.
3. Register helper sources used by callbacks:

   ```javascript
   codesign.registerSource("experiments-js/lib/devices.js");
   codesign.registerCallbackSource("device", "pipe0", "experiments-js/lib/devices.js:pipelinedDevice");
   ```

4. Keep `.run({ runId })` stable.
5. Keep deterministic seeds.
6. Use loops for multi-case experiments.
7. Validate each run before executing.
8. Write one `experiment_summary.yaml` per script.

## Risks and mitigations

### Risk: Program provenance is incomplete

If helper files are not registered, `program_manifest.yaml` will omit source that shaped callbacks. Mitigation: start with explicit `codesign.registerSource(...)` calls and make `--strict` fail if a callback is registered without a callback source.

### Risk: YAML event files become large

YAML is more verbose than JSONL. Mitigation: make `--events` opt-in as it is today, and support YAML document streams if sequence files become too expensive.

### Risk: Removing `run-sweep` surprises existing users

The user explicitly requested a hard cutover with no compatibility leftovers. Mitigation: update docs and examples in the same commit series, and provide JS loop templates.

### Risk: JS runtime context becomes too powerful

Do not expose general `fs`, `path`, `process`, or `crypto`. Expose narrow helpers: context, YAML read/write, source registration, and artifact writing. Project graph loading must not receive the side-effectful `codesign` module.

### Risk: Existing tests depend on YAML fixtures

Refactor tests to use Go structs for unit tests and JS fixtures for command-level tests. Generated YAML artifacts can still be golden-tested.

## Validation checklist

Before declaring the cutover complete:

- `researchctl experiment --help` shows no `run-sweep` or `scaffold-run`.
- `researchctl experiment run foo.yaml` fails.
- `researchctl experiment run simple-run.js` succeeds.
- `researchctl experiment run callback-device-run.js` succeeds.
- Callback-device artifacts include `program_manifest.yaml`.
- Artifacts are YAML only: no `run_manifest.json`, no `events.jsonl`, no summary JSON artifacts.
- Existing `experiments-js/ch*/` scripts run through the new CLI.
- Docs state that YAML artifacts are generated evidence, not authored inputs.
- `go test ./...` passes.

## References

- `cmd/researchctl/cmds/experiment.go` — old YAML-centered CLI commands to replace.
- `pkg/codesign/spec/types.go` — `RunSpec` IR and validation to keep.
- `pkg/codesign/artifacts/manifest.go` — artifact writer to convert to YAML-only manifests and events.
- `pkg/codesign/sweeps/sweeps.go` — old path-mutation sweep implementation to remove from user surface.
- `pkg/gojamodules/codesign/module.go` — JS module exports.
- `pkg/gojamodules/codesign/builders.go` — JS run builder and callback registration surface.
- `pkg/gojamodules/codesign/callbacks.go` — callback-aware registry implementation.
- `pkg/gojamodules/codesign/api.go` — callback-aware `codesign.run(...)` execution path.
- `pkg/xgoja/providers/researchctl/researchctl.go` — provider exposing `researchctl` and `codesign` modules.
- `experiments-js/SHARED-BRIEF.md` — current JS-first runtime constraints and authoring rules.
- `ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/design-doc/01-intern-guide-js-first-xgoja-codesign-experiment-authoring.md` — previous JS-first design that this ticket hardens into a no-compatibility cutover.
