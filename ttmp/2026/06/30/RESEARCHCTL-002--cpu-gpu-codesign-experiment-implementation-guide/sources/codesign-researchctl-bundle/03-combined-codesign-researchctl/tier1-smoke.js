const codesign = require("@codesign/core")
const researchctl = require("researchctl")

// 1. run the cheapest possible simulation, just to exercise the plumbing
const sim = codesign.createResearch()
  .app("smoke-test")
  .use(codesign.simpleSimPlugin())
  .use(codesign.defaultMetricsPlugin())
  .topology(t => t.simpleCpu("cpu0", { speed: 1 }))
  .workload(w => {
    w.fixed({ count: 10, interarrivalNs: 100 })
    w.stage("noop", { computeUnits: 10, supportedDevices: ["cpu0"] })
  })
  .policy("first_available")
  .metric("latency_p95", "latency_p95")

const run = runExperimentSim(sim)

// 2. the smallest possible research graph around it -- deliberately no
// hypothesis yet, since this tier is just plumbing, not science
module.exports = researchctl.project("bench smoke test")
  .experiment("Does the bridge work at all?", e => e
    .id("EXP-SMOKE-001")
    .status(run.runResult.events.length > 0 ? "review" : "blocked")
    .owner("manuel")
    .expectsArtifact("run_manifest", { required: true })
    .metric("latency_p95", { required: run.hasMetric("latency_p95") })
    .success("Simulation runs end to end and produces latency_p95 (" + run.summary() + ")"))

  .evidence("Smoke run output", ev => ev
    .id("EVD-SMOKE-001")
    .fromExperiment("EXP-SMOKE-001"))
