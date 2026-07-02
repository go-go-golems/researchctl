---
title: Codesign experiments
slug: codesign-experiments
section: general
---

# Codesign experiments

`researchctl experiment run` executes JavaScript codesign experiment programs. Hand-authored `CodesignRun` YAML and `CodesignSweep` YAML are no longer command inputs.

Typical loop:

```bash
researchctl experiment run experiments-js/ch10-pipelining/pipelined-overlap.js \
  --out artifacts \
  --events \
  --project-id researchctl-codesign-study

researchctl experiment import-manifest \
  research/project.yaml \
  artifacts/experiments/EXP-PIPELINED-OVERLAP/runs/run-001_cpu-sim/run_manifest.yaml \
  --dry-run

researchctl render RPT-CODESIGN --project research/project.yaml
```

An experiment program uses `require("codesign")`, builds one or more `RunSpec` values, runs them, writes artifacts, and prints a summary. The Go `RunSpec` structs remain the internal simulator representation, but users do not author them as YAML files.

Generated artifacts are YAML:

```text
experiments/<experimentId>/runs/<runId>_<backend>/run.yaml
experiments/<experimentId>/runs/<runId>_<backend>/run_manifest.yaml
experiments/<experimentId>/runs/<runId>_<backend>/events.yaml      # when --events / events:true
program/program_manifest.yaml
```

Sweeps are ordinary JavaScript loops. Build and run one case per parameter point, collect rows, then use `codesign.compareMetric(...)` or custom JavaScript reductions.

```javascript
const cases = [];
for (const speed of [10, 20, 40]) {
  const run = buildRun({ speed });
  const result = run.run({ runId: `speed-${speed}` });
  cases.push({ caseId: `speed-${speed}`, runId: result.runId, values: { speed }, metrics: result.metrics });
}
const comparison = codesign.compareMetric({ sweepId: "speed-loop", cases }, "latency_p95", {
  baselineCase: "speed-10",
  lowerIsBetter: true,
});
```

Project JavaScript remains side-effect-safe and receives only `require("researchctl")`. Experiment JavaScript is explicit execution and receives `require("codesign")` through `researchctl experiment run <experiment.js>` or other workbench runtimes.
