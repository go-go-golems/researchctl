---
Title: RAG DSL v2 glossary and architecture clarifications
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
    - Path: abs:///home/manuel/code/wesen/go-go-golems/scraper/pkg/doc/topics/scraper-workflow-api-reference.md
      Note: Current scraper workflow API contract and intended embedding use
    - Path: abs:///home/manuel/code/wesen/go-go-golems/scraper/pkg/engine/model/types.go
      Note: Workflow and op identity dependency retry queue and artifact model
    - Path: abs:///home/manuel/code/wesen/go-go-golems/scraper/pkg/workflow/package.go
      Note: Durable workflow package entrypoint and dependency graph builder considered for coarse orchestration
    - Path: abs:///home/manuel/code/wesen/go-go-golems/scraper/pkg/workflow/runtime.go
      Note: Persistent scheduler lifecycle showing why scraper should not execute in-attempt RAG dataflow
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/gojamodules/rag/module.go
      Note: Current Goja authoring module whose immediate-callback boundary informs v2
    - Path: repo://pkg/lab/runtime.go
      Note: Researchctl lifecycle authority contrasted with scraper workflow lifecycle
ExternalSources: []
Summary: Clarifies repository ownership, operator identifiers, unit strategies, researchctl domain and payload terminology, JavaScript lambda boundaries, greenfield removal of v1 compatibility, the three distinct graph layers, possible scraper workflow reuse, and the core RAG DSL vocabulary.
LastUpdated: 2026-07-17T16:10:00-04:00
WhatFor: Resolve ambiguous terms in the primary design and provide a shared vocabulary for architecture review and implementation.
WhenToUse: Read alongside the primary design whenever discussing repository boundaries, operators, schemas, IR, execution payloads, graphs, representations, collapse, lineage, or prototype cutover.
---


# RAG DSL v2 glossary and architecture clarifications

## Purpose and status

This note answers the architecture-review questions raised after the first RESEARCHCTL-014 design pass and records the final implemented vocabulary after Phases 0–8. It also corrects three conservative assumptions in the original guide now that the greenfield cutover is complete:

1. **Keep researchctl fully RAG-independent.** The RAG repository owns the dependency-light contract, compiler, operator vocabulary, trace semantics, RAG-to-researchctl adapter, CLI, and worker. The adapter imports researchctl's public generic SDK; researchctl imports nothing from RAG.
2. **Use `rag-pipeline` rather than `rag-retrieval` as the researchctl domain name** if one execution may include preparation, retrieval, reranking, generation, and evaluation.
3. **Delete v1 compatibility paths instead of retaining historical readers, runners, aliases, and converters.** Keep the generic researchctl laboratory kernel; remove only superseded RAG-specific prototypes.

These clarifications are incorporated into the primary design guide and define the binding greenfield policy.

## 1. Repository split

### Short answer

Treat the three repositories as follows:

| Repository | Permanent role | Must not own |
|---|---|---|
| `researchctl` | Fully domain-neutral scientific control plane, public laboratory SDK, opaque execution envelope, generic process runner, artifact custody, export/import | Any RAG contract import, RAG adapter, RAG command/help/example, representation semantics, provider/index implementation, RAG-specific lifecycle table |
| `rag-evaluation-system` | Canonical RAG domain contract, compiler, Goja DSL, native operators/engine, RAG-owned researchctl adapter/CLI/worker, product runtime/host, manifests, traces and metrics | Researchctl run IDs, attempts, SQLite lifecycle, timestamps, retry authority |
| `rag-sol2` | Historical evidence in Git/ticket history only | Any executable runtime, active provider/cache/index/evaluation path, or compatibility authority |

### Recommended dependency direction

```text
rag-evaluation-system
  ├─ pkg/ragcontract            (pure DTOs/codecs; no researchctl import)
  ├─ pkg/ragcompiler            (authoring model → normalized IR/targets)
  ├─ pkg/ragoperators           (native versioned behavior)
  ├─ pkg/ragengine              (graph and prepared execution)
  ├─ pkg/researchctladapter     (imports ragcontract + researchctl public SDK)
  ├─ pkg/ragproduct             (online lifecycle; no researchctl import)
  ├─ pkg/gojamodules/rag        (Goja authoring projection)
  ├─ cmd/rag-eval               (study/preview commands)
  ├─ cmd/rag-worker             (generic-protocol observation worker)
  └─ cmd/rag-product-server     (standard-library reference host)

researchctl
  ├─ pkg/lab                    (domain-neutral laboratory SDK)
  ├─ pkg/lab/processrunner      (generic opaque-domain process runner)
  └─ experiment execute-spec   (optional generic command)

rag-evaluation-system/experiments/rag-sol2
  ├─ study.js              (pure canonical five-variant authoring)
  ├─ inputs.json           (immutable candidate references)
  └─ candidate-result.json (non-benchmark parity/execution evidence)

rag-sol2 repository
  └─ ticket/Git history only (no active playground runtime)
```

The dependency arrow should be:

```text
rag-evaluation-system/pkg/researchctladapter ─────► researchctl/pkg/lab
rag adapter/compiler/worker ──────────────────────► rag-evaluation-system/pkg/ragcontract
```

`pkg/ragcontract` stays small and dependency-light. It imports no Goja, providers, Bleve, SQLite, or researchctl. The sibling `pkg/researchctladapter` is the only RAG package that needs the researchctl SDK; it wraps a pure RAG execution specification in `lab.SpecificationRecord` and invokes the generic laboratory/process runner.

This one-way dependency keeps researchctl independently buildable and reusable by other domains. Keep `pkg/ragcontract` in `rag-evaluation-system`; do not create a fourth module or hand-copy structs.

### What happens to rag-sol2?

`rag-sol2` is not a third architectural layer. It is a prototype that discovered useful semantics:

- transcript unitization;
- raw/summary/question representations;
- parent identities;
- per-channel deduplication;
- RRF;
- source hydration;
- five controlled variants;
- evaluation metrics and cost questions.

Those semantics move into the canonical RAG contract and engine. The current JavaScript SHA implementation, provider calls, cache lifecycle, Bleve lifecycle, `CURRENT` pointer, and local evaluation execution do not survive. During the one-time cutover, the smallest deterministic rag-sol2 fixtures needed for parity act as an oracle. After parity, keep only pure study authoring/examples that test the canonical API and delete the competing runtime code.

## 2. What `index.bleve-multi/v1` and similar names mean

### They are operator identifiers

`index.bleve-multi/v1` is a stable identifier for one registered semantic operation. It is not, by itself:

- a JSON schema;
- a Go interface;
- a JavaScript function name;
- an output manifest schema;
- a broad concept such as “index.”

It links four concrete layers:

```text
JavaScript factory
  rag.indexes.bleveMulti(options)
       │
       ▼
normalized IR node
  operator: "index.bleve-multi/v1"
  config: { ... normalized config ... }
       │
       ▼
Go registry implementation
  OperatorDefinition{ID: "index.bleve-multi/v1", ...}
       │
       ▼
versioned output
  rag-index-manifest/v2 + index artifact tree
```

The identifier means: “apply version 1 of the registered Bleve multi-representation index-building semantics.” Version 1 freezes behavior such as required input ports, field mapping, representation-kind storage, vector distance, validation, deterministic metadata, and output manifest shape. A semantic behavior change requires `/v2`.

### Keep the layers named separately

| Layer | Example | Meaning |
|---|---|---|
| Concept | index | Search structure built from representations |
| JavaScript API | `rag.indexes.bleveMulti(opts)` | Author-friendly descriptor factory |
| Operator ID | `index.bleve-multi/v1` | Stable normalized semantic operation |
| Config type/schema | `BleveMultiConfigV1` | Valid options for that operator |
| Go implementation | `blevemulti.Definition` / executor | Code that validates and runs it |
| Output port type | `IndexArtifact` | Type consumed by retrievers |
| Manifest schema | `rag-index-manifest/v2` | Immutable description of produced index |

The same rule applies to:

- `units.agents-view-runs/v1`;
- `chunks.recursive/v1`;
- `representations.raw/v1`;
- `retrieve.bm25/v1`;
- `collapse.parent/v1`;
- `fusion.weighted-rrf/v1`;
- `hydrate.source-evidence/v1`.

### Naming recommendation

Use one canonical string form in IR and documentation:

```text
<namespace>.<operation>/<semantic-version>
```

Examples:

```text
index.bleve-multi/v1
retrieve.vector/v1
fusion.weighted-rrf/v1
transcript.units.agents-view-runs/v1
```

The JavaScript API can remain idiomatic camelCase. Do not make users type operator IDs for built-in factories.

## 3. Is `units.agents-view-runs` a type?

No. It is a concrete, domain-specific **unitizer operator**.

The types are approximately:

```text
input port:  SourceRecordSet<TranscriptTurn>
output port: UnitSet<TranscriptUnit>
operator:    transcript.units.agents-view-runs/v1
```

Its algorithm groups transcript turns according to AgentsView-style conversational runs: a user turn is one unit; contiguous assistant turns until the next user turn form another unit. That is policy, not a universal definition of “unit.”

The original name `units.agents-view-runs/v1` hides its transcript specificity. Prefer:

```text
transcript.units.agents-view-runs/v1
```

The generic core knows only that a unitizer transforms a compatible source-record set into a unit set with stable parent/member lineage. Other domains can register:

```text
markdown.units.sections/v1
email.units.thread-messages/v1
code.units.symbols/v1
legal.units.clauses/v1
```

The JavaScript factory:

```javascript
rag.transcript.units.agentsViewRuns()
```

returns a typed `UnitizerDescriptor<TranscriptTurn, TranscriptUnit>`. It does not create units while the authoring script runs.

## 4. Researchctl domain, authoring bundle, execution specification, and run data

### Researchctl `domain`

A researchctl execution identity has a coarse domain discriminator and a domain schema version. The domain tells researchctl which adapter/runner understands the opaque domain configuration.

For example:

```json
{
  "domain": "rag-pipeline",
  "domainSchemaVersion": "rag-pipeline/v2",
  "domainConfig": { "...": "one normalized RAG execution specification" }
}
```

The original sentence “researchctl's domain remains `rag-retrieval`” meant “reuse the existing dispatcher namespace rather than inventing a second lifecycle.” It did **not** mean that researchctl owns retrieval science.

Because this is greenfield and the new execution can include preparation, reranking, generation, and evaluation, `rag-pipeline` is a more honest domain name than `rag-retrieval`. Use `rag-retrieval` only if executions are deliberately restricted to retrieval.

### Avoid the phrase “run payload”

It is ambiguous. Use these five precise terms:

1. **Authoring program** — JavaScript source using `require("rag")`.
2. **Study bundle** — pure `rag-study/v2` document containing variants, factors, dataset, measures, and replicate policy. It is pre-execution and expands to multiple specifications.
3. **Execution specification** — one normalized `rag-pipeline-execution/v2` document for one matrix cell. It is embedded in researchctl's canonical execution identity.
4. **Attempt request** — runtime envelope researchctl passes to a runner, including the chosen execution specification, run ID, attempt ID/index, and artifact root.
5. **Run export** — completed researchctl evidence envelope containing specification, run, attempts, observations, artifacts, metrics, traces, and terminal summaries.

### Authoring/export bundle versus execution specification

Suppose a study declares five representation variants and two collapse scopes:

```text
rag-study/v2
  variants = 5
  factor collapse = [chunk, unit]
  replicates = 3
```

The study bundle is one portable pre-execution document. Expansion produces ten execution specifications:

```text
raw × chunk
raw × unit
summary × chunk
summary × unit
...
all × unit
```

Researchctl then creates three fresh runs for each specification. The study bundle is not itself a scientific run, and it is not passed wholesale to one worker attempt.

## 5. Lambda boundary

### Lambdas are allowed during authoring

These are supported and useful:

```javascript
rag.pipeline("transcript", p => p
  .units(rag.transcript.units.agentsViewRuns())
  .chunks(rag.chunks.recursive({ maxRunes: 1200 }))
)

rag.fragment("common-retrieval", p => p
  .embedding(rag.embeddings.model("nomic"))
)
```

The Goja host invokes each lambda immediately with a Go-backed child builder. The lambda may use normal JavaScript composition and closures. Its only durable result is the typed builder state it creates.

### Lambdas do not pass into normalized IR or execution

The compiler boundary is:

```text
JavaScript lambda executes now
        │
        ▼
Go-owned builder state
        │
        ▼
plain normalized IR (data only)
        │
        ▼
process protocol / worker / import-export
```

No JavaScript function, closure, bytecode, source snippet, or Goja value appears in the normalized IR.

### Is passing a lambda downward technically possible?

Only in a restricted same-process runtime. Go can retain a `goja.Callable`, schedule it through the runtime owner, and invoke it later. But it breaks or complicates:

- canonical identity;
- process isolation;
- serialization and import/export;
- worker restart/retry;
- concurrency and Goja ownership;
- security review;
- cross-language execution;
- deterministic tracing.

Therefore it is not supported in portable/product/study plans.

If runtime customization is needed, choose one of:

1. a registered versioned native operator;
2. a restricted, serializable expression AST with explicit semantics;
3. a content-addressed WASM/operator artifact under a separately designed sandbox contract.

Do not silently serialize JavaScript source and call it a pipeline node.

### “Passed downwards” can mean two different things

- **Downward in the builder hierarchy:** yes. A parent immediately passes a child builder to a configurator.
- **Downward into the compiler/worker/runtime:** no. Only normalized data crosses that boundary.

## 6. Greenfield cutover: what is legacy and can it be deleted?

### What “legacy” referred to

In the first design pass it referred to:

- `rag-retrieval-spec/v1` and `rag-query-trace/v1`;
- the current `require("rag")` v1 builder/export surface;
- `researchctl experiment run-rag` v1-specific loading;
- v1 worker protocol and runner implementation;
- historical RAG experiment/laboratory tables and migrations with no writers;
- rag-sol2's local generation/index/current-pointer lifecycle;
- compatibility readers/converters proposed only for old exports.

It did **not** refer to researchctl's domain-neutral `pkg/lab` kernel. The laboratory's run/attempt/artifact/export model is the foundation to keep.

### Greenfield recommendation

Since no backward compatibility is required:

- replace, do not parallel-install, the JavaScript RAG module;
- replace v1 domain/trace/worker contracts with the clean new contract;
- delete v1-only CLI/help/examples/tests after equivalent v2 coverage exists;
- remove dead RAG-specific database migrations/tables if all disposable development DBs can be recreated;
- do not implement v1 readers, converters, aliases, or dual runners;
- copy only useful deterministic fixtures into canonical tests and then delete rag-sol2 execution/lifecycle code;
- leave RESEARCHCTL-013 ticket artifacts in their ticket as historical design evidence; do not copy them into runtime packages.

### How this changes the implementation plan

The implementation has no sibling `specv2` packages, version dispatch, or transition scaffolding. Use this sole target layout:

```text
rag-evaluation-system/pkg/ragcontract          canonical new contract
rag-evaluation-system/pkg/ragcompiler          new compiler
rag-evaluation-system/pkg/ragengine            new operators
rag-evaluation-system/pkg/researchctladapter   RAG-owned integration
rag-evaluation-system/pkg/gojamodules/rag      replaced API
researchctl/pkg/lab                            unchanged generic authority
researchctl/pkg/lab/processrunner              generic only, if needed
```

Use `/v2` consistently for the JavaScript DSL's serialized pipeline IR, study, product plan, execution specification, and query trace. This records the second semantic generation even though no v1 runtime is retained. Each newly introduced operator starts independently at `/v1` because operator semantic versions are not the pipeline schema version. This decision is fixed before golden fixtures.

## 7. Why a DAG appears, and whether scraper should execute it

### Three different graphs are involved

The first design used “DAG” too broadly. Separate:

#### A. Semantic dataflow graph inside one RAG execution

```text
corpus → units → chunks → representations → index
                                      ├→ lexical retrieval ─┐
query ────────────────────────────────┼→ vector retrieval ──┤
                                                             ▼
                                                      collapse/fusion
                                                             ▼
                                                     hydrate/rerank/generate
```

This graph describes typed data dependencies and parallel/fan-in semantics. It is normalized IR. Most nodes execute within one researchctl attempt and often within one worker process.

#### B. Study expansion graph/matrix

Five variants × two collapse modes is primarily a set or Cartesian product, not necessarily a DAG. Researchctl creates independent execution specifications and replicate runs.

#### C. Durable orchestration graph across jobs

Long-running materialization may need durable steps:

```text
freeze corpus → generate representations → embed → build index → evaluate
```

These steps may warrant queues, leases, retries, persisted dependency state, and resumability. This is a workflow-engine problem.

### What scraper provides

The inspected scraper repository has a durable Go workflow API under `pkg/workflow` and JavaScript submit/op runtimes. Its workflow runtime owns:

- durable workflow and step IDs;
- SQLite state;
- dependency readiness;
- leases and worker polling;
- queues and rate limits;
- retry/cancel operations;
- dynamic child-step emission;
- artifacts and projections.

`pkg/workflow.RunBuilder.Step` creates `model.OpSpec` dependencies. `workflow.Runtime` persists and schedules them. Scraper's JavaScript submit verbs create workflow ops; they are not a generic normalized-IR Goja module.

### Should RAG delegate its semantic dataflow DAG to scraper?

No. That would introduce a second lifecycle under a researchctl attempt and conflate fine-grained semantic operators with durable jobs. It would create competing workflow IDs, retry rules, timestamps, SQLite state, and artifact ownership.

The semantic RAG DAG needs a small in-memory typed graph compiler/executor, not a durable scraper workflow for every query channel.

### Could scraper help with durable materialization orchestration?

Potentially, but only at graph C and only after an explicit integration design. Viable options, in preference order:

1. **Keep the first milestone inside one researchctl attempt.** The RAG worker executes preparation and evaluation and emits artifacts.
2. **Add generic dependent execution to researchctl** if scientific build/evaluate stages need separate durable runs and artifact handoff.
3. **Extract scraper's generic workflow engine into a neutral library** and use it as an implementation detail for coarse jobs, while researchctl remains the external scientific authority.
4. **Use scraper as an external worker/orchestrator** only if its workflow evidence can be mapped into one researchctl attempt without hidden state or duplicate terminal authority.

Do not import scraper's site concepts, submit-verb `ctx`, scraper database modules, or dynamic op semantics into the RAG contract.

### What can be reused safely now?

- design lessons about typed Go entrypoints versus JS submit verbs;
- queue/retry/lease implementation if later extracted generically;
- generic DAG validation/topological sort if isolated from lifecycle;
- artifact/projection patterns at coarse job boundaries.

The current `pkg/workflow` is a Go API, not the `require("rag")` authoring substrate. The current JavaScript runtime is workflow-shaped and expects durable `ctx`/op semantics, so it is the wrong layer for RAG pipeline authoring.

## 8. Glossary

### Adjudicated dataset

An immutable evaluation dataset whose judgments were produced or reviewed under a documented human protocol. “Adjudicated” describes judgment quality/process, not merely immutability.

### Artifact

A file, directory tree, or byte object used or produced by an execution. Researchctl records authoritative digest, size, kind, schema/media type, URI, and verification. Examples: representation set, embedding set, index tree, report.

### Artifact reference

A stable input descriptor pointing to an immutable artifact by role, kind, ID/digest, and optional catalog location. A local path alone is not a scientific artifact reference.

### Attempt

One operational try to execute a researchctl run. Retries create new attempts under the same run. Attempts own runner version, environment, observations, and terminal attempt status.

### Study bundle

Also called an authoring bundle. A portable pre-execution document such as `rag-study/v2`. It contains variants, factors, datasets, measures, and scheduling intent and expands into multiple execution specifications. It is not a run and has no attempt timestamps.

### Authoring grammar

The JavaScript-facing vocabulary—factories, fluent methods, nested configurators, fragments, and recipes—used to express intent before normalization.

### Candidate

A retrieved item as it moves through channels, collapse, fusion, hydration, and reranking. A candidate may refer to a representation hit, a parent chunk/unit, or hydrated evidence depending on stage; traces must name the stage and identity explicitly.

### Candidate dataset

An evolving evaluation dataset suitable for research iteration but not yet frozen/adjudicated. Metrics are provisional.

### Canonical JSON

The deterministic JSON encoding used to hash identity-bearing values. It fixes object key order, number/string rules, and rejects unsupported values. Researchctl's Go implementation is authoritative.

### Capability validation

Checking whether the selected worker/operator/provider can execute the already structurally valid specification: e.g. vector support, model availability, filter enforcement, dimensions, operator versions.

### Channel

One named retrieval path, such as raw lexical or summary vector retrieval. A channel has one retriever, representation selection, candidate window, filters, and ordered hits.

### Channel-local collapse

Deduplication/grouping performed independently inside each channel before fusion. It prevents multiple representations of the same parent—especially multiple synthetic questions—from casting multiple votes in one channel.

### Chunk

A stable exact range of source/unit content used for indexing or citation. It carries parent unit identity, byte/logical ranges, content digest, and chunker lineage.

### Collapse

Grouping multiple candidates by a declared key (chunk, unit, document) and choosing/aggregating a representative according to a versioned policy.

### Collapse identity

The identifier used as the grouping key for collapse and often as the entity receiving fusion/relevance credit. Examples: `chunk:v2/...` or `unit:v1/...`. It is distinct from the matched representation ID and the cited evidence chunk ID.

### Collapse policy

The complete semantics for grouping, representative selection, score aggregation, tie-breaking, and output order. “Collapse by unit” is incomplete unless representative/tie behavior is also defined.

### Corpus snapshot

An immutable ordered collection of source records with stable IDs, content digests, schema, and provenance. It is the root input for preparation.

### DAG

Directed acyclic graph. In this design it most often means the typed semantic dataflow between operators. It must not be confused with study matrix expansion or a durable workflow scheduler.

### Dataset split

A named immutable subset such as development, validation, test, or holdout. The split is part of execution semantics and identity.

### Derivation

The recorded operation and inputs that produced a derived artifact or representation: parent digest, operator ID/config, model/prompt manifests, decoding parameters, output schema, and output digest.

### Descriptor

A Go-backed authoring value naming a semantic operation and its typed configuration. It does not open resources or execute work. Example: the value returned by `rag.retrieve.vector(...)`.

### Domain (researchctl)

An opaque coarse string in researchctl's generic execution identity naming the schema family of `domainConfig`. The submitting RAG-owned adapter selects a compatible worker; researchctl only compares advertised domain/version strings and never imports the RAG schema. Recommended value: `rag-pipeline`.

### Domain configuration

The canonical domain-specific execution specification embedded in a generic researchctl execution identity. For RAG, this is one normalized pipeline/study cell, not the whole study bundle.

### Evidence

Immutable source-backed content presented as support for a result or answer. Generated summaries/questions can be retrieval signals but are not source evidence unless explicitly classified otherwise under a different contract.

### Evidence identity

The stable ID/digest of the source record/chunk actually returned or cited. It may differ from the representation that matched and the unit used for collapse.

### Execution identity

Researchctl's canonical hash input: domain/version, immutable inputs, normalized domain config, requested measures, and factors. It identifies scientific semantics, not a replicate.

### Execution specification

One normalized, executable domain document for one matrix cell. It is wrapped in researchctl's execution identity and consumed by one or more replicate runs.

### Factor

A controlled independent variable in a study, such as collapse scope, model, chunk size, or representation set. A factor value participates in semantic identity.

### Final collapse

Collapse after channel fusion, used to determine final result granularity. It is distinct from channel-local collapse before fusion.

### Fragment

A reusable authoring-time function applied immediately to a compatible Go-backed builder. It leaves normalized builder state; the function itself is not serialized.

### Frozen dataset

An immutable dataset with fixed identity. It may still lack adjudicated judgments; frozen and adjudicated are separate properties.

### Fusion

Combining ranked outputs from multiple retrieval channels into one ranked candidate list. Weighted reciprocal rank fusion is one fusion operator.

### Hydration

Resolving a candidate/collapse identity to full immutable source evidence and citation metadata. Hydration is explicit because indexed representations may contain generated or compressed text.

### Immutable manifest

A content-addressed structured description of an artifact, its schema, counts, parent digests, production operator/config, and compatibility properties.

### Index

A physical search structure built from representations and optional embeddings. An index manifest identifies engine/version, mapping, inputs, representation kinds, dimensions, counts, and artifact digest.

### Lineage

The directed provenance chain linking an output to its exact parents and producing semantics. Example: corpus → units → chunks → summary representations → embeddings → index. Lineage validation proves referenced parents/digests/schemas are compatible and prevents mixing artifacts from different corpora or chunk plans.

### Manifest

See immutable manifest. A manifest describes an artifact; it is not necessarily the artifact bytes themselves.

### Matrix cell

One fully selected combination of study variant and factor values. It compiles to one execution specification.

### Normalization

Converting valid authoring state into one canonical semantic form: expanding defaults/recipes, sorting set-like values, preserving only semantic order, canonicalizing configs, and assigning stable node references.

### Normalized pipeline IR

The data-only typed graph produced after authoring callbacks have run and recipes/defaults have expanded. It is portable across Goja, process, import/export, and product/study targets.

### Observation

Evidence emitted during an attempt—event, metric, trace, or artifact. An observation-only worker may emit these but cannot control researchctl lifecycle.

### Observation-only worker

A process or component that receives a resolved execution request, performs domain work, and emits observations. It cannot create IDs, choose researchctl timestamps, persist lab state, or close runs.

### Operator

A registered, versioned semantic transformation with typed ports, normalized config, validation, capability requirements, Go execution, and observation rules. Example: `fusion.weighted-rrf/v1`.

### Operator identifier

The stable `<namespace>.<operation>/<version>` name of an operator. It links JavaScript descriptors, normalized IR, Go registry implementation, and expected semantics.

### Parent chunk / parent unit

The source chunk/unit from which a representation was produced. Generated questions and summaries preserve both parent identities.

### Port

A typed named input or output of an IR operator. Ports let the compiler reject invalid connections before execution.

### Product plan

A compiled pipeline plus request/response/citation/runtime policy intended for an online host. It does not contain researchctl run/attempt lifecycle.

### Provenance

Context about where an authored/specification value came from: source file digest, compiler version, labels, repository commit, or external origin. Provenance may be recorded without affecting semantic identity unless explicitly promoted to an identity-bearing manifest.

### Query trace

The authoritative per-query record of channel hits, collapse groups, fusion contributions, hydration, reranking, generation, relevance, timing, usage, and failures.

### Recipe

Authoring sugar that expands to ordinary operators/IR. The executor never receives a privileged recipe node.

### Relevance target

The identity level against which judgments and metrics are computed: document, unit, chunk, or answer. It must match final result identity semantics.

### Representation

Content indexed or searched to improve retrieval. Examples: raw chunk text, generated summary, synthetic question, structured field rendering. A representation has its own identity and parent/evidence lineage.

### Representation identity

The stable ID/digest of the exact indexed record that matched. Multiple representation identities may share one parent chunk or unit.

### Retrieval representation

Synonym for representation when emphasizing its role as a search signal rather than cited evidence.

### Run

A fresh scientific replicate under one execution specification. Runs are not content hashes. Each run can have one or more retry attempts.

### Run export

The complete portable researchctl evidence envelope for a finished run: specification, run, attempts, observations, artifacts, traces, metrics, and terminal summaries.

### Schema

A versioned serialized data shape and validation contract. Operator IDs are not schemas, although their configs and outputs use schemas/types.

### Smoke fixture / smoke dataset

A tiny deterministic input used to prove wiring and invariants. It must not be presented as a model-quality benchmark.

### Source evidence

Content directly derived as an exact range/record from the immutable corpus, suitable for grounding/citation.

### Study

A declarative experiment definition containing pipeline, variants, factors, dataset, metrics, invariants, and replicate policy. It expands into execution specifications.

### Trace policy

Rules controlling trace completeness and sensitive-content handling. Scientific comparison usually needs full or reconstructable traces.

### Typed IR

An intermediate representation whose nodes have declared input/output port types and validated configs rather than arbitrary maps connected by strings.

### Unit

A domain-level grouping used for relevance, collapse, and citation organization. Examples: transcript conversational run, email message, Markdown section. A unit is a data type/record; a unitizer is the operator that creates units.

### Unitizer

An operator transforming compatible source records into units under a named policy, such as `transcript.units.agents-view-runs/v1`.

### Untraceable collapse behavior

Any grouping/deduplication where the trace cannot reconstruct:

- the collapse key;
- all grouped candidates;
- pre-collapse ranks/scores;
- selected representative;
- aggregation/tie policy;
- post-collapse rank/score.

Such behavior must be rejected for scientific execution because it can change metrics without explainable evidence.

### Variant

A named controlled pipeline modification in a study, such as raw-only or raw+summary. A variant selects semantic differences; display names alone are not identity.

### Worker protocol

The versioned process boundary carrying execution requests and observation frames. It is not the researchctl database API and grants no lifecycle authority.

## 9. Revised concise architecture

```text
JS lambdas/fragments run immediately
            │
            ▼
rag-evaluation-system compiler (canonical owner)
  authoring model → normalized rag-pipeline IR
            │
       ┌────┴───────────────┐
       ▼                    ▼
rag-product plan       rag-study bundle
                            │ expand
                            ▼
                  execution specifications
                            │
                            ▼
RAG-owned adapter wraps generic execution identity and calls researchctl SDK
                            │
                            ▼
RAG observation-only worker executes registered operators
                            │
                            ▼
researchctl stores events/artifacts/metrics/traces and exports evidence
```

`rag-sol2` sits beside the compiler only during the one-time parity cutover, then disappears as a runtime dependency and competing implementation.

## Related

- [Primary architecture and implementation guide](../design-doc/01-composable-rag-dsl-v2-architecture-and-implementation-guide.md)
- [Evidence catalogue](./02-evidence-catalogue-and-source-notes.md)
- [Investigation diary](./01-investigation-diary.md)
- [Ticket index](../index.md)
