/**
 * metrics.js — reusable callback metric fragments for codesign experiments.
 *
 * These fragments define custom event-stream metrics through
 * codesign.metrics(m => m.callback(id, fn)). They compute over the event
 * stream the simulator emits, so they are reproducible and inspectable.
 *
 * Event types in the stream: run_started, request_submitted, scheduler_decision,
 * task_started, task_completed, request_completed, run_finished.
 * task_completed carries metadata.durationNs; request_completed carries
 * metadata.latencyNs; events carry deviceId, requestId, taskID, tsNs.
 */

const codesign = require("codesign");
const SOURCE = "../lib/metrics.js";
codesign.registerSource(SOURCE);

/**
 * goodputMetric — count requests meeting a latency SLO (chapters 15-19 serving).
 *
 * @param {object} cfg - { sloNs } latency target in nanoseconds
 * @returns {(events) => {value, unit}} metric callback
 */
function goodputMetric(cfg) {
  const sloNs = cfg.sloNs;
  return events => {
    const completed = events.filter(e => e.eventType === "request_completed");
    const meeting = completed.filter(e => {
      const lat = (e.metadata && e.metadata.latencyNs) != null ? e.metadata.latencyNs : Infinity;
      return lat <= sloNs;
    }).length;
    return { value: meeting, unit: "requests" };
  };
}

/**
 * tailLatencyMetric — percentile of request latency beyond the built-in p95.
 *
 * @param {object} cfg - { percentile } e.g. 99
 * @returns {(events) => {value, unit}} metric callback
 */
function tailLatencyMetric(cfg) {
  const p = cfg.percentile;
  return events => {
    const lats = events
      .filter(e => e.eventType === "request_completed")
      .map(e => (e.metadata && e.metadata.latencyNs) || 0)
      .sort((a, b) => a - b);
    if (lats.length === 0) return { value: 0, unit: "ns" };
    const idx = Math.min(lats.length - 1, Math.floor((p / 100) * lats.length));
    return { value: lats[idx], unit: "ns" };
  };
}

/**
 * idleFractionMetric — fraction of the run window a device was idle.
 *
 * Approximates idle = 1 - (busy time / makespan) for one device.
 *
 * @param {object} cfg - { deviceId }
 * @returns {(events) => {value, unit}} metric callback
 */
function idleFractionMetric(cfg) {
  const deviceId = cfg.deviceId;
  return events => {
    let busy = 0, finish = 0;
    for (const e of events) {
      if (e.eventType === "task_completed" && e.deviceId === deviceId) {
        busy += (e.metadata && e.metadata.durationNs) || 0;
      }
      if (e.tsNs > finish) finish = e.tsNs;
    }
    const idle = finish > 0 ? 1 - busy / finish : 0;
    return { value: idle, unit: "ratio" };
  };
}

/**
 * throughputMetric — completed requests per nanosecond of run time.
 *
 * @returns {(events) => {value, unit}} metric callback
 */
function throughputMetric() {
  return events => {
    const completed = events.filter(e => e.eventType === "request_completed").length;
    let finish = 0;
    for (const e of events) if (e.tsNs > finish) finish = e.tsNs;
    return { value: finish > 0 ? completed / finish : 0, unit: "requests/ns" };
  };
}

module.exports = {
  goodputMetric,
  tailLatencyMetric,
  idleFractionMetric,
  throughputMetric,
};
