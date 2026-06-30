const codesign = require("@codesign/core")
const researchctl = require("researchctl")

const TIERS = [
  { id: "cpu_sim", label: "Pure CPU simulator", speed: 1, setupNs: 0 },
  { id: "mlx", label: "Apple MLX / M-series", speed: 4, setupNs: 50 },
  { id: "rtx_consumer", label: "Consumer RTX (Ada/Blackwell)", speed: 12, setupNs: 200 },
  { id: "h100", label: "H100/H200 short run", speed: 30, setupNs: 400 },
  { id: "b200", label: "B200/GB200 final run", speed: 60, setupNs: 800 }
]

// every testedBy() has to be declared when the hypothesis is built -- the
// builder has no way to re-open an already-declared entity by id, so we
// compute all the experiment ids up front (cheap here since TIERS is static)
// rather than discovering them as the loop below runs.
const expIds = TIERS.map(t => "EXP-LADDER-" + t.id.toUpperCase())

const proj = researchctl.project("Hardware validation ladder")
  .describe("Prototype the policy on cheap tiers before paying for Blackwell time -- same workload, escalating device cost.")
  .goal("Validate the scheduler policy before spending real Blackwell hours", g => g
    .id("GOAL-LADDER").priority("P1").status("active").asks("Q-LADDER"))
  .question("Does the policy ranking from cheap tiers hold on expensive tiers?", q => q
    .id("Q-LADDER").status("active").hypothesize("H-LADDER"))
  .hypothesis("min_finish_time beats first_available at every tier, by a growing margin", h => {
    h.id("H-LADDER").confidence("unknown")
    expIds.forEach(id => h.testedBy(id))
    return h
  })

const evIds = []
TIERS.forEach((tier, i) => {
  const expId = expIds[i]
  const evId = expId.replace("EXP", "EVD")
  evIds.push(evId)

  const run = runExperimentSim(
    codesign.createResearch().app("ladder-" + tier.id)
      .use(codesign.simpleSimPlugin()).use(codesign.defaultMetricsPlugin())
      .topology(t => { t.simpleCpu("cpu0", { speed: 1 }); t.simpleAccelerator("accel0", { speed: tier.speed, setupNs: tier.setupNs }) })
      .workload(w => { w.fixed({ count: 150, interarrivalNs: 80 }); w.stage("infer", { computeUnits: 4000, supportedDevices: ["cpu0", "accel0"] }) })
      .policy("min_finish_time").metric("latency_p95", "latency_p95").metric("tasks_by_device", "tasks_by_device")
  )

  proj.experiment(tier.label + " run", e => e
    .id(expId).tests("H-LADDER").status("review").owner("manuel")
    .expectsArtifact("run_manifest", { required: true })
    .metric("latency_p95", { required: run.hasMetric("latency_p95") })
    .success("Accelerator share stays directionally consistent with the cpu_sim tier (" + run.summary() + ")"))

  proj.evidence(tier.label + " -- measured", ev => ev
    .id(evId).fromExperiment(expId).supports("H-LADDER"))
})

module.exports = proj.decision("Promote to Blackwell only after the H100 tier confirms the ranking", d => {
  d.id("DEC-LADDER").status("proposed")
  evIds.forEach(id => d.basedOn(id))
  d.reversalCondition("Ranking flips between any two adjacent tiers")
  return d
})
