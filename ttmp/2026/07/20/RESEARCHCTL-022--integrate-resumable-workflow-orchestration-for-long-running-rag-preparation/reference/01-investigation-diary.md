---
Title: Investigation diary
Ticket: RESEARCHCTL-022
Status: active
Topics:
    - architecture
    - implementation-guide
    - researchctl
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-preparation-smoke/main.go
      Note: |-
        Bounded real-provider durable workflow smoke command
        Small real combined-generation plus embedding smoke mode (37ec4e6)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/preparationworkflow/recovery_test.go
      Note: Restart and failed-sibling recovery regression coverage
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/preparationworkflow/workflow.go
      Note: |-
        Scraper-backed durable batch graph and artifact persistence
        Explicit immutable representation cardinality bounds each durable embedding provider request (f8154e8)
        Opt-in process-local publication resolver and identity-bound finalization (9f4cbd0, f464acc)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/engine_test.go
      Note: Static predecessor and unknown target regression coverage (258f384)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/prepared.go
      Note: |-
        Safe construction from durable validated static values (a97a0a3)
        Canonical provider-free static input materialization for worker workflow planning (258f384)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/prepared_store.go
      Note: Atomic publication and post-write index rebuild validation (5ec7ca5)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/combined_batch.go
      Note: Extracted deterministic validated one-batch combined preparation API
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/embedding_batch.go
      Note: Deterministic validated embedding batch planning and execution (81fa3e4)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/progress.go
      Note: Ordered redacted preparation event emission into existing researchctl runner frames (e4eb4fe)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/ttmp/2026/05/29/RAGEVAL-006--workflow-scraper-integration-for-modular-retryable-intake/design-doc/01-workflow-scraper-intake-integration-design-and-implementation-guide.md
      Note: Prior design whose scraper-backed intake integration is now implemented
    - Path: repo://pkg/labprogress/progress.go
      Note: Typed redacted preparation progress envelope
    - Path: repo://ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/scripts/01-probe-scraper-retry-descendants.go
      Note: Reproduces finalizer remaining canceled after failed dependency is manually repaired
    - Path: repo://ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/scripts/02-probe-scraper-single-process-concurrency.go
      Note: Measures scraper v0.0.4 single-process scheduler max active execution
    - Path: ws://scraper/pkg/engine/store/sqlite/migrations/004_workflow_snapshot_touches.sql
      Note: Keeps snapshot cursor freshness aligned with operation transitions
    - Path: ws://scraper/pkg/engine/store/sqlite/review_regression_test.go
      Note: Review regression coverage for optional blocked dependencies and cursor boundary ties
    - Path: ws://scraper/pkg/engine/store/sqlite/status.go
      Note: Legacy-schema-compatible inspection query
ExternalSources: []
Summary: Chronological evidence for the scraper workflow integration and Goja EventEmitter/live progress architecture studies.
LastUpdated: 2026-07-20T20:35:00Z
WhatFor: Resume or review workflow orchestration, progress-event, dashboard transport, test, and delivery decisions.
WhenToUse: Read before implementing RESEARCHCTL-022 or revisiting its scraper, RAG, researchctl, or Goja event decisions.
---









# Diary

## Goal

This diary records the RESEARCHCTL-022 investigation into scraper-backed resumable RAG preparation and its typed progress event plane. It captures architecture evidence, executable probes, Goja EventEmitter integration, dashboard transport decisions, documentation bookkeeping, and delivery.

## Step 1: Map the Existing Workflow Engine and Design the Preparation Integration

I created RESEARCHCTL-022 and investigated scraper, researchctl, and rag-evaluation-system as one execution stack. The central finding was that rag-evaluation-system already imports scraper v0.0.4 and has a working scraper-backed intake workflow, so the correct design is an extension of an established integration rather than a new workflow-engine adoption.

I then tested two workflow properties that matter specifically to optimistic full-corpus preparation. Scraper correctly allows independent sibling operations to complete after one fails, but a manually repaired dependency does not reopen its canceled finalizer. A second probe showed that one scheduler process remains sequential even when global and queue limits are both three. Those findings became explicit prerequisites in the implementation guide, alongside the code-observed absence of automatic lease heartbeats.

### Prompt Context

**User prompt (verbatim):** "Analyze ~/code/wesen/go-go-golems/scraper which is a workflow orchestration engine, which sounds like a really good fit in this context to avoid reinventing the world. 

Create a new docmgr ticket that studies how to integrate a workflow execution engine now that we are increasingly having to deal with running long batches that can use resumability to avoid recomputing everything.

Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable."

**Assistant interpretation:** Create a new researchctl docmgr ticket, deeply analyze scraper and the current RAG/researchctl execution architecture, propose a concrete resumable workflow integration, write an intern-oriented technical design and implementation guide with diagrams/APIs/pseudocode/file evidence, validate the documentation, and publish it to reMarkable.

**Inferred user intent:** Reuse a proven orchestration engine instead of growing bespoke cache/checkpoint logic as provider-backed batch jobs become longer and more failure-prone.

### What I did

- Created ticket `RESEARCHCTL-022` with a design document, diary, and nine explicit research/delivery tasks.
- Read scraper's architecture, runtime, workflow API, queue-policy documentation, engine model, store interfaces, SQLite migrations, scheduler, workflow facade, retry/cancel services, and tests.
- Read researchctl's attempt lifecycle, observation sink, laboratory schema, runner interface, and event persistence.
- Read RAG's combined preparation operator, prepared-corpus lifecycle, rag-worker integration, and existing scraper-backed intake workflow.
- Verified that `rag-evaluation-system/go.mod` already pins `github.com/go-go-golems/scraper v0.0.4`.
- Read the prior RAGEVAL-006 workflow/scraper design and diary to understand the already-implemented integration rationale.
- Ran scraper's focused engine/workflow tests:

```text
go test ./pkg/workflow ./pkg/engine/... -count=1
```

- Added and ran `scripts/01-probe-scraper-retry-descendants.go` from the RAG module. It proved:

```text
first cycle: processed=2 succeeded=0 failed=0
workflow=failed batch-a=failed batch-b=succeeded finalize=canceled
after manual retry: processed=1 succeeded=0 failed=0
workflow=failed batch-a=succeeded batch-b=succeeded finalize=canceled
```

- Added and ran `scripts/02-probe-scraper-single-process-concurrency.go`. It proved:

```text
processed=3 max_active=1 elapsed_ms=312
```

- Wrote the detailed design and implementation guide with:
  - system ownership boundaries;
  - current-state architecture;
  - scraper API and storage reference;
  - fit/gap analysis;
  - workflow, plan, batch, shard, and finalization contracts;
  - error/retry/cancellation policy;
  - cache versus workflow-state semantics;
  - researchctl event integration;
  - security/provenance requirements;
  - nine decision records;
  - alternatives;
  - seven implementation phases;
  - testing, operational, review, risk, and open-question sections.

### Why

The current generation cache is useful memoization but not a durable scheduler. Adding a custom batch ledger would require recreating leases, retries, queue gates, dependencies, state transitions, inspection, and operator controls. Scraper already provides those capabilities and is already integrated into the RAG repository.

The probes were needed because documentation alone could suggest that `MaxWorkers` provides concurrent execution and that `RetryStep` is enough to recover a workflow. The actual v0.0.4 behavior is more constrained, and a live provider rollout must not rely on assumptions that could duplicate calls or permanently block finalization.

### What worked

- Scraper's package boundaries and embedded workflow API are clear and directly applicable.
- The existing RAG intake workflow demonstrates the recommended Go-native runner pattern in production code.
- Scraper's SQLite transactions preserve useful atomicity for plan emission and operation completion.
- Independent siblings continue after one operation fails, which is the core optimistic-progress requirement.
- The generation cache and prepared-corpus store can remain in place with clear, separate responsibilities.
- Focused scraper tests passed without repository modifications.
- Both ticket probes reproduced deterministically.

### What didn't work

- Manual retry did not recover the finalizer. The exact terminal state was:

```text
workflow=failed batch-a=succeeded batch-b=succeeded finalize=canceled
```

- Configuring `MaxWorkers=3` and queue `MaxInFlight=3` did not create in-process concurrency; measured `max_active=1`.
- `CycleResult.Succeeded`, `Retried`, and `Failed` remained zero in the probe because scraper defines but does not update those counters.
- No automatic lease-heartbeat call exists in the scheduler, despite the store exposing `HeartbeatLease`.
- No implementation work was attempted; this ticket is an architecture/design deliverable.

### What I learned

- The integration question is now “how should static RAG preparation use the existing scraper integration?” rather than “should scraper be introduced?”
- Researchctl and scraper solve different lifecycle problems. Researchctl is an immutable experiment/evidence ledger; scraper is a mutable durable work ledger.
- One scraper workflow should map to one versioned prepared-corpus identity, not one researchctl attempt.
- One operation should map to one exact provider batch, because that is the atomic unit of cache identity, strict output validation, and selective retry.
- Cache success, operation success, and prepared-corpus completion are three distinct facts.
- `combined_prepare.go` currently writes generated output to cache before validating it; workflow extraction must reverse that order to avoid poisoned retries.

### What was tricky to build

The difficult part was drawing the boundary among three systems that all persist state. Putting granular work in researchctl would distort its immutable evidence model. Putting RAG domain logic in scraper would make scraper domain-specific. Building another checkpoint store in RAG would duplicate scraper. The guide resolves this by nesting lifecycles: researchctl owns evidence, scraper owns granular execution, and RAG owns provider/domain semantics.

A second sharp edge was failure recovery. Scraper's current use of `canceled` conflates explicit operator cancellation with dependency-derived blocking. Once a required descendant is canceled, retrying the dependency cannot safely infer which canceled operations should reopen. The recommended fix is a distinct recoverable `blocked` state or an explicit status reason/transition ledger, not a RAG-side SQL workaround.

### What warrants a second pair of eyes

- Review the recommendation to introduce a `blocked` state in scraper rather than implementing transitive retry reactivation against `canceled` rows.
- Review heartbeat semantics, especially stale-token completion rejection and how lease expiry advances across multiple heartbeats.
- Review whether true concurrency belongs in `Scheduler.Run`, `workflow.StartWorkers`, or a separate worker-pool API.
- Review the decision to derive one workflow ID from prepared identity and attach multiple researchctl runs to it.
- Review representation shard size and whether full-corpus finalization should stream.
- Review cache envelope versioning for validation-before-cache behavior.

### What should be done in the future

- Implement Phase 0 regression tests and Phase 1 scraper hardening before any live full-corpus rollout.
- Release and pin a scraper version containing heartbeat, recoverable dependency blocking, real bounded concurrency, observer wiring, and `EnsureRun`.
- Extract pure combined-batch APIs and validate before cache writes.
- Prove fixture-backed restart/retry equivalence before bounded live runs.

### Code review instructions

- Start with the executive summary and Sections 5-8 of the design guide.
- Reproduce the probes from the RAG module:

```bash
cd /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system
go run /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/scripts/01-probe-scraper-retry-descendants.go
go run /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/scripts/02-probe-scraper-single-process-concurrency.go
```

- Validate scraper's baseline:

```bash
cd /home/manuel/code/wesen/go-go-golems/scraper
go test ./pkg/workflow ./pkg/engine/... -count=1
```

### Technical details

- Scraper version analyzed: `v0.0.4`, commit `17f6f6528eaef77d5dcf847e39b4a8cdada9d4a1`.
- Recommended workflow schema: `rag-preparation-workflow-identity/v1`.
- Recommended operation kinds:
  - `rag/preparation-plan/v1`;
  - `rag/combined-preparation-batch/v1`;
  - `rag/prepared-corpus-finalize/v1`.
- Recommended default for malformed structured output: fail the operation, continue siblings, retry only by explicit operator action.
- Recommended final publication: reuse `FilePreparedCorpusStore.Put` after exact shard coverage validation.

## Step 2: Validate and Publish the Architecture Package

I validated the ticket frontmatter and docmgr relationships, ran ticket doctor successfully, previewed the reMarkable bundle, and uploaded the final design plus diary as one PDF. The ticket is now a complete research handoff; implementation remains intentionally deferred to the phases in the design.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Complete the requested documentation delivery and make it available on reMarkable.

**Inferred user intent:** Leave an implementation-ready and portable package that an intern can read away from the source tree.

### What I did

- Ran `docmgr validate frontmatter --suggest-fixes` for the design, diary, and index.
- Ran `docmgr doctor --ticket RESEARCHCTL-022 --stale-after 30`.
- Ran the required reMarkable dry run.
- Uploaded one bundle containing the design guide and investigation diary.
- Updated ticket tasks, changelog, and closure metadata.

### Why

Validation catches malformed metadata and broken ticket structure before delivery. A bundled PDF with a table of contents keeps the long design and its evidence diary together.

### What worked

- All frontmatter validations passed.
- `docmgr doctor` reported all checks passed.
- The dry run resolved both source documents and the intended remote path.
- Upload returned:

```text
OK: uploaded RESEARCHCTL-022 Workflow Orchestration Integration Guide.pdf -> /ai/2026/07/20/RESEARCHCTL-022
```

### What didn't work

- `git diff --check` reported the intentional trailing space inside the verbatim user prompt. The prompt is preserved exactly as required by the diary format; no source-code whitespace issue exists.

### What I learned

- The final package is approximately 9,800 words across the design and diary, which is large enough to serve as an intern implementation guide while still being navigable through stable sections and the PDF table of contents.

### What was tricky to build

The delivery had to preserve the exact prompt text while also applying normal repository whitespace checks. The only reported whitespace is inside that required verbatim quotation, not executable code or ordinary prose.

### What warrants a second pair of eyes

- Review the PDF diagrams and code blocks on the physical reMarkable layout if print readability matters; the upload command completed successfully, but no visual annotation review was part of this task.

### What should be done in the future

- Begin implementation only with Phase 0 regression tests and scraper hardening; do not jump directly to a live full-corpus workflow.

### Code review instructions

- Read the PDF or the design document, then reproduce the two ticket probes before changing scraper.
- Re-run `docmgr doctor --ticket RESEARCHCTL-022 --stale-after 30` after any documentation edits.

### Technical details

- Remote directory: `/ai/2026/07/20/RESEARCHCTL-022`.
- Bundle: `RESEARCHCTL-022 Workflow Orchestration Integration Guide.pdf`.
- ToC depth: 2.

## Step 3: Design Goja EventEmitter Progress and Dashboard Delivery

I reopened the ticket for a second architecture study and traced progress from scraper scheduler callbacks through RAG's existing event callback, rag-worker's stdio frames, and researchctl's committed SQLite records. The key discovery is that both applications already pin a go-go-goja release containing the complete EventEmitter and connected-emitter machinery needed for internal JavaScript processing.

I wrote a second design that keeps JavaScript EventEmitter deliberately process-local, introduces a bounded typed Go event hub, and makes durable researchctl/scraper state the replay authority. The recommended first dashboard transport is SSE rather than WebSocket or Redis: progress is one-way, SSE reconnects naturally, and current SQLite sequences already provide a cursor. Redis Streams remains an optional scale-out adapter after committed events; Redis Pub/Sub alone is explicitly rejected for durable progress.

### Prompt Context

**User prompt (verbatim):** "Research also with go-go-goja how to introduce an EventEmitter that allows researchctl and rag-eval to expose progress events to the outside world / process them internally. Create a second doc inside the ticket for that feature, and if it requires revising your intiial design, update that document as well. For example, it would be nice to have a dashboard track progress (over websocket or maybe over redis or such) as things go, so that long runs are not so opaque."

**Assistant interpretation:** Research the existing go-go-goja event infrastructure, design internal and external progress delivery across researchctl/RAG/scraper, add a second implementation guide, and revise the initial scraper design where observability assumptions were incomplete.

**Inferred user intent:** Make long-running work understandable in real time without sacrificing resumability, evidence integrity, or internal JavaScript extensibility.

### What I did

- Reopened RESEARCHCTL-022 by returning its index status to `active` and added seven tracking tasks.
- Inspected go-go-goja's:
  - Go-native `events`/`node:events` module;
  - connected-emitter manager and `EmitterRef`;
  - Watermill helper and tests;
  - runtime owner scheduling and shutdown;
  - core xgoja provider module selection;
  - EVT-001 implementation research.
- Confirmed both researchctl and rag-evaluation-system pin `go-go-goja v0.10.3`, and confirmed that tag contains the event module, manager, Watermill helper, and guide.
- Ran:

```text
GOWORK=off go test ./modules/events ./pkg/jsevents ./pkg/runtimeowner -count=1
```

- Mapped current sources:
  - scraper `scheduler.Observer` transitions;
  - RAG `Environment.EmitEvent` and `rag.phase.progress/v1`;
  - rag-worker's `researchctl-runner-stdio/v1` event frames;
  - researchctl `ObservationSink.AppendEvent`, transactional attempt sequencing, and `lab runs follow` polling.
- Researched SSE reconnect/event-ID behavior, WebSocket backpressure limits, Redis Pub/Sub delivery semantics, Redis Streams persistence, and Watermill publisher/subscriber patterns.
- Added `design-doc/02-eventemitter-progress-events-and-live-dashboard-architecture.md`.
- Revised the original design's executive architecture, observer API, package layout, researchctl integration, implementation phases, tests, and conclusion.
- Added stable source extracts under `sources/web/`.
- Revalidated current event boundaries with:

```text
GOWORK=off go test ./internal/labsqlite ./pkg/lab/processrunner -count=1
GOWORK=off go test ./pkg/ragoperators ./cmd/rag-worker -count=1
```

- Validated all ticket frontmatter and ran `docmgr doctor` successfully.
- Dry-ran and uploaded the revised two-design bundle plus diary to reMarkable without overwriting the original bundle.

### Why

The original observer sketch jumped directly from scraper callbacks to researchctl events. That omitted subscriber isolation, Goja runtime ownership, commit ordering, reconnect replay, browser transport, and overflow policy. Those details determine whether observability remains harmless or can stall lease heartbeats, duplicate provider work, leak data, or show events that never became evidence.

### What worked

- go-go-goja already supplies the correct owner-safe connected-emitter abstraction; no new EventEmitter is required.
- Focused go-go-goja, researchctl ledger/process-runner, and RAG operator/worker tests passed.
- RAG already emits typed-enough aggregate progress to bootstrap the shared envelope.
- researchctl already commits producer sequence/time and attempt-local sequence/time, which naturally support durable cursors.
- Existing `lab runs follow` proves the desired reconnect principle, although its query path needs optimization.
- Existing RAG `net/http` workflow routes provide a straightforward SSE integration seam.
- Revised bundle upload returned:

```text
OK: uploaded RESEARCHCTL-022 Event Progress Architecture Revision.pdf -> /ai/2026/07/20/RESEARCHCTL-022
```

### What didn't work

- `docmgr ticket reopen --ticket RESEARCHCTL-022` failed because no reopen command exists:

```text
Error: unknown flag: --ticket
```

  I updated the ticket index status explicitly and documented the resumed work through tasks/changelog instead.
- Defuddle could not extract the Redis Streams page because the source page exceeded its 5 MB limit:

```text
Error: Page too large (7MB, max 5MB)
```

  I retained the authoritative URL and used Redis's Pub/Sub documentation and search result summary for the delivery-semantics comparison.

### What I learned

- `EventEmitter` is synchronous and runtime-local; `EmitterRef` solves goroutine ownership but not durability or backpressure.
- The canonical dashboard path is `worker event -> researchctl commit -> replay/live tail`, not direct worker stderr.
- Scheduler callbacks are useful latency hints; persisted scraper workflow state is the source for restart-safe aggregate snapshots.
- SSE is the simplest fit for read-only progress. WebSocket becomes useful only for multiplexing or authenticated control, and classic browser WebSocket requires explicit queue bounds.
- Redis Pub/Sub is at-most-once. If scale-out needs replay, committed events should be tailed/outboxed to Redis Streams.
- A JavaScript progress listener must be observational by default. Retry/cancel requires a separate audited command API.

### What was tricky to build

The central difficulty was avoiding a false “one event bus” abstraction across three processes and two databases. A JavaScript listener in rag-worker can see an event before researchctl commits it, while a dashboard must show only replayable committed evidence. The design resolves this by naming observed versus committed paths explicitly and using separate event coordinates: producer event ID, producer sequence, and researchctl attempt sequence.

Backpressure was the second sharp edge. `EmitterRef.Emit` safely posts onto the runtime owner, but posting every event does not itself bound queue growth. The application needs bounded per-subscriber mailboxes, snapshot coalescing, priority terminal events, and explicit gap/replay behavior before invoking `EmitterRef` or writing to a network client.

### What warrants a second pair of eyes

- Review whether the shared envelope should live in `researchctl/pkg/labprogress` or a future standalone package.
- Review the recommendation that dashboards consume committed researchctl events while standalone scraper workflow views read scraper state.
- Review post-commit notification semantics: notification failure must not make an already committed append appear retryable.
- Review Goja listener timeout/runtime-recycling policy; `RuntimeOwner.MaxWait` is not a JavaScript CPU quota.
- Review whether the first dashboard belongs in researchctl's workbench or rag-eval's existing workflow UI.
- Review SSE authentication before exposing beyond loopback.

### What should be done in the future

- Implement event-contract fixtures and redaction tests before any transport.
- Add bounded hub and serialized rag-worker stdio sink before concurrent scraper execution.
- Add incremental researchctl event queries and SSE before Redis or WebSocket.
- Keep Redis/Watermill scale-out contingent on a demonstrated multi-process deployment need.

### Code review instructions

- Start with Sections 3, 5, 8, 9, and 14 of the second design.
- Compare the updated Section 8.4 and Section 10.5 in the original scraper design.
- Validate go-go-goja evidence with:

```bash
cd /home/manuel/code/wesen/go-go-golems/go-go-goja
GOWORK=off go test ./modules/events ./pkg/jsevents ./pkg/runtimeowner -count=1
```

- Inspect `modules/events/events.go`, `pkg/jsevents/manager.go`, RAG `cmd/rag-worker/main.go`, and researchctl `internal/labsqlite/execution.go` in that order.

### Technical details

- Shared payload proposal: `researchctl-progress-envelope/v1`.
- JavaScript API proposal: `progress.connect(emitter, options)`.
- Initial browser delivery: REST snapshot/history plus SSE live tail.
- Optional scale-out: committed-row tailer/outbox -> Watermill -> Redis Streams.
- Explicitly not chosen initially: global JS bus, direct worker WebSocket, Redis Pub/Sub as ledger, or JavaScript listeners with implicit retry/cancel authority.
- Revised reMarkable bundle: `/ai/2026/07/20/RESEARCHCTL-022/RESEARCHCTL-022 Event Progress Architecture Revision.pdf`.

## Step 4: Implement and Smoke-Test Durable Combined Preparation

I implemented the RAG-side durable combined-preparation path and ran it against the real `umans-flash` provider using one deliberately small source chunk. The run created a scraper workflow, completed one provider-backed combined batch and one dependent finalizer, and persisted the validated batch result as a scraper artifact. No 200-document TTC workload was started.

The implementation keeps the ownership boundary from the design: scraper owns workflow state, leases, dependency blocking, and retry; RAG owns deterministic batch planning, provider resolution, response validation, cache writes, and representation materialization; researchctl owns the versioned redacted event contract and adaptation to its existing laboratory event input. I also opened scraper PR #9, fixed its CI findings, and pinned the verified PR revision in RAG.

### Prompt Context

**User prompt (verbatim):** "perfect, let's implement the rag-eval / researchctl side then. No need to try it out on 200 docs first though, just a small amount, once we are that far.

Also, open a PR on scraper."

**Assistant interpretation:** Implement the durable RAG/researchctl preparation foundation, validate it only with a small real-provider workflow, and publish the completed scraper hardening branch as a pull request.

**Inferred user intent:** Prove the new workflow architecture with durable real work before considering expensive full-corpus processing, while keeping generic scheduler fixes reviewable upstream.

**Commit (code):** `054953f` — "feat(rag): extract validated combined batch execution"; `28e15b3` — "feat(rag): add durable combined preparation workflow"; `dc8b54e` — "feat(rag): add real-provider preparation smoke command"; `e9c3cb4` — "test(rag): cover preparation workflow recovery"; `d524751` — "feat(rag): map preparation progress to lab events"; `882dd85` — "feat(rag): persist validated preparation batch artifacts"; `35bbb27` — "chore(rag): pin verified scraper workflow revision"; `7de40d4` — "feat(lab): add typed preparation progress contract".

### What I did

- Pinned RAG to scraper revision `63c1027`, the verified head of scraper PR #9.
- Extracted `PlanCombinedPreparation` and `ExecuteCombinedPreparationBatch` from the existing in-memory combined operator.
- Changed generation-cache ordering to validate strict cardinality, IDs, summaries, and question counts before cache persistence.
- Added `internal/preparationworkflow`, which creates one scraper operation per deterministic combined provider batch and a dependent finalizer under an immutable `EnsureRun` identity.
- Persisted each validated batch output as `combined-batch-result.json` in scraper's durable artifact table.
- Added fixture coverage proving a failed batch does not stop an independent sibling, restart preserves durable state, explicit retry reopens the blocked finalizer, and successful siblings are not recomputed.
- Added `researchctl/pkg/labprogress` and a RAG adapter that maps a validated, redacted envelope to `lab.EventInput` without source text, prompt text, credentials, or provider headers.
- Added and documented `cmd/rag-preparation-smoke`.
- Ran two one-chunk real-provider smoke workflows. The artifact-bearing evidence database is `/tmp/rag-preparation-real-smoke-artifact.sqlite`; workflow `rag-preparation-smoke-5adac225f54236d9` completed `combined-0000` and `finalize` successfully and persisted a 1925-byte `rag-preparation-batch-result` artifact.
- Re-ran the original smoke identity and observed `created=false`, confirming attach rather than a new provider operation.
- Opened scraper PR `https://github.com/go-go-golems/scraper/pull/9`. CI initially found missing exhaustive cases and a Go 1.26.4 TLS vulnerability; I added the missing observer/queue status handling and raised scraper's toolchain declaration to Go 1.26.5. All PR checks then passed.

### Why

The old combined operator was intentionally fail-fast and in-memory. That was appropriate for a small atomic call but not for a corpus-sized collection of provider batches: a malformed response canceled siblings and left no durable operation-level recovery path. The extracted batch API makes the provider-request boundary the durable workflow boundary while preserving the existing strict response contract.

A real one-chunk run was required to prove that provider profiles, manifests, prompt/schema selection, scraper leasing, durable completion, and artifact persistence work together. It was intentionally not a quality evaluation or an index build, and it did not exercise the 200-document corpus.

### What worked

- The real Flash smoke completed in roughly thirteen seconds of provider work and produced a durable succeeded workflow with two succeeded operations.
- SQLite inspection confirmed the workflow state and artifact:

```text
workflow=rag-preparation-smoke-5adac225f54236d9 created=true total=2 succeeded=2 provider=real
op_id          name                        kind                          bytes
combined-0000  combined-batch-result.json  rag-preparation-batch-result  1925
```

- Reopening the same identity returned `created=false`, so completed durable work was attached rather than resubmitted.
- Focused recovery coverage passed, including restart, failed-sibling isolation, blocked-finalizer reopening, and no recomputation of a successful sibling.
- `GOWORK=off go test ./... -count=1` and `GOWORK=off go vet ./...` passed in RAG after the final scraper pin.
- Researchctl's focused laboratory validation passed:

```text
GOWORK=off go test ./pkg/labprogress ./pkg/lab/... ./internal/labsqlite -count=1
GOWORK=off go vet ./pkg/labprogress ./pkg/lab/... ./internal/labsqlite
```

- Scraper PR #9 is open, clean, and passed test, lint, Go vulnerability, GoSec, CodeQL, dependency review, and secret-scan checks.

### What didn't work

- The first RAG-wide test after pinning scraper exposed an obsolete assertion in `internal/workflow/echo_runner_test.go`: it expected `CycleResult.Succeeded == 0`, whereas the hardened scheduler now correctly reports `Succeeded == 1`. I updated the assertion and reran the full suite.
- The first scraper PR CI run failed exhaustive lint because the new `EventOpLeaseLost` and `OpStatusBlocked` cases were not represented in two observer switches and queue status aggregation. I added explicit handling.
- The first scraper PR vulnerability check failed on Go standard-library advisory `GO-2026-5856` because CI used Go 1.26.4. Updating `go.mod` to 1.26.5 resolved it; the final vulnerability check passed.
- `GOWORK=off go test ./...` in researchctl still tries to compile archived ticket probe programs under `ttmp/` that intentionally import non-module dependencies. It failed with errors such as:

```text
no required module provides package github.com/go-go-golems/scraper/pkg/engine/model
```

  This is pre-existing ticket-script discovery behavior, not a failure of `pkg/labprogress`; the focused active laboratory packages and vet checks passed.

### What I learned

- The hardened scraper scheduler now reports successful cycle counts, so downstream tests must no longer encode the previous zero-counter behavior.
- A real provider call can be isolated to one durable operation while preserving the exact same RAG validation and cache identity logic as larger runs.
- Durable operation results alone are enough for a finalizer to assemble dependency output, but explicit batch artifacts make review and external evidence inspection practical.
- Provider-profile configuration can resolve the existing local Pinocchio profile chain without persisting credentials in workflow inputs.
- A validated `labprogress.Envelope` is sufficient to produce a researchctl-compatible event input; committing it remains the responsibility of the existing observation sink.

### What was tricky to build

The sharpest implementation boundary was preserving strict RAG behavior while splitting an in-memory operator across durable operations. The workflow cannot persist a provider client, prompt text, or credentials. Instead, durable input contains the canonical plan, batch membership, and identity; an in-process resolver recreates the RAG environment from provider profiles. The batch executor invokes the extracted RAG function, which validates the complete response before either cache or artifact writes.

Recovery ordering also needed attention. A failed generation batch should leave only its finalizer branch blocked; it must not cancel the independent batch. After process restart, `RetryStep` must reactivate the repaired path without rerunning already-successful siblings. The fixture test exercises that exact sequence across a closed and reopened SQLite runtime.

### What warrants a second pair of eyes

- Review whether representation batch artifacts should eventually move from SQLite artifact rows to the configured external artifact store for larger corpus output sizes.
- Review the eventual finalizer's prepared-corpus publication and embedding/index stages before enabling a larger corpus; this smoke scope deliberately stops after combined preparation and finalization counts.
- Review how the normal `rag-worker` path should opt into this workflow and serialize `labprogress` events through its existing stdio observer.
- Review model/prompt/schema selection flags for the smoke command before making alternate-model runs an operator-facing public surface.

### What should be done in the future

- Integrate the preparation runtime into the normal `rag-worker` execution path and commit attachment/progress events through researchctl's observation sink.
- Add deterministic embedding-batch operations, prepared-corpus publication, and index finalization before treating this as full TTC preparation.
- Add controlled-root external shard storage before increasing artifact volume.
- Run a bounded multi-batch real-provider interruption/retry smoke only when explicitly requested; keep the full 200-document run paused.

### Code review instructions

- Start in `pkg/ragoperators/combined_batch.go` and `pkg/ragoperators/combined_prepare.go` to review plan/execution extraction and validation-before-cache ordering.
- Review `internal/preparationworkflow/workflow.go` and `recovery_test.go` for durable graph construction, artifact persistence, and restart/retry behavior.
- Review `cmd/rag-preparation-smoke/main.go` and `experiments/real-provider-v2/README.md` for the deliberately bounded real-provider command.
- Review `pkg/labprogress/progress.go` in researchctl and `pkg/researchctladapter/progress.go` in RAG for the redacted event boundary.
- Validate RAG:

```bash
cd /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system
GOWORK=off go test ./... -count=1
GOWORK=off go vet ./...
```

- Inspect the real smoke ledger without exposing its result payload:

```bash
sqlite3 -header -column /tmp/rag-preparation-real-smoke-artifact.sqlite \
  "SELECT workflow_id, status, COUNT(*) FROM ops GROUP BY workflow_id, status;"
```

### Technical details

- Scraper PR: `https://github.com/go-go-golems/scraper/pull/9`, verified revision `63c1027`.
- RAG workflow package: `rag-preparation/v1`.
- Durable operation kinds: `rag-preparation/combined-batch/v1` and `rag-preparation/finalize/v1`.
- Progress schema: `researchctl-progress-envelope/v1`.
- Real smoke provider: `umans-flash`; it processed one source chunk and four synthetic questions under `rag-combined-preparation/v2`.
- Smoke artifact database: `/tmp/rag-preparation-real-smoke-artifact.sqlite`.
- Full 200-document TTC preparation was not invoked.

## Step 5: Address Scraper Pull-Request Review Findings

I reviewed all four inline findings on scraper PR #9, implemented each correction, added focused regression coverage for the two behavior defects, and pushed the resulting revision. The PR is now clean and its complete GitHub Actions suite passes.

I also advanced RAG's scraper pin to the reviewed revision, so its durable preparation workflow uses the reviewed scheduler/store behavior rather than the earlier pre-review commit.

### Prompt Context

**User prompt (verbatim):** "https://github.com/go-go-golems/scraper/pull/9 <- address code review issues"

**Assistant interpretation:** Inspect every actionable pull-request review finding, correct the implementation and tests, push the fixes, and verify the pull request.

**Inferred user intent:** Resolve review-observed correctness gaps before scraper becomes the dependency used by durable RAG preparation.

**Commit (code):** `5f8a94d` — "fix: address workflow snapshot review findings"; `670ba32` — "chore(rag): pin reviewed scraper workflow revision".

### What I did

- Treated `blocked` as terminal for optional dependencies, preventing a dependent operation from remaining pending forever.
- Added migration `004_workflow_snapshot_touches.sql`, which updates the owning workflow cursor whenever durable operation rows are inserted or transition state.
- Changed timestamp-only snapshot pagination to include every workflow tied at the final page microsecond instead of skipping same-time IDs beyond the requested limit.
- Made `Inspect` select legacy RFC3339 lease columns for schema versions before migration 3, preserving read-only status inspection of v2 databases.
- Added regression tests for blocked optional dependencies and timestamp-boundary snapshot ties; updated migration-count and snapshot tests for migration 004.
- Replied to each inline GitHub review thread with the implementation and test evidence.
- Ran full scraper tests, vet, and gosec locally; pushed PR revision `5f8a94d` and confirmed all remote checks pass.
- Pinned RAG to `5f8a94d` and ran focused preparation/workflow/adapter/operator tests.

### Why

Each review finding affected a durable execution invariant: terminal dependency semantics, snapshot freshness, cursor completeness, or backward-compatible inspection. Leaving any one unresolved would make operational monitoring or workflow completion misleading under realistic multi-operation workloads.

### What worked

- `GOWORK=off go test ./... -count=1`, `GOWORK=off go vet ./...`, and `GOWORK=off gosec ./pkg/engine/store/sqlite` passed in scraper.
- All scraper PR #9 checks passed: test, lint, Go vulnerability, GoSec, CodeQL, dependency review, and secret scan.
- RAG's focused tests passed after pinning `5f8a94d`.

### What didn't work

- The first test run after adding migration 004 failed expected migration-count assertions and an incremental-snapshot assertion because operation-insert triggers correctly advanced the workflow timestamp. I updated those expectations to verify the new semantics instead.

### What I learned

- A timestamp-only cursor needs explicit boundary-tie behavior even with a stable ID sort order; ordering alone does not prevent loss across pages.
- Workflow-level snapshot polling must advance on operation transitions, not only workflow-status transitions.
- Read-only inspection needs schema-version-aware queries because it intentionally does not trigger migrations.

### What was tricky to build

The snapshot freshness fix needed to cover every store path that changes operation state, including lease, completion, failure, refresh, retry, and emitted operation paths. A migration-installed SQLite trigger is safer than duplicating workflow-touch calls across each mutation path, because the workflow update occurs in the same transaction as the operation transition.

### What warrants a second pair of eyes

- Review the migration 004 trigger behavior under high-volume emitted operations and its intended workflow timestamp semantics.
- Review whether a future API should expose an explicit composite cursor even though boundary-tie inclusion makes the existing timestamp cursor lossless.

### What should be done in the future

- Merge scraper PR #9 when an authorized maintainer is ready.
- Keep RAG's scraper pin aligned with the merged/released revision when a tagged release is published.

### Code review instructions

- Review `pkg/engine/store/sqlite/migrations/004_workflow_snapshot_touches.sql`, `workflow_store.go`, `op_store.go`, and `status.go`.
- Run:

```bash
cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/scraper
GOWORK=off go test ./... -count=1
GOWORK=off go vet ./...
GOWORK=off gosec ./pkg/engine/store/sqlite
```

### Technical details

- Reviewed scraper revision: `5f8a94d`.
- RAG pin after review: `670ba32` references scraper pseudo-version `v0.0.5-0.20260720202952-5f8a94d29cc1`.
- PR: `https://github.com/go-go-golems/scraper/pull/9`.


## Step 6: Add Bounded Durable Embedding Batches and Real Provider Evidence

I extended the durable preparation graph from generation-only execution to a generation → embedding → finalization graph. The embedding path validates deterministic representation ordering, vector cardinality, dimensions, finite numeric values, and normalization before its result is written as a scraper artifact. A deliberately tiny real workflow completed against Flash generation and local Nomic embeddings; it created one combined artifact and one embedding artifact without running the paused 200-document TTC corpus.

During a follow-up review I found a correctness issue in the first graph shape: one durable embedding operation was derived from one combined operation, but a small `batchSize` could require multiple embedding-provider requests. Rejecting that configuration only at runner time was too late and left the planning contract implicit. The workflow now requires a declared maximum representation cardinality per source chunk and rejects a plan before it is persisted when any combined batch could exceed the single embedding request limit. The executor separately rejects actual provider output exceeding that declared bound. This preserves the operation boundary: one durable embedding step means exactly one bounded embedding-provider request.

### Prompt Context

**User prompt (verbatim):** "next phase in full"

**Assistant interpretation:** Complete the remaining RAG/researchctl integration rather than treating generation-only durable preparation as sufficient, while keeping the full TTC corpus paused.

**Inferred user intent:** Make long-running preparation genuinely resumable and safe across generation, embedding, indexing/publication, worker attachment, and durable research evidence rather than relying on informal local execution.

**Commit (code):** `81fa3e4` — "feat(rag): extract deterministic embedding batches"; `0a3954e` — "feat(rag): run embedding batches after preparation"; `d1254f4` — "chore(rag): add preparation workflow logger"; `d5033c4` — "feat(rag): support embedding smoke workflow"; `bc6a52b` — "fix(rag): resolve embedder for preparation smoke"; `37ec4e6` — "fix(rag): include embedding mode in smoke identity"; `f8154e8` — "fix(rag): bound durable embedding batch cardinality"

### What I did

- Added `pkg/ragoperators/embedding_batch.go` and tests for deterministic representation-ID ordering, input rejection, bounded batch planning, strict vector validation, and optional L2 normalization.
- Added `RawRepresentations` materialization so each embedding request receives both stable raw representations and validated derived representations.
- Extended `internal/preparationworkflow/workflow.go` with `rag-preparation/embedding-batch/v1`, the `rag:embedding` queue, durable `embedding-batch-result.json` artifacts, and embedding-aware finalization counts.
- Added recovery coverage proving embedding steps depend on their matching combined-generation step.
- Added the opt-in `--with-embedding` mode to `cmd/rag-preparation-smoke`; corrected the resolver to inject `providers.Embedder`; and added the embedding-mode bit to its immutable workflow identity digest.
- Ran the real smoke in `/tmp/rag-preparation-real-embedding-smoke-4.sqlite`. It reached `succeeded=3` and persisted `combined-batch-result.json` (1901 bytes) and `embedding-batch-result.json` (101286 bytes).
- Replaced the implicit one-request assumption with `EmbeddingSpec.MaxRepresentationsPerChunk`; build-time validation now checks `len(combinedBatch.Chunks) * maxRepresentationsPerChunk <= embedding.batchSize`, and execution checks that actual output stays within the declared cardinality.
- Ran focused checks after the boundary correction:

```text
GOWORK=off go test ./internal/preparationworkflow ./pkg/ragoperators -count=1
```

- Committed the correction through the repository hook, which passed the RAG lint, glazed vet, and configured package test suites.

### Why

Provider batching is part of execution identity and failure isolation, not a performance-only knob. A durable operation that silently issues two provider requests breaks the retry model: one retry can duplicate work that the scraper ledger believes is a single attempt. The declared cardinality bound makes the batching assumption visible in durable input and establishes a hard precondition before any provider call.

### What worked

- The real small workflow completed with a Flash generation batch, one Nomic embedding batch, and the finalizer:

```text
workflow=rag-preparation-smoke-b1f9a61d494b4217 created=true total=3 succeeded=3 provider=real
```

- Artifact evidence was durable in SQLite and no credentials, provider headers, prompts, or source text were added to operation inputs or artifact metadata.
- `GOWORK=off go test ./internal/preparationworkflow ./pkg/ragoperators -count=1` passed after the explicit cardinality declaration was added.
- The pre-commit hook for `f8154e8` passed RAG lint, glazed vet, and the configured package suite.

### What didn't work

The first real embedding smoke used the `mac-ollama-embedding` profile and failed because port 11435 was unavailable:

```text
RAG_EMBED_FAILED: RAG_GEPPETTO_EMBED: failed to send request: Post "http://127.0.0.1:11435/api/embeddings": dial tcp 127.0.0.1:11435: connect: connection refused
```

The standard `ollama-nomic-embedding` profile then failed strict profile/manifest matching because its engine was `nomic-embed-text` while the immutable manifest requires `nomic-embed-text:latest`:

```text
rag-preparation-smoke: RAG_PROVIDER_PROFILE_MODEL_MISMATCH
```

A temporary local-only profile with the exact model identity at 127.0.0.1:11434 solved this without changing durable configuration or committing secrets. A later attempt to restore the Mac tunnel with `ssh ... mac` failed because the local SSH configuration resolves `mac` literally and DNS had no such host:

```text
ssh: Could not resolve hostname mac: Name or service not known
```

The direct local Ollama endpoint remains usable, so the tunnel is not required for the bounded local Nomic smoke. The SSH hostname/connection decision remains to be supplied before relying on the Mac endpoint.

### What I learned

- Scraper's static graph requires batch cardinality to be known before operations are created; a provider result cannot safely cause the durable topology to expand after the fact.
- Strict provider-profile versus immutable-manifest matching correctly prevented silently substituting `nomic-embed-text` for `nomic-embed-text:latest`.
- The local Ollama service exposes both versions, but the durable manifest identity must remain exact.

### What was tricky to build

The combined-generation output has variable derived representation cardinality. The symptom was an executor-time `RAG_PREPARATION_EMBED_BATCH_CONFIG` error whenever the configured embedding batch was smaller than the actual raw-plus-derived output. Simply raising the smoke batch size would have hidden the defect. The solution was to make the upper bound an explicit immutable `EmbeddingSpec` field, validate it during graph construction, and enforce it again against actual provider output. The recovery fixture contains one raw representation, one summary, and one generated question per chunk, so its correct declared maximum is three rather than two.

### What warrants a second pair of eyes

- Confirm that each configured combined-generation schema has a documented, trustworthy `MaxRepresentationsPerChunk`; an underestimated value intentionally fails safely, while an overestimated value can reduce generation batching throughput.
- Review whether future arbitrarily shaped generation schemas need a dynamic child-workflow design instead of the static one-request-per-combined-batch contract.
- Verify the intended SSH hostname or bastion details before restoring dependence on the Mac Ollama tunnel.

### What should be done in the future

- Implement durable prepared-corpus publication and index finalization using the existing `ragengine.PreparedCorpusStore` contract.
- Wire opt-in normal `rag-worker` attachment and researchctl committed observation events, then run a small end-to-end smoke with lab-event evidence.
- If the Mac tunnel is required operationally, obtain the correct reachable host alias or hostname and document it in the non-secret provider deployment configuration.

### Code review instructions

- Start in `internal/preparationworkflow/workflow.go`, especially `EmbeddingSpec`, the embedding executor, and `build`.
- Review `pkg/ragoperators/embedding_batch.go` for vector validation and deterministic ordering.
- Run:

```text
cd /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system
GOWORK=off go test ./internal/preparationworkflow ./pkg/ragoperators -count=1
GOWORK=off go vet ./internal/preparationworkflow ./pkg/ragoperators
```

- Inspect `/tmp/rag-preparation-real-embedding-smoke-4.sqlite` with SQLite if the retained local smoke evidence is still present.

### Technical details

- Durable package: `rag-preparation/v1`
- Embedding operation kind: `rag-preparation/embedding-batch/v1`
- Embedding artifact kind: `rag-preparation-embedding-batch-result`
- Queue: `rag:embedding`
- Bound condition: `combinedChunkCount × maxRepresentationsPerChunk ≤ embeddingNode.config.batchSize`
- Real smoke evidence database: `/tmp/rag-preparation-real-embedding-smoke-4.sqlite`

## Step 7: Add Atomic Prepared-Corpus Publication and Index-Rebuild Verification

I added the RAG-engine publication primitive required by the workflow finalizer. `PublishPreparedCorpus` accepts only validated static values plus a complete prepared-corpus identity, constructs a prepared corpus, publishes through the existing atomic `PreparedCorpusStore.Put` path, and immediately reopens the bundle. Reopening rebuilds required in-memory indexes, so publication is not treated as successful merely because a JSON bundle was written.

This is intentionally an engine-layer primitive rather than a new scraper store or a provider callback. It preserves the existing content-addressed bundle, temporary-file sync, and atomic rename semantics while keeping provider clients process-local in `ragengine.Options`. The remaining workflow wiring must supply exact static-output keys and validated values to this primitive; it must not re-run providers in the finalizer.

### Prompt Context

**User prompt (verbatim):** "don't forget to write a detailed diary as you work !"

**Assistant interpretation:** Record implementation decisions, validation, and failures as they happen rather than leaving the ticket diary stale.

**Inferred user intent:** Make the implementation reviewable and resumable with fresh, concrete evidence.

**Commit (code):** `a97a0a3` — "feat(rag): construct prepared corpus from durable values"; `5ec7ca5` — "feat(rag): atomically publish durable prepared corpora"

### What I did

- Added `ragengine.NewPreparedFromStaticValues`, which rejects non-canonical pipelines, nil values, and empty selected static values.
- Added `ragengine.PreparedCorpusPublication` and `ragengine.PublishPreparedCorpus`.
- Validated publication identity against the canonical pipeline digest and required corpus digest before writing.
- Published through `PreparedCorpusStore.Put`, reopened through `PreparedCorpusStore.Open`, and closed the rebuilt index before returning success.
- Extended `pkg/ragengine/checkpoints_test.go` with a publish → reopen regression test that exercises static-value reconstruction and index rebuilding.
- Ran `GOWORK=off go test ./pkg/ragengine -count=1`; it passed.
- Committed through the repository hook; configured lint, glazed vet, and package tests all passed.

### Why

The prepared store is the established atomic publication boundary. Creating a parallel workflow-specific output ledger would duplicate integrity and recovery behavior. A successful finalizer must mean both that the complete durable representation/embedding values are persisted and that the query-time index can be rebuilt from them.

### What worked

- The new round-trip test passed.
- The commit hook passed all configured RAG validation:

```text
GOWORK=off go test ./pkg/... ./internal/chunking ./internal/db ./internal/ingest ./internal/services/... ./internal/web -count=1
```

### What didn't work

N/A in this step.

### What I learned

`FilePreparedCorpusStore` intentionally does not serialize live `MultiIndex` objects. It serializes durable units, chunks, representations, and embeddings, then rebuilds indexes during `Open`. Therefore index verification belongs directly after publication, not in a separate persisted index artifact.

### What was tricky to build

The store accepts a private `Prepared` value, while the workflow will have durable static outputs rather than the result of `Engine.Prepare`. Exposing construction was necessary, but it had to preserve canonical pipeline validation and static-node filtering. `NewPreparedFromStaticValues` provides that narrow boundary instead of exposing mutable internals or bypassing `selectPrepared`.

### What warrants a second pair of eyes

- Check that finalizer wiring maps every required static pipeline output key exactly once and verifies exact shard coverage before calling `PublishPreparedCorpus`.
- Check memory behavior for full-corpus publication: the current primitive takes an in-memory values map; the full TTC run remains paused and should not be used to validate memory capacity.

### What should be done in the future

- Wire `PublishPreparedCorpus` into the scraper finalizer with a process-local publication resolver and exact durable output mapping.
- Add finalizer recovery/failure-isolation tests and a small real publication smoke before attaching it to normal `rag-worker` execution.

### Code review instructions

- Start with `pkg/ragengine/prepared_store.go: PreparedCorpusPublication` and `PublishPreparedCorpus`.
- Review `pkg/ragengine/prepared.go: NewPreparedFromStaticValues` for canonical/static-value invariants.
- Run:

```text
cd /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system
GOWORK=off go test ./pkg/ragengine -count=1
```

### Technical details

`PublishPreparedCorpus` validates the identity pipeline digest, calls `FilePreparedCorpusStore.Put` through the interface, then calls `Open`. `Open` reconstructs `index.bleve-multi` nodes from serialized representations/embeddings and process-local operator configuration; no provider call is made by the publication primitive.

## Step 8: Wire Finalization to Process-Local Atomic Publication

I wired the scraper finalizer to the prepared-corpus publication primitive without placing provider configuration, corpus content, or storage credentials into durable operation input. The optional publication specification contains only the immutable prepared identity and static-output keys. A process-local `PublicationResolver` supplies the store, engine, pipeline, corpus, and options at execution time. The finalizer deterministically merges dependency values, rejects duplicate representation IDs, publishes atomically, reopens to rebuild the index, and persists a compact publication artifact containing only the prepared digest and identity.

I also corrected a trust-boundary issue before accepting the wiring: a caller could otherwise provide a publication identity unrelated to the workflow's immutable identity. Build now computes the prepared-identity digest and requires it to match `Input.Identity.PreparedDigest`; a regression test confirms mismatches are rejected before a workflow is created.

### Prompt Context

**User prompt (verbatim):** (same as Step 6)

**Assistant interpretation:** Continue the full durable RAG/researchctl implementation while retaining exact identity and durable-publication semantics.

**Inferred user intent:** Ensure finalization publishes exactly the prepared corpus that the workflow identity represents, without smuggling mutable execution dependencies into scraper state.

**Commit (code):** `9f4cbd0` — "feat(rag): publish prepared corpus from workflow finalizer"; `f464acc` — "fix(rag): bind publication to workflow identity"

### What I did

- Added `PublicationSpec`, `PublicationTarget`, and `PublicationResolver` to `internal/preparationworkflow/workflow.go`.
- Added `RegisterWithPublication`; the existing `Register` remains generation/embedding-only when publication is not opt-in.
- Extended finalizer input with the workflow identity and optional publication spec.
- Merged/sorted final dependency representations, rejected duplicates, and passed only validated values to `ragengine.PublishPreparedCorpus`.
- Persisted `prepared-corpus-publication.json` with schema `rag-prepared-corpus-publication/v1` and artifact kind `rag-prepared-corpus-publication`.
- Added `TestEnsureRunRejectsPublicationIdentityMismatch`.
- Ran focused preparation-workflow tests and committed through the full RAG hook; lint, glazed vet, and configured package tests passed.

### Why

A final prepared corpus is an immutable claim. Its publication identity must be bound to the same immutable workflow identity that controls create-or-attach semantics. Provider/store configuration is operational state and must remain process-local; persisting it in scraper operations would violate credential and replay constraints.

### What worked

- `GOWORK=off go test ./internal/preparationworkflow -count=1` passed.
- The `f464acc` pre-commit hook passed the configured lint, vet, and package test suites.

### What didn't work

N/A in this step.

### What I learned

The finalizer can verify the rebuilt index without provider calls because `PreparedCorpusStore.Open` reconstructs only static `index.bleve-multi` nodes from durable representations and embeddings. This makes index finalization a local integrity check rather than another remote execution phase.

### What was tricky to build

The workflow's public `Identity` and `PreparedCorpusIdentity` differ structurally. Passing the latter unverified would make the finalizer publish a bundle under an identity that did not match the scraper workflow. The solution was to derive the canonical digest of the full prepared identity at graph construction and require equality with the workflow prepared digest before any steps are stored.

### What warrants a second pair of eyes

- Confirm production callers use `RegisterWithPublication` only with exact static output keys from their canonical pipeline.
- Add a full successful finalizer-publication integration test using a representative pipeline with generation-derived representations and embeddings; the current test covers the mismatch guard while the engine-level test covers store/index publication.

### What should be done in the future

- Add the production publication resolver to the opt-in normal `rag-worker` orchestration path.
- Emit redacted post-commit attachment/progress facts to researchctl and prove them with a small real end-to-end smoke.

### Code review instructions

- Start in `internal/preparationworkflow/workflow.go`: `RegisterWithPublication`, finalizer execution, and the build-time publication identity guard.
- Run:

```text
cd /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system
GOWORK=off go test ./internal/preparationworkflow -count=1
```

### Technical details

The durable publication specification contains only `PreparedCorpusIdentity`, `RepresentationOutputKey`, and optional `EmbeddingOutputKey`. `PublicationTarget` is resolved only in-process and supplies the store, engine, pipeline, corpus, and options. Publication output artifact payload excludes provider configuration, source text, and credentials.

## Step 9: Add Ordered Redacted Progress Event Emission

I added the missing ordered-emission bridge between typed, redacted preparation facts and researchctl's existing runner event protocol. `PreparationProgressEmitter` owns a mutex-protected producer sequence and turns valid `labprogress.Envelope` values into `lab.EventInput` values using the existing adapter. Its sink is intentionally an injected callback: in the normal worker it will encode an stdio event frame, and researchctl's existing process runner will commit that frame through `ObservationSink.AppendEvent` into `lab_events`.

This does not create another event ledger or a Redis dependency. The emitter is a small in-process sequencer; durable truth remains researchctl's committed events and scraper workflow state. The next worker-attachment implementation must instantiate this emitter only in the opt-in workflow path and pass it post-commit workflow snapshots, not provider text or internal request payloads.

### Prompt Context

**User prompt (verbatim):** (same as Step 6)

**Assistant interpretation:** Complete the durable researchctl integration using the established observation sink, rather than introducing an unrelated progress store.

**Inferred user intent:** Let dashboards replay committed, redacted preparation facts while preserving scraper and researchctl as their separate durable systems of record.

**Commit (code):** `e4eb4fe` — "feat(rag): sequence committed preparation progress events"

### What I did

- Added `PreparationProgressEmitter` to `pkg/researchctladapter/progress.go`.
- Added constructor validation, mutex-protected monotonic producer sequencing, and an injected `lab.EventInput` sink.
- Preserved `PreparationProgressEvent` as the validation/redaction conversion function.
- Added a regression test proving the first two emitted facts receive producer sequences one and two.
- Initially wrote an invalid test envelope with `Succeeded: 1, Total: 2`; `labprogress.Envelope.Validate` rejected it because state counts must total two. Corrected the fixture by setting `Pending: 1`, then changed it to zero when `Succeeded` advanced to two.
- Ran focused adapter tests and committed through the full configured RAG hook.

### Why

Producer sequence must be monotonic for attempt-event ordering and SSE replay. Leaving sequencing to ad hoc worker code risks duplicate or unordered facts when workflow scheduler callbacks are concurrent. The adapter already defines the redacted event schema, so the sequencer belongs beside it.

### What worked

```text
GOWORK=off go test ./pkg/researchctladapter -count=1
```

passed after correcting the count invariant. The pre-commit hook passed configured lint, glazed vet, and package tests.

### What didn't work

The first test failed exactly as intended by the typed contract:

```text
progress total 2 does not equal state count 1
```

The failure confirmed the emitter cannot commit malformed progress states.

### What I learned

`labprogress` validates that `pending + running + succeeded + failed + blocked + canceled == total`. This is a useful invariant for snapshots and avoids publishing internally inconsistent dashboard totals.

### What was tricky to build

The event needs to be process-local until the worker's stdio writer accepts it, yet its producer sequence must remain deterministic even if callbacks race. The emitter locks only the increment/conversion/sink call; it does not own workflow execution, persistence, provider calls, or dashboard fan-out.

### What warrants a second pair of eyes

- Confirm worker attachment emits only post-commit snapshots/facts and handles an encoder write failure by failing the runner rather than silently losing evidence.
- Confirm progress emission volume remains bounded for large workflows; the full TTC corpus is still paused and must not be used as a load test.

### What should be done in the future

- Instantiate this emitter in the opt-in `rag-worker` scraper attachment path.
- Run a small real provider workflow through researchctl's process runner and inspect committed `lab_events` ordering and payload redaction.

### Code review instructions

- Start with `pkg/researchctladapter/progress.go` and the monotonic-sequence test in `pkg/researchctladapter/progress_test.go`.
- Run:

```text
cd /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system
GOWORK=off go test ./pkg/researchctladapter -count=1
```

### Technical details

The output event type remains `rag.preparation.progress/v1`; payload schema remains `researchctl-progress-envelope/v1`. `PreparationProgressEmitter` emits `lab.EventInput`, so existing `processrunner.Frame.Event` decoding and `ObservationSink.AppendEvent` perform the durable `lab_events` write.

## Step 10: Materialize Provider-Free Static Inputs for Worker Attachment

I added the missing engine boundary for durable worker orchestration: `Engine.StaticInputs` executes canonical static predecessors of a named target node but never executes the target itself. An opt-in worker can now locate a combined-preparation node, materialize its deterministic upstream chunks, and hand those chunks to the scraper workflow without first invoking the provider-backed target through `Engine.Prepare`.

The implementation refactors static execution into shared helpers used by both `Prepare` and `StaticInputs`, preserving canonical pipeline validation, operator-output validation, cancellation, and index cleanup. The new test locates the raw-representation target in a compiled canonical pipeline, proves that its static chunk inputs materialize, and proves an unknown target is rejected.

### Prompt Context

**User prompt (verbatim):** (same as Step 6)

**Assistant interpretation:** Continue the normal-worker workflow attachment without using provider calls as an accidental planning mechanism.

**Inferred user intent:** Make immutable workflow planning reproducible from canonical pipeline inputs and avoid duplicate provider execution before scraper obtains ownership.

**Commit (code):** `258f384` — "feat(rag): materialize static preparation inputs"

### What I did

- Refactored canonical static-node execution in `pkg/ragengine/prepared.go` into `executeStatic`, `staticNodeInputs`, `storeStaticOutputs`, and canonical validation helpers.
- Added `Engine.StaticInputs(ctx, pipeline, corpus, options, targetNodeID)`.
- Preserved `Prepare` behavior while ensuring live indexes are closed on error.
- Added `TestStaticInputsMaterializesCanonicalChunkPredecessors` in `pkg/ragengine/engine_test.go`.
- Ran focused engine tests, then committed through the full RAG pre-commit hook.

### Why

The normal worker cannot safely call `Engine.Prepare` merely to discover chunks for a durable combined-preparation plan: `Prepare` may execute the combined node and issue provider calls outside scraper leases, retries, and artifacts. The planner needs only the target's already-computed static inputs.

### What worked

- `GOWORK=off go test ./pkg/ragengine -count=1` passed.
- The full configured lint, glazed vet, and package suite passed in the pre-commit hook.

### What didn't work

N/A in this step.

### What I learned

A prepared corpus is a selected snapshot of static values, while worker planning needs a narrower intermediate boundary: input bindings for a single static node. Making that boundary explicit avoids exposing mutable engine internals or calling remote providers during planning.

### What was tricky to build

The original `Prepare` implementation combined canonical validation, predecessor execution, output checking, and final selection in one method. Adding another implementation would risk drift. The refactor shares those invariants and explicitly closes any temporary live indexes when `StaticInputs` returns or fails.

### What warrants a second pair of eyes

- Verify that worker attachment limits `StaticInputs` targets to the intended combined-preparation node and rejects pipelines where provider-backed nodes precede it.
- Review whether static inputs containing live indexes should ever be supported; current attachment target is chunk-oriented and the method closes temporary indexes deliberately.

### What should be done in the future

- Add the opt-in `rag-worker` preparation configuration, locate/validate the combined node, and call `StaticInputs` to produce the deterministic plan.
- Integrate post-commit scraper snapshots with the ordered progress emitter and researchctl stdio events.

### Code review instructions

- Start at `pkg/ragengine/prepared.go: StaticInputs` and `executeStatic`.
- Review the target-node test in `pkg/ragengine/engine_test.go`.
- Run:

```text
cd /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system
GOWORK=off go test ./pkg/ragengine -count=1
```

### Technical details

`StaticInputs` validates a canonical `PipelineIR`, seeds `corpus/out`, executes only static predecessors in order, assembles the target's bound input map, and does not call the target operator. It returns `RAG_STATIC_INPUT_TARGET` for an absent/empty target and retains the existing `RAG_RUNTIME_INPUT` and operator-output validation errors.

## Step 11: Stop Unsafe Generic Worker Attachment at the Pipeline-Output Boundary

I traced the normal worker's canonical pipeline shape against the durable preparation workflow before adding an opt-in flag. This uncovered a structural mismatch: the durable embedding operation currently creates one merged `raw + combined-derived` representation set, while a canonical pipeline can contain distinct raw, combined, merge, embedding, and index node outputs. A generic worker cannot safely assign the merged workflow value to one pipeline output key and claim that `PreparedCorpusStore.Open` can reconstruct the remaining static graph.

I deliberately did not add a flag that would attach a workflow and then publish an invalid or incomplete prepared corpus. The next change requires an explicit canonical pipeline-to-workflow output mapping/finalization contract: it must say which durable shard output satisfies each pipeline port, which provider-backed node outputs are precomputed, and which remaining static local nodes may execute during finalization. That contract is a required architectural input, not a default that can be inferred without risking duplicate raw representations, duplicate embeddings, provider recomputation, or index inputs missing at reopen.

### Prompt Context

**User prompt (verbatim):** "next phase in full"

**Assistant interpretation:** Complete the worker integration correctly rather than adding a superficial flag that bypasses the durable workflow guarantees.

**Inferred user intent:** Preserve exact canonical RAG semantics while moving long-running preparation under scraper ownership.

### What I did

- Read `cmd/rag-worker/main.go` prepared-store behavior and its current direct `Engine.Prepare` fallback.
- Read `ragengine.StaticInputs`, `ragoperators.combinedPreparationOperator`, and `embeddingOperator` input/output behavior.
- Compared current workflow finalizer outputs with canonical `PipelineIR` node-port identities.
- Verified that `embed.model/v1` embeds exactly its `representations` input, while the durable embedding operation currently always includes raw representations plus combined-derived representations.
- Identified that raw representations may be produced by a separate canonical pipeline node and must not be injected again under a combined-node output key.

### Why

A prepared bundle must be exact: it is later reopened and used to rebuild an index. Incorrect key mapping can appear to succeed at `Put` yet later make `Open` rebuild an index with duplicate/missing representations or non-corresponding embeddings. That would violate identity, cardinality, and resumability guarantees.

### What worked

The new `Engine.StaticInputs` seam proved that upstream canonical chunks can be materialized without executing the target provider node. This isolates the remaining problem to output mapping/finalization, rather than planning input discovery.

### What didn't work

No safe generic attachment can be completed from the current contracts. The proposed simple path—find a combined node, plan it from chunks, put its merged durable result at that node's output key, and let normal prepared-store reopening continue—was rejected because it changes canonical output semantics.

### What I learned

The durable preparation workflow needs an explicit mapping layer, not heuristics based on operator names or adjacency. It must model raw, derived, merged, embedding, and index outputs independently and identify which local static operators remain valid to execute after durable work.

### What was tricky to build

The symptom is not a compilation error; it is a delayed semantic corruption risk. `PreparedCorpusStore` serializes durable values selectively and `Open` rebuilds indexes from keys. Therefore a wrong map can survive atomic publication and fail only at query time or yield incorrect retrieval. I stopped before encoding an implicit mapping assumption.

### What warrants a second pair of eyes

- Decide whether the mapping belongs in canonical `PipelineIR`, in a new durable preparation-plan contract, or in a process-local worker configuration resolved by immutable digest.
- Decide whether the durable embedding unit should represent a pipeline embedding-node input exactly, or retain its current raw-plus-derived product-level behavior and require an explicit merge output.

### What should be done in the future

- Specify the canonical pipeline-to-workflow mapping contract before implementing generic worker attachment.
- After that decision, implement provider-free local static continuation and an end-to-end worker/researchctl lab-event smoke.

### Code review instructions

- Compare `internal/preparationworkflow/workflow.go` embedding/finalizer outputs with `pkg/ragoperators/represent.go` (`embeddingOperator.Execute`) and canonical pipeline node bindings in `pkg/ragcontract/types.go`.
- Verify no opt-in worker flag was added that would silently use an incomplete prepared corpus.

### Technical details

The current durable embedding output contains raw and combined-derived representations together. Canonical pipeline outputs are keyed as `<node-id>/<port>` and can distinguish raw representation nodes, combined preparation nodes, merge nodes, and embedding nodes. A safe finalizer must preserve that distinction before calling `PublishPreparedCorpus`.

## Step 12: Preserve Explicit Canonical Outputs at Durable Publication

I implemented the output-shape correction identified in Step 11. The finalizer no longer treats the merged representation set as a substitute for one canonical pipeline node. The durable embedding result now carries raw, combined-derived, and merged representations separately. An opt-in publication specification must name four exact canonical node-port keys: raw, derived, merged, and embeddings. Finalization publishes each value under its intended key.

This makes the worker attachment mapping explicit and mechanically checkable. It prevents raw values from being injected under a combined node, prevents combined values from being mistaken for a merge result, and allows `PreparedCorpusStore.Open` to rebuild the index from the same durable key structure expected by canonical query execution.

### Prompt Context

**User prompt (verbatim):** (same as Step 6)

**Assistant interpretation:** Resolve the worker mapping mismatch correctly before enabling normal worker attachment.

**Inferred user intent:** Preserve canonical pipeline semantics across durable preparation and later query-time reopening.

**Commit (code):** `af6311d` — "feat(rag): preserve canonical publication outputs"

### What I did

- Replaced the ambiguous single publication representation key with explicit raw, derived, merged, and embedding output keys.
- Extended durable embedding output/artifacts with raw and derived representation sets in addition to the existing merged set.
- Aggregated each set separately in the finalizer.
- Required all four keys and embedding mode for atomic publication.
- Published the corresponding value map through the existing prepared-corpus publication path.
- Updated the publication identity-mismatch test fixture.
- Ran focused preparation-workflow tests and committed through full configured RAG validation.

### Why

Canonical RAG values are identified by `<node-id>/<port>`. A merged representation set cannot safely stand in for raw or combined-derived output. Publication must retain every distinct durable static output needed by later index rebuilding.

### What worked

- `GOWORK=off go test ./internal/preparationworkflow -count=1` passed.
- The full RAG pre-commit lint, vet, and configured package suite passed.

### What didn't work

N/A in this step.

### What I learned

The desired mapping can be expressed entirely as immutable node-port keys without persisting pipeline content, provider profiles, source text, or credentials. The process-local publication resolver still supplies the pipeline and storage dependencies.

### What was tricky to build

Embedding needs merged representations, while publication needs both merged and its raw/derived components. Persisting only one collection loses provenance; recomputing it risks drift. Carrying the three validated collections in the embedding result retains exact cardinality and allows finalization to publish each canonical value directly.

### What warrants a second pair of eyes

- Verify worker graph validation requires the declared raw, combined, merge, and embedding nodes to have the claimed bindings before passing these keys to the workflow.
- Verify artifact size growth from retaining three representation slices remains acceptable for bounded batches; no full TTC run was performed.

### What should be done in the future

- Implement worker graph validation and opt-in attachment using these four keys.
- Emit its post-commit snapshots through the ordered progress emitter and run a small researchctl evidence smoke.

### Code review instructions

- Start at `internal/preparationworkflow/workflow.go`: `PublicationSpec`, `embeddingOutput`, and finalizer publication values.
- Run `GOWORK=off go test ./internal/preparationworkflow -count=1` in the RAG repository.

### Technical details

Publication now maps: `RawOutputKey → raw representations`, `DerivedOutputKey → combined-derived representations`, `MergedOutputKey → raw-plus-derived representations`, and `EmbeddingOutputKey → vectors for the merged set`.

## Step 13: Derive and Validate the Supported Canonical Preparation Graph

I converted the explicit mapping contract into executable validation. `DeriveCanonicalMapping` accepts only the canonical graph shape supported by durable combined preparation: a shared chunk source feeds one raw node and one combined-summary/questions node; their outputs feed a merge node; the merge feeds one embedding node. It returns the exact four node-port keys needed by final publication, the combined and embedding nodes, the raw representation name, and an explicit maximum representation count of `1 raw + 1 summary + questionsPerChunk` per chunk.

The function rejects missing, duplicated, or disconnected graph stages instead of guessing. This gives the normal worker a precise opt-in admission test before it creates a scraper workflow. It is a narrow supported topology, not a compatibility shim: unsupported pipeline shapes remain on the existing normal preparation path until a separately specified durable mapping exists.

### Prompt Context

**User prompt (verbatim):** (same as Step 6)

**Assistant interpretation:** Implement the explicit worker graph validation required by the canonical output mapping.

**Inferred user intent:** Attach only workflows whose durable output is exactly equivalent to the canonical pipeline, not merely similar.

**Commit (code):** `dd8544a` — "feat(rag): derive canonical preparation mapping"

### What I did

- Added `internal/preparationworkflow/mapping.go` with `CanonicalMapping` and `DeriveCanonicalMapping`.
- Validated combined, raw, merge, and embedding node connections using exact `nodeId/port` references.
- Decoded and validated raw representation and combined-question configuration.
- Derived raw, derived, merged, and embedding publication keys from the actual node IDs.
- Added success and missing-merge regression tests.
- Ran focused workflow tests and committed through full configured RAG validation.

### Why

Worker attachment cannot infer output meaning from output order or operator proximity. Node-port edges are the canonical identity. The mapper makes the supported durable topology explicit before any provider call or persistent workflow creation.

### What worked

- `GOWORK=off go test ./internal/preparationworkflow -count=1` passed.
- The pre-commit hook passed configured RAG lint, glazed vet, and package tests.

### What didn't work

N/A in this step.

### What I learned

`questionsPerChunk` provides the only stable cardinality component needed for the current combined operator: each input chunk produces one raw representation, one summary, and exactly that many questions. The derived maximum is therefore deterministic and can be placed in immutable workflow input.

### What was tricky to build

The graph must prove that raw and combined values share the same chunk source, that merge consumes both exact outputs, and that embedding consumes that merge output. Checking only operator presence would admit a semantically unrelated graph. The helper functions retain exact `PortRef` equality throughout.

### What warrants a second pair of eyes

- Confirm that `representations.merge` port labels remain intentionally unconstrained while its input source references are exact.
- Consider a future generalized mapping version if canonical products need multiple combined nodes or multiple embedding branches; do not weaken this current validator silently.

### What should be done in the future

- Use this mapper from the opt-in `rag-worker` path to construct `EmbeddingSpec` and `PublicationSpec`.
- Add workflow attachment and post-commit researchctl progress emission tests, then run a bounded real evidence smoke.

### Code review instructions

- Start with `internal/preparationworkflow/mapping.go: DeriveCanonicalMapping`.
- Review `mapping_test.go` for admitted and rejected topology evidence.
- Run `GOWORK=off go test ./internal/preparationworkflow -count=1`.

### Technical details

The admitted dataflow is `chunks -> raw`, `chunks -> combined`, `(raw, combined) -> merge`, `merge -> embed`. Returned output keys are `<raw-id>/representations`, `<combined-id>/representations`, `<merge-id>/representations`, and `<embed-id>/embeddings`.

## Step 14: Emit Post-Commit Worker Progress Through Researchctl

I connected the opt-in `rag-worker` durable-preparation loop to the previously added ordered progress emitter. The worker now snapshots the scraper workflow before each scheduling cycle, converts only durable counts/status plus opaque identifiers into a typed progress envelope, and writes an existing `lab.EventInput` stdio frame. Researchctl's process runner already decodes that frame and commits it through `ObservationSink.AppendEvent`, so `lab_events` remains the durable progress ledger.

The implementation intentionally emits from snapshots rather than scheduler callbacks. Scheduler callbacks are process-local and can race or be lost; the SQLite snapshot is post-commit truth. No provider request body, prompt, source text, provider headers, or credentials are representable in the emitted envelope.

### Prompt Context

**User prompt (verbatim):** (same as Step 6)

**Assistant interpretation:** Complete researchctl-visible durable progress for the normal worker attachment.

**Inferred user intent:** Ensure progress dashboards can replay committed facts rather than depending on ephemeral in-process notifications.

**Commit (code):** `9e8a25c` — "feat(rag): emit committed preparation progress"

### What I did

- Changed `executeDurablePreparation` to receive the worker's stdio encoder.
- Constructed `PreparationProgressEmitter` with an encoder callback producing normal `frame{Type:"event"}` records.
- Added `preparationProgress`, which maps `WorkflowSnapshot.Stats` and workflow status to a validated `labprogress.Envelope`.
- Emitted one redacted fact after every durable snapshot read and before deciding whether to schedule another cycle or return a terminal status.
- Ran `GOWORK=off go test ./cmd/rag-worker -count=1` and committed through the full RAG validation hook.

### Why

The event must be derived from post-commit state and use researchctl's established runner protocol. Adding direct database writes from RAG would bypass attempt ownership and duplicate the laboratory ledger.

### What worked

- `GOWORK=off go test ./cmd/rag-worker -count=1` passed.
- The full configured RAG lint, glazed vet, and package test suite passed in the pre-commit hook.

### What didn't work

N/A in this step.

### What I learned

`processrunner.Frame.Event` already decodes `lab.EventInput` and calls `ObservationSink.AppendEvent`; the worker only needs to encode the typed event. No additional researchctl persistence API is required.

### What was tricky to build

Progress could have been emitted from scheduler observer callbacks, but those are not durable and may occur before/after a state change ambiguously. The final implementation reads a snapshot first, emits its exact durable counts, then handles terminal state or calls `RunOnce`.

### What warrants a second pair of eyes

- Check whether an idle pending workflow can cause tight polling; current `RunOnce` behavior is used unchanged and needs integration coverage for no-lease situations.
- Verify a small process-runner smoke commits the emitted event payload exactly once per worker-emitted producer sequence.

### What should be done in the future

- Add attachment integration/restart/event-frame tests.
- Run bounded real worker-through-researchctl smoke and inspect `lab_events`.
- Add required researchctl status/control surface after evidence confirms the event shape.

### Code review instructions

- Start in `cmd/rag-worker/preparation.go`: emitter creation, snapshot loop, and `preparationProgress`.
- Run `GOWORK=off go test ./cmd/rag-worker -count=1`.

### Technical details

Emitted type: `rag.preparation.progress/v1`; payload schema: `researchctl-progress-envelope/v1`. The envelope contains workflow ID, workflow identity digest, phase/status, and pending/ready/running/succeeded/failed/blocked/canceled totals only.

## Step 15: Verify Researchctl Control Surfaces and Focused Laboratory Validation

I re-ran the researchctl command discovery and focused laboratory validation using `GOWORK=off`, which bypasses the known unrelated workspace Goja/goja_nodejs API mismatch. The established laboratory control/status surfaces are already present: `researchctl lab status` reports ownership/schema/row counts and `researchctl lab runs` exposes immutable run details. Adding an overlapping control API would duplicate the existing architecture, so no redundant command was introduced.

The focused laboratory packages passed, including the process runner that receives worker stdio event frames and calls `ObservationSink.AppendEvent`. This validates the durable event sink mechanism used by the new worker emitter. A full process-runner execution of the canonical combined worker pipeline remains the next integration test, not a reason to weaken the event protocol.

### Prompt Context

**User prompt (verbatim):** (same as Step 6)

**Assistant interpretation:** Verify existing researchctl controls and the committed-event execution path before adding new surface area.

**Inferred user intent:** Preserve established control/status architecture and obtain fresh validation evidence.

### What I did

- Ran `GOWORK=off go run ./cmd/researchctl lab --help` and `GOWORK=off go run ./cmd/researchctl experiment run --help`.
- Confirmed existing `lab init`, `lab migrate`, `lab runs`, and `lab status` command surfaces.
- Ran:

```text
GOWORK=off go test ./pkg/labprogress ./pkg/lab/... ./internal/labsqlite -count=1
GOWORK=off go vet ./pkg/labprogress ./pkg/lab/... ./internal/labsqlite
```

- Confirmed both RAG and researchctl branches are synchronized with their remotes.
- Inspected RAG PR #29; GitHub security checks are successful while other CI checks are still pending.

### Why

Researchctl already has durable run listing and status controls. The requirement is to expose correct control/status facts, not to multiply commands. The focused tests verify the exact event persistence boundary the worker uses.

### What worked

All focused laboratory packages and vet checks passed. `GOWORK=off` command discovery succeeded.

### What didn't work

Workspace-mode `go run ./cmd/researchctl ...` remains blocked by a pre-existing dependency mismatch in `github.com/dop251/goja_nodejs/goutil` (`goja.IsNumber`, `IsBigInt`, and `IsString` undefined). This is unrelated to the RAG/researchctl changes; `GOWORK=off` is the documented validation mode until workspace alignment is intentionally addressed.

### What I learned

The lab event contract is already owned by `processrunner.Frame.Event` and `ObservationSink.AppendEvent`; the worker emits into that contract rather than importing or writing researchctl SQLite directly.

### What was tricky to build

The goal asks for control/status surfaces, but existing lab commands already provide them. Adding a RAG-specific database control command would make scraper and researchctl ownership less clear. The correct integration is typed RAG event data through existing immutable lab surfaces.

### What warrants a second pair of eyes

- Review eventual process-runner smoke output to ensure the worker emits valid event frames before its terminal completion frame.
- Review pending RAG PR #29 CI results once GitHub completes them.

### What should be done in the future

- Execute the bounded canonical combined pipeline through processrunner and inspect actual committed `lab_events` rows.
- Add an integration test that exercises worker attachment, restart/attach behavior, and event sequencing.

### Code review instructions

- Review `researchctl/pkg/lab/processrunner/runner.go` event dispatch and `researchctl/internal/labsqlite/execution.go` sink persistence.
- Run the focused `GOWORK=off` laboratory commands above.

### Technical details

No code change was made in this validation step. Existing controls: `researchctl lab status` and `researchctl lab runs`; durable event storage: `lab_events`, keyed by attempt and sequence.

## Step 16: Prove Bounded Durable Worker Preparation End to End

I added the missing bounded integration fixture for the normal worker attachment. It compiles a canonical pipeline with the exact admitted durable shape—raw plus combined-summary/questions representations, merge, embedding, and index—then invokes the external `rag-worker` with `--provider-profile fixtures` and a temporary `--preparation-state-db`. The worker creates and drives the scraper workflow to success, emits four ordered redacted progress frames, publishes the prepared corpus, reopens it, and completes a query through the canonical pipeline.

The test exposed a real publication omission: the finalizer had persisted raw, derived, merged, and embedding values but not the canonical chunk output. The post-publication query then failed at hydration with `RAG_RUNTIME_INPUT: <chunk-node>.chunks`. I corrected the finalizer/output mapping to persist chunks as a first-class canonical value. The successful rerun proves hydration has the durable chunk value after reopening rather than relying on an in-memory preparation result.

### Prompt Context

**User prompt (verbatim):** (same as Step 6)

**Assistant interpretation:** Produce bounded end-to-end evidence for worker attachment and durable prepared-corpus semantics.

**Inferred user intent:** Verify the actual normal execution path, not only isolated workflow and publication primitives.

**Commit (code):** `bd5821c` — "test(rag): verify durable worker preparation flow"

### What I did

- Added `TestExternalWorkerDurablyPreparesCombinedPipeline` in `cmd/rag-worker/main_test.go`.
- Added a compiled fixture pipeline using `RawRepresentation`, `CombinedPreparation`, `ComposeRepresentations`, `EmbeddingModel`, and `BleveMulti`.
- Extended the worker test helper to pass opt-in command arguments.
- Added deterministic fixture support for `representations.combined-summary-questions` provider requests.
- Added `ChunksOutputKey` to canonical mapping/publication specs and persisted aggregate batch chunks in embedding output/finalization.
- Updated mapping and workflow test expectations.
- Ran the new external worker test, then committed through full configured RAG validation.

### Why

A published index alone is not enough: later query hydration needs the canonical chunks. The worker path must prove all values required by query-time static execution survive durable publication/reopen.

### What worked

The final bounded test passed:

```text
GOWORK=off go test ./cmd/rag-worker -run TestExternalWorkerDurablyPreparesCombinedPipeline -count=1 -v
--- PASS: TestExternalWorkerDurablyPreparesCombinedPipeline
```

It emitted four progress frames with producer sequences one through four, transitioning from pending/ready state to `succeeded=3,total=3` before query execution completed.

### What didn't work

The first test run failed after durable workflow success because chunk values were absent from publication. The query trace reported:

```text
RAG_RUNTIME_INPUT: n-def6987d6b5550f69e98.chunks
```

The finalizer mapping was extended with `ChunksOutputKey`, and the rerun passed.

### What I learned

Prepared-corpus completeness includes static upstream values required by query-time operators, not merely values needed to rebuild the index. The canonical mapping is now five values: chunks, raw, combined-derived, merged, and embeddings.

### What was tricky to build

The error appeared only after all provider work and publication had succeeded, during the later hydrate operator. The workflow artifact was not obviously malformed. The integration test made the missing graph value visible and ensured the correction is tested through the external stdio worker boundary.

### What warrants a second pair of eyes

- Confirm future static query operators do not require additional canonical values beyond the five currently mapped.
- Add an explicit mapping-version test if new pipeline shapes introduce unit-level or auxiliary static outputs.

### What should be done in the future

- Run the same bounded worker framing through researchctl `processrunner` and inspect actual `lab_events` rows.
- Add restart/attach coverage using the same temporary state database.

### Code review instructions

- Start with `cmd/rag-worker/main_test.go: TestExternalWorkerDurablyPreparesCombinedPipeline`.
- Review `internal/preparationworkflow/workflow.go` finalizer publication values and `mapping.go` chunk output derivation.
- Run the focused command above, then `GOWORK=off go test ./cmd/rag-worker -count=1`.

### Technical details

The durable finalizer now publishes `ChunksOutputKey → []Chunk`, `RawOutputKey → raw representations`, `DerivedOutputKey → combined-derived representations`, `MergedOutputKey → merged representations`, and `EmbeddingOutputKey → embeddings`.

## Step 17: Commit Real Durable-Preparation Events Through the Laboratory

I executed the bounded canonical fixture through the actual researchctl SQLite laboratory and generic `processrunner`, rather than invoking the worker directly. The fixture worker ran with `--provider-profile fixtures` and a temporary `--preparation-state-db`; no real provider or full TTC corpus was invoked. The laboratory completed successfully and persisted the worker's committed durable preparation progress facts in its immutable `lab_events` table.

### Prompt Context

**User prompt (verbatim):** (same as Step 6)

**Assistant interpretation:** Obtain concrete, database-level evidence that worker progress crosses the generic process boundary and is committed by researchctl.

### What I did

- Generated an ephemeral one-record corpus, one-query evaluation artifact, and admitted canonical raw + combined + merge + embedding pipeline execution.
- Copied the artifacts under the laboratory's verified artifact root with SHA-256 digests and size declarations.
- Used `labsqlite.Migrate`, `labsqlite.NewLaboratory`, and `processrunner.New` to execute the compiled `rag-worker` binary.
- Passed only fixture profile and temporary preparation state DB arguments.
- Queried the resulting SQLite database at `/tmp/rag-lab-event-evidence/lab.sqlite` and removed all ephemeral generator/runner source afterward.

### What worked

The execution completed successfully:

```text
result=succeeded err=<nil> db=/tmp/rag-lab-event-evidence/lab.sqlite
```

The committed event evidence was:

```text
sequence  event_type                   producer_sequence  workflow_id                       phase
1         rag.preparation.progress/v1  1                  rag-preparation-361c66aee4faa540  running
2         rag.preparation.progress/v1  2                  rag-preparation-361c66aee4faa540  running
3         rag.preparation.progress/v1  3                  rag-preparation-361c66aee4faa540  running
4         rag.preparation.progress/v1  4                  rag-preparation-361c66aee4faa540  succeeded
```

Subsequent generic query/operator events were also committed in sequence. This verifies the worker's redacted snapshot-derived payload reaches `ObservationSink.AppendEvent` and the SQLite immutable ledger, preserving producer ordering.

### What I learned

The end-to-end event path requires no RAG-specific researchctl extension: the established `processrunner` generic frame handling and `lab_events` storage provide exactly the required ledger custody.

### What warrants a second pair of eyes

- Verify the PR CI's vulnerability check outcome independently; it was previously transient/pending during branch updates.

### What should be done in the future

- Keep the `/tmp/rag-lab-event-evidence` database only as bounded local evidence; it is not a full TTC run or a repository artifact.

### Code review instructions

- Inspect `pkg/researchctladapter/progress.go` for event construction and researchctl `pkg/lab/processrunner/runner.go` for observation persistence.
- Run a bounded equivalent using the artifact/specification interfaces; query `lab_events` by `event_type='rag.preparation.progress/v1'`.

## Step 18: Final CI, Ticket-Workspace, and Secret-Safety Audit

The final cross-repository audit found two CI integration problems unrelated to durable workflow semantics, both corrected without weakening the evidence model. RAG's CI could not resolve its developer-machine-only researchctl replacement; it now resolves the exact published fork revision containing this branch's adapter contract. Researchctl's root Go tooling was discovering ticket workspace probes as product packages. A nested `ttmp/go.mod`, golangci path exclusion, and CodeQL path configuration keep ticket workspaces outside the production package/lint scope.

CodeQL then identified three actual unsafe historical profile-probe diagnostics under `ttmp`: they printed API-key prefixes, base URLs, or metadata. I removed the sensitive values rather than merely suppressing findings; each diagnostic now emits only an `api_key_configured` boolean. This preserves the global no-secret-persistence/logging invariant even for retained exploratory material.

### Final validation evidence

- RAG PR #29 (`task/rag-eval-ttc`) is clean and all checks pass: unit tests, lint, Go vulnerability, GoSec, TruffleHog, dependency review, CodeQL, and analysis.
- Researchctl PR #2 (`task/benchmark-cpu-inference`) is clean and all checks pass: unit tests, lint, Go vulnerability, GoSec, TruffleHog, dependency review, CodeQL, and analysis.
- Researchctl locally passed `GOWORK=off go test ./... -count=1` and `GOWORK=off golangci-lint run ./...` after ticket-workspace isolation.
- RAG pre-push passed lint/vet, configured tests, site typecheck, and GoReleaser snapshot build at `937e79d`.
- The bounded laboratory smoke at `/tmp/rag-lab-event-evidence/lab.sqlite` contains four committed `rag.preparation.progress/v1` events with producer sequence 1–4 and a terminal `succeeded` phase.

### Final requirement audit

| Requirement | Evidence |
| --- | --- |
| Durable deterministic embedding, cardinality and validation | embedding-batch implementation/tests; bounded Flash + local Nomic smoke recorded in earlier diary steps |
| Durable preparation/index/finalization | workflow, mapping, prepared store tests and external combined worker test; canonical chunks/raw/derived/merged/embedding values reopen successfully |
| Opt-in worker attach/restart | `--preparation-state-db`; twice-invoked external worker test confirms the same immutable workflow ID |
| Redacted ledger progress | bounded real laboratory/processrunner smoke, SQLite `lab_events` rows sequences 1–4 |
| Control/status surfaces | existing `researchctl lab status` and `lab runs` verified, no duplicate RAG control plane |
| Secrets/source/prompt/provider header safety | redacted event payload contract plus CodeQL-cleared probe diagnostics; no full TTC run |
| Final branch/CI status | both PRs clean/green as stated above |

No full 200-document TTC operation was initiated. The original real-provider smoke remains deliberately bounded.
