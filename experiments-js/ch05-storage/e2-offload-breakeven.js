/**
 * ============================================================================
 * EXPERIMENT: E2 — Offload break-even threshold
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 5/15.
 * CATALOG ID: E2 (RESEARCHCTL-004).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * Below some problem size, the GPU's launch overhead (setupNs) makes the CPU
 * faster; above it, the GPU's higher compute rate wins. Using
 * prefer_accel_unless_small with threshold T, tasks_by_device flips from
 * CPU-majority to GPU-majority as computeUnits crosses T.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN SUFFICES
 * ----------------------------------------------------------------------------
 * The prefer_accel_unless_small policy is a built-in. The CPU (simple_device)
 * has no launch overhead. The GPU (bandwidth_device) has setupNs=500. The
 * policy routes tasks below the threshold to the CPU and above to the GPU.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does tasks_by_device flip from CPU-majority to GPU-majority as
 *    computeUnits crosses the threshold? (yes)
 * 2. Is there a break-even computeUnits where GPU latency drops below CPU
 *    latency (considering setupNs)? (yes)
 * 3. Does the optimal threshold minimize overall p95? (yes)
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * Two devices: cpu0 (simple_device speed=1) and gpu0 (bandwidth_device
 * speed=10, setupNs=500). Sweep computeUnits [500, 1000, 2000, 5000, 10000]
 * with prefer_accel_unless_small at a fixed threshold=2000. Record
 * tasks_by_device and latency_p95 at each point.
 *
 * Also runs a threshold sweep at a fixed computeUnits=5000 to show how the
 * offload split changes.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - At computeUnits < threshold: CPU handles most tasks (low overhead).
 * - At computeUnits > threshold: GPU handles most tasks (high compute rate).
 * - Latency is minimized near the true break-even where GPU's compute advantage
 *   overcomes its setupNs.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Demonstrates the offload decision: when to send work to the GPU vs CPU.
 * The threshold T is a tunable knob in real serving systems.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch05-storage/e2-offload-breakeven.js
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH5-E2-OFFLOAD";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch05-storage/e2-offload";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-004";
const CPU_SPEED = 1;
const GPU_SPEED = 10;
const GPU_SETUP = 500;
const GPU_BW = 1024;
const COUNT = 50;
const THRESHOLD = 2000;
const COMPUTE_UNITS_SWEEP = [500, 1000, 2000, 5000, 10000];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(computeUnits, threshold) {
  return codesign.runSpec(`offload cu=${computeUnits} T=${threshold}`)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t
      .cpu("cpu0", { speed: CPU_SPEED })
      .bandwidthDevice("gpu0", { speed: GPU_SPEED, bandwidthBytesPerNs: GPU_BW, setupNs: GPU_SETUP }))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 100 })
      .stage("infer", {
        computeUnits,
        supportedDevices: ["cpu0", "gpu0"],
      }))
    .policy("prefer_accel_unless_small", { threshold })
    .metrics(m => m.latencyP95("lat").tasksByDevice("tbd"));
}

function main() {
  // Sweep 1: vary computeUnits at fixed threshold
  const cuRows = [];
  for (const cu of COMPUTE_UNITS_SWEEP) {
    const run = buildRun(cu, THRESHOLD);
    const res = run.run({ runId: `e2-cu-${cu}` });
    const lat = metric(res, "lat");
    const tbd = metric(res, "tbd");

    if (cu === COMPUTE_UNITS_SWEEP[COMPUTE_UNITS_SWEEP.length - 1]) {
      codesign.writeArtifacts(run, res, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    cuRows.push({
      computeUnits: cu,
      threshold: THRESHOLD,
      latencyP95: lat,
      cpuTasks: tbd.cpu0 || 0,
      gpuTasks: tbd.gpu0 || 0,
      gpuMajority: (tbd.gpu0 || 0) > (tbd.cpu0 || 0),
    });
  }

  // Sweep 2: vary threshold at fixed computeUnits=5000
  const THRESHOLD_SWEEP = [500, 1000, 2000, 5000, 10000];
  const FIXED_CU = 5000;
  const tRows = [];
  for (const t of THRESHOLD_SWEEP) {
    const run = buildRun(FIXED_CU, t);
    const res = run.run({ runId: `e2-T-${t}` });
    const lat = metric(res, "lat");
    const tbd = metric(res, "tbd");

    tRows.push({
      threshold: t,
      computeUnits: FIXED_CU,
      latencyP95: lat,
      cpuTasks: tbd.cpu0 || 0,
      gpuTasks: tbd.gpu0 || 0,
    });
  }

  const bestLatency = Math.min(...cuRows.map(r => r.latencyP95));
  const bestCu = cuRows.find(r => r.latencyP95 === bestLatency);

  const summary = {
    experiment: "e2-offload-breakeven",
    catalogId: "E2",
    hypothesis: "tasks_by_device flips as computeUnits crosses threshold; optimal threshold minimizes p95",
    deviceParams: { cpuSpeed: CPU_SPEED, gpuSpeed: GPU_SPEED, gpuSetupNs: GPU_SETUP, gpuBw: GPU_BW },
    computeUnitsSweep: cuRows,
    thresholdSweep: tRows,
    conclusion: {
      cuFlipAt: cuRows.find(r => r.gpuMajority)?.computeUnits || null,
      bestLatencyAtCu: bestCu?.computeUnits,
      bestLatency: bestLatency,
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
