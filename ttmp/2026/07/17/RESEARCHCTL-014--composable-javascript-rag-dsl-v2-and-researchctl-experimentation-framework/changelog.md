# Changelog

## 2026-07-17

- Initial workspace created


## 2026-07-17

Completed evidence-first v2 RAG DSL research and architecture: shared typed pipeline IR, separate product/study targets, faithful rag-sol2 multi-representation semantics, researchctl observation-only execution, deterministic matrix identity probe, phased implementation and validation plan.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/design-doc/01-composable-rag-dsl-v2-architecture-and-implementation-guide.md — Primary 72 KB architecture and intern implementation guide
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/reference/01-investigation-diary.md — Chronological investigation and review guidance
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/reference/02-evidence-catalogue-and-source-notes.md — Repository and external evidence catalogue
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/scripts/01-normalize-v2-spec.mjs — Deterministic matrix and semantic identity design probe


## 2026-07-17

Ticket closed


## 2026-07-17

Architecture-review addendum: clarified repository ownership, operator IDs versus schemas/APIs, transcript-specific unitizers, researchctl execution terminology, authoring-only lambdas, greenfield removal of v1 compatibility, semantic versus durable DAGs, scraper workflow reuse boundaries, and added a comprehensive glossary.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/design-doc/01-composable-rag-dsl-v2-architecture-and-implementation-guide.md — Revised canonical contract ownership greenfield cutover and rag-pipeline domain
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/reference/01-investigation-diary.md — Recorded architecture review evidence changes and validation failures
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/reference/03-rag-dsl-v2-glossary-and-architecture-clarifications.md — Review answers and comprehensive RAG DSL vocabulary


## 2026-07-17

Applied uncompromising greenfield simplification: fixed one canonical contract/API/adapter/protocol/worker surface, removed all transition architecture, made versioning and contract placement final, replaced migration/coexistence with destructive cutover and negative absence tests, and added a concrete cross-repository deletion inventory including retired RAG lifecycle tables.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/design-doc/01-composable-rag-dsl-v2-architecture-and-implementation-guide.md — Binding greenfield policy and concrete replacement/deletion inventory
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/reference/01-investigation-diary.md — Recorded full greenfield audit rationale and review instructions
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/reference/03-rag-dsl-v2-glossary-and-architecture-clarifications.md — Final contract placement versioning and destructive cutover semantics


## 2026-07-17

Architecture correction: researchctl remains fully RAG-independent. Moved contract wrapping, study/preview CLI, deep validation, catalog alias resolution, and worker semantics to rag-evaluation-system/pkg/researchctladapter and cmd/rag-eval. Researchctl exposes only generic lab/process-runner/execute-spec APIs with opaque domain config and generic observation frames.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/design-doc/01-composable-rag-dsl-v2-architecture-and-implementation-guide.md — Dependency-inverted fully independent researchctl architecture
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/reference/01-investigation-diary.md — Recorded design comparison rationale and rejected alternatives
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/reference/03-rag-dsl-v2-glossary-and-architecture-clarifications.md — Corrected repository split and generic domain terminology


## 2026-07-17

Phase 0 implementation baseline: expanded the ticket into 139 detailed phase tasks, captured clean starting revisions and test baselines across three repositories, fixed active-workspace REPL API drift, added a reproducible acceptance script, and recorded the strict implementation diary step.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/workbench/server/server.go — Pass parent context to the active replapi.New signature (commit 2c3e460)
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/reference/01-investigation-diary.md — Detailed implementation baseline and failures
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/scripts/02-phase0-acceptance.sh — Reproducible Phase 0 acceptance
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/tasks.md — 139-task implementation ledger and phase gates


## 2026-07-17

Phase 0 complete: baseline code fix committed as 2c3e460 and the full design/task/diary package committed as 687eb22; Phase 1 generic runner work is now active.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/reference/01-investigation-diary.md — Phase 0 commit hashes and validation evidence
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/tasks.md — Phase 0 complete and Phase 1 active


## 2026-07-17

Phase 1 complete: added the public domain-neutral researchctl-runner-stdio/v1 SDK, verified input resolver, strict direct-argv process runner, secret/output and artifact custody controls, generic execute-spec CLI, echo worker, and real-laboratory conformance tests (commits 28d7232 and efdfaac).

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/cmds/external_experiment.go — Public generic execution command
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/processrunner/runner.go — Generic runner implementation and protocol enforcement
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/reference/01-investigation-diary.md — Detailed Phase 1 implementation diary


## 2026-07-17

Phase 2 complete: replaced the canonical RAG package with dependency-free v2 IR/target/manifest/trace contracts, added deterministic typed graph and product/study compilation, generated ten unique rag-sol2 matrix cells, isolated disposable v1 DTOs, and passed full tests/race/vet/pinned lint (commits 6671010 and ba8f0e9).

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/reference/01-investigation-diary.md — Detailed Phase 2 implementation diary
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcompiler/normalize.go — Deterministic compiler core
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcontract/types.go — Sole canonical RAG v2 contract


## 2026-07-17

Phase 3 complete: replaced require-rag in place with the pure Go-backed v2 descriptor/builder DSL, immediate hidden-symbol configurators, product/study/explain/preview terminals, precise TypeScript declarations, xgoja packaging, byte-identical JS/Go target tests, negative v1 absence tests, and runnable examples (commits 4d50083 and f6d93b5).

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/reference/01-investigation-diary.md — Detailed Phase 3 diary and validation evidence
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/gojamodules/rag/module.go — Goja v2 cutover
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragmodel/compile.go — Pure authoring compiler model


## 2026-07-17

Phase 4 complete: native v2 operators, immutable materialization lineage, topological engine, evaluators, authoritative observations, and generic-protocol RAG worker (commit ede0374080ea9643f2ea2ab9b2ab6ae0a00ed5d9).

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/scripts/05-phase4-acceptance.sh — Acceptance evidence
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-worker/main.go — Generic protocol worker boundary
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/engine.go — Native execution authority


## 2026-07-17

Phase 5 complete: RAG-owned public-SDK adapter, verified manifest envelopes, TTC alias resolution, study/preview CLI, real scratch laboratory preview, and destructive removal of all researchctl RAG surfaces (researchctl 222862a; RAG 5356822 and 2a049db).

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/validation.go — Domain-neutral trace contract
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-eval/cmds/study/command.go — RAG-owned study lifecycle UX
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/adapter.go — RAG-to-generic specification boundary


## 2026-07-17

Phase 6: froze deterministic rag-sol2 parity, executed the labeled 148-query ten-cell candidate matrix, corrected target-aware deduplicated evaluation, shared static preparation, and destructively removed all prototype/playground runtimes (commits 310bb31, bf2b567, 8721dad).

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/rag-sol2/README.md — Canonical parity scope, discrepancy classification, and candidate evidence
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/engine.go — Shared static preparation and target-aware evaluation
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/parity_test.go — Deterministic extracted semantic oracle and evaluator regressions
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/parity_matrix_test.go — Five-variant by two-collapse researchctl integration invariants


## 2026-07-17

Published the dry-run-verified Phase 6 parity/cutover ticket bundle to /ai/2026/07/17/RESEARCHCTL-014/RESEARCHCTL-014 Phase 6 Parity Cutover.pdf.


## 2026-07-18

Phase 7: added strict prepared product execution, host-owned policies and trace custody, exact deployment qualification, a net/http reference host, retrieval-trace parity, security/concurrency tests, and performance evidence (commits 540c078 and d631ac0).

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-product-server/main.go — Standard-library HTTP reference integration
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/prepared.go — Shared immutable preparation/index lifecycle
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproduct/qualification.go — Exact deployment qualification into study form
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproduct/runtime.go — Researchctl-independent product lifecycle and policies


## 2026-07-18

Published the dry-run-verified Phase 7 product runtime ticket bundle to /ai/2026/07/17/RESEARCHCTL-014/RESEARCHCTL-014 Phase 7 Product Runtime.pdf.


## 2026-07-18

Phase 8: removed retired database/route/UI surfaces, added repository-wide absence and fuzz/custody/measurement proof, passed full race/security/schema/DTS/frontend gates, and published final API/operator/study/cutover/onboarding docs (commits 8d77ac2 and 596cfb3).

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/docs/guides/rag-v2-api-reference.md — Final canonical API map
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/db/db.go — Clean domain-artifact-only database baseline
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcontract/cutover_test.go — Repository-wide retired surface absence enforcement
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/adapter_test.go — Input byte integrity and canonical reconstruction measurement proof


## 2026-07-18

Final RESEARCHCTL-014 bundle dry-run verified and published to /ai/2026/07/17/RESEARCHCTL-014/RESEARCHCTL-014 Final RAG v2 Implementation.pdf; final implementation commits are RAG 8d77ac2/596cfb3 and ticket 1ed7d90.


## 2026-07-18

Ticket closed

