# Tasks

This checklist is the authoritative progress ledger for RESEARCHCTL-013. Check a phase exit gate only after every required task in that phase is complete or explicitly moved to a documented follow-up. The integration is a narrow cross-repository cutover: RAG owns retrieval semantics; researchctl owns laboratory execution and evidence.

## Phase 0 — Baseline, ticket, and contract evidence

- [x] Create the RESEARCHCTL-013 ticket workspace with index, task ledger, changelog, design guide, and diary. <!-- t:r001 -->
- [x] Write the intern-oriented architecture, analysis, design, API, flow, testing, and implementation guide. <!-- t:r002 -->
- [x] Define detailed implementation phases, tasks, and exit gates. <!-- t:r003 -->
- [x] Relate the key researchctl and rag-evaluation-system source/evidence files to the design guide. <!-- t:r004 -->
- [x] Record clean/dirty status and exact Git revisions for both repositories. <!-- t:r005 -->
- [x] Record baseline researchctl unit, race, vet, lint, frontend, and acceptance results. <!-- t:r006 -->
- [x] Record baseline rag-evaluation-system Go, Goja/xgoja, frontend, and focused UI results. <!-- t:r007 -->
- [x] Capture the existing workspace-mode Go version failure verbatim. <!-- t:r008 -->
- [x] Align the rag-eval parent `go.work` Go version with all participating modules. <!-- t:r009 -->
- [x] Prove normal workspace-mode focused Go tests pass after alignment. <!-- t:r00a -->
- [x] Freeze the source TTC snapshot, chunk set, BM25, embedding, evaluation dataset, specification, and representative run identifiers in a reference document. <!-- t:r00b -->
- [x] Freeze representative prototype specification, query trace, metrics, and expansion artifact files under ticket fixtures. <!-- t:r00c -->
- [x] Record which reviewed report claims are implemented, observed, proposed, or pending. <!-- t:r00d -->
- [x] Upload the initial design guide, phase ledger, and diary bundle to reMarkable. <!-- t:r00e -->
- [x] Run `docmgr doctor` and resolve ticket metadata/vocabulary issues. <!-- t:r00f -->
- [x] Commit the initial ticket/design package. <!-- t:r00g -->
- [x] **Phase 0 exit gate:** baseline evidence is reproducible, workspace tests run normally, initial docs are validated/uploaded, and both source revisions are recorded. <!-- t:r00h -->

## Phase 1 — Freeze RAG domain contract v1

- [x] Choose and document the public RAG domain DTO package boundary. <!-- t:r101 -->
- [x] Define `rag-retrieval` and `rag-retrieval/v1` constants. <!-- t:r102 -->
- [x] Define pure Go DTOs for dataset selection, representations, channels, fusion, reranking, collapse, metrics, and tags. <!-- t:r103 -->
- [x] Define the JSON Schema for the RAG domain payload. <!-- t:r104 -->
- [x] Define immutable input roles and kinds for corpus snapshot, chunk set, BM25, embeddings, evaluation data, representation sets, and models. <!-- t:r105 -->
- [x] Define manifest schemas and identity-bearing fields for every retained catalog artifact. <!-- t:r106 -->
- [x] Define lineage rules connecting corpus, chunks, retrieval artifacts, representations, and evaluation datasets. <!-- t:r107 -->
- [x] Define requested measure names, value kinds, units, required status, and formula notes. <!-- t:r108 -->
- [x] Define `rag-query-trace/v1`, including channel, fusion, collapse, reranking, relevance, and timing sections. <!-- t:r109 -->
- [x] Define event types and payload shapes for execution and per-query progress. <!-- t:r10a -->
- [x] Define optional output artifact roles, schemas, and media types. <!-- t:r10b -->
- [x] Define stable structural and capability validation issue codes. <!-- t:r10c -->
- [x] Define the initial supported capability matrix and explicit unsupported-feature policy. <!-- t:r10d -->
- [x] Implement pure normalization for set-like versus order-significant fields. <!-- t:r10e -->
- [x] Implement structural validation independent of catalog access. <!-- t:r10f -->
- [x] Implement capability validation for the v1 runner. <!-- t:r10g -->
- [x] Implement conversion from the domain payload and inputs to `lab.SpecificationRecord`. <!-- t:r10h -->
- [x] Add canonical JSON fixtures and expected researchctl specification IDs. <!-- t:r10i -->
- [x] Add Unicode, safe-integer, duplicate-key, enum, order, and unknown-field contract tests. <!-- t:r10j -->
- [x] Add prototype-to-target field and identity mapping documentation. <!-- t:r10k -->
- [x] Add a Phase 1 contract-freeze reference document. <!-- t:r10l -->
- [ ] Commit the contract freeze separately from runtime implementation. <!-- t:r10m -->
- [ ] **Phase 1 exit gate:** a pure deterministic RAG payload validates and produces frozen researchctl identity/trace/measure fixtures without opening a catalog or running retrieval. <!-- t:r10n -->

## Phase 2 — Extract truthful RAG authoring and execution boundaries

- [ ] Add a public pure RAG specification export operation to the Go builder. <!-- t:r201 -->
- [ ] Add the matching pure `exportSpecification()` JavaScript operation and TypeScript declaration. <!-- t:r202 -->
- [ ] Verify pure export performs no SQLite, filesystem, network, run, or artifact mutation. <!-- t:r203 -->
- [ ] Refactor the integration-facing public types so they do not expose `internal/services/experimentrun` types. <!-- t:r204 -->
- [ ] Define public execution request, observer, event, metric, trace, and artifact DTOs. <!-- t:r205 -->
- [ ] Extract an observation-only executor from prototype run persistence. <!-- t:r206 -->
- [ ] Make filters fail capability validation until every channel enforces and traces them. <!-- t:r207 -->
- [ ] Preserve explicit rejection of summary/question representations and parent-chunk collapse. <!-- t:r208 -->
- [ ] Ensure vector execution requires a compatible explicit query embedder. <!-- t:r209 -->
- [ ] Ensure reranking execution requires an explicit compatible reranker. <!-- t:r20a -->
- [ ] Ensure the executor checks cancellation between cards and expensive stages. <!-- t:r20b -->
- [ ] Ensure partial observations survive runner failure without domain-owned terminal persistence. <!-- t:r20c -->
- [ ] Add tests proving the observer receives deterministic per-query and aggregate observations. <!-- t:r20d -->
- [ ] Add tests proving unsupported plans fail before retrieval begins. <!-- t:r20e -->
- [ ] Update Goja/xgoja examples to separate pure export from native execution. <!-- t:r20f -->
- [ ] Document retained prototype façade behavior and planned removal boundary. <!-- t:r20g -->
- [ ] Run full rag-evaluation-system Go and focused frontend validation. <!-- t:r20h -->
- [ ] Commit pure authoring changes separately from observation-only execution changes. <!-- t:r20i -->
- [ ] **Phase 2 exit gate:** rag-evaluation-system exports a pure public v1 specification and executes the supported subset through a public observer without creating or completing prototype runs. <!-- t:r20j -->

## Phase 3 — Implement the researchctl RAG adapter

- [ ] Add the researchctl RAG specification package and decoder. <!-- t:r301 -->
- [ ] Add the RAG `lab.Runner` adapter with supported domain/version declaration. <!-- t:r302 -->
- [ ] Add an input resolver interface that cannot mutate source catalogs. <!-- t:r303 -->
- [ ] Implement TTC read-only manifest resolution and lineage validation. <!-- t:r304 -->
- [ ] Stage or verify corpus, chunk, BM25, embedding, evaluation, and model inputs in project custody. <!-- t:r305 -->
- [ ] Implement the RAG observer-to-`ObservationSink` adapter. <!-- t:r306 -->
- [ ] Translate query events without allocating authoritative core sequences or timestamps. <!-- t:r307 -->
- [ ] Translate one `rag-query-trace/v1` per selected card. <!-- t:r308 -->
- [ ] Translate aggregate metrics with correct value kinds, units, and numeric projections. <!-- t:r309 -->
- [ ] Record canonical specification and optional trace bundles as verified artifacts. <!-- t:r30a -->
- [ ] Complete successful attempts only after required metrics and observations are emitted. <!-- t:r30b -->
- [ ] Return domain errors to core orchestration without attempting run closure. <!-- t:r30c -->
- [ ] Add deterministic fake BM25/vector/embedder/reranker adapter tests. <!-- t:r30d -->
- [ ] Add launch failure, runner error, panic, timeout, cancellation, and missing-summary tests. <!-- t:r30e -->
- [ ] Add artifact traversal, symlink, corruption, digest, and size tests. <!-- t:r30f -->
- [ ] Add CLI/native runner registration without adding RAG cases to core storage. <!-- t:r30g -->
- [ ] Add a pure JavaScript specification loader analogous to codesign. <!-- t:r30h -->
- [ ] Commit specification/adapter, resolver, and CLI changes at coherent intervals. <!-- t:r30i -->
- [ ] **Phase 3 exit gate:** a deterministic RAG fixture executes through researchctl with domain-neutral core records, verified inputs, traces, metrics, artifacts, and terminal lifecycle. <!-- t:r30j -->

## Phase 4 — Native TTC walking skeleton and parity

- [ ] Create a project fixture referencing the frozen TTC inputs. <!-- t:r401 -->
- [ ] Execute a 20-card BM25-only native run. <!-- t:r402 -->
- [ ] Execute a 20-card vector-only native run. <!-- t:r403 -->
- [ ] Execute a 20-card weighted-RRF native run. <!-- t:r404 -->
- [ ] Execute the supported deterministic reranker path or document why real-provider parity is non-deterministic. <!-- t:r405 -->
- [ ] Compare card selection and denominator semantics with prototype evidence. <!-- t:r406 -->
- [ ] Compare channel hit identities and ranks query by query. <!-- t:r407 -->
- [ ] Compare fusion ordering and collapse behavior query by query. <!-- t:r408 -->
- [ ] Compare per-query relevance observations and aggregate metrics. <!-- t:r409 -->
- [ ] Define and justify numerical/model-server parity tolerances. <!-- t:r40a -->
- [ ] Resolve or document every parity discrepancy. <!-- t:r40b -->
- [ ] Prove failed/cancelled native execution leaves no permanently active run or attempt. <!-- t:r40c -->
- [ ] Prove retries create attempts under one scientific run. <!-- t:r40d -->
- [ ] Prove all post-terminal observations are rejected transactionally. <!-- t:r40e -->
- [ ] Prove canonical native export imports into an empty database and re-exports byte-identically. <!-- t:r40f -->
- [ ] Add `lab status`, `runs list`, and `runs show` assertions for RAG evidence. <!-- t:r40g -->
- [ ] Add and run a Phase 4 end-to-end acceptance script. <!-- t:r40h -->
- [ ] Document the native TTC baseline and parity result. <!-- t:r40i -->
- [ ] Commit walking skeleton, parity fixtures, and acceptance evidence. <!-- t:r40j -->
- [ ] **Phase 4 exit gate:** the 20-card TTC baseline executes, validates lineage, survives failure/cancellation, exports/imports, and matches documented prototype behavior through the shared kernel. <!-- t:r40k -->

## Phase 5 — Import expansion evidence and rerun natively

- [ ] Inventory and digest the 148-card candidate manifest, trace JSON, metrics JSON, scripts, and source revision. <!-- t:r501 -->
- [ ] Define the external source namespace and stable external run identifier. <!-- t:r502 -->
- [ ] Implement a one-time transformer to `researchctl-run-export/v1` under the ticket scripts directory. <!-- t:r503 -->
- [ ] Preserve candidate status and standalone-script provenance in the transformed export. <!-- t:r504 -->
- [ ] Validate all trace card IDs against `candidate:ttc-expansion-v0`. <!-- t:r505 -->
- [ ] Validate all observed document/chunk identities against the frozen TTC inputs. <!-- t:r506 -->
- [ ] Dry-run and inspect the offline import plan. <!-- t:r507 -->
- [ ] Import the external expansion evidence transactionally and verify artifacts. <!-- t:r508 -->
- [ ] Prove imported export reconstruction is byte-identical. <!-- t:r509 -->
- [ ] Create the equivalent remodelled native expansion specification. <!-- t:r50a -->
- [ ] Execute the 148-card candidate dataset through the native runner. <!-- t:r50b -->
- [ ] Compare imported external evidence and native evidence per query and in aggregate. <!-- t:r50c -->
- [ ] Document differences in implementation, formula, ranking, latency, and model identity. <!-- t:r50d -->
- [ ] Keep all claims explicitly provisional and separate from holdout/frozen benchmark claims. <!-- t:r50e -->
- [ ] Commit transformer, import fixture, native rerun, and comparison documentation. <!-- t:r50f -->
- [ ] **Phase 5 exit gate:** external expansion evidence is honestly imported and an equivalent native candidate run is queryable with documented parity or discrepancies. <!-- t:r50g -->

## Phase 6 — Operator surface and documentation

- [ ] Add an end-to-end RAG JavaScript specification example. <!-- t:r601 -->
- [ ] Add CLI documentation for native execution, status, list, show, export, import, and verification. <!-- t:r602 -->
- [ ] Add RAG domain payload and trace API reference documentation. <!-- t:r603 -->
- [ ] Add an operator playbook for local embedding and reranking services without persisting secrets. <!-- t:r604 -->
- [ ] Add generic trace/metric inspection examples for RAG runs. <!-- t:r605 -->
- [ ] Ensure imported versus native provenance is visible in output. <!-- t:r606 -->
- [ ] Ensure candidate versus frozen evaluation status is visible in output. <!-- t:r607 -->
- [ ] Correct reviewed report statements about run identity, grade vocabulary, filter execution, expansion provenance, UI paths, and vault status. <!-- t:r608 -->
- [ ] Reconcile RESEARCHCTL-012 Phase 3 tasks with this ticket and avoid duplicate active ledgers. <!-- t:r609 -->
- [ ] Document unsupported features and the process for adding one safely. <!-- t:r60a -->
- [ ] Update README, embedded help, mirrored xgoja docs, and examples. <!-- t:r60b -->
- [ ] Commit operator docs and report corrections separately from code. <!-- t:r60c -->
- [ ] **Phase 6 exit gate:** an unfamiliar operator can author, execute, inspect, export, import, and interpret a supported RAG run using documented commands and APIs. <!-- t:r60d -->

## Phase 7 — Hardening, cleanup, and handoff

- [ ] Run full Go tests in both repositories without `GOWORK=off`. <!-- t:r701 -->
- [ ] Run targeted race tests for core lifecycle and RAG observer/adapter concurrency. <!-- t:r702 -->
- [ ] Run `go vet`, pinned linters, frontend typechecks/tests, and scoped formatting checks. <!-- t:r703 -->
- [ ] Run canonicalization and import fuzz/property tests. <!-- t:r704 -->
- [ ] Run read-only no-mutation and source-catalog no-mutation tests. <!-- t:r705 -->
- [ ] Run path, artifact, network configuration, environment, and secret-redaction security tests. <!-- t:r706 -->
- [ ] Measure trace/database/artifact size for 20-card and 148-card runs. <!-- t:r707 -->
- [ ] Decide whether process isolation is required as a follow-up. <!-- t:r708 -->
- [ ] Remove temporary adapters and dual-write experiments. <!-- t:r709 -->
- [ ] Delete or supersede prototype run/fingerprint/façade paths only after parity and migration review. <!-- t:r70a -->
- [ ] Document retained domain-specific package boundaries and rationale. <!-- t:r70b -->
- [ ] Review all commits and ensure generated files, databases, secrets, and unrelated changes are absent. <!-- t:r70c -->
- [ ] Update the diary with final validation, failures, review instructions, and follow-ups. <!-- t:r70d -->
- [ ] Update ticket index, changelog, relations, and task status. <!-- t:r70e -->
- [ ] Run `docmgr doctor --ticket RESEARCHCTL-013 --stale-after 30` cleanly. <!-- t:r70f -->
- [ ] Upload the final design, diary, contract, parity, and operator bundle to reMarkable. <!-- t:r70g -->
- [ ] Push or hand off all committed changes with exact branch/revision information. <!-- t:r70h -->
- [ ] **Phase 7 exit gate:** the shared kernel is the only supported native RAG execution path, evidence is reproducible and documented, validation passes, and the ticket is continuation-ready. <!-- t:r70i -->
