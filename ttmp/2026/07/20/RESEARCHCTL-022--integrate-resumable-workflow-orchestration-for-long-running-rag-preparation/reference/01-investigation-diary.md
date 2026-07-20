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
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/ttmp/2026/05/29/RAGEVAL-006--workflow-scraper-integration-for-modular-retryable-intake/design-doc/01-workflow-scraper-intake-integration-design-and-implementation-guide.md
      Note: Prior design whose scraper-backed intake integration is now implemented
    - Path: repo://ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/scripts/01-probe-scraper-retry-descendants.go
      Note: Reproduces finalizer remaining canceled after failed dependency is manually repaired
    - Path: repo://ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/scripts/02-probe-scraper-single-process-concurrency.go
      Note: Measures scraper v0.0.4 single-process scheduler max active execution
ExternalSources: []
Summary: Chronological evidence for the scraper workflow integration and Goja EventEmitter/live progress architecture studies.
LastUpdated: 2026-07-20T19:30:00Z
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
