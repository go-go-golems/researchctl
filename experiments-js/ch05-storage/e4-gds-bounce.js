/**
 * ============================================================================
 * EXPERIMENT: E4 — GDS: removing the host-memory bounce
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 5.
 * CATALOG ID: E4 (RESEARCHCTL-004).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * Without GDS, the storage→GPU path goes storage→host→GPU (two transfers).
 * With GDS, it goes storage→GPU directly (one transfer). The 3-stage path
 * has higher latency than the 2-stage path because of the extra host-memory
 * bounce. The difference is the simulated GDS uplift.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN SUFFICES
 * ----------------------------------------------------------------------------
 * Serial stages on bandwidth_device naturally model the multi-hop path.
 * Without-GDS: load(storage0) → bounce(host0) → infer(gpu0).
 * With-GDS: load(storage0) → infer(gpu0). The compute stage is identical.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. The without-GDS path (3 stages) has higher p95 latency than the with-GDS
 *    path (2 stages).
 * 2. The latency difference equals the host bounce transfer time:
 *    ceil(bytesIn / hostBw).
 * 3. The improvement ratio is > 1 (GDS is faster).
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * Three bandwidth_devices: storage0 (bw=8), host0 (bw=8), gpu0 (speed=20, bw=8).
 * Without-GDS: stages load(storage0, bytesIn=1000) → bounce(host0, bytesIn=1000)
 *   → infer(gpu0, computeUnits=2000, bytesIn=0).
 * With-GDS: stages load(storage0, bytesIn=1000) → infer(gpu0, computeUnits=2000,
 *   bytesIn=0).
 * Compare p95 latency.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - Without-GDS latency > With-GDS latency.
 * - Delta ≈ ceil(1000/8) = 125 ns (the host bounce transfer).
 * - Improvement ratio > 1.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Justifies the deployment complexity of GPU Direct Storage for workloads
 * where the storage path is transfer-bound.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch05-storage/e4-gds-bounce.js
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH5-E4-GDS";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch05-storage/e4-gds";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-004";
const STORAGE_BW = 8;
const HOST_BW = 8;
const GPU_SPEED = 20;
const GPU_BW = 8;
const COUNT = 50;
const BYTES_IN = 1000;
const COMPUTE_UNITS = 2000;

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildWithoutGDS() {
  return codesign.runSpec("without GDS (storage->host->gpu)")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t
      .bandwidthDevice("storage0", { speed: 1, bandwidthBytesPerNs: STORAGE_BW, setupNs: 0 })
      .bandwidthDevice("host0", { speed: 1, bandwidthBytesPerNs: HOST_BW, setupNs: 0 })
      .bandwidthDevice("gpu0", { speed: GPU_SPEED, bandwidthBytesPerNs: GPU_BW, setupNs: 0 }))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("load", { computeUnits: 1, bytesIn: BYTES_IN, supportedDevices: ["storage0"] })
      .stage("bounce", { computeUnits: 1, bytesIn: BYTES_IN, supportedDevices: ["host0"] })
      .stage("infer", { computeUnits: COMPUTE_UNITS, bytesIn: 0, supportedDevices: ["gpu0"] }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat"));
}

function buildWithGDS() {
  return codesign.runSpec("with GDS (storage->gpu)")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t
      .bandwidthDevice("storage0", { speed: 1, bandwidthBytesPerNs: STORAGE_BW, setupNs: 0 })
      .bandwidthDevice("gpu0", { speed: GPU_SPEED, bandwidthBytesPerNs: GPU_BW, setupNs: 0 }))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("load", { computeUnits: 1, bytesIn: BYTES_IN, supportedDevices: ["storage0"] })
      .stage("infer", { computeUnits: COMPUTE_UNITS, bytesIn: 0, supportedDevices: ["gpu0"] }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat"));
}

function main() {
  const withoutRun = buildWithoutGDS();
  const withRun = buildWithGDS();

  const withoutRes = withoutRun.run({ runId: "e4-without-gds" });
  const withRes = withRun.run({ runId: "e4-with-gds" });

  const withoutLat = metric(withoutRes, "lat");
  const withLat = metric(withRes, "lat");
  const delta = withoutLat - withLat;
  const expectedBounce = Math.ceil(BYTES_IN / HOST_BW);

  codesign.writeArtifacts(withoutRun, withoutRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
  codesign.writeArtifacts(withRun, withRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });

  const summary = {
    experiment: "e4-gds-bounce",
    catalogId: "E4",
    hypothesis: "removing host bounce lowers latency by ~ceil(bytes/hostBw)",
    deviceParams: { storageBw: STORAGE_BW, hostBw: HOST_BW, gpuSpeed: GPU_SPEED, bytesIn: BYTES_IN, computeUnits: COMPUTE_UNITS },
    withoutGDS: { latencyP95: withoutLat },
    withGDS: { latencyP95: withLat },
    delta,
    improvement: withoutLat / withLat,
    expectedBounceNs: expectedBounce,
    conclusion: {
      gdsFaster: withLat < withoutLat,
      deltaMatchesBounce: delta === expectedBounce,
      improvementRatio: Number((withoutLat / withLat).toFixed(4)),
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
