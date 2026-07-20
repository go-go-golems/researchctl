---
Title: Investigation diary
Ticket: RESEARCHCTL-020
Status: active
Topics:
    - rag
    - evaluation
    - experiments
    - researchctl
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go
      Note: Existing two-call per-chunk preparation implementation and cache behavior.
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/prepared_store.go
      Note: Prepared corpus experiment identity and persistence boundary.
ExternalSources: []
Summary: Chronological record for the Flash combined/batched preparation speed experiment.
WhatFor: Preserve design decisions, commands, validation, failures, and benchmark evidence.
WhenToUse: Read before implementing, measuring, or reviewing RESEARCHCTL-020.
---

# Diary

## Goal

Capture the speed-only experiment that replaces two sequential per-chunk preparation calls with one Flash-backed combined request, optionally carrying multiple chunks/documents per request.

## Step 1: Create the isolated speed experiment ticket

Created RESEARCHCTL-020 as a separate experiment rather than modifying the authorized primary study. The ticket freezes the central distinction: preparation may use Umans Flash and combine/batch chunks, while query-time primary-GLM grounded answers remain unchanged. This preserves RESEARCHCTL-016 as a reproducible baseline and makes any speed result attributable to a distinct pipeline identity.

The design starts from the observed preparation cost: the existing pipeline makes one summary call and one synthetic-question call per chunk. Combining them can halve calls, while multi-chunk batching may reduce provider round trips further. Both optimizations require strict item IDs and cardinality checks so that a fast response cannot silently attach output to the wrong document.

### Prompt Context

**User prompt (verbatim):** "Create a new docmgr ticket to create a new preparation setup which uses umans-flash for the preparation and does the combined operator schema.

I actually want to experiment what happens when we ask also for summarizing/question generation more than one document per query. Can you set up a separate experiment for that? This is about measuring speed, not quality."

**Assistant interpretation:** Create a new isolated docmgr ticket and an implementation/measurement plan for Flash-backed combined summary/question preparation, including requests containing chunks from multiple documents, and evaluate performance rather than quality.

**Inferred user intent:** Reduce cold preparation latency and understand whether batching several documents/chunks into a Flash request improves throughput without conflating the result with the current authorized quality-oriented study.

### What I did

- Created ticket `RESEARCHCTL-020` with a design document and investigation diary.
- Added fifteen phased implementation, identity, validation, measurement, and delivery tasks.
- Mapped the current preparation path and defined a new combined output contract: each input chunk ID must map exactly once to one summary and the configured number of questions.
- Defined a speed-only batch matrix: one, two, and four chunks per Flash request, subject to an explicit token/rune budget.

### Why

- The existing per-chunk summary then question phases incur two provider round trips per chunk.
- A separate operator and study variant prevent cache/prepared-bundle collisions and preserve RESEARCHCTL-016 evidence.
- Exact response mapping is required because a batch may contain chunks from multiple documents.

### What worked

- `docmgr ticket create-ticket` created the isolated RESEARCHCTL-020 workspace.
- The design distinguishes call-count reduction from quality claims and keeps query-time answer generation outside scope.

### What didn't work

- N/A; no implementation or provider benchmark has been run yet.

### What I learned

- Synthetic question `count: 4` is one provider request returning four questions, not four separate provider requests.
- Therefore combining summary and questions reduces preparation from two calls per chunk to one; batching reduces requests further but increases atomic-failure scope.

### What was tricky to build

- A phrase like “more than one document per query” could accidentally imply changing evaluation queries. The design resolves that ambiguity by batching preparation chunks/documents inside one provider request only; evaluation queries and query-time pipeline semantics stay unchanged.
- The response must be keyed by stable chunk IDs because response order is not a safe identity contract when documents are batched.

### What warrants a second pair of eyes

- The combined response schema/cardinality rules and cache/prepared identity fields.
- Flash context/token-budget selection and its independent concurrency cap.
- The decision to treat a malformed batch as an all-or-nothing failure.

### What should be done in the future

- Implement the combined operator and Flash provider profile.
- Establish a bounded cold/warm speed matrix before recommending adoption.

### Code review instructions

- Start with `pkg/ragoperators/represent.go` to understand current work items, bounded workers, and generation cache identity.
- Review the new design doc before accepting any implementation that changes existing summary/question operators.
- Validate with unit/race/cache tests, then canonical cold/warm experiments with empty-host isolation.

### Technical details

Existing preparation topology:

```text
chunk -> structured-summary generation -> summary representation
chunk + summary -> synthetic-questions generation -> question representations
```

Target topology:

```text
ordered chunks (possibly from several documents)
  -> one Flash request with chunk IDs
  -> validated per-ID {summary, questions[]}
  -> existing summary/question representation families
```
