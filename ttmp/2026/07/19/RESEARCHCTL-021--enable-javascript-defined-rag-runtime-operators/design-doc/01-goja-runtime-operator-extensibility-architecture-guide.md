---
Title: JavaScript-defined RAG runtime operators — architecture, contracts, and implementation guide
Ticket: RESEARCHCTL-021
Status: active
Topics:
    - rag
    - researchctl
    - javascript-bindings
    - architecture
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/code/wesen/go-go-golems/go-go-parc/Research/KB/Projects/widget-dsl.md
      Note: Project map for recent Widget IR, typed-builder, grammar, v2/v3, xgoja, and compiler DSL experiments that shaped the design
    - Path: abs:///home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/processrunner/runner.go
      Note: Durable runner frame import into immutable laboratory evidence.
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-worker/main.go
      Note: RAG worker protocol, input loading, provider preflight, prepared state, and engine lifecycle.
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/gojamodules/rag/module.go
      Note: Current compile-time JavaScript authoring module and typed descriptor boundary.
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/engine.go
      Note: Runtime node dispatch, value flow, traces, artifacts, metrics, and checkpoint boundary.
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/registry.go
      Note: Current native runtime operator registry.
    - Path: ws://go-go-goja/pkg/engine/factory.go
      Note: Runtime composition, selected modules, implicit globals, event loop, and owner lifecycle used by the proposed constrained realm
ExternalSources: []
Summary: Intern-oriented design for content-addressed JavaScript operator packages, typed RAG value codecs, constrained Goja execution, capability-gated provider access, and researchctl evidence custody.
LastUpdated: 2026-07-19T22:53:10-04:00
WhatFor: Explain the complete RAG study-to-evidence path and provide a phased implementation plan for adding precise, reproducible JavaScript-defined runtime operators without writing Go for every experiment.
WhenToUse: Read before changing the RAG wire contract, compiler registry, worker, Goja runtime, provider bridge, prepared store, cache identities, or researchctl packaging for runtime extensibility.
---



# JavaScript-defined RAG runtime operators

## Architecture, contracts, and implementation guide

## Document status

This document is a **proposed architecture**, not a report that the feature already exists. It supersedes the shorter handoff previously stored at this path. The current code executes JavaScript while constructing a study, but executes pipeline operators as Go implementations inside `rag-worker`.

The source snapshot used for this analysis contains uncommitted work for a concrete combined summary-and-question preparation experiment. That work is useful evidence because it shows the exact cross-cutting Go changes currently required for one experimental idea. Treat the cited line numbers as anchors into that snapshot, not as immutable API documentation.

## How an intern should read this guide

If you are new to the project, read in this order:

1. **Executive summary** — the proposed boundary in one page.
2. **System tour** — how a study moves from JavaScript to immutable researchctl evidence today.
3. **Why experiments still require Go** — the concrete extension tax.
4. **Lessons from the recent DSL work** — patterns to reuse and traps to avoid.
5. **Proposed architecture** — package, compiler, runtime, capability, and evidence contracts.
6. **Implementation plan** — file-level phases and acceptance tests.
7. **API reference and pseudocode** — contracts to implement.
8. **Decision records** — why the design chooses these tradeoffs.

---

# 1. Executive summary

RAG studies already use JavaScript effectively as an **authoring language**. A script calls `require("rag")`, uses typed fluent builders, and compiles its choices into canonical JSON. JavaScript decides which chunker, representations, retrievers, fusion policy, reranker, generator, factors, and metrics belong in a study. Go owns the model, validates the graph, canonicalizes configuration, and calculates stable identities.

The flexibility stops at the execution boundary. The compiled pipeline contains an `OperatorRef` and JSON config for each node. `rag-worker` later constructs a Go `ragengine.Engine`; the engine resolves every node through `ragoperators.Registry`; and `NativeRegistry()` contains a hard-coded list of Go implementations. The JavaScript function that authored the study is gone by then. There is no executable JavaScript artifact, runtime ABI, dynamic operator definition, or source digest in the canonical execution.

That explains the recurring experiment tax. The current combined summary-and-question experiment needed:

- a new Go descriptor/config type;
- a new `require("rag")` helper;
- a new compiler definition and hard-coded config-field list;
- a new native operator registration;
- a new Go operator implementation;
- a new provider request/response shape;
- provider adapter branching;
- tests, prompt manifests, output schema, and study JavaScript.

The proposed solution is **not callback serialization**. It is a package and runtime system:

```text
trusted operator source files
        |
        | pack + validate + hash complete source graph
        v
rag-js-operator-package/v1 artifact
        |
        | stage as a researchctl input; bind digest into execution identity
        v
canonical RAG v3 execution
  - dynamic operator declarations
  - implementation/package digests
  - typed ports and config schemas
  - declared host capabilities
        |
        | worker verifies package, host ABI, policy, providers, schemas
        v
fresh constrained Goja realm per invocation
  - package-local CommonJS only
  - no filesystem/network/process/environment modules
  - typed JSON-compatible inputs
  - pre-bound host capabilities
  - cancellation interrupt and resource limits
        |
        | validate + materialize + attribute
        v
normal RAG values, manifests, traces, metrics, artifacts, caches,
prepared bundles, checkpoints, and researchctl laboratory evidence
```

The central design rule is:

> JavaScript owns experimental policy and composition; Go owns custody, identity, capabilities, concurrency, cancellation, validation, materialization, and evidence.

A JavaScript operator should be able to decide how chunks are batched, transformed, scored, filtered, fused, or converted into representation drafts. It should not receive credentials, open sockets, choose undeclared providers, write arbitrary files, forge canonical RAG manifests, invent cache identities, or call Goja from arbitrary goroutines.

The first implementation must be deliberately small:

- one content-addressed package format;
- one CommonJS entry module;
- one synchronous `run(ctx, inputs, config)` export;
- existing built-in RAG port types only;
- pure transforms only;
- fresh runtime per invocation;
- hard deadline and cancellation interruption;
- no provider calls, cache API, filesystem, network, or process access.

After that vertical slice proves identity, replay, confinement, and cancellation, add observations and typed representation materialization. Only then add a narrow, pre-bound `generateStructuredBatch` capability implemented in Go. That host call is enough to express the combined preparation experiment while preserving provider limits, secret isolation, usage accounting, schema validation, and cache identity.

## Recommendation in one sentence

Create a parallel `rag-pipeline/v3` contract that treats JavaScript implementations as content-addressed laboratory inputs with declarative operator manifests, then execute them through a generic Go `Operator` adapter in fresh capability-limited Goja realms.

---

# 2. Goals, non-goals, and trust model

## 2.1 Goals

The feature should let researchers:

- implement a new pipeline operator in JavaScript without changing the Go binary for every experiment;
- iterate on batching, filtering, transformation, scoring, fusion, representation generation, and metric ideas;
- declare exact input/output types and strict configuration schemas;
- package all executable source as an immutable, content-addressed artifact;
- reproduce the exact executable implementation used by a run;
- reuse the current engine, provider host, prepared corpus store, checkpoints, traces, metrics, artifacts, and researchctl laboratory;
- compare native and JavaScript implementations under the same protocol;
- inspect operator source, declaration, effective capabilities, and invocation identity after the run;
- fail early when the worker cannot satisfy an operator's declared capabilities.

## 2.2 Precision requirements

“Flexible” must not mean “an arbitrary map enters and another arbitrary map comes out.” Every executable operator must declare:

- logical name and version;
- package and implementation digest;
- entry module and export;
- input ports and value types;
- output ports and value types;
- configuration JSON Schema and defaults;
- host ABI version;
- determinism/reproducibility class;
- requested capabilities and their resource bindings;
- resource limits;
- observation permissions.

Every invocation must record enough information to answer:

- Which exact source bytes ran?
- Which declaration and host ABI interpreted them?
- Which canonical config and input digests were used?
- Which provider/model/prompt/schema/effective settings were used?
- Which seed and deterministic-global policy applied?
- Which output digest, cache outcome, trace, metrics, and artifacts resulted?

## 2.3 Non-goals

The first implementation is not intended to:

- run untrusted third-party code in a hardened multi-tenant sandbox;
- expose general HTTP, filesystem, database, environment, process, or shell APIs;
- support npm installation or arbitrary `node_modules` resolution;
- support native Node.js addons;
- make live provider responses bit-for-bit deterministic;
- let JavaScript create canonical manifests or provenance records directly;
- replace high-performance native indexing or embedding primitives immediately;
- preserve the existing v2 wire schema while silently changing its semantics;
- serialize closures, lexical environments, or runtime-local Goja values.

## 2.4 Trust model

Operator source is **trusted experiment code**, comparable to the study JavaScript already loaded from a repository. Capability restriction protects against accidental access, undeclared dependencies, secret leakage, and non-reproducible ambient behavior. It is not a claim that Goja is a hostile-code security boundary.

There are three isolation layers:

1. **Language/host confinement:** only package-local source and explicitly registered host capabilities are visible.
2. **Runtime confinement:** a fresh realm prevents state from leaking across invocations; input/output limits and interruption constrain common failures.
3. **Process confinement:** researchctl already launches `rag-worker` as an external process with an attempt timeout. A worker crash or forced kill does not mutate the researchctl process.

If the project later needs hostile-code execution, run JavaScript operators in a separate process with OS-level resource controls and a narrower RPC ABI. Do not relabel the in-process Goja design as a secure sandbox.

---

# 3. Vocabulary

## Study authoring runtime

The Goja runtime used by `rag-eval study validate|explain|compile|run` to execute a JavaScript file that exports a serialized `ragcontract.Study`.

## Runtime operator

A pipeline implementation invoked by `ragengine.Engine` for a canonical node. Today every runtime operator is Go code implementing `ragoperators.Operator`.

## Recipe

A compile-time authoring macro that expands a convenient description into ordinary pipeline IR. Recipes do not need a runtime JavaScript engine once expanded.

## Operator package

A content-addressed artifact containing JavaScript source files, schemas, declarations, and package metadata needed to reproduce executable behavior.

## Operator declaration

A non-executable canonical description of an operator's logical identity, ports, config schema, capabilities, limits, host ABI, and entrypoint.

## Host ABI

The versioned contract between JavaScript and Go: invocation arguments, value codecs, capability methods, errors, observations, cancellation behavior, and deterministic globals.

## Value codec

A Go-owned conversion between an engine value such as `[]ragoperators.Chunk` and a canonical JavaScript-facing JSON shape, plus validation/materialization of JavaScript output.

## Capability

A narrow host service explicitly granted to an operator, such as structured generation through one pre-bound model/prompt/schema resource. A capability is not a generic service locator.

## Reproducibility class

A declaration of what “same run” can promise: pure deterministic output, seeded deterministic output, or provider-backed attributable/replayable execution.

---

# 4. Current system tour

## 4.1 End-to-end path today

```mermaid
flowchart TD
    A[study.js] --> B[cmd/rag-eval study loader]
    B --> C[Goja require rag]
    C --> D[ragmodel builders and descriptors]
    D --> E[ragcompiler normalize and validate]
    E --> F[ragcontract Study and ExpandedCell]
    F --> G[researchctladapter WrapExecution]
    G --> H[researchctl ExecutionIdentity]
    H --> I[processrunner verifies inputs]
    I --> J[rag-worker]
    J --> K[provider preflight]
    K --> L[ragengine Engine]
    L --> M[ragoperators NativeRegistry]
    M --> N[events traces metrics artifacts]
    N --> O[researchctl immutable attempt evidence]
```

The same path in plain text is:

```text
study JavaScript
  -> Go-backed authoring objects
  -> canonical Study JSON
  -> expanded cell / PipelineExecution
  -> researchctl SpecificationRecord
  -> verified artifact inputs
  -> rag-worker
  -> Go operator registry
  -> engine values and observations
  -> researchctl attempt evidence
```

## 4.2 The study loader executes JavaScript only at compile time

`cmd/rag-eval/cmds/study/load.go:15-33` creates a plain Goja runtime, registers only the `rag` native module, executes `require(<absolute-study-path>)`, exports the result, marshals it to JSON, and decodes a `ragcontract.Study`.

The important consequence is that only the exported JSON survives. Runtime values such as:

- JavaScript functions;
- closures and captured variables;
- object identity;
- module cache state;
- hidden Go pointers;
- Goja symbols;

are not part of the study contract and are not present in `rag-worker`.

The loader currently uses `require.NewRegistry()` with its default filesystem source loader. That is acceptable for trusted authoring scripts, but it is not an appropriate runtime operator loader because a default registry can read arbitrary paths visible to the worker.

## 4.3 `require("rag")` is a typed authoring DSL

`pkg/gojamodules/rag/module.go:23-83` implements both `modules.NativeModule` and `modules.TypeScriptDeclarer`. The loader exports factories and namespaces for pipelines, fragments, queries, products, studies, representations, embeddings, indexes, retrieval, collapse, fusion, hydration, reranking, generation, metrics, datasets, and recipes.

Builder objects hold hidden Go values using per-runtime Goja symbols (`module.go:35-49`). Pipeline methods mutate a Go `ragmodel.PipelineBuilder` and return the same JavaScript builder object (`module.go:268-303`). Configuration lambdas are invoked immediately and validated as functions (`module.go:666-673`). Options cross into Go through JSON and `DisallowUnknownFields` (`module.go:675-691`).

This is a good boundary:

- JavaScript expresses composition.
- Go owns typed state.
- Configurator callbacks are compile-time only.
- strict decode catches misspelled options.
- terminal compilation produces ordinary wire data.

The missing feature is a separate, explicit mechanism for **persisted runtime callbacks**.

## 4.4 Canonical pipeline IR contains data, not implementations

The current wire contract defines a closed `PortKind` enum and a small `OperatorRef` containing only `kind` and `version` (`pkg/ragcontract/types.go:16-38`). A node contains:

```go
type Node struct {
    ID       string
    Operator OperatorRef
    Inputs   []InputBinding
    Config   json.RawMessage
    Order    int
}
```

There is no implementation digest, package binding, declaration digest, host ABI, capability set, or source artifact reference in `OperatorRef` or `Node` (`types.go:59-65`).

`ragmodel.BuildIR` constructs a fixed pipeline shape and writes descriptor `OperatorRef` and config into each node (`pkg/ragmodel/compile.go:40-120`). Recipe expansion for composed representations still ends in normal nodes; no recipe code runs in the worker.

## 4.5 The compiler definition registry is hard-coded

`pkg/ragcompiler/registry.go:15-28` separates operator definitions from implementations. A definition declares input/output ports, defaults, capabilities, resources, observation schemas, and whether the entry is a recipe. That separation is useful and should remain.

The limitation is registration. `BuiltinRegistry()` constructs every definition in Go (`registry.go:63-88`). `normalizeConfig` checks fields through a hard-coded map keyed by operator kind (`registry.go:134-184`). Adding an operator therefore requires recompiling the compiler even when its behavior could be expressed entirely in JavaScript.

During normalization, unknown operators are rejected (`pkg/ragcompiler/normalize.go:36-54`), port kinds are checked (`normalize.go:74-96`), and the semantic node ID is derived from operator ref, inputs, config, and order (`normalize.go:98-105`). Because the current `OperatorRef` has no implementation digest, changing JavaScript source would not change a node ID unless its digest were placed somewhere else in canonical node identity.

## 4.6 Runtime implementations are a second hard-coded registry

A Go runtime operator implements:

```go
type Operator interface {
    Ref() ragcontract.OperatorRef
    Execute(context.Context, ragcontract.Node, map[string]any, *Environment) (map[string]any, error)
}
```

The registry keys implementations by `kind/version` (`pkg/ragoperators/registry.go:11-31`). `NativeRegistry()` manually lists every implementation (`registry.go:41-48`).

`ragengine.New(nil)` combines the native implementation registry with the compiler's builtin definition registry (`pkg/ragengine/engine.go:53-63`). These are separate registries, but both are static Go data. A dynamic design must install both a definition and an implementation adapter for a packaged JavaScript operator.

## 4.7 Engine execution is already the right integration point

The engine provides valuable infrastructure that JavaScript operators should reuse rather than replace:

- validates execution and pipeline schema versions;
- rejects non-canonical pipeline IR;
- recalculates and verifies cell identity;
- emits the canonical pipeline as an artifact;
- infers query-independent nodes;
- creates query checkpoint identity;
- restores checkpoints;
- invokes nodes in canonical order;
- tracks per-node duration and status;
- validates runtime output ports against definitions;
- emits artifacts through the observer;
- produces query traces and evaluation metrics.

The dispatch seam is small: `executeQuery` resolves the implementation (`engine.go:238-258`), invokes `Execute`, then checks outputs against the definition (`engine.go:264-300`). A generic `JavaScriptOperator` can fit this seam without creating a second pipeline runner.

The JavaScript adapter must still participate in all the surrounding invariants. It cannot return a value and bypass output validation, trace attribution, artifact handling, or checkpoint identity.

## 4.8 The runtime environment contains sensitive host capabilities

`ragoperators.Environment` contains manifest and schema resolvers, generator, embedder, reranker, cache, mutable trace, current query, usage, concurrency, settings fingerprint, and event emission (`pkg/ragoperators/types.go:154-174`). Passing this Go struct directly to JavaScript would expose too much authority and too many mutable Go objects.

A JavaScript operator must receive a newly constructed capability object that exposes only declared methods. It must never receive `*Environment`, provider structs, credentials, cache internals, observer implementations, or mutable trace pointers.

## 4.9 Caches, prepared state, and checkpoints depend on identity

The current generation cache binds:

- operator ref;
- canonical operator config;
- parent digest;
- model manifest digest;
- prompt manifest digest;
- output schema fingerprint;
- effective provider settings fingerprint.

See `pkg/ragoperators/represent.go:43-58` and `represent.go:207-224`. A JavaScript implementation digest and host ABI must be added to any equivalent cache identity. Otherwise source changes could incorrectly reuse old results.

Prepared corpus identity currently binds corpus digest, pipeline digest, generation settings fingerprint, and embedding fingerprint (`pkg/ragengine/prepared_store.go:17-23`). The pipeline digest will include JavaScript implementation references in v3, which is good, but explicit ABI/package fields make audits easier.

Prepared serialization supports only units, chunks, representations, and embeddings (`prepared_store.go:175-236`). That is an important constraint: a custom JavaScript-only port type cannot survive worker restart until a codec and prepared-store serialization kind exist.

Query checkpoint identity includes execution digest, query ID/text digest, prepared corpus digest, generator/reranker fingerprints, and evaluation policy digest (`pkg/ragengine/checkpoints.go:18-40`). If the execution digest includes package and declaration digests, checkpoint reuse becomes source-safe.

## 4.10 The worker is the authoritative runtime host

`cmd/rag-worker/main.go:119-187`:

1. decodes one stdio request;
2. installs signal cancellation;
3. loads fixture or real providers;
4. emits a protocol hello;
5. validates domain and execution;
6. loads corpus and evaluation inputs;
7. validates lineage;
8. preflights provider requirements;
9. constructs the engine.

It then opens or builds prepared state and executes the engine (`main.go:189-226`). JavaScript operator packages must be loaded and verified here, before `Engine.Prepare` or `Engine.Execute`, because both paths can invoke operators.

The worker's capability descriptor already reports providers, manifest digests, prompt digests, effective provider identities, and concurrency limits (`pkg/ragproviders/provider_set.go:209-255`). Extend this descriptor with the JavaScript host ABI, supported package schema, supported value codecs, capability kinds, and resource limits.

## 4.11 Researchctl already provides the correct custody boundary

A researchctl `ExecutionIdentity` binds domain/version, artifact inputs, domain config, requested measures, and factors (`researchctl/pkg/lab/types.go:39-47`). `researchctladapter.WrapExecution` canonicalizes the RAG execution and places resolved inputs into this identity (`pkg/researchctladapter/adapter.go:241-269`).

The generic process runner:

- resolves each input under the artifact root;
- rejects duplicate roles and unresolved catalog aliases;
- rejects symlinks and non-regular files;
- verifies declared size and SHA-256 digest;
- launches the worker as a child process;
- enforces the stdio protocol;
- screens every frame for configured secret canaries;
- persists event, trace, metric, artifact, and completion frames.

See `researchctl/pkg/lab/processrunner/resolver.go:17-63` and `runner.go:72-158,177-255`.

This means an operator package should be staged as an ordinary `lab.ArtifactRef`. Researchctl does not need JavaScript semantics. It only needs a role, kind, URI, digest, size, schema version, and media type.

---

# 5. Why a new experiment still requires Go

## 5.1 Concrete case: combined summary and synthetic-question preparation

The analyzed working tree contains an in-progress operator named `representations.combined-summary-questions/v1`. Its study JavaScript is concise: it asks one operator to batch chunks and return one summary plus several questions per chunk.

The runtime behavior was not concise to add. The change spans:

- `pkg/gojamodules/rag/module.go` — add `combinedSummaryQuestions`;
- `pkg/ragmodel/descriptors.go` — add config and descriptor constructor;
- `pkg/ragcompiler/registry.go` — add definition and allowed config fields;
- `pkg/ragoperators/registry.go` — register implementation;
- `pkg/ragoperators/combined_prepare.go` — implement batching, provider calls, validation, ordering, and materialization;
- `pkg/ragoperators/types.go` — add a provider result shape;
- `pkg/ragproviders/geppetto/generation.go` — parse and render the new request kind;
- `pkg/ragoperators/operators_test.go` — test runtime behavior;
- prompt manifest/template and output JSON Schema;
- study JavaScript.

This is exactly the cost RESEARCHCTL-021 should remove for experiment-specific policy. Some Go changes remain appropriate when adding a genuinely new primitive provider capability or engine value type. They should not be required for each new batching or transformation strategy built from existing primitives.

## 5.2 What belongs in JavaScript in this example

JavaScript should own:

- chunk ordering policy;
- batch construction;
- batch size and rune-budget logic;
- request payload shape assembled from chunks;
- mapping structured provider responses into summary/question drafts;
- experiment-specific validation such as one result per chunk and N questions;
- progress labels specific to the experiment.

Go should own:

- resolving the declared model, prompt, and schema;
- provider credentials and transport;
- effective settings identity;
- concurrency gates;
- context cancellation;
- schema validation of provider output;
- usage and cost aggregation;
- cache identity and atomic cache writes;
- canonical representation IDs/digests/citations/derivations;
- representation-set manifest and artifact materialization;
- trace, checkpoint, and researchctl evidence integration.

This split preserves experiment flexibility without asking JavaScript to reimplement scientific custody.

---

# 6. Lessons from the recent DSL experiments

The linked `widget-dsl.md` project map points to several recent DSL and compiler experiments. They are not directly RAG runtime implementations, but they provide tested design patterns.

## 6.1 Separate intent, IR, and target execution

The Widget IR work uses:

```text
JavaScript intent -> JSON-compatible Widget IR -> React renderer
```

JavaScript does not reproduce React DOM or CSS behavior. It creates semantic data; the target owns rendering. The same separation should apply here:

```text
JavaScript experiment policy -> typed RAG value drafts -> Go materializers/providers/engine
```

A JavaScript representation operator should return “summary draft for chunk X,” not construct a complete `RepresentationRecord`, derivation, manifest, and artifact by hand.

## 6.2 Typed specs should precede fluent syntax

Widget DSL v2 first defined typed intent specs, validation, and lowering, then placed Goja builders over those specs. This avoided “method-shaped maps.” For RAG operators, define and test these Go contracts before exposing authoring helpers:

- `OperatorPackage`;
- `OperatorDeclaration`;
- `PortTypeRef`;
- `CapabilityRequest`;
- `ResourceBinding`;
- `DeterminismPolicy`;
- `InvocationIdentity`;
- `ValueCodec`;
- `RuntimePolicy`.

The JavaScript `defineOperator(...)` API should be a projection of those contracts, not the source of truth.

## 6.3 Recipes are macros, not wire types

Widget recipes expand to ordinary Widget IR. RAG already follows the same pattern for composed representations. Preserve this distinction:

- **compile-time recipe:** can be an ordinary JavaScript helper around `require("rag")`; no runtime package is needed;
- **runtime operator:** must be packaged, identified, and executed later in the worker.

Do not add a runtime package when an experiment only needs to assemble existing nodes differently. Conversely, do not pretend a compile-time recipe can express new node execution semantics.

## 6.4 Immediate configurator lambdas and persisted callbacks are different

The RAG authoring module's builder lambdas run immediately. Codesign demonstrates runtime callbacks for devices, policies, and metrics. That pattern proves Goja callbacks can implement domain behavior, but codesign's current callbacks are runtime-local: the same Goja realm holds the callback map and runs the simulator before the script exits.

RAG execution is different. Compilation and execution occur in separate processes and at different times. Therefore the transferable unit is a source package plus entrypoint—not a `goja.Callable` pointer or callback ID alone.

## 6.5 Source manifests are useful but paths are not identity

Researchctl's codesign runner records entry source, local source hashes, selected modules, and callback source labels in a `CodesignProgramManifest` (`researchctl/pkg/codesign/artifacts/program.go:16-38`). That is a valuable precedent.

For RAG operators, strengthen it:

- package the source bytes, do not record only absolute paths;
- discover the complete static dependency closure, do not rely only on manual `registerSource` calls;
- sort files and hash each one;
- bind the package artifact digest into the laboratory execution identity;
- record host ABI and declaration digests;
- make the worker execute only staged artifact bytes.

## 6.6 Runtime exports, TypeScript, docs, examples, and tests are one surface

The Widget DSL v3 work found drift between runtime exports, declarations, docs, and examples. It added descriptor inventories, executable examples, golden IR, preview hosts, browser tests, and migration checks.

The RAG operator SDK should ship:

- precise `.d.ts` for `require("rag.operator")`;
- runtime/declaration parity tests;
- package examples and golden package manifests;
- `pack`, `inspect`, and `doctor` commands;
- fixture worker integration tests;
- generated help/API reference;
- a policy checker that rejects forbidden imports and dynamic `require`.

## 6.7 Golden data is necessary but not sufficient

Widget golden IR proved deterministic lowering but did not catch browser contract failures. Similarly, golden operator outputs prove package/runtime shape but not provider, cache, prepared-state, checkpoint, or researchctl integration.

Test at four levels:

1. pure package/codec unit tests;
2. Goja runtime integration tests;
3. `rag-worker` fixture protocol tests;
4. researchctl end-to-end evidence/reconstruction tests.

## 6.8 Compiler passes and provenance should be explicit

The DMETA compiler work distinguishes normalization, elaboration, lowering, realization, and code generation. Apply that vocabulary:

```text
source collection  -> discover literal local requires
normalization      -> sort files, canonicalize declaration/config/schema
validation         -> ports, schema, capabilities, limits, policy
lowering           -> author descriptor to canonical pipeline node
realization        -> declaration to Go JavaScriptOperator adapter
materialization    -> output drafts to canonical RAG values/manifests
```

Each pass should preserve provenance. A result must be traceable to source file digests, declaration, node, invocation, capability calls, and output materialization.

## 6.9 Do not rely on implicit Go-to-JavaScript struct conversion

The Widget runner found that Goja exposes Go field names rather than JSON tag names in some direct struct paths. RAG inputs should cross through explicit codec-owned JSON-compatible maps. This also prevents JavaScript from retaining pointers to mutable Go structs.

## 6.10 Capture declaration order before maps erase it

The Widget grammar found that `Object.Keys()` preserves JavaScript insertion order while exporting to a Go map loses it. Operator declarations should normalize ports explicitly, preferably as sorted arrays or ordered builder entries. Canonical identity must never depend on Go map iteration order.

---

# 7. Gap analysis

| Needed capability | Current state | Required change |
|---|---|---|
| Persist executable JS | Study loader discards functions | Content-addressed operator package artifact |
| Dynamic definition | `BuiltinRegistry()` only | Load declarations from verified packages |
| Source-safe node identity | `OperatorRef` is kind/version | Bind implementation and declaration digests |
| Dynamic config validation | hard-coded `configFields` | JSON Schema per operator declaration |
| Typed JS values | engine stores Go `any` | Explicit value codec registry |
| JS implementation dispatch | native registry only | Generic `JavaScriptOperator` adapter |
| Restricted module loading | default filesystem loader | Virtual package-only source loader |
| Capability policy | environment object is broad | Per-declaration pre-bound capability object |
| Cancellation | context checked around native calls | interrupt-aware Goja invocation primitive |
| Memory/resource limits | no Goja heap quota | size/depth caps + fresh realm + process timeout |
| Provider calls | Go interfaces only | narrow host capability, initially batch structured generation |
| Cache safety | native cache identity | include package/declaration/ABI/invocation identity |
| Prepared state | fixed value kinds | codec-aware serialization; built-ins first |
| Trace/provenance | operator kind/version only | implementation/invocation/capability metadata |
| Lab custody | corpus/evaluation staged | stage operator packages as verified inputs |
| Worker preflight | native kind switch | declaration-driven capability/resource checks |
| Developer tooling | study commands only | pack/inspect/doctor + generated DTS/examples |

---

# 8. Proposed architecture

## 8.1 Four planes

The design has four planes with separate responsibilities.

### Authoring and packaging plane

- trusted study and operator source files;
- `require("rag")` study DSL;
- `require("rag.operator")` operator SDK;
- source dependency discovery;
- package validation and canonicalization;
- package artifact staging;
- TypeScript and developer diagnostics.

### Canonical execution plane

- v3 pipeline and execution contracts;
- package bindings by digest and artifact role;
- operator declarations;
- implementation references;
- canonical config and semantic node IDs;
- researchctl execution identity.

### Runtime plane

- worker package verification;
- dynamic definition catalog;
- generic JavaScript implementation adapter;
- value codecs and output materializers;
- constrained Goja realm;
- host capabilities and policy;
- cancellation and limits.

### Evidence plane

- generation/provider cache identities;
- prepared corpus identity and serialization;
- query checkpoints;
- operator and capability traces;
- metrics, events, and artifacts;
- researchctl attempt custody and reconstruction.

## 8.2 Parallel v3 contract

Do not silently broaden `rag-pipeline/v2`. The current schema says an operator ref is kind/version and definitions are built in. Runtime packages change that meaning substantially.

Introduce parallel versions:

```text
rag-pipeline-ir/v3
rag-study/v3
rag-pipeline-execution/v3
rag-pipeline/v3
rag-query-trace/v3
rag-worker/v3
```

The worker may advertise both v2 and v3 during migration, but implementation should not create a compatibility adapter that strips v3 identity back into v2. New JavaScript-operator studies compile directly to v3.

## 8.3 High-level flow

```mermaid
sequenceDiagram
    participant Author
    participant Eval as rag-eval compiler
    participant Lab as researchctl
    participant Worker as rag-worker
    participant JS as Goja realm
    participant Host as Go capabilities

    Author->>Eval: study.js + operator source
    Eval->>Eval: discover, validate, package, hash
    Eval->>Lab: specification + package ArtifactRef
    Lab->>Lab: stage and verify package bytes
    Lab->>Worker: canonical execution + resolved package path
    Worker->>Worker: verify package/declarations/policy
    Worker->>Worker: build dynamic compiler/runtime catalogs
    Worker->>JS: fresh realm + typed inputs/config/ctx
    JS->>Host: declared capability call
    Host->>Host: provider limits/cache/schema/usage
    Host-->>JS: JSON-compatible result
    JS-->>Worker: typed output drafts
    Worker->>Worker: validate/materialize/provenance
    Worker-->>Lab: frames and terminal result
```

---

# 9. Operator package contract

## 9.1 Package as canonical JSON envelope

For v1, prefer one canonical JSON artifact over a zip/tar archive. It avoids archive traversal, mode, timestamp, and extraction ambiguity. Source files are UTF-8 strings, JSON schemas are embedded JSON values, and arrays are sorted by canonical path.

Proposed media type and schema:

```text
application/vnd.go-go-golems.rag-js-operator-package+json
rag-js-operator-package/v1
```

Conceptual Go model:

```go
type OperatorPackage struct {
    SchemaVersion string                `json:"schemaVersion"`
    Name          string                `json:"name"`
    Version       string                `json:"version"`
    HostABI       string                `json:"hostAbi"`
    Files         []OperatorSourceFile  `json:"files"`
    Schemas       []EmbeddedSchema      `json:"schemas,omitempty"`
    Operators     []OperatorDeclaration `json:"operators"`
    Build         PackageBuildMetadata  `json:"build"`
}

type OperatorSourceFile struct {
    Path      string `json:"path"`
    MediaType string `json:"mediaType"`
    Digest    string `json:"digest"`
    Source    string `json:"source"`
}
```

The authoritative package identity is the SHA-256 digest of the final canonical artifact bytes recorded in the researchctl `ArtifactRef`. Per-file digests support inspection and diagnostics.

## 9.2 Path rules

The packer must reject:

- absolute paths;
- `..` path segments;
- backslash ambiguity after normalization;
- empty or duplicate canonical paths;
- symlinks in the source closure;
- files outside the declared package root;
- unsupported extensions;
- invalid UTF-8 JavaScript;
- package size, file count, or per-file size above policy.

Canonical paths always use `/` and are relative to the package root.

## 9.3 Module rules

Package v1 uses CommonJS because the existing Goja stack already supports it.

Allowed:

- literal relative requires such as `require("./batching")`;
- JSON files packaged as source data;
- one host module: `require("rag.operator")`.

Rejected:

- dynamic `require(expr)`;
- absolute require paths;
- bare package names other than `rag.operator`;
- `node_modules` traversal;
- `fs`, `os`, `process`, `exec`, `http`, `https`, `net`, `db`, or other host modules;
- runtime source loading outside the package envelope.

The packer should parse JavaScript/TypeScript with tree-sitter or the Goja parser, recursively discover literal local imports, and compare the discovered graph with modules actually loaded during declaration evaluation. A manual `registerSource()` may be available for generated sources, but it must not be the primary completeness mechanism.

## 9.4 Build metadata

Build metadata is evidence, not identity-driving ambient data. It may include:

```json
{
  "packer": "rag-eval/operator-pack/v1",
  "sourceFormat": "commonjs",
  "ecmaVersion": "goja-supported",
  "typescriptTranspiler": null
}
```

Do not include timestamps, absolute source paths, usernames, working directories, or hostnames in canonical package bytes. Those values make identical source produce different identities.

## 9.5 TypeScript support

Do not add TypeScript transpilation in phase 1. When added later, package the emitted JavaScript, source map, original TypeScript, exact transpiler identity, exact options, and lockfile digest. The worker executes only emitted JavaScript. The package digest covers all artifacts.

---

# 10. Operator declaration contract

## 10.1 Declaration shape

```go
type OperatorDeclaration struct {
    SchemaVersion string              `json:"schemaVersion"`
    Ref           LogicalOperatorRef  `json:"ref"`
    Entry         string              `json:"entry"`
    Export        string              `json:"export"`
    Inputs        []PortDeclaration   `json:"inputs"`
    Outputs       []PortDeclaration   `json:"outputs"`
    ConfigSchema  SchemaRef           `json:"configSchema"`
    Capabilities  []CapabilityRequest `json:"capabilities,omitempty"`
    Determinism   DeterminismPolicy   `json:"determinism"`
    Limits        OperatorLimits      `json:"limits"`
    Observations  ObservationPolicy   `json:"observations"`
}
```

Arrays are canonicalized by stable keys. Duplicate ports, capabilities, or resource-binding names are invalid.

## 10.2 Logical identity versus implementation identity

Keep two identities distinct:

- **Logical ref:** human meaning, for example `experiment.combined-summary-questions/v1`.
- **Implementation ref:** package digest + declaration digest + entry/export + host ABI.

Proposed node reference:

```go
type OperatorRefV3 struct {
    Kind           string            `json:"kind"`
    Version        string            `json:"version"`
    Implementation ImplementationRef `json:"implementation"`
}

type ImplementationRef struct {
    Kind              string `json:"kind"` // native | javascript
    PackageRole       string `json:"packageRole,omitempty"`
    PackageDigest     string `json:"packageDigest,omitempty"`
    DeclarationDigest string `json:"declarationDigest"`
    HostABI           string `json:"hostAbi"`
    Entry             string `json:"entry,omitempty"`
    Export            string `json:"export,omitempty"`
}
```

The complete `OperatorRefV3` participates in node identity. Registry lookup may use the logical ref plus implementation digest; it must not key only on `kind/version` when multiple implementations can exist.

## 10.3 Ports

Phase 1 supports current built-in value kinds only:

```text
rag.corpus/v1
rag.units/v1
rag.chunks/v1
rag.representations/v1
rag.embeddings/v1
rag.query/v1
rag.ranked-records/v1
rag.ranked-parents/v1
rag.evidence/v1
rag.answer/v1
rag.evaluation/v1
```

Indexes remain native-only initially because live index handles are not JSON-compatible.

A port declaration contains:

```go
type PortDeclaration struct {
    Name     string      `json:"name"`
    Type     PortTypeRef `json:"type"`
    Required bool        `json:"required"`
}

type PortTypeRef struct {
    Name          string `json:"name"`
    SchemaVersion string `json:"schemaVersion"`
    SchemaDigest  string `json:"schemaDigest"`
    CodecABI      string `json:"codecAbi"`
}
```

Later, add schema-backed custom JSON values for JavaScript-to-JavaScript pipelines. Do not allow custom prepared values until the prepared store can serialize and validate them.

## 10.4 Config schema

Every declaration references an embedded JSON Schema. Requirements:

- object root;
- `additionalProperties: false` unless a reviewed use case requires openness;
- canonical defaults;
- finite numeric limits;
- bounded strings and arrays where practical;
- no external network schema references;
- all `$ref` targets resolve inside the package or builtin schema registry.

The compiler applies defaults, validates, and canonicalizes config before calculating node identity. The worker repeats validation against the package bytes it received.

## 10.5 Capability requests

A capability declaration binds authority before execution. Example:

```json
{
  "kind": "rag.generate.structured-batch/v1",
  "name": "prepare",
  "model": {"fromConfig": "model"},
  "prompt": {"fromConfig": "prompt"},
  "outputSchema": {"fromConfig": "outputSchema"},
  "maxBatchItems": 64,
  "maxInFlight": {"fromConfig": "maxInFlight", "maximum": 4}
}
```

The worker resolves these config references, verifies manifests and schemas, applies host policy, intersects the requested concurrency with provider concurrency, and creates `ctx.capabilities.prepare` only if all checks pass.

The operator cannot call `ctx.providers.generate({provider: arbitraryString})`. It calls a pre-bound method whose provider resources are already part of identity.

## 10.6 Determinism policy

```go
type DeterminismPolicy struct {
    Class            string `json:"class"`
    SeedRequired     bool   `json:"seedRequired,omitempty"`
    StableInputOrder bool   `json:"stableInputOrder"`
    AllowsClock      bool   `json:"allowsClock"`
    AllowsRandom     bool   `json:"allowsRandom"`
}
```

Classes:

- `pure/v1` — no provider, clock, random, or external state; output must replay byte-for-byte.
- `seeded/v1` — deterministic host RNG from canonical seed; output must replay for same seed.
- `provider-replayable/v1` — live output may vary, but all provider identities and responses are attributable and cache/replay safe.

## 10.7 Limits

At minimum:

```go
type OperatorLimits struct {
    TimeoutMilliseconds int64 `json:"timeoutMilliseconds"`
    MaxInputBytes       int64 `json:"maxInputBytes"`
    MaxOutputBytes      int64 `json:"maxOutputBytes"`
    MaxValueDepth       int   `json:"maxValueDepth"`
    MaxArrayItems       int   `json:"maxArrayItems"`
    MaxArtifactBytes    int64 `json:"maxArtifactBytes"`
}
```

Host policy can lower requested limits but never raise them silently.

---

# 11. JavaScript authoring API

## 11.1 Operator source

Proposed operator module:

```javascript
const { defineOperator, t, schema, capability } = require("rag.operator");

module.exports = defineOperator({
  id: "experiment.combined-summary-questions",
  version: "v1",
  inputs: {
    chunks: t.chunks(),
  },
  outputs: {
    representations: t.representations(),
  },
  config: schema.object({
    model: schema.string(),
    prompt: schema.string(),
    outputSchema: schema.string(),
    batchSize: schema.integer({ minimum: 1, maximum: 64 }),
    questionsPerChunk: schema.integer({ minimum: 1, maximum: 16 }),
    maxBatchRunes: schema.integer({ minimum: 1, maximum: 100000 }),
    maxInFlight: schema.integer({ minimum: 1, maximum: 4, default: 1 }),
  }),
  capabilities: {
    prepare: capability.generateStructuredBatch({
      model: capability.fromConfig("model"),
      prompt: capability.fromConfig("prompt"),
      outputSchema: capability.fromConfig("outputSchema"),
      maxInFlight: capability.fromConfig("maxInFlight"),
    }),
  },
  determinism: "provider-replayable/v1",
  limits: {
    timeoutMilliseconds: 120000,
    maxInputBytes: 16_000_000,
    maxOutputBytes: 16_000_000,
  },
}, function run(ctx, inputs, config) {
  const chunks = [...inputs.chunks].sort((a, b) =>
    a.record.id.localeCompare(b.record.id));

  const batches = makeBatches(chunks, config);
  const requests = batches.map(batch => ({
    parentId: ctx.digest(batch.map(c => c.record.textDigest)),
    input: { items: batch.map(c => ({
      chunkId: c.record.id,
      text: c.text,
    })) },
  }));

  const responses = ctx.capabilities.prepare.generateBatch(requests);
  const drafts = [];

  for (let i = 0; i < batches.length; i++) {
    const byId = indexAndValidate(responses[i].items, batches[i], config);
    for (const chunk of batches[i]) {
      const item = byId.get(chunk.record.id);
      drafts.push(ctx.values.representation({
        kind: "summary",
        name: "summary",
        parentChunkId: chunk.record.id,
        text: item.summary,
        evidenceRole: "derived",
      }));
      item.questions.forEach((text, ordinal) => {
        drafts.push(ctx.values.representation({
          kind: "question",
          name: "question",
          parentChunkId: chunk.record.id,
          ordinal,
          text,
          evidenceRole: "derived",
        }));
      });
    }
    ctx.observe.progress({
      phase: "combined-preparation",
      completed: i + 1,
      total: batches.length,
    });
  }

  return { representations: drafts };
});
```

The JavaScript chooses the experiment. The host generates canonical representation IDs, content digests, citations, derivations, manifest, artifact, usage, and cache metadata.

## 11.2 Study-side reference

Preferred single-command UX:

```javascript
const rag = require("rag");

const combined = rag.operators.module(
  "./operators/combined-summary-questions.js",
  "experiment.combined-summary-questions",
);

const pipeline = rag.pipeline("combined", p => p
  .corpus(rag.inputs.corpus("corpus"))
  .units(rag.units.identity())
  .chunks(rag.chunks.recursive({ maxRunes: 1200 }))
  .representations(rag.representations.compose(
    rag.representations.raw("raw"),
    combined.configure({
      model: "generator-primary",
      prompt: "ttc-combined-preparation-v1",
      outputSchema: "rag-combined-preparation/v1",
      batchSize: 2,
      questionsPerChunk: 4,
      maxBatchRunes: 6000,
      maxInFlight: 2,
    }),
  ))
  .embedding(/* native operator remains available */)
  .index(/* native operator remains available */)
);
```

`rag.operators.module()` is a compile-time host capability. It resolves relative to the study file, invokes the packer/collector, validates the declaration, and returns a typed descriptor handle. It does not execute the operator's `run` function.

## 11.3 Loader API change

`LoadStudy(path)` currently returns only `ragcontract.Study`. Change it to return a richer compile result:

```go
type LoadedStudy struct {
    Study            ragcontract.StudyV3
    OperatorPackages []CollectedOperatorPackage
    SourceManifest   StudySourceManifest
}

func LoadStudy(ctx context.Context, path string, opts LoadOptions) (LoadedStudy, error)
```

The `rag` module loader receives an `OperatorCollector` service. The collector:

1. resolves module path relative to the study entry;
2. discovers and packs source closure;
3. validates declarations;
4. computes artifact bytes/digest;
5. returns declaration-backed descriptor metadata;
6. records package bytes for later staging.

This avoids a manual pack step during normal iteration while still producing immutable compiled specifications. A standalone `rag-eval operator pack` command remains useful for inspection and CI.

---

# 12. Value codec and materialization design

## 12.1 Boundary rule

No mutable Go domain object crosses directly into JavaScript. The codec performs:

```text
Go engine value
  -> canonical JSON-compatible DTO
  -> size/depth validation
  -> Goja value
  -> deep freeze (inputs/config)
```

On return:

```text
Goja value
  -> plain export
  -> reject functions/symbols/cycles/non-finite numbers
  -> size/depth validation
  -> port schema validation
  -> semantic materializer
  -> canonical Go engine value + manifest/artifact/provenance
```

## 12.2 Codec interface

```go
type ValueCodec interface {
    Type() PortTypeRef
    EncodeForJavaScript(ctx context.Context, value any) (any, ValueDigest, error)
    DecodeFromJavaScript(ctx context.Context, value any, materialize MaterializationContext) (DecodedValue, error)
    SerializePrepared(value any) (json.RawMessage, error)
    DeserializePrepared(raw json.RawMessage) (any, error)
}
```

`SerializePrepared` may return `ErrNotPreparedSerializable`. Phase 1 registers only codecs that can round-trip safely.

## 12.3 Input DTOs

Input DTOs should preserve the current JSON field names and immutable evidence data. For chunks, expose:

- record identity;
- parent unit;
- text and text digest;
- ranges and citation;
- manifest digest.

Do not expose internal index handles, resolver interfaces, cache instances, or provider clients.

## 12.4 Semantic output drafts

The safest outputs are not full internal records. Define Go-owned draft schemas.

Example representation draft:

```go
type RepresentationDraft struct {
    Name          string `json:"name"`
    Kind          string `json:"kind"`
    ParentChunkID string `json:"parentChunkId"`
    Ordinal       int    `json:"ordinal,omitempty"`
    Text          string `json:"text"`
    EvidenceRole  string `json:"evidenceRole"`
}
```

The materializer resolves the parent chunk and derives:

- stable representation ID;
- content digest;
- parent unit ID;
- citation;
- source record IDs;
- derivation with implementation and invocation identity;
- set ordering;
- representation-set manifest;
- artifact metadata.

A script cannot claim a different source citation or output digest.

## 12.5 Ordering

Canonical output ordering belongs to the materializer. Each port codec declares its ordering rule. Examples:

- chunks: record ID;
- representations: parent chunk ID, kind, name, ordinal, content digest;
- ranked records: rank then stable identity;
- metrics: name/scope;
- custom schema-backed arrays: explicit key declaration.

An operator returning a map must not inherit nondeterministic Go map order.

## 12.6 Custom JSON value types later

A later package schema may declare:

```json
{
  "name": "experiment.candidates/v1",
  "schemaDigest": "sha256:...",
  "preparedSerializable": true,
  "ordering": {"arrayKey": ["candidateId"]}
}
```

This enables JavaScript-to-JavaScript experimental stages without Go structs. Native operators cannot consume the type until a native codec/adapter is added. Keep this out of the first vertical slice.

---

# 13. Goja runtime design

## 13.1 Fresh realm per invocation

Use one fresh Goja runtime for each node invocation. A static node is invoked once during preparation; a query-dependent node is invoked once per query.

Benefits:

- module globals cannot leak across queries;
- failed operators cannot poison a reused realm;
- deterministic replay is easier to reason about;
- cancellation can dispose the entire realm;
- capability objects are invocation-specific;
- memory becomes reclaimable after invocation.

Compiled `goja.Program` values may be cached by package digest to reduce parse cost, but module instances and JavaScript objects must not be shared between realms.

## 13.2 Runtime factory restrictions

The current go-go-goja factory auto-selects default modules unless disabled (`go-go-goja/pkg/engine/factory.go:137-151`) and installs data-only modules when enabled (`factory.go:247-251`). Build the operator runtime with:

```go
engine.NewRuntimeFactoryBuilder(
    engine.WithImplicitDefaultRegistryModules(false),
    engine.WithDataOnlyDefaultRegistryModules(false),
)
```

Register only:

- a virtual package source loader;
- `rag.operator` host/runtime module;
- invocation-specific initializers.

The factory still installs console, buffer, URL, performance globals, and console timers unconditionally (`factory.go:260-270`). For a reproducible operator runtime, either add engine options that disable these globals or replace/freeze them in an initializer:

- console: bounded, attributed, redacted logging or disabled;
- performance clock: deterministic/disabled;
- timers: disabled in synchronous ABI v1;
- `Date.now`: disabled or virtualized;
- `Math.random`: disabled for pure operators; seeded for seeded operators.

`process.env` is opt-in in go-go-goja (`module_specs.go:176-212`) and must never be registered.

## 13.3 Virtual source loader

Construct `require.Registry` with:

- `WithLoader`: reads only from the verified in-memory package file map;
- `WithPathResolver`: canonical POSIX-like resolver that rejects escape from package root;
- no global folders;
- one registry-specific native module named `rag.operator`.

Never fall back to `DefaultSourceLoader`, which reads the host filesystem.

## 13.4 Invocation ABI

Runtime ABI v1 is synchronous:

```typescript
export type OperatorRun = (
  ctx: OperatorContext,
  inputs: Readonly<Record<string, unknown>>,
  config: Readonly<Record<string, unknown>>,
) => Record<string, unknown>;
```

Inputs and config are deep-frozen before invocation. The returned object must contain exactly the declared output ports. Unknown, missing, undefined, function-valued, cyclic, or oversized output is rejected.

Do not support returned Promises in phase 1. Provider-backed phase 3 can remain synchronous by exposing a Go-owned batch call that runs concurrent provider work internally.

## 13.5 Context object

```typescript
interface OperatorContext {
  readonly invocation: {
    nodeId: string;
    operator: string;
    implementationDigest: string;
    invocationDigest: string;
    queryId?: string;
    seed?: number;
  };
  readonly values: ValueBuilders;
  readonly capabilities: Record<string, unknown>;
  readonly observe: ObservationAPI;
  digest(value: JSONValue): string;
  checkCanceled(): void;
}
```

The object has no generic host lookup and no mutable Go pointers.

## 13.6 Cancellation and interruption

This is a critical implementation risk.

`runtimeowner.Call` returns when its context is canceled, but the scheduled JavaScript call may still be running (`go-go-goja/pkg/runtimeowner/runner.go:90-133`). `Runtime.Close` later waits for owner idleness and calls `vm.Interrupt` if needed (`go-go-goja/pkg/engine/runtime.go:86-138`). That shutdown behavior is useful but insufficient as the primary operator invocation contract.

Add an interrupt-aware primitive to go-go-goja, conceptually:

```go
func (r *Runtime) CallInterruptible(
    ctx context.Context,
    op string,
    fn func(context.Context, *goja.Runtime) (any, error),
) (any, error)
```

Required behavior:

1. schedule the call on the runtime owner;
2. keep the invocation's context visible to host functions;
3. start a watcher that calls `vm.Interrupt(canonicalCancellationError)` when `ctx.Done()` closes;
4. wait until the JavaScript call actually unwinds, not merely until the caller context closes;
5. clear the interrupt only after the VM is idle and on the correct lifecycle path;
6. convert interruption into `RAG_JS_CANCELED` or `RAG_JS_TIMEOUT`;
7. discard the realm after interruption.

Goja documents `Runtime.Interrupt` as the mechanism for stopping running JavaScript. Validate its thread-safety and exact exception semantics in a focused prototype before integrating providers.

Host calls must propagate the same context. A blocking provider call returns on cancellation; a busy JavaScript loop is interrupted.

## 13.7 Resource limits

Goja does not provide a simple robust per-realm heap quota. Use layered controls:

- package file count/size limits;
- decoded input byte/depth/item limits;
- output byte/depth/item limits before materialization;
- artifact and observation caps;
- invocation deadline;
- cancellation interrupt;
- fresh realm disposal;
- researchctl attempt timeout that kills the worker process;
- optional future child-process isolation for hostile code.

Do not claim memory hard-limiting until measured and enforced at a process or runtime level.

---

# 14. Capability design

## 14.1 Capability principles

- Absent capabilities do not exist on `ctx`.
- Capabilities are pre-bound to canonical resources.
- JavaScript never sees credentials, endpoints, provider clients, locks, caches, or raw environment variables.
- Go owns concurrency and cancellation.
- Every capability call has a canonical call identity.
- Every call records usage, cost, cache outcome, timing, and redacted failure.
- Capability output is validated before returning to JavaScript.
- Host policy can deny or reduce authority before the realm starts.

## 14.2 Capability tiers

### Tier 0 — pure runtime

- `ctx.digest`;
- typed output builders;
- cancellation check;
- bounded observation logging.

### Tier 1 — observations and artifacts

- progress;
- namespaced events;
- operator-local metrics;
- bounded JSON/text artifacts.

### Tier 2 — structured generation

- pre-bound model/prompt/output schema;
- single and batch requests;
- Go-owned bounded concurrency;
- provider cache and usage accounting.

### Tier 3 — embeddings and reranking

Add only after typed request/result contracts and identity rules are complete.

### Prohibited generic authority

- raw HTTP;
- raw filesystem;
- shell/process execution;
- environment access;
- arbitrary SQL/database;
- provider configuration;
- generic secret store;
- arbitrary cache keys outside a namespaced API.

## 14.3 Structured generation API

```typescript
interface StructuredGenerationCapability<TInput, TOutput> {
  generate(request: {
    parentId: string;
    input: TInput;
    idempotencyKey?: string;
  }): TOutput;

  generateBatch(requests: ReadonlyArray<{
    parentId: string;
    input: TInput;
    idempotencyKey?: string;
  }>): ReadonlyArray<TOutput>;
}
```

Model, prompt, schema, provider profile, and maximum concurrency are not arguments because they are pre-bound by the declaration and node config.

Go implementation pseudocode:

```text
function generateBatch(ctx, binding, requests):
    validate request count and byte limits
    effectiveLimit = min(binding.requestedLimit, provider.limit, hostPolicy.limit)
    for each request in canonical index order:
        callIdentity = digest(
            hostABI,
            implementationDigest,
            invocationDigest,
            capabilityBindingDigest,
            request.parentId,
            canonical request.input,
            modelManifestDigest,
            promptManifestDigest,
            outputSchemaDigest,
            effectiveSettingsFingerprint
        )
        if valid cache envelope exists:
            use cached result
        else:
            execute provider through bounded Go worker pool
            validate structured output in Go
            atomically cache successful envelope
        accumulate usage/cost/timing/cache outcome
    return results in request order
```

JavaScript chooses batching; Go owns parallel execution.

## 14.4 Cache API

Do not expose generic cache in the first provider phase. Automatically cache capability calls where current native semantics already do so.

If a later experiment needs custom memoization, expose a typed namespaced cache:

```typescript
ctx.cache.memoize("local-name", input, outputSchema, compute)
```

The host prefixes identity with implementation, invocation config, ABI, and declared schema. JavaScript cannot choose a global cache key that collides with another operator.

## 14.5 Observation API

```typescript
interface ObservationAPI {
  progress(value: {
    phase: string;
    completed: number;
    total: number;
    message?: string;
  }): void;

  event(name: string, payload: JSONValue): void;

  metric(name: string, value: number | JSONValue, options?: {
    unit?: string;
    scope?: string;
  }): void;

  artifact(name: string, value: string | JSONValue, options: {
    kind: string;
    schemaVersion?: string;
    mediaType: "application/json" | "text/plain" | "text/csv";
  }): void;
}
```

Rules:

- namespace events and metrics under operator logical ID;
- throttle progress;
- validate finite numbers;
- limit name length and allowed characters;
- validate artifact leaf names before the process runner sees them;
- limit payload sizes well below the runner's 32 MiB frame maximum;
- scan/redact secret canaries again at the worker boundary;
- attach node, implementation, invocation, and query identity automatically.

---

# 15. Identity, reproducibility, and provenance

## 15.1 Identity layers

### Package artifact digest

Digest of canonical package bytes staged by researchctl.

### Declaration digest

Digest of canonical `OperatorDeclaration`.

### Implementation digest

```text
digest(
  package artifact digest,
  declaration digest,
  entry path,
  export name,
  host ABI,
  value codec ABI set
)
```

### Node identity

Current node identity inputs plus complete implementation ref:

```text
digest(
  logical operator ref,
  implementation ref,
  canonical input bindings,
  canonical config with defaults,
  order
)
```

### Invocation identity

```text
digest(
  node identity,
  canonical input value digests,
  query identity if dynamic,
  seed policy and effective seed,
  effective capability binding digests,
  host policy version
)
```

### Capability call identity

Invocation identity plus canonical capability request and effective provider resources.

## 15.2 Reproducibility semantics

Do not equate reproducibility with identical live LLM responses.

### Pure deterministic

Same package, ABI, config, inputs, and seed policy must produce byte-identical canonical output. A replay mismatch is a defect.

### Seeded deterministic

Same effective seed and all other identity inputs must produce byte-identical output.

### Provider-backed attributable

The run is reproducible in the scientific sense that exact source, config, input, provider settings, prompt, schema, request, response digest, usage, and cache/replay outcome are known. A live retry may produce different content. A cached replay should return the recorded result.

## 15.3 Provenance extensions

Extend operator traces with:

```go
type OperatorImplementationTrace struct {
    LogicalRef        LogicalOperatorRef `json:"logicalRef"`
    Implementation    ImplementationRef  `json:"implementation"`
    InvocationDigest  string             `json:"invocationDigest"`
    CapabilityCalls   []CapabilityTrace  `json:"capabilityCalls,omitempty"`
    InputDigests      map[string]string  `json:"inputDigests"`
    OutputDigests     map[string]string  `json:"outputDigests"`
    Runtime           RuntimeTrace       `json:"runtime"`
}
```

Extend `DerivationRef` and manifest `Production` with implementation and invocation identity. Every materialized representation should identify the JavaScript implementation that produced its draft, not only the logical operator name.

## 15.4 Researchctl custody

Each used package becomes a canonical input:

```json
{
  "role": "rag-operator-package.combined-summary-questions",
  "kind": "rag-js-operator-package",
  "digest": "sha256:...",
  "sizeBytes": 12345,
  "schemaVersion": "rag-js-operator-package/v1",
  "uri": "inputs/rag-operator-package.../....json",
  "mediaType": "application/vnd.go-go-golems.rag-js-operator-package+json"
}
```

Because `ExecutionIdentity.Inputs` contributes to specification identity, source changes produce a new specification ID even before node execution.

Export reconstruction must verify and restage package artifacts exactly as it does corpus/evaluation inputs.

---

# 16. Compiler and registry design

## 16.1 Dynamic definition catalog

Replace “builtin registry only” with layered catalog construction:

```go
catalog := ragcompiler.NewCatalog()
catalog.AddBuiltins(ragcompiler.BuiltinDefinitionsV3())
for _, pkg := range verifiedPackages {
    for _, decl := range pkg.Operators {
        catalog.AddJavaScriptDeclaration(pkg.Ref(), decl)
    }
}
```

Collision rules:

- duplicate complete implementation ref: deduplicate only if declarations are byte-identical;
- same logical ref with different implementations: allowed only when nodes carry complete implementation refs;
- same logical ref + same declared version + ambiguous unqualified lookup: compile error;
- package declaration inconsistent with source export: package error.

## 16.2 Schema-driven config normalization

Generalize config normalization:

```go
func NormalizeConfig(raw json.RawMessage, def OperatorDefinition) (json.RawMessage, error) {
    canonicalObject := canonicalizeObject(raw)
    withDefaults := def.ConfigSchema.ApplyDefaults(canonicalObject)
    if err := def.ConfigSchema.Validate(withDefaults); err != nil { ... }
    return CanonicalJSON(withDefaults)
}
```

Builtin definitions can initially retain current field validators. New declarations use JSON Schema. A later cleanup can migrate native config contracts to the same schema representation.

## 16.3 Definition and implementation parity

Before execution, verify:

- every node resolves one definition;
- every node resolves one implementation;
- definition logical ref equals implementation logical ref;
- definition declaration digest matches package;
- all port codecs are supported by the worker;
- config schema validates canonical config;
- capabilities satisfy worker and host policy;
- package artifact digest matches execution reference.

## 16.4 Static node inference

Keep current dependency-based static inference. A JavaScript operator is static when none of its transitive inputs depend on the query. Do not let a declaration falsely claim “static” while reading query context.

For static invocations, omit `ctx.invocation.queryId`, and do not expose current query capability. Capability availability should be derived from ports and declaration, not ambient engine state.

---

# 17. Prepared state, checkpoints, caches, and observations

## 17.1 Prepared corpus

The pipeline digest must include complete implementation refs, so source changes invalidate prepared state. Also record package and ABI digests in prepared bundle metadata for auditability.

Only values with registered prepared serializers may be retained. Phase 1 built-in value codecs can reuse current units/chunks/representations/embeddings serialization. Reject a static operator output whose codec says `preparedSerializable: false`; do not silently omit it and later produce missing inputs.

## 17.2 Query checkpoints

The v3 execution digest includes package inputs and implementation refs. Add a `RuntimeABIFingerprint` to checkpoint identity to make invalidation obvious. A checkpoint produced by one host ABI must never resume under another ABI even if package source is unchanged.

Checkpoint writes occur only after:

- JavaScript returns successfully;
- outputs pass codec/schema validation;
- materialization completes;
- observer emissions required by the engine succeed.

Cancellation, interruption, malformed output, or capability failure must leave no committed checkpoint.

## 17.3 Capability cache

Cache envelopes include:

- package and declaration digests;
- host ABI and codec ABI;
- node and invocation identity;
- capability binding digest;
- request digest;
- provider/model/prompt/schema/settings fingerprints;
- response value and digest;
- usage/cost;
- cache schema version.

Write atomically only after provider output validation.

## 17.4 Traces

The engine currently appends a basic `OperatorTrace` after execution. For v3, append runtime metadata even on failure:

- realm creation duration;
- package load duration;
- JavaScript execution duration;
- materialization duration;
- interruption/timeout status;
- input/output byte counts;
- capability call summary;
- implementation and invocation digests.

Do not include full source or secrets in every query trace. Source is already a package artifact input.

---

# 18. Worker integration

## 18.1 Input loading

Extend the worker input loop to recognize package schema/version and load bytes through a dedicated verifier. The worker must execute package bytes from `resolved.Path`, never source repository paths embedded in package metadata.

Worker sequence:

```text
decode stdio request
  -> load providers and host policy
  -> emit hello
  -> decode v3 execution
  -> load corpus/evaluation/package artifacts
  -> verify input digests already checked by researchctl, then verify package internals
  -> build package/declaration catalog
  -> validate execution against dynamic catalog
  -> preflight capabilities/resources
  -> construct JS runtime manager + codec catalog
  -> prepare/open prepared state
  -> execute engine
  -> close prepared values and runtime resources
  -> emit complete
```

## 18.2 Worker policy flags

Proposed flags:

```text
--javascript-operators=disabled|artifact-only
--javascript-policy=/path/to/rag-js-policy.yaml
```

Default `disabled` for production-oriented profiles until the feature is mature. Experiment runs explicitly select `artifact-only`.

Policy example:

```yaml
schemaVersion: rag-javascript-host-policy/v1
allowedHostAbis: [rag-js-host/v1]
allowedPackageSchemas: [rag-js-operator-package/v1]
allowedCapabilities:
  - rag.observe/v1
  - rag.generate.structured-batch/v1
limits:
  maxPackageBytes: 1048576
  maxFiles: 64
  maxInvocationMilliseconds: 120000
  maxInputBytes: 16777216
  maxOutputBytes: 16777216
  maxArtifactBytes: 1048576
  maxProviderInFlight: 4
```

Secrets and endpoints remain in provider host config, never JavaScript policy.

## 18.3 Capability descriptor

Extend `rag-worker --capabilities`:

```json
{
  "schemaVersion": "rag-provider-capabilities/v2",
  "profileId": "real-candidate",
  "capabilities": ["generator", "embedder", "reranker", "persistent-cache"],
  "javascript": {
    "enabled": true,
    "hostAbis": ["rag-js-host/v1"],
    "packageSchemas": ["rag-js-operator-package/v1"],
    "valueCodecs": ["rag.chunks/v1", "rag.representations/v1"],
    "capabilities": ["rag.observe/v1", "rag.generate.structured-batch/v1"],
    "policyFingerprint": "sha256:..."
  }
}
```

`researchctladapter.CheckWorker` must compare required package ABIs/capabilities before allocating a run.

## 18.4 Failure frames

Suggested error codes:

```text
RAG_JS_PACKAGE_MISSING
RAG_JS_PACKAGE_DIGEST
RAG_JS_PACKAGE_SCHEMA
RAG_JS_DECLARATION
RAG_JS_IMPORT_DENIED
RAG_JS_CAPABILITY_DENIED
RAG_JS_CONFIG
RAG_JS_INPUT_CODEC
RAG_JS_RUNTIME_CREATE
RAG_JS_MODULE_LOAD
RAG_JS_EXPORT_MISSING
RAG_JS_TIMEOUT
RAG_JS_CANCELED
RAG_JS_EXCEPTION
RAG_JS_OUTPUT_SHAPE
RAG_JS_OUTPUT_CODEC
RAG_JS_OUTPUT_LIMIT
RAG_JS_MATERIALIZE
RAG_JS_OBSERVATION_LIMIT
```

Errors include node/logical operator/implementation digest and a redacted source location. Do not include provider response bodies, credentials, environment values, or unrestricted Go panic stacks.

---

# 19. Researchctl adapter and CLI UX

## 19.1 Staging package inputs

`researchctladapter.manifestIdentity` currently supports only corpus and evaluation roles. Generalize staging into typed artifact handlers:

```go
type InputKindHandler interface {
    Match(InputReference) bool
    ValidateAndIdentify(data []byte) (schemaVersion, semanticDigest string, err error)
    DefaultMediaType() string
}
```

Register handlers for corpus, evaluation, and operator packages. A package's semantic identity can be its canonical artifact digest; there is no separate RAG manifest digest requirement in v1.

## 19.2 Cell-specific package sets

A multi-variant study may use different operator packages. `WrapExecution` should include only packages referenced by that cell. This avoids identity depending on unused source.

Pseudocode:

```text
for each expanded cell:
    refs = collect implementation.packageRole from cell.pipeline.nodes
    cellInputs = corpus + evaluation + packages[refs]
    specification = WrapExecution(cell.execution, cellInputs)
```

## 19.3 Commands

### Inspect and package

```bash
rag-eval operator doctor operators/combined-summary-questions.js
rag-eval operator pack operators/combined-summary-questions.js \
  --out .rag/operators/combined-summary-questions.ragop.json
rag-eval operator inspect .rag/operators/combined-summary-questions.ragop.json \
  --output yaml
```

### Study workflow

Normal workflow remains one command; package collection is automatic:

```bash
rag-eval study validate study.js --inputs inputs.json
rag-eval study explain study.js --inputs inputs.json
rag-eval study compile study.js --inputs inputs.json --spec-output-dir compiled-specs
rag-eval study run study.js --inputs inputs.json \
  --worker-arg=--javascript-operators=artifact-only \
  --worker-arg=--javascript-policy=/secure/rag-js-policy.yaml \
  --project project.yaml --experiment-id EXP-RAG
```

### Explain output

Add:

- package digest and role;
- source file list/digests;
- operator declarations;
- ports and config schema digest;
- determinism class;
- requested/effective capabilities;
- expected static/query invocation count;
- host ABI and policy requirements.

## 19.4 Preview

Preview must use the same packer, adapter, worker, policy, and researchctl path as study run. Do not add an in-process “fast preview” that bypasses package custody or capability preflight.

---

# 20. Implementation plan for a new intern

## Phase 0 — Contract spike and fixture package

### Objective

Freeze package/declaration/identity/codec contracts before integrating Goja execution.

### Files

Create in `rag-evaluation-system`:

```text
pkg/ragoperatorjs/package.go
pkg/ragoperatorjs/declaration.go
pkg/ragoperatorjs/identity.go
pkg/ragoperatorjs/validate.go
pkg/ragoperatorjs/testdata/pure-map/
pkg/ragcontract/operator_v3.go
```

### Work

1. Define Go models with strict JSON decoding.
2. Implement canonical validation and digests.
3. Create a hand-authored pure fixture package.
4. Add package round-trip and malformed fixture tests.
5. Write JSON Schemas for package and declaration if the project uses schema artifacts for contracts.

### Acceptance

- identical package data produces identical canonical bytes and digest;
- source/comment/whitespace change changes artifact digest;
- file order in input does not affect canonical output;
- path traversal, duplicate paths, duplicate operators, unknown fields, and invalid digests fail precisely;
- no Goja runtime yet.

## Phase 1 — Packer and authoring collector

### Objective

Turn trusted source modules into complete deterministic package artifacts during study compilation.

### Files

```text
pkg/ragoperatorjs/packer.go
pkg/ragoperatorjs/sourcegraph.go
pkg/gojamodules/rag/operator_authoring.go
cmd/rag-eval/cmds/operator/*.go
cmd/rag-eval/cmds/study/load.go
cmd/rag-eval/cmds/study/command.go
```

### Work

1. Implement literal local `require` dependency discovery.
2. Reject dynamic/bare/absolute/escaping imports.
3. Add pack-only `rag.operator` declaration module.
4. Change `LoadStudy` to return collected packages.
5. Add `rag.operators.module(path, id)` to the study DSL.
6. Add `operator doctor|pack|inspect` commands.
7. Add TypeScript declarations and runtime export parity tests.

### Acceptance

- one study references one operator source file without prepacking;
- compile output includes stable package digest and declaration;
- modifying a required helper file changes package and specification identity;
- unused files outside the dependency closure do not change identity;
- forbidden imports fail before a researchctl run is allocated.

## Phase 2 — Parallel v3 compiler contract

### Objective

Compile package-backed declarations into canonical source-sensitive nodes.

### Files

```text
pkg/ragcontract/types_v3.go
pkg/ragcontract/trace_v3.go
pkg/ragcompiler/catalog.go
pkg/ragcompiler/normalize_v3.go
pkg/ragmodel/compile_v3.go
pkg/researchctladapter/adapter.go
```

### Work

1. Add v3 package bindings and implementation refs.
2. Build dynamic definition catalog from declarations.
3. Validate ports and config schema.
4. Include implementation refs in semantic node identity.
5. Stage packages as cell-specific researchctl inputs.
6. Add export reconstruction tests.

### Acceptance

- same logical operator with two source implementations produces distinct nodes/specifications;
- unknown package/declaration/codec fails at compile time;
- config defaults are canonical and unknown fields fail;
- package artifact is verified by generic processrunner;
- v2 studies remain on v2; no identity-stripping adapter.

## Phase 3 — Pure JavaScript runtime vertical slice

### Objective

Execute one pure deterministic chunks-to-representation-drafts operator inside `rag-worker`.

### Files

```text
pkg/ragoperatorjs/runtime.go
pkg/ragoperatorjs/virtual_loader.go
pkg/ragoperatorjs/host_module.go
pkg/ragoperatorjs/policy.go
pkg/ragoperatorjs/codecs.go
pkg/ragoperatorjs/materialize_representations.go
pkg/ragoperators/javascript.go
pkg/ragengine/engine.go
cmd/rag-worker/main.go
```

Potential upstream work in `go-go-goja`:

```text
pkg/engine/interruptible.go
pkg/engine/options.go
pkg/engine/factory.go
```

### Work

1. Build restricted virtual loader.
2. Disable all default modules and nondeterministic globals.
3. Add fresh realm per invocation.
4. Add interrupt-aware invocation.
5. Encode chunks via explicit DTO codec.
6. Validate output representation drafts.
7. Materialize canonical representations in Go.
8. Add trace implementation/invocation metadata.

### Acceptance

- fixture operator runs through worker and researchctl;
- output matches equivalent native fixture byte-for-byte;
- package source is present as an input artifact in run export;
- busy loop is interrupted by timeout;
- malformed output, missing output, extra output, function, cycle, NaN/Infinity, and oversized output fail;
- no filesystem, process, env, network, database, or arbitrary module is available;
- race detector passes focused runtime tests.

## Phase 4 — Observability and prepared state

### Objective

Integrate progress, events, metrics, artifacts, prepared bundles, and checkpoints.

### Work

1. Add bounded observation API.
2. Attribute all observations automatically.
3. Extend prepared/checkpoint identity with runtime ABI fingerprint.
4. Route built-in codecs through prepared serialization.
5. Add cancellation/no-partial-write tests.

### Acceptance

- static JS operator runs once and reopens from prepared store;
- source or ABI change invalidates prepared state;
- query JS operator resumes only matching checkpoints;
- interrupted invocation commits no prepared/cache/checkpoint output;
- observation limits and secret-canary tests pass.

## Phase 5 — Structured generation capability

### Objective

Express the combined summary/question experiment in JavaScript without experiment-specific Go changes.

### Files

```text
pkg/ragoperatorjs/capability_generation.go
pkg/ragoperatorjs/capability_identity.go
pkg/ragproviders/provider_set.go
cmd/rag-worker/main.go
experiments/real-provider-v2/operators/combined-summary-questions.js
```

### Work

1. Add declaration resource bindings.
2. Preflight model/prompt/schema/effective settings.
3. Implement synchronous Go-owned `generateBatch`.
4. Reuse provider concurrency wrappers.
5. Add capability cache envelope and usage/cost trace.
6. Port combined preparation policy from Go to JS.

### Acceptance

- JavaScript cannot choose undeclared model/prompt/schema/provider;
- concurrency never exceeds provider or host policy limit;
- cancellation stops in-flight requests;
- credentials and provider bodies never reach JavaScript/errors/frames;
- malformed structured output fails in Go;
- cache identity changes with source/config/provider/prompt/schema/settings;
- native and JS experiment outputs have equivalent canonical RAG materialization.

## Phase 6 — Hardening and benchmark

### Work

- fuzz package decoder, source resolver, output codecs, and template interpolation;
- test malicious path/import/oversize/deep/cyclic inputs;
- run `go test -race` on runtime/provider packages;
- benchmark runtime creation, package load, pure invocation, codec, and materialization;
- compare native versus JS fixture operator overhead;
- measure prepared-state warm path;
- document support limits and threat model;
- security review before enabling real-provider profile by default.

### Performance targets to establish, not assume

Measure:

```text
T_native
T_realm_create
T_module_load
T_encode_input
T_js_execute
T_decode_output
T_materialize
T_total_js
```

For provider-backed operators, JS overhead should be reported separately from provider latency. Do not hide large pure-transform overhead behind slow LLM calls.

## Phase 7 — Optional custom schema-backed values

Only after built-in codecs are stable:

- custom JSON port types;
- package-embedded schemas;
- deterministic ordering declarations;
- prepared serialization;
- JS-to-JS intermediate stages;
- compiler visualization and inspection.

Do not add custom live Go handles.

---

# 21. Detailed test matrix

## Package and source graph

- empty package/name/version/ABI;
- unknown package field;
- duplicate file path after normalization;
- `../`, absolute, backslash, symlink escape;
- dynamic `require`;
- forbidden bare module;
- missing required local module;
- cyclic local requires with deterministic behavior;
- file digest mismatch;
- declaration/source export mismatch;
- package over size/file-count limit;
- canonical output stable under input list permutation.

## Compiler

- unknown declaration;
- ambiguous logical ref;
- duplicate implementation ref;
- unsupported codec ABI;
- missing/extra port;
- port type mismatch;
- unknown config field;
- default insertion;
- config schema failure path;
- source change changes node/cell/specification ID;
- unused package does not affect cell identity;
- package artifact role collision.

## Runtime confinement

- `require("fs")`, `require("process")`, `require("http")`, absolute and package-escape imports denied;
- no `process.env`;
- deterministic/disabled clock;
- pure operator cannot use random;
- seeded operator repeats;
- module global mutation does not survive next invocation;
- input/config mutation throws or has no effect;
- console output bounded and attributed.

## Cancellation and limits

- context canceled before scheduling;
- timeout while waiting to schedule;
- busy `while(true)` loop interrupted;
- recursion/stack overflow becomes structured error;
- blocking host call receives cancellation;
- output too large/deep/wide rejected;
- realm disposed after timeout;
- worker attempt timeout remains final backstop.

## Codecs and materialization

- Go structs become lowerCamel JSON fields;
- ordering stable;
- missing parent chunk rejected;
- duplicate draft identity rejected;
- empty/non-finite/invalid fields rejected;
- canonical IDs/digests/citations/derivations match native rules;
- no script-supplied manifest/citation spoofing;
- artifact metadata carries implementation identity.

## Capabilities

- undeclared capability absent;
- wrong capability name denied;
- config-bound resource missing;
- model/prompt/schema mismatch;
- requested concurrency reduced by policy/provider;
- response cardinality/schema failure;
- usage/cost counted exactly once on miss and correctly on hit;
- secret canary never appears in JavaScript-visible values or frames;
- capability call trace complete.

## Cache/prepared/checkpoint

- exact identity hit;
- source, ABI, codec, config, input, provider, prompt, schema, settings, or seed change misses;
- corrupt envelope ignored/rejected safely;
- no write on failure/cancel;
- prepared warm reopen;
- custom unsupported static value fails instead of disappearing;
- checkpoint replay emits durable observations.

## Researchctl evidence

- package input size/digest verified;
- export includes package input;
- reconstruction reproduces specification ID;
- secret canary frame is rejected;
- worker hello advertises correct v3 domain and JS ABI;
- terminal error contains stable code and redacted message;
- artifacts retain digest/size/schema/media type.

---

# 22. Security review checklist

Before real-provider enablement, review:

- [ ] No default filesystem source loader can be reached by operator `require`.
- [ ] No registered core/default module exposes filesystem, process, environment, network, database, or exec.
- [ ] `process` global/module is absent.
- [ ] Host capability objects contain no provider clients or credentials.
- [ ] Every host call accepts and propagates context.
- [ ] Every VM access occurs on the runtime owner, except documented thread-safe interruption.
- [ ] Cancellation waits for actual VM unwind before reuse/disposal.
- [ ] Realm is never reused after interruption or uncaught exception.
- [ ] Input/output/observation/artifact limits are enforced before large allocations where possible.
- [ ] Source paths and stack traces are normalized and redacted.
- [ ] Go panic stacks are disabled in user-facing errors.
- [ ] Secret canaries are tested through events, metrics, traces, artifacts, console, and exceptions.
- [ ] Capability and policy fingerprints are recorded.
- [ ] Provider response bodies remain redacted on error.
- [ ] Package parser and path resolver have fuzz tests.
- [ ] Threat model says trusted code; docs do not promise hostile-code sandboxing.

---

# 23. Alternatives considered

## Keep native-only operators

This preserves the strongest static integration and remains appropriate for indexes, provider adapters, and performance-critical stable primitives. It does not meet the iteration goal.

## Serialize JavaScript callbacks directly

Rejected. A callback pointer is runtime-local; closure captures are non-canonical; compilation and execution occur in separate processes; source and dependencies are not available to researchctl custody.

## Put raw source text in node config

Better than a callback pointer but still weak. It bloats every node, does not model dependencies cleanly, encourages duplicated source, and does not stage source as an inspectable laboratory artifact.

## Identify source by filesystem path

Rejected. Paths are mutable, host-specific, unavailable on replay, and not scientific identity.

## Run a Node.js sidecar

A viable future isolation option. It provides a mature module ecosystem but introduces another runtime, IPC protocol, dependency lock model, provider bridge, cancellation path, and deployment artifact. Start with Goja because the project already owns Goja/xgoja expertise and can keep providers/materialization in Go.

## Give JavaScript a generic HTTP client

Rejected. It leaks network authority and moves provider identity, credentials, rate limits, retries, usage, redaction, and schema validation out of the host.

## Give JavaScript the whole `Environment`

Rejected. It exposes mutable Go objects and authority far beyond the declaration.

## Use WebAssembly instead of JavaScript

WASM could provide stronger resource isolation and language neutrality, but the project wants JavaScript authoring and already has Goja DSL/runtime infrastructure. A typed capability ABI designed here could later support a WASM implementation kind.

## Generic `any` ports

Rejected as the default. They make composition easy to wire and hard to validate, cache, prepare, inspect, or explain. Custom schema-backed values can be added later without abandoning typed ports.

---

# 24. Decision records

## Decision: Package source artifacts, not closures

- **Context:** Compilation and execution are separated by JSON, process, and time boundaries.
- **Options considered:** callback serialization, source paths, source text in node config, content-addressed package artifact.
- **Decision:** Use a content-addressed operator package staged as a researchctl input.
- **Rationale:** It captures source and dependencies, supports replay, and participates in specification identity.
- **Consequences:** Requires a packer and package verifier; enables inspection and reconstruction.
- **Status:** proposed

## Decision: Introduce a parallel v3 wire contract

- **Context:** v2 operator identity and registries assume builtin kind/version implementations.
- **Options considered:** special-case JavaScript inside v2, generic `any` operator, parallel v3.
- **Decision:** Add v3 contracts with explicit implementation/package/ABI identity.
- **Rationale:** Scientific wire semantics should not change silently under an existing schema version.
- **Consequences:** Worker/compiler migration work is larger; v2 remains a separate supported domain during transition.
- **Status:** proposed

## Decision: Keep JavaScript output semantic and Go materialization canonical

- **Context:** Full RAG records contain IDs, digests, citations, derivations, manifests, and artifacts.
- **Options considered:** let scripts construct internal structs, return raw maps, return typed drafts.
- **Decision:** Scripts return typed semantic drafts; Go codecs/materializers create canonical values.
- **Rationale:** Preserves provenance and prevents accidental/intentional forging.
- **Consequences:** Each supported output type needs a codec/materializer.
- **Status:** proposed

## Decision: Use fresh realms per invocation

- **Context:** Module globals and failed VMs can leak state across queries.
- **Options considered:** one worker realm, one package realm, realm pool, fresh realm.
- **Decision:** Fresh realm for v1; cache compiled programs only.
- **Rationale:** Simplest reproducibility and failure isolation model.
- **Consequences:** Runtime startup overhead must be measured.
- **Status:** proposed

## Decision: Use virtual package-only CommonJS

- **Context:** Default `require` can access worker filesystem; npm introduces dependency complexity.
- **Options considered:** unrestricted require, repository-root require, bundled ESM, virtual CommonJS.
- **Decision:** Package-local literal CommonJS requires plus `rag.operator` only.
- **Rationale:** Matches existing runtime support and makes dependency closure explicit.
- **Consequences:** No npm packages in v1; helper code must be vendored into package source.
- **Status:** proposed

## Decision: Pre-bind capabilities to declared resources

- **Context:** Provider authority includes secrets, endpoints, limits, manifests, schemas, and identity.
- **Options considered:** generic provider API, generic HTTP, provider name arguments, pre-bound capability handles.
- **Decision:** Worker resolves declarations into named capability handles before realm creation.
- **Rationale:** Least authority and complete preflight/identity.
- **Consequences:** Capability declarations are more verbose but more reproducible.
- **Status:** proposed

## Decision: Start with synchronous run and Go-owned batch calls

- **Context:** Promise/event-loop integration adds lifecycle and cancellation complexity; batching still needs concurrency.
- **Options considered:** async operator API immediately, sequential sync calls, synchronous Go-owned batch call.
- **Decision:** Synchronous `run`; host batch calls execute concurrent Go work under provider limits.
- **Rationale:** Enough for the motivating experiment with a smaller correctness surface.
- **Consequences:** Arbitrary async JavaScript is deferred.
- **Status:** proposed

## Decision: Treat Goja confinement as trusted-code safety, not hostile sandboxing

- **Context:** In-process Goja lacks a simple hard heap quota and host mistakes can expose authority.
- **Options considered:** claim sandbox, prohibit feature, trusted code with layered controls, separate process.
- **Decision:** Trusted operator code with capability confinement and process timeout; separate process if hostile code is required.
- **Rationale:** Honest security model aligned with current laboratory use.
- **Consequences:** Docs and policy must state trust assumptions clearly.
- **Status:** proposed

---

# 25. API reference summary

## Package schema

```text
rag-js-operator-package/v1
```

Contains source files, embedded schemas, declarations, and deterministic build metadata.

## Host ABI

```text
rag-js-host/v1
```

Defines synchronous run function, context, codecs, capability calls, observations, deterministic globals, errors, and cancellation.

## Definition SDK

```typescript
require("rag.operator")
  defineOperator(options, run)
  t.<builtinPort>()
  schema.object/string/integer/array/...
  capability.fromConfig(name)
  capability.generateStructuredBatch(options)
```

## Study SDK

```typescript
require("rag").operators.module(path, operatorId)
  -> OperatorDescriptor

OperatorDescriptor.configure(config)
  -> typed pipeline descriptor
```

## Runtime context

```typescript
ctx.invocation
ctx.values
ctx.capabilities
ctx.observe
ctx.digest(value)
ctx.checkCanceled()
```

## Initial capability

```text
rag.generate.structured-batch/v1
```

Pre-bound model/prompt/output schema, bounded concurrency, automatic validation/cache/usage.

## Initial codecs

```text
rag.chunks/v1
rag.representations/v1 (draft output + Go materializer)
```

Add others only with tests and prepared/checkpoint semantics.

---

# 26. File-level review map

## RAG authoring and compile path

- `cmd/rag-eval/cmds/study/load.go:15-33` — current compile-time Goja lifetime.
- `pkg/gojamodules/rag/module.go:23-83,128-187,268-303,666-691` — module registration, descriptor factories, fluent builders, strict conversion.
- `pkg/ragmodel/compile.go:40-120` — author model to pipeline IR.
- `pkg/ragcompiler/registry.go:15-88,134-184` — static definitions and hard-coded config fields.
- `pkg/ragcompiler/normalize.go:18-142` — definition lookup, port validation, semantic node identity.
- `pkg/ragcontract/types.go:16-65,172-181` — current closed port/operator/node/study contracts.

## Runtime and evidence path

- `pkg/ragoperators/registry.go:11-48` — native implementation boundary.
- `pkg/ragoperators/types.go:112-179` — provider interfaces and broad runtime environment.
- `pkg/ragengine/engine.go:53-226,228-318` — canonical validation, checkpoints, dispatch, output validation, observations.
- `pkg/ragengine/prepared.go:39-106` — static node execution.
- `pkg/ragengine/prepared_store.go:17-40,175-236` — prepared identity and fixed serialization kinds.
- `pkg/ragengine/checkpoints.go:18-40,58-117` — checkpoint identity and atomic store.
- `pkg/ragoperators/represent.go:43-58,187-240,454-456` — cache and derivation identity patterns.
- `cmd/rag-worker/main.go:119-226,242-265` — worker/provider/engine lifecycle.
- `pkg/ragproviders/provider_set.go:209-288` — provider capabilities, effective identities, preflight.

## Researchctl custody

- `pkg/researchctladapter/adapter.go:129-164,241-269` — artifact staging and execution identity wrapping.
- `researchctl/pkg/lab/types.go:18-56` — artifact and execution identity.
- `researchctl/pkg/lab/processrunner/resolver.go:17-63` — path/type/size/digest verification.
- `researchctl/pkg/lab/processrunner/runner.go:72-158,177-255` — child process, secret canaries, strict frames, persistence.

## Reusable Goja patterns

- `go-go-goja/pkg/engine/factory.go:124-180,184-281` — explicit runtime composition and implicit globals.
- `go-go-goja/pkg/engine/runtime.go:86-138` — close-time interrupt behavior.
- `go-go-goja/pkg/runtimeowner/runner.go:90-133,189-211` — owner scheduling and cancellation gap.
- `researchctl/pkg/codesign/experimentjs/runner.go:41-133` — selected module runtime and source manifest generation.
- `researchctl/pkg/codesign/artifacts/program.go:16-77` — source hashes/runtime/callback provenance precedent.
- `researchctl/pkg/gojamodules/codesign/callbacks.go:41-89,117-209` — runtime callback adapter precedent.

## DSL research sources

- `/home/manuel/code/wesen/go-go-golems/go-go-parc/Research/KB/Projects/widget-dsl.md` — project map.
- `ARTICLE - Designing DSLs with go-go-goja - Go-Backed JavaScript APIs` — ownership, callbacks, providers, TypeScript, tests.
- `ARTICLE - Goja Fluent-Builder DSLs - Designing Typed Composable Grammars in Go for JavaScript` — typed handles, lambda configurators, runtime callbacks, DTS parity.
- `ARTICLE - Widget DSL V2 Cutover - Typed Fluent Builders for Server-Driven Widget IR` — typed spec/validate/lower architecture.
- `ARTICLE - Widget DSL v3 - From Split Modules to a Real Host Migration` — parallel clean break, declarations, goldens, host migration.
- `ARTICLE - Widget IR - Building a Data-First React Rendering Pipeline for RAG Evaluation` — data boundary and multi-surface validation.
- `ARTICLE - Semantic Recipes on Top of Widget IR` — pure expansion macros.
- `ARTICLE - DMETA as a Design System Compiler - Layered IRs and MetaDesignSystems` — pass vocabulary and provenance.

---

# 27. Open questions

These questions should be answered by the phase-0 prototype, not by intuition:

1. What exact Goja version and interruption semantics are in the final module graph?
2. Is `goja.Program` safe and beneficial to share across fresh runtimes under concurrent worker use?
3. Which installed globals must be disabled upstream versus overwritten in an initializer?
4. Should canonical package JSON preserve source line endings exactly or normalize to LF while retaining original-file digests?
5. Which parser should discover CommonJS dependencies: Goja parser AST, tree-sitter, or both?
6. What is the smallest built-in codec set that enables a useful pure vertical slice?
7. Should v3 add implementation to `OperatorRef` or introduce a distinct `NodeImplementationRef`?
8. How should native v3 declarations acquire stable declaration digests—generated manifests or canonical Go metadata?
9. What policy should apply when the same logical ref/version appears with two implementation digests in one pipeline?
10. Should provider response bodies be persisted as capability artifacts for replay, or only inside cache envelopes?
11. What output draft contracts are needed for ranked records, evidence, answers, and metrics?
12. How much runtime creation overhead is acceptable for pure transforms before considering a scrubbed realm pool?
13. Does real-provider structured generation already expose enough schema bytes to compute all output-schema fingerprints consistently?
14. What is the operational default for `--javascript-operators` in candidate versus production profiles?

---

# 28. Definition of done

RESEARCHCTL-021 is implemented—not merely designed—when all of the following are true:

- a study references a local JavaScript operator source module;
- compile automatically packages its complete local source closure;
- package bytes are staged as a verified researchctl input;
- package/declaration/ABI identity participates in node, cell, and specification identity;
- the worker advertises and preflights JavaScript capabilities;
- a pure fixture operator executes in a fresh constrained realm;
- busy-loop cancellation reliably interrupts and disposes the realm;
- typed codecs and Go materializers produce canonical RAG values and provenance;
- prepared state and checkpoints invalidate on source/ABI changes;
- a provider-backed combined preparation operator is implemented only in JavaScript plus generic host capabilities;
- provider credentials, endpoints, and raw clients are never exposed to JavaScript;
- cache, usage, cost, observations, and artifacts remain correct;
- native versus JavaScript overhead is benchmarked;
- package/runtime/compiler/worker/researchctl tests pass, including race and security-focused tests;
- TypeScript declarations, help, examples, and operator inspection tooling are shipped;
- the trust model and limitations are documented without calling the in-process realm a hostile-code sandbox.

Until those conditions hold, keep real-provider JavaScript operators explicitly opt-in and retain native operators for stable or high-risk primitives.
