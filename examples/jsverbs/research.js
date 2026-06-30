const researchctl = require("researchctl");

__package__({
  name: "research",
  short: "researchctl example jsverbs"
});

function fixtureProject() {
  return researchctl.project("jsverbs fixture project")
    .goal("Try the JavaScript grammar", g => g.id("GOAL-JS").status("active").priority("P1"))
    .hypothesis("The grammar can produce a valid project", h => h.id("H-JS").status("open").priority("P1").confidence("unknown"))
    .experiment("Smoke test generated graph", e => e.id("EXP-JS").status("planned").priority("P1").tests("H-JS").success("Validation returns no structural errors"));
}

function buildMinimalProject() {
  return fixtureProject().toSpec();
}

__verb__("buildMinimalProject", {
  short: "Build a minimal research project graph from JavaScript"
});

function validateFixtureProject() {
  const project = fixtureProject();
  const result = project.validate();
  const issues = result.issues || result.Issues || [];
  return {
    ok: issues.length === 0,
    issueCount: issues.length
  };
}

__verb__("validateFixtureProject", {
  short: "Validate the JavaScript fixture project"
});

function renderStatusSummary() {
  const spec = fixtureProject().toSpec();
  return {
    name: spec.name,
    goals: spec.goals.length,
    hypotheses: spec.hypotheses.length,
    experiments: spec.experiments.length
  };
}

__verb__("renderStatusSummary", {
  short: "Render a compact project status summary"
});
