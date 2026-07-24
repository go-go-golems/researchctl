---
Title: "Author codesign specifications in JavaScript"
Slug: "codesign-js-user-guide"
Short: "Build pure codesign descriptors and execute them through Researchctl custody."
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
SectionType: Tutorial
---

Codesign JavaScript describes simulation intent. It does not execute work inside the authoring VM. This separation guarantees that cases, replicates, attempts, artifacts, and analysis have one owner.

## Author one descriptor

Use `codesign.runSpec`, fluent topology/workload/policy/metric builders, `validate()`, and `toSpec()`. Export the builder from the file; do not call `.run()` or write result files.

```javascript
const codesign = require("codesign");
module.exports = codesign.runSpec("baseline")
  .experiment("EXP-001")
  .backend("cpu-sim")
  .topology(t => t.cpu("cpu0", { speed: 1 }))
  .workload(w => w.fixed({ count: 8 }).stage("infer", {
    computeUnits: 100,
    supportedDevices: ["cpu0"],
  }))
  .policy("first_available")
  .metrics(m => m.latencyP95().requestCount());
```

Execute it with `researchctl experiment run descriptor.js --project project.js`. The command stages source provenance and records the simulation under immutable laboratory custody.

## Author multiple cases

Create canonical specifications as case values in a Researchctl experiment plan. Researchctl assigns replicate indices, ordering, attempts, resume, and run identity. Scripts must not loop over `.run()`.

## Analyze

Use a checked-in `researchctl-analysis-spec/v1` file. Analysis preserves failed runs and missing metrics, verifies units, computes run-sampling statistics, and publishes tables/SVG/Markdown write-once.

## Troubleshooting

| Problem | Cause | Solution |
|---|---|---|
| direct run method missing | Legacy in-VM execution was deleted | Use `experiment run` or `run-plan`. |
| result YAML helper missing | Script-owned evidence bypassed laboratory custody | Use laboratory artifacts and `analysis run`. |

## See Also

- `researchctl help codesign-js-api-reference`
- `researchctl help researchctl-experiment-plans`
- `researchctl help researchctl-experiment-analysis`
