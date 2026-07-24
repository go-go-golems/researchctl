---
Title: "Run reproducible experiment plans"
Slug: "researchctl-experiment-plans"
Short: "Author multi-case plans in JavaScript and execute their replicates through the immutable laboratory."
Topics:
- researchctl
- experiments
- laboratory
- javascript
Commands:
- experiment validate-plan
- experiment explain-plan
- experiment run-plan
- experiment plan-status
- experiment rerun
Flags:
- project
- database
- runner-command
- runner-name
- runner-version
- max-attempts
- timeout
- reason
IsTopLevel: true
IsTemplate: false
ShowPerDefault: true
SectionType: Tutorial
---

Experiment plans move case expansion, replicate assignment, deterministic ordering, bounded scheduling, and resume into Researchctl. Domain code still compiles each case into a canonical laboratory specification; Researchctl treats its domain configuration and factors as opaque JSON and owns the execution lifecycle.

## What you will build

The repository includes `examples/lab/experiment-plan.js`, a two-case plan with three replicates per case. Running it creates six scientific runs. A retry creates another attempt beneath the same run, while rerunning the completed plan resumes all six terminal runs without creating duplicates.

```text
Plan echo-matrix
  short / replicate 1..3
  long  / replicate 1..3
        |
        v
six laboratory runs -> one or more attempts per run
```

## Prerequisites

A plan requires an initialized laboratory, a project containing the plan's `experimentId`, and an external runner implementing `researchctl-runner-stdio/v1`. The bundled echo runner is suitable for conformance and smoke testing.

```bash
go build -o /tmp/researchctl ./cmd/researchctl
go build -o /tmp/researchctl-echo ./examples/process-runner-echo
cp examples/lab/experiment-plan-project.js /tmp/experiment-plan-project.js
cp examples/lab/experiment-plan.js /tmp/experiment-plan.js
/tmp/researchctl lab init --project /tmp/experiment-plan-project.js
```

## Author a plan

JavaScript authoring is pure: loading a plan cannot open SQLite, spawn workers, or access Node's `process` global. Each case supplies a canonical `SpecificationRecord`, factors matching the specification identity, and a positive replicate count.

```javascript
const research = require("researchctl");

module.exports = research.experimentPlan("latency-shape", plan => plan
  .experiment("EXP-LATENCY")
  .case("short", value => value
    .specification(shortSpecification)
    .factors({ delayMs: 10 })
    .replicates(3))
  .case("long", value => value
    .specification(longSpecification)
    .factors({ delayMs: 50 })
    .replicates(3))
  .ordering({ strategy: "randomized", seed: 42 })
  .execution({ maxConcurrent: 2, failFast: false })
);
```

`declared` ordering runs each case's replicates together. `blocked` ordering advances one replicate across cases before beginning the next block. `randomized` uses a required explicit seed, making the exact order reproducible.

## Validate and explain before execution

Validation rejects unknown fields, duplicate case IDs or canonical specifications, invalid identities, factor mismatches, non-positive replicates, missing randomized seeds, and invalid concurrency. Explanation shows the canonical digest and exact desired-run order without touching the laboratory.

```bash
researchctl experiment validate-plan /tmp/experiment-plan.js --output json
researchctl experiment explain-plan /tmp/experiment-plan.js --output json
```

The plan digest identifies normalized plan bytes. Specification identity excludes display names, while each specification's canonical factors participate in its identity.

## Execute and resume

`run-plan` persists the canonical plan artifact beneath the laboratory artifact root and schedules missing `(specificationId, replicateIndex)` pairs. It refuses to guess when an active run exists. Terminal succeeded, failed, cancelled, and abandoned runs are resumed rather than duplicated.

```bash
researchctl experiment run-plan /tmp/experiment-plan.js \
  --project /tmp/experiment-plan-project.js \
  --runner-command /tmp/researchctl-echo \
  --runner-name researchctl-echo \
  --runner-version researchctl-echo/v1 \
  --max-attempts 2 \
  --output json
```

Run the same command again. The result reports `executed: 0` and `resumed: 6`. Researchctl derives that result from immutable laboratory identities, not output filenames or a mutable checkpoint.

## Inspect plan status

Status compares the desired schedule with laboratory state and reports pending, active, terminal, and conflicting entries. It uses a read-only laboratory connection, so inspection cannot create runs.

```bash
researchctl experiment plan-status /tmp/experiment-plan.js \
  --project /tmp/experiment-plan-project.js \
  --output json
```

## Create an explicit child rerun

A terminal run remains immutable. When an operator intentionally repeats it, `rerun` creates a child run with the original specification, links it through `parentRunId`, and records the required reason in the attempt environment.

```bash
researchctl experiment rerun RUN_ID \
  --reason REVIEW-REPEAT \
  --project /tmp/experiment-plan-project.js \
  --runner-command /tmp/researchctl-echo \
  --runner-name researchctl-echo \
  --runner-version researchctl-echo/v1
```

The child receives the next replicate index for that specification. It does not mutate or add an attempt to the closed parent.

## Failure and recovery semantics

`--max-attempts` controls operational retries inside one scientific run. `replicates()` controls independent scientific samples. Fail-fast stops admitting new work after an execution error, but already admitted concurrent runs finish or observe cancellation.

An active run found during resume requires explicit recovery because process death may have left an attempt whose ownership is unclear. Researchctl reports the run ID instead of silently creating another replicate.

## Troubleshooting

| Problem | Cause | Solution |
|---|---|---|
| `EXPERIMENT_PLAN_FACTOR_MISMATCH` | Case factors differ from canonical specification factors | Use the JS `.factors()` builder after `.specification()`, or make raw DTO values identical |
| randomized ordering requires a seed | Reproducible order cannot be derived | Add `seed` to `.ordering()` |
| active run requires explicit recovery | A prior host stopped before terminal custody | Inspect the run with `lab runs show/follow`; resolve it before resuming |
| runner does not support the domain | Runner handshake omitted a case domain/version | Use the correct worker or update its advertised capabilities |
| second invocation creates work | The plan's canonical specification or factors changed | Compare `explain-plan` digests and schedule entries |

## See also

- `researchctl help research-cycle-cli` — complete project and laboratory lifecycle.
- `researchctl help researchctl-js-api-reference` — project graph JavaScript APIs.
- `examples/lab/experiment-plan.js` — runnable six-run plan.
- `examples/process-runner-echo/main.go` — protocol-conformance worker.
