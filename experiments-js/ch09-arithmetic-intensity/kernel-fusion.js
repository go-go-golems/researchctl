/**
 * ============================================================================
 * EXPERIMENT: ch09-kernel-fusion — Kernel fusion raises arithmetic intensity (F1)
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 9.
 * CATALOG ID: F1 (RESEARCHCTL-005, doc 01).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * Fusing y=sin(x); z=sqrt(y) into z=sqrt(sin(x)) removes the intermediate
 * global-memory round-trip. A fused single stage (one read, one write, full
 * compute) has higher arithmetic intensity and lower latency than two unfused
 * serial stages that write and then re-read an intermediate value.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * The roofline prediction that removing intermediate bytes raises AI and
 * lowers latency when the kernel is memory-bound. This is the foundational
 * optimization behind compiler kernel fusion.
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * Two runs on the same bandwidth_device (speed=20, bw=8, ridge AI=2.5):
 *   - Fused: 1 stage, bytesIn=1024, bytesOut=512, computeUnits=4000
 *     AI = 4000 / (1024+512) = 2.604
 *   - Unfused: 2 serial stages:
 *     stage1 (sin): bytesIn=1024, bytesOut=512, computeUnits=2000
 *     stage2 (sqrt): bytesIn=512, bytesOut=256, computeUnits=2000
 *     AI_stage1 = 2000 / (1024+512) = 1.302
 *     AI_stage2 = 2000 / (512+256) = 3.125
 *     Total bytes touched: 1024+512+512+256 = 2304 (intermediate round-trip)
 *
 * The fused version touches bytes once (1536 total); the unfused version
 * touches 2304 bytes because the intermediate 512 is written then re-read.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - Fused AI (2.604) > weighted unfused AI; fused latency lower.
 * - The latency improvement is significant because the kernel is near the
 *   ridge (AI ~2.6), so transfer is a large fraction of total time.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Validates that the simulator faithfully models the compiler's primary tool
 * for raising arithmetic intensity. Forms the basis for the roofline-guided
 * scheduling decision framework (G4).
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch09-arithmetic-intensity/kernel-fusion.js
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH09-F1-FUSION";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch09/kernel-fusion";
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

function buildFusedRun() {
  return codesign.runSpec("kernel fusion — fused")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("gpu0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS,
    }))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("fused", {
        computeUnits: 4000,
        bytesIn: 1024,
        bytesOut: 512,
        supportedDevices: ["gpu0"],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat").tasksByDevice("tbd"));
}

function buildUnfusedRun() {
  return codesign.runSpec("kernel fusion — unfused")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("gpu0", {
      speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, setupNs: SETUP_NS,
    }))
    .workload(w => w
      .fixed({ count: COUNT, interarrivalNs: 0 })
      .stage("sin", {
        computeUnits: 2000,
        bytesIn: 1024,
        bytesOut: 512,
        supportedDevices: ["gpu0"],
      })
      .stage("sqrt", {
        computeUnits: 2000,
        bytesIn: 512,
        bytesOut: 256,
        supportedDevices: ["gpu0"],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("lat").tasksByDevice("tbd"));
}

function main() {
  const fusedRun = buildFusedRun();
  const unfusedRun = buildUnfusedRun();

  const fusedRes = fusedRun.run({ runId: "fused-001" });
  const unfusedRes = unfusedRun.run({ runId: "unfused-001" });

  codesign.writeArtifacts(fusedRun, fusedRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
  codesign.writeArtifacts(unfusedRun, unfusedRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });

  const fusedLat = metric(fusedRes, "lat");
  const unfusedLat = metric(unfusedRes, "lat");
  const fusedAI = 4000 / (1024 + 512);
  const unfusedTotalBytes = 1024 + 512 + 512 + 256;
  const unfusedTotalCU = 2000 + 2000;
  const unfusedWeightedAI = unfusedTotalCU / unfusedTotalBytes;

  const summary = {
    experiment: "ch09-kernel-fusion",
    catalogId: "F1",
    hypothesis: "fused stage has higher AI and lower latency than unfused 2-stage",
    deviceParams: { speed: SPEED, bandwidthBytesPerNs: BANDWIDTH, ridgeAI: SPEED / BANDWIDTH },
    fused: {
      bytesIn: 1024, bytesOut: 512, computeUnits: 4000,
      totalBytes: 1536, arithmeticIntensity: Number(fusedAI.toFixed(4)),
      latencyP95: fusedLat,
    },
    unfused: {
      totalBytes: unfusedTotalBytes, totalComputeUnits: unfusedTotalCU,
      weightedArithmeticIntensity: Number(unfusedWeightedAI.toFixed(4)),
      latencyP95: unfusedLat,
    },
    conclusion: {
      fusedAILower: fusedAI > unfusedWeightedAI,
      fusedLatencyLower: fusedLat < unfusedLat,
      latencyImprovement: Number((unfusedLat / fusedLat).toFixed(4)),
      bytesReduction: unfusedTotalBytes - 1536,
      bytesReductionPct: Number(((1 - 1536 / unfusedTotalBytes) * 100).toFixed(2)),
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
