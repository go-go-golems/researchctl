---
Title: Integrate resumable workflow orchestration for long-running RAG preparation
Ticket: RESEARCHCTL-022
Status: complete
Topics:
    - architecture
    - implementation-guide
    - researchctl
DocType: index
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: Study and implementation guides for scraper-backed resumable RAG preparation and a Go/JavaScript progress-event architecture for internal consumers and live dashboards.
LastUpdated: 2026-07-20T14:19:27.098294711-04:00
WhatFor: Plan durable batch preparation, selective recovery, researchctl evidence events, internal JavaScript event processing, and live dashboard delivery without inventing another orchestration ledger.
WhenToUse: Use before implementing scraper hardening or RAG preparation workflow phases described by RESEARCHCTL-022.
---



# Integrate resumable workflow orchestration for long-running RAG preparation

## Overview

This ticket analyzes scraper v0.0.4 and the current researchctl/RAG execution stack, then designs a durable preparation workflow for long provider-backed batches. The central recommendation is to extend the scraper integration already present in `rag-evaluation-system`: researchctl remains the immutable experiment ledger, scraper owns granular work state, and RAG code owns provider/domain semantics.

The design identifies mandatory scraper hardening before live adoption: automatic lease heartbeat, recoverable dependency blocking after manual retry, true bounded single-process concurrency, observer wiring, idempotent run attachment, and accurate cycle accounting.

A companion design now specifies the progress event plane: a typed Go contract, bounded process-local fan-out, reuse of go-go-goja's existing connected EventEmitter support, researchctl post-commit replay, SSE dashboards, and an optional later Redis Streams scale-out path.

## Key Links

- [Scraper workflow engine integration architecture and implementation guide](./design-doc/01-scraper-workflow-engine-integration-architecture-and-implementation-guide.md)
- [EventEmitter progress events and live dashboard architecture](./design-doc/02-eventemitter-progress-events-and-live-dashboard-architecture.md)
- [Investigation diary](./reference/01-investigation-diary.md)
- [Tasks](./tasks.md)
- [Changelog](./changelog.md)

## Status

Current status: **active**

## Topics

- architecture
- implementation-guide
- researchctl

## Tasks

See [tasks.md](./tasks.md) for the current task list.

## Changelog

See [changelog.md](./changelog.md) for recent changes and decisions.

## Structure

- design/ - Architecture and design documents
- reference/ - Prompt packs, API contracts, context summaries
- playbooks/ - Command sequences and test procedures
- scripts/ - Temporary code and tooling
- various/ - Working notes and research
- archive/ - Deprecated or reference-only artifacts
