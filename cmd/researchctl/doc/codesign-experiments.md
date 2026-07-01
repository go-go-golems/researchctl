---
title: Codesign experiments
slug: codesign-experiments
section: general
---

# Codesign experiments

`researchctl experiment` runs deterministic CPU/GPU offload simulations from `CodesignRun` YAML files.

Typical loop:

```bash
researchctl experiment scaffold-run research/project.yaml EXP-001 --out .
researchctl experiment run experiments/EXP-001/run.yaml --out artifacts --events --run-id run-001
researchctl experiment import-manifest research/project.yaml artifacts/experiments/EXP-001/runs/run-001_cpu-sim/run_manifest.json --dry-run
researchctl render RPT-CODESIGN --project research/project.yaml
```

The simulator writes a copied run spec, a JSON manifest, and optionally the full event stream as JSONL. Manifest import is currently plan-only: it prints the evidence/status patches that should be reviewed before mutating the research graph.

Sweeps use `CodesignSweep` specs:

```bash
researchctl experiment run-sweep sweeps/offload.yaml --out artifacts --events
```

A sweep expands axes such as `workload.count`, `workload.stages.infer.computeUnits`, or `topology.devices.accel0.config.speed` into per-case `CodesignRun` executions. The generated manifests include `parentSweepId`, `sweptValues`, workload type, and device type provenance so aggregate analysis can be traced back to each case.

For interactive go-go-goja workbenches, explicitly expose `require("codesign")`. The module provides `runSpec`, `sweepSpec`, `run`, `runSweep`, `compareMetric`, `reduceValues`, device-family builders such as `nvidiaBlackwell`, workload generators such as `poisson`/`bursty`/`trace`, and JavaScript callback devices/policies/metrics. Project loading remains side-effect-safe and only exposes `require("researchctl")`.
