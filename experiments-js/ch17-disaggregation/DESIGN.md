# Design: ch17 — Scaling disaggregated prefill and decode for inference

Book: *AI Systems Performance Engineering* (Fregly, O'Reilly 2025), Chapter 17.
Catalog: RESEARCHCTL-005 doc02, experiments D1–D4. This directory currently implements D1–D3; D4 is retained as a deferred design note.

## Experiment list

### D1 — Disaggregated prefill/decode raises goodput ✅

**Claim (ch17).** Colocating prefill and decode on one GPU causes interference
(head-of-line blocking); separating them onto dedicated pools eliminates
interference and raises goodput. DistServe reported up to 7.4× more goodput.

**Hypothesis.** When arrivals outpace a single-slot device's service time, a
colocated device backs up (prefill blocks decode). Splitting prefill and decode
onto two devices lets them overlap across requests, lowering p95 latency and
raising goodput.

**Model.**
- Colocated: one `bandwidth_device` running a heavy prefill stage (high
  computeUnits) + a light decode stage (low computeUnits) serially. Single
  device, single slot → backlog under load.
- Disaggregated: a fast-compute prefill `bandwidth_device` + a high-bandwidth
  decode `bandwidth_device`, with a small KV-transfer stage between them. Two
  devices → stages overlap across requests.
- Workload: `poisson`, count=40, meanInterarrivalNs chosen so arrival rate
  exceeds the colocated single-slot service time (arrivals build a backlog).

**Metrics.** p95 latency (built-in), goodput via `goodputMetric({sloNs})` from
`lib/metrics.js`, request count.

**Expected.** Colocated p95 >> disaggregated p95 (factor ~4×). Goodput rises
from partial (SLO misses) to full (all requests meet SLO).

**Devices.** Built-in `bandwidth_device` only. No jsDevice needed.

---

### D2 — Prefill-pool vs decode-pool sizing (DistServe 2P1D) ✅

**Claim (ch17).** A 2P1D config (2 prefill GPUs, 1 decode GPU) yields 3.3
goodput RPS/GPU vs 1.6 for colocated. Goodput = min(prefill RPS, decode RPS) /
total GPUs.

**Hypothesis.** Goodput is bounded by the slower pool; the optimal pool ratio
matches the prefill:decode service-time ratio of the workload. Sweeping the
number of prefill vs decode devices shows goodput peaks at the balanced ratio
and is limited by whichever pool is under-provisioned.

**Model.** N prefill `bandwidth_device`s + M decode `bandwidth_device`s with
serial stages (prefill → KV transfer → decode). The first stage
(`supportedDevices: prefill pool`) and the third stage
(`supportedDevices: decode pool`) are separated by a small KV-transfer stage
that can run on either pool. `min_finish_time` policy so each pool load-
balances internally. Sweep N:M ratios.

**Metrics.** Goodput (goodputMetric), p95 latency, device utilization.

**Expected.** Goodput peaks when prefill and decode pools are balanced for the
workload's service-time ratio. Under-provisioning prefill (low N) starves
decode; under-provisioning decode (low M) backs up the decode pool.

**Devices.** Built-in `bandwidth_device`. No jsDevice needed.

---

### D3 — Latency-first vs throughput-first batching ✅

**Claim (ch17).** Latency-first runs batch=1 (low TTFT, low utilization);
throughput-first batches 8–32 (high RPS, added batching delay).

**Hypothesis.** At low load, batch=1 minimizes latency; at high load, larger
batches raise throughput (more compute per memory load = higher arithmetic
intensity) but add queueing latency. The crossover is a roofline/queueing
trade-off.

**Model.** One `bandwidth_device`. Model a batch of size B as a single request
with `computeUnits = B × perRequestCU` and `bytesIn = perRequestBytes` (shared
weights loaded once, amortized over B). Sweep batch sizes B = 1, 2, 4, 8, 16
and interarrival rates (low load vs high load). At low load (large
interarrival), small B wins on latency. At high load (small interarrival),
large B wins on throughput.

**Metrics.** p95 latency per request, throughput (throughputMetric from
lib/metrics.js), device utilization.

**Expected.** Latency-first (B=1): lowest p95 at low load, but throughput-limited
at high load. Throughput-first (B=16): high throughput but high latency at low
load (batching delay). Crossover where the larger batch's amortization payoff
exceeds its queueing cost.

**Devices.** Built-in `bandwidth_device`. No jsDevice needed.

---

### D4 — Head-of-line blocking under mixed prompt lengths (deferred)

**Claim (ch17).** A long prompt at the front of a FIFO queue blocks short
prompts behind it, amplifying tail latency.

**Hypothesis.** Under a FIFO policy (`first_available`) with variable request
sizes, p99 latency is dominated by the longest request blocking the queue. A
shortest-job-first policy (`policyCallback`) that picks the candidate with
smallest `computeUnits` tightens the p99 tail by reordering.

**Model.** Two `bandwidth_device` devices. Variable-compute workload: a `trace`
workload with explicit arrival timestamps, mixing heavy requests (high
computeUnits) and light requests (low computeUnits) so the heavy ones arrive
first. Compare `first_available` (FIFO) vs `policyCallback` implementing SJF
(selects the compatible device whose current task has the smallest
computeUnits — effectively reorders by picking the least-loaded device for
the smallest task).

Actually: the simulator processes requests in arrival order (one at a time,
serial stages), so the *queueing order* is determined by arrival. The
`policyCallback` cannot reorder the request queue — it picks which *device*
runs a task, not which *request* runs next. So SJF as a policyCallback does
not reorder requests; it reorders device assignment.

**Corrected approach.** The HoL blocking effect in this simulator manifests
when a single device has a FIFO backlog: a heavy request occupies the device
and subsequent light requests wait. With two devices, `first_available`
routes all to the first device (FIFO), while `min_finish_time` routes to the
least-loaded, which partially mitigates HoL. The `policyCallback` implementing
SJF will pick the device with the earliest `BusyUntilNS` for small tasks and
let large tasks go to whichever device finishes first — effectively
load-balancing by task size. This is not true SJF (request reordering), but it
demonstrates the *effect* of smarter scheduling on tail latency.

**Metrics.** p95 latency, p99 latency (tailLatencyMetric from lib/metrics.js),
request count.

**Expected.** `first_available` (FIFO, one device gets all the load): high p99
due to HoL. `min_finish_time` (load-balanced): lower p99. `policyCallback` SJF
(prioritize light tasks to the fastest-free device): lowest p99, especially
when a heavy request is in the queue.

**Devices.** Built-in `bandwidth_device`. Uses `policyCallback` for SJF.

---

## Shared parameters

- Prefill device: speed=20, bandwidth=8, setupNs=500 (compute-heavy: high speed)
- Decode device: speed=5, bandwidth=16, setupNs=200 (memory-heavy: high bw)
- KV transfer stage: computeUnits=0, bytesIn=200, bytesOut=200
- SLO for goodput: 30000 ns (p95 must be ≤ 30000 ns to count as goodput)
- All workloads use `poisson` with a fixed `seed` for determinism
