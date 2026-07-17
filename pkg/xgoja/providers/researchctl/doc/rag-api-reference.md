---
Title: "RAG Laboratory API Reference"
Slug: "rag-api-reference"
Short: "Reference the versioned RAG specification, input, trace, metric, and worker contracts."
Topics:
- rag
- api
- schemas
- protocol
Commands:
- experiment run-rag
- experiment import-run
IsTopLevel: false
IsTemplate: false
ShowPerDefault: true
SectionType: GeneralTopic
---

## Versioned values

| Value | Version | Authority |
|---|---|---|
| Domain payload | `rag-retrieval/v1` | Canonical scientific identity inside a laboratory specification |
| Authoring export | `rag-retrieval-spec/v1` | Pure RAG frontend output |
| Query trace schema | `rag-query-trace/v1` | JSON payload schema |
| Core trace kind | `rag-query-trace.v1` | Observation routing name |
| Worker protocol | `researchctl-rag-runner-stdio/v1` | Live process transport |
| Completed run | `researchctl-run-export/v1` | Portable lifecycle evidence |

These values are related but not interchangeable. Do not use a run export as a live stream or a trace kind as a JSON schema version.

## Specification

A `rag-retrieval-spec/v1` document has:

- `name`: human display name; excluded from scientific identity.
- `dataset.split`: authored split name.
- `representations[]`: named raw, summary, or hypothetical-question representations. Only raw is executable in v1.
- `retrieval.channels[]`: name, backend, representation, `topK`, weight, optional filter.
- `retrieval.fusion`: `none` or `rrf`, rank constant, optional channel weights.
- `retrieval.collapse`: collapse policy.
- `retrieval.results`: final result count.
- `retrieval.reranker`: optional explicit reranker configuration.
- `metrics`: relevance threshold, metric cutoffs, and requested aggregates.
- `tags`: provenance/status metadata such as `status: candidate`.

Strict decoding rejects unknown fields. Normalization sorts set-like values, fills frozen defaults, validates Unicode/scalars, and produces a canonical `rag-retrieval/v1` domain payload. Researchctl then hashes the domain-neutral execution envelope; prototype IDs are provenance only.

## Inputs and lineage

`corpus-snapshot`, `chunk-set`, `lexical-index`, `embedding-set`, `representation-set`, and `evaluation-dataset` are domain inputs with immutable manifests. Each retained artifact identifies its corpus and dependent parents. The resolver rejects a digest-valid artifact if lineage points to a different corpus, chunk set, embedding model, or dataset.

Catalog reference:

```json
{"role":"evaluation-dataset","kind":"rag-evaluation-dataset","catalog":{"namespace":"rag-eval-ttc","id":"candidate:ttc-expansion-v1"}}
```

File reference:

```json
{"role":"evaluation-dataset","kind":"rag-evaluation-dataset","uri":"inputs/eval.json","digest":"sha256:...","sizeBytes":1234}
```

## Query trace

A `rag-query-trace/v1` payload records:

- Dataset ID, card ID, query text, and expected documents.
- One ordered result list per channel.
- Backend score/rank and representative chunk evidence.
- Fusion method, channel weights, rank constant, and contributions.
- Ordered final documents and relevance labels.
- Optional reranker model/request identity and results.
- Timing measurements and explicit omissions.

Final result ranks are document ranks. Representative chunks are citation evidence, not additional ranked documents. Weighted RRF chooses representative evidence deterministically by highest weighted contribution, then channel and chunk ID tie-breakers.

## Metrics

Metric observations use core `lab.MetricRecord` values. Common RAG names include MRR, precision@k, recall@k, NDCG@k, answerable/query count, and latency summaries. `value` is canonical JSON. `numericProjection` is only an index when present. Thresholds and denominators belong in metadata or the trace so a number remains interpretable.

## Worker protocol

The runner writes one request frame to worker stdin. The worker writes protocol-only newline-delimited JSON to stdout:

1. protocol acknowledgement;
2. zero or more events, query traces, metrics, and artifacts;
3. exactly one terminal summary/end sequence.

Malformed JSON, unknown frame kinds, duplicate terminal frames, sequence errors, missing required metrics, or output after terminal state fail the attempt. Diagnostics must go to stderr. Cancellation propagates through process context and retains already accepted observations.

## Capability errors

Capability validation is separate from structural validation. Current explicit errors cover filters, generated representations, parent collapse, missing embedders/rerankers, unknown providers, and unsupported metrics. New features must add semantics, capability declaration, trace evidence, validation tests, protocol fixtures, and user documentation together.

## Troubleshooting

| Problem | Cause | Solution |
|---|---|---|
| Trace validation reports an invalid kind | JSON schema version and core observation kind were confused. | Use `rag-query-trace/v1` inside the payload and `rag-query-trace.v1` for routing. |
| Specification ID changes unexpectedly | A scientific field changed or canonical normalization was bypassed. | Decode strictly, normalize, and hash through the researchctl execution envelope. |
| A digest-valid input is rejected | Its manifest lineage conflicts with another selected artifact. | Resolve all parents to one corpus/chunk/model lineage. |

## See Also

- `rag-laboratory` — end-to-end authoring and execution tutorial.
- `rag-operator-playbook` — operational and reproducibility procedures.
