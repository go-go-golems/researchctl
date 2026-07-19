/**
 * ============================================================================
 * EXPERIMENT: E11 — ILP/dual-issue + transfer/compute overlap
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 8.
 * CATALOG ID: E11 (RESEARCHCTL-004).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * Dual-issue and instruction-level parallelism let a warp issue math and
 * memory instructions simultaneously, overlapping their latency. Under an
 * overlap model (duration = max(transfer, compute)), latency is lower than
 * the serial model (duration = transfer + compute), with speedup peaking near
 * the roofline ridge where transfer ≈ compute.
 *
 * ----------------------------------------------------------------------------
 * WHY A CUSTOM DEVICE IS REQUIRED
 * ----------------------------------------------------------------------------
 * The built-in bandwidth_device sums transfer and compute. It can show which
 * dominates but not the speedup from overlapping them. The pipelinedDevice
 * from lib/devices.js implements max(transfer, compute), modeling dual-issue
 * overlap.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. The overlap model (max) produces lower latency than the serial model (sum).
 * 2. Speedup is minimal when one term dominates (AI far from ridge).
 * 3. Speedup is maximal near the ridge (AI ≈ speed/bw).
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * Two device models: serial0 (bandwidth_device, sums) and pipe0
 * (pipelinedDevice, maxes). Same workload: fixed, count=50, bytesIn=1000.
 * Sweep computeUnits [200, 500, 1000, 2000, 4000, 8000] to move AI across the
 * ridge at 2.5. Compare p95 latency and speedup.
 *
 * This is the ch8 framing of the same formula validated in the ch10 demo (P1).
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - Overlap latency ≤ serial latency at every point.
 * - Speedup peaks near AI=2.5 (ridge), approaching 2.0.
 * - Speedup → 1.0 as AI → 0 or ∞ (one term dominates).
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Validates the pipelined_device formula from ch8's ILP/dual-issue perspective.
 * Same formula as ch10 P1 — confirms the model generalizes across contexts.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch08-warp-divergence/e11-ilp-overlap.js
 * ============================================================================
 */

const codesign = require("codesign");
const { pipelinedDevice } = require("../lib/devices");

const EXPERIMENT_ID = "EXP-CH8-E11-ILP-OVERLAP";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch08-warp-divergence/e11-ilp";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-004";
const SPEED = 20;
const BANDWIDTH = 8;
const COUNT = 50;
const BYTES_IN = 1000;
const COMPUTE_UNITS_SWEEP = [200, 500, 1000, 2000, 4000, 8000];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildSerialRun(computeUnits) {
  return codesign.runSpec(`serial AI=${computeUnits / BYTES_IN}`)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("serial0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: 0,
    }))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("infer", {
        computeUnits,
        bytesIn: BYTES_IN,
        supportedDevices: ["serial0"],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat"));
}

function buildPipelinedRun(computeUnits) {
  return codesign.runSpec(`pipeline AI=${computeUnits / BYTES_IN}`)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.use(pipelinedDevice("pipe0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: 0,
    })))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("infer", {
        computeUnits,
        bytesIn: BYTES_IN,
        supportedDevices: ["pipe0"],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat"));
}

function main() {
  const rows = [];
  for (const cu of COMPUTE_UNITS_SWEEP) {
    const ai = cu / BYTES_IN;

    const serialRun = buildSerialRun(cu);
    const pipeRun = buildPipelinedRun(cu);

    const serialRes = serialRun.run({ runId: `e11-serial-${cu}` });
    const pipeRes = pipeRun.run({ runId: `e11-pipe-${cu}` });

    const serialLat = metric(serialRes, "lat");
    const pipeLat = metric(pipeRes, "lat");
    const speedup = serialLat / pipeLat;

    if (cu === COMPUTE_UNITS_SWEEP[COMPUTE_UNITS_SWEEP.length - 1]) {
      codesign.writeArtifacts(serialRun, serialRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
      codesign.writeArtifacts(pipeRun, pipeRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    rows.push({
      computeUnits: cu,
      arithmeticIntensity: ai,
      serialLatencyP95: serialLat,
      pipelinedLatencyP95: pipeLat,
      speedup: Number(speedup.toFixed(4)),
    });
  }

  const maxSpeedup = rows.reduce((mx, r) => Math.max(mx, r.speedup), 0);
  const peakRow = rows.reduce((pk, r) => r.speedup > pk.speedup ? r : pk, rows[0]);
  const overlapAlwaysLower = rows.every(r => r.pipelinedLatencyP95 <= r.serialLatencyP95);

  const summary = {
    experiment: "e11-ilp-overlap",
    catalogId: "E11",
    hypothesis: "overlap (max) beats serial (sum); speedup peaks near ridge AI=2.5",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, ridgeAI: SPEED / BANDWIDTH },
    rows,
    conclusion: {
      overlapAlwaysLowerOrEqual: overlapAlwaysLower,
      maxSpeedup: Number(maxSpeedup.toFixed(4)),
      speedupPeakAtAI: peakRow.arithmeticIntensity,
      peakNearRidge: Math.abs(peakRow.arithmeticIntensity - SPEED / BANDWIDTH) <= 1.5,
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
