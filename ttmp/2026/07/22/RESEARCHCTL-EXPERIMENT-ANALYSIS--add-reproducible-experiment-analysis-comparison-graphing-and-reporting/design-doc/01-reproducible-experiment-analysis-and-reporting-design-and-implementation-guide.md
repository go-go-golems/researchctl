---
Title: Reproducible experiment analysis and reporting design and implementation guide
Ticket: RESEARCHCTL-EXPERIMENT-ANALYSIS
Status: active
Topics:
    - researchctl
    - experiments
    - evaluation
    - javascript-bindings
    - implementation-guide
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://internal/labsqlite/query.go
      Note: Current laboratory query views
    - Path: repo://pkg/lab/types.go
      Note: Source run metric trace and artifact records
    - Path: repo://pkg/research/render/render.go
      Note: Existing report rendering package entry point
ExternalSources: []
Summary: Design for querying laboratory runs and producing versioned JS-derived tables, comparisons, charts, and Markdown reports.
LastUpdated: 2026-07-22T23:15:00-04:00
WhatFor: Replace ticket-local analysis scripts with a maintained, domain-neutral, provenance-preserving analysis pipeline.
WhenToUse: Use when adding experiment statistics, comparison logic, figures, or publication features.
---


# Reproducible experiment analysis and reporting design and implementation guide

## Program context

This ticket belongs to **EXPERIMENT-PLATFORM-CONVERGENCE** with `RESEARCHCTL-EXPERIMENT-PLANS`, `SCRAPER-WORKFLOW-V3-PRODUCT-CUTOVER`, `EXPERIMENT-PLATFORM-SCRAPER-RUNNER`, `SCRAPER-WORKFLOW-OBSERVATIONS`, `RAG-V2-WORKFLOW-LOWERING`, `RAG-GEPPETTO-WORKFLOW-OPERATIONS`, `RAG-V2-EXECUTION-CUTOVER`, and `TTC-SCRIPTED-EXPERIMENT-ACCEPTANCE`. Read the umbrella first. This ticket consumes the records produced by the plan and runner tickets; it does not redefine execution telemetry.

## Executive summary

Researchctl already stores structured metrics, traces, artifacts, factors, replicate indices, and selected attempts. It can render research-graph reports, but it lacks a generic experiment-analysis runtime. The TTC audit demonstrated the consequence: a ticket-local Python script had to reconstruct retries, timing boundaries, throughput, distributions, and charts.

This ticket adds a read-only JS analysis environment, a stable tabular query model, maintained statistical reducers, declarative chart specifications, and deterministic Markdown publication. Every output is linked to the exact run selection, analysis source digest, and tool version.

## Input model

The analysis runtime reads an immutable snapshot, not live mutable rows:

```go
type AnalysisDataset struct {
    SchemaVersion string
    ProjectID     string
    ExperimentID  string
    PlanDigest    string
    Runs          []AnalysisRun
}

type AnalysisRun struct {
    RunID, SpecificationID, CaseID string
    ReplicateIndex                 int64
    Factors                        map[string]JSONValue
    Status                         string
    SelectedAttempt                AnalysisAttempt
}

type AnalysisAttempt struct {
    Metrics   []MetricRecord
    Traces    []TraceRecord
    Artifacts []RunArtifact
}
```

Failed runs remain in the dataset. Missing measurements are represented as missing, never as zero. Reservation ceilings are not provider usage.

## JS API sketch

```javascript
const analysis = require("research.analysis");
const stats = require("research.stats");
const charts = require("research.charts");

module.exports = analysis.define("batching-report", ({ runs, report }) => {
  const completed = runs.where({ status: "succeeded" });
  const grouped = completed.groupBy(["factors.batch", "factors.concurrency"]);

  const summary = grouped.summarize({
    elapsed: stats.meanCI("workflow.elapsed"),
    retryRate: stats.ratio("workflow.retry_count", "workflow.run_count"),
    quality: stats.meanCI("rag.mrr"),
  });

  report.table("Results", summary);
  report.chart("Elapsed time", charts.factorResponse(summary, {
    x: "batch", series: "concurrency", y: "elapsed.mean",
    interval: ["elapsed.low", "elapsed.high"],
  }));
  report.markdown("interpretation.md");
});
```

Scripts may transform approved values and register outputs. They cannot spawn commands, access provider credentials, or mutate the laboratory.

## Analysis lifecycle

```text
laboratory query
   -> canonical analysis dataset + digest
   -> versioned JS source + helper-source digests
   -> deterministic reducers
   -> derived tables (JSON/CSV)
   -> chart specifications
   -> SVG/PNG renderer
   -> Markdown report
   -> verified analysis artifact tree
```

The primary chart representation should be a declarative JSON spec plus SVG. PNG is a publication derivative. This keeps the chart inspectable and avoids embedding plotting logic in every experiment.

## Required statistical primitives

Initial maintained reducers:

- count, count-missing, count-failed;
- sum, mean, median, min, max;
- quantiles;
- sample standard deviation;
- confidence interval with explicit method;
- ratio with numerator and denominator labels;
- difference and percent change;
- speedup against named baseline;
- grouped replicate completeness;
- retry incidence;
- Pareto frontier for quality/cost/latency.

Do not imply confidence from within-run operation variance. Replicates are the experimental sampling unit unless an analysis explicitly declares another unit.

## Standard report sections

```text
1. Experiment identity and hypothesis
2. Inputs, factors, ordering, and replicate coverage
3. Run/attempt completeness and failures
4. Primary outcomes
5. Quality/performance trade-offs
6. Retry and resource diagnostics
7. Limitations and missing measurements
8. Reproduction commands and provenance
```

## Decisions

### Decision: raw records remain authoritative

- **Context:** Derived tables can contain bugs or become stale.
- **Decision:** Analysis outputs are reproducible views over immutable laboratory records.
- **Consequences:** Every output stores dataset and source digests; rerunning never mutates raw records.
- **Status:** accepted.

### Decision: declarative chart specs

- **Options considered:** expose Matplotlib; embed browser callbacks; provide a small chart IR.
- **Decision:** Use a constrained chart IR rendered by a maintained host.
- **Rationale:** Cross-platform determinism, testable semantics, and safer JS.
- **Status:** proposed.

### Decision: no silent statistical coercion

- **Decision:** Missing, conservative, unavailable, and zero are distinct. Reducers reject incompatible units and mixed boundaries.
- **Status:** accepted.

## Implementation phases

1. Add read-only run/factor/metric queries to a canonical dataset builder.
2. Add unit-aware column access and missing-value semantics.
3. Implement deterministic group/reduce primitives in Go with JS bindings.
4. Add analysis source registration and digest provenance.
5. Add table artifact output.
6. Add chart IR, SVG renderer, and visual golden tests.
7. Add report builder integrated with existing Researchctl research reports.
8. Add analysis listing, regeneration, and comparison commands.

CLI target:

```text
researchctl analysis validate analysis.js
researchctl analysis run analysis.js --experiment EXP-001
researchctl analysis show <analysis-run-id>
researchctl analysis render <analysis-run-id> --format markdown
```

## Testing strategy

- Golden datasets with succeeded, failed, retried, and missing-metric runs.
- Unit mismatch rejection.
- Replicate completeness checks.
- Baseline ambiguity rejection.
- Stable output under shuffled database row order.
- Source digest changes when helper code changes.
- SVG semantic and screenshot tests.
- Report regeneration from a copied immutable export.
- TTC regression fixture: failed provider calls must affect inclusive elapsed summaries.

## Intern guidance

Begin with a hand-constructed `AnalysisDataset` and table output; do not start with charts. Keep query construction outside the JS VM so scripts cannot issue arbitrary SQL. Avoid a general DataFrame implementation. The domain-neutral core needs a small typed table with JSON values, metric units, grouping keys, and deterministic sorting.

## Completion criteria

A user can select one experiment, run a checked-in JS analysis, regenerate identical tables and figures, distinguish failures and missing measurements, calculate replicate-aware comparisons, and render a report without custom Python.

## Technology primer: observation, sample, estimate, and claim

An observation is a value recorded for one run or attempt. A sample is the collection of comparable observations used in an analysis. An estimate summarizes that sample. A claim interprets the estimate in relation to a hypothesis. Keeping these stages separate prevents a report from turning one successful number into a general conclusion.

For example, `workflow.elapsed=34.389s` is an observation. Three elapsed values from the same case are a sample. Their mean and confidence interval are estimates. “Batch eight is faster under this provider and workload” is a claim whose strength depends on ordering, replicate count, missingness, and quality results.

Researchctl should preserve all four stages:

```text
immutable run observations
        |
explicit run selection
        |
versioned statistical reduction
        |
derived tables and chart specifications
        |
report interpretation linked to hypotheses
```

### Why within-run operations are not replicates

A run may make ten provider calls. Their latency distribution describes operations inside that run. It does not provide ten independent measurements of the configuration's total performance. Provider calls share run order, configuration, cache state, and environment. The analysis API should therefore require an explicit sampling unit for uncertainty calculations and default to runs.

## Guided source tour

`pkg/lab/types.go` defines `MetricRecord` with JSON value, numeric/text projections, unit, scope, metadata, and supersession. Numeric projection exists for indexing and simple queries, but the full JSON value remains authoritative. Structured distributions or intervals must not be flattened into a misleading scalar.

`internal/labsqlite/query.go` shows current read models for runs. The new dataset builder should use dedicated queries with deterministic ordering rather than exposing arbitrary SQL to JavaScript. `pkg/research/render/` shows how Researchctl currently turns research graph entities into Markdown. Analysis output should become an input to that renderer, not a separate report universe.

## The shape of a typed analysis table

A general DataFrame is not required. The system needs a constrained table with stable column identities:

```go
type Column struct {
    Name      string
    Kind      ValueKind // string, integer, number, boolean, json
    Unit      string
    Nullable  bool
    Provenance ColumnProvenance
}

type Table struct {
    SchemaVersion string
    Columns       []Column
    Rows          [][]Value
    SortKeys      []string
}
```

A metric column includes its unit and boundary metadata. Joining `workflow.elapsed` values with different boundary versions should fail unless the script explicitly transforms them. Factor columns retain typed JSON values rather than stringifying everything.

## Worked analysis with missing and failed runs

Assume four cases, each requesting three replicates. One case has a failed run, and another lacks token usage.

```text
case A: elapsed [40, 42, 41], usage [1000, 1010, 990]
case B: elapsed [35, failed, 36], usage [900, missing, 905]
```

A careless reducer drops failed rows and reports B's mean as 35.5 seconds. A correct summary also reports requested, succeeded, failed, and measurement coverage:

```json
{
  "case":"B",
  "runsRequested":3,
  "runsSucceeded":2,
  "runsFailed":1,
  "elapsed":{"n":2,"mean":35.5,"unit":"seconds"},
  "tokenUsage":{"n":2,"coverage":0.6667},
  "eligibleForPrimaryComparison":false
}
```

Eligibility is an analysis policy, not a hidden database filter. The report should explain whether partial cases are descriptive only or included in inferential comparison.

## Statistical API behavior

`meanCI` must require at least two observations and should identify its method, confidence level, and sampling unit. With three replicates, a Student-t interval is more appropriate than a normal approximation, but it will be wide. Bootstrap methods require a recorded seed. Median and quantile summaries should avoid fabricated precision with tiny samples.

```javascript
stats.meanCI("workflow.elapsed", {
  confidence: 0.95,
  method: "student-t",
  sampleUnit: "run",
});
```

A speedup API should retain both baseline and candidate estimates:

```javascript
stats.speedup({
  baseline: { batch: 1, concurrency: 1 },
  metric: "workflow.elapsed",
  direction: "lower-is-better",
});
```

If more than one baseline group matches, validation fails. If units differ, reduction fails. If the baseline is missing, no speedup is emitted.

## Chart semantics

A chart specification is part of the scientific result. It records which field is on each axis, scale type, aggregation, interval, and visual grouping. The renderer must not infer these choices from column names.

```json
{
  "mark":"point-line",
  "x":{"field":"batch","type":"ordinal"},
  "y":{"field":"elapsed.mean","unit":"seconds","scale":{"zero":true}},
  "series":{"field":"concurrency"},
  "interval":{"low":"elapsed.low","high":"elapsed.high"},
  "caption":"Mean run elapsed; bars are 95% Student-t intervals over replicates."
}
```

Truncated axes are allowed only when the spec and caption make the domain explicit. Figures should render in SVG for inspection and PNG/PDF for publication. Visual tests should inspect labels, clipping, legend order, and document-size readability.

## Analysis provenance model

```go
type AnalysisRun struct {
    ID              string
    DatasetDigest   string
    SourceDigest    string
    HelperDigests   []string
    RuntimeVersion  string
    Parameters      json.RawMessage
    Outputs         []lab.ArtifactRef
    CreatedAt       string
}
```

The dataset digest covers the selected immutable run exports in deterministic order. Changing an interpretation Markdown file should change report provenance but need not invalidate numeric tables if source dependencies are tracked separately.

## First-week implementation route

1. Build a canonical dataset from an in-memory fixture containing success, failure, retry, and missing metrics.
2. Add a table printer that shows factor and replicate coverage. Do not implement charts yet.
3. Add unit-aware count, sum, mean, and ratio reducers with deterministic ordering.
4. Expose those reducers through a read-only JS runtime.
5. Persist source and dataset digests with table artifacts.
6. Only then add one point-line chart and Markdown report block.

## Validation commands and fixtures

```bash
cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl
GOWORK=off go test ./pkg/lab/... ./internal/labsqlite/... -count=1
GOWORK=off go test ./pkg/research/render/... -count=1
```

Add a fixture export under `testdata/analysis/` rather than depending on a developer database. A clean test should copy the fixture to a temporary artifact root, run the analysis twice, and compare canonical output digests.

## Common mistakes

- Dropping failed runs before reporting completeness creates survivorship bias.
- Treating absent usage as zero understates cost.
- Computing confidence intervals over provider calls overstates sample size.
- Sorting factors lexicographically makes numeric values appear in the wrong order.
- Rendering a chart without preserving its specification makes visual claims irreproducible.
- Letting JS issue raw SQL breaks schema encapsulation and security.
- Hand-editing generated tables separates the report from evidence.

## Intern onboarding checklist

The intern should be able to explain the difference between observation, sample, estimate, and claim; identify the selected attempt for a run; construct a complete/missingness table; reproduce one reducer by hand; identify the sampling unit; and regenerate one SVG and Markdown report from a fixture export.

## References

- Umbrella: `EXPERIMENT-PLATFORM-CONVERGENCE`.
- `pkg/lab/types.go`: metric, trace, artifact, and run records.
- `internal/labsqlite/query.go`: current run views.
- `pkg/research/render/`: existing report rendering.
- Depends on `RESEARCHCTL-EXPERIMENT-PLANS`, `EXPERIMENT-PLATFORM-SCRAPER-RUNNER`, and `SCRAPER-WORKFLOW-OBSERVATIONS`.
- Final consumer: `TTC-SCRIPTED-EXPERIMENT-ACCEPTANCE`.
