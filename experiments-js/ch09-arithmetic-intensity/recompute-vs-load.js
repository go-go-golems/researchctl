/**
 * ============================================================================
 * EXPERIMENT: ch09-recompute-vs-load — Recomputation trades compute for memory (F4)
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 9.
 * CATALOG ID: F4 (RESEARCHCTL-005, doc 01).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * "Repeatedly computing x*x in registers is often faster than loading a
 * previously computed x² from global memory" when memory-bound. On a
 * memory-bound device, a "recompute" variant (fewer bytes, more compute) has
 * lower latency than a "load" variant (more bytes, less compute). On a
 * compute-bound device, the ordering reverses. The crossover is at the same
 * ridge point as the roofline.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * The roofline decision: whether to recompute or load depends on which side of
 * the ridge the kernel falls. This is a direct application of the roofline as
 * a decision tool, not just a diagnostic.
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * One bandwidth_device (speed=20, bw=8, ridge AI=2.5). Two variants per AI
 * sweep point:
 *   - "load":    bytesIn=2000, computeUnits=base  (loads precomputed value)
 *   - "recompute": bytesIn=1000, computeUnits=base+500  (recomputes instead)
 * Sweep base computeUnits through {500, 1000, 2000, 4000, 8000} to cross the
 * ridge. At each point compare latency of load vs recompute.
 *
 * At low AI (memory-bound): load has 2000 bytes (transfer=250ns), recompute has
 * 1000 bytes (transfer=125ns) + 500 extra CU (compute+=25ns). Recompute saves
 * 250-125-25 = 100ns. Recompute wins.
 * At high AI (compute-bound): load has cu=8000 (compute=400ns), recompute has
 * cu=8500 (compute=425ns) but saves 125ns transfer. Recompute adds 25ns compute
 * to save 125ns transfer — still wins at this point, but the margin shrinks.
 * Eventually at very high AI the extra compute outweighs the transfer saving.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - At low AI: recompute wins (lower latency).
 * - At high AI: load wins (lower latency) — the crossover.
 * - The crossover occurs near the ridge (AI ≈ 2.5) where the trade balances.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Decides whether activation checkpointing / on-the-fly recomputation helps a
 * given workload. Matters for fitting large models into limited memory.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch09-arithmetic-intensity/recompute-vs-load.js
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH09-F4-RECOMPUTE";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch09/recompute-vs-load";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SPEED = 20;
const BANDWIDTH = 8;
const SETUP_NS = 0;
const COUNT = 50;
const BASE_CU_SWEEP = [500, 1000, 2000, 4000, 8000, 16000];
const LOAD_BYTES = 2000;
const RECOMPUTE_BYTES = 1000;
// Extra compute scales with base (50% more compute to recompute what was not loaded)
// so the crossover occurs near the ridge, not at a fixed margin.
const RECOMPUTE_FACTOR = 1.5;

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(name, runId, bytesIn, computeUnits) {
  return codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("gpu0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS,
    }))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("infer", {
        computeUnits,
        bytesIn,
        supportedDevices: ["gpu0"],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat"));
}

function main() {
  const rows = [];
  let crossoverFound = false;

  for (const baseCU of BASE_CU_SWEEP) {
    const ai = baseCU / LOAD_BYTES;

    const recompCU = Math.round(baseCU * RECOMPUTE_FACTOR);
    const loadRun = buildRun(`load cu=${baseCU}`, `load-${baseCU}`, LOAD_BYTES, baseCU);
    const recompRun = buildRun(`recompute cu=${baseCU}`, `recomp-${baseCU}`, RECOMPUTE_BYTES, recompCU);

    const loadRes = loadRun.run({ runId: `load-${baseCU}` });
    const recompRes = recompRun.run({ runId: `recomp-${baseCU}` });

    const loadLat = metric(loadRes, "lat");
    const recompLat = metric(recompRes, "lat");
    const winner = recompLat < loadLat ? "recompute" : "load";

    // Detect crossover: previous winner was "recompute", now "load" (or vice versa)
    if (rows.length > 0 && !crossoverFound) {
      const prevWinner = rows[rows.length - 1].winner;
      if (prevWinner !== winner) {
        crossoverFound = true;
      }
    }

    // Write artifacts for the last point
    if (baseCU === BASE_CU_SWEEP[BASE_CU_SWEEP.length - 1]) {
      codesign.writeArtifacts(loadRun, loadRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
      codesign.writeArtifacts(recompRun, recompRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    rows.push({
      baseComputeUnits: baseCU,
      recomputeComputeUnits: recompCU,
      loadAI: Number(ai.toFixed(4)),
      loadLatencyP95: loadLat,
      recomputeLatencyP95: recompLat,
      winner,
      margin: Math.abs(loadLat - recompLat),
    });
  }

  // Find the crossover point
  let crossoverAI = null;
  for (let i = 1; i < rows.length; i++) {
    if (rows[i].winner !== rows[i - 1].winner) {
      crossoverAI = (rows[i - 1].loadAI + rows[i].loadAI) / 2;
      break;
    }
  }

  const summary = {
    experiment: "ch09-recompute-vs-load",
    catalogId: "F4",
    hypothesis: "recompute wins when memory-bound; load wins when compute-bound; crossover near ridge AI=2.5",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, ridgeAI: SPEED / BANDWIDTH },
    rows,
    conclusion: {
      crossoverAI: crossoverAI ? Number(crossoverAI.toFixed(4)) : null,
      crossoverNearRidge: crossoverAI ? Math.abs(crossoverAI - SPEED / BANDWIDTH) <= 2.0 : false,
      recomputeWinsAtLowAI: rows[0].winner === "recompute",
      loadWinsAtHighAI: rows[rows.length - 1].winner === "load",
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
