# Changelog

## 2026-07-19

- Initial workspace created


## 2026-07-19

Created evidence-backed stabilization design and investigation diary covering provider identity, race-safe bounded concurrency, cache identity, progress, durable preparation, query resume, and bounded benchmark gates.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/processrunner/runner.go — Existing durable event transport
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go — Primary unsafe concurrency evidence


## 2026-07-19

Validated frontmatter and docmgr doctor; dry-run rendered and uploaded design guide plus diary to reMarkable at /ai/2026/07/19/RESEARCHCTL-019.


## 2026-07-19

Phase 0 contained accidental study input corruption: saved the overwritten product-plan JSON as sanitized ticket evidence, restored inputs.json catalog bindings and generator manifest formatting, and confirmed no RAG worker/study process was active. Phase 1 repaired the representation usage race with bounded worker-pool aggregation; focused and race tests now pass.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/real-provider-v2/inputs.json — Restored catalog input bindings
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go — Bounded worker pool and coordinator-only usage aggregation


## 2026-07-19

Repaired b06d8d6 concurrency in place: representation generation now uses a fixed three-worker pool, produces deterministic ordered output, cancels on first failure, and aggregates provider usage only after workers finish. Added maximum-in-flight and cancellation tests; `go test -race ./pkg/ragoperators -count=1` passes.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/operators_test.go — Concurrency bound and cancellation tests
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go — Fixed worker-pool implementation


## 2026-07-19

Completed profile and cache identity foundations: one default Pinocchio registry chain per ProviderSet; exact profile/manifest model checks; redacted effective-settings fingerprints; provider-level concurrency gates; canonical immutable model/prompt manifest digest validation; generation cache v2 envelope including model, prompt, schema, and effective settings. Live Geppetto profile smokes succeeded for gpt-5-nano-low via OpenAI Responses and Umans Flash.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go — Generation cache v2 identity and envelope
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/manifests.go — Canonical model and prompt digest verification
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/provider_set.go — Shared profile resolution, identity validation, and descriptors


## 2026-07-19

Implemented durable structured progress, prepared corpus persistence, and query checkpoints in RAG commit b9db3f3. Representation events are throttled and redacted; query start/completed/resumed events are durable through researchctl. Prepared bundles persist units/chunks/representations/embeddings and rebuild in-memory Bleve indexes without provider calls; query checkpoints atomically persist/reuse traces, metrics, artifacts, and answers. Focused unit/race tests, full tests, lint, and vet pass.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/checkpoints.go — Atomic query checkpoint store
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/prepared_store.go — Durable prepared corpus store and index rebuild
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go — Structured phase progress events


## 2026-07-19

Captured canonical TTC subset construction and first one-document real-provider run evidence. Run run_01KXYBYXVDS7CH8VACNSWWBW6C completed with grounded answer, reranking, durable progress, and 2517ms query latency; run run_01KXYBZR5Q0AG5H69RWMDFFP1G emitted resumed checkpoint state and completed in 0.12s. Matrix remains incomplete; RESEARCHCTL-016 remains blocked.


## 2026-07-19

Built exact canonical ten-document/ten-query TTC subset using a deterministic catalog-envelope coverage selector. Fresh one-document cold/warm passed in 10.79s/0.10s. The earlier 9-query ten-document cold/warm passed in 233.61s/0.89s; its 12s interrupt produced two query checkpoints and the resumed attempt completed in 80.61s. The exact ten-query primary-GLM cold attempt failed at 59.24s during preparation with RAG_STRUCTURED_OUTPUT_INVALID, a genuine provider output contract failure; no retry or fallback was used. RESEARCHCTL-016 remains blocked.


## 2026-07-19

Added bounded TTC benchmark report with canonical lineage, fresh cold/warm and interruption/resume evidence, primary/GPT/Flash profile comparison, 45-minute nominal and 2.6-hour tail-envelope 148-query projection, and evidence-based REJECT decision for RESEARCHCTL-016.


## 2026-07-19

Uploaded updated RESEARCHCTL-019 stabilization evidence bundle to reMarkable: /ai/2026/07/19/RESEARCHCTL-019/RESEARCHCTL-019 Stabilization Evidence Bundle.pdf. Ticket diary, benchmark report, tasks, and changelog are current; decision remains REJECT / blocked.


## 2026-07-19

Implemented researchctl lab runs follow RUN_ID: an NDJSON reader for newly persisted immutable laboratory events, including durable RAG progress. It supports reconnection/polling and handles event sequences independently per attempt; command test and live follow against a resumed run passed.


## 2026-07-19

Attempted researchctl GOWORK=off go test ./... validation. Core packages, command tests, lab, processrunner, and SQLite packages passed, but repository-wide traversal is blocked by pre-existing RESEARCHCTL-016 user-work scripts importing rag/geppetto modules not declared by researchctl. No user script or dependency was changed. Task 40 remains open.


## 2026-07-19

Exact canonical ten-query Umans Flash cold run also hit the four-minute cap without persisted phase/query events. Fresh RAG full test suite, focused race suite, and vet pass; this reinforces the blocked authorization decision.


## 2026-07-19

Uploaded refreshed evidence bundle v2 after exact Flash timeout and fresh test evidence: /ai/2026/07/19/RESEARCHCTL-019/RESEARCHCTL-019 Stabilization Evidence Bundle v2.pdf.


## 2026-07-19

Tried a versioned stronger answer prompt and conditional answer schema against the compact exact ten-query subset. Primary run run_01KXYDJJ0F3ES75JXCWQ7HA5EG and schema-v2 run run_01KXYDNKS8Z9DP24A0NPV8Y7X4 still failed RAG_ANSWER_CITATIONS_REQUIRED. The experimental prompt/schema/study changes were reverted rather than leaving unvalidated identity changes. This confirms provider structured output did not enforce non-empty citations in this route.


## 2026-07-19

Implemented explicit citationFailurePolicy=abstain in RAG commit 8df455f. It discards an ungrounded provider answer as a safe abstention rather than retrying/falling back; default remains strict error. Fresh exact compact 10-doc/10-query primary GLM cold/warm/interrupted-after-three/resumed runs passed (119.06s, 0.20s, 18.07s timeout after exactly three checkpoints, 65.22s resume). RESEARCHCTL-016 is now authorized narrowly for the primary GLM candidate configuration only; GPT and Flash stay excluded.


## 2026-07-19

Uploaded authorization-updated evidence bundle v3: /ai/2026/07/19/RESEARCHCTL-019/RESEARCHCTL-019 Stabilization Evidence Bundle v3.pdf.


## 2026-07-19

Fresh validation for authorization: RAG full go test, focused race suites, vet, lint, and make gosec passed (zero gosec issues); researchctl command/lab/processrunner/SQLite focused suites passed. Blanket researchctl traversal remains blocked only by preserved RESEARCHCTL-016 exploratory scripts with undeclared cross-repository imports, documented without modification.


## 2026-07-19

All RESEARCHCTL-019 tasks are complete. Uploaded final evidence bundle: /ai/2026/07/19/RESEARCHCTL-019/RESEARCHCTL-019 Final Evidence Bundle.pdf. Primary candidate RESEARCHCTL-016 authorization is narrow and recorded in the benchmark report.


## 2026-07-19

Ticket closed

