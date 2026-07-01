---
Title: 'Intern Guide: Running Codesign Experiments with the Implemented JavaScript and Go APIs'
Ticket: RESEARCHCTL-003
Status: active
Topics:
    - cpu-gpu-codesign
    - go-go-goja
    - javascript-bindings
    - implementation-guide
    - experiments
    - simulation
    - intern-guide
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: examples/jsverbs/codesign.js
      Note: Executable examples for every codesign JS API verb
    - Path: pkg/codesign/compare/compare.go
      Note: compareMetric — delta/ratio/improvement reduction over sweep cases
    - Path: pkg/codesign/devices/devices.go
      Note: |-
        The two built-in device cost formulas (simple_device, bandwidth_device) — the roofline primitive
        The two built-in cost formulas (roofline primitive) with their honest limits
    - Path: pkg/codesign/registry/types.go
      Note: Device/Policy/Metric/Workload interfaces and the factory registry — the extension point
    - Path: pkg/codesign/simulator/simulator.go
      Note: |-
        The single-run dispatch loop; the execution core that every experiment runs through
        The dispatch loop — execution core every experiment runs through
    - Path: pkg/codesign/sweeps/sweeps.go
      Note: |-
        SweepSpec matrix expansion and the aggregate SweepManifest writer
        Sweep expansion and aggregate SweepManifest
    - Path: pkg/codesign/workloads/workloads.go
      Note: The six implemented arrival-pattern generators (fixed/poisson/bursty/trace/open/closed)
    - Path: pkg/gojamodules/codesign/callbacks.go
      Note: |-
        The JavaScript callback bridge — js_device/js_policy/js_metric, the key enabler for novel cost formulas
        The JS callback bridge enabling novel cost formulas without recompiling
    - Path: pkg/gojamodules/codesign/module.go
      Note: The require("codesign") native module exports
    - Path: ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/12-verify-simulator-end-to-end.sh
      Note: Verifies the poisson end-to-end smoke test used to confirm manifest provenance
    - Path: ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/13-verify-roofline-ridge-sweep.sh
      Note: Verifies the worked-example roofline sweep and regime flip
    - Path: ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/14-assess-implemented-capabilities.sh
      Note: Encodes the source-grep capability audit behind the guide's capability matrix
    - Path: ttmp/2026/07/01/RESEARCHCTL-004--simulate-ai-systems-performance-engineering-chapters-5-8-with-the-codesign-backend/design-doc/01-intern-guide-simulating-chapters-5-8-with-researchctl-codesign.md
      Note: Experiment catalog for chapters 5-8
    - Path: ttmp/2026/07/01/RESEARCHCTL-005--playbook-extract-experiments-from-book-chapters-apply-to-chapters-9-12/design-doc/01-chapters-9-12-experiment-catalog.md
      Note: Experiment catalog for chapters 9-12
    - Path: ttmp/2026/07/01/RESEARCHCTL-005--playbook-extract-experiments-from-book-chapters-apply-to-chapters-9-12/design-doc/02-chapters-15-17-18-19-experiment-catalog.md
      Note: Experiment catalog for chapters 15/17/18/19
ExternalSources: []
Summary: |
    An onboarding guide for a new intern that explains every part of the codesign
    experiment system as it exists today: the simulator's execution model, the
    device cost formulas, the workload/policy/metric registries, the sweep and
    comparison layer, the JavaScript API (both the trusted project-graph module
    and the side-effectful experiment runtime module), the JavaScript callback
    bridge that lets novel cost formulas run without recompiling, and the
    artifact/provenance layer. It states honestly what is implemented versus
    what remains a stub, and it gives a sequenced first-pass plan for running
    the real experiments catalogued in RESEARCHCTL-004 and RESEARCHCTL-005.
LastUpdated: 2026-07-01T00:00:00Z
WhatFor: Onboarding a new intern to run real codesign experiments
WhenToUse: Read this first, before writing experiment specs or extending the simulator
---








# Intern Guide: Running Codesign Experiments with the Implemented JavaScript and Go APIs

## 0. Purpose and how to read this guide

This guide is written for an engineer joining the codesign experiment work who
needs to go from zero to running real experiments in one sitting. It assumes
familiarity with Go and JavaScript but no prior knowledge of this codebase.

The codesign system models CPU/GPU performance tradeoffs as a deterministic
discrete-event simulation. Every experiment reduces to four choices: a set of
devices, a workload of requests, a scheduling policy, and a set of metrics. The
simulator runs the choices and writes reproducible artifacts. This guide
explains each part, names the exact files, states the exact cost formulas, and
is explicit about which features are fully implemented and which are stubs.

The guide is organized so that each section builds on the previous one. Section
1 establishes the mental model. Sections 2 through 7 describe the Go runtime
layer by layer. Sections 8 and 9 describe the two JavaScript modules. Section 10
covers the sweep and comparison layer that turns single runs into parameter
studies. Section 11 is the most important practical section: it explains how to
express novel device cost formulas in JavaScript today, which is the bridge
between the planned device families and the experiments that need them. Section
12 describes artifacts and provenance. Section 13 synthesizes the experiment
catalogues into a sequenced first-pass plan. Section 14 is a worked example.
Sections 15 through 17 cover open work, environment setup, and a file map.

> **Reading order for a first day.** Read sections 1, 3, 5, 9, 11, 14. Then skim
> the experiment catalogue in section 13 and pick one runnable experiment. Run
> it end to end using the commands in section 17. Then return to the sections
> you skipped.

## 1. The mental model

A codesign experiment is a simulation of requests flowing through devices under
a scheduling policy. The simulator produces a deterministic event stream and
computes metrics over it. The model is intentionally abstract: there are no
real GPU drivers, no real memory allocators, and no floating-point noise. The
same specification always produces byte-identical artifacts.

The core data flow for one run is:

```
                    RunSpec (YAML or JS builder)
                    ┌────────────────────────────┐
                    │ topology:   devices[]      │
                    │ workload:   arrivals+stages│
                    │ policy:     choice fn      │
                    │ metrics:    computations[] │
                    └─────────────┬──────────────┘
                                  │ validate
                                  ▼
   ┌──────────────────────────────────────────────────────────┐
   │                     Simulator loop                       │
   │  for each request (in arrival order):                    │
   │    for each stage of the request:                        │
   │      build a Task from the stage                         │
   │      find compatible devices                             │
   │      policy.Choose(task, candidates, state) → decision   │
   │      device.Run(task, &state) → TaskResult               │
   │      emit task_started / task_completed events           │
   │    emit request_completed event                          │
   └──────────────────────────────┬───────────────────────────┘
                                  │ event stream
                                  ▼
                    ┌────────────────────────────┐
                    │  metrics.Compute(stream)   │
                    └─────────────┬──────────────┘
                                  ▼
                    RunResult { runId, events[], metrics[] }
                                  │
                                  ▼
                    artifacts: run.yaml, run_manifest.json, events.jsonl
```

Three properties define the model and must be kept in mind at all times.

**Determinism.** Identical input produces identical output. The pseudo-random
workloads (poisson) are seeded. The simulator has no hidden state between runs.
This is what makes runs reproducible and what makes a sweep's comparison
meaningful.

**Serial stages.** Within one request, stages execute strictly in order. The
finish time of stage *n* becomes the start time of stage *n+1*. The built-in
devices do not overlap work across stages. This is a deliberate simplification,
not an oversight, and section 11 explains how to model overlap when an
experiment requires it.

**Single-slot devices.** A built-in device tracks one `BusyUntilNS` timestamp
and runs one task at a time. The next task on the same device waits until the
device is free. Concurrency across devices is modelled (two devices run in
parallel); concurrency within a device is not, in the built-ins. Section 11
explains how to model multi-slot devices.

These three properties are the reason the system can faithfully express some
experiments (scheduling, placement, roofline sweeps, offload break-even) but
cannot express others (intra-device overlap, occupancy-based latency hiding)
without the JavaScript callback layer or new Go device types.

## 2. Repository layout

The codesign runtime lives under `pkg/codesign/` in the `researchctl` module.
The JavaScript bindings live under `pkg/gojamodules/`. The CLI commands live
under `cmd/researchctl/`. The key directories:

```
pkg/codesign/
  registry/types.go      Interfaces + factory registry (the extension point)
  spec/types.go          RunSpec/WorkloadSpec/StageSpec/DeviceSpec JSON types
  devices/devices.go     simple_device + bandwidth_device cost formulas
  devicefamilies/        Config presets (CPU/GPU/Blackwell/...) over the above
  workloads/workloads.go fixed/poisson/bursty/trace/open/closed generators
  policies/policies.go   first_available/min_finish_time/round_robin/prefer_accel
  metrics/metrics.go     request_count/latency_p95/tasks_by_device/task_time/util
  simulator/simulator.go The dispatch loop (Run)
  sweeps/sweeps.go       SweepSpec expansion + aggregate SweepManifest
  compare/compare.go     compareMetric delta/ratio/improvement
  events/events.go       Event type + Stream helpers
  artifacts/manifest.go  RunManifest + configHash + artifact writer

pkg/gojamodules/
  researchctl/           require("researchctl") — trusted project-graph builder
  codesign/              require("codesign") — experiment runtime + callbacks
    module.go            Module exports (runSpec, sweepSpec, run, ...)
    builders.go          Fluent RunSpecBuilder/TopologyBuilder/WorkloadBuilder
    callbacks.go         js_device/js_policy/js_metric bridge
    sweep.go             SweepSpecBuilder + sweep execution
    compare.go           compareMetric / reduceValues JS bindings
    convert.go           Go<->JS value conversion (JSON-shaped)

cmd/researchctl/doc/     User guides + API references (Glazed help pages)
examples/jsverbs/        Executable JS verbs exercising every API
```

Every experiment the intern writes will touch a subset of these. The single
most important file to read first is
`pkg/codesign/simulator/simulator.go` — it is short, it is the execution core,
and every other file exists to feed it or consume its output.

## 3. The execution core: the simulator loop

File: `pkg/codesign/simulator/simulator.go`, function `Interpreter.Run`.

The interpreter holds a `*registry.Registry` and a run-ID generator. `Run`
takes a validated `*codesignspec.RunSpec` and returns a `*RunResult`. The body
does the following, in order:

1. Validate the spec through `codesignspec.ValidateRun`. If validation fails,
   the run aborts before any device is created. This means malformed specs
   never produce misleading artifacts.
2. Instantiate every device in `spec.Topology.Devices` through
   `registry.CreateDevice`, building a `deviceByID` map and seeding an empty
   `DeviceState` per device.
3. Instantiate the policy through `registry.CreatePolicy`.
4. Instantiate the workload through `registry.CreateWorkload`.
5. Emit a `run_started` event carrying the workload type.
6. Loop over `workload.NextRequest()` until `io.EOF`. For each request:
   - Emit `request_submitted` at the request's arrival time.
   - Loop over the request's stages **in order**. For each stage:
     - Build a `registry.Task` from the stage. The simulator copies the
       stage's richer metadata (`accessPattern`, `stride`, `divergenceFactor`,
       `mathCycles`, `memoryBytes`) into `task.Config` so that devices and
       policies can read them. The built-in devices ignore these fields; the
       JavaScript callback devices and future device families read them.
     - Set `state.NowNS` to the current stage time (initially the request
       arrival time, then the previous stage's finish time).
     - Compute compatible devices via `compatibleDevices`.
     - Call `policy.Choose(task, candidates, state)` to get a `Decision`
       (chosen device ID + candidate scores + reason).
     - Call `device.Run(task, &state)` to get a `TaskResult` and update the
       device's `BusyUntilNS`.
     - Emit `task_started` (at the task's start time) and `task_completed`
       (at the task's finish time, carrying `durationNs`).
     - Advance the request's time cursor to the task's finish time.
   - Emit `request_completed` carrying `latencyNs`.
7. Emit `run_finished` at the maximum event timestamp.
8. Compute every metric in `spec.Metrics` over the event stream, in order.

Pseudocode of the inner loop:

```
state.NowNS = request.ArrivalNS
for stage in request.Stages:
    task = Task{RequestID, StageID, ComputeUnits, BytesIn, BytesOut,
                SupportedDevices, Config(stage metadata)}
    candidates = [d for d in devices if d.CanRun(task)]
    decision   = policy.Choose(task, candidates, state)
    device     = deviceByID[decision.ChosenDeviceID]
    result     = device.Run(task, &state)       # updates device.BusyUntilNS
    emit task_started(result.StartNS)
    emit task_completed(result.FinishNS, durationNs)
    state.NowNS = result.FinishNS               # serial stages
```

The critical invariant is that `device.Run` calls `device.Estimate`, which reads
`state.DeviceStates[id].BusyUntilNS` to compute the earliest start time. The
device never starts a task before it is free, and it sets `BusyUntilNS` to the
new finish time. This is the single-slot behavior: one task at a time per
device.

## 4. The device cost formulas (the roofline primitive)

File: `pkg/codesign/devices/devices.go`. Two device types are registered as
built-ins. Every "device family" preset (CPU, GPU, Blackwell, Apple M-Series,
disaggregated memory) is a configuration wrapper around one of these two; none
of them adds a new cost formula.

### 4.1 simple_device

A compute-only device. Configuration: `speed` (compute units per nanosecond,
default 1), `setupNs` (fixed per-task overhead, default 0), `lanes` (parsed,
**currently unused** in the cost formula, default 1).

```
duration = setupNs + ceil(computeUnits / speed)
start    = max(state.NowNS, device.BusyUntilNS)
finish   = start + duration
```

This device ignores bytes entirely. It models a pure compute path.

### 4.2 bandwidth_device

The roofline primitive. Configuration: `speed` (compute units per nanosecond),
`bandwidthBytesPerNs` (memory transfer rate), `setupNs`.

```
transfer = ceil((bytesIn + bytesOut) / bandwidthBytesPerNs)
compute  = ceil(computeUnits / speed)
duration = setupNs + transfer + compute
start    = max(state.NowNS, device.BusyUntilNS)
finish   = start + duration
```

The transfer term and the compute term are **summed**, not maxed. This is the
serial staging assumption stated as a formula: a task pays for moving its data
and then for computing on it, one after the other. Arithmetic intensity is
`computeUnits / (bytesIn + bytesOut)`; the task is memory-bound when
`transfer > compute` and compute-bound when `compute > transfer`. The ridge
point — where the two are equal — falls at arithmetic intensity equal to
`speed / bandwidthBytesPerNs`.

This single formula, swept over `computeUnits` against fixed `bytesIn`, is the
experiment that validates the simulator against the roofline model. It has been
validated: the regime label flips at the analytically predicted ridge.

### 4.3 The honest status of device families

The `devicefamilies` package (`pkg/codesign/devicefamilies/families.go`)
defines `CPU`, `GPU`, `AppleMSeries`, `NvidiaBlackwell`, and
`DisaggregatedMemory`. Each returns a `DeviceSpec` whose `Type` is either
`simple_device` or `bandwidth_device` with preset config defaults. For example,
`NvidiaBlackwell` produces a `bandwidth_device` with `speed: 80`,
`bandwidthBytesPerNs: 8192`, `setupNs: 800`. **No new cost formula is
introduced.** The family names and their config fields make specs readable and
preserve provenance (the manifest records device types and the `family` config
field); they do not change the arithmetic.

This matters for planning: the device families requested in the RESEARCHCTL-003
extension document (multi-slot occupancy, access-pattern waste, warp
divergence, pipelined overlap) are **not** implemented as Go device types.
Section 11 explains that they are expressible today through JavaScript callback
devices, and section 15 explains the path to promote them to Go.

## 5. Workloads: the arrival patterns

File: `pkg/codesign/workloads/workloads.go`. The workload registry is pluggable:
each `type` maps to a factory that produces a stream of `registry.Request`
values. Six types are registered.

| Type | Config keys | What it produces |
| --- | --- | --- |
| `fixed` | `count`, `interarrivalNs` | Evenly spaced arrivals. The deterministic baseline. |
| `poisson` | `count`, `meanInterarrivalNs`, `seed` | Exponentially distributed interarrival times from a seeded RNG. Deterministic for a fixed seed. |
| `bursty` | `bursts`, `burstSize`, `intraBurstInterarrivalNs`, `gapNs` | Groups of arrivals separated by quiet gaps. |
| `trace` | `arrivalsNs` (array) | Explicit arrival timestamps. For replaying measured traffic. |
| `open_loop` | `count`, `interarrivalNs` | Currently an alias for `fixed`. Models externally paced arrivals. |
| `closed_loop` | `clients`, `requestsPerClient`, `requests`, `thinkNs` | A fixed number of in-flight clients, each submitting after think time. |

All workloads are pre-materialized into a `requestList` whose `NextRequest`
returns the next request in arrival order. There is no live arrival process;
the entire request stream is fixed at construction. This preserves
determinism and lets the simulator loop over arrivals directly.

Each request carries its `Stages` (a copy of the spec's stage list). Every
request in one workload has the same stage list; variable work is modelled by
sweeping stage fields across separate runs, not by varying stages within one
workload. (This is a current limitation worth remembering: per-request variable
work, such as variable prompt lengths within one run, requires either multiple
runs or a future workload extension.)

**When to use each.** `fixed` for a clean baseline. `poisson` for tail-latency
and goodput studies under load (chapter 16-style serving). `bursty` for
spike-then-idle traffic. `trace` for validating against a measured arrival
trace. `open_loop` when you want to measure true latency under a fixed offered
load regardless of backlog. `closed_loop` when you want to model a fixed client
population.

## 6. Policies: the scheduling decisions

File: `pkg/codesign/policies/policies.go`. Four policies are registered.

| Policy | Behavior | Config |
| --- | --- | --- |
| `first_available` | Picks the first compatible device in topology order. | none |
| `min_finish_time` | Picks the compatible device with the earliest estimated finish time. Ties broken by device ID. | none |
| `round_robin` | Cycles through compatible devices, one task per device in turn. | none |
| `prefer_accel_unless_small` | Routes small tasks (below `threshold` compute units) to a CPU, large tasks to an accelerator. | `threshold` (default 1000) |

A policy receives the task, the list of compatible devices, and the current
state. It returns a `Decision` with the chosen device ID, a map of candidate
scores (used for provenance and for the `scheduler_decision` event), and a
reason string.

`min_finish_time` is the workhorse for offload and placement experiments
because it routes each task to whichever device will finish it soonest,
naturally producing the break-even behavior where small tasks stay on the CPU
and large tasks go to the GPU. `prefer_accel_unless_small` is a coarser
threshold-based version that does not recompute estimates per task.

For novel scheduling logic (for example, a length-aware router or an admission
controller), the JavaScript callback policy (section 11) lets you author the
choice function without recompiling.

## 7. Metrics: what the run measures

File: `pkg/codesign/metrics/metrics.go`. Five per-run metrics are registered.
Every metric is computed over the event stream after the run completes.

| Metric type | Unit | What it computes |
| --- | --- | --- |
| `request_count` | requests | Number of `request_completed` events. |
| `latency_p95` | ns | 95th percentile of request latency (finish − arrival). |
| `tasks_by_device` | tasks (map) | Count of `task_completed` events grouped by device ID. |
| `task_time_by_device` | ns (map) | Sum of task durations grouped by device ID. |
| `device_utilization` | ratio (map) | Per-device busy time divided by the run's makespan. |

Metric specs require an `id` (a short name you choose) in addition to a `type`.
The same metric type can appear multiple times under different ids, though in
practice each type appears once. The `id` is how the metric is referenced in
manifests and comparisons.

Two metrics deserve emphasis for serving experiments. `tasks_by_device` reveals
how work is distributed across devices (essential for offload break-even and
parallelism-strategy experiments). `device_utilization` reveals which device is
the bottleneck (the device whose utilization approaches 1.0 limits the system).

For metrics the built-ins do not provide (for example, a goodput metric that
counts requests meeting both a time-to-first-token and a time-per-output-token
target, or an idle-fraction metric), the JavaScript callback metric (section 11)
lets you author the computation over the event stream.

## 8. The two JavaScript modules and their security boundary

File: `pkg/gojamodules/researchctl/module.go` and
`pkg/gojamodules/codesign/module.go`.

The go-go-goja runtime exposes two native modules. They are deliberately
separated by a security boundary.

**`require("researchctl")` — the trusted project-graph builder.** This module
builds the research project graph: goals, questions, hypotheses, experiments,
evidence, decisions, reports, review rules. It is available while loading
project `.js` files because building a graph has no side effects beyond
producing a spec. It cannot run experiments or write files.

**`require("codesign")` — the experiment runtime.** This module builds and
executes `CodesignRun` and `CodesignSweep` specs, runs the simulator, writes
artifacts, and computes comparisons. Because `run`, `runSweep`, and
`writeArtifacts` execute simulations and may write files, this module is **not**
exposed while loading project files. It is available in explicit workbench
contexts: go-go-goja REPLs, jsverbs scripts, and CLI-backed experiment
workflows.

```
┌───────────────────────────────┐      ┌───────────────────────────────┐
│ require("researchctl")        │      │ require("codesign")           │
│  • build project graph        │      │  • build RunSpec / SweepSpec  │
│  • validate / toSpec          │      │  • run / runSweep             │
│  • NO execution, NO files     │      │  • writeArtifacts / manifest  │
│                               │      │  • compareMetric / configHash │
│  Exposed during project LOAD  │      │  • js_device/policy/metric    │
└───────────────────────────────┘      │  Exposed in EXPLICIT runtime  │
                                       │  (REPL / jsverbs / CLI work)  │
                                       └───────────────────────────────┘
```

This boundary is why the typical loop is: author the project graph in a `.js`
or `.yaml` file that references experiment configs by path, and run the
experiments from the CLI (`researchctl experiment run`) or from a separate
workbench script that requires `codesign`.

## 9. The codesign JavaScript API

File: `pkg/gojamodules/codesign/builders.go`, `module.go`. Reference docs:
`cmd/researchctl/doc/codesign-js-api-reference.md` and
`codesign-js-user-guide.md`. Executable examples: `examples/jsverbs/codesign.js`.

The module exports builder factories and service functions. All data crosses
the Go/JS boundary as lowerCamel JSON-shaped objects, so JavaScript code sees
`runId`, `eventType`, `startNs`, and `computeUnits`, not Go field names.

### 9.1 Module exports

| Export | Purpose |
| --- | --- |
| `runSpec(name)` | Start a fluent `RunSpecBuilder`. |
| `sweepSpec(name)` | Start a fluent `SweepSpecBuilder`. |
| `validateRun(input)` | Validate a builder or plain spec; returns issues, does not throw. |
| `toSpec(input)` | Convert a builder/plain input to a JSON-shaped `RunSpec`. |
| `run(input, options?)` | Execute one run with the built-in simulator. |
| `manifest(input, result, options?)` | Build a manifest without writing files. |
| `writeArtifacts(input, result, options?)` | Write run.yaml, manifest JSON, optional events JSONL. |
| `configHash(input)` | Content hash of the normalized run spec. |
| `summarize(result)` | Compact metric summary string. |
| `expandSweep(input)` | Expand sweep axes without running. |
| `runSweep(input, options?)` | Execute all sweep cases. |
| `compareMetric(result, metricId, options?)` | Compare one metric across sweep cases. |
| `reduceValues(values)` | count/min/max/mean over a number array. |

### 9.2 A run, built fluently

The fluent builder uses scoped callbacks so each part of the model has its own
vocabulary. Every method returns the builder, so calls chain.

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

### 9.3 TopologyBuilder methods

| Method | Underlying device type |
| --- | --- |
| `cpu(id, config?)` | `simple_device` (speed 1, lanes 1) |
| `accelerator(id, config?)` | `bandwidth_device` (GPU-like) |
| `bandwidthDevice(id, config)` | `bandwidth_device` |
| `gpu(id, config?)` | `bandwidth_device` (generic GPU preset) |
| `appleMSeries(id, config?)` | `bandwidth_device` (unified memory preset) |
| `nvidiaBlackwell(id, config?)` | `bandwidth_device` (Blackwell preset) |
| `disaggregatedMemory(id, config?)` | `bandwidth_device` (disaggregated preset) |
| `jsDevice(id, callback, config?)` | `js_device` (JavaScript-authored estimate) |
| `device(id, type, config?)` | Custom registered type |
| `use(fragment)` | Apply a reusable `(topology) => void` fragment |

### 9.4 WorkloadBuilder methods

`fixed`, `poisson`, `bursty`, `trace`, `openLoop`, `closedLoop`, `type` (custom
registered), `stage(id, config)`, `use(fragment)`.

Stage config fields:

| Field | Meaning |
| --- | --- |
| `computeUnits` | Abstract compute work consumed by device speed. |
| `bytesIn`, `bytesOut` | Transfer sizes used by bandwidth devices. |
| `supportedDevices` | Optional allow-list of device IDs. |
| `accessPattern`, `stride` | Memory-access metadata (coalesced/strided/random). |
| `divergenceFactor`, `branchCount` | Warp-divergence metadata. |
| `mathCycles`, `memoryBytes` | Split compute/memory descriptors. |
| `config` | Free-form stage-specific metadata. |

The last four groups (`accessPattern` through `memoryBytes`) are carried into
the task and are available to JavaScript callback devices and future Go device
families, but are **ignored by the built-in devices**. They are the hooks the
device-family experiments will read.

### 9.5 Reusable fragments

`.use(fn)` applies a `(builder) => void` function to any builder. Fragments let
you factor out a shared topology, workload, or metrics block so a family of
experiments stays in sync. This is how the experiment catalogues keep
repetitive specs readable.

## 10. Sweeps and comparison

Files: `pkg/codesign/sweeps/sweeps.go`, `pkg/codesign/compare/compare.go`,
`pkg/gojamodules/codesign/sweep.go`, `compare.go`.

A sweep expands a base `RunSpec` over one or more Cartesian axes, runs each
combination as an independent run, and aggregates the results into one
`SweepManifest`. This replaces shell loops that generate many YAML files and
lose the "these N runs are one experiment" relationship.

```javascript
const base = codesign.runSpec("offload sweep base")
  .experiment("EXP-SWEEP")
  .backend("cpu-sim")
  .topology(t => t.cpu("cpu0", { speed: 1 }).nvidiaBlackwell("gpu0", { speed: 20 }))
  .workload(w => w
    .fixed({ count: 10, interarrivalNs: 100 })
    .stage("infer", { computeUnits: 1000, bytesIn: 1024, supportedDevices: ["cpu0", "gpu0"] }))
  .policy("min_finish_time")
  .metrics(m => m.latencyP95().tasksByDevice().deviceUtilization());

const sweep = codesign.sweepSpec("offload-speed-sweep")
  .base(base)
  .axis("gpuSpeed", "topology.devices.gpu0.config.speed", [10, 20, 40])
  .axis("computeUnits", "workload.stages.infer.computeUnits", [500, 1000]);

const result = sweep.run({ out: "artifacts", events: false });
// result.cases.length === 6 (3 x 2)
```

### 10.1 Supported sweep paths

Sweep paths are an intentionally restricted set, not a generic object mutator.
Prefer named device and stage IDs over array indexes so sweeps stay stable when
topology or workload order changes.

| Path family | Example |
| --- | --- |
| Backend | `backend` |
| Workload fields | `workload.count`, `workload.interarrivalNs`, `workload.config.seed` |
| Stage fields by ID | `workload.stages.infer.computeUnits`, `workload.stages.infer.bytesIn` |
| Policy config | `policy.threshold` |
| Device config by ID | `topology.devices.accel0.config.speed` |

### 10.2 compareMetric

`compareMetric(result, metricId, { baselineCase, lowerIsBetter })` reads one
numeric metric across the sweep's cases and produces, per case: the metric
value, the delta from baseline, the ratio, and an improvement figure. It also
produces reductions (count/min/max/mean) over all metric values.

```
improvement = baselineValue / value      when lowerIsBetter (latency, duration)
improvement = value / baselineValue      when !lowerIsBetter (throughput, score)
```

This is enough to answer "how much better is the disaggregated configuration
than the colocated baseline" and "where does the GPU become the majority device".

### 10.3 Honest status of comparison metrics

The RESEARCHCTL-003 extension document requested four reduction metrics:
`delta_vs_baseline`, `crossover_point`, `regime`/dominance, and `ratio`. Of
these, **only the delta/ratio/improvement reduction is implemented** as a
built-in (`compareMetric`). There is no built-in `crossover_point` that emits
the swept value at which a condition becomes true, and no built-in `regime`
classifier that emits memory-bound vs compute-bound. These must be computed
from the comparison rows in script today. This is a known gap; promoting them
to built-ins is open work (section 15).

## 11. JavaScript callback devices, policies, and metrics

File: `pkg/gojamodules/codesign/callbacks.go`. This is the most practically
important section for starting real work, because it is the bridge to every
device-family experiment that the built-ins cannot express.

The callback layer registers three device/policy/metric types (`js_device`,
`js_policy`, `js_metric`) whose behavior is authored in JavaScript and held as
`goja.Callable` values on a per-runtime `moduleRuntime`. A spec references them
by id; the factory looks up the registered callable. Because the callables live
on the runtime, registration is per-session and requires no recompile.

The user guide's guidance is explicit and should be followed: callback devices
are for **workbench exploration before a concept deserves a Go implementation**.
Keep callbacks deterministic. Promote a callback to Go when it becomes part of
the product runtime, because Go implementations are easier to test, lint,
document, and reuse from the CLI.

### 11.1 js_device: authoring a cost formula in JavaScript

`jsDevice(id, callback, config?)` registers a device whose `Estimate` is a
JavaScript function. The callback signature is:

```typescript
(phase: "estimate", task, state, fallback) => {
  startNs: number;
  durationNs: number;
  finishNs: number;
  score?: number;
}
```

The `fallback` argument is the device's own fallback estimate computed from its
`config` (`speed`, `setupNs`) using the simple-device formula. If the callback
returns `null`, `undefined`, or an object without a `finishNs`, the fallback is
used. The bridge fills in `finishNs = startNs + durationNs` and
`score = finishNs` when they are missing. The device's `Run` updates
`BusyUntilNS` from the returned `finishNs`, exactly like a built-in device.

This is the mechanism that makes the requested device families runnable today.
Each family is a different `Estimate` function:

**Pipelined device (transfer/compute overlap).** The built-in sums transfer and
compute. The pipelined model takes their maximum, modelling overlap.

```javascript
.jsDevice("pipe0", (phase, task, state, fallback) => {
  const speed = 50, bw = 8, setup = 500;
  const transfer = Math.ceil((task.bytesIn + task.bytesOut) / bw);
  const compute  = Math.ceil(task.computeUnits / speed);
  const duration = setup + Math.max(transfer, compute);   // max, not sum
  const start    = fallback.startNs;
  return { startNs: start, durationNs: duration, finishNs: start + duration };
}, { speed: 50 })
```

**Access-pattern device (memory waste factor).** The built-in uses raw bytes.
The access-pattern model inflates bytes by a factor derived from the pattern,
read from `task.config.accessPattern`/`task.config.stride`.

```javascript
.jsDevice("mem0", (phase, task, state, fallback) => {
  const waste = task.config.accessPattern === "random" ? 4
              : task.config.accessPattern === "strided" ? Math.max(1, task.config.stride || 1)
              : 1;
  const effectiveBytes = (task.bytesIn + task.bytesOut) * waste;
  const transfer = Math.ceil(effectiveBytes / 8);
  const compute  = Math.ceil(task.computeUnits / 50);
  const start = fallback.startNs;
  const duration = transfer + compute;
  return { startNs: start, durationNs: duration, finishNs: start + duration };
}, { speed: 50 })
```

**Divergence device (warp divergence factor).** The built-in uses raw compute
units. The divergence model inflates compute by a factor read from
`task.config.divergenceFactor`.

```javascript
.jsDevice("div0", (phase, task, state, fallback) => {
  const factor = task.config.divergenceFactor || 1;
  const effective = task.computeUnits * factor;
  const duration = Math.ceil(effective / 50);
  const start = fallback.startNs;
  return { startNs: start, durationNs: duration, finishNs: start + duration };
}, { speed: 50 })
```

**Multi-slot device (occupancy / latency hiding).** The built-in tracks one
`BusyUntilNS`. The multi-slot model tracks several. The callback can keep slot
state in a closure (the callable is re-invoked per task within one run) or,
more robustly, read and write device state through the `state` object. The
simplest faithful approach in the callback is to maintain an array of
busy-until timestamps in the closure and assign each task to the earliest slot.

```javascript
(() => {
  const slots = [0, 0, 0, 0]; // 4-slot device
  return codesign.runSpec("occupancy")
    .topology(t => t.jsDevice("slot0", (phase, task, state, fallback) => {
      const earliest = slots.indexOf(Math.min(...slots));
      const start = Math.max(fallback.startNs, slots[earliest]);
      const duration = Math.ceil(task.computeUnits / 50);
      slots[earliest] = start + duration;
      return { startNs: start, durationNs: duration, finishNs: start + duration };
    }, { speed: 50 }))
    /* ... workload, policy, metrics ... */
    .run({ runId: "run-multislot" });
})()
```

> **Caveat on multi-slot closure state.** Closure state persists across tasks
> within a run but is not reset between runs of the same builder. For sweeps,
> build a fresh device per case (the sweep runner instantiates devices per run,
> but a closure shared across the builder's lifetime is not). The robust path
> for multi-slot is to promote it to a Go device that reads slot count from
> config and tracks slots in `DeviceState`. Treat the closure prototype as a
> fidelity sketch, not a production path.

### 11.2 js_policy: authoring a choice function

`policyCallback(id, callback)` registers a JavaScript policy. The callback
receives the task, the candidate device IDs, the state, and a scores map
(device id → finish-time estimate).

```javascript
.policyCallback("choose-fastest", (task, candidateDeviceIds, state, scores) => {
  return candidateDeviceIds.reduce((best, id) => scores[id] < scores[best] ? id : best);
})
```

Return a device ID string or `{ deviceId: "..." }`. This lets you prototype
length-aware routing, admission control, or class-based priority without Go.

### 11.3 js_metric: authoring a computation

`metrics.callback(id, fn, config?)` registers a JavaScript metric computed over
the event stream.

```javascript
.metrics(m => m.callback("goodput", events => {
  const completed = events.filter(e => e.eventType === "request_completed");
  const slo = 50000; // ns latency target
  const meeting = completed.filter(e => (e.metadata?.latencyNs ?? Infinity) <= slo).length;
  return { value: meeting, unit: "requests" };
}))
```

If the callback returns `{ value, unit }`, those are used; otherwise the raw
return value becomes the metric value. This is how you measure goodput,
idle fraction, or any quantity the built-ins do not provide.

## 12. Artifacts and provenance

File: `pkg/codesign/artifacts/manifest.go`. Every run can write a deterministic
artifact bundle. The layout is:

```
experiments/<experimentId>/runs/<runId>_<backend>/run.yaml
experiments/<experimentId>/runs/<runId>_<backend>/run_manifest.json
experiments/<experimentId>/runs/<runId>_<backend>/events.jsonl   (optional)
```

The `run_manifest.json` records: the run id, the workload type, the device
types, the metrics, the event count, a `configHash` (a content hash of the
normalized run spec), the started-at timestamp, optional project provenance,
and artifact references. For sweep children, the manifest also records
`parentSweepId` and `sweptValues`.

`configHash` is the canonical content address. Two runs with the same
normalized spec produce the same hash and the same metrics. This is what makes
runs reproducible and cacheable: a re-run with the same spec is byte-identical.

The sweep runner additionally writes one aggregate `SweepManifest` with the
axes declaration and one row per combination (swept values + metrics +
configHash), so the whole sweep is addressable as a single artifact.

## 13. The experiment program: a sequenced first-pass plan

This section synthesizes the experiment catalogues (RESEARCHCTL-004 for
chapters 5-8; RESEARCHCTL-005 for chapters 9-12 and 15/17/18/19) into a plan an
intern can execute. The plan is ordered by leverage and by how little new
machinery each step requires. Each step is runnable with what exists today.

### 13.1 Capability matrix (what is runnable now)

| Capability | Status |
| --- | --- |
| Two-device offload break-even (CPU + bandwidth GPU) | Fully runnable |
| Roofline arithmetic-intensity sweep | Fully runnable (validated) |
| Kernel fusion (fused vs unfused stages) | Fully runnable (validated) |
| Reduced precision / structured sparsity (halve bytes) | Fully runnable |
| Recomputation vs load (trade bytes for compute) | Fully runnable |
| Batching (amortize shared bytes) | Fully runnable |
| Disaggregated prefill/decode goodput | Fully runnable (validated) |
| Prefill/decode pool sizing | Fully runnable |
| Latency-first vs throughput-first batching | Fully runnable |
| Head-of-line blocking (FIFO vs SJF) | Runnable (SJF via js_policy) |
| Parallelism strategies (TP/PP/DP/EP topologies) | Fully runnable |
| Heterogeneous hardware (cost-normalized) | Fully runnable |
| Admission control / early rejection | Runnable (via js_policy) |
| Adaptive batching/parallelism | Runnable (via js_policy) |
| Intra-kernel pipelining (overlap) | Runnable via js_device (section 11) |
| Coalesced vs strided/random access | Runnable via js_device (section 11) |
| Warp divergence | Runnable via js_device (section 11) |
| Occupancy / latency hiding | Sketchable via js_device; promote to Go for fidelity |
| Experiment lifecycle verdict → status | Not implemented (import-manifest is plan-only) |
| crossover_point / regime built-in reductions | Not built-in (compute from compareMetric rows) |

### 13.2 Step 1 — Validate the roofline (half a day)

Goal: confirm the simulator faithfully expresses the roofline. Sweep
`computeUnits` against fixed `bytesIn` on one `bandwidth_device` and confirm
the regime flips at the analytically predicted ridge
(`speed / bandwidthBytesPerNs`). This has been done once; the intern should
reproduce it as the first end-to-end exercise to internalize the sweep +
compareMetric loop.

Deliverable: a sweep manifest and a short note stating the observed ridge vs
the predicted ridge.

### 13.2a — Kernel fusion and reduced precision (half a day)

Goal: exercise the "raise arithmetic intensity" family. Compare a fused single
stage against two unfused stages with an intermediate memory round-trip. Then
halve `bytesIn` to model reduced precision and confirm the latency gain is
largest in the memory-bound regime. These use only built-in devices and are
validated patterns.

### 13.3 Step 2 — The offload break-even (one day)

Goal: reproduce the canonical two-device tradeoff. Use `min_finish_time` with a
`simple_device` CPU and a `bandwidth_device` GPU that has a `setupNs`. Sweep
`computeUnits` and confirm the crossover where `tasks_by_device` shifts from
CPU-majority to GPU-majority. This exercises `tasks_by_device` and the
threshold behavior of offload.

### 13.4 Step 3 — Serving: disaggregated prefill/decode (one day)

Goal: reproduce the validated disaggregation result. Model the colocated
baseline as one `bandwidth_device` running a heavy prefill stage and a light
decode stage serially. Model the disaggregated variant as a fast-compute
prefill device and a high-bandwidth decode device with a small KV-transfer
stage between them. Use a `poisson` workload at an arrival rate that exceeds
the single-slot service rate. Compare `latency_p95` and goodput (via a
`js_metric`). Confirm the colocated backlog and the disaggregated relief.

This step is the highest-value serving experiment and exercises workloads,
multi-stage requests, multi-device topology, and a callback metric together.

### 13.5 Step 4 — Novel device families via js_device (two to three days)

Goal: prototype the device families that the built-ins cannot express, using
the patterns in section 11. For each, write a focused run that compares the
novel device against the built-in baseline and confirms the expected behavior:

- **Pipelined device**: confirm `duration = setup + max(transfer, compute)` is
  lower than the built-in sum, with the gap largest when transfer and compute
  are balanced. This closes the chapter-10/11 overlap gap.
- **Access-pattern device**: confirm throughput falls as the waste factor
  rises (coalesced < strided < random). This addresses chapter 7.
- **Divergence device**: confirm compute time scales with `divergenceFactor`,
  halving throughput at factor 2. This addresses chapter 8.

Keep the callback devices deterministic and self-contained. Record each as a
script under the relevant ticket's `scripts/` directory.

### 13.6 Step 5 — Promote the proven families to Go (ongoing)

For each device family whose callback prototype validates the expected
behavior, implement it as a Go device in `pkg/codesign/devices/` (or a new
package), register it in the built-in registry, and add tests. The Go device
reads its parameters from `DeviceSpec.Config` and the task metadata from
`task.Config` (the simulator already copies stage metadata there). The
dispatch loop does not change. This is the path from prototype to product.

The pipelined device should be promoted first because it unlocks the most
experiments (chapter-10/11 overlap and KV-transfer overlap) and because its
formula (`max` vs `sum`) is the largest fidelity gap in the current model.

## 14. Worked example: end to end

This example walks a complete experiment from hypothesis to artifact, using the
CLI (the most reproducible path for a first exercise). The intern should
reproduce it on the first day.

Hypothesis: a bandwidth device's task is memory-bound below the roofline ridge
and compute-bound above it; the ridge falls at arithmetic intensity
`speed / bandwidthBytesPerNs`.

Step 1 — write the base run spec (`roofline.yaml`):

```yaml
schemaVersion: 1
kind: CodesignRun
name: roofline ridge
experimentId: EXP-ROOFLINE
backend: cpu-sim
topology:
  devices:
    - id: gpu0
      type: bandwidth_device
      config: { speed: 20, bandwidthBytesPerNs: 8 }
workload:
  type: fixed
  count: 10
  interarrivalNs: 0
  stages:
    - { id: infer, computeUnits: 1000, bytesIn: 1000 }
policy: { type: first_available }
metrics:
  - { id: lat, type: latency_p95 }
```

Step 2 — write the sweep (`roofline-sweep.yaml`) varying arithmetic intensity
by varying `computeUnits` against fixed `bytesIn`. A sweep is its own kind
(`CodesignSweep`) and requires `schemaVersion`, `name`, `sweepId`, `base`, and
`axes`:

```yaml
schemaVersion: 1
kind: CodesignSweep
name: Roofline ridge sweep
sweepId: roofline-ridge
base:
  schemaVersion: 1
  kind: CodesignRun
  name: roofline ridge
  experimentId: EXP-ROOFLINE
  backend: cpu-sim
  topology:
    devices:
      - { id: gpu0, type: bandwidth_device, config: { speed: 20, bandwidthBytesPerNs: 8 } }
  workload:
    type: fixed
    count: 10
    interarrivalNs: 0
    stages:
      - { id: infer, computeUnits: 1000, bytesIn: 1000 }
  policy: { type: first_available }
  metrics:
    - { id: lat, type: latency_p95 }
axes:
  - name: computeUnits
    path: workload.stages.infer.computeUnits
    values: [200, 500, 1000, 2000, 4000]
```

Step 3 — run it (the sweep writes under `<out>/<sweepId>/`):

```bash
GOWORK=off go build -o /tmp/researchctl ./cmd/researchctl
/tmp/researchctl experiment run-sweep roofline-sweep.yaml --out artifacts --events
```

Step 4 — inspect the per-case manifests under
`artifacts/roofline-ridge/`. For each case, compute the arithmetic intensity
(`computeUnits / bytesIn`) and the regime
(`compute > transfer` → compute-bound). The ridge falls at intensity
`20 / 8 = 2.5`; with bytes fixed, the transfer term is constant (~125 ns) and
the compute term rises with `computeUnits`, so the flip lands between the
`computeUnits = 2000` (intensity 2.0, still memory-bound) and `4000`
(intensity 4.0, compute-bound) cases. Record the result as evidence linked to
`EXP-ROOFLINE`.

This loop — write spec, sweep, inspect manifest, classify, record evidence — is
the entire research method. Every experiment in the catalogues follows it.

## 15. Open work

These are the gaps an intern should be aware of and may be asked to close.

1. **Promote device families to Go.** The pipelined, access-pattern, and
   divergence devices currently exist only as JavaScript callback patterns.
   Implement them as registered Go devices so they are available from the CLI
   without a workbench runtime and are unit-testable. The pipelined device is
   the highest priority.

2. **Multi-slot device with proper state.** The closure-based multi-slot
   prototype in section 11 is a fidelity sketch. A faithful implementation
   tracks slot state in `DeviceState` (the `DeviceState` struct would need a
   slot array, or the device holds its own state keyed by run). Add an
   `occupancy` and `idle_fraction` metric.

3. **Comparison-reduction built-ins.** Implement `crossover_point` (emit the
   swept value where a condition becomes true) and `regime` (emit
   memory-bound vs compute-bound per case) as built-ins over the sweep
   manifest, and expose them through a `comparisonMetrics` builder. Today they
   are computed in script from `compareMetric` rows.

4. **Experiment lifecycle (E4).** `researchctl experiment import-manifest` is
   plan-only: it prints the evidence/status patches but does not apply them.
   Implement applied import that creates an evidence node from the run
   manifest, links it to the experiment, and — when the experiment's
   success criteria are machine-evaluable against the run's metrics — moves the
   experiment status toward review/done.

5. **Per-request variable work.** All requests in one workload share one stage
   list. Variable prompt lengths within a single run (needed for faithful
   head-of-line-blocking and adaptive-routing experiments) require a workload
   extension that varies stage fields per request.

## 16. Environment setup and commands

```bash
# Build the CLI (GOWORK=off because the workspace is a tooling workspace)
cd ~/workspaces/2026-06-30/benchmark-cpu-inference/researchctl
GOWORK=off go build -o /tmp/researchctl ./cmd/researchctl

# Run a single experiment
/tmp/researchctl experiment run spec.yaml --out artifacts --events --run-id run-001

# Run a sweep
/tmp/researchctl experiment run-sweep sweep.yaml --out artifacts --events

# Run the executable JS examples (requires the go-go-goja jsverbs host)
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs codesign run-canonical

# Run the test suite
GOWORK=off go test ./... -count=1

# Validate / apply / render the research graph
/tmp/researchctl validate research/project.yaml
/tmp/researchctl apply research/project.yaml --out research --dry-run
/tmp/researchctl render RPT-CODESIGN --project research/project.yaml
```

When metrics are missing from the manifest, the most common cause is a missing
`id` on a metric spec — every metric needs an `id` in addition to a `type`.

## 17. File map (quick reference)

| Concern | File |
| --- | --- |
| Execution core (dispatch loop) | `pkg/codesign/simulator/simulator.go` |
| Device cost formulas | `pkg/codesign/devices/devices.go` |
| Device-family presets | `pkg/codesign/devicefamilies/families.go` |
| Workload generators | `pkg/codesign/workloads/workloads.go` |
| Policies | `pkg/codesign/policies/policies.go` |
| Metrics | `pkg/codesign/metrics/metrics.go` |
| Interfaces + registry | `pkg/codesign/registry/types.go` |
| Spec types + validation | `pkg/codesign/spec/types.go` |
| Sweep expansion + manifest | `pkg/codesign/sweeps/sweeps.go` |
| Comparison reduction | `pkg/codesign/compare/compare.go` |
| Event type + stream | `pkg/codesign/events/events.go` |
| Run manifest + configHash | `pkg/codesign/artifacts/manifest.go` |
| codesign JS module exports | `pkg/gojamodules/codesign/module.go` |
| codesign JS fluent builders | `pkg/gojamodules/codesign/builders.go` |
| codesign JS callback bridge | `pkg/gojamodules/codesign/callbacks.go` |
| codesign JS sweep/compare | `pkg/gojamodules/codesign/sweep.go`, `compare.go` |
| researchctl JS module | `pkg/gojamodules/researchctl/module.go` |
| User guides | `cmd/researchctl/doc/codesign-js-user-guide.md`, `researchctl-js-user-guide.md` |
| API references | `cmd/researchctl/doc/codesign-js-api-reference.md`, `researchctl-js-api-reference.md` |
| Executable examples | `examples/jsverbs/codesign.js`, `research.js` |
| Experiment catalogue ch5-8 | `RESEARCHCTL-004/.../design-doc/01-...` |
| Experiment catalogue ch9-12 | `RESEARCHCTL-005/.../design-doc/01-...` |
| Experiment catalogue ch15/17/18/19 | `RESEARCHCTL-005/.../design-doc/02-...` |
| Requested API extensions | `RESEARCHCTL-003/.../design-doc/03-requested-codesign-api-extensions.md` |

## See also

- `codesign-js-user-guide`, `codesign-js-api-reference` (the workbench runtime)
- `researchctl-js-user-guide`, `researchctl-js-api-reference` (the project graph)
- `codesign-experiments` (the CLI experiment workflow)
- RESEARCHCTL-004 experiment catalogue (chapters 5-8)
- RESEARCHCTL-005 experiment catalogues (chapters 9-12 and 15/17/18/19)
- `03-requested-codesign-api-extensions.md` (the requirements list this guide implements against)
