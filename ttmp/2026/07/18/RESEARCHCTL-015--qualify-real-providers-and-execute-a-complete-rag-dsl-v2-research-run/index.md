---
Title: Qualify real providers and execute a complete RAG DSL v2 research run
Ticket: RESEARCHCTL-015
Status: complete
Topics:
    - architecture
    - experiments
    - implementation-guide
    - researchctl
    - security
DocType: index
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: Implement and qualify one complete RAG DSL v2 candidate run using real generation, embeddings, reranking, schemas, exact manifests, persistent cache, source citations, measured usage and cost, and the normal researchctl worker lifecycle with no fixture fallback.
LastUpdated: 2026-07-19T11:14:28.409508897-04:00
WhatFor: Track the transition from RESEARCHCTL-014's deterministic fixture profile to one exact, audited, end-to-end real-provider v2 execution profile.
WhenToUse: Use for all design, implementation, review, testing, and run evidence related to the first complete real-provider RAG DSL v2 study.
---


# Qualify real providers and execute a complete RAG DSL v2 research run

## Overview

RESEARCHCTL-014 completed the canonical RAG DSL v2 architecture and proved its compiler, native operators, worker boundary, product runtime, traces, artifact lineage, and researchctl integration with deterministic fixture providers. The checked-in `rag-worker` and reference product server still construct those fixtures. RESEARCHCTL-015 closes that host-level gap.

The end goal is one bounded candidate study executed through the normal JavaScript → compiler → adapter → researchctl → process worker → native engine path in which every provider-backed stage is real: structured summaries, synthetic questions, corpus and query embeddings, cross-encoder reranking, and grounded answer generation. The run must bind exact model and prompt manifests, use a strict schema validator and persistent content-addressed cache, preserve source-evidence citations, record usage and cost, export through researchctl, reconstruct canonical intent, and explicitly declare `fixtureProviders: false`.

This ticket does not automatically create an adjudicated benchmark. The first complete run remains `candidate` with `benchmarkClaim: false` until a separate benchmark-freeze effort establishes human judgments, holdouts, and a publication protocol.

## Current status

- Ticket and documentation structure created.
- Current fixture-only host wiring mapped with line-anchored evidence.
- Intern-facing architecture, API, security, qualification, implementation, and acceptance guide written.
- Forty-one implementation and delivery tasks organized across Phases 0-7.
- Phase 0 has qualified and selected local Ollama embedding/generation plus the merged Geppetto llama.cpp BGE reranker profile; prompt/schema and pricing policy freeze remains open.
- Provider-host implementation has not started.

## Primary deliverable

- [Real-provider RAG DSL v2 architecture and implementation guide](./design-doc/01-real-provider-rag-dsl-v2-architecture-and-implementation-guide.md)

The guide contains:

- current-state and gap analysis;
- package and dependency architecture;
- proposed host configuration and provider capability contracts;
- generator, embedder, reranker, manifest, schema, cache, and redaction APIs;
- execution and trust-boundary diagrams;
- pseudocode for each adapter and the process flow;
- provider qualification requirements;
- a complete first-study definition;
- seven implementation phases with exit gates;
- test, security, review, and acceptance checklists;
- decision records, alternatives, risks, and exact file references.

## Supporting documents

- [Investigation diary](./reference/01-investigation-diary.md)
- [Task tracker](./tasks.md)
- [Changelog](./changelog.md)

## End-state acceptance

The ticket is complete only when a researchctl export proves one candidate execution with:

- real summary and question generation;
- real corpus and query embeddings from one exact model manifest;
- native BM25/vector retrieval, channel-local collapse, weighted RRF, and hydration;
- real cross-encoder reranking over source evidence;
- real grounded answer generation with valid hydrated source citations;
- exact model, prompt, tokenizer, truncation, request, and adapter identities;
- schema validation, cache outcome, usage, cost, timing, failures, metrics, and artifact lineage;
- `fixtureProviders: false` and no implicit fallback;
- canonical specification reconstruction and unchanged immutable inputs.

## Relationship to RESEARCHCTL-014

RESEARCHCTL-015 extends the completed v2 host profile. It must not reopen these accepted boundaries:

- JavaScript remains pure authoring.
- RAG semantics and contracts remain in `rag-evaluation-system`.
- Researchctl remains domain-neutral.
- The RAG-owned adapter imports the public researchctl laboratory SDK.
- Product runtime remains independent of researchctl.
- Unsupported behavior fails explicitly.
- Generated representations remain distinct from citable source evidence.
- Retired prototype runtimes remain deleted.

## Tasks

See [tasks.md](./tasks.md). Documentation tasks D0.1-D0.4 establish the ticket. Implementation tasks P0.1-P7.4 proceed from provider freeze through final real candidate execution and hardening.
