/**
 * ============================================================================
 * EXPERIMENT: ch17-d2-pool-sizing — Prefill-pool vs decode-pool sizing
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 17.
 * CATALOG ID: D2 (RESEARCHCTL-005, doc02).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * Goodput is bounded by the slower pool. The optimal prefill:decode pool ratio
 * matches the workload's prefill:decode service-time ratio. Under-provisioning
 * prefill starves decode (low prefill throughput → few requests reach decode);
 * under-provisioning decode backs up the decode pool (decode queue grows).
 * Goodput per GPU peaks at the balanced ratio and falls on both sides.
 *
 * DistServe: 2P1D yields 3.3 goodput RPS/GPU vs 1.6 for colocated.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN DEVICES SUFFICE
 * ----------------------------------------------------------------------------
 * Pool sizing is a topology choice: N prefill devices + M decode devices with
 * min_finish_time policy. No custom device needed; the built-in bandwidth_device
 * handles both phases with different device profiles.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does goodput peak at a specific prefill:decode ratio? (yes)
 * 2. Is goodput limited by the under-provisioned pool? (yes)
 * 3. Is the optimal ratio related to the prefill:decode service-time ratio?
 *    (yes — when both pools can process their phases at the same rate)
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * Sweep pool configurations: (N prefill, M decode) for N,M ∈ {1,2,3}.
 * Each request has 3 serial stages:
 *   Stage 1 "prefill": cu=8000, bytesIn=4000, supportedDevices=prefill pool
 *   Stage 2 "kv_xfer": cu=1,    bytesIn=200, supportedDevices=decode pool
 *   Stage 3 "decode":  cu=1000, bytesIn=500, supportedDevices=decode pool
 * min_finish_time routes each stage to the least-loaded device in its pool.
 * Poisson workload: count=60, meanInterarrivalNs=700 (aggressive: exceeds
 * single-prefill and single-decode service, forcing pool effects).
 *
 * Prefill service per device: 500+500+400 = 1400 ns
 * Decode service per device: 200+25+200 = 425 ns
 * Prefill:decode ratio ≈ 1400/425 ≈ 3.3:1 → expect peak at ~3P:1D or 2P:1D
 *
 * Goodput metric: requests meeting SLO=30000 ns.
 * Goodput-per-GPU = goodput / (N+M).
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - Goodput-per-GPU peaks when prefill and decode pools are balanced for the
 *   workload (more prefill devices needed because prefill is ~3.3× slower).
 * - 1P:1D: prefill bottlenecked, goodput low.
 * - 3P:1D: prefill capacity matches decode, goodput-per-GPU near peak.
 * - 1P:3D: decode over-provisioned, prefill bottlenecked, wasted decode GPUs.
 * - The peak shifts with the service-time ratio.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Guides cluster sizing: how many prefill vs decode GPUs to allocate. The
 * result validates that goodput is min(prefill RPS, decode RPS) / total GPUs,
 * and that imbalanced pools waste hardware. This is the DistServe capacity-
 * planning experiment.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch17-disaggregation/d2-pool-sizing.js
 * ============================================================================
 */

const codesign = require("codesign");
const { goodputMetric } = require("../lib/metrics");

const EXPERIMENT_ID = "EXP-CH17-D2-POOL";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch17-disaggregation/d2";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const COUNT = 60;
const MEAN_IA = 700;
const SEED = 42;
const SLO_NS = 30000;

const PREFILL_CU = 8000;
const PREFILL_BYTES = 4000;
const DECODE_CU = 1000;
const DECODE_BYTES = 500;
const KV_BYTES = 200;

const CONFIGS = [
  { prefill: 1, decode: 1, label: "1P:1D" },
  { prefill: 2, decode: 1, label: "2P:1D" },
  { prefill: 3, decode: 1, label: "3P:1D" },
  { prefill: 1, decode: 2, label: "1P:2D" },
  { prefill: 1, decode: 3, label: "1P:3D" },
  { prefill: 2, decode: 2, label: "2P:2D" },
  { prefill: 3, decode: 2, label: "3P:2D" },
  { prefill: 2, decode: 3, label: "2P:3D" },
];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(name, nPrefill, nDecode) {
  const prefillDevs = [];
  const decodeDevs = [];
  for (let i = 0; i < nPrefill; i++) prefillDevs.push("prefill" + i);
  for (let i = 0; i < nDecode; i++) decodeDevs.push("decode" + i);

  return codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => {
      for (let i = 0; i < nPrefill; i++) {
        t.bandwidthDevice("prefill" + i, { speed: 20, bandwidthBytesPerNs: 8, setupNs: 500 });
      }
      for (let i = 0; i < nDecode; i++) {
        t.bandwidthDevice("decode" + i, { speed: 5, bandwidthBytesPerNs: 16, setupNs: 200 });
      }
    })
    .workload(w => w
      .poisson({ count: COUNT, meanInterarrivalNs: MEAN_IA, seed: SEED })
      .stage("prefill", {
        computeUnits: PREFILL_CU,
        bytesIn: PREFILL_BYTES,
        supportedDevices: prefillDevs,
      })
      .stage("kv_xfer", {
        computeUnits: 1,
        bytesIn: KV_BYTES,
        supportedDevices: decodeDevs,
      })
      .stage("decode", {
        computeUnits: DECODE_CU,
        bytesIn: DECODE_BYTES,
        supportedDevices: decodeDevs,
      }))
    .policy("min_finish_time")
    .metrics(m => m
      .latencyP95("lat")
      .requestCount("rc")
      .callback("goodput", goodputMetric({ sloNs: SLO_NS })));
}

function main() {
  const rows = [];
  let bestGoodputPerGpu = 0;
  let bestConfig = null;

  for (const cfg of CONFIGS) {
    const run = buildRun(cfg.label, cfg.prefill, cfg.decode);
    const result = run.run({ runId: "d2-" + cfg.label.replace(":", "") });

    const lat = metric(result, "lat");
    const goodput = metric(result, "goodput");
    const totalGpus = cfg.prefill + cfg.decode;
    const goodputPerGpu = goodput / totalGpus;

    rows.push({
      config: cfg.label,
      prefillDevs: cfg.prefill,
      decodeDevs: cfg.decode,
      totalGpus: totalGpus,
      latencyP95: lat,
      goodput: goodput,
      goodputFraction: goodput + "/" + COUNT,
      goodputPerGpu: Number(goodputPerGpu.toFixed(2)),
    });

    if (goodputPerGpu > bestGoodputPerGpu) {
      bestGoodputPerGpu = goodputPerGpu;
      bestConfig = cfg.label;
    }
  }

  // Write artifacts for the best config
  const bestCfg = CONFIGS.find(c => c.label === bestConfig);
  const bestRun = buildRun(bestConfig, bestCfg.prefill, bestCfg.decode);
  const bestRes = bestRun.run({ runId: "d2-best" });
  codesign.writeArtifacts(bestRun, bestRes, {
    out: OUT, events: EVENTS, projectId: PROJECT_ID,
  });

  const summary = {
    experiment: "ch17-d2-pool-sizing",
    catalogId: "D2",
    hypothesis: "goodput bounded by slower pool; peak at balanced prefill:decode ratio",
    workload: { count: COUNT, meanInterarrivalNs: MEAN_IA, seed: SEED, sloNs: SLO_NS },
    serviceTimeRatio: { prefill: 1400, decode: 425, ratio: 3.3 },
    rows,
    bestConfig,
    bestGoodputPerGpu: Number(bestGoodputPerGpu.toFixed(2)),
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
