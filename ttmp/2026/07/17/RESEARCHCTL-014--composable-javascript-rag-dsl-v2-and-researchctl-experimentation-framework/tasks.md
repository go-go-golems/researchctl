# Tasks

## Current implementation status

- **Current phase:** Phase 1 — generic researchctl external-runner SDK and protocol.
- **Target:** one greenfield RAG v2 system with researchctl remaining fully domain-independent.
- **Commit rule:** each phase ends with passing phase gates, a diary/changelog update, and focused commits in every repository changed by that phase.
- **Compatibility rule:** no aliases, converters, dual readers/runners, deprecated APIs, migration utilities, or retained prototype runtime paths in the final tree.

## Phase 0 — Baseline, sequencing, and commit hygiene

- [x] Confirm all three repositories are on the intended task branches and record exact starting commits. <!-- t:p001 -->
- [x] Review working trees and preserve unrelated user changes; establish the files owned by this implementation. <!-- t:p002 -->
- [x] Reopen RESEARCHCTL-014 metadata for implementation and retain completed research tasks as historical evidence. <!-- t:p003 -->
- [x] Expand `tasks.md` into detailed phase gates and acceptance tasks. <!-- t:p004 -->
- [x] Record the binding package, schema, operator-ID, command, and protocol names before implementation. <!-- t:p005 -->
- [x] Inventory every researchctl RAG-specific file that must be deleted after generic replacement exists. <!-- t:p006 -->
- [x] Inventory every rag-evaluation-system prototype package, table, command, and generated declaration to rewrite or delete. <!-- t:p007 -->
- [x] Inventory the minimal rag-sol2 fixtures and behaviors needed for one-time semantic parity. <!-- t:p008 -->
- [x] Capture dependency-direction acceptance: researchctl must never import rag-evaluation-system; only the RAG adapter imports researchctl public packages. <!-- t:p009 -->
- [x] Run and record baseline `go test ./...` for researchctl with the active workspace. <!-- t:p010 -->
- [x] Run and record baseline `go test ./...` for rag-evaluation-system with the active workspace. <!-- t:p011 -->
- [x] Run and record available rag-sol2 deterministic self-tests or document exact environmental blockers. <!-- t:p012 -->
- [x] Add a ticket-local acceptance script for phase/task/status/dependency checks. <!-- t:p013 -->
- [x] Update the implementation diary with baseline commands, failures, commits, and review instructions. <!-- t:p014 -->
- [x] Commit the completed RESEARCHCTL-014 research/design package and Phase 0 implementation plan in researchctl. <!-- t:p015 -->

## Phase 1 — Generic researchctl external-runner SDK and protocol

- [x] Define a domain-neutral `researchctl-runner-stdio/v1` request and NDJSON frame contract under public researchctl packages. <!-- t:p101 -->
- [x] Ensure the generic request carries `AttemptRequest`, opaque canonical domain configuration, verified generic artifact locations, and no domain-specific DTO. <!-- t:p102 -->
- [x] Define generic runner capability advertisement using opaque domain/version strings. <!-- t:p103 -->
- [x] Implement a generic process runner using direct argv execution without a shell. <!-- t:p104 -->
- [x] Implement generic event, trace-kind/value, metric, artifact, error, and terminal frame decoding. <!-- t:p105 -->
- [x] Preserve stderr content redaction, byte counts, SHA-256 diagnostics, bounded frame sizes, cancellation, and process cleanup. <!-- t:p106 -->
- [x] Implement generic artifact-name/path validation and attempt-root custody without RAG vocabulary. <!-- t:p107 -->
- [x] Add a generic `experiment execute-spec` loader/command for already-wrapped execution specifications. <!-- t:p108 -->
- [x] Add a deterministic non-RAG echo worker fixture proving the protocol and generic command. <!-- t:p109 -->
- [x] Add protocol strict-decoding, malformed-frame, unknown-frame, oversized-frame, partial-observation, cancellation, timeout, and launch-failure tests. <!-- t:p110 -->
- [x] Add generic required-measure and terminal-completion integration tests through the real laboratory. <!-- t:p111 -->
- [x] Add secret-canary tests scanning errors, events, traces, artifacts, exports, stdout, and stderr. <!-- t:p112 -->
- [x] Prove `pkg/lab` and the generic runner packages contain no RAG/retrieval/embedding vocabulary. <!-- t:p113 -->
- [x] Run researchctl unit tests, targeted race tests, vet, and pinned lint for the generic runner slice. <!-- t:p114 -->
- [x] Update diary/changelog and commit the generic researchctl runner/execute-spec slice. <!-- t:p115 -->

## Phase 2 — Canonical RAG contract, typed IR, normalization, and target compiler

- [ ] Rewrite `pkg/ragcontract` as the sole `rag-pipeline/v2` contract with strict codecs and no researchctl/runtime/provider dependencies. <!-- t:p201 -->
- [ ] Define typed input/output port kinds and the normalized `rag-pipeline-ir/v2` node/edge model. <!-- t:p202 -->
- [ ] Define versioned operator references and normalized config envelopes without a generic public raw-node API. <!-- t:p203 -->
- [ ] Define corpus, unit, chunk, representation, embedding, index, model, prompt, and evaluation manifests with parent digests. <!-- t:p204 -->
- [ ] Define representation, collapse-target, and evidence identities as distinct fields and types. <!-- t:p205 -->
- [ ] Define `rag-product-plan/v2`, `rag-study/v2`, and `rag-pipeline-execution/v2` target DTOs. <!-- t:p206 -->
- [ ] Define `rag-query-trace/v2` including channel hits, collapse groups, fusion contributions, hydration, reranking, generation, relevance, timing, usage, and failures. <!-- t:p207 -->
- [ ] Implement strict structural validation, stable issue codes/paths, and unknown-field rejection. <!-- t:p208 -->
- [ ] Implement deterministic normalization, default expansion, ordering rules, and node IDs. <!-- t:p209 -->
- [ ] Implement typed DAG construction, cycle detection, port compatibility, and stable topological ordering. <!-- t:p210 -->
- [ ] Implement recipe expansion to ordinary IR nodes. <!-- t:p211 -->
- [ ] Implement product target compilation and target-specific validation. <!-- t:p212 -->
- [ ] Implement study variant/factor expansion, stable cell IDs/order, replicate metadata, and execution-spec compilation. <!-- t:p213 -->
- [ ] Implement requested-measure derivation as pure RAG data ready for the researchctl adapter. <!-- t:p214 -->
- [ ] Add golden JSON/schema/identity vectors for IR, product, study, ten rag-sol2 matrix cells, and query traces. <!-- t:p215 -->
- [ ] Add normalization idempotence, semantic/display identity, matrix uniqueness, malformed graph, and strict-decoder property/fuzz tests. <!-- t:p216 -->
- [ ] Prove `pkg/ragcontract` imports no Goja, Bleve, providers, SQLite, filesystem runtime, or researchctl packages. <!-- t:p217 -->
- [ ] Run RAG contract/compiler unit tests, race tests, vet, and lint. <!-- t:p218 -->
- [ ] Update diary/changelog and commit the canonical contract/compiler slice. <!-- t:p219 -->

## Phase 3 — Go-backed JavaScript DSL v2 and TypeScript contract

- [ ] Replace the current `require("rag")` public API in place; do not add a parallel module name. <!-- t:p301 -->
- [ ] Implement typed hidden references for descriptors, pipeline builders, query plans, products, studies, variants, factors, and fragments. <!-- t:p302 -->
- [ ] Implement immediate nested configurators and `.use(fragment)` without retaining Goja callbacks. <!-- t:p303 -->
- [ ] Implement corpus, unitizer, chunker, representation, embedding, index, retrieval, collapse, fusion, hydration, reranker, generation, metric, and dataset descriptor factories. <!-- t:p304 -->
- [ ] Namespace domain-specific transcript factories under `rag.transcript.*`. <!-- t:p305 -->
- [ ] Implement pipeline/query/product/study fluent builders over the pure Go compiler model. <!-- t:p306 -->
- [ ] Implement pure `validate`, `explain`, `compileProduct`, `compileStudy`, and `preview` terminals. <!-- t:p307 -->
- [ ] Ensure JavaScript authoring performs no file, database, network, provider, index, or lifecycle work. <!-- t:p308 -->
- [ ] Generate precise TypeScript declarations with named configs/descriptors/builders and no semantic `any` maps. <!-- t:p309 -->
- [ ] Add declaration/runtime API parity tests and xgoja provider registration tests. <!-- t:p310 -->
- [ ] Add runtime integration tests using `engine.New()` and `require("rag")`. <!-- t:p311 -->
- [ ] Add golden tests proving JavaScript and pure-Go authoring compile to byte-identical target DTOs. <!-- t:p312 -->
- [ ] Add negative tests proving retired lifecycle/export methods and old descriptor names are absent. <!-- t:p313 -->
- [ ] Add runnable product, study, five-variant, fragment, explain, and preview examples. <!-- t:p314 -->
- [ ] Run module/service tests, xgoja DTS generation/doctor where available, race tests, vet, and lint. <!-- t:p315 -->
- [ ] Update diary/changelog and commit the Goja DSL v2 slice. <!-- t:p316 -->

## Phase 4 — Native RAG operator registry, execution engine, and observation worker

- [ ] Implement the typed versioned operator registry and duplicate-registration rejection. <!-- t:p401 -->
- [ ] Implement transcript source-record and `transcript.units.agents-view-runs/v1` unitizer semantics. <!-- t:p402 -->
- [ ] Implement exact-range recursive chunking with byte/rune invariants and source citations. <!-- t:p403 -->
- [ ] Implement raw, structured-summary, synthetic-question, and compose representation operators with derivation metadata. <!-- t:p404 -->
- [ ] Implement model/prompt manifest resolution, structured-output validation, generation failure accounting, and content-addressed caches. <!-- t:p405 -->
- [ ] Implement batch embedding with order/dimension/normalization checks and usage observations. <!-- t:p406 -->
- [ ] Implement Bleve multi-representation index creation, immutable manifest/artifact output, and representation-kind isolation. <!-- t:p407 -->
- [ ] Implement BM25 and vector retrieval channels with deterministic ordering and traceable filters/candidate windows. <!-- t:p408 -->
- [ ] Implement channel-local collapse with complete grouped-candidate and representative-decision traces. <!-- t:p409 -->
- [ ] Implement weighted RRF, stable tie-breaking, contribution traces, and missing-channel behavior. <!-- t:p410 -->
- [ ] Implement final chunk/unit collapse and deterministic source-evidence hydration. <!-- t:p411 -->
- [ ] Implement explicit reranking with exact model/input/truncation semantics and no identity fallback. <!-- t:p412 -->
- [ ] Implement optional grounded answer generation with citation validation, token usage, and failure policy observations. <!-- t:p413 -->
- [ ] Implement versioned precision/recall/hit-rate/MRR/nDCG, latency, usage, cost, storage, failure, and abstention evaluators. <!-- t:p414 -->
- [ ] Implement topological plan execution, cancellation, partial evidence, runtime output validation, and artifact emission. <!-- t:p415 -->
- [ ] Implement `cmd/rag-worker` over the generic researchctl runner protocol and advertise only `rag-pipeline/v2`. <!-- t:p416 -->
- [ ] Add deterministic fixtures covering Unicode ranges, multiple questions per parent, duplicate collapse keys, ties, missing lineage, and generated failures. <!-- t:p417 -->
- [ ] Add operator unit/property/fuzz tests and full in-process/external-worker integration tests. <!-- t:p418 -->
- [ ] Run operator/engine/worker tests, targeted race tests, vet, lint, and storage/performance measurements. <!-- t:p419 -->
- [ ] Update diary/changelog and commit native operators/engine/worker in coherent sub-slices where needed. <!-- t:p420 -->

## Phase 5 — RAG-owned researchctl adapter, study CLI, and end-to-end laboratory execution

- [ ] Implement `pkg/researchctladapter` importing only public researchctl packages plus canonical RAG packages. <!-- t:p501 -->
- [ ] Wrap one normalized RAG execution in generic `lab.ExecutionIdentity`/`SpecificationRecord` with opaque domain config. <!-- t:p502 -->
- [ ] Resolve TTC/RAG catalog aliases into generic verified artifact refs before laboratory submission. <!-- t:p503 -->
- [ ] Keep digest/size/path custody generic in researchctl and validate RAG manifest lineage inside the RAG worker. <!-- t:p504 -->
- [ ] Implement RAG-side worker/domain capability checks before run allocation and worker-side revalidation. <!-- t:p505 -->
- [ ] Add `rag-eval study validate`, `study explain`, `study compile`, `study run`, and `preview` commands. <!-- t:p506 -->
- [ ] Execute stable study cells and replicates through researchctl without any RAG command/package in researchctl. <!-- t:p507 -->
- [ ] Map generic worker frames to complete RAG observations and required measures. <!-- t:p508 -->
- [ ] Preserve partial traces/artifacts on failure and researchctl-owned attempt/run terminal semantics. <!-- t:p509 -->
- [ ] Add run/export/import/export canonical byte-identity tests for RAG v2. <!-- t:p510 -->
- [ ] Add one-query preview runs in scratch projects without JavaScript lifecycle APIs. <!-- t:p511 -->
- [ ] Add cancellation, timeout, retry, launch failure, secret redaction, artifact traversal, and malformed input tests across the real process boundary. <!-- t:p512 -->
- [ ] Prove researchctl `go list -deps`, source, commands, docs, schemas, and tests contain no rag-evaluation-system dependency or RAG-specific surface. <!-- t:p513 -->
- [ ] Delete researchctl `pkg/rag/spec`, `pkg/rag/experimentjs`, `pkg/rag/labrunner`, RAG commands/help/examples, and their tests. <!-- t:p514 -->
- [ ] Run full tests/race/vet/lint in both repositories and rerun generic non-RAG worker conformance. <!-- t:p515 -->
- [ ] Update diary/changelog and commit the RAG adapter/CLI plus researchctl destructive cleanup in focused cross-repository commits. <!-- t:p516 -->

## Phase 6 — rag-sol2 semantic parity, canonical study, and destructive runtime deletion

- [ ] Freeze only the minimal deterministic rag-sol2 fixtures and expected semantics required for one-time parity. <!-- t:p601 -->
- [ ] Map raw, summary, raw+summary, raw+question, and all variants to pure canonical study authoring. <!-- t:p602 -->
- [ ] Map chunk and unit collapse factors and fixed experiment variables to stable study cells. <!-- t:p603 -->
- [ ] Compare units, chunks/ranges, representations/parents, channel hits, collapse, fusion, hydration, metrics, and costs. <!-- t:p604 -->
- [ ] Classify every discrepancy as blocking or documented intentional semantic correction. <!-- t:p605 -->
- [ ] Prove source evidence/citations and one-vote-per-collapse-key invariants for all variants. <!-- t:p606 -->
- [ ] Run the candidate real-corpus matrix through researchctl and label all results scientifically honestly. <!-- t:p607 -->
- [ ] Move useful fixtures into canonical RAG tests and pure study examples. <!-- t:p608 -->
- [ ] Delete rag-sol2 provider execution, cache lifecycle, generation lifecycle, local index lifecycle, active pointers, duplicated hashing, evaluation runtime, and self-test runtime. <!-- t:p609 -->
- [ ] Add negative searches proving deleted rag-sol2 libraries are not imported or invoked. <!-- t:p610 -->
- [ ] Run canonical parity/acceptance tests after deletion. <!-- t:p611 -->
- [ ] Update diary/changelog and commit canonical studies/fixtures and destructive rag-sol2 cleanup. <!-- t:p612 -->

## Phase 7 — Product runtime target and qualification equivalence

- [ ] Implement a Go product-plan loader with strict schema/config validation. <!-- t:p701 -->
- [ ] Bind prepared immutable indexes, model manifests, prompts, and providers without researchctl lifecycle dependencies. <!-- t:p702 -->
- [ ] Implement request validation, query execution, result/citation response construction, and trace IDs. <!-- t:p703 -->
- [ ] Implement explicit timeout, concurrency, fail, abstain, and declared branch policies without silent fallback. <!-- t:p704 -->
- [ ] Implement product trace policies and artifact-backed sensitive text handling. <!-- t:p705 -->
- [ ] Add a standard-library HTTP reference host outside the core engine. <!-- t:p706 -->
- [ ] Compile the same pipeline under product and study targets and prove retrieval trace semantic equivalence. <!-- t:p707 -->
- [ ] Add product qualification that freezes exact deployment bindings into a research study. <!-- t:p708 -->
- [ ] Add product integration, cancellation, concurrency, citation, provider-failure, and security tests. <!-- t:p709 -->
- [ ] Measure product p50/p95/p99 latency, allocations, memory, trace sizes, and prepared-index startup. <!-- t:p710 -->
- [ ] Prove product binaries need not import `pkg/researchctladapter` or researchctl packages. <!-- t:p711 -->
- [ ] Update diary/changelog and commit the product runtime/reference host slice. <!-- t:p712 -->

## Phase 8 — Final destructive cleanup, hardening, documentation, and delivery

- [ ] Remove retired RAG experiment tables, indexes, triggers, columns, and migrations; establish one clean disposable database baseline. <!-- t:p801 -->
- [ ] Remove retired schemas, golden files, TypeScript declarations, commands, help pages, examples, routes, hooks, registrations, environment flags, and package directories. <!-- t:p802 -->
- [ ] Add repository-wide negative searches/tests for every retired API, schema, protocol, command, route, table, and package. <!-- t:p803 -->
- [ ] Verify no compatibility aliases, converters, dual readers/runners, deprecation paths, or dormant archived runtime code remain. <!-- t:p804 -->
- [ ] Run full `go test ./...` with active workspace and `GOWORK=off` where supported in researchctl and RAG. <!-- t:p805 -->
- [ ] Run targeted/full race tests, `go vet`, pinned linters, schema checks, DTS generation, frontend checks if affected, and security scans. <!-- t:p806 -->
- [ ] Run canonicalization/decoder/graph/manifest fuzz smoke and record execution counts. <!-- t:p807 -->
- [ ] Prove read-only inputs remain byte-identical and export/import reconstruction remains canonical. <!-- t:p808 -->
- [ ] Record final storage, latency, artifact, trace-size, and cost measurements for product and study fixtures. <!-- t:p809 -->
- [ ] Write final API reference, operator authoring guide, product guide, study playbook, destructive cutover guide, and intern onboarding. <!-- t:p810 -->
- [ ] Relate all material source files, update index/glossary/changelog/tasks, and complete the detailed diary with review instructions. <!-- t:p811 -->
- [ ] Run `docmgr doctor` cleanly and validate all ticket frontmatter. <!-- t:p812 -->
- [ ] Dry-run, upload, and confirm the final updated ticket bundle on reMarkable. <!-- t:p813 -->
- [ ] Commit final docs/hardening in each affected repository and report exact commit hashes and unresolved scientific follow-ups. <!-- t:p814 -->

## Completed research and design work

- [x] Inventory researchctl RAG v1 contracts, lifecycle boundaries, runner protocol, manifests, traces, and operator surfaces. <!-- t:bjl8 -->
- [x] Inventory rag-sol2 corpus, representation, generation, indexing, retrieval, evaluation, and playground code paths. <!-- t:3paf -->
- [x] Study the Widget DSL intent/IR/target pattern and related Go-backed JavaScript DSL guidance. <!-- t:6913 -->
- [x] Research composable JavaScript API patterns from established libraries and frameworks. <!-- t:gguf -->
- [x] Research RAG/retrieval experiment APIs in LangChain, LlamaIndex, Vercel AI SDK, and adjacent systems. <!-- t:gzq3 -->
- [x] Separate product-building concerns from experiment authoring and benchmark lifecycle concerns. <!-- t:kdsb -->
- [x] Define v2 design principles, ownership boundaries, and explicit non-goals. <!-- t:awx7 -->
- [x] Define the layered v2 model: authoring grammar, normalized IR, immutable manifests, execution plan, observations, and targets. <!-- t:lbbl -->
- [x] Design corpus, unit, chunk, representation, embedding, index, retriever, fusion, collapse, hydration, reranker, generator, and evaluator primitives. <!-- t:2odo -->
- [x] Design product-oriented query pipelines and experiment-oriented matrices over the same primitives. <!-- t:ym0o -->
- [x] Design typed JavaScript API examples for rag-sol2 raw, summary, raw+summary, raw+question, and all-representation variants. <!-- t:bqg9 -->
- [x] Design deterministic normalization, capability validation, and identity behavior. <!-- t:59xu -->
- [x] Design researchctl integration, worker protocol evolution, artifact custody, and import/export behavior. <!-- t:jjcq -->
- [x] Design trace, metric, cost, latency, storage, and provenance contracts. <!-- t:m2iq -->
- [x] Design provider and secret boundaries for embedding, generation, and reranking. <!-- t:fjry -->
- [x] Design extension points and escape-hatch policy without weakening the IR. <!-- t:7p13 -->
- [x] Compare architecture alternatives and record decision records. <!-- t:qzb4 -->
- [x] Create intern-oriented architecture, data-flow, and sequence diagrams. <!-- t:f7b8 -->
- [x] Create file-level phased implementation plan across researchctl, rag-evaluation-system, and rag-sol2. <!-- t:4k50 -->
- [x] Define unit, golden, property, fuzz, integration, parity, security, performance, and product-playground validation. <!-- t:dq7d -->
- [x] Document semantic extraction from rag-sol2 followed by destructive deletion of its competing runtime, with no compatibility shims. <!-- t:ce15 -->
- [x] Write chronological investigation diary with exact evidence and failures. <!-- t:tg55 -->
- [x] Relate key source files and update ticket index, changelog, and task ledger. <!-- t:a6wv -->
- [x] Run docmgr doctor cleanly. <!-- t:drib -->
- [x] Dry-run, upload, and verify final ticket bundle on reMarkable. <!-- t:cjvk -->
- [x] Clarify repository ownership, operator identifiers, researchctl payload terminology, lambda boundary, greenfield cutover, and scraper workflow reuse. <!-- t:5nsd -->
- [x] Add a comprehensive RAG DSL v2 glossary and update the primary design guide. <!-- t:dwh9 -->
- [x] Apply uncompromising greenfield simplification across the design, glossary, evidence catalogue, implementation plan, tests, and prototype deletion policy. <!-- t:u9jt -->
- [x] Make researchctl fully RAG-independent by moving all RAG adapters, compilation, CLI, and worker semantics into rag-evaluation-system and using only generic researchctl execution/worker SDKs. <!-- t:p3ik -->
