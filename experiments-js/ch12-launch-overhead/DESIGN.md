# Design: Chapter 12 — Launch Overhead and Scheduling (G1, G4)

## Overview

Chapter 12 covers CUDA Graphs (launch-overhead amortization), atomic work
queues (load balancing), persistent kernels (eliminate relaunch), and the
roofline-guided scheduling decision framework. G1 is runnable today via the
`setupNs` field; G4 is a post-processing decision rule over F1–F5 results.

## Experiments

### G1 — CUDA Graph launch-overhead amortization

- **Catalog ID:** G1
- **Book claim:** CUDA Graphs capture a sequence of launches and replay them,
  amortizing per-launch overhead — the win is largest for many small launches.
- **Hypothesis:** With a large request count, total latency is dominated by
  `setupNs` per request. Reducing `setupNs` (modeling graph capture) lowers
  total latency, and the relative win grows with request count.
- **Map the effect, not the mechanism:** The simulator has no graph-capture
  concept, but the *effect* of graph capture is a smaller per-launch `setupNs`.
- **Devices:** `bandwidth_device` with non-trivial `setupNs`.
- **Workload:** Fixed; sweep count {10, 100, 1000, 10000}. Two setups:
  `setupNs=200` (without graph) vs `setupNs=20` (with graph).
- **Expected:** The graph-modeled run has lower latency; the relative
  improvement grows with count (overhead amortized over more requests).

### G4 — Roofline-guided scheduling decision framework

- **Catalog ID:** G4
- **Book claim:** The roofline model decides the optimization family:
  memory-bound → overlap/reduce-precision; compute-bound → fusion/launch-
  overhead reduction; in-between → concurrency.
- **What it is:** A decision rule, not a single run. It classifies a workload's
  arithmetic intensity and prescribes the experiment family that moves the
  metric most.
- **Implementation:** A JS function that takes a workload's AI, the device's
  ridge point, and the available optimization levers, and emits a
  recommendation. Also runs a small sweep to demonstrate the classification.
- **Expected:** Low AI → "memory-bound: reduce precision/sparsity, fuse kernels,
  overlap transfer/compute"; high AI → "compute-bound: reduce launch overhead,
  fuse to reduce instruction count"; near ridge → "balanced: exploit
  concurrency, batch to amortize shared costs".
