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

| Case | Run | Outcome | Wall time | Notes |
|---|---|---|---:|---|
| One-document combined Flash cold | `run_01KXYPKPK25DH8V2HPQ81BF42M` | succeeded | 14.45 s | End-to-end Flash vertical slice. |
| Ten-document combined Flash cold | `run_01KXYPMN3PGRVJ937050HQ4X9Y` | succeeded | 152.72 s | Ten query completions totalled 119.288 s. Implied preparation/process remainder: about 33.43 s. |
| Ten-document combined Flash warm | `run_01KXYPSHW9P5780AMCA30SSQ85` | succeeded | 0.20 s | Prepared corpus and query checkpoints reused. |

The cold ten-document run stayed within the four-minute bounded cap. The warm result confirms the combined operator participates in prepared-corpus/checkpoint flow rather than bypassing it.

## Baseline context

The earlier primary-GLM compact ten-document cold matrix completed in 119.06 s, with roughly 82.26 s of query work and approximately 36.8 s of preparation/process time. The combined Flash vertical slice has approximately 33.43 s of preparation/process time. This suggests preparation-time parity/slight improvement in this tiny corpus, but it is **not sufficient evidence of a speedup** because:

1. provider profiles differ;
2. query-time generation differs;
3. only batch size 2 was measured;
4. one bounded corpus is too small to expose the intended round-trip reduction.

No quality conclusion is made.

## Result and recommendation

The combined schema/operator is operational and speed-safe enough to continue the experiment. Do not replace the primary preparation path yet. A follow-up routing prototype added a named Flash generator while keeping the primary model route; its one-document run `run_01KXYQ5672HS5NX12W56GC1HXJ` reached the 120-second attempt limit during query-time generation, so it does not supply a clean comparison. Next work is to validate named routing with a provider-identity test and a preparation-only execution mode, then measure batch sizes 1, 2, and 4 on the same corpus with isolated empty-host cold runs and report only preparation-stage/call-count differences.
