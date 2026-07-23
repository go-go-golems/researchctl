const research = require("researchctl");

module.exports = research.project("PRJ-SCRAPER-WORKFLOW", "Researchctl to Scraper Workflow V3 fixture")
  .goal("Prove cross-repository workflow custody", goal => goal.id("GOAL-SCRAPER-WORKFLOW").status("active").priority("P0"))
  .experiment("Workflow V3 matrix", experiment => experiment.id("EXP-SCRAPER-WORKFLOW").status("active"));
