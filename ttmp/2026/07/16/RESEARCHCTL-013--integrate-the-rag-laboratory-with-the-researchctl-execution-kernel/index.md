---
Title: Integrate the RAG laboratory with the researchctl execution kernel
Ticket: RESEARCHCTL-013
Status: complete
Topics:
    - architecture
    - experiments
    - implementation-guide
    - researchctl
DocType: index
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: Coordinated extraction of a pure RAG specification and observation-only runner, integrated with researchctl-owned identity, lifecycle, artifact custody, persistence, export, and import.
LastUpdated: 2026-07-17T12:56:12.798492455-04:00
WhatFor: Track the complete RAG integration from contract freeze through TTC parity, expansion import, documentation, and hardening.
WhenToUse: Use as the entry point for all RESEARCHCTL-013 design, implementation, review, and continuation work.
---


# Integrate the RAG laboratory with the researchctl execution kernel

## Overview

RESEARCHCTL-013 integrates the operational RAG semantics proven in the TTC prototype with the domain-neutral researchctl laboratory kernel. The integration is deliberately not a general cleanup. RAG remains responsible for corpus, chunk, retrieval, fusion, reranking, evaluation, and trace semantics; researchctl becomes the sole authority for execution identity, runs, attempts, retries, timestamps, ordering, artifacts, persistence, export, and import.

The first supported slice covers raw chunks, BM25, vector retrieval, reciprocal-rank fusion, document collapse, optional existing reranking, and retrieval metrics. Features represented by the current DSL but not executed correctly must fail explicitly until implemented.

## Current status

Phases 0–7 are complete. The pure versioned RAG contract, observation-only executor, strict external worker, researchctl adapter, verified input lineage, native 20-card parity, 148-card external import/native rerun parity, operator surface, hardening, and coherent prototype lifecycle cutover are implemented and validated. Researchctl is the only supported native lifecycle authority. Candidate results remain provisional pending separate human adjudication and holdout work.

## Key links

- [Architecture and implementation guide](design-doc/01-rag-laboratory-integration-architecture-and-implementation-guide.md)
- [Implementation diary](reference/01-implementation-diary.md)
- [Phase 4 native parity results](analysis/01-phase-4-native-ttc-parity-results.md)
- [Phase 5 expansion import and rerun](analysis/02-phase-5-expansion-import-and-native-rerun-results.md)
- [Phase 7 hardening and handoff](analysis/03-phase-7-hardening-cleanup-and-handoff.md)
- [Operator and API reference](reference/05-phase-6-rag-operator-and-api-reference.md)
- [Task ledger](tasks.md)
- [Changelog](changelog.md)
- Parent architecture program: `RESEARCHCTL-012`

## Phase summary

1. **Phase 0:** baseline, ticket, evidence, workspace alignment, and initial delivery.
2. **Phase 1:** freeze the pure RAG domain payload, schemas, validation, traces, and identities.
3. **Phase 2:** extract pure DSL export and observation-only RAG execution.
4. **Phase 3:** implement the researchctl runner adapter and verified input resolver.
5. **Phase 4:** execute and compare the native 20-card TTC baseline.
6. **Phase 5:** import and natively rerun the 148-card development evidence.
7. **Phase 6:** complete operator surfaces, references, examples, and report corrections.
8. **Phase 7:** harden, clean up superseded paths, validate, and hand off.

## Non-negotiable boundaries

- No RAG-specific columns or lifecycle branches in the researchctl core schema.
- No run, attempt, timestamp, sequence, or terminal authority in the RAG DSL/runner.
- No silent execution fallback for filters, representations, collapse, reranking, or metrics.
- No promotion of candidate development results to frozen benchmark claims.
- No destructive prototype cleanup before native parity and import evidence exist.

## Topics

- architecture
- experiments
- implementation-guide
- researchctl
