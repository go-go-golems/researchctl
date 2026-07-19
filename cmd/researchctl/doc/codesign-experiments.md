---
title: Codesign experiments
slug: codesign-experiments
section: general
---

# Codesign experiments

`researchctl experiment run` executes one JavaScript-authored codesign specification through the project-local immutable laboratory. Hand-authored `CodesignRun` YAML and legacy manifest output are not the native execution contract.

```bash
researchctl lab init --project examples/projects/minimal.js
researchctl experiment run examples/lab/codesign-reference.js \
  --project examples/projects/minimal.js \
  --max-attempts 2 \
  --timeout 30s
researchctl lab runs list --project examples/projects/minimal.js
```

The program exports one builder; it does not execute or write files:

```javascript
const codesign = require("codesign");
module.exports = codesign.runSpec("Offload reference")
  .experiment("EXP-001")
  .backend("cpu-sim")
  .topology(t => t.cpu("cpu0", { speed: 1 }))
  .workload(w => w.fixed({ count: 10, interarrivalNs: 0 })
    .stage("infer", { computeUnits: 100, supportedDevices: ["cpu0"] }))
  .policy("first_available")
  .metrics(m => m.latencyP95().tasksByDevice());
```

The core assigns `run_*` and `attempt_*` ULIDs, allocates ledger event sequences, retains producer sequences separately, records canonical scalar/object metrics, writes outputs under `.researchctl/artifacts/runs/<run>/<attempt>/`, verifies digest and size, and writes terminal attempt/run summaries once. A failed attempt can retry under the same scientific run without mutation.

Direct `run.run()`, comparison loops, callback devices, and legacy artifact helpers remain available in explicitly selected REPL/jsverbs/workbench runtimes for exploratory calculations. They are not used by the authoritative CLI laboratory path. Project JavaScript remains narrower and receives only `require("researchctl")`.
