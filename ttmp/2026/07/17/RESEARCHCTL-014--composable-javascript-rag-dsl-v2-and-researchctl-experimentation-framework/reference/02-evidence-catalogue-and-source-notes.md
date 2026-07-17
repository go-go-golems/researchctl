---
Title: Evidence catalogue and source notes
Ticket: RESEARCHCTL-014
Status: complete
Topics:
    - architecture
    - experiments
    - go-go-goja
    - implementation-guide
    - javascript-bindings
    - researchctl
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/code/wesen/go-go-golems/go-go-parc/Projects/2026/07/05/ARTICLE - Goja Fluent-Builder DSLs - Designing Typed Composable Grammars in Go for JavaScript.md
      Note: Typed Goja builder fragment and runtime ownership patterns
    - Path: abs:///home/manuel/code/wesen/go-go-golems/go-go-parc/Research/KB/Projects/widget-dsl.md
      Note: Starting research map for authoring grammar IR and target separation
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/2026-07-09--transcript-rag-sol2/ttmp/2026/07/10/TRANSCRIPT-RAG-SUMMARIZATION--multi-representation-transcript-rag-with-summaries/reference/02-experiment-matrix-and-acceptance-criteria.md
      Note: Controlled study matrix correctness gates and cost measures
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/2026-07-09--transcript-rag-sol2/ttmp/2026/07/10/TRANSCRIPT-RAG-SUMMARIZATION--multi-representation-transcript-rag-with-summaries/scripts/playground/verbs/lib/rag.js
      Note: Prototype unit chunk representation generation and identity behavior
    - Path: repo://pkg/rag/spec/validation.go
      Note: Concrete v1 capability honesty and unsupported behavior evidence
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
Summary: Evidence map for the v2 RAG JavaScript DSL design, covering the current researchctl kernel, the RAG v1 authoring and worker boundaries, rag-sol2 experiments, Widget DSL lessons, external composition patterns, and a normalization probe.
LastUpdated: 2026-07-17T14:16:31.634749607-04:00
WhatFor: Verify the design guide's claims and give implementers direct entry points into the code and source material that shaped each decision.
WhenToUse: Read before reviewing the v2 contract, implementing a compiler or builder, changing the worker protocol, or adapting rag-sol2 experiments.
---


# Evidence catalogue and source notes

## Goal

This catalogue records the evidence used to design the proposed v2 RAG JavaScript API and execution contracts. It separates observed facts from recommendations. The primary design guide can therefore stay narrative while reviewers can return here to verify a claim, inspect the exact code boundary, or revisit an external pattern.

The raw web captures are in `sources/web/*.upstream.txt`. They are research snapshots, not vendored documentation or normative dependencies. The repository remains authoritative for existing researchctl behavior; the future v2 schemas and decisions in the design guide are proposals.

## Executive evidence summary

Five findings dominate the design:

1. **The researchctl laboratory kernel is already the correct lifecycle owner.** Its domain-neutral `Runner` and `ObservationSink` interfaces, canonical identities, immutable artifact references, and run export contract should be extended through a new domain specification—not bypassed with a second RAG database or JavaScript lifecycle.
2. **The current RAG v1 contract is intentionally narrower than rag-sol2.** V1 declares summary and question representations but rejects them at execution; it lacks unit collapse, generated-evidence lineage, channel-local parent deduplication, source hydration, and generation-cost evidence.
3. **rag-sol2 already contains the scientific vocabulary v2 must preserve.** Its strongest semantics are representation records with parent chunk/unit identities, generated-vs-source evidence status, channel-local collapse before RRF, deterministic source hydration, and a five-variant comparison matrix.
4. **The Widget DSL research supports a compiler architecture.** JavaScript should express intent and compose typed descriptors; Go should own the typed IR, normalization, validation, capabilities, resources, and terminal values. Recipes expand to ordinary IR rather than introducing privileged runtime types.
5. **External frameworks converge on composition and experiment matrices, but none should become the contract.** LCEL contributes uniform composition; unified contributes ordered typed plugin stages; Pulumi contributes dependency graphs; Braintrust/LangSmith/promptfoo contribute dataset-task-scorer and matrix concepts; Vercel contributes provider-neutral embedding/reranking calls. Researchctl must combine those lessons under stricter immutable identity and evidence rules.

## Repository evidence: researchctl laboratory kernel

Repository root: `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl`.

### Domain-neutral lifecycle

| File | Evidence | Design consequence |
|---|---|---|
| `pkg/lab/types.go` | `ExecutionIdentity` holds domain/version, immutable inputs, canonical domain config, requested measures, and factors. `RunExport` separates specification, fresh run record, attempts, evidence, and terminal summary. | V2 should compile into `DomainConfig` plus `ArtifactRef` inputs. It must not put run IDs, attempts, timestamps, or worker paths into the RAG schema. |
| `pkg/lab/runtime.go` | `Runner.Start` receives an `AttemptRequest` and `ObservationSink`; the sink alone appends events, artifacts, metrics, traces, and terminal state. | Product or experiment workers may observe; they may not allocate researchctl identities or persist directly. |
| `pkg/lab/canonical.go` | Canonical JSON and digest helpers are centralized and tested. | JavaScript must not implement a competing canonicalizer. Go compilation produces the identity-bearing value. |
| `internal/labsqlite/execute.go` | The laboratory owns run/attempt creation, retries, runner invocation, terminal persistence, and export. | V2 execution plugs into this path unchanged except for domain adapter additions. |
| `internal/labsqlite/import.go` | Imports validate canonical identity and verified artifacts transactionally. | External v2 workers and benchmark tools can interoperate by emitting a valid run export rather than writing SQLite. |

The key existing interfaces are:

```go
type Runner interface {
    Name() string
    Version() string
    Domains() []DomainVersion
    Start(context.Context, AttemptRequest, ObservationSink) error
}

type ObservationSink interface {
    AppendEvent(context.Context, EventInput) (EventRecord, error)
    RecordArtifact(context.Context, ArtifactInput) (RunArtifact, error)
    RecordMetric(context.Context, MetricInput) (MetricRecord, error)
    RecordTrace(context.Context, TraceInput) (TraceRecord, error)
    CompleteAttempt(context.Context, AttemptSummary) error
}
```

These interfaces are a hard boundary. A v2 design that adds `rag.open()`, `run.start()`, a worker-managed SQLite file, or a JavaScript provider callback would regress the architecture completed in RESEARCHCTL-013.

### Current RAG v1 domain

| File | Evidence | Gap relevant to v2 |
|---|---|---|
| `pkg/rag/spec/types.go` | The schema contains dataset split, named representations, BM25/vector channels, RRF, optional reranking, collapse, and retrieval metrics. | It models a retrieval recipe, not preparation DAGs, product generation, unit identities, or generated representation lineage. |
| `pkg/rag/spec/validation.go` | Structural validation allows raw, summary, and question kinds; capability validation rejects every kind except `rawChunks`. Filters and parent collapse also fail explicitly. | V2 must not merely loosen these checks. It needs traceable semantics and compatible immutable manifests first. |
| `pkg/rag/spec/lab.go` | `BuildSpecification` normalizes the RAG payload, validates role/kind inputs, creates requested measures, and delegates authoritative ID creation to `pkg/lab`. | Preserve only the wrapping pattern, but move it to an RAG-owned `pkg/researchctladapter` that imports researchctl's public SDK. Delete this researchctl package so researchctl imports no RAG contract or vocabulary. |
| `pkg/rag/spec/trace.go` | A v1 hit has chunk ID, document revision ID, score, title, URL, and channel; relevance is document-level. | V2 needs representation ID/kind, parent chunk/unit, collapse decisions, source evidence, derivation, and relevance target. |
| `pkg/rag/labrunner/runner.go` | The runner decodes domain config, validates capabilities, resolves immutable inputs, validates lineage, adapts observer output to the lab sink, and lets researchctl finish the attempt. | V2 should preserve this orchestration shape and introduce a v2 executor interface rather than broadening the process worker's authority. |
| `pkg/rag/labrunner/process.go` | The strict NDJSON process protocol accepts event, trace, metric, artifact, or error frames; subprocess stderr is redacted to byte count and digest. | Replace this protocol with the sole new request/frame contract while preserving the one-request observation-only model and secret redaction. Do not negotiate or dispatch the prototype protocol. |
| `pkg/rag/experimentjs/spec_loader.go` | JavaScript is evaluated to obtain a pure specification value before execution. | The v2 compiler should produce plain typed export DTOs; opaque Goja handles must terminate at compile/export. |

Current domain contract line count: 662 lines across `types.go`, `validation.go`, `lab.go`, and `trace.go`. Current runner/worker adapter line count: 387 lines across `types.go`, `runner.go`, and `process.go`. These are small enough to replace coherently. Do not keep the prototype beside the canonical contract or scatter version conditionals through either implementation.

## Repository evidence: RAG authoring and observation engine

Repository root: `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system`.

### Pure contract and builder

| File | Evidence | Design consequence |
|---|---|---|
| `pkg/ragcontract/types.go` and `trace.go` | Dependency-free mirrors of the researchctl v1 wire payload. | A worker-facing v2 mirror may be necessary initially, but schema parity needs golden tests. Longer term, extract a small shared contract module to avoid hand-maintained drift. |
| `pkg/raglab/builder.go` | Typed Go builders accumulate multiple validation issues and expose nested representation, retrieval, channel, fusion, filter, and metric builders. | Reuse the validation/reporting style, but split the monolithic experiment builder into preparation, query, generation, and evaluation sub-builders. |
| `pkg/raglab/export.go` | `ExportSpecificationV1` converts authoring state to a pure wire specification and rejects unsupported metrics. | Preserve an explicit compile/export phase. Never make the authoring object itself the wire schema. |
| `pkg/gojamodules/rag/module.go` | `require("rag")` exposes typed Go-backed fluent objects, hidden handles, fragments, nested configurators, validation, and pure export. | Replace the public surface and implementation coherently. Reuse the design patterns—typed refs, immediate configurators, fragments, pure terminals—but retain no old methods, DTOs, or dispatch branches. |
| `pkg/gojamodules/rag/typescript.go` | The public JavaScript surface is mirrored by named TypeScript interfaces. | V2 must ship precise declarations and a parity test in the same phase as each API addition. |
| `pkg/raglab/observer.go` | `ObservationExecutor` emits public evidence without creating or completing researchctl runs. | Split and generalize this executor around a compiled plan; do not restore the removed laboratory facade. |
| `cmd/rag-lab-worker/main.go` | The executable decodes the strict request, opens verified inputs read-only, and streams observations. | Add v2 as a protocol capability or sibling worker command, with exact operator/model versions in the handshake/request. |

The current RAG implementation is 2,429 lines across the key contract, builder, exporter, observer, executor, Goja module, TypeScript declarations, and worker entrypoint. V2 should be implemented incrementally behind golden vectors; a wholesale rewrite without vectors would be difficult to review.

## Repository evidence: rag-sol2

Workspace root: `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/2026-07-09--transcript-rag-sol2`.

The key playground implementation is under:

`ttmp/2026/07/10/TRANSCRIPT-RAG-SUMMARIZATION--multi-representation-transcript-rag-with-summaries/scripts/playground/verbs/`

### Semantics to preserve

| File | Observed behavior | V2 requirement |
|---|---|---|
| `real_corpus.js` | Defines `raw`, `summary`, `rawSummary`, `rawQuestion`, and `all` variants. It holds chunking, embedding profile, summarizer profile, RRF constant, and candidate windows constant while changing representation kinds/channels. | First-class variants and matrix expansion with explicit controlled factors. |
| `lib/rag.js` | Creates transcript units, source chunks with byte/rune ranges, raw/generated representations, generator fingerprints, embedding providers, in-memory indexes, parent RRF, plan fingerprints, and validation diagnostics. | Separate unit, chunk, representation, derivation, embedding, index, and query plan contracts. Move hashing/normalization to Go. |
| `lib/bleve-rag.js` | Indexes raw/summary/question records with parent chunk and unit keys; filters by representation kind; deduplicates each channel by collapse key before RRF; hydrates source evidence. | These are normative retrieval semantics, not implementation details. Each decision must appear in v2 traces. |
| `lib/evaluation.js` | Computes precision, recall, hit rate, reciprocal rank, and nDCG against unit-level graded judgments. | Evaluation declares target identity level (`unit`, `chunk`, or document) and uses shared, versioned metric implementations. |
| `evaluation.js` | Runs lexical, semantic, native-RRF, and unit-RRF modes and asserts unique final units and minimum plumbing signal. | A suite may compare named query plans, but correctness invariants must be separate from scientific quality thresholds. |
| `lib/generations.js` | Fingerprints generations, writes immutable files, validates counts and identities, and atomically updates a `CURRENT` pointer. | The useful artifact-generation semantics belong in immutable manifests. The active-pointer lifecycle does not belong in researchctl or portable JS. |
| `fixtures/evaluation.json` | Calls itself a tiny plumbing fixture and explicitly says it is not a model-quality benchmark. | The design must label smoke, candidate, frozen, and adjudicated datasets distinctly. |
| `reference/02-experiment-matrix-and-acceptance-criteria.md` | Specifies E0–E4, chunk/unit collapse, fixed variables, query strata, correctness gates, cost metrics, and negative-result acceptance. | Use this as the acceptance model for the v2 adapter, while keeping its unrun candidates scientifically provisional. |

The key sol2 implementation spans 1,819 lines. It proves the concepts but mixes four layers in JavaScript: authoring, normalization/identity, provider execution, and local generation/index lifecycle. V2 should retain its scientific semantics while moving the last three under Go-owned contracts and workers.

### Important distinction: representation is not evidence

`lib/rag.js` marks raw representations as evidence and generated summaries/questions as non-evidence. Every generated record links to a parent source chunk and unit. Search happens over representations; final citations hydrate source chunks. This distinction prevents a generated summary from being presented as the underlying source.

V2 therefore needs three identities per candidate:

- **representation identity**: the indexed text that matched the query;
- **collapse identity**: the chunk or unit receiving channel/fusion credit;
- **evidence identity**: the immutable source text returned for grounding and citation.

Flattening these to v1's `chunkId` would make trace interpretation and relevance scoring ambiguous.

## Local design source: Widget DSL and Goja DSL research

Starting map:

`/home/manuel/code/wesen/go-go-golems/go-go-parc/Research/KB/Projects/widget-dsl.md`

Related long-form sources:

- `Projects/2026/07/05/ARTICLE - Widget DSL Grammar - Designing an Intent-Level UI Authoring Layer for a Widget IR System.md`
- `Projects/2026/07/05/ARTICLE - Goja Fluent-Builder DSLs - Designing Typed Composable Grammars in Go for JavaScript.md`
- `Projects/2026/06/22/ARTICLE - Designing DSLs with go-go-goja - Go-Backed JavaScript APIs.md`
- `Projects/2026/06/05/ARTICLE - Building a Goja UI DSL from Scratch - Widget IR to xgoja.md`

Transferable lessons:

1. JavaScript owns policy and composition; Go owns invariant-bearing state, validation, normalization, resources, and lifecycle.
2. Authoring recipes should expand to ordinary typed IR so executors do not care whether a node came from sugar or a primitive.
3. A lambda configurator runs immediately against a Go-owned child builder; it is not a callback retained for worker execution.
4. `.use(fragment)` is the reusable composition mechanism; fragments are typed for the builder scope they can modify.
5. Builders, built descriptors, and runtime resources need different hidden reference kinds.
6. Precise TypeScript declarations are part of the API contract. `Record<string, any>` is a design smell at semantic boundaries.
7. Goja values and callbacks cannot cross arbitrary goroutines. The safest portable experiment specification contains no executable JavaScript callback.
8. Test the Go model first, the JavaScript projection second, provider registration third, and runnable examples/documentation last.

## External design patterns

### Unified: ordered typed processor stages

Source: <https://unifiedjs.com/learn/guide/using-unified/>  
Capture: `sources/web/02-unified-processors.upstream.txt`

Unified's processor composes plugins over explicit tree domains and warns that plugin order matters. The useful lesson is not to expose arbitrary plugins. It is to make operator input/output types and order explicit. A representation generator cannot consume query candidates; a reranker cannot run before retrieval; hydration policies operate on candidates with source lineage.

### LangChain Expression Language: one composition interface

Source: <https://www.langchain.com/blog/langchain-expression-language>  
Capture: `sources/web/03-langchain-lcel.upstream.txt`

LCEL was introduced because individually useful chains were not uniformly composable. Its common interface supports invocation, batch, async, and streaming. V2 should similarly give compiled product plans a uniform Go runtime interface, but it should not copy operator overloading or allow arbitrary opaque runnables in the identity-bearing wire schema.

### LlamaIndex: separate retriever and response synthesis

Source: <https://developers.llamaindex.ai/typescript/framework/modules/rag/query_engines/>  
Capture: `sources/web/04-llamaindex-query-engines.upstream.txt`

LlamaIndex describes a query engine as a retriever plus response synthesizer. This supports an explicit v2 boundary between retrieval output and answer generation. Retrieval-only experiments should stop before synthesis; product plans can add a generation stage without changing retrieval semantics.

### Vercel AI SDK: provider-neutral embedding and reranking calls

Sources:

- <https://ai-sdk.dev/docs/ai-sdk-core/embeddings>
- <https://ai-sdk.dev/docs/ai-sdk-core/reranking>

Captures: `sources/web/05-*` and `sources/web/06-*`.

The SDK separates `embed`/`embedMany` from `rerank`, uses provider/model descriptors, preserves batch order, and returns structured reranking results. V2 should provide similarly small JavaScript factories while requiring model manifests and resolved fingerprints for reproducibility. Provider convenience strings are authoring inputs, not frozen execution identity by themselves.

### Fowler: isolate the fluent expression builder

Source: <https://martinfowler.com/dslCatalog/expressionBuilder.html>  
Capture: `sources/web/07-fowler-expression-builder.upstream.txt`

Fowler's Expression Builder is a fluent layer over a regular API. This supports a hard separation between `pkg/rag/specv2` and `pkg/gojamodules/rag`: the domain model and compiler must be usable without Goja, and the fluent layer must not become the service API.

### Pulumi: general-purpose language authoring with a dependency graph

Source: <https://www.pulumi.com/docs/iac/concepts/inputs-outputs/>  
Capture: `sources/web/08-pulumi-inputs-outputs.upstream.txt`

Pulumi uses inputs and outputs to discover resource dependencies and execution order. V2 can borrow explicit typed references between plan nodes. It should not borrow deferred secret-bearing values into the canonical spec; unresolved providers and secrets remain host inputs, and resolved model/artifact identities are recorded separately.

### Braintrust, LangSmith, and promptfoo: evaluation decomposition and matrices

Sources:

- <https://www.braintrust.dev/docs/evaluation-quickstart>
- <https://docs.langchain.com/langsmith/evaluation-concepts>
- <https://www.promptfoo.dev/docs/configuration/guide/>

Captures: `sources/web/09-*`, `10-*`, and `11-*`.

Braintrust's concise decomposition is **data + task + scores**. LangSmith distinguishes offline dataset evaluation from online production traces and uses multiple experiments per dataset. Promptfoo expands prompts/providers/tests into a comparison matrix and allows manual review when assertions are absent. The proposed study DSL uses the same broad pattern but adds immutable artifact identities, versioned metric semantics, explicit scientific status, and researchctl-owned replicates/attempts.

### OpenTelemetry GenAI: interoperability projection, not authoritative trace

Source: <https://opentelemetry.io/docs/specs/semconv/registry/attributes/gen-ai/>  
Capture: `sources/web/12-opentelemetry-genai.upstream.txt`

The registry includes provider/model, retrieval documents, evaluation scores, messages, and token usage. The captured page marks these entries as moved/deprecated in favor of the dedicated GenAI semantic-conventions repository. V2 should define its own lossless domain traces, then provide a best-effort OpenTelemetry projection for product observability. OTel attributes cannot replace collapse, lineage, or adjudication evidence.

### DSPy: typed tasks and optimization as a separate phase

Source: <https://dspy.ai/>  
Capture: `sources/web/13-dspy.upstream.txt`

DSPy promotes typed inputs/outputs, composable modules, and compiling against metrics. V2 should make task and result types explicit and reserve optimization for a later planner that generates ordinary candidate specifications. An optimizer must not mutate a frozen run specification in place.

## Normalization probe

Script: `scripts/01-normalize-v2-spec.mjs`  
Output: `sources/local/01-normalization-probe-output.json`  
Output SHA-256: `67861b0e2aa7d8647c7af7eb71724ed05dc34c1576e2dc25407d6244a8e735fe`

The dependency-free probe models the five rag-sol2 variants crossed with `chunk` and `unit` collapse. It demonstrates:

- ten matrix cells become ten execution specifications;
- all ten semantic identities are unique;
- representation and channel order is canonicalized from a declared order;
- changing display name/note does not change semantic identity;
- rerunning the script produces byte-identical output.

It is deliberately labeled `researchctl-014-normalization-probe/v1` and is **not** a normative schema. Its purpose is to expose identity assumptions before implementation.

Run it with:

```bash
node scripts/01-normalize-v2-spec.mjs > /tmp/v2-probe.json
jq '{executionCount, uniqueSpecificationCount, executions}' /tmp/v2-probe.json
```

## Failed source capture

The command below failed because the RxJS documentation page did not expose extractable static article content to Defuddle:

```text
defuddle parse https://rxjs.dev/guide/operators --md
Error: No content could be extracted from https://rxjs.dev/guide/operators
```

The design does not rely on this failed capture. The generic `pipe`/operator concept is adequately represented by the other sources, and the proposed API intentionally avoids importing RxJS stream semantics into scientific identity.

A second lookup attempted to read `pkg/rag/labrunner/protocol.go` and returned:

```text
ENOENT: no such file or directory, access '/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/rag/labrunner/protocol.go'
```

The protocol definitions are actually split between `pkg/rag/labrunner/process.go` and `types.go`.

## Review checklist for evidence use

Before accepting a design claim, verify:

- Is it current behavior, a rag-sol2 prototype behavior, or a proposed v2 decision?
- Does a semantic claim cite a type, validator, trace, test, or experiment file?
- Does a product convenience preserve the experiment contract's identity and trace truthfulness?
- Does an external pattern introduce hidden callbacks, provider authority, mutable state, or lossy traces?
- Is a dataset labeled smoke, candidate, frozen, or adjudicated?
- Can the same normalized IR be executed without Goja?

## Related

- [Composable RAG DSL v2 architecture and implementation guide](../design-doc/01-composable-rag-dsl-v2-architecture-and-implementation-guide.md)
- [Investigation diary](./01-investigation-diary.md)
- [Ticket index](../index.md)
- [Normalization probe](../scripts/01-normalize-v2-spec.mjs)
