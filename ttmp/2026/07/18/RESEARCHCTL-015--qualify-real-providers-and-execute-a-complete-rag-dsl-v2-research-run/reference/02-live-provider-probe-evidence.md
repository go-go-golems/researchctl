---
Title: Live provider probe evidence
Ticket: RESEARCHCTL-015
Status: active
Topics:
    - architecture
    - experiments
    - implementation-guide
    - researchctl
    - security
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/geppetto/pkg/rerank/llamacpp/provider.go
      Note: Bounded strict llama.cpp transport selected for the candidate profile
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/geppetto/pkg/rerank/rerank.go
      Note: Merged reusable caller-ID-preserving reranker contract
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/rank.go
      Note: RAG owns complete rerank score enforcement and trace semantics
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/types.go
      Note: RAG provider boundary that selected Geppetto adapters must implement
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/reranker.go
      Note: Thin RAG adapter forcing complete Geppetto rerank coverage under chunk IDs
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/reranker_test.go
      Note: Adapter mapping and malformed response coverage
ExternalSources: []
Summary: Bounded 2026-07-18 qualification evidence for the selected Ollama embedding/generation services and llama.cpp BGE reranker.
LastUpdated: 2026-07-18T19:00:00-04:00
WhatFor: Freeze the first candidate provider selection with observable model digests, protocol behavior, and limitations before host-adapter implementation.
WhenToUse: Use when implementing or reviewing RESEARCHCTL-015 provider adapters, manifests, host profiles, and live conformance probes.
---



# Live provider probe evidence

## Goal

Record bounded, reproducible Phase 0 observations for one candidate all-local/private-network provider set. These observations qualify service availability and protocol shape; they do **not** yet freeze the final prompt bytes, request policy, pricing, or benchmark claim.

## Context

The candidate execution profile separates public model identity from private operational addressing. The local Ollama endpoint and the Mac-hosted llama.cpp endpoint are host-only deployment facts. A future `rag-provider-host-config/v1` file must use environment references and explicit endpoint policy rather than embedding these locations in canonical RAG execution JSON.

The selected adapter boundary is Geppetto:

- `pkg/embeddings` for the Ollama embedding provider;
- Geppetto inference-engine construction for structured generation;
- merged `pkg/rerank` with the llama.cpp adapter for cross-encoder reranking.

RAG will own chunk identity, source-evidence hydration, complete-score enforcement, truncation, manifests, trace construction, and evaluation. It will not restore a RAG-local HTTP reranker implementation.

## Quick Reference

### Embedding probe

| Property | Observation |
| --- | --- |
| Service | Ollama `0.6.6` on host-local loopback |
| Request | `POST /api/embed` with `nomic-embed-text:latest` and two short texts |
| Model digest | `sha256:0a109f422b47e3a30ba2b10eca18548e944e8a23073ee3f3e947efcf3c45e59f` |
| Model details | `nomic-bert`, F16, 137M parameters |
| Response | Two vectors, each exactly 768 dimensions; every component finite |
| Provider telemetry | `prompt_eval_count: 17`, `total_duration: 974107693` ns |

This is the initial candidate for `embedding-primary`. The final model manifest must bind the full digest, dimension `768`, normalization policy, tokenization policy, Geppetto adapter revision, and exact request behavior.

### Structured-generation probe

| Property | Observation |
| --- | --- |
| Service | Ollama `0.6.6` on host-local loopback |
| Request | `POST /api/generate`, `stream:false`, JSON-schema `format`, temperature `0` |
| Model | `qwen3:8b` |
| Model digest | `sha256:e4b5fd7f8af048d3c02e0357274238a9e93da51936665599ccb957aa42bfe173` |
| Model details | `qwen3`, Q4_K_M, 8.2B parameters |
| Prompt | A bounded payroll-adjustment summary request requiring `{"summary": string}` |
| Response | Valid JSON object: `{"summary":"Payroll adjustment corrects wages or deductions."}` |
| Completion | `done_reason: stop`, `prompt_eval_count: 33`, `eval_count: 15`, `total_duration: 16381491579` ns |

This proves that the available service can produce a schema-shaped response under one bounded request. It does not prove the three RAG generation request kinds, citation behavior, or final schema conformance; those remain Phase 3 work.

### Cross-encoder reranking probe

| Property | Observation |
| --- | --- |
| Service | llama.cpp server, loopback-only on the Mac host; accessed only through host-owned networking/tunnel configuration |
| Binary | `llama-server --version` → `version: 1 (cb295bf59)`, AppleClang `21.0.0.21000099`, Darwin arm64 |
| Process | `--embedding --pooling rank --rerank --host 127.0.0.1 --port 8012` |
| Route | `POST /v1/rerank` |
| Requested model | `qllama/bge-reranker-v2-m3:q4_k_m` |
| Loaded model bytes | `sha256-10a8e2b5ae9647ca14aa1454be765aa2114a4a179c93fe91a31e7bde4a9c44cd` |
| Server metadata | BGE model, Q4_K_M, 1024 embedding width, 8192 context, 567,753,729 parameters |
| Request | Payroll query, three documents, explicit `top_n: 3` |
| Response | All three indices exactly once: `0`, `2`, `1`; scores `1.171582818031311`, `-10.97952651977539`, `-11.006840705871582` |
| Usage | `prompt_tokens: 73`, `total_tokens: 73` |

The result proves the key adapter invariants: result identity is request-array index, scores are finite and may be negative, and `top_n` determines returned cardinality. The RAG adapter must request `TopN == len(candidates)` before RAG trims final results, then map Geppetto `DocumentID` values back to immutable chunk IDs.

## Selected Phase 0 provider decision

The first candidate provider set is:

```text
embedding-primary  = Geppetto Ollama embeddings / nomic-embed-text:latest
                     digest 0a109f...c45e59f, dimension 768

generator-primary  = Geppetto inference engine / Ollama qwen3:8b
                     digest e4b5fd...bfe173, temperature 0 for initial qualification

reranker-primary   = Geppetto pkg/rerank llama.cpp adapter /
                     qllama/bge-reranker-v2-m3:q4_k_m
                     loaded blob 10a8e2...a9c44cd
```

This decision deliberately reuses the merged, profile-backed Geppetto reranker primitive rather than duplicating its HTTP transport, outbound URL policy, redirect policy, bounds, cancellation, index mapping, and usage handling inside RAG. RAG will add only the thin domain adapter needed to build exact source-evidence requests and preserve `rag-query-trace/v2` semantics.

The decision is provisional until P0.5 freezes prompt templates, output schemas, exact sampling/request parameters, tokenization/truncation, and pricing. The first run remains `candidate` and `benchmarkClaim: false`.

## Probe commands

The following command shapes produced the observations. They contain no credentials; deployment endpoints are intentionally not copied into canonical study configuration.

```bash
curl --fail --silent http://127.0.0.1:11434/api/tags
curl --fail --silent http://127.0.0.1:11434/api/version

curl --fail --silent http://127.0.0.1:11434/api/embed \
  -H 'Content-Type: application/json' \
  --data '{"model":"nomic-embed-text:latest","input":["A payroll adjustment corrects wages or deductions.","Cypress trees tolerate dry conditions."]}'

curl --fail --silent http://127.0.0.1:11434/api/generate \
  -H 'Content-Type: application/json' \
  --data '{"model":"qwen3:8b","stream":false,"format":{"type":"object","properties":{"summary":{"type":"string"}},"required":["summary"],"additionalProperties":false},"options":{"temperature":0},"prompt":"Return JSON only. Summarize this in at most 12 words: A payroll adjustment corrects wages or deductions."}'

ssh manuel@mimimi-2.local '/Applications/Ollama.app/Contents/Resources/llama-server --version'
ssh manuel@mimimi-2.local 'curl --fail --silent http://127.0.0.1:8012/v1/rerank \
  -H "Content-Type: application/json" \
  --data "{... explicit top_n: 3 ...}"'
```

## Limitations and follow-up

- Model tags are mutable; the listed content digests, not tags, must enter file-backed model manifests.
- The local generation probe only validates one small structured response. Summary, synthetic-question, and grounded-answer rendering/citation tests remain required.
- The reranker route does not return a semantic model digest itself. The host must bind the independently observed loaded blob and server revision to the public model manifest, then reject drift during qualification.
- Pricing is not frozen. The initial local profile may explicitly report zero cost only after the policy and trace representation are settled; it must not fabricate token cost.
- The second reranker process on port `8013` was not selected or qualified.

## Related

- [Architecture and implementation guide](../design-doc/01-real-provider-rag-dsl-v2-architecture-and-implementation-guide.md)
- [Investigation diary](./01-investigation-diary.md)
- Geppetto reranker implementation: `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/geppetto/pkg/rerank`
- RAG reranker semantics: `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/rank.go`
