/**
 * ============================================================================
 * EXPERIMENT: ch11-cross-stream-overlap — Compute/transfer overlap across streams (S2)
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 11.
 * CATALOG ID: S2 (RESEARCHCTL-005, doc 01).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * `cudaMemcpyAsync` on a separate stream overlaps H2D copy with compute. Under
 * an overlap model `duration = setup + max(transfer, compute)`, latency is
 * lower than the serial sum model `duration = setup + transfer + compute`, and
 * the speedup over serial is largest when transfer and compute are balanced
 * and vanishes when one dominates.
 *
 * ----------------------------------------------------------------------------
 * WHY THIS NEEDS A CUSTOM DEVICE (not built-in)
 * ----------------------------------------------------------------------------
 * The built-in bandwidth_device SUMS transfer and compute. Overlap requires
 * max(transfer, compute), not their sum. This experiment uses the lib
 * pipelinedDevice (same as P1 for intra-kernel pipelining) because the cost
 * formula is identical — only the conceptual framing differs.
 *
 * Difference from P1 (ch10): P1 models overlap WITHIN a single kernel's tile
 * loop (double-buffered load/compute). S2 models overlap ACROSS independent
 * streams (cudaMemcpyAsync on a separate stream overlapping with compute on the
 * default stream). The cost formula `max(transfer, compute)` is the same; the
 * difference is whether the overlap is intra-kernel or cross-stream.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does the overlap model produce lower latency than the serial model?
 * 2. Does the speedup peak near the roofline ridge and decay at the extremes?
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * Two single-device runs with identical speed/bandwidth and workload:
 *   - serial0:   bandwidth_device   (built-in, sums transfer+compute)
 *   - pipe0:     pipelinedDevice    (lib, max(transfer,compute))
 * Sweep computeUnits against fixed bytesIn to move across the roofline ridge.
 * At each point record p95 latency for both models and the speedup.
 *
 * Device params: speed=20, bw=8, setupNs=0  -> ridge at AI=2.5
 * Workload: fixed, count=50, interarrival=0, bytesIn=1000.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - overlap latency ≤ serial latency at every point.
 * - speedup peaks near AI=2.5 (ridge) and decays at the extremes.
 * - The signature is identical to P1 because the cost formula is the same.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Validates the pipelined_device formula for cross-stream overlap (cudaMemcpyAsync).
 * Combined with P1, this shows the formula generalizes across both intra-kernel
 * and cross-stream overlap scenarios. Candidate for Go promotion (D4).
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch11-streams/cross-stream-overlap.js
 * ============================================================================
 */

const codesign = require("codesign");
const { pipelinedDevice } = require("../lib/devices");

const EXPERIMENT_ID = "EXP-CH11-S2-STREAM";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch11/cross-stream-overlap";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SPEED = 20;
const BANDWIDTH = 8;
const SETUP_NS = 0;
const COUNT = 50;
const BYTES_IN = 1000;
const COMPUTE_UNITS_SWEEP = [200, 500, 1000, 2000, 4000, 8000];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildSerialRun(name, computeUnits) {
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

function buildOverlapRun(name, computeUnits) {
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
    const ai = cu / BYTES_IN;

    const serialRun = buildSerialRun(`serial stream AI=${ai}`, cu);
    const overlapRun = buildOverlapRun(`overlap stream AI=${ai}`, cu);

    const serialRes = serialRun.run({ runId: `stream-serial-${cu}` });
    const overlapRes = overlapRun.run({ runId: `stream-overlap-${cu}` });

    const serialLat = metric(serialRes, "lat");
    const overlapLat = metric(overlapRes, "lat");
    const speedup = serialLat / overlapLat;

    if (cu === COMPUTE_UNITS_SWEEP[COMPUTE_UNITS_SWEEP.length - 1]) {
      codesign.writeArtifacts(serialRun, serialRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
      codesign.writeArtifacts(overlapRun, overlapRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    rows.push({
      computeUnits: cu,
      arithmeticIntensity: ai,
      serialLatencyP95: serialLat,
      overlapLatencyP95: overlapLat,
      speedup: Number(speedup.toFixed(4)),
      regime: Math.ceil(cu / SPEED) > Math.ceil(BYTES_IN / BANDWIDTH) ? "compute-bound" : "memory-bound",
    });
  }

  const maxSpeedup = rows.reduce((mx, r) => Math.max(mx, r.speedup), 0);
  const peakRow = rows.reduce((pk, r) => r.speedup > pk.speedup ? r : pk, rows[0]);

  const summary = {
    experiment: "ch11-cross-stream-overlap",
    catalogId: "S2",
    hypothesis: "overlap (max) beats serial (sum); speedup peaks near ridge AI=2.5; same signature as P1",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS, ridgeAI: SPEED / BANDWIDTH },
    rows,
    conclusion: {
      overlapAlwaysLowerOrEqual: rows.every(r => r.overlapLatencyP95 <= r.serialLatencyP95),
      maxSpeedup: Number(maxSpeedup.toFixed(4)),
      speedupPeakAtAI: peakRow.arithmeticIntensity,
      peakNearRidge: Math.abs(peakRow.arithmeticIntensity - SPEED / BANDWIDTH) <= 1.5,
      sameFormulaAsP1: true,
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
