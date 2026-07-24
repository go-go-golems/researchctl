---
Title: Researchctl to Scraper runner integration design and implementation guide
Ticket: EXPERIMENT-PLATFORM-SCRAPER-RUNNER
Status: active
Topics:
    - researchctl
    - experiments
    - architecture
    - implementation-guide
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://examples/lab/scraper-workflow-plan.js
      Note: Implemented experiment plan fixture
    - Path: repo://pkg/lab/processrunner/runner.go
      Note: |-
        Existing generic NDJSON runner host
        Implemented graceful process cancellation
    - Path: repo://pkg/lab/runtime.go
      Note: Attempt request and observation sink boundary
    - Path: repo://ttmp/2026/07/22/EXPERIMENT-PLATFORM-SCRAPER-RUNNER--execute-scraper-workflow-v3-plans-as-researchctl-laboratory-runs/analysis/01-runner-contract-acceptance-and-boundary-audit.md
      Note: Acceptance and ownership audit
    - Path: ws://scraper/cmd/scraper-workflow-runner/main.go
      Note: Implemented integration executable
    - Path: ws://scraper/pkg/researchrunner/types.go
      Note: |-
        Implemented versioned portable contract
        Hard execution contract v2 (commit 8a47500)
    - Path: ws://scraper/pkg/workflowv3/external_operation.go
      Note: Durable side-effect evidence
    - Path: ws://scraper/pkg/workflowv3observations/types.go
      Note: Successor canonical observation contract v1 (commit e818676)
    - Path: ws://scraper/pkg/workflowv3runtime/engine.go
      Note: Workflow submission and execution target
ExternalSources: []
Summary: Cross-repository design for executing a Workflow V3 plan through Researchctl's generic laboratory runner protocol.
LastUpdated: 2026-07-22T23:15:00-04:00
WhatFor: Build the first domain-neutral vertical slice between experiment custody and durable workflow execution.
WhenToUse: Use after reading the convergence umbrella and before integrating RAG with either system.
---




# Researchctl to Scraper runner integration design and implementation guide

## Program context

This is the integration child of **EXPERIMENT-PLATFORM-CONVERGENCE**. Siblings are `RESEARCHCTL-EXPERIMENT-PLANS`, `SCRAPER-WORKFLOW-V3-PRODUCT-CUTOVER`, `SCRAPER-WORKFLOW-OBSERVATIONS`, `RAG-V2-WORKFLOW-LOWERING`, `RAG-GEPPETTO-WORKFLOW-OPERATIONS`, `RESEARCHCTL-EXPERIMENT-ANALYSIS`, `RAG-V2-EXECUTION-CUTOVER`, and `TTC-SCRIPTED-EXPERIMENT-ACCEPTANCE`. Their guides live in the three repositories' `ttmp/2026/07/22/` trees.

## Executive summary

Researchctl launches external workers through `researchctl-runner-stdio/v1`, and Scraper Workflow V3 executes durable plans. The implemented `scraper-workflow-runner` connects those stable concepts without either repository importing the other's internals. It receives one Researchctl attempt request, strictly validates a portable execution contract and exact custody identities, submits one Workflow V3 run, emits bounded observations, copies verified outputs and operation evidence, and closes the attempt after the workflow becomes terminal.

The first fixture is deliberately not RAG. Two deterministic JavaScript tasks induce one retry, retain one failed and one successful external operation, and publish a final artifact. Map/reduce behavior remains wholly inside Workflow V3 and does not need bridge-specific scheduling code. A two-case, two-replicate Researchctl plan proves concurrent generic orchestration, runner crash retry, timeout cancellation, and identity-based resume.

## Implementation status

- Scraper `pkg/researchrunner` owns `scraper-workflow-execution/v1`, input/catalog verification, opaque lineage, status mapping, observation projection, artifact export, and bounded cancellation.
- Scraper `cmd/scraper-workflow-runner` is the production executable; `workflow researchctl-config` creates portable domain configs through pure authoring.
- `pkg/taskpackages/researchfixture` supplies exact deterministic retry and operation evidence.
- Researchctl's generic `pkg/lab/processrunner` now interrupts before forced termination and exposes `--runner-cancel-grace`; no Scraper-specific runtime package entered Researchctl.
- `examples/lab/scraper-workflow-plan.js` schedules two cases and two replicates. The ticket smoke recompiles the Scraper contract, detects drift, kills one runner after submission, validates retry/evidence custody, resumes all four runs, and proves timeout cancellation.

Implementation commits are Scraper `917e5b6` and Researchctl `e9fd199`.

## Observation contract v2 follow-up

`SCRAPER-WORKFLOW-OBSERVATIONS` subsequently hard-cut the domain config to `scraper-workflow-execution/v2`. Version 2 retains the process, identity, input, package, cancellation, and terminal semantics documented here and adds the required `exportCanonicalObservations: true` policy. The runner now maps Scraper's single `scraper-workflow-observations/v1` projector into metrics, traces, and a verified artifact instead of maintaining its original compact ad-hoc projection. There is no v1 compatibility decoder; regenerate domain configs with the Scraper CLI.

## Existing APIs

Researchctl side:

- `pkg/lab/runtime.go`: `Runner`, `AttemptRequest`, and `ObservationSink`.
- `pkg/lab/processrunner/runner.go`: NDJSON process runner and artifact staging.
- `cmd/researchctl/cmds/external_experiment.go`: runner selection and execution.
- `internal/labsqlite/`: immutable custody.

Scraper side:

- `pkg/workflowv3/types.go`: plan and run types.
- `pkg/workflowv3runtime/engine.go`: submission and execution.
- `pkg/workflowv3runtime/dispatcher.go`: leases and task dispatch.
- `pkg/workflowv3sqlite/`: durable runtime store.
- `pkg/workflowv3/artifacts.go`: content-addressed artifacts.
- `pkg/gojamodules/workflow/authoring.go`: JS-to-plan compilation.

## Boundary contract

The Researchctl specification has a generic domain identity:

```json
{
  "domain": "scraper-workflow",
  "domainSchemaVersion": "scraper-workflow-execution/v1",
  "domainConfig": {
    "schemaVersion": "scraper-workflow-execution/v1",
    "plan": { "schema": "scraper-workflow-plan/v3" },
    "inputBindings": {},
    "taskCatalog": { "digest": "sha256:...", "packages": [] },
    "observation": { "exportOutputs": true, "exportExternalOperations": true }
  }
}
```

The runner emits existing protocol frames:

```text
hello -> event* -> metric* -> trace* -> artifact* -> complete | error
```

Do not add a second protocol unless an existing frame cannot represent a required observation. Workflow-native detail may be emitted as a structured trace or artifact.

## Runtime sequence

```text
Researchctl Laboratory        scraper-workflow-runner       Workflow V3
         |                              |                         |
         | AttemptRequest               |                         |
         +----------------------------->| validate spec/catalog   |
         |                              | stage input artifacts   |
         |                              | submit(run_id, plan)     |
         |                              +------------------------>|
         |                              | dispatch/wait            |
         | event/metric frames          |<------------------------+
         |<-----------------------------+                         |
         |                              | terminal snapshot        |
         | artifact frames              |                         |
         |<-----------------------------+                         |
         | complete                     |                         |
         |<-----------------------------+                         |
```

Researchctl's attempt ID and Scraper's run ID are different and both retained. The runner records a lineage event immediately after submission.

## Runner pseudocode

```pseudo
request = decodeAttemptRequest(stdin)
assert request.specification.domain == "scraper-workflow"
hello(supportedDomain, runnerVersion)

config = strictDecode(request.domainConfig)
verifyPlanDigest(config.workflowPlan)
verifyTaskCatalog(config.taskCatalog)
inputs = resolveVerifiedInputs(request.inputs)

workflowRunID = deriveOpaqueRunID(request.run.id, request.attemptID)
emitEvent("workflow.submitted", lineage(request, workflowRunID))
engine.submit(workflowRunID, config.workflowPlan, inputs)

while snapshot.status is not terminal:
    engine.dispatchOrWait(context)
    emitProgress(snapshot.boundedProgress)

observations = projectCanonicalWorkflowObservations(snapshot)
for metric in observations.metrics: emitMetric(metric)
for trace in observations.traces: emitTrace(trace)
for output in snapshot.outputs: emitArtifact(stage(output))
complete(mapWorkflowStatus(snapshot.status))
```

## Storage ownership

Researchctl owns experiment evidence and copies verified final artifacts into its artifact root. Scraper owns workflow control rows and its content-addressed execution artifacts. The integration does not copy Scraper's mutable SQLite database into Researchctl. Instead, it exports bounded canonical records needed for audit and links them by digest.

```text
Researchctl DB: project -> experiment -> specification -> run -> attempt
Scraper DB: workflow run -> nodes -> attempts -> operations
Bridge: immutable lineage IDs + exported digest
```

## Cancellation and failure

- Researchctl attempt cancellation cancels the runner context.
- The runner requests Workflow V3 cancellation and waits for a bounded terminal acknowledgement.
- Already-admitted external operations must close as canceled, timed out, failed, or unknown according to the Workflow V3 ledger contract.
- A runner crash is a Researchctl attempt failure. Restart policy may create another attempt against the same scientific run.
- A workflow task retry remains inside one Scraper run and one Researchctl attempt unless the runner process itself fails.

## Security boundary

Researchctl's process runner already checks secret canaries. The Scraper runner must never emit task inputs, provider payloads, arbitrary error strings, completion keys, or credentials. Export only allow-listed fields and verified artifacts. Use restricted subprocess isolation for untrusted task implementations.

## Decisions

### Decision: integration executable, not bidirectional package imports

- **Context:** Direct imports would couple release cycles and invite state mirroring.
- **Decision:** Integrate through the existing NDJSON runner contract and canonical JSON specifications.
- **Rationale:** Each system remains independently testable and domain neutral.
- **Consequences:** Contract fixtures and version negotiation are mandatory.
- **Status:** accepted.

### Decision: Scraper run is subordinate to one Researchctl attempt

- **Decision:** One attempt launches one Workflow V3 run. Lineage is explicit; IDs are not reused.
- **Consequence:** Retrying a failed runner creates a new workflow run, while task retries remain inside the prior workflow run.
- **Status:** accepted.

## Implementation phases

1. **Completed:** strict `scraper-workflow-execution/v1` data contract.
2. **Completed:** runner handshake and domain capability advertisement.
3. **Completed:** double-verified input staging and deterministic Workflow V3 submission.
4. **Completed:** terminal waiting, graceful cancellation, timeout classification, and status mapping.
5. **Completed:** bounded lineage, metrics, sanitized traces, verified output, and canonical operation-ledger export.
6. **Completed baseline:** retry and external-operation projections use existing authoritative Workflow records; richer canonical observation vocabulary remains owned by `SCRAPER-WORKFLOW-OBSERVATIONS`.
7. **Completed:** two-case, two-replicate Researchctl fixture with concurrency and resume.
8. **Completed:** operator/help documentation and generated contract fixtures; no post-hoc importer exists.

## Test matrix

- successful linear workflow;
- task retry followed by success;
- permanently failed task;
- failed external operation retained;
- runner cancellation;
- runner crash and Researchctl retry;
- workflow database restart;
- artifact digest mismatch;
- unsupported task-catalog digest;
- secret canary in task error;
- two concurrent experiment cases;
- resume after one completed replicate.

## Intern review route

First run Researchctl's `pkg/lab/processrunner` echo fixture. Then run a Workflow V3 integration test directly. Only after both are understood should you implement the bridge process. Keep the first workflow task catalog in a test fixture package, not in RAG. Compare the final Researchctl run export with the Scraper terminal snapshot and assert every identity relation.

## Completion criteria and evidence

The completion criteria pass. The ticket smoke executes four non-RAG Workflow V3 runs through the external runner, each retaining one internal retry, one failed and one successful operation, five metrics, and three verified artifacts. A process killed after `workflow.submitted` causes one honest Researchctl retry and a distinct fifth Workflow run. Re-execution resumes all four experiment identities with zero runner launches. A timed-out Researchctl attempt records closed timeout classification and leaves its subordinate Workflow durably canceled. Freshly generated Scraper execution bytes match the config embedded in the Researchctl plan, and no post-hoc importer or shared database is involved.

## Technology primer: two durable systems, one execution

Researchctl and Scraper both persist state, but they persist different truths. Researchctl persists the experimental record: which specification was requested, which replicate was run, which attempts occurred, and which observations were accepted. Scraper persists workflow mechanics: which nodes became runnable, which worker held a lease, which task attempt failed, and which external effects were admitted.

A common integration mistake is to select one database as the source of every fact. That would force Researchctl to understand scheduler rows or force Scraper to understand experiments. The integration instead links two durable records through immutable identities and exports. Researchctl can retain enough workflow evidence to audit a run without becoming the workflow database.

### The runner protocol

`researchctl-runner-stdio/v1` is an NDJSON protocol. NDJSON means each line is one complete JSON frame. The host can validate and persist each observation incrementally without waiting for one large response. A simplified exchange is:

```json
{"type":"hello","hello":{"protocolVersion":"researchctl-runner-stdio/v1","runner":{"name":"scraper-workflow-runner","resolvedVersion":"v1"},"domains":[{"domain":"scraper-workflow","schemaVersion":"scraper-workflow-execution/v1"}]}}
{"type":"event","event":{"type":"workflow.submitted","payload":{"workflowRunId":"wf-123"}}}
{"type":"metric","metric":{"name":"workflow.retries","value":1,"unit":"count"}}
{"type":"artifact","artifact":{"role":"workflow-result","name":"result.json","data":"..."}}
{"type":"complete","complete":{"status":"succeeded"}}
```

The real protocol has stricter framing and artifact handling. Read `pkg/lab/processrunner/types.go` and `runner.go` together. The type file explains valid messages; the runner explains ordering, limits, staging, and failure behavior.

## Source-level walkthrough

### Researchctl launch path

`cmd/researchctl/cmds/external_experiment.go` loads a canonical specification, verifies the project experiment, opens the laboratory in execute mode, constructs `processrunner.Config`, and calls `Laboratory.Execute`. The proposed experiment-plan service eventually invokes the same application-level operation for each desired run.

`Laboratory.Execute` creates or persists the specification, creates a run, starts attempts, invokes `Runner.Start`, and selects a successful attempt. The Scraper bridge should implement the `Runner` protocol as an external process, not bypass this lifecycle.

### Scraper submission path

`workflowv3runtime.Engine.Submit` accepts a plan and input artifact references. The runtime store persists the run before dispatch begins. `Dispatcher.DispatchOnce` leases runnable work, invokes task execution, and commits completion. This means the runner can crash after submission while the workflow remains recoverable in Scraper.

That durability introduces an important design question: when a replacement Researchctl attempt starts, should it reconnect to the previous workflow or create a new workflow? The initial contract should create a new workflow per Researchctl attempt and preserve the old one as evidence. Reconnection requires a stronger exactly-once ownership protocol and can be added only after the simpler semantics are proven.

## Worked failure trace

Consider a worker process killed after the workflow finishes but before it emits `complete`.

```text
Researchctl attempt-1: active
Scraper wf-1: succeeded
runner process: killed before complete frame
Researchctl attempt-1: failed because runner transport ended
Researchctl attempt-2: starts wf-2
```

This may repeat expensive work. It is nevertheless honest: Researchctl never received a complete terminal record for attempt-1. The improvement path is not to guess from filenames. It is to persist the lineage event early, then let a future recovery policy query `wf-1`, verify its plan and input identities, and adopt its terminal export. Adoption should be a separate explicit protocol decision.

Now consider a task-level retry:

```text
Researchctl attempt-1
  Scraper wf-1
    node A attempt 1 failed
    node A attempt 2 succeeded
  workflow succeeded
Researchctl attempt-1 succeeds
```

Here Researchctl should see one attempt and workflow metrics should report one retry. Creating a second Researchctl attempt would misrepresent an internal workflow recovery as runner failure.

## Detailed API boundary

A workflow execution envelope should contain only portable data:

```go
type WorkflowExecution struct {
    SchemaVersion string                       `json:"schemaVersion"`
    Plan          workflowv3.WorkflowPlan      `json:"plan"`
    Inputs        map[string]lab.ArtifactRef   `json:"inputs"`
    Catalog       TaskCatalogRef               `json:"taskCatalog"`
    Observation   ObservationPolicy            `json:"observation"`
}

type TaskCatalogRef struct {
    Name    string `json:"name"`
    Version string `json:"version"`
    Digest  string `json:"digest"`
}
```

Do not put a Go plugin path, executable path, database path, or secret environment value in the canonical envelope. Host configuration resolves the catalog implementation and storage locations. The catalog digest proves that the host implementation matches the plan's required semantics.

## Implemented integration package layout

Researchctl changes remain generic runner configuration and tests. Scraper owns:

```text
cmd/scraper-workflow-runner/main.go
pkg/researchrunner/
  types.go       data-only protocol and execution contract
  runner.go      validate, submit, wait, cancel, project, emit
  runner_test.go strictness, custody, failure, privacy, cancellation
pkg/taskpackages/researchfixture/
```

The process boundary intentionally duplicates the small data-only wire shape. Strict decoders plus a cross-repository freshly generated contract comparison detect drift without coupling Go module release cycles.

## Implemented acceptance fixture

The bridge acceptance fixture is intentionally minimal:

```text
input -> transform + host operation -> publish
                   | first attempt: failed operation + retryable task failure
                   | second attempt: successful operation + transformed artifact
```

The transform task fails on its first attempt using the immutable attempt number and succeeds on its second. Both external operations close durably. The publish task writes a small JSON artifact. This workflow exercises dependencies, retry, operation custody, artifacts, and terminal projection without network or provider variability. Existing Workflow V3 suites continue to prove map/reduce independently because the bridge treats every canonical plan as opaque data.

Expected Researchctl evidence:

```text
run status: succeeded
selected attempts: 1
workflow.retries: 1
workflow.external_operations.admitted: 2
workflow.external_operations.failed: 1
workflow.external_operations.succeeded: 1
artifact workflow-result: verified
```

## Debugging guide

If no `hello` frame appears, run the runner manually with a captured request and inspect stderr; stdout must contain protocol frames only. If Researchctl rejects an artifact, compare the staged URI, digest, and size with `lab.PrepareArtifactPath` rules. If a workflow never becomes terminal, inspect lease and registry-generation state through Scraper rather than extending the Researchctl timeout blindly. If identities disagree, print the canonical specification and workflow envelope digests before submission.

## Intern onboarding checklist

The implementer should be able to:

- describe the durable truth owned by each database;
- trace `execute-spec` from Cobra to `Laboratory.Execute`;
- run a Workflow V3 engine integration test;
- explain why one Researchctl attempt maps to one workflow run initially;
- hand-write a valid hello/event/metric/complete frame sequence;
- identify every field that must be redacted;
- reproduce cancellation and transport-failure tests locally.

## References

- Umbrella: sibling `EXPERIMENT-PLATFORM-CONVERGENCE` design guide.
- Researchctl: `pkg/lab/runtime.go`, `pkg/lab/processrunner/runner.go`, `internal/labsqlite/execute.go`.
- Scraper: `pkg/workflowv3/types.go`, `pkg/workflowv3runtime/`, `pkg/workflowv3sqlite/`, `pkg/workflowv3/external_operation.go`.
- Depends on: `RESEARCHCTL-EXPERIMENT-PLANS`, `SCRAPER-WORKFLOW-V3-PRODUCT-CUTOVER`.
- Enables: `RAG-V2-WORKFLOW-LOWERING`, `RESEARCHCTL-EXPERIMENT-ANALYSIS`.
