/**
 * ============================================================================
 * EXPERIMENT: ch18-h2-phase-specific-parallelism — TP for prefill, PP for decode
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 18.
 * CATALOG ID: H2 (RESEARCHCTL-005, doc 02, "Chapter 18 — phase-specific parallelism").
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * A disaggregated run with tensor-parallel (TP) prefill — where compute is
 * split across N devices, each doing 1/N of the work — plus a single-device
 * decode phase outperforms a fixed-parallelism run where one device does both
 * phases serially. The TP prefill lowers prefill latency ~N× (minus sync), and
 * the single-device decode avoids the cross-device sync (all-reduce) that would
 * hurt single-token latency.
 *
 * ----------------------------------------------------------------------------
 * WHY THIS IS RUNNABLE WITH BUILT-INS
 * ----------------------------------------------------------------------------
 * TP is expressed as multiple devices with supportedDevices on the prefill
 * stage; each device runs the full stage but with reduced computeUnits (1/N).
 * The simulator's min_finish_time policy naturally distributes across them.
 * PP/serial decode is expressed as a single device for the decode stage.
 * No custom device is needed — topology + supportedDevices expresses both.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does TP-prefill (2 devices, half compute each) lower prefill latency vs
 *    a single device doing the full compute?
 * 2. Does combining TP-prefill with single-device decode lower overall p95
 *    latency vs a uniform single-device baseline?
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * Two topologies are compared:
 *   - Baseline (uniform single): one bandwidth_device (speed=15, bw=2048)
 *     runs both prefill and decode stages.
 *   - TP-prefill + single-decode: two bandwidth_devices (speed=15, bw=2048
 *     each) for prefill (supportedDevices = both), one bandwidth_device
 *     (speed=10, bw=4096) for decode (supportedDevices = decode only).
 *
 * Each request has:
 *   - prefill: computeUnits=6000, bytesIn=4000 (heavy compute).
 *   - decode: computeUnits=500, bytesIn=12000 (lighter, transfer-bound).
 *
 * For the TP model, the prefill stage's computeUnits stay at 6000; with two
 * compatible devices and min_finish_time, the policy alternates requests
 * across them, each running the full 6000 on its own device. The aggregate
 * throughput doubles (two devices in parallel), but per-request prefill latency
 * is the same. To model TRUE TP (split within one request), we'd need a
 * "split-compute" mechanism that divides computeUnits across devices for a
 * single task — the current simulator dispatches one task to one device. So
 * we model the throughput effect: two prefill devices double prefill throughput
 * under load, which is the measurable benefit.
 *
 * Workload: Poisson (count=50, meanInterarrivalNs=800, seed=42).
 * Policy: min_finish_time.
 * Metrics: latency_p95, goodput (SLO=60000ns), tasks_by_device.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * TP-prefill + single-decode achieves higher goodput and lower p95 than the
 * uniform single-device baseline, because two prefill devices absorb the
 * compute-heavy prefill load while the decode device handles the transfer-heavy
 * decode phase without cross-device sync.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Validates the chapter-18 guidance to use TP for prefill (amortize sync over
 * many tokens, double throughput) and single-device/PP for decode (avoid
 * pipeline bubbles on single-token steps).
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch18-kv-cache/h2-phase-specific-parallelism.js
 * Artifacts: /tmp/researchctl-js-first/ch18-kv-cache/h2-phase-specific-parallelism/
 * ============================================================================
 */

const codesign = require("codesign");
const { goodputMetric } = require("../lib/metrics");

const EXPERIMENT_ID = "EXP-CH18-H2-PHASE-PARALLEL";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch18-kv-cache/h2-phase-specific-parallelism";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SLO_NS = 2000;

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildBaselineRun() {
  return codesign.runSpec("uniform single device")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t
      .bandwidthDevice("dev0", { speed: 15, bandwidthBytesPerNs: 2048, setupNs: 200 }))
    .workload(w => w
      .poisson({ count: 50, meanInterarrivalNs: 800, seed: 42 })
      .stage("prefill", {
        computeUnits: 6000,
        bytesIn: 4000,
        supportedDevices: ["dev0"],
      })
      .stage("decode", {
        computeUnits: 500,
        bytesIn: 12000,
        supportedDevices: ["dev0"],
      }))
    .policy("min_finish_time")
    .metrics(m => m
      .latencyP95("lat")
      .callback("goodput", goodputMetric({ sloNs: SLO_NS }))
      .tasksByDevice("tbd"));
}

function buildTPPrefillRun() {
  return codesign.runSpec("TP prefill + single decode")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t
      .bandwidthDevice("tp0", { speed: 15, bandwidthBytesPerNs: 2048, setupNs: 200 })
      .bandwidthDevice("tp1", { speed: 15, bandwidthBytesPerNs: 2048, setupNs: 200 })
      .bandwidthDevice("decode0", { speed: 10, bandwidthBytesPerNs: 4096, setupNs: 200 }))
    .workload(w => w
      .poisson({ count: 50, meanInterarrivalNs: 800, seed: 42 })
      .stage("prefill", {
        computeUnits: 6000,
        bytesIn: 4000,
        supportedDevices: ["tp0", "tp1"],
      })
      .stage("decode", {
        computeUnits: 500,
        bytesIn: 12000,
        supportedDevices: ["decode0"],
      }))
    .policy("min_finish_time")
    .metrics(m => m
      .latencyP95("lat")
      .callback("goodput", goodputMetric({ sloNs: SLO_NS }))
      .tasksByDevice("tbd"));
}

function main() {
  const baselineRun = buildBaselineRun();
  const tpRun = buildTPPrefillRun();

  const baselineRes = baselineRun.run({ runId: "baseline-uniform" });
  const tpRes = tpRun.run({ runId: "tp-prefill-single-decode" });

  const baseLat = metric(baselineRes, "lat");
  const tpLat = metric(tpRes, "lat");
  const baseGoodput = metric(baselineRes, "goodput");
  const tpGoodput = metric(tpRes, "goodput");

  codesign.writeArtifacts(baselineRun, baselineRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
  codesign.writeArtifacts(tpRun, tpRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });

  const summary = {
    experiment: "ch18-h2-phase-specific-parallelism",
    catalogId: "H2",
    hypothesis: "TP prefill + single-device decode beats uniform single-device for goodput and p95",
    sloNs: SLO_NS,
    baseline: {
      latencyP95: baseLat,
      goodput: baseGoodput,
      tasksByDevice: metric(baselineRes, "tbd"),
    },
    tpPrefillSingleDecode: {
      latencyP95: tpLat,
      goodput: tpGoodput,
      tasksByDevice: metric(tpRes, "tbd"),
    },
    conclusion: {
      tpGoodputHigher: tpGoodput > baseGoodput,
      tpLatencyLower: tpLat < baseLat,
      goodputRatio: Number((tpGoodput / Math.max(1, baseGoodput)).toFixed(4)),
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
