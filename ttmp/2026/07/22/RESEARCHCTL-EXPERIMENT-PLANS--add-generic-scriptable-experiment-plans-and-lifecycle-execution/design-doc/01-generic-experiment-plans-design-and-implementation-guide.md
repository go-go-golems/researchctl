---
Title: Generic experiment plans design and implementation guide
Ticket: RESEARCHCTL-EXPERIMENT-PLANS
Status: active
Topics:
    - researchctl
    - experiments
    - javascript-bindings
    - implementation-guide
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://cmd/researchctl/cmds/external_experiment.go
      Note: Current single-spec command to generalize
    - Path: repo://internal/labsqlite/execution.go
      Note: Immutable run creation and replicate assignment
    - Path: repo://pkg/lab/runtime.go
      Note: Runner and execution options
    - Path: repo://pkg/lab/types.go
      Note: Specifications factors runs and replicate records
ExternalSources: []
Summary: Intern-oriented design for making Researchctl own cases, factors, replicates, ordering, concurrency, resume, and execution selection.
LastUpdated: 2026-07-22T23:15:00-04:00
WhatFor: Implement the generic experiment-plan layer above the existing immutable laboratory.
WhenToUse: Use before changing Researchctl experiment execution or adding a domain-owned matrix loop.
---


# Generic experiment plans design and implementation guide

## Program context

This ticket is child 2 of **EXPERIMENT-PLATFORM-CONVERGENCE**. The complete sibling set is: `SCRAPER-WORKFLOW-V3-PRODUCT-CUTOVER`, `EXPERIMENT-PLATFORM-SCRAPER-RUNNER`, `SCRAPER-WORKFLOW-OBSERVATIONS`, `RAG-V2-WORKFLOW-LOWERING`, `RAG-GEPPETTO-WORKFLOW-OPERATIONS`, `RESEARCHCTL-EXPERIMENT-ANALYSIS`, `RAG-V2-EXECUTION-CUTOVER`, and `TTC-SCRIPTED-EXPERIMENT-ACCEPTANCE`. Read the umbrella design first; each sibling has its own detailed guide under its repository's `ttmp/2026/07/22/` directory.

## Executive summary

Researchctl already has a domain-neutral laboratory with immutable specifications, runs, attempts, events, metrics, traces, and verified artifacts. It does not yet own a generic multi-case experiment plan. Domain commands therefore expand matrices and loop over replicates themselves. This ticket adds the missing control-plane layer without changing the laboratory's integrity model.

The first implementation must use an echo/sleep worker. RAG concepts are prohibited from the core contract. The API accepts already-compiled `lab.SpecificationRecord` values and treats domain configuration as opaque JSON.

## Existing system orientation

Start in these files:

- `pkg/lab/types.go`: `ExecutionIdentity`, `SpecificationRecord`, `RunRecord`, and observations.
- `pkg/lab/runtime.go`: `Runner`, `ObservationSink`, `RunOptions`, and `ExecuteOptions`.
- `internal/labsqlite/execution.go`: specification persistence, automatic replicate numbering, attempts, and exports.
- `cmd/researchctl/cmds/external_experiment.go`: current single-spec execution command.
- `pkg/gojamodules/researchctl/`: current pure JS research-project builder.
- `pkg/xgoja/providers/researchctl/`: generated-runtime provider registration.

The laboratory is the durable mechanism. An experiment plan is a declarative request to create laboratory runs; it must not become a second persistence system.

## Proposed contract

```go
type ExperimentPlan struct {
    SchemaVersion string             `json:"schemaVersion"`
    ID            string             `json:"id"`
    ExperimentID  string             `json:"experimentId"`
    Cases         []ExperimentCase   `json:"cases"`
    Ordering      OrderingPolicy     `json:"ordering"`
    Execution     ExecutionPolicy    `json:"execution"`
}

type ExperimentCase struct {
    ID            string                  `json:"id"`
    Specification lab.SpecificationRecord `json:"specification"`
    Factors       json.RawMessage         `json:"factors"`
    Replicates    int                     `json:"replicates"`
}

type OrderingPolicy struct {
    Strategy string `json:"strategy"` // declared, randomized, blocked
    Seed     int64  `json:"seed,omitempty"`
}

type ExecutionPolicy struct {
    MaxConcurrent int  `json:"maxConcurrent"`
    FailFast      bool `json:"failFast"`
}
```

Factor values participate in case identity. Display names, ordering, and concurrency do not. Canonical identity must be computed from canonical JSON rather than JS object order.

## JavaScript API sketch

```javascript
const research = require("researchctl");
const fixtures = require("experiment.fixtures");

module.exports = research.experimentPlan("latency-shape", plan =>
  plan
    .experiment("EXP-LATENCY")
    .case("short", c => c
      .specification(fixtures.sleep({ milliseconds: 10 }))
      .factors({ delayMs: 10 })
      .replicates(3))
    .case("long", c => c
      .specification(fixtures.sleep({ milliseconds: 50 }))
      .factors({ delayMs: 50 })
      .replicates(3))
    .ordering({ strategy: "randomized", seed: 42 })
    .execution({ maxConcurrent: 2, failFast: false })
);
```

The JS runtime is pure authoring. It may import descriptor modules, but it may not spawn workers, open laboratory databases, or create runs. The command host loads, validates, canonicalizes, then executes the exported plan.

## Scheduling algorithm

```pseudo
load and validate plan
persist plan artifact and digest

work = []
for case in plan.cases:
    for replicate in 1..case.replicates:
        if terminalRunExists(case.specification.id, replicate):
            mark resumed/skipped
        else:
            work.append(case, replicate)

work = order(work, plan.ordering.strategy, plan.ordering.seed)
run bounded workers with plan.execution.maxConcurrent
for item in work:
    laboratory.execute(
        specification=item.case.specification,
        runOptions={replicateIndex: item.replicate},
    )
record plan summary as a derived view, not mutable authority
```

Resume is identity based. It must not infer completion from output filenames. A failed terminal run remains a run; operator policy determines whether rerun creates a child run or requires explicit selection.

## CLI surface

```text
researchctl experiment validate-plan experiment.js
researchctl experiment explain-plan experiment.js
researchctl experiment run-plan experiment.js --project project.js
researchctl experiment plan-status <plan-id> --project project.js
researchctl experiment rerun <run-id> --reason CODE
```

`run-plan` replaces domain-owned loops. Existing `execute-spec` remains an internal/operator primitive until all callers migrate, then may be hidden.

## Decision: plans reference canonical specifications

- **Context:** Researchctl must remain domain neutral.
- **Options considered:** Researchctl expands domain DSLs; plans embed runner commands; plans contain canonical domain specifications.
- **Decision:** Each case contains or references a `lab.SpecificationRecord`.
- **Rationale:** The laboratory already validates generic identity and lets domain workers advertise supported domains.
- **Consequences:** Domain packages compile intent before plan execution. Researchctl can schedule biology, RAG, or simulation cases identically.
- **Status:** accepted.

## Decision: attempts and replicates remain distinct

- **Decision:** Replicate index belongs to the case schedule; attempt index belongs to laboratory retry policy.
- **Consequence:** Three replicates with two attempts each still produce three scientific samples, not six.
- **Status:** accepted.

## Implementation phases

1. Add data-only plan contracts, strict decoders, canonical JSON, and digest tests.
2. Add Go-backed JS builders and generated TypeScript declarations.
3. Add explain output showing cases, factors, replicates, and execution count.
4. Add deterministic ordering and seeded randomization.
5. Add bounded scheduler over `Laboratory.Execute`.
6. Add resume and explicit rerun semantics.
7. Add plan query/status views.
8. Delete domain-specific generic loops after their child cutovers.

## Testing strategy

- Golden canonical plan fixtures.
- Unknown-field and duplicate-case rejection.
- Object-order-independent identity.
- Seeded ordering reproducibility.
- Automatic and explicit replicate index tests.
- Attempt-versus-replicate regression test.
- Crash after N completed runs, followed by exact resume.
- Bounded concurrency test with a blocking fake runner.
- One failed case with `failFast` true and false.
- JS runtime purity test proving file/process APIs are unavailable.

## Intern implementation advice

Do not begin in RAG. First make six echo/sleep runs appear in `lab runs list` with correct factors and replicate indices. Do not add an experiment-plan database table until query requirements prove it necessary; the plan itself can be a verified canonical artifact linked to laboratory runs. Keep scheduling code outside `internal/labsqlite`: the database enforces custody, while an application service decides what to launch.

## Completion criteria

A plan with two cases and three replicates executes six runs, resumes without duplicates, randomizes reproducibly, preserves retry attempts, and can be inspected without opening SQLite directly. No domain-specific type appears in the plan package.

## Technology primer: how Researchctl represents experimental work

Before implementing plans, separate four concepts that are easy to collapse into one structure. A specification says *what execution is requested*. A run says *one scientific repetition of that specification*. An attempt says *one operational effort to complete that run*. An experiment plan says *which specifications and repetitions should be created, and in what order*. These values have different identities because they answer different questions.

Suppose a latency study has two configurations and three replicates. The plan contains two cases. The laboratory creates six runs. If the worker crashes once during each run, there may be twelve attempts, but there are still only six samples. Statistical analysis groups the six runs by factors; operational diagnosis inspects the twelve attempts.

```text
ExperimentPlan: latency-shape
  Case A: delay=10 ms, replicates=3
    Run A/1
      Attempt 1 failed
      Attempt 2 succeeded
    Run A/2
    Run A/3
  Case B: delay=50 ms, replicates=3
    Run B/1
    Run B/2
    Run B/3
```

`lab.ExecutionIdentity` already carries the domain, input artifacts, opaque domain configuration, requested measures, and factors. `labsqlite.Laboratory.PersistSpecification` turns that canonical identity into a stable specification. `CreateRun` assigns a replicate index and links the run to a project experiment. `Execute` adds retry policy around attempts. The plan layer should call those operations; it should not reproduce them.

### Why canonicalization matters

A JavaScript object does not have enough semantics to be an experiment identity by itself. Two scripts may construct equivalent factor objects in different insertion orders. A display label may change while the execution remains identical. A default omitted from one script may be written explicitly in another. Researchctl must normalize these differences before hashing.

The implementation should therefore follow this sequence:

```pseudo
builder value
  -> plain plan DTO
  -> strict structural validation
  -> semantic normalization
  -> canonical JSON
  -> SHA-256 digest
  -> persisted plan artifact
```

Validation asks whether the value is allowed. Normalization chooses one representation among equivalent values. Canonical JSON produces stable bytes. The digest identifies those bytes. Keeping these steps separate makes failures understandable.

## Guided source tour

### `pkg/lab/types.go`

Begin with `ExecutionIdentity`. Notice that `DomainConfig`, `Factors`, and measure configuration are `json.RawMessage`. This is intentional: Researchctl validates their JSON shape and custody but does not interpret domain semantics. An intern should resist replacing these fields with RAG or codesign structs.

Next inspect `SpecificationRecord`. Its `CanonicalIdentity` is the reproducibility boundary; `DisplayName`, labels, and provenance improve discovery but should not alter execution identity unless the identity scheme explicitly says so.

Finally compare `RunRecord` and `AttemptRecord`. The former has `ReplicateIndex`; the latter has `Index` and a runner. This is the source-level proof that retries and replicates already have separate homes.

### `internal/labsqlite/execution.go`

Read `PersistSpecification`, `CreateRun`, `StartAttempt`, `CompleteAttempt`, and `CloseRun` in order. Trace the transaction boundaries. `CreateRun` chooses `MAX(replicate_index)+1` when no index is supplied. Plan execution should normally supply an explicit index because the schedule already knows which replicate it is creating. Automatic numbering remains useful for direct operator commands.

The unique and foreign-key constraints matter as much as the Go methods. Before adding plan tables, inspect the schema and ask whether the same invariant can be expressed through existing specification and run links.

### `pkg/lab/processrunner`

The process runner demonstrates domain neutrality. It receives an `AttemptRequest`, negotiates runner identity, and records NDJSON frames through `ObservationSink`. Plans select specifications and runner configuration at the host level; they do not place executable shell commands in canonical scientific identity.

### `pkg/gojamodules/researchctl`

The current module demonstrates Go-backed fluent builders. Observe how configurator callbacks execute immediately and leave serializable Go values. Reuse that pattern for plans rather than exposing mutable JavaScript maps as authoritative values.

## Worked example: planning and resuming six runs

Assume the sleep fixture fails when `failFirst=true`. A first invocation begins all six scheduled runs but is interrupted after four become terminal.

```text
$ researchctl experiment run-plan latency.js --project project.js
plan: sha256:8d...
completed: A/1 A/2 A/3 B/1
interrupted before: B/2 B/3
```

On restart, the scheduler performs an identity query for every `(specification_id, replicate_index)` pair. It does not inspect a generated summary file.

```pseudo
for desired in schedule:
    existing = laboratory.findRun(desired.specID, desired.replicate)
    if existing.status in terminalStatuses:
        result.markAlreadyTerminal(existing)
    else if existing.status is active:
        result.markNeedsRecovery(existing)
    else:
        queue.create(desired)
```

An active run after process death needs an explicit recovery policy. The first version may stop and ask the operator rather than guessing. Later versions can inspect attempt leases and create a new attempt. The important property is that resume never creates another scientific replicate merely because the scheduler forgot local process state.

## Validation rules and error design

Errors should include stable codes and a precise path:

```text
EXPERIMENT_PLAN_DUPLICATE_CASE: cases[3].id duplicates "short"
EXPERIMENT_PLAN_REPLICATES: cases[1].replicates must be >= 1
EXPERIMENT_PLAN_SPEC_IDENTITY: cases[0].specification canonical identity is invalid
EXPERIMENT_PLAN_ORDERING_SEED: randomized ordering requires an explicit seed
EXPERIMENT_PLAN_FACTOR_MISMATCH: case factors differ from specification factors
```

The last rule prevents analysis labels from claiming that a run used factors absent from its canonical specification. Choose one authority: either the case's factor map is copied into the specification during domain compilation, or validation requires exact equality.

## Suggested package layout

```text
pkg/experimentplan/
  types.go          data-only plan contract
  validate.go       strict structural and semantic validation
  canonical.go      normalization, canonical JSON, digest
  schedule.go       case/replicate expansion and ordering
  status.go         desired-versus-existing reconciliation
  types_test.go
  schedule_test.go

pkg/gojamodules/experimentplan/
  module.go
  builders.go
  typescript.go
  module_test.go

pkg/experimentservice/
  execute.go        bounded execution over Laboratory
  resume.go         recovery decisions
  query.go          plan status projection
```

Names may change, but keep DTOs, JS adaptation, and side-effecting application service separate. This lets canonicalization tests run without SQLite or Goja.

## First-week implementation walkthrough

### Day 1: learn and reproduce the laboratory path

Run the existing tests around `CreateRun` and `Laboratory.Execute`. Add a temporary test assertion that prints specification, run, and attempt identities. Do not change behavior yet. The goal is to explain the identity tree without consulting this document.

### Day 2: implement the data-only contract

Add `ExperimentPlan`, strict decoding, validation, normalization, and digest tests. Construct plans in Go. Reject every unknown field. Golden files should show complete canonical JSON.

### Day 3: schedule cases and replicates

Implement a pure function that expands cases into desired runs. Add declared and seeded-randomized ordering. Test that input slice order and map order cannot perturb case identity.

### Day 4: reconcile with existing runs

Build a read-only query that compares desired runs with laboratory state. Exercise an interrupted plan fixture. Keep recovery decisions explicit in the result type.

### Day 5: add JS authoring

Wrap the accepted Go contract with builders and TypeScript declarations. Verify runtime exports against declarations. End the week with `validate-plan` and `explain-plan`; execution can follow after review.

## Commands an intern should use

```bash
cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl
GOWORK=off go test ./pkg/lab/... ./internal/labsqlite/... -count=1
GOWORK=off go test ./pkg/gojamodules/researchctl/... -count=1
go run ./cmd/researchctl lab runs list --project examples/projects/minimal.js --output json
```

Once new packages exist, add focused tests before `go test ./...`. Use a temporary project and database for CLI smoke tests; never point development tests at a real laboratory database.

## Common implementation mistakes

- Treating a retry as another replicate inflates sample counts and corrupts statistics.
- Putting runner executable paths into canonical identity makes identical science differ by installation path.
- Letting JS execute work while building a plan makes validation and preview unsafe.
- Using output directories as completion state makes resume fragile.
- Randomizing without persisting the seed makes run order irreproducible.
- Flattening factors to strings loses typed values and units.
- Continuing after duplicate case IDs makes status queries ambiguous.

## Intern onboarding checklist

By the time implementation begins, the engineer should be able to:

- explain specification, run, attempt, case, and replicate without conflating them;
- locate the transaction that assigns replicate indices;
- run the process-runner integration test;
- construct and canonicalize one `SpecificationRecord`;
- explain why domain configuration is opaque to Researchctl;
- describe how resume determines whether work already exists;
- identify which plan fields do and do not participate in identity.

## References

- Umbrella: `../EXPERIMENT-PLATFORM-CONVERGENCE--converge-researchctl-scraper-workflow-v3-and-rag-v2-into-a-scriptable-experiment-platform/design-doc/01-scriptable-experiment-platform-convergence-architecture-and-program-guide.md`
- `pkg/lab/types.go`
- `pkg/lab/runtime.go`
- `internal/labsqlite/execution.go`
- `cmd/researchctl/cmds/external_experiment.go`
- `pkg/gojamodules/researchctl/module.go`
