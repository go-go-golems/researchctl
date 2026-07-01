# Experiment Report: ch10 — Intra-kernel pipelining overlap (P1)

## Reference experiment

This is the canonical reference experiment for the JS-first xgoja codesign
workflow (RESEARCHCTL-008). It demonstrates the full loop — design, implement,
run, analyze, report — that every chapter experiment should follow.

- **Catalog ID:** P1
- **Book chapter:** 10 (Intra-kernel pipelining, warp specialization, and cooperative groups)
- **Experiment file:** `experiments-js/ch10-pipelining/pipelined-overlap.js`
- **Library:** `experiments-js/lib/devices.js` (`pipelinedDevice`)
- **Host:** `./dist/researchctl-jsverbs run <file>`

## Hypothesis

A double-buffered producer-consumer pipeline overlaps the load of tile N+1 with
the compute of tile N. Under an overlap cost model
`duration = setup + max(transfer, compute)`, latency is lower than the serial
model `duration = setup + transfer + compute`, and the speedup over serial is
largest when transfer and compute are balanced and vanishes when one dominates.

## Why a custom device is required

The built-in `bandwidth_device` sums transfer and compute. It can show which
term dominates but not the speedup from overlapping them. Overlap requires
`max(transfer, compute)`. This experiment prototypes that formula as a
JavaScript callback device (`pipelinedDevice`) so the formula can be validated
before any Go promotion.

## Setup

- **Device parameters:** speed = 20 compute-units/ns, bandwidth = 8 bytes/ns,
  setup = 0. The roofline ridge falls at arithmetic intensity
  `speed / bandwidth = 2.5`.
- **Workload:** fixed, count = 50, interarrival = 0 (a closed batch; we measure
  per-task latency, not queueing).
- **Sweep:** computeUnits ∈ {200, 500, 1000, 2000, 4000, 8000} against a fixed
  bytesIn = 1000, so arithmetic intensity moves from 0.2 to 8.0 across the ridge.
- **Models compared:**
  - `serial0`: built-in `bandwidth_device` (transfer + compute).
  - `pipe0`: `pipelinedDevice` callback (max(transfer, compute)).
- **Metric:** latency_p95 over the event stream.

## Results

| AI | Regime | Serial p95 (ns) | Pipelined p95 (ns) | Speedup |
| --- | --- | --- | --- | --- |
| 0.2 | memory-bound | 6480 | 6000 | 1.08 |
| 0.5 | memory-bound | 7200 | 6000 | 1.20 |
| 1.0 | memory-bound | 8400 | 6000 | 1.40 |
| 2.0 | memory-bound | 10800 | 6000 | 1.80 |
| 4.0 | compute-bound | 15600 | 9600 | 1.625 |
| 8.0 | compute-bound | 25200 | 19200 | 1.3125 |

## Analysis

The data shows the signature of overlap:

1. **Overlap is never worse.** Pipelined latency is ≤ serial latency at every
   point, because `max(transfer, compute) ≤ transfer + compute` always holds.
2. **Speedup peaks near balance.** The maximum speedup (1.8) occurs at AI = 2.0,
   just below the ridge (2.5). Near balance, transfer ≈ compute, so the serial
   model pays roughly 2× the dominant term while the overlap model pays it once.
3. **Speedup vanishes at the extremes.** At AI = 0.2 (heavily memory-bound),
   transfer dominates and `max ≈ transfer`, so speedup is only 1.08 — the
   compute being hidden is small. At AI = 8.0 (heavily compute-bound), compute
   dominates and the overlap benefit shrinks to 1.31.

The peak does not reach the theoretical 2.0 because the sweep's discrete points
straddle but do not land exactly on the ridge, and because the per-task p95 over
50 tasks includes the serial ordering of the single-slot device. The shape,
however, is the predicted overlap signature: a rise to a peak near the ridge and
a fall on both sides.

## Conclusion

The hypothesis is supported. The `max(transfer, compute)` formula faithfully
models chapter-10 double-buffering: it beats the serial sum, with a speedup
curve that peaks near the roofline ridge and decays as one term dominates. The
`pipelinedDevice` callback is a validated candidate for Go promotion
(RESEARCHCTL-003 D4) so it becomes available to YAML + CLI, not only workbench
scripts. Until then, JS is the correct medium — the formula was the thing under
test.

## Reproduce

```bash
./dist/researchctl-jsverbs run experiments-js/ch10-pipelining/pipelined-overlap.js
```

Artifacts for the final sweep point are written to
`/tmp/researchctl-js-first/ch10-pipelined-overlap/`.
