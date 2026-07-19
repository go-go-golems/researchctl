/**
 * ============================================================================
 * EXPERIMENT: ch18-a3-admission-control — Early rejection preserves goodput
 * ============================================================================
 *
 * BOOK: AI Systems Performance Engineering (Fregly, O'Reilly 2025), Chapter 18.
 * CATALOG ID: A3 (RESEARCHCTL-005, doc 02, "Chapter 18 — admission control").
 *
 * ----------------------------------------------------------------------------
 * HYPOTHESIS
 * ----------------------------------------------------------------------------
 * Under overload (arrival rate > service rate), accepting all requests causes
 * a queue to build, latency to explode, and goodput to collapse toward zero
 * (every request misses the SLO). An admission-control policy that rejects
 * requests when the primary device is already busy keeps accepted-request p95
 * bounded and preserves goodput for the requests it does accept.
 *
 * ----------------------------------------------------------------------------
 * WHY THIS NEEDS A policyCallback
 * ----------------------------------------------------------------------------
 * The built-in policies (first_available, min_finish_time) always accept and
 * route every task. Admission control requires a decision function that can
 * reject a request — i.e., route it to a zero-cost "reject" device instead of
 * the real device. The `policyCallback` mechanism lets us author this in JS.
 *
 * ----------------------------------------------------------------------------
 * WHAT IT TESTS
 * ----------------------------------------------------------------------------
 * 1. Under overload, does accept-all cause p95 to explode and goodput to
 *    collapse? (expected: yes)
 * 2. Does the admission policy keep accepted-request p95 bounded? (expected: yes)
 * 3. Does the admission policy preserve goodput(accepted) > 0 while accept-all
 *    goodput collapses? (expected: yes)
 *
 * ----------------------------------------------------------------------------
 * HOW IT WORKS
 * ----------------------------------------------------------------------------
 * Two runs with identical Poisson overload workloads (count=80,
 * meanInterarrivalNs=400, seed=7 — arrival rate exceeds the single-slot
 * service rate):
 *
 *   - Accept-all: first_available policy. All requests queue on the primary
 *     device (bandwidth_device, speed=10, bw=4, setupNs=200). Each request has
 *     a single stage (computeUnits=3000, bytesIn=8000) → service time ≈
 *     800 + 300 + setup = ~1300 ns per request. With interarrival 400ns, the
 *     queue grows rapidly.
 *
 *   - Admission control: policyCallback that checks the primary device's state.
 *     If the device's BusyUntilNS (read from state.deviceStates) exceeds a
 *     threshold relative to the current time, the request is routed to a
 *     "reject" device (a simple_device with speed=100000, near-zero duration).
 *     Otherwise it is routed to the primary device.
 *
 * The reject device models "reject fast" — the request completes almost
 * instantly (rejected), so it does not count as goodput (its latency is near
 * zero, but we count goodput as requests meeting the SLO on the *real* device).
 *
 * Metrics: latency_p95, goodput (SLO=80000ns), request_count.
 *
 * ----------------------------------------------------------------------------
 * EXPECTED RESULT
 * ----------------------------------------------------------------------------
 * Accept-all: p95 very high (queue buildup), goodput ≈ 0 (most requests miss
 * the 80000ns SLO due to queueing).
 * Admission: p95 bounded (only accepted requests' latency is measured; the
 * reject device has near-zero latency), goodput > 0 (accepted requests meet
 * the SLO).
 *
 * METRICS (fixed): Two inline callback metrics are used for both runs:
 *   - servedGoodputMetric: counts only request_completed events whose
 *     task_completed fired on the "primary" device. Rejected requests
 *     (completed on "reject" with near-zero latency) are EXCLUDED so they
 *     do not inflate goodput.
 *   - servedLatencyP95Metric: p95 of only requests served by the primary
 *     device, so rejected requests do not pull the percentile down.
 * Both runs also report the built-in latency_p95 ("lat_all") over ALL
 * requests for comparison; the admission run's lat_all is low because
 * rejected requests pull it down — this confirms the metric fix is needed.
 *
 * ----------------------------------------------------------------------------
 * USE OF THE RESULT
 * ----------------------------------------------------------------------------
 * Validates the Mooncake direction: early rejection preserves goodput under
 * overload, whereas accept-all causes catastrophic latency collapse. Justifies
 * admission control as a production serving-system feature.
 *
 * ----------------------------------------------------------------------------
 * RUN
 * ----------------------------------------------------------------------------
 *   ./dist/researchctl-jsverbs run experiments-js/ch18-kv-cache/a3-admission-control.js
 * Artifacts: /tmp/researchctl-js-first/ch18-kv-cache/a3-admission-control/
 * ============================================================================
 */

const codesign = require("codesign");

const EXPERIMENT_ID = "EXP-CH18-A3-ADMISSION";
const CTX = codesign.context();
const OUT = CTX.out || "/tmp/researchctl-js-first/ch18-kv-cache/a3-admission-control";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "RESEARCHCTL-008";
const SLO_NS = 80000;
const BUSY_THRESHOLD_NS = 5000; // reject if device busy beyond this
const PRIMARY_ID = "primary";

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
}

// --- Fixed metrics: count only requests served by the PRIMARY device ---

/**
 * servedGoodputMetric — count requests served by primaryDeviceId that meet the
 * SLO. Rejected requests (completed on the reject device with near-zero
 * latency) are EXCLUDED so they do not inflate goodput.
 */
function servedGoodputMetric(cfg) {
  const sloNs = cfg.sloNs;
  const primaryDeviceId = cfg.primaryDeviceId;
  return events => {
    // Collect requestIds whose task_completed fired on the primary device.
    const primaryReqs = {};
    for (const e of events) {
      if (e.eventType === "task_completed" && e.deviceId === primaryDeviceId && e.requestId) {
        primaryReqs[e.requestId] = true;
      }
    }
    // Count request_completed for those requestIds that meet the SLO.
    let meeting = 0;
    for (const e of events) {
      if (e.eventType === "request_completed" && primaryReqs[e.requestId]) {
        const lat = (e.metadata && e.metadata.latencyNs) != null ? e.metadata.latencyNs : Infinity;
        if (lat <= sloNs) meeting++;
      }
    }
    return { value: meeting, unit: "requests" };
  };
}

/**
 * servedLatencyP95Metric — p95 latency of ONLY requests served by the primary
 * device. Rejected requests (near-zero latency) are excluded so they do not
 * pull the percentile down.
 */
function servedLatencyP95Metric(cfg) {
  const primaryDeviceId = cfg.primaryDeviceId;
  return events => {
    const primaryReqs = {};
    for (const e of events) {
      if (e.eventType === "task_completed" && e.deviceId === primaryDeviceId && e.requestId) {
        primaryReqs[e.requestId] = true;
      }
    }
    const lats = [];
    for (const e of events) {
      if (e.eventType === "request_completed" && primaryReqs[e.requestId]) {
        lats.push((e.metadata && e.metadata.latencyNs) || 0);
      }
    }
    if (lats.length === 0) return { value: 0, unit: "ns" };
    lats.sort((a, b) => a - b);
    const idx = Math.min(lats.length - 1, Math.floor(0.95 * lats.length));
    return { value: lats[idx], unit: "ns" };
  };
}

function buildAcceptAllRun() {
  return codesign.runSpec("accept-all under overload")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t
      .bandwidthDevice("primary", { speed: 10, bandwidthBytesPerNs: 4, setupNs: 200 }))
    .workload(w => w
      .poisson({ count: 80, meanInterarrivalNs: 400, seed: 7 })
      .stage("infer", {
        computeUnits: 3000,
        bytesIn: 8000,
        supportedDevices: ["primary"],
      }))
    .policy("first_available")
    .metrics(m => m
      .latencyP95("lat_all")
      .callback("lat_primary", servedLatencyP95Metric({ primaryDeviceId: PRIMARY_ID }))
      .callback("goodput_primary", servedGoodputMetric({ sloNs: SLO_NS, primaryDeviceId: PRIMARY_ID }))
      .requestCount("rc")
      .tasksByDevice("tbd"));
}

function buildAdmissionRun() {
  return codesign.runSpec("admission control under overload")
    .experiment(EXPERIMENT_ID)
    .backend("cpu-sim")
    .topology(t => t
      .bandwidthDevice("primary", { speed: 10, bandwidthBytesPerNs: 4, setupNs: 200 })
      // Reject device: near-zero cost, models instant rejection
      .cpu("reject", { speed: 100000, setupNs: 1 }))
    .workload(w => w
      .poisson({ count: 80, meanInterarrivalNs: 400, seed: 7 })
      .stage("infer", {
        computeUnits: 3000,
        bytesIn: 8000,
        supportedDevices: ["primary", "reject"],
      }))
    .policyCallback("admission", (task, candidateDeviceIds, state, scores) => {
      // Check if the primary device is too busy
      const primaryState = state.deviceStates && state.deviceStates["primary"];
      if (primaryState) {
        const busyUntil = primaryState.busyUntilNs || 0;
        const now = state.nowNs || 0;
        if (busyUntil - now > BUSY_THRESHOLD_NS) {
          // Device is too busy; reject
          return "reject";
        }
      }
      return "primary";
    })
    .metrics(m => m
      .latencyP95("lat_all")
      .callback("lat_primary", servedLatencyP95Metric({ primaryDeviceId: PRIMARY_ID }))
      .callback("goodput_primary", servedGoodputMetric({ sloNs: SLO_NS, primaryDeviceId: PRIMARY_ID }))
      .requestCount("rc")
      .tasksByDevice("tbd"));
}

function main() {
  const acceptAllRun = buildAcceptAllRun();
  const admissionRun = buildAdmissionRun();

  const acceptRes = acceptAllRun.run({ runId: "accept-all" });
  const admissionRes = admissionRun.run({ runId: "admission" });

  // Use primary-served metrics for both runs (for accept-all, all requests
  // are on the primary device, so these match the standard metrics).
  const acceptLatAll = metric(acceptRes, "lat_all");
  const acceptLatPrimary = metric(acceptRes, "lat_primary");
  const acceptGoodput = metric(acceptRes, "goodput_primary");
  const acceptTbd = metric(acceptRes, "tbd");

  const admissionLatAll = metric(admissionRes, "lat_all");
  const admissionLatPrimary = metric(admissionRes, "lat_primary");
  const admissionGoodput = metric(admissionRes, "goodput_primary");
  const admissionTbd = metric(admissionRes, "tbd");

  codesign.writeArtifacts(acceptAllRun, acceptRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });
  codesign.writeArtifacts(admissionRun, admissionRes, { out: OUT, events: EVENTS, projectId: PROJECT_ID });

  const summary = {
    experiment: "ch18-a3-admission-control",
    catalogId: "A3",
    hypothesis: "admission control preserves goodput under overload; accept-all collapses",
    sloNs: SLO_NS,
    busyThresholdNs: BUSY_THRESHOLD_NS,
    acceptAll: {
      latencyP95_all: acceptLatAll,
      latencyP95_primary: acceptLatPrimary,
      goodput_primary: acceptGoodput,
      requestCount: metric(acceptRes, "rc"),
      tasksByDevice: acceptTbd,
    },
    admissionControl: {
      latencyP95_all: admissionLatAll,
      latencyP95_primary: admissionLatPrimary,
      goodput_primary: admissionGoodput,
      requestCount: metric(admissionRes, "rc"),
      tasksByDevice: admissionTbd,
    },
    conclusion: {
      // Goodput for accepted requests should be preserved (> 0) even though
      // many requests were rejected.
      admissionGoodputPreserved: admissionGoodput > 0,
      admissionGoodputVsAcceptAll: admissionGoodput >= acceptGoodput,
      // Accepted-request latency (primary-only p95) should be bounded — much
      // lower than accept-all's primary-only p95 (which includes queueing).
      admissionLatencyBounded: admissionLatPrimary < acceptLatPrimary,
      // The all-request p95 for admission is low because rejected requests
      // pull it down — this is expected and is why we report lat_primary.
      admissionAllP95PulledDownByRejects: admissionLatAll < admissionLatPrimary,
      rejectedCount: admissionTbd && admissionTbd["reject"] ? admissionTbd["reject"] : 0,
      acceptedCount: admissionTbd && admissionTbd["primary"] ? admissionTbd["primary"] : 0,
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
