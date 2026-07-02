/**
 * ============================================================================
 * EXPERIMENT: E7 — Aggregate bandwidth via striping
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 5.
 * CATALOG ID: E7 (RESEARCHCTL-004).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * Adding N parallel storage bandwidth_devices with min_finish_time scales
 * aggregate completed-task throughput roughly linearly until the GPU compute
 * stage becomes the bottleneck.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN SUFFICES
 * ----------------------------------------------------------------------------
 * Multiple bandwidth_devices with min_finish_time naturally model striping:
 * the policy routes each load task to the device that finishes earliest.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. With 1 storage device: all loads serialize on one device.
 * 2. With 2 storage devices: loads split across two.
 * 3. With 4 storage devices: loads split across four, further reducing latency.
 * 4. Eventually GPU compute saturates and throughput plateaus.
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * GPU device (bandwidth_device speed=20, bw=1024) is fixed. 1, 2, or 4 storage
 * devices (bandwidth_device bw=4) feed it. Two-stage workload: load (on any
 * storage device) → infer (on gpu0). min_finish_time routes load tasks to the
 * earliest-finishing storage device.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - 1 storage: latency is high (all loads serialize).
 * - 2 storage: latency drops.
 * - 4 storage: latency drops further, but GPU compute starts to dominate.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Sizing the number of storage targets needed to balance compute capacity.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch05-storage/e7-striping.js
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH5-E7-STRIPING";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch05-storage/e7-striping";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-004";
const GPU_SPEED = 20;
const GPU_BW = 1024;
const STORAGE_BW = 4;
const COUNT = 50;
const BYTES_IN = 1000;
const COMPUTE_UNITS = 2000;
const STORAGE_COUNTS = [1, 2, 4];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(numStorage) {
  const storageIds = [];
  for (let i = 0; i < numStorage; i++) storageIds.push(`storage${i}`);

  return codesign.runSpec(`striping N=${numStorage}`)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => {
      t.bandwidthDevice("gpu0", { speed: GPU_SPEED, bandwidthBytesPerNs: GPU_BW, setupNs: 0 });
      for (const sid of storageIds) {
        t.bandwidthDevice(sid, { speed: 1, bandwidthBytesPerNs: STORAGE_BW, setupNs: 0 });
      }
    })
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("load", {
        computeUnits: 1,
        bytesIn: BYTES_IN,
        supportedDevices: storageIds,
      })
      .stage("infer", {
        computeUnits: COMPUTE_UNITS,
        bytesIn: 0,
        supportedDevices: ["gpu0"],
      }))
    .policy("min_finish_time")
    .metrics(m => m.latencyP95("lat").tasksByDevice("tbd").deviceUtilization("util").requestCount("rc"));
}

function main() {
  const rows = [];
  for (const n of STORAGE_COUNTS) {
    const run = buildRun(n);
    const res = run.run({ runId: `e7-N${n}` });
    const lat = metric(res, "lat");
    const rc = metric(res, "rc");
    const util = metric(res, "util");

    if (n === STORAGE_COUNTS[STORAGE_COUNTS.length - 1]) {
      codesign.writeArtifacts(run, res, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    rows.push({
      numStorageDevices: n,
      latencyP95: lat,
      requestCount: rc,
      gpuUtil: util ? util.gpu0 : null,
    });
  }

  const summary = {
    experiment: "e7-striping",
    catalogId: "E7",
    hypothesis: "more storage devices scale throughput until GPU compute saturates",
    deviceParams: { gpuSpeed: GPU_SPEED, storageBw: STORAGE_BW, bytesIn: BYTES_IN, computeUnits: COMPUTE_UNITS },
    rows,
    conclusion: {
      latencyDecreases: rows[rows.length - 1].latencyP95 < rows[0].latencyP95,
      improvementRatio: Number((rows[0].latencyP95 / rows[rows.length - 1].latencyP95).toFixed(4)),
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
