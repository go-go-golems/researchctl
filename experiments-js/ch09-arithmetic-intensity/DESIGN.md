# Design: Chapter 9 — Arithmetic Intensity Experiments (F1–F5)

## Overview

Chapter 9 of *AI Systems Performance Engineering* covers techniques that raise
arithmetic intensity (AI) to move a kernel from memory-bound toward compute-bound.
Every technique is a change to `bytesIn`/`bytesOut` or `computeUnits` of a stage,
and the `bandwidth_device` formula is exactly a function of those two quantities.
All five experiments are runnable with built-in devices — no custom jsDevice needed.

## Experiments

### F1 — Kernel fusion raises arithmetic intensity

- **Catalog ID:** F1
- **Book claim:** Fusing `y=sin(x); z=sqrt(y)` into `z=sqrt(sin(x))` removes the
  intermediate global-memory round-trip, raising AI.
- **Hypothesis:** A fused stage (one read, one write, full compute) has higher AI
  and lower latency than two unfused serial stages (an intermediate write/read
  between them).
- **Devices:** Built-in `bandwidth_device` (speed=20, bw=8, ridge AI=2.5).
- **Workload:** Fixed, count=50, interarrival=0.
- **Comparison:** Fused (1 stage, bytesIn=1024, bytesOut=512, cu=4000) vs unfused
  (2 stages: stage1 bytesIn=1024/bytesOut=512/cu=2000, stage2 bytesIn=512/bytesOut=256/cu=2000).
- **Expected:** Fused AI > unfused AI; fused latency lower.

### F2 — Mixed precision halves/quarters bytes

- **Catalog ID:** F2
- **Book claim:** FP16 halves bytes vs FP32, doubling AI; FP8/FP4 halve again.
- **Hypothesis:** Halving `bytesIn` doubles AI and halves transfer time; the
  latency drop is largest at low AI (memory-bound) and shrinks at high AI
  (compute-bound).
- **Devices:** One `bandwidth_device`.
- **Workload:** Fixed, count=50, cu=4000 fixed; sweep bytesIn {1024, 512, 256, 128}.
- **Expected:** Latency drops as bytesIn halves; the drop per step shrinks as the
  compute floor is approached.

### F3 — 2:4 structured sparsity halves weight bytes

- **Catalog ID:** F3
- **Book claim:** Pruning 50% of weights means each load delivers twice as many
  nonzero values, raising AI ~2×.
- **Hypothesis:** Same mechanism as F2 (halve bytesIn) but attributed to zero
  removal rather than smaller dtype.
- **Devices:** One `bandwidth_device`.
- **Workload:** Fixed, count=50; sweep bytesIn {1024, 512} (50% pruned).
- **Expected:** Latency drops ~when bytes halved at low AI; at high AI the effect
  vanishes.

### F4 — Recomputation trades compute for memory

- **Catalog ID:** F4
- **Book claim:** Recomputing `x*x` in registers is faster than loading
  precomputed `x²` from global memory when memory-bound.
- **Hypothesis:** On a memory-bound device, a "recompute" variant (fewer bytes,
  more compute) has lower latency than a "load" variant (more bytes, less
  compute). On a compute-bound device, the ordering reverses. Crossover at the
  roofline ridge.
- **Devices:** One `bandwidth_device` per variant.
- **Workload:** Two variants per AI point. Sweep base computeUnits to cross the
  ridge. Load variant: bytesIn=2000, cu=base. Recompute: bytesIn=1000,
  cu=base+500 (extra compute to compensate for removed load).
- **Expected:** Crossover near ridge AI=2.5.

### F5 — Batching amortizes memory over more compute

- **Catalog ID:** F5
- **Book claim:** Batching amortizes shared memory (weight loads) over more
  compute, raising AI.
- **Hypothesis:** Scaling `computeUnits` while holding `bytesIn` (shared weights)
  roughly fixed raises AI and lowers per-unit-work latency.
- **Devices:** One `bandwidth_device`.
- **Workload:** Fixed; scale cu {1000, 2000, 4000, 8000} with bytesIn growing
  sub-linearly {1000, 1200, 1400, 1600} (weights amortized).
- **Expected:** Per-unit-work latency (latency/cu) drops as batch grows.
