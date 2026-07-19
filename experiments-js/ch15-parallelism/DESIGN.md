# Design: ch15 — Multinode inference parallelism, decoding, and routing

Book: *AI Systems Performance Engineering* (Fregly, O'Reilly 2025), Chapter 15.
Catalog: RESEARCHCTL-005 doc02, experiments P1–P4, SD1, R1.

## Experiment list

### P1 — Tensor parallelism (split compute across devices)

**Claim.** TP splits a layer's matrices across N GPUs for near-linear speedup on
compute-bound layers, at the cost of an all-reduce synchronization.

**Hypothesis.** Splitting a stage's computeUnits across N shards lowers per-
request latency approximately N× (each shard does 1/N the compute), minus an
all-reduce sync stage whose cost grows with N. The net speedup is highest when
the layer is compute-bound (sync is a small fraction) and lowest when memory-
bound (sync adds transfer).

**Model.** One bandwidth_device. Baseline: 1 stage with full computeUnits C and
bytesIn B. TP=N: 2 serial stages — stage "tp" with computeUnits C/N (the
parallel shard's effective compute time) and stage "ar" (all-reduce) with
computeUnits 0 and bytesIn = B_sync (the communication volume, scaling with N).
Sweep N = 1, 2, 4. Two device regimes: compute-bound (high AI) and memory-bound
(low AI).

**Expected.** Speedup approaches N when compute-bound and setupNs is small;
speedup is lower when memory-bound because the all-reduce adds transfer time.

**Devices.** Built-in bandwidth_device only. No jsDevice needed.

### P2 — Pipeline parallelism (serial stages, pipeline bubbles)

**Claim.** PP assigns different layers to different GPUs for memory scaling.
Single-token decode shows pipeline bubbles (devices idle waiting for the
previous stage). With enough concurrent requests, stages overlap across
requests and throughput rises.

**Hypothesis.** A K-stage pipeline on K devices has the same per-request
latency as a single device (K × C/K = C), but higher throughput because K
devices process different requests concurrently. At low request count (low
concurrency), pipeline bubbles make throughput worse (devices idle). At high
concurrency, throughput approaches K× the single-device rate.

**Model.** K=1 (1 device, 1 stage, computeUnits C) vs K=4 (4 devices, 4 serial
stages each C/4, supportedDevices force each stage to its device). Poisson
workload, count=200, varied meanInterarrivalNs to sweep concurrency. Metrics:
p95 latency, throughput, device utilization (to show bubbles/idle).

**Expected.** K=4 throughput > K=1 at high concurrency; K=4 utilization is
lower at low concurrency (bubbles). Per-request latency similar for both.

**Devices.** Built-in bandwidth_device. No jsDevice.

### P3 — Data parallelism (replicas raise throughput, not latency)

**Claim.** DP replicates the entire model. N replicas raise aggregate throughput
~N× but each request's latency is unchanged (it runs on one replica). Memory
cost is N×.

**Hypothesis.** N identical replicas with round_robin policy complete ~N× more
requests per unit time than one replica, while per-request p95 latency stays
constant (each request does the same work on the same type of device).

**Model.** N = 1, 2, 4 identical bandwidth_device replicas, round_robin policy.
Poisson workload, count=200, meanInterarrivalNs chosen so queuing occurs (arrival
rate > single-device service rate). Metrics: throughput, p95 latency, p99 latency.

**Expected.** Throughput scales ~N×. p95 latency unchanged or slightly improved
(less queuing with more replicas).

**Devices.** Built-in bandwidth_device. No jsDevice.

### P4 — Expert parallelism + capacity-factor load balancing

**Claim.** EP routes each token to 1–2 experts on different GPUs. A capacity
factor (e.g. 1.2) caps tokens per expert; overflow reroutes. Imbalance (hot
expert) stalls the layer.

**Hypothesis.** With uneven routing, one expert device saturates (BusyUntilNS
grows) while others idle, raising p95 latency. A capacity-factor policy that
reroutes overflow to a less-loaded expert lowers p95 by spreading load.

**Model.** 4 expert bandwidth_device replicas. A policyCallback implements
routing: (a) "skewed" — 80% of requests routed to expert0, 20% spread; (b)
"even" — round-robin; (c) "capacity-factor" — route to preferred expert unless
its BusyUntilNS exceeds a threshold (the capacity factor), then reroute to the
least-loaded. Poisson workload, count=200. Metrics: p95, p99, tasks_by_device.

**Expected.** Skewed: expert0 has ~80% of tasks, high p95. Even: all experts
~25%, lower p95. Capacity-factor: skew reduced, p95 between even and skewed.

**Devices.** Built-in bandwidth_device + policyCallback for routing. No jsDevice.

### SD1 — Speculative decoding

**Claim.** A draft model proposes k tokens; the target verifies all k in one
pass. ~2× speedup in practice; theoretical k× when acceptance is high.

**Hypothesis.** Modeling decode as k tokens per step (one stage does k×
computeUnits but runs once per k tokens) reduces the number of serial steps by
~k, lowering end-to-end latency. The speedup is largest when per-step overhead
(setupNs) dominates and vanishes when compute dominates.

**Model.** Total tokens T = 100. Baseline: count=T, each request computeUnits=CU,
setupNs=S on a bandwidth_device. Speculative k: count=T/k, each request
computeUnits=k×CU, setupNs=S. Both on the same single device, interarrivalNs=0
(serial execution). Sweep k = 1, 2, 4, 8 and setupNs = 0, 100, 500, 1000. Metric:
total makespan (last event timestamp). Speedup = baseline_makespan / spec_makespan.

**Expected.** At setupNs=0, speedup ≈ 1.0 (no overhead to amortize). At
setupNs=1000, speedup approaches k (overhead is k× amortized). Intermediate
setupNs gives intermediate speedup.

**Devices.** Built-in bandwidth_device. No jsDevice.

### R1 — Routing policies

**Claim.** Round-robin, least-requests, prefix-aware, KV-aware routing each
trade off load balance vs cache locality.

**Hypothesis.** Under uniform Poisson load across multiple replicas:
first_available (always picks device0) saturates device0 → worst p95;
round_robin distributes evenly but ignores load → moderate p95;
min_finish_time (least-requests, picks earliest-finish device) → best p95.

**Model.** 4 bandwidth_device replicas. Poisson workload, count=200,
meanInterarrivalNs=50 (arrival rate > single-device service rate, so queuing
occurs). Compare policies: first_available, round_robin, min_finish_time.
Metrics: p95, p99 (tail), tasks_by_device, throughput.

**Expected.** first_available: device0 overloaded, high p95. round_robin: even
distribution, moderate p95. min_finish_time: load-aware, lowest p95.

**Devices.** Built-in bandwidth_device. No jsDevice.
