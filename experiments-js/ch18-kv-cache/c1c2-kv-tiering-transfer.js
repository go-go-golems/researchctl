/**
 * ============================================================================
 * EXPERIMENT: ch18-c1c2-kv-tiering-transfer — KV cache tiering and handoff cost
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 18.
 * CATALOG IDs: C1, C2 (RESEARCHCTL-005, doc 02, "Chapter 18 — KV tiering and
 * transfer overlap").
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS (C1 — KV tiering cost)
 * ----------------------------------------------------------------------------
 * Modeling KV offload as serial stages with decreasing per-stage bandwidth
 * (GPU→CPU→SSD) shows cumulative transfer latency growing with tier depth.
 * The GPU-only baseline (no offload) has the lowest latency but assumes
 * infinite GPU capacity. Each additional tier adds a transfer stage whose cost
 * is ceil(bytes / tier_bandwidth).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS (C2 — KV handoff transfer cost + overlap)
 * ----------------------------------------------------------------------------
 * The cost of a KV handoff between prefill and decode devices is a transfer
 * stage whose duration depends on the link bandwidth. RDMA (high bandwidth,
 * e.g. 32 bytes/ns) has lower transfer cost than host-staged transfer (low
 * bandwidth, e.g. 4 bytes/ns). The *overlap* benefit — where the transfer is
 * hidden behind ongoing compute — requires the pipelined model
 * (max(transfer, compute)); the *cost* comparison (serial) is runnable with
 * built-in bandwidth_device. This experiment implements both the serial cost
 * comparison and the pipelined overlap comparison.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * C1:
 * 1. Does GPU-only (1 stage) have the lowest latency? (yes)
 * 2. Does GPU→CPU (2 stages, 2nd lower bw) have higher latency than GPU-only? (yes)
 * 3. Does GPU→CPU→SSD (3 stages, 3rd lowest bw) have the highest latency? (yes)
 *
 * C2:
 * 1. Does RDMA handoff (bw=32) have lower latency than host-staged (bw=4)? (yes)
 * 2. Does pipelined overlap (max(transfer, compute)) beat serial (transfer+compute)
 *    for both RDMA and host-staged? (yes)
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * C1 — KV tiering:
 *   Three runs, each with a single request (count=1, interarrivalNs=0).
 *   The "request" is a KV transfer stage with bytesIn = KV cache size.
 *   - GPU-only: 1 stage on a bandwidth_device (bw=8192).
 *   - GPU→CPU: 2 serial stages: stage 1 on device gpu_mem (bw=8192),
 *     stage 2 on device cpu_mem (bw=512). Stage 2 models the CPU read.
 *   - GPU→CPU→SSD: 3 serial stages: gpu_mem (bw=8192) → cpu_mem (bw=512)
 *     → ssd (bw=64). Stage 3 models the SSD read.
 *   (Each stage is a transfer-only task: computeUnits=1, bytesIn=KV_SIZE.)
 *
 * C2 — KV handoff:
 *   Two bandwidth profiles for the transfer stage:
 *   - RDMA: bandwidth_device with bw=32.
 *   - Host-staged: bandwidth_device with bw=4.
 *   Each is run in two modes:
 *   - Serial: built-in bandwidth_device (transfer + compute summed).
 *   - Overlap: pipelinedDevice (max(transfer, compute)).
 *   The request has computeUnits=2000 (decode compute) and bytesIn=KV_SIZE.
 *
 * KV_SIZE: We use a representative KV cache size from KV1: GQA-8 FP8 at 4096
 * tokens ≈ 2 × 80 × 8 × 128 × 1 × 4096 = 327,680,000 bytes. For the sim we
 * scale to 32000 (the sim uses abstract units, not real bytes).
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * C1: GPU-only < GPU→CPU < GPU→CPU→SSD (latency grows with tier depth).
 * C2: RDMA serial < host-staged serial; RDMA overlap < RDMA serial;
 *     host-staged overlap < host-staged serial; overlap speedup is larger
 *     for host-staged (transfer dominates, so max ≈ transfer = big savings).
 *
 * ----------------------------------------------------------------------------
 * LIMITATIONS
 * ----------------------------------------------------------------------------
 * This models the COST of tiering and transfer, not an automatic eviction
 * policy. A true tiered-storage device that decides when to evict to CPU/SSD
 * based on capacity is a future extension (RESEARCHCTL-003 C1). The overlap
 * model uses pipelinedDevice (lib) which is a JS callback — the formula is
 * validated here; Go promotion is a separate decision.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch18-kv-cache/c1c2-kv-tiering-transfer.js
 * Artifacts: /tmp/researchctl-js-first/ch18-kv-cache/c1c2-kv-tiering-transfer/
 * ============================================================================
 */

const codesign = require("codesign");
const { pipelinedDevice } = require("../lib/devices");

const EXPERIMENT_ID = "EXP-CH18-C1C2-KV-TIER";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch18-kv-cache/c1c2-kv-tiering-transfer";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const KV_SIZE = 32000; // abstract units representing KV cache transfer

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

// --- C1: KV tiering ---

function buildGpuOnlyRun() {
  return codesign.runSpec("GPU-only KV")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("gpu_mem", { speed: 1, bandwidthBytesPerNs: 8192 }))
    .workload(w => w
      .fixed({ count: 1, interarrivalNs: 0 })
      .stage("kv_read", { computeUnits: 1, bytesIn: KV_SIZE, supportedDevices: ["gpu_mem"] }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat"));
}

function buildGpuCpuRun() {
  return codesign.runSpec("GPU->CPU KV offload")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t
      .bandwidthDevice("gpu_mem", { speed: 1, bandwidthBytesPerNs: 8192 })
      .bandwidthDevice("cpu_mem", { speed: 1, bandwidthBytesPerNs: 512 }))
    .workload(w => w
      .fixed({ count: 1, interarrivalNs: 0 })
      .stage("gpu_read", { computeUnits: 1, bytesIn: KV_SIZE, supportedDevices: ["gpu_mem"] })
      .stage("cpu_read", { computeUnits: 1, bytesIn: KV_SIZE, supportedDevices: ["cpu_mem"] }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat"));
}

function buildGpuCpuSsdRun() {
  return codesign.runSpec("GPU->CPU->SSD KV offload")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t
      .bandwidthDevice("gpu_mem", { speed: 1, bandwidthBytesPerNs: 8192 })
      .bandwidthDevice("cpu_mem", { speed: 1, bandwidthBytesPerNs: 512 })
      .bandwidthDevice("ssd", { speed: 1, bandwidthBytesPerNs: 64 }))
    .workload(w => w
      .fixed({ count: 1, interarrivalNs: 0 })
      .stage("gpu_read", { computeUnits: 1, bytesIn: KV_SIZE, supportedDevices: ["gpu_mem"] })
      .stage("cpu_read", { computeUnits: 1, bytesIn: KV_SIZE, supportedDevices: ["cpu_mem"] })
      .stage("ssd_read", { computeUnits: 1, bytesIn: KV_SIZE, supportedDevices: ["ssd"] }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat"));
}

// --- C2: KV handoff transfer cost ---

function buildSerialHandoffRun(name, runId, bandwidth) {
  return codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("handoff", { speed: 20, bandwidthBytesPerNs: bandwidth, setupNs: 0 }))
    .workload(w => w
      .fixed({ count: 1, interarrivalNs: 0 })
      .stage("kv_transfer", { computeUnits: 2000, bytesIn: KV_SIZE, supportedDevices: ["handoff"] }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat"));
}

function buildPipelinedHandoffRun(name, runId, bandwidth) {
  return codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.use(pipelinedDevice("handoff", { speed: 20, bandwidthBytesPerNs: bandwidth, setupNs: 0 })))
    .workload(w => w
      .fixed({ count: 1, interarrivalNs: 0 })
      .stage("kv_transfer", { computeUnits: 2000, bytesIn: KV_SIZE, supportedDevices: ["handoff"] }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat"));
}

function main() {
  // C1: KV tiering
  const gpuOnlyRes = buildGpuOnlyRun().run({ runId: "c1-gpu-only" });
  const gpuCpuRes = buildGpuCpuRun().run({ runId: "c1-gpu-cpu" });
  const gpuCpuSsdRes = buildGpuCpuSsdRun().run({ runId: "c1-gpu-cpu-ssd" });

  const c1Rows = [
    { config: "GPU-only", latencyP95: metric(gpuOnlyRes, "lat") },
    { config: "GPU->CPU", latencyP95: metric(gpuCpuRes, "lat") },
    { config: "GPU->CPU->SSD", latencyP95: metric(gpuCpuSsdRes, "lat") },
  ];

  // Write C1 artifacts (last run)
  const c1Run = buildGpuCpuSsdRun();
  codesign.writeArtifacts(c1Run, gpuCpuSsdRes, { out: OUT + "/c1-tiering", events: EVENTS, projectId: PROJECT_ID });

  // C2: KV handoff
  const RDMA_BW = 32;
  const HOST_BW = 4;

  const rdmaSerialRun = buildSerialHandoffRun("RDMA serial", "c2-rdma-serial", RDMA_BW);
  const rdmaSerialRes = rdmaSerialRun.run({ runId: "c2-rdma-serial" });

  const rdmaPipeRun = buildPipelinedHandoffRun("RDMA pipelined", "c2-rdma-pipe", RDMA_BW);
  const rdmaPipeRes = rdmaPipeRun.run({ runId: "c2-rdma-pipe" });

  const hostSerialRun = buildSerialHandoffRun("host-staged serial", "c2-host-serial", HOST_BW);
  const hostSerialRes = hostSerialRun.run({ runId: "c2-host-serial" });

  const hostPipeRun = buildPipelinedHandoffRun("host-staged pipelined", "c2-host-pipe", HOST_BW);
  const hostPipeRes = hostPipeRun.run({ runId: "c2-host-pipe" });

  const rdmaSerialLat = metric(rdmaSerialRes, "lat");
  const rdmaPipeLat = metric(rdmaPipeRes, "lat");
  const hostSerialLat = metric(hostSerialRes, "lat");
  const hostPipeLat = metric(hostPipeRes, "lat");

  codesign.writeArtifacts(rdmaSerialRun, rdmaSerialRes, { out: OUT + "/c2-handoff", events: EVENTS, projectId: PROJECT_ID });
  codesign.writeArtifacts(rdmaPipeRun, rdmaPipeRes, { out: OUT + "/c2-handoff", events: EVENTS, projectId: PROJECT_ID });
  codesign.writeArtifacts(hostSerialRun, hostSerialRes, { out: OUT + "/c2-handoff", events: EVENTS, projectId: PROJECT_ID });
  codesign.writeArtifacts(hostPipeRun, hostPipeRes, { out: OUT + "/c2-handoff", events: EVENTS, projectId: PROJECT_ID });

  const c2Rows = [
    { config: "RDMA serial", bandwidth: RDMA_BW, latencyP95: rdmaSerialLat },
    { config: "RDMA pipelined", bandwidth: RDMA_BW, latencyP95: rdmaPipeLat, speedupVsSerial: Number((rdmaSerialLat / rdmaPipeLat).toFixed(4)) },
    { config: "host-staged serial", bandwidth: HOST_BW, latencyP95: hostSerialLat },
    { config: "host-staged pipelined", bandwidth: HOST_BW, latencyP95: hostPipeLat, speedupVsSerial: Number((hostSerialLat / hostPipeLat).toFixed(4)) },
  ];

  const summary = {
    experiment: "ch18-c1c2-kv-tiering-transfer",
    catalogIds: ["C1", "C2"],
    kvSize: KV_SIZE,
    c1_tiering: {
      hypothesis: "latency grows with tier depth: GPU-only < GPU->CPU < GPU->CPU->SSD",
      rows: c1Rows,
      conclusion: {
        gpuOnlyLowest: c1Rows[0].latencyP95 <= c1Rows[1].latencyP95 && c1Rows[0].latencyP95 <= c1Rows[2].latencyP95,
        ssdHighest: c1Rows[2].latencyP95 >= c1Rows[1].latencyP95 && c1Rows[2].latencyP95 >= c1Rows[0].latencyP95,
      },
    },
    c2_handoff: {
      hypothesis: "RDMA < host-staged; pipelined overlap < serial for both",
      rows: c2Rows,
      conclusion: {
        rdmaFasterThanHostSerial: rdmaSerialLat < hostSerialLat,
        rdmaOverlapBeatsSerial: rdmaPipeLat < rdmaSerialLat,
        hostOverlapBeatsSerial: hostPipeLat < hostSerialLat,
        hostOverlapSpeedup: Number((hostSerialLat / hostPipeLat).toFixed(4)),
        rdmaOverlapSpeedup: Number((rdmaSerialLat / rdmaPipeLat).toFixed(4)),
      },
    },
    limitations: "Models transfer COST, not auto-eviction policy. True tiered storage needs a capacity-aware device extension (RESEARCHCTL-003 C1).",
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
