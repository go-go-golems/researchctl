---
Title: Bounded real-provider candidate run report
Ticket: RESEARCHCTL-015
Status: active
Topics:
    - experiments
    - implementation-guide
    - researchctl
    - security
DocType: analysis
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/real-provider-v2/study.js
      Note: |-
        Executed candidate study
        Candidate study definition
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/run.go
      Note: |-
        Researchctl execution and export boundary
        Researchctl run execution and export contract
ExternalSources: []
Summary: Report on a successful bounded, real-provider, candidate-labeled RAG DSL v2 study run.
LastUpdated: 2026-07-19T09:45:00-04:00
WhatFor: State what the bounded candidate run proves, what it does not prove, and what is required for the full candidate execution.
WhenToUse: Use as the handoff for expanding the bounded run to the full TTC candidate workload.
---


# Bounded real-provider candidate run report

## Executive result

The bounded candidate run succeeded through the full researchctl process boundary with real Ollama generation and embeddings, `fixtureProviders: false`, complete input custody, deterministic specification reconstruction, and a complete 23-operator retrieval trace. It is valid execution evidence, not a benchmark result.

The run does not establish retrieval quality because the one-query bounded evaluation has no relevance IDs. It also does not qualify reranking or grounded-answer generation because the configured reranker endpoint was unavailable and the study pipeline stops after source hydration.

## Identity

| Item | Value |
| --- | --- |
| Run | `run_01KXW33CZY428C67RE0ZHYXWQG` |
| Attempt | `attempt_01KXW33CZY10NTEKZ9MRM1W8SE` |
| Specification | `sha256:3a9baac9c1562ecb3da01a3414c0be1f0cb22c4a043e019b732d73875302c7c2` |
| Worker | `rag-worker/v2`, real profile |
| Claim label | `benchmarkClaim: false` |
| Corpus binding | `sha256:ae00cf9166db3d6d755c577abe0157078e4fbc301bf48bb05a12035c708a981b` |
| Evaluation binding | `sha256:0f15e38b37441621e82e6780922f844aca9fe50da342ae18e0b22d6f16cb3226` |

## What executed

The run completed unitization, recursive chunking, raw representation, structured summary generation, synthetic-question generation, representation merge, 768-dimensional embeddings, Bleve multi-index construction, six BM25/vector retrieval channels, seven parent/final collapse stages, weighted RRF fusion, and source-evidence hydration. Researchctl verified 11 artifacts and persisted one query trace with 23 successful operator events.

The bounded corpus produced two chunks and 60 merged representations/embeddings. The trace preserved source-only final evidence and did not treat generated summaries or questions as citations.

## Usage, cost, and storage

- Query latency: `244099 ms`.
- Generation usage: `3,754` input tokens and `1,547` output tokens.
- Embedding usage: `0` reported tokens because the Geppetto embedding interface does not expose usage telemetry.
- Provider cost: `{}`; no numeric zero was fabricated for unknown local pricing.
- Persisted storage metric: `1,274,749` bytes.

The latency is an operational warning: approximately four minutes for one bounded corpus is too slow for the full catalog on this host. The Mac-hosted provider should be preferred when reachable before a full candidate launch.

## Scientific interpretation

The execution validates plumbing and contract invariants:

1. real provider construction reaches the worker without fixture fallback;
2. input envelopes are staged and verified by content digest;
3. the canonical specification reconstructs byte-identically;
4. every retrieval stage emits a successful trace;
5. source hydration and derived/source evidence roles remain distinct;
6. unknown provider cost remains absent.

It does not validate ranking quality. Precision, recall, hit-rate, and NDCG are zero because the bounded evaluation query has no expected relevance IDs. These values must not be reported as model performance.

## Failure and limitation summary

- Full catalog preview: too many chunks for the available local serial generation budget.
- Full-corpus unitization: `agentsViewRuns` was incompatible with document-style TTC records; the candidate pipeline uses `units.identity`.
- Synthetic-question schema: the first bounded attempt exposed missing schema propagation; fixed in `55a7711`.
- Reranker: `127.0.0.1:18012` refused connections; no live reranking claim is made.
- Full candidate workload: not run; the bounded artifact is explicitly identified separately from the canonical full-catalog inputs.

## Recommendation

Do not launch the full TTC candidate dataset from this Linux/local-Ollama setup. First make the Mac-hosted generator/embedder and exact reranker reachable, repeat the capability and live probes, then run the full-catalog candidate with a measured timeout budget. Preserve this bounded run as the custody and trace regression baseline.
