---
Title: Flash batched combined preparation experiment design
Ticket: RESEARCHCTL-020
Status: active
Topics:
    - rag
    - evaluation
    - experiments
    - researchctl
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/prepared_store.go
      Note: |-
        Prepared-corpus persistence that must distinguish experimental variants.
        Prepared-corpus persistence and variant identity boundary
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/rank.go
      Note: Query-time answer generation remains outside the preparation experiment.
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go
      Note: |-
        Existing per-chunk bounded preparation execution and generation-cache identity.
        Current per-chunk two-phase preparation, worker pool, and cache identity baseline
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/provider_set.go
      Note: |-
        Profile resolution, effective settings fingerprints, and concurrency gates.
        Profile resolution and effective-settings identity baseline
ExternalSources: []
Summary: Speed-only experiment design for Flash-backed combined, multi-chunk RAG preparation.
LastUpdated: 0001-01-01T00:00:00Z
WhatFor: Measure whether one Flash request can prepare summaries and questions for multiple chunks faster than the current two-stage per-chunk path.
WhenToUse: Use when implementing or reviewing RESEARCHCTL-020; do not use this document as a quality evaluation plan.
---


# Flash batched combined preparation experiment design

## Executive Summary

The current preparation path makes two generation calls for every chunk: one structured-summary call, then one synthetic-question call whose input is that summary. On the historical full corpus this means thousands of provider calls before any evaluation query can execute. RESEARCHCTL-020 creates a separate, speed-only experiment that changes preparation only: Umans Flash produces one structured response containing a summary and questions for several chunks in one request.

The experiment preserves the current query-time path: embeddings, retrieval, reranking, primary-GLM grounded answers, citations, metrics, and checkpoint semantics are not optimization targets. The output must still materialize exactly one `summary` representation and the configured number of `question` representations per source chunk. The result is therefore comparable operationally without claiming that retrieval or answer quality is unchanged.

## Problem Statement

`representationOperator.Execute` in `pkg/ragoperators/represent.go` constructs one work item per chunk. `representations.structured-summary/v1` and `representations.synthetic-questions/v1` execute as separate provider phases. The latter has `count: 4`, but that count is four questions inside one provider response—not four calls. Thus a chunk normally costs two calls. The current safe concurrency cap of three protects GLM but also exposes round-trip latency.

The full TTC source has approximately 2.15 MB of records. With recursive 1,200-rune chunks it has on the order of 1,800 or more chunks, making the existing arrangement roughly 3,600 preparation generation calls. Prepared-corpus persistence prevents repeat work after a successful cold preparation, but it does not reduce first-run time. The purpose here is to reduce first-run provider round trips and wall clock time.

## Scope and non-goals

### In scope

- A new preparation-only operator/version and immutable prompt/schema manifests.
- Flash profile use only for the experimental preparation generation provider.
- Combined `summary + questions` responses, optionally for multiple chunks per request.
- Deterministic chunk batching, stable chunk IDs, strict response cardinality, cache/prepared identity, progress, and speed measurement.
- Cold and warm timing comparisons across batch sizes 1, 2, and 4, subject to explicit request-token limits.

### Out of scope

- Declaring retrieval, question, summary, citation, or answer quality improved.
- Changing the primary GLM query-time answer profile.
- Retrying malformed Flash responses, silently falling back to GLM, or accepting missing chunk outputs.
- Changing the currently authorized RESEARCHCTL-016 study definition.

## Proposed operator contract

Introduce a distinct operator such as `representations.combined-summary-questions/v1`. It receives chunks and emits the same representation families used today:

```text
chunks ──> combined Flash batch ──> summary representations
                                └─> question representations
```

A request contains a bounded ordered list of items:

```json
{
  "items": [
    {"chunkId": "chunk:...", "text": "..."},
    {"chunkId": "chunk:...", "text": "..."}
  ],
  "questionsPerChunk": 4
}
```

Its strict output schema is an ordered-or-keyed list with one item for every input ID:

```json
{
  "items": [
    {
      "chunkId": "chunk:...",
      "summary": "...",
      "questions": ["...", "...", "...", "..."]
    }
  ]
}
```

Validation rules are non-negotiable:

1. Every returned `chunkId` must match an input ID exactly.
2. Every input ID occurs exactly once.
3. Each item has one non-empty summary and exactly the configured question count.
4. Response order never establishes identity; IDs do.
5. Any violation fails the full batch. There is no per-item retry or fallback.
6. Materialized representations retain the existing parent chunk/unit/citation identities.

## Batching policy

The experiment factor is **chunks per generation request**, not documents per evaluation query. The user-visible request can carry source text from multiple documents because chunks may belong to different documents. A batch must be formed deterministically after chunk ordering:

```text
sorted chunks
  -> append until count == batchSize or estimated token budget would be exceeded
  -> issue one request
  -> map validated outputs back by chunk ID
```

Use both a count limit and a conservative input-token/rune budget. Batch size 4 is a target, not a right to exceed the model context window. Oversized chunks form singleton batches. The factor matrix begins with 1, 2, and 4 chunks/request; only configurations satisfying the cap and contract may proceed.

## Identity, cache, and resume design

This is a distinct experimental pipeline, not a reinterpretation of cached `structured-summary` or `synthetic-questions` values. Its generation/cache identity must bind:

- operator ref/version;
- canonical batch configuration (`batchSize`, question count, input budget);
- ordered chunk IDs and text digests;
- combined prompt and output-schema manifests;
- Flash model manifest and effective non-secret settings fingerprint;
- output representation policy.

Prepared-corpus identity must consequently change for every Flash/batch/operator configuration. A warm result only means the exact same variant was reopened; it cannot be compared as a cold speed result.

## Provider topology

Use an explicit Flash preparation provider key, for example `generator-preparation-flash`, backed by the existing `umans-flash` profile and its immutable model manifest. Keep `generator-primary` as the primary GLM profile for `generate.answer`. The provider set must validate each profile/model-manifest agreement before work and report both effective settings fingerprints in its capabilities descriptor.

The Flash request concurrency needs its own measured cap. Start at one to establish reliable request sizing, then measure two and three only if rate limits and provider behavior are stable. Do not reuse the GLM cap as evidence that Flash can sustain it.

## Measurement plan

This is a performance experiment. Collect the following per run and per phase:

- cold preparation wall time and warm reopen time;
- number of input chunks, documents represented, batches, Flash calls, successful outputs, and failures;
- effective chunks/request and source runes/request distributions;
- summary/question phase time in the baseline versus combined phase time;
- provider input/output token usage where reported;
- prepared bundle size, cache hits/misses, and index-build time;
- query evaluation is run only as a smoke to prove output compatibility, not scored as a quality winner.

Report speedups relative to the existing two-call-per-chunk preparation baseline. Include failed runs and cap violations; do not average them away.

## Decision records

### DR-1: Keep combined preparation a separate operator

**Decision:** Use a new operator/version instead of adding a hidden mode to existing summary/questions operators.

**Rationale:** It gives cache and prepared bundles unambiguous lineage, keeps the current authorized pipeline reproducible, and makes the experiment removable.

**Consequence:** There is some new plumbing, but no silent change to current study behavior.

### DR-2: Treat a malformed batch as failed

**Decision:** No partial salvage, retry, or fallback.

**Rationale:** Missing/misattributed output would corrupt speed measurements and preparation provenance. A batch is the atomic provider operation.

### DR-3: Optimize speed only

**Decision:** Do not use retrieval/answer metrics to select a winner.

**Rationale:** The user requested speed measurement. Quality may be recorded as an observation later, but does not decide this experiment.

## Implementation phases

1. Freeze manifests, response schema, batch contract, and profile topology.
2. Add the combined operator and strict codec with unit tests.
3. Wire Flash preparation provider and independent concurrency/configuration.
4. Add experiment DSL/study variants for baseline, combined-one-chunk, combined-two-chunk, and combined-four-chunk.
5. Add timing/call-count observations and cache/prepared identity tests.
6. Run canonical bounded cold/warm speed matrix.
7. Publish a speed report and recommendation; do not merge into RESEARCHCTL-016 without a separate decision.

## Risks and controls

| Risk | Control |
|---|---|
| Batch output omits or swaps chunks | IDs, exact cardinality validation, deterministic mapping, failure on mismatch. |
| Large batches regress latency/context behavior | Count and token budgets; matrix starts at one. |
| Flash hides provider failure behind a fallback | No fallback; failures are recorded as failed attempts. |
| Cache incorrectly crosses variants | Explicit operator/batch/model/prompt/schema/settings identity. |
| Speed result confounded by warm cache | Separate empty-host cold runs and persisted warm runs. |
| Quality mistaken for validated | Report labels every result as speed-only. |

## References

- `pkg/ragoperators/represent.go`
- `pkg/ragproviders/provider_set.go`
- `pkg/ragengine/prepared_store.go`
- RESEARCHCTL-019 bounded benchmark report
