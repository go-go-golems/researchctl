# ch18 — Advanced Prefill/Decode and KV-Cache Tuning: Experiment Design

## Overview

Chapter 18 covers heterogeneous hardware for prefill/decode phases, phase-specific
parallelism, admission control under overload, KV cache sizing, and KV-cache tiering
/ transfer. The experiments below are drawn from the RESEARCHCTL-005 catalog
(doc 02, sections H1, H2, A3, KV1, C1/C2).

## Experiments

### H1 — Heterogeneous hardware cost win (Splitwise)

- **Catalog ID:** H1
- **Book claim (ch18):** Compute-optimized GPUs for prefill + memory-optimized
  GPUs for decode gives ~2.35× more throughput for the same cost and power vs
  a homogeneous pool.
- **Hypothesis:** Matching each phase to the device it stresses (prefill → high
  compute rate, decode → high bandwidth rate) yields higher goodput per cost
  unit than a homogeneous pool of mid-range devices.
- **Devices:** Heterogeneous: `bandwidth_device` with high speed / low bandwidth
  (prefill) + `bandwidth_device` with low speed / high bandwidth (decode).
  Homogeneous: two `bandwidth_device` with mid speed / mid bandwidth.
- **Workload:** Poisson arrivals (count=40, meanInterarrivalNs=1000, seed=42).
  Each request has a heavy prefill stage (high computeUnits, moderate bytes)
  routed to prefill devices, then a light decode stage (low compute, high
  bytes) routed to decode devices.
- **Policy:** `min_finish_time` for phase routing (supportedDevices restricts
  prefill to prefill-class, decode to decode-class).
- **Metrics:** goodput (callback metric, SLO=50000ns), latency_p95,
  device_utilization.
- **Cost normalization:** Assign a `cost` attribute per device; report
  goodput/cost.
- **Expected:** Heterogeneous goodput/cost > homogeneous goodput/cost.
- **Built-ins suffice?** Yes — built-in `bandwidth_device` with different
  configs models the hardware profiles.

### H2 — Phase-specific parallelism (TP for prefill, PP for decode)

- **Catalog ID:** H2
- **Book claim (ch18):** Use TP for prefill (amortizes sync over many tokens)
  and PP/TP=1 for decode (avoids bubbles on single-token steps).
- **Hypothesis:** A disaggregated run with TP-style prefill (split compute
  across N devices) + single-device decode outperforms a fixed-parallelism
  (uniform TP or uniform single) run, because decode avoids cross-device sync.
- **Devices:** TP-prefill: 2 devices each with half the computeUnits. PP-decode:
  serial stages on 1 device. Baseline: uniform single device doing both phases.
- **Workload:** Poisson arrivals, two-stage requests (prefill + decode).
- **Policy:** `min_finish_time` with supportedDevices.
- **Metrics:** latency_p95, goodput (SLO=50000ns), tasks_by_device.
- **Expected:** TP-prefill + single-decode lower latency than uniform single.
- **Built-ins suffice?** Yes — topology + supportedDevices expresses TP and PP.

### A3 — Early rejection / admission control preserves goodput

- **Catalog ID:** A3
- **Book claim (ch18):** If predicted load would breach the SLO, reject fast
  ("too busy") rather than queue and miss the deadline — preserves goodput for
  accepted requests.
- **Hypothesis:** Under overload (arrival rate > service rate), accept-all
  causes latency to collapse (queue builds, p95 explodes, goodput → 0). An
  admission-control `policyCallback` that rejects requests when the device is
  busy keeps accepted-request p95 bounded and preserves goodput(accepted).
- **Devices:** Single `bandwidth_device` (speed=10, bw=4, setupNs=200).
- **Workload:** Poisson (count=80, meanInterarrivalNs=400, seed=7) — arrival
  rate exceeds single-slot service.
- **Policy (accept-all):** `first_available` (processes everything in order).
- **Policy (admission):** `policyCallback` that rejects (routes to a no-op
  "reject" device with near-zero duration) when the primary device's
  BusyUntilNS exceeds a threshold.
- **Metrics:** latency_p95, goodput (SLO=80000ns), request_count.
- **Expected:** Accept-all p95 >> admission p95; admission goodput(accepted) > 0
  while accept-all goodput collapses.
- **Built-ins suffice?** Yes — `policyCallback` is the mechanism.

### KV1 — KV cache size by precision/architecture (analytic)

- **Catalog ID:** KV1
- **Book claim (ch18):** `bytes_per_token = 2 × n_layers × n_kv_heads ×
  head_dim × bytes_per_element`. GQA (8 heads) ≈ 0.67 GB vs MHA ≈ 3.36 GB at
  4096 tokens; FP8 halves it again.
- **Hypothesis:** The formula correctly predicts that GQA reduces KV cache by
  n_kv_heads_mha/n_kv_heads_gqa and FP8 halves it again.
- **Implementation:** Pure JS computation. No simulation run. Compute and
  print a table for several configurations (MHA vs GQA vs MQA × FP16 vs FP8).
- **Expected:** MHA FP16 > GQA FP16 > MQA FP16; each FP8 = half of FP16.
- **Built-ins suffice?** Yes — pure computation, no codesign API needed.

### C1/C2 — KV tiering and KV handoff transfer cost

- **Catalog IDs:** C1, C2
- **Book claims (ch18):** C1: KV offload to CPU/SSD tiers (paging, decreasing
  bandwidth). C2: NIXL RDMA transfer overlaps with compute; host-staged does
  not.
- **Hypothesis (C1):** A serial multi-stage model (GPU→CPU→SSD) with decreasing
  per-stage bandwidth shows cumulative latency growing with tier depth; the
  GPU-only (no offload) baseline has the lowest latency but assumes infinite
  GPU capacity.
- **Hypothesis (C2):** The *cost* of a KV handoff is a transfer stage whose
  duration depends on bandwidth. RDMA (high bw) has lower transfer cost than
  host-staged (lower bw). The *overlap* benefit (transfer hidden behind
  compute) requires `pipelinedDevice`; the *cost* comparison is serial and
  runnable today.
- **Devices (C1):** Three runs: GPU-only (1 stage), GPU→CPU (2 serial stages,
  second lower bw), GPU→CPU→SSD (3 serial stages, third lower bw).
- **Devices (C2):** Two runs: RDMA handoff (bandwidth_device, bw=32) vs
  host-staged (bandwidth_device, bw=4). Plus a pipelinedDevice variant for the
  overlap comparison.
- **Workload:** Fixed, single request, KV-transfer stage (bytesIn=KV cache
  size).
- **Metrics:** latency_p95, task_time_by_device.
- **Expected (C1):** Latency: GPU-only < GPU→CPU < GPU→CPU→SSD.
- **Expected (C2):** RDMA transfer < host-staged; pipelined overlap < serial
  for both.
- **Built-ins suffice?** C1 cost: yes. C2 cost: yes. C2 overlap: needs
  `pipelinedDevice` from lib — available, so implemented. True tiering
  (auto-eviction policy) needs a future extension; we implement the serial-stage
  cost model and note the limitation.
