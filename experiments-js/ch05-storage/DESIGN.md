# Design: Chapters 5-8 Codesign Experiments

## Overview

This document describes the codesign experiments for chapters 5-8 of *AI
Systems Performance Engineering* (Fregly, O'Reilly 2025). The experiments
cover the storage/data pipeline, the roofline model, memory access patterns,
and warp divergence. Each experiment is implemented as a standalone JS file
run through the xgoja host `./dist/researchctl-jsverbs run`.

Experiments E1-E7 use built-in devices (`simple_device`, `bandwidth_device`)
and built-in policies. Experiments E9-E11 use lib `jsDevice` callbacks
(`accessPatternDevice`, `divergenceDevice`, `pipelinedDevice`) to model cost
formulas the built-ins cannot express.

## Experiment list

### E1 — Roofline / arithmetic intensity sweep (ch6) — RUNNABLE

- **Claim:** A kernel's arithmetic intensity determines whether it is
  memory-bound or compute-bound. The ridge point is where transfer time
  equals compute time.
- **Hypothesis:** Sweeping computeUnits against a fixed bytesIn on a single
  `bandwidth_device` produces a regime flip at AI = speed/bandwidthBytesPerNs.
- **Devices:** One `bandwidth_device` (speed=20, bw=8, ridge at AI=2.5).
- **Workload:** fixed, count=50, interarrivalNs=0, single stage.
- **Metrics:** latency_p95, tasks_by_device (sanity).
- **Expected:** regime flips from memory-bound to compute-bound between
  AI=2 and AI=4, straddling the ridge at 2.5.

### E2 — Offload break-even threshold (ch5/15) — RUNNABLE

- **Claim:** Below some problem size, GPU launch overhead makes the CPU
  faster; above it, the GPU's compute rate wins.
- **Hypothesis:** `prefer_accel_unless_small` with threshold T routes small
  tasks to CPU and large tasks to GPU. `tasks_by_device` flips from
  CPU-majority to GPU-majority as computeUnits crosses T.
- **Devices:** `cpu0` (simple_device speed=1) + `gpu0` (bandwidth_device
  speed=10, setupNs=500).
- **Workload:** fixed, count=50, interarrivalNs=100, single stage with
  supportedDevices [cpu0, gpu0].
- **Metrics:** latency_p95, tasks_by_device.
- **Expected:** At low computeUnits, CPU handles most tasks (lower latency).
  At high computeUnits, GPU handles most tasks. The break-even is where the
  split transitions.

### E3 — Storage pipeline feeding a GPU + starvation (ch5) — RUNNABLE

- **Claim:** If storage cannot supply data fast enough, the GPU starves and
  effective throughput plateaus.
- **Hypothesis:** When storage bandwidth is below the GPU demand rate,
  latency is dominated by the transfer (load) stage and throughput plateaus
  as storage bandwidth increases.
- **Devices:** `storage0` (bandwidth_device, low bw) + `gpu0` (bandwidth_device,
  high speed). Two serial stages: `load` (supportedDevices: [storage0]) then
  `infer` (supportedDevices: [gpu0]).
- **Workload:** fixed, count=50, interarrivalNs=0.
- **Metrics:** latency_p95, tasks_by_device, device_utilization.
- **Expected:** At low storage bw, latency is high (transfer-dominated). As
  bw increases, latency drops and GPU utilization rises until the GPU compute
  becomes the bottleneck.

### E4 — GDS: removing the host-memory bounce (ch5) — RUNNABLE

- **Claim:** Without GDS, storage→GPU goes storage→host→GPU (extra hop).
  With GDS, storage→GPU directly, ~20% throughput gain.
- **Hypothesis:** A 3-stage path (storage→host→gpu) has higher latency than a
  2-stage path (storage→gpu) because of the extra host-memory transfer. The
  difference is the simulated GDS uplift.
- **Devices:** `storage0`, `host0`, `gpu0` (all bandwidth_device). Without-GDS:
  stages load(storage0)→bounce(host0)→infer(gpu0). With-GDS: stages
  load(storage0)→infer(gpu0).
- **Workload:** fixed, count=50, interarrivalNs=0.
- **Metrics:** latency_p95.
- **Expected:** Without-GDS latency > With-GDS latency. The delta is the
  host-bounce cost.

### E5 — Compression trade-off (ch5) — RUNNABLE

- **Claim:** Compressed data reduces transfer bytes but adds decompression
  compute. It pays off when memory-bound, hurts when compute-bound.
- **Hypothesis:** At low AI (memory-bound), halving bytesIn while adding
  decompression compute lowers latency. At high AI (compute-bound), the extra
  compute raises latency. There is a crossover at the roofline ridge.
- **Devices:** One `bandwidth_device` (speed=20, bw=8, ridge at AI=2.5).
- **Workload:** Two variants per AI point: uncompressed (bytesIn=1000,
  computeUnits=cu) vs compressed (bytesIn=500, computeUnits=cu+200).
- **Metrics:** latency_p95.
- **Expected:** Compressed wins below the ridge (memory-bound), loses above
  (compute-bound). Crossover near AI=2.5.

### E6 — Policy comparison (ch5) — RUNNABLE

- **Claim:** Different scheduling policies produce different offload splits
  and latency under the same hardware.
- **Hypothesis:** `min_finish_time` achieves the lowest p95 because it routes
  each task to the device that finishes soonest. `round_robin` spreads load
  but may route large tasks to the CPU. `first_available` is a weak baseline.
- **Devices:** `cpu0` (simple_device speed=1) + `gpu0` (bandwidth_device
  speed=10, setupNs=500).
- **Workload:** fixed, count=50, interarrivalNs=100, computeUnits=5000.
- **Metrics:** latency_p95, tasks_by_device.
- **Expected:** min_finish_time < first_available ≤ round_robin in p95.
  tasks_by_device shows the offload split for each policy.

### E7 — Aggregate bandwidth via striping (ch5) — RUNNABLE

- **Claim:** Striping a file across N storage devices multiplies aggregate
  read bandwidth.
- **Hypothesis:** Adding N parallel storage devices with `min_finish_time`
  scales completed-task throughput roughly linearly until the GPU compute
  stage becomes the bottleneck.
- **Devices:** 1, 2, 4 `storageN` (bandwidth_device, bw=4) + `gpu0`
  (bandwidth_device speed=20). Two-stage: load(storageN) → infer(gpu0).
- **Workload:** fixed, count=50, interarrivalNs=0.
- **Metrics:** latency_p95, request_count, tasks_by_device, device_utilization.
- **Expected:** Throughput increases with storage device count, plateauing
  when GPU compute saturates.

### E9 — Coalesced vs strided/random access (ch7) — EXTENSION via lib

- **Claim:** Coalesced warp loads produce one wide transaction; strided/random
  loads waste bandwidth with many small transactions.
- **Hypothesis:** Inflating effective bytes by a waste factor (coalesced=1,
  strided≈stride, random=4x) raises transfer time and lowers throughput
  proportionally.
- **Devices:** `accessPatternDevice` from lib/devices.js (speed=20, bw=8).
- **Workload:** fixed, count=50, interarrivalNs=0, stage with accessPattern
  and stride metadata.
- **Metrics:** latency_p95, device_utilization.
- **Expected:** Latency: coalesced < strided < random. Throughput inversely
  proportional to waste factor.

### E10 — Warp divergence penalty (ch8) — EXTENSION via lib

- **Claim:** Warp divergence serializes branch paths, multiplying effective
  work. Removing one divergent branch can ~2x throughput.
- **Hypothesis:** Scaling computeUnits by a divergenceFactor [1, 2, 4] raises
  compute time linearly and halves throughput at factor 2.
- **Devices:** `divergenceDevice` from lib/devices.js (speed=20).
- **Workload:** fixed, count=50, interarrivalNs=0, stage with
  divergenceFactor metadata.
- **Metrics:** latency_p95, device_utilization.
- **Expected:** Latency scales linearly with divergenceFactor. Throughput
  at factor 2 is ~50% of factor 1.

### E11 — ILP/dual-issue + transfer/compute overlap (ch8) — EXTENSION via lib

- **Claim:** Dual-issue overlaps math and memory instructions, hiding latency.
- **Hypothesis:** A pipelined device (duration = max(transfer, compute)) has
  lower latency than the serial model (sum), with speedup peaking near the
  roofline ridge where transfer ≈ compute.
- **Devices:** `pipelinedDevice` from lib/devices.js vs `bandwidth_device`.
- **Workload:** fixed, count=50, interarrivalNs=0, sweep computeUnits.
- **Metrics:** latency_p95.
- **Expected:** Overlap beats serial. Speedup peaks near AI=2.5 (ridge).
  This is the same experiment as the ch10 demo P1 but grounded in ch8's
  ILP/dual-issue claim.
- **Note:** This experiment overlaps with the canonical ch10 P1 demo. We
  implement it here with ch8's ILP framing (dual-issue pipeline) to show the
  same formula from the ch8 perspective.

## Blocked experiments

- **E8 (Occupancy/latency hiding):** Requires a true multi-slot device with
  K concurrent in-flight tasks. The lib does not have a multiSlotDevice
  because closure state across sweep cases is unreliable (documented in
  RESEARCHCTL-008). Marking as blocked. If attempted, would need Go
  promotion of multi_slot_device (RESEARCHCTL-003 D1).
