/**
 * ============================================================================
 * EXPERIMENT: E5 — Compression trade-off: fewer bytes, more compute
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 5.
 * CATALOG ID: E5 (RESEARCHCTL-004).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * On a memory-bound bandwidth_device, halving bytesIn while adding
 * decompression computeUnits lowers latency. On a compute-bound device (high
 * AI), the same change raises latency. The crossover occurs at the roofline
 * ridge.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN SUFFICES
 * ----------------------------------------------------------------------------
 * The bandwidth_device naturally models the trade: halving bytes halves
 * transfer time, adding computeUnits raises compute time. The serial sum
 * captures the total; whichever term dominates determines whether compression
 * helps.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. At low AI (memory-bound): compressed variant (half bytes + decompress CU)
 *    has lower latency than uncompressed.
 * 2. At high AI (compute-bound): compressed variant has higher latency.
 * 3. There is a crossover point near the roofline ridge (AI=2.5).
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * One bandwidth_device (speed=20, bw=8, ridge at AI=2.5). For each
 * computeUnits in the sweep, run two variants:
 *   - Uncompressed: bytesIn=1000, computeUnits=cu
 *   - Compressed:   bytesIn=500, computeUnits=cu+200 (decompress overhead)
 * Compare p95 latency. The crossover is where compressed latency exceeds
 * uncompressed.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - At AI < 2.5: compressed wins (transfer halved, compute overhead small).
 * - At AI > 2.5: uncompressed wins (compute-bound; extra decompress CU hurts).
 * - Crossover near AI=2.5.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Decides whether on-the-fly decompression is worth the compute cost for a
 * given workload and device.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch05-storage/e5-compression-tradeoff.js
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH5-E5-COMPRESSION";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch05-storage/e5-compression";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-004";
const SPEED = 20;
const BANDWIDTH = 8;
const COUNT = 50;
const BYTES_UNCOMPRESSED = 1000;
const BYTES_COMPRESSED = 500;
const DECOMPRESS_CU = 200;
const COMPUTE_UNITS_SWEEP = [500, 1000, 2000, 3000, 4000, 8000];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(name, computeUnits, bytesIn) {
  return codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("gpu0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: 0,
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
  for (const cu of COMPUTE_UNITS_SWEEP) {
    const ai = cu / BYTES_UNCOMPRESSED;

    const uncompRun = buildRun(`uncompressed cu=${cu}`, cu, BYTES_UNCOMPRESSED);
    const compRun = buildRun(`compressed cu=${cu}+${DECOMPRESS_CU}`, cu + DECOMPRESS_CU, BYTES_COMPRESSED);

    const uncompRes = uncompRun.run({ runId: `e5-uncomp-${cu}` });
    const compRes = compRun.run({ runId: `e5-comp-${cu}` });

    const uncompLat = metric(uncompRes, "lat");
    const compLat = metric(compRes, "lat");

    if (cu === COMPUTE_UNITS_SWEEP[COMPUTE_UNITS_SWEEP.length - 1]) {
      codesign.writeArtifacts(uncompRun, uncompRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
      codesign.writeArtifacts(compRun, compRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    rows.push({
      computeUnits: cu,
      arithmeticIntensity: ai,
      uncompressedLatency: uncompLat,
      compressedLatency: compLat,
      compressedWins: compLat < uncompLat,
      delta: uncompLat - compLat,
    });
  }

  const crossover = rows.find(r => !r.compressedWins);
  const summary = {
    experiment: "e5-compression-tradeoff",
    catalogId: "E5",
    hypothesis: "compressed wins below ridge (memory-bound), loses above (compute-bound)",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, ridgeAI: SPEED / BANDWIDTH, decompressOverheadCU: DECOMPRESS_CU },
    rows,
    conclusion: {
      ridgeAI: SPEED / BANDWIDTH,
      compressedWinsAtLowAI: rows[0].compressedWins,
      uncompressedWinsAtHighAI: !rows[rows.length - 1].compressedWins,
      crossoverAtAI: crossover ? crossover.arithmeticIntensity : null,
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
