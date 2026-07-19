---
Title: Intern Guide — Simulating AI Systems Performance Engineering (Ch 5-8) with the researchctl codesign backend
Ticket: RESEARCHCTL-004
Status: active
Topics:
    - cpu-gpu-codesign
    - experiments
    - implementation-guide
    - researchctl
    - simulation
    - roofline
    - occupancy
    - memory-access
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: cmd/researchctl/cmds/experiment.go:experiment run/scaffold-run/import-manifest commands
    - Path: pkg/codesign/devices/devices.go
      Note: bandwidth_device is the roofline primitive
    - Path: pkg/codesign/devices/devices.go:Builtin device types simple_device + bandwidth_device (roofline primitive)
    - Path: pkg/codesign/policies/policies.go:Builtin scheduling policies incl. prefer_accel_unless_small
    - Path: pkg/codesign/registry/types.go
      Note: Device interface is the extension point for E8-E11
    - Path: pkg/codesign/registry/types.go:Device/Policy/Metric interfaces + factory registry (extension point)
    - Path: pkg/codesign/simulator/simulator.go
      Note: serial stage loop; defines the fidelity boundary
    - Path: pkg/codesign/spec/types.go:RunSpec YAML schema (devices/workload.stages/policy/metrics)
    - Path: ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/design-doc/02-composable-fluent-builder-api-examples.md:Proposed JS fluent codesign API (extension target)
ExternalSources:
    - /home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/05-chapter-gpu-based-storage-i-o-optimizations.md:Source book chapter 5 (extracted markdown)
    - /home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/06-chapter-gpu-architecture-cuda-programming-and-maximizing-occupancy.md:Chapter 6 (roofline)
    - /home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/07-chapter-profiling-and-tuning-gpu-memory-access-patterns.md:Chapter 7 (memory access)
    - /home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/08-chapter-occupancy-tuning-warp-efficiency-and-instruction-level-paral.md:Chapter 8 (occupancy/divergence/ILP)
Summary: |
    An intern-ready analysis and design guide that maps the performance concepts of AI Systems Performance Engineering chapters 5-8 onto the researchctl codesign discrete-event simulator, catalogs concrete experiments (with a runnable roofline prototype), documents both the CLI and the JavaScript API, and specifies the device-type extensions needed for the concepts that the built-in primitives cannot yet express.
LastUpdated: 2026-07-01T00:00:00Z
WhatFor: ""
WhenToUse: ""
---




# Intern Guide — Simulating Chapters 5-8 with the researchctl codesign backend

> **Who this is for.** You are a new intern who can read Go and JavaScript but
> has never used `researchctl`, never studied its `codesign` simulator, and is
> not yet deeply familiar with GPU performance engineering. This guide takes
> you from "what is this tool" to "I can design and run an experiment that
> reproduces a concept from the book" in one reading. Read top to bottom; every
> section ends with the exact files you should open next.

## 1. Executive summary

`researchctl` is a Go command-line tool that manages research as a graph of
claims, hypotheses, experiments, and decisions. One of its backends, the
**codesign simulator**, runs deterministic discrete-event simulations of
CPU/GPU scheduling from a small YAML file. This guide maps four chapters of
*AI Systems Performance Engineering* (storage I/O, GPU architecture and
roofline, memory access patterns, occupancy and warp divergence) onto that
simulator, and catalogs the experiments you can run today plus the ones that
require small, well-scoped extensions.

The single most important idea: **the codesign simulator is a discrete-event
scheduler over devices that estimate task cost.** A device answers two
questions for each task — *how long does this take?* and *when can it start?*
A policy decides *which device runs the task*. Everything in the catalog is a
choice of device type, workload shape, and policy. The roofline model from
chapter 6, the offload decision from chapter 5, and the warp-divergence
penalty from chapter 8 are all expressible as variations on that loop.

The honest constraint: the built-in devices model compute and transfer costs
but they **cannot overlap transfer with compute**, and each device is
effectively single-slot. That is enough to show *which cost term dominates*
(the roofline, the offload break-even) but not the *speedup from overlapping*
work (GDS prefetch, instruction-level parallelism). Section 8 specifies the
device-type extensions that close those gaps.

## 2. What researchctl is (and is not)

researchctl is not a benchmark runner that measures wall-clock time on real
hardware. It is a **deterministic simulator** plus a **research-graph
manager**. You write a YAML file describing devices, a workload, a scheduling
policy, and which metrics to compute; researchctl simulates the system and
emits a JSON manifest of metrics plus an optional JSONL event trace. Because
the simulation is deterministic, the same YAML always produces the same
metrics — which is exactly what makes it useful for asking "does this concept
hold across a sweep of parameters?".

The research graph (`goals`, `questions`, `hypotheses`, `experiments`,
`evidence`, `decisions`) is how you record *why* an experiment exists and
*what it showed*. An experiment in the graph can be linked to one or more
codesign runs; the run manifest is imported back as evidence. This separation
matters: the simulator produces facts (metrics), the graph records meaning.

| Capability | In researchctl today | Not in scope |
|---|---|---|
| Discrete-event CPU/GPU scheduling | yes | real hardware measurement |
| Compute + transfer cost devices | yes (`simple_device`, `bandwidth_device`) | overlap of transfer with compute |
| Scheduling policies | yes (4 built-in) | learned/runtime-adaptive policies |
| Metrics | yes (`latency_p95`, `tasks_by_device`, `request_count`) | live Nsight-style counters |
| Research graph + reports | yes (YAML/JS + render) | a UI dashboard |
| JS fluent `codesign` builder | **proposed, not yet implemented** (only the `researchctl` project-graph module exists) | — |

## 3. The codesign simulation model (read this before anything else)

Everything you will model is built from four abstractions. Open
`pkg/codesign/registry/types.go` while you read this.

A **Task** is a unit of work: it has `ComputeUnits`, `BytesIn`, `BytesOut`,
and a list of `SupportedDevices`. A task is one stage of one request.

A **Device** is anything that can run a task. The device interface has two
methods that matter for modeling:

```go
type Device interface {
    CanRun(Task) bool
    Estimate(Task, State) Estimate   // when can it start, how long, when does it finish
    Run(Task, *State) (TaskResult, error)
}
```

`Estimate` returns `StartNS`, `DurationNS`, `FinishNS`. The duration formula
**is the model**. Changing the model means changing a device's `Estimate`.

A **Policy** decides which compatible device runs each task:

```go
type Policy interface {
    Choose(Task, []Device, State) (Decision, error)
}
```

A **Metric** computes a number from the event stream:

```go
type Metric interface {
    Compute(events.Stream) (MetricResult, error)
}
```

The simulator (`pkg/codesign/simulator/simulator.go`) is a single loop. For
each request, for each stage, it asks the policy to choose a device, asks the
device to run the task, advances time, and emits events. Pseudocode:

```go
for each request r in workload:
    for each stage s in workload.stages:
        task = Task{r, s, computeUnits, bytesIn, bytesOut, supportedDevices}
        candidates = devices that CanRun(task)
        decision   = policy.Choose(task, candidates, state)
        result     = device.Run(task, &state)        // updates device.BusyUntilNS
        emit task_started, task_completed
    emit request_completed with latencyNs = finish - start
for each metric: metric.Compute(eventStream)
```

Two structural facts follow from this loop and shape every experiment below:

1. **Stages within a request run serially.** A request's stage N must finish
   before stage N+1 starts. There is no inter-stage overlap in the built-in
   simulator. This is why transfer-vs-compute *dominance* is expressible but
   transfer/compute *overlap* is not.
2. **Devices are single-slot.** Each device tracks one `BusyUntilNS`. A second
   task on the same device waits until the first finishes (it queues via the
   `start = max(now, BusyUntilNS)` logic in `Estimate`). The `lanes` field on
   `simple_device` exists but does not create true parallel slots today.

These are not bugs; they are the boundary of the current model. Section 8
shows where to extend it.

```mermaid
flowchart TD
  REQ["request r"] --> ST1["stage: transfer? (optional)"]
  ST1 --> ST2["stage: compute/infer"]
  ST2 --> DONE["request_completed latencyNs"]
  POL["Policy.Choose"] -.which device.-> ST1
  POL -.which device.-> ST2
  DEV["Device.Estimate<br/>duration = setup + transfer + compute"] -.updates.-> STATE["state.BusyUntilNS"]
  DONE --> MET["Metric.Compute over eventStream"]
```

## 4. The device vocabulary (your modeling primitives)

The built-in devices are defined in `pkg/codesign/devices/devices.go`.

### 4.1 `simple_device` — pure compute

```yaml
- id: cpu0
  type: simple_device
  config:
    speed: 1        # computeUnits processed per ns
    setupNs: 0      # fixed per-task overhead (launch latency)
    lanes: 1        # declared but currently single-slot
```

Duration formula: `duration = setupNs + ceil(computeUnits / speed)`.

This device has no notion of bytes. It models a compute-only processor or a
GPU stage where memory cost is irrelevant. Use it for the "what is the pure
compute cost?" baseline.

### 4.2 `bandwidth_device` — compute + memory (the roofline primitive)

```yaml
- id: gpu0
  type: bandwidth_device
  config:
    speed: 20                  # computeUnitsPerNs
    bandwidthBytesPerNs: 8     # memory bytes moved per ns
    setupNs: 1000              # per-task launch overhead
```

Duration formula:

```
transfer = ceil((bytesIn + bytesOut) / bandwidthBytesPerNs)
compute  = ceil(computeUnits / computeUnitsPerNs)
duration = setupNs + transfer + compute          # serial, NOT overlapped
```

This is the single most important device for chapters 5-8. By separating the
transfer rate from the compute rate, it lets you express **arithmetic
intensity** (`computeUnits / (bytesIn + bytesOut)`), which is the x-axis of
the roofline model in chapter 6. As you sweep arithmetic intensity, the task
transitions from transfer-dominated (memory-bound) to compute-dominated
(compute-bound) — exactly the roofline ridge.

### 4.3 The policies (scheduling decisions)

Defined in `pkg/codesign/policies/policies.go`.

| Policy | Decision rule | Models |
|---|---|---|
| `first_available` | first compatible device | naive placement baseline |
| `min_finish_time` | device with earliest estimated finish | greedy offload (chapter 5 break-even) |
| `round_robin` | rotate through candidates | load spreading |
| `prefer_accel_unless_small` | CPU if `computeUnits < threshold`, else accelerator | size-based offload (chapter 5 / 15) |

`prefer_accel_unless_small` with a `threshold` is the chapter-5 offload
decision in one line: small work stays on the CPU; large work goes to the GPU.
Sweeping `threshold` shows where the break-even lies.

### 4.4 The metrics

Defined in `pkg/codesign/metrics/metrics.go`: `request_count`,
`latency_p95` (p95 of per-request latencyNs), `tasks_by_device` (count of
completed tasks grouped by device — the offload split). You will mostly use
`latency_p95` and `tasks_by_device`.

## 5. The researchctl setup — CLI and JavaScript API

### 5.1 CLI (the path you use today)

Build and run (use `GOWORK=off` inside this workspace, per the README, because
the parent `go.work` can lag the module Go version):

```bash
cd ~/workspaces/2026-06-30/benchmark-cpu-inference/researchctl
GOWORK=off go build -o /tmp/researchctl ./cmd/researchctl
```

The experiment commands (`cmd/researchctl/cmds/experiment.go`):

```bash
# Write a starter CodesignRun YAML from a research project's experiment
researchctl experiment scaffold-run project.yaml EXP-001 --out .

# Run a CodesignRun; writes run.yaml + run_manifest.json (+ events.jsonl)
researchctl experiment run run.yaml --out artifacts --events --run-id run-001

# Bridge a run manifest back into the research graph as reviewable evidence
researchctl experiment import-manifest project.yaml run_manifest.json --dry-run
```

A run writes three artifacts under
`<out>/experiments/<EXP>/runs/<runId>_<backend>/`:

- `run.yaml` — the normalized, copied run spec (the provenance of the run),
- `run_manifest.json` — metrics, event count, artifact list, `configHash`,
- `events.jsonl` — the full `request_submitted` / `scheduler_decision` /
  `task_started` / `task_completed` / `request_completed` trace.

### 5.2 JavaScript API (the `researchctl` module, today)

Project graphs can be authored in JavaScript via go-go-goja. Only the
**researchctl** project-graph module is implemented today
(`pkg/gojamodules/researchctl/module.go`); the **codesign** fluent module is
proposed but not yet built. The JS grammar builds a graph with a fluent
builder:

```javascript
const research = require("researchctl");
module.exports = research.project("Offload study")
  .hypothesis("Accelerator wins above a compute threshold", h =>
    h.id("H-001").status("open").priority("P0").testedBy("EXP-001"))
  .experiment("Break-even sweep", e =>
    e.id("EXP-001").status("planned").tests("H-001")
      .metric("latency_p95", { unit: "ns" })
      .success("Report the threshold where the GPU takes a majority of tasks."));
```

> **File to open next:** `pkg/gojamodules/researchctl/module.go` and
> `examples/projects/simulation_sprint.js`.

### 5.3 JavaScript API (the proposed `codesign` module — your extension target)

The design doc
`ttmp/.../RESEARCHCTL-003.../design-doc/02-composable-fluent-builder-api-examples.md`
specifies a fluent `codesign` module that does not yet exist. It is the natural
target for making sweeps ergonomic. Its shape:

```javascript
const codesign = require("codesign");              // NOT YET IMPLEMENTED

const twoDeviceTopology = t => t
  .cpu("cpu0", { speed: 1 })
  .accelerator("gpu0", { speed: 20, setupNs: 1000, bandwidthBytesPerNs: 8 });

const run = codesign.runSpec("roofline sweep")
  .experiment("EXP-ROOFLINE")
  .backend("cpu-sim")
  .topology(twoDeviceTopology)
  .workload(w => w.fixed({ count: 64, interarrivalNs: 50 })
    .stage("infer", { computeUnits: 8000, bytesIn: 1024, bytesOut: 128,
                      supportedDevices: ["gpu0"] }))
  .policy("min_finish_time")
  .metrics(m => m.latencyP95().tasksByDevice());

const result = codesign.run(run, { runId: "r1" });
```

The key property: fragments are ordinary JS functions, and **sweeps are
ordinary JS loops** (`.map` over a parameter list). Today you get the same
power via shell sweeps over YAML (see `scripts/02-roofline-sweep.sh`); the JS
module makes it one file instead of a shell loop.

## 6. The experiment catalog

Each experiment states the **chapter concept**, the **hypothesis** the run
would test, the **primitives used**, a **runnable?** verdict (today vs needs
extension), and the **researchctl setup**.

| ID | Chapter concept | Primitives | Runnable today? |
|---|---|---|---|
| E1 | Roofline / arithmetic intensity (ch6) | `bandwidth_device`, sweep computeUnits vs bytes | ✅ yes |
| E2 | Offload break-even threshold (ch5/15) | `prefer_accel_unless_small`, sweep threshold | ✅ yes |
| E3 | Storage pipeline feeding a GPU + starvation (ch5) | transfer stage → compute stage, two devices | ✅ yes |
| E4 | GDS: removing the host-memory bounce (ch5) | compare 2-stage (transfer+compute) vs 1-stage | ✅ yes |
| E5 | Compression trade-off: fewer bytes, more compute (ch5) | bandwidth_device with reduced bytes + extra computeUnits | ✅ yes |
| E6 | Policy comparison: greedy vs size-based offload (ch5) | same topology/workload, vary policy | ✅ yes |
| E7 | Aggregate bandwidth via striping (ch5) | multiple storage devices, min_finish_time | ✅ yes |
| E8 | Latency hiding via occupancy (ch6/8) | multi-slot device | ⚠️ needs extension (multi-slot device) |
| E9 | Coalesced vs strided/random access (ch7) | access-pattern device | ⚠️ needs extension (access-pattern device) |
| E10 | Warp divergence penalty (ch8) | divergence device | ⚠️ needs extension (divergence device) |
| E11 | Instruction-level parallelism / dual-issue (ch8) | two-pipeline device | ⚠️ needs extension (pipelined device) |

### E1 — Roofline / arithmetic intensity (chapter 6) ✅

**Concept.** A kernel's arithmetic intensity (AI = FLOPs per byte) determines
whether it is memory-bound or compute-bound. The ridge point is where the
memory-bandwidth ceiling meets the compute ceiling.

**Hypothesis.** For a `bandwidth_device`, there is a computeUnits value at
which `transferNs == computeNs`; below it the task is transfer-dominated,
above it compute-dominated.

**Primitives.** One `bandwidth_device`; one stage; sweep `computeUnits` and
`bytesIn`.

**Setup.** `scripts/01-roofline-arithmetic-intensity.yaml` (runnable now) +
`scripts/02-roofline-sweep.sh` (sweep + regime label). **Validated:** the
sweep reproduces the regime flip at the ridge point (transferNs == computeNs).

**Pseudocode of the analytic check** (the device formula, restated):

```
transfer = ceil((bytesIn + bytesOut) / bandwidthBytesPerNs)
compute  = ceil(computeUnits / computeUnitsPerNs)
if transfer > compute: regime = "memory-bound"
else:                  regime = "compute-bound"
# ridge: computeUnits / (bytesIn+bytesOut) == computeUnitsPerNs / bandwidthBytesPerNs
```

### E2 — Offload break-even threshold (chapter 5 / 15) ✅

**Concept.** Below some problem size, the GPU's launch overhead and transfer
cost make the CPU faster; above it, the GPU's higher compute rate wins.

**Hypothesis.** `prefer_accel_unless_small` with threshold T routes small
tasks to the CPU; `tasks_by_device` flips from CPU-majority to GPU-majority as
workload computeUnits crosses T, and p95 latency is minimized near the true
break-even T.

**Primitives.** `cpu0` (simple_device) + `gpu0` (bandwidth_device with
setupNs); policy `prefer_accel_unless_small`; sweep both `computeUnits` and
`threshold`.

**Setup.** Same as the existing `examples/codesign/runs/offload-breakeven.yaml`
but parameterize `threshold` and `computeUnits`. Compare `tasks_by_device`
and `latency_p95` across thresholds to find the best T for each workload size.

### E3 — Storage pipeline feeding a GPU and starvation (chapter 5) ✅

**Concept.** If the storage/data-loading path cannot supply data fast enough,
the GPU starves (sits idle). "GPUs spending 30% of time waiting for data"
becomes a measured idle fraction.

**Hypothesis.** When the storage device's bandwidth is below the GPU's demand
rate, request latency is dominated by the transfer stage and the GPU's
effective throughput (completed tasks per ns) plateaus.

**Primitives.** A request has two serial stages: `load` (bandwidth_device
"storage", low bandwidth) then `infer` (bandwidth_device "gpu", high compute).
Vary `storage.bandwidthBytesPerNs`. Derive GPU idle time from the event trace
(gap between consecutive `task_completed` on the gpu device).

**Setup.** Two-stage workload; supportedDevices pin `load` to storage and
`infer` to gpu. Measure `latency_p95` as storage bandwidth scales.

### E4 — GDS: removing the host-memory bounce (chapter 5) ✅

**Concept.** Without GDS, storage→GPU goes storage→host→GPU (an extra hop);
with GDS, storage→GPU directly (one hop, ~20% throughput gain in the book's
`gdsio` example).

**Hypothesis.** Modeling the "without GDS" path as an extra transfer stage
through a `host` bandwidth_device adds latency proportional to the bounced
bytes; removing that stage (the "with GDS" run) yields lower p95 latency and
lower total transferred bytes.

**Primitives.** Compare two runs: (a) stages `storage→host→gpu` vs (b) stages
`storage→gpu`. Keep compute identical. The difference in `latency_p95` is the
simulated GDS uplift.

### E5 — Compression trade-off (chapter 5) ✅

**Concept.** Storing data compressed reduces bytes transferred (good for a
memory-bound path) at the cost of extra decompression compute. It pays off
only when the path is memory-bound.

**Hypothesis.** On a memory-bound `bandwidth_device`, halving `bytesIn` while
adding decompression `computeUnits` lowers `latency_p95`; on a compute-bound
device (very high AI), the same change raises latency.

**Primitives.** Two runs per point: compressed (low bytes, +decompress CU) vs
uncompressed. Sweep base AI to show the trade-off crossing.

### E6 — Policy comparison (chapter 5) ✅

**Concept.** Different scheduling policies produce different offload splits
and latency under the same hardware.

**Hypothesis.** `min_finish_time` achieves the lowest p95; `round_robin`
spreads load but can route large tasks to the CPU; `first_available` is a
weak baseline.

**Primitives.** Identical topology + workload; vary `policy.type`. Compare
`tasks_by_device` and `latency_p95`. (See Example 5 in the proposed JS module
doc — this is the canonical policy-sweep shape.)

### E7 — Aggregate bandwidth via striping (chapter 5) ✅

**Concept.** Striping a file across N OSTs/SSDs multiplies aggregate read
bandwidth (the book's "4 OSTs × 500 MB/s = 2 GB/s" example).

**Hypothesis.** Adding N parallel `bandwidth_device` storage devices and a
`min_finish_time` policy scales aggregate completed tasks per ns roughly
linearly until the GPU compute stage becomes the bottleneck.

**Primitives.** 1, 2, 4 storage devices feeding one gpu; measure
`request_count` over fixed wall-time (the run's max timestamp).

### E8 — Occupancy and latency hiding (chapters 6, 8) ⚠️ needs extension

**Concept.** High occupancy (many warps resident) lets the GPU hide memory
latency by switching to a ready warp while another stalls.

**Why not today.** Devices are single-slot (one `BusyUntilNS`). True latency
hiding requires a device with **K concurrent slots**, each able to hold one
in-flight task, so a stalled slot does not block other ready tasks. See §8.1.

**Proposed primitive.** A `multi_slot_device` with `slots: K`; `Estimate`
returns the earliest slot's availability; the metric "achieved occupancy" =
busy slots / K averaged over time.

### E9 — Coalesced vs strided/random access (chapter 7) ⚠️ needs extension

**Concept.** Coalesced warp loads = one wide transaction; strided/random
loads = many small transactions, wasting bandwidth.

**Why not today.** The `bandwidth_device` transfer cost is a fixed function
of bytes. It cannot inflate transferred bytes by an access-pattern factor.

**Proposed primitive.** An `access_pattern_device` (or a stage field
`accessPattern: {kind: strided, stride: 2}`) where `effectiveBytes =
(bytesIn+bytesOut) * wasteFactor(pattern)`. Coalesced → factor 1.0; stride 2
→ ~2.0; random → higher. Sweep the factor to reproduce chapter 7's
efficiency curve.

### E10 — Warp divergence penalty (chapter 8) ⚠️ needs extension

**Concept.** When threads in a warp diverge, the warp runs each branch
serially, multiplying work by the number of paths and idling lanes.

**Why not today.** No device models intra-task branch divergence.

**Proposed primitive.** A `divergence_device` where `effectiveComputeUnits =
computeUnits * divergenceFactor`, `divergenceFactor ∈ [1, numPaths]`. A 50/50
if/else → factor ~2.0; predication/remediation → factor reduced toward 1.0.
Sweep the factor to reproduce the "~2× from removing one divergent branch"
claim.

### E11 — Instruction-level parallelism / dual-issue (chapter 8) ⚠️ needs extension

**Concept.** Dual-issue lets one warp issue a math and a memory instruction
per cycle; ILP keeps units busy while a long-latency load is pending.

**Why not today.** No device models two issuing pipelines that can overlap.

**Proposed primitive.** A `pipelined_device` with a math pipeline and a
memory pipeline that issue independently per cycle; `duration =
max(mathCycles, memCycles)` instead of their sum. **Note:** this same
primitive, applied to transfer+compute, also closes the biggest fidelity gap
in §3 — it would let E3/E4 model *overlap* of transfer with compute, not just
dominance. This is the single highest-value extension.

## 7. A runnable example end-to-end (E1)

This is the roofline experiment, which already runs today.

```bash
# from the researchctl worktree
GOWORK=off go build -o /tmp/researchctl ./cmd/researchctl
T=ttmp/2026/07/01/RESEARCHCTL-004--simulate-ai-systems-performance-engineering-chapters-5-8-with-the-codesign-backend

# single run
/tmp/researchctl experiment run "$T/scripts/01-roofline-arithmetic-intensity.yaml" \
  --out /tmp/r4-out --run-id roofline-001

# sweep (prints bytesIn/CU/arithmetic-intensity/transferNs/computeNs/regime)
bash "$T/scripts/02-roofline-sweep.sh" /tmp/researchctl
```

Expected: as computeUnits grows relative to bytes, the regime column flips
`memory-bound → compute-bound` at the ridge where `transferNs == computeNs`.
This is the chapter-6 roofline, reproduced deterministically.

## 8. Proposed device-type extensions (the work that unlocks E8-E11)

All extensions are plain Go types implementing the `registry.Device`
interface and registered via `registry.RegisterDevice` in
`pkg/codesign/builtin/builtin.go`. They require no simulator changes — the
dispatch loop already calls `Device.Estimate`/`Run`.

### 8.1 `multi_slot_device` (occupancy, E8)

```go
// Pseudocode for the Estimate that models K concurrent slots.
func (d *multiSlotDevice) Estimate(task Task, state State) Estimate {
    ds := state.DeviceStates[d.id]
    // pick the slot that becomes free earliest
    earliest := state.NowNS
    for _, s := range ds.Slots { earliest = min(earliest, s.BusyUntilNS) }
    duration := d.setupNS + ceil(task.ComputeUnits/d.speed)
    return Estimate{StartNS: earliest, DurationNS: duration,
                    FinishNS: earliest + duration}
}
```

Add an `occupancy` metric: average busy slots / K over the run.

### 8.2 `access_pattern_device` (coalescing, E9)

Model effective transferred bytes from a pattern. The cleanest design is a
stage field `accessPattern` read by the device, so the *same* device type
serves coalesced, strided, and random:

```
effectiveBytes = (bytesIn + bytesOut) * wasteFactor(pattern)
transfer       = ceil(effectiveBytes / bandwidthBytesPerNs)
```

### 8.3 `divergence_device` (warp divergence, E10)

```
effectiveCompute = computeUnits * divergenceFactor
compute          = ceil(effectiveCompute / computeUnitsPerNs)
```

### 8.4 `pipelined_device` (ILP + transfer/compute overlap, E11 + fidelity)

```
mathCycles  = ceil(computeUnits / computeUnitsPerNs)
memCycles   = ceil((bytesIn+bytesOut) / bandwidthBytesPerNs)
duration    = setupNs + max(mathCycles, memCycles)   // overlap, not sum
```

This device is the highest-leverage addition: it enables true overlap modeling
for E11 (ILP) and simultaneously upgrades E3/E4 (GDS) from "dominance" to
"speedup from overlap".

## 9. Decision records

**DR-1: Simulate concepts analytically rather than measure on hardware.**
researchctl's codesign backend is deterministic and free; it answers "does
this relationship hold across a sweep?" without a GPU. Real hardware
benchmarking is a later, separate step. *Status: accepted.*

**DR-2: Be explicit about fidelity limits.** The built-in model cannot overlap
transfer with compute and is single-slot. The guide marks E8-E11 as
extension-required so an intern does not mistake a dominance result for an
overlap speedup. *Status: accepted.*

**DR-3: Extend via the registry, not by editing the simulator.** Every new
concept is a new `Device` registered through `registry.RegisterDevice`. The
dispatch loop is unchanged. *Status: accepted.*

**DR-4: Target the proposed `codesign` JS module for ergonomics, but keep YAML
working.** Sweeps are shell loops today; the JS module (per RESEARCHCTL-003)
makes them JS loops. Both compile to the same `RunSpec`. *Status: accepted.*

## 10. How to validate an experiment

1. Write the `CodesignRun` YAML; validate with `researchctl experiment run`
   (it validates before simulating).
2. Inspect `run_manifest.json` metrics and `events.jsonl` trace.
3. For sweeps, vary ONE parameter and keep everything else fixed; record the
   metric across the sweep.
4. State the result as a hypothesis in the research graph and import the
   manifest as evidence (`experiment import-manifest --dry-run`).
5. Re-run with a fixed `--run-id` to confirm determinism (identical metrics).

## 11. Risks and open questions

- **Fidelity gap.** The serial transfer+compute model is the main limit. The
  `pipelined_device` (§8.4) closes it but changes absolute numbers; document
  which device type a run used in its manifest.
- **Single-slot devices.** Until `multi_slot_device` exists, "occupancy" can
  only be reasoned about, not measured.
- **JS codesign module not built.** Sweeps are YAML+shell today; the fluent JS
  API is the ergonomic future but depends on RESEARCHCTL-003.
- **Metric coverage.** Only 3 metrics exist. Occupancy, bandwidth
  utilization, and idle fraction are derivable from the event stream but need
  new `Metric` implementations.

## 12. References

- Simulator loop: `pkg/codesign/simulator/simulator.go`
- Devices: `pkg/codesign/devices/devices.go`
- Policies: `pkg/codesign/policies/policies.go`
- Metrics: `pkg/codesign/metrics/metrics.go`
- Interfaces + registry: `pkg/codesign/registry/types.go`
- RunSpec schema: `pkg/codesign/spec/types.go`
- CLI: `cmd/researchctl/cmds/experiment.go`
- JS project module: `pkg/gojamodules/researchctl/module.go`
- Proposed JS codesign module:
  `ttmp/.../RESEARCHCTL-003.../design-doc/02-composable-fluent-builder-api-examples.md`
- Source chapters (extracted markdown):
  `/home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/0{5,6,7,8}-chapter-*.md`
- Runnable prototype: ticket `scripts/01-roofline-...yaml`, `scripts/02-roofline-sweep.sh`

---

## Appendix: Glossary

- **Task** — one stage of one request; has computeUnits, bytesIn, bytesOut.
- **Device** — runs tasks; its `Estimate` duration formula *is* the model.
- **Policy** — chooses which device runs a task.
- **Metric** — computes a number from the event stream.
- **Arithmetic intensity (AI)** — computeUnits / (bytesIn + bytesOut); the
  roofline x-axis.
- **Ridge point** — the AI where transfer cost equals compute cost.
- **Occupancy** — fraction of a device's slots/warps that are busy.
- **Warp divergence** — intra-task branch split that multiplies effective work.
- **CodesignRun** — the YAML spec for one simulation run.
- **configHash** — a hash of the normalized run spec, for reproducibility.
