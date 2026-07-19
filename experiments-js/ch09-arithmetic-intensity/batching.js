/**
 * ============================================================================
 * EXPERIMENT: ch09-batching — Batching amortizes memory over more compute (F5)
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 9.
 * CATALOG ID: F5 (RESEARCHCTL-005, doc 01).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * "Batching is a very common and practical way to increase arithmetic intensity
 * — memory access is amortized over multiple computations." Scaling
 * computeUnits while holding bytesIn (shared weights) roughly fixed raises AI
 * and lowers per-unit-work latency, because the weight bytes are reused across
 * more compute.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * The roofline prediction that batching amortizes shared memory traffic. This
 * determines the economical batch size for a serving system and the throughput
 * curve of batched inference.
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * One bandwidth_device (speed=20, bw=8, ridge AI=2.5). Fixed count=50.
 * Scale batch size via computeUnits {1000, 2000, 4000, 8000, 16000} with bytesIn
 * growing sub-linearly {1000, 1200, 1400, 1600, 1800} — the weights are shared,
 * so total bytes grow much slower than compute.
 *
 * Per-unit-work latency = latency / computeUnits. As batch grows, the shared
 * weight transfer is amortized over more compute, so per-unit-work latency
 * drops. AI = computeUnits / bytesIn rises.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - AI rises monotonically as batch grows.
 * - Per-unit-work latency falls monotonically.
 * - At large batch sizes, per-unit-work latency approaches the compute-only
 *   floor (transfer becomes negligible relative to compute).
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Predicts the throughput curve of batched inference, which determines the
 * economical batch size for a serving system. Feeds into the latency-vs-
 * throughput batching tradeoff (D3, ch17).
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch09-arithmetic-intensity/batching.js
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH09-F5-BATCHING";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch09/batching";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SPEED = 20;
const BANDWIDTH = 8;
const SETUP_NS = 0;
const COUNT = 50;
const BATCH_CU = [1000, 2000, 4000, 8000, 16000];
const BATCH_BYTES = [1000, 1200, 1400, 1600, 1800];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(name, runId, computeUnits, bytesIn) {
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
  for (let i = 0; i < BATCH_CU.length; i++) {
    const cu = BATCH_CU[i];
    const bytes = BATCH_BYTES[i];
    const ai = cu / bytes;
    const transfer = Math.ceil(bytes / BANDWIDTH);
    const compute = Math.ceil(cu / SPEED);

    const run = buildRun(`batch cu=${cu}`, `batch-${cu}`, cu, bytes);
    const res = run.run({ runId: `batch-${cu}` });
    const lat = metric(res, "lat");

    if (i === BATCH_CU.length - 1) {
      codesign.writeArtifacts(run, res, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    rows.push({
      batchSize: cu,
      bytesIn: bytes,
      arithmeticIntensity: Number(ai.toFixed(4)),
      transferNs: transfer,
      computeNs: compute,
      latencyP95: lat,
      perUnitWorkLatency: Number((lat / cu).toFixed(6)),
      regime: compute > transfer ? "compute-bound" : "memory-bound",
    });
  }

  const summary = {
    experiment: "ch09-batching",
    catalogId: "F5",
    hypothesis: "scaling compute with sublinear bytes raises AI and lowers per-unit-work latency",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, ridgeAI: SPEED / BANDWIDTH },
    rows,
    conclusion: {
      aiRisesMonotonically: rows.every((r, i) => i === 0 || r.arithmeticIntensity > rows[i - 1].arithmeticIntensity),
      perUnitWorkFallsMonotonically: rows.every((r, i) => i === 0 || r.perUnitWorkLatency < rows[i - 1].perUnitWorkLatency),
      maxAIGain: Number((rows[rows.length - 1].arithmeticIntensity / rows[0].arithmeticIntensity).toFixed(4)),
      maxPerUnitWorkReduction: Number((rows[0].perUnitWorkLatency / rows[rows.length - 1].perUnitWorkLatency).toFixed(4)),
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
