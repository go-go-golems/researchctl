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
RelatedFiles: []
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

## Related

<!-- Link to related documents or resources -->
