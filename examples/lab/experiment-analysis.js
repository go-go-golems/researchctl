module.exports = {
  schemaVersion: "researchctl-analysis-spec/v1",
  id: "echo-plan-summary",
  title: "Echo experiment summary",
  groupBy: ["delayClass"],
  reducers: [
    { name: "runs", kind: "count" },
    { name: "failed", kind: "count-failed" },
    { name: "echoCount", kind: "mean-ci", metric: "echo.count", requiredUnit: "items", confidence: 0.95 },
  ],
  charts: [
    { id: "echo-count", title: "Mean echo count", x: "delayClass", y: "echoCount.mean" },
  ],
  interpretation: "This fixture demonstrates reproducible completeness and elapsed-time publication. It is not a performance claim.",
};
