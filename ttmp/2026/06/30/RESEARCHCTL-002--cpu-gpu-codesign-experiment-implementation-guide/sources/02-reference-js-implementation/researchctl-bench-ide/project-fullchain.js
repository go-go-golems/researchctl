const research = require("researchctl")

module.exports = research.project("CPU/GPU scheduler study")
  .describe("Compare placement policies across CPU simulation, MLX, and CUDA.")

  .goal("Understand offload decision boundaries", g => g
    .id("GOAL-001")
    .priority("P0")
    .status("active")
    .asks("Q-001"))

  .question("When does GPU offload beat CPU execution?", q => q
    .id("Q-001")
    .status("active")
    .hypothesize("H-001"))

  .hypothesis("GPU offload wins once compute exceeds transfer overhead", h => h
    .id("H-001")
    .testedBy("EXP-001")
    .confidence("unknown"))

  .experiment("Copy-vs-compute break-even", e => e
    .id("EXP-001")
    .tests("H-001")
    .status("running")
    .expectsArtifact("run_manifest", { required: true })
    .metric("latency_ms", { required: true })
    .success("Produces a threshold curve with at least three input sizes"))

  .evidence("Break-even curve across 3 transfer sizes", ev => ev
    .id("EVD-001")
    .fromExperiment("EXP-001")
    .supports("H-001"))

  .decision("Default to GPU above 64KB transfer size", d => d
    .id("DEC-001")
    .basedOn("EVD-001")
    .status("proposed"))

  .report("Weekly summary", r => r
    .id("RPT-001")
    .block("goal-summary")
    .block("experiment-leaderboard")
    .block("decision-log"))
