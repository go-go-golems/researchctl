/**
 * ============================================================================
 * EXPERIMENT: ch10-pipelined-overlap — Intra-kernel pipelining (double buffering)
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 10.
 * CATALOG ID: P1 (RESEARCHCTL-005, doc 01, "Chapter 10 — extension experiments").
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * A two-stage producer-consumer pipeline "hides DRAM latency with ongoing
 * computations": the load of tile N+1 overlaps the compute of tile N. Under an
 * overlap model where duration = setup + max(transfer, compute), latency is
 * lower than the serial model (duration = setup + transfer + compute), and the
 * speedup over serial is largest when transfer and compute are balanced and
 * vanishes when one term dominates.
 *
 * ----------------------------------------------------------------------------
 * WHY THIS NEEDS A CUSTOM DEVICE (not built-in)
 * ----------------------------------------------------------------------------
 * The built-in bandwidth_device SUMS transfer and compute:
 *     duration = setupNs + ceil(bytes/bw) + ceil(cu/speed)        (serial)
 * It can show which term DOMINATES but not the SPEEDUP from overlapping them.
 * Overlap requires max(transfer, compute), not their sum. This experiment uses
 * a JS callback device (lib/devices.js pipelinedDevice) that implements:
 *     duration = setupNs + max(transfer, compute)                  (overlap)
 * This is the pipelined_device formula requested in RESEARCHCTL-003 D4, here
 * prototyped in JS to validate the formula before any Go promotion.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does the overlap model produce lower latency than the serial model for the
 *    same device parameters and workload? (yes, expected)
 * 2. Does the speedup (serial/overlap) grow as transfer and compute balance,
 *    peaking near a 1:1 ratio, and shrink toward 1.0 as one term dominates?
 *    (yes, expected — this is the signature of overlap)
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * Two single-device runs are built with identical speed/bandwidth and an
 * identical single-stage workload:
 *   - serial0:   bandwidth_device   (built-in, sums transfer+compute)
 *   - pipe0:     jsDevice           (pipelinedDevice, max(transfer,compute))
 * The transfer/compute balance is swept by varying computeUnits against a fixed
 * bytesIn, so arithmetic intensity (computeUnits/bytesIn) moves across the
 * roofline ridge. At each point we record p95 latency for both models and the
 * speedup serial/overlap.
 *
 * Device params: speed=20, bandwidthBytesPerNs=8, setupNs=0  -> ridge at AI=2.5
 * Workload: fixed, count=50, interarrivalNs=0 (closed batch; we measure per-task
 * latency, not queueing, by keeping one in-flight at a time via interarrival 0
 * and single device).
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - overlap latency <= serial latency at every point (max <= sum always).
 * - speedup is minimal when AI is far from 2.5 (one term dominates; max≈sum).
 * - speedup is maximal near AI=2.5 (transfer≈compute; sum=2x the dominant term
 *   while max=that term, so speedup approaches 2.0).
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Validates the pipelined_device formula as a faithful model of chapter-10
 * double-buffering. If validated, the formula is a candidate for Go promotion
 * (RESEARCHCTL-003 D4) so it becomes available to YAML+CLI, not just workbench
 * scripts. Until validated, JS is the correct medium (the formula is the thing
 * under test — promoting it prematurely would freeze an unverified model).
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch10-pipelining/pipelined-overlap.js
 * Artifacts are written to /tmp/researchctl-js-first/ch10-pipelined-overlap.
 *
 * ----------------------------------------------------------------------------
 * ARTIFACTS / PROVENANCE
 * ----------------------------------------------------------------------------
 * Files are written by codesign.writeArtifacts (Go-side; no fs/path in the JS
 * runtime). Provenance: the experiment source is this file + lib/devices.js;
 * configHash on each manifest content-addresses the normalized run spec. A full
 * program-manifest (script+helper hashes) is a follow-up (RESEARCHCTL-008 §9).
 * ============================================================================
 */

const codesign = require("codesign");
const { pipelinedDevice } = require("../lib/devices");

const EXPERIMENT_ID = "EXP-CH10-P1-PIPELINE";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch10-pipelined-overlap";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SPEED = 20;
const BANDWIDTH = 8;          // bytes/ns -> roofline ridge at AI = speed/bw = 2.5
const SETUP_NS = 0;
const COUNT = 50;
const BYTES_IN = 1000;        // fixed; sweeping computeUnits moves AI
const COMPUTE_UNITS_SWEEP = [200, 500, 1000, 2000, 4000, 8000];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildSerialRun(name, runId, computeUnits) {
  return codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("serial0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS,
    }))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("infer", {
        computeUnits,
        bytesIn: BYTES_IN,
        supportedDevices: ["serial0"],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat").deviceUtilization("util"));
}

function buildPipelinedRun(name, runId, computeUnits) {
  return codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.use(pipelinedDevice("pipe0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS,
    })))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("infer", {
        computeUnits,
        bytesIn: BYTES_IN,
        supportedDevices: ["pipe0"],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat").deviceUtilization("util"));
}

function main() {
  const rows = [];
  for (const cu of COMPUTE_UNITS_SWEEP) {
    const ai = cu / BYTES_IN; // arithmetic intensity

    const serialRun = buildSerialRun(`serial AI=${ai}`, `serial-${cu}`, cu);
    const pipeRun = buildPipelinedRun(`pipeline AI=${ai}`, `pipe-${cu}`, cu);

    const serialRes = serialRun.run({ runId: `serial-${cu}` });
    const pipeRes = pipeRun.run({ runId: `pipe-${cu}` });

    const serialLat = metric(serialRes, "lat");
    const pipeLat = metric(pipeRes, "lat");
    const speedup = serialLat / pipeLat;

    // Write artifacts for each run (last sweep point written; earlier ones
    // overwrite the same experiment dir — keep events for the final point).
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
      regime: Math.ceil(cu / SPEED) > Math.ceil(BYTES_IN / BANDWIDTH) ? "compute-bound" : "memory-bound",
    });
  }

  // Analytic prediction: at the ridge (AI=2.5, cu=2500) transfer==compute,
  // so serial = 2*term, overlap = term, speedup -> 2.0.
  const summary = {
    experiment: "ch10-pipelined-overlap",
    catalogId: "P1",
    hypothesis: "overlap (max) beats serial (sum); speedup peaks near ridge AI=2.5",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS, ridgeAI: SPEED / BANDWIDTH },
    rows,
    conclusion: (() => {
      const maxSpeedup = rows.reduce((mx, r) => Math.max(mx, r.speedup), 0);
      const peakRow = rows.reduce((pk, r) => r.speedup > pk.speedup ? r : pk, rows[0]);
      const overlapAlwaysLower = rows.every(r => r.pipelinedLatencyP95 <= r.serialLatencyP95);
      return {
        overlapAlwaysLowerOrEqual: overlapAlwaysLower,
        maxSpeedup: Number(maxSpeedup.toFixed(4)),
        speedupPeakAtAI: peakRow.arithmeticIntensity,
        peakNearRidge: Math.abs(peakRow.arithmeticIntensity - SPEED / BANDWIDTH) <= 1.5,
      };
    })(),
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
