---
Title: Intern Guide — Chapters 15, 17, 18, 19 experiment catalog (playbook applied)
Ticket: RESEARCHCTL-005
Status: active
Topics:
    - cpu-gpu-codesign
    - experiments
    - implementation-guide
    - researchctl
    - simulation
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: pkg/codesign/devices/devices.go:bandwidth_device — separate prefill(compute) vs decode(memory) devices
    - Path: pkg/codesign/policies/policies.go
      Note: routing/offload policies underpin R1/P4/A2
    - Path: pkg/codesign/policies/policies.go:routing/offload policies for the disagg + MoE experiments
    - Path: ttmp/2026/07/01/RESEARCHCTL-005--playbook-extract-experiments-from-book-chapters-apply-to-chapters-9-12/playbooks/01-extract-experiments-from-book-chapters.md:The playbook applied here
ExternalSources:
    - /home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/15-chapter-multinode-inference-parallelism-decoding-and-routing-optimiz.md:Chapter 15
    - /home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/17-chapter-scaling-disaggregated-prefill-and-decode-for-inference.md:Chapter 17
    - /home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/18-chapter-advanced-prefill-decode-and-kv-cache-tuning.md:Chapter 18
    - /home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/19-chapter-dynamic-and-adaptive-inference-engine-optimizations.md:Chapter 19
Summary: |
    The experiment-extraction playbook applied to chapters 15, 17, 18, 19 (multinode inference & parallelism; scaling disaggregated prefill/decode; advanced prefill-decode & KV cache; dynamic/adaptive inference). Each quantitative claim is mapped to a codesign primitive, classified runnable-today vs needs-extension, and given a formula-cited hypothesis. Includes a validated disaggregated-prefill/decode goodput experiment.
LastUpdated: 2026-07-01T00:00:00Z
WhatFor: ""
WhenToUse: ""
---


# Intern Guide — Chapters 15, 17, 18, 19 experiment catalog

This document applies the experiment-extraction playbook to the four
inference-serving chapters. These chapters are the most simulatable in the
book because they are about *scheduling and placement* — which devices run
which work, in what order — and the codesign simulator is precisely a
scheduling/placement simulator. Unlike chapters 10–12 (overlap, which needs
the `pipelined_device` extension), most serving concepts map to *topology*
(how many devices, with what cost formulas) and *policy* (which device runs a
stage), both of which are runnable today.

## The catalog

| ID | Chapter | Concept | Runnable today? |
|---|---|---|---|
| D1 | 17 | Disaggregated prefill/decode raises goodput | ✅ validated |
| D2 | 17 | Prefill-pool vs decode-pool sizing (DistServe 2P1D goodput) | ✅ yes |
| D3 | 17 | Latency-first vs throughput-first batching | ✅ yes |
| D4 | 17 | Head-of-line blocking under mixed prompt lengths | ✅ yes |
| R1 | 15/17 | Routing policies (round-robin / least-requests / prefix-aware) | ✅ yes |
| P1 | 15 | Tensor parallelism: split compute across devices | ✅ yes |
| P2 | 15 | Pipeline parallelism: serial stages, pipeline bubbles | ✅ yes |
| P3 | 15 | Data parallelism: replicas raise throughput, not latency | ✅ yes |
| P4 | 15 | Expert parallelism + capacity-factor load balancing | ✅ yes |
| SD1 | 15 | Speculative decoding: k tokens per step | ✅ yes |
| H1 | 18 | Heterogeneous hardware (Splitwise cost win) | ✅ yes |
| H2 | 18 | Phase-specific parallelism (TP for prefill, PP for decode) | ✅ yes |
| A1 | 19 | Adaptive batching (batch size vs latency trade-off) | ✅ yes |
| A2 | 19 | Adaptive parallelism selection by request length | ✅ yes (decision rule) |
| A3 | 18 | Early rejection / admission control preserves goodput | ✅ yes |
| KV1 | 18 | KV cache size by precision/architecture (GQA/MQA) | ✅ yes (analytic) |
| C1 | 18 | KV cache offloading (GPU→CPU→SSD tiers) | ⚠️ extension (tiered device) |
| C2 | 15 | KV handoff transfer cost (NIXL/RDMA vs host-staged) | ⚠️ partial (transfer stage exists; overlap needs pipelined_device) |

These chapters are overwhelmingly **runnable today** (16 of 18). The two
extensions are KV-cache tiering (needs a tiered-storage device) and KV-transfer
*overlap* (needs `pipelined_device`); the *cost* of KV transfer is already
runnable as a transfer stage.

## Chapter 17 — disaggregated prefill/decode (the centerpiece)

### D1 — Disaggregation raises goodput ✅ (validated)

**Claim (ch17).** Colocating prefill and decode on one GPU causes interference
(head-of-line blocking); separating them onto dedicated pools "eliminates
interference" and raises goodput (requests meeting both TTFT and TPOT SLOs).
DistServe reported up to 7.4× more goodput.

**Hypothesis.** When arrivals outpace a single-slot device's service time, a
colocated device backs up (prefill blocks decode). Splitting prefill and decode
onto two devices lets them overlap across requests, lowering p95 latency and
raising goodput.

**Primitives.** Colocated: one `bandwidth_device` running a heavy prefill stage
+ light decode stage serially. Disaggregated: a fast-compute prefill device +
a high-bandwidth decode device, with a KV-transfer stage between them.

**Validated.** `scripts/03-disaggregated-pd.yaml` + `scripts/04-disagg-compare.sh`:

```
variant         latency_p95    goodput_le_30000ns
colocated       34944          32/40
disaggregated    8260          40/40
```

Disaggregated p95 is 4.2× lower; goodput rises from 80% to 100%. The analytic
prediction holds: single-slot service (2088 ns) > arrival interval (1200 ns)
builds a backlog that only disaggregation relieves. This reproduces the
DistServe direction deterministically.

### D2 — Prefill/decode pool sizing ✅

**Claim (ch17).** A 2P1D config (2 prefill GPUs, 1 decode GPU) yields 3.3
goodput RPS/GPU vs 1.6 for colocated. Goodput = min(prefill RPS, decode RPS) /
total GPUs.

**Hypothesis.** Goodput is bounded by the slower pool; the optimal pool ratio
matches the prefill:decode service-time ratio of the workload. Sweep the number
of prefill vs decode devices and confirm goodput peaks when the pools are
balanced for the workload.

**Primitives.** N prefill devices + M decode devices; `min_finish_time`;
measure completed requests within an SLO. Goodput peaks at the balanced ratio.

### D3 — Latency-first vs throughput-first batching ✅

**Claim (ch17).** Latency-first runs batch=1 (low TTFT, low utilization);
throughput-first batches 8–32 (high RPS, added batching delay).

**Hypothesis.** At low load, batch=1 minimizes latency; at high load, larger
batches raise arithmetic intensity and throughput but add queueing latency.
The crossover is a roofline/queueing trade-off.

**Primitives.** One device; vary the workload `count` per "batch" (model a
batch as a single request with scaled computeUnits + bytes) and interarrival.

### D4 — Head-of-line blocking ✅

**Claim (ch17).** A long prompt at the front of a FIFO queue blocks short
prompts behind it, amplifying tail latency.

**Hypothesis.** Under a FIFO policy with variable request sizes, p99 latency
is dominated by the longest request; a shortest-job-first or class-based
policy tightens the tail.

**Primitives.** Variable-compute workload; `first_available` (FIFO) vs a
priority policy (extension: a `shortest_job_first` policy). Even with FIFO, the
*effect* is visible: mix one heavy request among light ones and observe the
light requests' latency spike.

## Chapter 15 — parallelism and routing

### P1/P2/P3 — Tensor / pipeline / data parallelism ✅

**Claims (ch15).** TP splits a layer across GPUs (near-linear speedup on
compute-bound layers, all-reduce cost). PP splits layers across GPUs (memory
scaling, pipeline bubbles on single-token decode). DP replicates the model
(throughput scales ~linearly, no per-query latency gain, N× memory).

**Hypotheses (each).**
- TP: splitting a stage's computeUnits across N devices lowers per-request
  latency ~N× (minus sync cost), because each device does 1/N the compute.
- PP: serial pipeline stages add latency per request but let multiple requests
  overlap across stages (throughput up); bubbles appear at low concurrency.
- DP: N replicas raise aggregate completed requests ~N× but each request's
  latency is unchanged (it runs on one replica).

**Primitives.** All expressible today: TP = N devices each running the stage
(model by dividing computeUnits, add a sync stage); PP = serial stages on
different devices; DP = N identical devices + a spreading policy.

### P4 — Expert parallelism + capacity factor ✅

**Claim (ch15).** EP routes each token to 1–2 experts on different GPUs
(all-to-all comm). A capacity factor (e.g. 1.2) caps tokens per expert;
overflow reroutes. Imbalance (hot expert) stalls the layer.

**Hypothesis.** With uneven routing, one expert device saturates (its
`BusyUntilNS` grows) while others idle, raising p95 latency; a capacity-factor
policy that reroutes overflow to a second-choice device lowers p95.

**Primitives.** Multiple "expert" devices; a routing policy (the
`prefer_accel_unless_small` policy is a size-threshold router; a dedicated
`capacity_factor` policy is a small extension but the *effect* is runnable by
comparing even vs skewed `supportedDevices` assignments).

### SD1 — Speculative decoding ✅

**Claim (ch15).** A draft model proposes k tokens; the target verifies all k
in one pass. ~2× speedup in practice; theoretical k×.

**Hypothesis.** Modeling decode as k tokens per "step" (one decode stage does
k× the computeUnits but runs once per k tokens) reduces the number of serial
steps by ~k, lowering end-to-end latency — provided the acceptance rate is
high (few discarded drafts).

**Primitives.** One device; compare 1-token-per-step vs k-tokens-per-step
(scaled computeUnits). Latency per token drops ~k× at high acceptance.

### R1 — Routing policies ✅

**Claim (ch15/17).** Round-robin, least-requests, prefix-aware, KV-aware
routing each trade off load balance vs cache locality.

**Hypothesis.** Least-requests minimizes max queue depth (lowest p95 under
uniform load); prefix-aware raises cache hits (lower TTFT for repeated
prefixes) but can imbalance. Each policy's effect is a distinct metric profile.

**Primitives.** Multiple decode devices; vary policy. Prefix-aware needs a
"cache hit reduces bytesIn" rule (extension or modeled by halving bytesIn for
matched requests).

## Chapter 18 — heterogeneous hardware & KV cache

### H1 — Heterogeneous hardware cost win ✅

**Claim (ch18).** Splitwise: compute-optimized GPUs for prefill + memory-
optimized GPUs for decode gives "2.35× more throughput for the same cost and
power" vs homogeneous.

**Hypothesis.** Matching each phase to the device it stresses (prefill→high
compute rate, decode→high bandwidth rate) yields higher goodput per "cost
unit" than a homogeneous pool, because each device is used where it is most
efficient.

**Primitives.** Two device profiles (high-speed/low-bw for prefill;
low-speed/high-bw for decode) vs a homogeneous mid device. Cost = sum of a
per-device "cost" attribute; goodput/cost is the metric. Fully runnable today.

### H2 — Phase-specific parallelism ✅

**Claim (ch18).** Use TP for prefill (amortizes sync over many tokens) and
PP/TP=1 for decode (avoids bubbles on single-token steps).

**Hypothesis.** A disaggregated run with TP-style prefill devices + single-
device decode outperforms a fixed-parallelism run, because the decode phase
avoids the cross-device sync that hurts single-token latency.

**Primitives.** Combine P1 (TP prefill) and P2 (PP/serial decode) across two
pools. Runnable today as topology + policy.

### A3 — Early rejection / admission control ✅

**Claim (ch18).** Mooncake: if predicted load would breach the SLO, reject
fast ("too busy") rather than queue and miss the deadline — preserves goodput
for accepted requests.

**Hypothesis.** Under overload, rejecting requests that would miss the SLO
keeps accepted-request p95 within target, vs unbounded queueing where everyone
misses. Goodput(accepted) stays high; total offered load is shed.

**Primitives.** A workload where arrivals exceed capacity; compare "accept all"
(goodput collapses as queue grows) vs a capacity-capping policy (extension:
`admission_control` policy, but the *effect* is runnable by limiting
`workload.count` / interarrival to represent the cap).

### KV1 — KV cache size by precision/architecture ✅ (analytic)

**Claim (ch18).** `bytes_per_token = 2 × n_layers × n_kv_heads × head_dim ×
bytes_per_element`. GQA (8 heads) ≈ 0.67 GB vs MHA ≈ 3.36 GB at 4096 tokens;
FP8 halves it again.

**This is a pure analytic experiment** (a formula evaluation), not a
simulation. It is the input that sizes the `bytesIn`/`bytesOut` of the KV-
transfer stage in D1/D2/C2. Record the table; no run needed.

### C1/C2 — KV tiering and transfer overlap ⚠️

**Claims (ch18).** KV offload to CPU/SSD tiers (paging); NIXL RDMA transfer
overlaps with compute.

**Why extension.** KV *tiering* needs a tiered-storage device (GPU→CPU→SSD
latency hierarchy). KV *transfer overlap* needs `pipelined_device` (the same
overlap boundary as ch10/11). The *cost* of a transfer is already a runnable
transfer stage; only the overlap and tiering are extensions.

## Chapter 19 — dynamic/adaptive inference

### A1 — Adaptive batching ✅

**Claim (ch19).** Dynamically adjust batch size by load: large batch at peak
(throughput), batch=1 at low load (latency). SARATHI chunked prefill gives
~1.3–1.9× over naive scheduling.

**Hypothesis.** A policy that scales batch size with observed load holds p95
latency low at low load while raising throughput at high load — strictly
dominating a fixed batch size across the load range.

**Primitives.** One device; vary interarrival (load) across runs at fixed
batch sizes {1, 8, 32} and confirm the adaptive choice (pick batch by load)
beats any single fixed batch on the latency/throughput Pareto frontier.

### A2 — Adaptive parallelism selection ✅ (decision rule)

**Claim (ch19).** Route long prompts to a TP+PP instance (avoid OOM, hide
sync over many tokens); route short prompts to a TP-only instance (avoid
pipeline bubbles).

**Hypothesis.** A decision rule over request length picks the parallelism that
minimizes latency per request class; this beats a single fixed parallelism.

**Primitives.** Two device pools (TP-style and PP-style); a routing policy on
request computeUnits. The decision rule (ch19's `choose_worker_pool`
pseudocode) is directly expressible as a size-threshold policy.

## Decision records

**DR-1: Serving chapters map to topology + policy, not new device formulas.**
Unlike ch9 (cost formulas) or ch10 (overlap), serving concepts are about
*placement and scheduling*, which the simulator already expresses via topology
and policy. Hence 16/18 experiments are runnable today. *Accepted.*

**DR-2: Goodput is the right metric for serving experiments.** Latency alone
hides the throughput dimension; goodput (requests meeting an SLO) captures the
trade-off the chapters actually make. Derive it from the event stream
(`request_completed` with `latencyNs ≤ SLO`). *Accepted.*

**DR-3: Model the effect, not the mechanism, for hardware features.** CUDA
Graphs (ch12) and NIXL RDMA (ch18) are modeled by their measurable effect
(launch overhead = `setupNs`; transfer = a transfer stage), not by simulating
the hardware. This keeps serving experiments runnable without extensions.
*Accepted.*

## How to run the validated experiment (D1)

```bash
cd ~/workspaces/2026-06-30/benchmark-cpu-inference/researchctl
GOWORK=off go build -o /tmp/researchctl ./cmd/researchctl
T=ttmp/2026/07/01/RESEARCHCTL-005--playbook-extract-experiments-from-book-chapters-apply-to-chapters-9-12
bash "$T/scripts/04-disagg-compare.sh" /tmp/researchctl
```

Expected: colocated p95 ≈ 34944 ns, disaggregated p95 ≈ 8260 ns; goodput 32/40
vs 40/40. Matches the analytic prediction (backlog relived by disaggregation).

## Risks and open questions

- The single-slot device model means "concurrency" is modeled by multiple
  devices, not by multiple slots on one device. Experiments that hinge on
  *intra-device* concurrency (continuous batching within one GPU) need the
  `multi_slot_device` to be fully faithful.
- Speculative decoding (SD1) models the *throughput* effect, not the
  acceptance/rejection dynamics; a stochastic workload (E1 from RESEARCHCTL-003)
  would model acceptance-rate variance.
- KV transfer overlap (C2) is the one serving experiment blocked on
  `pipelined_device`.

## References

- Playbook: `playbooks/01-extract-experiments-from-book-chapters.md`
- Diary: `reference/01-investigation-diary.md`
- ch9-12 catalog: `design-doc/01-chapters-9-12-experiment-catalog.md`
- Validated experiments: `scripts/03-disaggregated-pd.yaml`, `scripts/04-disagg-compare.sh`
- Extension device types: RESEARCHCTL-003 `03-requested-codesign-api-extensions.md`
- Source chapters: `/home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/{15,17,18,19}-chapter-*.md`
