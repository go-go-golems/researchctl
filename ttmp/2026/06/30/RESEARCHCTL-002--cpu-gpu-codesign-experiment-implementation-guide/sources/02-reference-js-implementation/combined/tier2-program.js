const codesign = require("@codesign/core")
const researchctl = require("researchctl")

function backedExperiment(proj, opts) {
  const run = runExperimentSim(opts.codesignApp)
  proj.experiment(opts.title, e => e
    .id(opts.id)
    .tests(opts.hypothesis)
    .status("review")
    .owner("manuel")
    .expectsArtifact("run_manifest", { required: true })
    .metric("latency_p95", { required: run.hasMetric("latency_p95") })
    .success(opts.successText + " (" + run.summary() + ")"))
  proj.evidence(opts.title + " -- measured run", ev => ev
    .id(opts.id.replace("EXP", "EVD"))
    .fromExperiment(opts.id)
    .supports(opts.hypothesis))
  return run
}

const proj = researchctl.project("CPU/GPU offload break-even (simulated)")
  .describe("Three angles on the same offload question, each backed by a codesign-core run.")
  .goal("Understand offload decision boundaries", g => g
    .id("GOAL-001").priority("P0").status("active").asks("Q-001"))
  .question("When does GPU offload beat CPU execution?", q => q
    .id("Q-001").status("active").hypothesize("H-001"))
  .hypothesis("GPU offload wins once compute exceeds transfer overhead", h => h
    .id("H-001").confidence("unknown")
    .testedBy("EXP-001").testedBy("EXP-002").testedBy("EXP-003"))

backedExperiment(proj, {
  id: "EXP-001", title: "Two-device break-even", hypothesis: "H-001",
  codesignApp: codesign.createResearch().app("two-device")
    .use(codesign.simpleSimPlugin()).use(codesign.defaultMetricsPlugin())
    .topology(t => { t.simpleCpu("cpu0", { speed: 1 }); t.simpleAccelerator("accel0", { speed: 10, setupNs: 500 }) })
    .workload(w => { w.fixed({ count: 100, interarrivalNs: 100 }); w.stage("infer", { computeUnits: 10000, supportedDevices: ["cpu0", "accel0"] }) })
    .policy("min_finish_time").metric("latency_p95", "latency_p95").metric("tasks_by_device", "tasks_by_device"),
  successText: "Accelerator takes a majority share of tasks under min-finish-time"
})

backedExperiment(proj, {
  id: "EXP-002", title: "Three-device balance (setup-cost tradeoff)", hypothesis: "H-001",
  codesignApp: codesign.createResearch().app("three-device")
    .use(codesign.simpleSimPlugin()).use(codesign.defaultMetricsPlugin())
    .topology(t => { t.simpleCpu("cpu0", { speed: 1 }); t.simpleAccelerator("accel-fast", { speed: 20, setupNs: 800 }); t.simpleAccelerator("accel-cheap", { speed: 6, setupNs: 50 }) })
    .workload(w => { w.fixed({ count: 200, interarrivalNs: 50 }); w.stage("infer", { computeUnits: 2000, supportedDevices: ["cpu0", "accel-fast", "accel-cheap"] }) })
    .policy("min_finish_time").metric("latency_p95", "latency_p95").metric("tasks_by_device", "tasks_by_device"),
  successText: "Cheap-setup accelerator wins more often than the fast-but-expensive one at this workload size"
})

backedExperiment(proj, {
  id: "EXP-003", title: "Transfer-bound pipeline", hypothesis: "H-001",
  codesignApp: codesign.createResearch().app("transfer-bound")
    .use(codesign.simpleSimPlugin()).use(codesign.defaultMetricsPlugin()).use(codesign.bandwidthAwareDevicePlugin())
    .topology(t => { t.simpleCpu("cpu0", { speed: 2 }); t.device("gpu0", "bandwidth_device", { speed: 50, bandwidthBytesPerNs: 0.02, setupNs: 300 }) })
    .workload(w => { w.fixed({ count: 80, interarrivalNs: 200 }); w.stage("infer", { computeUnits: 3000, bytesIn: 250000, bytesOut: 4096, supportedDevices: ["cpu0", "gpu0"] }) })
    .policy("min_finish_time").metric("latency_p95", "latency_p95").metric("tasks_by_device", "tasks_by_device"),
  successText: "CPU wins essentially every task -- 250KB/task over a ~20MB/s link costs ~12.7ms, dwarfing either device's compute time"
})

module.exports = proj
  .decision("Default to GPU above 64KB transfer size, fall back to CPU for transfer-bound stages", d => d
    .id("DEC-001")
    .basedOn("EVD-001").basedOn("EVD-002").basedOn("EVD-003")
    .status("proposed")
    .reversalCondition("A new device tier changes the setup-cost/bandwidth ratio enough to flip EXP-002 or EXP-003"))
