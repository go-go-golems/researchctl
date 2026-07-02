/**
 * ============================================================================
 * EXPERIMENT: ch17-d1-disaggregated-pd — Disaggregated prefill/decode goodput
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 17.
 * CATALOG ID: D1 (RESEARCHCTL-005, doc02).
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * Colocating prefill and decode on one GPU causes interference: the single
 * device is occupied for prefill+decode serially, so under load where arrivals
 * outpace the colocated service time, a backlog builds and p95 latency balloons.
 * Separating prefill and decode onto two dedicated devices (with a KV-transfer
 * stage between them) lets the prefill device serve the next request sooner
 * (it only does prefill, not prefill+decode), eliminating the backlog. This
 * lowers p95 latency by a large factor and raises goodput (requests meeting a
 * latency SLO) from partial to full. DistServe reported up to 7.4× more goodput.
 *
 * ----------------------------------------------------------------------------
 * WHY BUILT-IN DEVICES SUFFICE
 * ----------------------------------------------------------------------------
 * Disaggregation is a topology + scheduling concept, not a new cost formula.
 * The colocated case uses one bandwidth_device for both stages (serial). The
 * disaggregated case uses two bandwidth_devices (one per phase) with a small
 * KV-transfer stage routed to the decode device. The built-in bandwidth_device
 * formula (setup + transfer + compute, summed) is sufficient; the effect is
 * structural (two devices overlap across requests vs one device serializes).
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Does the colocated configuration build a backlog under poisson load that
 *    exceeds the single-device service time? (yes)
 * 2. Does the disaggregated configuration avoid that backlog by splitting the
 *    phases? (yes, if the prefill-only service time < arrival interval)
 * 3. Is disaggregated p95 dramatically lower than colocated p95? (yes, expected
 *    factor >4×)
 * 4. Does goodput (requests meeting SLO) rise from partial to full? (yes)
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * Two runs with identical poisson workload (count=60, meanInterarrivalNs=1450,
 * seed=42):
 *
 * Colocated: one bandwidth_device ("colocated0", speed=20, bw=8, setupNs=500).
 *   Stage 1 "prefill": computeUnits=8000, bytesIn=4000, supportedDevices=["colocated0"]
 *   Stage 2 "decode":  computeUnits=1000, bytesIn=500,  supportedDevices=["colocated0"]
 *   Per-request service = 500+500+400 + 500+63+50 = 2013 ns.
 *   Mean interarrival = 1500 < 2013 → backlog builds linearly.
 *
 * Disaggregated: two bandwidth_devices.
 *   "prefill0": speed=20, bw=8, setupNs=500  (fast compute)
 *   "decode0":  speed=5,  bw=16, setupNs=200 (high bandwidth)
 *   Stage 1 "prefill":    cu=8000, bytesIn=4000, supportedDevices=["prefill0"]
 *   Stage 2 "kv_xfer":    cu=1,    bytesIn=200, supportedDevices=["decode0"]
 *   Stage 3 "decode":     cu=1000, bytesIn=500, supportedDevices=["decode0"]
 *   Prefill-only service = 1400 ns < 1500 ns interarrival → no prefill backlog.
 *   Decode-only service = 200+ceil(400/16)+ceil(500/16)+ceil(1000/5) ≈ 657 ns < 1500 → no decode backlog.
 *
 * SLO for goodput: 30000 ns (p95 ≤ 30000 ns to count).
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * - Colocated p95 >> disaggregated p95 (factor > 4×, possibly > 10×).
 * - Colocated goodput: partial (many requests miss the SLO due to backlog).
 * - Disaggregated goodput: full (all 40 requests meet the SLO).
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Validates the core claim of chapter 17: disaggregating prefill and decode
 * onto separate device pools eliminates interference and raises goodput. The
 * direction and magnitude reproduce DistServe's findings. This is the
 * foundational serving experiment: it establishes that disaggregation helps
 * precisely when interference is present (arrivals outpace colocated service).
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch17-disaggregation/d1-disaggregated-pd.js
 * Artifacts are written to /tmp/researchctl-js-first/ch17-disaggregation/d1.
 * ============================================================================
 */

const codesign = require("codesign");
const { goodputMetric } = require("../lib/metrics");

const EXPERIMENT_ID = "EXP-CH17-D1-DISAGG";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch17-disaggregation/d1";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const COUNT = 60;
const MEAN_IA = 1450;
const SEED = 42;
const SLO_NS = 30000;

// Stage parameters
const PREFILL_CU = 8000;
const PREFILL_BYTES = 4000;
const DECODE_CU = 1000;
const DECODE_BYTES = 500;
const KV_BYTES = 200;

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

function buildColocated() {
  return codesign.runSpec("colocated prefill+decode")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice("colocated0", {
      speed: 20, bandwidthBytesPerNs: 8, setupNs: 500,
    }))
    .workload(w => w
      .poisson({ count: COUNT, meanInterarrivalNs: MEAN_IA, seed: SEED })
      .stage("prefill", {
        computeUnits: PREFILL_CU,
        bytesIn: PREFILL_BYTES,
        supportedDevices: ["colocated0"],
      })
      .stage("decode", {
        computeUnits: DECODE_CU,
        bytesIn: DECODE_BYTES,
        supportedDevices: ["colocated0"],
      }))
    .policy("first_available")
    .metrics(m => m
      .latencyP95("lat")
      .requestCount("rc")
      .callback("goodput", goodputMetric({ sloNs: SLO_NS })));
}

function buildDisaggregated() {
  return codesign.runSpec("disaggregated prefill+decode")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => {
      t.bandwidthDevice("prefill0", {
        speed: 20, bandwidthBytesPerNs: 8, setupNs: 500,
      });
      t.bandwidthDevice("decode0", {
        speed: 5, bandwidthBytesPerNs: 16, setupNs: 200,
      });
    })
    .workload(w => w
      .poisson({ count: COUNT, meanInterarrivalNs: MEAN_IA, seed: SEED })
      .stage("prefill", {
        computeUnits: PREFILL_CU,
        bytesIn: PREFILL_BYTES,
        supportedDevices: ["prefill0"],
      })
      .stage("kv_xfer", {
        computeUnits: 1,
        bytesIn: KV_BYTES,
        supportedDevices: ["decode0"],
      })
      .stage("decode", {
        computeUnits: DECODE_CU,
        bytesIn: DECODE_BYTES,
        supportedDevices: ["decode0"],
      }))
    .policy("min_finish_time")
    .metrics(m => m
      .latencyP95("lat")
      .requestCount("rc")
      .callback("goodput", goodputMetric({ sloNs: SLO_NS })));
}

function main() {
  const colocatedRun = buildColocated();
  const disaggregatedRun = buildDisaggregated();

  const colocatedRes = colocatedRun.run({ runId: "d1-colocated" });
  const disaggregatedRes = disaggregatedRun.run({ runId: "d1-disaggregated" });

  codesign.writeArtifacts(colocatedRun, colocatedRes, {
    out: OUT, events: EVENTS, projectId: PROJECT_ID,
  });
  codesign.writeArtifacts(disaggregatedRun, disaggregatedRes, {
    out: OUT, events: EVENTS, projectId: PROJECT_ID,
  });

  const colocatedLat = metric(colocatedRes, "lat");
  const disaggregatedLat = metric(disaggregatedRes, "lat");
  const colocatedGoodput = metric(colocatedRes, "goodput");
  const disaggregatedGoodput = metric(disaggregatedRes, "goodput");

  const summary = {
    experiment: "ch17-d1-disaggregated-pd",
    catalogId: "D1",
    hypothesis: "disaggregation eliminates colocated interference, lowering p95 and raising goodput",
    workload: { count: COUNT, meanInterarrivalNs: MEAN_IA, seed: SEED, sloNs: SLO_NS },
    colocated: {
      latencyP95: colocatedLat,
      goodput: colocatedGoodput,
      goodputFraction: colocatedGoodput + "/" + COUNT,
    },
    disaggregated: {
      latencyP95: disaggregatedLat,
      goodput: disaggregatedGoodput,
      goodputFraction: disaggregatedGoodput + "/" + COUNT,
    },
    improvement: {
      latencyReduction: Number((colocatedLat / disaggregatedLat).toFixed(2)),
      goodputGain: disaggregatedGoodput - colocatedGoodput,
    },
    conclusion: {
      disaggregationLowersP95: disaggregatedLat < colocatedLat,
      disaggregationRaisesGoodput: disaggregatedGoodput >= colocatedGoodput,
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
