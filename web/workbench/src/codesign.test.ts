import assert from "node:assert/strict";
import {
  comparisonBars,
  eventRows,
  extractMetricComparison,
  extractRunResult,
  extractSweepResult,
  filterEvents,
  isRunResult,
  metricCards,
  schedulerDecisionRows,
  sweepRows,
  timelineRowsFromEvents,
  type RunResult,
} from "./codesign";

const run: RunResult = {
  runId: "run-fixture",
  events: [
    { eventType: "scheduler_decision", tsNs: 0, requestId: "req-0", taskId: "infer", deviceId: "gpu0", metadata: { chosenDevice: "gpu0", reason: "min_finish", candidateScores: { cpu0: 100, gpu0: 50 } } },
    { eventType: "task_started", tsNs: 10, requestId: "req-0", taskId: "infer", deviceId: "gpu0" },
    { eventType: "task_completed", tsNs: 60, requestId: "req-0", taskId: "infer", deviceId: "gpu0", metadata: { durationNs: 50 } },
    { eventType: "task_completed", tsNs: 110, requestId: "req-1", taskId: "prep", deviceId: "cpu0", metadata: { durationNs: 20 } },
  ],
  metrics: [
    { id: "latency_p95", value: 110, unit: "ns" },
    { id: "tasks_by_device", value: { cpu0: 1, gpu0: 1 }, unit: "tasks" },
  ],
};

const sweep = {
  sweepId: "speed-sweep",
  cases: [
    { caseId: "case-001", runId: "run-1", values: { speed: 5 }, metrics: [{ id: "latency_p95", value: 200, unit: "ns" }] },
    { caseId: "case-002", runId: "run-2", values: { speed: 10 }, metrics: [{ id: "latency_p95", value: 100, unit: "ns" }] },
  ],
};

const comparison = {
  metricId: "latency_p95",
  baselineCase: "case-001",
  rows: [
    { caseId: "case-001", runId: "run-1", metricValue: 200, delta: 0, ratio: 1, improvement: 0 },
    { caseId: "case-002", runId: "run-2", metricValue: 100, delta: -100, ratio: 0.5, improvement: 0.5 },
  ],
};

assert.equal(isRunResult(run), true);
assert.equal(extractRunResult({ result: { runResult: run } })?.runId, "run-fixture");
assert.equal(extractSweepResult({ result: { sweepResult: sweep } })?.sweepId, "speed-sweep");
assert.equal(extractMetricComparison({ result: { comparison } })?.metricId, "latency_p95");

assert.deepEqual(metricCards(run.metrics), [
  { label: "latency_p95 (ns)", value: 110 },
  { label: "tasks_by_device.cpu0 (tasks)", value: 1 },
  { label: "tasks_by_device.gpu0 (tasks)", value: 1 },
]);

const timeline = timelineRowsFromEvents(run.events);
assert.equal(timeline.length, 2);
assert.equal(timeline[0].start, 10);
assert.equal(timeline[0].duration, 50);
assert.equal(timeline[0].tone, "blue");
assert.equal(timeline[1].start, 90);
assert.equal(timeline[1].duration, 20);

const decisions = schedulerDecisionRows(run.events);
assert.equal(decisions.length, 1);
assert.equal(decisions[0].chosen, "gpu0");
assert.match(decisions[0].scores, /cpu0:100/);

assert.equal(filterEvents(run.events, { deviceId: "gpu0" }).length, 3);
assert.equal(eventRows(run.events, 1).length, 1);

assert.equal(sweepRows(sweep).length, 2);
assert.equal(comparisonBars(comparison)[0].tone, "warn");
assert.equal(comparisonBars(comparison)[1].value, 100);

console.log("codesign visualizer tests passed");
