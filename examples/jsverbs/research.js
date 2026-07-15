const researchctl = require("researchctl");

__package__({
  name: "research",
  short: "Executable researchctl JavaScript API examples"
});

function issueCount(result) {
  const issues = result.issues || result.Issues || [];
  return issues.length;
}

function fixtureProject() {
  return researchctl.project("PRJ-JSVERBS-FIXTURE", "jsverbs fixture project")
    .describe("Small fixture used by jsverbs smoke tests.")
    .goal("Try the JavaScript grammar", g => g
      .id("GOAL-JS")
      .status("active")
      .priority("P1")
      .asks("Q-JS"))
    .question("Can JavaScript produce a valid research graph?", q => q
      .id("Q-JS")
      .status("active")
      .priority("P1")
      .hypothesize("H-JS"))
    .hypothesis("The grammar can produce a valid project", h => h
      .id("H-JS")
      .status("open")
      .priority("P1")
      .confidence("unknown")
      .testedBy("EXP-JS"))
    .experiment("Smoke test generated graph", e => e
      .id("EXP-JS")
      .status("planned")
      .priority("P1")
      .tests("H-JS")
      .success("Validation returns no structural errors"));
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
  return {
    ok: issueCount(result) === 0,
    issueCount: issueCount(result)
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
    questions: spec.questions.length,
    hypotheses: spec.hypotheses.length,
    experiments: spec.experiments.length
  };
}

__verb__("renderStatusSummary", {
  short: "Render a compact project status summary"
});

function buildFragmentedProject() {
  const activeP1 = b => b.status("active").priority("P1").tag("codesign", "runtime");
  const sourceClaim = (id, confidence) => s => s
    .claim(`Claim ${id} from the source`, { id, confidence })
    .tag("source-claim");

  return researchctl.project("PRJ-FRAGMENTED", "Fragmented research project")
    .describe("Demonstrates reusable JavaScript fragments for repeated project graph conventions.")
    .goal("Make the work reproducible", g => activeP1(g)
      .id("GOAL-REPRO")
      .description("Every result must point to a reproducible artifact."))
    .source("Reference design note", s => sourceClaim("SRC-CLAIM-001", "medium")(s)
      .id("SRC-001")
      .kind("markdown")
      .localPath("docs/reference.md"))
    .toSpec();
}

__verb__("buildFragmentedProject", {
  short: "Build a project with reusable entity-builder fragments"
});

function buildLifecycleProject() {
  return researchctl.project("PRJ-LIFECYCLE", "Lifecycle example")
    .question("Which scheduler policy should ship?", q => q
      .id("Q-SCHED")
      .status("active")
      .priority("P1")
      .hypothesize("H-MIN-FINISH"))
    .hypothesis("Min-finish-time scheduling reduces p95 latency", h => h
      .id("H-MIN-FINISH")
      .status("open")
      .priority("P1")
      .confidence("medium")
      .testedBy("EXP-SCHED-SWEEP"))
    .experiment("Compare scheduler policies", e => e
      .id("EXP-SCHED-SWEEP")
      .status("planned")
      .priority("P1")
      .tests("H-MIN-FINISH")
      .expectsArtifact("codesign_manifest")
      .metric("latency_p95", { unit: "ns" }))
    .evidence("Sweep manifest shows lower p95 for min-finish-time", e => e
      .id("E-SCHED-001")
      .kind("processed")
      .status("reviewed")
      .supports("H-MIN-FINISH")
      .artifact("artifacts/experiments/EXP-SCHED-SWEEP/runs/run-001_cpu-sim/run_manifest.json"))
    .decision("Use min-finish-time as the baseline scheduler", d => d
      .id("D-SCHED-BASELINE")
      .status("accepted")
      .confidence("medium")
      .evidence("E-SCHED-001")
      .conclusion("Use min-finish-time until hardware traces contradict the simulator."))
    .toSpec();
}

__verb__("buildLifecycleProject", {
  short: "Build a linked question-hypothesis-experiment-evidence-decision graph"
});

function buildReportAndRulesProject() {
  return researchctl.project("PRJ-REPORT-RULES", "Report and rules example")
    .goal("Review codesign readiness", g => g.id("GOAL-001").status("active").priority("P1"))
    .hypothesis("The manifest has enough evidence", h => h.id("H-001").status("open").priority("P1").testedBy("EXP-001"))
    .experiment("Run codesign smoke", e => e.id("EXP-001").status("planned").priority("P1").tests("H-001"))
    .report("Codesign status report", r => r
      .id("RPT-CODESIGN")
      .status("active")
      .description("Summarize hypotheses, experiments, evidence, and codesign metrics.")
      .includes("GOAL-001", "H-001", "EXP-001")
      .block("summary")
      .block("hypotheses", "H-001")
      .block("experiments", "EXP-001")
      .block("codesign-metrics", "EXP-001")
      .block("risks"))
    .reviewRule("Experiment requires reviewed evidence", rr => rr
      .id("RR-EXP-EVIDENCE")
      .type("experiment_has_reviewed_evidence")
      .appliesTo("experiment")
      .targetState("review"))
    .toSpec();
}

__verb__("buildReportAndRulesProject", {
  short: "Build a project with report blocks and a review rule"
});

function validateBrokenProject() {
  const project = researchctl.project("PRJ-BROKEN-GRAPH", "Broken graph")
    .goal("Ask a missing question", g => g.id("GOAL-BROKEN").asks("Q-MISSING"));
  const result = project.validate();
  return {
    ok: issueCount(result) === 0,
    issueCount: issueCount(result),
    firstIssue: issueCount(result) > 0 ? (result.issues || result.Issues)[0] : null
  };
}

__verb__("validateBrokenProject", {
  short: "Show validation output for an intentionally broken research graph"
});

function wrapPlainSpecWithFromSpec() {
  const plain = fixtureProject().toSpec();
  const wrapped = researchctl.fromSpec(plain);
  const result = wrapped.validate();
  return {
    name: wrapped.toSpec().name,
    issueCount: issueCount(result)
  };
}

__verb__("wrapPlainSpecWithFromSpec", {
  short: "Wrap a plain ResearchProject spec with researchctl.fromSpec"
});

function summarizeResearchApiSurface() {
  const spec = buildReportAndRulesProject();
  return {
    goals: spec.goals.length,
    hypotheses: spec.hypotheses.length,
    experiments: spec.experiments.length,
    reports: spec.reports.length,
    reviewRules: spec.reviewRules.length,
    reportBlocks: spec.reports[0].blocks.length
  };
}

__verb__("summarizeResearchApiSurface", {
  short: "Summarize the project-graph API surface exercised by the examples"
});
