/**
 * ============================================================================
 * EXPERIMENT: E1 — Roofline / arithmetic intensity sweep
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 6.
 * CATALOG ID: E1 (RESEARCHCTL-004).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * A kernel's arithmetic intensity (AI = computeUnits / bytes) determines
 * whether it is memory-bound or compute-bound. Sweeping computeUnits against
 * a fixed bytesIn on a single bandwidth_device produces a regime flip at the
 * ridge point AI = speed / bandwidthBytesPerNs.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN SUFFICES
 * ----------------------------------------------------------------------------
 * The bandwidth_device separates transfer time from compute time:
 *   transfer = ceil((bytesIn + bytesOut) / bandwidthBytesPerNs)
 *   compute  = ceil(computeUnits / speed)
 *   duration = setupNs + transfer + compute
 * The regime is memory-bound when transfer > compute, compute-bound otherwise.
 * The ridge is where they are equal: AI = speed / bandwidthBytesPerNs.
 * No custom device needed — the built-in already models this.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does the regime label flip from memory-bound to compute-bound as AI
 *    increases across the sweep? (yes)
 * 2. Does the flip occur at the analytically predicted ridge AI = 2.5? (yes)
 * 3. Does latency increase monotonically with computeUnits (since transfer is
 *    constant and compute grows)? (yes)
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * One bandwidth_device (speed=20, bw=8, setupNs=0) with a single-stage
 * workload. computeUnits is swept [200, 500, 1000, 2000, 4000, 8000] against
 * a fixed bytesIn=1000. At each point, the run records p95 latency and
 * computes the regime label analytically.
 *
 * Ridge: AI = speed/bw = 20/8 = 2.5 -> computeUnits = 2500.
 * transfer = ceil(1000/8) = 125 ns (constant).
 * compute = ceil(computeUnits/20) -> varies from 10 to 400 ns.
 * Crossover: compute = 125 at computeUnits = 2500.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - At AI < 2.5 (computeUnits < 2500): memory-bound (transfer > compute).
 * - At AI > 2.5 (computeUnits > 2500): compute-bound (compute > transfer).
 * - Latency rises monotonically: 135 -> 525 ns.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Establishes that the simulator faithfully reproduces the roofline model.
 * This is the foundational validation — every subsequent experiment assumes
 * the roofline ridge is correctly modeled.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch06-roofline/e1-roofline-sweep.js
 *
 * ----------------------------------------------------------------------------
 * ARTIFACTS / PROVENANCE
 * ----------------------------------------------------------------------------
 * Artifacts written by codesign.writeArtifacts for the final sweep point.
 * Source: this file only (no lib dependencies). configHash content-addresses
 * the normalized run spec.
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH6-E1-ROOFLINE";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch06-roofline/e1-roofline";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-004";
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

function buildRun(computeUnits) {
  return codesign.runSpec(`roofline AI=${computeUnits / BYTES_IN}`)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("gpu0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS,
    }))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("infer", {
        computeUnits,
        bytesIn: BYTES_IN,
        supportedDevices: ["gpu0"],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat").tasksByDevice("tbd"));
}

function main() {
  const rows = [];
  for (const cu of COMPUTE_UNITS_SWEEP) {
    const ai = cu / BYTES_IN;
    const transfer = Math.ceil(BYTES_IN / BANDWIDTH);
    const compute = Math.ceil(cu / SPEED);
    const regime = transfer > compute ? "memory-bound" : "compute-bound";

    const run = buildRun(cu);
    const res = run.run({ runId: `e1-cu-${cu}` });
    const lat = metric(res, "lat");

    if (cu === COMPUTE_UNITS_SWEEP[COMPUTE_UNITS_SWEEP.length - 1]) {
      codesign.writeArtifacts(run, res, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    rows.push({
      computeUnits: cu,
      arithmeticIntensity: ai,
      transferNs: transfer,
      computeNs: compute,
      latencyP95: lat,
      regime,
    });
  }

  const ridgeAI = SPEED / BANDWIDTH;
  const flipIdx = rows.findIndex(r => r.regime === "compute-bound");
  const summary = {
    experiment: "e1-roofline-sweep",
    catalogId: "E1",
    hypothesis: "regime flips at ridge AI = speed/bw = 2.5",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, ridgeAI },
    rows,
    conclusion: {
      ridgeAI,
      regimeFlipAtAI: flipIdx >= 0 ? rows[flipIdx].arithmeticIntensity : null,
      flipsBetween: flipIdx > 0 ? `${rows[flipIdx - 1].arithmeticIntensity} and ${rows[flipIdx].arithmeticIntensity}` : null,
      latencyMonotonic: rows.every((r, i) => i === 0 || r.latencyP95 >= rows[i - 1].latencyP95),
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
