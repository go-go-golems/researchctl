// JS-first xgoja smoke experiment for RESEARCHCTL-008.
// Run with:
//   ./dist/researchctl-jsverbs run ttmp/.../scripts/fixtures/02-pipelined-overlap.js
//
// The point is to prove that a standalone JS script can define a custom
// transfer/compute-overlap device through codesign.jsDevice, execute a sweep,
// compare the built-in serial model against the callback model, and write
// artifacts without adding a Go device.

const codesign = require("codesign");

function serialRun(name, experimentId, deviceId) {
  return codesign.runSpec(name)
    .experiment(experimentId)
    .backend("cpu-sim")
    .topology(t => t.bandwidthDevice(deviceId, {
      speed: 20,
      bandwidthBytesPerNs: 8,
      setupNs: 0,
    }))
    .workload(w => w
      .fixed({ count: 10, interarrivalNs: 0 })
      .stage("infer", {
        computeUnits: 4000,
        bytesIn: 8000,
        supportedDevices: [deviceId],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("latency_p95").deviceUtilization("device_utilization"));
}

function pipelinedRun(name, experimentId, deviceId) {
  return codesign.runSpec(name)
    .experiment(experimentId)
    .backend("cpu-sim")
    .topology(t => t.jsDevice(deviceId, (phase, task, state, fallback) => {
      const speed = 20;
      const bandwidthBytesPerNs = 8;
      const transfer = Math.ceil((task.bytesIn + task.bytesOut) / bandwidthBytesPerNs);
      const compute = Math.ceil(task.computeUnits / speed);
      const duration = Math.max(transfer, compute); // overlap model
      return {
        startNs: fallback.startNs,
        durationNs: duration,
        finishNs: fallback.startNs + duration,
        score: fallback.startNs + duration,
      };
    }, { speed: 20, bandwidthBytesPerNs: 8 }))
    .workload(w => w
      .fixed({ count: 10, interarrivalNs: 0 })
      .stage("infer", {
        computeUnits: 4000,
        bytesIn: 8000,
        supportedDevices: [deviceId],
      }))
    .policy("first_available")
    .metrics(m => m.latencyP95("latency_p95").deviceUtilization("device_utilization"));
}

function metric(result, id) {
  return result.metrics.find(m => m.id === id).value;
}

const serial = serialRun("serial transfer plus compute", "EXP-JS-FIRST-PIPELINE", "serial0");
const pipeline = pipelinedRun("pipelined transfer compute overlap", "EXP-JS-FIRST-PIPELINE", "pipe0");

const serialResult = serial.run({ runId: "serial-baseline" });
const pipelineResult = pipeline.run({ runId: "pipeline-treatment" });

const serialLatency = metric(serialResult, "latency_p95");
const pipelineLatency = metric(pipelineResult, "latency_p95");
const improvement = serialLatency / pipelineLatency;

codesign.writeArtifacts(serial, serialResult, {
  out: "/tmp/researchctl-008-js-first-pipelined",
  events: true,
  projectId: "RESEARCHCTL-008",
});
codesign.writeArtifacts(pipeline, pipelineResult, {
  out: "/tmp/researchctl-008-js-first-pipelined",
  events: true,
  projectId: "RESEARCHCTL-008",
});

console.log(JSON.stringify({
  experiment: "js-first-pipelined-overlap",
  serialLatency,
  pipelineLatency,
  improvement,
  artifactRoot: "/tmp/researchctl-008-js-first-pipelined",
}, null, 2));
