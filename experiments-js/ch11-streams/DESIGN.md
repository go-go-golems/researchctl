# Design: Chapter 11 — Cross-Stream Overlap (S2)

## Overview

Chapter 11 extends overlap across kernels via CUDA streams. The same fidelity
boundary as chapter 10 applies: overlap needs `max(transfer, compute)`, not
`transfer + compute`. The serial `bandwidth_device` can show which term
dominates but not the speedup from overlapping.

## Experiments

### S2 — Compute/transfer overlap across streams

- **Catalog ID:** S2
- **Book claim:** `cudaMemcpyAsync` on a separate stream overlaps H2D copy with
  compute.
- **Hypothesis:** Under an overlap model `duration = setup + max(transfer,
  compute)`, latency is lower than the serial sum model, and the speedup peaks
  when transfer and compute are balanced.
- **Why custom device:** Overlap requires `max`, not `+`. The built-in
  `bandwidth_device` sums. Uses `lib/devices.js pipelinedDevice`.
- **Difference from P1:** P1 is intra-kernel (within one kernel's tile loop);
  S2 is cross-stream (independent H2D copy and compute on different streams).
  The cost formula is the same; the conceptual framing differs.
- **Devices:** `bandwidth_device` (serial baseline) vs `pipelinedDevice` (overlap).
- **Workload:** Fixed, count=50, interarrival=0. Sweep computeUnits across the
  ridge to show the overlap speedup signature.
- **Expected:** Overlap latency ≤ serial at every point; speedup peaks near the
  roofline ridge and decays at the extremes.
