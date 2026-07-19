---
Title: Composable RAG DSL v2 Architecture and Implementation Guide
Ticket: RESEARCHCTL-014
Status: complete
Topics:
    - architecture
    - experiments
    - go-go-goja
    - implementation-guide
    - javascript-bindings
    - researchctl
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/docs/guides/rag-operator-authoring.md
      Note: Final operator extension process
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/docs/guides/rag-v2-api-reference.md
      Note: Final implemented API reference
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/final-measurements-v1.json
      Note: Final scientifically labeled engineering measurements
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/rag-sol2/study.js
      Note: Canonical five-variant replacement study
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/db/db.go
      Note: Final clean database architecture
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/gojamodules/rag/module.go
      Note: Current pure Goja RAG module to cut over to v2
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcontract/cutover_test.go
      Note: Final destructive absence gate
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/rank.go
      Note: Canonical retrieval collapse fusion and hydration semantics
    - Path: repo://pkg/lab/runtime.go
      Note: Domain-neutral runner and observation ownership boundary preserved by the v2 design
ExternalSources:
    - https://unifiedjs.com/learn/guide/using-unified/
    - https://www.langchain.com/blog/langchain-expression-language
    - https://developers.llamaindex.ai/typescript/framework/modules/rag/query_engines/
    - https://ai-sdk.dev/docs/ai-sdk-core/embeddings
    - https://ai-sdk.dev/docs/ai-sdk-core/reranking
    - https://martinfowler.com/dslCatalog/expressionBuilder.html
    - https://www.pulumi.com/docs/iac/concepts/inputs-outputs/
    - https://www.braintrust.dev/docs/evaluation-quickstart
    - https://docs.langchain.com/langsmith/evaluation-concepts
    - https://www.promptfoo.dev/docs/configuration/guide/
    - https://opentelemetry.io/docs/specs/semconv/registry/attributes/gen-ai/
    - https://dspy.ai/
Summary: Proposed v2 architecture for a Go-backed, composable JavaScript RAG DSL that compiles product pipelines and controlled experiment studies to typed versioned IR, executes through researchctl-owned lifecycle and observation-only workers, and faithfully models generated representations, collapse, hydration, generation, evaluation, and costs.
LastUpdated: 2026-07-17T14:05:00.591780915-04:00
WhatFor: Guide implementation of the v2 RAG contracts, Go compiler, Goja authoring API, RAG-owned researchctl integration, worker operators, product runtime, rag-sol2 semantic extraction and deletion, and validation suite.
WhenToUse: Use when reviewing the v2 API, implementing any phase, adding an operator or provider, adapting a RAG product, creating a benchmark matrix, or deciding whether behavior belongs in JavaScript, Go domain code, the worker, or researchctl core.
---





# Composable RAG DSL v2 Architecture and Implementation Guide

## Executive summary

The v2 RAG API should be a **typed authoring language and compiler**, not a JavaScript execution framework. JavaScript gives product engineers and researchers a compact way to compose corpus preparation, representations, retrieval, fusion, collapse, hydration, reranking, answer generation, and evaluation. Go owns the durable semantics: typed state, normalization, validation, operator definitions, provider/model resolution, immutable identities, execution, resources, traces, and errors. Researchctl remains the only authority for scientific runs, attempts, retries, timestamps, artifact custody, persistence, export, and import.

The central architectural move is to compile one shared pipeline definition to two explicit targets:

- a **product plan**, which describes a prepared online query/answer pipeline with request, response, citation, and runtime policy; and
- an **experiment study**, which expands controlled variants and factors into ordinary `rag-pipeline/v2` researchctl execution specifications with frozen inputs and measures.

The targets share operators and normalized pipeline IR, but they are not interchangeable. A product request is not a scientific run. A benchmark matrix is not a deployment. Product telemetry can become candidate evaluation data only through an explicit curation/freeze step.

V2 must faithfully model the semantics proven by `rag-sol2`: raw, summary, and synthetic-question representations; source chunk and transcript unit identity; generated-vs-source evidence; channel-local collapse before fusion; chunk- or unit-level final collapse; deterministic source hydration; graded unit relevance; and generation, embedding, storage, and query costs. These concepts cannot be flattened into v1's raw chunk/document hit.

The recommended implementation is a coherent greenfield cutover of `require("rag")` to a v2 pure-authoring API. There are no v1 readers, dual runners, compatibility aliases, or converters to preserve. The new API offers typed descriptors, scoped fluent builders, `.use(fragment)`, `validate()`, `compileProduct()`, `compileStudy()`, `explain()`, and pure preview-request construction. Execution remains a researchctl CLI/Go operation through an observation-only worker.

### Review clarifications

A post-design architecture review tightened four boundaries:

1. `rag-evaluation-system` owns the canonical dependency-light RAG contract, compiler, operator vocabulary, traces, RAG-to-researchctl adapter, CLI, and worker. Researchctl imports nothing from RAG and remains fully domain-independent.
2. The researchctl domain is `rag-pipeline`, not `rag-retrieval`, because a cell may include preparation, retrieval, reranking, generation, and evaluation.
3. Names such as `index.bleve-multi/v1` are versioned **operator identifiers**. They link a JavaScript descriptor factory, normalized IR node, Go registry implementation, typed config, and manifest output; they are not schemas by themselves.
4. Authoring lambdas run immediately against Go-backed builders and never cross into normalized IR, a worker, or a run export.

The full repository split, greenfield consequences, graph/scraper analysis, and glossary are in [RAG DSL v2 glossary and architecture clarifications](../reference/03-rag-dsl-v2-glossary-and-architecture-clarifications.md). That note supersedes contrary compatibility language in earlier revisions of this guide.

### Greenfield simplification policy

The target is one clean system, not a transition architecture:

- one canonical RAG contract package;
- one Goja `require("rag")` API;
- one RAG-owned adapter that imports researchctl's generic laboratory SDK;
- one worker protocol and worker binary;
- one set of CLI commands, help pages, examples, schemas, and golden fixtures;
- strict decoders that reject prototype fields rather than translating them;
- no version-negotiation branches except ordinary operator capability checks;
- no legacy IDs, aliases, compatibility metadata, dual writes, shadow reads, converters, deprecation windows, or fallback behavior;
- no RAG-owned lifecycle database or RAG-specific researchctl tables;
- no retained rag-sol2 runtime after its semantics and deterministic fixtures have been extracted.

Delete replaced source, tests, migrations, docs, examples, and generated declarations in the same cutover. The repository history and ticket evidence are the archive. Do not keep dead code in runtime packages “for reference.”

Versioning remains explicit for the new contract: the JavaScript DSL, pipeline IR, study, product plan, execution specification, and query trace use `/v2`; each newly introduced operator begins at its own `/v1` because operator versions are independent semantic contracts. The generic outer `researchctl-run-export/v1` remains unchanged because it is the active domain-neutral laboratory envelope, not RAG compatibility.

## 1. Problem statement

### 1.1 The current systems each solve only part of the problem

Researchctl now has a robust domain-neutral laboratory. Its `pkg/lab` kernel owns canonical execution identity, immutable inputs, fresh replicate runs, retry attempts, ordered observations, verified artifacts, SQLite persistence, canonical export/import, and terminal state. The RAG v1 adapter correctly preserves that ownership boundary.

The RAG repository has a useful Go-backed JavaScript authoring module and an observation-only executor. Its v1 export supports raw BM25/vector retrieval, weighted RRF, reranking hooks, metrics, and immutable input manifests.

`rag-sol2` has richer pipeline semantics and a productive playground. It can group transcript turns into conversational units, recursively chunk them, generate structured summaries and synthetic questions, embed/index multiple representation kinds, collapse duplicates by parent, fuse channel ranks, hydrate original evidence, and evaluate unit-level judgments. It also defines the right controlled variants:

- `raw`;
- `summary`;
- `rawSummary`;
- `rawQuestion`;
- `all`.

But `rag-sol2` mixes authoring, identity, providers, execution, local generation lifecycle, index lifecycle, and evaluation in JavaScript. Its evaluation fixture is explicitly a smoke fixture, not a benchmark.

### 1.2 V1 cannot honestly represent v2 behavior

The current `rag-retrieval-spec/v1` declares summary/question representation kinds but `ValidateCapabilities` rejects them. V1 also lacks:

- transcript unit identity and unit-level relevance;
- representation records and derivation lineage;
- a distinction among indexed representation, collapse target, and cited source evidence;
- channel-local parent deduplication before fusion;
- explicit collapse representative policy;
- source evidence hydration policy;
- materialization stages and costs;
- generation prompts, model fingerprints, token usage, and failures;
- a product answer-generation stage;
- variant/factor matrix expansion;
- typed operator capability negotiation.

Silently treating generated text as raw chunks or unit judgments as document judgments would make traces and metrics false. V2 therefore needs a new contract rather than relaxed v1 validation.

### 1.3 The API must serve two user modes without creating two semantic stacks

A product engineer wants to say:

> Build transcript search from these immutable corpus inputs. Use raw, summary, and question representations. Retrieve lexical and vector candidates, collapse to units, hydrate source evidence, rerank, and generate an answer with citations.

A researcher wants to say:

> Hold corpus, chunker, models, candidate windows, and judgments fixed. Compare raw, summary, raw+summary, raw+question, and all representations under chunk and unit collapse. Record quality, latency, token cost, generation failures, index size, and full traces.

These should use the same operator definitions and trace semantics. The experiment DSL should not reimplement the product pipeline, and the product runtime should not know about researchctl attempts or benchmark matrices.

## 2. Scope, non-goals, and success criteria

### 2.1 In scope

- Typed JavaScript authoring for corpus, unitization, chunking, representations, embeddings, indexes, retrieval, fusion, collapse, hydration, reranking, generation, and evaluation.
- A Go-owned normalized typed IR and operator registry.
- Product and study target compilers over the same pipeline definition.
- Immutable manifest and identity rules for source and generated data.
- Versioned query traces, metrics, costs, provenance, and failures.
- Researchctl execution-spec, runner, protocol, import/export, and artifact integration.
- An observation-only worker implementation.
- A faithful `rag-sol2` adapter and controlled variant matrix.
- Pure inspection/explanation and an auditable playground flow.
- Precise TypeScript declarations, docs, examples, and tests.

### 2.2 Explicit non-goals

- A general arbitrary DAG language for JavaScript.
- Executing user JavaScript callbacks inside workers.
- A JavaScript-owned database, run lifecycle, cache authority, provider registry, or secret store.
- Transparent support for unknown operators, filters, or provider options.
- Claiming that the `rag-sol2` smoke fixture is a benchmark.
- Automatic prompt/model optimization in the first v2 implementation.
- Distributed scheduling or untrusted-worker OS sandboxing.
- Preserving or converting disposable v1 RAG prototype exports and databases.
- Replacing OpenTelemetry, or using OpenTelemetry as the authoritative scientific trace.

### 2.3 Success criteria

The design is implemented successfully when:

1. The five `rag-sol2` variants compile to deterministic v2 specifications and run through researchctl without lifecycle access in JavaScript or the worker.
2. Every final result can answer: which representation matched, which collapse identity received credit, which source evidence was cited, and why its final rank changed.
3. Product and experiment plans use the same normalized operators and differ only in target policy.
4. Matrix expansion yields one immutable scientific specification per cell; replicates remain fresh researchctl runs.
5. Generated representations, model settings, prompts, failures, token usage, and costs are versioned evidence.
6. Unsupported behavior fails with stable issue codes before expensive execution.
7. The Go model and compiler can be tested without Goja.
8. No retired v1 RAG API, runner, schema-dispatch, or persistence path remains after cutover.

## 3. Design principles

### 3.1 JavaScript composes; Go defines truth

JavaScript owns:

- selecting named operators and recipes;
- composing scoped fragments;
- naming pipeline parts and variants;
- declaring controlled factors;
- choosing product or study target policy;
- adding non-semantic notes and tags.

Go owns:

- typed builder state and IR nodes;
- defaults, normalization, and canonical ordering;
- port/type validation and capability validation;
- provider/model resolution;
- canonical JSON and identity;
- files, databases, network clients, caches, and goroutines;
- operator execution and observations;
- all values crossing the researchctl boundary.

### 3.2 Recipes expand to ordinary IR

`rag.recipes.transcriptHybrid(...)` may save authoring effort, but the compiler must expand it to the same ordinary unit/chunk/representation/channel/collapse/fusion/hydration nodes a user could author directly. Executors never switch on a recipe name.

### 3.3 Builders are not wire values

The lifecycle is:

```text
Go-backed builder → validated authoring model → normalized typed IR
                  → target compiler → plain versioned JSON DTO
```

A hidden Goja reference identifies each builder kind. `build`/`compile` returns a plain immutable value. Wire decoders never accept an opaque builder.

### 3.4 No callbacks in portable plans

A configurator callback runs immediately while authoring. A fragment runs immediately against a compatible builder. No JavaScript function is retained in the IR, provider request, worker protocol, or run export.

### 3.5 Evidence and convenience are separate

Generated summaries and questions are retrieval representations, not source evidence. Product responses cite hydrated source records. Traces may show generated text as matching context, but they must label it derived and preserve its source lineage.

### 3.6 Unsupported means rejected

Unknown operators, unresolved models, unsupported filters, missing lineage, incompatible dimensions, nondeterministic settings without declared policy, and untraceable collapse behavior are compile or capability errors. There is no fallback from vector to lexical, generated to raw, reranker to identity, or unit to document.

### 3.7 Scientific status is explicit

Datasets and outputs carry one of:

- `smoke`: plumbing-only fixture;
- `candidate`: evolving research evidence;
- `frozen`: immutable but not necessarily adjudicated;
- `adjudicated`: frozen with documented human judgment protocol.

The API never infers “benchmark” from the presence of metrics.

## 4. Ownership and component boundaries

```text
┌──────────────────────────────────────────────────────────────────────┐
│ JavaScript authoring                                                 │
│ require("rag"): descriptors, builders, fragments, recipes, studies │
└──────────────────────────────┬───────────────────────────────────────┘
                               │ immediate compile/export; no I/O
┌──────────────────────────────▼───────────────────────────────────────┐
│ Go RAG domain/compiler                                               │
│ typed IR, operator registry, normalization, validation, target plans │
└──────────────┬───────────────────────────────┬───────────────────────┘
               │ product target                │ study target
┌──────────────▼──────────────┐   ┌────────────▼───────────────────────┐
│ Product host/runtime        │   │ RAG-owned researchctl adapter      │
│ request lifecycle, SLOs     │   │ wraps generic execution identity  │
└──────────────┬──────────────┘   └────────────┬───────────────────────┘
               │ compiled plan                 │ generic SDK / run request
               │                  ┌─────────────▼───────────────────────┐
               │                  │ researchctl generic laboratory     │
               │                  │ run/attempt/artifact/export only   │
               │                  └─────────────┬───────────────────────┘
               │                                │ generic process protocol
┌──────────────▼────────────────────────────────▼───────────────────────┐
│ RAG execution engine / observation-only worker                      │
│ verified inputs, operators, providers, traces, metrics, artifacts   │
└─────────────────────────────┬────────────────────────────────────────┘
                              │ generic observations only
               ┌──────────────▼────────────────┐
               │ product host / researchctl sink│
               └───────────────────────────────┘
```

The RAG engine and adapter may import researchctl's public `pkg/lab`/generic runner SDK, but never `internal/labsqlite`. Researchctl imports no RAG package, provider SDK, RAG schema, RAG command, or RAG vocabulary. Product hosts do not import researchctl SQLite or run internals.

## 5. Layered model and versioned contracts

### 5.1 Layer A: authoring grammar

Go-backed objects optimized for readability and type checking. They can contain display names and fragments. They are not serialized directly.

### 5.2 Layer B: normalized pipeline IR

Schema: `rag-pipeline-ir/v2`.

The IR is a typed DAG divided into opinionated phases. JavaScript does not manipulate generic edges; the Go compiler emits them.

```go
type PipelineIR struct {
    SchemaVersion string
    Inputs        []InputSlot
    Nodes         []Node
    Outputs       PipelineOutputs
}

type Node struct {
    ID       string
    Operator OperatorRef
    Inputs   map[string]PortRef
    Config   json.RawMessage
}

type OperatorRef struct {
    Kind    string // e.g. "representations.raw"
    Version string // e.g. "v1"
}

type PortRef struct {
    NodeID string
    Port   string
}
```

Each registered operator defines typed input/output ports, config decoding, normalization, validation, capabilities, execution factory, and observation schema. An identifier such as `index.bleve-multi/v1` names that complete registered semantic operation; it is not itself a schema. The JavaScript factory `rag.indexes.bleveMulti(...)`, typed config, Go implementation, output port type, and `rag-index-manifest/v2` are separate layers linked by the operator identifier.

Domain-specific strategies are namespaced operators, not core types. For example, `transcript.units.agents-view-runs/v1` is a unitizer from transcript turns to generic unit records; it is not the definition or type of every RAG unit.

### 5.3 Layer C: immutable manifests

Manifests identify data and model products independently of runs:

- `rag-corpus-snapshot-manifest/v2`;
- `rag-unit-set-manifest/v2`;
- `rag-chunk-set-manifest/v2`;
- `rag-representation-set-manifest/v2`;
- `rag-embedding-set-manifest/v2`;
- `rag-index-manifest/v2`;
- `rag-evaluation-dataset-manifest/v2`;
- `rag-model-manifest/v1`;
- `rag-prompt-manifest/v1`.

Every child manifest records parent digests and the normalized operator that produced it. A manifest is immutable and content-addressed. Mutable names and `CURRENT` pointers are catalog conveniences, never scientific identity.

### 5.4 Layer D: target plans

- `rag-product-plan/v2`: pipeline IR plus request/response/citation/runtime constraints.
- `rag-study/v2`: variants, factors, datasets, measures, replicates, and acceptance metadata before expansion.
- `rag-pipeline-execution/v2`: one expanded researchctl execution specification.

Researchctl's domain is `rag-pipeline`; the domain schema version is `rag-pipeline/v2`. `rag-study/v2` is a pre-execution study bundle that expands to multiple execution specifications. Avoid the ambiguous phrase “run payload”: distinguish authoring program, study bundle, execution specification, attempt request, and completed run export.

### 5.5 Layer E: runtime observations

- `rag-query-trace/v2` for a complete query path;
- `rag-operator-event/v1` for progress/failure events;
- metric records with versioned names/config;
- immutable artifacts such as materialized representations, index trees, reports, and sampled explanations.

### 5.6 Layer F: projections

Human reports, product API responses, OpenTelemetry spans, and UI views are projections. They may omit details but cannot redefine the authoritative IR or trace.

## 6. Domain primitives and semantics

### 6.1 Corpus input

A corpus is an immutable snapshot of source records. The snapshot manifest defines source namespace, record schema, ordering, record IDs, content digests, and optional metadata schema. A pipeline never scans a mutable live directory as scientific input.

JavaScript:

```javascript
rag.corpus.artifact("sol2-corpus-v1")
```

The authoring string resolves through a supplied input manifest. It is not a filesystem path.

### 6.2 Units

A unit is a domain-level relevance/collapse object larger than or equal to a source record. For transcripts, `agentsViewRuns()` groups one user turn or a contiguous assistant run. Every unit includes stable key, member source IDs/ordinals, source ranges, and content digest.

Operators:

- `units.identity/v1`;
- `transcript.units.agents-view-runs/v1` (domain-specific plugin);
- `units.individual-turns/v1`.

A custom unitizer requires a registered native operator and a versioned output manifest. It cannot be a JavaScript function.

### 6.3 Chunks

Chunks are exact ranges within a unit. Required fields include chunk ID, parent unit ID, byte and logical-unit ranges, text digest, chunker identity/config, and citation anchors. A chunker must define how Unicode, overlap, oversized atomic spans, and empty input behave.

Operators:

- `chunks.identity/v1`;
- `chunks.recursive/v1`.

The `rag-sol2` `gojaTextRecursive` behavior should become `chunks.recursive/v1` with the exact goja-text version and normalized config in identity.

### 6.4 Representations

A representation is text or structured content indexed for retrieval. It is not automatically evidence.

```go
type RepresentationRecord struct {
    ID             string
    Kind           string // raw, summary, question, field, custom registered kind
    ParentChunkID  string
    ParentUnitID   string
    ContentDigest  string
    EvidenceRole   string // source | derived
    Derivation     *DerivationRef
    Citation       CitationRef
}
```

Required operators:

- `representations.raw/v1` — source evidence; text equals parent chunk;
- `representations.structured-summary/v1` — derived;
- `representations.synthetic-questions/v1` — zero or more derived records per parent;
- `representations.compose/v1` — compiler recipe expanded to component nodes.

A generated representation records generator model manifest, prompt manifest, decoding parameters, seed policy, output schema, parent digest, output digest, token usage, latency, cache outcome, and validation failure if any.

### 6.5 Embeddings

Embedding configuration is a typed model reference plus preprocessing and batching semantics:

```javascript
rag.embeddings.model("nomic-embed-v1", e => e
  .dimensions(768)
  .distance("cosine")
  .normalize("l2")
  .batchSize(64))
```

The execution spec must resolve the symbolic authoring reference to a `rag-model-manifest/v1` containing provider adapter version, model identifier and digest where available, dimensions, tokenization/truncation policy, normalization, request parameters, and implementation image/version. Secrets and endpoint credentials are excluded.

`embed()` and `embedBatch()` behavior must preserve input order. A vector count or dimension mismatch fails the attempt.

### 6.6 Indexes

An index operator consumes representations and optional embeddings. Its manifest includes engine/version, mapping schema, representation kinds, vector dimensions/distance, parent fields, input digests, document count, and artifact tree digest.

Required initial operators:

- `index.bleve-multi/v1`;
- `index.memory-smoke/v1` (explicitly smoke-only).

Index selection by representation kind is a query property. Whether an experiment uses one multi-kind physical index or separate per-variant indexes is an explicit factor because storage and build costs differ.

### 6.7 Retrieval channels

A channel has a stable name, registered retriever operator, one representation selection, candidate window, and optional fully supported filter.

```javascript
q.channel("summary.vector", rag.retrieve.vector({
  index: "representations",
  representation: "summary",
  topK: 30,
}))
```

Initial operators:

- `retrieve.bm25/v1`;
- `retrieve.vector/v1`.

Every channel trace records the ordered pre-collapse representation hits, raw scores, normalized scores if used, and applied filters.

### 6.8 Channel-local collapse

Generated questions can create multiple records for one parent. Without channel-local collapse, a parent gains multiple RRF votes from record multiplicity. V2 makes collapse before fusion explicit:

```javascript
q.collapseChannels(rag.collapse.parent({
  scope: "unit",
  representative: "scoreThenRepresentationId",
}))
```

The trace records:

- collapse key;
- all grouped representation IDs/ranks/scores;
- selected representative;
- policy/version;
- resulting parent rank.

This stage is required before fusion for any representation strategy that can emit more than one record per collapse key. The compiler rejects an unsafe plan.

### 6.9 Fusion

Initial fusion operator:

```javascript
rag.fusion.weightedRRF({ rankConstant: 60, weights: { "raw.vector": 2 } })
```

The operator consumes parent-ranked channel lists. Its trace records each channel rank, weight, contribution, missing-channel behavior, total score, tie-break, and output rank. Channel order is author-visible trace order; weight maps are key-normalized.

### 6.10 Final collapse

A study may compare final `chunk` and `unit` outputs. Final collapse after fusion is distinct from channel-local deduplication. The plan names both stages even when they use the same scope.

### 6.11 Hydration

Hydration maps a winning collapse identity to immutable source evidence. It must not return generated summary/question text as the citation body.

Initial policy:

`hydrate.source-evidence/best-contribution-then-id/v1`

It selects the source chunk associated with the largest weighted fusion contribution, then stable channel/representation/chunk ID tie-breaks. For unit collapse it chooses one representative source chunk unless a separate `allSupportingChunks` policy is explicitly selected.

The trace records candidates considered, selected source ID/digest, and citation ranges.

### 6.12 Reranking

A reranker consumes hydrated candidates so its model sees source evidence unless the plan explicitly selects a registered representation-aware input policy. Configuration includes model manifest, candidate count, result count, truncation/tokenization, input template, and timeout.

No configured reranker may silently become identity reranking. Unsupported or unavailable rerankers fail with a stable error.

### 6.13 Answer generation

Product pipelines may add:

```javascript
p.generate(rag.generation.answer({
  model: "qwen-answer-v1",
  prompt: "grounded-answer-v2",
  citations: "required",
  contextBudgetTokens: 6000,
}))
```

Retrieval-only experiments omit this node. Answer-generation studies can include it and evaluate groundedness/correctness separately. The generation trace records prompt/model manifests, selected evidence IDs, redacted or artifact-backed messages according to policy, token usage, finish reason, latency, and citation validation.

### 6.14 Evaluation

Evaluation declares an identity target and versioned measures:

- relevance target: `document`, `unit`, `chunk`, or `answer`;
- grades and threshold;
- `precision@k`, `recall@k`, `hit-rate@k`, `MRR`, `nDCG@k`;
- latency distributions;
- build/generation/embedding/query time;
- token and provider cost;
- representation/vector counts;
- index/artifact bytes;
- failure and abstention rates.

Metric implementations live in Go and emit their configuration with the metric. A JavaScript scorer is not portable. New scorers are registered native evaluators.

## 7. Proposed JavaScript API

### 7.1 Module layout

```javascript
const rag = require("rag");

rag.version                 // "v2"
rag.pipeline(...)
rag.fragment(...)
rag.product(...)
rag.study(...)
rag.variant(...)
rag.inputs.*
rag.units.*
rag.chunks.*
rag.representations.*
rag.embeddings.*
rag.indexes.*
rag.retrieve.*
rag.collapse.*
rag.fusion.*
rag.hydration.*
rag.rerank.*
rag.generation.*
rag.metrics.*
rag.datasets.*
rag.recipes.*
rag.explain(...)
```

Factory functions return typed immutable descriptors. Fluent builders own larger invariant-bearing structures. The API avoids a generic `.node(kind, config)` escape hatch.

### 7.2 Base transcript pipeline

```javascript
const rag = require("rag");

const transcriptPreparation = rag.fragment(
  "transcript-preparation",
  /** @param {import("rag").PipelineBuilder} p */
  p => p
    .units(rag.units.agentsViewRuns())
    .chunks(rag.chunks.recursive({
      maxRunes: 1200,
      overlapSpans: 0,
      levels: ["markdownSections", "markdownBlocks", "paragraphs", "lines", "runes"],
      atomic: ["fencedCodeBlock", "codeBlock", "htmlBlock"],
    }))
);

const allRepresentations = rag.representations.compose(
  rag.representations.raw("raw"),
  rag.representations.structuredSummary("summary", {
    generator: rag.generation.structured("summary-qwen-v1", {
      prompt: "transcript-summary-v1",
      outputSchema: "transcript-rag-summary/v1",
    }),
  }),
  rag.representations.syntheticQuestions("question", {
    from: "summary",
    count: 4,
  })
);

const base = rag.pipeline("transcript-rag", p => p
  .corpus(rag.inputs.corpus("corpus"))
  .use(transcriptPreparation)
  .representations(allRepresentations)
  .embedding(rag.embeddings.model("nomic-embed-v1"))
  .index("representations", rag.indexes.bleveMulti({
    lexical: true,
    vector: { distance: "cosine", optimizeFor: "recall" },
  }))
);
```

No source is opened, model called, cache written, or index built while this file runs.

### 7.3 Query plans as reusable descriptors

```javascript
function channelsFor(kinds) {
  return kinds.flatMap(kind => [
    rag.retrieve.bm25(`${kind}.lexical`, {
      index: "representations", representation: kind, topK: 30,
    }),
    rag.retrieve.vector(`${kind}.vector`, {
      index: "representations", representation: kind, topK: 30,
    }),
  ]);
}

function retrievalFor(kinds, collapse) {
  return rag.queryPlan(`retrieve-${kinds.join("-")}-${collapse}`, q => q
    .channels(channelsFor(kinds))
    .collapseChannels(rag.collapse.parent({
      scope: collapse,
      representative: "scoreThenRepresentationId",
    }))
    .fuse(rag.fusion.weightedRRF({ rankConstant: 60 }))
    .collapseFinal(rag.collapse.parent({
      scope: collapse,
      representative: "bestFusionContributionThenId",
    }))
    .hydrate(rag.hydration.sourceEvidence({
      selection: "bestContributionThenId",
    }))
    .results(5)
  );
}
```

### 7.4 Product target

```javascript
const product = rag.product("transcript-assistant", p => p
  .pipeline(base)
  .query(retrievalFor(["raw", "summary", "question"], "unit"))
  .rerank(rag.rerank.crossEncoder({
    model: "bge-reranker-v2",
    candidates: 20,
    results: 5,
  }))
  .generate(rag.generation.answer({
    model: "qwen-answer-v1",
    prompt: "grounded-answer-v2",
    citations: "required",
    contextBudgetTokens: 6000,
  }))
  .request(r => r
    .field("query", "string", { required: true, maxLength: 4096 })
    .field("sourceIds", "string[]", { required: false }))
  .response(r => r
    .answer("markdown")
    .citations("source")
    .includeTraceId(true))
  .runtime(r => r
    .timeoutMs(15000)
    .maxConcurrent(16)
    .onProviderFailure("fail"))
);

module.exports = product.compileProduct({ inputs: require("./inputs.json") });
```

`compileProduct` resolves and validates immutable artifacts/model manifests. The result is `rag-product-plan/v2`. It contains no provider secret and no open resource.

### 7.5 Experiment study target and rag-sol2 variants

```javascript
const variants = {
  raw: ["raw"],
  summary: ["summary"],
  rawSummary: ["raw", "summary"],
  rawQuestion: ["raw", "question"],
  all: ["raw", "summary", "question"],
};

const study = rag.study("sol2-representation-study", s => s
  .pipeline(base)
  .dataset(rag.datasets.artifact("sol2-judgments-v1", {
    split: "test",
    status: "candidate",
    relevanceTarget: "unit",
  }))
  .variants(v => {
    for (const [name, kinds] of Object.entries(variants)) {
      v.add(name, x => x
        .selectRepresentations(kinds)
        .query(ctx => retrievalFor(kinds, ctx.factor("collapse"))));
    }
  })
  .factors(f => f.enum("collapse", ["chunk", "unit"]))
  .replicates(3)
  .metrics(m => m
    .precisionAt([5])
    .recallAt([5])
    .hitRateAt([5])
    .mrr()
    .ndcgAt([5])
    .latency(["build", "generation", "embedding", "index", "query"])
    .tokenUsage()
    .providerCost()
    .storageBytes()
    .failureRates())
  .invariants(i => i
    .require("chunk-exact-source-range/v1")
    .require("representation-parent-exists/v1")
    .require("raw-equals-source/v1")
    .require("derived-is-not-source-evidence/v1")
    .require("one-channel-vote-per-collapse-key/v1")
    .require("source-hydrated-final-hit/v1"))
  .tag("evaluationStatus", "candidate")
);

module.exports = study.compileStudy({ inputs: require("./inputs.json") });
```

The compiler expands five variants × two collapse modes into ten cells. `replicates(3)` is study scheduling metadata; it does not produce thirty content-hash IDs. Researchctl creates three fresh runs per cell.

### 7.6 Pure inspection and playground requests

```javascript
const report = rag.explain(study, { format: "json" });
const request = rag.preview(study, {
  variant: "all",
  factors: { collapse: "unit" },
  query: "Where was the RRF weight decision recorded?",
  trace: "full",
});

module.exports = request; // pure rag-preview-request/v1 DTO
```

Execution happens through the RAG-owned `rag-eval preview request.js --project ...` command. Its RAG-to-researchctl adapter creates a one-query `smoke` dataset and submits a generic laboratory execution. `--project` may point to a scratch project. There is no `plan.search()` or provider call in JavaScript, and researchctl has no RAG-specific preview command.

### 7.7 TypeScript API sketch

```typescript
export type RepresentationKind = "raw" | "summary" | "question";
export type CollapseScope = "chunk" | "unit" | "document";
export type DatasetStatus = "smoke" | "candidate" | "frozen" | "adjudicated";
export type Fragment<T> = { readonly __ragFragment: T };
export type Descriptor<I, O> = { readonly __ragDescriptor: [I, O] };

export interface PipelineBuilder {
  corpus(input: CorpusInput): this;
  units(op: UnitOperator): this;
  chunks(op: ChunkOperator): this;
  representations(op: RepresentationOperator): this;
  embedding(op: EmbeddingOperator): this;
  index(name: string, op: IndexOperator): this;
  use(fragment: Fragment<PipelineBuilder>): this;
  validate(): ValidationReport;
}

export interface StudyBuilder {
  pipeline(pipeline: Pipeline): this;
  dataset(dataset: DatasetRef): this;
  variants(configure: (v: VariantsBuilder) => void): this;
  factors(configure: (f: FactorsBuilder) => void): this;
  replicates(count: number): this;
  metrics(configure: (m: MetricsBuilder) => void): this;
  invariants(configure: (i: InvariantsBuilder) => void): this;
  compileStudy(options: CompileOptions): RAGStudyV2;
}

export interface ProductBuilder {
  pipeline(pipeline: Pipeline): this;
  query(plan: QueryPlan): this;
  rerank(op: RerankerOperator): this;
  generate(op: GenerationOperator): this;
  request(configure: (r: RequestContractBuilder) => void): this;
  response(configure: (r: ResponseContractBuilder) => void): this;
  runtime(configure: (r: RuntimePolicyBuilder) => void): this;
  compileProduct(options: CompileOptions): RAGProductPlanV2;
}
```

The real declarations must name every config and result; semantic boundaries may not use `Record<string, any>`.

## 8. Normalization and deterministic identity

### 8.1 Three identities, not one

- **Authoring identity**: optional names for human composition; not authoritative.
- **Semantic specification identity**: content hash of normalized execution semantics and immutable inputs; owned by researchctl.
- **Run identity**: fresh ULID per replicate; owned by researchctl.

Node IDs are deterministic local references derived from normalized operator kind/version/config and upstream node/port IDs. Researchctl specification ID remains the authority over the complete execution envelope.

### 8.2 Included in semantic identity

- IR schema and operator kind/version;
- normalized operator configuration;
- graph edges and semantically relevant order;
- immutable input artifact refs/digests;
- model and prompt manifest identities;
- representation selection and generation config;
- candidate windows, filters, collapse, fusion, hydration, reranking, result count;
- dataset/split/status and relevance target;
- metric names, versions, cutoffs, grade threshold;
- explicit random seed policy and factors.

### 8.3 Excluded from semantic identity

- display names, notes, tags, owners;
- run/attempt IDs and timestamps;
- secrets and raw credentials;
- local filesystem paths and endpoint URLs;
- cache hits/misses and mutable active pointers;
- measured timings, costs, machine load, and output artifacts.

Excluded environment fields may still be recorded in provenance or attempt environment.

### 8.4 Ordering rules

- Node lists are topologically ordered with stable node-ID tie-breaks.
- Representation and channel order is preserved only where it defines execution/trace order; otherwise it is sorted by ID.
- Set-like lists (metric cutoffs, source IDs, tags used as filters) are sorted and deduplicated.
- Maps are canonical JSON objects.
- Variant and factor expansion order is lexical by declared ID after validation.
- Floating-point config rejects NaN/infinity and uses the researchctl canonical JSON encoder.

### 8.5 Defaults

Defaults are expanded by the Go compiler before identity. An executor must never supply an identity-affecting default. Example: omitted RRF `rankConstant` becomes `60` in normalized IR, not only in worker code.

### 8.6 Generated nondeterminism

A generation specification can have the same semantic ID across replicates while producing different output artifacts. The run captures actual representation-set digests. If those outputs are later reused as frozen inputs, the digest becomes part of the downstream specification identity.

## 9. Validation and capability negotiation

Validation is layered:

1. **Builder validation**: required fields, duplicate names, type/range errors.
2. **IR validation**: DAG acyclicity, typed ports, references, phase order, normalized config.
3. **Semantic validation**: representation parent rules, collapse safety, hydration availability, relevance target compatibility.
4. **Input validation**: artifact role/kind/schema/digest and manifest lineage.
5. **Capability validation**: worker operator versions, providers, vector support, filters, models, dimensions.
6. **Runtime validation**: actual record counts, vector dimensions, generated output schemas, source ranges, provider responses.

Issue shape:

```json
{
  "code": "RAG_V2_COLLAPSE_REQUIRED",
  "path": "$.query.channels[4]",
  "message": "question representation may emit multiple records per unit; channel-local unit collapse is required before fusion",
  "severity": "error",
  "operator": "retrieve.vector/v1",
  "hint": "add collapseChannels(rag.collapse.parent({scope: 'unit', ...}))"
}
```

Capability handshake sketch:

```json
{
  "protocolVersion": "researchctl-rag-runner-stdio/v2",
  "runner": {"name":"rag-pipeline","version":"rag-pipeline-runner/v2"},
  "domains": ["rag-pipeline/v2"],
  "operators": {
    "representations.raw": ["v1"],
    "representations.structured-summary": ["v1"],
    "retrieve.bm25": ["v1"],
    "retrieve.vector": ["v1"],
    "fusion.weighted-rrf": ["v1"]
  },
  "features": {"vector":true,"filters":false,"streamingGeneration":false}
}
```

The RAG compiler/adapter validates domain capabilities before submitting work. Researchctl checks only generic execution-envelope validity and whether the configured worker advertises the requested opaque domain/version. The RAG worker revalidates domain semantics after resolving concrete inputs.

## 10. Researchctl integration without a researchctl-to-RAG dependency

### 10.1 RAG-owned adapter and contract ownership

The canonical v2 RAG contract lives once in the RAG repository:

```text
rag-evaluation-system/pkg/ragcontract/
  types.go
  operators.go
  normalize.go
  validation.go
  manifests.go
  trace.go
  codec.go
  schema/
```

This package is dependency-light: no Goja, providers, Bleve, SQLite, or researchctl. The RAG compiler and worker use it directly. A separate RAG-owned integration package imports researchctl's public laboratory SDK:

```text
rag-evaluation-system/pkg/researchctladapter/
```

It wraps one `rag-pipeline-execution/v2` value in a generic `lab.SpecificationRecord` with:

- domain: `rag-pipeline`;
- domain schema: `rag-pipeline/v2`;
- canonical opaque domain config;
- immutable artifact refs;
- requested measures derived from the metric plan.

The dependency direction is strictly `rag-evaluation-system → researchctl`. Researchctl never imports `ragcontract` and never decodes or validates RAG domain JSON. No RAG fields are added to `pkg/lab`, generic runner protocols, CLI commands, help pages, or core SQLite tables.

### 10.2 Study expansion

Add a pure expander:

```text
rag-evaluation-system/pkg/ragcompiler/study/
  types.go
  expand.go
  validation.go
  explain.go
```

Input: `rag-study/v2`. Output: ordered `[]ExpandedCell`, each with variant/factors and one v2 domain specification. The RAG CLI validates/expands each cell and uses researchctl's public SDK or generic execution command.

Suggested RAG-owned commands:

```text
rag-eval study validate study.js --inputs inputs.json
rag-eval study explain study.js --inputs inputs.json
rag-eval study run study.js --inputs inputs.json --project ...
rag-eval preview preview.js --inputs inputs.json --project ...
```

An optional generic researchctl command can accept any already-wrapped execution specification:

```text
researchctl experiment execute-spec execution.json --runner-command rag-worker
```

It knows nothing about RAG. Delete all `researchctl rag ...`, `run-rag`, and RAG-specific researchctl help/example paths.

### 10.3 Generic runner and process protocol

Researchctl owns a domain-neutral process runner/protocol, for example `researchctl-runner-stdio/v1`. Its request carries the generic `AttemptRequest`, opaque canonical domain config, and generically resolved/verified artifact paths. Its frames are generic event, trace (`kind` + canonical JSON value), metric, artifact, and error observations.

The RAG-owned `cmd/rag-worker` speaks that protocol, advertises support for `rag-pipeline/v2`, decodes the opaque config as `rag-pipeline-execution/v2`, and emits trace kind `rag-query-trace.v2`. Researchctl stores the trace without importing its schema.

Catalog aliases specific to TTC/RAG are resolved by the RAG compiler/adapter into ordinary verified `lab.ArtifactRef` values before submission. Researchctl resolves/verifies generic URI, digest, and size information; the RAG worker validates domain-specific manifest lineage.

The worker cannot:

- choose specification/run/attempt IDs;
- choose researchctl timestamps;
- close a run;
- write lab SQLite;
- mutate input manifests;
- register output artifacts directly in researchctl;
- print secret content to stderr.

### 10.4 Artifact custody

Worker artifacts are byte payloads or files under the allocated attempt artifact root. Researchctl records digest, size, schema, media type, and verification. Directory outputs use `researchctl-artifact-tree/v1`.

Expected v2 artifacts:

- normalized pipeline IR;
- unit/chunk/representation manifests;
- generated representation records or tree;
- embedding/index manifests and optional index tree;
- per-query trace bundle;
- aggregate report;
- failure report;
- product-plan qualification report.

### 10.5 Import/export

`researchctl-run-export/v1` remains the outer contract. It can contain a v2 domain specification and v2 traces. Existing canonical export/import rules remain unchanged. Import validates v2 schemas, identities, artifacts, and required measures transactionally.

Because this is greenfield, no v1 RAG import reader is retained. Disposable prototype catalogs are recreated. The generic `researchctl-run-export/v1` outer envelope remains because it is part of the current domain-neutral laboratory, not RAG compatibility.

## 11. Trace, metrics, costs, and provenance

### 11.1 Query trace v2

```go
type QueryTraceV2 struct {
    SchemaVersion string
    Query         QueryInputTrace
    Operators     []OperatorTrace
    Channels      []ChannelTraceV2
    Fusion        *FusionTraceV2
    Collapse      []CollapseTrace
    Hydration     *HydrationTrace
    Reranking     *RerankingTraceV2
    Generation    *GenerationTrace
    Results       []ResultTraceV2
    Relevance     *RelevanceTraceV2
    Timing        TimingTraceV2
    Usage         UsageTrace
    Failures      []FailureTrace
}
```

A result contains:

```json
{
  "rank": 1,
  "collapse": {"scope":"unit","id":"unit:v1/..."},
  "matchedRepresentations": [
    {"id":"representation:v2/...","kind":"question","channel":"question.vector","rank":1}
  ],
  "evidence": {
    "chunkId":"chunk:v2/...",
    "digest":"sha256:...",
    "citation":{"sessionId":"...","ordinalStart":2,"ordinalEnd":5}
  },
  "scores": {"fusion":0.0491,"reranker":0.82}
}
```

### 11.2 Trace policy

- `full`: all candidates and decisions up to declared windows;
- `standard`: final hits plus contributing candidates and decisions;
- `summary`: counts/timing/final IDs only, allowed for products but insufficient for benchmark acceptance.

Scientific studies default to `full`. Any truncation is declared and recorded. Sensitive message bodies can be artifact-backed or redacted, but identity/digest and structural evidence remain.

### 11.3 Metric namespaces

Examples:

```text
rag.query_count
rag.answerable_query_count
rag.mean_reciprocal_rank
rag.mean_precision_at_5
rag.mean_recall_at_5
rag.mean_ndcg_at_5
rag.generation_failure_rate
rag.representation_count.summary
rag.embedding_input_tokens
rag.generation_input_tokens
rag.generation_output_tokens
rag.provider_cost_usd
rag.index_size_bytes
rag.build_duration_ms
rag.query_latency_p50_ms
rag.query_latency_p95_ms
```

Canonical metric JSON is authoritative; numeric projections are indexes. Cost metrics include currency, price source/version, and whether the value is measured or estimated.

### 11.4 Provenance

Record:

- operator versions and build commit;
- model/prompt/input manifest digests;
- provider adapter and server implementation versions;
- OS/architecture and relevant native library versions;
- declared seed and deterministic mode;
- dataset status and adjudication metadata;
- author source digest and compiler version;
- study variant/factors.

Never record secrets. Error messages and stderr remain content-redacted at the process boundary.

### 11.5 OpenTelemetry projection

Product hosts may project query/operator timing, provider/model name, token usage, retrieval document IDs/scores, and evaluation labels into OpenTelemetry GenAI conventions. The projection references researchctl/product trace IDs. It is lossy and not used for canonical import or parity.

## 12. Provider and secret boundary

### 12.1 Profiles versus manifests

An author may use a convenient profile slug. Compilation for scientific execution resolves it to a frozen model manifest. If resolution is unavailable, `compileStudy` fails. `validate()` may still return a structurally valid but unresolved report.

Product plans may permit a deployment binding constraint such as “any manifest compatible with alias `qwen-answer-production`,” but qualification studies must record the exact resolved manifest.

### 12.2 Secrets

Secrets are host configuration addressed by opaque names:

```json
{"provider":"openai-compatible","credentialRef":"env:LOCAL_LLM_TOKEN"}
```

Only the credential reference class—not value—is visible to the worker. Secrets are excluded from specs, artifacts, events, traces, logs, stderr, and exports. Tests inject distinctive canary secrets and scan all outputs.

### 12.3 Endpoint policy

Reranker/generator/embedder endpoints require supported schemes, host, no URL userinfo, and an explicit allow policy. Query strings/fragments are rejected. Endpoint location is environment metadata, not model identity; server implementation/image digest belongs in the model manifest when parity matters.

### 12.4 Failure policy

Experiments always fail or record an explicit per-record failure according to operator contract. Product plans choose among declared policies such as fail request, abstain, or return retrieval-only response. “Fallback to another model” is a separate explicit branch with its own trace and product plan identity, not hidden provider behavior.

## 13. Extension policy and escape hatches

### 13.1 Registered native operators

An extension provides:

```go
type OperatorDefinition interface {
    Ref() OperatorRef
    InputPorts() []PortDefinition
    OutputPorts() []PortDefinition
    DecodeConfig(json.RawMessage) (any, error)
    NormalizeConfig(any) (json.RawMessage, error)
    Validate(any) []Issue
    RequiredCapabilities(any) []Capability
    NewExecutor(ExecutionDependencies, any) (OperatorExecutor, error)
}
```

Registration rejects duplicate kind/version pairs. Operator versions are immutable. Behavior changes require a new version.

### 13.2 JavaScript descriptors for extensions

A provider package may add a typed factory that creates a registered descriptor. The wire schema still contains ordinary operator ref/config. A recipe may compose registered operators. Neither creates an arbitrary executor.

### 13.3 Deliberately absent escape hatches

Do not expose:

- `rag.node(kind, anyConfig)`;
- `rag.custom(jsFunction)`;
- raw SQL/index handles;
- raw provider callbacks;
- `toJSON()` on half-built builders;
- `execute()`, `open()`, `persist()`, or `start()` in `require("rag")`.

An expert who needs a new semantic must register and version it in Go. This friction is intentional because operators participate in identity and evidence.

## 14. Product versus experiment semantics

| Concern | Product target | Study target |
|---|---|---|
| Input | Prepared deployment bindings and request schema | Frozen artifacts and evaluation dataset |
| Lifecycle | Product host request lifecycle | Researchctl run/attempt lifecycle |
| Replication | Traffic/request repetition | Explicit fresh replicate runs |
| Tracing | Configurable, may sample | Full by default |
| Measures | SLO/operational telemetry | Versioned scientific measures |
| Provider binding | May use compatible deployment alias | Exact manifest required |
| Failure policy | Declared fail/abstain/branch | Fail or count explicitly; never hidden |
| Output | Answer/results/citations | traces, metrics, reports, artifacts |
| Mutation | Deployment rollout external to plan | immutable specification/run evidence |
| Data feedback | Candidate production traces | curated/frozen/adjudicated dataset only |

A product can be qualified by wrapping its compiled pipeline in a study target. The product runtime does not become a researchctl client; the compiler emits equivalent normalized IR for the study.

## 15. Architecture and sequence diagrams

### 15.1 Compilation flow

```text
JS source
  │
  ├─ Goja loads require("rag")
  │    ├─ factories create typed descriptors
  │    ├─ configurators mutate Go-owned builders immediately
  │    └─ fragments apply to compatible scopes
  │
  ├─ validate authoring model (multi-error)
  ├─ expand recipes
  ├─ construct typed DAG
  ├─ normalize defaults/order/config
  ├─ resolve artifact + model manifests
  ├─ validate lineage + capabilities
  │
  ├─ compileProduct ──► rag-product-plan/v2
  └─ compileStudy   ──► rag-study/v2 ──► N rag-pipeline-execution/v2 cells
```

### 15.2 Researchctl execution sequence

```text
Operator     CLI/loader    RAG compiler   Laboratory      RAG adapter     Worker
   |             |             |               |               |             |
   | run study   |             |               |               |             |
   |------------>| load JS     |               |               |             |
   |             |------------>| normalize     |               |             |
   |             |<------------| cells         |               |             |
   |             | wrap/create/execute run ---->|              |             |
   |             |             |               | AttemptRequest|             |
   |             |             |               |-------------->| resolve     |
   |             |             |               |               |-----------> |
   |             |             |               |               | NDJSON obs  |
   |             |             |               | sink records <-|<-----------|
   |             |             |               | complete       |             |
   |             |<----------------------------| RunExport      |             |
```

The worker never sends a “complete run” command. It returns observations; the runner adapter requests attempt completion through the sink only after successful execution and required-measure checks.

### 15.3 Query data flow

```text
query
  ├─► raw.lexical ─┐
  ├─► raw.vector  ─┤
  ├─► summary.*   ─┤ each channel: representation hits
  └─► question.*  ─┘       │
                            ▼
                  channel-local parent collapse
                            │ one vote/key/channel
                            ▼
                    weighted RRF fusion
                            ▼
                      final collapse
                            ▼
                   source evidence hydration
                            ▼
                       optional rerank
                            ▼
             retrieval results ─► optional generation
                            │
                            └─► evaluation + trace
```

## 16. Decision records

### ADR-1: Go-owned typed IR

- **Context:** JavaScript is ergonomic but weak for durable invariants and resources.
- **Options:** pure JS objects; Go-backed builders with typed IR; generic DAG JSON.
- **Decision:** Go-backed builders compile to typed Go IR.
- **Rationale:** preserves Goja DSL lessons and enables runtime-independent testing.
- **Consequences:** more Go code and DTS maintenance; stronger contracts.
- **Status:** proposed.

### ADR-2: One pipeline, two target compilers

- **Context:** product and experiments share semantics but differ in lifecycle/policy.
- **Decision:** shared `rag-pipeline-ir/v2`; separate product and study targets.
- **Consequences:** no duplicated pipeline stack; target-specific validation remains explicit.
- **Status:** proposed.

### ADR-3: Typed opinionated phases over a public generic DAG

- **Context:** a DAG is useful internally, but a generic node API weakens the DSL.
- **Decision:** expose corpus/unit/chunk/representation/query/generation/evaluation primitives; compile them to a typed DAG.
- **Consequences:** extensions require registration; common pipelines stay readable.
- **Status:** proposed.

### ADR-4: Separate representation, collapse, and evidence identity

- **Context:** generated text is searchable but not source evidence.
- **Decision:** trace all three identities and hydrate source evidence explicitly.
- **Consequences:** larger traces; truthful citations and relevance.
- **Status:** proposed.

### ADR-5: Channel-local collapse before fusion

- **Context:** multiple generated questions can give one parent multiple votes.
- **Decision:** require explicit deduplication per channel/collapse key before fusion.
- **Consequences:** rag-sol2 parity; no multiplicity bias hidden as quality gain.
- **Status:** proposed.

### ADR-6: Researchctl remains sole scientific lifecycle authority

- **Context:** prior prototype paths duplicated runs and persistence.
- **Decision:** no JS/worker lifecycle; all studies run through `pkg/lab`.
- **Consequences:** product host remains separate; scientific evidence is coherent.
- **Status:** accepted architectural constraint.

### ADR-7: Exact manifests for studies, compatible bindings for products

- **Context:** products need deployment flexibility; studies need reproducibility.
- **Decision:** target-specific resolution strictness over the same model reference abstraction.
- **Consequences:** product qualification records exact runtime binding.
- **Status:** proposed.

### ADR-8: Study expands before runs; replicates are not content hashes

- **Context:** variants/factors are semantic, replicates are repeated observations.
- **Decision:** one specification per matrix cell, fresh researchctl runs per replicate.
- **Consequences:** clean comparisons and retry semantics.
- **Status:** proposed.

### ADR-9: Native operator registry, no portable callbacks

- **Context:** callbacks break determinism, process boundaries, type checks, and Goja ownership.
- **Decision:** versioned native operators only.
- **Consequences:** custom semantics require Go implementation and review.
- **Status:** proposed.

### ADR-10: Greenfield replacement, not compatibility

- **Context:** the current RAG surfaces and databases are prototypes with no backwards-compatibility requirement.
- **Decision:** replace the v1 JavaScript API, domain contract, runner, protocol, CLI/help/examples, and dead RAG-specific tables. Retain only the domain-neutral researchctl laboratory kernel and historical ticket evidence.
- **Consequences:** there are no dual readers, aliases, converters, or sibling v1/v2 runtime paths; the minimum useful fixtures are copied into canonical tests and their original runtime is deleted.
- **Status:** accepted after architecture review.

### ADR-11: Authoritative trace plus optional OpenTelemetry projection

- **Context:** OTel aids operations but cannot encode full scientific evidence.
- **Decision:** v2 trace is authoritative; OTel is a lossy product projection.
- **Status:** proposed.

### ADR-12: Preview is an auditable researchctl flow

- **Context:** playgrounds need fast iteration without a second lifecycle.
- **Decision:** JS constructs pure preview DTOs; CLI executes a one-query smoke run in a chosen project.
- **Consequences:** previews have run IDs and evidence; use scratch projects for disposable work.
- **Status:** proposed.

## 17. Alternatives considered

### 17.1 Extend v1 structs in place

Rejected. Optional fields and capability flags would make old/new identity and trace semantics ambiguous. Replace the prototype contract with one clean canonical RAG contract rather than installing sibling runtime versions.

### 17.2 Adopt LangChain/LlamaIndex as the internal contract

Rejected. Their abstractions and lifecycle are valuable references but do not enforce researchctl identities, artifact custody, collapse truthfulness, or import/export parity. Adapters can target v2 later.

### 17.3 Keep rag-sol2 as the execution engine in JavaScript

Rejected as the target architecture. It is excellent evidence and a parity oracle, but it owns hashing, providers, caches, indexes, and generation lifecycle in script code. Those semantics need versioned Go ownership.

### 17.4 Generic `pipe()`/arbitrary operator graph as public API

Rejected for v2. It makes illegal phase order easy and pushes type reasoning into users. Internal DAG compilation retains extensibility without sacrificing opinionated authoring.

### 17.5 One universal target with optional product/experiment fields

Rejected. Product runtime policy and scientific dataset/replicate policy have different validation and lifecycle. Optional unions would admit invalid hybrids.

### 17.6 Let workers create artifacts/catalog entries directly

Rejected. Workers may produce bytes and observations only. Researchctl verifies and records artifacts to preserve custody.

### 17.7 Use generated summaries as citations

Rejected. This confuses derived model output with source evidence. Generated text may explain a match; citations hydrate immutable source.

### 17.8 Silent provider fallback

Rejected. It destroys semantic identity and parity. Explicit fallback branches can be added as registered product operators later.

## 18. File-level implementation plan

### Phase 0: freeze one canonical contract and golden examples

Create in `rag-evaluation-system`:

```text
pkg/ragcontract/types.go
pkg/ragcontract/trace.go
pkg/ragcontract/manifests.go
pkg/ragcontract/schema/*.json
pkg/ragcontract/testdata/*.golden.json
examples/rag-v2/{product.js,study.js,inputs.json}
```

The RAG-owned researchctl adapter uses this contract and researchctl's public SDK. Researchctl does not import the contract or define matching DTOs. Exit gate: strict decode, schema validation, and golden roundtrip tests pass in the RAG repository and through the RAG-owned adapter into an unmodified generic laboratory.

### Phase 1: Go domain model and compiler

In `rag-evaluation-system` add:

```text
pkg/ragmodel/
pkg/ragoperators/
pkg/ragcompiler/
pkg/ragvalidation/
pkg/ragtestdata/
```

Implement typed ports, descriptors, builders, recipe expansion, normalization, node IDs, target compilers, and multi-error validation without Goja. Exit gate: sol2 five-variant matrix compiles to ten stable cells; normalization probe assumptions are reproduced by Go.

### Phase 2: Goja v2 authoring cutover

Replace the public v1 authoring surface in:

```text
pkg/gojamodules/rag/module.go
pkg/gojamodules/rag/typescript.go
pkg/gojamodules/rag/module_test.go
```

Split implementation files by namespace/builder. Add hidden `refKind` tags and typed retrieval helpers. Add DTS parity tests. Remove v1-only `exportSpecification` in favor of `compileProduct`/`compileStudy`. Exit gate: examples typecheck and evaluate to golden DTOs; retired methods are absent.

### Phase 3: Native preparation and query operators

Refactor reusable behavior from `rag-sol2` and existing RAG services into Go operator packages:

```text
pkg/ragoperators/units/
pkg/ragoperators/chunks/
pkg/ragoperators/representations/
pkg/ragoperators/embeddings/
pkg/ragoperators/indexes/
pkg/ragoperators/retrieval/
pkg/ragoperators/fusion/
pkg/ragoperators/hydration/
pkg/ragoperators/reranking/
pkg/ragoperators/generation/
pkg/ragoperators/evaluation/
```

Reuse tested immutable retrieval components; do not translate line-for-line JS when Go libraries already own behavior. Exit gate: deterministic fixture parity for ranges, IDs, representations, channel collapse, RRF, hydration, and metrics.

### Phase 4: Observation engine and generic worker protocol

Add in RAG:

```text
pkg/ragengine/executor/
pkg/ragengine/observer/
cmd/rag-worker/
```

Use researchctl's domain-neutral process-runner SDK/protocol. If that generic protocol does not yet exist, add it to researchctl without any RAG types, commands, or schemas. Implement generic domain/version advertisement, opaque canonical config, generic artifact refs, and generic observation frames. Exit gate: the RAG worker cannot access lifecycle APIs; researchctl imports no RAG package; partial evidence survives failures; race and secret canary tests pass.

### Phase 5: RAG-owned researchctl adapter and study CLI

Add in `rag-evaluation-system`:

```text
pkg/researchctladapter/
cmd/rag-eval/cmds/study.go
cmd/rag-eval/cmds/preview.go
cmd/rag-eval/doc/rag-study-*.md
```

The adapter imports researchctl's public SDK, wraps `rag-pipeline/v2` as opaque domain config, supplies artifact refs/requested measures, and invokes the generic laboratory/process runner. Study loading, expansion, preview, deep RAG validation, and RAG help remain here. Delete every RAG package, command, and help page from researchctl. Exit gate: run/export/import reconstruction is byte-identical, researchctl's module graph has no RAG dependency, and no retired RAG API/runner path remains.

### Phase 6: rag-sol2 semantic extraction, parity proof, and deletion

Replace `real_corpus.js` experiment execution with ticket/repository-local pure specs:

```text
experiments/rag-sol2/base.js
experiments/rag-sol2/variants/{raw,summary,raw-summary,raw-question,all}.js
experiments/rag-sol2/study.js
experiments/rag-sol2/inputs.json
```

Delete the competing generation/index active-pointer lifecycle after parity; do not archive it in runtime source directories. Keep only pure authoring examples and deterministic fixtures that still test the canonical system. Keep the smoke fixture labeled smoke and create a separate candidate dataset manifest. Exit gate: deterministic fixtures show zero blocking semantic discrepancies, accepted differences are documented, and no rag-sol2 execution/provider/lifecycle path remains.

**Completed:** canonical fixtures retain the 2-unit/4-chunk/16-representation oracle and graded metric expectations. Ten pure study cells prove channel-local collapse, weighted-fusion contribution limits, hydration/citation, and zero fixture cost. The 148-query matrix is labeled candidate/non-benchmark. `pkg/raglab`, `cmd/rag-lab-worker`, `internal/services/immutableretrieval`, and the entire rag-sol2 playground were deleted; negative tests and `scripts/07-phase6-acceptance.sh` enforce absence.

### Phase 7: product runtime target

Add a Go API that loads `rag-product-plan/v2`, binds compatible prepared artifacts/providers, and executes product requests with host-owned lifecycle. Provide an example HTTP adapter outside the core engine. Exit gate: the same query plan produces equivalent retrieval trace semantics in product qualification and study execution.

**Completed:** `pkg/ragproduct` strictly loads and executes product plans over `ragengine.Prepared`, with bounded concurrency, timeout, citations, trace custody, and explicit fail/abstain/retrieval-only policies. `rag-product-qualification/v1` freezes exact resolved model/prompt manifests and an identical study pipeline. `cmd/rag-product-server` is a `net/http` reference host. Race, HTTP, provider-failure, secret-canary, parity, dependency-boundary, and performance tests pass; the product package/binary import no researchctl code.

### Phase 8: hardening and documentation

Add fuzzing, property tests, security scans, performance baselines, help pages, API reference, operator authoring guide, and destructive cutover/removal guide. Run full tests, race, vet, pinned linters, schema validation, and doc examples. Publish bundle.

**Completed:** the clean disposable database baseline contains no competing experiment lifecycle objects, the artifact catalog moved to a lifecycle-neutral read-only route, and repository-wide cutover tests/searches cover retired packages, APIs, schemas, protocols, commands, routes, database objects and generated declarations. Full active/standalone tests, full race, vet, pinned lint, schema/DTS/frontend checks, five fuzz targets, input byte-integrity and canonical export reconstruction, product/study measurements, and govulncheck passed. Final API, operator, product, study, cutover and onboarding guides are committed and discoverable through CLI help where applicable.

## 19. Intern implementation guide

### 19.1 Start here

Read in order:

1. this document;
2. `reference/02-evidence-catalogue-and-source-notes.md`;
3. researchctl `pkg/lab/types.go`, `runtime.go`, and `processrunner/`;
4. RAG `pkg/ragcontract`, then `pkg/ragcompiler` and `pkg/ragmodel`;
5. RAG `pkg/ragoperators`, `pkg/ragengine`, and `pkg/researchctladapter`;
6. `experiments/rag-sol2/README.md`, `study.js`, and the canonical parity tests.

Do not begin with Goja method names or deleted prototype history. Begin with canonical Go contracts, normalized goldens, and the single current worker path.

### 19.2 Implement one vertical slice first

First slice:

```text
immutable corpus/chunks/raw reps
  → BM25 channel
  → channel chunk collapse
  → source hydration
  → MRR/recall
  → query trace v2
  → researchctl run/export/import
```

Then add vector, multi-channel RRF, unit collapse, generated representations, reranking, generation, and product target in that order.

### 19.3 Compiler pseudocode

```text
compileStudy(authoring, inputs, registry):
    issues = validateAuthoring(authoring)
    if errors: return issues

    expandedPipeline = expandRecipes(authoring.pipeline)
    ir = buildTypedGraph(expandedPipeline, registry)
    ir = normalizeIR(ir, registry)
    issues += validateGraph(ir, registry)
    resolved = resolveInputsAndModels(ir, inputs)
    issues += validateLineageAndCapabilities(ir, resolved, registry)
    if errors: return issues

    cells = cartesian(authoring.variants, authoring.factors)
    for cell in stableOrder(cells):
        cellIR = applyVariantAndFactors(ir, cell)
        spec = buildRetrievalSpecV2(cellIR, authoring.dataset, authoring.metrics)
        validateSpec(spec)
        emit ExpandedCell(cell.id, spec, authoring.replicates)
```

### 19.4 Operator execution pseudocode

```text
execute(plan, inputs, observer):
    values = resolved input ports
    for node in topological(plan.nodes):
        observer.event(node.started)
        executor = registry.resolve(node.operator)
        output = executor.run(node.config, values.for(node.inputs))
        validateRuntimeOutput(node, output)
        values.store(node.outputs, output)
        observer.event(node.completed with counts/timing/usage)
    for queryCard in dataset.orderedCards:
        trace = executeQuery(plan.query, queryCard, values)
        observer.queryTrace(trace)
    observer.metrics(evaluate(all traces, judgments))
    observer.artifacts(materialized manifests/reports)
```

### 19.5 Error rules

- Return structured validation issues for author errors.
- Throw/return Go errors for failed compile terminals.
- Include stable code and JSON path.
- Wrap provider errors without response bodies that may contain secrets.
- Preserve partial observations before runtime failure.
- Never continue with a changed operator/model after a failure.

### 19.6 Review discipline

Each phase should land as focused commits:

1. contract + tests;
2. implementation;
3. integration tests;
4. docs/examples.

Do not combine schema changes with unrelated cleanup. Record golden digest changes and why.

## 20. Testing and validation strategy

### 20.1 Unit tests

- every operator config normalize/validate path;
- typed port compatibility;
- stable topological ordering;
- variant/factor expansion;
- defaults and set normalization;
- range/citation calculations;
- channel and final collapse policies;
- RRF contributions/ties;
- hydration selection;
- metric formulas.

### 20.2 Golden tests

- JavaScript authoring → normalized IR;
- IR → product plan;
- study → ten sol2 cells;
- execution identity vectors;
- all manifests and trace v2;
- cross-repository contract parity;
- TypeScript declaration surface.

### 20.3 Property tests

- normalization idempotence;
- display metadata does not change semantic identity;
- any semantic factor change does change identity;
- matrix expansion has no duplicate cell IDs;
- one parent vote per channel after collapse;
- every final evidence ID resolves to source input;
- stable tie-breaking under input permutation for set-like inputs;
- export/import/export byte identity.

### 20.4 Fuzz tests

- strict v2 decoders never panic;
- canonical JSON idempotence;
- malformed DAG/port references;
- manifest lineage graphs;
- Unicode byte/rune ranges;
- NDJSON frames and oversized payload bounds;
- generated structured-output parsers;
- URL/endpoint validation.

### 20.5 Integration tests

- in-process observation executor;
- external worker process;
- cancellation, timeout, launch failure, and retry;
- partial trace retention;
- artifact digest/size verification;
- read-only WAL-backed catalog access;
- negative coverage proving every retired v1 RAG API, command, route, schema, and runner path is absent;
- product/study retrieval trace equivalence.

### 20.6 Parity tests with rag-sol2

Use deterministic fixtures first. Compare:

- units/chunks and ranges;
- raw/summary/question record identities and parent links;
- representation-kind isolation;
- channel-local parent ranks;
- RRF scores/ties;
- unit/chunk collapse;
- hydrated source evidence;
- metric results;
- five variants and two collapse modes.

Real-model output parity is not required unless model, server, prompt, tokenizer, and decoding are frozen. Compare invariants and artifact identities rather than assuming nondeterministic text equality.

### 20.7 Security tests

- canary secret absent from stdout/stderr/events/traces/artifacts/export;
- path traversal and symlink escape rejection;
- URL scheme/userinfo/query/fragment rejection;
- command argv execution without shell;
- read-only input database hashes unchanged;
- payload and artifact size limits;
- no JavaScript callbacks in decoded plans;
- no lifecycle/database imports in worker packages.

### 20.8 Performance tests

Record separately:

- compile/normalize time for large matrices;
- unit/chunk/representation throughput;
- embedding batch throughput;
- index build time/bytes;
- query p50/p95/p99;
- trace size by policy;
- SQLite/export storage overhead;
- memory high-water mark;
- generated representation cache hit/miss effects.

Performance tests are evidence, not hardcoded correctness thresholds unless a product SLO explicitly requires one.

## 21. Prototype semantic extraction and destructive cutover

### 21.1 rag-sol2 semantic extraction map

| Current sol2 concept | V2 destination |
|---|---|
| `sources.minitraceManifest` | immutable corpus manifest + source adapter |
| `units.agentsViewRuns` | registered transcript-specific `transcript.units.agents-view-runs/v1` |
| `chunks.gojaTextRecursive` | registered `chunks.recursive/v1` |
| `representations.raw/generated/compose` | representation operators/recipe |
| JS SHA/canonical stringify | Go canonical JSON and manifest identity |
| cached summarizer | worker materialization cache; cache not identity |
| Geppetto embedder/summarizer | resolved model/prompt manifests + providers |
| Bleve local index object | native index operator/artifact |
| `parentRrf` | channel collapse + weighted RRF + final collapse + hydration |
| generation `CURRENT` pointer | catalog alias outside scientific identity |
| `evaluation.json` | smoke evaluation dataset manifest |
| `real_corpus.js` variants | `rag-study/v2` variants/factors |

### 21.2 Destructive cutover sequence

1. Freeze only the deterministic sol2 outputs needed to prove semantic parity.
2. Implement canonical operators and compile the new study.
3. Run old and new paths once as a one-time parity test and classify discrepancies.
4. Accept only documented representation/evidence differences that preserve declared semantics.
5. Switch every live example and experiment directly to the canonical API.
6. Delete sol2 local lifecycle, provider-owning execution, caches, active pointers, duplicated hashing, indexes, and evaluation runtime.
7. Delete the old RAG JavaScript API, contract, adapter, worker protocol, CLI/help/examples, tests, and dead database objects.
8. Regenerate TypeScript declarations and golden fixtures from the sole canonical surface.
9. Add negative tests proving deleted names and paths are unavailable.

No aliases such as `rag.open`, `.build()` executing providers, `.toSpec()` mapping old shapes, transitional environment flags, or old-field decoders are added.

### 21.3 Deletion checklist

- Delete the old RAG schema decoder, validator, runner, trace reader, CLI/help/examples, JavaScript surface, generated declarations, and golden data.
- Squash/reset disposable RAG database migration history to a clean current baseline; remove all historical RAG experiment tables and columns.
- Recreate development catalogs rather than writing migration or conversion utilities.
- Reject old fields and schema names as unknown input; do not warn-and-continue.
- Delete compatibility feature flags and environment variables.
- Retain RESEARCHCTL-013 and rag-sol2 ticket artifacts only as external design/parity evidence, not copied runtime source.
- Keep `pkg/lab` and the generic `researchctl-run-export/v1` envelope; they are the current laboratory foundation, not RAG compatibility.

The cutover is complete only when repository searches find no retired identifiers outside tickets/changelogs and negative tests prove they are not registered.

### 21.4 Concrete replacement and deletion inventory

This is a destructive file-level plan, not a list of packages to preserve.

#### Researchctl

Replace/delete:

```text
pkg/rag/spec/                 delete entire prototype contract/schema/testdata package
pkg/rag/experimentjs/         delete prototype loader
pkg/rag/labrunner/            delete prototype adapter and protocol
cmd/researchctl/cmds/rag_experiment.go
cmd/researchctl/doc/rag-api-reference.md
cmd/researchctl/doc/rag-laboratory.md
cmd/researchctl/doc/rag-operator-playbook.md
examples/lab/rag-retrieval.js
examples/lab/rag-inputs.json
```

Create no RAG-specific replacement inside researchctl. If missing, create only domain-neutral extension points with generic names, such as:

```text
pkg/lab/processrunner/
cmd/researchctl/cmds/experiment_execute_spec.go
cmd/researchctl/doc/experiment-execute-spec.md
```

These accept opaque domain config, generic artifacts/measures, a runner command, and generic observation frames. They contain no `rag` package names, schema imports, trace DTOs, examples, or help text.

#### rag-evaluation-system

Rewrite/delete:

```text
pkg/ragcontract/              rewrite in place as the sole v2 contract
pkg/raglab/                   delete after moving valid semantics into canonical packages
pkg/gojamodules/rag/          rewrite public API, declarations, and tests in place
cmd/rag-lab-worker/           delete; replace with cmd/rag-worker/
internal/services/immutableretrieval/
                              move valid algorithms into ragoperators, then delete
```

Create only the unversioned current packages `ragmodel`, `ragcompiler`, `ragoperators`, `ragengine`, the rewritten `ragcontract`/Goja module, and `pkg/researchctladapter`. Add RAG study/preview commands and examples under `cmd/rag-eval`/the RAG repository, never researchctl.

Remove from `internal/db/db.go` and the clean database baseline:

```text
experiment_specs
experiment_runs
experiment_run_events
experiment_run_summaries
experiment_query_traces
idx_experiment_runs_spec_created
experiment_specs_no_update / no_delete
experiment_runs_no_update / no_delete
```

These tables are the retired competing RAG lifecycle. Do not add a migration that preserves or copies their rows; recreate disposable databases.

#### rag-sol2

After the one-time parity test, delete the execution/runtime files under:

```text
scripts/playground/verbs/evaluation*.js
scripts/playground/verbs/generations.js
scripts/playground/verbs/ingestion.js
scripts/playground/verbs/playground.js
scripts/playground/verbs/real_corpus.js
scripts/playground/verbs/selftest.js
scripts/playground/verbs/vector*.js
scripts/playground/verbs/lib/{rag,bleve-rag,evaluation,generations,embedder-profiles}.js
```

If the study remains useful, rewrite it as a pure canonical `rag.study(...)` authoring file with immutable `inputs.json`; do not wrap or import the old libraries.

#### Absence acceptance

Add repository-wide tests/searches proving the retired JavaScript methods, schema names, worker protocol, CLI commands, HTTP routes if any, table names, and package registrations are absent. A stale help page or generated declaration is a failed cutover even if Go tests pass.

## 22. Risks and mitigations

### Risk: IR becomes a generic workflow engine

Mitigation: public API remains opinionated; only registered typed RAG operators; phases and port types are closed initially.

### Risk: a broad RAG module creates unwanted researchctl dependencies

Mitigation: keep `pkg/ragcontract` dependency-light and importable. If module-level coupling remains too broad, extract that package into a small module; never duplicate contract structs.

### Risk: study expansion overwhelms storage

Mitigation: explain cell count before run, require confirmation for thresholds, share immutable inputs, choose trace policy explicitly, and report expected/actual bytes.

### Risk: provider manifests are not sufficiently frozen

Mitigation: distinguish candidate runs from parity runs; require server/model/tokenizer/request fingerprints for claims of exact reproducibility.

### Risk: generated representations make runs expensive or nondeterministic

Mitigation: explicit generation stage, artifact outputs, cache evidence, replicate runs, failure counts, and a mode that consumes frozen representation sets.

### Risk: product convenience pressures scientific shortcuts

Mitigation: separate target validators; qualification resolves exact bindings; no silent fallbacks.

### Risk: unit/chunk identity differs across corpus revisions

Mitigation: content/range/parent-derived immutable IDs and parent manifest digests; never use mutable ordinal alone.

## 23. Remaining design questions

Contract placement is no longer open: `rag-evaluation-system/pkg/ragcontract` is the sole owner. Do not extract another module unless a measured Go module dependency problem appears.

1. Should study execution support dependent build/query cells in one scheduler graph? Recommendation: defer; first run preparation and evaluation in one cell or consume prebuilt immutable artifacts.
2. Which exact representation summary schema becomes normative beyond the sol2 `transcript-rag-summary/v1` example? Recommendation: operator-specific output schema, not a universal summary object.
3. Which product host should be the first reference integration? **Resolved:** `cmd/rag-product-server` is the standard-library HTTP reference outside researchctl and `pkg/lab`.
4. How are provider prices frozen for cost metrics? Recommendation: an immutable price-table manifest with effective date and currency.
5. Should full trace store generated text inline or by artifact reference? Recommendation: configurable artifact-backed text with digest; full scientific traces must remain reconstructable.
6. What minimum adjudication process qualifies a dataset as `adjudicated`? This requires a separate scientific-method ticket.
7. When should untrusted workers receive OS sandboxing? Separate operational-security ticket; current process boundary assumes trusted local workers.

## 24. Recommended first milestone

Implement a retrieval-only v2 vertical slice with raw representations, BM25/vector, explicit channel collapse, weighted RRF, unit/chunk final collapse, source hydration, unit judgments, and trace v2. Compile the five sol2 variants even though generated operators remain capability-rejected. This validates API shape and identities before provider/materialization complexity.

Then implement frozen generated representation-set inputs. Only after that is stable should live summary/question generation become an operator. This ordering prevents provider behavior from obscuring the contract work.

## References

### Ticket documents

- [Evidence catalogue and source notes](../reference/02-evidence-catalogue-and-source-notes.md)
- [RAG DSL v2 glossary and architecture clarifications](../reference/03-rag-dsl-v2-glossary-and-architecture-clarifications.md)
- [Investigation diary](../reference/01-investigation-diary.md)
- [Ticket index](../index.md)
- [Normalization probe](../scripts/01-normalize-v2-spec.mjs)

### Researchctl code

- `pkg/lab/types.go`
- `pkg/lab/runtime.go`
- `pkg/lab/canonical.go`
- `pkg/rag/spec/types.go`
- `pkg/rag/spec/validation.go`
- `pkg/rag/spec/lab.go`
- `pkg/rag/spec/trace.go`
- `pkg/rag/labrunner/runner.go`
- `pkg/rag/labrunner/process.go`

### RAG and rag-sol2 code

See the absolute paths and file-by-file notes in the evidence catalogue. The key entry points are `pkg/raglab`, `pkg/gojamodules/rag`, `cmd/rag-lab-worker`, and rag-sol2's `real_corpus.js`, `lib/rag.js`, `lib/bleve-rag.js`, and `lib/evaluation.js`.

### External patterns

The external source URLs and ticket-local captures are catalogued in `reference/02-evidence-catalogue-and-source-notes.md`. They are design references, not dependencies or compatibility contracts.
