---
Title: Intern Guide — Chapters 9-12 experiment catalog (playbook applied)
Ticket: RESEARCHCTL-005
Status: active
Topics:
    - cpu-gpu-codesign
    - experiments
    - implementation-guide
    - researchctl
    - simulation
    - roofline
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: pkg/codesign/devices/devices.go
      Note: bandwidth_device arithmetic-intensity formula underpins F1-F5
    - Path: pkg/codesign/devices/devices.go:bandwidth_device Estimate formula — the arithmetic-intensity primitive
    - Path: pkg/codesign/registry/types.go:Device interface — the extension point for overlap/slot/divergence experiments
    - Path: ttmp/2026/07/01/RESEARCHCTL-005--playbook-extract-experiments-from-book-chapters-apply-to-chapters-9-12/playbooks/01-extract-experiments-from-book-chapters.md:The playbook applied here
ExternalSources:
    - /home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/09-chapter-increasing-cuda-kernel-efficiency-and-arithmetic-intensity.md:Chapter 9
    - /home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/10-chapter-intra-kernel-pipelining-warp-specialization-and-cooperative.md:Chapter 10
    - /home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/11-chapter-inter-kernel-pipelining-synchronization-and-cuda-stream-orde.md:Chapter 11
    - /home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/12-chapter-dynamic-scheduling-cuda-graphs-and-device-initiated-kernel-o.md:Chapter 12
Summary: |
    The experiment-extraction playbook applied to chapters 9-12 of AI Systems Performance Engineering. Each quantitative claim is mapped to a codesign primitive, classified runnable-today vs needs-extension, given a formula-cited hypothesis, and (for the runnable ones) a researchctl setup. Includes a validated kernel-fusion experiment (chapter 9).
LastUpdated: 2026-07-01T00:00:00Z
WhatFor: ""
WhenToUse: ""
---


# Intern Guide — Chapters 9-12 experiment catalog

This document applies the experiment-extraction playbook
(`playbooks/01-extract-experiments-from-book-chapters.md`) to chapters 9
through 12 of *AI Systems Performance Engineering*. It is the companion to the
RESEARCHCTL-004 catalog (chapters 5–8) and uses the same classification:
**runnable today** with built-in primitives, or **needs extension** (named
device type).

## How to read this catalog

Each experiment states the chapter concept with the verbatim quantitative
claim, the hypothesis (one sentence citing the device cost formula), the
primitives, the runnable verdict, and the researchctl setup. The single
device formula that everything reduces to is the `bandwidth_device`
arithmetic-intensity model:

```go
transfer = ceil((bytesIn + bytesOut) / bandwidthBytesPerNs)
compute  = ceil(computeUnits / computeUnitsPerNs)
duration = setupNs + transfer + compute      // serial — the fidelity boundary
```

Chapter 9 concepts are almost entirely **runnable today** because they change
the bytes or compute of a stage, which is exactly what this formula expresses.
Chapters 10 and 11 are about **overlap**, which the serial formula cannot
express honestly, so they are mostly **extension** experiments. Chapter 12
splits: launch-overhead amortization is runnable (it is `setupNs`); true
dynamic scheduling needs new policies.

## The catalog

| ID | Chapter | Concept | Runnable today? |
|---|---|---|---|
| F1 | 9 | Kernel fusion raises arithmetic intensity | ✅ yes |
| F2 | 9 | Mixed precision (FP16/FP8/FP4) halves/quarters bytes | ✅ yes |
| F3 | 9 | 2:4 structured sparsity halves weight bytes | ✅ yes |
| F4 | 9 | Recomputation trades compute for memory | ✅ yes |
| F5 | 9 | Batching amortizes memory over more compute | ✅ yes |
| P1 | 10 | Intra-kernel pipelining overlaps transfer with compute | ⚠️ extension (pipelined_device) |
| P2 | 10 | Warp specialization (producer/consumer roles) | ⚠️ extension (multi-role stages) |
| P3 | 10 | Thread-block clusters / DSMEM multicast reuse | ⚠️ extension (reuse-amplifier device) |
| S1 | 11 | Inter-kernel stream overlap (concurrent kernels) | ⚠️ extension (multi-stream device) |
| S2 | 11 | Compute/transfer overlap across streams | ⚠️ extension (pipelined_device) |
| S3 | 11 | Stream-ordered memory + cross-stream sync via events | ⚠️ extension (sync/event model) |
| G1 | 12 | CUDA Graph launch-overhead amortization | ✅ yes (via setupNs) |
| G2 | 12 | Atomic work-queue load balancing | ⚠️ extension (batching policy) |
| G3 | 12 | Persistent kernels eliminate relaunch | ⚠️ extension (persistent device) |
| G4 | 12 | Roofline-guided scheduling decision framework | ✅ yes (decision rule over F1–F5) |

## Chapter 9 — runnable experiments

Chapter 9 is the most simulatable chapter in the book because every technique
is a change to the bytes or computeUnits of a stage, and the `bandwidth_device`
formula is exactly a function of those two quantities.

### F1 — Kernel fusion raises arithmetic intensity ✅ (validated)

**Claim (ch9).** Fusing `y=sin(x); z=sqrt(y)` into `z=sqrt(sin(x))` removes the
intermediate global-memory round-trip, so "each element is touched" once
instead of twice, raising arithmetic intensity.

**Hypothesis.** A fused stage (one read, one write, full compute) has higher
arithmetic intensity and lower latency than two unfused stages (an intermediate
write/read between them), because `AI = computeUnits / bytes` is larger when
the intermediate bytes are removed.

**Primitives.** `bandwidth_device`; compare 1 fused stage vs 2 unfused serial
stages.

**Validated.** `scripts/01-kernel-fusion.yaml` + `scripts/02-fusion-compare.sh`:

```
variant    bytes    cu    AI      durationNs   latency_p95
fused      1536     4000  2.604   592          36112
unfused    2560     4000  1.562   920          56120
```

Fused arithmetic intensity (2.604) exceeds unfused (1.562); fused latency is
~36% lower. The simulated ordering matches the analytic prediction, so the
result is trusted per the playbook's verify-analytically rule.

### F2 — Mixed precision halves/quarters bytes ✅

**Claim (ch9).** "If you used 16-bit floats instead of 32-bit, you'd halve the
bytes ... and instantly double the FLOPs/byte intensity." FP8 halves again;
FP4 again.

**Hypothesis.** Halving `bytesIn`/`bytesOut` on a memory-bound `bandwidth_device`
doubles arithmetic intensity and halves transfer time; the latency drop is
largest when the device is transfer-dominated (low AI) and shrinks as the
device becomes compute-bound.

**Primitives.** One `bandwidth_device`; sweep `bytesIn` at {1024, 512, 256, 128}
(fixed `computeUnits`). The transfer term halves each step; compute is
unchanged. Run at a low-AI base point to see the effect, then at a high-AI
point to show it vanishing — the roofline direction.

### F3 — 2:4 structured sparsity halves weight bytes ✅

**Claim (ch9).** "By pruning 50% of the weights ... each memory load now
delivers twice as many nonzero values ... raises effective arithmetic intensity
by almost 2×."

**Hypothesis.** Modeling sparsity as halving `bytesIn` (the weight bytes)
raises arithmetic intensity toward 2× and lowers latency, identical in form to
F2 but with the conceptual framing that the removed bytes are zeros.

**Primitives.** Same as F2. The experiment distinguishes itself from F2 only
in the hypothesis narrative (zeros removed vs smaller dtype), which is the
correct outcome — the simulator models the effect (fewer bytes), and the
chapter attributes the same effect to a different cause.

### F4 — Recomputation trades compute for memory ✅

**Claim (ch9).** "Repeatedly computing `x*x` in registers is often faster than
loading a previously computed `x²` from global memory" when memory-bound.

**Hypothesis.** On a memory-bound device, a variant with +`computeUnits` and
−`bytesIn` (recompute) has lower latency than the variant that loads the
precomputed value; on a compute-bound device the ordering reverses. The
crossover is the same ridge point as the roofline.

**Primitives.** Two variants per AI point: "load" (more bytes, less compute)
vs "recompute" (fewer bytes, more compute). Sweep base AI to show the
trade-off crossing — a direct application of the roofline decision.

### F5 — Batching amortizes memory over more compute ✅

**Claim (ch9).** "Batching is a very common and practical way to increase
arithmetic intensity ... memory access is amortized over multiple computations."

**Hypothesis.** Scaling `computeUnits` while holding `bytesIn` (shared weights)
roughly fixed raises arithmetic intensity and per-request throughput, because
the weight bytes are reused across more compute.

**Primitives.** One `bandwidth_device`; scale `computeUnits` with `bytesIn`
growing sub-linearly (weights amortized). Latency per unit of work drops.

## Chapter 10 — extension experiments (overlap)

Chapter 10 is about overlapping memory and compute within a kernel. The
serial `bandwidth_device` formula sums transfer and compute, so it can show
*which dominates* but not the *speedup from overlapping*. Honest modeling of
chapter 10 requires the `pipelined_device` from RESEARCHCTL-003 D4, whose
formula is `duration = setupNs + max(mathCycles, memCycles)`.

### P1 — Intra-kernel pipelining (double buffering) ⚠️

**Claim (ch10).** A two-stage producer-consumer pipeline "hides DRAM latency
with ongoing computations" — the load of tile N+1 overlaps the compute of
tile N.

**Why extension.** Overlap requires `max(transfer, compute)`, not `transfer +
compute`. The serial formula double-counts the overlapped time.

**Needed.** `pipelined_device`. The experiment: vary the transfer/compute
ratio and show that with overlap, latency approaches `max` rather than `sum`,
and the speedup over the serial model grows as the two terms balance.

### P2 — Warp specialization (producer/consumer roles) ⚠️

**Claim (ch10).** Warps take distinct roles (memory loader, compute, storer)
that run concurrently.

**Needed.** A request model with multiple concurrent stage-roles on one
device (a multi-role/multi-slot device), not the fixed serial stage list.

### P3 — Thread-block clusters / DSMEM multicast ⚠️

**Claim (ch10).** A 2×2 cluster "can reduce global memory traffic by up to 4×"
via multicast reuse.

**Needed.** A `reuse_amplifier_device` (or a stage field) where a reuse factor
divides the effective transferred bytes: `effectiveBytes = bytes / reuseFactor`.
Sweep `reuseFactor` ∈ {1, 2, 4} to reproduce the up-to-4× traffic reduction.

## Chapter 11 — extension experiments (cross-stream overlap)

Chapter 11 extends overlap across kernels via CUDA streams. The same fidelity
boundary applies: overlap needs `max`, not `+`, and concurrent independent
work needs multiple slots.

### S1 — Inter-kernel stream overlap ⚠️

**Claim (ch11).** Kernels on different streams "may overlap with one another
... as long as hardware resources permit."

**Needed.** A `multi_stream_device` (multi-slot + pipelined) where independent
requests overlap; the metric is aggregate throughput vs serial. Needs
`multi_slot_device` (RESEARCHCTL-003 D1) plus the pipelined formula.

### S2 — Compute/transfer overlap across streams ⚠️

**Claim (ch11).** `cudaMemcpyAsync` on a separate stream overlaps H2D copy
with compute.

**Needed.** `pipelined_device` (same as P1); the experiment is the cross-
stream analog of the intra-kernel pipeline.

### S3 — Cross-stream synchronization via events ⚠️

**Claim (ch11).** Events serialize across streams without global sync.

**Needed.** An event/sync model in the workload (a `wait_on_event` stage
directive). Lower priority than the overlap experiments.

## Chapter 12 — mixed (launch overhead runnable; scheduling needs policies)

### G1 — CUDA Graph launch-overhead amortization ✅ (runnable today)

**Claim (ch12).** CUDA Graphs capture a sequence of launches and replay them,
amortizing per-launch overhead — the win is largest for many small launches.

**Hypothesis.** With a large request count, total latency is dominated by
`setupNs` per request; reducing `setupNs` (modeling graph capture removing
launch overhead) lowers total latency proportionally, and the relative win
grows with request count.

**Primitives.** `bandwidth_device` with non-trivial `setupNs`; sweep `count`
at two `setupNs` levels. This is the playbook's "map the effect, not the
mechanism" rule: the simulator has no graph-capture concept, but the *effect*
of graph capture is a smaller per-launch `setupNs`, which is exactly modeled.

**Setup.**
```bash
/tmp/researchctl experiment run <run with setupNs=200, count=1000>
/tmp/researchctl experiment run <run with setupNs=20,  count=1000>
# compare latency_p95 / request_count; the graph-modeled run is lower
```

### G2 — Atomic work-queue load balancing ⚠️

**Claim (ch12).** Atomic counters let blocks pull work dynamically, avoiding
the imbalance where "some SMs idle while others are still busy"; batching
atomics ("grab work in batches of 32") reduces contention.

**Needed.** A variable-work workload (requests with differing `computeUnits`)
plus a `batching_policy` that grabs N tasks at once. The metric is SM-idle
fraction / achieved occupancy — needs `multi_slot_device` to express idle
slots. The batching effect (contention vs throughput) needs the policy
extension.

### G3 — Persistent kernels eliminate relaunch ⚠️

**Claim (ch12).** A persistent kernel loops over a dynamic work queue and
"reduce[s] idle gaps caused by repeated launches."

**Needed.** A `persistent_device` that holds its slot and pulls the next task
with zero `setupNs` between tasks, vs a relaunching device that pays `setupNs`
each time. Partially expressible today (compare `setupNs=0` vs `setupNs>0`
runs), but the *dynamic queue* aspect needs the policy from G2.

### G4 — Roofline-guided scheduling decision framework ✅

**Claim (ch12).** The roofline model decides the optimization family:
memory-bound → overlap/reduce-precision; compute-bound → fusion/launch-
overhead reduction; in-between → concurrency.

**This is a decision rule, not a single run.** It is realized as the selection
logic over F1–F5 (memory-bound levers) and G1 (launch-overhead lever). The
experiment is: for a given workload's arithmetic intensity, confirm that the
playbook's prescribed experiment family is the one that moves the metric most.
This closes the loop between the roofline (ch6/ch9) and the orchestration
(ch10–12).

## Decision records

**DR-1: Map the effect, not the mechanism.** When a chapter concept is a
hardware feature (CUDA Graphs, persistent kernels) the simulator cannot
represent, model its measurable effect (lower per-launch overhead = smaller
`setupNs`). This makes G1 runnable today. *Accepted.*

**DR-2: Do not present dominance as overlap.** Chapter 10/11 concepts are
about overlap. The serial formula can only show which term dominates. Every
overlap experiment is marked extension until `pipelined_device` exists, so a
reader does not mistake a dominance result for an overlap speedup. *Accepted.*

**DR-3: Same formula, different narrative.** F2 (precision) and F3 (sparsity)
both reduce bytes; the simulator cannot tell them apart, and it should not
pretend to. The hypothesis narrative distinguishes the cause; the simulation
confirms the shared effect. *Accepted.*

## How to run the validated experiment (F1)

```bash
cd ~/workspaces/2026-06-30/benchmark-cpu-inference/researchctl
GOWORK=off go build -o /tmp/researchctl ./cmd/researchctl
T=ttmp/2026/07/01/RESEARCHCTL-005--playbook-extract-experiments-from-book-chapters-apply-to-chapters-9-12
bash "$T/scripts/02-fusion-compare.sh" /tmp/researchctl
```

Expected: fused AI > unfused AI; fused latency lower; matches the analytic
prediction. This is the playbook's exit criterion for a runnable experiment.

## Risks and open questions

- The chapter-10/11 overlap experiments are the bulk of the value of those
  chapters and are blocked on `pipelined_device` (RESEARCHCTL-003 D4).
- G2/G3 (dynamic scheduling) need both a variable-work workload and a batching
  policy; the workload registry (RESEARCHCTL-003 E1) would help.
- The simulator cannot distinguish causes that share an effect (precision vs
  sparsity both reduce bytes). Research conclusions that hinge on the cause
  require real hardware, not simulation.

## References

- Playbook: `playbooks/01-extract-experiments-from-book-chapters.md`
- Diary: `reference/01-investigation-diary.md`
- Validated experiment: `scripts/01-kernel-fusion.yaml`, `scripts/02-fusion-compare.sh`
- ch5-8 catalog (companion): RESEARCHCTL-004
- Extension device types: RESEARCHCTL-003 `03-requested-codesign-api-extensions.md`
- Source chapters: `/home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/0{9,10,11,12}-chapter-*.md`
