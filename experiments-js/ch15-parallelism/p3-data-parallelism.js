/**
 * ============================================================================
 * EXPERIMENT: ch15-data-parallelism — Data parallelism (replicas)
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 15.
 * CATALOG ID: P3 (RESEARCHCTL-005, doc02).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * N identical replicas with a round-robin (or min_finish_time) policy complete
 * approximately N× more requests per unit time than one replica, while
 * per-request p95 latency stays approximately constant (each request does the
 * same work on the same type of device). The throughput scales ~linearly with N;
 * the latency does not improve because each request still runs the full model.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN DEVICES SUFFICE
 * ----------------------------------------------------------------------------
 * DP is modeled as N identical bandwidth_device replicas with a spreading
 * policy (round_robin or min_finish_time). Each request is a single stage
 * running on one replica. The built-in devices and policies handle this
 * directly; no custom device is needed.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does throughput scale ~N× with N replicas? (yes)
 * 2. Does per-request p95 latency stay constant (or improve slightly due to
 *    reduced queuing)? (yes)
 * 3. Is the throughput scaling linear (not superlinear)? (yes, each replica
 *    adds one service lane)
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * N = 1, 2, 4 identical bandwidth_device replicas (dp0–dp3), each speed=20,
 * bw=8, setupNs=200. Single stage "infer" with computeUnits=4000, bytesIn=2000,
 * supportedDevices = all replicas. Poisson workload, count=200,
 * meanInterarrivalNs=50 (arrival rate exceeds single-replica service rate, so
 * queuing occurs with N=1). Policy: min_finish_time (routes to least-loaded
 * replica). Metrics: p95 latency, p99 latency, throughput.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - N=1: high p95 (queueing backlog), throughput limited by single device.
 * - N=2: throughput ~2×, p95 drops (less queuing).
 * - N=4: throughput ~4×, p95 ≈ per-task latency (no queuing).
 * - Throughput scaling is approximately linear: N=4 throughput ≈ 4 × N=1.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Validates the model of DP as "throughput scaling via replication, no latency
 * benefit". Explains why DP is the simplest scaling strategy for throughput-
 * oriented serving but does not help single-request latency. The cost is N×
 * memory (each replica holds a full model copy).
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch15-parallelism/p3-data-parallelism.js
 * ============================================================================
 */

const codesign = require("codesign");
const { throughputMetric, tailLatencyMetric } = require("../lib/metrics");

const EXPERIMENT_ID = "EXP-CH15-P3-DP";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch15-parallelism/p3-dp";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SPEED = 20;
const BANDWIDTH = 8;
const SETUP_NS = 200;
const COUNT = 200;
const MEAN_IA = 50;
const CU = 4000;
const BYTES = 2000;
const N_VALUES = [1, 2, 4];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(name, N) {
  const builder = codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim");

  builder.topology(t => {
    for (let i = 0; i < N; i++) {
      t.bandwidthDevice(`dp${i}`, {
        speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS,
      });
    }
  });

  const allDevs = [];
  for (let i = 0; i < N; i++) allDevs.push(`dp${i}`);

  builder.workload(w => w
    .poisson({ count: COUNT, meanInterarrivalNs: MEAN_IA, seed: 42 })
    .stage("infer", { computeUnits: CU, bytesIn: BYTES, supportedDevices: allDevs }));

  return builder
    .policy("min_finish_time")
    .metrics(m => m
      .latencyP95("lat95")
      .callback("lat99", tailLatencyMetric({ percentile: 99 }))
      .callback("throughput", throughputMetric()));
}

function main() {
  const rows = [];
  for (const N of N_VALUES) {
    const run = buildRun(`DP N=${N}`, N);
    const res = run.run({ runId: `dp-N${N}` });
    const lat95 = metric(res, "lat95");
    const lat99 = metric(res, "lat99");
    const thr = metric(res, "throughput");

    if (N === 4) {
      codesign.writeArtifacts(run, res, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    rows.push({
      replicas: N,
      latencyP95: lat95,
      latencyP99: lat99,
      throughput: Number((thr * 1e6).toFixed(4)),
    });
  }

  const baseline = rows[0];
  const summary = {
    experiment: "ch15-data-parallelism",
    catalogId: "P3",
    hypothesis: "Throughput scales ~Nx; latency stays constant or drops from less queuing",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS, count: COUNT, meanInterarrivalNs: MEAN_IA },
    rows,
    conclusion: (() => {
      const tputRatios = rows.map(r => ({
        N: r.replicas,
        throughputRatio: Number((r.throughput / baseline.throughput).toFixed(4)),
        latencyRatio: Number((r.latencyP95 / baseline.latencyP95).toFixed(4)),
      }));
      const n4 = tputRatios.find(r => r.N === 4);
      return {
        throughputRatios: tputRatios,
        throughputScalesLinearly: n4 ? n4.throughputRatio > 3.0 : false,
        latencyNotWorse: rows.every(r => r.latencyP95 <= baseline.latencyP95 * 1.1),
      };
    })(),
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
