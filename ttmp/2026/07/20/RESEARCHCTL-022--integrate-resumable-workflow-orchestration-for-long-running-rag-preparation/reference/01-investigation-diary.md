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
Summary: Chronological evidence and reasoning for the scraper workflow-engine integration study.
LastUpdated: 2026-07-20T17:30:00Z
WhatFor: Resume or review the workflow-orchestration investigation, including commands, probes, findings, and delivery evidence.
WhenToUse: Read before implementing RESEARCHCTL-022 or revisiting its scraper and RAG integration decisions.
---


# Diary

## Goal

This diary records the RESEARCHCTL-022 investigation into using scraper's durable workflow engine for resumable, failure-isolated, long-running RAG preparation. It captures architecture evidence, executable probes, design conclusions, documentation bookkeeping, and final delivery.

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
