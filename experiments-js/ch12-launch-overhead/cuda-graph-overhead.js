/**
 * ============================================================================
 * EXPERIMENT: ch12-cuda-graph-overhead — CUDA Graph launch-overhead amortization (G1)
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 12.
 * CATALOG ID: G1 (RESEARCHCTL-005, doc 01).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * CUDA Graphs capture a sequence of launches and replay them, amortizing
 * per-launch overhead. With a large request count, total latency is dominated
 * by setupNs per request. Reducing setupNs (modeling graph capture removing
 * launch overhead) lowers total latency proportionally, and the relative win
 * grows with request count.
 *
 * ----------------------------------------------------------------------------
 * MAP THE EFFECT, NOT THE MECHANISM
 * ----------------------------------------------------------------------------
 * The simulator has no graph-capture concept. The *effect* of graph capture is
 * a smaller per-launch setupNs. We model this directly: compare runs with
 * setupNs=200 (without graph) vs setupNs=20 (with graph). This is the playbook's
 * "map the effect, not the mechanism" rule — the simulator models the
 * performance impact, not the hardware feature.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does reducing setupNs lower total latency? (yes, expected)
 * 2. Does the relative improvement grow with request count? (yes, expected —
 *    overhead is per-request, so more requests = more overhead saved)
 * 3. Is the per-request overhead the dominant term at high count? (yes)
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * One bandwidth_device with non-trivial setupNs. Sweep count {10, 100, 1000,
 * 10000} at two setupNs levels:
 *   - Without graph: setupNs=200 (per-launch overhead)
 *   - With graph:    setupNs=20  (graph replay, lower per-launch overhead)
 * Keep computeUnits and bytesIn small so setupNs dominates the per-task
 * duration: cu=100, bytesIn=100, speed=20, bw=8. Per-task: transfer=13ns,
 * compute=5ns, so setupNs=200 dominates vs setupNs=20.
 *
 * Metric: latency_p95 and request_count. Also compute per-request latency =
 * p95 / count to show overhead amortization.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - The graph-modeled run (setupNs=20) has lower latency at every count.
 * - The relative improvement (without/with) grows with count, approaching
 *   setupNs_without / setupNs_with = 10x as count grows (overhead dominates).
 * - At low count, the improvement is smaller because compute/transfer are a
 *   larger fraction.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Quantifies the value of launch-overhead reduction, which is significant for
 * the many small kernels characteristic of autoregressive decoding. Feeds
 * into the roofline-guided scheduling framework (G4) as the compute-bound
 * optimization lever.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch12-launch-overhead/cuda-graph-overhead.js
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH12-G1-GRAPH";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch12/cuda-graph-overhead";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SPEED = 20;
const BANDWIDTH = 8;
const COMPUTE_UNITS = 100;
const BYTES_IN = 100;
const COUNT_SWEEP = [10, 100, 1000, 10000];
const SETUP_WITHOUT_GRAPH = 200;
const SETUP_WITH_GRAPH = 20;

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(name, runId, setupNs, count) {
  return codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("gpu0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs,
    }))
    .workload(w => w
      .fixed({ count, interarrivalNs: 0 })
      .stage("infer", {
        computeUnits: COMPUTE_UNITS,
        bytesIn: BYTES_IN,
        supportedDevices: ["gpu0"],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat").requestCount("rc"));
}

function main() {
  const rows = [];
  for (const count of COUNT_SWEEP) {
    const withoutRun = buildRun(`graph-off count=${count}`, `graphoff-${count}`, SETUP_WITHOUT_GRAPH, count);
    const withRun = buildRun(`graph-on count=${count}`, `graphon-${count}`, SETUP_WITH_GRAPH, count);

    const withoutRes = withoutRun.run({ runId: `graphoff-${count}` });
    const withRes = withRun.run({ runId: `graphon-${count}` });

    const withoutLat = metric(withoutRes, "lat");
    const withLat = metric(withRes, "lat");

    if (count === COUNT_SWEEP[COUNT_SWEEP.length - 1]) {
      codesign.writeArtifacts(withoutRun, withoutRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
      codesign.writeArtifacts(withRun, withRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    rows.push({
      requestCount: count,
      setupNsWithoutGraph: SETUP_WITHOUT_GRAPH,
      setupNsWithGraph: SETUP_WITH_GRAPH,
      latencyP95WithoutGraph: withoutLat,
      latencyP95WithGraph: withLat,
      improvement: Number((withoutLat / withLat).toFixed(4)),
      perRequestOverhead: SETUP_WITHOUT_GRAPH - SETUP_WITH_GRAPH,
    });
  }

  const summary = {
    experiment: "ch12-cuda-graph-overhead",
    catalogId: "G1",
    hypothesis: "reducing setupNs lowers latency; relative win grows with request count",
    deviceParams: {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH,
      computeUnits: COMPUTE_UNITS, bytesIn: BYTES_IN,
      perTaskTransfer: Math.ceil(BYTES_IN / BANDWIDTH),
      perTaskCompute: Math.ceil(COMPUTE_UNITS / SPEED),
      setupWithoutGraph: SETUP_WITHOUT_GRAPH,
      setupWithGraph: SETUP_WITH_GRAPH,
    },
    rows,
    conclusion: {
      graphAlwaysLower: rows.every(r => r.latencyP95WithGraph < r.latencyP95WithoutGraph),
      improvementGrowsWithCount: rows.every((r, i) => i === 0 || r.improvement >= rows[i - 1].improvement),
      maxImprovement: rows[rows.length - 1].improvement,
      approachesSetupRatio: Math.abs(rows[rows.length - 1].improvement - SETUP_WITHOUT_GRAPH / SETUP_WITH_GRAPH) < 2.0,
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
