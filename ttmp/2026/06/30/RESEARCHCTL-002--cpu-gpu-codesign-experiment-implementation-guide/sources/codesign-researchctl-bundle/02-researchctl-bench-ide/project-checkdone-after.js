// stage 2: same project, amended after the run
const research = require("researchctl")

module.exports = research.project("CPU/GPU scheduler study v2")
  .hypothesis("Batching narrows the break-even gap", h => h
    .id("H-002")
    .testedBy("EXP-002")
    .confidence("medium"))

  .experiment("Copy-vs-compute break-even (v2)", e => e
    .id("EXP-002")
    .tests("H-002")
    .status("review")
    .owner("manuel")
    .expectsArtifact("run_manifest", { required: true })
    .metric("latency_ms", { required: true })
    .success("Break-even point shifts by more than 10% under batching"))

  .evidence("Batched break-even measurement", ev => ev
    .id("EVD-002")
    .fromExperiment("EXP-002")
    .supports("H-002"))

  .decision("Adopt batching for the offload heuristic", d => d
    .id("DEC-002")
    .basedOn("EVD-002")
    .status("proposed"))
