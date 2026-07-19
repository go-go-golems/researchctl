/**
 * ============================================================================
 * EXPERIMENT: ch17-d3-batching — Latency-first vs throughput-first batching
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 17.
 * CATALOG ID: D3 (RESEARCHCTL-005, doc02).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * At low load, batch=1 minimizes per-request latency (no batching wait, fastest
 * dispatch). At high load, larger batches raise throughput (weight loads
 * amortized over more compute = higher arithmetic intensity, fewer total
 * passes) but add per-request latency (must wait for B requests to arrive before
 * the batch dispatches). The crossover is a roofline/queueing trade-off.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN DEVICES SUFFICE
 * ----------------------------------------------------------------------------
 * Batching is modeled as: a batch of B real requests is ONE simulator request
 * with computeUnits = B × perRequestCU and bytesIn = perRequestBytes (weights
 * loaded once, amortized). The number of batch-passes is count/B, and the
 * interarrival of batches is B × the real-request interarrival (a batch forms
 * after B arrivals). This keeps total offered load constant across batch sizes
 * while capturing the amortization (higher AI) and the batching delay (longer
 * wait per request at large B).
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. At low load, does batch=1 give the lowest per-request latency? (yes)
 * 2. At high load, does a larger batch give higher throughput? (yes, because
 *    amortized memory means more compute per ns)
 * 3. Is there a crossover where throughput-first (large B) beats latency-first
 *    (small B) on throughput but loses on latency? (yes)
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * One bandwidth_device (speed=20, bw=8, setupNs=200).
 * A batch of B real requests is modeled as:
 *   count = floor(60 / B)        — fewer batch passes
 *   meanInterarrivalNs = B × μ   — batches form at 1/B the real rate
 *   computeUnits = B × 1000      — B requests' compute in one pass
 *   bytesIn = 2000              — weights loaded ONCE (amortization)
 *   → AI = B×1000 / 2000 = B/2  (rises with batch size)
 *   → service = 200 + 250 + 50×B (sub-linear: transfer fixed, compute grows)
 *
 * Two load levels:
 *   Low load:  real μ = 5000 ns (no queuing; pure latency/throughput comparison)
 *   High load: real μ = 500 ns  (heavy queuing; throughput matters)
 *
 * Per-request latency ≈ per-batch latency (all B requests in the batch finish
 * together). Throughput = total_real_requests / total_time = (count × B) / makespan.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * Low load:
 *   - B=1: lowest per-request latency (500 ns; no batching wait).
 *   - B=16: higher per-request latency (1250 ns processing + batching delay).
 *   - Throughput similar across batches (no queuing; device not saturated).
 *
 * High load:
 *   - B=1: high p95 (queueing; 60 requests pile up on one device).
 *   - B=4-8: lower p95 (fewer passes, each more efficient; queueing relief).
 *   - B=16: p95 may rise again (each pass is heavy; few but long passes).
 *   - Throughput (real req/ns) rises with B due to amortization.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Guides batch-size selection: small batches for latency-sensitive serving,
 * large batches for throughput-oriented batch jobs. The crossover identifies
 * the operating point where the two objectives flip.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch17-disaggregation/d3-batching.js
 * ============================================================================
 */

const codesign = require("codesign");
const { throughputMetric } = require("../lib/metrics");

const EXPERIMENT_ID = "EXP-CH17-D3-BATCH";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch17-disaggregation/d3";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const TOTAL_REQUESTS = 60;
const SEED = 42;
const SPEED = 20;
const BANDWIDTH = 8;
const SETUP_NS = 200;
const BASE_CU = 1000;
const BASE_BYTES = 2000;

const BATCH_SIZES = [1, 2, 4, 8, 16];
const LOAD_LEVELS = [
  { label: "low-load", realMeanIa: 5000 },
  { label: "high-load", realMeanIa: 500 },
];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(name, batchB, realMeanIa) {
  const batchCount = Math.floor(TOTAL_REQUESTS / batchB);
  const batchMeanIa = batchB * realMeanIa;
  return codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("dev0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS,
    }))
    .workload(w => w
      .poisson({ count: batchCount, meanInterarrivalNs: batchMeanIa, seed: SEED })
      .stage("batch_infer", {
        computeUnits: batchB * BASE_CU,
        bytesIn: BASE_BYTES,
        supportedDevices: ["dev0"],
      }))
    .policy("first_available")
    .metrics(m => m
      .latencyP95("lat")
      .deviceUtilization("util")
      .callback("throughput", throughputMetric()));
}

function main() {
  const rows = [];

  for (const load of LOAD_LEVELS) {
    for (const B of BATCH_SIZES) {
      const ai = (B * BASE_CU) / BASE_BYTES;
      const batchCount = Math.floor(TOTAL_REQUESTS / B);
      const name = "B=" + B + " " + load.label;
      const run = buildRun(name, B, load.realMeanIa);
      const result = run.run({ runId: "d3-B" + B + "-" + load.label });

      const lat = metric(result, "lat");
      const util = metric(result, "util");
      const rawThroughput = metric(result, "throughput");
      // Real-request throughput = batch throughput × B
      const realThroughput = rawThroughput * B;

      rows.push({
        loadLevel: load.label,
        realMeanInterarrivalNs: load.realMeanIa,
        batchSize: B,
        batchCount: batchCount,
        arithmeticIntensity: ai,
        latencyP95PerRequest: lat,
        deviceUtilization: util && util.dev0 != null ? Number(util.dev0.toFixed(4)) : null,
        realRequestThroughput: Number(realThroughput.toFixed(8)),
      });

      if (load.label === "high-load" && B === BATCH_SIZES[BATCH_SIZES.length - 1]) {
        codesign.writeArtifacts(run, result, {
          out: OUT, events: EVENTS, projectId: PROJECT_ID,
        });
      }
    }
  }

  const highLoadRows = rows.filter(r => r.loadLevel === "high-load");
  const lowLoadRows = rows.filter(r => r.loadLevel === "low-load");
  const lowLoadBestLat = lowLoadRows.reduce((best, r) =>
    r.latencyP95PerRequest < best.latencyP95PerRequest ? r : best, lowLoadRows[0]);
  const highLoadBestLat = highLoadRows.reduce((best, r) =>
    r.latencyP95PerRequest < best.latencyP95PerRequest ? r : best, highLoadRows[0]);
  const highLoadMaxTput = highLoadRows.reduce((max, r) =>
    r.realRequestThroughput > max.realRequestThroughput ? r : max, highLoadRows[0]);

  const summary = {
    experiment: "ch17-d3-batching",
    catalogId: "D3",
    hypothesis: "small batch wins latency at low load; large batch wins throughput at high load",
    device: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS, ridgeAI: SPEED / BANDWIDTH },
    rows,
    conclusion: {
      lowLoadBestLatencyBatch: lowLoadBestLat.batchSize,
      lowLoadBestLatency: lowLoadBestLat.latencyP95PerRequest,
      highLoadBestLatencyBatch: highLoadBestLat.batchSize,
      highLoadBestLatency: highLoadBestLat.latencyP95PerRequest,
      highLoadMaxThroughputBatch: highLoadMaxTput.batchSize,
      highLoadMaxThroughput: highLoadMaxTput.realRequestThroughput,
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
