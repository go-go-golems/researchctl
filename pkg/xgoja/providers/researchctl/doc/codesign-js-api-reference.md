---
Title: "Codesign JavaScript descriptor API"
Slug: "codesign-js-api-reference"
Short: "Reference for pure CPU/GPU codesign specification authoring."
Topics:
- researchctl
- codesign
- javascript
Commands:
- experiment run
- experiment run-plan
IsTopLevel: false
IsTemplate: false
ShowPerDefault: true
SectionType: GeneralTopic
---

The `codesign` JavaScript module is a pure descriptor-authoring surface. It creates and validates `CodesignRun` specifications; it does not execute simulations, schedule cases, write result artifacts, compare runs, or own scientific custody.

## Exports

| Export | Purpose |
|---|---|
| `runSpec(name)` | Create a fluent `RunSpecBuilder`. |
| `validateRun(value)` | Return closed validation issues. |
| `toSpec(value)` | Export canonical descriptor data. |
| `configHash(value)` | Compute descriptor configuration identity. |
| `context()` | Read bounded host authoring context. |
| `toYaml(value)`, `loadYaml(path)` | Authoring input helpers. |
| `registerSource(path)` | Include a local authoring source in provenance. |

`run`, builder `.run()`, `writeArtifacts`, `writeYamlArtifact`, `manifest`, `summarize`, `compareMetric`, and `reduceValues` were removed. Researchctl experiment plans own cases/replicates/resume, the laboratory owns execution custody, and `researchctl analysis` owns comparisons and reports.

## Example

```javascript
const codesign = require("codesign");

module.exports = codesign.runSpec("cpu baseline")
  .experiment("EXP-001")
  .backend("cpu-sim")
  .topology(t => t.cpu("cpu0", { speed: 1 }))
  .workload(w => w.fixed({ count: 2 }).stage("infer", {
    computeUnits: 10,
    supportedDevices: ["cpu0"],
  }))
  .policy("first_available")
  .metrics(m => m.requestCount("requests"));
```

Run one descriptor through authoritative custody with `researchctl experiment run`. For matrices and replicates, embed exported specifications in an experiment plan and use `experiment run-plan`. Analyze resulting immutable metrics with `researchctl analysis run`.

## Troubleshooting

| Problem | Cause | Solution |
|---|---|---|
| `Object has no member 'run'` | Script uses the deleted direct lifecycle | Export the descriptor and invoke Researchctl laboratory/plan commands. |
| comparison helper is missing | Cross-run analysis moved to maintained analysis | Write a `researchctl-analysis-spec/v1` script. |

## See Also

- `researchctl help researchctl-experiment-plans`
- `researchctl help researchctl-experiment-analysis`
- `researchctl experiment run --help`
