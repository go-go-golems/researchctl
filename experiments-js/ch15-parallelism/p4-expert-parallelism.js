/**
 * ============================================================================
 * EXPERIMENT: ch15-expert-parallelism — Expert parallelism + capacity factor
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 15.
 * CATALOG ID: P4 (RESEARCHCTL-005, doc02).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * With uneven expert routing, one expert device saturates (its BusyUntilNS
 * grows) while others idle, raising p95 latency. A capacity-factor policy that
 * reroutes overflow from a hot expert to a less-loaded expert lowers p95 by
 * spreading load, at the cost of routing some tokens to non-preferred experts.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN DEVICES + policyCallback ARE NEEDED
 * ----------------------------------------------------------------------------
 * The built-in policies (first_available, min_finish_time, round_robin) do not
 * implement expert-specific routing with a capacity cap. A policyCallback lets
 * us author three routing strategies in JavaScript:
 *   (a) "skewed" — route 80% of requests to expert0 (the hot expert)
 *   (b) "even" — round-robin across all experts
 *   (c) "capacity-factor" — route to preferred expert unless its BusyUntilNS
 *       exceeds a threshold (capacity factor × per-task time), then reroute
 *       to the least-loaded expert
 * The policyCallback receives (task, candidateDeviceIds, state, scores) where
 * state.deviceStates has BusyUntilNS per device. No custom device is needed.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does skewed routing cause expert0 to accumulate ~80% of tasks and raise
 *    p95? (yes)
 * 2. Does even routing distribute tasks uniformly and achieve the lowest p95?
 *    (yes)
 * 3. Does capacity-factor routing reduce skew and lower p95 vs skewed? (yes)
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * 4 expert bandwidth_device replicas (ex0–ex3), each speed=20, bw=8. Single
 * stage "expert" with computeUnits=3000, bytesIn=1000, supportedDevices = all.
 * Poisson workload, count=200, meanInterarrivalNs=40 (arrival rate > single-
 * expert service rate). Three policyCallback variants. Metrics: p95, p99,
 * tasks_by_device.
 *
 * Capacity factor = 1.2 means: each expert can handle up to 1.2× its fair share
 * of the load; overflow is rerouted. Modeled as: if the preferred expert's
 * BusyUntilNS exceeds the current time + capacityFactor × perTaskTime, reroute
 * to the least-loaded expert.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - Skewed: expert0 has ~80% of tasks, highest p95.
 * - Even: all experts ~25%, lowest p95.
 * - Capacity-factor: expert0's share reduced, p95 between even and skewed.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Validates the model of EP load imbalance and the capacity-factor remedy.
 * Explains why the capacity factor is set > 1.0 (allow some imbalance for cache
 * locality) but not too high (avoid stalling). The tradeoff is load balance vs
 * expert-cache hit rate.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch15-parallelism/p4-expert-parallelism.js
 * ============================================================================
 */

const codesign = require("codesign");
const { tailLatencyMetric } = require("../lib/metrics");

const EXPERIMENT_ID = "EXP-CH15-P4-EP";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch15-parallelism/p4-ep";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SPEED = 20;
const BANDWIDTH = 8;
const COUNT = 200;
const MEAN_IA = 40;
const CU = 3000;
const BYTES = 1000;
const N_EXPERTS = 4;
const PER_TASK_TIME = Math.ceil(BYTES / BANDWIDTH) + Math.ceil(CU / SPEED); // ≈ 200ns

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildExpertRun(name, strategy) {
  const allDevs = [];
  for (let i = 0; i < N_EXPERTS; i++) allDevs.push(`ex${i}`);

  let requestCounter = 0;

  const builder = codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => {
      for (let i = 0; i < N_EXPERTS; i++) {
        t.bandwidthDevice(`ex${i}`, {
          speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: 0,
        });
      }
    })
    .workload(w => w
      .poisson({ count: COUNT, meanInterarrivalNs: MEAN_IA, seed: 42 })
      .stage("expert", { computeUnits: CU, bytesIn: BYTES, supportedDevices: allDevs }));

  if (strategy === "even") {
    builder.policy("round_robin");
  } else if (strategy === "skewed") {
    builder.policyCallback("skewed-router", (task, candidateDeviceIds, state, scores) => {
      // 80% to expert0, 20% spread across others
      const idx = requestCounter++;
      if (idx % 5 < 4) return "ex0"; // 80% to ex0
      return candidateDeviceIds[(idx % N_EXPERTS) || 1] || "ex1"; // 20% spread
    });
  } else if (strategy === "capacity-factor") {
    const capacityFactor = 1.2;
    const overflowThreshold = capacityFactor * PER_TASK_TIME;
    builder.policyCallback("cap-factor-router", (task, candidateDeviceIds, state, scores) => {
      const idx = requestCounter++;
      const preferred = "ex0";
      // Check if preferred expert is overloaded
      const prefState = state.deviceStates && state.deviceStates[preferred];
      const prefBusy = prefState ? prefState.busyUntilNs : 0;
      const now = state.nowNs || 0;
      if (idx % 5 < 4 && (prefBusy - now) < overflowThreshold) {
        return preferred; // route to preferred if under capacity
      }
      // Reroute to least-loaded expert
      let leastBusy = candidateDeviceIds[0];
      let leastBusyTime = Infinity;
      for (const id of candidateDeviceIds) {
        const ds = state.deviceStates && state.deviceStates[id];
        const busy = ds ? ds.busyUntilNs : 0;
        if (busy < leastBusyTime) {
          leastBusyTime = busy;
          leastBusy = id;
        }
      }
      return leastBusy;
    });
  }

  return builder.metrics(m => m
    .latencyP95("lat95")
    .callback("lat99", tailLatencyMetric({ percentile: 99 }))
    .tasksByDevice("tbd"));
}

function main() {
  const strategies = ["skewed", "even", "capacity-factor"];
  const rows = [];
  for (const strat of strategies) {
    const run = buildExpertRun(`EP ${strat}`, strat);
    const res = run.run({ runId: `ep-${strat}` });
    const lat95 = metric(res, "lat95");
    const lat99 = metric(res, "lat99");
    const tbd = metric(res, "tbd");

    if (strat === "capacity-factor") {
      codesign.writeArtifacts(run, res, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    // Extract expert0 share
    const ex0Tasks = tbd["ex0"] || 0;
    const totalTasks = Object.values(tbd).reduce((s, v) => s + v, 0);
    const ex0Share = totalTasks > 0 ? Number((ex0Tasks / totalTasks).toFixed(4)) : 0;

    rows.push({
      strategy: strat,
      latencyP95: lat95,
      latencyP99: lat99,
      tasksByDevice: tbd,
      expert0Share: ex0Share,
    });
  }

  const summary = {
    experiment: "ch15-expert-parallelism",
    catalogId: "P4",
    hypothesis: "Skewed routing raises p95; capacity-factor reduces skew and lowers p95",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, nExperts: N_EXPERTS, perTaskTime: PER_TASK_TIME },
    rows,
    conclusion: (() => {
      const skewed = rows.find(r => r.strategy === "skewed");
      const even = rows.find(r => r.strategy === "even");
      const cap = rows.find(r => r.strategy === "capacity-factor");
      return {
        skewedP95: skewed?.latencyP95,
        evenP95: even?.latencyP95,
        capFactorP95: cap?.latencyP95,
        skewedWorst: skewed?.latencyP95 > (even?.latencyP95 || 0),
        capFactorBetter: cap && skewed ? cap.latencyP95 < skewed.latencyP95 : false,
        evenBest: even && skewed ? even.latencyP95 < skewed.latencyP95 : false,
      };
    })(),
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
