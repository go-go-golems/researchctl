const codesign = require("../fake-modules/codesign-core")
const { runExperimentSim, writeRunManifest } = require("../lib/codesign-bridge")

const sim = codesign.createResearch().app("two-device")
  .use(codesign.simpleSimPlugin()).use(codesign.defaultMetricsPlugin())
  .topology(t => { t.simpleCpu("cpu0", { speed: 1 }); t.simpleAccelerator("accel0", { speed: 10, setupNs: 500 }) })
  .workload(w => { w.fixed({ count: 100, interarrivalNs: 100 }); w.stage("infer", { computeUnits: 10000, supportedDevices: ["cpu0", "accel0"] }) })
  .policy("min_finish_time")
  .metric("latency_p95", "latency_p95")
  .metric("tasks_by_device", "tasks_by_device")

const run = runExperimentSim(sim)
writeRunManifest(__dirname + "/../experiments/EXP-001_two_device_break_even/artifacts/run_manifest.json", run)
console.log("wrote run manifest:", run.summary())
