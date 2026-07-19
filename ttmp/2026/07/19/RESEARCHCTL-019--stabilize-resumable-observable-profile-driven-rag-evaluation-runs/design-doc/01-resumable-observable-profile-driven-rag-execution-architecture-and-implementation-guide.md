---
Title: Resumable observable profile-driven RAG execution architecture and implementation guide
Ticket: RESEARCHCTL-019
Status: active
Topics:
    - researchctl
    - rag
    - evaluation
    - architecture
    - implementation-guide
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/code/wesen/go-go-golems/pinocchio/pkg/cmds/profilebootstrap/engine_settings.go
      Note: |-
        Canonical Pinocchio base-plus-profile settings merge
        Canonical Geppetto profile settings merge pattern
    - Path: abs:///home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/processrunner/runner.go
      Note: |-
        NDJSON worker protocol ingestion and durable observation recording
        NDJSON event persistence and terminal attempt lifecycle
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/engine.go
      Note: |-
        Study query loop, prepared values, traces, metrics, and operator events
        Query loop, observations, and in-memory prepared values
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/prepared.go
      Note: Current process-local prepared corpus API
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go
      Note: |-
        Representation generation, cache lookup, and current concurrency implementation
        Representation generation, cache identity, and unsafe concurrency under stabilization
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/provider_set.go
      Note: |-
        Real-provider configuration and Geppetto profile resolution
        Provider profile resolution and runtime construction
ExternalSources: []
Summary: Evidence-backed stabilization plan for safe provider profiles, bounded concurrency, durable checkpoints, live progress, canonical bounded benchmarks, and trustworthy runtime estimates.
LastUpdated: 2026-07-19T18:40:54-04:00
WhatFor: Orient and guide an engineer implementing reliable long-running RAG studies before the full TTC evaluation is resumed.
WhenToUse: Read before modifying provider loading, representation generation, cache identity, progress events, checkpointing, study execution, or benchmark tooling.
---


# Resumable observable profile-driven RAG execution architecture and implementation guide

## 1. Executive summary

The RAG evaluation system can execute the complete retrieval pipeline—corpus preparation, multi-representation indexing, retrieval, fusion, reranking, and grounded answer generation—under researchctl custody. It has also demonstrated real provider connectivity for Ollama embeddings, a llama.cpp BGE reranker, and Geppetto-backed generation. The next obstacle is not basic provider connectivity. The obstacle is operational reliability for studies that may run for minutes or hours.

Recent attempts exposed five coupled problems:

1. Provider profiles, RAG model manifests, and actual request models can disagree.
2. Concurrent representation generation was introduced without race-safe accounting or structured cancellation.
3. The filesystem cache helps repeated generation calls, but does not constitute study-level resume.
4. Progress events are too coarse to explain a long corpus-preparation stage.
5. Ad hoc benchmark corpora and product plans violated canonical artifact contracts, so their timings could not safely predict a full study.

This ticket stabilizes those boundaries before RESEARCHCTL-016 resumes. The target is a system where an operator can select Geppetto/Pinocchio profiles, prove the resolved provider identity, run no more than three simultaneous GLM requests, interrupt and resume bounded work, observe progress and ETA, and obtain a defensible full-run estimate from a canonical ten-document/ten-query benchmark.

The central architectural move is to split execution into two durable phases:

- **Corpus preparation:** build and persist canonical representations, embeddings, and index artifacts keyed by corpus, pipeline, model, prompt, schema, and effective profile fingerprints.
- **Query evaluation:** process independently checkpointed queries against a prepared corpus artifact, emitting durable progress, traces, metrics, and answers.

This design preserves researchctl custody. Provider secrets remain host-side. No fixture fallback is added. Unknown provider cost remains absent. Models are not silently substituted. Every cache or checkpoint hit must be attributable to the exact effective identity that created it.

## 2. Audience and learning goals

This guide is written for an intern who knows Go and basic RAG concepts but has not worked in this codebase. After reading it, the engineer should be able to:

- explain the difference between a source record, chunk, representation, embedding, index, and query trace;
- trace a study from JavaScript compilation through researchctl and `rag-worker`;
- explain why Geppetto engine profiles and RAG model manifests are complementary rather than interchangeable;
- identify what is cached today and what is lost on interruption;
- implement bounded concurrency without races or unbounded goroutine creation;
- emit progress without writing concurrent NDJSON frames;
- design checkpoint keys that prevent stale cross-model reuse;
- build a canonical bounded benchmark instead of hand-writing artifact JSON;
- derive a full-study ETA from measured cold and warm phases.

## 3. Scope

### 3.1 In scope

- Restore a clean study configuration after accidental local overwrites.
- Repair or revert the unsafe representation concurrency committed in `b06d8d6`.
- Resolve generation, embedding, and reranking through Geppetto engine profiles.
- Load `~/.config/pinocchio/profiles.yaml` as the default registry source, with an explicit override.
- Validate exact agreement among profile engine, model manifest, and request model.
- Configure bounded provider concurrency, including a hard maximum of three concurrent GLM requests.
- Make generation usage aggregation race-free.
- Add durable, human-readable progress events and an operator-facing progress view.
- Extend cache identity to effective provider settings.
- Persist prepared corpus state and completed query checkpoints.
- Build a canonical ten-document/ten-query benchmark fixture derived from TTC lineage.
- Benchmark cold, warm, interrupted, and resumed runs under a four-minute cap.
- Produce a defensible estimate before authorizing the full 148-query study.

### 3.2 Out of scope

- Tuning retrieval quality or fusion weights.
- Ingesting the Obsidian vault (RESEARCHCTL-017).
- Declaring benchmark-quality results; all runs remain candidate-only with `benchmarkClaim: false`.
- Provider retries or fallback models.
- Distributed execution across multiple machines.
- Resolving arbitrary Obsidian or TTC content quality issues.

## 4. System vocabulary

### Source record

A source record is the canonical input document unit consumed by the RAG pipeline. TTC records represent transcript-like documents. A source record carries text and source identity.

### Chunk

A chunk is a bounded segment derived from a source record or unit. The real-provider pipeline currently uses recursive rune chunking with a maximum size of 1,200 runes.

### Representation

A representation is a retrieval-oriented view of a chunk. The pipeline creates:

- `raw`: source chunk text;
- `summary`: a generated structured summary;
- `question`: generated questions likely to retrieve that chunk.

All representations refer back to a parent chunk. A representation is not independent evidence. Only hydrated source chunks may support citations.

### Embedding

An embedding is a vector generated from one representation. Its record points to the representation ID and model manifest digest.

### Prepared corpus

A prepared corpus is the query-independent result of static pipeline nodes: chunks, representations, embeddings, and indexes. Today `ragengine.Prepared` owns this state in memory. This ticket makes a serializable form durable.

### Study cell

A study cell is one expanded combination of variant and factor values. A canonical execution specification is wrapped for each cell and submitted to researchctl.

### Attempt

A researchctl attempt is one worker process execution for a run. Observation frames are recorded while it runs. The attempt succeeds only after a terminal `complete` frame.

### Cache versus checkpoint

- A **cache** memoizes a pure operation and may be discarded without changing correctness.
- A **checkpoint** records completed workflow progress so execution can resume without repeating accepted work.

Generation cache entries are not query checkpoints.

## 5. Current architecture

### 5.1 End-to-end control flow

```text
study-full.js + inputs.json
          |
          v
rag-eval study run
  - load JavaScript study
  - resolve TTC catalog inputs
  - expand study cells
  - wrap canonical specification
          |
          v
researchctl experiment execute-spec
  - create run + attempt
  - launch configured worker process
  - send one canonical request on stdin
          |
          v
rag-worker
  - load host-only provider configuration
  - resolve profiles/manifests/schemas/cache
  - validate corpus and dataset lineage
  - execute entire dataset
          |
          v
ragengine.Engine.Execute
  first query:
    static corpus preparation + query nodes
  later queries:
    reuse in-memory static values + query nodes
          |
          v
NDJSON observation frames
  event / trace / metric / artifact / complete
          |
          v
researchctl ledger + artifact store
```

The study CLI loops over expanded cells and calls `ExecuteSpecification` synchronously (`cmd/rag-eval/cmds/study/command.go:139-168`). `ExecuteSpecification` invokes `researchctl experiment execute-spec` and waits for combined output (`pkg/researchctladapter/run.go:144-190`). This explains why the current CLI does not naturally display live progress even though the worker protocol supports event frames.

### 5.2 Researchctl worker protocol

The process runner sends one request on stdin and scans NDJSON frames from stdout (`researchctl/pkg/lab/processrunner/runner.go:83-137`). Each event, trace, metric, and artifact frame is immediately dispatched to the observation sink (`runner.go:177-220`). A terminal `complete` frame is still required before the attempt is completed (`runner.go:150-167`).

This separation is useful:

- researchctl already records incremental observations;
- the worker can emit progress without changing the protocol version;
- an operator-facing command can follow stored events while a run remains active.

The protocol is single-writer by construction: the worker owns one JSON encoder on stdout (`cmd/rag-worker/main.go:54-74`). Any concurrent operator progress must therefore be routed to one serialization goroutine or protected by a strict encoder lock.

### 5.3 Engine query loop and prepared values

`Engine.Execute` computes static node IDs, runs the first query, and retains selected static outputs in an in-memory map (`pkg/ragengine/engine.go:93-120`). Subsequent queries skip static nodes (`engine.go:109-119`). This is efficient during one process lifetime but is not durable.

The explicit `Engine.Prepare` API executes query-independent nodes and returns `*Prepared` (`pkg/ragengine/prepared.go:39-106`). `Prepared` owns an in-memory `map[string]any`, including live index objects (`prepared.go:13-36`). It cannot currently be serialized and reopened after a process restart.

### 5.4 Provider loading

The host configuration binds three logical provider roles:

- `embedding-primary`;
- `generator-primary`;
- `reranker-primary`.

Each role also references a RAG model manifest (`pkg/ragproviders/config.go:15-50`). Profile-based loading now resolves Geppetto engine settings from a profile registry and merges them over default inference settings (`pkg/ragproviders/provider_set.go:393-441`). The default registry path is `~/.config/pinocchio/profiles.yaml` (`provider_set.go:399-409`).

This follows Pinocchio’s canonical model: resolve base settings, resolve a profile stack, then call `MergeInferenceSettings` (`pinocchio/pkg/cmds/profilebootstrap/engine_settings.go:50-121`).

However, the current code resolves the registry separately for each provider and does not prove that the profile’s engine equals the model manifest’s `modelId`.

### 5.5 Generator model override

The Geppetto generation adapter clones profile-derived settings, then overwrites `Chat.Engine` with `GenerationRequest.Model` (`pkg/ragproviders/geppetto/generation.go:51-64`). The request model comes from the RAG model manifest.

Therefore this configuration is not sufficient to select Flash:

```yaml
generator-primary:
  modelManifest: generator-umans-glm
  profile: umans-flash
```

If `generator-umans-glm` declares `umans-glm-5.2`, the adapter sends GLM despite the profile slug. Profile selection controls endpoint, credentials, API type, and inference defaults, but the manifest remains authoritative for the request model. This must be validated before execution rather than discovered through provider errors or misleading timings.

### 5.6 Existing cache

`DiskCache` stores JSON values in files named by SHA-256 of the supplied key (`pkg/ragproviders/cache.go:13-52`). Writes use a temporary file, `Sync`, close, and rename (`cache.go:53-76`), providing useful per-entry atomicity.

The representation operator checks this cache before generation. Recent code expanded the cache-key material to include model and prompt manifest digests (`pkg/ragoperators/represent.go:130-148`). That is an improvement, but still insufficient if profile inference settings change while the same manifest digest is reused.

The cache currently does not persist:

- embeddings as reusable corpus artifacts;
- a reopenable Bleve index;
- completed query answers;
- metrics and traces as resume checkpoints;
- an attempt cursor.

### 5.7 Current concurrency

The representation operator currently:

- creates one goroutine per cache miss;
- gates provider entry with a three-slot semaphore;
- updates shared usage from worker goroutines;
- waits for every goroutine even after the first error.

Evidence appears in `pkg/ragoperators/represent.go:150-215`. The race detector confirms concurrent reads/writes in `addGenerationUsage`, which mutates `env.Usage` without synchronization (`pkg/ragoperators/rank.go:320-329`). Normal unit tests pass; `go test -race ./pkg/ragoperators` fails.

### 5.8 Current progress

The engine emits `rag.operator.completed` only after an operator returns (`pkg/ragengine/engine.go:182-241`). Corpus representation generation is one operator over every chunk. Consequently, the system can remain silent throughout the slowest phase.

The query loop does not emit query-started or query-completed events with an index and total (`engine.go:109-144`). The worker does emit traces and metrics after query completion, but the study command captures researchctl’s combined output rather than following live events.

## 6. Failure and gap analysis

### 6.1 Race-unsafe accounting

**Observed:** Concurrent generation goroutines call `addGenerationUsage` on shared `env.Usage`.

**Impact:** Token totals and provider cost may be corrupted. The race detector fails. Any benchmark produced from this code is untrustworthy.

**Required correction:** Worker goroutines return immutable usage deltas. One coordinator aggregates after each result is received, or a mutex protects only the aggregate. Prefer coordinator aggregation because it is deterministic and easier to test.

### 6.2 Concurrency policy is in the domain operator

**Observed:** `maxConcurrency := 3` is hardcoded in `represent.go`.

**Impact:** Fixtures, GPT, local Ollama, and GLM all receive the same policy. The RAG domain layer now knows a provider operational limit.

**Required correction:** Put concurrency policy in the resolved provider runtime. The generator wrapper should own a semaphore. Operators may process work concurrently, but provider-specific maximums must be enforced even when calls originate from another operator.

### 6.3 Unbounded goroutine creation

**Observed:** One goroutine is started per item, then blocked by a semaphore.

**Impact:** A 2,024-chunk corpus creates thousands of goroutines. This is not catastrophic in Go, but it is unnecessary, complicates cancellation, and makes progress/error handling harder.

**Required correction:** Use a fixed worker pool or `errgroup.Group.SetLimit`. Start at most the configured number of workers.

### 6.4 No cancellation after first error

**Observed:** `sync.Once` records the first error, but sibling calls continue and may write cache entries.

**Impact:** The run fails late; provider usage continues; cache state becomes difficult to reason about.

**Required correction:** Derive a child context with cancellation. On first error, cancel it. Wait for started workers to stop. Atomic cache entries completed before cancellation remain valid and may be reused.

### 6.5 Profile/manifests can drift

**Observed:** Profiles and manifests are resolved independently. Generation overwrites profile engine from the request manifest. Reranker validation caught a mismatch only at request time.

**Impact:** Operators may believe they benchmarked one model while another ran; cache and trace identity become misleading.

**Required correction:** Add preflight identity validation and expose a redacted effective provider descriptor.

### 6.6 Manifest mutation under stable digest

**Observed:** model IDs were edited while placeholder manifest digests remained unchanged.

**Impact:** A digest no longer identifies immutable content. Cache keys and traces cannot be trusted.

**Required correction:** Canonicalize manifest JSON and compute its digest whenever identity-bearing fields change. Reject a file whose declared digest does not match computed content, except explicitly versioned fixture manifests if the contract permits placeholders.

### 6.7 Cache misses effective inference identity

**Observed:** model and prompt manifest digests are in the cache key, but profile settings such as reasoning effort are not.

**Impact:** `umans-glm-5.2`, low reasoning, and no-reasoning variants could reuse the same result.

**Required correction:** Include a redacted effective-settings fingerprint containing only inference-affecting values, never credentials.

### 6.8 Prepared state is process-local

**Observed:** `Prepared` stores live Go values and closes indexes on process exit.

**Impact:** restarting repeats embedding and index construction even if generation results are cached.

**Required correction:** define a durable prepared-corpus bundle that can reopen its index.

### 6.9 Attempts are not query-resumable

**Observed:** `Engine.Execute` starts at query zero on every attempt and returns on the first query failure.

**Impact:** after query 140 fails, a replacement attempt repeats 140 answers and reranks.

**Required correction:** checkpoint each query under the canonical execution identity and skip validated completed query checkpoints on resume.

### 6.10 Progress is not actionable

**Observed:** only operator-completed events exist, and the CLI does not follow events.

**Impact:** operators cannot distinguish a healthy slow run from a hung provider.

**Required correction:** phase/query/chunk progress events, persisted by researchctl and displayable live.

### 6.11 Ad hoc benchmarks violate contracts

**Observed:** manually assembled corpus JSON was rejected by digest validation.

**Impact:** time was spent debugging malformed benchmark infrastructure rather than measuring provider throughput.

**Required correction:** subset through canonical catalog/service APIs and validate the resulting artifact before any provider call.

## 7. Proposed architecture

### 7.1 Target flow

```text
                         HOST CONFIGURATION
       profiles.yaml + provider bindings + immutable manifests
                              |
                              v
                    ProviderRuntime.Resolve()
          resolve registry once; resolve three profiles
          merge defaults; validate exact model identities
          compute redacted effective fingerprints
                              |
                              v
                    PREPARE CORPUS PHASE
 corpus artifact -> chunks -> representations -> embeddings -> index
      progress events         max 3 GLM calls
      atomic cache writes     durable prepared-corpus bundle
                              |
                    checkpoint: PREPARED
                              |
                              v
                    EVALUATE QUERIES PHASE
 query checkpoint lookup -> retrieve -> rerank -> answer -> metrics
         |                         |
         | cache hit               | new result
         v                         v
   emit skipped event       atomically persist query checkpoint
                              |
                              v
                    FINAL REDUCTION PHASE
       combine validated per-query metrics and trace references
                              |
                         complete frame
```

### 7.2 Provider runtime

Introduce one runtime object that owns the registry chain, resolved settings, provider instances, concurrency gates, and effective identity.

```go
type EffectiveProviderIdentity struct {
    Role                 string
    AdapterVersion       string
    ProfileRegistry      string
    ProfileSlug          string
    ProfileLineage       []ProfileLineageEntry
    ModelManifestDigest  string
    ModelID              string
    SettingsFingerprint  string
    ConcurrencyLimit     int
}

type ProviderRuntime struct {
    Generator TextGenerator
    Embedder  Embedder
    Reranker  Reranker
    Cache     Cache
    Identity  map[string]EffectiveProviderIdentity
    close     func() error
}
```

Resolution pseudocode:

```text
load host config
load manifests and schemas
open profile registry chain once

for role in [embedding, generator, reranker]:
    manifest = manifests.resolve(binding.modelManifest)
    profile = registry.resolve(binding.profile)
    merged = MergeInferenceSettings(NewInferenceSettings(), profile.settings)
    effectiveModel = modelForRole(merged, role)

    require effectiveModel == manifest.modelId
    require adapter kind == manifest.providerAdapterVersion
    require manifest digest verifies

    fingerprint = digest(redactedInferenceAffectingSettings(merged, role))
    construct provider
    wrap provider with concurrency limit

return one ProviderRuntime
```

The redacted fingerprint includes:

- API type and provider type;
- engine/model ID;
- reasoning effort, thinking type, temperature, top-p;
- maximum response tokens;
- embedding dimensions and normalization;
- rerank request limits;
- endpoint origin or a non-secret endpoint identifier if endpoint affects behavior;
- profile lineage and version.

It excludes:

- API keys;
- bearer tokens;
- OAuth refresh state;
- full proxy credentials.

### 7.3 Concurrency ownership

Concurrency is enforced twice for different reasons:

1. A fixed worker pool prevents unbounded goroutines in representation generation.
2. A provider wrapper guarantees the host limit across all callers.

```go
type LimitedGenerator struct {
    inner TextGenerator
    slots chan struct{}
}

func (g *LimitedGenerator) Generate(ctx context.Context, req GenerationRequest) (GenerationResult, error) {
    select {
    case g.slots <- struct{}{}:
        defer func() { <-g.slots }()
    case <-ctx.Done():
        return GenerationResult{}, ctx.Err()
    }
    return g.inner.Generate(ctx, req)
}
```

Host configuration sketch:

```yaml
providers:
  generator-primary:
    kind: geppetto-generation/v1
    modelManifest: generator-umans-glm-5-2
    profile: umans-glm-5.2-low-reasoning
    concurrency:
      maxInFlight: 3
  embedding-primary:
    kind: geppetto-embedding/v1
    modelManifest: embedding-nomic
    profile: mac-ollama-embedding
    concurrency:
      maxInFlight: 1
  reranker-primary:
    kind: geppetto-reranker/v1
    modelManifest: reranker-bge-m3
    profile: mac-bge-reranker
    concurrency:
      maxInFlight: 1
```

Validation rules:

- `maxInFlight >= 1`;
- cap GLM profiles at `3` in the operator configuration used for this study;
- no default greater than `1` for unknown providers;
- fixture providers remain deterministic and may use `1`.

### 7.4 Race-free representation worker pool

```text
create child context
create jobs channel
create results channel
start N workers, where N is configured and <= provider limit

worker:
  for item in jobs:
    if cache hit:
      validate cached value
      emit result(hit)
      continue
    call generator
    validate schema/cardinality
    atomically write cache
    emit result(miss)

coordinator:
  enqueue jobs until canceled
  consume results
  aggregate usage in one goroutine
  place records by original ordinal
  emit periodic progress
  on first error: cancel child context
  wait for workers
  return first error or deterministic ordered output
```

No worker mutates `Environment.Usage`. The coordinator aggregates `UsageDelta` values.

### 7.5 Progress event contract

Add stable versioned events:

```json
{
  "type": "rag.phase.progress/v1",
  "payload": {
    "phase": "representations.summary",
    "completed": 30,
    "total": 100,
    "cacheHits": 18,
    "cacheMisses": 12,
    "active": 3,
    "failed": 0,
    "elapsedMilliseconds": 42000,
    "estimatedRemainingMilliseconds": 98000
  }
}
```

```json
{
  "type": "rag.query.progress/v1",
  "payload": {
    "queryId": "ttc-eval-017",
    "queryIndex": 7,
    "queryCount": 10,
    "state": "completed",
    "elapsedMilliseconds": 6800,
    "resumed": false
  }
}
```

Emission policy:

- emit phase start and finish;
- emit when completed count changes by at least 10 items, 1%, or five seconds;
- emit query start and completion;
- avoid source text and prompt content in events;
- use one observer serialization channel.

### 7.6 Progress viewing

Add either:

```bash
rag-eval study run ... --progress
```

or:

```bash
researchctl experiment follow --run-id <id>
```

The preferred long-term design is `researchctl experiment follow`, because events already live in the researchctl ledger and other domains can reuse it. `rag-eval --progress` may be a convenience wrapper that starts the run and follows its ID.

Output example:

```text
[00:00] providers resolved: generator=umans-glm-5.2-low, embedder=nomic, reranker=bge-m3
[00:03] summary        10/94  hit=0 miss=10 active=3 ETA=02:01
[00:45] summary        40/94  hit=0 miss=40 active=3 ETA=01:05
[01:51] questions      94/94  hit=0 miss=94 active=0 done
[02:02] embeddings    470/470 batches=30 done
[02:04] query          1/10  completed 6.8s
```

### 7.7 Cache identity v2

Define an explicit cache key rather than an anonymous struct:

```go
type GenerationCacheIdentityV2 struct {
    SchemaVersion              string
    Operator                   ragcontract.OperatorRef
    CanonicalOperatorConfig    json.RawMessage
    ParentDigest               string
    ModelManifestDigest        string
    PromptManifestDigest       string
    OutputSchemaDigest         string
    ProviderAdapterVersion     string
    EffectiveSettingsFingerprint string
}
```

Cache envelope:

```go
type CacheEnvelope struct {
    SchemaVersion string
    Identity      GenerationCacheIdentityV2
    CreatedAt     string
    Value         GenerationResult
}
```

On read, verify the envelope identity instead of trusting the filename alone. Corrupt or mismatched entries are misses. Existing v1 entries may be ignored; no compatibility shim is required unless the ticket explicitly chooses migration.

### 7.8 Durable prepared-corpus bundle

A prepared bundle should include serializable artifacts and enough metadata to reopen the index:

```text
prepared-corpus/<digest>/
  manifest.json
  chunks.json
  representations.json
  embeddings.json
  index-manifest.json
  bleve/...
```

Manifest sketch:

```json
{
  "schemaVersion": "rag-prepared-corpus-manifest/v1",
  "digest": "sha256:...",
  "corpusDigest": "sha256:...",
  "pipelineDigest": "sha256:...",
  "providerIdentities": {
    "generator-primary": "sha256:...",
    "embedding-primary": "sha256:..."
  },
  "artifacts": [
    {"role": "representations", "digest": "sha256:..."},
    {"role": "embeddings", "digest": "sha256:..."},
    {"role": "index", "digest": "sha256:..."}
  ]
}
```

Preparation is complete only after all artifacts are written and the manifest is atomically promoted. An incomplete directory without a valid manifest is never consumed.

### 7.9 Query checkpointing

Checkpoint identity:

```go
type QueryCheckpointIdentity struct {
    SchemaVersion          string
    SpecificationID        string
    CellID                 string
    QueryID                string
    QueryTextDigest        string
    PreparedCorpusDigest   string
    RerankerIdentity       string
    GeneratorIdentity      string
    EvaluationPolicyDigest string
}
```

Checkpoint value includes:

- authoritative query trace;
- metric records;
- answer artifact;
- failure status only if policy permits durable terminal failures;
- recorded usage and optional cost;
- content digests for every referenced artifact.

Resume pseudocode:

```text
for queryIndex, query in dataset:
    id = queryCheckpointIdentity(...)
    if checkpointStore.Get(id) validates:
        append checkpoint trace/metrics/answer to result
        emit query progress(state=skipped, resumed=true)
        continue

    trace, metrics, answer = executeQuery(...)
    atomically checkpoint successful result
    emit query progress(state=completed, resumed=false)
```

Researchctl attempt semantics remain honest: a replacement attempt is a new attempt, but it can report that N validated query checkpoints were reused.

### 7.10 Canonical bounded benchmark

The benchmark must be produced through domain services, not hand-written JSON. Select ten queries first, then include all judged-relevant documents plus enough distractors to total approximately ten documents. If relevance judgments require more than ten unique documents, increase the document count rather than deleting relevant evidence.

```text
candidate:ttc-expansion-v1
        |
select deterministic query IDs
        |
collect relevant document revision IDs
        |
canonical corpus subset builder
        |
canonical evaluation subset builder
        |
validate lineage and digest
        |
write catalog-addressable benchmark artifacts
```

Subset metadata records:

- source corpus and dataset digests;
- deterministic selection policy;
- query IDs;
- document revision IDs;
- creation tool version;
- `benchmarkClaim: false`.

## 8. API changes

### 8.1 Provider configuration

```go
type ConcurrencyConfig struct {
    MaxInFlight int `yaml:"maxInFlight,omitempty"`
}

type ProviderSpec struct {
    Kind               string            `yaml:"kind"`
    ModelManifest      string            `yaml:"modelManifest"`
    Profile            string            `yaml:"profile,omitempty"`
    ProfileRegistries  string            `yaml:"profileRegistries,omitempty"`
    Concurrency        ConcurrencyConfig `yaml:"concurrency,omitempty"`
    // Existing endpoint/env fields remain for explicit non-profile mode.
}
```

### 8.2 Resolved profile registry

```go
type ProfileResolver interface {
    Resolve(context.Context, string) (*engineprofiles.ResolvedEngineProfile, error)
    Close() error
}

func OpenProfileResolver(sources string) (ProfileResolver, error)
```

Open once in `ProviderSet.Load`, resolve three profiles, and close once.

### 8.3 Progress sink

```go
type ProgressUpdate struct {
    Phase       string
    Completed   int
    Total       int
    CacheHits   int
    CacheMisses int
    Active      int
    Failed      int
    Elapsed     time.Duration
    ETA         *time.Duration
}

type ProgressSink interface {
    Progress(context.Context, ProgressUpdate) error
}
```

Add a progress sink to `ragoperators.Environment`, implemented by the engine observer adapter. Operators never write NDJSON directly.

### 8.4 Checkpoint store

```go
type QueryCheckpointStore interface {
    Get(context.Context, QueryCheckpointIdentity) (QueryCheckpoint, bool, error)
    Put(context.Context, QueryCheckpointIdentity, QueryCheckpoint) error
}

type PreparedCorpusStore interface {
    Open(context.Context, string) (*Prepared, bool, error)
    Put(context.Context, PreparedBundle) (string, error)
}
```

Filesystem implementations are sufficient for v1. Paths must remain under the configured artifact root and use atomic promotion.

## 9. Decision records

### Decision: Geppetto profiles configure providers; RAG manifests define evaluated identity

- **Context:** Profiles contain endpoint, credential, API type, inference defaults, and model engine, while RAG manifests participate in cache and trace identity.
- **Options considered:** profiles only; manifests only; profiles plus exact preflight agreement.
- **Decision:** use both and require exact agreement on model identity.
- **Rationale:** profiles avoid duplicated host configuration, while manifests preserve reproducible study identity.
- **Consequences:** changing profile model requires a matching immutable manifest; mismatches fail before provider work.
- **Status:** proposed.

### Decision: Provider runtime owns concurrency limits

- **Context:** GLM must never exceed three concurrent requests, but RAG operators should remain provider-neutral.
- **Options considered:** hardcoded operator semaphore; CLI-only limit; provider wrapper plus bounded operator workers.
- **Decision:** enforce limits in a provider wrapper and use bounded workers in operators.
- **Rationale:** all calls are protected regardless of caller, and operators avoid unbounded goroutines.
- **Consequences:** provider configuration gains a concurrency section; tests need an in-flight counter.
- **Status:** proposed.

### Decision: Split preparation from query evaluation

- **Context:** corpus preparation dominates cold execution and currently exists only in memory.
- **Options considered:** generation cache only; serialize entire Go `Prepared`; durable domain artifacts and reopenable index.
- **Decision:** persist domain artifacts and a prepared-corpus manifest.
- **Rationale:** it creates a stable restart boundary without serializing arbitrary Go values.
- **Consequences:** index storage becomes an explicit artifact; cleanup and versioning policies are required.
- **Status:** proposed.

### Decision: Checkpoint successful queries individually

- **Context:** a failure near the end of 148 queries should not repeat prior answers.
- **Options considered:** retry entire attempt; partition dataset manually; query checkpoints.
- **Decision:** checkpoint each successful query under the exact execution identity.
- **Rationale:** automatic resume is less error-prone and preserves one study specification.
- **Consequences:** final metrics must reduce over a mix of new and resumed query records.
- **Status:** proposed.

### Decision: Progress is an observation, not stdout logging

- **Context:** researchctl already persists event frames and secrets must not leak.
- **Options considered:** worker stderr logs; direct terminal progress; versioned event frames.
- **Decision:** emit structured, redacted progress events and add a follower UI.
- **Rationale:** events are durable, inspectable, and reusable by other execution domains.
- **Consequences:** event volume must be throttled; one writer serializes frames.
- **Status:** proposed.

### Decision: No full run before bounded cold/warm/resume gates pass

- **Context:** repeated long attempts provided little actionable information.
- **Options considered:** estimate from one query; immediately run full study; staged benchmark gate.
- **Decision:** require a deterministic benchmark matrix with each test capped at four minutes.
- **Rationale:** measured scaling and restart behavior must precede hours of provider usage.
- **Consequences:** RESEARCHCTL-016 remains blocked until acceptance evidence is recorded.
- **Status:** accepted.

## 10. Implementation plan

### Phase 0: Containment and clean baseline

1. Stop all long-running provider jobs.
2. Restore `experiments/real-provider-v2/inputs.json` from Git.
3. discard unrelated formatting changes;
4. preserve useful exploratory scripts under this ticket, with no credentials;
5. record the race-detector failure in the diary;
6. decide whether to revert commit `b06d8d6` entirely or retain profile loading while reverting concurrency.

Acceptance:

- both repositories have intentional, reviewed diffs only;
- `study validate` uses the original catalog input document;
- no full study process is active.

### Phase 1: Repair concurrency safety

1. Add a failing test with a blocking generator that tracks maximum in-flight calls.
2. Replace one-goroutine-per-item with a bounded worker pool.
3. aggregate usage on the coordinator goroutine;
4. cancel the worker pool on first error;
5. verify deterministic output ordering;
6. run unit and race suites.

Acceptance:

```bash
GOWORK=off go test ./pkg/ragoperators -count=1
GOWORK=off go test -race ./pkg/ragoperators -count=1
```

Both pass, and the test proves maximum in-flight generation never exceeds three for the GLM configuration.

### Phase 2: Stabilize provider profiles and identity

1. Open `~/.config/pinocchio/profiles.yaml` by default.
2. allow explicit registry source override;
3. open one registry chain per provider set;
4. resolve generation, embedding, and reranker profiles;
5. merge each onto default settings, matching Pinocchio;
6. validate manifest model ID equals resolved profile engine;
7. compute redacted effective-settings fingerprints;
8. expose those fingerprints in capabilities and traces;
9. add tests for `gpt-5-nano-low`, Umans Flash, GLM low, Mac Nomic, and Mac BGE profile shapes without performing live calls.

Acceptance:

- no credentials appear in descriptors or errors;
- a profile/manifest mismatch fails preflight;
- exact requested model is visible in a redacted capability descriptor;
- `gpt-5-nano-low` uses the OpenAI Responses engine through Geppetto, not a hand-written Chat Completions call.

### Phase 3: Cache identity v2

1. Introduce named cache identity/envelope types.
2. include schema and effective-settings fingerprints;
3. validate envelopes on read;
4. test profile reasoning changes as misses;
5. test corrupt entry behavior;
6. retain atomic writes.

Acceptance:

- identical effective work hits;
- any inference-affecting change misses;
- credentials never enter keys or values.

### Phase 4: Progress events and live display

1. Add progress sink to operator environment.
2. emit throttled representation progress;
3. emit query start/completion events with index and count;
4. serialize observer frames through one writer;
5. implement an event follower;
6. test event cardinality and redaction.

Acceptance:

- no phase is silent for more than five seconds while work progresses;
- progress survives in the researchctl ledger;
- terminal output shows completed/total, cache hits, active calls, elapsed, and ETA.

### Phase 5: Durable prepared corpus

1. Define prepared-corpus manifest and artifact layout.
2. persist representations and embeddings;
3. persist or rebuild a Bleve index from persisted embeddings with measured cost;
4. atomically publish the manifest;
5. reopen the bundle on a replacement attempt;
6. add corruption and identity-mismatch tests.

Acceptance:

- warm preparation skips provider generation and embedding calls;
- a killed preparation never publishes a valid completion manifest;
- a replacement process opens the validated bundle.

### Phase 6: Query checkpoint resume

1. Define query checkpoint identity and envelope.
2. write successful query checkpoints atomically;
3. load and verify checkpoints before query execution;
4. merge resumed and fresh metrics deterministically;
5. emit resumed progress events;
6. test interruption after query N.

Acceptance:

- replacement attempt starts at N+1 while logically including 1..N;
- final traces/metrics equal an uninterrupted run;
- changed provider or policy invalidates old checkpoints.

### Phase 7: Canonical bounded benchmark

1. Select ten deterministic TTC queries.
2. derive the document subset from relevance judgments.
3. create corpus and evaluation subset artifacts through canonical services.
4. validate lineage and digests.
5. run the benchmark matrix below.
6. write a timing report and full-run estimate.

Benchmark matrix:

| Test | Cache | Interruption | Provider variant | Maximum duration |
|---|---|---|---|---:|
| Profile/preflight | N/A | No | all configured profiles | 30s |
| 1 document / 1 query | cold | No | primary | 2m |
| 1 document / 1 query | warm | No | primary | 1m |
| 10 documents / 10 queries | cold | No | primary | 4m |
| 10 documents / 10 queries | warm | No | primary | 2m |
| 10 documents / 10 queries | partial | kill after query 3 | primary | 4m total |
| 10 documents / 10 queries | cold | No | gpt-5-nano-low | 4m |
| 10 documents / 10 queries | cold | No | Umans Flash | 4m |

Abort any test that exceeds its cap; record the timeout as evidence rather than extending it interactively.

### Phase 8: Authorize or reject full study

The full run is authorized only if:

- unit, race, vet, and security checks pass;
- profile identity is exact;
- max GLM concurrency is proven to be at most three;
- warm resume is demonstrated across process restart;
- progress is visible and durable;
- the estimated full runtime fits the agreed operator window;
- no unresolved correctness failures remain.

## 11. Testing strategy

### Unit tests

- provider profile default path and explicit override;
- one registry chain reused across roles;
- profile/manifest exact identity match;
- redacted settings fingerprint stability;
- cache hit/miss matrix;
- bounded worker pool ordering;
- cancellation after first error;
- usage aggregation;
- progress throttling;
- query checkpoint identity.

### Race tests

Mandatory commands:

```bash
GOWORK=off go test -race ./pkg/ragoperators -count=1
GOWORK=off go test -race ./pkg/ragproviders/... -count=1
GOWORK=off go test -race ./pkg/ragengine -count=1
```

### Integration tests

Use fake providers with controlled latency and counters:

```go
type CountingGenerator struct {
    active atomic.Int64
    max    atomic.Int64
    calls  atomic.Int64
    gate   <-chan struct{}
}
```

Assertions:

- `max <= configured limit`;
- cache hits do not increment provider calls;
- cancellation stops queued work;
- event frames are valid NDJSON;
- warm process performs zero representation provider calls;
- resumed run performs no calls for checkpointed queries.

### Live smoke tests

Live tests remain operator-invoked and bounded. Each records:

- resolved profile slug and redacted fingerprint;
- exact model ID;
- cold/warm state;
- start/end timestamps;
- request count and maximum concurrency;
- token usage and known/unknown cost;
- success/failure and error code.

No retry or fallback is permitted.

## 12. Benchmark estimation method

Do not extrapolate from one answer request. Measure these components separately:

```text
T_full ≈ T_prepare_cold
       + Q * T_query_mean
       + margin_for_p95_and_io
```

For resumed runs:

```text
T_resume ≈ T_open_prepared
         + (Q - Q_completed) * T_query_mean
         + T_final_reduction
```

Report:

- cold preparation wall time;
- warm preparation wall time;
- generated summary and question-set count;
- embedding batch count;
- query p50, mean, p95, and max;
- rerank p50/p95;
- answer generation p50/p95;
- cache hit ratio;
- checkpoint reuse count;
- provider token usage;
- provider cost only when known.

A defensible estimate includes a range. Example:

```text
Observed 10-query warm evaluation: 72s
Mean query: 7.2s; p95: 10.1s
Projected 148 queries: 17.8m mean, 24.9m p95-bound
Cold preparation: 3.4m
Recommended operator window: 30m
```

These numbers are illustrative only; do not reuse them as results.

## 13. Operational runbook

### Before any live test

```bash
# Verify no old worker remains.
ps aux | grep -E 'rag-worker|rag-eval study run' | grep -v grep

# Validate study and canonical subset inputs.
rag-eval study validate ...

# Probe provider capability identity without provider inference.
rag-worker --provider-profile real --provider-config ... --capabilities

# Run race suites before rebuilding the worker.
go test -race ./pkg/ragoperators ./pkg/ragproviders/... ./pkg/ragengine
```

### During a bounded run

- keep the configured timeout at or below four minutes;
- observe progress every five seconds;
- stop on profile mismatch, schema failure, race, or missing progress;
- never “just extend” the timeout without reviewing evidence.

### After interruption

- record the run and attempt IDs;
- inspect the last progress event;
- count valid prepared/query checkpoints;
- restart as a new attempt with the same canonical specification;
- verify resumed counts before allowing new provider calls.

## 14. Security and custody

- Profile registries are host configuration and may contain credentials.
- Ticket scripts must contain sanitized profile fragments, never copied secrets.
- Capability descriptors include slugs, model IDs, and fingerprints, not keys.
- Error messages remain redacted at the process boundary.
- researchctl remains the authoritative run and artifact custodian.
- Cache/checkpoint files live under configured roots with restrictive permissions.
- Artifact paths are validated against traversal and absolute-path escape.

## 15. Risks and alternatives

### Risk: profile registry changes outside Git

A local `profiles.yaml` can change between runs. Mitigation: fingerprint resolved non-secret settings and store lineage/version in the run identity. Keep sanitized profile templates in the ticket.

### Risk: provider does not honor reasoning `off`

A parameter may be accepted but still yield reasoning tokens. Mitigation: report observed usage; name profiles according to requested policy, not assumed provider behavior; use `gpt-5-nano-low` through its correct Responses profile for comparison.

### Risk: persisted Bleve index portability

Bleve files may be version-sensitive. Alternative: persist representations/embeddings and rebuild the index. Benchmark both approaches; choose reopen only if version pinning is explicit and tested.

### Risk: too many progress events

Per-chunk events could overload the ledger. Mitigation: throttle by time and count; aggregate progress rather than emitting source-level details.

### Alternative: partition the dataset manually

Manual ten-query shards provide crude resume, but complicate metrics, run identity, and operator bookkeeping. Query checkpoints are preferred.

### Alternative: rely only on generation cache

This improves warm summaries but repeats embeddings, index creation, reranking, and answers. It is insufficient for long-study recovery.

## 16. Open questions

1. Should prepared-corpus bundles be first-class researchctl artifacts or domain-local files referenced by artifacts?
2. Can the existing Bleve index artifact be reopened directly, or should v1 rebuild from persisted embeddings?
3. Should query checkpoints be owned by researchctl’s ledger or by the RAG worker’s checkpoint store?
4. Is endpoint identity needed in the settings fingerprint when profile lineage and model identity are present?
5. Should a provider profile be allowed to omit its engine if the manifest supplies one, or should exact identity always be duplicated and validated?
6. What event-retention policy is appropriate for large studies?
7. Should failures after deterministic schema validation be checkpointed as terminal, or always retried manually under a new specification?

## 17. File reference index

### RAG evaluation system

- `pkg/ragoperators/represent.go:70-235` — representation generation, cache keys, and current concurrent implementation.
- `pkg/ragoperators/rank.go:250-329` — reranker request identity and unsafe usage aggregation helper.
- `pkg/ragproviders/cache.go:13-76` — atomic filesystem cache.
- `pkg/ragproviders/config.go:15-119` — host provider configuration.
- `pkg/ragproviders/provider_set.go:53-168` — construction of the three providers.
- `pkg/ragproviders/provider_set.go:393-488` — profile resolution and generator defaults.
- `pkg/ragproviders/geppetto/generation.go:35-85` — request model overrides profile engine.
- `pkg/ragengine/engine.go:56-151` — dataset query loop and in-memory prepared state.
- `pkg/ragengine/engine.go:153-245` — operator execution and coarse events.
- `pkg/ragengine/prepared.go:13-106` — current process-local `Prepared` API.
- `cmd/rag-worker/main.go:44-74` — NDJSON observer encoder.
- `cmd/rag-worker/main.go:119-193` — worker execution lifecycle.
- `cmd/rag-eval/cmds/study/command.go:104-175` — synchronous study compile/run loop.
- `pkg/researchctladapter/run.go:144-190` — synchronous researchctl subprocess invocation.

### researchctl

- `pkg/lab/processrunner/types.go:1-76` — NDJSON protocol frame types.
- `pkg/lab/processrunner/runner.go:72-167` — process lifecycle and terminal completion.
- `pkg/lab/processrunner/runner.go:177-220` — incremental observation persistence.

### Geppetto and Pinocchio

- `geppetto/pkg/engineprofiles/registry.go:18-46` — profile resolution API.
- `geppetto/pkg/inference/engine/inference_config.go:14-43` — reasoning and response-token controls.
- `pinocchio/pkg/cmds/profilebootstrap/engine_settings.go:50-121` — canonical base-plus-profile merge.

## 18. Intern completion checklist

Before marking this ticket complete, verify:

- [ ] Accidental study input overwrite is restored.
- [ ] No long provider process is active.
- [ ] Race tests pass.
- [ ] Maximum GLM concurrency of three is proven by test.
- [ ] Profile/manifest mismatch fails before inference.
- [ ] All three providers load from the default Pinocchio registry.
- [ ] `gpt-5-nano-low` is tested through OpenAI Responses via Geppetto.
- [ ] Cache identity includes effective inference settings.
- [ ] Progress appears at least every five seconds.
- [ ] Prepared corpus survives process restart.
- [ ] Completed queries resume without new provider calls.
- [ ] Canonical ten-document/ten-query artifacts validate.
- [ ] Every benchmark test stays under four minutes or records a controlled timeout.
- [ ] A measured full-run estimate is approved before RESEARCHCTL-016 resumes.
