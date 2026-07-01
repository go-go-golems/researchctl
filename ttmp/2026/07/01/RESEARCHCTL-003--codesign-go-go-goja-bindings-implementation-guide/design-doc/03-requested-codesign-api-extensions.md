---
Title: Requested codesign API extensions — experiment types, device families, and JS callbacks
Ticket: RESEARCHCTL-003
Status: active
Topics:
    - cpu-gpu-codesign
    - go-go-goja
    - javascript-bindings
    - implementation-guide
    - experiments
    - simulation
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: pkg/codesign/artifacts/manifest.go
      Note: RunManifest — the aggregate/sweep manifest extends this shape
    - Path: pkg/codesign/events/events.go
      Note: Event/Stream — comparison metrics and idle/occupancy metrics consume this
    - Path: pkg/codesign/registry/types.go
      Note: |-
        Device/Policy/Metric interfaces + factory registry — the extension point for device families and JS callbacks
        Device/Policy/Metric factory registry — extension point for D1-D5 and C1-C3
    - Path: pkg/codesign/simulator/simulator.go
      Note: The single-run dispatch loop; sweeps/multi-run orchestration wrap it
    - Path: pkg/codesign/spec/types.go
      Note: RunSpec/WorkloadSpec/StageSpec — workload pluggability and sweep targets live here
    - Path: pkg/gojamodules/researchctl/module.go
      Note: Existing goja module pattern to mirror for the codesign module
    - Path: ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/design-doc/02-composable-fluent-builder-api-examples.md
      Note: The fluent builder grammar this document extends
ExternalSources: []
Summary: |
    A requirements list of every codesign API change we want, to hand to the colleague implementing the go-go-goja bindings: (1) experiment types (workload arrival registry, parameter sweeps, comparison/reduction metrics, experiment lifecycle), (2) device families (occupancy, divergence, memory access, pipelining), (3) JS-callback devices/policies/metrics, and (4) artifact/aggregation layer. No tradeoff analysis; that is for the implementer.
LastUpdated: 2026-07-01T00:00:00Z
WhatFor: ""
WhenToUse: ""
---


# Requested codesign API extensions

> **Audience.** The colleague implementing the `codesign` go-go-goja module and
> the surrounding Go simulator primitives. This document states **what we want
> changed and added**, concretely. It deliberately does **not** prescribe
> tradeoffs, ordering, or implementation strategy — those are for the
> implementer to decide. Each item ends with "what 'done' looks like" so it is
> unambiguous whether the requirement is met.

This document extends `02-composable-fluent-builder-api-examples.md` (the
fluent builder grammar) with the additional capabilities our research needs.
The numbering (E = experiment-type capability, D = device family, C =
JS-callback capability, A = artifact capability) is stable so we can reference
items by ID.

## Context: what exists today (so the asks are precise)

- The simulator runs **one** `RunSpec` → **one** `RunResult` → **one**
  `RunManifest`. There is no sweep, no comparison, no aggregation across runs.
- `WorkloadSpec` is a single hardcoded shape: `type: fixed` with `count` and
  `interarrivalNs`. There is exactly one arrival pattern.
- Devices, policies, and metrics are **Go-compiled only**, registered through
  `registry.Register{Device,Policy,Metric}`. The simulator has no goja
  dependency.
- The research-graph `import-manifest` command is **dry-run only**; a run does
  not write a verdict back to the experiment's status.
- Built-in metrics (`latency_p95`, `tasks_by_device`, `request_count`) are all
  per-run; none compare runs or reduce a sweep.

---

# Part E — Experiment types

These are first-class experiment concepts that do not exist today. They are
the highest-leverage additions for research.

## E1. Pluggable workload / arrival-pattern registry

**Want.** Make `WorkloadSpec` pluggable the same way devices are pluggable.
Register workload generators by `type` (`fixed`, `poisson`, `bursty`, `trace`,
...) so researchers can model different request arrival behaviors without
editing the simulator.

A workload generator produces the stream of requests the simulator already
consumes — specifically the `(requestIndex, arrivalNS)` and the per-request
stage list. Concretely we want a registry mirroring the device registry:

```go
type WorkloadFactory func(spec codesignspec.WorkloadSpec) (Workload, error)
type Workload interface {
    // NextRequest returns the next request in arrival order, or io.EOF.
    NextRequest() (Request, error)
}
func (r *Registry) RegisterWorkload(kind string, f WorkloadFactory) error
```

Patterns we must be able to express:

- `fixed` (today's behavior): `count` requests, fixed `interarrivalNs`.
- `poisson`: `count` requests with exponentially-distributed interarrival
  times from a `meanInterarrivalNs` (and a fixed seed for determinism).
- `bursty`: batches of requests with idle gaps (a `burstSize` + `gapNs`).
- `trace`: replay a provided list/CSV of arrival timestamps for validating
  against measured traffic.
- `open-loop` / `closed-loop`: open-loop keeps submitting at the arrival rate
  regardless of backlog (measures true latency under load); closed-loop
  submits the next request only after a previous one completes (models a fixed
  number of in-flight clients). We want at least open-loop, because it is what
  chapter-16-style serving experiments need.

The `02-` doc already lists `.poisson(...)` as "future; can throw"; we want it
implemented, plus at least `bursty` and `trace`.

**What "done" looks like.** A run can specify `workload.type: poisson` (or
`bursty`/`trace`/`open-loop`) with its config, the simulator dispatches to the
registered generator, and the manifest records which workload `type` ran.
Sweeping arrival pattern is then possible.

## E2. Parameter sweeps as a first-class experiment type

**Want.** A `SweepSpec` (or `ExperimentFamily`) that declares a base `RunSpec`
plus one or more `vary` axes, which the CLI expands into a deterministic
matrix of runs and writes **one aggregate manifest** with one row per run
keyed by the swept values. This replaces shell loops that generate N YAML
files and lose the "these N runs are one experiment" relationship.

Conceptual shape (YAML or builder):

```yaml
kind: CodesignSweep
base: <a RunSpec or a path to one>
vary:
  - field: workload.stages[0].computeUnits
    values: [200, 500, 1000, 2000, 4000, 8000, 16000]
  - field: topology.devices[1].config.bandwidthBytesPerNs
    values: [4, 8, 16]
```

Each combination produces a child run with a derived run-id (deterministic
from the swept values). The sweep writes:

- one child `run_manifest.json` per combination (as today), **and**
- one **sweep manifest** aggregating all children: one row per combination
  with the swept values + that run's metrics + its `configHash`, plus the
  axes declaration for provenance.

We want to vary **any** scalar field reachable by a path
(`workload.count`, `topology.devices[id=gpu0].config.speed`,
`policy.config.threshold`, `workload.stages[id=infer].computeUnits`, etc.),
including cross-products of multiple axes.

**What "done" looks like.** `researchctl experiment sweep sweep.yaml --out
artifacts` runs the full matrix, writes per-run manifests plus one aggregate
sweep manifest, and the sweep is itself addressable as one experiment in the
research graph. A re-run with the same sweep spec is byte-identical.

## E3. Comparison and reduction metrics

**Want.** Metrics that operate over **a set of runs** (a sweep) or **across
two runs** (baseline vs treatment), not just a single event stream. The
built-in metrics today are all per-run; none can express the actual research
conclusions.

We want at least:

- `delta_vs_baseline`: given a baseline run id and a metric id, emit the
  signed delta and percent change for every other run in the set (e.g. "GDS
  run is −20% p95 vs staged run").
- `crossover_point`: given a sweep over a field and a threshold condition on a
  metric (e.g. `tasks_by_device[gpu] > tasks_by_device[cpu]`), emit the swept
  value at which the condition becomes true (the offload break-even).
- `regime` / `dominance`: given a bandwidth device's transferNs and computeNs
  (or the equivalent derived from events), emit `"memory-bound"` vs
  `"compute-bound"` per run and the ridge point in a sweep.
- `ratio`: ratio of one metric to another across runs (e.g. throughput gain).

These are reductions over the sweep manifest from E2, so they should consume
the aggregate manifest, not just an event stream.

**What "done" looks like.** A sweep manifest can carry derived
`comparison_metrics` whose values reference other runs in the same sweep, and
the CLI can print "ridge point at AI=2.7", "GDS: −20% latency", "GPU majority
at threshold=1000".

## E4. Experiment lifecycle: run → measured → verdict → status

**Want.** Close the loop between a codesign run and the research-graph
experiment so a run produces a **verdict** that can move an experiment's
`status` and record supporting evidence. Today `import-manifest` is dry-run
only and writes nothing back.

We want `experiment import-manifest` to (optionally, behind a flag) apply the
patch: create an `evidence` node from the run manifest, link it to the
experiment, and — when the experiment's `successCriteria` can be evaluated
against the run's metrics — set the experiment `status` toward `review`/`done`
and record the evaluated verdict (pass/fail + which metric decided it).

A success criterion should be expressible as a metric condition (e.g.
`latency_p95 < 100000` or `tasks_by_device[gpu] > tasks_by_device[cpu]`) so the
verdict is machine-evaluable, not free text.

**What "done" looks like.** Running an experiment end-to-end
(sweep → aggregate manifest → import) yields a graph where the experiment has
linked evidence and a status reflecting whether the measured metrics met the
stated criteria.

---

# Part D — Device families

These are new device types implementing `registry.Device` and registered in
`pkg/codesign/builtin`. Each is a cost-model addition; the dispatch loop is
unchanged. (These are Go-compiled devices, distinct from the JS-callback
devices in Part C.)

## D1. `multi_slot_device` (occupancy / latency hiding)

**Want.** A device with `slots: K` concurrent in-flight tasks, so a stalled
slot does not block other ready tasks. `Estimate` returns the earliest slot's
availability; `Run` occupies one slot until finish. Add an `occupancy` metric
(average busy slots / K over the run) and an `idle_fraction` metric. This
models the chapter-6/8 concept of latency hiding through occupancy.

## D2. `access_pattern_device` (coalesced vs strided/random memory access)

**Want.** A device (or a stage-level `accessPattern` field) where the effective
transferred bytes are inflated by a waste factor derived from the pattern:
`coalesced` → 1.0, `strided` with `stride` → ~stride, `random` → a higher
factor. `transfer = ceil(effectiveBytes / bandwidthBytesPerNs)`. This models
chapter-7 coalescing efficiency.

## D3. `divergence_device` (warp divergence)

**Want.** A device where `effectiveCompute = computeUnits * divergenceFactor`
for a `divergenceFactor ∈ [1, numBranches]`, modeling the chapter-8
serial-execution-of-branches penalty. A 50/50 if/else ≈ factor 2.0;
remediation (predication/partitioning) reduces the factor toward 1.0.

## D4. `pipelined_device` (ILP / dual-issue + transfer/compute overlap)

**Want.** A device with independent math and memory pipelines that issue in
parallel, so `duration = setupNs + max(mathCycles, memCycles)` instead of their
sum. This models chapter-8 ILP/dual-issue **and** — critically — closes the
biggest fidelity gap in the current model: it lets transfer overlap compute
(GDS prefetch, async copy), not merely dominate it. This is the
highest-leverage device family.

## D5. (Open) more device families as research requires

Leave room for additional families (register-file/spill device, bank-conflict
device, NUMA/peer-transfer device) under the same registry pattern without
simulator changes.

---

# Part C — JS-callback devices, policies, and metrics

**Want.** The ability to define a device's cost function, a policy's choice
function, and a metric's computation **in JavaScript**, passed as functions,
without writing or compiling Go. This lets a researcher sketch a novel cost
model in a notebook.

This is the item that fuses the goja runtime with the simulator (which today
has no goja dependency), so it has real runtime requirements the implementer
must solve (single-threaded goja runtime access from the Go simulator loop;
holding and re-invoking JS `goja.Value` callbacks; Go↔JS value conversion for
`Task`/`State`/`Estimate`/`Decision`/events; error/throw propagation; callback
lifecycle). We are explicitly **not** prescribing how those are solved.

Target JS shape (illustrative; exact names are the implementer's):

```javascript
const codesign = require("codesign");

// C1: JS-callback device — Estimate authored in JS
codesign.registerDevice("warp_divergence", {
  config: { speed: 50, setupNs: 500 },
  canRun: (task) => true,
  estimate: (task, state) => {
    const factor = task.config.divergenceFactor ?? 1;
    const effective = task.computeUnits * factor;
    return { durationNs: Math.ceil(effective / 50) + 500 };
  },
});

// C2: JS-callback policy — Choose authored in JS
codesign.registerPolicy("my_scheduler", {
  choose: (task, candidates, state) => {
    // return { chosenDeviceId, reason }
  },
});

// C3: JS-callback metric — Compute authored in JS
codesign.registerMetric("gpu_idle_fraction", {
  compute: (events) => {
    // events is the stream; return { value, unit }
  },
});
```

A run spec then references these by `type` (`type: warp_divergence`), exactly
like built-in types. The registration should be **per-runtime/session** (a JS
device registered in one notebook cell is visible to runs in that session) and
should **not** require rebuilding the Go binary.

**What "done" looks like.** A researcher can introduce a brand-new device,
policy, or metric purely in JS, run a spec that uses it, and get a manifest —
no Go file, no recompile. Built-in Go types and JS-callback types are usable
in the same run.

**Note on sequencing (not a tradeoff prescription).** We expect the Go device
families (Part D) to settle the cost formulas before the JS-callback layer
hosts arbitrary ones, but the implementer may sequence this however serves the
runtime design.

---

# Part A — Artifact and aggregation layer

## A1. Sweep manifest (paired with E2)

**Want.** A first-class aggregate artifact type for sweeps: one JSON document
with the axes, one row per combination (swept values + metrics +
`configHash`), and space for the comparison/reduction metrics from E3. Distinct
from a single `RunManifest` so tooling can tell a sweep result from a run
result.

## A2. Richer per-run provenance

**Want.** The run manifest should record, in addition to today's fields: the
device `type`s and workload `type` used (not just `backend`), the swept-values
when the run is part of a sweep, and a reference to its parent sweep id when
applicable. This makes any single run self-describing for later comparison.

## A3. Deterministic, content-addressed run identity

**Want.** A run's identity (beyond the user-supplied `runId`) should be
derivable from the normalized spec + swept values, so two identical
specifications always produce identical artifacts and the same metrics. The
existing `configHash` is the seed; we want it surfaced as the canonical
content address and used for caching/skip in sweeps.

---

# Summary checklist for the implementer

Each item is "wanted"; none has tradeoffs prescribed here.

- **E1** pluggable workload registry (`fixed`/`poisson`/`bursty`/`trace`/`open-loop`)
- **E2** `SweepSpec` + aggregate sweep manifest (multi-axis `vary`)
- **E3** comparison/reduction metrics (`delta_vs_baseline`, `crossover_point`,
  `regime`, `ratio`)
- **E4** experiment lifecycle: manifest import applies evidence + machine-evaluable verdict → status
- **D1** `multi_slot_device` + occupancy/idle metrics
- **D2** `access_pattern_device` (coalesced/strided/random)
- **D3** `divergence_device` (warp divergence factor)
- **D4** `pipelined_device` (ILP + transfer/compute overlap)
- **D5** room for further device families
- **C1** JS-callback device (`estimate` in JS)
- **C2** JS-callback policy (`choose` in JS)
- **C3** JS-callback metric (`compute` in JS); per-session registration, no recompile
- **A1** sweep manifest artifact type
- **A2** richer per-run provenance (device/workload types, swept values, parent sweep)
- **A3** content-addressed run identity from normalized spec + swept values

## Mapping back to research (which chapter experiments each unlocks)

This is included only so the implementer can see the payoff; it is not a
requirement on ordering.

| Want item | Unlocks |
|---|---|
| E1 (open-loop/poisson) | chapter-16 serving latency-under-load experiments |
| E2 + E3 + A1 | sweeps become one experiment: ridge points, offload break-evens, GDS deltas |
| E4 | research graph reflects measured verdicts, not just notes |
| D1 | chapter-6/8 occupancy and latency hiding |
| D2 | chapter-7 coalesced vs strided vs random |
| D3 | chapter-8 warp divergence penalty |
| D4 | chapter-8 ILP/dual-issue and chapter-5 GDS/async overlap (the fidelity gap) |
| C1/C2/C3 | sketching novel cost/choice/measure models without recompiling |

## Out of scope for this document

- Tradeoffs, implementation strategy, phasing, or ordering — those are the
  implementer's to decide.
- A live UI/dashboard — out of scope.
- Real-hardware measurement backends — out of scope (researchctl simulates).
- TypeScript declaration authoring details — the `02-` doc covers the
  declaration approach; this doc only adds the JS-callback surface.
