---
Title: Investigation Diary
Ticket: RESEARCHCTL-014
Status: active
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
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-eval/cmds/preview/command.go
      Note: One-query scratch/existing-project preview UX (commit 2a049db)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-eval/cmds/study/command.go
      Note: RAG-owned study validate/explain/compile/run UX (commit 2a049db)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-product-server/main.go
      Note: Reference host
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-worker/main.go
      Note: RAG-owned researchctl-runner-stdio/v1 worker (commit ede0374)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/docs/guides/rag-product-runtime.md
      Note: Product runtime operator guide
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/examples/xgoja/rag-v2/xgoja.yaml
      Note: xgoja provider doctor DTS and build fixture
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/final-measurements-v1.json
      Note: Final measurement and fuzz ledger
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/rag-sol2/README.md
      Note: Phase 6 canonical study and scientific-status evidence
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/gojamodules/rag/module.go
      Note: In-place require-rag v2 Goja adapter and hidden references (commit f6d93b5)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/gojamodules/rag/module_test.go
      Note: Runtime parity golden negative and runnable-example tests
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/gojamodules/rag/typescript.go
      Note: Precise v2 TypeScript declaration contract (commit f6d93b5)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcompiler/compiler_test.go
      Note: Graph matrix identity and fuzz invariants
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcompiler/normalize.go
      Note: Typed deterministic DAG normalization and recipe expansion (commit ba8f0e9)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcompiler/registry.go
      Note: Compiler-owned operator capabilities, resources, observations, ports, defaults, and config fields (commit ede0374)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcompiler/targets.go
      Note: Product and study target compilation (commit ba8f0e9)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcontract/cutover_test.go
      Note: Phase 8 absence proof
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcontract/manifests.go
      Note: Immutable manifest contracts with lineage (commit ba8f0e9)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcontract/trace.go
      Note: Authoritative query trace v2 (commit ba8f0e9)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcontract/types.go
      Note: Canonical v2 IR product study and execution contracts (commit ba8f0e9)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/engine.go
      Note: |-
        Canonical topological execution, observations, cancellation, failures, and artifact emission (commit ede0374)
        Shared preparation execution design
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/prepared.go
      Note: Prepared static graph lifecycle
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragmodel/builders.go
      Note: Pure pipeline query product study and fragment builders (commit 4d50083)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragmodel/compile.go
      Note: Pure product study explain and preview compilation (commit 4d50083)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragmodel/descriptors.go
      Note: Pure typed v2 descriptor factories (commit 4d50083)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/parity_test.go
      Note: Extracted oracle and correction tests
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/prepare.go
      Note: Transcript unitization and exact Unicode/source-range chunking with materialized manifests (commit ede0374)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/registry.go
      Note: Native versioned operator factory registry and duplicate rejection (commit ede0374)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go
      Note: Generated/raw representation lineage, caching, schema validation, embeddings, and artifacts (commit ede0374)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproduct/qualification.go
      Note: Product-to-study qualification boundary
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproduct/runtime.go
      Note: Phase 7 product execution implementation
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/adapter.go
      Note: RAG execution wrapping, input staging, and public laboratory contract mapping (commit 5356822)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/adapter_test.go
      Note: Custody and reconstruction proof
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/parity_matrix_test.go
      Note: Ten-cell end-to-end invariant proof
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/run.go
      Note: Capability preflight, generic command execution, canonical reconstruction (commit 5356822)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/ttc.go
      Note: RAG-owned TTC catalog materialization and unit relevance identities (commit 5356822)
    - Path: repo://cmd/researchctl/cmds/external_experiment.go
      Note: Generic serialized execute-spec CLI (commit efdfaac)
    - Path: repo://examples/process-runner-echo/main.go
      Note: Non-RAG protocol conformance worker (commit efdfaac)
    - Path: repo://go.mod
      Note: Standalone go-go-goja v0.10.3 alignment (commit 28d7232)
    - Path: repo://internal/labsqlite/processrunner_integration_test.go
      Note: Real laboratory completion export partial evidence and secret tests (commit efdfaac)
    - Path: repo://pkg/lab/processrunner/resolver.go
      Note: Verified domain-neutral input resolution (commit efdfaac)
    - Path: repo://pkg/lab/processrunner/runner.go
      Note: Strict process execution frame dispatch artifact custody and secret guard (commit efdfaac)
    - Path: repo://pkg/lab/processrunner/types.go
      Note: Generic stdio v1 protocol and opaque worker contracts (commit efdfaac)
    - Path: repo://pkg/lab/validation.go
      Note: Generic slash-version trace-kind support after RAG deletion (commit 222862a)
    - Path: repo://ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/design-doc/01-composable-rag-dsl-v2-architecture-and-implementation-guide.md
      Note: Primary design produced by the investigation
    - Path: repo://ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/reference/02-evidence-catalogue-and-source-notes.md
      Note: Evidence map and captured source interpretations
    - Path: repo://ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/scripts/01-normalize-v2-spec.mjs
      Note: Executable normalization and matrix identity design probe
    - Path: repo://ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/scripts/05-phase4-acceptance.sh
      Note: Reproducible Phase 4 acceptance gate
    - Path: repo://ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/scripts/06-phase5-acceptance.sh
      Note: Cross-repository Phase 5 acceptance and real preview
ExternalSources: []
Summary: Chronological research diary for the composable JavaScript RAG DSL v2 design, including source review, repository inventories, normalization experiment, design decisions, failures, and review instructions.
LastUpdated: 2026-07-17T14:05:00.92773879-04:00
WhatFor: Preserve how the v2 design was derived, what evidence was inspected, which assumptions were tested, what failed, and how a future implementer should continue.
WhenToUse: Read before continuing RESEARCHCTL-014, reviewing the design, or turning a design phase into implementation work.
---











# Diary

## Goal

Capture the evidence-first research and design process for a robust v2 JavaScript API/DSL for retrieval, RAG, embeddings, product pipelines, playgrounds, and controlled experiments. The diary records repository facts, external patterns, tested assumptions, failures, resulting architecture decisions, and concrete continuation guidance.

## Step 1: Establish the ticket, scope, and DSL design frame

The work began by creating a dedicated RESEARCHCTL-014 ticket rather than reopening the completed RAG laboratory integration ticket. The new scope is intentionally broader than a v1 schema patch: design a composable RAG authoring language and typed IR that can serve both products and scientific studies while preserving researchctl's lifecycle authority.

The Widget DSL project map and related Goja DSL articles established the governing ownership rule: JavaScript owns readable composition; Go owns invariant-bearing state, validation, normalization, lifecycle, resources, and durable values. This unlocked a compiler-oriented design rather than a JavaScript execution library.

### Prompt Context

**User prompt (verbatim):** "continue"

**Assistant interpretation:** Resume the already-created RESEARCHCTL-014 research/design workflow from the compacted session context and complete the evidence, design, ticket bookkeeping, validation, and reMarkable delivery.

**Inferred user intent:** Produce an exhaustive, intern-ready technical design for a v2 RAG JavaScript DSL, rooted in researchctl, rag-sol2, and the Widget DSL research, with all work preserved in docmgr and delivered to reMarkable.

### What I did

- Used the existing ticket:
  `ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework`.
- Confirmed the primary documents:
  - `design-doc/01-composable-rag-dsl-v2-architecture-and-implementation-guide.md`;
  - `reference/01-investigation-diary.md`.
- Added a 25-item task ledger covering inventories, research, ownership, IR, primitives, products, experiments, identities, researchctl integration, traces, providers, extensions, alternatives, diagrams, implementation, tests, migration, diary, doctor, and upload.
- Read the starting map:
  `/home/manuel/code/wesen/go-go-golems/go-go-parc/Research/KB/Projects/widget-dsl.md`.
- Read related articles about:
  - intent-level grammar and stable IR;
  - Go-backed JavaScript ownership;
  - fluent builders, nested lambdas, and fragments;
  - Widget IR execution and target architecture.
- Loaded the full-blown research/design, textbook-authoring, docmgr, diary, and web extraction guidance.

### Why

- A separate ticket isolates v2 contract design from the completed v1 implementation and hardening work.
- The Widget DSL research already solved analogous questions about authoring grammar, IR, targets, Goja ownership, and recipe expansion.
- A detailed task ledger prevents the design from stopping at attractive JavaScript examples while omitting identities, traces, migration, or worker boundaries.

### What worked

- The existing research maps transferred cleanly to RAG: authoring grammar, normalized IR, target plans, and runtime observations became distinct layers.
- The Goja DSL articles supplied concrete implementation patterns: hidden typed handles, immediate configurators, `.use(fragment)`, multi-error validation, precise DTS, and no callbacks crossing runtime ownership boundaries.
- The completed RESEARCHCTL-013 architecture gave a firm non-negotiable lifecycle boundary.

### What didn't work

- The original long user prompt was compacted before this continuation turn and is not available verbatim in the active transcript. I did not fabricate a reconstruction. The exact active continuation prompt is recorded above; the full requested outcome is preserved in the ticket index and design scope.

### What I learned

- The central problem is not choosing fluent syntax. It is deciding which values are authoring conveniences, which are identity-bearing semantics, which are immutable data, and which belong to runtime observation.
- Product and study targets need shared pipeline semantics but distinct lifecycle and validation.
- A public generic DAG would undermine the desired opinionated API even if a typed DAG is useful internally.

### What was tricky to build

The first tricky point was preserving the breadth of the request without creating an unbounded “AI workflow” design. The symptom was a primitive list that could easily grow into arbitrary orchestration. I addressed this by defining a closed RAG phase vocabulary—corpus, units, chunks, representations, embedding, index, retrieval, collapse, fusion, hydration, reranking, generation, evaluation—and reserving extension for registered native operators.

The second tricky point was reconciling product and research needs. A single target would mix request SLOs with datasets and replicates; separate semantic stacks would drift. The solution was one normalized pipeline IR with separate product and study target compilers.

### What warrants a second pair of eyes

- Whether the public API should expose any generic graph capability at all.
- Whether product target compilation belongs in the same Go package as study compilation or only shares a lower-level model package.
- Whether the proposed package name `pkg/rag/specv2` is preferable to `pkg/rag/spec/v2` in this repository's conventions.

### What should be done in the future

- Turn the accepted design into contract-first implementation phases rather than modifying v1 types in place.
- Create a separate adjudication-method ticket before any candidate dataset is called a benchmark.

### Code review instructions

- Start with the ticket `tasks.md` and the design guide sections 1–5.
- Verify ownership claims against `researchctl/pkg/lab/types.go` and `runtime.go`.
- Compare the DSL design rules with the Widget DSL and Goja fluent-builder articles named in the evidence catalogue.

### Technical details

The decisive local rule was:

```text
JavaScript owns policy, composition, recipes, and presentation assembly.
Go owns lifecycle, domain state, validation, host resources, and typed boundaries.
```

For this ticket, “presentation assembly” maps to authoring target DTOs, not HTML/UI.

## Step 2: Inventory current contracts and research external composition patterns

The next step mapped the actual v1 researchctl/RAG code and the richer rag-sol2 prototype before proposing new types. This showed precisely which concepts v1 already handles and which semantics are absent rather than merely disabled.

External research then tested whether established composable APIs offered reusable patterns. The useful convergence was not one framework to adopt, but a set of design pressures: uniform composition, ordered typed stages, dependency graphs, provider-neutral model operations, dataset/task/scorer decomposition, matrix expansion, and separation of offline evaluation from production traces.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Gather enough concrete repository and external evidence to make each v2 recommendation reviewable and avoid speculative API design.

**Inferred user intent:** Ensure an intern can trace the proposed architecture back to working code and established patterns rather than receiving a superficial DSL sketch.

### What I did

- Inventoried researchctl:
  - `pkg/lab/types.go`, `runtime.go`, `canonical.go`;
  - `pkg/rag/spec/types.go`, `validation.go`, `lab.go`, `trace.go`;
  - `pkg/rag/labrunner/types.go`, `runner.go`, `process.go`;
  - `pkg/rag/experimentjs/spec_loader.go`;
  - `cmd/researchctl/cmds/rag_experiment.go`.
- Inventoried RAG:
  - `pkg/ragcontract`;
  - `pkg/raglab` builder/export/observer/executor/types;
  - `pkg/gojamodules/rag` module and TypeScript declarations;
  - `cmd/rag-lab-worker/main.go`.
- Inventoried rag-sol2:
  - `real_corpus.js`;
  - `lib/rag.js`;
  - `lib/bleve-rag.js`;
  - `lib/evaluation.js`;
  - `evaluation.js`;
  - `lib/generations.js`;
  - the smoke fixture and experiment matrix reference.
- Recorded key implementation sizes:
  - researchctl contract/adapter files: 1,870 lines;
  - RAG key contract/builder/worker files: 2,429 lines;
  - rag-sol2 key playground files: 1,819 lines.
- Searched and captured official or primary documentation for:
  - unified;
  - LangChain Expression Language;
  - LlamaIndex query engines;
  - Vercel AI SDK embeddings and reranking;
  - Fowler Expression Builder;
  - Pulumi inputs/outputs;
  - Braintrust evaluation;
  - LangSmith evaluation concepts;
  - promptfoo configuration;
  - OpenTelemetry GenAI attributes;
  - DSPy.
- Stored raw extraction snapshots under `sources/web/*.upstream.txt`.
- Created `reference/02-evidence-catalogue-and-source-notes.md` with repository evidence, source interpretations, and design consequences.

### Why

- V2 must preserve current researchctl invariants rather than accidentally redesign lifecycle.
- The rich rag-sol2 behavior is the strongest local semantic oracle for representations, collapse, hydration, and controlled variants.
- External APIs are useful only when translated into local ownership and identity requirements.
- Ticket-local source snapshots make the design reviewable even if web pages change.

### What worked

- `rg` inventories quickly exposed the v1 capability honesty checks: generated representations, filters, and parent collapse are declared but rejected.
- Direct file reading confirmed that the worker emits observations only and researchctl owns completion.
- rag-sol2's `vector_selftest.js`, `lib/bleve-rag.js`, and matrix reference provided concrete invariants for channel-local collapse, source hydration, unit collapse, and cost reporting.
- Defuddle successfully captured 12 static documentation pages into approximately 153 KB of ticket-local source material.
- The external sources reinforced, rather than contradicted, the local Goja/Widget DSL direction.

### What didn't work

The RxJS documentation page did not provide extractable static content:

```text
defuddle parse https://rxjs.dev/guide/operators --md
Error: No content could be extracted from https://rxjs.dev/guide/operators
```

I removed the empty capture and did not rely on RxJS for a design claim.

I also attempted to read a protocol file at a guessed path:

```text
ENOENT: no such file or directory, access '/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/rag/labrunner/protocol.go'
```

The process protocol is defined across `pkg/rag/labrunner/process.go` and `types.go`; I read those instead.

### What I learned

- V1 already has the right outer adapter shape: normalize domain config, validate immutable input roles, let `pkg/lab` derive identity, resolve inputs read-only, and adapt worker observations to the sink.
- V2 needs a sibling contract because v1's hit model cannot distinguish representation, collapse, and evidence identity.
- rag-sol2's most important semantic is not “summaries.” It is the explicit lineage from generated representations to source chunks/units and deterministic hydration of source evidence.
- Braintrust's data/task/scores and promptfoo's matrix are good study-authoring patterns, but researchctl needs stronger immutable identity and run semantics.
- OpenTelemetry is an interoperability projection, not a substitute for a full scientific trace.

### What was tricky to build

The evidence map had to avoid treating prototype code as a compatibility contract. The symptom was the temptation to copy rag-sol2 object shapes directly. I separated each observation into “behavior to preserve” and “v2 requirement,” allowing the design to retain semantics while changing ownership and schemas.

External research also risked turning into a framework survey. I limited each source to one or two transferable patterns and explicitly rejected opaque runnables, provider-owned lifecycle, and generic plugin execution where they conflict with researchctl.

### What warrants a second pair of eyes

- The evidence catalogue's interpretation of the OpenTelemetry GenAI page, since the captured registry marks entries as moved/deprecated and the dedicated repository may evolve.
- Whether a shared contract module should replace duplicated researchctl/RAG DTOs immediately or after v2 stabilizes.
- Whether rag-sol2's physical multi-kind index versus per-variant indexes should be a first-class study factor in the initial milestone.

### What should be done in the future

- Refresh external snapshots when implementation begins if provider/framework APIs have changed.
- Add exact source commit hashes for rag-sol2 parity fixtures before coding.
- Freeze deterministic rag-sol2 outputs as golden evidence in the implementation ticket.

### Code review instructions

- Read `reference/02-evidence-catalogue-and-source-notes.md`.
- Verify the lifecycle boundary in `researchctl/pkg/lab/runtime.go`.
- Verify v1 capability rejection in `researchctl/pkg/rag/spec/validation.go`.
- Verify channel-local collapse and hydration in rag-sol2 `lib/bleve-rag.js`.
- Verify the smoke disclaimer in `fixtures/evaluation.json`.

### Technical details

The repository search used commands of this form:

```bash
rg -n 'type (ExecutionSpecification|RunExport|InputManifest|Observation)|Canonical|Normalize|Validate|Runner' pkg internal cmd
rg -n 'variant|representation|summary|question|collapse|hydrate|dedup|evaluation' scripts/playground/verbs reference/
wc -l <key files>
```

Raw web snapshots are intentionally `.upstream.txt` files so docmgr does not interpret third-party Markdown frontmatter.

## Step 3: Test matrix expansion and identity assumptions

Before writing normative schemas, I built a small dependency-free design probe. It models the five rag-sol2 representation variants crossed with chunk/unit collapse and computes deterministic semantic digests.

The probe is not production code. Its value is making hidden assumptions executable: matrix cells must be unique, semantic ordering must be stable, and display metadata must not affect scientific identity.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Add a small concrete experiment that tests the proposed normalization and identity model before presenting it as architecture.

**Inferred user intent:** Make the design implementation-ready and falsifiable rather than purely prose-based.

### What I did

- Added `scripts/01-normalize-v2-spec.mjs`.
- Implemented dependency-free canonical JSON and SHA-256 using Node's standard library.
- Modeled:
  - five variants;
  - two collapse modes;
  - raw/summary/question representation ordering;
  - lexical/vector channels;
  - preparation, retrieval, hydration, and evaluation config;
  - display metadata outside semantic identity.
- Ran the script twice and compared outputs byte-for-byte.
- Stored output at `sources/local/01-normalization-probe-output.json`.
- Recorded SHA-256:
  `67861b0e2aa7d8647c7af7eb71724ed05dc34c1576e2dc25407d6244a8e735fe`.

### Why

- Matrix expansion and identity separation are easy to describe incorrectly.
- A probe gives future Go tests a concrete behavioral target without pretending to freeze the final schema.
- The exercise revealed which fields belong to semantic config and which belong only to display/provenance.

### What worked

The probe reported:

```json
{
  "executionCount": 10,
  "uniqueSpecificationCount": 10,
  "displayMetadataExcludedFromIdentity": true
}
```

The first and last cells had distinct digests and the expected channel sets. A second run was byte-identical under `cmp`.

### What didn't work

- N/A. The script and deterministic comparison passed on the first run.

### What I learned

- The five variants × two collapse policies naturally become ten semantic specifications; replicates must remain a separate scheduling/run concept.
- A canonical representation order avoids accidental identity changes from JavaScript object iteration or author ordering where order is not semantic.
- Display metadata separation should be an explicit property test in Go, not merely documentation.

### What was tricky to build

The probe needed enough structure to expose design issues without becoming a competing schema implementation. I labeled both source and output as a design probe, kept it dependency-free, and used deliberately provisional names. The design guide states that researchctl's canonical JSON—not this script—will be authoritative.

### What warrants a second pair of eyes

- Whether channel order should always be canonical or should preserve explicit author-visible trace order. The design resolves this by preserving order only where execution/trace order is semantic and sorting set-like structures elsewhere.
- Whether index construction belongs inside each variant's execution identity or is consumed as a frozen input. The design supports both but requires the physical-index choice to be explicit.

### What should be done in the future

- Reimplement the probe properties in Go under `pkg/rag/specv2` and `pkg/rag/study`.
- Add mutation tests proving every semantic field changes identity and every display-only field does not.
- Replace provisional probe hashes with accepted Go golden vectors once schemas freeze.

### Code review instructions

Run:

```bash
node ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/scripts/01-normalize-v2-spec.mjs > /tmp/probe.json
jq '{executionCount,uniqueSpecificationCount,displayMetadataExcludedFromIdentity}' /tmp/probe.json
```

Then compare the script's assumptions to design guide section 8. Do not import the script into production code.

### Technical details

The probe's first cell is `raw × chunk`; the last is `all × unit`. It derives specification IDs only from a `semantic` object and stores `display` beside it. This is the key separation future Go types should make impossible to violate accidentally.

## Step 4: Produce the architecture and intern implementation guide

With repository and external evidence collected, I replaced the design skeleton with a full architecture and implementation guide. The guide begins from ownership and contracts, then introduces the layered model, primitives, typed API, identities, capability validation, researchctl integration, observations, providers, extensions, target separation, diagrams, decision records, alternatives, phased files, intern workflow, tests, migration, risks, and open questions.

The resulting document is intentionally detailed enough for an intern to implement a vertical slice without guessing which repository owns a behavior or copying rag-sol2's prototype lifecycle into researchctl.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Synthesize the evidence into the requested robust v2 API/DSL and an actionable cross-repository implementation plan.

**Inferred user intent:** Receive a durable design artifact that can guide multiple implementation tickets and withstand architecture review.

### What I did

- Wrote `design-doc/01-composable-rag-dsl-v2-architecture-and-implementation-guide.md` (approximately 72 KB).
- Defined schemas/contracts:
  - `rag-pipeline-ir/v2`;
  - `rag-product-plan/v2`;
  - `rag-study/v2`;
  - `rag-retrieval-spec/v2` / domain `rag-retrieval/v2`;
  - `rag-query-trace/v2`;
  - immutable corpus/unit/chunk/representation/embedding/index/dataset/model/prompt manifests.
- Designed primitives and semantics for all required phases.
- Included full JavaScript examples for:
  - base transcript preparation;
  - query plan composition;
  - product plan;
  - the five rag-sol2 variants crossed with collapse factors;
  - pure explain/preview.
- Included TypeScript interface sketches.
- Defined identity inclusion/exclusion and ordering/default rules.
- Defined layered validation and worker capability negotiation.
- Preserved researchctl outer export/import and artifact custody.
- Defined traces, metrics, costs, provider/secret boundaries, and OpenTelemetry projection.
- Defined native operator extension policy and forbidden escape hatches.
- Added architecture, sequence, and data-flow diagrams.
- Added 12 decision records and eight rejected alternatives.
- Added eight implementation phases with file-level guidance across researchctl, RAG, and rag-sol2.
- Added intern start order, vertical-slice plan, pseudocode, review discipline, test matrix, migration map, risks, open questions, and recommended first milestone.

### Why

- The requested deliverable needed to bridge conceptual architecture and executable implementation detail.
- Explicit decision records prevent future implementation convenience from silently changing ownership.
- File-level phases and test gates let the design be decomposed into focused tickets.
- Complete JavaScript examples reveal API awkwardness earlier than Go implementation.

### What worked

- The shared pipeline / separate target approach accommodated both product and research requirements without mixing lifecycle.
- The representation-collapse-evidence identity distinction made rag-sol2 semantics precise.
- A typed internal DAG plus opinionated public grammar balanced extensibility and usability.
- The existing researchctl adapter and run export needed no domain-specific core changes.
- The design supports a staged implementation: frozen generated-representation inputs can precede live model generation.

### What didn't work

- N/A for document generation. No source files outside the ticket were modified during this design phase.

### What I learned

- “Composable primitives” should mean typed descriptors and scoped builders, not arbitrary executable nodes.
- Preview/playground execution can remain auditable by compiling a pure preview DTO and using a one-query researchctl smoke run, avoiding a second lifecycle.
- Product plans may use compatible deployment bindings, but scientific studies require exact resolved manifests.
- Generated nondeterminism belongs in run output artifacts; downstream reuse turns those artifact digests into new input identity.

### What was tricky to build

The hardest design issue was deciding where preparation ends and query evaluation begins. rag-sol2 builds representations and indexes in the same command, while robust products prefer prepared immutable artifacts. Researchctl does not yet schedule dependent artifact-producing cells. The guide therefore supports both one-cell build+evaluate runs and prebuilt immutable inputs, while deferring a general dependent scheduler. Physical index strategy is explicit so storage/cost comparisons remain honest.

The second difficult issue was product playground ergonomics without reintroducing direct JavaScript execution. The solution was pure `rag.preview(...)` DTO construction and a researchctl command that runs it through normal lifecycle, optionally in a scratch project.

### What warrants a second pair of eyes

- Contract naming and package placement (`specv2`, study package, protocol types).
- Whether `rag-study/v2` should live in the RAG repository, researchctl, or a shared contract module.
- The exact boundary between channel-local collapse and final collapse in the public API.
- Whether product-compatible model aliases are too permissive for the initial v2 milestone.
- Whether preview should always persist or support an explicitly non-scientific in-memory mode.
- The initial operator/version registry and config schemas.

### What should be done in the future

- Open implementation tickets per phase after architecture review.
- Start with the recommended raw retrieval vertical slice and generated-representation inputs before live generation.
- Open separate tickets for dataset adjudication, exact provider parity, dependent execution DAGs, and untrusted-worker sandboxing.

### Code review instructions

Review in this order:

1. Executive summary, scope, principles, and ownership (sections 1–4).
2. Layered contracts and primitive semantics (sections 5–6).
3. JavaScript examples and TypeScript sketch (section 7).
4. Identity, validation, and researchctl integration (sections 8–10).
5. Trace/provider/extension boundaries (sections 11–13).
6. Decision records and alternatives (sections 16–17).
7. Implementation and testing plan (sections 18–21).

Validation is documentation-focused:

```bash
docmgr validate frontmatter --doc ttmp/.../design-doc/01-composable-rag-dsl-v2-architecture-and-implementation-guide.md --suggest-fixes
docmgr doctor --ticket RESEARCHCTL-014 --stale-after 30
node ttmp/.../scripts/01-normalize-v2-spec.mjs > /tmp/probe.json
```

### Technical details

The recommended implementation order is contract-first:

```text
v2 wire types + golden JSON
→ Go model/compiler
→ Goja authoring cutover
→ native operators
→ observation worker
→ researchctl adapter/CLI
→ rag-sol2 parity
→ product runtime
→ hardening/docs
```

The first runnable vertical slice intentionally excludes generated representations while allowing their authoring descriptors to fail capability validation. This preserves executable honesty and keeps provider nondeterminism out of core contract debugging.

## Step 5: Validate, publish, and close the ticket

The final step validated every authored document, reran the executable design probe, ran docmgr doctor cleanly, uploaded the full design bundle to reMarkable, completed all 25 tasks, and closed RESEARCHCTL-014. No production source code was changed; the ticket is a completed research/design package ready to split into implementation tickets.

The published bundle includes the index, architecture guide, evidence catalogue, diary, tasks, and changelog with a depth-two table of contents.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Finish ticket hygiene and deliver the complete research package in the requested destination.

**Inferred user intent:** Leave a validated, discoverable, portable design artifact rather than an unfinished local draft.

### What I did

- Related design, evidence, and diary documents to the material source files using absolute `--file-note` paths.
- Completed tasks `bjl8` through `a6wv` after their evidence and deliverables existed.
- Validated frontmatter for the index, design guide, diary, and evidence catalogue.
- Checked that no template placeholders remained and recorded final document sizes:
  - design guide: 73,323 characters, 1,743 lines;
  - diary before this step: 27,128 characters, 480 lines;
  - evidence catalogue: 25,880 characters, 323 lines.
- Reran the normalization probe and compared it byte-for-byte with the stored output.
- Ran `docmgr doctor --ticket RESEARCHCTL-014 --stale-after 30`.
- Completed task `drib` after doctor passed.
- Dry-ran and uploaded the Markdown bundle to:
  `/ai/2026/07/17/RESEARCHCTL-014/RESEARCHCTL-014 Composable RAG DSL v2 Research and Design.pdf`.
- Completed task `cjvk` and closed the ticket with `docmgr ticket close --ticket RESEARCHCTL-014`.

### Why

- Frontmatter and doctor validation ensure the documents remain searchable and structurally consistent.
- Rerunning the probe protects against accidental drift while documents were edited.
- The dry-run checks bundle composition and destination before an expensive PDF render/upload.
- Closing the ticket makes its design-only completion explicit while implementation remains separate.

### What worked

Frontmatter validation reported `Frontmatter OK` for all four docmgr documents. The probe reported `normalization probe: PASS`. Doctor reported:

```text
## Doctor Report (1 findings)

### RESEARCHCTL-014

- ✅ All checks passed
```

The upload reported:

```text
OK: uploaded RESEARCHCTL-014 Composable RAG DSL v2 Research and Design.pdf -> /ai/2026/07/17/RESEARCHCTL-014
```

The task command reported `All tasks complete!`, and ticket close changed status from `active` to `complete`.

### What didn't work

- N/A. Validation, probe comparison, PDF rendering, upload, and ticket close all succeeded.

### What I learned

- The full design remains renderable as one reMarkable bundle despite its size and nested code examples.
- The successful upload line is sufficient delivery confirmation; an additional cloud listing was intentionally avoided under the reMarkable upload runbook.
- Ticket closure updates the index status and changelog, so the final bundle must be refreshed after closure to include that terminal state.

### What was tricky to build

The upload initially occurred before the task ledger and ticket status were terminal. That means the local source of truth changed after the first successful upload. The correct resolution was to complete tasks, close the ticket, append this diary step, rerun doctor, and refresh the bundle with `--force` while the just-created document had no annotation risk.

### What warrants a second pair of eyes

- Verify that the final reMarkable PDF table of contents is comfortable at depth two; the source bundle is authoritative if pagination is awkward.
- Review the design's open questions before creating implementation tickets, especially shared-contract packaging and preparation/evaluation scheduling.

### What should be done in the future

- Open phase-specific implementation tickets; do not reopen RESEARCHCTL-014 for code changes.
- Use the recommended raw retrieval vertical slice as the first milestone.

### Code review instructions

- Start at `index.md` and follow the primary deliverables.
- Run the normalization probe command from Step 3.
- Run `docmgr doctor --ticket RESEARCHCTL-014 --stale-after 30`.
- Confirm all entries in `tasks.md` are checked and index status is `complete`.

### Technical details

The bundle command used these source documents in order:

```text
index.md
architecture and implementation guide
evidence catalogue
investigation diary
tasks.md
changelog.md
```

Destination: `/ai/2026/07/17/RESEARCHCTL-014`. Bundle name: `RESEARCHCTL-014 Composable RAG DSL v2 Research and Design`.

## Step 6: Clarify ownership, operators, lambdas, greenfield cutover, graphs, and terminology

Architecture review exposed several places where the first guide used compressed terminology or retained compatibility conservatism that did not match the project's greenfield status. I inspected scraper's actual workflow API and JavaScript runtime, wrote a dedicated clarification/glossary reference, and revised the primary guide and ticket index.

The most important correction is repository ownership: the RAG repository owns one canonical dependency-light contract and compiler; researchctl owns the generic laboratory and a thin `rag-pipeline` adapter; rag-sol2 is temporary prototype/parity evidence rather than a permanent runtime. The second correction is that operator identifiers, schemas, APIs, and types are separate layers.

### Prompt Context

**User prompt (verbatim):**

> ok, questions:
>
> - how do you handle the split between rag-evaluation-system, rag-sol2 and researchctl?
> - what do these index.bleve-multi/v1 etc... correspond to? are they schemas? APIs? concepts?
> - units.agents-view-runs seems very domain specific, is that a type?
> - what does "Reseeearchctl's domain remains rag-retrieval" mean? what's an authoring/export bundle, what's a run payload?
> - does the normalized pipeline IR allow lambdas to be passed downwards? would that be even possible?
> - what is "legacy" in the current situation, and could we get rid of it? We don't have backwards compatibility to maintain, this is greenfield / prototype still. Would that change the design?
> - you mention a DAG language, is that because so much of this resembles data workflows and such? would it benefit to use / delegate stuff to ~/code/wesen/go-go-golems/scraper's goja module? 
> - add a glossary for all these terms like "collapse identity", "untraceable collapse behavior", "lineage", retrieval representation, etc...

**Assistant interpretation:** Answer each ambiguity, inspect scraper rather than speculate, revise any design decisions changed by the greenfield constraint, and add a comprehensive ticket glossary.

**Inferred user intent:** Make the design precise enough that implementers cannot confuse repository ownership, operator IDs, data types, schemas, JavaScript callbacks, scientific payloads, or workflow execution layers.

### What I did

- Inspected scraper's:
  - `pkg/workflow/package.go`;
  - `pkg/workflow/runtime.go`;
  - `pkg/workflow/operators.go`;
  - `pkg/engine/model/types.go`;
  - `pkg/doc/topics/scraper-workflow-api-reference.md`;
  - JavaScript submit-verb/runtime evidence.
- Distinguished three graph layers:
  - in-attempt semantic RAG dataflow;
  - study matrix expansion;
  - durable cross-job workflow orchestration.
- Added `reference/03-rag-dsl-v2-glossary-and-architecture-clarifications.md`.
- Defined repository ownership and a cycle-free dependency direction.
- Defined operator IDs as links among JavaScript factories, normalized nodes, typed configs, Go implementations, port types, and manifests—not schemas themselves.
- Renamed the domain-specific unitizer to `transcript.units.agents-view-runs/v1` and distinguished it from the generic unit record type.
- Replaced ambiguous “run payload” terminology with authoring program, study bundle, execution specification, attempt request, and run export.
- Clarified that lambdas run immediately during authoring and never enter normalized IR.
- Revised the design for a greenfield replacement: no v1 readers, aliases, converters, dual runners, or dead RAG-specific tables.
- Revised the proposed researchctl domain from `rag-retrieval` to `rag-pipeline`.
- Revised contract ownership from duplicated/sibling researchctl DTOs to one canonical dependency-light RAG contract imported by the thin researchctl adapter.
- Updated the primary design guide and ticket index to make these corrections visible.

### Why

- Repository ownership must prevent both Go module cycles and semantic duplication.
- An operator ID such as `index.bleve-multi/v1` was too easy to misread as a schema or public API.
- Transcript grouping policy should not leak into the generic RAG type system.
- Greenfield work should not carry compatibility complexity with no users or durable evidence to preserve.
- Scraper's durable workflow engine is relevant only to coarse materialization orchestration, not the fine-grained in-attempt RAG dataflow.
- A glossary makes trace and identity discussions reviewable by engineers who did not participate in RESEARCHCTL-013.

### What worked

- Scraper's source confirmed that `pkg/workflow` is a durable Go API with workflow/step IDs, SQLite state, dependencies, leases, queues, retries, artifacts, and dynamic emission.
- Its JavaScript submit runtime creates durable workflow ops; it is not a generic portable Goja DAG module suitable for normalized RAG IR.
- The greenfield constraint substantially simplified the plan and removed the need for mirrored v2 packages, v1 readers, and schema dispatch.
- The operator/type/schema taxonomy cleanly explained every questioned name.

### What didn't work

- The initial broad repository search was dominated by historical ticket documentation rather than current scraper source. I narrowed the search to `pkg`, `cmd`, and `sites`, then read the workflow API files directly.
- The first primary design revision still contained a few stale `rag-retrieval`, `pkg/ragv2`, and v1-history references. A targeted `rg` pass found and removed them.
- The first glossary coverage assertion was too literal and failed because the heading was `Authoring bundle / study bundle` rather than a standalone `Study bundle`:

  ```text
  Traceback (most recent call last):
    File "<stdin>", line 6, in <module>
  AssertionError: ['Study bundle']
  ```

  I renamed the heading to `Study bundle`, retained “authoring bundle” as an alias in the definition, and reran the assertion.

### What I learned

- `units.agents-view-runs` is policy, not a type. Domain-specific operator names should carry a domain namespace.
- There are three distinct identities in a final result: matched representation, collapse target, and cited evidence.
- A lambda can be retained technically in one Goja process, but doing so destroys portable identity/import/retry/process semantics. The clean boundary is immediate authoring only.
- Scraper may eventually contribute a neutral durable orchestration engine, but importing its current workflow lifecycle below researchctl would create competing authority.

### What was tricky to build

The hardest issue was selecting canonical contract ownership without a Go module cycle. If the RAG compiler imports researchctl to build laboratory records while researchctl imports RAG to validate specs, the modules cycle. The solution is to make the RAG compiler return pure domain DTOs and input references; only the researchctl adapter wraps them in `lab.SpecificationRecord`.

The graph discussion was also subtle because “DAG” described three different things. The solution was to name each graph and only consider scraper for durable coarse jobs, not for internal query operators or matrix expansion.

### What warrants a second pair of eyes

- Whether `rag-evaluation-system` is an acceptable module dependency for researchctl or whether `pkg/ragcontract` should be extracted immediately.
- Whether the new wire schema should use `/v2` to denote semantic generation or `/v1` because it is the first shipped greenfield contract.
- Whether `rag-pipeline` is the best researchctl domain name if the first milestone is retrieval-only.
- Which dead RAG migrations/tables can be deleted safely from disposable development databases.

### What should be done in the future

- Decide contract module placement and version-label convention before freezing golden fixtures.
- Inventory and delete retired v1 RAG code in the first implementation cutover ticket.
- Consider scraper workflow extraction only if preparation/evaluation must become separately durable jobs.

### Code review instructions

- Read `reference/03-rag-dsl-v2-glossary-and-architecture-clarifications.md` first.
- Compare scraper `pkg/workflow/package.go` and `runtime.go` with researchctl `pkg/lab/runtime.go`; verify that they own different lifecycle models.
- Search the primary design for `rag-retrieval`, `specv2`, `Keep v1`, and `pkg/ragv2`; remaining mentions should describe the current prototype, not the proposed target.
- Run `docmgr doctor --ticket RESEARCHCTL-014 --stale-after 30` after documentation updates.

### Technical details

The recommended dependency direction is:

```text
researchctl/pkg/ragadapter ──imports──► rag-evaluation-system/pkg/ragcontract
rag compiler/worker ─────────imports──► rag-evaluation-system/pkg/ragcontract
```

The RAG contract package imports neither researchctl nor runtime/provider packages. `rag-sol2` imports/uses the public authoring API only during migration and does not become a dependency of either repository.

## Step 7: Apply uncompromising greenfield simplification

The user confirmed that there is no backwards-compatibility requirement and asked for every resulting simplification and improvement. I audited the complete ticket for compatibility, migration, coexistence, sibling-version, archive, and legacy language, then tightened the target into one destructive cutover rather than a transition architecture.

The updated design now commits to one canonical contract, one JavaScript API, one adapter, one protocol, one worker, and one command/documentation surface. Prototype code, schemas, database objects, declarations, tests, and examples are deleted after a one-time parity proof; repository history and ticket evidence replace runtime archives.

### Prompt Context

**User prompt (verbatim):** "ok, update for: no backwards compatibility, simplify/improve all you can as a consequence."

**Assistant interpretation:** Remove every unnecessary compatibility mechanism and ambiguity from the design, make firm choices where compatibility had left options open, and update all ticket deliverables consistently.

**Inferred user intent:** Avoid paying long-term complexity for prototype APIs or data that have no users and ensure implementation starts from the cleanest coherent architecture.

### What I did

- Added and completed a ticket task for the full greenfield simplification audit.
- Searched the entire ticket for backwards compatibility, legacy, migration, coexistence, conversion, sibling versions, retained readers/runners, archives, and stale v1 language.
- Added a binding greenfield simplification policy to the primary guide:
  - one canonical contract package;
  - one Goja API;
  - one `rag-pipeline` adapter;
  - one process protocol and worker binary;
  - one CLI/help/example/schema/golden surface;
  - strict rejection of prototype fields;
  - no legacy IDs, aliases, dual writes, shadow reads, converters, deprecation windows, or compatibility flags.
- Fixed versioning: pipeline/study/product/execution/trace use `/v2`; each new operator starts independently at `/v1`.
- Made `rag-evaluation-system/pkg/ragcontract` the firm canonical location rather than leaving immediate extraction as an open question.
- Replaced “migration” planning with semantic extraction, one-time parity proof, destructive cutover, and deletion checklists.
- Required deletion of old JavaScript APIs, contracts, adapters, protocols, CLIs, docs, examples, declarations, golden fixtures, database objects, environment flags, and old-field decoders.
- Replaced v1/v2 coexistence testing with negative tests proving retired names and registrations are absent.
- Updated the evidence catalogue, glossary, index, task wording, implementation phases, ADRs, risks, and remaining questions.

### Why

- Compatibility scaffolding would double schema, runner, test, CLI, and documentation surfaces without protecting any production user or durable dataset.
- A greenfield design should make the desired architecture easy to see in repository structure; deleted prototypes remain available in Git history.
- Firm version and contract-location decisions are prerequisites for stable golden fixtures.
- Negative absence tests are more valuable than coexistence tests when the requirement is complete replacement.

### What worked

- The compatibility audit found concrete stale recommendations in frontmatter notes, evidence conclusions, integration tests, phase names, rag-sol2 cutover language, and an unresolved contract-placement question.
- All could be removed without changing the domain-neutral laboratory boundary or the core scientific semantics.
- The resulting implementation plan has no dual-runtime phase and no temporary public compatibility API.

### What didn't work

- The first greenfield coverage assertion searched for wording that was more specific than the guide's equivalent acceptance criterion:

  ```text
  Traceback (most recent call last):
    File "<stdin>", line 7, in <module>
  AssertionError: ['negative tests proving every retired v1 RAG API']
  ```

  The guide says `negative coverage proving every retired v1 RAG API, command, route, schema, and runner path is absent`. I corrected the assertion to check that actual wording rather than changing accurate prose to satisfy a brittle test.

### What I learned

- “No backwards compatibility” affects more than decoders: it eliminates migration utilities, deprecated aliases, dual registration, archive directories, old golden fixtures, dead database migrations, compatibility metadata, and transition documentation.
- Operator versions can still start at `/v1` while the overall DSL/IR remains `/v2`; they are independent contracts rather than compatibility branches.
- Keeping the generic `researchctl-run-export/v1` envelope is not RAG backwards compatibility—it is the active domain-neutral laboratory protocol.

### What was tricky to build

The sharp edge was distinguishing legitimate compatibility checks from backwards-compatibility scaffolding. Model/index “compatibility” validation and typed-port compatibility are current correctness concepts and remain. Old-schema readers, aliases, converters, and coexistence paths are transition mechanisms and were removed. The audit therefore could not simply delete every occurrence of the word “compatible.”

Another subtlety was preserving a one-time parity oracle without preserving the prototype. The solution is to copy the minimum deterministic fixtures into canonical tests, compare once, then delete the old execution runtime. Ticket evidence and Git history preserve rationale without shipping dormant code.

### What warrants a second pair of eyes

- Confirm that all RAG-specific SQLite tables are disposable before resetting migration history during implementation.
- Confirm that no external script outside the inspected workspaces invokes current `researchctl experiment run-rag` or old `require("rag")` methods.
- Review whether any generated documentation pipeline assumes the old TypeScript declaration names before deleting them.

### What should be done in the future

- Make the first implementation ticket a destructive contract/API cutover, not an additive v2 package.
- Include repository-wide negative searches and registration-absence tests in its acceptance criteria.
- Delete old code in the same commits that add canonical replacements; do not leave a cleanup phase indefinitely open.

### Code review instructions

- Read the primary guide's `Greenfield simplification policy` and section 21 deletion checklist.
- Search runtime source—not tickets—for retired schema names, commands, exports, routes, and database tables during implementation.
- Validate that `pkg/ragcontract` imports no Goja, provider, Bleve, SQLite, or researchctl packages.
- Run `docmgr doctor --ticket RESEARCHCTL-014 --stale-after 30` after the ticket edits.

### Technical details

The sole target surface is:

```text
rag-evaluation-system/pkg/ragcontract
rag-evaluation-system/pkg/ragmodel
rag-evaluation-system/pkg/ragcompiler
rag-evaluation-system/pkg/ragoperators
rag-evaluation-system/pkg/ragengine
rag-evaluation-system/pkg/gojamodules/rag
rag-evaluation-system/cmd/rag-worker
researchctl/pkg/ragadapter
researchctl/cmd/researchctl/cmds/rag.go
```

There are no `specv2`, `ragv2`, `labrunner/v2`, `worker-v2`, legacy, compat, or converter packages in the target.

## Step 8: Choose dependency inversion—researchctl remains fully independent

The follow-up was a design question rather than an instruction to assume a particular split. Re-evaluating the trade-offs, the cleaner architecture is dependency inversion: researchctl remains fully domain-neutral and independently buildable; the RAG-owned adapter imports researchctl's public laboratory SDK, never the reverse.

This corrects the prior intermediate recommendation that placed `pkg/ragadapter` inside researchctl. The adapter, RAG study CLI, deep validation, catalog alias handling, and worker now all live in `rag-evaluation-system`. Researchctl owns only opaque execution envelopes, generic artifact verification, generic lifecycle, and a generic process-runner protocol.

### Prompt Context

**User prompts (verbatim):**

> researchctl itself stays fully independent right? the researchctl adapter livesi n rag-evaluation-system?

> that was actually more of a question. what's the better design, do you think?

**Assistant interpretation:** Compare the dependency directions and choose the best architecture rather than merely accepting the proposed placement.

**Inferred user intent:** Preserve researchctl as a reusable research laboratory for arbitrary domains while integrating RAG without domain leakage or a special build dependency.

### What I did

- Compared a researchctl-owned adapter, a RAG-owned adapter, and a dynamic plugin boundary.
- Chose the RAG-owned adapter as the minimal clean design.
- Revised the component diagram and ownership rules.
- Moved the target adapter to `rag-evaluation-system/pkg/researchctladapter`.
- Moved study/preview commands and help to `cmd/rag-eval`.
- Replaced RAG-specific researchctl commands with an optional generic `researchctl experiment execute-spec` command.
- Generalized the process boundary to an opaque-domain `researchctl-runner-stdio/v1` protocol with generic event/trace/metric/artifact/error frames.
- Required the RAG worker to advertise `rag-pipeline/v2`, decode its own domain config, and emit a generic trace frame whose kind is `rag-query-trace.v2`.
- Assigned TTC/RAG catalog alias resolution and manifest-lineage validation to the RAG side; researchctl retains generic URI/digest/size verification.
- Updated the primary guide, glossary, evidence catalogue, index, phases, and deletion inventory.

### Why

- Dependency inversion says the specialized domain integration should depend on the generic framework.
- Researchctl can then support codesign, RAG, simulations, benchmarks, or future domains without importing any of them.
- RAG releases can evolve contract/compiler/operator versions without forcing researchctl source changes.
- Product builds can use RAG without researchctl by omitting the optional `researchctladapter` package.
- A generic process protocol is reusable for every external domain worker.

### What worked

- The existing `pkg/lab.ExecutionIdentity` already treats `domainConfig` as canonical opaque JSON, so researchctl does not need RAG structs.
- Requested measures are generic data, allowing researchctl to check required emissions without understanding RAG metrics.
- Generic trace records already have `kind` plus JSON value, allowing lossless RAG trace storage without schema imports.
- The one-way module dependency is simple: `rag-evaluation-system → researchctl`.

### What didn't work

- The prior design placed a thin adapter and RAG commands inside researchctl. Although small, that still made researchctl's module graph, releases, tests, and documentation aware of RAG. It was conceptually cleaner than duplicated schemas but not fully independent.
- A dynamic plugin system could preserve independence and mount `researchctl rag` commands, but it adds discovery, protocol, versioning, and UX complexity before there is evidence it is needed. It is deferred rather than made the baseline.

### What I learned

- The adapter's location is determined by dependency direction, not by which process owns lifecycle.
- Researchctl can own run/attempt lifecycle while the code that constructs domain identity lives entirely outside researchctl.
- Deep domain validation belongs both before submission and inside the domain worker; the generic laboratory only validates the outer envelope.
- A generic `execute-spec` command provides composition without a domain-specific researchctl command tree.

### What was tricky to build

The main subtlety was artifact resolution. Researchctl must retain custody and verify bytes, but it should not know TTC catalogs or RAG manifest schemas. The split is: the RAG compiler/adapter resolves domain aliases into ordinary `ArtifactRef` values; researchctl verifies generic URI, digest, and size and passes local resolved paths; the RAG worker validates corpus/chunk/representation/index lineage.

Another subtlety was capability negotiation. Researchctl may compare the requested opaque domain/version to a worker's advertised strings, but operator/model/filter capability validation remains RAG-side. Otherwise generic code would slowly accumulate domain vocabulary.

### What warrants a second pair of eyes

- Whether the existing researchctl public API cleanly exposes laboratory execution without importing internal SQLite packages.
- Whether the current RAG module can import researchctl's Go module without pulling unwanted commands at build time; Go package-level imports should keep product binaries lean.
- Whether a generic process runner already covers resolved artifact paths or needs a domain-neutral extension.

### What should be done in the future

- Add or extract only the missing generic process-runner/execute-spec facilities in researchctl.
- Keep all RAG CLI documentation and examples in the RAG repository.
- Consider an external command plugin only if users strongly need `researchctl rag ...` syntax.

### Code review instructions

- Verify `go list -deps` for researchctl contains no `rag-evaluation-system` package.
- Verify `rg -n 'rag|retrieval|embedding' researchctl/pkg/lab` finds no domain vocabulary outside generic string test fixtures.
- Verify the RAG adapter imports only public researchctl packages, never `internal/labsqlite`.
- Test the same generic process runner with a non-RAG echo domain.

### Technical details

Recommended invocation paths:

```text
rag-eval study run study.js --inputs inputs.json --project ...

# or explicit two-step composition
rag-eval study compile study.js --inputs inputs.json --out execution.json
researchctl experiment execute-spec execution.json --runner-command rag-worker
```

The first command uses the RAG-owned Go adapter over the researchctl SDK. The second proves the serialized boundary and keeps the researchctl CLI entirely generic.

## Step 9: Start implementation with detailed phases and a reproducible baseline

Implementation began by reopening the completed design ticket as an active execution ledger. I expanded `tasks.md` into Phase 0 plus eight implementation phases, each with explicit code, test, deletion, documentation, diary, and commit gates. The plan now contains enough granularity to check individual invariants without hiding a multi-repository rewrite behind broad phase labels.

I then established clean baselines in researchctl, rag-evaluation-system, and rag-sol2. One active-workspace API drift failure in researchctl was fixed and committed independently before the ticket documentation commit. Both Go repositories now pass `go test ./...`, and rag-sol2's ten-check deterministic playground smoke passes.

### Prompt Context

**User prompt (verbatim):** "ok, split this into detailed phases and for each phase a detailed list of tasks in the ticket tasks.md, and then implement step by step, keeping a detailed diary as you work (look at skill for the format), committing at appropriate intervals."

**Assistant interpretation:** Turn the accepted design into an executable multi-phase task ledger, begin implementation immediately, document each step in the strict diary format, and make focused validated commits rather than one large final change.

**Inferred user intent:** Produce a reviewable implementation history in which architecture decisions, code, tests, failures, destructive cleanup, and repository commits remain synchronized across researchctl, rag-evaluation-system, and rag-sol2.

**Commit (code):** `2c3e460ac530973d9c4c4fccda7d9e507885f8ad` — "workbench: pass context to REPL API"

**Commit (docs/plan):** `687eb22d18ebf8633f97bf7774b1d4b62f0efe0e` — "docs: plan RESEARCHCTL-014 implementation phases"

### What I did

- Recorded starting branches/commits:
  - researchctl `task/benchmark-cpu-inference` at `23fc3cea68edd1f975f66aa9e64ac5ea8ec2c8db`;
  - rag-evaluation-system `task/rag-eval-ttc` at `dd5141acddf31b65fdaebe44a00836c93d874b79`;
  - rag-sol2 `task/rag-eval-ttc` at `b702e17`.
- Confirmed researchctl had only the untracked RESEARCHCTL-014 ticket before implementation; RAG and rag-sol2 were clean.
- Reopened ticket/index and diary status to `active`.
- Replaced the flat task list with detailed Phase 0–8 implementation sections and preserved completed research tasks separately.
- Added 139 implementation tasks covering generic researchctl execution, canonical contracts, Goja DSL, native operators, RAG-owned adapter/CLI, sol2 parity/deletion, product runtime, and hardening/delivery.
- Captured baseline evidence in `sources/local/02-implementation-baseline.json`.
- Added `scripts/02-phase0-acceptance.sh` to validate phase headings, dependency direction, normalization determinism, targeted Go packages, and diff hygiene.
- Updated `pkg/workbench/server/server.go` for the active go-go-goja `replapi.New(ctx, ...)` signature.
- Ran:
  - researchctl `go test ./... -count=1`;
  - rag-evaluation-system `go test ./... -count=1`;
  - rag-sol2 `scripts/01-run-playground-smoke.sh`;
  - Phase 0 acceptance.
- Committed the unrelated baseline API drift fix separately.
- Checked Phase 0 tasks `p001` through `p013`.

### Why

- The implementation crosses three repositories and replaces public contracts, so broad tasks would make partial correctness and cleanup easy to miss.
- Baseline failures must be distinguished from regressions introduced by the implementation.
- Committing the workbench dependency fix separately keeps the RAG implementation history focused.
- A ticket-local acceptance script makes phase completion reproducible for another engineer.

### What worked

- rag-evaluation-system's entire Go test suite passed without changes.
- rag-sol2 rebuilt its xgoja host and passed all ten deterministic contracts, including canonical fingerprinting, exact chunk ranges, representation parent shape, cache invalidation, and source hydration.
- After the one-line context fix, researchctl's entire Go test suite passed.
- The Phase 0 acceptance script passed targeted packages and the stored normalization output remained byte-identical.
- All user-unrelated working trees remained clean.

### What didn't work

The first researchctl baseline failed because the active workspace points at a newer go-go-goja `replapi.New` signature:

```text
# github.com/go-go-golems/researchctl/pkg/workbench/server
pkg/workbench/server/server.go:76:26: cannot use factory (variable of type *engine.RuntimeFactory) as context.Context value in argument to replapi.New: *engine.RuntimeFactory does not implement context.Context (missing method Deadline)
pkg/workbench/server/server.go:76:35: cannot use resolved.Logger (variable of struct type zerolog.Logger) as *engine.RuntimeFactory value in argument to replapi.New
pkg/workbench/server/server.go:76:52: cannot use replapi.WithStore(store) (value of func type replapi.Option) as zerolog.Logger value in argument to replapi.New
```

I inspected both workspace copies of `pkg/replapi/app.go`, confirmed the active API is `New(parent context.Context, factory, logger, ...)`, passed the existing server context, reran targeted tests, then reran the full suite.

The first rag-sol2 source search included a nonexistent root README and printed:

```text
rg: README.md: No such file or directory (os error 2)
```

The ticket-local docs and scripts still provided the needed commands; the actual smoke script succeeded.

The first two Phase 0 acceptance runs exited at overly literal documentation assertions. `bash -x` showed a lowercase `researchctl` pattern did not match `Researchctl`, then an abbreviated dependency arrow did not match the full package-path arrow. I changed the first assertion to case-insensitive semantic wording and the second to the exact package relationship. No implementation behavior changed.

### What I learned

- The active root workspace, not a repository's standalone `go.mod`, determines which local API signatures compile during this implementation.
- rag-sol2 already provides a strong deterministic parity baseline even though its runtime will later be deleted.
- Phase acceptance scripts should assert semantic invariants without coupling unnecessarily to capitalization or prose formatting.
- Researchctl's existing generic lab packages and current RAG packages both pass before replacement, giving clear regression baselines.

### What was tricky to build

The task ledger had to be detailed without encoding a compatibility transition. The implementation may temporarily contain old and new code on a working branch, but every final phase gate requires destructive deletion and negative absence tests. I therefore placed old researchctl RAG deletion in the end-to-end adapter phase, after the generic runner and RAG replacement exist, while making coexistence explicitly non-terminal.

The baseline fix was also outside the RAG scope but blocked all researchctl tests. Keeping it as a one-line focused commit prevents it from contaminating later protocol commits.

### What warrants a second pair of eyes

- The Phase 1 generic process protocol should be reviewed carefully to ensure it contains no hidden RAG assumptions inherited from `pkg/rag/labrunner/process.go`.
- The 139-task implementation ledger is intentionally exhaustive; reviewers should flag tasks that duplicate the same acceptance invariant rather than silently skipping them.
- The root workspace API dependency should be considered when later running `GOWORK=off` validation.

### What should be done in the future

- Implement Phase 1's generic external-runner protocol and echo conformance worker next.
- Commit the ticket documentation/Phase 0 plan after final doctor validation.
- Keep each subsequent phase's code and docs commits focused and record their hashes in this diary.

### Code review instructions

- Review `tasks.md` for the phase order and terminal deletion gates.
- Review `sources/local/02-implementation-baseline.json` for exact starting revisions and commands.
- Run:

  ```bash
  ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/scripts/02-phase0-acceptance.sh
  go test ./... -count=1
  ```

- Review commit `2c3e460` independently; it should contain only the context argument update.

### Technical details

Phase order is:

```text
0 baseline and commit hygiene
1 generic researchctl process runner
2 canonical RAG contract/compiler
3 Go-backed JavaScript DSL
4 native operators/engine/worker
5 RAG-owned researchctl adapter and study CLI
6 rag-sol2 parity and deletion
7 product runtime
8 final destructive cleanup/hardening/delivery
```

The stored baseline explicitly records the one-way dependency requirement: `rag-evaluation-system -> researchctl`; researchctl must not import rag-evaluation-system.

## Step 10: Implement the generic external-runner boundary

Phase 1 replaced the RAG-specific process assumptions with a public, domain-neutral external-runner SDK. Researchctl can now execute an already-wrapped opaque laboratory specification through a strict NDJSON worker, verify all local inputs, retain generic observation and artifact custody, enforce terminal ordering, and preserve partial evidence without decoding any domain schema.

The slice also added the generic `experiment execute-spec` command and a non-RAG echo worker. Its tests exercise the real SQLite laboratory, required measures, canonical exports, cancellation, process failures, bounded frames, malformed frames, artifact traversal/overwrite protection, and secret-canary rejection.

### Prompt Context

**User prompt (verbatim):** (same as Step 9)

**Assistant interpretation:** Continue the accepted implementation plan sequentially by completing Phase 1, validating it comprehensively, recording failures and decisions, and committing the generic researchctl slice independently of RAG implementation.

**Inferred user intent:** Establish a trustworthy public researchctl boundary that the RAG-owned adapter can import without reaching into `internal/labsqlite` or leaking RAG vocabulary into researchctl.

**Commit (dependency):** `28d7232ee58538e6bc447bd240d59a10fd20ba4d` — "deps: align go-go-goja REPL API"

**Commit (code):** `efdfaacc159c3e3f8f13b2413099d6b919d8167f` — "lab: add generic external process runner"

### What I did

- Added `pkg/lab/processrunner` with:
  - `researchctl-runner-stdio/v1` request, hello/capability, event, trace, metric, artifact, error, and completion contracts;
  - an opaque worker attempt envelope containing the canonical generic specification;
  - verified artifact-root-relative input resolution;
  - direct argv process execution with no shell;
  - strict one-payload frame decoding and hello/terminal ordering;
  - bounded NDJSON frames, cancellation, process cleanup, and redacted stderr digest/byte diagnostics;
  - exclusive artifact creation under `runs/<run>/<attempt>/external/`;
  - configured secret-canary rejection before observations can reach the sink.
- Added strict public decoding for `lab.SpecificationRecord`.
- Added `researchctl experiment execute-spec` with explicit project, experiment, runner identity/version, argv, timeout, retry count, and secret-environment-name flags.
- Added `examples/process-runner-echo`, a non-RAG conformance worker.
- Added unit and real-laboratory integration coverage for protocol dispatch, required measures, completion, export validation, safe partial observations, malformed/unknown/oversized frames, cancellation, launch/exit failure, artifact traversal and overwrite, input digest/size/type checks, catalog rejection, and secret output.
- Updated standalone dependency resolution from go-go-goja `v0.10.1` to `v0.10.3`, matching the active REPL API and allowing `GOWORK=off` tests/lint to pass.
- Verified `pkg/lab` contains no RAG, retrieval, embedding, reranking, corpus, or chunk vocabulary in production source.
- Ran full tests, targeted race tests, vet, standalone tests, and the pinned golangci-lint version.

### Why

- The specialized RAG repository must be able to compile and submit generic specifications through public researchctl APIs while researchctl remains independently buildable.
- A hello-first strict protocol prevents a worker from emitting observations before identity, protocol, and opaque domain/version compatibility are established.
- Researchctl must verify local bytes and own artifact custody without resolving domain catalog aliases or understanding domain manifests.
- Secret scanning must happen before sink calls; rejecting after persistence would leave sensitive traces, events, metrics, artifacts, or terminal payloads in exports.
- Exclusive artifact creation prevents a second frame from overwriting bytes whose earlier digest was already persisted.

### What worked

- `go test ./... -count=1` passed with the root workspace.
- `GOWORK=off go test ./... -count=1` passed against released module dependencies.
- `go test -race ./pkg/lab/... ./internal/labsqlite ./cmd/researchctl/cmds -count=1` passed.
- `go vet ./...` passed.
- `GOWORK=off go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.2 run -v` passed with `0 issues`.
- The command-level test initialized a real lab, loaded a serialized `SpecificationRecord`, invoked a shell fixture through direct argv, satisfied a required numeric measure, completed the attempt, and returned a valid canonical export.
- The failed secret-canary integration retained the safe event emitted before failure while excluding the sensitive trace from the database and export.

### What didn't work

The first oversized-frame test unexpectedly reached JSON decoding instead of failing at the scanner limit:

```text
--- FAIL: TestRunnerRejectsOversizedFramesAndPreservesEarlierObservations (0.00s)
    runner_test.go:164: expected bounded-frame error, got PROCESS_RUNNER_DECODE_FRAME: json: cannot unmarshal number into Go value of type processrunner.Frame
```

The scanner's initial 64 KiB buffer exceeded the test's 256-byte configured maximum, so `bufio.Scanner` did not need to grow and did not enforce that smaller maximum. I capped the initial buffer at `min(64 KiB, MaxFrameBytes)`, after which the same frame failed at the intended bounded-read boundary.

The first artifact-root secret test assumed an artifact directory always exists:

```text
--- FAIL: TestGenericProcessRunnerSecretCanaryCannotEnterErrorsExportsOrArtifacts (0.01s)
    processrunner_integration_test.go:159: lstat .../artifacts: no such file or directory
```

No artifact had been accepted, so absence was the correct secure outcome. I changed the assertion to accept a nonexistent root and scan it only when present.

The first standalone lint run exposed the baseline workspace/module dependency split:

```text
pkg/workbench/server/server.go:76:26: cannot use ctx (variable of interface type context.Context) as *engine.RuntimeFactory value in argument to replapi.New
pkg/workbench/server/server.go:76:31: cannot use factory (variable of type *engine.RuntimeFactory) as zerolog.Logger value in argument to replapi.New
pkg/workbench/server/server.go:76:40: cannot use resolved.Logger (variable of struct type zerolog.Logger) as replapi.Option value in argument to replapi.New
```

The root workspace used current go-go-goja while standalone `go.mod` still pinned `v0.10.1`. Upgrading to released `v0.10.3` made both build modes agree. The installed lint binary was also `2.4.0` while `.golangci-lint-version` requires `v2.11.2`; I reran via `go run ...@v2.11.2` and received `0 issues`.

### What I learned

- `bufio.Scanner.Buffer`'s maximum is only consulted when the current buffer must grow; the initial buffer must not exceed a caller-configured smaller limit.
- The generic process boundary can remain fully typed around laboratory records while treating `domainConfig` and trace values as opaque JSON.
- Secret-safe stderr handling is insufficient by itself. Worker stdout frames need pre-persistence canary checks, including decoded artifact bytes because JSON transports them as base64.
- Standalone dependency validation is necessary in a multi-module workspace; passing workspace tests can hide an older released API in `go.mod`.
- Safe partial observations are compatible with strict terminal behavior: previously accepted evidence remains, while completion is committed only after the process exits successfully.

### What was tricky to build

The hardest invariant was terminal ordering across two systems. A worker can emit a completion frame and then exit nonzero. Calling `CompleteAttempt` immediately would make the successful terminal state irreversible before process truth was known. The runner therefore buffers completion, waits for clean process exit, and only then commits it through the laboratory sink. Error frames are similarly terminal in protocol state but become runner errors after a clean process exit.

Artifact custody had another sharp edge. `PrepareArtifactPath` validates normalization and symlink components but intentionally permits an existing regular destination. That is useful generically, but unsafe for streamed artifact frames because a duplicate name could overwrite bytes after the first digest was persisted. The process runner now opens with `O_CREATE|O_EXCL` and removes newly written bytes if sink verification fails.

Secret handling required inspecting semantic frame strings after JSON decoding and artifact bytes after base64 decoding. Searching raw NDJSON alone would miss escaped strings and encoded binary payloads. The configured canary guard walks the decoded frame and separately scans artifact data before dispatch.

### What warrants a second pair of eyes

- Review whether inherited environment should remain the command default or whether a later hardening ticket should introduce an explicit environment allowlist. The current `--secret-env` names mark inherited values that must not appear in output, but do not sandbox the process.
- Review the inline artifact-frame model and 32 MiB frame default before large product artifacts; the intended alternative is for domain workers to emit compact artifacts or a future separately verified staging mechanism, not unbounded frames.
- Confirm that buffering a terminal completion until clean process exit matches every future worker's shutdown behavior.
- Review whether `ErrorFrame.Retryable` should become a generic lifecycle policy input; Phase 1 preserves it as worker evidence while researchctl's current `MaxAttempts` behavior remains authoritative.

### What should be done in the future

- Implement Phase 2's canonical RAG v2 contract and compiler in `rag-evaluation-system` using only public researchctl types at the later adapter boundary.
- Add stronger process sandboxing/resource controls in the separate untrusted-worker ticket rather than coupling them to the protocol.
- Consider a streamed/file-staging artifact extension only after real artifact-size evidence shows inline bounded frames are insufficient.

### Code review instructions

- Start with `pkg/lab/processrunner/types.go`, then inspect `resolver.go` and `runner.go` in protocol order.
- Review `internal/labsqlite/processrunner_integration_test.go` to see required-measure, export, partial-evidence, and secret persistence behavior through the real lab.
- Review `cmd/researchctl/cmds/external_experiment.go` for the public serialized command boundary.
- Validate with:

  ```bash
  go test ./... -count=1
  go test -race ./pkg/lab/... ./internal/labsqlite ./cmd/researchctl/cmds -count=1
  go vet ./...
  GOWORK=off go test ./... -count=1
  GOWORK=off go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.11.2 run -v
  rg -n -i '\b(rag|retriev|embedd|rerank|corpus|chunk)\b' pkg/lab --glob '!**/*_test.go'
  ```

### Technical details

The worker receives one canonical JSON request on stdin and emits one strict JSON object per stdout line. The first frame must be `hello`; exactly one payload matching `type` is allowed; `complete` or `error` is terminal; no frame may follow either. The runner compares protocol version, runner name/resolved version, and requested opaque domain/schema version before accepting observations.

Local input references are resolved only beneath the laboratory artifact root and verified for regular-file type, optional size, and digest. Catalog aliases fail explicitly because domain adapters must resolve them before submission. Logical inputs without a URI remain data-only references.

## Step 11: Implement the canonical RAG v2 contract and compiler

Phase 2 replaced the canonical `pkg/ragcontract` surface in place with dependency-free v2 data contracts and added the pure `pkg/ragcompiler` normalization/target layer. The compiler now turns typed authoring-level pipeline values into deterministic, typed, topologically ordered IR; expands recipes and study matrices; validates port and semantic safety; and emits product plans or ten uniquely identified rag-sol2 study cells without importing researchctl or executing a provider.

The old v1 observation path still compiles only because its DTOs were moved into the explicitly disposable `pkg/raglab` prototype package. Nothing outside `ragcontract` and `ragcompiler` imports the canonical package yet; Phase 3 can therefore cut over `require("rag")` directly rather than maintaining dual canonical contracts.

### Prompt Context

**User prompt (verbatim):** "go ahead. do phase 2"

**Assistant interpretation:** Implement every Phase 2 task from the RESEARCHCTL-014 ledger, validate the canonical contracts/compiler comprehensively, preserve repository buildability without adding compatibility aliases, record the work in the strict diary, and commit it in focused slices.

**Inferred user intent:** Move from architecture documentation to a stable, testable semantic foundation that the Go-backed JavaScript DSL, native engine, product runtime, and researchctl adapter can all share.

**Commit (prototype isolation):** `66710105a78b2226749ff6de340461934f643f99` — "raglab: isolate disposable v1 wire types"

**Commit (code):** `ba8f0e97dc56cf9238478f2178e726426f39900b` — "rag: add canonical v2 contract and compiler"

### What I did

- Replaced `pkg/ragcontract` with the sole canonical v2 contract family:
  - `rag-pipeline-ir/v2`;
  - `rag-product-plan/v2`;
  - `rag-study/v2`;
  - `rag-pipeline-execution/v2`;
  - `rag-query-trace/v2`.
- Defined typed ports, operator references, input bindings, deterministic nodes, output refs, seed policy, artifact/model/dataset bindings, measures, variants, factors, cells, and product policies.
- Defined immutable corpus, unit, chunk, representation, embedding, index, evaluation, model, and prompt manifests with parent digests and producing operator/config lineage.
- Defined unit, chunk, representation, derivation, and embedding records; representation, collapse, and evidence identities are separate types and trace fields.
- Added full query traces for operators, channel hits, channel-local/final collapse groups, fusion contributions, hydration candidates, reranking, generation, results, relevance, timing, usage/cost, and failures.
- Added strict unknown-field/trailing-value decoders, canonical JSON/digests, structural validation reports, stable issue codes/paths, manifest-lineage validation, and five JSON Schema documents.
- Added `pkg/ragcompiler` with:
  - a versioned native operator registry and typed port definitions;
  - operator-specific config field rejection and default expansion;
  - recipe expansion into parallel representation operators plus an ordinary merge node;
  - cycle detection, typed source/destination port checks, semantic node IDs, collision detection, and stable topological ordering;
  - unsafe generated-question multiplicity rejection unless a channel-local parent collapse consumes the channel;
  - weighted-RRF, collapse, binding, measure, and target validation;
  - product-plan compilation with exact artifact binding requirements;
  - lexical variant/factor expansion, config overrides, selected per-cell bindings, stable cell IDs, replicate counts, and pure requested-measure derivation;
  - semantic identity helpers that exclude display metadata.
- Modeled rag-sol2's five variants (`raw`, `summary`, `raw-summary`, `raw-question`, `all`) over frozen raw/summary/question representation inputs and crossed them with chunk/unit final collapse to produce ten unique cells.
- Added schema, IR, product, study, matrix-cell, trace, and identity goldens plus strict decoder, manifest, malformed graph, cycle, port, config, collapse safety, idempotence, display identity, ordering, recipe, property, and fuzz tests.
- Isolated the disposable v1 `raglab` wire DTOs under names prefixed `Prototype` so the old worker/tests remain buildable without owning or importing `pkg/ragcontract`.
- Added ticket-local `scripts/03-phase2-acceptance.sh`.

### Why

- Every later layer needs one normalized semantic language; allowing Goja builders, workers, or product APIs to invent defaults would create identity drift.
- Generated summaries/questions are retrieval representations, while hydration returns source evidence. Separate identity types make it impossible to describe a generated match as the cited source accidentally.
- Study factors must expand before researchctl runs so a cell has one immutable domain configuration while replicate run IDs remain fresh laboratory identities.
- The old worker had to remain compilable between phases, but retaining v1 names in the canonical package would create exactly the compatibility surface the design forbids. Moving those DTOs into the prototype package isolates rather than aliases them.
- Product plans require exact bindings; study bundles may provide a shared binding pool, but each expanded execution includes only the artifacts its variant consumes.

### What worked

- The five variants × two collapse targets produce exactly ten distinct `sha256:` cell identities in lexical variant/factor order.
- Repeated golden execution (`go test ./pkg/ragcompiler -run TestV2Goldens -count=20`) remained deterministic.
- Normalization is idempotent after canonical sibling ordering by normalized node ID.
- Display names/notes do not change study or product semantic identity.
- Frozen summary/question representation sets are explicit artifact inputs with manifest digests; raw representations are derived from source chunks.
- Recipe expansion leaves no `representations.compose/v1` node in normalized IR and produces ordinary parallel representation nodes plus `representations.merge/v1`.
- `go test ./... -count=1`, targeted race tests, `go vet`, standalone `GOWORK=off` tests, pinned golangci-lint `v2.12.2`, repository pre-commit tests, full lint, and glazed-lint all passed.
- Production imports for `pkg/ragcontract` are limited to Go standard-library data/encoding/hash utilities; no Goja, Bleve, provider, SQLite, filesystem runtime, or researchctl package is present.

### What didn't work

The first generated prototype DTO pass renamed type names by textual substitution and accidentally renamed two fields as well. Compilation reported:

```text
pkg/raglab/export.go:57:58: unknown field Representation in struct literal of type PrototypeChannel
pkg/raglab/observer.go:173:154: unknown field Channel in struct literal of type PrototypeHit
```

I restored the wire field names while retaining prefixed type names, then reran the old package/worker tests.

The first compact `targets.go` draft had an extra brace in `applyOverrides`:

```text
pkg/ragcompiler/targets.go:36:699: expected declaration, found 'return'
pkg/ragcompiler/targets.go:37:77: expected declaration, found 'if'
```

I rewrote that function as explicit structured Go rather than debugging compressed one-line control flow.

The first idempotence test exposed unstable sibling ordering. The initial normalization used authoring IDs to select topologically ready siblings, while the second used generated semantic IDs:

```text
--- FAIL: TestNormalizeIsIdempotentAndExpandsDefaults
    compiler_test.go:25: not idempotent:
```

Node identities were already stable; only sibling order changed. I added a second stable topological ordering after semantic IDs are known, using those normalized IDs as the tie-break required by the design.

A full suite run later found nondeterministic raw study goldens because a test helper converted input maps to slices without sorting:

```text
--- FAIL: TestV2Goldens
    golden_test.go:34: golden mismatch testdata/study.golden.json
```

I sorted helper bindings by port before constructing nodes, regenerated once, then ran the golden test repeatedly.

The first prototype-isolation commit was rejected by the repository hook's full lint:

```text
pkg/raglab/observer.go:132:70: S1016: should convert candidate (type rerankingCandidateTrace) to PrototypeRerankingCandidate instead of using struct literal
```

The structures are intentionally identical, so I used the direct conversion and reran the commit hook successfully.

The first canonical commit was rejected after Biome reformatted staged JSON goldens, while the Go golden test compared formatting bytes:

```text
--- FAIL: TestV2Goldens
    golden_test.go:34: golden mismatch testdata/matrix-cells.golden.json
```

The semantic JSON was unchanged. I changed golden assertions to canonicalize stored and generated JSON before comparison, preserving exact value/order semantics without conflicting with the repository's required JSON formatter. The second commit attempt passed all hooks.

### What I learned

- Deterministic node identity and deterministic node-list order are related but separate invariants; a final normalized-ID topological pass is required for idempotence.
- A study-wide binding pool should not be copied wholesale into every execution. Selecting bindings by normalized pipeline slots prevents unused summary/question artifacts from contaminating raw-cell identity.
- Formatting-sensitive JSON goldens are inappropriate in a repository that automatically formats JSON. Canonical semantic comparison still catches every contract value change.
- Recipe expansion for representation composition is parallel, not sequential: raw, summary, and question operators consume the same chunk set, then merge their representation sets.
- Keeping prototype DTOs buildable does not require a canonical compatibility layer; they can remain explicitly local to the package scheduled for deletion.

### What was tricky to build

The central difficulty was deriving node IDs while references still use authoring aliases. The compiler first validates and topologically orders aliases, then normalizes each operator config, resolves upstream aliases to already-derived semantic IDs, and hashes operator/config/input/order semantics. Once all IDs exist, it performs another topological ordering with normalized IDs as tie-breaks and rewrites outputs. Duplicate semantic nodes are rejected rather than silently merged.

Study identity required a second distinction. Factor overrides refer to authoring node aliases, so hashing a partially normalized study would leave stale override references. The identity helper instead expands the study fully and hashes the resulting normalized cells plus acceptance policy. Display and variant metadata never enter that value, while replicates remain study-level orchestration metadata and do not enter individual execution cell IDs.

The greenfield cutover also created a sequencing problem: rewriting `ragcontract` would break the current v1 worker and tests before Phase 3 replaces their authoring path. The solution was not aliases or dual canonical readers. It was to move the exact disposable DTO definitions into `pkg/raglab` under unmistakable `Prototype*` names and remove every v1 import of `pkg/ragcontract`.

### What warrants a second pair of eyes

- Review `pkg/ragcompiler/registry.go` operator port/config declarations before Phase 3 exposes factories; those declarations become the semantic link between DSL descriptors and normalized IR.
- Review whether `Order` should remain identity-affecting for all nodes or only channel-like nodes. It currently preserves author-visible execution/trace ordering explicitly.
- Review the five JSON Schemas. Go strict decoders and compiler validation are authoritative; schemas intentionally describe the wire shape but do not yet duplicate every semantic invariant.
- Review whether the initial inline `json.RawMessage` config envelopes should later be replaced with exported per-operator config structs. The registry already rejects unknown fields and supplies defaults, but Phase 4 operator implementations will benefit from named typed configs.
- Confirm that the shared study binding pool plus per-cell selected bindings is the intended artifact identity model for materialized multi-representation studies.

### What should be done in the future

- Phase 3 should replace `require("rag")` in place with Go-backed descriptors/builders over `ragcompiler`; do not expose direct construction of `ragcontract.Node` to JavaScript.
- Phase 3 should generate TypeScript declarations from the actual factory/builder surface and prove no Goja function survives compilation.
- Phase 4 should bind each registered operator to named config codecs and native execution factories without moving defaults into runtime code.
- Delete `pkg/raglab/prototype_wire.go` together with the rest of `pkg/raglab` when the replacement worker/adapter path is complete.

### Code review instructions

- Start with `pkg/ragcontract/types.go`, `records.go`, `manifests.go`, and `trace.go` to review wire ownership.
- Continue with `pkg/ragcompiler/registry.go`, `normalize.go`, `semantics.go`, and `targets.go` in that order.
- Review `pkg/ragcompiler/compiler_test.go` for graph and study invariants and `testdata/identities.golden.json` for the ten stable cells.
- Treat `pkg/raglab/prototype_wire.go` as deletion-only scaffolding, not an extension point.
- Validate with:

  ```bash
  go test ./... -count=1
  go test -race ./pkg/ragcontract ./pkg/ragcompiler -count=1
  go vet ./pkg/ragcontract ./pkg/ragcompiler
  GOWORK=off go test ./pkg/ragcontract ./pkg/ragcompiler -count=1
  GOWORK=off go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2 run ./pkg/ragcontract ./pkg/ragcompiler
  go test ./pkg/ragcompiler -run TestV2Goldens -count=20
  ```

### Technical details

The committed identity golden records pipeline ID `sha256:858d1cba418eaf519fa62ea2e2161f31a0a51d827df90f1539ae3471fd5d2061`, product ID `sha256:3f329690c85d23d1cbc1b1b83aaa6a58624fb02fc10b9dae06375f293859d7f5`, and study ID `sha256:0cb9dcd1a46e4964301959a8c9ff0e5d9e4d4f7a391e1d71a15a9d502a1b9350`. The ten cell IDs are stored in lexical variant/factor order in `pkg/ragcompiler/testdata/identities.golden.json`; the formatted file SHA-256 is `942ee5c6eb9d0135eb9ad0332e052a03899aaed9ea5425cf1aac6452a6b1bbf3`.

`ragcontract` production imports are exactly: `bytes`, `crypto/sha256`, `encoding/hex`, `encoding/json`, `fmt`, `io`, `regexp`, `sort`, and `strings`.

## Step 12: Replace `require("rag")` with the pure Go-backed v2 DSL

Phase 3 destructively replaced the v1 JavaScript experiment API under the existing `require("rag")` name. The new surface creates Go-owned descriptors, fragments, pipelines, query plans, products, studies, variants, and factor references; executes configurator lambdas immediately; and compiles only data through `pkg/ragmodel` and `pkg/ragcompiler`.

The implementation also added precise TypeScript declarations, xgoja provider validation/build fixtures, byte-equivalence tests between JavaScript and pure Go authoring, five runnable examples, and explicit negative coverage for every retired v1 lifecycle/export/descriptor name. No JavaScript authoring call opens an artifact, database, provider, index, network connection, or researchctl lifecycle.

### Prompt Context

**User prompt (verbatim):** "phase 3"

**Assistant interpretation:** Implement and close all Phase 3 tasks: pure Go authoring state, the in-place Goja v2 API cutover, TypeScript/provider packaging, parity and negative tests, examples, validation, diary, and focused commits.

**Inferred user intent:** Make the accepted v2 design usable from JavaScript without reintroducing runtime authority or compatibility baggage, while preserving one canonical semantic compiler shared with future product and study execution.

**Commit (pure authoring model):** `4d50083850069fc9c6a2404c07599130b4125ef6` — "rag: add pure v2 authoring model"

**Commit (Goja DSL cutover):** `f6d93b51d23ba6abdc2182d3735582fb1ce3733d` — "rag: replace JavaScript authoring API with v2"

### What I did

- Added dependency-light `pkg/ragmodel` with typed immutable descriptors/configs and pure builders for:
  - corpus inputs, unitizers, transcript unitizers, chunkers;
  - raw/summary/question representation composition;
  - embedding/index/retrieval/collapse/fusion/hydration/reranking/generation operators;
  - pipelines, fragments, query plans, request/response/runtime contracts;
  - products, studies, variants, factors, measures, invariants, explanations, and previews.
- Extended the compiler so factor references such as `{ "$factor": "collapse" }` resolve recursively inside every variant node before normalization. This supports a different number of channel-collapse nodes per variant without invalid global node overrides.
- Extended representation recipe expansion so generated question descriptors can depend explicitly on an earlier named summary representation.
- Extended product plans with canonical request/response contracts and max-concurrency runtime policy.
- Rewrote `pkg/gojamodules/rag/module.go` in place:
  - module version is now `v2`;
  - descriptors and all major authoring values use runtime-private `goja.Symbol` references;
  - nested configurators execute synchronously and are never retained;
  - module factories are namespaced as designed, including `rag.transcript.units.agentsViewRuns()`;
  - fluent pipeline/query/product/study/variant/factor/metric/invariant/request/response/runtime builders delegate to pure Go state;
  - terminals are limited to `validate`, `explain`, `compileProduct`, `compileStudy`, and `preview`.
- Replaced TypeScript declarations with named config/descriptor/builder/target types and recursive JSON value types. The declarations contain no semantic `any` map.
- Updated the xgoja provider tests and added `examples/xgoja/rag-v2/xgoja.yaml`.
- Deleted the old `examples/rag-lab-js` v1 examples and added runnable v2 examples for product compilation, five-variant study compilation, immediate fragments, explain, and preview.
- Added runtime and pure-service tests for:
  - `engine.New()`/native registry `require("rag")` loading;
  - runtime/TypeScript top-level export parity;
  - hidden non-enumerable symbols;
  - immediate callback execution and callback-error propagation;
  - product and study compilation;
  - ten-cell study/preview behavior;
  - JavaScript versus pure-Go byte-identical product and study DTOs;
  - factor resolution;
  - missing input/target rejection;
  - runnable examples;
  - retired API/descriptor absence.
- Ran xgoja doctor, DTS generation, and a full generated-host build.
- Added `scripts/04-phase3-acceptance.sh` and made Phase 2 acceptance use an ancestor check so it remains valid after later phases.

### Why

- JavaScript must remain a composition grammar, not an execution environment. Moving all mutable authoring state into pure Go ensures provider calls and lifecycle operations have nowhere to hide in builder methods.
- Runtime-private symbols make typed values unforgeable through ordinary object literals and keep pointers out of `Object.keys`, JSON, normalized IR, exports, and workers.
- Immediate callback execution allows readable nested fluent configuration while satisfying the hard boundary that no function, closure, bytecode, source, or Goja value crosses compilation.
- A pure Go model makes JavaScript-versus-Go byte equivalence testable and gives product/CLI code a non-Goja authoring path.
- Resolving factor references in compiler configs is more coherent than global override lists when five variants contain different channel counts.

### What worked

- `require("rag")` now exposes the same module name with only the v2 API and `version === "v2"`.
- Five variants crossed with chunk/unit collapse compile and preview correctly; factor placeholders do not survive execution specifications.
- `Object.keys(fragment)` is empty while the fragment remains usable by `.use(fragment)`.
- Product and study targets authored independently in JavaScript and pure Go canonicalize to byte-identical JSON values.
- Runtime/TypeScript parity tests cover every enumerable top-level export.
- All five checked-in examples execute in a Goja runtime with the native module registered.
- `xgoja doctor`, `xgoja gen-dts`, and `xgoja build` succeeded for the new provider fixture.
- Full repository tests, standalone tests, targeted race tests, vet, glazed-lint, and pinned golangci-lint `v2.12.2` passed.
- Import inspection shows `pkg/ragmodel` depends only on JSON/format/sort plus `ragcontract` and `ragcompiler`; it imports no I/O, network, provider, index engine, SQLite, or researchctl package.

### What didn't work

After the module was replaced, the old tests failed exactly because they still expected the removed v1 API:

```text
--- FAIL: TestModuleExportsPureResearchctlSpecification
    module_test.go:34: pure export failed: TypeError: Object has no member 'experiment'
--- FAIL: TestEngineRegistrarCanRequirePureRagModule
    module_test.go:114: exports = map[string]interface {}{"experiment":"undefined", "open":"undefined", "version":"v2"}
```

I replaced those tests rather than adding aliases. New negative tests require `experiment`, `artifact`, `grade`, `open`, `exportSpecification`, `rawChunks`, `summaries`, and `questions` to remain absent.

The first authoring-builder constructor edit introduced extra closing braces:

```text
pkg/ragmodel/builders.go:30:2: expected declaration, found 'if'
pkg/ragmodel/builders.go:176:6: expected '(', found NewProduct
pkg/ragmodel/builders.go:301:6: expected '(', found NewStudy
```

I rewrote the constructors as ordinary multiline functions and formatted before continuing.

The first five-variant study run resolved factor references only for final collapse, leaving channel-local collapse scopes as objects:

```text
GoError: variant all: RAG_V2_COLLAPSE_SCOPE at $.nodes[channel.001.collapse].config.scope: scope must be chunk or unit
```

Global override lists cannot name a variable number of per-variant channel nodes safely. I changed study expansion to recursively replace typed `$factor` references in every node config using the selected factor value before normalization. Explicit overrides remain supported.

The first runnable-example test used `RunScript` directly, where top-level CommonJS `module` is not defined:

```text
ReferenceError: module is not defined at ../../../examples/rag-v2/01-product.js:13:1
```

The relative `require()` loader worked; only the top-level test harness lacked the CommonJS export object. I initialized `const module = { exports: {} }` before each script, matching the generated runner's module wrapper.

Attempting to query the xgoja version with a conventional flag failed:

```text
Error: unknown flag: --version
```

This did not block validation. I used the installed help/commands directly and successfully ran doctor, DTS generation, and build.

### What I learned

- Runtime-private Goja symbols are the cleanest hidden-reference mechanism: unlike string sentinel fields, they are absent from ordinary enumeration/JSON and are unique per runtime.
- Callback immediacy is best tested with a counter and compiled JSON inspection, not inferred from implementation structure.
- Factor references are a compiler substitution concern, not a study-wide node-override concern, when variant graph shapes differ.
- JSON golden tests and cross-language parity tests serve different purposes: goldens freeze contract evolution, while JS/Go parity proves both authoring frontends reach the same semantic value.
- xgoja provider registration, DTS generation, and generated-host compilation catch packaging failures that direct `require()` unit tests cannot.

### What was tricky to build

The most subtle boundary was nested descriptor composition. A structured-summary factory receives a Go-backed generation descriptor through a JavaScript options object. Generic JSON decoding would discard its private symbol, so the adapter explicitly extracts and type-checks the descriptor before decoding its pure generation config. The resulting representation descriptor is still ordinary Go data.

Representation recipe expansion also needed dependency-aware parallelism. Raw and summary operators consume chunks in parallel, while synthetic questions may name an earlier summary as `from`. The compiler now tracks named representation outputs, adds the explicit source edge, merges all outputs through an ordinary registered node, and rejects unknown/later dependencies.

The study DSL's `query(ctx => ...)` callback is executed immediately with a Go-backed factor context. `ctx.factor("collapse")` creates a typed hidden factor reference, which serializes only as a data placeholder in authoring config and is replaced before normalized IR. No callback is retained for later cells.

### What warrants a second pair of eyes

- Review the public TypeScript naming and config fields before Phase 4 operator codecs make them costly to change.
- Review whether top-level `rag.variant(...)` should gain direct `.use()` integration in the variants collection; it is currently a typed standalone authoring value while `variants.add(...)` is the primary study grammar.
- Review whether product request/response contracts need additional field types before product runtime implementation.
- Review generated representation dependency semantics in `representations.compose`: current dependencies are explicit by prior descriptor name and intentionally reject forward references.
- Review whether `validate(study)` should eventually perform a dry expansion using placeholder bindings; currently deep binding/manifest validation remains in `compileStudy` as intended.

### What should be done in the future

- Phase 4 should connect the existing semantic operator registry to typed native implementations and runtime codecs without adding defaults outside the compiler.
- Phase 4 should execute the normalized representation dependency edges and emit trace/derivation evidence matching the v2 contracts.
- Later CLI work should load these pure authoring scripts through the same safe module selection and pass explicit immutable bindings.
- Delete the isolated `Prototype*` v1 DTOs when the new worker replaces `pkg/raglab`.

### Code review instructions

- Start with `pkg/ragmodel/descriptors.go`, `builders.go`, `compile.go`, and `validation.go`.
- Then review `pkg/gojamodules/rag/module.go` for adapter-only responsibilities and private symbol handling.
- Compare `typescript.go` to the runtime parity test and generated DTS.
- Run:

  ```bash
  go test ./... -count=1
  go test -race ./pkg/ragmodel ./pkg/gojamodules/rag ./pkg/xgoja/providers/rag ./pkg/ragcompiler ./pkg/ragcontract -count=1
  GOWORK=off go test ./pkg/ragmodel ./pkg/gojamodules/rag ./pkg/xgoja/providers/rag ./pkg/ragcompiler ./pkg/ragcontract -count=1
  go vet ./pkg/ragmodel ./pkg/gojamodules/rag ./pkg/xgoja/providers/rag ./pkg/ragcompiler ./pkg/ragcontract
  xgoja doctor -f examples/xgoja/rag-v2/xgoja.yaml
  xgoja gen-dts -f examples/xgoja/rag-v2/xgoja.yaml --out /tmp/rag-v2.d.ts
  xgoja build -f examples/xgoja/rag-v2/xgoja.yaml
  ```

### Technical details

The top-level v2 module exports are `pipeline`, `fragment`, `queryPlan`, `product`, `study`, `variant`, `validate`, `explain`, `compileProduct`, `compileStudy`, `preview`, `inputs`, `units`, `transcript`, `chunks`, `representations`, `embeddings`, `indexes`, `retrieve`, `collapse`, `fusion`, `hydration`, `rerank`, `generation`, `metrics`, `datasets`, `recipes`, and `version`.

The generated xgoja binary was written to `dist/rag-v2-authoring` (ignored build output). The DTS acceptance output contains `export function pipeline(...)` and `export const version: "v2"`.

## Step 13: Implement native RAG operators, execution, observations, and worker

Phase 4 connected the canonical compiler registry to native Go implementations and added the first authoritative v2 execution path. The new engine executes normalized plans topologically, validates canonical pipeline and cell identities, materializes lineage-bearing artifacts, emits query traces and requested metrics, preserves partial failure evidence, and supports cancellation without moving RAG semantics into researchctl.

The replacement `cmd/rag-worker` speaks only `researchctl-runner-stdio/v1`, advertises only `rag-pipeline/v2`, and streams generic event, trace, metric, artifact, completion, or error frames. The validated vertical slice executes raw transcript records through exact-range chunking, raw representation materialization, Bleve BM25 retrieval, channel-local collapse, weighted RRF, final collapse, source hydration, unit relevance evaluation, and v2 tracing; provider interfaces and strict manifest resolution cover generated representations, embeddings, vector retrieval, reranking, and grounded answer generation.

### Prompt Context

**User prompt (verbatim):** "phase 4"

**Assistant interpretation:** Implement and close the Phase 4 operator, engine, observation, fixture, worker, validation, performance, and documentation tasks from the RESEARCHCTL-014 ledger.

**Inferred user intent:** Replace design-only runtime semantics with one tested RAG-owned native executor and generic-protocol worker that later product/study adapters can invoke without compromising researchctl's domain neutrality.

**Commit (code):** `ede0374080ea9643f2ea2ab9b2ab6ae0a00ed5d9` — "rag: add native v2 execution engine and worker"

### What I did

- Added `pkg/ragoperators` with a duplicate-safe versioned runtime registry and parity checks against every non-recipe compiler definition.
- Added compiler-owned capability, resource, and observation-schema metadata while retaining all semantic defaults in `pkg/ragcompiler`.
- Implemented identity, individual-turn, and agents-view-run unitization plus Unicode-safe recursive/identity chunking with exact source-local byte ranges, rune ranges, citations, and deterministic identities.
- Implemented raw, structured-summary, synthetic-question, merge, embedding, Bleve index, BM25/vector retrieval, parent/final collapse, weighted RRF, hydration, reranking, grounded generation, and evaluation operators.
- Added strict model/prompt manifest resolution, output-schema validation, generated-question multiplicity identities, derivation parent/source lineage, content-addressed generation caching, embedding order/dimension/finite-value/normalization checks, exact reranker policy validation, timeouts, and no-fallback failures.
- Materialized immutable unit, chunk, representation, embedding, and index artifacts with v2 manifests, parent digests, producing operator/config metadata, and deterministic content digests.
- Preserved representation identity, collapse identity, and hydrated source-evidence identity separately throughout channel traces, collapse groups, fusion contributions, hydration decisions, matched-representation results, citations, and generation traces.
- Added `pkg/ragengine` with canonical-plan/cell revalidation, topological input/output checks, context cancellation, partial traces/failures, observer streaming, authoritative artifacts, requested measures, timing, usage/cost, and raw-BM25 smoke budgets.
- Added `cmd/rag-worker`, immediate hello negotiation, signal cancellation, strict domain/execution decoding, resolved corpus/dataset loading, streamed generic frames, terminal completion/error behavior, and executable subprocess integration tests.
- Added unit, property-style, fuzz, in-process, subprocess, malformed-plan, cancellation, generated-failure, cache, lineage, tie, missing-channel, representation-isolation, vector, and resource-budget tests.
- Added ticket-local `scripts/05-phase4-acceptance.sh` and completed tasks `p401` through `p419`.

### Why

- The compiler registry is the semantic authority, but a useful plan needs exact native factories, provider/resource requirements, and observation contracts bound to the same versioned IDs.
- Synthetic summaries and questions must remain retrieval representations. Materialized derivation records and final source hydration prevent generated text from becoming cited evidence.
- Channel-local parent collapse must occur before fusion so multiple generated questions for one unit contribute one channel vote, not accidental multiplicity weight.
- Provider behavior cannot silently degrade. Missing manifests, schema validators, providers, reranker scores, lineage, citations, channels, or runtime outputs now fail explicitly.
- The worker deliberately duplicates only the public JSON wire shape; importing researchctl would reverse the accepted dependency direction.

### What worked

- The raw BM25 plan executes end to end in process and as a built subprocess worker, emitting hello, events, v2 traces, metrics, artifacts, and completion.
- Runtime registry coverage proves every non-recipe compiler operator has a native factory plus capabilities, resources, and observation schemas.
- Generated questions retain unique identities even for repeated text and record both parent representation IDs and source record IDs.
- Unit/chunk/representation/embedding/index manifests pass parent/production validation in real engine flows.
- Representation-kind filtering prevents raw/summary/question leakage across retrieval channels; deterministic score ties resolve by stable IDs.
- Fusion preserves one contribution per collapsed channel while retaining all matched representations for trace explanation.
- Full repository tests and standalone `GOWORK=off` tests passed, as did targeted race tests, `go vet`, pinned golangci-lint `v2.12.2`, glazed-lint, and the repository pre-commit hook.
- `scripts/05-phase4-acceptance.sh` passed completely.

### What didn't work

The first exact-range reconstruction test exposed that agents-view units inserted synthetic newlines that did not belong to any source record:

```text
--- FAIL: TestAgentsViewRunsAndUnicodeChunkRanges
    operators_test.go:119: rebuilt="ta" chunk="ta\n" ranges=[]ragcontract.SourceRange{...}
```

I removed synthetic separators from canonical unit text so every chunk byte is attributable to explicit source ranges.

The first lint run caught a local named after Go's predeclared `copy` and a dead helper:

```text
pkg/ragoperators/rank.go:131:5: variable copy has same name as predeclared identifier (predeclared)
pkg/ragoperators/registry.go:51:6: type baseOperator is unused (unused)
pkg/ragoperators/registry.go:53:23: func baseOperator.Ref is unused (unused)
```

I renamed the clone variable, removed the unused abstraction, and reran the pinned linter to zero issues.

When abstention propagation was added to generation results, the answer value had not yet gained the matching field:

```text
pkg/ragoperators/rank.go:341:116: unknown field Abstained in struct literal of type Answer
```

I added the explicit answer field and kept abstention as a versioned requested observation rather than inferring it from empty text.

The first generation lineage assertion expected `source`, while the deterministic fixture deliberately names the record `source-c`:

```text
lineage=&ragcontract.DerivationRef{... SourceRecordIDs:[]string{"source-c"} ...}
```

I corrected the assertion; the runtime lineage was right.

The first richer generation/evidence trace draft used nonexistent convenience fields on `EvidenceIdentity`:

```text
pkg/ragoperators/rank.go:366:53: unknown field SourceID in struct literal of type ragcontract.EvidenceIdentity
pkg/ragoperators/rank.go:366:100: unknown field UnitID in struct literal of type ragcontract.EvidenceIdentity
```

I retained the contract's intended shape: chunk/digest/citation in evidence identity, with unit identity represented separately by collapse identity.

An overbroad final frontmatter loop also attempted to validate docmgr's generated ledger files, which intentionally have no YAML frontmatter:

```text
Problem: frontmatter delimiters '---' not found
File: .../tasks.md
Problem: frontmatter delimiters '---' not found
File: .../changelog.md
```

This was a validation-command mistake, not document corruption. `docmgr doctor --ticket RESEARCHCTL-014 --stale-after 30` passed all checks, and focused validation of the index, diary, design, glossary, and evidence documents passed.

### What I learned

- Exact lineage means canonical materialized text cannot contain unowned separator bytes; display formatting belongs outside evidence identity.
- A runtime artifact's content digest and its manifest metadata must be separated to avoid circular self-hashing.
- The compiler definition and runtime factory registries need explicit parity tests; otherwise valid authoring operators can survive normalization but fail only at execution.
- Generated multiplicity and parent-vote multiplicity are different: generated records keep unique ordinal identities, then channel-local collapse deliberately reduces their vote count.
- Query traces need both selected source evidence and all matched representation/channel identities to explain why a source was returned.

### What was tricky to build

The execution graph combines materialization and query operators in one normalized DAG. The engine resolves every input from typed node ports, validates every declared output, streams auxiliary artifacts without treating them as semantic ports, and closes transient Bleve indexes after each query. Artifact names include query identity so researchctl's exclusive artifact custody cannot observe overwrite collisions.

Manifest lineage also required preserving the producing set digest on runtime values without including that pointer in the hashed artifact bytes. Operators hash the records first, build the manifest with parent digests and production metadata, then annotate in-memory records for downstream parent linkage. Merge/index manifests deduplicate and deterministically order multiple parent sets with unique parent roles.

Reranking needed an uncompromising boundary: model manifest tokenization/truncation must equal node config, candidate scores must be complete and unique, timeout is context-enforced, and no identity fallback is possible. The trace records model digest, input template, policies, candidate/result windows, timeout, before/after ranks, and both retrieval and reranker scores.

### What warrants a second pair of eyes

- Review `pkg/ragoperators/index.go` for Bleve mapping/scoring behavior and the in-memory vector scan before freezing larger parity fixtures.
- Review materialization frequency: the current complete DAG executes preparation/index nodes per query. Content caches avoid repeated generation, but Phase 5/8 performance work should decide whether preparation becomes an explicitly shared execution stage.
- Review the generic evaluator operator versus the engine's requested-measure evaluation path; both use the same pure evaluator functions, while the current compiler emits requested measures rather than an evaluation node.
- Review provider production implementations when added; Phase 4 defines strict interfaces and fake-backed tests but intentionally does not select real model endpoints.
- Review worker input-manifest hydration and verified binding adaptation in Phase 5; Phase 4 consumes paths already resolved and verified by researchctl's generic runner.

### What should be done in the future

- Phase 5 should add `pkg/researchctladapter` using only researchctl public SDK packages and RAG-owned study/preview CLI commands.
- Add real provider adapters only after exact model/prompt manifests, request policies, and costs are frozen.
- Freeze minimal rag-sol2 raw/summary/question parity fixtures, compare once, and then delete the old `cmd/rag-lab-worker`, `pkg/raglab`, and `Prototype*` DTOs.
- Measure shared materialization and larger multi-query corpora before setting production performance budgets.

### Code review instructions

- Start with `pkg/ragoperators/types.go`, `registry.go`, and `artifacts.go`.
- Follow the data path through `prepare.go`, `represent.go`, `index.go`, `rank.go`, and `evaluate.go`.
- Review `pkg/ragengine/engine.go` for canonical validation, topological execution, partial evidence, artifact emission, and lifecycle boundaries.
- Review `cmd/rag-worker/main.go` against researchctl's public `researchctl-runner-stdio/v1` frame contract.
- Validate with:

  ```bash
  scripts/05-phase4-acceptance.sh
  go test ./... -count=1
  GOWORK=off go test ./... -count=1
  go test -race ./pkg/ragcontract ./pkg/ragcompiler ./pkg/ragmodel ./pkg/ragoperators ./pkg/ragengine ./cmd/rag-worker -count=1
  go vet ./pkg/ragcontract ./pkg/ragcompiler ./pkg/ragmodel ./pkg/ragoperators ./pkg/ragengine ./cmd/rag-worker
  go test ./pkg/ragengine -run '^$' -bench BenchmarkEngineRawBM25 -benchmem -count=3
  ```

### Technical details

The committed native runtime revision is `ede0374080ea9643f2ea2ab9b2ab6ae0a00ed5d9`. Three repeated raw-BM25 benchmark samples before commit measured `7.386579 ms`, `5.526608 ms`, and `4.934519 ms` per operation at approximately `581–584 KB/op` and `8096–8097 allocs/op`; the post-commit acceptance sample measured `0.943074 ms/op`, `585660 B/op`, and `8083 allocs/op`. These are smoke-fixture measurements, not production claims. The automated smoke budget is five seconds and one MiB of emitted artifacts.

The worker advertises runner version `rag-worker/v2`, protocol `researchctl-runner-stdio/v1`, and exactly one domain/schema pair: `rag-pipeline` / `rag-pipeline/v2`. Query traces use exactly `rag-query-trace/v2`.

## Step 14: Add the RAG-owned researchctl adapter, study CLI, preview, and destructive researchctl cleanup

Phase 5 completed the dependency inversion designed earlier. `rag-evaluation-system/pkg/researchctladapter` now resolves RAG inputs, wraps one canonical execution in researchctl's public generic contracts, probes worker capabilities before allocation, invokes `experiment execute-spec`, and reconstructs canonical specifications from run exports. Researchctl retains no RAG package, command, schema, help page, example, registration, dependency, or vocabulary.

The RAG CLI now owns study validation, explanation, compilation, execution, and one-query previews. A real TTC catalog preview successfully created a scratch researchctl project, staged verified corpus/evaluation envelopes, ran the native worker, persisted complete generic observations, and closed successfully without any JavaScript lifecycle API.

### Prompt Context

**User prompt (verbatim):** "phase 5"

**Assistant interpretation:** Implement and close every Phase 5 adapter, CLI, integration, cleanup, security, round-trip, validation, documentation, and commit task.

**Inferred user intent:** Establish the final cross-repository boundary: RAG owns all domain semantics and user experience, while researchctl remains a reusable domain-neutral laboratory and lifecycle authority.

**Commit (researchctl cleanup):** `222862ab4450d76d794a505a767ba78f453f9d0d` — "researchctl: remove domain-specific RAG runtime"

**Commit (adapter/worker):** `5356822659a7e62acf1e82fe71d1efdf25dd916f` — "rag: add researchctl adapter and verified input envelopes"

**Commit (CLI/help/examples):** `2a049db2742378febb8e24b3d30668fd99571ef6` — "rag-eval: add study and preview commands"

### What I did

- Added `pkg/researchctladapter`, whose production code imports only public `researchctl/pkg/lab` contracts plus canonical RAG packages and ordinary standard/provider dependencies.
- Mapped `rag-pipeline-execution/v2` to generic `lab.ExecutionIdentity` and `SpecificationRecord` values with opaque canonical domain config, stable factors, requested measures, generic verified input refs, provenance, and labels.
- Added file-envelope staging under researchctl artifact custody and a WAL-aware, query-only TTC catalog resolver that materializes canonical source records and evaluation queries before submission.
- Added explicit `CorpusArtifact` and `EvaluationArtifact` envelopes with manifest digests, counts, policies, and corpus-to-evaluation lineage; the worker validates bytes, bindings, dataset identity, and lineage before execution.
- Added worker capability preflight for exact protocol, runner identity/version, and sole `rag-pipeline/v2` domain advertisement before researchctl allocates a run; worker-side checks remain authoritative after launch.
- Added `rag-eval study validate`, `study explain`, `study compile`, and `study run` commands.
- Added top-level `rag-eval preview`, including factor/variant selection, one-query candidate dataset creation, existing-project execution, and automatic persistent scratch project/laboratory creation.
- Added canonical specification writing, ordered cell/replicate execution through `researchctl experiment execute-spec`, and export reconstruction identity tests.
- Added real process-boundary tests for complete observations, manifest-lineage rejection, capability/launch failure, cancellation, and preservation of already-recorded artifacts.
- Added a runnable raw-BM25 study and TTC catalog input example plus discoverable Glazed help pages for study and preview workflows.
- Deleted researchctl's `pkg/rag/spec`, `pkg/rag/experimentjs`, `pkg/rag/labrunner`, `run-rag` command, RAG tests, schemas, docs, examples, and duplicated xgoja help pages.
- Generalized researchctl trace-kind validation to accept versioned schema-like names containing `/`, with generic echo-run/export coverage.
- Added and passed `scripts/06-phase5-acceptance.sh`, including a real one-query TTC preview through built researchctl/RAG binaries.

### Why

- Researchctl must preserve domain neutrality. It can verify generic files, frames, metrics, attempts, and runs without understanding corpus snapshots, relevance, fusion, or RAG traces.
- Catalog aliases are authoring conveniences, not generic laboratory identities. The RAG adapter resolves and materializes them before submission.
- A file digest proves artifact custody, while a manifest digest proves domain identity. Keeping both prevents confusing transport bytes with scientific lineage.
- Preview must exercise the same compiler, worker, and laboratory path as studies; a JavaScript `.run()` shortcut would create a second unrecorded lifecycle.
- Capability mismatch should fail before run allocation, while every semantic and lineage check is repeated inside the worker after generic path/digest verification.

### What worked

- The adapter's in-process public process-runner integration emitted events, verified artifacts, metrics, `rag-query-trace/v2`, and completion, then reconstructed the exact canonical specification bytes from the export.
- Cancellation after the first worker artifact returned an error while preserving the artifact already accepted by the generic sink.
- TTC aliases resolved the frozen corpus and candidate baseline dataset into generic content-addressed envelope refs; relevant document revisions were deterministically converted to the exact unit IDs produced by `units.identity/v1`.
- `rag-eval study validate` expanded the raw example to one valid stable cell.
- The real preview completed successfully with specification `sha256:a7a45494da38d5db53ea33ddafcb0175457e7f8afc0e4a766bf1484c42399b40` in a generated scratch project.
- Glazed help resolved both `rag-study-workflow` and `rag-preview-workflow` by slug.
- Repository-wide negative scans found no RAG vocabulary, package, schema, command, example, help page, or dependency outside researchctl ticket history.
- Full tests, standalone tests, targeted race tests, vet, pinned golangci-lint, repository hooks, generic non-RAG process-runner conformance, and Phase 5 acceptance all passed.

### What didn't work

The first adapter compilation exposed an incorrect pointer assumption and an incorrect source-metadata type:

```text
pkg/researchctladapter/run.go:154:24: invalid operation: cannot indirect execution (variable of struct type ragcontract.PipelineExecution)
pkg/researchctladapter/ttc.go:126:21: cannot use map[string]string{…} (value of type map[string]string) as json.RawMessage value in assignment
```

I used the decoded execution value directly and canonicalized TTC metadata into `json.RawMessage`.

The first wrapped specification used the RAG factor-selection array directly, but researchctl intentionally requires generic factors to be an object:

```text
factors: JSON object is required
```

I converted selections to a stable map keyed by factor ID while leaving the original typed selections inside opaque domain config.

The first real laboratory run reached the engine and preserved six large artifacts, then failed when researchctl rejected the canonical slash-version trace kind:

```text
invalid trace kind "rag-query-trace/v2"
```

Both the public export validator and SQLite sink used a name pattern intended for metric/event names. I added a generic trace-kind pattern permitting `/`, added non-RAG `echo-trace/v1` integration coverage, and reran the real preview successfully.

The first scratch preview project used an invalid project ID:

```text
invalid_project_id id RAG-PREVIEW project id must match ^PRJ-[A-Z0-9][A-Z0-9._-]{2,63}$
```

I changed it to `PRJ-RAG-PREVIEW` and kept all other generated graph IDs valid.

Pinned lint found two toolchain-sensitive issues:

```text
pkg/lab/artifacts.go:333:35: inline: Constant reflect.Ptr should be inlined (govet)
cmd/rag-lab-worker/main.go:236:9: S1016: should convert input ... instead of using struct literal
```

I used `reflect.Pointer` and a direct prototype filter conversion. The old worker remains scheduled for Phase 6 deletion; this was only needed to preserve a clean repository until then.

The first acceptance run stopped because its own untracked script violated the researchctl clean-tree gate. I excluded only `scripts/06-phase5-acceptance.sh` before its documentation commit; after this step's commit, the ordinary clean-tree gate applies unchanged.

After destructive deletion, `docmgr doctor` correctly found three stale relations to removed prototype files:

```text
missing_related_file — repo://pkg/rag/labrunner/runner.go
missing_related_file — repo://pkg/rag/spec/types.go
missing_related_file — repo://pkg/rag/spec/validation.go
```

I removed those relations from the design/evidence documents. Git history and the evidence prose retain the historical analysis; active RelatedFiles now point only to live paths, and doctor passes cleanly.

### What I learned

- Generic observation names and trace schema identifiers need different lexical policies; versioned trace kinds legitimately contain `/`.
- Domain manifest identity and generic file digest are intentionally different and both must survive into their respective contracts.
- TTC evaluation IDs cannot be copied directly into unit-target relevance. The adapter must reproduce the unitizer identity algorithm over immutable source records.
- Capability probing is useful before allocation, but it cannot replace worker-side canonical config, manifest, and lineage validation.
- Real process integration catches boundary errors that package tests miss; the slash trace-kind mismatch appeared only after events and artifacts reached the actual SQLite sink.

### What was tricky to build

The TTC adapter had to preserve three identities simultaneously: the historical catalog object ID, the canonical v2 manifest digest over materialized records, and the generic file digest over the complete envelope. The execution binding uses the manifest digest, while researchctl's input ref uses the file digest and size. The worker recomputes record digests and validates the evaluation parent against the bound corpus manifest.

Run reconstruction required the reverse mapping without teaching researchctl any RAG. The adapter decodes opaque domain config, combines its domain manifest digests with the generic refs stored in the export, and calls the same wrapping function. Canonical JSON comparison then proves exact specification identity.

Preview also had to avoid lifecycle leakage. It builds a candidate one-query evaluation envelope, re-expands the study so dataset identity changes the cell/specification identity, selects one cell, and executes through the same external command. Scratch projects remain on disk and are reported to the caller so evidence is not silently discarded.

### What warrants a second pair of eyes

- The RAG module currently uses a relative Go module replacement for the sibling researchctl checkout because the new public laboratory SDK commit has not been published as a module version. Replace it with a released/pushed pseudo-version before distributing the RAG repository independently.
- Review TTC conversion of relevance cards to unit IDs before quality parity claims; Phase 5 proves deterministic execution, not adjudication correctness.
- Review multi-query execution cost. The current engine rematerializes unit/chunk/representation/index artifacts per query, which is correct but inefficient for the 38-query TTC dataset.
- Review whether study scripts should eventually export authoring values directly through a dedicated host loader. The current pure convention exports compiled `rag-study/v2` and the CLI replaces immutable inputs before re-expansion.
- Review scratch-project retention policy; it intentionally preserves evidence, but a future explicit `--cleanup` option may be useful.

### What should be done in the future

- Phase 6 should freeze minimal rag-sol2 parity fixtures, compare each representation/retrieval variant once, and delete `cmd/rag-lab-worker`, `pkg/raglab`, and `Prototype*` DTOs.
- Publish researchctl's public laboratory SDK and replace the temporary local module replacement.
- Add shared preparation/index execution before larger study performance runs.
- Keep preview datasets labeled candidate/preview and separate from adjudicated benchmark claims.

### Code review instructions

- Start with `pkg/researchctladapter/adapter.go`, `run.go`, and `ttc.go`.
- Review `pkg/ragoperators/inputs.go` and `cmd/rag-worker/main.go` together for envelope and lineage revalidation.
- Review `cmd/rag-eval/cmds/study` and `cmd/rag-eval/cmds/preview` for lifecycle ownership.
- In researchctl, confirm the deletion commit and inspect only the generic trace-pattern changes in `pkg/lab/validation.go` and `internal/labsqlite/execution.go`.
- Validate with:

  ```bash
  scripts/06-phase5-acceptance.sh
  go test ./... -count=1
  GOWORK=off go test ./... -count=1
  go test -race ./pkg/ragcontract ./pkg/ragcompiler ./pkg/ragmodel ./pkg/ragoperators ./pkg/ragengine ./pkg/researchctladapter ./cmd/rag-worker ./cmd/rag-eval/cmds/study ./cmd/rag-eval/cmds/preview -count=1
  go vet ./...
  ```

### Technical details

The RAG adapter depends on researchctl's public module at cleanup revision `222862ab4450d76d794a505a767ba78f453f9d0d`. Its only researchctl production import is `github.com/go-go-golems/researchctl/pkg/lab`; integration tests additionally use public `pkg/lab/processrunner`. The dependency direction remains exclusively RAG to researchctl.

The real preview acceptance uses corpus `sha256:be434a1422487d33e324b5f3833067dcc530efab2df0fea2f7e7bfa9ca86f409`, dataset `candidate:ttc-baseline-v1`, worker `rag-worker/v2`, protocol `researchctl-runner-stdio/v1`, domain `rag-pipeline/v2`, and trace kind `rag-query-trace/v2`.

## Step 15: Freeze rag-sol2 parity and remove every competing runtime

Phase 6 extracted the smallest deterministic rag-sol2 oracle into canonical Go tests, expressed all five representation variants across chunk/unit collapse as pure v2 studies, and executed the complete ten-cell candidate matrix through researchctl. The canonical engine now shares static preparation and indexes across queries within a cell while retaining query-local retrieval, traces, evaluation, and cancellation.

After parity passed, I deleted the entire rag-sol2 playground plus the RAG repository's prototype `pkg/raglab`, old worker, and competing immutable-retrieval service. The active runtime now has one compiler, operator registry, engine, worker protocol, adapter, evaluator, and study form.

### Prompt Context

**User prompt (verbatim):** "phase 6"

**Assistant interpretation:** Complete deterministic rag-sol2 semantic extraction, five-variant parity, real candidate execution, discrepancy classification, destructive legacy deletion, negative testing, quality gates, documentation, and commits.

**Inferred user intent:** Preserve useful semantics as canonical evidence exactly once, then eliminate every competing implementation so future RAG work has a single authoritative v2 path.

**Commit (canonical parity):** `310bb31cfb9b28427e005f4161b95f093a20e4bd` — "rag: freeze rag-sol2 parity matrix"

**Commit (RAG prototype deletion):** `bf2b5673cb1429ca7d6d2b9c8f1f074152b579b4` — "rag: remove prototype laboratory runtime"

**Commit (rag-sol2 deletion):** `8721dadbf06883b7e7cf50b6be5cf93596379d48` — "rag-sol2: remove superseded playground runtime"

### What I did

- Ran the old deterministic unit/chunk/representation and graded-evaluation self-tests once before deletion.
- Added explicit fixture summary/question generators, 32-dimensional deterministic embeddings, model/prompt manifests, schema validation, cache behavior, and zero-cost usage.
- Added `experiments/rag-sol2`: raw, summary, raw+summary, raw+question, and all representations crossed with chunk/unit collapse into ten stable cells.
- Froze `rag-sol2-parity-v1.json` and canonical tests for counts, ranges, parent lineage, graded metrics, representation multiplicity, collapse, fusion, hydration, citations, and cost.
- Fixed agents-view unitization so omitted tool/empty records do not split assistant runs.
- Changed the engine to prepare static corpus-derived nodes once per dataset/cell and reuse them across query-local execution.
- Fixed unit-target evaluation to resolve hydrated chunks through `ParentUnitID` and deduplicate target identities before metrics.
- Executed 148 candidate queries in every one of ten cells through the real researchctl process boundary and saved only a compact candidate result summary.
- Added negative cutover tests and `scripts/07-phase6-acceptance.sh`.
- Deleted 2,735 lines of rag-sol2 playground runtime and 3,537 lines of prototype RAG/runtime code.

### Why

- Parity evidence is valuable only if it does not become a permanent compatibility layer.
- Generated representations must preserve lineage and multiplicity but must not become cited source evidence.
- Multiple chunks from one relevant unit must not inflate unit-target metrics.
- Multi-query studies need one immutable preparation/index stage per cell; rebuilding the same corpus index 148 times obscures performance and wastes storage.
- Candidate fixture-provider execution proves integration and invariants, not production model quality or benchmark standing.

### What worked

- The frozen old oracle produced 2 units, 4 chunks, 16 representations, and nDCG `0.9828422279067397`; canonical fixture tests preserve those intended semantic counts and metric behavior.
- All five variants × two collapse modes completed with expected channels, one vote per collapse key/channel, one fusion contribution per channel, hydrated source evidence, citations, and zero provider cost.
- The final corrected matrix completed 1,480 query-cell executions in approximately 2m49s, with 1.62 GB maximum RSS and 869 MB temporary researchctl state.
- Every result carried candidate status/split labels; `candidate-result.json` explicitly records `benchmarkClaim: false` and `fixtureProviders: true`.
- Full active-workspace tests, `GOWORK=off` tests, targeted race tests, vet, pinned golangci-lint, repository hooks, negative scans, and Phase 6 acceptance passed.
- Repository searches find no old worker protocol, v1 retrieval schema, prototype package import, or deleted runtime path outside ticket history.
- The updated ticket bundle was dry-run and uploaded as `/ai/2026/07/17/RESEARCHCTL-014/RESEARCHCTL-014 Phase 6 Parity Cutover.pdf`.

### What didn't work

The first real matrix used `agentsViewRuns()` against TTC source records whose roles are not transcript roles, producing a corpus compatibility failure. I changed this corpus-specific study to `rag.units.identity()`; agents-view parity remains covered by its dedicated fixture.

The first matrix completed but chunk-collapse cells scored zero because evaluation compared unit relevance only to collapse/chunk IDs. A first correction mapped chunks through `ParentUnitID`, but analysis then exposed multiplicity bias when several chunks represented one relevant unit. I added explicit target-aware evaluation, deduplicated target identities, added regression coverage, and reran all ten cells.

The first Phase 6 acceptance script expected validation keys named `variantCount` and `cellCount`; the CLI emits `variants` and `cells`:

```text
KeyError: 'variantCount'
```

I corrected the assertions. The initial targeted adapter regex also selected no tests; I changed it to the actual `TestRagSol2FiveVariantsByTwoCollapseModes` name and reran it successfully.

- An old active guide still mentioned `rag-retrieval-spec/v1`, `researchctl-rag-runner-stdio/v1`, and the deleted worker. The strengthened negative scan found it, and I rewrote the guide around `rag-study/v2`, `rag-worker`, and the generic protocol.

### What I learned

- Evaluation target identity must be explicit contract data; heuristics are useful only as compatibility within the current evaluator call, not as scientific identity.
- Hydration provides the exact source-to-parent bridge needed for unit relevance, but metrics must deduplicate after that mapping.
- Static/dynamic graph partitioning can be derived from query dependency: any node transitively dependent on `query` is query-local; all others are preparation nodes.
- Integration parity requires inspecting aggregate results, not merely successful terminal states. Ten green runs initially concealed invalid zero metrics.
- Shell negative assertions should use explicit `if rg ...; then exit 1`; relying on `!` under `set -e` is too easy to misread.

### What was tricky to build

The graph contains preparation and query stages in one normalized pipeline. The engine now derives static nodes from dependency flow, retains their typed outputs after the first query, skips them thereafter, and closes each shared `MultiIndex` exactly once at dataset completion. Query-local nodes still receive the prepared values through ordinary typed ports. This avoids a separate execution contract while preserving cancellation and deterministic topology.

Target-aware evaluation was subtle because evidence simultaneously carries matched representation, collapse identity, chunk identity, and parent unit identity. The evaluator first selects the declared unit/chunk target, falls back only when it finds an exact relevance key, and then deduplicates the selected target sequence before rank metrics. This prevents generated multiplicity and repeated chunks from becoming extra relevance votes.

The real matrix generated nearly 2.5 GB over three diagnostic runs. I retained only the compact final candidate JSON and deleted temporary researchctl projects after extracting timings, resource use, specification IDs, and aggregate metrics.

### What warrants a second pair of eyes

- Review `staticNodeIDs`, prepared-value retention, index ownership, and failure cleanup in `pkg/ragengine/engine.go`, especially if future operators carry mutable query-independent state.
- Review whether precision denominators should continue clamping to the deduplicated result count; the current behavior is inherited from the canonical evaluator and is now regression-tested.
- Review fixture providers in `cmd/rag-worker`: they intentionally accept only explicit fixture manifests. Real provider selection remains separate work and must not silently fall back to fixtures.
- The candidate matrix's deterministic hash embeddings and generated strings make its quality numbers unsuitable for comparison with frozen TTC real-provider baselines.

### What should be done in the future

- Publish the researchctl public laboratory SDK and replace the temporary relative module replacement.
- Freeze real generator/embedder/reranker server versions, model digests, prompt digests, request parameters, tokenization, truncation, and costs before provider-quality parity.
- Consider sharing preparation artifacts across cells with identical preparation identities; Phase 6 shares only across queries within one cell.
- Human adjudication, holdouts, durable jobs, product hosting, and untrusted-worker sandboxing remain separate phases.

### Code review instructions

- Start with `experiments/rag-sol2/README.md`, `study.js`, and `candidate-result.json` for scope and scientific labels.
- Review `pkg/ragoperators/parity_test.go`, `fixtures.go`, `prepare.go`, and `evaluate.go` for extracted semantics and intentional corrections.
- Review `pkg/ragengine/engine.go` and its static-preparation regression test.
- Review `pkg/researchctladapter/parity_matrix_test.go` for the ten-cell process-boundary invariants.
- Confirm `pkg/raglab`, `cmd/rag-lab-worker`, `internal/services/immutableretrieval`, and the rag-sol2 playground are absent.
- Validate with:

  ```bash
  scripts/07-phase6-acceptance.sh
  go test ./... -count=1
  GOWORK=off go test ./... -count=1
  go test -race ./pkg/ragcontract ./pkg/ragcompiler ./pkg/ragmodel ./pkg/ragoperators ./pkg/ragengine ./pkg/researchctladapter ./cmd/rag-worker -count=1
  ```

### Technical details

The final matrix cell metrics and specification IDs are frozen in `experiments/rag-sol2/candidate-result.json`. Summary chunk-collapse had the highest candidate MRR (`0.5030941655941656`); summary unit-collapse had Recall@10 `0.6914414414414414`. These are fixture-provider diagnostics, not model comparisons or benchmark claims.

The old oracle remains available only through Git history and ticket evidence. There is no runtime adapter, old protocol, dual evaluator, compatibility DTO, command alias, or archived executable source in an active package.

## Step 16: Add the prepared product runtime and standard-library HTTP host

Phase 7 added a host-owned online runtime for `rag-product-plan/v2` without importing researchctl or the research adapter. Product startup now validates the canonical plan and exact immutable bindings, executes query-independent preparation once, and serves bounded concurrent requests against shared read-only indexes.

The same normalized pipeline can be frozen into a qualification study with exact resolved model/prompt manifests. Online lifecycle policy remains distinct: request contracts, timeout/concurrency, citation requirements, trace custody, and provider failure behavior are enforced by `pkg/ragproduct` and the host.

### Prompt Context

**User prompt (verbatim):** "phase 7"

**Assistant interpretation:** Implement and close every Phase 7 product loader, prepared binding, request/response, policy, trace, HTTP host, qualification, parity, security, performance, validation, documentation, and commit task.

**Inferred user intent:** Make the canonical RAG pipeline deployable online without contaminating it with research lifecycle semantics, while proving that product and study targets retain equivalent retrieval behavior.

**Commit (product runtime):** `540c078cdb8e7b71b16fb5af80faadb4363d8d80` — "rag: add prepared product runtime and qualification"

**Commit (reference host/docs):** `d631ac0820c80188c4ee364acf145bb98e99852c` — "rag: add product HTTP reference host"

### What I did

- Strengthened product compilation and schema validation for request fields, response contracts, model bindings, citation modes, limits, trace policies, and failure policies.
- Added `ragengine.Prepared`, which executes only nodes without transitive query dependencies and owns their immutable values/indexes until close.
- Added `pkg/ragproduct` with strict loading, corpus/model verification, prepared startup, request validation, concurrency gates, per-request timeout, trace IDs, response/citation construction, and close/drain behavior.
- Implemented `authoritative`, `metadata-only`, `artifact-backed`, and `none` trace policies without query/source text in canonical traces.
- Implemented explicit `fail`, `abstain`, and `retrieval-only` provider failure policies; no implicit fallback or hidden branch exists.
- Added redaction of provider failure details before product responses or trace artifacts.
- Added `rag-product-qualification/v1`, including the product ID, exact resolved model/prompt bindings, policies, and byte-equivalent pipeline in `rag-study/v2`.
- Added `cmd/rag-product-server` using only Go's `net/http`, with bounded JSON bodies, strict content type, health/query routes, timeouts, graceful shutdown, and redacted errors.
- Added loader, binding, request, concurrency, timeout, cancellation, citation, trace custody, secret-canary, provider failure, qualification, product/study parity, HTTP, race, and benchmark coverage.
- Added `docs/guides/rag-product-runtime.md` and `scripts/08-phase7-acceptance.sh`.

### Why

- Product requests have host/SLO lifecycle, not researchctl run/attempt lifecycle.
- Static corpus preparation and indexes must not be rebuilt for every online query.
- Failure and trace behavior affect product identity and security; they cannot be hidden provider conventions.
- Qualification must freeze deployment aliases to exact manifests before a scientific comparison.
- The reference host should demonstrate integration without forcing a web framework or research dependency into the core runtime.

### What worked

- Eight concurrent requests shared one prepared Bleve index and passed the race detector with complete source citations.
- Product and qualification-study executions produced byte-equivalent `ResultTrace` values for the same query and normalized pipeline.
- Artifact-backed traces retained canonical evidence while excluding `SENSITIVE_QUERY_CANARY`; provider error `SECRET_CANARY` was redacted from abstain/retrieval-only responses.
- Declared cancellation, timeout, fail, abstain, and retrieval-only behavior passed focused tests.
- `go list -deps ./pkg/ragproduct ./cmd/rag-product-server` contains no researchctl or research-adapter dependency.
- The final fixture profile measured prepared startup `2.746272ms`, p50 `487.54µs`, p95 `958.969µs`, p99 `1.176732ms`, and mean trace size `3842` bytes over 200 queries.
- The acceptance benchmark measured `598045 ns/op`, `184877 B/op`, and `2926 allocs/op`. These are engineering smoke values, not production SLO claims.
- Full tests, standalone tests, targeted races, vet, pinned lint, hooks, HTTP integration, dependency scans, and Phase 7 acceptance passed.
- The updated bundle was dry-run and uploaded as `/ai/2026/07/17/RESEARCHCTL-014/RESEARCHCTL-014 Phase 7 Product Runtime.pdf`.

### What didn't work

The first prepared executor treated operator-internal `manifest` outputs as undeclared semantic ports:

```text
RAG_PRODUCT_PREPARE: RAG_RUNTIME_OUTPUT_PORT: ...manifest
```

I aligned preparation with normal engine execution by ignoring auxiliary manifest outputs while retaining registered semantic outputs.

Running the concurrent product test under `-race` exposed that `ragcompiler.Normalize` mutates shallow pipeline slices. Concurrent requests were normalizing the same already-canonical plan:

```text
WARNING: DATA RACE
... ragcompiler.Normalize()
... ragengine.(*Engine).Execute()
```

Prepared plans are normalized and digest-verified once at startup. Prepared query execution now validates schema and prepared pipeline digest without renormalizing shared slices. The full race test then passed.

The first secret test searched for the ordinary word `fusion`, which legitimately appears in operator identifiers. I changed it to the unique query canary `SENSITIVE_QUERY_CANARY`. Provider failures still leaked their raw error through partial engine traces initially; I replaced product-facing failure messages with fixed redacted text before applying every trace policy.

Updating compiler goldens initially reformatted every golden file because the update helper used the current JSON indent style. I restored unrelated goldens and retained only the semantic product/identity changes with the repository's tab-indented format.

The first acceptance run reached lint and failed on unchecked deferred `Close` calls plus one unformatted HTTP test:

```text
Error return value of `planFile.Close` is not checked (errcheck)
Error return value of `runtime.Close` is not checked (errcheck)
File is not properly formatted (gofmt)
```

I wrapped deferred closes explicitly, formatted the files, reran pinned lint, and then reran the complete acceptance script successfully.

### What I learned

- Canonicalization routines that mutate shallow copies are unsafe on shared deployment plans; prepared execution must avoid repeated normalization.
- A semaphore alone does not make shutdown safe. Close must mark the runtime closed, acquire every slot to drain in-flight requests, close indexes once, and force late waiters to recheck closed state.
- Retrieval-only failure can recover hydrated source evidence from the partial hydration trace even when generation prevents normal final result assembly.
- Product trace redaction must happen before policy projection; otherwise authoritative and artifact-backed modes can preserve provider error text.
- Exact qualification requires resolving both model and prompt references, not merely copying convenient deployment aliases.

### What was tricky to build

The shared graph contains both static and query-dependent nodes. Preparation derives the static set by propagating dependency from the reserved `query` input, runs static operators in topological order, retains typed port values, and owns indexes. Each request overlays those prepared values, skips static nodes, and executes only query-local operators. Pipeline digest matching prevents prepared state from being reused with another plan.

Failure policies needed useful partial evidence without silent semantic fallback. The engine preserves a partial trace on operator failure. `retrieval-only` extracts already-hydrated source identities, returns a redacted failure marker, and leaves the answer empty. `abstain` clears all evidence and answer output. `fail` returns an error. None invokes another provider.

Trace custody needed to preserve canonical identity while keeping sensitive text out of ordinary responses. Query traces already use query digests and evidence identities; product code additionally redacts failure messages. Artifact-backed mode writes canonical trace JSON through a host interface and returns only the trace ID.

### What warrants a second pair of eyes

- Review `ragengine.Prepared` ownership and close/drain ordering before adding mutable or non-thread-safe operator values.
- Review whether product `maxResults` should additionally truncate final evidence when a custom pipeline emits more than its query node config.
- Review HTTP deployment provider wiring: the reference binary intentionally supports only explicit fixture providers until audited real adapters and endpoint policy are implemented.
- Qualification stores exact manifests in its envelope/variant metadata; future contract evolution may promote these bindings directly into study executions.
- Fixture latency/allocation measurements are not representative of real model providers, larger indexes, or production concurrency.

### What should be done in the future

- Phase 8 should complete repository-wide hardening, fuzz/security scans, generated declarations, API/operator guides, and final cutover checks.
- Publish the researchctl SDK and remove the temporary sibling module replacement before independent RAG distribution.
- Add audited production provider constructors with endpoint allowlists and opaque credential references.
- Establish production SLOs only with representative corpus/index sizes, provider servers, model manifests, and load patterns.

### Code review instructions

- Start with `pkg/ragproduct/runtime.go` and `qualification.go`.
- Review `pkg/ragengine/prepared.go` plus prepared branches in `engine.go` for lifecycle and concurrency.
- Review compiler policy validation and `rag-product-plan-v2.schema.json`.
- Review `cmd/rag-product-server/main.go` only after the core runtime.
- Validate with:

  ```bash
  scripts/08-phase7-acceptance.sh
  go test -race ./pkg/ragproduct ./pkg/ragengine ./cmd/rag-product-server -count=1
  ! go list -deps ./pkg/ragproduct ./cmd/rag-product-server | grep researchctl
  ```

### Technical details

The product runtime emits no scientific measures and performs no researchctl call. Qualification is pure data construction; its resulting study is later executed through the existing RAG-owned adapter if desired.

The reference HTTP host bounds request bodies at 1 MiB, uses explicit server read/write/header/idle timeouts, and reports fixed public error codes rather than internal provider messages.

## Step 17: Complete final hardening, destructive absence proof, and operator documentation

Phase 8 closed the implementation with a clean disposable RAG database baseline, lifecycle-neutral artifact route/UI, repository-wide negative enforcement, full validation/security gates, recorded fuzz and performance evidence, and final operator-facing documentation. No competing RAG lifecycle remains in the RAG database/server, researchctl, product target, or historical playground.

The final acceptance exercises both repositories and all three targets: pure authoring/compiler, researchctl-backed studies, and host-owned products. Candidate and fixture measurements remain explicitly non-benchmark evidence.

### Prompt Context

**User prompt (verbatim):** "phase 8"

**Assistant interpretation:** Execute and close every final hardening, destructive cleanup, negative proof, full quality/security/fuzz/custody/performance, documentation, bookkeeping, publication, and commit task.

**Inferred user intent:** Finish RESEARCHCTL-014 with one authoritative RAG v2 architecture, no dormant prototype paths, reproducible evidence, complete onboarding material, and a clean handoff suitable for future production/provider work.

**Commit (cutover hardening):** `8d77ac23b3badf168d4a48e05c4500db01ff29dc` — "rag: complete destructive cutover hardening"

**Commit (canonical guides/help):** `596cfb3a102f501711fa929c74f775710bd3b886` — "docs: publish canonical RAG v2 guides"

**Commit (ticket closure):** `1ed7d905c578f7c50f72d30f1117152142938189` — "docs: close RESEARCHCTL-014 phase 8"

### What I did

- Removed all prototype experiment specification/run/event/summary/query-trace tables, indexes and triggers from the active RAG migration baseline; no preserving migration was added.
- Renamed the remaining read-only domain artifact endpoint to `/api/v1/artifacts/rag/catalog`, updated its handler/tests/frontend/mock/docs, and removed all experiment-laboratory route vocabulary from the active UI.
- Added fresh-database `sqlite_master` assertions for both retired absence and required current artifact tables.
- Expanded cutover tests to scan active command, docs, examples, experiments, internal, package and web trees for retired packages, schemas, protocols, commands, routes, database objects, JavaScript methods and policy names.
- Removed a stale ignored old worker binary from `.bin` and verified the historical playground remains absent.
- Added canonicalization-idempotency and manifest-validation fuzz targets alongside decoder, graph-normalization and UTF-8 range fuzzing.
- Strengthened the process-boundary test to compare staged corpus/evaluation bytes before and after worker execution and to log artifact/trace/metric/cost sizes; canonical specification reconstruction remains byte-identical.
- Recorded product, one-query study, ten-cell candidate matrix and fuzz measurements in `experiments/final-measurements-v1.json` with `benchmarkClaim: false`.
- Added final API reference, operator authoring guide, study playbook, destructive cutover guide and intern onboarding; retained/linked the Phase 7 product guide.
- Added four discoverable Glazed help pages for product runtime, operator authoring, cutover and API reference.
- Added and passed `scripts/09-phase8-acceptance.sh`, including full tests/race, standalone tests, vet, pinned lint, schemas, DTS, frontend, fuzz, govulncheck, dependency and negative scans.

### Why

- A deleted writer is insufficient if its tables, route names, generated declarations or UI instructions remain and imply continued support.
- Fresh disposable databases should express the current architecture directly rather than preserve prototype scientific lifecycle.
- Negative tests and repository scans turn destructive-cutover intent into an ongoing invariant.
- Input byte-integrity and export reconstruction prove custody/reproducibility at the actual worker boundary.
- Final API/operator/onboarding documentation lets new engineers extend current semantics without excavating prototype history.

### What worked

- Fresh migration contains current corpus/chunk/embedding/retrieval/evaluation/representation artifact tables and none of the retired lifecycle objects.
- Every former RAG lifecycle route returns unregistered behavior; the new artifact catalog accepts GET only.
- Active researchctl remains free of RAG vocabulary/dependencies; product packages remain free of researchctl/research-adapter dependencies.
- Generated DTS contains v2 pipeline factories/version and none of the retired exports/descriptors.
- Fuzz smoke completed with zero failures: decoder 253,473; canonicalization 197,981; manifests 71,765; graph normalization 21; UTF-8 chunk ranges 35,075 executions in the recorded three-second runs.
- The one-query process fixture emitted 7 artifacts / 9,594 bytes, a 4,592-byte trace, 3 metric bytes, and zero provider cost while leaving both staged inputs byte-identical.
- Final product acceptance measured startup `4.229276ms`, p50 `486.412µs`, p95 `1.006751ms`, p99 `1.454103ms`, mean trace `3842` bytes, and benchmark `433694 ns/op`, `184900 B/op`, `2926 allocs/op`.
- Govulncheck reported zero called vulnerabilities in researchctl and RAG; full active/standalone tests, full race, vet, pinned lint, schema checks, frontend typecheck/build, help/DTS checks and final acceptance passed.
- The dry-run-verified final bundle was uploaded as `/ai/2026/07/17/RESEARCHCTL-014/RESEARCHCTL-014 Final RAG v2 Implementation.pdf`.

### What didn't work

The first study-measurement instrumentation referenced the wrong usage field:

```text
pkg/researchctladapter/adapter_test.go:128:194: trace.Usage.Cost undefined (type ragcontract.UsageTrace has no field or method Cost)
```

The canonical field is `ProviderCost`; I corrected it and reran the process test to obtain the final byte/cost measurements.

The initial repository inventory found stale active frontend instructions for the removed domain-specific research command and old worker, plus the old `/api/v1/lab/catalog` route. I replaced the command with the RAG-owned study workflow and moved the read-only route to artifact vocabulary rather than retaining a route alias.

Biome reports two pre-existing informational `useTemplate` suggestions in an unrelated chunk-enrichment URL builder. They are not errors and were not part of this cutover; all formatting/lint gates pass.

The frontend production build reports the existing bundle-size warning for a 505.85 kB JavaScript chunk. Typecheck/build pass; code splitting is a separate frontend performance concern and not caused by the small Evaluation page text change.

### What I learned

- Destructive cleanup must include database DDL, generated UI bundles, documentation examples and route vocabulary—not only Go packages.
- A read-only domain catalog remains legitimate, but naming it as a laboratory obscures lifecycle ownership; artifact vocabulary makes the boundary explicit.
- Short graph fuzz runs have low throughput because normalization is substantially more expensive than byte codecs; execution count must be reported rather than compared naively across targets.
- Canonical custody is best proven by byte comparison around the real process runner, not by assuming read-only intent from interfaces.
- Security closure needs both dependency vulnerability scans and semantic secret-canary tests; either alone misses important failure modes.

### What was tricky to build

The cutover absence test must assert retired identifiers without reintroducing those exact identifiers into active source scans. Tests construct retired names from fragments, skip test files when scanning ordinary source, and separately execute targeted negative registration/DDL/API tests. This preserves both repository-wide grep cleanliness and executable absence proof.

Database cleanup deliberately changes only the fresh baseline. Prototype databases are disposable by policy, so adding a drop/copy migration would itself become compatibility code. Current immutable domain artifacts remain; scientific run lifecycle does not.

The final gate spans two Go modules, generated TypeScript, a React build, SQLite schema introspection, HTTP route behavior, process-worker custody, product dependency isolation, fuzzing and external vulnerability data. Keeping each check explicit makes failures attributable rather than hiding them behind one opaque test command.

### What warrants a second pair of eyes

- Review whether the remaining legacy non-RAG `eval_*` workflow tables should be redesigned under a separate ticket; they are not the removed canonical-study lifecycle but their comment/history predates v2.
- Review frontend code splitting for the existing >500 kB bundle warning.
- Review production provider endpoint/credential constructors and model pricing before real-product deployment or cost claims.
- Review the temporary sibling `replace` in the RAG module before independent publication.
- Review scientific adjudication, holdouts and reranker/provider manifests under dedicated follow-up work; Phase 8 does not convert candidate evidence into a benchmark.

### What should be done in the future

- Publish the researchctl public laboratory SDK and replace the temporary relative module override.
- Add audited production generator/embedder/reranker adapters with exact server/model/tokenizer/request/price manifests.
- Create separate tickets for human adjudication/holdouts, untrusted-worker sandboxing, durable dependent preparation jobs and frontend bundle splitting.
- Do not reopen RESEARCHCTL-014 to add compatibility paths; new semantics require current operator/contract evolution.

### Code review instructions

- Start with the deletion in `internal/db/db.go` and baseline test in `internal/db/migrations_test.go`.
- Review the artifact route rename across `internal/api`, `web/src/services/api.ts`, Evaluation page and generated `internal/web/dist/index.html`.
- Review `pkg/ragcontract/cutover_test.go`, fuzz additions and adapter byte-integrity/measurement assertions.
- Read the six final guides from the README in order; verify all help slugs resolve.
- Validate with:

  ```bash
  scripts/09-phase8-acceptance.sh
  docmgr doctor --ticket RESEARCHCTL-014 --stale-after 30
  ```

### Technical details

The final acceptance script runs full `go test ./...` and `go test -race ./...` in both researchctl and RAG, plus `GOWORK=off` tests, vet, pinned golangci-lint, govulncheck, schema checks, five fuzz targets, DTS generation, frontend checks, product/study profiles, dependency scans and historical-playground absence.

The frozen measurements are engineering observations on the stated machine. Product and study fixtures use no paid provider; the ten-cell TTC matrix uses deterministic fixture providers and remains candidate/non-benchmark evidence.

## Related

- [Architecture and implementation guide](../design-doc/01-composable-rag-dsl-v2-architecture-and-implementation-guide.md)
- [Evidence catalogue](./02-evidence-catalogue-and-source-notes.md)
- [Ticket index](../index.md)
- [Normalization probe](../scripts/01-normalize-v2-spec.mjs)
