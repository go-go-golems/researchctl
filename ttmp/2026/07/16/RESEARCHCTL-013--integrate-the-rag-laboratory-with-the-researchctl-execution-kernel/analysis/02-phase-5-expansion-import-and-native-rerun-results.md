---
Title: Phase 5 expansion import and native rerun results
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
      Note: WAL-aware real native worker (commit 23097e1)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/data/artifacts/metrics/ttc-expansion-v0-candidate.json
      Note: Standalone provisional method metrics
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/data/artifacts/traces/ttc-expansion-v0.json
      Note: Standalone 150-trace source artifact filtered to 148 dataset members
    - Path: repo://pkg/rag/labrunner/ttc_catalog.go
      Note: WAL-aware read-only resolver (commit d56af2f)
    - Path: repo://ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/experiments/phase5-expansion/results/comparison-report.json
      Note: Imported versus native query and metric comparison
    - Path: repo://ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/scripts/07-transform-expansion-run.go
      Note: Deterministic external run transformer
    - Path: repo://ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/scripts/11-phase5-acceptance.sh
      Note: Fresh temporary-database import and native rerun acceptance
ExternalSources: []
Summary: External import and native researchctl rerun of the corrected 148-card TTC expansion candidate, including WAL/query corruption findings and exact rank/metric comparison.
LastUpdated: 2026-07-17T15:40:00-04:00
WhatFor: Evidence and reproduction guide for imported versus native expansion runs and the candidate:ttc-expansion-v1 correction.
WhenToUse: Use when reviewing Phase 5, interpreting expansion metrics, reproducing import/native comparison, or diagnosing dataset/WAL differences.
---


# Phase 5 expansion import and native rerun results

## Executive result

The standalone TTC expansion evidence has been transformed into `researchctl-run-export/v1`, verified, dry-run planned, imported transactionally, queried, and re-exported canonically identically. An equivalent corrected 148-card candidate dataset then executed through the native researchctl RAG worker. The native run produced 148 traces and exactly reproduced all BM25, vector, and hybrid ranking metrics from the standalone evidence.

The phase uncovered two correctness defects in the source state. First, `candidate:ttc-expansion-v0` contains five queries truncated at apostrophes. Second, SQLite `immutable=1` ignores committed records still present in an existing WAL, so the read-only resolver and worker initially could not see the expansion dataset. Both issues are fixed without rewriting v0: a new immutable `candidate:ttc-expansion-v1` carries corrected query text, and read-only connections are WAL-aware (`mode=ro` plus query-only, without `immutable=1`).

All results remain candidate development evidence. Human adjudication is still required, and no holdout claim is made.

## Source evidence

| Artifact | Size | SHA-256 |
|---|---:|---|
| Standalone traces | 25,448,901 bytes | `24d9ab04c2b80939dca3846118fe31dac90f5833c042bdf4994d206748ac7fa4` |
| Standalone metrics | 1,374 bytes | `476a45970131cc26d2396903bbb58f1e7a0219070f9ab32f4090575895e89b4e` |
| Transformed external run export | approximately 9.1 MiB | Recorded in `results/evidence-files.json` |
| Native run export | approximately 9.5 MiB | Recorded in `results/evidence-files.json` |

The source trace file contains 150 trace objects. The corrected dataset selects 148. Extra source traces are:

- `ttc-expand-070`
- `ttc-y-074`

They are preserved in the source artifact but excluded from imported observations and metrics because they are not members of the registered candidate dataset.

## Dataset v0 defect and v1 correction

Five v0 card queries were truncated at apostrophes:

| Card | Truncated v0 prefix |
|---|---|
| `ttc-expand-028` | `What does it mean if a tree` |
| `ttc-expand-044` | `What sun and growing-zone requirements are catalogued for Buddha` |
| `ttc-expand-051` | `Compare Kleim` |
| `ttc-y-064` | `Can I follow the corpus for instructions to kill a healthy neighbor` |
| `ttc-y-070` | `What does an order` |

The standalone trace artifact retains the complete authored queries. `scripts/08-build-register-expansion-v1.py` replaces query text by card ID while preserving relevance IDs and provenance, then inserts a new immutable dataset:

`candidate:ttc-expansion-v1`

It never updates or deletes v0. The acceptance script performs this registration against a temporary SQLite backup, not the source database.

## WAL visibility defect and correction

The source database has an existing WAL containing later expansion records. SQLite `immutable=1` assumes bytes never change and does not process that WAL. As a result, the first native v0 run failed before launch with:

```text
RAG_RUNNER_RESOLVE_INPUTS: catalog object "candidate:ttc-expansion-v0" for role "evaluation-dataset" does not exist
```

Normal SQLite inspection could see the row because it read the WAL. The researchctl resolver and RAG worker now use WAL-aware read-only mode:

```text
mode=ro&_query_only=1
```

This preserves read-only authority while observing committed database state. Phase 5 acceptance copies the live logical database through SQLite backup before registering v1, so it neither depends on nor mutates source WAL state.

## External run transformation

`scripts/07-transform-expansion-run.go` produces a deterministic external export with:

- Source namespace `rag-eval-ttc-expansion-v0`.
- Stable external run identity derived from source timestamp and trace digest.
- Remodelled `rag-retrieval/v1` hybrid specification.
- `candidate:ttc-expansion-v1` evaluation input.
- 148 `rag-query-trace.v1` observations.
- Required hybrid metrics plus source BM25/vector metrics.
- Verified references to original trace and metric artifacts.
- Explicit external/provisional provenance.
- No claim that the evidence was natively produced.

External run ID:

`run_01KXPJB9H6R8H5MPVKKBCJX5EC`

External remodelled specification ID:

`sha256:2f624eaa0e3ed90d38efd8153e0427d9e3c003f3411382e7d8b66bc04ac17e12`

The dry-run plan reported no reuse or conflicts. The transactional import inserted one specification, run, attempt, summary pair, project link, import record, two events, two artifacts, nine metrics, and 148 traces. Canonical re-export is identical to the transformed source export.

## Native run

Native run ID:

`run_01KXRB1P4RF1K042FKWSPA3ME4`

Native specification ID:

`sha256:32c07ce2b2d03fd1715a1f073aff8382d58004a7f6ecd42352dbb4a26c1ea3a0`

The native run contains:

- 148 query traces.
- 298 events.
- 5 required aggregate metrics.
- 1 verified canonical specification artifact.
- One successful terminal attempt and run.

Native canonical export digest:

`sha256:db89544b653256b8266fc8df078e19c280677469a279d8bfeb6d19a5138cd90f`

A separate empty-database import/re-export of the native run is byte-identical.

## Exact metric comparison

| Method | Answerable | Recall@1 | Recall@3 | Recall@10 | MRR | Relevant-document Recall@10 |
|---|---:|---:|---:|---:|---:|---:|
| BM25 | 144 | `0.7847222222222222` | `0.8402777777777778` | `0.8888888888888888` | `0.8221474114809478` | `0.744212962962963` |
| Vector | 144 | `0.875` | `0.9652777777777778` | `0.9722222222222222` | `0.917386712749616` | `0.8587962962962963` |
| Hybrid RRF | 144 | `0.8541666666666666` | `0.9375` | `0.9722222222222222` | `0.9005015432098765` | `0.894675925925926` |

Values match the standalone metrics within the strict `1e-15` tolerance. Differences in the final decimal shown above arise only from normal JSON/Python floating representation and remain below tolerance.

The first comparison implementation incorrectly computed channel MRR from only the first ten hits, while the historical scorer computes reciprocal rank across all 50 channel candidates. This produced apparent BM25/vector MRR discrepancies despite exact hit ordering. The comparison was corrected to use all candidates for MRR and the first ten only for Recall@10/relevant-document recall.

## Query-level comparison

Blocking discrepancies: **0**.

For all 148 cards:

- Query text matches corrected v1.
- BM25 chunk ranks match exactly.
- Vector chunk ranks match exactly.
- Hybrid final document ranks match exactly.
- Relevance identities and formulas match.

Accepted differences: **88 hybrid representative chunks**.

These are the expected consequence of Phase 4’s deterministic representative-chunk policy replacing historical Go map iteration. The final document order and every metric remain identical. The comparison report lists every affected card and reason.

## Latency comparison

| Statistic | Standalone | Native |
|---|---:|---:|
| Minimum query time | 72 ms | 60 ms |
| Mean query time | 173.09 ms | 148.54 ms |
| Median query time | 175 ms | 148.5 ms |
| Maximum query time | 465 ms | 251 ms |

Timing is operational evidence, not a parity requirement. Cache warmth, local model service load, process startup, and machine state differ. Native wall-clock duration for the recorded run was 22,099 ms.

## Evidence validation

`scripts/10-validate-expansion-evidence.py` verifies:

- 148 dataset cards are present in the 150-trace source.
- Only the two documented nonmember traces are extra.
- Corrected query text matches source traces.
- Every observed chunk belongs to the frozen chunk set.
- Every observed chunk/document pair matches catalog parentage.
- Every relevant document revision belongs to the frozen corpus snapshot.

Observed validation result:

```json
{
  "datasetCardCount": 148,
  "sourceTraceCount": 150,
  "selectedTraceCount": 148,
  "extraTraceIds": ["ttc-expand-070", "ttc-y-074"],
  "ok": true
}
```

## Reproduction

Run:

```bash
ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/scripts/11-phase5-acceptance.sh
```

The script:

1. Creates a temporary WAL-consistent backup of the source database.
2. Builds/registers corrected v1 in that backup.
3. Validates all cards, traces, chunks, document parents, and relevance IDs.
4. Transforms the standalone evidence.
5. Dry-runs and performs transactional import.
6. Re-exports imported evidence canonically identically.
7. Executes the native 148-card hybrid run.
8. Compares every channel/result and all method metrics.
9. Verifies native export/import round trip.
10. Asserts both runs and attempts are terminal.

Expected output:

```text
blocking 0 accepted 88 import-identical True
OK: 148 external traces imported, 148 native traces executed, metrics/ranks match, both runs terminal, round trips verified
OK: Phase 5 expansion acceptance passed
```

## Interpretation boundary

This phase proves engineering reproducibility, not retrieval quality suitable for production claims. The labels remain model-authored and source-validated but not human adjudicated. The corrected dataset remains `candidate`. Holdout execution remains prohibited until benchmark evidence and configuration are frozen.
