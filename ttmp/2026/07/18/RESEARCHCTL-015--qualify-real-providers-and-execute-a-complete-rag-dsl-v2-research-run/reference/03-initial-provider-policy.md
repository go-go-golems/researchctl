---
Title: Initial provider policy freeze
Ticket: RESEARCHCTL-015
Status: active
Topics:
    - architecture
    - experiments
    - researchctl
    - security
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/geppetto/pkg/rerank/rerank.go
      Note: Selected reranker semantics and telemetry source
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/types.go
      Note: Provider request and usage contracts constrained by this policy
ExternalSources: []
Summary: Initial exact policy for the RESEARCHCTL-015 candidate provider profile before host configuration and adapters.
LastUpdated: 2026-07-19T05:55:00-04:00
WhatFor: Bind the initial real-provider study to explicit model, prompt, schema, sampling, truncation, tokenization, and cost rules.
WhenToUse: Use when creating Phase 1 manifests, provider configuration, and live conformance tests.
---


# Initial provider policy freeze

## Candidate identity

| Logical reference | Model bytes | Adapter | Policy |
| --- | --- | --- | --- |
| `embedding-primary` | Ollama `nomic-embed-text:latest`, `sha256:0a109f422b47e3a30ba2b10eca18548e944e8a23073ee3f3e947efcf3c45e59f` | Geppetto embeddings | 768 dimensions; L2 normalization in RAG; provider tokenization recorded as `ollama-nomic-embed-text/v1` |
| `generator-primary` | Ollama `qwen3:8b`, `sha256:e4b5fd7f8af048d3c02e0357274238a9e93da51936665599ccb957aa42bfe173` | Geppetto inference | temperature `0`; streamed transport is consumed into one complete result before RAG observes it; no retries or fallback |
| `reranker-primary` | BGE blob `sha256:10a8e2b5ae9647ca14aa1454be765aa2114a4a179c93fe91a31e7bde4a9c44cd` | Geppetto llama.cpp rerank | all hydrated candidates scored; source-evidence text only; no provider truncation |

## Prompt and schema policy

- Summary prompt ID: `ttc-summary-v1`; output schema: `transcript-rag-summary/v1`.
- Synthetic-question prompt ID: `ttc-questions-v1`; exactly four questions; output schema: `transcript-rag-questions/v1`.
- Grounded-answer prompt ID: `ttc-grounded-answer-v1`; output schema: `transcript-rag-answer/v1`; citations must be hydrated chunk IDs or the response must abstain.
- Prompt source files and JSON Schemas are immutable Phase 6 inputs. Their canonical digests, not names alone, enter prompt manifests.

## Text and request policy

- Unit/chunk text is Unicode-preserving; no adapter may silently normalize or shorten it.
- The initial profile uses `truncation: none` and `tokenization: manifest-exact/v1` for every selected model. Any context-limit policy change requires a new manifest and candidate identity.
- RAG owns exact source-evidence construction. The reranker receives only source text and requests `TopN == candidateCount`; final result limiting happens after complete score validation.
- Network endpoints, tunnels, credential values, and HTTP clients are host-only inputs. JavaScript and canonical execution contain none.
- Provider streaming is an adapter transport detail, not a RAG streaming interface. The adapter must return only a complete response; it must reject partial or malformed output and preserve final usage, finish reason, cancellation, and provider-error behavior.

## Telemetry and pricing policy

- Preserve provider-reported usage exactly where an interface can represent it.
- Initial provider cost is **unknown**, not zero. A future local-zero-cost declaration requires an explicit pricing manifest policy and trace support.
- Provider errors, response bodies, query text, chunk text, credentials, and endpoint userinfo must not enter exported errors or traces.

## Acceptance boundary

This freeze permits Phase 1 host/configuration implementation. It does not claim that all prompt renderers, citation decoding, cache behavior, or request telemetry are implemented; those must pass their phase-specific conformance tests before a candidate run.
