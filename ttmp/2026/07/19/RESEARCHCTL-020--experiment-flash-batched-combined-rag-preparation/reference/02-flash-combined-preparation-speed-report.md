---
Title: Flash combined preparation speed report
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
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/combined_prepare.go
      Note: |-
        Combined Flash batch implementation measured here.
        Combined batch implementation measured by report
ExternalSources: []
Summary: Initial bounded speed evidence for Flash combined preparation; not a quality evaluation or adoption decision.
LastUpdated: 0001-01-01T00:00:00Z
WhatFor: Record measured wall-clock results and limitations before extending the matrix.
WhenToUse: Read before interpreting RESEARCHCTL-020 performance claims.
---


# Flash combined preparation speed report

## Scope

This is a **speed-only prototype result**. The new operator `representations.combined-summary-questions/v1` takes ordered chunks, batches up to two chunks/request, asks Flash for one summary plus four questions per chunk, validates IDs/cardinality, and materializes the existing `summary`/`question` representations. It does not retry malformed batches or fall back to another provider.

The configured Flash host uses Flash for `generator-primary` in this first vertical slice, so query-time answer generation is also Flash. That is a known confounder: this run proves the combined preparation path operates end-to-end, but it is not a clean preparation-only comparison with the primary-GLM answer profile. A follow-up must add named multi-generator routing before an adoption claim.

## Inputs and contract

- Canonical compact TTC subset: 10 documents, 10 judged queries, 2,825 bytes of source text.
- Combined batch size: 2 chunks/request.
- Questions per chunk: 4.
- Maximum batch input: 6,000 runes.
- Flash prompt manifest: `ttc-combined-preparation-v1`.
- Exact input/output mapping: every requested chunk ID must appear exactly once; every item requires one non-empty summary and four non-empty questions.

## Measured runs

The matrix uses isolated empty cache/checkpoint hosts and the compact canonical 10-document/10-query TTC subset. To avoid the slow primary answer path while measuring preparation, the matrix routes both preparation and answers to Flash; the report subtracts completed query times from cold wall time as an approximate preparation/process remainder. This remains a speed-only proxy, not a quality comparison.

| Batch | Run | Outcome | Cold wall | Completed query time | Approx. preparation/process remainder |
|---:|---|---|---:|---:|---:|
| 1 | `run_01KXYQQQCJQNE0BNXHP5Q7CR4G` | succeeded | 137.57 s | 83.254 s | **54.316 s** |
| 2 | `run_01KXYQVY53V1NW9570VVFR2QWX` | succeeded | 116.93 s | 79.173 s | **37.757 s** |
| 4 | `run_01KXYQZGRYTE19WCEHXVV912JR` | query-time failure | 28.77 s | 0 | N/A; preparation completed before an answer citation validation failure |

Warm confirmation:

| Batch | Run | Outcome | Wall time |
|---:|---|---|---:|
| 1 | `run_01KXYR1AHABXA25R6Y79G58TJ7` | succeeded | 0.21 s |
| 2 | `run_01KXYR1AV539M33KX29GWRY88T` | succeeded | 0.20 s |

Batch 2 reduced the approximate cold preparation/process remainder by **16.559 seconds (30.5%)** versus batch 1 on this bounded corpus. Batch 4 did not fail during combined preparation; it reached `generate.answer` and then failed because Flash returned a citation string formatted as `[chunk:...]`, which strict citation validation rejected. No retry/fallback was used.

A fresh one-document observation run `run_01KXYRN6N9CRK4WPDH367BK9CG` emitted durable `rag.phase.progress/v1` frames for `combined-preparation`: start (`total: 1`) and completion (`cacheMisses: 1`, `providerCalls: 1`). This proves provider-call/cold-cache observations are available without source-text leakage.

## Baseline context and limits

The earlier primary-GLM compact ten-document cold matrix completed in 119.06 s, with roughly 82.26 s of query work and approximately 36.8 s of preparation/process time. This cannot be treated as a provider-normalized baseline because Flash handled all generation in the speed matrix. The named routing prototype exists, but its primary-answer attempt `run_01KXYQ5672HS5NX12W56GC1HXJ` timed out at the 120-second query cap.

No quality conclusion is made. The combined operator also currently has no per-batch generation-cache envelope; prepared-corpus persistence supplies warm reuse, but a production adoption needs explicit batch cache identity and malformed-output/cancellation coverage.

## Result and recommendation

**Result:** batch 2 is the successful bounded speed configuration. It demonstrates an approximately 30.5% reduction in the cold preparation/process remainder over batch 1 and warm reuse under one second.

**Recommendation:** retain batch 2 as an experimental preparation variant only. Do not replace the primary preparation path yet. Before adoption, add batch cache identity, strict malformed/cancellation tests, provider call-count observations, and a preparation-only benchmark path that preserves the primary GLM answer provider. Batch 4 remains inconclusive because its query-time Flash citation failure prevents a comparable complete run.
