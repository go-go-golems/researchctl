---
Title: Investigation diary
Ticket: RESEARCHCTL-016
Status: active
Topics:
    - experiments
    - researchctl
    - rag
    - evaluation
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://ttmp/2026/07/19/RESEARCHCTL-016--run-full-ttc-evaluation-study-with-real-providers-and-produce-quality-metrics/design-doc/02-why-full-ttc-durable-preparation-is-slow-analysis-and-optimization-guide.md
      Note: Detailed evidence and repair design produced in Step 2
ExternalSources: []
Summary: ""
LastUpdated: 2026-07-21T04:58:20Z
WhatFor: ""
WhenToUse: ""
---


# Investigation diary

## Goal

<!-- What is the purpose of this reference document? -->

## Context

<!-- Provide background context needed to use this reference -->

## Quick Reference

<!-- Provide copy/paste-ready content, API contracts, or quick-look tables -->

## Usage Examples

<!-- Show how to use this reference in practice -->

## Step 1: Harden full-scale durable preparation and restart the study

The first full-scale replacement run revealed provider-side response faults that bounded preflight could not reproduce: malformed multi-chunk responses, transient generator failures, and duplicate chunk entries. The production profile is now intentionally single-chunk per generation request, with strict response validation retained; provider-originated transport and response-shape failures are retried only before any output is persisted.

A second scaling finding was that the worker's global concurrency did not propagate to the named durable queues, whose default maximum was one. The worker now configures generation and embedding queues from the immutable provider generation-concurrency setting, then the current clean `v7` durable study was launched with a fresh scraper state database.

### Prompt Context

**User prompt (verbatim):** "Continue the active goal: complete a real-provider RAG TTC study end-to-end with immutable inputs, durable orchestration, validation, evidence-backed report/graphs, and published artifacts."

**Assistant interpretation:** Continue the authorized full run, investigate every concrete execution failure, and retain durable evidence suitable for the final report.

**Inferred user intent:** Obtain a trustworthy end-to-end real-provider TTC result, not a partial or validation-weakened run.

**Commit (code):** `8fec67b` — "fix(rag): apply generation concurrency to durable queues"; `c7619ac` — "fix(rag): retry invalid transient combined responses"

### What I did
- Inspected `/tmp/rag-ttc-full-v5-preparation.sqlite` during the live study and found that only one generation operation leased at a time despite configured concurrency `3`.
- Updated `cmd/rag-worker/preparation.go` so the `rag:generator` and `rag:embedding` queue policies use `GenerationConcurrency`, while `rag:local` remains serial.
- Added `TestPreparationRuntimeConfigAppliesProviderConcurrencyToWorkQueues`.
- Inspected the durable failed operation in the prior state. It recorded `RAG_COMBINED_RESPONSE_DUPLICATE`, proving the provider returned an invalid response; no generated value was published.
- Kept cardinality/duplicate validation strict, but classified `RAG_COMBINED_RESPONSE_*` faults as bounded retryable provider-response failures. Added a regression test that verifies an invalid first response is not persisted and a valid second response completes.
- Ran focused tests and the repository pre-commit/pre-push validation hooks, then launched `/tmp/rag-ttc-full-v7.sqlite` with `/tmp/rag-ttc-full-v7-preparation.sqlite` and the operational-only host provider configuration.

### Why
- Queue limits are independent from scheduler-wide worker count; leaving the defaults would make the complete run unnecessarily serial and threaten the authorized 24-hour run window.
- A malformed generated response is not an accepted result. It can nevertheless be transient, so bounded retries preserve validation-before-persistence while avoiding an avoidable full-study abort.

### What worked
- `GOWORK=off go test ./cmd/rag-worker ./internal/preparationworkflow -count=1` passed after each focused change.
- Full repository pre-commit/pre-push checks passed for both commits, including lint, vet, package tests, TypeScript typecheck, and snapshot release build.
- The active v7 workflow is `rag-preparation-d6a61f5f2dd79e09`; at the recorded checkpoint it had 73 successful durable operations, 2 active, 0 failed, and committed 25 redacted preparation-progress events.
- With queue policies configured, simultaneous combined operations and embeddings were visible in SQLite, confirming concurrency is actually admitted by the durable scheduler.

### What didn't work
- Reusing an earlier state database after a changed workflow/profile path led to `insert op combined-0000: UNIQUE constraint failed: ops.id`; clean state was used for the current study rather than treating a conflicting durable graph as equivalent.
- Prior v6 progress contained `combined-0033` with `RAG_COMBINED_RESPONSE_DUPLICATE`; that run was superseded after the retry classification was implemented. It is evidence of the investigated failure, not study success evidence.

### What I learned
- Setting `Runtime.Config.MaxWorkers` alone is insufficient: unnamed queue policies normalize to a one-in-flight limit.
- Strict validation and retry are compatible only when validation happens before cache/artifact publication and retry exhaustion remains terminal.

### What was tricky to build
- The durable operation graph has independently enforced global and queue-level admission. The symptom was a global worker count of three with only one leased `rag:generator` operation. The correction explicitly sets all three queue policies; this avoids hidden scheduler-default behavior and retains a serial finalizer.
- The provider error needed a narrow classification. Retrying every validation failure would hide programmer/configuration faults, while treating provider response shape as permanently fatal made the study brittle. The implementation retries only generated combined-response validation errors, with the original strict validator untouched and a maximum of three attempts.

### What warrants a second pair of eyes
- Review `cmd/rag-worker/preparation.go:preparationRuntimeConfig` for the intended provider concurrency contract and resource impact.
- Review `internal/preparationworkflow/workflow.go` response-validation retry classification to ensure every `RAG_COMBINED_RESPONSE_*` code is truly provider-originated.

### What should be done in the future
- Monitor v7 through terminal preparation, publication/reopen, query evaluation, metrics extraction, and report generation. Do not call the study complete based on this checkpoint.

### Code review instructions
- Start at `cmd/rag-worker/preparation.go` and `internal/preparationworkflow/workflow.go`.
- Validate with `GOWORK=off go test ./cmd/rag-worker ./internal/preparationworkflow -count=1` and inspect the live SQLite state with `sqlite3 /tmp/rag-ttc-full-v7-preparation.sqlite`.

### Technical details
- Active full-run state: lab `/tmp/rag-ttc-full-v7.sqlite`; workflow `/tmp/rag-ttc-full-v7-preparation.sqlite`; log `/tmp/rag-ttc-full-v7-run.log`; PID `/tmp/rag-ttc-full-v7.pid`.
- The active worker uses `RAG_EMBEDDING_BASE_URL=http://127.0.0.1:11434`; this operational setting was not committed.

## Step 2: Diagnose scheduler pauses and durable payload growth

This investigation converted the visible 30–50 second pauses into concrete scheduler, provider, and storage measurements. The apparent idle periods are fixed scheduler-cycle barriers: a normal cycle runs two generation calls and one embedding call, then waits for the slowest before leasing replacements or emitting progress.

The investigation also found a correctness-critical payload defect. Every operation duplicated the complete 1,807-batch plan, including source text. The main SQLite file and WAL each exceeded 20 GB, so v9 was stopped after redacted evidence was captured; it cannot be accepted as the final study run.

### Prompt Context

**User prompt (verbatim):**

> Figure out why this is all so slow, it looks like we have longer pauses in between jobs or so? no way this should take so long I think. Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable.
>
>
> You can write scripts and experiments in the scripts/ folder of the ticket

**Assistant interpretation:** Measure the live preparation path, identify proven bottlenecks, explain the complete architecture to a new intern, and publish an actionable repair guide through the ticket and reMarkable.

**Inferred user intent:** Replace speculation about pauses with reproducible evidence and give a new engineer enough context to safely implement the fixes.

### What I did
- Added `scripts/02-preparation-latency/01-analyze-preparation.py`, which exports redacted timing, throughput, cache, failure, and artifact-size evidence plus two SVG charts.
- Added `scripts/02-preparation-latency/02-benchmark-local-embedding.py` and ran one synthetic six-input probe; vectors were discarded.
- Correlated 866 completion cycles with scraper's `RunOnce` implementation and the worker's queue configuration.
- Measured SQLite main/WAL size, operation-input duplication, artifact sizes, host capacity, and error-code distribution.
- Wrote `design-doc/02-why-full-ttc-durable-preparation-is-slow-analysis-and-optimization-guide.md`.
- Stopped v9 with `kill -TERM $(cat /tmp/rag-ttc-full-v9.pid)` after finding persisted source text and twelve terminal malformed-JSON failures.
- Dry-ran and uploaded the guide plus diary as one reMarkable bundle with a depth-two table of contents.

### Why
- Cycle timestamps alone could be mistaken for intentional sleeps; source inspection was needed to establish the barrier semantics.
- The full-plan duplication violates both performance expectations and the explicit no-source-in-durable-input contract.
- Continuing v9 would consume provider budget without producing admissible final evidence.

### What worked
- The final redacted checkpoint measured 1,710 generation successes, 865 embedding successes, 12 malformed-JSON failures, and 8.69 elapsed hours.
- 843 of 866 cycles completed exactly three operations; 865 cycles mixed generation and embedding; median gap was 33.69 seconds.
- The synthetic embedding probe completed six 768-dimensional vectors in 1.637 seconds, ruling out ordinary embedding latency as the 34-second cycle bottleneck.
- The scripts export no prompts, source text, generated text, vectors, endpoint, headers, or credentials.
- reMarkable confirmed: `OK: uploaded RESEARCHCTL 016 Preparation Latency Analysis.pdf -> /ai/2026/07/21/RESEARCHCTL-016`.

### What didn't work
- A first aggregate SQLite query timed out while scanning the oversized operation-input table: `Command timed out after 60 seconds`.
- The first reMarkable upload failed because literal `\\n` sequences in the verbatim prompt reached LaTeX: `! Undefined control sequence. l.2137 and the nupload to remarkable.\\n`; the diary was corrected to use real Markdown line breaks before retrying.
- v9 cannot be resumed as a valid study run because its durable operation inputs contain source text and its finalizer is blocked by `RAG_GENERATOR_COMBINED_JSON` failures.

### What I learned
- `MaxWorkers: 3` does not mean three generation calls: one embedding queue lease consumes a global slot, leaving two generation slots.
- `RunOnce` is a batch barrier, not a continuously replenished worker pool.
- The plan embedded in each step input makes storage scale approximately with operation count times complete-plan size.
- Progress event cadence mirrors cycle duration, so visible silence does not distinguish active calls from hangs.

### What was tricky to build
- Provider attempt start/end spans are not persisted. The analysis had to combine exact cycle groupings, source semantics, throughput ratios, and a source-free embedding probe while clearly stating that cycle gaps are not exact individual request durations.
- Raw operation inputs contain source text and could not be copied into ticket evidence. The analysis script queries only whitelisted metadata and aggregate JSON fields.

### What warrants a second pair of eyes
- Review the proposed compact `ChunkRef` resolver boundary for restart and identity guarantees.
- Review the work-conserving scheduler design for lease heartbeat, cancellation, queue fairness, and multi-process admission.
- Confirm the proposed treatment of generated derived text versus prohibited source/prompt text.

### What should be done in the future
- Implement compact source-free durable inputs before any full rerun.
- Add continuous slot replenishment and typed malformed-response retries.
- Run a fresh exact-profile preflight and full study under a new durable identity/database.

### Code review instructions
- Begin with the new design doc, then compare `scraper/pkg/engine/scheduler/scheduler.go:223-319` with `rag-evaluation-system/cmd/rag-worker/preparation.go:72-110`.
- Reproduce aggregates with the analysis script in read-only mode.
- Compile scripts with `python3 -m py_compile scripts/02-preparation-latency/*.py`.

### Technical details
- Final v9 diagnostic files remain local under `/tmp/rag-ttc-full-v9*` and must not be uploaded.
- Safe report evidence is under ticket `scripts/02-preparation-latency/output/`.
- Main SQLite measured 20,808,499,200 bytes; WAL measured 20,718,437,672 bytes.
- reMarkable destination: `/ai/2026/07/21/RESEARCHCTL-016/RESEARCHCTL 016 Preparation Latency Analysis.pdf`.

## Related

<!-- Link to related documents or resources -->
