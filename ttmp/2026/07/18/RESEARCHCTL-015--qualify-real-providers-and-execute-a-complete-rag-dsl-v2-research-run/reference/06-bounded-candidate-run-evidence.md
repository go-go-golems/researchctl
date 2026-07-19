---
Title: Bounded candidate run and custody evidence
Ticket: RESEARCHCTL-015
Status: active
Topics:
    - experiments
    - researchctl
    - security
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/real-provider-v2/inputs.json
      Note: Canonical full-catalog input binding baseline; bounded run used a separately identified derived artifact
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/real-provider-v2/study.js
      Note: |-
        Candidate study executed through the real worker
        Candidate study executed through researchctl
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/run.go
      Note: Execution and export boundary
ExternalSources: []
Summary: Successful one-record candidate-labeled real-provider study run with exact reconstruction and input custody verification.
LastUpdated: 2026-07-19T09:45:00-04:00
WhatFor: Preserve immutable identity, trace, metric, and reconstruction evidence for the bounded candidate execution.
WhenToUse: Review before expanding from the one-record bounded candidate to the full catalog candidate workload.
---


# Bounded candidate run and custody evidence

## Scope and label

This run is a **bounded candidate-labeled execution**, not a benchmark claim and not the full TTC candidate dataset. It used one TTC source record extracted into a separately hashed local corpus manifest and one candidate evaluation query. The run exercised the full retrieval study through researchctl with `fixtureProviders: false`; it did not include reranking or grounded-answer generation because the study pipeline intentionally ends at hydrated retrieval evidence.

The full-catalog inputs remain separately defined in `experiments/real-provider-v2/inputs.json` and were validated against `data/rag-eval.db`. This bounded run's local artifacts have their own explicit SHA-256 identities below and must not be conflated with the full-catalog snapshot.

## Execution identity

- Researchctl run: `run_01KXW33CZY428C67RE0ZHYXWQG`
- Attempt: `attempt_01KXW33CZY10NTEKZ9MRM1W8SE`
- Status: `succeeded`
- Specification: `sha256:3a9baac9c1562ecb3da01a3414c0be1f0cb22c4a043e019b732d73875302c7c2`
- Cell: `sha256:7f672d7e3fda10de59877fda83228e998f78ce543b9ab3d605862a6cfc728b1b`
- Worker: `rag-worker/v2`, explicit `--provider-profile real`
- Provider mode: real Ollama generator and embedder; no fixture fallback
- Benchmark label: `benchmarkClaim: false`

## Input custody

Researchctl staged and verified these exact immutable input files under the run artifact root:

| Role | Run binding digest | Bytes | File SHA-256 |
| --- | --- | ---: | --- |
| corpus | `sha256:ae00cf9166db3d6d755c577abe0157078e4fbc301bf48bb05a12035c708a981b` | 12,233 | `ae00cf9166db3d6d755c577abe0157078e4fbc301bf48bb05a12035c708a981b` |
| evaluation-dataset | `sha256:0f15e38b37441621e82e6780922f844aca9fe50da342ae18e0b22d6f16cb3226` | 689 | `0f15e38b37441621e82e6780922f844aca9fe50da342ae18e0b22d6f16cb3226` |

The corpus envelope declares `rag-corpus-snapshot-manifest/v2`, one source record, and internal manifest digest `sha256:ed827d024d6fabd328c5878a1093bc0b54b95f62d4ca3f7b058529ac6dc9005e`. The evaluation envelope declares one candidate query and retains the corpus manifest as its parent.

## Canonical reconstruction

The study was recompiled from the same `study.js`, bounded input bindings, and `data/rag-eval.db`. The generated canonical specification file was byte-identical to the executed specification:

```text
cmp: identical
sha256:79afffadab50a713471887e85424c3ff3203838b50ae17895a741aed92f59ee0
```

This proves deterministic specification reconstruction for this bounded input set. The run export was captured from the study command's `export` payload at `/tmp/researchctl-015-candidate-export.json`; the canonical specification and all staged input files remain available under `/tmp/researchctl-015-candidate-specs` and `/tmp/artifacts` on the execution host.

## Artifacts and trace

The successful attempt recorded:

- 11 verified RAG artifacts;
- one `rag-query-trace/v2` trace;
- 23 completed operator events;
- pipeline IR, unit/chunk sets, raw/summary/question representations, merged representations, embeddings, index manifest/records, and query traces;
- six retrieval channels and seven collapse stages;
- one hydrated source-evidence result;
- no operator failures.

The one-record study produced two units/chunks under the normal recursive chunking policy, 60 merged representations, and 60 768-dimensional embeddings.

## Metrics

- `rag.failure-rates`: `{"failed":false,"failures":0}`
- `rag.latency`: query `244099 ms`
- `rag.token-usage`: `input=3754`, `output=1547`, `embedding=0`
- `rag.provider-cost`: `{}` (unknown local cost remains absent)
- `rag.storage-bytes`: `1274749`
- `rag.precision@5`: `0`
- `rag.recall@5`: `0`
- `rag.hit-rate@5`: `0`
- `rag.mrr`: `0`
- `rag.ndcg@5`: `0`

The quality metrics are not a model-quality claim: the bounded evaluation query intentionally has no relevance IDs, so the scoring values are zero by construction. The run is useful for execution, custody, trace, usage, and artifact validation only.

## Limitations and next run

- This is one source record, not the full 200-record TTC candidate workload.
- The available Ollama runner took approximately four minutes for this bounded run; the full catalog's 1,807 chunks is not operationally bounded on this host.
- Reranker service `http://127.0.0.1:18012` remained unavailable, so P4.3 and the product reranking/answer path are still open.
- The next scientifically meaningful run should use the Mac-hosted generator/embedder when reachable, start the exact Mac-hosted reranker, and use the full catalog/evaluation bindings only after an explicit duration budget is approved.
