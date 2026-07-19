/**
 * ============================================================================
 * EXPERIMENT: ch09-mixed-precision — Mixed precision halves/quarters bytes (F2)
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 9.
 * CATALOG ID: F2 (RESEARCHCTL-005, doc 01).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * "If you used 16-bit floats instead of 32-bit, you'd halve the bytes and
 * instantly double the FLOPs/byte intensity." FP8 halves again; FP4 again.
 * Halving bytesIn doubles AI and halves transfer time. The latency drop is
 * largest when the device is memory-bound (low AI) and shrinks as the device
 * becomes compute-bound (high AI), because the compute term becomes the floor.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * The roofline prediction that reducing precision reduces memory traffic and
 * raises AI. This is the highest-impact optimization available on modern
 * hardware (tensor cores deliver FP16/FP8/FP4 at higher throughput).
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * One bandwidth_device (speed=20, bw=8, ridge AI=2.5). Fixed computeUnits=4000.
 * Sweep bytesIn through {1024, 512, 256, 128} — each step halves bytes,
 * modeling FP32→FP16→FP8→FP4. Also run at a high-AI point (cu=20000, bytesIn=1024)
 * to show the effect vanishing when compute-bound.
 *
 * At each step: transfer = ceil(bytesIn / bw), compute = ceil(cu / speed).
 * AI = cu / bytesIn. Latency = transfer + compute. As bytesIn halves,
 * transfer halves but compute is fixed — the gap narrows toward the compute
 * floor.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - Each halving of bytesIn halves transfer time and doubles AI.
 * - The latency drop per step shrinks because the fixed compute term becomes
 *   a larger fraction of total latency.
 * - At the high-AI point, halving bytes barely changes latency (compute-bound).
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Predicts the throughput gain from adopting lower-precision tensor-core
 * formats. Combined with F3 (sparsity) and F1 (fusion) in the roofline-guided
 * scheduling framework (G4).
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch09-arithmetic-intensity/mixed-precision.js
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH09-F2-PRECISION";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch09/mixed-precision";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SPEED = 20;
const BANDWIDTH = 8;
const SETUP_NS = 0;
const COUNT = 50;
const COMPUTE_UNITS = 4000;
const BYTES_SWEEP = [1024, 512, 256, 128];
const PRECISION_LABELS = ["FP32", "FP16", "FP8", "FP4"];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(name, runId, bytesIn) {
  return codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("gpu0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS,
    }))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("infer", {
        computeUnits: COMPUTE_UNITS,
        bytesIn,
        supportedDevices: ["gpu0"],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat"));
}

function runAtBytes(bytesIn, label) {
  const ai = COMPUTE_UNITS / bytesIn;
  const transfer = Math.ceil(bytesIn / BANDWIDTH);
  const compute = Math.ceil(COMPUTE_UNITS / SPEED);
  const run = buildRun(`precision ${label} bytes=${bytesIn}`, `prec-${label}`, bytesIn);
  const res = run.run({ runId: `prec-${label}` });
  const lat = metric(res, "lat");
  return {
    precision: label,
    bytesIn,
    arithmeticIntensity: Number(ai.toFixed(4)),
    transferNs: transfer,
    computeNs: compute,
    latencyP95: lat,
    regime: compute > transfer ? "compute-bound" : "memory-bound",
  };
}

function main() {
  const rows = BYTES_SWEEP.map((b, i) => runAtBytes(b, PRECISION_LABELS[i]));

  // Also run at high AI to show the effect vanishing
  const highAIBytes = 1024;
  const highAICU = 20000;
  const highAIRun = codesign.runSpec("precision high-AI baseline")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("gpu0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS,
    }))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("infer", {
        computeUnits: highAICU,
        bytesIn: highAIBytes,
        supportedDevices: ["gpu0"],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat"));
  const highAIRes = highAIRun.run({ runId: "high-ai-baseline" });
  const highAILat = metric(highAIRes, "lat");

  const highAIHalved = codesign.runSpec("precision high-AI halved")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("gpu0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS,
    }))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("infer", {
        computeUnits: highAICU,
        bytesIn: 512,
        supportedDevices: ["gpu0"],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat"));
  const highAIHalvedRes = highAIHalved.run({ runId: "high-ai-halved" });
  const highAIHalvedLat = metric(highAIHalvedRes, "lat");

  codesign.writeArtifacts(highAIRun, highAIRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });

  const summary = {
    experiment: "ch09-mixed-precision",
    catalogId: "F2",
    hypothesis: "halving bytes halves transfer, doubles AI; effect vanishes when compute-bound",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, ridgeAI: SPEED / BANDWIDTH },
    sweepRows: rows,
    highAIVerification: {
      baselineLatency: highAILat,
      halvedLatency: highAIHalvedLat,
      improvement: Number((highAILat / highAIHalvedLat).toFixed(4)),
      note: "at high AI (cu=20000), halving bytes barely changes latency (compute-bound)",
    },
    conclusion: {
      transferDoubles: rows.every((r, i) => i === 0 || rows[i - 1].transferNs === 2 * r.transferNs),
      latencyDropsMonotonically: rows.every((r, i) => i === 0 || r.latencyP95 < rows[i - 1].latencyP95),
      highAIDropSmall: (highAILat - highAIHalvedLat) / highAILat < 0.1,
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
