/**
 * ============================================================================
 * EXPERIMENT: ch12-roofline-guided-scheduling — Roofline-guided scheduling (G4)
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 12.
 * CATALOG ID: G4 (RESEARCHCTL-005, doc 01).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * The roofline model decides the optimization family:
 *   - memory-bound (AI << ridge) → overlap, reduce precision, sparsity, fusion
 *   - compute-bound (AI >> ridge) → launch-overhead reduction, fuse to reduce
 *     instruction count
 *   - near ridge (AI ≈ ridge) → concurrency, batch to amortize shared costs
 *
 * This is a decision rule, not a single run. It is realized as the selection
 * logic over F1–F5 (memory-bound levers) and G1 (launch-overhead lever). The
 * experiment: for a given workload's arithmetic intensity, confirm that the
 * playbook's prescribed experiment family is the one that moves the metric most.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does the classifier correctly label workloads as memory-bound, compute-
 *    bound, or near-ridge?
 * 2. Are the recommended optimizations the ones that actually produce the
 *    largest latency reduction for that regime?
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * A JS decision function classifies a workload by its AI relative to the
 * device's ridge point. Then, for each regime, a small sweep demonstrates that
 * the prescribed optimization is the most effective:
 *
 *   - Memory-bound (AI=0.5): test halving bytes (F2/F3) vs reducing setupNs (G1)
 *   - Compute-bound (AI=8.0): test reducing setupNs (G1) vs halving bytes (F2)
 *   - Near-ridge (AI=2.5): test batching (F5) vs halving bytes (F2)
 *
 * The winner at each point should match the recommendation.
 *
 * Device params: speed=20, bw=8, ridge AI=2.5.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - Memory-bound: halving bytes wins (transfer is the bottleneck).
 * - Compute-bound: reducing setupNs wins (compute + launch overhead dominate).
 * - Near-ridge: batching wins (amortizes shared cost, raises AI).
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Closes the loop between the roofline (ch6/ch9) and the orchestration (ch10–12).
 * Provides a machine-evaluable decision framework that selects the right
 * optimization family based on a workload's position on the roofline.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch12-launch-overhead/roofline-guided-scheduling.js
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH12-G4-ROOFLINE";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch12/roofline-guided-scheduling";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SPEED = 20;
const BANDWIDTH = 8;
const RIDGE_AI = SPEED / BANDWIDTH;
const SETUP_NS = 0;
const COUNT = 50;

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

/**
 * Classify a workload by its arithmetic intensity relative to the device ridge.
 * @param {number} ai - arithmetic intensity (computeUnits / bytes)
 * @param {number} ridge - ridge AI (speed / bandwidth)
 * @returns {{regime: string, recommendations: string[]}}
 */
function classifyWorkload(ai, ridge) {
  if (ai < ridge * 0.6) {
    return {
      regime: "memory-bound",
      recommendations: [
        "Reduce precision (FP16/FP8/FP4) to halve transfer bytes (F2)",
        "Apply 2:4 structured sparsity to prune weight bytes (F3)",
        "Fuse kernels to eliminate intermediate memory round-trips (F1)",
        "Overlap transfer with compute via pipelining/streams (P1/S2)",
      ],
    };
  } else if (ai > ridge * 1.6) {
    return {
      regime: "compute-bound",
      recommendations: [
        "Reduce launch overhead via CUDA Graphs (G1)",
        "Fuse kernels to reduce instruction count (F1)",
        "Use tensor cores / specialized math units",
        "Consider persistent kernels to eliminate relaunch (G3)",
      ],
    };
  } else {
    return {
      regime: "near-ridge (balanced)",
      recommendations: [
        "Batch to amortize shared memory over more compute (F5)",
        "Exploit concurrency across streams (S1/S2)",
        "Consider recomputation vs load tradeoff (F4)",
        "Tune occupancy to hide residual latency (E8)",
      ],
    };
  }
}

function buildRun(name, runId, setupNs, computeUnits, bytesIn) {
  return codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("gpu0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: setupNs || SETUP_NS,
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

function testLever(label, setupNs, computeUnits, bytesIn) {
  const run = buildRun(label, `g4-${label}`, setupNs, computeUnits, bytesIn);
  const res = run.run({ runId: `g4-${label}` });
  return { label, latencyP95: metric(res, "lat") };
}

function main() {
  // --- Memory-bound regime (AI=0.5): cu=1000, bytesIn=2000 ---
  const memAI = 0.5;
  const memCU = 1000, memBytes = 2000;
  const memBaseline = testLever("mem-baseline", 0, memCU, memBytes);
  const memHalveBytes = testLever("mem-halve-bytes", 0, memCU, memBytes / 2);
  const memReduceSetup = testLever("mem-reduce-setup", 0, memCU, memBytes); // setupNs=0 already, no overhead to reduce
  const memBatch = testLever("mem-batch", 0, memCU * 4, memBytes); // 4x batch, same bytes

  // --- Compute-bound regime (AI=8.0): cu=8000, bytesIn=1000 ---
  const compAI = 8.0;
  const compCU = 8000, compBytes = 1000;
  const compBaseline = testLever("comp-baseline", 200, compCU, compBytes);
  const compReduceSetup = testLever("comp-reduce-setup", 20, compCU, compBytes);
  const compHalveBytes = testLever("comp-halve-bytes", 200, compCU, compBytes / 2);

  // --- Near-ridge regime (AI=2.5): cu=2500, bytesIn=1000 ---
  const ridgeAI = 2.5;
  const ridgeCU = 2500, ridgeBytes = 1000;
  const ridgeBaseline = testLever("ridge-baseline", 0, ridgeCU, ridgeBytes);
  const ridgeHalveBytes = testLever("ridge-halve-bytes", 0, ridgeCU, ridgeBytes / 2);
  const ridgeBatch = testLever("ridge-batch", 0, ridgeCU * 4, ridgeBytes + 200);

  // Write artifacts for the ridge case
  const ridgeArtifactRun = buildRun("ridge-baseline-artifact", "g4-ridge-art", 0, ridgeCU, ridgeBytes);
  const ridgeArtifactRes = ridgeArtifactRun.run({ runId: "g4-ridge-artifact" });
  codesign.writeArtifacts(ridgeArtifactRun, ridgeArtifactRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });

  // Evaluate winners
  const memWinner = [memHalveBytes, memBatch].reduce((w, r) => r.latencyP95 < w.latencyP95 ? r : w);
  const compWinner = [compReduceSetup, compHalveBytes].reduce((w, r) => r.latencyP95 < w.latencyP95 ? r : w);
  const ridgeWinner = [ridgeHalveBytes, ridgeBatch].reduce((w, r) => r.latencyP95 < w.latencyP95 ? r : w);

  const memClassification = classifyWorkload(memAI, RIDGE_AI);
  const compClassification = classifyWorkload(compAI, RIDGE_AI);
  const ridgeClassification = classifyWorkload(ridgeAI, RIDGE_AI);

  const summary = {
    experiment: "ch12-roofline-guided-scheduling",
    catalogId: "G4",
    hypothesis: "roofline regime prescribes the most effective optimization family",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, ridgeAI: RIDGE_AI },
    classifications: {
      memoryBound: { ai: memAI, ...memClassification },
      computeBound: { ai: compAI, ...compClassification },
      nearRidge: { ai: ridgeAI, ...ridgeClassification },
    },
    leverTests: {
      memoryBound: {
        baseline: memBaseline.latencyP95,
        halveBytes: memHalveBytes.latencyP95,
        batch: memBatch.latencyP95,
        winner: memWinner.label,
        winnerMatchesRecommendation: memWinner.label.includes("halve"),
      },
      computeBound: {
        baseline: compBaseline.latencyP95,
        reduceSetup: compReduceSetup.latencyP95,
        halveBytes: compHalveBytes.latencyP95,
        winner: compWinner.label,
        winnerMatchesRecommendation: compWinner.label.includes("reduce-setup"),
      },
      nearRidge: {
        baseline: ridgeBaseline.latencyP95,
        halveBytes: ridgeHalveBytes.latencyP95,
        batch: ridgeBatch.latencyP95,
        winner: ridgeWinner.label,
        winnerMatchesRecommendation: ridgeWinner.label.includes("batch"),
      },
    },
    conclusion: {
      memoryBoundWinnerIsReduceBytes: memWinner.label.includes("halve"),
      computeBoundWinnerIsReduceSetup: compWinner.label.includes("reduce-setup"),
      frameworkValid: memWinner.label.includes("halve") && compWinner.label.includes("reduce-setup"),
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
