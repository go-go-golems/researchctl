---
Title: Phase 4 native TTC parity results
Ticket: RESEARCHCTL-013
Status: active
Topics:
    - architecture
    - experiments
    - implementation-guide
    - researchctl
DocType: analysis
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-lab-worker/main.go
      Note: Real read-only TTC process worker (commit 6a87baa)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/services/immutableretrieval/vector.go
      Note: Deterministic representative chunk selection (commit 3245fb2)
    - Path: repo://ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/experiments/phase4-native-ttc/results/parity-report.json
      Note: Query-level native versus prototype parity evidence
    - Path: repo://ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/experiments/phase4-native-ttc/results/roundtrip-report.json
      Note: Byte-identical native export/import evidence
    - Path: repo://ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/scripts/04-compare-phase4-parity.py
      Note: Exact card channel document metric and accepted-difference comparator
    - Path: repo://ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/scripts/05-verify-native-roundtrip.go
      Note: Canonical export import reconstruction verifier
    - Path: repo://ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/scripts/06-phase4-acceptance.sh
      Note: Fresh real TTC end-to-end acceptance
ExternalSources: []
Summary: Native researchctl execution and query-level parity results for the frozen 20-card TTC BM25, vector, and weighted-RRF baselines.
LastUpdated: 2026-07-17T01:30:00-04:00
WhatFor: Evidence that real TTC retrieval executes through researchctl with exact document-rank and aggregate-metric parity and canonical export/import reconstruction.
WhenToUse: Use when reviewing Phase 4, debugging retrieval drift, selecting Phase 5 expansion behavior, or validating the real stdio worker.
---


# Phase 4 native TTC parity results

## Executive result

The frozen 20-card TTC baseline now executes through the researchctl laboratory using the real rag-evaluation-system retrieval code and frozen prototype catalog. BM25, vector, and weighted reciprocal-rank fusion each produced 20 query traces. All three methods match the corresponding prototype run exactly for selected cards, channel hit ordering, final document ordering, first-relevant rank, relevant-document recall, query counts, answerable counts, mean reciprocal rank, and aggregate relevant-document recall.

The native path creates a researchctl specification, run, and attempt; resolves the TTC catalog in WAL-aware read-only mode; launches `rag-lab-worker` through the strict NDJSON process protocol; records events/traces/metrics/artifacts transactionally; closes the attempt/run; and exports canonical evidence. A BM25 export imported into an empty laboratory and re-exported byte-identically.

## Source and native runs

| Method | Prototype run | Native evidence run | Cards/traces |
|---|---|---|---:|
| BM25 | `run_b57ed9283ef071e616e00f82e420f0cf` | `run_01KXPTABRDCD1QCMYWC7PSY6HT` | 20 |
| Vector | `run_c010c5b9b69e3009a32f062b2675074e` | `run_01KXPTB6RATYTWCRQY0FXYWMJ9` | 20 |
| Weighted RRF | `run_df3cce0d3068587675f5441e01f15002` | `run_01KXPTFFR6KYN9R9VFARJG1KXX` | 20 |

Run IDs in committed result files are evidence from one execution and are not deterministic. The acceptance script creates fresh run IDs in a temporary project.

## Exact aggregate parity

| Method | Queries | Answerable | MRR | Relevant-document Recall@10 |
|---|---:|---:|---:|---:|
| BM25 | 20 | 19 | `0.7473684210526316` | `0.7631578947368421` |
| Vector | 20 | 19 | `0.8070175438596492` | `0.7894736842105263` |
| Weighted RRF (`semantic=2`) | 20 | 19 | `0.8201754385964911` | `0.8157894736842105` |

The parity tolerance is `1e-15` for these deterministic scalar metrics. Rank/card/document comparisons require exact sequence equality. No approximate tolerance is used for IDs or ranks.

## Configuration correction during parity

The first native RRF run used semantic weight `1.0` and produced different, stronger metrics:

- MRR `0.8216374269005847`
- Relevant-document Recall@10 `0.868421052631579`

Inspection of the prototype specification showed that the historical weighted-RRF run used semantic weight `2`, not `1` or the `1.25` authoring example. Updating the native parity specification to weight `2` reproduced the historical aggregate metrics exactly. The weight-1 result remains useful future evidence but is not the parity configuration.

## Representative chunk nondeterminism discovered and fixed

Initial parity found four RRF cards with identical final document order but different representative chunk IDs. `FuseWeightedRRF` accumulated documents by iterating a Go map and retained whichever channel first created the fused document. Map iteration order is unspecified, so the representative citation chunk was not deterministic even when document ranks and metrics were stable.

The RAG implementation now selects the representative chunk deterministically:

1. Prefer the channel hit with greatest weighted RRF contribution.
2. On equal contribution, prefer lexicographically smaller channel name.
3. If channel also ties, prefer lexicographically smaller chunk ID.

This correction deliberately changes representative chunks relative to historical runs. With semantic weight 2, 17 of 20 RRF traces select a different representative chunk while preserving exact final document rank and all metrics. The parity report records these as accepted trace differences with an explicit reason rather than hiding them or treating nondeterministic historical chunks as a target contract.

## Real worker architecture

A new command in rag-evaluation-system implements the process worker:

`cmd/rag-lab-worker/main.go`

It:

- Reads one `researchctl-rag-runner-stdio/v1` request from stdin.
- Opens the TTC database with WAL-aware `mode=ro` and query-only mode. `immutable=1` is forbidden because it ignores committed records still present in an existing WAL.
- Maps the frozen researchctl payload into the prototype executor’s domain types.
- Loads evaluation cards from the selected dataset.
- Uses the existing immutable BM25/vector/RRF implementation.
- Resolves `nomic-embed-text` through the existing Ollama provider for vector plans.
- Optionally configures the existing llama.cpp reranker.
- Emits domain events, traces, metrics, artifacts, or errors as NDJSON frames.
- Writes diagnostics only to stderr.

Relative Bleve artifact paths are resolved by changing the worker process to the explicit/default artifact base. The default is the parent repository of the database’s `data/` directory. The first BM25 attempt exposed this requirement by failing with:

```text
retrieve channel "lexical": cannot open index, path does not exist
```

Adding `--artifact-base` and the safe default corrected the path without mutating the source catalog.

## Reranker result

A new reranker execution was not required for the Phase 4 exit gate because the existing reranker depends on a separately configured llama.cpp-compatible `/v1/rerank` endpoint and model bytes/server behavior are not deterministically frozen. Existing prototype reranker runs remain evidence that the path operates, but they include failures and provider-state dependence.

The worker supports `--reranker-base-url`; the adapter requires `--runner-has-reranker`. A future deterministic parity claim must record model digest, server implementation/version, request parameters, and candidate/result traces. The current Phase 4 acceptance therefore validates the deterministic fake reranker in tests and documents why a real-provider reranker comparison is non-deterministic rather than overstating parity.

## Lifecycle and recovery evidence

The committed development laboratory contains six terminal runs, including the intentionally failed first BM25 attempt. Counts show:

- `lab_runs = 6`
- `lab_run_summaries = 6`
- `lab_run_attempts = 6`
- `lab_attempt_summaries = 6`

No active attempt or open run remains. Automated acceptance separately exercises cancellation, timeout, abandoned retry, post-terminal rejection, partial evidence, missing required metrics, and failed-then-successful retry behavior.

## Export/import round trip

The native BM25 export contains:

- 1 specification
- 1 run
- 1 attempt
- 42 events
- 20 traces
- 5 metrics
- 1 verified canonical specification artifact
- terminal attempt and run summaries

Export digest:

`sha256:f13e01d9be6d9619e9522fe6311fa93cbb90ab2c4b47356d97dbc62638546b44`

The export imported transactionally into an empty database and re-exported byte-identically. The artifact was verified against the source project artifact root before import.

## Operator/query evidence

The following commands succeeded against native RAG evidence:

```bash
researchctl lab status --project project.yaml --output json
researchctl lab runs list --project project.yaml --output json
researchctl lab runs show RUN_ID --project project.yaml --output json
```

The generic output exposes the RAG specification, attempts, events, traces, metrics, artifact verification, and terminal summaries without any RAG columns in core storage.

## Fixtures and scripts

Experiment fixture:

`experiments/phase4-native-ttc/`

Important files:

- `project.yaml`
- `inputs.json`
- `specs/bm25.js`
- `specs/vector.js`
- `specs/rrf.js`
- `results/bm25-run.json`
- `results/vector-run.json`
- `results/rrf-run.json`
- `results/parity-report.json`
- `results/roundtrip-report.json`

Scripts:

- `scripts/04-compare-phase4-parity.py`
- `scripts/05-verify-native-roundtrip.go`
- `scripts/06-phase4-acceptance.sh`

The acceptance script builds both binaries, creates a temporary laboratory, executes all three real methods, compares prototype/native traces and metrics, verifies export/import, checks terminal counts, and runs lifecycle regression tests.

## Acceptance command

```bash
ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/scripts/06-phase4-acceptance.sh
```

Observed result:

```text
parity discrepancies: 0
OK: 3 native methods, 60 traces, exact document/metric parity, no active attempts, byte-identical round trip
OK: Phase 4 native TTC acceptance passed
```

## Limitations

- The evaluation dataset remains candidate, not frozen/adjudicated benchmark evidence.
- Timing is operational evidence and is not expected to match historical runs.
- RRF representative chunks intentionally differ after deterministic selection; document rank and metrics remain exact.
- The current process request may contain absolute project-local resolved paths.
- The worker assumes the known TTC prototype schema and local Ollama embedding model.
- Real reranker parity remains provider/model-state dependent.
- Phase 5 still must import and rerun the 148-card expansion evidence.
