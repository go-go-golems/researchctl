# Tasks

This checklist is the authoritative phase-level progress view for RESEARCHCTL-012. A phase exit gate remains unchecked until every required task in that phase is complete or explicitly moved to a documented follow-up. Codesign and RAG are prototype evidence sources, not compatibility targets.

## Phase 0 — Contract decisions and prototype characterization

### Completed evidence and review

- [x] Freeze the first observed agent-evaluation run fixture and its 17-check acceptance contract. <!-- t:90bo -->
- [x] Run the improved go-minitrace skill holdout and preserve the Markdown experiment package. <!-- t:q6el -->
- [x] Perform a fresh architecture pressure test against current researchctl, codesign, RAG, workbench, and devctl protocol evidence. <!-- t:5ofh -->
- [x] Revise the design to remove assumed codesign/RAG compatibility constraints and adopt a walking-skeleton rollout. <!-- t:d3ew -->

### Architecture decisions

- [x] Review and accept or revise every proposed decision record in the design guide. <!-- t:7iok -->
- [x] Define the required `ResearchProjectSpec.ID` syntax and project schema-version transition. <!-- t:thce -->
- [x] Freeze the exact identity-bearing fields for `researchctl-execution-spec/v1`. <!-- t:ittz -->
- [x] Select and document canonical JSON number, Unicode, map-key, array-order, and empty-value rules. <!-- t:hvbx -->
- [x] Define pure domain canonicalizer version registration and old-version read behavior. <!-- t:fomj -->
- [x] Define run versus attempt semantics for retries, launch failure, timeout, cancellation, process crash, stale ownership, and successful-attempt selection. <!-- t:mszo -->
- [x] Define scalar, object, array, and future metric value kinds plus unit/comparison rules. <!-- t:8bip -->
- [x] Define file digest, byte-size, directory tree-manifest, artifact-root, symlink, and external-catalog rules. <!-- t:20dc -->
- [x] Define project-local database metadata, SQLite pragmas, read-only behavior, migration versioning, and backup boundary. <!-- t:1isp -->
- [x] Define runner executable, argument, environment, secret-redaction, output-size, and cancellation policy. <!-- t:v18p -->
- [x] Decide how devctl v2 framing will be reused or extracted for laboratory runners. <!-- t:d8wt -->
- [x] Freeze schema fixtures for `researchctl-execution-spec/v1` and `researchctl-run-export/v1`. <!-- t:o4eu -->

### Prototype characterization

- [x] Capture one codesign run with scalar and map-valued metrics as a target-shape test input. <!-- t:pxfk -->
- [x] Document which codesign prototype fields are useful evidence and which will be discarded. <!-- t:cgnr -->
- [x] Capture one RAG run plus artifact-lineage graph as a target-shape test input. <!-- t:c306 -->
- [x] Document which RAG invariants survive remodelling and which schemas/IDs/services will be discarded. <!-- t:wlc6 -->
- [x] Record explicitly that prototype API, fingerprint, command, and artifact-layout compatibility is out of scope. <!-- t:cqpy -->

### Phase exit

- [x] **Phase 0 exit gate:** accepted ADRs and checked-in schema/test fixtures remove ambiguity about identity, attempts, artifacts, metrics, project ownership, import idempotency, and runner security. <!-- t:1h2w -->

## Phase 1 — Codesign-derived offline import walking skeleton

### Project and contract foundation

- [x] Add stable project ID to Go graph types and schema constants. <!-- t:y35d -->
- [x] Add project-ID validation and duplicate/missing-ID diagnostics. <!-- t:g3kz -->
- [x] Update YAML/JSON fixtures, filesystem templates, project builders, and TypeScript declarations for project ID. <!-- t:u834 -->
- [x] Add minimal `pkg/lab` execution identity, specification record, artifact, observation, and run-export value contracts. <!-- t:vt6z -->
- [x] Add versioned schema decoding with unknown-field rejection and actionable paths. <!-- t:9ub9 -->

### Project-local ledger

- [x] Create `internal/labsqlite` with explicit schema metadata and migration registry. <!-- t:woxo -->
- [x] Add specification, run, attempt, event, artifact, structured metric, trace, attempt-summary, run-summary, import, review, and project-link tables. <!-- t:y3ht -->
- [x] Add foreign keys, indexes, uniqueness constraints, and append-only update/delete triggers. <!-- t:ahch -->
- [x] Configure and test foreign keys, busy timeout, journal mode, transaction behavior, and read-only/query-only connections. <!-- t:xauq -->
- [x] Implement `researchctl lab init --project`. <!-- t:tiid -->
- [x] Implement `researchctl lab migrate --project --dry-run` and real migrate. <!-- t:lrsd -->
- [x] Implement read-only `researchctl lab status --project` without creating files or WAL state. <!-- t:uyh0 -->

### Run-export import slice

- [x] Produce a new `researchctl-run-export/v1` fixture from the characterized codesign run. <!-- t:rrq3 -->
- [x] Preserve representative object-valued metrics in canonical `value_json`. <!-- t:22wi -->
- [x] Implement canonical run-export digest calculation. <!-- t:5l6n -->
- [x] Implement workspace-bounded artifact location resolution with symlink checks. <!-- t:5e5r -->
- [x] Implement file digest/size verification and directory tree-manifest verification. <!-- t:yt8f -->
- [x] Implement `researchctl experiment import-run --dry-run` with planned rows, checks, warnings, and conflicts. <!-- t:6d0n -->
- [x] Validate stable project ID and graph experiment ID before linking a run. <!-- t:witg -->
- [x] Implement transactional real import with full rollback on failure. <!-- t:8lz1 -->
- [x] Implement idempotency by `(source namespace, external run ID)` and export digest. <!-- t:r2di -->
- [x] Reject external-run-ID reuse with different canonical bytes. <!-- t:laxc -->
- [x] Implement CLI queries for specification, run, attempts, artifacts, metrics, traces, and summaries. <!-- t:158f -->

### Validation

- [x] Test fresh initialization and migration dry-run. <!-- t:xq28 -->
- [x] Test identical reimport reuse and conflicting reimport rejection. <!-- t:7b4y -->
- [x] Test rollback after an invalid late observation. <!-- t:8r0a -->
- [x] Test missing graph experiment and mismatched project ID. <!-- t:81tr -->
- [x] Test path traversal, symlink escape, missing artifact, size mismatch, and digest mismatch. <!-- t:nnje -->
- [x] Test actual read-only open causes no filesystem or database mutations. <!-- t:dqs1 -->

### Phase exit

- [x] **Phase 1 exit gate:** one self-contained codesign-derived run export imports, links, queries, and reimports idempotently in a project-local ledger. <!-- t:lt0c -->

## Phase 2 — Native execution through runs, attempts, and observations

### Laboratory service

- [x] Implement explicit read-only, read-write, and execute laboratory modes. <!-- t:qq6j -->
- [x] Implement core-assigned specification, run, attempt, and event identities. <!-- t:dvjs -->
- [x] Implement atomic attempt-index and event-sequence allocation. <!-- t:tzom -->
- [x] Implement run creation and attempt creation transactions. <!-- t:kjn1 -->
- [x] Implement internal `ObservationSink` methods for events, artifacts, metrics, traces, and summaries. <!-- t:vukq -->
- [x] Retain producer sequence/timestamp separately from ledger authority. <!-- t:9rj4 -->
- [x] Reject every write after a terminal attempt summary. <!-- t:gasq -->

### Codesign-derived reference execution

- [x] Reshape the codesign prototype behind the new in-process `Runner` interface. <!-- t:dume -->
- [x] Remove prototype assumptions that conflict with execution identity or laboratory-owned run IDs. <!-- t:a59j -->
- [x] Record scalar and object-valued metrics without flattening. <!-- t:x3iq -->
- [x] Write artifacts beneath the configured project artifact root. <!-- t:adyb -->
- [x] Verify artifact digest/size before permitting successful completion. <!-- t:pzs2 -->
- [x] Route `researchctl experiment run` through the laboratory instead of direct `experimentjs.RunFile` execution. <!-- t:lud0 -->

### Failure, retry, and export

- [x] Represent launch failure, runner error, invalid observation, timeout, cancellation, and artifact verification failure as terminal attempts. <!-- t:6tk1 -->
- [x] Implement retry under the same run without mutating previous attempts. <!-- t:tozs -->
- [x] Implement run closure and selected-successful-attempt rules. <!-- t:9q48 -->
- [x] Implement cancellation and timeout for in-process execution. <!-- t:yn6c -->
- [x] Implement canonical run export from ledger records. <!-- t:na8x -->
- [x] Prove export into an empty database reproduces the new run contract. <!-- t:nkqk -->

### Validation

- [x] Test concurrent sequence allocation. <!-- t:1nb5 -->
- [x] Test competing completion attempts. <!-- t:0nxq -->
- [x] Test failed attempt followed by successful retry. <!-- t:ilwo -->
- [x] Test no post-terminal event/artifact/metric/trace writes. <!-- t:9crh -->
- [x] Test export/import round-trip for structured metrics and verified artifacts. <!-- t:12xi -->

### Phase exit

- [x] **Phase 2 exit gate:** a native reference experiment records a failed attempt, retries safely, succeeds with verified evidence, and round-trips through a canonical run export. <!-- t:scte -->

## Phase 3 — Remodel RAG onto the shared kernel

### Workspace and target domain model

- [x] Align the parent `go.work` Go version before cross-workspace tests. <!-- t:3pmi -->
- [x] Decide ownership of corpus snapshots, chunk sets, indexes, embeddings, representation sets, and evaluation datasets. <!-- t:ar6y -->
- [x] Define immutable manifest identity for every retained RAG catalog artifact. <!-- t:htk5 -->
- [x] Define a new RAG domain payload without copying prototype database columns into the core. <!-- t:a6ca -->
- [x] Define RAG requested measures, trace shapes, costs, and artifact outputs. <!-- t:v818 -->

### Adapter and runner

- [x] Implement a pure versioned RAG canonicalizer. <!-- t:sabj -->
- [x] Implement structural RAG validation independent of catalog access. <!-- t:tba3 -->
- [x] Implement read-only artifact catalog resolution and lineage validation. <!-- t:epm1 -->
- [x] Test mismatched corpus/chunk/index/embedding/evaluation lineage. <!-- t:hlo3 -->
- [x] Implement a RAG runner through `ObservationSink`. <!-- t:ghy2 -->
- [x] Record query traces, structured metrics, costs, artifacts, and terminal outcome. <!-- t:le75 -->
- [x] Execute and export one TTC-style baseline. <!-- t:1fnx -->
- [x] Test repeated execution reuses specification identity but creates distinct runs/attempts. <!-- t:5xgs -->

### Prototype cutover

- [x] Move deletion/supersession of the prototype RAG Laboratory façade to RESEARCHCTL-013 Phase 7, after native cutover evidence is frozen. <!-- t:y2bq -->
- [x] Move removal of superseded prototype RAG fingerprint and run-service paths to RESEARCHCTL-013 Phase 7. <!-- t:fvg6 -->
- [x] Document retained RAG package boundaries and why they remain domain-specific. <!-- t:ubjq -->

### Phase exit

- [x] **Phase 3 exit gate:** a remodelled RAG baseline validates lineage, executes, exports, imports, and queries through the shared kernel with no RAG vocabulary in core contracts. <!-- t:akqi -->

## Phase 4 — External runner framing, supervision, and security

### Framing decision and schemas

- [ ] Inspect reusable devctl v2 handshake, request/response, stream, process, and cancellation packages. <!-- t:vzdp -->
- [ ] Record whether implementation directly reuses, extracts, or compatibly mirrors devctl framing. <!-- t:h627 -->
- [ ] Define `lab.run.v1` request schema. <!-- t:cw8f -->
- [ ] Define `lab.observations.v1` lifecycle, artifact, metric, trace, summary, and end frames. <!-- t:ids8 -->
- [ ] Add protocol conformance fixtures and version-negotiation errors. <!-- t:764v -->

### Process controller

- [ ] Implement handshake timeout and capability validation. <!-- t:ljlv -->
- [ ] Implement request correlation and stream ownership. <!-- t:n7vw -->
- [ ] Enforce frame-size bounds and clean NDJSON stdout. <!-- t:z4zw -->
- [ ] Translate producer sequence/timestamp into non-authoritative source metadata. <!-- t:qhpy -->
- [ ] Validate each observation frame before persistence. <!-- t:iog5 -->
- [ ] Implement process-group startup, deadline propagation, cancellation, graceful stop, forced kill, wait, and reap. <!-- t:q282 -->
- [ ] Capture bounded stderr and process metadata as verified artifacts. <!-- t:3mq6 -->
- [ ] Convert crash, timeout, malformed stream, missing summary, and controller recovery into terminal or abandoned attempts. <!-- t:p11r -->

### Security boundary

- [ ] Add project runner configuration with executable and fixed-argument allowlists. <!-- t:agoc -->
- [ ] Restrict working directory and output paths to approved project roots. <!-- t:n7rc -->
- [ ] Restrict forwarded environment keys and redact secret values. <!-- t:qawm -->
- [ ] Capture reproducibility-safe environment identity. <!-- t:e7cd -->
- [ ] Test traversal, symlink escape, oversized frame, stdout contamination, duplicate summary, out-of-order producer sequence, and cancellation races. <!-- t:5ekn -->
- [ ] Publish a tiny external reference runner and reusable conformance suite. <!-- t:tvaz -->

### Phase exit

- [ ] **Phase 4 exit gate:** a standalone runner succeeds and fails under supervision with deterministic ledger outcomes, and malformed or unsafe behavior is rejected. <!-- t:1pqg -->

## Phase 5 — Coding-agent evaluation and append-only review

### Domain contract

- [ ] Define versioned scenario, arm, prompt, intervention, requested-model, fixture, rubric, acceptance, and isolation contracts. <!-- t:nhra -->
- [ ] Model baseline, skill-only, and skill-plus-diary as distinct execution identities. <!-- t:k14y -->
- [ ] Treat diary presence and instructions as an intervention rather than neutral telemetry. <!-- t:aur2 -->
- [ ] Define objective acceptance outputs separately from interpretive evaluator candidates. <!-- t:3vsa -->

### Runner and evidence

- [ ] Implement clean-worktree and bounded-source preparation with checksums. <!-- t:vjbz -->
- [ ] Launch a fresh agent through the external runner. <!-- t:ebq2 -->
- [ ] Represent provider/model resolution and launch failures as attempts. <!-- t:kzgh -->
- [ ] Capture prompt, skill snapshot, native transcript, environment, acceptance output, saved SQL, reports, and stderr as verified artifacts. <!-- t:b3fh -->
- [ ] Run go-minitrace conversion and require saved files for every report-bearing SQL query. <!-- t:h56s -->
- [ ] Store scalar timings/scores and structured failures/categories. <!-- t:6dwt -->
- [ ] Emit candidate issues and recommendations with stable subjects and evidence references. <!-- t:vj60 -->

### Review and experiment

- [ ] Implement append-only accept/revise/reject review records. <!-- t:3up9 -->
- [ ] Implement explicit review supersession and current-reviewed-interpretation queries. <!-- t:jrce -->
- [ ] Import the existing observed fixture where retained artifacts are sufficient. <!-- t:dx14 -->
- [ ] Import the existing holdout documentation as experiment evidence where appropriate. <!-- t:vtbs -->
- [ ] Run baseline, skill-only, and skill-plus-diary on one isolated holdout. <!-- t:6j08 -->
- [ ] Produce a reviewed promotion decision and canonical run exports. <!-- t:2c01 -->
- [ ] Verify idempotent import into a clean project. <!-- t:tvvq -->

### Phase exit

- [ ] **Phase 5 exit gate:** one controlled three-arm evaluation records attempts and artifacts honestly, separates measurement from interpretation, and ends with a traceable reviewed decision. <!-- t:vpa6 -->

## Phase 6 — Pure JavaScript authoring and privileged laboratory capability

### Pure authoring

- [ ] Add pure `research.execution()` builder to `require("researchctl")`. <!-- t:cy0h -->
- [ ] Add pure artifact and measure builders. <!-- t:h6mw -->
- [ ] Integrate typed domain plans for codesign-reference, remodelled RAG, and agent evaluation. <!-- t:eicy -->
- [ ] Separate canonical identity bytes from display name, provenance, and labels in `.build()`. <!-- t:r8m9 -->
- [ ] Make built wrappers immutable. <!-- t:c8eg -->

### Privileged capability

- [ ] Add separate `require("researchctl/lab")` module. <!-- t:3b6o -->
- [ ] Expose open, persist, create-run, start-attempt, export, import, query, and review operations. <!-- t:1e8k -->
- [ ] Keep `projectio.LoadProjectJS` restricted to pure modules. <!-- t:q6gd -->
- [ ] Add a regression test that `require("researchctl/lab")` fails in project loading. <!-- t:ps8x -->
- [ ] Enable privileged module only in explicitly trusted CLI/REPL runtime factories. <!-- t:lpxm -->
- [ ] Enforce project root, open mode, runner allowlist, and environment policy in privileged calls. <!-- t:xu9r -->

### Declarations and validation

- [ ] Generate separate TypeScript declarations for pure and privileged modules. <!-- t:uleh -->
- [ ] Add runtime/DTS export parity tests. <!-- t:feb8 -->
- [ ] Add Go/JS canonical-byte parity tests for every implemented domain. <!-- t:8c8z -->
- [ ] Test typed-wrapper misuse, cross-runtime values, mutation after build, and unauthorized execution. <!-- t:7g0n -->
- [ ] Document CLI-first execution and privileged JS trust requirements. <!-- t:x1vg -->

### Phase exit

- [ ] **Phase 6 exit gate:** pure project/spec loading cannot write or execute, while an explicit trusted runtime performs the same workflow as the CLI with byte-identical identity. <!-- t:64rf -->

## Phase 7 — Reports and workbench read models

### Generic read APIs and views

- [ ] Add paginated read APIs for specifications, runs, attempts, events, artifacts, metrics, traces, summaries, links, candidates, and reviews. <!-- t:5dk2 -->
- [ ] Add graph experiment pages joined to project-local runs. <!-- t:s5ap -->
- [ ] Add canonical specification inspection and diff. <!-- t:a65f -->
- [ ] Add run/attempt timelines exposing retry, launch failure, timeout, cancellation, and abandonment. <!-- t:t45d -->
- [ ] Add artifact digest, size, media, location, and verification views. <!-- t:l8zu -->
- [ ] Render scalar, object, array, and unknown metric values generically. <!-- t:16sm -->
- [ ] Render unknown trace/domain payloads as structured JSON without failure. <!-- t:k680 -->
- [ ] Add comparisons that reject incompatible units or value kinds with an explanation. <!-- t:caq6 -->
- [ ] Add candidate/review queue and superseded-review history. <!-- t:jdm8 -->

### Domain and report integration

- [ ] Add RAG domain panels only after generic trace/metric views work. <!-- t:itvu -->
- [ ] Add codesign-reference domain panels only after generic views work. <!-- t:k7op -->
- [ ] Add agent transcript, diary, acceptance, and issue panels only after generic views work. <!-- t:n0rb -->
- [ ] Update report rendering with selected run evidence and reviewed interpretation. <!-- t:kjx1 -->
- [ ] Prove read-only startup creates no database, migration, WAL, or artifact changes. <!-- t:u7mi -->

### Phase exit

- [ ] **Phase 7 exit gate:** every implemented domain is inspectable through generic read-only views, with domain panels acting only as enhancements. <!-- t:0cqo -->

## Phase 8 — Hard cutover, operations, and release readiness

### Remove prototype paths

- [ ] Remove superseded codesign-only experiment commands and flags. <!-- t:jp23 -->
- [ ] Remove the legacy codesign manifest bridge and obsolete artifact layout. <!-- t:adjr -->
- [ ] Remove superseded RAG specification/run services and façade code. <!-- t:j6xo -->
- [ ] Remove temporary characterization adapters and inactive compatibility shims. <!-- t:03qp -->

### Operations and integrity

- [ ] Implement laboratory backup and restore. <!-- t:9j0s -->
- [ ] Implement canonical export/import and integrity verification commands. <!-- t:znqf -->
- [ ] Define retention and archival state for large artifacts. <!-- t:6kzf -->
- [ ] Implement explicit prune/archive operations that preserve digest and audit state. <!-- t:smja -->
- [ ] Add migration backup, dry-run, rollback/recovery, and unsupported-version playbooks. <!-- t:gqpl -->
- [ ] Add `researchctl lab doctor` checks for schema, triggers, foreign keys, links, artifacts, digests, orphan runs, and stale attempts. <!-- t:83kz -->

### Release validation

- [ ] Add canonicalization property/fuzz tests and import fuzz tests. <!-- t:mdgi -->
- [ ] Add SQLite concurrency and process-protocol conformance suites. <!-- t:cenz -->
- [ ] Add path/environment/privileged-module security tests. <!-- t:0jzo -->
- [ ] Run full unit, integration, end-to-end, race/static-analysis, and clean-worktree smoke suites. <!-- t:muqb -->
- [ ] Update README, embedded help, examples, design guide, diary, changelog, and operational docs. <!-- t:7mt3 -->
- [ ] Complete security review for executables, environment, secrets, artifact paths, workbench writes, and privileged Goja modules. <!-- t:3lnc -->
- [ ] Decide whether federation or tamper-evident hash chaining becomes a separate follow-up ticket. <!-- t:cfei -->

### Phase exit

- [ ] **Phase 8 exit gate:** prototype paths are removed, operations/recovery/security are documented and tested, and the coherent laboratory is the only supported execution path. <!-- t:b103 -->
