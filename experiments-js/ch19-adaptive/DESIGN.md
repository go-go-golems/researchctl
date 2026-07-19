# Design: ch19 — Dynamic and Adaptive Inference Engine Optimizations

## Overview

Chapter 19 covers adaptive scheduling: dynamically adjusting batch size by load
(A1) and routing requests to different parallelism strategies based on request
length (A2). Both experiments are about **policy decisions over topology and
workload**, not new device cost formulas. The built-in `simple_device` and
`bandwidth_device` suffice; the novelty is in the scheduling logic.

---

## A1 — Adaptive batching (batch size vs latency trade-off)

**Catalog ID:** A1 (RESEARCHCTL-005 doc02, Chapter 19)

**Book claim (ch19).** Dynamically adjust batch size by load: large batch at
peak load (maximize throughput), batch=1 at low load (minimize latency).
SARATHI chunked prefill gives ~1.3–1.9× over naive fixed scheduling.

**Hypothesis.** A policy that scales batch size with observed load holds p95
latency low at low load while raising throughput at high load — strictly
dominating a fixed batch size across the load range on the latency/throughput
Pareto frontier.

**Modeling approach.** Batching is modeled by combining B requests into one
task with amortized overhead:
- `setupNs` is paid once per batch (not B times), modeling kernel-launch
  amortization.
- `bytesIn` is the shared weight matrix loaded once (not B times), modeling
  weight-reuse amortization.
- `computeUnits` scales linearly with B (each request does its own compute).
- Per-request latency within a batch = batch processing time (all requests in
  the batch wait for the batch to complete, so each request's latency is the
  full batch duration, not duration/B — this models the head-of-line effect of
  batching: the first request in a batch waits for all others).

  Concretely: batch_size=B, per-request cu=R, shared setup=S, shared bytes=W:
  - duration = S + ceil(W / bw) + ceil(B * R / speed)
  - per-request latency = duration (all B requests complete together)

**Adaptive policy.** At low load (large interarrival), use batch=1 (minimum
latency). At high load (small interarrival), use batch=8 or 32 (amortize
overhead, maximize throughput). The adaptive run picks the batch size that
minimizes per-request latency given the current interarrival.

**Devices/policy/metrics:**
- Device: `bandwidth_device` (speed=20, bw=8, setupNs varies by batch)
- Workload: `poisson` with varying `meanInterarrivalNs` (load sweep)
- Policy: `first_available` (single device; batch is a workload parameter)
- Metrics: `latency_p95`, `request_count`, callback `throughputMetric`

**What's custom:** No custom device needed. The batch size is encoded in the
workload stage config (computeUnits = B * R, setupNs = S). The "adaptive"
variant is a separate run at each load point that picks the best batch from
{1, 8, 32} for that load.

**Expected result:**
- batch=1: lowest latency at low load, degrades (throughput collapses) at high
  load.
- batch=32: high latency at low load (requests wait in the batch), high
  throughput at high load.
- adaptive: matches batch=1 latency at low load and batch=32 throughput at
  high load — Pareto-dominates both fixed strategies.

---

## A2 — Adaptive parallelism selection by request length

**Catalog ID:** A2 (RESEARCHCTL-005 doc02, Chapter 19)

**Book claim (ch19).** Route long prompts to a TP+PP instance (avoid OOM,
hide sync over many tokens); route short prompts to a TP-only instance (avoid
pipeline bubbles on single-token decode).

**Hypothesis.** A decision rule over request length picks the parallelism that
minimizes latency per request class; this beats a single fixed parallelism
across a mixed-length workload.

**Modeling approach.** Two devices represent two parallelism strategies:
- `tp0` (tensor-parallel): high speed (compute split across GPUs = fast), but
  high `setupNs` (all-reduce synchronization overhead). Best for short
  requests where the per-token compute is low and sync overhead is amortized
  over fewer tokens. BUT: for very long requests, `tp0` can OOM — modeled as
  a max computeUnits cap beyond which `tp0` refuses the task
  (`supportedDevices` excludes it for long stages). Actually, since all
  requests share one stage, I'll use `supportedDevices` on the stage to make
  long requests only runnable on `pp0`, or use the policy to enforce it.
  
  Better approach: both devices can run any request, but `tp0` is faster for
  short requests (low setup relative to compute) and `pp0` is faster for long
  requests (pipeline parallelism amortizes bubble overhead over many tokens).

- `tp0` (TP-only): speed=40, setupNs=2000 (all-reduce per layer, high but
  flat), bandwidthBytesPerNs=8.
  - duration = 2000 + ceil(bytes/8) + ceil(cu/40)
  - Fast for short requests (cu small, compute dominates, setup amortized over
    few requests).

- `pp0` (TP+PP): speed=30, setupNs=500 (lower per-stage setup), but a pipeline
  bubble penalty: for short requests, the bubble dominates (modeled as extra
  `setupNs` per request that shrinks as cu grows — i.e., `pp0` has a
  `pipelineBubbleNs` that's a fixed overhead per request representing the bubble
  fill cost, which is amortized over longer requests).
  - duration = 500 + bubbleNs + ceil(bytes/8) + ceil(cu/30)
  - where bubbleNs = 3000 (pipeline fill cost, fixed per request).
  - For long requests, bubbleNs is amortized over many tokens (low per-token
    cost); for short requests, it dominates.

**Adaptive policy (policyCallback):**
- If `task.computeUnits < threshold` → route to `tp0` (TP-only, no bubble).
- If `task.computeUnits >= threshold` → route to `pp0` (PP handles long requests
  better despite bubble because compute dominates).

**Comparison:**
- Fixed-TP: always route to `tp0`. Bad for long requests (slow per-request
  latency from lower speed + high setup).
- Fixed-PP: always route to `pp0`. Bad for short requests (bubble overhead
  dominates).
- Adaptive: routes by threshold. Beats both across the mixed workload.

**Workload:** A `trace` workload with mixed request lengths (short and long
requests interleaved), OR a `fixed` workload where we run three separate
runs with different length mixes. Better: use a `bursty` workload where burst
items have varying computeUnits — but since all requests in one workload share
the same stage list, I'll model mixed lengths by using multiple stages or by
running separate experiments with different computeUnits and combining.

  Actually the cleanest approach: use a trace workload with explicit arrival
  times, and model request length variation by having TWO stages with different
  computeUnits — but that makes every request do both stages.

  Best approach: Run the same set of requests against three policies
  (always-tp, always-pp, adaptive), where each request is a single stage with
  a specific computeUnits. Use a `fixed` workload with a single stage per run,
  but run multiple sub-experiments at different cu values and aggregate.

  Even better: use `trace` workload. Each trace entry is one request at a
  specific arrival time. But all requests share the same stage list, so they
  all have the same computeUnits. That doesn't give us mixed lengths in one run.

  The constraint is: all requests in one workload share the same stage list.
  So to get mixed-length requests in ONE run, I need to either:
  1. Run separate runs for short and long and aggregate manually, OR
  2. Use the `supportedDevices` on the stage to force all requests to one
     device (then compare policies across runs).

  I'll go with approach 1: run N short requests and N long requests separately
  under each policy, then combine the per-request latencies into a single
  comparison. This is honest — we're testing whether the routing decision
  minimizes latency per request class.

**Devices/policy/metrics:**
- Devices: `bandwidth_device` tp0 (speed=40, setup=2000, bw=8), `bandwidth_device`
  pp0 (speed=30, setup=500, bw=8) + a `jsDevice` wrapper that adds pipeline
  bubble.
- Wait — pp0's bubble is not expressible with built-in bandwidth_device. I'll
  use a `jsDevice` for pp0 that adds a fixed bubbleNs.
- Policy: `policyCallback` for adaptive; `first_available` for fixed-tp
  (only tp0 in topology); `first_available` for fixed-pp (only pp0 in topology).
  For adaptive, both devices in topology, policyCallback routes by cu threshold.
- Metrics: `latency_p95`, `request_count`, `tasks_by_device`.

**Expected result:**
- Short requests: tp0 faster (no bubble, higher speed).
- Long requests: pp0 faster (bubble amortized, lower setup per token).
- Adaptive: picks tp0 for short, pp0 for long; average latency across mixed
  workload is lower than either fixed strategy.
