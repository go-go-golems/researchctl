const research = require("researchctl")

module.exports = research.project("PRJ-MINIMAL-JS", "Minimal JS project")
  .goal("Ship JS builder", g => g.id("GOAL-001").status("active").priority("P0"))
