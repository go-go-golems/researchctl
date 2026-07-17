---
Title: "RAG Laboratory User Guide"
Slug: "rag-laboratory"
Short: "Author, execute, inspect, export, and import versioned RAG experiments."
Topics:
- rag
- laboratory
- retrieval
Commands:
- experiment run-rag
- experiment import-run
- lab runs
Flags:
- inputs
- runner
- ttc-database
IsTopLevel: false
IsTemplate: false
ShowPerDefault: true
SectionType: Tutorial
---

Researchctl executes RAG experiments without adding retrieval vocabulary to the laboratory core. A RAG frontend exports one pure `rag-retrieval-spec/v1` value. The laboratory owns specification identity, runs, attempts, retries, timestamps, ordering, verified artifacts, terminal state, export, and import. RAG owns corpus, retrieval, fusion, reranking, relevance, and trace semantics.

## Execution boundary

```text
RAG DSL or JavaScript → rag-retrieval-spec/v1 → run-rag
    → strict NDJSON worker → observations → project laboratory
```

The worker cannot allocate lifecycle IDs, write laboratory SQLite, choose recorded timestamps, or close a run.

Supported v1 features are raw chunks, BM25, vector retrieval with an explicit query embedder, weighted reciprocal-rank fusion, document collapse, optional explicit reranking, and standard ranking metrics. The runner rejects global or channel filters, generated representations, parent-chunk collapse, unknown backends or metrics, vector plans without an embedder, and reranking plans without a compatible endpoint. Unsupported features never silently fall back.

## Author and execute

Initialize the project-local database:

```bash
researchctl lab init --project project.yaml
```

Export data without opening SQLite or performing retrieval:

```javascript
module.exports = {
  schemaVersion: "rag-retrieval-spec/v1",
  name: "ttc-development-rrf",
  dataset: { split: "development" },
  representations: [{ name: "raw", kind: "rawChunks" }],
  retrieval: {
    channels: [
      { name: "bm25", backend: "bm25", representation: "raw", topK: 50 },
      { name: "vector", backend: "vector", representation: "raw", topK: 50 }
    ],
    fusion: { kind: "rrf", rankConstant: 60 },
    collapse: "document",
    results: 10
  },
  metrics: { relevanceAt: "2_SUBSTANTIAL", recallAt: [10], mrr: true },
  tags: { corpus: "ttc", status: "candidate", source: "native" }
};
```

See `examples/lab/rag-retrieval.js` and `examples/lab/rag-inputs.json` for complete authoring templates. Every catalog or file input must carry immutable identity. File inputs require project-relative URI, digest, and size. Catalog inputs require namespace and catalog ID.

Build a worker and run it through the process boundary:

```bash
researchctl experiment run-rag experiment.js \
  --project project.yaml \
  --experiment-id EXP-RAG \
  --inputs inputs.json \
  --ttc-database /path/to/rag-eval.db \
  --runner /path/to/rag-lab-worker \
  --runner-arg=--db --runner-arg=/path/to/rag-eval.db \
  --runner-has-embedder \
  --timeout 10m --output json
```

Researchctl executes the binary directly; it does not invoke a shell. The TTC resolver is WAL-aware and opens SQLite with `mode=ro` plus query-only mode. Do not use `immutable=1` for a WAL-backed database because it can hide committed rows.

## Inspect provenance and status

```bash
researchctl lab runs list --project project.yaml --output json
researchctl lab runs show RUN_ID --project project.yaml --output json
```

List items expose `evidenceOrigin` (`native` or `imported`), `sourceNamespace`, and `evaluationStatus` (`candidate`, `frozen`, or `unknown`) alongside run status and attempt count. `show` returns the complete canonical export, including external run identity, canonical specification, lifecycle attempts, metrics, traces, verified artifacts, and terminal summaries.

`candidate` means provisional development evidence. It does not imply human adjudication, holdout execution, frozen benchmark status, or production quality. Only use `frozen` after dataset membership, judgments, and evaluation protocol are actually frozen.

## Import external evidence

```bash
researchctl experiment import-run external-run.json \
  --project project.yaml --experiment EXP-RAG --dry-run
researchctl experiment import-run external-run.json \
  --project project.yaml --experiment EXP-RAG
```

Dry-run performs schema, identity, collision, linkage, and artifact checks without mutation. Import then commits the run atomically. Imported source namespace and external IDs remain visible, while researchctl allocates no substitute scientific semantics.

## Query trace and metrics

Each `rag-query-trace.v1` observation contains the dataset card and query, channel results with ranks and scores, fusion inputs and formula parameters, final document ranks, relevance judgments, timing, and optional reranker evidence. Metrics are structured laboratory observations; their canonical JSON value is authoritative.

## Failure behavior

A validation or capability error happens before retrieval. A worker protocol error, timeout, cancellation, or crash closes the current attempt with partial evidence retained. Retry creates another attempt under the same run. Researchctl never converts a failed attempt into successful evidence.

## Troubleshooting

| Problem | Cause | Solution |
|---|---|---|
| Catalog record is unexpectedly missing | SQLite was opened with `immutable=1` while committed data remained in WAL. | Use `mode=ro` plus query-only mode. |
| Capability validation rejects the plan | The worker cannot reproduce a requested feature. | Configure the required provider or remove the unsupported feature; never bypass the guard. |
| Imported and native metrics differ | Dataset bytes, ranking depth, relevance threshold, or denominator differs. | Compare cards, channel ranks, formulas, and metric definitions before aggregates. |

## See Also

- `rag-api-reference` — schemas, traces, metrics, and protocol contracts.
- `rag-operator-playbook` — provider, provenance, parity, and incident procedures.
- `codesign-experiments` — another domain implemented over the same laboratory kernel.
