---
Title: Cross-purpose immutable research laboratory for researchctl
Ticket: RESEARCHCTL-012
Status: active
Topics:
    - researchctl
    - experiments
    - architecture
    - javascript-bindings
    - implementation-guide
DocType: index
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: "Design a coherent domain-neutral research laboratory with core-owned execution identity, project-local append-only runs and attempts, verified artifacts, portable run exports, external runner supervision, and privilege-separated JavaScript APIs."
LastUpdated: 2026-07-15T20:01:03Z
WhatFor: "Coordinate the walking-skeleton implementation of one experiment platform used by remodelled codesign, RAG evaluation, and coding-agent skill improvement workflows."
WhenToUse: "Start here when implementing or reviewing execution identity, runs and attempts, project-local storage, run exports, runner framing, JS capabilities, domain remodelling, or phase status."
---

# Cross-purpose immutable research laboratory for researchctl

## Overview

This ticket coordinates turning `researchctl` into a cross-purpose research laboratory. The existing research graph, deterministic workspace materialization, report renderer, review rules, and browser workbench remain the control plane. A new project-local laboratory supplies core-owned execution identity, runs and operational attempts, verified artifacts, structured observations, write-once summaries, portable run exports, and append-only reviews.

RAG retrieval, codesign simulation, and coding-agent evaluation remain separate domains. Their current implementations are prototypes and evidence sources, not compatibility contracts: schemas, fingerprints, commands, package boundaries, and artifact layouts may be changed or removed to produce a coherent ecosystem. Typed domain plans compile into one generic execution identity, while live execution and offline run export remain separate contracts.

## Deliverables

- [Cross-purpose research laboratory architecture and implementation guide](design-doc/01-cross-purpose-research-laboratory-architecture-and-implementation-guide.md)
- [Investigation diary](reference/01-investigation-diary.md)
- [Phase 0 contract freeze](reference/02-phase-0-contract-freeze.md)
- [Implementation task list](tasks.md)
- [Ticket changelog](changelog.md)

## Proposed target

```mermaid
flowchart LR
    Graph[researchctl research graph] --> Lab[generic laboratory]
    RAG[remodelled RAG adapter] --> Lab
    Code[codesign reference workload] --> Lab
    Agent[agent-eval adapter] --> Lab
    Lab --> Ledger[(project-local runs and attempts)]
    Ledger --> Graph
    Ledger --> UI[workbench and reports]
```

## Key decisions

1. The generic laboratory kernel belongs in `researchctl`, with a narrow public contract and initially internal implementations.
2. The mutable graph and application-enforced append-only project-local ledger remain separate and are linked by stable project/experiment/run IDs.
3. The core owns final execution identity; versioned domain canonicalizers are pure and deterministic.
4. Scientific runs and operational attempts are distinct.
5. Execution specifications, completed run exports, and live runner framing are separate contracts.
6. Structured JSON is the authoritative metric value; artifacts are digest- and path-verified.
7. `require("researchctl")` remains pure; privileged operations live in explicitly enabled `require("researchctl/lab")`.
8. Codesign and RAG may be remodelled through hard cutovers rather than compatibility shims.
9. Automated interpretations remain candidates until append-only review; deterministic validations remain measurements.

## Current status

Phases 0 and 1 are complete. Commit `cbab642cc8809dd44302f4e9fd28d015ebdbf5c3` implements project schema v2, strict laboratory contracts and canonicalization, project-local SQLite migrations and append-only tables, artifact verification, transactional/idempotent run-export import, and read-only CLI queries. The frozen codesign export imports into a fresh ledger, preserves its structured metric and canonical digest, links to `EXP-001`, queries back byte-identically, and reimports as a no-op. Full Go, race, vet, lint, frontend typecheck, frontend test, and Phase 0 acceptance checks pass. Phase 2—native execution through runs, attempts, and observations—is next.

## Important cautions

- `researchctl experiment run` is currently codesign-specific.
- `experiment import-manifest` accepts only codesign manifests and is dry-run-only.
- The current plugin registry has no experiment runner extension.
- RAG's latest `pkg/raglab/laboratory.go` and Goja module work are uncommitted design evidence and may be deleted rather than stabilized.
- No prototype identity, CLI, manifest, artifact layout, or database schema is promised compatibility.
- Project schema v2 is a hard cutover: every project requires an authored `PRJ-*` ID.
- The parent RAG workspace's `go.work` declares Go 1.25 while modules require 1.26.x. Module-isolated tests pass with `GOWORK=off`; integrated workspace testing requires alignment.

## Tasks

See [tasks.md](./tasks.md) for the ordered implementation phases and unresolved decisions.

## Changelog

See [changelog.md](./changelog.md) for investigation and delivery updates.
