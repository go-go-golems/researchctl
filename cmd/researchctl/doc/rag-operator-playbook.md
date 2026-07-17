---
Title: "RAG Laboratory Operator Playbook"
Slug: "rag-operator-playbook"
Short: "Operate provider-backed RAG runs without weakening provenance or reproducibility."
Topics:
- rag
- operations
- reproducibility
- providers
Commands:
- experiment run-rag
- experiment import-run
- lab runs
IsTopLevel: false
IsTemplate: false
ShowPerDefault: true
SectionType: Application
---

## Preflight

1. Confirm the project validates and `.researchctl/lab.sqlite` was explicitly initialized.
2. Record corpus, chunk, index, embedding, dataset, worker, and source revision identities.
3. Verify every input digest, size, and lineage edge.
4. Mark development data `candidate`; do not use `frozen` by aspiration.
5. Build a pinned worker binary and record its resolved version.
6. Test structural and capability validation before a long run.

## Embedding providers

Vector retrieval requires a query embedding provider compatible with the stored embedding manifest. Record provider implementation, model name, model digest when available, dimensions, normalization, endpoint behavior, and request parameters. A matching model name alone is insufficient evidence.

For a local Ollama-compatible endpoint, start and probe it before execution. Keep endpoint selection in worker configuration. Do not put API keys, bearer tokens, or credentials in the specification, input manifests, command history, trace payloads, artifact metadata, or laboratory environment JSON. Supply secrets to the supervised worker through an operator-controlled secret store or inherited environment, and configure redaction before capturing diagnostics.

If no compatible embedder is configured, omit vector channels or fail. Never substitute BM25 or a different model silently.

## Reranking providers

A real reranker is reproducible only when the evidence freezes:

- server implementation and version;
- model identifier and digest;
- endpoint and request schema;
- truncation/tokenization behavior;
- top-N and score interpretation;
- deterministic parameters where supported.

Without these, label the result provider-dependent and do not claim reranker parity. Missing provider capability must fail before observations.

## External evidence import

Transform source evidence without inventing lifecycle facts. Preserve source namespace, external run ID, source revision, script identity, artifact digest, dataset membership rule, and omissions. If source trace files include records outside the dataset manifest, document and deterministically exclude them.

Always dry-run first, import transactionally, export the imported run, and compare canonical bytes. Imported evidence remains visibly `imported`; it does not become native merely because it is stored locally.

## Native rerun and parity

Compare at multiple layers:

1. dataset card membership and exact query bytes;
2. per-channel document ranks and scores;
3. fusion formula, weights, and final document ranks;
4. relevance judgments and metric denominators;
5. aggregate metrics with a declared numeric tolerance;
6. model/provider identity and latency separately;
7. representative chunk evidence separately from ranked documents.

A representative-chunk difference is acceptable only when document rank and metric parity remain exact and the new selection follows a deterministic documented rule.

## Troubleshooting

| Symptom | Check |
|---|---|
| Catalog record is missing although another connection wrote it | Remove SQLite `immutable=1`; use `mode=ro` plus query-only so committed WAL state is visible. |
| Query ends at an apostrophe | Compare exact source bytes and SQL/script quoting; publish a new immutable dataset version rather than mutate the old one. |
| Vector channel fails | Verify query embedder capability and manifest-compatible model/dimensions. |
| Fusion parity differs | Compare persisted channel weights and rank constant, not report prose. |
| Worker reports malformed protocol | Ensure stdout contains NDJSON frames only; send logs to stderr. |
| Run timed out or was cancelled | Inspect all attempts; partial observations are retained but the attempt remains non-successful. |
| Metrics disagree but ranks match | Verify answerable-query denominators, relevance threshold, and whether MRR scans all candidates or only recall@k depth. |

## Adding an unsupported feature

Do not remove the guard first. Define the semantic contract and trace representation, add capability negotiation, implement it in every relevant channel, add golden and negative tests, document reproducibility/provenance requirements, and only then enable execution. Filters specifically require identical enforce-and-trace behavior across every channel before the v1 rejection can be relaxed.

## Completion checklist

A defensible run has terminal attempts, no active attempt, verified artifacts, canonical export, explicit source/evaluation status, exact input lineage, worker/model identity, documented unsupported features, and a successful export/import round trip. Candidate evidence must still be described as provisional until human adjudication and holdout freeze occur.

## See Also

- `rag-laboratory` — authoring, execution, inspection, and import tutorial.
- `rag-api-reference` — exact specification, trace, metric, and protocol contracts.
