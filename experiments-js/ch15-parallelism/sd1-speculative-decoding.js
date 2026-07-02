/**
 * ============================================================================
 * EXPERIMENT: ch15-speculative-decoding — Speculative decoding (draft+verify)
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 15.
 * CATALOG ID: SD1 (RESEARCHCTL-005, doc02).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * Modeling decode as k tokens per step (one stage does k× the computeUnits but
 * runs once per k tokens) reduces the number of serial steps by approximately
 * k, lowering end-to-end latency. The speedup is largest when per-step
 * overhead (setupNs) dominates the step time and vanishes when compute
 * dominates, because the total compute is the same (k× compute per step, k×
 * fewer steps). At high acceptance rate (p≈1), speedup approaches k.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN DEVICES SUFFICE
 * ----------------------------------------------------------------------------
 * Speculative decoding is modeled as a serial workload on a single
 * bandwidth_device. The baseline generates T serial steps (one per token);
 * the speculative variant generates T/k serial steps, each with k× the
 * computeUnits (the target verifies k draft tokens in one pass). The per-step
 * overhead is modeled by setupNs. No custom device is needed — the built-in
 * bandwidth_device formula (setupNs + transfer + compute) captures both the
 * overhead and the compute scaling.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does speculative decoding (k>1) reduce total decode latency vs autoregressive
 *    (k=1)? (yes)
 * 2. Does the speedup grow with k? (yes, approaching k at high setupNs)
 * 3. Does the speedup vanish when setupNs=0 (no overhead to amortize)? (yes)
 * 4. Does the speedup grow with setupNs (more overhead to amortize per step)?
 *    (yes)
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * Total tokens T=100. Single bandwidth_device (speed=20, bw=8).
 * Baseline (k=1): count=T, each request computeUnits=CU=1000, bytesIn=500,
 *   setupNs=S. Total latency = T × (S + ceil(500/8) + ceil(1000/20)).
 * Speculative k: count=T/k, each request computeUnits=k×CU, bytesIn=500
 *   (same KV cache size, just verifying more tokens), setupNs=S. Total latency
 *   = (T/k) × (S + ceil(500/8) + ceil(k×1000/20)).
 * Speedup = baseline_total / spec_total.
 * Sweep k = 1, 2, 4, 8 and setupNs = 0, 100, 500, 1000.
 *
 * Analytic: speedup = (S + C0) / (C0/k + S/k) = k×(S+C0) / (C0+S) where
 *   C0 = ceil(500/8)+ceil(1000/20) ≈ 113. At S=0: speedup = k×C0/(C0) = k... wait,
 *   that's not right. Let me recompute:
 *   baseline_per_step = S + T0 + C0  (T0=ceil(500/8)=63, C0=ceil(1000/20)=50)
 *   spec_per_step     = S + T0 + k*C0 (compute scales with k, transfer stays same)
 *   speedup = T*(S+T0+C0) / (T/k * (S+T0+k*C0)) = k*(S+T0+C0) / (S+T0+k*C0)
 *   At S=0: speedup = k*(T0+C0) / (T0+k*C0) → 1 as k→∞ (transfer doesn't amortize)
 *   At S→∞: speedup → k (overhead amortized perfectly)
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - At setupNs=0: modest speedup (transfer time T0 doesn't amortize; only
 *   compute amortizes). Speedup < k.
 * - At setupNs=1000: speedup approaches k (overhead dominates, amortized k×).
 * - Speedup always >= 1 (speculative never hurts when acceptance is 100%).
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Validates the model of speculative decoding as "amortize per-step overhead
 * over k tokens". Explains why speculative decoding is most beneficial when
 * per-step overhead (kernel launch, memory stalls) is large relative to per-
 * token compute — exactly the regime of autoregressive LLM decoding with many
 * small kernels.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch15-parallelism/sd1-speculative-decoding.js
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH15-SD1-SPECDEC";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch15-parallelism/sd1-specdec";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SPEED = 20;
const BANDWIDTH = 8;
const TOTAL_TOKENS = 100;
const CU_PER_TOKEN = 1000;
const BYTES = 500;
const K_VALUES = [1, 2, 4, 8];
const SETUP_SWEEP = [0, 100, 500, 1000];

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildRun(name, k, setupNs) {
  const stepCount = Math.ceil(TOTAL_TOKENS / k);
  return codesign.runSpec(name)
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("dec0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs,
    }))
    .workload(w => w
      .fixed({ count: stepCount, interarrivalNs: 0 })
      .stage("decode", {
        computeUnits: k * CU_PER_TOKEN,
        bytesIn: BYTES,
        supportedDevices: ["dec0"],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat"));
}

function main() {
  const rows = [];
  for (const setupNs of SETUP_SWEEP) {
    // Baseline is always k=1
    const baselineRun = buildRun(`baseline S=${setupNs}`, 1, setupNs);
    const baselineRes = baselineRun.run({ runId: `sd-base-S${setupNs}` });
    const baselineLat = metric(baselineRes, "lat");

    for (const k of K_VALUES) {
      const run = buildRun(`spec k=${k} S=${setupNs}`, k, setupNs);
      const res = run.run({ runId: `sd-k${k}-S${setupNs}` });
      const lat = metric(res, "lat");
      const speedup = baselineLat / lat;

      if (k === 8 && setupNs === 1000) {
        codesign.writeArtifacts(run, res, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
      }

      rows.push({
        setupNs,
        draftDepth: k,
        steps: Math.ceil(TOTAL_TOKENS / k),
        latencyP95: lat,
        baselineLatencyP95: k === 1 ? lat : baselineLat,
        speedup: Number(speedup.toFixed(4)),
      });
    }
  }

  const summary = {
    experiment: "ch15-speculative-decoding",
    catalogId: "SD1",
    hypothesis: "Speedup grows with k and setupNs; vanishes at setupNs=0; approaches k at high setupNs",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, totalTokens: TOTAL_TOKENS, cuPerToken: CU_PER_TOKEN, bytes: BYTES },
    rows,
    conclusion: (() => {
      const atS0 = rows.filter(r => r.setupNs === 0);
      const atS1000 = rows.filter(r => r.setupNs === 1000);
      return {
        speedupAtK4S0: atS0.find(r => r.draftDepth === 4)?.speedup,
        speedupAtK4S1000: atS1000.find(r => r.draftDepth === 4)?.speedup,
        speedupAtK8S1000: atS1000.find(r => r.draftDepth === 8)?.speedup,
        speedupGrowsWithSetup: (atS1000.find(r => r.draftDepth === 4)?.speedup || 0) >
                               (atS0.find(r => r.draftDepth === 4)?.speedup || 0),
        speedupGrowsWithK: (atS1000.find(r => r.draftDepth === 8)?.speedup || 0) >
                           (atS1000.find(r => r.draftDepth === 2)?.speedup || 0),
      };
    })(),
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
