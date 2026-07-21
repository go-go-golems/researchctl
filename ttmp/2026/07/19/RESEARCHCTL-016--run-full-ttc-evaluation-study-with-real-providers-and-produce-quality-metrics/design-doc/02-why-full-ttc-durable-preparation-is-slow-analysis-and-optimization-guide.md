---
Title: Why Full TTC Durable Preparation Is Slow Analysis and Optimization Guide
Ticket: RESEARCHCTL-016
Status: active
Topics:
    - experiments
    - researchctl
    - rag
    - evaluation
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-worker/preparation.go
      Note: Worker orchestration queue capacities and progress loop
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/preparationworkflow/workflow.go
      Note: Durable graph inputs executors retries and finalization
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/prepared_store.go
      Note: Atomic publication reopen validation and index rebuilding
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/generation.go
      Note: Structured provider response decoding and malformed JSON code
    - Path: repo://ttmp/2026/07/19/RESEARCHCTL-016--run-full-ttc-evaluation-study-with-real-providers-and-produce-quality-metrics/scripts/02-preparation-latency/01-analyze-preparation.py
      Note: Reproducible redacted latency and throughput analysis
    - Path: ws://scraper/pkg/engine/scheduler/scheduler.go
      Note: Fixed-cycle leasing and WaitGroup barrier that explain head-of-line blocking
    - Path: ws://scraper/pkg/workflow/package.go
      Note: RunBuilder serializes each durable step input independently
ExternalSources: []
Summary: Evidence-backed analysis of full TTC preparation latency, durable payload growth, scheduler head-of-line blocking, and a safe implementation plan.
LastUpdated: 2026-07-21T13:59:18Z
WhatFor: Onboard an engineer to the RAG preparation stack and guide the performance, privacy, retry, and observability repairs required before rerunning the full study.
WhenToUse: Read before changing RAG durable preparation, scraper scheduling, provider concurrency, or full TTC study operations.
---


# Why Full TTC Durable Preparation Is Slow: Analysis and Optimization Guide

## Executive summary

The long pauses are real, but they are not primarily idle sleeps between jobs. The current worker executes preparation in **barriered scheduler cycles**. Each cycle leases up to three operations, starts them concurrently, then waits for every operation in that fixed group to finish before it leases anything else. Once embeddings become available, the stable cycle composition is one embedding request plus two generation requests. The local embedding request takes about 1.64 seconds in a synthetic six-input probe, while the cycle median is 33.69 seconds. The two remote generation calls therefore dominate most cycles. During that wait, no replacement work is admitted and no new progress event is emitted, so a healthy in-flight provider call looks like a long pause.

The evidence is unusually strong. At the final v9 diagnostic checkpoint, 866 successful completion cycles were recorded. Of those, 843 completed exactly three operations and 865 mixed generation and embedding work. The median interval between cycle completions and between progress events was 33.69 seconds. The run completed 1,710 combined-generation operations and 865 embedding operations in 8.69 hours. The recent ratio was almost exactly 2:1—224 generations and 112 embeddings per hour—which is the expected output of the fixed cycle shape, not the capacity of the embedding endpoint.

A second, more serious defect was discovered while measuring the delay. Every operation input contains a copy of the **entire 1,807-batch plan**, including chunk source text. Completed operations alone accounted for 14.67 GB of duplicated `input_json`; the SQLite main file measured 20.81 GB and its WAL measured 20.72 GB. Graph construction took roughly four minutes, disk usage reached 94%, and the durable representation violated the study rule that source text must not be persisted in workflow inputs. The v9 process was stopped after preserving redacted timing evidence. Its output cannot be accepted as final study evidence.

The recommended repair has four parts:

1. Replace durable chunks and request text with compact, immutable `ChunkRef` records and rehydrate source text from the process-local corpus only while executing a provider request.
2. Replace the fixed-cycle scheduler path with a work-conserving dispatcher that leases replacement work whenever any slot becomes free.
3. Separate global worker capacity from queue limits: generation may use three slots, embedding one, and the scheduler needs four total slots if both are to make progress concurrently.
4. Add redacted operation-attempt spans and typed provider-response errors, including bounded retries for malformed combined JSON.

These changes preserve durability, identity, validation-before-persistence, queue limits, resumability, and provider isolation. They do not weaken response cardinality or citation checks.

## 1. Problem statement and scope

The immediate symptom was that the full TTC preparation appeared to pause for 30–50 seconds between visible jobs. The study was expected to exercise a generation provider concurrently and a local embedding model, so an eight- to nine-hour preparation phase looked suspicious.

This document answers five questions:

- What work is the system actually doing?
- Where does time go, and are the visible pauses idle time?
- Which implementation choices cause avoidable latency or storage growth?
- Which fixes are safe under the study's identity, durability, privacy, and validation constraints?
- How should an intern implement and validate those fixes without accidentally changing study semantics?

This document covers preparation only: chunk enrichment, embedding, durable scheduling, progress emission, and prepared-corpus publication. Query evaluation, reranking, answer generation, and metric calculation happen after successful publication and are mentioned only where the preparation boundary matters.

## 2. Vocabulary

A new contributor should distinguish these terms before reading the code:

- **Study specification:** Immutable researchctl record describing the evaluation cell and input artifact identities.
- **Corpus:** Process-local TTC source material loaded by `rag-worker` from verified inputs.
- **Chunk:** An immutable citation-bearing slice of the corpus. A chunk has an ID, source ranges, and text digest.
- **Combined preparation:** One generation request that returns one summary and four synthetic questions for a chunk.
- **Representation:** Searchable text derived from a chunk. This study produces six per chunk: one raw chunk, one summary, and four questions.
- **Embedding:** A 768-dimensional vector for one representation.
- **Operation:** A durable scraper unit with an input, dependency set, queue, retry policy, status, and result.
- **Workflow:** The durable graph containing all operations for one immutable prepared-corpus identity.
- **Scheduler cycle:** One call to `Scheduler.RunOnce`: refresh, lease a fixed group, run the group, wait for all, then return.
- **Prepared corpus:** The canonical chunks, representations, embeddings, and rebuilt indexes published only after every required operation succeeds.
- **Progress event:** A redacted researchctl `lab_event` emitted from a committed scraper snapshot.

## 3. System map

### 3.1 Process and persistence boundaries

```text
rag-eval study run
    |
    | emits immutable researchctl specification
    v
researchctl experiment execute-spec
    |
    | starts processrunner child; NDJSON on stdin/stdout
    v
rag-worker
    |
    | builds/attaches prepared identity
    | opens scraper SQLite runtime
    v
scraper durable workflow
    +-- combined-0000 ... combined-1806   queue rag:generator
    +-- embedding-0000 ... embedding-1806 queue rag:embedding
    `-- finalize                            queue rag:local
          |
          v
prepared-corpus file -> reopen -> index rebuild -> query evaluation
```

There are two persistence ledgers:

1. **researchctl SQLite** stores immutable specification identity, run/attempt identity, redacted progress events, traces, metrics, and final artifacts.
2. **scraper SQLite** stores the preparation workflow graph, operation inputs, dependencies, leases, results, and preparation artifacts.

The processrunner boundary is intentionally narrow. It validates a hello frame, dispatches event/trace/metric/artifact frames, rejects configured secret canaries, and requires a terminal complete or error frame. See `researchctl/pkg/lab/processrunner/runner.go:72-167` and `:177-237`.

### 3.2 Preparation graph construction

`executeDurablePreparation` performs these steps:

1. Derive the admitted canonical pipeline mapping.
2. Run static pipeline stages to obtain chunks.
3. Partition chunks into combined-generation batches.
4. Compute the prepared-corpus identity digest.
5. create or attach to `rag-preparation-<digest-prefix>`.
6. Poll a committed snapshot, emit redacted progress, and call `runtime.RunOnce`.

The relevant loop is in `cmd/rag-worker/preparation.go:35-89`. Runtime queue configuration is in `cmd/rag-worker/preparation.go:92-110`.

For this study:

```text
chunks                         = 1,807
combined batch size            = 1 chunk
questions per chunk            = 4
representations per chunk      = 1 raw + 1 summary + 4 questions = 6
embedding batch size contract  = 16 representations
actual durable embedding batch = 6 representations (one chunk's outputs)
combined operations            = 1,807
embedding operations           = 1,807
finalizer operations           = 1
total operations               = 3,615
```

Batch size one was selected after the provider sometimes returned only one item for a two-chunk structured request. This preserved strict cardinality validation but multiplied provider call count.

### 3.3 Combined-generation operation

`PlanCombinedPreparation` sorts chunks and partitions them deterministically. `ExecuteCombinedPreparationBatch` resolves model and prompt manifests, derives a cache identity, validates cache hits, performs one provider request on a miss, validates the returned item set, and caches only valid output. See:

- `pkg/ragoperators/combined_batch.go:11-60` for the plan types;
- `pkg/ragoperators/combined_batch.go:63-121` for execution and validation-before-cache;
- `pkg/ragproviders/geppetto/generation.go:35-128` for provider engine construction and structured JSON decoding;
- `internal/preparationworkflow/workflow.go:131-160` for durable execution and retry classification.

No invalid generated value should enter the cache, result, or finalizer.

### 3.4 Embedding operation

Each embedding operation waits for its matching combined operation. It reconstructs one raw representation, appends five derived representations, sorts by representation ID, checks duplicates and maximum cardinality, and sends one six-item batch to the embedding adapter. Vectors are dimension-checked, non-finite values are rejected, and L2 normalization occurs before a vector digest is calculated.

See:

- `internal/preparationworkflow/workflow.go:162-210` for dependency loading and durable execution;
- `pkg/ragoperators/embedding_batch.go:12-68` for deterministic planning;
- `pkg/ragoperators/embedding_batch.go:71-123` for invocation and vector validation;
- `pkg/ragproviders/limit.go:58-78` for the provider concurrency gate.

### 3.5 Finalization and reopen

The finalizer depends on all 1,807 embedding operations. It assembles canonical values, publishes through `PreparedCorpusStore.Put`, and only succeeds after the stored bundle can be reopened and indexes rebuilt. File publication uses temp-write, sync, close, and atomic rename. Reopen validates the bundle digest and identity before rebuilding live indexes. See `pkg/ragengine/prepared_store.go:99-220`.

This all-or-nothing boundary is correct. A failed upstream operation must block publication.

## 4. Measurement method

The analysis script is:

```text
ttmp/.../scripts/02-preparation-latency/01-analyze-preparation.py
```

It reads both databases in SQLite read-only mode and exports only:

- operation IDs, phases, status, queue, and timestamps;
- retry error codes;
- cache-hit/provider-call booleans;
- representation/vector cardinality;
- artifact byte counts;
- redacted progress timestamps.

It does **not** export operation inputs, source text, prompts, generated text, vectors, provider endpoints, headers, or credentials.

Reproduce the snapshot with:

```bash
python3 scripts/02-preparation-latency/01-analyze-preparation.py \
  --workflow-db /tmp/rag-ttc-full-v9-preparation.sqlite \
  --lab-db /tmp/rag-ttc-full-v9.sqlite \
  --out-dir scripts/02-preparation-latency/output
```

Generated evidence:

- `output/metrics.json`
- `output/cycles.csv`
- `output/throughput.csv`
- `output/cumulative-throughput.svg`
- `output/interval-throughput.svg`

The local embedding probe is `02-benchmark-local-embedding.py`. It uses synthetic placeholder strings and discards vectors.

### Important measurement limitation

The scraper result table records final completion time but does not store a provider-call start/end span. Operations completed in one `RunOnce` group often receive the same cycle completion timestamp. Therefore, cycle gaps measure wall-clock scheduler-cycle duration, not exact individual provider latency. The provider bottleneck conclusion combines cycle structure, endpoint probe timing, and code behavior; it is evidence-backed but not a substitute for per-attempt spans.

## 5. Observed results

### 5.1 Final diagnostic checkpoint

At `2026-07-21T13:59:18Z`, after 8.69 elapsed hours:

| Phase | Succeeded | Failed | Ready | Pending | Blocked |
|---|---:|---:|---:|---:|---:|
| Combined generation | 1,710 | 12 | 85 | 0 | 0 |
| Embedding | 865 | 0 | 844 | 86 | 12 |
| Finalize | 0 | 0 | 0 | 0 | 1 |

Other measured facts:

- 1,662 successful combined operations made provider calls.
- 48 successful combined operations were validated cache hits.
- Every successful embedding operation contained six representations.
- 2,575 durable artifacts occupied 100.24 MB of artifact bodies.
- Twelve combined operations failed with `RAG_GENERATOR_COMBINED_JSON`.
- The run emitted 866 redacted preparation progress events.

### 5.2 Cycle timing

The scheduler completed 866 successful cycles:

- 843 cycles completed exactly three operations.
- 23 cycles completed exactly two operations.
- 865 cycles mixed combined generation and embedding.
- Median completion gap: **33.69 seconds**.
- Mean completion gap: **35.36 seconds**.
- p90 completion gap: **43.12 seconds**.
- p95 completion gap: **46.47 seconds**.
- Maximum completion gap: **177.67 seconds**.
- Only 17 gaps exceeded 60 seconds.

Progress-event gaps are nearly identical because the worker emits a snapshot immediately before each `RunOnce` and cannot emit again until the entire cycle returns.

### 5.3 Throughput ratio

In the final one-hour window, 224 combined operations and 112 embedding operations completed. Over four hours, 903 combined and 458 embedding operations completed. This approximately 2:1 ratio is the signature of the scheduler's stable cycle composition:

```text
global MaxWorkers = 3
embedding queue limit = 1
generation queue limit = 3

cycle leases:
  slot 1 -> embedding
  slot 2 -> generation
  slot 3 -> generation

then WaitGroup waits for all three
```

Queue candidates are ordered by site and queue. `rag:embedding` sorts before `rag:generator`, so the first round-robin pass gives embedding a slot. The embedding queue rejects a second lease because its maximum is one. Generation consumes the remaining two global slots.

### 5.4 Local embedding is not the 34-second bottleneck

The source-free probe sent six synthetic inputs totaling 2,426 characters to `nomic-embed-text:latest` and observed:

- wall time: **1.637 seconds**;
- provider-reported total duration: **1.615 seconds**;
- vectors: 6;
- dimensions: 768.

The probe ran while the full worker was active, so it includes realistic local contention. It does not use corpus text and should not be interpreted as an exact benchmark for every chunk. It is sufficient to reject the hypothesis that each ordinary six-item embedding request inherently requires 34 seconds.

### 5.5 The pauses are mostly in-flight remote work plus a barrier

The current scheduler implementation proves why nothing else starts during the apparent pause:

1. `RunOnce` leases a fixed slice up to `MaxWorkers` (`scheduler.go:223-275`).
2. It starts one goroutine per leased job (`:282-295`).
3. It calls `workers.Wait()` (`:296`).
4. Only after every job is done does it refresh workflow status and return (`:299-319`).
5. The worker emits its next progress snapshot only on the next loop iteration (`preparation.go:72-89`).

If the embedding finishes in 1.6 seconds but either generation call finishes in 34 seconds, the embedding slot remains unused for roughly 32 seconds. Likewise, if one generation finishes early, no replacement generation is leased until the slower sibling finishes.

This is **head-of-line blocking at a cycle barrier**. It is not an intentional sleep or retry backoff.

## 6. Root causes, ranked

### Root cause 1 — one remote generation call per chunk

The immutable profile uses `batchSize: 1`, producing 1,807 structured generation requests. At two generation completions per roughly 35-second cycle, the expected generation time is approximately:

```text
1,807 requests / 2 requests per cycle * 35 seconds ~= 8.8 hours
```

That estimate closely matches the observed run. The long duration is therefore mathematically consistent with the configured request cardinality and scheduler shape.

Batch size one is not arbitrary: two-chunk requests previously violated response cardinality. Increasing batch size without qualifying the provider would trade duration for correctness failures.

### Root cause 2 — fixed-cycle scheduling wastes free capacity

The global worker count is three, but embedding consumes one slot in almost every cycle. Effective generation concurrency becomes two, despite a generation queue/provider limit of three. More importantly, a finished slot is not replenished until all sibling jobs finish.

The scheduler is concurrency-limited but not work-conserving.

### Root cause 3 — entire plan and source text are duplicated into every operation

Current `batchInput` contains both `Plan` and `Batch`; `embeddingInput` also contains the full `Plan`. The full plan itself contains all 1,807 batches, chunks, and request text. `RunBuilder.Step` serializes each input independently into `ops.input_json` (`scraper/pkg/workflow/package.go:84-116`).

Measured consequences:

- completed operations alone referenced 14.67 GB of `input_json`;
- SQLite main file: 20,808,499,200 bytes;
- SQLite WAL: 20,718,437,672 bytes;
- graph construction: roughly four minutes;
- root filesystem: 94% used at inspection.

This is an accidental quadratic representation:

```text
O(number of operations * size of complete plan)
```

It also persists source text in workflow inputs, violating the declared privacy boundary. This defect is correctness-critical, not merely a performance concern.

### Root cause 4 — progress is tied to cycle completion

The progress emitter is outside `RunOnce`. A 34-second provider call yields a 34-second period with no event even though leases are healthy and work is active. Users see a pause rather than “three operations in flight; oldest 21s.”

This is an observability defect. It makes normal provider latency indistinguishable from a hung worker.

### Root cause 5 — malformed JSON is not classified as retryable

`generation.go` converts a JSON decode error to `RAG_GENERATOR_COMBINED_JSON` (`pkg/ragproviders/geppetto/generation.go:116-123`). The durable executor currently retries provider transport errors and `RAG_COMBINED_RESPONSE_*`, but not this decode code (`workflow.go:139-148`). Twelve operations therefore failed after one attempt and blocked their embeddings and finalizer.

Malformed provider JSON is a provider-response failure, like duplicate/cardinality violations. It should be rejected before persistence and retried within the same bounded policy.

### Root cause 6 — large result duplication

Embedding outputs are persisted both as operation result data and as an artifact. They include chunks, raw representations, derived representations, merged representations, and vectors. Embedding artifacts averaged approximately 110 KB each. This is small compared with the input explosion but still duplicates source text and vectors and increases finalizer read/JSON costs.

### Non-root-causes

The following are not supported as primary causes by current evidence:

- **A fixed scheduler sleep:** the worker directly loops around `RunOnce`; no 30-second sleep exists there.
- **Embedding model latency:** synthetic six-item embedding took 1.64 seconds.
- **researchctl event persistence:** one small event per 34-second cycle is negligible relative to provider time and 20 GB scraper writes.
- **Retry backoff:** most cycles had no retries; failed malformed JSON operations did not retry at all.
- **Insufficient RAM alone:** 46 GiB remained available. Swap occupancy was high, but the snapshot does not prove this workload caused it.

## 7. Why v9 was stopped

The run was stopped after preserving redacted metrics and graphs because:

1. its durable workflow inputs contain source text;
2. its scraper database and WAL consume about 41.5 GB combined;
3. twelve non-retried provider JSON failures already prevent finalization;
4. its evidence cannot satisfy the full-study privacy and completion requirements.

Continuing would spend provider budget without producing an admissible final result. The stopped database remains local for investigation; it must not be published or bundled.

## 8. Proposed target architecture

### 8.1 Compact durable graph with process-local rehydration

Durable inputs should contain identity and references, never source text or full request text.

```go
type ChunkRef struct {
    ID         string `json:"id"`
    TextDigest string `json:"textDigest"`
}

type CombinedPlanSpec struct {
    Node    ragcontract.Node `json:"node"`    // IDs/config only
    Batches []BatchRef       `json:"batches"`
}

type BatchRef struct {
    Index  int        `json:"index"`
    Chunks []ChunkRef `json:"chunks"`
}

type CombinedOpInput struct {
    Identity Identity         `json:"identity"`
    Node     ragcontract.Node `json:"node"`
    Batch    BatchRef         `json:"batch"`
}

type EmbeddingOpInput struct {
    Identity       Identity      `json:"identity"`
    Batch          BatchRef      `json:"batch"`
    CombinedStepID model.OpID    `json:"combinedStepId"`
    Spec           EmbeddingSpec `json:"spec"`
}
```

Process-local dependencies gain a chunk resolver:

```go
type ChunkResolver interface {
    ResolveChunks(ctx context.Context, identity Identity, refs []ChunkRef) ([]ragoperators.Chunk, error)
}
```

The worker builds a map from its verified corpus. Resolution must check all invariants:

```text
for each ref in durable order:
    chunk = corpusByID[ref.ID]
    require chunk exists
    require chunk.Record.TextDigest == ref.TextDigest
    append chunk
require no duplicate IDs
return chunks in durable reference order
```

The combined executor builds request JSON in memory immediately before calling the provider. The request and source text never enter scraper inputs, metadata, events, logs, or artifacts.

### 8.2 Compact outputs

Combined output may retain generated summary/question representations because they are study products, not source prompts. Embedding output should not repeat chunks or raw source representations.

```go
type EmbeddingOutput struct {
    Batch                  BatchRef                     `json:"batch"`
    DerivedRepresentations []ragoperators.Representation `json:"derivedRepresentations"`
    Embeddings             []ragoperators.Embedding      `json:"embeddings"`
    ProviderCall           bool                          `json:"providerCall"`
}
```

At finalization:

1. Resolve chunks from all `BatchRef` records.
2. Reconstruct raw representations deterministically from those chunks.
3. Append generated representations.
4. Validate IDs, cardinality, citation ranges, and ordering.
5. Join embeddings by representation ID.
6. Publish and reopen.

A later optimization can store large vectors once in content-addressed artifacts and keep only artifact ID/digest in operation results. That is not required for the first privacy fix.

### 8.3 Work-conserving scheduler

The production scheduler should maintain a pool of active leases. Whenever one job completes, it should immediately refresh dependencies and lease replacement work if a global and queue slot are available.

```text
initialize active = {}
loop:
    refresh runnable operations

    while active.count < globalLimit:
        candidate = fairQueueSelection()
        job = lease(candidate, transactionalQueuePolicy)
        if no job:
            break
        active[job.id] = startAsync(job)

    if workflow terminal and active empty:
        return

    select:
        case completion = <- completions:
            atomically complete/retry/fail operation
            remove completion.id from active
            refresh workflow/dependents
            emit observer event
            // loop immediately; do not wait for sibling jobs
        case <- progressTicker:
            emit redacted in-flight snapshot
        case <- ctx.Done():
            cancel active jobs; wait; return
```

Transactional queue admission in SQLite remains authoritative, so multiple processes cannot exceed queue limits. The dispatcher is responsible for local work conservation, not correctness of global admission.

### 8.4 Capacity model

Generation and embedding have independent limits. Global capacity must allow both:

```go
generationSlots := configuredGenerationConcurrency // 3
embeddingSlots := 1
localSlots := 1 // finalizer, inactive during provider phase
maxWorkers := generationSlots + embeddingSlots // 4 during preparation
```

The finalizer cannot run until all embeddings succeed, so its queue does not need a simultaneous slot during the provider phase. A global value of four is sufficient.

With a work-conserving dispatcher:

- up to three generation requests remain in flight;
- the embedding slot can process a new six-item batch every ~1.6 seconds whenever dependencies are ready;
- one slow generation does not idle the other generation slots;
- progress heartbeats are independent of completions.

### 8.5 Typed provider-response errors

String matching should be replaced with a typed classification at the provider boundary:

```go
type ProviderResponseError struct {
    Code string
    Err  error // never serialize provider body
}

func (e *ProviderResponseError) Error() string { return e.Code }
func (e *ProviderResponseError) Retryable() bool { return true }
```

Codes include:

- `RAG_GENERATOR_COMBINED_JSON`
- `RAG_COMBINED_RESPONSE_DUPLICATE`
- `RAG_COMBINED_RESPONSE_CARDINALITY`
- `RAG_COMBINED_RESPONSE_MISSING_CHUNK`
- empty summary/question count errors caused by provider output

Configuration, identity, schema-manifest, duplicate durable-input, and local invariant errors remain permanent.

The existing maximum of three attempts remains. Invalid output must never be cached or persisted.

### 8.6 Redacted operation-attempt telemetry

Add an append-only attempt record or scheduler observer event with:

```go
type AttemptSpan struct {
    WorkflowID       string
    OpID             string
    Queue            string
    Kind             string
    Attempt          int
    LeasedAt         time.Time
    StartedAt        time.Time
    FinishedAt       time.Time
    QueueWaitMillis  int64
    RunMillis        int64
    Outcome          string
    ErrorCode        string // no message/body
    CacheHit         *bool
    ProviderCall     *bool
}
```

Never record request bodies, source text, prompts, response bodies, provider headers, endpoint URLs, or credentials.

Progress should report, every 2–5 seconds or on state change:

- committed counts by status;
- in-flight count by queue;
- oldest running age;
- completion rate over a fixed window;
- retries by redacted code.

## 9. Decision records

### Decision: Rehydrate source from process-local verified corpus

- **Context:** Provider execution needs chunk text after restart, but durable inputs must not contain source text.
- **Options considered:** Persist text; encrypt text in SQLite; store filesystem paths; rehydrate by immutable chunk references.
- **Decision:** Persist `ChunkRef` only and resolve from the already verified process-local corpus.
- **Rationale:** This preserves restart semantics and exact identity without adding key management or path-dependent identity.
- **Consequences:** Worker attachment requires the same corpus identity and a resolver. Every resolved chunk must be digest-checked.
- **Status:** proposed.

### Decision: Make scheduler work-conserving instead of increasing only `MaxWorkers`

- **Context:** Raising global capacity from three to four would allow three generation calls plus one embedding, but fixed cycles would still wait for the slowest sibling.
- **Options considered:** Increase `MaxWorkers`; run separate scheduler processes per queue; implement continuous slot replenishment.
- **Decision:** Implement continuous replenishment in scraper, then configure four global slots.
- **Rationale:** It fixes head-of-line blocking generically while preserving queue policy and durability.
- **Consequences:** Scheduler lifecycle/concurrency tests become more important; `RunOnce` should remain deterministic for tests and bounded control paths.
- **Status:** proposed.

### Decision: Keep strict validation and retry provider-originated malformed output

- **Context:** Twelve calls returned non-decodable structured output; prior calls returned duplicate or incomplete items.
- **Options considered:** Accept partial output; fail permanently; retry all errors; retry typed provider-response errors only.
- **Decision:** Retry typed provider-response errors up to three attempts, before persistence.
- **Rationale:** Provider formatting is transient; local identity/configuration errors are not.
- **Consequences:** Attempt history and provider cost must be reported. Exhaustion remains terminal.
- **Status:** proposed.

### Decision: Do not increase combined batch size in the first repair

- **Context:** Larger batches reduce calls but previously violated cardinality.
- **Options considered:** Batch two immediately; dynamic split on failure; remain batch one; qualify a new provider/schema profile.
- **Decision:** Keep batch one for the correctness rerun; investigate larger batches as a separate immutable profile.
- **Rationale:** Scheduler/payload repairs can improve throughput without changing generated-content semantics.
- **Consequences:** The run still requires 1,807 generation calls and may take several hours.
- **Status:** proposed.

### Decision: Treat current v9 as diagnostic evidence only

- **Context:** v9 persisted source text in a 20 GB scraper database and has terminal failed operations.
- **Options considered:** Finish and report with caveats; mutate the database; stop and rerun after repair.
- **Decision:** Stop and preserve only redacted aggregate diagnostics.
- **Rationale:** It cannot satisfy privacy, identity-ledger, and successful-publication requirements.
- **Consequences:** Full evaluation must be rerun from a new immutable workflow identity/state database.
- **Status:** accepted.

## 10. Expected performance after repair

A conservative estimate uses observed provider latency rather than optimistic API claims.

Current generation throughput is about 224 successful operations/hour with two effective generation slots. A work-conserving pool with three generation slots should approach:

```text
224 * (3 / 2) ~= 336 generation operations/hour
1,807 / 336 ~= 5.4 hours
```

This is an estimate, not an SLA. Provider throttling and latency variance may reduce it. The embedding endpoint has enough measured capacity to keep up when continuously replenished:

```text
1.64 seconds per six-item request
~2,195 requests/hour synthetic capacity
required average to match generation ~= 336 requests/hour
```

The compact graph should also eliminate roughly four minutes of graph serialization and tens of gigabytes of write amplification. Exact size acceptance criteria are specified below rather than predicted.

Potential later improvements:

- A qualified two-chunk generation profile could approximately halve generation calls.
- A 12-representation embedding batch could combine two chunks, but embedding is not the dominant path.
- Content-addressed vector artifacts could reduce result duplication.

None should be mixed into the first correctness rerun without a new immutable profile and preflight.

## 11. Intern implementation guide

### Phase 0 — reproduce the evidence safely

1. Read this document and the ticket diary.
2. Run the latency script against a copy or read-only URI.
3. Confirm it emits no `input_json`, source, prompt, vector, endpoint, or header values.
4. Compare `metrics.json` with the checkpoint table above.
5. Inspect the SVG graphs.

Do not open or publish the raw v9 operation inputs. They contain source text.

### Phase 1 — add privacy and size regression tests first

Create an integration test with a tiny corpus containing a unique canary such as `SOURCE_CANARY_NOT_DURABLE`.

Assertions after graph creation and execution:

```text
fresh SQLite main file + WAL must not contain canary bytes
no op input contains requestText or chunk.text
workflow input contains references only
all ChunkRef digests match the process-local corpus
each operation input is below 16 KiB for the fixture
full fixture DB size scales linearly with reference count
```

Use a fresh temporary database because SQLite free pages can retain deleted bytes.

Also test that changing a chunk digest causes resolver failure before provider invocation.

### Phase 2 — introduce compact plan/reference types

Recommended file ownership:

- `internal/preparationworkflow/workflow.go`: durable types and executors;
- new `internal/preparationworkflow/chunk_refs.go`: conversion, resolver, invariant checks;
- `cmd/rag-worker/preparation.go`: process-local corpus resolver closure;
- `internal/preparationworkflow/*_test.go`: redaction, restart, mismatch, and size tests.

Implementation sequence:

1. Add `ChunkRef` and `BatchRef`.
2. Add `CompactPlan(fullPlan)` and verify deterministic order.
3. Change workflow `Input` to use compact batches.
4. Change operation inputs so they do not include the whole plan.
5. Resolve chunks immediately inside each executor.
6. Build provider request text in memory.
7. Remove chunks/raw source from embedding outputs.
8. Reconstruct them in finalization.
9. Run restart/reopen tests with a resolver recreated after process restart.

Do not add a compatibility decoder for the old 20 GB workflow schema. Use a new package/input schema version and a fresh database.

### Phase 3 — namespace operation IDs

The scraper `ops.id` column is globally unique, while RAG currently uses names such as `combined-0000`. A second workflow in one database can collide.

Use deterministic namespaced IDs:

```text
<workflow-id>:combined:0000
<workflow-id>:embedding:0000
<workflow-id>:finalize
```

Prefer fixing `RunBuilder.Step` to namespace human-readable local step names automatically, or define and test one RAG helper. Dependencies and operator retry commands must use the final stored ID.

### Phase 4 — implement continuous scheduling in scraper

Recommended files:

- `scraper/pkg/engine/scheduler/scheduler.go`
- scheduler tests using controllable blocking runners;
- `scraper/pkg/workflow/runtime.go` for a production lifecycle API.

Required tests:

1. **Slot replenishment:** one slow and several fast operations; a new fast operation must start before the slow sibling finishes.
2. **Global limit:** observed active jobs never exceed `MaxWorkers`.
3. **Queue limit:** generation never exceeds three; embedding never exceeds one.
4. **Fairness:** a busy generation queue cannot permanently starve embedding.
5. **Dependency release:** an embedding becomes leaseable immediately after its generation completes.
6. **Cancellation:** context cancellation stops leasing, cancels active runners, and waits for cleanup.
7. **Lease heartbeat:** long operations retain leases.
8. **Multi-process admission:** transactional store limits still hold with two schedulers.
9. **Restart:** expired leases recover without duplicate successful completion.

Keep `RunOnce` unchanged if tests or operator tools rely on its bounded barrier semantics. Add a distinct `RunContinuous` or rework `Run` while documenting the contract.

### Phase 5 — decouple progress from scheduler cycles

In `cmd/rag-worker/preparation.go`, run production scheduling in a goroutine and poll snapshots on a timer, or subscribe to scheduler observer events.

```text
start scheduler
lastEnvelope = none
every 2 seconds:
    snapshot = committed durable snapshot
    envelope = redact(snapshot + in-flight age)
    emit if changed or heartbeat interval elapsed
on terminal:
    emit final envelope
    return scheduler error or success
```

Producer sequence must remain monotonic and committed state must remain the source of truth.

### Phase 6 — add typed response errors and bounded retry

1. Define provider-response error type in an appropriate provider/domain package.
2. Wrap JSON decode and response-shape failures.
3. Update durable executor classification using `errors.As`, not string matching.
4. Retain max attempts three.
5. Add tests proving:
   - invalid first response is not cached or persisted;
   - second valid response succeeds;
   - three invalid responses end terminally;
   - configuration errors do not retry;
   - error bodies are redacted.

### Phase 7 — compact result persistence

First remove source-bearing fields. Then, if database size remains material, store embedding payload once as an artifact and place only this in result data:

```go
type EmbeddingResultRef struct {
    ArtifactID     string
    ArtifactDigest string
    Batch          BatchRef
    Count          int
}
```

Finalizer dependency resolution must verify artifact digest and cardinality before use.

### Phase 8 — bounded preflight

Use the exact production profile and a corpus subset large enough to exercise multiple overlapping cycles—at least 12 chunks.

Acceptance checks:

- generation in-flight reaches three;
- embedding in-flight never exceeds one;
- embedding starts repeatedly while generation calls remain active;
- no source canary exists in SQLite/WAL/artifacts/events;
- malformed provider JSON retries;
- progress heartbeat appears during a deliberately slow request;
- prepared bundle publishes and reopens;
- query path returns ordered citation-bearing results.

### Phase 9 — full rerun and audit

Start a fresh researchctl lab DB and fresh scraper DB. Do not attach to v9.

During the run, capture only redacted metrics:

- per-queue throughput;
- attempt latency percentiles;
- cache/provider call counts;
- retries by code;
- database and WAL size;
- progress-event sequence and cadence.

Before accepting the run, verify publication/reopen, all 148 query traces, result cardinality, citation identity, ordering, metrics, cost/usage, and report artifacts.

## 12. Acceptance criteria

### Correctness and privacy

- No prompt text or source text occurs in workflow inputs, operation inputs, metadata, events, logs, or report output.
- Fresh SQLite main file and WAL pass a source-canary byte scan.
- Every chunk reference is resolved and digest-checked before provider invocation.
- Provider output is validated before cache/result/artifact persistence.
- Publication remains atomic and reopen rebuilds all required indexes.
- Operation IDs cannot collide across workflows in one store.

### Performance

- Graph creation for 1,807 batches completes in under 15 seconds on the current host.
- Scraper main DB plus WAL remains under 1 GB before final publication (initial target; tighten after measurement).
- Generation reaches three concurrent in-flight calls when provider latency permits.
- A free generation slot is replenished without waiting for unrelated embedding or generation siblings.
- Progress heartbeat p95 is under 6 seconds while work is in flight.
- Local embedding remains at one in-flight request unless separately qualified.

### Resilience

- Transport, malformed JSON, duplicate item, and cardinality provider-response failures retry at most three times.
- Permanent identity/configuration errors never retry.
- Attempt history preserves every retry's timing and code without response bodies.
- Cancel/restart does not duplicate successful outputs or publish partial state.

### Validation commands

```bash
GOWORK=off go test ./internal/preparationworkflow ./cmd/rag-worker -count=1
GOWORK=off go test ./pkg/engine/scheduler ./pkg/workflow -count=1
GOWORK=off go test ./pkg/... ./internal/... ./cmd/... -count=1
GOWORK=off go vet ./...
```

Then run the repository's existing lint, typecheck, build, release-snapshot, and CI-equivalent targets.

## 13. Risks and alternatives

### Risk: continuous dispatch changes scheduler semantics

Mitigation: keep transactional leasing authoritative, preserve `RunOnce` for bounded use, and add deterministic blocking-runner tests before using it in RAG.

### Risk: process-local resolver attaches the wrong corpus

Mitigation: workflow identity includes corpus digest; every `ChunkRef` includes text digest; attachment fails on any mismatch.

### Risk: generated derived text may itself be considered sensitive

Current policy forbids prompts and source text. If policy expands to all provider-generated text, store only encrypted/content-addressed artifacts under a separately approved boundary. Do not silently broaden persistence.

### Alternative: simply set `MaxWorkers = 4`

This gives cycles one embedding plus three generations and likely improves generation throughput by roughly 50%. It does not eliminate barriers, does not fix 20 GB/source persistence, and allows a slow sibling to idle slots. It is insufficient alone.

### Alternative: run separate workers per queue

Separate one-operation schedulers could approximate continuous replenishment through transactional queue limits. It complicates lifecycle, progress aggregation, and worker identity. A generic work-conserving scheduler is cleaner.

### Alternative: immediately use two chunks per generation request

This halves call count in theory but previously failed provider cardinality. It requires a separate provider/schema qualification and immutable study identity.

### Alternative: accept malformed JSON and salvage text

Rejected. It weakens schema and cardinality guarantees and can misassociate representations with chunks.

## 14. Open questions

1. Should large embedding vectors remain in scraper SQLite results, move to one content-addressed artifact per operation, or use a dedicated vector artifact store?
2. Should scheduler attempt spans live in the scraper store or be emitted through an append-only observer projection?
3. What explicit global-capacity API best expresses independent queue capacities without summing every queue that can never overlap?
4. Can the generation provider reliably support batch size two under a revised schema, or is one request per chunk a permanent constraint?
5. Should progress heartbeat events be stored every few seconds, or should unchanged heartbeats be throttled to reduce researchctl event count?

None of these questions blocks the compact-input and source-redaction fix.

## 15. File and API reference map

| Concern | File / API |
|---|---|
| Worker durable orchestration | `rag-evaluation-system/cmd/rag-worker/preparation.go:35-114` |
| Durable RAG operation types/executors | `rag-evaluation-system/internal/preparationworkflow/workflow.go:21-220` |
| Combined plan/cache/provider boundary | `rag-evaluation-system/pkg/ragoperators/combined_batch.go:11-121` |
| Embedding planning and validation | `rag-evaluation-system/pkg/ragoperators/embedding_batch.go:12-123` |
| Provider concurrency gates | `rag-evaluation-system/pkg/ragproviders/limit.go:10-78` |
| Structured generation decoding | `rag-evaluation-system/pkg/ragproviders/geppetto/generation.go:35-128` |
| Prepared bundle publication/reopen | `rag-evaluation-system/pkg/ragengine/prepared_store.go:99-220` |
| Step input serialization | `scraper/pkg/workflow/package.go:63-116` |
| Runtime configuration/lifecycle | `scraper/pkg/workflow/runtime.go:45-145`, `:360-405` |
| Fixed-cycle scheduler | `scraper/pkg/engine/scheduler/scheduler.go:223-319` |
| Lease heartbeat | `scraper/pkg/engine/scheduler/scheduler.go:322-390` |
| SQLite dependency transitions | `scraper/pkg/engine/store/sqlite/op_store.go:82-178` |
| External worker NDJSON protocol | `researchctl/pkg/lab/processrunner/runner.go:72-167`, `:177-237` |
| Immutable researchctl run/attempt records | `researchctl/internal/labsqlite/execution.go:41-174` |
| Reproducible latency analysis | ticket `scripts/02-preparation-latency/01-analyze-preparation.py` |
| Synthetic embedding probe | ticket `scripts/02-preparation-latency/02-benchmark-local-embedding.py` |

## 16. References

- `design-doc/01-full-ttc-real-provider-evaluation-study-architecture-and-implementation-guide.md`
- `reference/01-investigation-diary.md`
- `scripts/02-preparation-latency/output/metrics.json`
- `scripts/02-preparation-latency/output/cycles.csv`
- `scripts/02-preparation-latency/output/throughput.csv`
- `scripts/02-preparation-latency/output/cumulative-throughput.svg`
- `scripts/02-preparation-latency/output/interval-throughput.svg`
- `scripts/02-preparation-latency/output/embedding-probe.json`
