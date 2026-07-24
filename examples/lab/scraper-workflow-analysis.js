module.exports = {
  schemaVersion: "researchctl-analysis-spec/v1",
  id: "scraper-workflow-summary",
  title: "Scraper Workflow V3 experiment summary",
  groupBy: ["fixtureCase"],
  reducers: [
    { name: "runs", kind: "count" },
    { name: "failedRuns", kind: "count-failed" },
    { name: "retries", kind: "mean-ci", metric: "workflow.retries", requiredUnit: "count", confidence: 0.95 },
    { name: "failedOperations", kind: "sum", metric: "workflow.external_operations.failed", requiredUnit: "count" },
  ],
  charts: [
    { id: "retries", title: "Workflow retries by fixture case", x: "fixtureCase", y: "retries.mean" },
  ],
  interpretation: "This fixture proves deterministic grouping, replicate-aware summaries, failed-operation preservation, SVG generation, and immutable publication.",
};
