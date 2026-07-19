---
Title: Live Mac reranker operator evidence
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
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/real-provider-v2/manifests/models/reranker-primary.json
      Note: |-
        Exact reranker model manifest identity
        Exact Mac-hosted model manifest
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/rank.go
      Note: |-
        Reranking operator and complete RerankingTrace construction
        Live rerank operator trace construction
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/reranker.go
      Note: |-
        Geppetto reranker adapter used by the live operator probe
        Live Geppetto reranker adapter
ExternalSources: []
Summary: Successful live Mac-hosted llama.cpp reranker probe through the RAG operator with a complete RerankingTrace.
LastUpdated: 2026-07-19T13:20:00-04:00
WhatFor: Preserve the first successful real reranker response and trace evidence for RESEARCHCTL-015.
WhenToUse: Review before claiming complete provider qualification or exercising product.js with reranking.
---


# Live Mac reranker operator evidence

## Result

P4.3 is complete. The live probe connected over SSH to `mimimi-2.local`, verified the remote llama.cpp reranker, opened the local tunnel `127.0.0.1:18012 -> mimimi-2.local:127.0.0.1:8012`, and executed the actual RAG `rerank.cross-encoder/v1` operator. No fixture or fake provider was used.

## Host and model identity

Remote SSH identity:

```text
hostname: mimimi-2.local
OS: Darwin 24.6.0 arm64
macOS: 15.7.7 (24G720)
```

Remote health check:

```text
GET http://127.0.0.1:8012/health -> 200 {"status":"ok"}
Server: llama.cpp
```

Remote process:

```text
llama-server -m /Users/manuel/.ollama/models/blobs/sha256-10a8e2b5ae9647ca14aa1454be765aa2114a4a179c93fe91a31e7bde4a9c44cd \
  --embedding --pooling rank --rerank --host 127.0.0.1 --port 8012
```

The configured public RAG model manifest is `reranker-primary`:

- manifest digest: `sha256:3333333333333333333333333333333333333333333333333333333333333333`
- model digest: `sha256:10a8e2b5ae9647ca14aa1454be765aa2114a4a179c93fe91a31e7bde4a9c44cd`
- tokenization: `manifest-exact/v1`
- truncation: `none`
- normalization: `none`
- implementation: `llama.cpp/cb295bf59`

## Reproduction

Start the tunnel from the Linux execution host:

```bash
ssh -fN \
  -o BatchMode=yes \
  -o ExitOnForwardFailure=yes \
  -o ServerAliveInterval=30 \
  -o ServerAliveCountMax=3 \
  -L 18012:127.0.0.1:8012 \
  mimimi-2.local
```

Then run the durable RAG operator probe:

```bash
cd /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system
RAG_PROVIDER_CONFIG=/tmp/researchctl-015-real-provider-host/providers.yaml \
RAG_EMBEDDING_BASE_URL=http://127.0.0.1:11434 \
RAG_GENERATOR_BASE_URL=http://127.0.0.1:11434/v1 \
RAG_RERANKER_BASE_URL=http://127.0.0.1:18012 \
GOWORK=off go run \
  /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/18/RESEARCHCTL-015--qualify-real-providers-and-execute-a-complete-rag-dsl-v2-research-run/scripts/01-live-reranker-probe.go
```

The probe uses the native operator registry, the real ProviderSet, the public model manifest, two source-evidence candidates, and a real query. The immutable JSON output is stored at `reference/07-live-reranker-trace.json`:

- bytes: `2,591`
- SHA-256: `6e2fb414b9b5323e6c7fe5d542e6c4ca64e1a5e774ac15d1bee2cb2a586a37c1`

## Trace audit

The operator emitted a complete `RerankingTrace`:

- operator: `rerank.cross-encoder/v1`
- input policy: `source-evidence`
- input template: `query-document`
- candidate count: `2`
- results limit: `2`
- tokenization: `manifest-exact/v1`
- truncation: `none`
- entries: `2`
- before/after ranks: payroll `1 -> 1`, trees `2 -> 2`
- retrieval scores: `0.4`, `0.3`
- reranker scores: `-4.062896251678467`, `-11.009143829345703`
- model manifest digest: `sha256:3333333333333333333333333333333333333333333333333333333333333333`

The underlying Geppetto live qualification also passed with the exact llama.cpp endpoint and reported `75` input/total tokens. The payroll candidate ranked first, matching the semantic query.

## Limitations

- This is a bounded operator probe, not a product benchmark result.
- The trace currently records operator timing as `0 ms`; provider usage is available from the underlying Geppetto response but is not yet copied into `RerankingTrace`.
- The full `product.js` candidate run remains a separate execution step; this probe qualifies the reranker operator and trace contract directly.
