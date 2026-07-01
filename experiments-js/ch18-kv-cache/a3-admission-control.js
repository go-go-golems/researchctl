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
 * NOTE: The p95 metric is computed over ALL request_completed events, including
 * rejected ones (which complete near-instantly). So admission's overall p95
 * will be low *because* rejected requests pull it down. To isolate the effect,
 * we also report task_time_by_device to see how much time the primary device
 * spent vs the reject device.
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
const { goodputMetric } = require("../lib/metrics");

const EXPERIMENT_ID = "EXP-CH18-A3-ADMISSION";
const OUT = "/tmp/researchctl-js-first/ch18-kv-cache/a3-admission-control";
const SLO_NS = 80000;
const BUSY_THRESHOLD_NS = 5000; // reject if device busy beyond this

function metric(result, id) {
  const m = result.metrics.find(x => x.id === id);
  return m ? m.value : null;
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
      .latencyP95("lat")
      .callback("goodput", goodputMetric({ sloNs: SLO_NS }))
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
      .latencyP95("lat")
      .callback("goodput", goodputMetric({ sloNs: SLO_NS }))
      .requestCount("rc")
      .tasksByDevice("tbd"));
}

function main() {
  const acceptAllRun = buildAcceptAllRun();
  const admissionRun = buildAdmissionRun();

  const acceptRes = acceptAllRun.run({ runId: "accept-all" });
  const admissionRes = admissionRun.run({ runId: "admission" });

  const acceptLat = metric(acceptRes, "lat");
  const admissionLat = metric(admissionRes, "lat");
  const acceptGoodput = metric(acceptRes, "goodput");
  const admissionGoodput = metric(admissionRes, "goodput");
  const acceptTbd = metric(acceptRes, "tbd");
  const admissionTbd = metric(admissionRes, "tbd");

  codesign.writeArtifacts(acceptAllRun, acceptRes, { out: OUT, events: true, projectId: "RESEARCHCTL-008" });
  codesign.writeArtifacts(admissionRun, admissionRes, { out: OUT, events: true, projectId: "RESEARCHCTL-008" });

  const summary = {
    experiment: "ch18-a3-admission-control",
    catalogId: "A3",
    hypothesis: "admission control preserves goodput under overload; accept-all collapses",
    sloNs: SLO_NS,
    busyThresholdNs: BUSY_THRESHOLD_NS,
    acceptAll: {
      latencyP95: acceptLat,
      goodput: acceptGoodput,
      requestCount: metric(acceptRes, "rc"),
      tasksByDevice: acceptTbd,
    },
    admissionControl: {
      latencyP95: admissionLat,
      goodput: admissionGoodput,
      requestCount: metric(admissionRes, "rc"),
      tasksByDevice: admissionTbd,
    },
    conclusion: {
      admissionGoodputPreserved: admissionGoodput > 0 && (acceptGoodput === 0 || admissionGoodput > acceptGoodput),
      admissionLatencyBounded: admissionLat < acceptLat,
      rejectedCount: admissionTbd && admissionTbd["reject"] ? admissionTbd["reject"] : 0,
      acceptedCount: admissionTbd && admissionTbd["primary"] ? admissionTbd["primary"] : 0,
    },
  };

  console.log(JSON.stringify(summary, null, 2));
}

main();
