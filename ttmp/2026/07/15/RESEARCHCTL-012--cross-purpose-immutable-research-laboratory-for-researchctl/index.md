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
Summary: "Design a domain-neutral research laboratory in researchctl by combining its mutable claim/evidence/decision graph and workbench with RAG's canonical immutable specifications, append-only runs, artifact compatibility checks, and explicit laboratory API."
LastUpdated: 2026-07-15T13:42:00-04:00
WhatFor: "Coordinate the design and phased implementation of one experiment platform used by CPU/GPU codesign, RAG evaluation, and coding-agent skill improvement experiments."
WhenToUse: "Start here when implementing or reviewing the cross-purpose laboratory, runner protocol, generic manifests, JS API, domain adapters, or migration plan."
---

# Cross-purpose immutable research laboratory for researchctl

## Overview

This ticket proposes turning `researchctl` into a cross-purpose research laboratory. The existing research graph, JavaScript project DSL, deterministic workspace materialization, report renderer, review rules, and browser workbench remain the control plane. Generic functionality extracted from the RAG experiment system supplies canonical immutable specifications, artifact compatibility validation, append-only runs/events/traces, immutable terminal summaries, and human adjudication.

RAG retrieval, CPU/GPU codesign simulation, and coding-agent skill evaluation remain separate domains. Each domain keeps its typed builder and executor, compiles into one generic specification, and emits one generic run manifest. The research graph remains mutable; the execution ledger is append-only.

## Deliverables

- [Cross-purpose research laboratory architecture and implementation guide](design-doc/01-cross-purpose-research-laboratory-architecture-and-implementation-guide.md)
- [Investigation diary](reference/01-investigation-diary.md)
- [Implementation task list](tasks.md)
- [Ticket changelog](changelog.md)

## Proposed target

```mermaid
flowchart LR
    Graph[researchctl research graph] --> Lab[generic laboratory]
    RAG[RAG adapter] --> Lab
    Code[codesign adapter] --> Lab
    Agent[agent-eval adapter] --> Lab
    Lab --> Ledger[(append-only SQLite ledger)]
    Ledger --> Graph
    Ledger --> UI[workbench and reports]
```

## Key decisions

1. The generic laboratory kernel belongs in `researchctl`.
2. The mutable project graph and immutable run ledger remain separate and are linked explicitly.
3. Domain-specific builders compile into a generic specification; domain vocabulary does not leak into the core.
4. Generic manifests and external runners are the primary cross-repository integration boundary.
5. Laboratory migrations are explicit and never run implicitly on read-only open.
6. Automated relevance labels and skill findings remain candidates until human adjudication.

## Current status

The analysis and implementation guide are complete and ready for architecture review. No production code has been moved yet. Twelve phased implementation and decision tasks are open. The first implementation step is Phase 0: freeze canonical RAG and codesign fixtures before defining new core identities.

## Important cautions

- `researchctl experiment run` is currently codesign-specific.
- `experiment import-manifest` accepts only codesign manifests and is dry-run-only.
- The current plugin registry has no experiment runner extension.
- RAG's latest `pkg/raglab/laboratory.go` and Goja module work are uncommitted in the inspected worktree; use them as design evidence, not a stable dependency.
- The parent RAG workspace's `go.work` declares Go 1.25 while modules require 1.26.x. Module-isolated tests pass with `GOWORK=off`; integrated workspace testing requires alignment.

## Tasks

See [tasks.md](./tasks.md) for the ordered implementation phases and unresolved decisions.

## Changelog

See [changelog.md](./changelog.md) for investigation and delivery updates.
