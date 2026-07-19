/**
 * ============================================================================
 * EXPERIMENT: E10 — Warp divergence penalty
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 8.
 * CATALOG ID: E10 (RESEARCHCTL-004).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * Warp divergence serializes branch paths, multiplying effective compute work
 * by the number of divergent paths. Scaling computeUnits by a divergenceFactor
 * raises compute time linearly and halves throughput at factor 2.
 *
 * ----------------------------------------------------------------------------
 * WHY A CUSTOM DEVICE IS REQUIRED
 * ----------------------------------------------------------------------------
 * The built-in devices use raw computeUnits. The divergenceDevice from
 * lib/devices.js reads task.config.divergenceFactor and computes:
 *   effectiveCompute = computeUnits * divergenceFactor
 *   duration = setupNs + ceil(effectiveCompute / speed)
 * A 50/50 if/else ≈ factor 2.0, which roughly halves throughput.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. At divergenceFactor=1 (no divergence): baseline latency.
 * 2. At divergenceFactor=2 (50/50 branch): ~2x compute time.
 * 3. At divergenceFactor=4 (4-way branch): ~4x compute time.
 * 4. Latency scales linearly with divergenceFactor.
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * One divergenceDevice (speed=20, setupNs=0). Fixed workload (count=50,
 * computeUnits=2000). Three runs with divergenceFactor 1, 2, 4. The factor is
 * passed as stage metadata (divergenceFactor), which the simulator copies into
 * task.config. Compare p95 latency.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - factor 1: compute = ceil(2000/20) = 100 ns.
 * - factor 2: compute = ceil(4000/20) = 200 ns (2x).
 * - factor 4: compute = ceil(8000/20) = 400 ns (4x).
 * - Latency ratio factor2/factor1 ≈ 2.0, factor4/factor1 ≈ 4.0.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Quantifies the cost of control-flow irregularity and motivates partitioning
 * or predication techniques that remove divergence.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch08-warp-divergence/e10-warp-divergence.js
 * ============================================================================
 */

const codesign = require("codesign");
const { divergenceDevice } = require("../lib/devices");

const EXPERIMENT_ID = "EXP-CH8-E10-WARP-DIVERGENCE";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch08-warp-divergence/e10-divergence";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-004";
const SPEED = 20;
const COUNT = 50;
const COMPUTE_UNITS = 2000;
const FACTORS = [1, 2, 4];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(name, runId, divergenceFactor) {
  return codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.use(divergenceDevice("div0", {
      speed: SPEED, setupNs: 0,
    })))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("infer", {
        computeUnits: COMPUTE_UNITS,
        supportedDevices: ["div0"],
        divergenceFactor,
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat").deviceUtilization("util"));
}

function main() {
  const rows = [];
  for (const f of FACTORS) {
    const run = buildRun(`divergence factor=${f}`, `e10-f${f}`, f);
    const res = run.run({ runId: `e10-f${f}` });
    const lat = metric(res, "lat");

    if (f === FACTORS[FACTORS.length - 1]) {
      codesign.writeArtifacts(run, res, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
    }

    rows.push({
      divergenceFactor: f,
      expectedComputeNs: Math.ceil((COMPUTE_UNITS * f) / SPEED),
      latencyP95: lat,
      ratioVsBaseline: f === 1 ? 1.0 : null, // filled in below
    });
  }

  const baseline = rows[0].latencyP95;
  for (const r of rows) {
    r.ratioVsBaseline = Number((r.latencyP95 / baseline).toFixed(4));
  }

  const summary = {
    experiment: "e10-warp-divergence",
    catalogId: "E10",
    hypothesis: "latency scales linearly with divergenceFactor; factor 2 halves throughput",
    deviceParams: { speed: SPEED, computeUnits: COMPUTE_UNITS },
    rows,
    conclusion: {
      linearScaling: rows.every(r => Math.abs(r.ratioVsBaseline - r.divergenceFactor) < 0.2),
      factor2Ratio: rows[1].ratioVsBaseline,
      factor4Ratio: rows[2].ratioVsBaseline,
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
