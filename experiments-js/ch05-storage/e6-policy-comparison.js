/**
 * ============================================================================
 * EXPERIMENT: E6 — Policy comparison: greedy vs size-based offload
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 5.
 * CATALOG ID: E6 (RESEARCHCTL-004).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * Different scheduling policies produce different offload splits and latency
 * under the same hardware. min_finish_time achieves the lowest p95 because it
 * routes each task to the device that finishes soonest. round_robin spreads
 * load but may route large tasks to the CPU. first_available is a weak
 * baseline that always picks the first device.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN SUFFICES
 * ----------------------------------------------------------------------------
 * All four built-in policies are available: first_available, min_finish_time,
 * round_robin, prefer_accel_unless_small. No custom device needed.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. min_finish_time has the lowest p95 (uses per-task estimates).
 * 2. round_robin spreads tasks evenly across devices.
 * 3. first_available sends everything to the first device (cpu0).
 * 4. tasks_by_device differs significantly across policies.
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * Two devices: cpu0 (simple_device speed=1) and gpu0 (bandwidth_device
 * speed=10, setupNs=500, bw=1024). One stage with computeUnits=5000, supported
 * on both devices. Run with each of the four policies. Compare p95 latency and
 * tasks_by_device.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - min_finish_time: lowest p95, balanced split (GPU gets most due to speed).
 * - first_available: all tasks on cpu0 (first in topology), high latency.
 * - round_robin: ~50/50 split, moderate latency.
 * - prefer_accel_unless_small: all on GPU if cu > threshold.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Choosing a scheduling policy for a given hardware topology.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch05-storage/e6-policy-comparison.js
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH5-E6-POLICY";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch05-storage/e6-policy";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-004";
const COUNT = 50;
const COMPUTE_UNITS = 5000;
const POLICIES = [
  { type: "first_available", config: {} },
  { type: "min_finish_time", config: {} },
  { type: "round_robin", config: {} },
  { type: "prefer_accel_unless_small", config: { threshold: 1000 } },
];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(policyType, policyConfig) {
  return codesign.runSpec(`policy ${policyType}`)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t
      .cpu("cpu0", { speed: 1 })
      .bandwidthDevice("gpu0", { speed: 10, bandwidthBytesPerNs: 1024, setupNs: 500 }))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 100 })
      .stage("infer", {
        computeUnits: COMPUTE_UNITS,
        supportedDevices: ["cpu0", "gpu0"],
      }))
    .policy(policyType, policyConfig)
    .metrics(m => m.latencyP95("lat").tasksByDevice("tbd"));
}

function main() {
  const rows = [];
  for (const p of POLICIES) {
    const run = buildRun(p.type, p.config);
    const res = run.run({ runId: `e6-${p.type}` });
    const lat = metric(res, "lat");
    const tbd = metric(res, "tbd");

    if (p.type === "min_finish_time") {
      codesign.writeArtifacts(run, res, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    rows.push({
      policy: p.type,
      latencyP95: lat,
      cpuTasks: tbd.cpu0 || 0,
      gpuTasks: tbd.gpu0 || 0,
    });
  }

  const sorted = [...rows].sort((a, b) => a.latencyP95 - b.latencyP95);
  const summary = {
    experiment: "e6-policy-comparison",
    catalogId: "E6",
    hypothesis: "min_finish_time achieves lowest p95; first_available is weakest",
    deviceParams: { cpuSpeed: 1, gpuSpeed: 10, gpuSetupNs: 500, computeUnits: COMPUTE_UNITS },
    rows,
    conclusion: {
      ranking: sorted.map(r => r.policy),
      bestPolicy: sorted[0].policy,
      bestLatency: sorted[0].latencyP95,
      worstPolicy: sorted[sorted.length - 1].policy,
      worstLatency: sorted[sorted.length - 1].latencyP95,
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
