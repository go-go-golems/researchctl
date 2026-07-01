# Experiment Report: Chapter 9 — Arithmetic Intensity (F1–F5)

## Overview

Chapter 9 covers techniques that raise arithmetic intensity (AI) to move a kernel
from memory-bound toward compute-bound. Every technique is a change to
`bytesIn`/`bytesOut` or `computeUnits`, and the `bandwidth_device` formula is
exactly a function of those two quantities. All five experiments use built-in
devices — no custom jsDevice needed.

## F1 — Kernel fusion raises arithmetic intensity

- **Hypothesis:** A fused single stage has higher AI and lower latency than two
  unfused serial stages with an intermediate memory round-trip.
- **Setup:** bandwidth_device (speed=20, bw=8, ridge AI=2.5). Fused: 1 stage,
  bytesIn=1024, bytesOut=512, cu=4000 (AI=2.60). Unfused: 2 stages, total
  bytes=2304 (AI=1.74).

| Variant | Total Bytes | AI | Latency p95 (ns) |
| --- | --- | --- | --- |
| Fused | 1536 | 2.6042 | 18816 |
| Unfused | 2304 | 1.7361 | 23424 |

**Result:** Fused AI is higher (2.60 vs 1.74). Fused latency is 1.24x lower. The
33% byte reduction from eliminating the intermediate round-trip translates to a
measurable latency improvement. **Hypothesis supported.**

## F2 — Mixed precision halves/quarters bytes

- **Hypothesis:** Halving bytesIn doubles AI and halves transfer; the latency
  drop is largest at low AI and shrinks at high AI.

| Precision | Bytes | AI | Transfer (ns) | Compute (ns) | Latency p95 (ns) |
| --- | --- | --- | --- | --- | --- |
| FP32 | 1024 | 3.91 | 128 | 200 | 15744 |
| FP16 | 512 | 7.81 | 64 | 200 | 12672 |
| FP8 | 256 | 15.63 | 32 | 200 | 11136 |
| FP4 | 128 | 31.25 | 16 | 200 | 10368 |

High-AI verification (cu=20000, bytes=1024 vs 512): improvement only 1.06x.

**Result:** Transfer halves at each step as expected. Latency drops
monotonically but the per-step improvement shrinks because the fixed compute
floor (200ns) becomes dominant. At high AI, halving bytes barely changes latency
(1.06x), confirming the roofline prediction. **Hypothesis supported.**

## F3 — 2:4 structured sparsity halves weight bytes

- **Hypothesis:** Halving weight bytes (50% pruned) raises AI ~2x; latency drops
  when memory-bound, not when compute-bound.

| Regime | Variant | Bytes | AI | Latency p95 (ns) | Speedup |
| --- | --- | --- | --- | --- | --- |
| Memory-bound | Dense | 2048 | 0.98 | 17088 | — |
| Memory-bound | Sparse | 1024 | 1.95 | 10944 | 1.56x |
| Compute-bound | Dense | 2048 | 9.77 | 60288 | — |
| Compute-bound | Sparse | 1024 | 19.53 | 54144 | 1.11x |

**Result:** AI doubles exactly (ratio 2.0). Memory-bound speedup is significant
(1.56x). Compute-bound speedup is small (1.11x) — still present because the
transfer is 256ns vs 128ns out of 1256ns total (~10%), but much smaller than the
memory-bound case. **Hypothesis supported** (the effect is much smaller when
compute-bound, as predicted, though not negligible because transfer is still a
visible fraction).

## F4 — Recomputation trades compute for memory

- **Hypothesis:** Recompute wins when memory-bound; load wins when compute-bound;
  crossover near ridge AI=2.5.

| Base CU | Load AI | Load p95 (ns) | Recompute p95 (ns) | Winner |
| --- | --- | --- | --- | --- |
| 500 | 0.25 | 13200 | 7824 | recompute |
| 1000 | 0.50 | 14400 | 9600 | recompute |
| 2000 | 1.00 | 16800 | 13200 | recompute |
| 4000 | 2.00 | 21600 | 20400 | recompute |
| 8000 | 4.00 | 31200 | 34800 | **load** |
| 16000 | 8.00 | 50400 | 63600 | **load** |

**Result:** Crossover at AI≈3.0 (between AI=2 and AI=4), near the ridge (2.5).
Recompute wins at low AI by saving transfer bytes at a low compute cost. Load
wins at high AI because the 1.5x compute multiplier makes the extra compute
exceed the transfer saving. **Hypothesis supported.**

## F5 — Batching amortizes memory over more compute

- **Hypothesis:** Scaling compute with sublinear bytes raises AI and lowers
  per-unit-work latency.

| Batch (CU) | Bytes | AI | Latency p95 (ns) | Per-unit-work (ns/CU) |
| --- | --- | --- | --- | --- |
| 1000 | 1000 | 1.00 | 8400 | 8.40 |
| 2000 | 1200 | 1.67 | 12000 | 6.00 |
| 4000 | 1400 | 2.86 | 18000 | 4.50 |
| 8000 | 1600 | 5.00 | 28800 | 3.60 |
| 16000 | 1800 | 8.89 | 49200 | 3.08 |

**Result:** AI rises monotonically (1.0 → 8.89). Per-unit-work latency falls
monotonically (8.40 → 3.08 ns/CU, a 2.73x reduction). The shared weight bytes are
amortized over more compute, confirming the roofline prediction. **Hypothesis
supported.**

## Overall Summary

All five chapter-9 experiments are runnable with built-in devices and confirm
the roofline model's predictions:

- **F1:** Fusion raises AI by eliminating intermediate bytes → lower latency.
- **F2:** Precision reduction halves transfer; effect vanishes when compute-bound.
- **F3:** Sparsity doubles AI; effect concentrated in memory-bound regime.
- **F4:** Recompute/load crossover occurs near the ridge, as the roofline predicts.
- **F5:** Batching amortizes shared memory, lowering per-unit-work cost.

These results feed the roofline-guided scheduling decision framework (G4, ch12).
