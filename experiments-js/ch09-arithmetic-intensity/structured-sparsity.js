/**
 * ============================================================================
 * EXPERIMENT: ch09-structured-sparsity — 2:4 structured sparsity halves bytes (F3)
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 9.
 * CATALOG ID: F3 (RESEARCHCTL-005, doc 01).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * "By pruning 50% of the weights, each memory load now delivers twice as many
 * nonzero values, raising effective arithmetic intensity by almost 2x."
 * Modeling 2:4 structured sparsity as halving bytesIn (the weight bytes) raises
 * AI toward 2x and lowers latency, identical in mechanism to F2 (mixed precision)
 * but with the conceptual framing that the removed bytes are zeros, not smaller
 * datatypes.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * The roofline prediction that pruning raises AI. The simulator models the
 * effect (fewer bytes); the chapter attributes the same effect to a different
 * cause (zeros removed vs smaller dtype). This distinction is correct: the
 * simulator models the effect, not the mechanism.
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * One bandwidth_device (speed=20, bw=8, ridge AI=2.5). Two configurations:
 *   - Dense: bytesIn=2048 (all weights loaded), computeUnits=4000
 *   - Sparse 2:4: bytesIn=1024 (50% pruned, half weights loaded), computeUnits=4000
 * Run at a low-AI point (memory-bound) and a high-AI point (compute-bound) to
 * show the effect vanishing.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - At low AI (memory-bound): sparse latency ~half of dense (transfer halves).
 * - At high AI (compute-bound): sparse latency ≈ dense (compute dominates).
 * - Sparse AI ≈ 2x dense AI in both cases.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Predicts the inference speedup from 2:4 structured sparsity, which the book
 * places near 2x for suitable workloads. Combined with F2 in the roofline-
 * guided scheduling framework (G4).
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch09-arithmetic-intensity/structured-sparsity.js
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH09-F3-SPARSITY";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch09/structured-sparsity";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SPEED = 20;
const BANDWIDTH = 8;
const SETUP_NS = 0;
const COUNT = 50;

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(name, runId, bytesIn, computeUnits) {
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

function runVariant(label, bytesIn, computeUnits) {
  const ai = computeUnits / bytesIn;
  const transfer = Math.ceil(bytesIn / BANDWIDTH);
  const compute = Math.ceil(computeUnits / SPEED);
  const run = buildRun(`sparsity ${label}`, `sparse-${label}`, bytesIn, computeUnits);
  const res = run.run({ runId: `sparse-${label}` });
  return {
    label,
    bytesIn,
    computeUnits,
    arithmeticIntensity: Number(ai.toFixed(4)),
    transferNs: transfer,
    computeNs: compute,
    latencyP95: metric(res, "lat"),
    regime: compute > transfer ? "compute-bound" : "memory-bound",
  };
}

function main() {
  // Low AI (memory-bound): cu=2000, dense bytes=2048 -> AI=0.98
  const lowDense = runVariant("low-dense", 2048, 2000);
  const lowSparse = runVariant("low-sparse", 1024, 2000);

  // High AI (compute-bound): cu=20000, dense bytes=2048 -> AI=9.77
  const highDense = runVariant("high-dense", 2048, 20000);
  const highSparse = runVariant("high-sparse", 1024, 20000);

  // Write artifacts for the memory-bound comparison
  const lowDenseRun = buildRun("sparsity low-dense", "sparse-low-dense", 2048, 2000);
  const lowDenseRes = lowDenseRun.run({ runId: "sparse-low-dense-artifact" });
  codesign.writeArtifacts(lowDenseRun, lowDenseRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });

  const summary = {
    experiment: "ch09-structured-sparsity",
    catalogId: "F3",
    hypothesis: "halving weight bytes (50% pruned) raises AI ~2x; latency drops when memory-bound, not when compute-bound",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, ridgeAI: SPEED / BANDWIDTH },
    memoryBound: {
      dense: lowDense,
      sparse: lowSparse,
      speedup: Number((lowDense.latencyP95 / lowSparse.latencyP95).toFixed(4)),
      aiRatio: Number((lowSparse.arithmeticIntensity / lowDense.arithmeticIntensity).toFixed(4)),
    },
    computeBound: {
      dense: highDense,
      sparse: highSparse,
      speedup: Number((highDense.latencyP95 / highSparse.latencyP95).toFixed(4)),
      aiRatio: Number((highSparse.arithmeticIntensity / highDense.arithmeticIntensity).toFixed(4)),
    },
    conclusion: {
      memoryBoundSpeedupSignificant: (lowDense.latencyP95 / lowSparse.latencyP95) > 1.3,
      computeBoundSpeedupSmall: (highDense.latencyP95 / highSparse.latencyP95) < 1.1,
      aiDoubles: Math.abs(lowSparse.arithmeticIntensity / lowDense.arithmeticIntensity - 2.0) < 0.01,
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
