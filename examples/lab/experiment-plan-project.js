const research = require("researchctl");

module.exports = research.project("PRJ-EXPERIMENT-PLAN", "Experiment plan fixture")
  .goal("Exercise generic plans", goal => goal.id("GOAL-PLAN").status("active").priority("P0"))
  .experiment("Echo matrix", experiment => experiment.id("EXP-ECHO-PLAN").status("active"));
