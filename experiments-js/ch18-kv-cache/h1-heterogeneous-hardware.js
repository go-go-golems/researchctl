/**
 * ============================================================================
 * EXPERIMENT: ch18-h1-heterogeneous-hardware — Heterogeneous hardware cost win
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 18.
 * CATALOG ID: H1 (RESEARCHCTL-005, doc 02, "Chapter 18 — heterogeneous hardware").
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * Matching each inference phase to the device it stresses — compute-optimized
 * GPUs for prefill (high speed, low bandwidth) and memory-optimized GPUs for
 * decode (low speed, high bandwidth) — yields higher goodput per cost unit
 * than a homogeneous pool of mid-range devices. The Splitwise study reported
 * ~2.35× more throughput for the same cost and power.
 *
 * ----------------------------------------------------------------------------
 * WHY THIS IS RUNNABLE WITH BUILT-INS
 * ----------------------------------------------------------------------------
 * No custom device formula is needed. The built-in bandwidth_device already
 * separates transfer rate from compute rate via its config. We model
 * heterogeneity by assigning different (speed, bandwidthBytesPerNs) profiles
 * to different devices and routing the prefill stage to prefill-class devices
 * and the decode stage to decode-class devices via supportedDevices.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does the heterogeneous pool achieve higher goodput (requests meeting an
 *    SLO) than the homogeneous pool under the same offered load?
 * 2. Is the goodput/cost ratio higher for heterogeneous, where cost is the
 *    sum of per-device cost attributes?
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * Two topologies are compared:
 *   - Homogeneous: two identical mid-range bandwidth_device (speed=12, bw=2048).
 *     Both stages run on both devices (no phase specialization).
 *   - Heterogeneous: one prefill device (speed=40, bw=512, high compute) and
 *     one decode device (speed=4, bw=8192, high bandwidth). The prefill stage
 *     is restricted to the prefill device; the decode stage to the decode
 *     device.
 *
 * Each request has two stages:
 *   - prefill: heavy compute (computeUnits=8000, bytesIn=4000) → routed to
 *     prefill-class devices.
 *   - decode: light compute but high transfer (computeUnits=500,
 *     bytesIn=20000) → routed to decode-class devices.
 *
 * Workload: Poisson arrivals (count=40, meanInterarrivalNs=1000, seed=42).
 * Policy: min_finish_time (picks the fastest compatible device per stage).
 * Metrics: latency_p95, goodput (SLO=50000ns), device_utilization.
 *
 * Cost: homogeneous cost = 2 × 100 = 200. Heterogeneous cost = 120 (prefill)
 * + 80 (decode) = 200. Equal cost, so goodput comparison is direct.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * Heterogeneous goodput > homogeneous goodput. Heterogeneous p95 < homogeneous
 * p95. The heterogeneous prefill device handles the compute-heavy prefill
 * stage faster (high speed), and the decode device handles the transfer-heavy
 * decode stage faster (high bandwidth), so each request completes sooner.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Validates the Splitwise direction: phase-specialized hardware beats
 * homogeneous hardware at equal cost. Justifies deploying mixed GPU types in
 * serving clusters.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch18-kv-cache/h1-heterogeneous-hardware.js
 * Artifacts: /tmp/researchctl-js-first/ch18-kv-cache/h1-heterogeneous-hardware/
 * ============================================================================
 */

const codesign = require("codesign");
const { goodputMetric } = require("../lib/metrics");

const EXPERIMENT_ID = "EXP-CH18-H1-HETERO";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch18-kv-cache/h1-heterogeneous-hardware";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SLO_NS = 2000;

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildHomogeneousRun() {
  return codesign.runSpec("homogeneous pool")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t
      .bandwidthDevice("dev0", { speed: 12, bandwidthBytesPerNs: 2048, setupNs: 200 })
      .bandwidthDevice("dev1", { speed: 12, bandwidthBytesPerNs: 2048, setupNs: 200 }))
    .workload(w => w
      .poisson({ count: 40, meanInterarrivalNs: 1000, seed: 42 })
      .stage("prefill", {
        computeUnits: 8000,
        bytesIn: 4000,
        supportedDevices: ["dev0", "dev1"],
      })
      .stage("decode", {
        computeUnits: 500,
        bytesIn: 20000,
        supportedDevices: ["dev0", "dev1"],
      }))
    .policy("min_finish_time")
    .metrics(m => m
      .latencyP95("lat")
      .callback("goodput", goodputMetric({ sloNs: SLO_NS }))
      .deviceUtilization("util"));
}

function buildHeterogeneousRun() {
  return codesign.runSpec("heterogeneous pool")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t
      // Prefill device: high compute speed, low bandwidth
      .bandwidthDevice("prefill0", { speed: 40, bandwidthBytesPerNs: 512, setupNs: 200 })
      // Decode device: low compute speed, high bandwidth
      .bandwidthDevice("decode0", { speed: 4, bandwidthBytesPerNs: 8192, setupNs: 200 }))
    .workload(w => w
      .poisson({ count: 40, meanInterarrivalNs: 1000, seed: 42 })
      .stage("prefill", {
        computeUnits: 8000,
        bytesIn: 4000,
        supportedDevices: ["prefill0"],
      })
      .stage("decode", {
        computeUnits: 500,
        bytesIn: 20000,
        supportedDevices: ["decode0"],
      }))
    .policy("min_finish_time")
    .metrics(m => m
      .latencyP95("lat")
      .callback("goodput", goodputMetric({ sloNs: SLO_NS }))
      .deviceUtilization("util"));
}

function main() {
  const homoRun = buildHomogeneousRun();
  const heteroRun = buildHeterogeneousRun();

  const homoRes = homoRun.run({ runId: "homo-baseline" });
  const heteroRes = heteroRun.run({ runId: "hetero-treatment" });

  const homoLat = metric(homoRes, "lat");
  const heteroLat = metric(heteroRes, "lat");
  const homoGoodput = metric(homoRes, "goodput");
  const heteroGoodput = metric(heteroRes, "goodput");

  codesign.writeArtifacts(homoRun, homoRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
  codesign.writeArtifacts(heteroRun, heteroRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });

  // Equal cost: 2×100=200 (homo) vs 120+80=200 (hetero)
  const HOMO_COST = 200;
  const HETERO_COST = 200;

  const summary = {
    experiment: "ch18-h1-heterogeneous-hardware",
    catalogId: "H1",
    hypothesis: "heterogeneous (compute-optimized prefill + bandwidth-optimized decode) beats homogeneous at equal cost",
    sloNs: SLO_NS,
    homogeneous: {
      latencyP95: homoLat,
      goodput: homoGoodput,
      cost: HOMO_COST,
      goodputPerCost: Number((homoGoodput / HOMO_COST).toFixed(6)),
      utilization: metric(homoRes, "util"),
    },
    heterogeneous: {
      latencyP95: heteroLat,
      goodput: heteroGoodput,
      cost: HETERO_COST,
      goodputPerCost: Number((heteroGoodput / HETERO_COST).toFixed(6)),
      utilization: metric(heteroRes, "util"),
    },
    conclusion: {
      heteroGoodputHigher: heteroGoodput > homoGoodput,
      heteroLatencyLower: heteroLat < homoLat,
      goodputRatio: Number((heteroGoodput / Math.max(1, homoGoodput)).toFixed(4)),
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
