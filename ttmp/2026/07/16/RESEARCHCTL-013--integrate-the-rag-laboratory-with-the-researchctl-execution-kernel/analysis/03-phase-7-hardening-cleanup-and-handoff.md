---
Title: Phase 7 Hardening Cleanup and Handoff
Ticket: RESEARCHCTL-013
Status: complete
Topics:
    - researchctl
    - experiments
    - architecture
    - security
DocType: analysis
Intent: ""
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/api/experiment_handlers.go
      Note: Read-only domain catalog after writable route deletion
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/gojamodules/rag/module.go
      Note: Pure authoring surface after lifecycle deletion
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcontract/README.md
      Note: Final authority and retired-path documentation
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/observer.go
      Note: Retained observation-only domain executor
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/web/src/components/pages/EvaluationPage/EvaluationPage.tsx
      Note: Researchctl handoff and read-only catalog UI
    - Path: repo://pkg/lab/fuzz_test.go
      Note: Canonicalization and run-export fuzz gates
    - Path: repo://pkg/rag/labrunner/process.go
      Note: Redacted supervised worker boundary
ExternalSources: []
Summary: ""
LastUpdated: 0001-01-01T00:00:00Z
WhatFor: ""
WhenToUse: ""
---


# Phase 7 Hardening, Cleanup, and Handoff

## Executive summary

Phase 7 completes the coherent RAG lifecycle cutover. Researchctl is now the only supported authority for native RAG specifications, runs, attempts, retries, observation ordering, terminal state, verified artifacts, export, and import. Rag-evaluation-system retains domain authoring, retrieval, fusion, reranking, relevance, manifest, and query-trace semantics, exposed through a pure JavaScript export and an observation-only worker.

The former database-backed JavaScript `rag.open` lifecycle, `pkg/raglab.Laboratory`, persisted executor, `internal/services/experimentrun`, prototype specification fingerprint contract, SQLite catalog façade, writable `/api/v1/lab/specifications` and `/api/v1/lab/runs` endpoints, and frontend clients for those endpoints were deleted. Historical experiment tables remain explicit migration history, but no supported code writes them.

Both repositories pass full tests without `GOWORK=off`, targeted race tests, `go vet`, and full pinned linters. Frontend typecheck/build and focused component checks pass. Phase 4 and Phase 5 acceptance were rerun after cleanup with zero parity discrepancies.

## Final authority map

| Concern | Owner | Retained implementation |
|---|---|---|
| Pure RAG authoring | RAG | `pkg/gojamodules/rag`, `pkg/raglab` builders, `rag-retrieval-spec/v1` export |
| Corpus/chunk/index/embedding/evaluation semantics | RAG | immutable domain services, manifests, read-only catalog endpoint |
| Retrieval/fusion/reranking/relevance | RAG | `pkg/raglab.ObservationExecutor`, `internal/services/immutableretrieval` |
| Live worker protocol | Shared boundary | `researchctl-rag-runner-stdio/v1`, `cmd/rag-lab-worker` |
| Specification/run/attempt lifecycle | Researchctl | `pkg/lab`, `internal/labsqlite` |
| Input verification and lineage | Researchctl adapter using RAG contract | `pkg/rag/labrunner`, `pkg/rag/spec` |
| Artifact custody, export, import | Researchctl | verified artifact tree and `researchctl-run-export/v1` |
| Operator inspection | Researchctl | `lab runs list/show`, canonical export |

No RAG vocabulary was added to the core laboratory schema.

## Cleanup performed

### Removed lifecycle and persistence paths

- `pkg/raglab/laboratory.go` and tests.
- Persisting `pkg/raglab.Executor` and recorder tests; only the internal retrieval algorithm used by `ObservationExecutor` remains.
- `internal/services/experimentrun` and tests.
- `internal/experimentspec` and prototype run-specification fingerprint tests.
- SQLite-backed `pkg/raglab.NewSQLiteCatalog` façade and tests.
- JavaScript `rag.open`, `toSpec`, `toJSON`, persist, start, execute, provider callbacks, and laboratory TypeScript declarations.
- Writable experiment specification/run/trace/completion API routes.
- RTK Query types/hooks, Storybook mocks, and Evaluation page controls for removed endpoints.
- Direct lifecycle examples `02-validate-persist-start.js` and `03-execute-with-geppetto.js`.

### Retained domain paths

- `internal/experiments.Fingerprint` remains because immutable corpus, chunk, index, and embedding artifacts still require domain content identities. It is not a run identity.
- Immutable artifact tables and migrations remain domain catalog state.
- Historical experiment tables remain append-only migration history to avoid destructive migration behavior; no route, JavaScript API, service, or executor writes them.
- `pkg/raglab.ArtifactCatalog` remains an abstract domain lineage validation contract and test oracle; researchctl owns real execution-time resolution.
- `LoadEvaluationCards`, channel retrieval, embedding/reranking interfaces, and trace/metric computation remain RAG-owned worker behavior.
- `GET /api/v1/lab/catalog` remains a read-only domain artifact inventory endpoint.

## Process isolation decision

An external process boundary is required and implemented for native cross-repository execution. Researchctl invokes an argument vector directly without a shell, sends one bounded protocol request, validates strict NDJSON observations, propagates cancellation, and withholds laboratory database authority.

An additional OS sandbox is not required for the current trusted local worker acceptance gate. The worker still needs intentional read access to the TTC catalog/artifacts and network access to configured embedding or reranking providers. For untrusted third-party workers or multi-tenant execution, a follow-up should add a supervisor policy with:

- dedicated UID/container or user namespace;
- read-only mounted verified inputs;
- a single writable artifact staging directory;
- egress allowlists for frozen provider endpoints;
- CPU, memory, process, and wall-clock limits;
- explicit inherited-environment allowlist;
- syscall/filesystem restrictions appropriate to the platform.

The current subprocess error path no longer returns raw stderr. It records only byte count and SHA-256, preventing provider secrets printed by a worker from entering attempt errors.

## Security hardening

- Runner commands remain argument arrays and never pass through a shell.
- Symlink, digest, size, project-boundary, and artifact-path tests pass.
- Worker stderr content is redacted and represented by digest/size only.
- Reranker base URLs must use HTTP(S), include a host, and omit userinfo, query strings, and fragments so credentials cannot be embedded in endpoint configuration.
- Source TTC DB, WAL, and SHM SHA-256 values remained byte-identical across repeated read-only worker tests.
- Filters and unsupported representations still fail before observations.
- No generated databases, model credentials, `.env` files, or generated frontend asset bundles are committed.

Source catalog no-mutation evidence:

```text
rag-eval.db     a945ee76030c5efe0443d629815d1c1ccd646556109f30f6ee8da348f6592a88
rag-eval.db-wal 39defa434b692491756a5d2a799c5e13cc768eb286e942a097c574cda9ef9a73
rag-eval.db-shm 970c9933270611587d0d999bfd2d9577c39407742ebf07abde5d6401da6fd605
```

## Fuzz and property evidence

Two Go fuzz targets were added:

- `FuzzCanonicalJSONIsIdempotent` decodes arbitrary JSON with `UseNumber`, canonicalizes it, decodes canonical output, and requires byte-identical second canonicalization.
- `FuzzDecodeRunExportNeverPanics` exercises strict run-export decoding on arbitrary bytes.

Ten-second runs completed approximately 85,000 canonicalization executions and 40,000 run-export decoder executions without failure. Import atomicity, idempotent reuse, collision rejection, and byte-identical reconstruction property tests were also repeated at high counts.

## Storage measurements

Measurements are fresh temporary acceptance runs after final cleanup. WAL and SHM are zero after clean process closure.

### 20-card native suite

Three runs (BM25, vector, weighted RRF), 60 traces total:

| Item | Bytes |
|---|---:|
| SQLite laboratory | 1,884,160 |
| Verified artifact tree | 1,436 |
| BM25 run export | 683,607 |
| Vector run export | 685,338 |
| Weighted-RRF run export | 1,348,969 |

### 148-card expansion suite

Two runs (imported external plus native), 296 traces total:

| Item | Bytes |
|---|---:|
| SQLite laboratory | 12,582,912 |
| Verified artifact tree | 572 |
| External run export | 9,523,199 |
| Native run export | 9,927,684 |

Trace JSON dominates storage. The artifact tree is small because canonical specification artifacts are compact and query traces/metrics are normalized into SQLite/export evidence. No storage optimization is required for the current candidate scale; future large suites should evaluate compression or paged trace export without changing canonical semantics.

## Validation matrix

| Gate | Result |
|---|---|
| Researchctl `go test ./...` using parent workspace | pass |
| RAG `go test ./...` using parent workspace | pass |
| Targeted lifecycle/RAG race tests | pass |
| `go vet ./...` in both repositories | pass |
| Researchctl full golangci-lint | 0 issues |
| RAG full pinned golangci-lint | 0 issues |
| Web typecheck and production build | pass; only existing chunk-size warning |
| Reusable frontend typecheck/focused tests | pass |
| Canonicalization/run-export fuzz | pass |
| Import atomicity/idempotency/property repetitions | pass |
| Read-only catalog byte-identity | pass |
| Path/artifact/network/environment/secret tests | pass |
| Phase 4 native TTC parity acceptance | pass, zero discrepancies |
| Phase 5 import/native expansion acceptance | pass, zero blocking discrepancies |
| Native export/import reconstruction | byte-identical |

## Scientific boundary

All TTC results remain candidate development evidence. Phase 7 does not perform human adjudication, freeze holdout membership, execute holdouts, or claim production quality. Real reranker parity remains deferred until server implementation/version, model digest, endpoint behavior, tokenization/truncation, and request parameters are frozen.

## Handoff

The code is continuation-ready. Future scientific work should create a separate ticket for adjudication and holdout execution. Future sandbox work should create a separate worker-supervision ticket. The integration ticket should not be reopened to add RAG vocabulary to the core or restore a second lifecycle authority.
