/**
 * ============================================================================
 * EXPERIMENT: ch15-routing-policies — Routing policies comparison
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 15.
 * CATALOG ID: R1 (RESEARCHCTL-005, doc02).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * Under uniform Poisson load across multiple decode replicas:
 * - first_available (always picks device0) saturates device0, causing a large
 *   queue backlog and the worst p95 latency.
 * - round_robin distributes tasks evenly but ignores current load, giving
 *   moderate p95 (even distribution but no load awareness).
 * - min_finish_time (least-requests; picks the device with the earliest
 *   estimated finish time) achieves the best p95 because it routes to the
 *   least-loaded device, minimizing queue depth.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN DEVICES + POLICIES SUFFICE
 * ----------------------------------------------------------------------------
 * The three routing strategies are all built-in policies: first_available,
 * round_robin, and min_finish_time. Each routes requests to one of N identical
 * bandwidth_device replicas. No custom device or policyCallback is needed —
 * the built-in policies are sufficient to show the routing tradeoff.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does first_available concentrate all tasks on device0, causing high p95?
 *    (yes)
 * 2. Does round_robin distribute tasks evenly? (yes, ~25% each for 4 replicas)
 * 3. Does min_finish_time achieve the lowest p95 by being load-aware? (yes)
 * 4. Is the task distribution visible in tasks_by_device? (yes)
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * 4 bandwidth_device replicas (r0–r3), each speed=20, bw=8, setupNs=200.
 * Single stage "decode" with computeUnits=3000, bytesIn=2000,
 * supportedDevices = all 4 replicas. Poisson workload, count=200,
 * meanInterarrivalNs=50 (arrival rate > single-replica service rate, so
 * queuing occurs). Compare policies: first_available, round_robin,
 * min_finish_time. Metrics: p95, p99, tasks_by_device, throughput.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - first_available: ~100% of tasks on r0, p95 very high (massive queue).
 * - round_robin: ~25% each, p95 moderate (even but no load awareness).
 * - min_finish_time: ~25% each (load-balanced), p95 lowest (load-aware).
 * - Throughput: first_available limited by 1 device; round_robin and
 *   min_finish_time both ~4× (4 devices used).
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Validates the model of routing-policy effects on serving latency. Explains
 * why load-aware routing (min_finish_time / least-connections) is standard in
 * production serving systems, while naive first_available is rarely used for
 * multi-replica serving. The prefix-aware variant (not modeled here) adds
 * cache-locality tradeoffs.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch15-parallelism/r1-routing-policies.js
 * ============================================================================
 */

const codesign = require("codesign");
const { throughputMetric, tailLatencyMetric } = require("../lib/metrics");

const EXPERIMENT_ID = "EXP-CH15-R1-ROUTING";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch15-parallelism/r1-routing";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SPEED = 20;
const BANDWIDTH = 8;
const SETUP_NS = 200;
const COUNT = 200;
const MEAN_IA = 50;
const CU = 3000;
const BYTES = 2000;
const N_REPLICAS = 4;

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(name, policy) {
  const allDevs = [];
  for (let i = 0; i < N_REPLICAS; i++) allDevs.push(`r${i}`);

  return codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => {
      for (let i = 0; i < N_REPLICAS; i++) {
        t.bandwidthDevice(`r${i}`, {
          speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS,
        });
      }
    })
    .workload(w => w
      .poisson({ count: COUNT, meanInterarrivalNs: MEAN_IA, seed: 42 })
      .stage("decode", { computeUnits: CU, bytesIn: BYTES, supportedDevices: allDevs }))
    .policy(policy)
    .metrics(m => m
      .latencyP95("lat95")
      .callback("lat99", tailLatencyMetric({ percentile: 99 }))
      .tasksByDevice("tbd")
      .callback("throughput", throughputMetric()));
}

function main() {
  const policies = ["first_available", "round_robin", "min_finish_time"];
  const rows = [];
  for (const policy of policies) {
    const run = buildRun(`routing ${policy}`, policy);
    const res = run.run({ runId: `routing-${policy}` });
    const lat95 = metric(res, "lat95");
    const lat99 = metric(res, "lat99");
    const tbd = metric(res, "tbd");
    const thr = metric(res, "throughput");

    if (policy === "min_finish_time") {
      codesign.writeArtifacts(run, res, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    // Check distribution
    const tasks = Object.values(tbd);
    const maxShare = Math.max(...tasks) / tasks.reduce((s, v) => s + v, 0);

    rows.push({
      policy,
      latencyP95: lat95,
      latencyP99: lat99,
      throughput: Number((thr * 1e6).toFixed(4)),
      tasksByDevice: tbd,
      maxDeviceShare: Number(maxShare.toFixed(4)),
    });
  }

  const summary = {
    experiment: "ch15-routing-policies",
    catalogId: "R1",
    hypothesis: "first_available worst p95; round_robin moderate; min_finish_time best",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS, count: COUNT, meanInterarrivalNs: MEAN_IA, nReplicas: N_REPLICAS },
    rows,
    conclusion: (() => {
      const fa = rows.find(r => r.policy === "first_available");
      const rr = rows.find(r => r.policy === "round_robin");
      const mft = rows.find(r => r.policy === "min_finish_time");
      return {
        firstAvailableP95: fa?.latencyP95,
        roundRobinP95: rr?.latencyP95,
        minFinishTimeP95: mft?.latencyP95,
        firstAvailableWorst: fa && mft ? fa.latencyP95 > mft.latencyP95 : false,
        minFinishTimeBest: mft && rr ? mft.latencyP95 <= rr.latencyP95 : false,
        firstAvailableSaturates: fa ? fa.maxDeviceShare > 0.9 : false,
      };
    })(),
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
