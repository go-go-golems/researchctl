/**
 * ============================================================================
 * EXPERIMENT: E3 — Storage pipeline feeding a GPU + starvation
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 5.
 * CATALOG ID: E3 (RESEARCHCTL-004).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * If the storage device's bandwidth is below the GPU's demand rate, request
 * latency is dominated by the transfer (load) stage and GPU effective throughput
 * plateaus. As storage bandwidth increases, latency drops until the GPU compute
 * stage becomes the bottleneck.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN SUFFICES
 * ----------------------------------------------------------------------------
 * Two serial stages on two devices: load (bandwidth_device with low bw) then
 * infer (bandwidth_device with high speed). The serial stage model already
 * captures the storage→compute pipeline. Varying storage bandwidth shows
 * starvation when it's too low.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. At low storage bandwidth, latency is dominated by the load stage.
 * 2. As storage bandwidth increases, latency drops and GPU utilization rises.
 * 3. Eventually, GPU compute saturates and latency plateaus.
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * Two devices: storage0 (bandwidth_device, swept bw) and gpu0 (bandwidth_device,
 * speed=20, bw=1024, setupNs=0). Two-stage workload: load (supportedDevices:
 * [storage0]) then infer (supportedDevices: [gpu0]). Sweep storage bw from
 * 1 to 64 bytes/ns. Measure p95 latency and device utilization.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - At bw=1: load takes ceil(1000/1)=1000 ns; latency is very high.
 * - At bw=64: load takes ceil(1000/64)=16 ns; latency approaches the GPU
 *   compute time alone.
 * - GPU utilization rises as storage feeds faster.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Sizing storage bandwidth against compute demand. The central planning
 * question for clusters where hundreds of GPUs must each receive a steady
 * byte stream.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch05-storage/e3-storage-starvation.js
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH5-E3-STORAGE-STARVATION";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch05-storage/e3-starvation";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-004";
const GPU_SPEED = 20;
const GPU_BW = 1024;
const COUNT = 50;
const BYTES_IN = 1000;
const COMPUTE_UNITS = 2000;
const BW_SWEEP = [1, 2, 4, 8, 16, 32, 64];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(storageBw) {
  return codesign.runSpec(`storage starvation bw=${storageBw}`)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t
      .bandwidthDevice("storage0", { speed: 1, bandwidthBytesPerNs: storageBw, setupNs: 0 })
      .bandwidthDevice("gpu0", { speed: GPU_SPEED, bandwidthBytesPerNs: GPU_BW, setupNs: 0 }))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("load", {
        computeUnits: 1,
        bytesIn: BYTES_IN,
        supportedDevices: ["storage0"],
      })
      .stage("infer", {
        computeUnits: COMPUTE_UNITS,
        bytesIn: 0,
        supportedDevices: ["gpu0"],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat").tasksByDevice("tbd").deviceUtilization("util"));
}

function main() {
  const rows = [];
  for (const bw of BW_SWEEP) {
    const run = buildRun(bw);
    const res = run.run({ runId: `e3-bw-${bw}` });
    const lat = metric(res, "lat");
    const util = metric(res, "util");

    if (bw === BW_SWEEP[BW_SWEEP.length - 1]) {
      codesign.writeArtifacts(run, res, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    rows.push({
      storageBw: bw,
      loadNs: Math.ceil(BYTES_IN / bw),
      gpuComputeNs: Math.ceil(COMPUTE_UNITS / GPU_SPEED),
      latencyP95: lat,
      gpuUtil: util ? util.gpu0 : null,
      storageUtil: util ? util.storage0 : null,
    });
  }

  const lastFew = rows.slice(-2);
  const plateaus = lastFew[1] && (lastFew[1].latencyP95 - lastFew[0].latencyP95) / lastFew[0].latencyP95 < 0.1;

  const summary = {
    experiment: "e3-storage-starvation",
    catalogId: "E3",
    hypothesis: "low storage bw starves GPU; latency plateaus as bw saturates compute",
    deviceParams: { gpuSpeed: GPU_SPEED, gpuBw: GPU_BW, bytesIn: BYTES_IN, computeUnits: COMPUTE_UNITS },
    rows,
    conclusion: {
      minLatency: Math.min(...rows.map(r => r.latencyP95)),
      maxLatency: Math.max(...rows.map(r => r.latencyP95)),
      latencyRange: Math.max(...rows.map(r => r.latencyP95)) / Math.min(...rows.map(r => r.latencyP95)),
      plateausAtHighBw: plateaus || false,
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
