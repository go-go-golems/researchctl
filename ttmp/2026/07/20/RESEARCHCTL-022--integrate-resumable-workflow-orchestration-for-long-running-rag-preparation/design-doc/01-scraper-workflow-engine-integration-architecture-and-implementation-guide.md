---
Title: Scraper workflow engine integration architecture and implementation guide
Ticket: RESEARCHCTL-022
Status: active
Topics:
    - architecture
    - implementation-guide
    - researchctl
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/code/wesen/go-go-golems/scraper/pkg/engine/scheduler/scheduler.go
      Note: Durable scheduling, retry, workflow-state, and current sequential execution semantics
    - Path: abs:///home/manuel/code/wesen/go-go-golems/scraper/pkg/engine/store/sqlite/op_store.go
      Note: Lease recovery, dependency blocking, and readiness transitions
    - Path: abs:///home/manuel/code/wesen/go-go-golems/scraper/pkg/workflow/runtime.go
      Note: Public embeddable workflow runtime proposed for preparation integration
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/workflow/submit.go
      Note: Existing scraper-backed RAG intake integration precedent
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/prepared_store.go
      Note: Existing final atomic prepared-corpus publication contract
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/combined_prepare.go
      Note: Current all-or-nothing combined batch implementation and cache ordering
    - Path: repo://internal/labsqlite/execute.go
      Note: Outer immutable experiment-attempt lifecycle
ExternalSources: []
Summary: Evidence-backed design for resumable, failure-isolated RAG preparation using scraper, with a typed progress event plane for researchctl evidence, trusted Goja consumers, and live dashboards.
LastUpdated: 2026-07-20T19:30:00Z
WhatFor: Use when implementing durable batch preparation, selective failed-batch recovery, typed workflow progress, Goja EventEmitter observers, or dashboard replay.
WhenToUse: Read before changing combined preparation, scraper scheduler semantics, rag-worker lifecycle, event delivery, preparation cache behavior, or researchctl run/resume behavior.
---


# Scraper workflow engine integration architecture and implementation guide

## Executive summary

The repository at `/home/manuel/code/wesen/go-go-golems/scraper` is a strong fit for long-running RAG preparation because it already implements the difficult generic parts of durable execution: persisted workflows and operations, dependencies, leases, retry policies, queue admission, durable results, artifacts, operator retry/cancel actions, and an embeddable Go API. We should reuse it rather than add an ad hoc `prepared-batch-progress` database to the RAG engine.

The most important discovery is that this is not a greenfield integration. `rag-evaluation-system` already requires `github.com/go-go-golems/scraper v0.0.4` in `go.mod:5-15`, has an `internal/workflow` package, submits durable intake graphs, exposes worker/status/retry/cancel CLI and HTTP surfaces, and wraps existing RAG services with a Go-native scraper runner. The integration pattern proposed in an earlier RAGEVAL-006 design was implemented. The new work should extend that established seam to **static RAG preparation**, not introduce another workflow engine or move domain logic into scraper.

The recommended architecture has three layers with deliberately different responsibilities:

1. **researchctl remains the outer experiment ledger.** It owns immutable experiment specifications, attempts, events, metrics, artifacts, and final evidence selection.
2. **scraper becomes the inner durable execution ledger for preparation.** One workflow represents one immutable prepared-corpus identity; one durable operation represents one deterministic preparation batch; failed batches do not stop independent batches.
3. **rag-evaluation-system remains the domain implementation.** It owns batching, model/prompt/schema identity, provider calls, response validation, representation materialization, embedding, indexing, and final `PreparedCorpusBundle` assembly.
4. **A typed event plane spans those layers without replacing their stores.** Process-local Go hubs fan events to stdio, logs, trusted Goja EventEmitter listeners, and live clients. Researchctl's committed `lab_events` and scraper's persisted workflow state remain the replay authorities. The companion guide [EventEmitter progress events and live dashboard architecture](./02-eventemitter-progress-events-and-live-dashboard-architecture.md) defines this layer.

The target preparation graph is:

```mermaid
flowchart LR
    Submit[Ensure preparation workflow]
    Plan[plan/v1]
    B0[combined batch 0000]
    B1[combined batch 0001]
    BN[combined batch N]
    Finalize[finalize prepared corpus/v1]
    Bundle[(PreparedCorpusBundle)]

    Submit --> Plan
    Plan --> B0
    Plan --> B1
    Plan --> BN
    B0 --> Finalize
    B1 --> Finalize
    BN --> Finalize
    Finalize --> Bundle
```

Every batch operation has a stable ID derived from its canonical batch identity. Successful validated outputs are committed independently. A malformed provider response fails only that operation. Other ready batches continue. A later operator action retries only failed operations. The finalizer runs only after all required batch operations have valid results and then uses the existing prepared-corpus store to publish the canonical bundle atomically.

However, scraper v0.0.4 is not ready to be used blindly for provider calls. Four gaps must be addressed first:

- **No automatic lease heartbeat:** the store exposes `HeartbeatLease`, but the scheduler never calls it. A provider call longer than the lease may be re-leased and executed twice.
- **Manual retry does not reopen canceled descendants:** failed required dependencies are converted from `pending` to `canceled`; `RetryOp` reopens only the failed operation. A probe in this ticket confirms the finalizer stays canceled after all batches eventually succeed.
- **Single-process execution is sequential:** `RunOnce` leases and executes in a synchronous loop. A probe with `MaxWorkers=3` processed three 100 ms operations in 312 ms with `max_active=1`. `MaxWorkers` currently limits operations per cycle, not goroutine concurrency in one process.
- **Cycle counters are incomplete:** `CycleResult.Succeeded`, `Retried`, and `Failed` are defined but not incremented, so progress must currently be derived from persisted operation state or scheduler events.

There is also a RAG-side correctness issue to fix during extraction: `combined_prepare.go:122-131` writes a provider response to the generation cache **before** validating cardinality and chunk IDs. A malformed response can therefore poison retries indefinitely. The workflow batch executor must validate first and cache only valid envelopes.

The recommended rollout is incremental:

1. Fix and test the scraper engine gaps upstream.
2. Extract pure combined-batch planning, identity, execution, and validation APIs from `combined_prepare.go` without changing existing operator behavior.
3. Add a scraper-backed `rag-preparation/v1` workflow adapter in `rag-evaluation-system`.
4. Attach `rag-worker` to that durable workflow while preserving researchctl's current runner protocol.
5. Validate crash recovery and selective malformed-batch retry on fixtures.
6. Run bounded live slices before full-corpus rollout.

This document is a design and implementation guide, not authorization to start an unbounded provider run. It preserves the RESEARCHCTL-020 constraints: exact identity, strict output validation, no partial malformed-batch salvage, no fabricated results, safe errors, bounded provider concurrency, and no quality claims from preparation outputs.

## 1. Problem statement

### 1.1 What failed in the current full-corpus attempt

RESEARCHCTL-020 proved a combined Flash preparation operator and measured a successful batch-size-two speed improvement on a bounded corpus. The full corpus expands to 904 combined batches. The current operator starts those batches inside one in-memory execution. If any provider response is malformed, it records the first error, cancels sibling goroutines, and returns no prepared corpus.

The relevant behavior is visible in `pkg/ragoperators/combined_prepare.go`:

- deterministic batches are built at lines 66 and 171-197;
- goroutines are started at lines 75-93;
- the first generation or validation error cancels the shared context at lines 118-135;
- scheduling stops when that context is canceled at lines 140-149;
- the whole operator fails at lines 150-155;
- representations are materialized only after every batch succeeded at lines 159-168.

This is correct fail-fast behavior for a small atomic operator. It is operationally poor for a 904-batch provider job because one malformed response can discard hours of scheduling progress. The generation cache may preserve some work, but it is not an execution ledger:

- it does not say which batches are pending, running, failed, or succeeded;
- it does not record attempt history;
- it does not expose selective retry as an operator action;
- it does not coordinate leases across processes;
- it currently caches responses before strict validation.

### 1.2 Required behavior

A durable full-corpus preparation run must support all of the following:

- continue unrelated batches after one batch fails;
- persist each successful validated batch immediately;
- stop recomputing completed work after process restart;
- expose exact failed batch IDs and safe error codes;
- selectively retry failed batches later;
- distinguish transient provider failure from permanent identity/configuration failure;
- enforce the named Flash provider's global concurrency limit;
- preserve deterministic final representation ordering;
- publish no final prepared corpus until every required batch has a valid result;
- keep researchctl evidence immutable even when several outer attempts attach to one inner durable workflow;
- preserve cache semantics as memoization, not confuse cache entries with workflow state.

### 1.3 Non-goals

This ticket does not propose:

- replacing researchctl's laboratory database;
- moving RAG operator logic into scraper JavaScript;
- letting malformed output pass validation;
- salvaging one valid item from a malformed multi-item response;
- silently changing batch size as a retry;
- automatically retrying every provider/schema failure;
- storing model secrets in scraper operation inputs or events;
- making retrieval or answer-quality claims;
- turning every RAG query operator into a scraper operation in the first phase.

## 2. Vocabulary and mental model

An intern should learn these terms before editing code.

### Experiment specification

The immutable researchctl input identity: domain, schema version, input artifacts, domain configuration, requested measures, and factors. It answers, “What experiment did we request?”

### Researchctl run and attempt

A **run** groups evidence for a specification and replicate. An **attempt** records one runner invocation and its immutable observations. Researchctl attempts are evidence records; they are not granular work queues.

### Prepared-corpus identity

The RAG identity in `pkg/ragengine/prepared_store.go:17-23`, currently combining corpus digest, pipeline digest, generation settings fingerprint, and embedding fingerprint. It answers, “Which exact reusable query-independent state are we building?”

### Scraper workflow

A durable run container containing operations. For this design, one scraper workflow maps to one prepared-corpus identity and orchestration schema version.

### Scraper operation (op) / workflow step

A leaseable durable unit. For this design, examples are `plan`, `combined-batch`, `embed-shard`, and `finalize`.

### Generation cache entry

A content-addressed memoized provider result. It can avoid a provider call, but it does not represent execution lifecycle. Only validated responses should enter this cache.

### Batch shard artifact

The validated, canonical representation output of one workflow batch operation. It is immutable and tied to the operation's full identity.

### Prepared corpus bundle

The final atomic collection of query-independent values used by `ragengine.Prepared`. It is published only after every required shard is valid.

## 3. System map

### 3.1 End-to-end ownership

```mermaid
flowchart TB
    JS[Study JavaScript]
    Compiler[RAG compiler]
    Spec[Immutable researchctl execution spec]
    Lab[(researchctl laboratory SQLite)]
    Worker[rag-worker]
    WF[(scraper workflow SQLite)]
    Scheduler[Scraper scheduler]
    Exec[RAG preparation executors]
    Provider[Geppetto / Flash]
    Cache[(Generation cache)]
    Shards[(Validated shard artifacts)]
    Prepared[(Prepared corpus store)]
    Query[RAG query execution]

    JS --> Compiler --> Spec
    Spec --> Lab
    Lab --> Worker
    Worker --> WF
    Scheduler <--> WF
    Worker --> Scheduler
    Scheduler --> Exec
    Exec --> Provider
    Exec <--> Cache
    Exec --> Shards
    Shards --> Exec
    Exec --> Prepared
    Prepared --> Query
    Worker --> Lab
```

The arrows encode ownership boundaries:

- researchctl does not lease batches;
- scraper does not understand prompts, schemas, or representations;
- the RAG domain does not invent another lease/retry database;
- the cache does not decide operation status;
- the finalizer does not call providers.

### 3.2 Current researchctl execution layer

`internal/labsqlite/execute.go:14-114` persists the specification, creates a run, loops over top-level attempts, gives the runner an observation sink, and closes the run after terminal attempt status. It retries at **whole-runner attempt granularity** via `MaxAttempts`. This is too coarse for 904 independent provider calls.

Researchctl persists:

- attempt events;
- artifacts;
- metrics;
- traces;
- terminal summaries;
- selected successful attempt.

The types are defined in `pkg/lab/types.go:39-158`. This remains the correct evidence model. Scraper workflow state should be linked into it rather than copied wholesale into researchctl tables.

### 3.3 Current RAG preparation layer

`ragengine.Engine.Prepare` in `pkg/ragengine/prepared.go:39-106`:

1. validates canonical pipeline IR;
2. computes static node IDs;
3. creates a shared operator environment;
4. executes every query-independent node in pipeline order;
5. returns a `Prepared` snapshot only after all static nodes succeed.

`cmd/rag-worker/main.go:190-225` first asks the prepared store for a complete bundle. On miss, it calls `Engine.Prepare`, then stores the complete result. This gives all-or-nothing prepared-corpus persistence.

`FilePreparedCorpusStore.Put` is correctly atomic at `prepared_store.go:67-109`: it serializes the bundle, computes its digest, writes a temporary file, syncs it, and renames it. The new workflow should preserve this final publication path rather than replace it.

### 3.4 Existing scraper-backed RAG intake integration

The RAG repository already uses scraper as a library:

- `go.mod:14` requires scraper v0.0.4;
- `internal/workflow/submit.go:142-320` creates workflow and op records with stable IDs, queues, dependencies, retry policies, and JSON inputs;
- `internal/workflow/intake_runner.go:22-64` implements one Go-native runner and dispatches domain operations;
- `internal/workflow/engine.go:29-63` opens scraper's SQLite store, registers the runner, and creates a scheduler;
- `cmd/rag-eval/cmds/workflow/worker.go:53-92` runs one or continuous scheduler cycles;
- `internal/api/handlers.go:71-84` exposes workflow list/detail/ops/results/retry/cancel endpoints.

This is the direct precedent for preparation integration. The prior integration correctly keeps domain behavior in RAG services and uses scraper only for durable orchestration.

## 4. Scraper architecture for a new intern

### 4.1 Core model

`pkg/engine/model/types.go` defines the durable vocabulary:

- workflow states: pending, running, succeeded, failed, canceled (`:15-23`);
- operation states: pending, ready, running, succeeded, failed, canceled (`:25-34`);
- dependencies (`:55-58`);
- retry policy and retry state (`:60-72`);
- queue policy and token bucket (`:78-115`);
- lease token and expiry (`:117-122`);
- durable operation specification (`:124-140`);
- structured operation errors and results (`:180-197`).

An operation's `Kind` selects a runner/executor. `Queue` selects an admission-control domain. `DependsOn` controls readiness. `Retry` controls automatic retry only when the returned error is marked retryable.

### 4.2 Durable schema

The SQLite migrations persist:

- `workflows` and `ops` in `001_engine_core.sql`;
- `op_dependencies`, `leases`, `queue_limit_state`, `results`, and `artifacts` in `002_engine_runtime.sql`.

This is already the batch ledger we would otherwise have to design. It stores workflow identity, operation input, status, retry state, lease, result, error, and artifacts.

### 4.3 Store contract

`pkg/engine/store/store.go:51-77` separates workflow, operation, and result methods. Important calls are:

```go
type OpStore interface {
    Enqueue(ctx context.Context, ops []model.OpSpec) error
    GetOp(ctx context.Context, id model.OpID) (*model.OpSpec, error)
    LeaseReadyOp(ctx context.Context, req LeaseRequest) (*model.OpSpec, *model.Lease, error)
    HeartbeatLease(ctx context.Context, opID model.OpID, lease model.Lease, extendBy time.Duration) error
    CompleteOp(ctx context.Context, opID model.OpID, completion Completion) error
    FailOp(ctx context.Context, opID model.OpID, failure Failure) error
}
```

The SQLite complete path is transactional. `result_store.go:14-101` writes the result and artifacts, inserts emitted child operations, removes the lease, and marks the parent succeeded in one transaction. This is valuable for a planner that emits batch operations: either the plan and all child rows commit, or none do.

### 4.4 Readiness and failure propagation

`op_store.go:104-209` performs three important transitions:

1. expired running leases become ready;
2. pending operations with a failed/canceled required dependency become canceled;
3. pending operations whose dependencies are satisfied become ready.

Independent ready operations are not canceled when a sibling fails. This directly supports “move on with most of the batch.”

The current descendant cancellation behavior is too destructive for later manual repair. Section 8 explains the required engine change.

### 4.5 Scheduler

`pkg/engine/scheduler/scheduler.go:197-294` refreshes states, lists queue candidates, leases work, invokes runners, and updates workflow status. `:303-383` executes and completes one leased operation. `:386-420` stores failures and retry state. `:472-491` decides whether to schedule an automatic retry.

Key invariant: queue admission occurs in the SQLite lease transaction. `lease_store.go:14-184` counts active leases, applies the durable token bucket, selects one ready op, writes a lease, and marks it running atomically. Multiple worker processes therefore share a durable provider concurrency/rate domain.

### 4.6 Embeddable workflow API

`pkg/workflow` provides a higher-level facade:

```go
rt, err := workflow.NewRuntime(ctx, workflow.Config{
    Store:         workflow.SQLiteStore(engineDB),
    ArtifactStore: workflow.NewFileArtifactStore(artifactRoot),
    WorkerID:      workerID,
    MaxWorkers:    3,
    LeaseDuration: 5 * time.Minute,
    Queues: map[model.QueueKey]workflow.QueueConfig{
        "rag:flash-preparation": {MaxWorkers: 3},
        "rag:finalize":          {MaxWorkers: 1},
    },
})
```

The public concepts are:

- `Package`: named workflow domain;
- `Entrypoint`: creates initial durable steps;
- `RunBuilder.Step`: adds initial steps;
- `Executor`: executes one stable operation kind;
- `StepContext`: reads input/dependencies and writes results/artifacts/child steps;
- `Runtime.StartRun`: persists a workflow;
- `Runtime.RunOnce` / `StartWorkers`: drives scheduling;
- `Runtime.RetryStep`: operator retry;
- `Runtime.CancelRun`: workflow cancel.

See `pkg/doc/topics/scraper-workflow-api-reference.md` and `pkg/workflow/runtime.go:59-340`.

### 4.7 Artifacts and projections

`StepContext.StoreArtifact` in `pkg/workflow/context.go:187-230` stores large bytes externally and places a small reference in the engine result. This is preferable for representation shards. Engine SQLite should store compact identity/status metadata, not thousands of summaries and questions inline.

A scraper projection database is not required in the first preparation implementation. The prepared-corpus store and shard artifact root already provide the domain read model.

## 5. Fit assessment

### 5.1 Capabilities that fit without reinvention

| Requirement | Existing scraper capability | Evidence |
|---|---|---|
| Persistent batch state | workflows + ops tables | migrations 001/002 |
| Crash recovery | expired lease recovery | `op_store.go:112-141` |
| Independent progress | independent ready ops continue | scheduler/store behavior; ticket probe 01 |
| Selective retry | `RetryOp` / `Runtime.RetryStep` | `workflow_mutation_service.go:11-38` |
| Retry backoff | retry policy/state | `scheduler.go:472-524` |
| Queue concurrency | durable lease count | `lease_store.go:23-33` |
| Rate limiting | durable token bucket | `lease_store.go:35-106` |
| Dependency graph | `op_dependencies` | migration 002 |
| Result persistence | atomic completion | `result_store.go:14-101` |
| External artifacts | `ArtifactStore` | `pkg/workflow/artifact_store.go` |
| Operator visibility | engineview + HTTP/UI | `pkg/services/engineview`, `pkg/api` |
| Go embedding | `pkg/workflow.Runtime` | `pkg/workflow/runtime.go` |

### 5.2 Capabilities that do not fit yet

| Gap | Consequence for RAG preparation | Required action |
|---|---|---|
| No automatic heartbeat | long provider call may execute twice after lease expiry | fix scraper scheduler/runtime before live rollout |
| Descendants stay canceled after retry | finalizer cannot recover after repaired batch | add blocked semantics or transactional descendant reopening |
| Single scheduler process is sequential | configured Flash concurrency 3 is not achieved | add real concurrent execution or run multiple durable workers |
| No observer in public workflow Config | difficult to bridge operation progress into researchctl events | expose scheduler observer/event subscription |
| No `EnsureRun` identity API | process restart may try duplicate workflow creation | add get-or-create with immutable identity conflict check |
| Cycle result counters unused | misleading CLI progress | fix counters or use persisted stats |
| Dedup key not uniqueness constraint | dedup key alone does not prevent duplicate ops | use stable operation IDs and immutable run identity |

### 5.3 Conclusion

Scraper is a strong architectural fit and already a repository dependency. It should be adopted for this use case, but only after a small upstream hardening phase. Building an ad hoc batch ledger in `ragoperators` would duplicate most of scraper and still leave lease, operator, observability, and retry problems to solve.

## 6. Proposed architecture

### 6.1 Outer and inner lifecycle

Researchctl and scraper must not compete for ownership.

```mermaid
sequenceDiagram
    participant RC as researchctl
    participant RW as rag-worker
    participant WF as scraper workflow DB
    participant S as scheduler
    participant P as Flash provider
    participant PS as prepared store

    RC->>RW: Start immutable attempt
    RW->>WF: Ensure workflow by prepared identity
    loop until workflow terminal or attempt canceled
        RW->>S: Run/observe worker cycles
        S->>WF: Lease ready batch
        S->>P: Execute provider call
        P-->>S: structured response or error
        S->>WF: Complete/fail only that batch
        RW-->>RC: persisted progress event
    end
    S->>PS: Finalizer publishes complete bundle
    RW-->>RC: artifact + metric + terminal summary
```

A researchctl attempt may end due to timeout or cancellation while the scraper workflow remains incomplete. A later researchctl run with the same execution identity derives the same inner workflow ID, opens the same engine DB, and continues unfinished operations. The later run records `resumedWorkflow: true` and the prior counts. Researchctl evidence remains immutable; scraper state is the durable work-in-progress.

### 6.2 Workflow identity

Define:

```go
type PreparationWorkflowIdentityV1 struct {
    SchemaVersion string // "rag-preparation-workflow-identity/v1"

    PreparedCorpus ragengine.PreparedCorpusIdentity
    PipelineDigest string
    StaticPlanDigest string

    OrchestrationVersion string // scraper adapter behavior
    RunnerVersion string
}
```

Canonicalize and hash the structure. Derive:

```text
workflow ID = rag-prep-<first 26 base32/hash characters>
```

The workflow input stores the full identity without secrets. On attachment:

```text
if workflow does not exist:
    create it
else if canonical persisted identity equals requested identity:
    attach/resume
else:
    fail RAG_PREPARATION_WORKFLOW_IDENTITY_CONFLICT
```

Never derive identity from a researchctl attempt ID. Attempts are observations of the same durable work, not the work identity.

### 6.3 Operation graph

Use stable operation kinds:

```text
rag/preparation-plan/v1
rag/combined-preparation-batch/v1
rag/embedding-batch/v1          # later phase
rag/prepared-corpus-finalize/v1
```

For the first combined-preparation milestone:

1. `plan` validates inputs and creates the deterministic batch manifest.
2. `plan` emits one operation per combined batch.
3. `plan` emits `finalize`, depending on every batch operation.
4. Each batch validates and stores a representation shard.
5. `finalize` loads every shard, verifies exact coverage, sorts representations, executes downstream static nodes, and atomically publishes the existing prepared bundle.

Stable operation IDs:

```text
plan      = <workflow>:plan
batch     = <workflow>:combined:<batch-identity-digest>
finalize  = <workflow>:finalize
```

Do not use ordinal alone as identity. Ordinals are useful metadata, but the digest must bind chunk IDs/digests, canonical operator config, model manifest, prompt manifest, output schema fingerprint, and effective generation settings.

### 6.4 Planning contract

```go
type CombinedPreparationPlanV1 struct {
    SchemaVersion string `json:"schemaVersion"`
    WorkflowID string `json:"workflowId"`
    PreparedIdentity ragengine.PreparedCorpusIdentity `json:"preparedIdentity"`
    NodeID string `json:"nodeId"`
    Operator ragcontract.OperatorRef `json:"operator"`
    OperatorConfig json.RawMessage `json:"operatorConfig"`
    Batches []CombinedBatchDescriptorV1 `json:"batches"`
    Digest string `json:"digest"`
}

type CombinedBatchDescriptorV1 struct {
    Ordinal int `json:"ordinal"`
    BatchID string `json:"batchId"`
    ChunkIDs []string `json:"chunkIds"`
    ChunkDigests []string `json:"chunkDigests"`
    InputArtifactURI string `json:"inputArtifactUri"`
    Identity ragoperators.GenerationCacheIdentityV2 `json:"identity"`
    IdentityDigest string `json:"identityDigest"`
}
```

The plan must be canonical and immutable. The planner may read and validate corpus artifacts, but must make no provider calls.

### 6.5 Batch executor contract

```go
type CombinedBatchInputV1 struct {
    SchemaVersion string `json:"schemaVersion"`
    PlanDigest string `json:"planDigest"`
    Batch CombinedBatchDescriptorV1 `json:"batch"`
    ModelManifestDigest string `json:"modelManifestDigest"`
    PromptManifestDigest string `json:"promptManifestDigest"`
    OutputSchemaFingerprint string `json:"outputSchemaFingerprint"`
}

type CombinedBatchResultV1 struct {
    SchemaVersion string `json:"schemaVersion"`
    BatchIdentityDigest string `json:"batchIdentityDigest"`
    ChunkIDs []string `json:"chunkIds"`
    RepresentationCount int `json:"representationCount"`
    Shard ArtifactRef `json:"shard"`
    ProviderCallCount int `json:"providerCallCount"`
    CacheOutcome string `json:"cacheOutcome"` // hit | miss
    Usage ragoperators.GenerationResult `json:"usage"` // redact raw text
}
```

Executor pseudocode:

```text
executeCombinedBatch(ctx, step, input):
    assert workflow identity and plan digest
    load exact chunk texts from immutable input artifact
    recompute batch identity and compare with input

    if valid generation cache envelope exists:
        response = cache value
        cacheOutcome = hit
    else:
        response = named Flash generator.Generate(request)
        cacheOutcome = miss

    representations = validateCombinedBatch(
        exact chunks,
        response.items,
        questionsPerChunk,
        model manifest,
        prompt manifest,
    )

    # Crucial ordering: validate before caching.
    if cacheOutcome == miss:
        cache.Put(identityKey, validatedEnvelope(response))

    shard = canonicalRepresentationShard(representations)
    assert shard covers every expected chunk exactly once
    ref = step.StoreArtifact(stableShardName, application/json, shard)
    return step.Result(compact metadata referencing ref)
```

Malformed output is never stored as a successful result and never enters the valid-response cache.

### 6.6 Finalizer contract

```go
type FinalizePreparedCorpusInputV1 struct {
    SchemaVersion string `json:"schemaVersion"`
    PlanDigest string `json:"planDigest"`
    BatchOperationIDs []string `json:"batchOperationIds"`
    PreparedIdentity ragengine.PreparedCorpusIdentity `json:"preparedIdentity"`
}
```

Finalizer pseudocode:

```text
finalize(ctx, step, input):
    plan = loadAndVerifyPlan(input.planDigest)
    all = []Representation{}
    seenChunks = set()

    for batch in plan.batches in deterministic ordinal order:
        result = step.DependencyData(batch.operationID)
        assert result.batchIdentityDigest == batch.identityDigest
        shard = loadAndVerifyArtifact(result.shard)
        assert shard chunk set == batch.chunkIDs
        assert no chunk is duplicated globally
        append all representations

    assert seenChunks == plan expected chunk set
    stableSort(all, representation record ID)

    continue remaining static pipeline nodes
    prepared = construct ragengine.Prepared
    digest = existing PreparedStore.Put(prepared, preparedIdentity)
    return {preparedDigest, batchCount, representationCount}
```

Finalization is idempotent because the destination is content-addressed and `Put` atomically renames the complete bundle. It performs no provider calls.

### 6.7 Queue layout

Use resource-specific queues:

```text
rag:plan                    maxInFlight=1
rag:flash-preparation       maxInFlight=3
rag:embedding               provider-specific limit
rag:index                   maxInFlight=1
rag:finalize                maxInFlight=1
```

The Flash queue policy is the outer durable admission gate. Keep the existing provider wrapper limiter as defense in depth. Configuration must reject disagreement where the workflow limit exceeds the provider's validated maximum.

A first rollout may run serially despite a queue limit of three. Do not claim concurrency until the scheduler is changed or three independent worker processes are proven safe.

### 6.8 Error taxonomy and retry policy

Define stable codes and operator policy:

| Error class | Example | Retryable automatically? | Operator action |
|---|---|---:|---|
| Identity/config | model/profile mismatch | no | create corrected immutable workflow |
| Input corruption | chunk digest mismatch | no | repair input artifact/new workflow |
| Provider transport | timeout, temporary 5xx | optional bounded retry | retry same op |
| Provider rate limit | 429 | bounded backoff | retry same op |
| Structured output malformed | missing chunk/cardinality/question count | **no automatic retry by default** | explicit later retry |
| Artifact write transient | temporary filesystem error | bounded retry | retry same op |
| Cancellation | context canceled | no attempt consumption if shutdown semantics support it | lease recovery/reattach |
| Final coverage mismatch | duplicate/missing shard | no | investigate corruption/adapter bug |

The user's desired optimistic policy is represented by `MaxAttempts=1` for schema/cardinality failures while independent operations continue. Later, an operator can explicitly retry selected failed operation IDs. This preserves evidence and avoids hidden provider retries.

A smaller-batch or singleton fallback is a **different workflow policy and identity**. It must not masquerade as a retry of the same operation because batch configuration is part of cache and experiment identity.

## 7. Cache, workflow state, and artifacts

These three mechanisms overlap superficially but must remain distinct.

### 7.1 Generation cache

Purpose: avoid an identical provider call.

Identity binds:

- operator/version;
- canonical operator config;
- grouped chunk digest;
- model manifest;
- prompt manifest;
- output schema;
- effective generation settings.

A cache hit still undergoes strict output validation before use. Corrupt or malformed cache entries are treated as misses or explicit corruption according to existing policy, never as success.

### 7.2 Scraper operation result

Purpose: record that one scheduled unit succeeded or failed, with attempt/error/lease history and a shard reference.

A successful operation may have used a cache hit. The result records `cacheOutcome=hit`, but its success is an execution fact, not inferred merely because a cache file exists.

### 7.3 Prepared bundle

Purpose: load complete query-independent state quickly for later query runs.

It is published only after all required operations succeeded and final coverage checks pass.

### 7.4 Invariants

```text
valid cache entry does not imply operation succeeded in this workflow
operation success does not imply whole prepared corpus exists
prepared corpus existence implies all required shards validated and finalized
malformed response implies neither valid cache entry nor successful shard
```

## 8. Required scraper hardening

### 8.1 Automatic lease heartbeat

#### Observed state

`Store.HeartbeatLease` exists (`store.go:57-63`) and SQLite implements it (`lease_store.go:187-205`), but no scheduler code calls it. `executeLeasedOp` invokes the runner synchronously (`scheduler.go:331-339`). Expired leases are returned to ready (`op_store.go:112-141`).

#### Risk

If a Flash call takes longer than `DefaultLeaseDuration`, another worker can recover and execute the same operation while the first call is still running. Provider calls are not inherently idempotent and may incur duplicate cost.

#### Required API behavior

Add scheduler-managed heartbeat:

```go
type Config struct {
    MaxWorkers int
    PollInterval time.Duration
    DefaultLeaseDuration time.Duration
    LeaseHeartbeatInterval time.Duration // default duration / 3
}
```

Pseudocode:

```text
lease op
start heartbeat goroutine
    every interval:
        extend current durable expiry to max(current expiry, now) + leaseDuration
run executor
stop heartbeat and wait
complete/fail using lease token
```

The store method should report whether the token still owns the lease. A zero-row heartbeat must cancel executor context and produce a lost-lease error; it must not let a stale worker commit.

### 8.2 Recoverable dependency blocking

#### Observed state

`RefreshRunnableOps` marks a pending descendant `canceled` when a required dependency fails (`op_store.go:143-172`). `RetryOp` resets only the failed op (`workflow_mutation_service.go:21-37`).

Ticket probe `scripts/01-probe-scraper-retry-descendants.go` produced:

```text
first cycle: processed=2
workflow=failed batch-a=failed batch-b=succeeded finalize=canceled
after manual retry: processed=1
workflow=failed batch-a=succeeded batch-b=succeeded finalize=canceled
```

#### Required change

Preferred design: introduce `blocked` as a nonterminal derived state, distinct from explicit `canceled`.

```text
pending --required dep failed--> blocked
blocked --all required deps succeeded--> ready
blocked --required dep still failed--> blocked
explicit workflow cancel --> canceled
```

If schema compatibility makes a new status difficult, `RetryOp` must transactionally reopen descendants canceled **because of dependency failure**, but current rows do not store cancellation reason. Adding `status_reason` or a transition ledger is safer than guessing.

Do not reopen operations explicitly canceled by an operator.

### 8.3 True single-process concurrency

#### Observed state

`RunOnce` loops through queue candidates and directly calls `executeLeasedOp` before leasing the next operation (`scheduler.go:222-283`). Ticket probe `scripts/02-probe-scraper-single-process-concurrency.go` configured both global and queue limits to three and observed:

```text
processed=3 max_active=1 elapsed_ms=312
```

Each operation slept for 100 ms. This proves single-process execution is serial in v0.0.4.

#### Options

1. Run three independent worker processes sharing SQLite.
2. Add a bounded concurrent executor pool to scraper.
3. Keep serial preparation initially.

Recommendation: implement a bounded worker pool in scraper, but first preserve deterministic tests and token/lease invariants. Multiple processes are a useful validation path, not the preferred embedded API.

Concurrency pseudocode:

```text
RunCycle:
    refresh runnable operations
    while global slots available:
        choose queue fairly
        lease transactionally
        submit leased op to bounded executor pool
    await cycle completions or expose asynchronous worker lifecycle
```

A scheduler cycle API may need semantic revision because “run once” currently means “execute leased operations to completion.” Keep a synchronous `RunOnce` for tests and add a long-running concurrent `Run` implementation if that reduces API disruption.

### 8.4 Observer and progress event plane

Expose `scheduler.Observer` through `workflow.Config`:

```go
type Config struct {
    // existing fields
    Observer scheduler.Observer
}
```

Do not wire that observer directly to JavaScript, WebSocket, Redis, or researchctl. Scheduler callbacks are ephemeral and happen on execution-sensitive paths. Map them into a typed RAG progress event, then publish through a bounded process-local hub:

```text
scheduler.Observer
    -> ScraperProgressAdapter
    -> progress.Hub
       -> serialized rag-worker stdio sink
       -> trusted Goja EventEmitter adapter
       -> logs/operational metrics
```

The adapter reads aggregate counts from persisted scraper workflow state after meaningful transitions. Callback increments alone cannot reconstruct correct state after restart or a dropped event. The hub uses bounded per-subscriber mailboxes, snapshot coalescing, and explicit gap/disconnect behavior; a slow dashboard or JavaScript listener must never delay lease heartbeat or provider completion.

The RAG adapter maps events to a versioned, redacted payload without source text:

```json
{
  "type": "rag.preparation.workflow.progress/v1",
  "producerSequence": 724,
  "producerOccurredAt": "2026-07-20T18:32:15.123456Z",
  "payload": {
    "schemaVersion": "researchctl-progress-envelope/v1",
    "eventId": "evt_01KXZ...",
    "producer": {"name": "rag-worker", "instance": "worker-02", "version": "rag-worker/v2"},
    "scope": {
      "workflowId": "rag-prep-...",
      "workflowIdentityDigest": "sha256:...",
      "phase": "combined-preparation"
    },
    "state": "running",
    "counts": {
      "total": 904,
      "ready": 180,
      "active": 3,
      "succeeded": 719,
      "failed": 2,
      "blocked": 1,
      "providerCalls": 717,
      "cacheHits": 2
    }
  }
}
```

Unknown counters remain absent rather than fabricated as zero. EventEmitter is only a process-local JavaScript adapter. Researchctl dashboards replay committed `lab_events`; standalone workflow dashboards reconstruct snapshots from scraper's store. See the companion EventEmitter guide for the envelope, Go hub, `progress.connect` helper, SSE transport, and optional Redis Streams bridge.

### 8.5 Idempotent ensure/start API

Add:

```go
func (rt *Runtime) EnsureRun(
    ctx context.Context,
    packageName string,
    identity json.RawMessage,
    input any,
    opts ...RunOption,
) (handle *RunHandle, created bool, err error)
```

`EnsureRun` must compare canonical immutable identity. It must not return an existing workflow merely because the ID matches.

### 8.6 Correct cycle accounting

Increment `CycleResult.Succeeded`, `Retried`, and `Failed`, or remove them. The current zero values are misleading. Persisted workflow stats remain authoritative.

## 9. RAG-side refactoring

### 9.1 Extract pure planning and execution APIs

`combinedPreparationOperator` currently bundles planning, concurrency, provider access, validation, caching, progress, and materialization in one method. Extract internal APIs while retaining the operator facade:

```go
func PlanCombinedPreparation(
    chunks []Chunk,
    node ragcontract.Node,
    env IdentityEnvironment,
) (CombinedPlan, error)

func ExecuteCombinedBatch(
    ctx context.Context,
    batch CombinedBatchDescriptor,
    env *Environment,
) (CombinedBatchOutput, error)

func AssembleCombinedPreparation(
    plan CombinedPlan,
    outputs []CombinedBatchOutput,
) ([]Representation, error)
```

The existing native operator calls all three in memory, preserving backward compatibility. The workflow adapter calls them across durable operation boundaries.

### 9.2 Validate before cache write

Change this ordering:

```text
generate -> cache raw response -> validate
```

To:

```text
generate -> validate exact batch -> cache validated response -> persist shard
```

Add a cache-envelope field or version that states validation contract/version if necessary. Existing malformed entries should be treated as invalid under the new envelope version.

### 9.3 Preparation workflow package

Recommended files:

```text
internal/preparationworkflow/
  identity.go          # workflow and operation identity
  plan.go              # package entrypoint / planner executor
  combined_executor.go # one provider batch
  finalize.go          # shard coverage and PreparedStore.Put
  runtime.go           # scraper Runtime construction
  progress.go          # typed producer events and bounded hub adapter
  scraper_observer.go  # scheduler.Observer normalization
  goja_adapter.go      # optional trusted connected-EventEmitter sink
  observer.go          # serialized researchctl stdio event bridge
  snapshot.go          # aggregate counts from durable scraper state
  errors.go            # stable safe classifications
  status.go            # read model and attachment
  *_test.go
```

Do not put this code in researchctl. It depends on RAG domain types and provider configuration, so it belongs in `rag-evaluation-system`.

### 9.4 Reuse versus refactor existing `internal/workflow`

Two reasonable layouts exist:

- extend the current `internal/workflow` package;
- introduce `internal/preparationworkflow` and share a small runtime helper.

Recommendation: use a focused `internal/preparationworkflow` package and gradually refactor common scraper runtime construction into `internal/workflowruntime`. The existing intake runner is large and tied to the mutable application DB; preparation has immutable artifacts and different identity/error rules.

Avoid a giant operation switch that mixes intake, benchmark preparation, and query execution.

## 10. Researchctl integration

### 10.1 Keep the runner protocol unchanged

`rag-worker` already speaks `researchctl-runner-stdio/v1`. Keep that boundary. Internally it may attach to a scraper workflow, drive work, and emit progress. Researchctl remains domain-neutral.

### 10.2 Attempt-to-workflow linkage

Every researchctl attempt should emit an early event:

```json
{
  "type": "rag.preparation.workflow.attached/v1",
  "payload": {
    "workflowId": "rag-prep-...",
    "workflowIdentityDigest": "sha256:...",
    "created": false,
    "resumed": true,
    "priorSucceeded": 719,
    "priorFailed": 2,
    "total": 904
  }
}
```

On completion, record the scraper workflow DB or a sanitized workflow export as an evidence artifact. Do not embed secrets or full source text.

### 10.3 Interruption semantics

If the outer attempt is canceled:

- cancel in-process executor contexts;
- stop leasing new work;
- do **not** cancel the durable workflow by default;
- let active operations complete safely or return to ready via lost/canceled lease policy;
- persist a final snapshot event before the attempt closes when possible.

Provide an explicit `--cancel-preparation-workflow-on-exit` only for operator-requested destructive cancellation. Default behavior should preserve resumability.

### 10.4 Resume command behavior

A later execution of the same immutable spec should attach automatically. An optional explicit command can improve operator ergonomics:

```text
researchctl rag preparation status WORKFLOW_ID
researchctl rag preparation retry-failed WORKFLOW_ID [--error-code ...]
researchctl rag preparation follow WORKFLOW_ID
researchctl rag preparation cancel WORKFLOW_ID
```

These commands may initially live in `rag-eval workflow preparation ...` to avoid making researchctl domain-specific. Researchctl can continue to follow its own attempt events.

### 10.5 Live visibility and durable replay

The live dashboard follows the committed path, not worker stderr:

```text
rag-worker event -> process runner -> AppendEvent transaction -> post-commit notifier -> SSE
```

Add incremental `ListAttemptEventsAfter(attemptID, sequence, limit)` and progress snapshot queries. Serve initial visibility with REST snapshot/history plus Server-Sent Events using attempt sequence as the replay cursor. A missed in-process notification is recovered by polling the durable ledger. WebSocket is optional for future authenticated commands; Redis is unnecessary for the first single-host deployment and, if later needed, should use a committed-row tailer/outbox plus Redis Streams rather than ephemeral Pub/Sub.

Trusted internal JavaScript processors use go-go-goja's existing `events` module and `pkg/jsevents`: JavaScript creates an `EventEmitter`, an application `progress.connect` helper adopts it on the runtime owner thread, and a bounded forwarding goroutine calls `EmitterRef.Emit`. Listener failure or slowness is isolated from provider and lease paths. JavaScript observers cannot retry, cancel, or rewrite canonical events without a separate audited command API.

The full contract and implementation phases are in [EventEmitter progress events and live dashboard architecture](./02-eventemitter-progress-events-and-live-dashboard-architecture.md).

## 11. Security and provenance

### 11.1 Do not persist secrets

Operation inputs may contain:

- profile names;
- manifest digests;
- model IDs;
- redacted effective-settings fingerprints;
- artifact URIs within approved roots.

They must not contain API keys, bearer tokens, raw environment dumps, or provider response headers. Executors resolve secrets from the process/profile registry at runtime.

### 11.2 Artifact path safety

The workflow DB stores relative or controlled-root references. Resolve them through the same artifact-root guard used by researchctl/rag-worker. Reject traversal and symlink escape.

### 11.3 Safe errors

Persist stable code plus safe details:

```json
{
  "code": "RAG_COMBINED_RESPONSE_CARDINALITY",
  "retryable": false,
  "details": {
    "batchIdentityDigest": "sha256:...",
    "expectedItems": 2,
    "actualItems": 1
  }
}
```

Do not persist prompts, chunk text, credentials, or raw provider bodies in error details.

### 11.4 Provenance chain

Final evidence must permit this chain:

```text
researchctl specification
  -> researchctl attempt
  -> preparation workflow identity
  -> plan digest
  -> batch operation identity
  -> model/prompt/schema/settings digests
  -> validated shard digest
  -> prepared corpus digest
```

## 12. Decision records

### Decision: Reuse scraper rather than build a preparation ledger

- **Context:** Full-corpus preparation needs durable states, leases, retries, dependencies, queue limits, results, and operator actions.
- **Options considered:** ad hoc RAG batch ledger; researchctl schema expansion; scraper workflow engine; external Temporal/Argo system.
- **Decision:** Extend the existing scraper-backed integration.
- **Rationale:** Scraper already supplies the generic machinery and is already a pinned dependency with production-like intake integration.
- **Consequences:** A small scraper hardening phase is required; RAG avoids owning generic orchestration code.
- **Status:** proposed.

### Decision: Researchctl remains the outer experiment ledger

- **Context:** Both researchctl and scraper persist lifecycle state.
- **Options considered:** replace researchctl attempts with scraper workflows; store every batch as a researchctl attempt; nested lifecycle.
- **Decision:** Use nested lifecycle: researchctl for immutable evidence, scraper for granular work.
- **Rationale:** Researchctl attempts are immutable experiment observations, while scraper operations are mutable/resumable work state.
- **Consequences:** Explicit IDs and event links are required between the databases.
- **Status:** proposed.

### Decision: Keep domain execution in rag-evaluation-system

- **Context:** Scraper supports JS and HTTP runners, but RAG already has Go provider, validation, cache, and representation logic.
- **Options considered:** scraper JavaScript scripts; generic subprocess per batch; Go-native RAG executors.
- **Decision:** Register Go-native preparation executors.
- **Rationale:** This preserves typed domain logic, existing tests, exact identities, and safe provider resolution.
- **Consequences:** The RAG module continues to import scraper; scraper remains domain-neutral.
- **Status:** proposed.

### Decision: One workflow per prepared-corpus identity

- **Context:** Restarts and later researchctl runs need to find the same durable work safely.
- **Options considered:** workflow per researchctl run; workflow per attempt; workflow per prepared identity.
- **Decision:** Derive one workflow ID from a versioned prepared-workflow identity.
- **Rationale:** Work reuse follows semantic identity, not observational attempt identity.
- **Consequences:** Identity conflict checks are mandatory; intentional reruns with the same identity attach rather than duplicate.
- **Status:** proposed.

### Decision: One operation per provider batch

- **Context:** Failures must be isolated and selectively recoverable.
- **Options considered:** one op for entire combined operator; one op per document; one op per deterministic provider batch.
- **Decision:** Use one op per exact provider batch.
- **Rationale:** This is the smallest unit whose provider request, output contract, cache key, and failure are atomic.
- **Consequences:** A full corpus may create about 904 op rows, which SQLite can handle; graph inspection needs pagination/filtering.
- **Status:** proposed.

### Decision: Validate before successful cache or shard persistence

- **Context:** Current code can cache malformed provider output before validation.
- **Options considered:** retain raw response cache; mark invalid cache entries; cache only valid envelopes.
- **Decision:** Cache only after strict batch validation.
- **Rationale:** Explicit retry must be able to call the provider again rather than replay poisoned output.
- **Consequences:** Raw provider debugging, if needed, must use a separate quarantined artifact path with safe access and must not be a generation cache hit.
- **Status:** proposed.

### Decision: Malformed structured output is manual-retry by default

- **Context:** The user wants optimistic continuation but prior experiments forbid hidden retries.
- **Options considered:** immediate automatic retry; permanent failure; continue and later explicit retry.
- **Decision:** Mark the op failed, continue siblings, and require explicit retry unless a future experiment policy enables bounded automatic attempts.
- **Rationale:** This preserves evidence and avoids invisible provider-call multiplication.
- **Consequences:** Operator tooling must list/filter/retry failed ops efficiently.
- **Status:** proposed.

### Decision: Do not silently split a failed batch

- **Context:** A two-item Flash response may return one item.
- **Options considered:** salvage one item; retry same batch; automatically split into singleton operations.
- **Decision:** Reject the whole response. A singleton recovery policy is separately versioned and changes workflow/cache identity.
- **Rationale:** Partial salvage and silent batch mutation invalidate strict cardinality and benchmark comparability.
- **Consequences:** Recovery may use a new workflow or explicit policy variant rather than mutating the original operation.
- **Status:** proposed.

### Decision: Harden scraper before live full-corpus adoption

- **Context:** Missing heartbeat and retry-descendant behavior can create duplicate calls or permanently blocked finalization.
- **Options considered:** work around in RAG; use scraper as-is; fix upstream.
- **Decision:** Fix upstream scraper and release a new version before live rollout.
- **Rationale:** These are generic workflow correctness properties, not RAG-specific concerns.
- **Consequences:** The implementation spans two repositories and needs coordinated version pinning.
- **Status:** proposed.

## 13. Alternatives considered

### Ad hoc batch checkpoint file

A JSON ledger could list completed and failed batch IDs. It would initially appear small, but would soon need atomic writes, process coordination, leases, retries, attempt history, queue limits, cancellation, inspection, and migrations. That reproduces scraper poorly.

### Use only the generation cache

The cache already saves valid provider responses. It does not distinguish pending work, active leases, failed attempts, or finalization dependencies. It also cannot coordinate worker ownership. Cache remains necessary but insufficient.

### Expand researchctl attempts to one batch each

This would overload the evidence model with mutable scheduling state, create hundreds of laboratory runs, and couple researchctl to RAG domain topology. Researchctl should observe the workflow, not become it.

### Run the entire RAG worker as one scraper op

This provides process retry but no failure isolation. It reproduces current all-or-nothing behavior one level lower.

### Dedicated external orchestration platform

Temporal, Argo, or a cloud queue could handle the use case, but they add infrastructure and ignore the already integrated local engine. Reassess only if scraper cannot meet multi-host scale or operational requirements after hardening.

### Force batch size one

Batch size one avoids multi-item cardinality mismatch but gives up the measured speed benefit and has a different cache identity. It is an experimental policy option, not a resumability architecture.

## 14. Phased implementation guide

### Phase 0: Freeze contracts and reproduce gaps

**Repository:** scraper and rag-evaluation-system.

Tasks:

1. Add regression tests based on ticket probes.
2. Record exact v0.0.4 behavior for descendants, concurrency, heartbeat, and cycle counters.
3. Define versioned workflow/plan/batch/result schemas.
4. Define stable safe error taxonomy.
5. Decide whether `blocked` is a new status or a stored reason plus reactivation transition.

Exit criteria:

- tests fail against known gaps before fixes;
- no provider calls are involved;
- architecture API review is complete.

### Phase 1: Harden scraper

**Repository:** `/home/manuel/code/wesen/go-go-golems/scraper`.

Tasks:

1. Add scheduler-managed lease heartbeat and lost-lease handling.
2. Add recoverable dependency blocking and transitive reactivation.
3. Fix manual retry to preserve attempt history rather than resetting it blindly.
4. Add real bounded concurrent worker execution or a supported multi-worker API.
5. Expose observer through `workflow.Config`; document that callbacks are ephemeral and must not block scheduler/lease paths.
6. Add `EnsureRun` with canonical identity conflict detection.
7. Fix `CycleResult` accounting.
8. Add migrations and upgrade tests.
9. Run full and race tests.
10. tag a new scraper release and pin it in RAG.

Exit criteria:

- a 2x-lease-duration executor executes once while heartbeats succeed;
- a failed batch can be manually retried and its blocked finalizer later runs;
- three sleeping operations reach `max_active=3` when configured;
- queue `MaxInFlight=3` is never exceeded across concurrent workers;
- explicit cancel is not reopened by dependency recovery.

### Phase 2: Extract RAG batch APIs

**Repository:** rag-evaluation-system.

Tasks:

1. Extract deterministic plan, execute-one-batch, and assemble functions.
2. Move validation before cache put.
3. Version validated cache envelopes.
4. Add tests for order-independent provider responses, malformed output, duplicate/missing IDs, wrong question count, cancellation, and corrupt cache.
5. Keep the existing `combinedPreparationOperator.Execute` behavior unchanged from callers' perspective.

Exit criteria:

- old focused/race tests pass;
- pure batch execution can be called independently;
- malformed response creates no valid cache entry.

### Phase 3: Implement fixture-backed preparation workflow

**Repository:** rag-evaluation-system.

Tasks:

1. Create `internal/preparationworkflow`.
2. Implement identity and `EnsureRun` attachment.
3. Implement planner, combined-batch executor, and finalizer.
4. Store batch shards in a file artifact store.
5. Bridge scheduler transitions and durable workflow snapshots into the typed, bounded RAG progress hub.
6. Add status, follow, and retry-failed CLI commands.
7. Test with fake generator and 20+ batches.

Fault-injection matrix:

- kill before planner commit;
- kill after planner commit;
- kill during one batch;
- corrupt one shard;
- fail one batch permanently;
- retry failed batch;
- cancel workflow;
- attach a second process;
- identity mismatch on same workflow ID.

Exit criteria:

- restart performs zero calls for succeeded operations;
- failed sibling does not stop unrelated batches;
- finalizer runs after the failed operation is repaired;
- output equals direct in-memory preparation byte-for-byte after canonicalization.

### Phase 4: Integrate rag-worker and researchctl observations

Tasks:

1. Add opt-in orchestration mode to `rag-worker`.
2. Derive workflow storage under a stable host/checkpoint root, not `/tmp`.
3. Emit typed attachment and progress events through one serialized sink using the existing stdio runner protocol.
4. Add researchctl post-commit notification plus incremental event replay queries; committed `lab_events` remain the dashboard authority.
5. Add an opt-in Goja `progress.connect` helper built on go-go-goja `jsevents`, with bounded delivery and no control authority.
6. Add REST snapshot/history and SSE live-tail endpoints before considering WebSocket or Redis.
7. Record final workflow snapshot and prepared bundle artifacts.
8. Ensure outer attempt cancellation stops leasing but preserves workflow by default.
9. Add a new researchctl run attaching to an existing workflow in integration tests.

Exit criteria:

- interrupted outer attempt is terminal and immutable;
- a later outer run resumes inner work;
- both exports link to the same workflow identity;
- no source text or secrets appear in events/errors.

### Phase 5: Bounded live validation

Start with explicit limits:

1. one document;
2. ten documents;
3. 50 batches;
4. forced one malformed fixture/provider response where possible;
5. interruption and restart;
6. manual failed-op retry.

Measure:

- total/succeeded/failed/retried operation counts;
- cache hits/misses;
- provider calls;
- maximum durable in-flight leases;
- maximum provider-wrapper in-flight calls;
- restart reuse ratio;
- final prepared digest equivalence;
- time spent in plan, provider work, finalization, and index rebuild.

Exit criteria:

- no duplicate provider call after lease expiry test;
- validated provider concurrency remains <=3;
- deterministic output and complete cardinality hold;
- bounded limits are respected.

### Phase 6: Full-corpus candidate

Only after prior phases pass:

1. create full-corpus workflow under durable project storage;
2. run with explicit time and cost envelope;
3. permit independent progress after failed batches;
4. stop when no ready/running operations remain;
5. inspect failures;
6. explicitly authorize selected retries;
7. finalize only after exact coverage;
8. attach a researchctl evidence run to the completed prepared corpus.

Do not delete the workflow DB after success. Retain it as provenance and recovery evidence subject to project retention policy.

### Phase 7: Generalize beyond combined preparation

After the first workflow is stable, consider:

- embedding shards;
- expensive reranking preparation;
- source ingestion;
- report materialization;
- query batches where per-query checkpoints are insufficient.

Do not genericize prematurely. One well-tested preparation package is preferable to a universal workflow DSL with unclear semantics.

## 15. Test strategy

### 15.1 Scraper unit and integration tests

- lease heartbeat extends ownership;
- lost token prevents stale completion;
- expired lease recovery;
- retryable fixed/linear/exponential backoff;
- permanent failure isolates siblings;
- blocked descendants reopen after repaired dependency;
- explicit cancellation stays canceled;
- concurrent worker maximum;
- durable token bucket across restart;
- `EnsureRun` idempotence and conflict;
- observer delivery and safe payloads;
- migration from v0.0.4 schema.

### 15.2 RAG unit tests

- deterministic batch plan independent of input order;
- batch identity changes with any bound input;
- strict one-summary/four-question cardinality;
- duplicate/missing/unknown chunk IDs;
- empty summary/question;
- provider response order does not affect output order;
- validation-before-cache;
- cache corruption is not success;
- shard coverage and digest validation;
- final representation sort;
- cancellation propagation.

### 15.3 Cross-repository integration tests

Use temporary SQLite and artifact roots:

```text
compile immutable fixture study
create workflow
run planner
execute N batch ops
inject one failure
assert other batches succeed
close runtime
reopen runtime
retry failed op
run finalizer
open PreparedCorpusBundle
compare with direct preparation
```

### 15.4 Race and security validation

Run at minimum:

```bash
# scraper
go test ./... -count=1
go test -race ./pkg/engine/... ./pkg/workflow -count=1
go vet ./...

# RAG
GOWORK=off go test ./... -count=1
GOWORK=off go test -race ./pkg/ragoperators ./pkg/ragengine ./internal/preparationworkflow -count=1
GOWORK=off go vet ./...
make gosec
```

Also scan exported workflow artifacts/events for a secret canary and source-text canary.

### 15.5 Event-plane and dashboard tests

- bounded hub isolates slow subscribers and coalesces only snapshot events;
- operation transitions and terminal state are preserved or produce an explicit replay gap;
- scheduler callbacks rebuild aggregate counts from durable scraper state;
- rag-worker serializes concurrent event producers through one stdio writer;
- researchctl announces events only after SQLite commit;
- `ListAttemptEventsAfter` supports paged reconnect without loading a full export;
- `Last-Event-ID` SSE reconnect replays committed sequences idempotently;
- Go-originated events reach JavaScript only through `jsevents.EmitterRef` on the Goja owner thread;
- listener throw, hang, close, and runtime shutdown do not fail or leak the provider operation;
- WebSocket/Redis are absent from the initial critical path;
- Redis Streams outage/duplicate/replay tests are required if the optional scale-out phase is enabled.

## 16. Operational runbook sketch

### Submit or attach

```bash
rag-eval workflow preparation ensure \
  --spec /path/to/immutable-spec.json \
  --engine-db state/rag-preparation-workflows.db \
  --artifact-root state/rag-preparation-artifacts \
  --provider-profile real
```

Expected output:

```json
{
  "workflowId": "rag-prep-...",
  "identityDigest": "sha256:...",
  "created": true,
  "totalBatches": 904
}
```

### Run workers

```bash
rag-eval workflow preparation worker \
  --engine-db state/rag-preparation-workflows.db \
  --max-workers 3 \
  --queue rag:flash-preparation
```

### Inspect

```bash
rag-eval workflow preparation status rag-prep-...
rag-eval workflow preparation failed rag-prep-... --output json
```

### Retry explicit failed batches

```bash
rag-eval workflow preparation retry-failed rag-prep-... \
  --error-code RAG_COMBINED_RESPONSE_CARDINALITY \
  --confirm
```

The command should print a plan first and require explicit confirmation for live provider retries.

### Finalize

Finalization should normally be dependency-driven. A diagnostic command may explain why it has not run:

```text
expected batches: 904
succeeded: 902
failed: 2
blocked finalizer: yes
prepared bundle: absent
```

## 17. Code review guide for an intern

Read in this order:

1. `scraper/pkg/doc/topics/scraper-workflow-api-reference.md` — public concepts.
2. `scraper/pkg/engine/model/types.go` — durable records.
3. `scraper/pkg/engine/store/store.go` — storage contract.
4. `scraper/pkg/engine/store/sqlite/op_store.go` — state transitions.
5. `scraper/pkg/engine/store/sqlite/lease_store.go` — queue/lease safety.
6. `scraper/pkg/engine/store/sqlite/result_store.go` — atomic completion.
7. `scraper/pkg/engine/scheduler/scheduler.go` — orchestration loop.
8. `scraper/pkg/workflow/runtime.go` and `context.go` — embedded facade.
9. `rag-evaluation-system/internal/workflow` — existing integration precedent.
10. `rag-evaluation-system/pkg/ragoperators/combined_prepare.go` — current batch operation.
11. `rag-evaluation-system/pkg/ragengine/prepared.go` — static preparation.
12. `rag-evaluation-system/pkg/ragengine/prepared_store.go` — final atomic bundle.
13. `rag-evaluation-system/cmd/rag-worker/main.go:187-227` — current worker preparation boundary.
14. `researchctl/internal/labsqlite/execute.go` — outer attempt lifecycle.

During review, ask:

- Is every durable identity canonical and versioned?
- Can a stale worker commit after losing a lease?
- Can an explicit retry reopen only the correct descendants?
- Does malformed output remain rejected and uncached?
- Can process restart reuse completed work without relying on memory?
- Are final outputs deterministic regardless of completion order?
- Are secrets and source text absent from operation metadata and events?
- Does researchctl record evidence without owning the mutable work queue?

## 18. Risks and mitigations

| Risk | Severity | Mitigation |
|---|---:|---|
| Duplicate provider calls from expired leases | critical | automatic heartbeat + lost-token completion guard |
| Poisoned generation cache | critical | validate before cache, envelope version bump |
| Finalizer permanently canceled after repair | high | blocked state/transitive reactivation |
| False concurrency assumption | high | concurrency probe, bounded worker implementation, provider-level gate |
| Identity collision attaches wrong work | critical | canonical identity compare in `EnsureRun` |
| Workflow DB lost because stored in `/tmp` | high | stable project/checkpoint root and artifact retention |
| Huge operation input rows duplicate source text | high | immutable artifact references, never inline chunk text |
| Retry multiplies costs invisibly | high | default manual schema retry, attempt events and provider-call counters |
| Multiple databases confuse operators | medium | explicit workflow ID link in researchctl events and status commands |
| Scraper v0.x API instability | medium | pin release, adapter package, upgrade tests |
| SQLite contention under many workers | medium | WAL/busy timeout tests, cap concurrency, avoid large blobs in engine DB |
| Finalization becomes memory-heavy | medium | stream shards or bounded assembly if full representation set grows |

## 19. Open questions

1. Should scraper add a first-class `blocked` status, or a transition reason plus derived readiness?
2. Should workflow history preserve every attempt result instead of replacing the one `results` row per op?
3. Should long-running concurrent execution be added to `Scheduler.Run`, `workflow.StartWorkers`, or a new worker-pool type?
4. Should the initial preparation adapter use the public `pkg/workflow` facade or the lower-level scheduler like existing intake? The preferred answer is the facade after observer/ensure APIs land.
5. Should a completed workflow DB be exported as one researchctl artifact or summarized into a canonical JSON snapshot?
6. How long should completed workflow DBs and shard artifacts be retained after the prepared bundle exists?
7. Is singleton recovery represented as a child recovery workflow or an entirely new prepared workflow identity? The conservative answer is a new policy identity.
8. Should provider transport errors receive automatic bounded retries while malformed schema errors remain manual?
9. Does the provider wrapper expose enough metadata to distinguish timeout, 429, and permanent configuration errors without leaking sensitive bodies?
10. At what corpus size should final assembly stream from shards rather than deserialize all representations at once?

## 20. Final recommendation

Proceed with scraper integration. More precisely, **extend the integration that already exists** in `rag-evaluation-system`.

Do not begin by writing a new preparation checkpoint database. First harden scraper's generic workflow guarantees: lease heartbeat, recoverable dependency blocking, true bounded concurrency, observer wiring, idempotent run attachment, and accurate cycle accounting. Then extract one-batch RAG APIs and implement a fixture-backed preparation workflow.

Add observability as a separate typed event plane, not as callbacks embedded into provider semantics: bounded in-process fan-out, existing go-go-goja connected EventEmitters for trusted internal processors, committed researchctl events for replay, and SSE for the first dashboard. Keep researchctl as the evidence ledger, scraper as the durable work ledger, and the existing prepared-corpus bundle as the final atomic publication unit.

This approach gives the desired optimistic behavior without weakening correctness:

- good batches keep moving;
- bad batches remain visibly failed;
- only explicit, identity-preserving retries rerun them;
- malformed data is never accepted or cached as valid;
- finalization waits for exact complete coverage;
- later researchctl attempts can attach to and benefit from completed work.

## References

### Scraper repository

- `/home/manuel/code/wesen/go-go-golems/scraper/README.md`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/doc/topics/scraper-architecture-overview.md`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/doc/topics/scraper-runtime-model.md`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/doc/topics/scraper-workflow-api-reference.md`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/doc/topics/scraper-queue-policies-and-rate-limiting.md`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/engine/model/types.go`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/engine/store/store.go`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/engine/store/sqlite/migrations/001_engine_core.sql`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/engine/store/sqlite/migrations/002_engine_runtime.sql`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/engine/store/sqlite/op_store.go`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/engine/store/sqlite/lease_store.go`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/engine/store/sqlite/result_store.go`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/engine/scheduler/scheduler.go`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/workflow/runtime.go`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/workflow/package.go`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/workflow/context.go`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/workflow/executor.go`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/workflow/operators.go`
- `/home/manuel/code/wesen/go-go-golems/scraper/pkg/services/engineview/workflow_mutation_service.go`

### RAG repository

- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/go.mod`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/workflow/engine.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/workflow/submit.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/workflow/intake_runner.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-eval/cmds/workflow/worker.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/api/handlers.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/combined_prepare.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/prepared.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/prepared_store.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-worker/main.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/ttmp/2026/05/29/RAGEVAL-006--workflow-scraper-integration-for-modular-retryable-intake/design-doc/01-workflow-scraper-intake-integration-design-and-implementation-guide.md`

### Researchctl repository

- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/internal/labsqlite/execute.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/internal/labsqlite/execution.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/types.go`
- `scripts/01-probe-scraper-retry-descendants.go`
- `scripts/02-probe-scraper-single-process-concurrency.go`
