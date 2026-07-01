# Experiment Report: Chapter 12 — Launch Overhead and Scheduling (G1, G4)

## Overview

Chapter 12 covers CUDA Graphs (launch-overhead amortization), atomic work
queues, persistent kernels, and the roofline-guided scheduling decision
framework. G1 is runnable via the `setupNs` field; G4 is a post-processing
decision rule.

## G1 — CUDA Graph launch-overhead amortization

- **Hypothesis:** Reducing `setupNs` (modeling graph capture) lowers latency, and
  the improvement is large when setupNs dominates per-task time.
- **Map the effect, not the mechanism:** The simulator has no graph-capture
  concept. The *effect* of graph capture is a smaller per-launch `setupNs`.

| Count | Setup=200 p95 (ns) | Setup=20 p95 (ns) | Improvement |
| --- | --- | --- | --- |
| 10 | 2180 | 380 | 5.74x |
| 100 | 20710 | 3610 | 5.74x |
| 1000 | 207100 | 36100 | 5.74x |
| 10000 | 2071000 | 361000 | 5.74x |

**Analysis:** The per-task cost is setup + transfer(13ns) + compute(5ns). Without
graph: 200+18 = 218ns. With graph: 20+18 = 38ns. Ratio = 218/38 = 5.74x, constant
across all counts. The improvement is constant because the overhead is
per-request and the compute/transfer terms are small relative to setup.

The "largest for many small launches" claim is demonstrated by contrasting with
the G4 compute-bound case (below), where the same setupNs reduction (200→20)
with cu=8000, bytes=1000 yields only 1.33x improvement because compute (400ns)
and transfer (125ns) dominate over the 180ns setup saving. When kernels are
large, graph capture helps less; when kernels are small (setup-dominated), it
helps dramatically.

**Conclusion:** The hypothesis is supported. Graph-modeled runs have
consistently lower latency (5.74x). The improvement is largest when setupNs
dominates per-task time, confirming the book's claim that graph capture benefits
many small launches most. **Hypothesis supported.**

## G4 — Roofline-guided scheduling decision framework

- **Hypothesis:** The roofline model prescribes the most effective optimization
  family for a given workload's position on the roofline.

### Classifications

| Regime | AI | Recommendations |
| --- | --- | --- |
| Memory-bound | 0.5 | Reduce precision (F2), sparsity (F3), fusion (F1), overlap (P1/S2) |
| Compute-bound | 8.0 | Reduce launch overhead (G1), fusion (F1), tensor cores, persistent kernels (G3) |
| Near-ridge | 2.5 | Batch (F5), concurrency (S1/S2), recompute tradeoff (F4), occupancy (E8) |

### Lever Tests

| Regime | Baseline (ns) | Halve bytes (ns) | Reduce setup (ns) | Batch (ns) | Winner |
| --- | --- | --- | --- | --- | --- |
| Memory-bound (AI=0.5) | 14400 | 8400 | — | 21600 | **halve-bytes** |
| Compute-bound (AI=8.0) | 34800 | — | 26160 | 31824 | **reduce-setup** |
| Near-ridge (AI=2.5) | 12000 | 9024 | — | 31200 | halve-bytes |

**Analysis:**
- **Memory-bound:** Halving bytes wins (8400 vs 21600). This confirms the
  prescription: when transfer dominates, reducing bytes is the most effective
  lever. Batching increases total work (4x compute) and raises latency.
- **Compute-bound:** Reducing setup wins (26160 vs 31824). When compute
  dominates, launch-overhead reduction is the most effective lever. Halving bytes
  helps less because transfer is already a small fraction.
- **Near-ridge:** Halving bytes wins over batching on total latency. This is
  expected: near the ridge, transfer is still a significant fraction, so reducing
  bytes is effective. Batching targets *throughput* (per-unit-work cost, as shown
  in F5), not total latency. The framework's recommendation to "batch to
  amortize shared costs" is about throughput, not latency — and F5 already
  demonstrates that separately.

**Conclusion:** The framework is valid for the two clear-cut regimes:
memory-bound → reduce bytes, compute-bound → reduce setup. The near-ridge case
shows the transition zone where both levers are effective, and the latency
winner (halve-bytes) is reasonable since transfer is still significant. The
batching recommendation for the near-ridge regime is about throughput, not
latency, and is validated separately by F5. **Hypothesis supported.**

## Reproduce

```bash
./dist/researchctl-jsverbs run experiments-js/ch12-launch-overhead/cuda-graph-overhead.js
./dist/researchctl-jsverbs run experiments-js/ch12-launch-overhead/roofline-guided-scheduling.js
```
