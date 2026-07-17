---
Title: RAG laboratory integration architecture and implementation guide
Ticket: RESEARCHCTL-013
Status: active
Topics:
    - architecture
    - experiments
    - implementation-guide
    - researchctl
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/executor.go
      Note: Defines the current executable RAG subset and observation behavior
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/types.go
      Note: Defines the current typed RAG experiment vocabulary being remodelled
    - Path: repo://internal/labsqlite/execute.go
      Note: Owns native run attempt retry cancellation terminal and export orchestration
    - Path: repo://pkg/codesign/labrunner/runner.go
      Note: Reference implementation for a domain runner through ObservationSink
    - Path: repo://pkg/lab/runtime.go
      Note: Defines the shared Runner and ObservationSink integration boundary
    - Path: repo://pkg/lab/types.go
      Note: Defines domain-neutral specification run attempt trace metric artifact and export records
ExternalSources: []
Summary: Intern-oriented architecture, contract, implementation, and validation guide for integrating the TTC RAG domain with the researchctl laboratory kernel.
LastUpdated: 2026-07-16T20:01:27-04:00
WhatFor: Use this guide to implement, review, or continue the RAG integration without conflating RAG domain semantics with laboratory lifecycle and persistence semantics.
WhenToUse: Read before changing the RAG DSL, RAG runner, researchctl laboratory contracts, offline import, or TTC parity tests.
---



# RAG laboratory integration architecture and implementation guide

## Executive summary

This ticket integrates the operational parts of the TTC retrieval-augmented generation laboratory into the domain-neutral research laboratory already implemented in `researchctl`. The integration is intentionally narrow. It is not a general cleanup of `rag-evaluation-system`, it does not require the go-go-parc vault corpus to be implemented, and it does not require every aspirational RAG DSL feature to become executable before the first native run.

The central architectural rule is that the two systems retain different responsibilities. The RAG domain owns the meaning of corpora, chunk sets, retrieval channels, fusion, reranking, evaluation cards, relevance, and retrieval traces. The researchctl laboratory owns execution identity, runs, attempts, retries, terminal lifecycle, event ordering, timestamps, artifact custody, immutable persistence, export, import, and generic querying. The integration succeeds only if this line remains visible in types, package dependencies, tests, and operator commands.

The first walking skeleton will execute the subset already supported by the TTC prototype: raw chunks, BM25 retrieval, vector retrieval, reciprocal-rank fusion, document collapse, optional llama.cpp reranking, and retrieval metrics. Features that are represented by the DSL but are not implemented by the runner—filters, generated summary/question representations, and parent-chunk collapse—must fail capability validation rather than silently degrading.

The implementation proceeds in eight phases. It begins by freezing a versioned RAG payload and executable fixtures. It then extracts a pure public RAG specification and observation-only runner boundary, implements the researchctl adapter, proves parity with the existing 20-card baseline, imports and reruns the 148-card development evidence, and finally documents and hardens the supported path. Every phase has a measurable exit gate in `tasks.md`.

## 1. Audience and reading strategy

This document is written for an engineer or intern who has not previously worked on either repository. Read it in this order:

1. Read Sections 2–5 to learn the vocabulary, repository layout, and current behavior.
2. Read Sections 6–9 to understand the target architecture and API contracts.
3. Read Sections 10–12 before implementing code, because they define runtime flows and invariants.
4. Use Section 15 and `tasks.md` as the implementation sequence.
5. Use Section 16 as the review and test checklist.
6. Read the implementation diary before resuming work after any pause.

Do not begin by moving packages or deleting prototype code. The first goal is to make one RAG specification execute through the shared kernel with byte-verifiable exported evidence. Cleanup follows only after parity is demonstrated.

## 2. System vocabulary

The following terms have precise meanings in this design.

- **Domain:** A scientific or engineering problem family. This ticket adds the `rag-retrieval` domain. `codesign-reference` is the existing example.
- **Domain payload:** Canonical JSON describing RAG-specific execution semantics. It does not contain core run or attempt identity.
- **Execution specification:** The researchctl envelope containing domain, domain schema version, immutable inputs, domain payload, requested measures, and experimental factors.
- **Specification ID:** A content-derived researchctl identifier for the canonical execution identity.
- **Run:** A scientific replicate of one specification. Multiple runs may share one specification.
- **Attempt:** One operational effort to execute a run. Retries create additional attempts, not additional specifications.
- **Runner:** Domain implementation invoked by researchctl for one attempt.
- **Observation sink:** Transactional capability supplied by researchctl for events, metrics, traces, artifacts, and terminal attempt completion.
- **Artifact:** Immutable input or output bytes with digest, size, media type, schema version, and a safe project-local URI.
- **Catalog object:** A RAG-domain object such as corpus snapshot, chunk set, BM25 index, embedding set, representation set, or evaluation dataset.
- **Evaluation dataset:** Immutable corpus-bound query cards and relevance evidence. Candidate and frozen status are scientifically meaningful and must not be conflated.
- **Trace:** Structured per-query execution evidence, including channel hits, fusion, reranking, collapse, hydration, timing, and relevance observations.
- **Provenance:** Non-identity evidence describing adapters, source repositories, prototype fingerprints, import sources, and code revisions.

## 3. Repository map

### 3.1 researchctl

Repository root:

`/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl`

Important packages:

| Path | Responsibility |
|---|---|
| `pkg/lab/types.go` | Domain-neutral persisted and exported records |
| `pkg/lab/runtime.go` | Runner, observation sink, execution options, and runtime contracts |
| `pkg/lab/canonical.go` | Canonical JSON and execution identity hashing |
| `pkg/lab/artifacts.go` | Digesting, safe paths, and artifact verification primitives |
| `pkg/lab/validation.go` | Structural validation of core records |
| `internal/labsqlite/execute.go` | Run/attempt orchestration, retry, timeout, and terminal handling |
| `internal/labsqlite/execution.go` | Transactional observation sink and lifecycle persistence |
| `internal/labsqlite/import.go` | Transactional offline import and conflict handling |
| `internal/labsqlite/query.go` | Run export and generic query reconstruction |
| `pkg/codesign/labrunner/runner.go` | Existing in-process domain-runner example |
| `pkg/codesign/experimentjs/spec_loader.go` | Existing pure JavaScript-to-specification cutover example |

The core contract is already capable of hosting RAG without adding RAG-specific columns. `lab.ExecutionIdentity` has a domain name, domain schema version, immutable inputs, canonical domain config, requested measures, and factors. `lab.Runner` receives `AttemptRequest` and `ObservationSink`. The SQLite implementation allocates all authoritative IDs, timestamps, sequences, ordinals, and terminal records.

### 3.2 rag-evaluation-system

Repository root:

`/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system`

Important packages and evidence:

| Path | Responsibility or evidence |
|---|---|
| `pkg/raglab/types.go` | Current typed RAG experiment model |
| `pkg/raglab/builder.go` | Fluent Go builder, normalization, and structural checks |
| `pkg/raglab/executor.go` | Raw BM25/vector/RRF/reranking execution |
| `pkg/raglab/reranker.go` | Public reranking interfaces and trace types |
| `pkg/raglab/reranker_llamacpp.go` | llama.cpp reranking implementation |
| `pkg/raglab/laboratory.go` | Prototype façade combining validation, persistence, and execution |
| `pkg/raglab/catalog.go` | Catalog lookup and compatibility interface |
| `pkg/raglab/catalog_sqlite.go` | SQLite-backed catalog implementation |
| `pkg/gojamodules/rag/module.go` | `require("rag")` JavaScript API |
| `pkg/gojamodules/rag/typescript.go` | TypeScript declarations for the DSL |
| `internal/experiments/canonical.go` | Prototype canonical JSON/fingerprint implementation |
| `internal/experimentspec/specification.go` | Prototype persisted specification envelope |
| `internal/services/experimentrun/service.go` | Prototype run/event/trace/summary persistence |
| `internal/services/immutableretrieval/` | BM25, vector, RRF, and chunk-hit implementation |
| `examples/rag-lab-js/` | JavaScript specification and execution examples |
| `data/rag-eval.db` | Local prototype catalog and run evidence |
| `ttmp/.../reference/09-ttc-expansion-development-run-results.md` | 148-card development result |
| `ttmp/.../scripts/04-run-immutable-retrieval-traces.go` | Standalone expansion trace producer |
| `ttmp/.../scripts/10-score-expansion-candidate-traces.py` | Standalone expansion scorer |

The prototype has real value: a frozen TTC snapshot, immutable chunk/BM25/embedding objects, typed specifications, real retrieval, reranking, persisted traces, and a working UI. The target design retains those domain semantics while replacing prototype lifecycle and persistence authority with researchctl.

### 3.3 Research report

The reviewed report is:

`/home/manuel/code/wesen/go-go-golems/go-go-parc/Projects/2026/07/16/ARTICLE - Full TTC RAG Laboratory and go-go-parc Corpus Research Report.md`

It is useful background but not an executable contract. In particular, its run-identity wording, grade vocabulary, vault status, and distinction between native runs and standalone expansion artifacts require correction. This ticket uses code and frozen fixtures as authority.

## 4. Current-state architecture

### 4.1 researchctl execution flow

The current shared kernel follows this flow:

```text
SpecificationRecord
      │
      ▼
Laboratory.Execute
      │ persist/reuse specification
      ├── CreateRun                 core allocates run ID and timestamp
      ├── StartAttempt              core allocates attempt ID/index
      ├── Runner.Start
      │      └── ObservationSink    core allocates sequences/ordinals/timestamps
      ├── classify failure/retry
      ├── CloseRun
      └── ExportRun
```

`internal/labsqlite/execute.go` is important because it demonstrates several invariants that the RAG prototype currently lacks:

- A cancelled execution still gets a bounded detached persistence context.
- A runner panic becomes an operational failure rather than corrupting the process state silently.
- A runner that returns without a terminal summary is completed by the core.
- Retries create new attempts under the same scientific run.
- The run selects at most one successful attempt.
- Export is reconstructed from authoritative persisted records.

### 4.2 Current RAG DSL flow

The fluent DSL currently creates `pkg/raglab.ExperimentSpecification` values. In JavaScript, `require("rag")` exposes builders and a laboratory façade. The façade can validate, persist, start, or run an experiment against the prototype SQLite database.

Conceptually:

```text
JavaScript DSL
   │
   ▼
raglab.ExperimentSpecification
   │
   ├── ValidateCompatibility(catalog)
   ├── prototype fingerprint
   ├── prototype CreateSpecification/CreateRun
   └── Executor.Execute
           ├── BM25/vector
           ├── RRF
           ├── optional reranking
           ├── prototype RecordQueryTrace
           └── prototype CompleteRun
```

This combines three concerns that must be separated:

1. Authoring a pure scientific specification.
2. Executing RAG algorithms.
3. Owning durable laboratory lifecycle and storage.

### 4.3 Supported and unsupported RAG behavior

The current executor supports:

- Raw chunk representations.
- One or more BM25/vector channels.
- Query embedding supplied explicitly.
- Weighted reciprocal-rank fusion.
- Document-level collapse.
- Optional reranking supplied explicitly.
- Per-query traces and aggregate MRR/recall-oriented metrics.

The current executor rejects:

- Materialized summary or question representations.
- Parent-chunk collapse.
- Vector execution without an embedder.
- Reranking execution without a reranker.

The current executor accepts filters in the specification but does not apply them to backend calls. This is a correctness bug at the contract boundary. Until filtering is implemented and traced, executable validation must reject every non-empty global or per-channel filter.

### 4.4 Current evidence state

The prototype database currently contains one corpus snapshot, one chunk set, one BM25 artifact, one embedding set, two evaluation datasets, nine experiment specifications, thirteen runs, and 211 query traces. Three runs remain open. Every persisted specification currently references the 20-card `candidate:ttc-baseline-v1` dataset.

The 148-card `candidate:ttc-expansion-v0` dataset is registered, but its measured development result was generated and scored through standalone scripts and JSON artifacts rather than the principal immutable run service. It is valid external evidence and an excellent offline-import fixture. It is not yet evidence that the native shared-kernel runner can execute the expansion dataset.

## 5. Problem statement and scope

### 5.1 Problem

There are currently two laboratories:

- researchctl has strong domain-neutral lifecycle, persistence, artifact, export, and import contracts but no native RAG domain.
- rag-evaluation-system has operational RAG semantics and TTC evidence but weaker and duplicated lifecycle/persistence contracts.

Connecting them by copying database rows or calling the prototype `Laboratory.Run` would preserve the duplication. Reimplementing retrieval in researchctl would fork RAG behavior. Importing current public packages directly is also difficult because exported interfaces reference internal service types and because the runner writes prototype run records itself.

### 5.2 In scope

This ticket includes:

- A new versioned RAG domain payload.
- Pure DSL export into that payload.
- Structural and capability validation.
- Immutable catalog input references and lineage checks.
- A public observation-only RAG execution boundary.
- A researchctl `lab.Runner` adapter.
- Raw BM25/vector/RRF/document-collapse execution.
- Optional existing llama.cpp reranking.
- Per-query traces and required aggregate metrics.
- Verified artifacts where execution consumes or produces files.
- Native run export/import/query behavior.
- Parity against the 20-card baseline.
- Offline import and native rerun of the 148-card development evidence.
- Documentation, examples, tests, and migration notes.

### 5.3 Out of scope for the first exit gate

The following work must not block the walking skeleton:

- Human adjudication and freezing of the 240-card benchmark.
- Holdout evaluation.
- go-go-parc vault ingestion and experiments.
- Summary/question representation materialization.
- Parent-chunk collapse.
- Generation quality evaluation.
- Full UI redesign.
- Repository-wide Biome cleanup unrelated to changed files.
- Destructive deletion of all prototype tables and historical scripts.
- Federation or cross-project artifact catalogs.

These may become later phases or separate tickets after native parity is established.

## 6. Design goals and non-goals

### 6.1 Goals

1. **One lifecycle authority.** Researchctl owns runs, attempts, terminal state, ordering, and timestamps.
2. **Pure domain authoring.** The RAG DSL exports data without creating runs or mutating databases.
3. **Domain-neutral core.** No corpus, chunk, query, rank, relevance, or reranker columns enter the core schema.
4. **Executable honesty.** Unsupported features fail before a run is created when possible.
5. **Immutable lineage.** Every retained RAG catalog input is identified and linked to its parent objects.
6. **Reproducible evidence.** Native exports can be imported into an empty laboratory and reconstructed byte-identically.
7. **Prototype provenance without compatibility debt.** Existing hashes and run IDs are recorded as provenance, not preserved as core identity schemes.
8. **Incremental delivery.** The first supported slice remains intentionally small.

### 6.2 Non-goals

- Making researchctl aware of every RAG table.
- Making the RAG repository depend on researchctl’s SQLite implementation.
- Preserving prototype API behavior solely for compatibility.
- Defining core lifecycle semantics in JavaScript.
- Treating candidate evaluation results as frozen benchmark claims.
- Running unverified mutable artifact paths.

## 7. Target architecture

### 7.1 Component diagram

```text
┌──────────────────────────────────────────────────────────────────────┐
│ Authoring                                                            │
│                                                                      │
│ JavaScript require("rag") ──┐                                       │
│ Go fluent builder ───────────┼──> Pure RAG Specification v1          │
│ JSON fixture/import ─────────┘       (public domain DTO)              │
└──────────────────────────────────────────────┬───────────────────────┘
                                               │ adapt + canonicalize
                                               ▼
┌──────────────────────────────────────────────────────────────────────┐
│ researchctl shared laboratory                                        │
│                                                                      │
│ ExecutionIdentity                                                    │
│  ├── domain = "rag-retrieval"                                       │
│  ├── domainSchemaVersion = "rag-retrieval/v1"                       │
│  ├── inputs = verified manifests/artifacts                           │
│  ├── domainConfig = canonical RAG payload                            │
│  └── requestedMeasures                                               │
│                                                                      │
│ Run → Attempt → transactional ObservationSink → immutable export     │
└──────────────────────────────────────────────┬───────────────────────┘
                                               │ AttemptRequest
                                               ▼
┌──────────────────────────────────────────────────────────────────────┐
│ RAG runner adapter                                                   │
│                                                                      │
│ Resolve inputs → capability check → invoke domain executor           │
│                                                                      │
│ Domain executor emits:                                               │
│  • query-start/query-finish events                                   │
│  • per-query retrieval traces                                        │
│  • aggregate metrics                                                  │
│  • optional trace/artifact files                                      │
│  • terminal attempt summary                                           │
└──────────────────────────────────────────────────────────────────────┘
```

### 7.2 Dependency direction

The preferred dependency direction is:

```text
researchctl RAG adapter ──depends on──> public raglab domain/executor package
researchctl core          ──depends on──> no RAG package
raglab public package     ──depends on──> no researchctl SQLite package
```

The RAG package may define a small domain observer interface using only public DTOs. The researchctl adapter implements that interface by forwarding observations to `lab.ObservationSink`. This avoids making rag-evaluation-system depend on researchctl while still keeping researchctl in control.

A process-protocol runner remains a viable later option if dependency size or fault isolation becomes a problem. It is not required for the first in-process walking skeleton.

### 7.3 Authority matrix

| Concern | RAG domain | researchctl core |
|---|---:|---:|
| Corpus/chunk meaning | owns | opaque input references |
| Retrieval/fusion/reranking | owns | opaque execution config |
| Evaluation relevance semantics | owns | generic metrics/traces |
| Specification canonicalization rules | contributes domain value | owns envelope canonicalization and final ID |
| Run/attempt IDs | no | owns |
| Timestamps/sequences/ordinals | producer values optional | owns recorded values |
| Retry/timeout/cancellation | reports errors/cooperates with context | owns |
| SQLite schema and transactions | no native-run authority | owns |
| Artifact paths/digests | produces bytes and metadata | validates and records custody |
| Export/import | contributes opaque payloads | owns |
| Interpretation/review | domain/UI layer | generic review system later |

## 8. RAG domain contract v1

### 8.1 Proposed public payload

The payload below is an API sketch. Exact field spelling is frozen through JSON Schema and fixtures in Phase 1.

```go
const (
    Domain              = "rag-retrieval"
    DomainSchemaVersion = "rag-retrieval/v1"
    RunnerVersion       = "rag-retrieval-runner/v1"
)

type Specification struct {
    SchemaVersion string              `json:"schemaVersion"`
    Name          string              `json:"name"`
    Dataset       DatasetSelection    `json:"dataset"`
    Representations []Representation  `json:"representations"`
    Retrieval     RetrievalPlan       `json:"retrieval"`
    Metrics       MetricPlan          `json:"metrics"`
    Tags          map[string]string   `json:"tags,omitempty"`
}

type DatasetSelection struct {
    Split string `json:"split"`
}

type Representation struct {
    Name string `json:"name"`
    Kind string `json:"kind"` // rawChunks in v1 execution
}

type RetrievalPlan struct {
    Channels   []Channel      `json:"channels"`
    Fusion     *FusionPlan    `json:"fusion,omitempty"`
    Reranking  *RerankingPlan `json:"reranking,omitempty"`
    Collapse   string         `json:"collapse"`
    Results    int            `json:"results"`
}

type Channel struct {
    Name           string  `json:"name"`
    Backend        string  `json:"backend"` // bm25 or vector
    Representation string  `json:"representation"`
    TopK           int     `json:"topK"`
    Weight         float64 `json:"weight,omitempty"`
}

type FusionPlan struct {
    Kind         string             `json:"kind"` // rrf
    RankConstant int                `json:"rankConstant"`
    Weights      map[string]float64 `json:"weights,omitempty"`
}

type RerankingPlan struct {
    Kind           string `json:"kind"`
    Model          string `json:"model"`
    CandidateCount int    `json:"candidateCount"`
    Results        int    `json:"results"`
}

type MetricPlan struct {
    RelevanceAt string `json:"relevanceAt"`
    RecallAt    []int  `json:"recallAt,omitempty"`
    PrecisionAt []int  `json:"precisionAt,omitempty"`
    NDCGAt      []int  `json:"ndcgAt,omitempty"`
    MRR         bool   `json:"mrr"`
}
```

### 8.2 Immutable inputs

Catalog objects belong in `ExecutionIdentity.Inputs`, not duplicated in `DomainConfig`. The initial roles are:

| Role | Kind | Required | Parent constraint |
|---|---|---:|---|
| `corpus-snapshot` | `rag-corpus-snapshot` | yes | root |
| `chunk-set` | `rag-chunk-set` | yes | belongs to corpus snapshot |
| `bm25-index` | `rag-bm25-index` | conditional | belongs to chunk set |
| `embedding-set` | `rag-embedding-set` | conditional | belongs to chunk set |
| `evaluation-dataset` | `rag-evaluation-dataset` | yes | bound to corpus snapshot |
| `representation-set` | `rag-representation-set` | later | belongs to chunk set |
| `reranker-model` | `model` | when local immutable bytes exist | digest/model identity required |

At least one retrieval input is required. Every channel must resolve to the matching input role. A vector channel requires an embedding set and a query-embedding profile compatible with the stored vectors. A BM25 channel requires a BM25 index.

The domain payload may refer to inputs by role, but it must not repeat mutable local paths or prototype row IDs as authority.

### 8.3 Provenance

Prototype identifiers are useful evidence and belong in `SpecificationRecord.Provenance`:

```json
{
  "adapter": "rag-retrieval-runner/v1",
  "sourceRepository": "rag-evaluation-system",
  "sourceRevision": "baa91cf...",
  "prototypeSpecificationId": "sha256:...",
  "prototypeDatasetId": "candidate:ttc-baseline-v1",
  "dslSchemaVersion": "raglab-experiment/v1"
}
```

Changing provenance alone does not change execution identity unless the referenced code/model is scientifically relevant. Scientifically relevant runner or model versions must be represented in domain config, factors, or immutable input identity.

### 8.4 Requested measures

The first native contract should request only metrics the runner actually computes. Suggested names are explicit and cutoff-qualified:

- `rag.query_count`
- `rag.answerable_query_count`
- `rag.mean_reciprocal_rank`
- `rag.mean_relevant_document_recall_at_10`
- `rag.mean_precision_at_1`
- `rag.mean_precision_at_3`
- `rag.mean_precision_at_10`
- `rag.mean_ndcg_at_10`
- `rag.wall_clock_duration_ms`

Metric values remain canonical JSON. Scalar metrics include numeric projections for generic comparisons. Units should use stable values such as `queries`, `ratio`, and `ms`.

A metric requested as required must be emitted before a successful attempt can complete. This invariant is already enforced by the shared sink and must be covered by RAG integration tests.

### 8.5 Trace shape

One trace is emitted per evaluation card with kind `rag-query-trace/v1`.

```json
{
  "schemaVersion": "rag-query-trace/v1",
  "queryCardId": "ttc-eval-001",
  "query": "...",
  "datasetSplit": "development",
  "channels": [
    {
      "name": "lexical",
      "backend": "bm25",
      "hits": [
        {
          "rank": 1,
          "chunkId": "sha256:...",
          "documentRevisionId": "sha256:...",
          "score": 12.4,
          "title": "...",
          "url": "..."
        }
      ]
    }
  ],
  "fusion": {
    "kind": "rrf",
    "rankConstant": 60,
    "hits": []
  },
  "reranking": null,
  "results": [],
  "relevance": {
    "expectedDocumentRevisionIds": [],
    "firstRelevantRank": 1,
    "relevantDocumentRecallAtResults": 1.0
  },
  "timing": {
    "embeddingMilliseconds": 2,
    "retrievalMilliseconds": 8,
    "fusionMilliseconds": 1,
    "rerankingMilliseconds": 0,
    "totalMilliseconds": 11
  }
}
```

Trace requirements:

- Preserve channel-local ranks and scores.
- Preserve fused and reranked ordering separately.
- Preserve stable chunk and document revision identity.
- Do not use titles or URLs as relevance identity.
- Record the exact final result list used by metric computation.
- Record filter stages once filtering is supported.
- Avoid embedding full chunk text unless required; large text should become an artifact or be hydrated from a verified chunk set.

### 8.6 Events

Events are operational observations, not replacements for traces. Suggested event types:

- `rag.execution.started`
- `rag.query.started`
- `rag.query.completed`
- `rag.reranker.started`
- `rag.reranker.completed`
- `rag.execution.completed`

The runner may provide producer sequence and producer timestamp when meaningful, but researchctl allocates authoritative recorded sequence and timestamp.

### 8.7 Output artifacts

The minimum native run need not duplicate every trace into a file because traces are already persisted. Useful optional artifacts include:

- Canonical RAG specification JSON.
- Aggregate metrics JSON.
- Large query-trace bundle for external analysis.
- Reranker request/response bundle when policy permits.
- Environment/model inventory without secrets.

Every file is written under the provided artifact root using `lab.PrepareArtifactPath`, then recorded through `ObservationSink.RecordArtifact`. The core verifies digest and size before accepting it.

## 9. Validation model

Validation is intentionally layered.

### 9.1 Structural validation

Structural validation is pure and requires no database:

- Schema version is recognized.
- Names and identifiers are non-empty and bounded.
- Representation names and channel names are unique.
- Every channel refers to an existing representation.
- Cutoffs and result counts are positive and bounded.
- Fusion is present when multiple channels require it.
- Fusion weights refer only to declared channels.
- Metric cutoffs are normalized and unique.
- JSON numbers obey canonical safe-number rules.

### 9.2 Capability validation

Capability validation answers whether a specific runner version can execute the specification:

- Only `rawChunks` representation is initially executable.
- Only `bm25` and `vector` backends are executable.
- Only `rrf` fusion is executable.
- Only `none` and `document` collapse are executable initially.
- Any filter is rejected until filtering is enforced.
- A reranking plan requires a configured supported reranker.
- Requested metrics must be implemented.

This layer prevents silent degradation. A capability error should include a stable code, JSON path, and clear message.

### 9.3 Catalog and lineage validation

Catalog validation resolves immutable input manifests and verifies relationships:

```text
corpus snapshot
   ├── chunk set
   │     ├── BM25 index
   │     ├── embedding set
   │     └── representation set (later)
   └── evaluation dataset
```

Validation must prove:

- The chunk set was built from the selected corpus snapshot.
- Every retrieval artifact was built from the selected chunk set.
- The evaluation dataset targets the same corpus snapshot.
- The query embedding profile is compatible with stored vector dimensions and model identity.
- Every file-backed artifact matches digest and size.
- Candidate/frozen status is available for reporting and policy.

Read-only validation must not create databases, migrations, WAL files, directories, or artifacts.

### 9.4 Runtime validation

The runner validates facts available only at execution:

- Artifact bytes can be opened and verified.
- Query embedder and reranker endpoints are reachable when required.
- Returned vector dimensions match the embedding artifact.
- Every trace card belongs to the selected evaluation dataset split.
- Every observed hit resolves to the selected chunk set.
- Context cancellation is honored between expensive operations.

## 10. Public API boundaries

### 10.1 Pure RAG authoring API

The existing builder can remain fluent, but its terminal operation must return a pure public DTO:

```go
builder := raglab.NewExperiment("ttc-raw-hybrid")
builder.
    CorpusRole("corpus-snapshot").
    ChunkSetRole("chunk-set").
    EvaluationRole("evaluation-dataset").
    RawChunks("raw").
    BM25Channel("lexical", "raw", 50).
    VectorChannel("semantic", "raw", 50).
    RRF(60).
    CollapseDocument().
    Results(10)

spec, report := builder.Export()
if !report.OK() {
    return report.Error()
}
```

The JavaScript equivalent should return plain JSON-safe data:

```javascript
const rag = require("rag");

const spec = rag.experiment("ttc-raw-hybrid", e => e
  .representations(r => r.rawChunks("raw"))
  .retrieval(r => r
    .channel("lexical", c => c.bm25().representation("raw").topK(50))
    .channel("semantic", c => c.vector().representation("raw").topK(50))
    .fuse(f => f.rrf().rankConstant(60))
    .collapse("document")
    .results(10))
  .metrics(m => m.recallAt([10]).mrr()))
  .exportSpecification();
```

This operation must not open SQLite, allocate a run ID, call an embedder, or create an artifact.

### 10.2 Domain observer API

To avoid leaking researchctl types into the RAG package, the RAG execution package may define a minimal observer:

```go
type Observer interface {
    Event(context.Context, Event) error
    QueryTrace(context.Context, QueryTrace) error
    Metric(context.Context, Metric) error
    Artifact(context.Context, Artifact) error
}

type Executor interface {
    Execute(context.Context, ExecutionRequest, Observer) error
}
```

The domain executor must not expose prototype `experimentrun.Run`, `SummaryInput`, or other `internal/` service types in this boundary.

### 10.3 researchctl adapter API

The adapter implements `lab.Runner`:

```go
type Runner struct {
    Resolver RAGInputResolver
    Executor ragdomain.Executor
}

func (r *Runner) Start(
    ctx context.Context,
    req lab.AttemptRequest,
    sink lab.ObservationSink,
) error {
    spec, err := DecodeAndValidate(req.Specification)
    if err != nil { return err }

    inputs, err := r.Resolver.ResolveAndVerify(ctx, req.Specification)
    if err != nil { return err }

    observer := NewSinkObserver(sink, req.ArtifactRoot, req.Run.ID, req.AttemptID)
    if err := r.Executor.Execute(ctx, ExecutionRequest{Spec: spec, Inputs: inputs}, observer); err != nil {
        return err
    }

    return sink.CompleteAttempt(ctx, SuccessSummary())
}
```

The adapter translates domain observations, but it does not allocate sequences or write SQLite directly.

### 10.4 Specification constructor

Researchctl needs a constructor analogous to codesign’s `labrunner.Specification`:

```go
func Specification(
    domain ragdomain.Specification,
    inputs []lab.ArtifactRef,
    provenance json.RawMessage,
) (lab.SpecificationRecord, error)
```

It performs:

1. Structural validation.
2. Capability validation for the selected v1 contract.
3. Canonical JSON encoding of the domain payload.
4. Requested-measure derivation.
5. Core `ExecutionIdentity` construction.
6. Core `ExecutionID` hashing.
7. Display labels and provenance assembly.

## 11. Runtime flows

### 11.1 Native execution

```text
1. Operator loads project and RAG program/specification.
2. DSL exports pure RAG Specification v1.
3. Adapter stages or resolves immutable input manifests.
4. Adapter constructs researchctl SpecificationRecord.
5. Laboratory persists/reuses specification.
6. Laboratory creates a new scientific run.
7. Laboratory creates attempt 1.
8. Runner resolves and verifies catalog inputs.
9. For each selected evaluation card:
   a. emit query-start event
   b. execute each retrieval channel
   c. fuse channel results
   d. collapse documents if requested
   e. rerank if requested
   f. compute per-query relevance observations
   g. emit one query trace
   h. emit query-complete event
10. Runner emits required aggregate metrics.
11. Runner records optional artifacts.
12. Runner completes the attempt.
13. Core validates required metrics/artifacts and closes the run.
14. Core exports canonical run evidence.
```

### 11.2 Failure and cancellation

```text
runner error/panic/context cancellation
             │
             ▼
researchctl orchestration classifies outcome
             │
             ├── detached bounded terminal persistence
             ├── complete current attempt
             ├── optionally create retry attempt
             └── close run when attempts exhausted/cancelled
```

The RAG runner should return errors rather than attempting to close the run itself. If it has already emitted partial traces, those remain immutable evidence on the failed attempt.

### 11.3 Offline import of expansion evidence

The standalone expansion artifacts are imported as external evidence:

```text
candidate dataset manifest
+ trace JSON
+ metrics JSON
+ source revision/provenance
             │ transform once
             ▼
researchctl-run-export/v1
  source.namespace = "rag-eval-ttc-expansion-v0"
  source.externalRunId = stable artifact identifier
             │
             ▼
transactional import → verify → re-export byte-identically
```

The imported run must state that it was externally produced. It must not claim a native researchctl runner or attempt environment. A later native rerun gets a distinct run ID under the equivalent remodelled specification.

### 11.4 Parity comparison

Parity is evaluated at multiple levels:

1. Same evaluation card IDs and selected split.
2. Same channel hit identities and ranks, subject to documented backend determinism.
3. Same fused result identities and ordering.
4. Same reranked ordering when model/server determinism allows it.
5. Same per-query first relevant rank and recall.
6. Same aggregate metrics within explicit tolerance.
7. Same immutable input identities.

A parity discrepancy becomes a trace-level investigation, not a rounded aggregate-metric exception.

## 12. Storage and artifact rules

### 12.1 Project-local storage

Native RAG runs use the existing project-local laboratory:

```text
<project>/.researchctl/
  lab.sqlite
  artifacts/
    inputs/
    runs/<run-id>/<attempt-id>/
```

The RAG runner receives only the artifact root and safe relative URIs. It does not invent an alternate `data/artifacts` root for native runs.

### 12.2 Input manifests versus large artifacts

Small canonical manifests should be staged as verified files or represented directly as immutable input metadata. Large indexes and model files require file/tree digests. A logical prototype fingerprint over chunk IDs is not sufficient proof that a Bleve directory on disk remains unchanged.

Directory artifacts use `researchctl-artifact-tree/v1`. Entries are sorted by normalized relative path and include per-file digest and size. Verification rejects traversal, symlinks where prohibited, and bytes that do not match the recorded manifest.

### 12.3 SQLite policy

No RAG-specific table is required in the core. Domain-specific objects are represented through:

- Core specification JSON.
- Generic input artifact references.
- Generic event, trace, metric, and artifact records.
- Optional RAG-side catalog database opened read-only by the resolver during the transition.

A later native catalog may be designed separately. The first runner can resolve the frozen TTC catalog through a read-only adapter while copying required immutable bytes into project custody.

## 13. Security and operational constraints

- Treat corpus text, query cards, model output, and reranker responses as untrusted data.
- Never interpolate query text into SQL or shell commands.
- Do not persist secrets, bearer tokens, SSH configuration, or endpoint credentials in specification identity or environment JSON.
- Redact environment metadata before recording it.
- Resolve artifact paths through researchctl safe-path functions.
- Require explicit network configuration for embedders and rerankers.
- Bound query count, top-k values, trace size, and artifact size.
- Check `ctx.Err()` between cards and expensive channel/reranker calls.
- Do not mutate the source TTC catalog in read-only validation or execution resolution.
- Reject unsupported schemas and unknown executable enum values.

## 14. Architecture decisions

### Decision 1: researchctl owns lifecycle and persistence

- **Context:** Both repositories currently contain run persistence, but only researchctl has the required attempt, retry, cancellation, import, and artifact guarantees.
- **Options considered:** Keep dual stores; copy RAG rows into researchctl; make RAG write researchctl SQLite directly; route RAG execution through `ObservationSink`.
- **Decision:** Route native RAG execution through `ObservationSink`; researchctl is the sole lifecycle and persistence authority.
- **Rationale:** This preserves domain-neutral core semantics and avoids another partially compatible run model.
- **Consequences:** Prototype RAG run services remain historical/import sources, not native authority. The adapter must translate traces and metrics.
- **Status:** accepted

### Decision 2: the RAG DSL is an authoring frontend

- **Context:** The DSL currently exposes validation, persistence, and execution through one façade.
- **Options considered:** Preserve the façade; replace the DSL; extract a pure export terminal operation.
- **Decision:** Retain fluent authoring but make the integration boundary a pure exported specification.
- **Rationale:** Existing scripts remain useful while side effects and runtime ownership become explicit.
- **Consequences:** Some current methods will be deprecated or removed after native parity. DSL expansion is not required for integration.
- **Status:** accepted

### Decision 3: remodel rather than preserve prototype identity

- **Context:** The prototype and researchctl canonicalization/identity schemes differ.
- **Options considered:** Preserve prototype hashes as specification IDs; add compatibility aliases; compute researchctl identity and preserve old hashes as provenance.
- **Decision:** Compute researchctl identity from the remodelled envelope and store prototype hashes only as provenance.
- **Rationale:** One identity scheme is easier to verify and avoids inheriting prototype canonicalization constraints.
- **Consequences:** Equivalent prototype/native configurations have different IDs but explicit provenance links.
- **Status:** accepted

### Decision 4: begin with the proven executable subset

- **Context:** The DSL models filters and representations that the runner does not execute.
- **Options considered:** Implement all features first; silently ignore unsupported values; reject unsupported features and add them incrementally.
- **Decision:** Reject unsupported features and integrate the proven raw retrieval subset first.
- **Rationale:** Scientific specifications must describe actual behavior.
- **Consequences:** Some existing plans fail earlier. This is an intentional hard cutover, not a compatibility regression to hide.
- **Status:** accepted

### Decision 5: use public domain DTOs and an observer boundary

- **Context:** Current public RAG APIs leak internal experiment-run service types, making external integration brittle.
- **Options considered:** Import internal types indirectly; duplicate retrieval in researchctl; subprocess immediately; expose pure public DTOs and observer callbacks.
- **Decision:** Extract public DTOs and an observation-only executor; use an in-process adapter initially.
- **Rationale:** It minimizes behavior duplication while keeping storage ownership separate.
- **Consequences:** A small coordinated change in rag-evaluation-system is required. Process isolation can be added later.
- **Status:** accepted

### Decision 6: import expansion evidence before claiming native execution

- **Context:** The 148-card development result exists as standalone JSON, not a native persisted run.
- **Options considered:** Ignore it; label it as native retroactively; import it honestly and then rerun.
- **Decision:** Import it with external provenance, then execute a distinct native run.
- **Rationale:** This preserves evidence without rewriting history.
- **Consequences:** Reports and UI must distinguish imported and native runs.
- **Status:** accepted

### Decision 7: keep benchmark adjudication separate from kernel integration

- **Context:** TTC candidate data is useful, but human adjudication and holdout freezing remain incomplete.
- **Options considered:** Block integration on benchmark completion; treat candidate metrics as final; integrate using candidate status and preserve that status.
- **Decision:** Integrate with explicit candidate status; benchmark governance continues separately.
- **Rationale:** Kernel correctness and scientific-label maturity are different work streams.
- **Consequences:** Native runs remain provisional until the benchmark is frozen.
- **Status:** accepted

### Decision 8: do not implement the vault in this ticket

- **Context:** Vault work currently consists mainly of inclusion/exclusion design.
- **Options considered:** Build both corpora together; use the vault as a second acceptance test; defer it.
- **Decision:** Defer vault implementation until TTC native execution is stable.
- **Rationale:** The TTC corpus already provides real immutable artifacts and expected results.
- **Consequences:** The architecture must remain corpus-neutral, but no vault-specific code is required.
- **Status:** accepted

## 15. Implementation phases

The authoritative checkbox ledger is `tasks.md`. This section explains intent and ordering.

### Phase 0 — Baseline, ticket, and contract evidence

Create the ticket artifacts, capture source revisions and current tests, repair the cross-workspace Go version, and freeze representative prototype specifications/traces. The exit gate requires reproducible baseline evidence and clean documentation validation.

### Phase 1 — Freeze RAG domain contract v1

Define JSON Schemas, Go DTOs, canonicalization vectors, measure contracts, trace fixtures, lineage rules, capability errors, and a prototype-to-target mapping. Nothing executes yet. The exit gate is a pure, deterministic, independently testable contract.

### Phase 2 — Extract truthful RAG authoring and execution boundaries

In rag-evaluation-system, separate pure specification export from persistence. Add public domain observer/executor DTOs and remove internal service types from the integration boundary. Reject unsupported executable features. Preserve existing prototype behavior only where it does not compromise the new contract.

### Phase 3 — Implement the researchctl RAG domain adapter

Add `pkg/rag/spec`, `pkg/rag/labrunner`, and focused tests. Construct core specifications, resolve verified inputs, translate observations, stage output artifacts, and register the runner without adding RAG vocabulary to core packages.

### Phase 4 — Native TTC walking skeleton and parity

Run the 20-card raw BM25, vector, and RRF configurations through researchctl. Compare query-level traces and aggregate metrics to prototype evidence. Prove cancellation, failure, required-measure, artifact, export, import, and empty-database reconstruction behavior.

### Phase 5 — Expansion evidence import and native rerun

Transform the 148-card standalone trace/metrics artifacts into a canonical external run export, import it, and rerun the candidate dataset natively. Document every discrepancy and retain candidate status.

### Phase 6 — Operator surface and documentation

Add CLI/JavaScript examples, status/query documentation, report corrections, and generic trace inspection. Avoid bespoke UI panels until generic trace/metric views are sufficient.

**Completed outcome:** embedded Glazed help now provides a user tutorial, API reference, and operator playbook; the pages are mirrored into the xgoja provider distribution. README and pure specification/input examples cover the CLI. Generic run-list output exposes native/imported origin, source namespace, and candidate/frozen/unknown evaluation status. The reviewed TTC/vault report now corrects snapshot size, identity, grade, filter, expansion provenance, UI path, and vault-status claims. RESEARCHCTL-012 Phase 3 is closed, with prototype deletion explicitly moved to this ticket's Phase 7.

### Phase 7 — Hardening and handoff

Run race/static/security checks, remove superseded temporary adapters, document retained prototype boundaries, validate docmgr, upload final docs, and leave a continuation-ready diary.

**Completed outcome:** both repositories pass workspace-native full tests, targeted race tests, vet, and full pinned linters. Canonicalization and run-export fuzz targets pass; read-only catalog bytes remain unchanged; worker stderr is redacted; reranker URLs reject embedded credentials; and fresh Phase 4/5 acceptance still has zero blocking discrepancies. The prototype JavaScript/database/API lifecycle and fingerprint authority were deleted after parity review. Historical immutable artifact services and migration tables remain domain catalog history, while researchctl is the only supported native execution lifecycle. See `analysis/03-phase-7-hardening-cleanup-and-handoff.md` for the complete authority map, storage measurements, isolation decision, and handoff.

## 16. Testing and acceptance strategy

### 16.1 Unit tests

- Domain payload normalization and structural validation.
- Capability validation for every supported/unsupported enum.
- Input-role and lineage validation.
- Requested-measure derivation.
- Trace translation.
- Adapter error and context propagation.
- Artifact URI/path safety.
- Prototype fingerprint provenance handling.

### 16.2 Contract tests

- Golden canonical JSON.
- Golden execution specification ID.
- Golden query trace.
- Golden run export digest.
- Duplicate-key, Unicode, safe-integer, and number-format vectors.
- Unknown schema rejection.
- Read-only validation side-effect test.

### 16.3 Integration tests

- BM25-only native run.
- Vector-only native run with deterministic embedder.
- Two-channel weighted RRF run.
- Optional deterministic fake reranker run.
- Runner error after partial traces.
- Context cancellation during a card.
- Retry with failed then successful attempt.
- Required metric omission rejection.
- Post-terminal observation rejection.
- Artifact corruption rejection.

### 16.4 Parity tests

- Card selection parity.
- Channel rank parity.
- Fusion parity.
- Metric parity.
- Reranker candidate and final-rank parity where deterministic.
- Explicit tolerance and rationale for floating-point/model-server variation.

### 16.5 End-to-end acceptance

The Phase 4 acceptance script must:

```text
1. Create a temporary researchctl project.
2. Stage frozen TTC input manifests/artifacts.
3. Export/load one pure RAG specification.
4. Execute through the shared laboratory.
5. Assert one run and one successful attempt.
6. Assert required metrics and 20 query traces.
7. Verify every recorded artifact.
8. Export canonical run JSON.
9. Import into a fresh empty project database.
10. Re-export and compare canonical bytes.
11. Run read-only status/query commands.
12. Confirm no unexpected source-catalog mutation.
```

### 16.6 Validation commands

Expected commands evolve with implementation, but the final suite includes:

```bash
# researchctl
GOWORK=off go test ./... -count=1
GOWORK=off go test -race ./internal/labsqlite ./pkg/rag/...
go vet ./...
golangci-lint run

# rag-evaluation-system
GOWORK=off go test ./pkg/raglab ./pkg/gojamodules/rag ./pkg/xgoja/providers/rag -count=1
GOWORK=off go test ./... -count=1
pnpm --dir web typecheck
pnpm --dir packages/rag-evaluation-site typecheck
pnpm --dir packages/rag-evaluation-site test:focused

# docs and hygiene
docmgr doctor --ticket RESEARCHCTL-013 --stale-after 30
git diff --check
```

Workspace-mode Go tests must also pass after the parent `go.work` version is aligned.

## 17. Migration and compatibility guidance

This ticket prefers a coherent cutover over compatibility shims.

- Existing prototype run rows remain readable historical evidence.
- Existing run IDs are not reused as researchctl run IDs.
- Existing specification fingerprints are provenance values.
- Existing expansion trace JSON is imported, not rewritten in place.
- Existing DSL scripts may gain a pure export path; scripts that directly invoke prototype persistence are migrated deliberately.
- The new native path must not dual-write to both databases.
- Prototype façade and service deletion occurs only after native parity and documentation are complete.
- If an old script requests an unsupported executable feature, it should receive a precise error rather than fallback behavior.

## 18. Risks and mitigations

### Risk: dependency coupling between repositories

The in-process adapter may pull substantial RAG dependencies into researchctl. Keep the interface narrow and measure binary/build impact. If coupling becomes unacceptable, preserve the same payload and observation contracts behind a subprocess runner.

### Risk: artifact formats are not fully portable

Bleve indexes and embedding stores may depend on implementation versions or host assumptions. Record implementation/version metadata and verify actual bytes. Rebuild from chunk manifests when portability cannot be guaranteed.

### Risk: prototype/native metric disagreement

The standalone expansion scorer and native runner may define denominators or collapse order differently. Compare query-level evidence, document formulas, and freeze one definition in the v1 contract.

### Risk: network model nondeterminism

Ollama and llama.cpp services may change model files or server behavior. Record model digest where possible, endpoint implementation/version, parameters, and deterministic settings. Treat unverifiable remote model identity as an explicit limitation.

### Risk: large traces and database growth

A 148-card run with multi-channel candidates can be large. Bound top-k and trace payloads, store large bundles as verified artifacts when appropriate, and keep summary metrics queryable.

### Risk: source repository drift

The RAG repository may evolve while integration is in progress. Record source commits in diary steps and fixtures. Re-run characterization before replacing prototype paths.

## 19. Alternatives considered

### Copy prototype SQLite tables into researchctl

Rejected because it imports RAG vocabulary and prototype lifecycle constraints into the core. It would also make future domains require bespoke migrations.

### Keep two native run stores and synchronize them

Rejected because dual writes create ambiguous authority and failure recovery. An imported historical run is acceptable; two simultaneous authoritative stores are not.

### Reimplement retrieval inside researchctl

Rejected because it duplicates operational RAG behavior and would quickly diverge from the TTC prototype.

### Block until every RAG feature and benchmark is complete

Rejected because it combines architecture integration with open-ended research. The proven subset is sufficient to validate the shared kernel.

### Use a subprocess protocol immediately

Deferred, not rejected. A subprocess improves isolation and language independence, but the first goal is contract correctness and parity. The public payload/observer design should permit a later process boundary.

### Preserve prototype IDs as core IDs

Rejected because the canonicalization schemes and envelopes differ. Provenance links are explicit and safer than identity aliases.

## 20. Open questions

These questions must be resolved in the indicated phases:

1. Which exact RAG package owns the public v1 DTO: a new `pkg/ragdomain`, a cleaned `pkg/raglab`, or a separate small module? Resolve in Phase 1/2.
2. Should large Bleve artifacts be copied into project custody or rebuilt from verified manifests for each environment? Resolve before Phase 4.
3. Which embedding/model fields are scientifically identity-bearing versus environment provenance? Freeze in Phase 1.
4. Are reranker model bytes locally digestible, or must model identity be represented as provider/name/revision plus limitation? Resolve before native reranker parity.
5. Should one query trace be one generic trace record or a per-query artifact plus compact trace index? Benchmark size in Phase 4.
6. What numerical tolerance is acceptable for vector/reranker parity? Define from deterministic and real-provider characterization.
7. When should the old RAG laboratory façade be deleted? Not before Phase 5 parity and migration documentation.

## 21. Intern implementation checklist

Before editing code:

- Read this document and the diary.
- Confirm both repositories are clean.
- Record both Git revisions.
- Run baseline tests with exact commands.
- Identify the current phase and its unchecked tasks.
- Do not begin a later phase before the current exit gate is checked or explicitly waived in the diary.

For every implementation step:

- Make the smallest coherent code change.
- Add or update focused tests.
- Run formatting and focused tests before broad tests.
- Record exact failures in the diary.
- Commit code separately from diary bookkeeping when practical.
- Relate every materially changed file to the focused document.
- Update task status and changelog with the commit hash.

Before claiming a phase complete:

- Run its acceptance checks.
- Confirm no unsupported feature silently degrades.
- Confirm the working trees contain no accidental generated files.
- Review the exported evidence, not only test exit codes.
- Check the phase exit-gate task last.

## 22. File reference index

### researchctl source

- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/types.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/runtime.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/canonical.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/artifacts.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/validation.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/internal/labsqlite/execute.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/internal/labsqlite/execution.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/internal/labsqlite/import.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/codesign/labrunner/runner.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/codesign/experimentjs/spec_loader.go`

### rag-evaluation-system source

- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/types.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/builder.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/executor.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/laboratory.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/catalog.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/reranker.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/gojamodules/rag/module.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/services/experimentrun/service.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/services/immutableretrieval/bm25.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/experimentspec/specification.go`

### evidence and ticket docs

- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/design-doc/01-cross-purpose-research-laboratory-architecture-and-implementation-guide.md`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/reference/02-phase-0-contract-freeze.md`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/ttmp/2026/07/13/RAGEVAL-TTC-LAB-001--ttc-rag-laboratory-baseline-and-immutable-experiment-runs/reference/09-ttc-expansion-development-run-results.md`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/ttmp/2026/07/16/RAGEVAL-REPORT-001--full-ttc-rag-laboratory-and-go-go-parc-corpus-research-report/index.md`
- `/home/manuel/code/wesen/go-go-golems/go-go-parc/Projects/2026/07/16/ARTICLE - Full TTC RAG Laboratory and go-go-parc Corpus Research Report.md`

## 23. Definition of done

This ticket is complete when:

- A pure versioned RAG payload is frozen and canonicalized.
- The RAG DSL exports that payload without side effects.
- Unsupported executable features fail explicitly.
- The RAG executor emits observations without owning run persistence.
- Researchctl executes TTC RAG through `lab.Runner` and `ObservationSink`.
- Catalog lineage and artifact bytes are verified.
- A 20-card native run matches documented prototype behavior.
- A native run exports, imports into an empty database, and re-exports byte-identically.
- The 148-card external evidence is imported honestly and rerun natively.
- Candidate versus frozen benchmark status remains visible.
- Generic queries expose attempts, traces, metrics, and artifacts.
- Tests, diary, task ledger, changelog, and operator documentation are current.
- Both repositories pass their agreed validation suites.
- Final documentation is delivered to reMarkable.
