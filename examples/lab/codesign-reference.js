const codesign = require("codesign");

// The laboratory owns execution, run/attempt IDs, observation persistence,
// artifact verification, retry, and terminal summaries. This program only
// exports one pure codesign specification.
module.exports = codesign.runSpec("CPU/GPU laboratory reference")
  .experiment("EXP-001")
  .backend("cpu-sim")
  .topology(t => t
    .cpu("cpu0", { speed: 1 })
    .accelerator("accel0", { speed: 10, setupNs: 500 }))
  .workload(w => w
    .fixed({ count: 20, interarrivalNs: 100 })
    .stage("infer", {
      computeUnits: 10000,
      supportedDevices: ["cpu0", "accel0"]
    }))
  .policy("min_finish_time")
  .metrics(m => m
    .latencyP95("latency_p95")
    .tasksByDevice("tasks_by_device"));
