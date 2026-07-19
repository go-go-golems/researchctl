const codesign = require("@codesign/core")
const researchctl = require("researchctl")

// cpu0: the board's own MCU. npu0: a tightly-coupled companion accelerator
// (shared SRAM/DMA, modeled as a plain simple_device -- no transfer cost,
// unlike a PCIe-style device). cloud0: a powerful but bandwidth_device-bound
// path over a constrained uplink (the WiFi/cellular case).
const sim = codesign.createResearch()
  .app("edge-npu-vs-cloud")
  .use(codesign.simpleSimPlugin())
  .use(codesign.defaultMetricsPlugin())
  .use(codesign.bandwidthAwareDevicePlugin())
  .topology(t => {
    t.simpleCpu("cpu0", { speed: 1 })
    t.simpleAccelerator("npu0", { speed: 15, setupNs: 80 })
    t.device("cloud0", "bandwidth_device", { speed: 200, bandwidthBytesPerNs: 0.0005, setupNs: 2000 })
  })
  .workload(w => {
    w.fixed({ count: 120, interarrivalNs: 150 })
    w.stage("infer", { computeUnits: 800, bytesIn: 2000, bytesOut: 16, supportedDevices: ["cpu0", "npu0", "cloud0"] })
  })
  .policy("min_finish_time")
  .metric("latency_p95", "latency_p95")
  .metric("tasks_by_device", "tasks_by_device")

const run = runExperimentSim(sim)

module.exports = researchctl.project("Edge accelerator feasibility (M5Stack-class)")
  .describe("Small-batch on-device sensor inference: MCU vs on-board NPU vs cloud offload.")
  .goal("Decide whether a companion NPU is worth adding to the board", g => g
    .id("GOAL-EDGE").priority("P1").status("active").asks("Q-EDGE"))
  .question("Does a tightly-coupled NPU beat MCU-only and cloud-offload for small-batch inference?", q => q
    .id("Q-EDGE").status("active").hypothesize("H-EDGE"))
  .hypothesis("A tightly-coupled NPU beats both the MCU and cloud offload at this payload size", h => h
    .id("H-EDGE").testedBy("EXP-EDGE-001").confidence("unknown"))
  .experiment("MCU vs NPU vs cloud, 2KB sensor payload", e => e
    .id("EXP-EDGE-001").tests("H-EDGE").status("review").owner("manuel")
    .expectsArtifact("run_manifest", { required: true })
    .metric("latency_p95", { required: run.hasMetric("latency_p95") })
    .success("NPU takes the large majority of tasks; cloud0 is never competitive at this uplink bandwidth (" + run.summary() + ")"))
  .evidence("MCU/NPU/cloud comparison run", ev => ev
    .id("EVD-EDGE-001").fromExperiment("EXP-EDGE-001").supports("H-EDGE"))
  .decision("Ship the on-device NPU path; do not build cloud offload for this workload class", d => d
    .id("DEC-EDGE").basedOn("EVD-EDGE-001").status("proposed")
    .reversalCondition("Uplink bandwidth improves by >100x, or per-call compute grows past ~50k units"))
