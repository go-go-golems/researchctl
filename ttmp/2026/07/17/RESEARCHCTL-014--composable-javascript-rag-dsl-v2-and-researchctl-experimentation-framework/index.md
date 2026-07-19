---
Title: Composable JavaScript RAG DSL v2 and researchctl experimentation framework
Ticket: RESEARCHCTL-014
Status: complete
Topics:
    - architecture
    - experiments
    - go-go-goja
    - implementation-guide
    - javascript-bindings
    - researchctl
DocType: index
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: Research and design package for a Go-backed composable JavaScript RAG DSL v2, shared pipeline IR, product and study targets, researchctl execution integration, truthful multi-representation traces, and destructive replacement of RAG prototypes.
LastUpdated: 2026-07-18T00:55:45.282920972-04:00
WhatFor: Provide the entry point for architecture review and future implementation tickets covering v2 retrieval, embeddings, generated representations, product RAG, playgrounds, and controlled benchmarks.
WhenToUse: Start here when reviewing the proposed v2 API, planning implementation phases, or locating evidence, decisions, tests, and destructive prototype-cutover guidance.
---



# Composable JavaScript RAG DSL v2 and researchctl experimentation framework

## Overview

RESEARCHCTL-014 designs the next RAG authoring and execution contract around one principle: **JavaScript composes intent; Go owns semantics and execution truth; researchctl owns scientific lifecycle**.

The proposal introduces a typed normalized pipeline IR shared by two explicit targets:

- product plans for prepared online retrieval and answer generation; and
- experiment studies that expand controlled variants/factors into immutable researchctl execution specifications.

The design faithfully incorporates rag-sol2's raw, summary, raw+summary, raw+question, and all-representation experiments while correcting prototype ownership. It makes representation, collapse, and cited evidence identities distinct; requires channel-local parent collapse before fusion; hydrates immutable source evidence; records generation and cost evidence; and preserves researchctl's observation-only worker boundary.

## Key decisions

- Use Go-backed typed descriptors and scoped fluent builders under `require("rag")`.
- Compile authoring values to `rag-pipeline-ir/v2`; never execute providers from JavaScript.
- Compile the same pipeline to separate `rag-product-plan/v2` and `rag-study/v2` targets.
- Expand one scientific specification per matrix cell; researchctl creates fresh replicate runs.
- Keep researchctl fully RAG-independent. `rag-evaluation-system` owns the canonical contract, compiler, RAG-to-researchctl adapter, CLI, and worker; it imports researchctl's generic SDK, never the reverse.
- Replace disposable v1 RAG prototype paths coherently; retain no readers, aliases, converters, dual runners, or dead RAG tables.
- Treat generated summaries/questions as derived retrieval representations, not source evidence.
- Trace channel-local collapse, fusion contributions, final collapse, hydration, reranking, generation, relevance, timing, usage, and failures.
- Extend only through registered versioned native operators; no arbitrary JS callbacks or generic raw nodes.
- Execute nested lambdas immediately during authoring; only data-only normalized IR crosses into workers.
- Keep the semantic dataflow DAG separate from study matrices and durable workflow orchestration.

## Primary deliverables

1. **[Architecture and implementation guide](./design-doc/01-composable-rag-dsl-v2-architecture-and-implementation-guide.md)**  
   Complete problem analysis, principles, layered contracts, primitives, JavaScript and TypeScript API, identities, researchctl integration, traces, providers, extensions, diagrams, ADRs, alternatives, phased files, intern guide, tests, destructive cutover, risks, and open questions.

2. **[Evidence catalogue and source notes](./reference/02-evidence-catalogue-and-source-notes.md)**  
   File-backed inventories of researchctl, RAG, rag-sol2, and Widget DSL research plus external composable API/evaluation patterns and source snapshots.

3. **[Investigation diary](./reference/01-investigation-diary.md)**  
   Chronological record of setup, evidence gathering, failures, normalization probe, design synthesis, review risks, and continuation guidance.

4. **[RAG DSL v2 glossary and architecture clarifications](./reference/03-rag-dsl-v2-glossary-and-architecture-clarifications.md)**  
   Repository ownership, operator-ID taxonomy, unitizer semantics, researchctl payload terminology, lambda boundary, greenfield deletion policy, scraper/DAG analysis, and definitions of the core RAG terms.

5. **[Normalization probe](./scripts/01-normalize-v2-spec.mjs)**  
   Non-normative executable check that five variants × two collapse modes produce ten unique deterministic semantic identities while display metadata remains non-semantic.

## Recommended implementation milestone

Start with a raw retrieval-only v2 vertical slice:

```text
immutable corpus/chunks/raw representations
→ BM25/vector channels
→ explicit channel collapse
→ weighted RRF
→ chunk/unit final collapse
→ source hydration
→ unit relevance metrics
→ query trace v2
→ researchctl export/import parity
```

Generated representation, embedding, retrieval, fusion, hydration, reranking, generation, evaluation, and prepared product execution semantics are now native.

## Implemented through Phase 8

The RAG repository now contains the canonical v2 contracts/compiler, pure Go/JavaScript authoring model, native operator registry, immutable materialization artifacts, shared static preparation, query-local topological execution, target-aware evaluators, authoritative traces, `researchctl-runner-stdio/v1` worker, public-SDK researchctl adapter, RAG-owned study/preview commands, and a researchctl-independent prepared product runtime. A standard-library HTTP host demonstrates strict online request, citation, timeout, concurrency, trace, and failure policies. Product qualification freezes exact deployment manifests into a byte-equivalent study pipeline. Final cutover gates remove competing database/routes/UI/runtime surfaces and enforce schema, generated declaration, fuzz, race, security, frontend, custody and dependency invariants.

Researchctl is now fully domain-neutral: its former RAG packages, command, schemas, help pages, examples, and registrations were destructively removed. RAG catalog aliases and manifest lineage live only in `rag-evaluation-system`.

## Scientific status

This ticket began as architecture/design and now tracks implementation. It does not freeze an adjudicated benchmark or claim model-quality results. The rag-sol2 deterministic oracle is retained only as a canonical parity fixture. The 148-query ten-cell matrix is explicitly `candidate`, uses fixture generators/hash embeddings, and is not comparable to frozen real-provider TTC baselines. Corpus judgments, providers, and holdouts remain separately unfrozen and unreviewed.

## Status

- Research and repository inventories: complete.
- External source capture: complete.
- Architecture and API design: complete.
- Normalization probe: complete and deterministic.
- Ticket bookkeeping, validation, and reMarkable publication: complete.
- Greenfield simplification audit: complete; the target has one RAG-owned contract, API, adapter, CLI, and worker over researchctl's domain-neutral laboratory/process protocol, with destructive prototype deletion.
- Implementation: complete; Phases 0–8 and all acceptance gates are closed.
- Detailed implementation ledger: eight phases plus baseline gates in `tasks.md`.

## Tasks

See [tasks.md](./tasks.md). The task ledger tracks all research/design gates and final publishing steps.

## Changelog

See [changelog.md](./changelog.md).

## Ticket structure

```text
design-doc/  primary architecture and implementation guide
reference/   evidence catalogue and chronological diary
scripts/     executable design probes and phased acceptance gates
sources/     external captures and local probe output
tasks.md     completion ledger
changelog.md major ticket changes
```
