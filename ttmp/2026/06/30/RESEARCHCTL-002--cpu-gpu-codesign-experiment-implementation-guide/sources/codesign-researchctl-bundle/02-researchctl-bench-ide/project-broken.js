const research = require("researchctl")

module.exports = research.project("broken-project")
  .goal("Ship the scheduler study", g => g
    .id("GOAL-001")
    .priority("P0")
    .asks("Q-001"))

  .question("When does GPU offload beat CPU execution?", q => q
    .id("Q-001")
    .hypothesize("H-001"))

  // duplicate id -- collides with the question above
  .question("How much does batching change the break-even point?", q => q
    .id("Q-001")
    .hypothesize("H-001"))

  .hypothesis("GPU offload wins once compute exceeds transfer overhead", h => h
    .id("H-001")
    // EXP-404 is never defined anywhere in this project
    .testedBy("EXP-404")
    .confidence("unknown"))
