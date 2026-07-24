---
Title: "Analyze and publish reproducible experiments"
Slug: "researchctl-experiment-analysis"
Short: "Build immutable datasets and regenerate tables, SVG charts, and Markdown reports from checked-in JavaScript analysis specifications."
Topics:
- researchctl
- experiments
- analysis
- javascript
Commands:
- analysis validate
- analysis run
- analysis show
- analysis render
Flags:
- project
- database
- experiment
- output-root
IsTopLevel: true
IsTemplate: false
ShowPerDefault: true
SectionType: Tutorial
---

Experiment analysis turns selected immutable laboratory attempts into derived evidence without arbitrary SQL or ticket-local plotting scripts. The JavaScript file exports a closed declarative specification; Go owns dataset selection, unit checks, missingness, statistical reduction, canonical ordering, chart rendering, and write-once publication.

## Write an analysis

```javascript
module.exports = {
  schemaVersion: "researchctl-analysis-spec/v1",
  id: "ttc-summary",
  title: "TTC preparation summary",
  groupBy: ["chunksPerRequest", "concurrency"],
  reducers: [
    { name: "elapsed", kind: "mean-ci", metric: "workflow.elapsed",
      requiredUnit: "seconds", confidence: 0.95 },
    { name: "retries", kind: "sum", metric: "workflow.retry_count" },
    { name: "mrr", kind: "mean-ci", metric: "rag.mrr" },
    { name: "failed", kind: "count-failed" },
  ],
  charts: [
    { id: "elapsed", title: "Elapsed by batch", x: "chunksPerRequest",
      y: "elapsed.mean", series: "concurrency" },
  ],
};
```

The runtime disables `require`, `process`, wall-clock access, and randomness. Unknown fields and reducers fail closed. Repeated query-scoped metrics require an exact `scope` or `scopePrefix` plus an explicit `withinRun` reduction (`mean`, `sum`, `min`, or `max`) before cross-run statistics. Confidence intervals use runs—not queries or provider operations—as the sampling unit.

## Validate and run

```bash
researchctl analysis validate analysis.js
researchctl analysis run analysis.js \
  --project project.js \
  --experiment EXP-TTC-PREPARATION \
  --output-root analysis
```

The command selects only terminal runs linked to the exact project and experiment. Failed runs remain in completeness counts. Missing metrics remain missing. Mixed units, ambiguous metrics, absent baselines, oversized values, and conflicting write-once artifacts fail.

Publication creates a digest-named directory containing `dataset.json`, `table.json`, `table.csv`, chart SVG files, `report.md`, and `result.json`. Only metric names explicitly referenced by the analysis are admitted to the published dataset.

## Inspect and render

Use the `analysisId` and `artifactId` returned by `analysis run`:

```bash
researchctl analysis show ttc-summary ARTIFACT_ID --output-root analysis
researchctl analysis render ttc-summary ARTIFACT_ID --output-root analysis
```

Rerunning the same source against the same laboratory snapshot is byte-identical. Changed records or source produce a different identity rather than overwriting prior evidence.

## Troubleshooting

| Problem | Cause | Solution |
|---|---|---|
| `metric ... mixes units` | Selected runs record incompatible boundaries | Correct the producer or split the analysis explicitly. |
| `baseline is ambiguous` | More than one group matches a comparison baseline | Specify every factor needed to identify one group. |
| `experiment ... has no terminal runs` | Wrong identity or unfinished execution | Inspect `experiment plan-status` and use the exact experiment ID. |
| artifact conflict | Existing write-once path has different bytes | Preserve it and run from the correct immutable inputs. |

## See Also

- `researchctl help researchctl-experiment-plans`
- `researchctl help scraper-workflow-runner`
- `researchctl lab export-run --help`
