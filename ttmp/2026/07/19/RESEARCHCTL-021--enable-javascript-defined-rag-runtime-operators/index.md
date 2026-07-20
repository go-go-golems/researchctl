---
Title: Enable JavaScript-Defined RAG Runtime Operators
Ticket: RESEARCHCTL-021
Status: active
Topics:
    - rag
    - researchctl
    - javascript-bindings
    - architecture
DocType: index
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: Evidence-backed architecture and phased implementation plan for precise, reproducible JavaScript-defined RAG runtime operators.
LastUpdated: 2026-07-19T22:53:10-04:00
WhatFor: Track the contracts, runtime design, security boundary, implementation phases, and validation required to move experiment-specific RAG behavior from repeated Go changes into packaged JavaScript.
WhenToUse: Read before implementing or reviewing JavaScript operator packaging, v3 RAG contracts, worker Goja execution, typed codecs, provider capabilities, or researchctl package custody.
---

# Enable JavaScript-Defined RAG Runtime Operators

## Overview

RAG studies currently use JavaScript to author canonical pipeline data, while `rag-worker` executes only Go implementations from a static native registry. This ticket designs the platform boundary needed to package JavaScript operator source as immutable researchctl inputs, compile typed declarations and implementation digests into canonical execution, run operators in constrained Goja realms, and preserve provider, cache, prepared-state, checkpoint, trace, and laboratory evidence invariants.

The detailed guide recommends a parallel v3 contract and a fixture-first implementation. Pure deterministic transforms come first; typed materialization and observations follow; provider-backed structured generation is enabled only after interruption, confinement, identity, and replay tests pass.

## Key Links

- [Architecture, contracts, and implementation guide](./design-doc/01-goja-runtime-operator-extensibility-architecture-guide.md)
- [Investigation diary](./reference/01-investigation-diary.md)
- [Tasks](./tasks.md)
- [Changelog](./changelog.md)

## Status

Current status: **active**

## Topics

- rag
- researchctl
- javascript-bindings
- architecture

## Tasks

See [tasks.md](./tasks.md) for the current task list.

## Changelog

See [changelog.md](./changelog.md) for recent changes and decisions.

## Structure

- design-doc/ - Architecture and design documents
- reference/ - Prompt packs, API contracts, context summaries
- playbooks/ - Command sequences and test procedures
- scripts/ - Temporary code and tooling
- various/ - Working notes and research
- archive/ - Deprecated or reference-only artifacts
