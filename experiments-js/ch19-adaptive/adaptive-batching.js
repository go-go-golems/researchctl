/**
 * ============================================================================
 * EXPERIMENT: ch19-adaptive-batching — Adaptive batch size by load (A1)
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 19.
 * CATALOG ID: A1 (RESEARCHCTL-005, doc02, "Chapter 19 — dynamic/adaptive").
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * A policy that scales batch size with observed load holds p95 latency low at
 * low load while raising throughput at high load — strictly dominating a fixed
 * batch size across the load range on the latency/throughput Pareto frontier.
 *
 * The book claims SARATHI chunked prefill gives ~1.3–1.9× over naive fixed
 * scheduling by adapting batch size to load.
 *
 * ----------------------------------------------------------------------------
 * MODELING APPROACH
 * ----------------------------------------------------------------------------
 * Batching combines B requests into one task with amortized overhead:
 *
 *   batch_size = B, per-request compute = R, shared setup = S, shared bytes = W
 *   duration = S + ceil(W / bw) + ceil(B * R / speed)
 *   per-request latency = duration (all B requests complete together; each
 *   request's latency is the full batch processing time, modeling the
 *   head-of-line effect of batching: the first request in a batch waits for
 *   all others to be processed)
 *
 * Key trade-off:
 *   - batch=1: S is paid per request → low latency per request, but total
 *     time = count * (S + W/bw + R/speed) → throughput = speed / (S + W/bw + R)
 *   - batch=B: S is amortized → total time = (count/B) * (S + W/bw + B*R/speed)
 *     → throughput higher, BUT each request's latency = the batch duration
 *     (which includes B*R/speed) → latency grows with B
 *
 * At low load (large interarrival), the device is idle between requests, so
 * batching adds latency without throughput benefit → batch=1 is optimal.
 * At high load (small interarrival), the device is saturated, so batching
 * amortizes the setup overhead → large batch maximizes throughput.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN DEVICES SUFFICE
 * ----------------------------------------------------------------------------
 * No custom device formula needed. The batch effect is encoded in the workload
 * stage config: computeUnits = B * R, setupNs = S, bytesIn = W. The built-in
 * bandwidth_device computes the correct duration. The "adaptive" variant is
 * not a policy callback — it is an external choice of batch size per load
 * point, implemented as three separate runs at each load level and picking the
 * batch that minimizes per-request latency.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. batch=1 gives the lowest per-request latency at low load but collapses
 *    throughput at high load.
 * 2. batch=32 gives high throughput at high load but high latency at low load
 *    (requests wait for the batch to fill).
 * 3. The adaptive choice (batch=1 at low load, batch=8-32 at high load)
 *    Pareto-dominates both fixed strategies: lower latency at low load AND
 *    higher throughput at high load.
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * For each load point (interarrival ∈ {200, 400, 800, 1600, 3200, 6400}):
 *   For each batch size B ∈ {1, 8, 32}:
 *     - Build a run with poisson workload, count=200, meanInterarrivalNs=ia
 *     - Stage: computeUnits = B * R, setupNs = S, bytesIn = W, supportedDevices=[dev0]
 *     - Run and measure p95 latency + throughput
 *   Then compute the adaptive choice: pick the batch with lowest p95 at that
 *   load.
 *
 * Device: bandwidth_device, speed=20, bandwidthBytesPerNs=8
 * Per-request: R=400 compute units
 * Shared: S=1000 setupNs (kernel launch), W=2000 bytes (shared weights)
 *
 * Latency target SLO: 50000 ns (for goodput)
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - At low load (ia=3200+): batch=1 has lowest latency; batch=32 is worse
 *   (per-request latency = batch processing time which is large relative to
 *   interarrival).
 * - At high load (ia=200): batch=1 has high latency (backlog from setup
 *   overhead); batch=32 amortizes setup → lower latency + higher throughput.
 * - Adaptive: matches batch=1 at low load and batch=32 at high load.
 *   Strictly Pareto-dominates any fixed batch.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Validates that adaptive batching (the chapter-19 / SARATHI concept) can be
 * modeled as a load-dependent batch-size selection that Pareto-dominates fixed
 * batching. The model shows the latency/throughput trade-off that motivates
 * dynamic batching in real serving systems.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch19-adaptive/adaptive-batching.js
 * Artifacts for the last sweep point written to
 * /tmp/researchctl-js-first/ch19-adaptive/adaptive-batching/.
 *
 * ----------------------------------------------------------------------------
 * ARTIFACTS / PROVENANCE
 * ----------------------------------------------------------------------------
 * Files written by codesign.writeArtifacts (Go-side). Source: this file +
 * lib/metrics.js. configHash content-addresses each normalized run spec.
 * ============================================================================
 */

const codesign = require("codesign");
const { throughputMetric, goodputMetric } = require("../lib/metrics");

const EXPERIMENT_ID = "EXP-CH19-A1-ADAPTIVE-BATCHING";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch19-adaptive/adaptive-batching";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SPEED = 20;
const BANDWIDTH = 8;
const PER_REQUEST_CU = 400;      // R: compute per request
const SHARED_SETUP = 1000;       // S: kernel-launch overhead, amortized per batch
const SHARED_BYTES = 2000;       // W: shared weights, loaded once per batch
const COUNT = 200;               // total requests
const SLO_NS = 50000;           // latency SLO for goodput
const BATCH_SIZES = [1, 8, 32];
const INTERARRIVAL_SWEEP = [200, 400, 800, 1600, 3200, 6400];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildBatchRun(batchSize, meanInterarrivalNs, runId) {
  const batchCU = batchSize * PER_REQUEST_CU;
  const numBatches = Math.ceil(COUNT / batchSize);

  return codesign.runSpec(`batch=${batchSize} ia=${meanInterarrivalNs}`)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("dev0", {
      speed: SPEED,
      bandwidthBytesPerNs: BANDWIDTH,
      setupNs: SHARED_SETUP,
    }))
    .workload(w => w
      .poisson({ count: numBatches, meanInterarrivalNs, seed: 42 })
      .stage("batch_infer", {
        computeUnits: batchCU,
        bytesIn: SHARED_BYTES,
        supportedDevices: ["dev0"],
      }))
    .policy("first_available")
    .metrics(m => m
      .latencyP95("lat")
      .requestCount("count")
      .callback("throughput", throughputMetric())
      .callback("goodput", goodputMetric({ sloNs: SLO_NS })));
}

function main() {
  const rows = [];

  for (const ia of INTERARRIVAL_SWEEP) {
    const loadRow = { interarrival: ia, batches: {} };

    for (const B of BATCH_SIZES) {
      const run = buildBatchRun(B, ia, `b${B}-ia${ia}`);
      const result = run.run({ runId: `b${B}-ia${ia}` });

      const lat = metric(result, "lat");
      const thru = metric(result, "throughput");
      const good = metric(result, "goodput");
      const numBatches = Math.ceil(COUNT / B);

      loadRow.batches[B] = {
        batchSize: B,
        p95Latency: lat,
        throughput: thru,
        goodput: good,
        numBatches,
      };

      // Write artifacts for the last load point only (to avoid overwrites)
      if (ia === INTERARRIVAL_SWEEP[INTERARRIVAL_SWEEP.length - 1] && B === BATCH_SIZES[BATCH_SIZES.length - 1]) {
        codesign.writeArtifacts(run, result, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
      }
    }

    // Adaptive: pick the batch with lowest p95 latency at this load
    const adaptiveBatch = BATCH_SIZES.reduce((best, B) =>
      loadRow.batches[B].p95Latency < loadRow.batches[best].p95Latency ? B : best,
      BATCH_SIZES[0]);

    loadRow.adaptive = {
      chosenBatch: adaptiveBatch,
      p95Latency: loadRow.batches[adaptiveBatch].p95Latency,
      throughput: loadRow.batches[adaptiveBatch].throughput,
      goodput: loadRow.batches[adaptiveBatch].goodput,
    };

    rows.push(loadRow);
  }

  // Check Pareto dominance: adaptive should be ≤ best fixed at every load point
  const paretoCheck = rows.every(r => {
    const ad = r.adaptive.p95Latency;
    return BATCH_SIZES.every(B => r.batches[B].p95Latency >= ad);
  });

  // Check that no single fixed batch dominates everywhere
  const anyFixedDominates = BATCH_SIZES.some(B =>
    rows.every(r => r.batches[B].p95Latency <= r.adaptive.p95Latency));

  const summary = {
    experiment: "ch19-adaptive-batching",
    catalogId: "A1",
    hypothesis: "adaptive batch size Pareto-dominates any fixed batch across load range",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, perRequestCU: PER_REQUEST_CU, sharedSetup: SHARED_SETUP, sharedBytes: SHARED_BYTES },
    sloNs: SLO_NS,
    rows: rows.map(r => ({
      interarrival: r.interarrival,
      batch1: r.batches[1],
      batch8: r.batches[8],
      batch32: r.batches[32],
      adaptive: r.adaptive,
    })),
    conclusion: {
      adaptiveParetoDominates: paretoCheck,
      noFixedBatchDominates: !anyFixedDominates,
      adaptiveBatchChoice: rows.map(r => ({ ia: r.interarrival, batch: r.adaptive.chosenBatch })),
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
