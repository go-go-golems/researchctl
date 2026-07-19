# Experiment Report: Chapter 11 — Cross-Stream Overlap (S2)

## Overview

Chapter 11 extends overlap across kernels via CUDA streams. The same fidelity
boundary as chapter 10 applies: overlap requires `max(transfer, compute)`, not
`transfer + compute`. The built-in `bandwidth_device` sums; the `pipelinedDevice`
callback implements the max formula.

## S2 — Compute/transfer overlap across streams

- **Hypothesis:** Under `duration = setup + max(transfer, compute)`, latency is
  lower than the serial sum model, and the speedup peaks when transfer and
  compute are balanced (near the roofline ridge).

| AI | Regime | Serial p95 (ns) | Overlap p95 (ns) | Speedup |
| --- | --- | --- | --- | --- |
| 0.2 | memory-bound | 6480 | 6000 | 1.08 |
| 0.5 | memory-bound | 7200 | 6000 | 1.20 |
| 1.0 | memory-bound | 8400 | 6000 | 1.40 |
| 2.0 | memory-bound | 10800 | 6000 | 1.80 |
| 4.0 | compute-bound | 15600 | 9600 | 1.625 |
| 8.0 | compute-bound | 25200 | 19200 | 1.3125 |

**Analysis:** The data shows the same overlap signature as the ch10 P1 demo:
1. Overlap is never worse (max ≤ sum always).
2. Speedup peaks at AI=2.0 (1.80x), near the ridge (2.5), where transfer ≈
   compute and the serial model pays roughly 2× the dominant term.
3. Speedup decays at both extremes (1.08 at AI=0.2, 1.31 at AI=8.0).

**Relationship to P1 (ch10):** The cost formula is identical
(`max(transfer, compute)`), and the speedup signature is identical. The
difference is conceptual: P1 models intra-kernel double-buffered pipelining
(within one kernel's tile loop), while S2 models cross-stream overlap
(`cudaMemcpyAsync` on a separate stream overlapping with compute on the default
stream). The simulator cannot distinguish these — both require the same cost
formula — which is the correct outcome: the performance effect is the same even
though the hardware mechanism differs.

**Conclusion:** The hypothesis is supported. The `pipelinedDevice` callback
faithfully models cross-stream overlap with the same signature as intra-kernel
pipelining. This validates the formula for both P1 and S2 scenarios, confirming
it as a candidate for Go promotion (RESEARCHCTL-003 D4).

## Reproduce

```bash
./dist/researchctl-jsverbs run experiments-js/ch11-streams/cross-stream-overlap.js
```
