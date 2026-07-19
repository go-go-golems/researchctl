const researchctl = require("../fake-modules/researchctl")
const { readRunManifest } = require("../lib/codesign-bridge")

const manifestPath = __dirname + "/../experiments/EXP-001_two_device_break_even/artifacts/run_manifest.json"
const manifest = readRunManifest(manifestPath)
const hasLatency = !!(manifest && manifest.metrics.some(m => m.id === "latency_p95"))

module.exports = researchctl.project("CPU/GPU offload break-even")
  .goal("Understand offload decision boundaries", g => g
    .id("GOAL-001").priority("P0").status("active").asks("Q-001"))
  .question("When does GPU offload beat CPU execution?", q => q
    .id("Q-001").status("active").hypothesize("H-001"))
  .hypothesis("GPU offload wins once compute exceeds transfer overhead", h => h
    .id("H-001").testedBy("EXP-001").confidence("unknown"))
  .experiment("Two-device break-even", e => e
    .id("EXP-001").tests("H-001").status(manifest ? "review" : "blocked").owner("manuel")
    .expectsArtifact("run_manifest", { required: true })
    .metric("latency_p95", { required: hasLatency })
    .success(
      "Accelerator takes a majority of tasks under min-finish-time" +
      (manifest ? " -- " + manifest.metrics.map(m => m.id + "=" + JSON.stringify(m.value)).join(", ") : " (not yet run)")
    ))
  .evidence("Measured run", ev => ev
    .id("EVD-001").fromExperiment("EXP-001").supports("H-001"))
