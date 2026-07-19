/**
 * ============================================================================
 * EXPERIMENT: ch15-pipeline-parallelism — Pipeline parallelism (serial stages)
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 15.
 * CATALOG ID: P2 (RESEARCHCTL-005, doc02).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * A K-stage pipeline on K devices has the same per-request latency as a single
 * device (K × C/K = C), but higher aggregate throughput because K devices
 * process different requests concurrently. At low request count (low
 * concurrency), pipeline bubbles make throughput worse (devices idle waiting
 * for the previous stage). At high concurrency, throughput approaches K× the
 * single-device rate.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN DEVICES SUFFICE
 * ----------------------------------------------------------------------------
 * PP is modeled as K serial stages, each pinned to a different device via
 * supportedDevices. The simulator processes stages serially within each
 * request but different devices can process different requests concurrently
 * (each device is single-slot, but requests overlap across stages). The built-in
 * bandwidth_device handles this directly; no custom device is needed.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does a K=4 pipeline achieve higher throughput than K=1 (single device) at
 *    high concurrency? (yes, approaching 4×)
 * 2. Does per-request latency remain similar for K=1 and K=4? (yes, both sum
 *    to C/speed)
 * 3. Do pipeline bubbles (low device utilization) appear at low concurrency?
 *    (yes, devices idle between stages)
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * K=1: 1 bandwidth_device, 1 stage "s1" with computeUnits=C, bytesIn=B.
 * K=4: 4 bandwidth_devices (pp0–pp3), 4 serial stages "s1"–"s4" each with
 *   computeUnits=C/4 and bytesIn=B/4, each stage's supportedDevices pinned to
 *   its device. Poisson workload, count=200, sweep meanInterarrivalNs to vary
 *   concurrency: tight (10ns) = high concurrency, wide (500ns) = low.
 * Metrics: p95 latency, throughput (custom callback), device utilization.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - At high concurrency: K=4 throughput ≈ 4× K=1 throughput.
 * - At low concurrency: K=4 throughput lower (bubbles); utilization lower.
 * - Per-request p95 latency similar for both K (both sum to C/speed).
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Validates the model of PP as "throughput scaling via stage overlap, with
 * bubble cost at low concurrency". Explains why PP is preferred for
 * throughput-oriented serving with high batch sizes, not for single-query
 * low-latency inference.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch15-parallelism/p2-pipeline-parallelism.js
 * ============================================================================
 */

const codesign = require("codesign");
const { throughputMetric } = require("../lib/metrics");

const EXPERIMENT_ID = "EXP-CH15-P2-PP";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch15-parallelism/p2-pp";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SPEED = 20;
const BANDWIDTH = 8;
const COUNT = 200;
const CU = 4000;
const BYTES = 1000;
const CONCURRENCY_SWEEP = [10, 50, 100, 200, 500]; // meanInterarrivalNs
const K_VALUES = [1, 4];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildPipelineRun(name, K, meanInterarrivalNs) {
  const builder = codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim");

  const stageCU = CU / K;
  const stageBytes = Math.ceil(BYTES / K);

  // K devices, each pinned to one stage
  builder.topology(t => {
    for (let i = 0; i < K; i++) {
      t.bandwidthDevice(`pp${i}`, {
        speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: 0,
      });
    }
  });

  builder.workload(w => {
    w.poisson({ count: COUNT, meanInterarrivalNs, seed: 42 });
    for (let i = 0; i < K; i++) {
      w.stage(`s${i + 1}`, {
        computeUnits: Math.max(1, stageCU),
        bytesIn: stageBytes,
        supportedDevices: [`pp${i}`],
      });
    }
  });

  return builder
    .policy("min_finish_time")
    .metrics(m => m
      .latencyP95("lat")
      .deviceUtilization("util")
      .callback("throughput", throughputMetric()));
}

function main() {
  const rows = [];
  for (const K of K_VALUES) {
    for (const meanIA of CONCURRENCY_SWEEP) {
      const run = buildPipelineRun(`PP K=${K} ia=${meanIA}`, K, meanIA);
      const res = run.run({ runId: `pp-K${K}-ia${meanIA}` });
      const lat = metric(res, "lat");
      const thr = metric(res, "throughput");
      const util = metric(res, "util");

      // Average utilization across K devices
      let avgUtil = 0;
      let nDevs = 0;
      for (const k in util) {
        avgUtil += util[k];
        nDevs++;
      }
      avgUtil = nDevs > 0 ? avgUtil / nDevs : 0;

      if (K === 4 && meanIA === 10) {
        codesign.writeArtifacts(run, res, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
      }

      rows.push({
        K,
        meanInterarrivalNs: meanIA,
        concurrency: meanIA <= 50 ? "high" : meanIA <= 200 ? "medium" : "low",
        latencyP95: lat,
        throughput: Number((thr * 1e6).toFixed(4)), // per-microsecond for readability
        avgUtilization: Number(avgUtil.toFixed(4)),
      });
    }
  }

  // Compute throughput ratios
  const summary = {
    experiment: "ch15-pipeline-parallelism",
    catalogId: "P2",
    hypothesis: "K=4 pipeline throughput approaches 4x K=1 at high concurrency; bubbles at low",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, count: COUNT },
    rows,
    conclusion: (() => {
      const results = {};
      for (const meanIA of CONCURRENCY_SWEEP) {
        const k1 = rows.find(r => r.K === 1 && r.meanInterarrivalNs === meanIA);
        const k4 = rows.find(r => r.K === 4 && r.meanInterarrivalNs === meanIA);
        if (k1 && k4) {
          results[`ia=${meanIA}`] = {
            throughputRatio: Number((k4.throughput / k1.throughput).toFixed(4)),
            latencyRatio: Number((k4.latencyP95 / k1.latencyP95).toFixed(4)),
          };
        }
      }
      const highConc = results["ia=10"];
      const lowConc = results["ia=500"];
      return {
        throughputRatios: results,
        highConcurrencyRatioApproaches4: highConc ? highConc.throughputRatio > 2.5 : false,
        lowConcurrencyBubbles: lowConc ? lowConc.throughputRatio < 1.5 : false,
      };
    })(),
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
