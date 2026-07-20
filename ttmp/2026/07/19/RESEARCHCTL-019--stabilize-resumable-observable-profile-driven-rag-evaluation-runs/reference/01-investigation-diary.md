---
Title: Investigation diary
Ticket: RESEARCHCTL-019
Status: active
Topics:
    - researchctl
    - rag
    - evaluation
    - architecture
    - implementation-guide
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/processrunner/runner.go
      Note: |-
        Incremental event persistence and attempt completion semantics
        Progress event persistence evidence
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go
      Note: |-
        Current concurrency and cache behavior inspected during stabilization analysis
        Race detector evidence and concurrency review
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/generation.go
      Note: Request model override evidence
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/provider_set.go
      Note: Current Geppetto profile resolution inspected during stabilization analysis
ExternalSources: []
Summary: Chronological investigation record for stabilizing long-running RAG evaluation runs.
LastUpdated: 2026-07-19T18:40:54-04:00
WhatFor: Preserve findings, failures, decisions, commands, and review guidance while RESEARCHCTL-019 is implemented.
WhenToUse: Read before resuming work on provider identity, concurrency, progress, caching, checkpointing, or bounded benchmarks.
---


# Diary

## Goal

Capture the stabilization work required before the full TTC real-provider study can safely resume. The diary records architecture evidence, failures, commands, and implementation guidance so another engineer can continue without repeating unsafe long runs.

## Step 1: Audit the inherited long-run implementation and create the stabilization plan

The inherited work had moved in the right direction—Geppetto profile loading, a content-addressed cache, and an attempt to cap generation concurrency—but combined those changes before proving their safety. This step stopped execution work, inspected the RAG engine and researchctl process boundary, reproduced the concurrency race, and converted the findings into a phased implementation design.

The resulting design treats provider identity, bounded concurrency, progress, cache identity, prepared-corpus persistence, query checkpoints, and bounded benchmarking as one reliability problem. It blocks the full RESEARCHCTL-016 study until short cold/warm/resume tests pass.

### Prompt Context

**User prompt (verbatim):** "Create a new docmgr ticket and a plan to address all these things.

Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable."

**Assistant interpretation:** Create a new stabilization ticket, investigate the current implementation with source evidence, write an intern-facing architecture and implementation guide, maintain ticket bookkeeping, validate the documentation, and upload it to reMarkable.

**Inferred user intent:** Prevent more opaque or unsafe long-running RAG attempts by creating a durable, technically rigorous implementation plan that a new engineer can execute.

### What I did

- Created ticket `RESEARCHCTL-019`.
- Added the primary design document and investigation diary.
- Inspected line-anchored evidence in:
  - RAG representation generation and usage accounting;
  - provider/profile loading;
  - Geppetto generation model override;
  - engine preparation and query loop;
  - worker NDJSON observation handling;
  - researchctl process runner event persistence;
  - Pinocchio base-plus-profile settings merge.
- Ran the race detector against the current representation implementation.
- Wrote a phased 42-task stabilization plan.
- Authored the intern-facing architecture, API, pseudocode, decision records, testing strategy, benchmark gate, and runbook.

### Why

- Normal unit tests had passed, but concurrency safety had not been proven.
- Existing cache behavior was being described as resume even though it does not checkpoint queries or prepared indexes.
- Provider profile names and manifest model IDs could disagree, making timing results ambiguous.
- Long runs lacked useful progress during corpus representation generation.
- Ad hoc benchmark JSON had violated canonical artifact contracts.

### What worked

- The source code confirms that researchctl already persists event frames incrementally, so progress can be added without replacing the protocol.
- `Engine.Prepare` provides a useful conceptual boundary for durable corpus preparation.
- Pinocchio’s `MergeInferenceSettings(base, profile)` is a concrete reference for correct profile loading.
- The filesystem cache already performs atomic per-entry writes.
- The race detector reproduced a real defect rather than a hypothetical concern.

### What didn't work

The following command failed because concurrent generation goroutines mutate shared usage totals:

```text
GOWORK=off go test -race ./pkg/ragoperators -count=1
```

Representative error:

```text
WARNING: DATA RACE
Read at ... by goroutine ...:
  github.com/go-go-golems/rag-evaluation-system/pkg/ragoperators.addGenerationUsage()
      .../pkg/ragoperators/rank.go:321
  github.com/go-go-golems/rag-evaluation-system/pkg/ragoperators.representationOperator.Execute.func2()
      .../pkg/ragoperators/represent.go:210

Previous write at ... by goroutine ...:
  github.com/go-go-golems/rag-evaluation-system/pkg/ragoperators.addGenerationUsage()
      .../pkg/ragoperators/rank.go:321
```

The test ended with:

```text
--- FAIL: TestRagSol2DeterministicParityFixture
    testing.go:1712: race detected during execution of test
FAIL
```

No repair was attempted in this documentation step; the failure is an acceptance gate for Phase 1.

### What I learned

- The provider profile selects endpoint, credential, API type, and inference defaults, but the generation adapter overwrites the engine with the request model from the RAG manifest.
- A profile slug alone does not prove which model ran.
- `Prepared` is safe for concurrent in-process query execution but is not serializable or restartable.
- Worker events are stored before attempt completion, but the current study CLI hides them behind synchronous subprocess output.
- Generation cache entries reduce repeated provider calls, but embeddings, indexes, reranks, answers, and query completion are not resumed.
- A correct benchmark subset must be derived through canonical services and relevance lineage.

### What was tricky to build

The main difficulty was separating three identities that had been conflated:

1. the logical RAG role such as `generator-primary`;
2. the immutable model manifest used by the study;
3. the host-resolved Geppetto profile containing endpoint, credential, engine, and inference policy.

The code demonstrates that the request manifest remains authoritative for the model. The solution is not to choose one identity source and discard the other. The design requires both and fails preflight if they disagree. It also fingerprints redacted effective settings so reasoning changes cannot silently reuse stale cache entries.

A second difficulty was defining resume honestly. The existing atomic generation cache is useful, but calling it resumability would hide repeated embedding/index/query work. The design therefore introduces two explicit restart boundaries: a durable prepared-corpus bundle and per-query checkpoints.

### What warrants a second pair of eyes

- Whether prepared Bleve indexes should be reopened or rebuilt from persisted embeddings.
- Whether query checkpoints belong in researchctl’s ledger or a RAG-owned checkpoint store.
- The exact redacted effective-settings fingerprint fields.
- Manifest digest verification policy for existing placeholder manifests.
- Event throttling thresholds and ledger volume.
- How OpenAI Responses structured output behaves for `gpt-5-nano-low` through the actual Geppetto adapter.

### What should be done in the future

- Execute the phases in `tasks.md` in order.
- Do not resume RESEARCHCTL-016 until the bounded benchmark and resume gates pass.
- Update this diary after every implementation phase, including exact commands and failures.

### Code review instructions

- Start with the primary design document’s Sections 5–10.
- Inspect `pkg/ragoperators/represent.go:150-215` and `pkg/ragoperators/rank.go:320-329` for the reproduced race.
- Inspect `pkg/ragproviders/geppetto/generation.go:51-64` for profile engine override.
- Inspect `pkg/ragengine/engine.go:93-144` and `pkg/ragengine/prepared.go:13-106` for current in-memory preparation.
- Inspect `researchctl/pkg/lab/processrunner/runner.go:121-167` for incremental frames and terminal completion.
- Validate documentation with:

```bash
docmgr doctor --ticket RESEARCHCTL-019 --stale-after 30
```

### Technical details

Proposed acceptance commands for the first implementation phase:

```bash
GOWORK=off go test ./pkg/ragoperators -count=1
GOWORK=off go test -race ./pkg/ragoperators -count=1
GOWORK=off go test -race ./pkg/ragproviders/... -count=1
GOWORK=off go test -race ./pkg/ragengine -count=1
```

Maximum live-test policy:

- one-document tests: two minutes;
- ten-document tests: four minutes;
- GLM provider concurrency: at most three;
- no full 148-query study until cold/warm/interrupted/resumed evidence is accepted.

## Step 5: First canonical one-document real-provider evidence

Built canonical one- and ten-document TTC envelopes from artifacts resolved by the TTC catalog, rather than handwritten records or judgments. The one-document artifact has corpus digest `sha256:45ee440ab13dd881e4a9e0627bbb3f9eda0cd31d1e41fae9dfc49e9e406609f1`, one judged query (`ttc-expand-001`), and evaluation digest `sha256:482bc5eac4473259b6192777db486c2bbb358a0014d68bf51e8b330abbc9adf6`. The ten-document artifact has nine eligible judged queries.

The first successful one-document execution is laboratory run `run_01KXYBYXVDS7CH8VACNSWWBW6C`. It used the exact profiled GLM configuration with generator concurrency three, returned grounded citations, reranked source evidence, and recorded progress events. Its measured query latency was 2517 ms (answer generation 2242 ms), with MRR/Hit@5/NDCG@5/Recall@5 all 1 for the deliberately bounded one-document case. Provider cost remains `{}` rather than a false zero because the provider did not report cost.

A subsequent execution, `run_01KXYBZR5Q0AG5H69RWMDFFP1G`, completed in 0.12 seconds and emitted `rag.query.progress/v1` state `resumed`; it reused the query checkpoint without provider work. This demonstrates the checkpoint path, but it is **not yet the required clean cold/warm/interrupted/resumed matrix**. The initial cold preparation was contaminated by earlier controlled runner-schema failures while validating the new event type. Keep RESEARCHCTL-016 blocked until a fresh-host matrix and ten-document evidence are captured.

During the run, researchctl rejected the versioned RAG event names because two generic validation layers allowed no `/`. Commit `2336e97` changes both lab export and SQLite observation validation to accept namespaced versioned event types such as `rag.query.progress/v1`, with focused tests. This is necessary for progress events to be durable laboratory observations rather than stderr logs.

## Step 6: Fresh bounded matrix and exact ten-query selection

A fresh host with empty cache and checkpoints supplied clean one-document evidence: cold run `run_01KXYC2QGWCACVBKPMC3XWFRTX` completed in 10.79 seconds (query latency 3930 ms), and warm run `run_01KXYC3AGGDFFD1NSKWPYS2GZM` completed in 0.10 seconds and emitted a `resumed` query event. Both are within the two-minute cap.

The first ten-document selector retained every eligible catalog-order query and consequently produced nine queries. Its fresh cold run `run_01KXYC3TZV9FY78CW5PN1C962D` completed in 233.61 seconds, within the four-minute cap; the warm run completed in 0.89 seconds. Clearing only query checkpoints and enforcing a 12-second timeout produced failed run `run_01KXYCBJSZ2FG7MANMP9JBXMN2`: two completed checkpoints were on disk, query three had started, and the replacement run `run_01KXYCC7T3948Y7GN2FRFFXGGR` emitted `resumed` for those first two queries and completed in 80.61 seconds. This is valid interruption/resume evidence, but it does **not** satisfy the ticket's stricter after-query-three wording.

The selector was then corrected to optimize complete-judgment coverage and enforce exact cardinality. The original large exact subset failed during preparation; a second deterministic exact subset optimized source-text footprint instead, preserving catalog lineage while reducing ten source records to 2,825 bytes. Its corpus digest is `sha256:f94e7040e4522c20c90abef8184a701ef95be8eb8b1b21c398d0641d16678e03` and evaluation digest is `sha256:2eed5bf036b26014489ae19d14336aea4ff2c8c91e06442864830c40aaca95ae`.

The compact subset revealed a separate issue: providers sometimes returned schema-valid answer JSON with an empty citation array. The designed remedy is an explicit `citationFailurePolicy: "abstain"` pipeline setting. It never retries or falls back: it discards the ungrounded generated text and returns a safe abstention. Default behavior remains the preexisting error policy. With the policy, fresh primary-GLM cold run `run_01KXYDXGY04HDCP5CS0QYZVCE3` completed the exact ten-query workload in 119.06 seconds. Warm run `run_01KXYE1C2W8FD21G2YR52QGZD5` completed in 0.20 seconds with all ten queries resumed. A deliberately timed 18-second interruption `run_01KXYE382DC5DE6K0C9K3BWHD8` persisted exactly three completed checkpoints; replacement `run_01KXYE4BHZT0FV8WCGBVCQ0K10` resumed those three and completed in 65.22 seconds. This meets the bounded primary matrix gates and authorizes only the primary GLM candidate study; GPT and Flash remain excluded.
