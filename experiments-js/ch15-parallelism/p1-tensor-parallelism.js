/**
 * ============================================================================
 * EXPERIMENT: ch15-tensor-parallelism — Tensor parallelism (split compute)
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 15.
 * CATALOG ID: P1 (RESEARCHCTL-005, doc02).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * Splitting a layer's computeUnits across N tensor-parallel shards lowers
 * per-request latency approximately N× (each shard does 1/N the compute), minus
 * an all-reduce synchronization stage whose communication cost grows with N.
 * The net speedup is highest when the layer is compute-bound (sync is a small
 * fraction of total time) and lowest when memory-bound (sync adds transfer
 * that can exceed the compute savings).
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN DEVICES SUFFICE
 * ----------------------------------------------------------------------------
 * TP is modeled as the *effect* of parallel shards: since the simulator runs
 * stages serially and cannot express intra-request parallelism, we model the
 * effective compute time of N parallel shards as 1/N the original computeUnits
 * (the max across equal shards equals the per-shard time). The all-reduce is
 * an explicit second serial stage with bytesIn = N × syncBytesPerShard. The
 * built-in bandwidth_device handles both stages; no custom device is needed.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does TP=N reduce per-request latency vs no-TP (N=1) for compute-bound
 *    layers? (yes, speedup approaches N when sync is small)
 * 2. Does TP provide less benefit (or even hurt) for memory-bound layers,
 *    where the all-reduce transfer exceeds the compute savings? (yes)
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * Baseline (N=1): 1 stage "infer" with computeUnits=C, bytesIn=B.
 * TP=N: 2 serial stages — "tp" (computeUnits=C/N, bytesIn=B) + "ar" (all-reduce,
 *   computeUnits=0, bytesIn=N×SYNC_BYTES).
 * Both run on one bandwidth_device (speed=20, bw=8).
 * Two regimes: compute-bound (C=8000, B=1000, AI=8) and memory-bound (C=1000,
 *   B=8000, AI=0.125).
 * Sweep N = 1, 2, 4, 8.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - Compute-bound: speedup rises toward N as N increases, with diminishing
 *   returns from the all-reduce cost. E.g. N=4 → speedup ~3-4×.
 * - Memory-bound: speedup is much lower, possibly < 1 (TP hurts) at high N
 *   because the all-reduce transfer dominates.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Validates the model of TP as "compute-split + sync-cost". The all-reduce
 * cost term is the key fidelity element — without it, TP would always give N×
 * speedup, which is unrealistic. The model explains why TP is preferred for
 * compute-bound layers and avoided for memory-bound ones.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch15-parallelism/p1-tensor-parallelism.js
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH15-P1-TP";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch15-parallelism/p1-tp";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SPEED = 20;
const BANDWIDTH = 8;
const SETUP_NS = 0;
const COUNT = 50;
const SYNC_BYTES_PER_SHARD = 200; // all-reduce comm per shard

const REGIMES = [
  { name: "compute-bound", computeUnits: 8000, bytesIn: 1000 },
  { name: "memory-bound",  computeUnits: 1000, bytesIn: 8000 },
];
const TP_DEGREES = [1, 2, 4, 8];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(name, runId, N, regime) {
  const cu = regime.computeUnits;
  const bi = regime.bytesIn;
  const builder = codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("dev0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS,
    }));

  if (N === 1) {
    builder.workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("infer", { computeUnits: cu, bytesIn: bi, supportedDevices: ["dev0"] }));
  } else {
    builder.workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("tp", { computeUnits: cu / N, bytesIn: bi, supportedDevices: ["dev0"] })
      .stage("ar", { computeUnits: 1, bytesIn: N * SYNC_BYTES_PER_SHARD, supportedDevices: ["dev0"] }));
  }

  return builder
    .policy("first_available")
    .metrics(m => m.latencyP95("lat").deviceUtilization("util"));
}

function main() {
  const rows = [];
  for (const regime of REGIMES) {
    const baselineRun = buildRun(`baseline ${regime.name}`, "tp-base", 1, regime);
    const baselineRes = baselineRun.run({ runId: `tp-base-${regime.name}` });
    const baselineLat = metric(baselineRes, "lat");

    for (const N of TP_DEGREES) {
      const run = buildRun(`TP=${N} ${regime.name}`, `tp-${N}`, N, regime);
      const res = run.run({ runId: `tp-${N}-${regime.name}` });
      const lat = metric(res, "lat");
      const speedup = baselineLat / lat;

      if (N === TP_DEGREES[TP_DEGREES.length - 1]) {
        codesign.writeArtifacts(run, res, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
      }

      rows.push({
        regime: regime.name,
        tpDegree: N,
        latencyP95: lat,
        baselineLatencyP95: N === 1 ? lat : baselineLat,
        speedupVsBaseline: Number((baselineLat / lat).toFixed(4)),
      });
    }
  }

  const summary = {
    experiment: "ch15-tensor-parallelism",
    catalogId: "P1",
    hypothesis: "TP speedup approaches N for compute-bound; much lower for memory-bound",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, syncBytesPerShard: SYNC_BYTES_PER_SHARD },
    rows,
    conclusion: (() => {
      const cb = rows.filter(r => r.regime === "compute-bound");
      const mb = rows.filter(r => r.regime === "memory-bound");
      return {
        computeBoundSpeedupAt4: cb.find(r => r.tpDegree === 4)?.speedupVsBaseline,
        memoryBoundSpeedupAt4: mb.find(r => r.tpDegree === 4)?.speedupVsBaseline,
        computeBoundBetter: (cb.find(r => r.tpDegree === 4)?.speedupVsBaseline || 0) >
                            (mb.find(r => r.tpDegree === 4)?.speedupVsBaseline || 0),
      };
    })(),
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
