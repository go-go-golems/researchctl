---
Title: Bounded real-provider preview evidence
Ticket: RESEARCHCTL-015
Status: active
Topics:
    - experiments
    - implementation-guide
    - researchctl
    - security
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/real-provider-v2/preview.js
      Note: |-
        Bounded full-trace preview study
        Bounded full-trace real-provider preview study
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go
      Note: |-
        Prompt output-schema propagation fix discovered during preview
        Prompt manifest schema fallback required by live synthetic-question preview
ExternalSources: []
Summary: Successful bounded real-provider preview through researchctl with full retrieval trace audit.
LastUpdated: 2026-07-19T08:40:00-04:00
WhatFor: Preserve the first successful real-provider researchctl execution evidence without claiming benchmark results.
WhenToUse: Review before running the larger candidate study or diagnosing provider/profile regressions.
---


# Bounded real-provider preview evidence

## Status

This is a diagnostic candidate preview, not a benchmark result. It used a one-record, one-large-chunk corpus artifact derived from the TTC catalog so the full provider-backed retrieval path could be exercised within a bounded time budget.

- Provider profile: `ttc-real-local-v1`
- Worker profile: `--provider-profile real`
- Generator: Ollama `qwen3:8b` through Geppetto streamed transport
- Embedder: Ollama `nomic-embed-text:latest` through Geppetto embeddings
- Reranker: configured but not used by this study-only preview pipeline
- `fixtureProviders`: false
- `benchmarkClaim`: false

## Reproduction command

```bash
export RAG_EMBEDDING_BASE_URL=http://127.0.0.1:11434
export RAG_GENERATOR_BASE_URL=http://127.0.0.1:11434/v1
export RAG_RERANKER_BASE_URL=http://127.0.0.1:18012

GOWORK=off go run ./cmd/rag-eval preview \
  experiments/real-provider-v2/preview.js \
  --inputs /tmp/researchctl-015-small-preview/inputs.json \
  --query 'What information is present in the source?' \
  --researchctl-command /tmp/researchctl-015-bin/researchctl \
  --worker-command /tmp/researchctl-015-bin/rag-worker \
  --worker-arg --provider-profile --worker-arg real \
  --worker-arg --provider-config \
  --worker-arg /tmp/researchctl-015-real-provider-host/providers.yaml \
  --spec-output-dir /tmp/researchctl-015-preview-specs-small-2 \
  --timeout 15m
```

## Successful run identity

- researchctl run: `run_01KXW2B8JQAGZR5B5EVF66S4PE`
- attempt: `attempt_01KXW2B8JRHK1JERXMT7XAA0K0`
- specification: `sha256:5e943415b4eb21ddbc969e642116fc84d6f37c76d17f0de94bd51aebb2626a23`
- preview cell: `sha256:f6391a14eefd2644e293a419e58a2b47dae63dcfd4c6bba6617096ff90b17a73`
- bounded corpus manifest: `sha256:ed827d024d6fabd328c5878a1093bc0b54b95f62d4ca3f7b058529ac6dc9005e`
- bounded evaluation manifest: `sha256:f6561cd9dd5e2f06f08a0d8ac922a2241c1f64efd673cb11c0208dd1ab447e29`

## Trace audit

All 23 operators succeeded:

1. `units.identity`
2. `chunks.recursive`
3. `representations.raw`
4. `representations.structured-summary`
5. `representations.synthetic-questions`
6. `representations.merge`
7. `embed.model`
8. `index.bleve-multi`
9–11. three BM25 retrieval channels
12–20. retrieval vector channels and parent collapses
21. `fusion.weighted-rrf`
22. `collapse.final`
23. `hydrate.source-evidence`

The trace contained:

- six retrieval channels;
- seven collapse traces;
- one final hydrated result;
- 11 verified artifacts, including pipeline IR, unit/chunk/representation/embedding sets, index artifacts, and query traces;
- 23 completed operator events;
- usage: `2,185` input tokens and `181` output tokens;
- no `providerCost` map, correctly preserving unknown local cost rather than recording zero;
- total query time: `39,903 ms`.

## Earlier failed attempts and fixes

Two earlier attempts are retained as diagnostic evidence in the researchctl run output:

1. The full-corpus preview used `agentsViewRuns`, yielded zero units, and failed at vector retrieval with `RAG_MODEL_MANIFEST_MISSING`. The candidate TTC corpus contains document-style records, so the real study pipeline now uses `units.identity`.
2. A three-record bounded preview produced 30 chunks and exceeded the 15-minute attempt deadline on the local four-thread Ollama runner. The dedicated `preview.js` uses one large chunk to exercise every retrieval stage without thousands of serial generation requests.
3. The first one-chunk preview exposed that synthetic-question nodes did not pass their prompt manifest's output schema to the generator. `pkg/ragoperators/represent.go` now defaults an empty node schema to `promptManifest.OutputSchema`; the rerun succeeded.

These failures are implementation and operational evidence, not benchmark observations.
