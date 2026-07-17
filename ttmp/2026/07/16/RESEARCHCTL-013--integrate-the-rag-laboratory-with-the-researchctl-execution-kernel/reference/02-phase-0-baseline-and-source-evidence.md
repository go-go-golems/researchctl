---
Title: Phase 0 baseline and source evidence
Ticket: RESEARCHCTL-013
Status: active
Topics:
    - architecture
    - experiments
    - implementation-guide
    - researchctl
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/data/artifacts/metrics/ttc-expansion-v0-candidate.json
      Note: External expansion aggregate metrics copied into ticket fixtures
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/data/artifacts/traces/ttc-expansion-v0.json
      Note: External 148-card trace evidence preserved by digest and size
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/data/rag-eval.db
      Note: Source catalog run and trace evidence queried for the frozen baseline
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/services/experimentrun/service.go
      Note: Defines prototype identity and lifecycle behavior observed in the database
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/executor.go
      Note: Defines prototype trace and metric behavior characterized by the fixtures
    - Path: repo://pkg/lab/runtime.go
      Note: Target execution boundary validated in the baseline
ExternalSources: []
Summary: Frozen source revisions, TTC identifiers, representative prototype evidence, baseline validations, known failures, and report-claim status for the RAG integration.
LastUpdated: 2026-07-16T20:45:00-04:00
WhatFor: Use as the Phase 0 evidence baseline and as the source of prototype identifiers and fixtures for contract/parity work.
WhenToUse: Consult before changing contracts, comparing native behavior, importing expansion evidence, or interpreting the July 16 report.
---


# Phase 0 baseline and source evidence

## Purpose

This document freezes the source state and representative evidence used to design the RAG integration. It distinguishes facts observed in code/database artifacts from report prose and records failures that must not be rediscovered by later implementers.

The fixture directory is:

`fixtures/prototype-rag-v1/`

The 25.4 MB expansion trace is not duplicated in Git. Its absolute source path, digest, and size are frozen in `expansion-artifact-manifest.json`; the small metrics artifact is copied into the ticket.

## Source revisions and working-tree state

| Repository | Branch | Revision at baseline | Initial state |
|---|---|---|---|
| researchctl | `task/benchmark-cpu-inference` | `fdf01d5f3b13c2342463dc478f921eeae930b32f` | clean before RESEARCHCTL-013 ticket files; branch nine commits ahead |
| rag-evaluation-system | `task/rag-eval-ttc` | `baa91cf32411d500e3bee78fb16455385315bc64` | clean |

The parent workspace files are outside either repository Git root:

- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go.work`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/go.work`

Both initially declared Go 1.25 while participating modules require Go 1.26.x. Running `go work use` changed both local workspace files to `go 1.26.5`. Because they are outside repository roots, this local alignment cannot be committed in either child repository; reproducible setup documentation or a tracked workspace owner remains a follow-up concern.

## Frozen TTC catalog identities

Observed from `data/rag-eval.db` at the frozen RAG revision:

| Kind | ID | Schema/status | Count | Parent |
|---|---|---|---:|---|
| Corpus snapshot | `sha256:be434a1422487d33e324b5f3833067dcc530efab2df0fea2f7e7bfa9ca86f409` | `rag-eval-corpus-snapshot/v1` | 200 documents | root |
| Chunk set | `sha256:ef7bdab76583f092d7bc50c9f501fe8c17739d395fcb37d0eaaba5a09c7c9392` | manifest-defined | 2,024 chunks | corpus snapshot |
| BM25 artifact | `sha256:cf6491873ec521135ade41000800751dc8eeaecba52dabbeacda1cf530f7b691` | `rag-eval-bm25-artifact/v1` | 2,024 chunks | chunk set |
| Embedding set | `sha256:2665c5249b8352ce6904fc00c934534dd179f3eeef0a6a75429a9034be0e03e0` | manifest-defined | 2,024 vectors | chunk set |
| Baseline evaluation | `candidate:ttc-baseline-v1` | candidate | 20 cards | corpus snapshot |
| Expansion evaluation | `candidate:ttc-expansion-v0` | candidate | 148 cards | corpus snapshot |

The corpus selection manifest uses fixed kind quotas: 35 FAQs, 18 pages, 48 posts, 80 products, and 19 guides, totaling 200. The report’s much larger content-type counts describe the source export/inventory, not the selected immutable baseline snapshot. Report wording that says this snapshot itself contains thousands of products is therefore inaccurate and must be corrected.

## Frozen representative specification and run

The representative weighted-RRF specification is:

`sha256:145943f4cd1c66df2d8f96f8b5c3dd2e2b07b6d8f005d31925c3a588d6625f51`

Its successful representative run is:

`run_df3cce0d3068587675f5441e01f15002`

Observed terminal summary:

```json
{
  "status": "succeeded",
  "metrics": {
    "answerableQueries": 19,
    "meanReciprocalRank": 0.8201754385964911,
    "meanRelevantRecallAtResults": 0.8157894736842105,
    "queries": 20
  },
  "storage": {
    "totalMilliseconds": 1884,
    "wallClockMilliseconds": 2090
  }
}
```

Fixtures:

- `prototype-specification.json` — decoded prototype specification row.
- `prototype-run-summary.json` — decoded representative terminal summary.
- `prototype-query-trace.json` — one complete representative query trace.

These fixtures characterize the source. They are not target schemas and their IDs are not compatibility contracts.

## Frozen expansion artifacts

| Artifact | Size | SHA-256 |
|---|---:|---|
| `data/artifacts/traces/ttc-expansion-v0.json` | 25,448,901 bytes | `24d9ab04c2b80939dca3846118fe31dac90f5833c042bdf4994d206748ac7fa4` |
| `data/artifacts/metrics/ttc-expansion-v0-candidate.json` | 1,374 bytes | `476a45970131cc26d2396903bbb58f1e7a0219070f9ab32f4090575895e89b4e` |

The expansion artifacts were produced by standalone trace and scoring scripts. At baseline, all nine persisted prototype experiment specifications still reference `candidate:ttc-baseline-v1`. The expansion evidence must therefore be imported as external evidence before a distinct native run is performed.

## Prototype run-state observation

At baseline the prototype database contains:

- 13 runs total.
- 7 succeeded runs.
- 3 failed runs.
- 3 open runs.
- 211 query traces.

Two open runs contain 10 and 4 traces respectively. This demonstrates why native RAG execution must use researchctl’s detached terminal persistence and stale-attempt semantics rather than preserve the prototype lifecycle implementation.

## Baseline validation results

### researchctl

Passed:

```bash
GOWORK=off go test ./... -count=1
GOWORK=off go test -race ./internal/labsqlite ./pkg/lab ./pkg/codesign/labrunner -count=1
GOWORK=off go vet ./...
GOWORK=off golangci-lint run
pnpm --dir web/workbench typecheck
pnpm --dir web/workbench test
ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/scripts/03-phase0-acceptance.sh
```

The acceptance script reproduced:

- Execution identity `sha256:d273fcce1dfa8e4481f83b021b2334b55803f797d57ede8e237c09ed86ccc653`.
- Run-export digest `sha256:ecfb46ed3fecbd0259d47b57a9959fbbcb6cc56d787aea933717ea63f816699b`.
- Two attempts, two metrics, four canonicalization vectors, and three rejection vectors.

After local parent-workspace alignment, normal focused Go tests pass:

```bash
go test ./pkg/lab ./internal/labsqlite ./pkg/codesign/labrunner -count=1
```

Normal workspace-mode `golangci-lint run` still fails loading local workspace export data:

```text
level=warning msg="[runner] Can't run linter goanalysis_metalinter: inspect: failed to load package engine: could not load export data: no export data for \"github.com/go-go-golems/go-go-goja/pkg/engine\""
level=error msg="Running error: can't run linter goanalysis_metalinter
inspect: failed to load package engine: could not load export data: no export data for \"github.com/go-go-golems/go-go-goja/pkg/engine\""
```

`GOWORK=off golangci-lint run` passes with `0 issues`. This is a workspace tooling issue, not a researchctl source diagnostic.

### rag-evaluation-system

Before workspace alignment, normal focused tests failed exactly as follows:

```text
go: module ../glazed listed in go.work file requires go >= 1.26.1, but go.work lists go 1.25; to update it:
	go work use
go: module ../go-go-goja listed in go.work file requires go >= 1.26.1, but go.work lists go 1.25; to update it:
	go work use
go: module . listed in go.work file requires go >= 1.26.5, but go.work lists go 1.25; to update it:
	go work use
go: module ../geppetto listed in go.work file requires go >= 1.26.3, but go.work lists go 1.25; to update it:
	go work use
go: module ../pinocchio listed in go.work file requires go >= 1.26.3, but go.work lists go 1.25; to update it:
	go work use
```

After `go work use` updated the parent workspace to Go 1.26.5, these passed without `GOWORK=off`:

```bash
go test ./pkg/raglab ./pkg/gojamodules/rag ./pkg/xgoja/providers/rag -count=1
go test ./... -count=1
pnpm --dir web typecheck
pnpm --dir packages/rag-evaluation-site typecheck
pnpm --dir packages/rag-evaluation-site test:focused
```

Repository-wide `pnpm check` is not clean at baseline: it reports 149 errors, 268 warnings, and 17 informational diagnostics across historical and current JavaScript/TypeScript files. Changed files must be kept clean, but unrelated global Biome cleanup is outside this integration’s walking skeleton.

## Report claim status

| Claim area | Status | Evidence or correction |
|---|---|---|
| Immutable TTC source-derived snapshot | implemented | One content-addressed selected snapshot exists. |
| Snapshot contains the full thousands-of-documents inventory | incorrect wording | The selected baseline snapshot contains 200 documents; larger counts describe source inventory. |
| Immutable chunk/BM25/embedding identities | implemented logically | Catalog identities exist; actual file/tree custody still needs researchctl verification. |
| Typed RAG builder and JavaScript API | implemented | Go, Goja, xgoja tests pass. |
| Raw BM25/vector/RRF execution | implemented | Native prototype 20-card runs and traces exist. |
| Reranking | implemented for the current prototype path | Real runs include successful and failed attempts; model determinism/identity remains a limitation. |
| Filters prevent retrieval leakage | not implemented in executor | Filter values are built/validated but never passed to retrieval backends. |
| Parent-chunk collapse | proposed/pending | Explicitly rejected by the current executor. |
| Summary/question representations | proposed/pending | Explicitly rejected by the current executor. |
| Run ID derives from canonical spec/dataset | incorrect | Specification IDs are content-derived; run IDs are random replicates. |
| All runs terminate immutably | mixed after cutover | Three legacy prototype runs remain open; all researchctl Phase 4/5 attempts and runs are terminal. |
| 148-card development result | imported and natively reproduced | Standalone v0 evidence was imported; corrected immutable v1 was rerun natively with exact document-rank and aggregate metric parity. |
| Frozen benchmark | pending | Candidate labels exist; adjudication and holdout freeze remain open. |
| Vault as a second evaluated corpus | pending/design only | Inclusion policy exists; snapshot/artifacts/evaluation/experiments remain open. |
| UI under reusable package alone | incomplete description | Reusable package exists, while application pages such as EvaluationPage live under `web/`. |

## Phase 0 implications

The baseline supports the chosen implementation direction:

1. Preserve operational retrieval code and domain vocabulary.
2. Do not preserve prototype lifecycle authority.
3. Freeze target contracts from representative fixtures, not from prose claims.
4. Reject unsupported features rather than claim compatibility.
5. Treat expansion JSON as imported evidence and candidate science.
6. Keep workspace setup failures documented because both parent workspaces are outside child repository version control.
