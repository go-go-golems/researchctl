---
Title: Investigation diary
Ticket: RESEARCHCTL-LEGACY-CLEANUP
Status: active
Topics:
    - researchctl
    - architecture
    - refactor
    - implementation-guide
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: ""
LastUpdated: 2026-07-22T21:37:42.275018508-04:00
WhatFor: ""
WhenToUse: ""
---

# Investigation diary

## Goal

Inventory and classify legacy paths in Researchctl under the `EXPERIMENT-PLATFORM-CONVERGENCE` umbrella, without deleting code during this investigation tranche.

## Step 1: Create the cleanup workstream

This step created a repository-local cleanup ticket with a ten-item task list. The three cleanup tickets separate repository ownership while sharing one classification vocabulary and one umbrella.

The stopping condition is explicit: identify canonical code, immediate safe removals, and deferred removals with named replacement gates; document and commit the result; do not execute deletion yet.

### Prompt Context

**User prompt (verbatim):** "Ok, create a separate ticket for the cleanup, and a detailed list of tasks. Then, start working on the cleanup, keep a detaile ddiary as you work.

Once you have identified what can immediately be removed, what should bre placed later on and how, stop. Make sure to keep a detailed document about the cleanup in each repositories respective ticket, and cross link all the files and tickets so that we don't forget we are working under a common umbrella down the road.

commit at appropriat eintervals."

**Assistant interpretation:** Create one cleanup ticket per repository, audit active and legacy paths, cross-link everything, commit at useful milestones, and stop after disposition planning.

**Inferred user intent:** Reduce architecture work before adding capabilities, while avoiding blind deletion and preserving a durable shared plan.

### What I did
- Created `RESEARCHCTL-LEGACY-CLEANUP` and a detailed task list.
- Linked the workstream conceptually to `EXPERIMENT-PLATFORM-CONVERGENCE` and the two sibling cleanup tickets.
- Defined retain, remove-now, and remove-after-replacement classifications.

### Why
- Cleanup decisions need repository-local evidence and ownership.
- A shared umbrella prevents three independent cleanup efforts from producing incompatible boundaries.

### What worked
- Docmgr created the ticket, primary cleanup document, diary, tasks, index, and changelog.

### What didn't work
- N/A in ticket setup.

### What I learned
- The cleanup stage needs an explicit stop before deletion so classification can be reviewed.

### What was tricky to build
- “Legacy” cannot mean merely old. The ticket therefore requires active-reference and replacement evidence for every disposition.

### What warrants a second pair of eyes
- Review the eventual remove-now list before destructive work begins.

### What should be done in the future
- Complete the source inventory and disposition report, then pause for review.

### Code review instructions
- Start with `tasks.md`, then read the cleanup inventory document and later diary steps.

### Technical details
- Umbrella: `EXPERIMENT-PLATFORM-CONVERGENCE`.
- Siblings: `RESEARCHCTL-LEGACY-CLEANUP`, `SCRAPER-LEGACY-CLEANUP`, `RAG-EVAL-LEGACY-CLEANUP`.

## Step 2: Map Researchctl active and prototype paths

This step traced root command registration, experiment commands, generic laboratory packages, codesign imports, Workbench endpoints, direct JavaScript execution APIs, examples, and documentation. The audit found a compact immediately removable graph-patch prototype and a much larger direct codesign execution surface that must wait for experiment plans.

The generic laboratory is already the canonical foundation. Cleanup should not disturb its specification/run/attempt/artifact contracts.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Determine exact Researchctl deletion boundaries and stop before deleting.

**Inferred user intent:** Begin convergence by removing obsolete lifecycle paths without weakening the valid domain-neutral laboratory.

### What I did
- Inspected `cmd/researchctl/cmds/root.go` and `experiment.go` command registration.
- Searched active source/docs for `legacy`, `import-manifest`, `PlanManifestImport`, direct `.run()`, and YAML artifact APIs.
- Read `pkg/research/experimentrun/bridge.go` and the Workbench route.
- Counted package sizes and direct API consumers.
- Ran `GOWORK=off go test ./... -count=1`; all packages passed.
- Created the retain/remove-now/remove-later disposition table.

### Why
- A package name alone cannot establish whether code is dead; commands, Workbench routes, examples, and tests must agree.

### What worked
- README documentation explicitly identifies `import-manifest` as an older cleanup-phase command.
- Search showed the graph-patch bridge has only command and Workbench consumers.
- Laboratory execution and generic run import do not depend on the bridge.

### What didn't work
- The first staging check failed because generated ticket Markdown had trailing whitespace from the verbatim multiline prompt and extra blank lines at EOF:
  - `reference/01-investigation-diary.md:35: trailing whitespace.`
  - `analysis/01-researchctl-legacy-cleanup-inventory-and-disposition-plan.md:20: new blank line at EOF.`
- I normalized Markdown line endings and the next commit passed.

### What I learned
- `experiment import-manifest` is safe to remove immediately.
- Direct codesign `.run()` is not: it is used throughout `experiments-js` and must wait for plan and analysis replacements.

### What was tricky to build
- Codesign is both a valid domain and the source of legacy lifecycle APIs. The report separates simulation semantics to retain from direct execution/custody behavior to remove later.

### What warrants a second pair of eyes
- Confirm no operator uses the Workbench import-manifest-plan endpoint outside the repository.
- Review whether any codesign artifact helpers remain useful as pure serialization after direct execution disappears.

### What should be done in the future
- Review the immediate tranche, then delete the command, bridge package, Workbench endpoint, tests, and active documentation in one focused commit.

### Code review instructions
- Start at `cmd/researchctl/cmds/experiment.go:19-130`.
- Follow `PlanManifestImport` into `pkg/research/experimentrun/bridge.go` and Workbench registration.
- Run the full test suite and an `rg` guard after deletion.

### Technical details
- Baseline tests: all passing.
- Setup commit: `a9904209d5af220ca41159f6b53d7457b59d6ff4`.

## Step 3: Validate, commit, and stop before deletion

The inventory document, detailed task state, related-file evidence, and cross-ticket navigation were validated and committed. This is the requested stopping point: disposition is complete, but no removal tranche has been executed.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Stop after classification and leave destructive tasks open for review.

**Inferred user intent:** Make deletion a deliberate reviewed follow-up rather than an uninterrupted audit-and-delete operation.

**Commit (code):** `a7561405d4a80e7ba3fed8b4dbfd0fee91b3da13` — cleanup inventory and classification documentation.

### What I did
- Checked the first seven inventory/classification tasks.
- Left review, immediate deletion, and deferred hard-cut tasks open.
- Ran docmgr doctor successfully.
- Cross-linked the cleanup report to key source files, the umbrella, sibling cleanup tickets, and replacement tickets.

### Why
- The remove-now list needs review before destructive edits.

### What worked
- Docmgr validation passed.
- Baseline test result: all packages passed.

### What didn't work
- No additional failure beyond those recorded in Step 2.

### What I learned
- Repository-local classifications can share one common umbrella without hiding different readiness levels.

### What was tricky to build
- The stopping point had to preserve enough evidence for a later agent to execute cleanup without rerunning the entire investigation. File references, deletion gates, exact commands, and open tasks provide that continuation state.

### What warrants a second pair of eyes
- Approve the remove-now table and any stated assumption about external users or disposable state.

### What should be done in the future
- After review, check the review task, execute only the immediate tranche, run validation, and commit it separately. Deferred paths remain until their named replacement tickets pass.

### Code review instructions
- Read the report's executive summary, immediate removal section, deferred removal section, and review checklist.
- Confirm tasks 8–10 remain open.

### Technical details
- Ticket: `RESEARCHCTL-LEGACY-CLEANUP`.
- Stop condition reached: classification complete; deletion not started.

## Step 4: Execute the approved Researchctl removal tranche

The user approved all three remove-now tables. I removed the dry-run manifest import command, graph-patch package, Workbench route, tests, golden patch, and stale active documentation.

### What I did
- Removed command registration and `NewExperimentImportManifestCommand`.
- Deleted `pkg/research/experimentrun/`.
- Removed the Workbench request DTO, route, and handler.
- Removed command and route tests that existed only for the prototype.
- Rewrote the CLI tutorial to describe native laboratory evidence custody.
- Committed as `2384a949cca75368e3ae4dd279da622311faabf5`.

### Validation and failure trace
- Focused tests passed.
- Full `GOWORK=off go test ./... -count=1` passed.
- `make build` passed.
- The first parallel `make lint` attempt failed with `parallel golangci-lint is running` because three repositories invoked golangci-lint concurrently. This was tooling lock contention, not a source failure. I reran it sequentially; it passed with zero issues.
- Removal search returned no active references.

### Review guidance
Review the deletion commit, then compare `experiment --help` and Workbench route registration. Deferred direct codesign APIs were not touched.

## Step 5: Execute the deferred codesign lifecycle hard cut

The replacement gates passed: generic experiment plans, reproducible analysis, Workflow V3 execution, and the thin scripted TTC study all have committed acceptance evidence. I therefore removed the deferred direct CPU/GPU codesign lifecycle while preserving descriptor authoring and the canonical laboratory runner.

### Prompt Context

**User prompt (verbatim):** "Ok, continue working through the tickets until completion. Use a goal."

**Assistant interpretation:** Continue the accepted dependency chain without stopping at plans; delete deferred legacy only after its named replacements have passed.

**Inferred user intent:** Reach one experiment and workflow architecture with no aliases or duplicate lifecycle ownership.

### What I did and why

- Deleted `experiments-js`, the codesign jsverbs corpus, compare/sweep packages, and the authoring-VM experiment runner because they scheduled cases, executed simulations, wrote evidence, or reduced runs outside canonical owners.
- Reduced `require("codesign")` to pure descriptor builders, validation, export/hash, YAML input, bounded context, and source registration.
- Removed callbacks. They were executable only in the deleted in-VM registry; the retained laboratory runner deliberately creates the closed built-in registry, so retaining callback descriptor methods would produce specifications that authoritative execution could not honor.
- Replaced Workbench execution/comparison presets with descriptor/factor variants.
- Rewrote active help and examples around `experiment run`, `run-plan`, and `analysis run`.
- Added negative API tests proving removed lifecycle exports are undefined.

### Failure trace and resolution

1. Focused builder test panicked with `interface conversion: interface {} is nil, not []interface {}` because Goja omitted an empty `issues` field. I changed the assertion to accept an absent or empty array.
2. Full tests failed because jsverb scanner tests still required deleted codesign verbs and xgoja expected `codesign.run` to be a function. I changed these to test the retained research verbs and explicitly expect `codesign.run` to be undefined.
3. Lint reported 15 unused callback registry symbols after direct execution disappeared. This exposed a real false contract: authoritative lab execution supports built-ins, not those callbacks. I deleted callback builders, registration, runtime code, declaration entries, and obsolete program-manifest custody.
4. The TypeScript golden test reported `dts mismatch`; I regenerated the golden from the descriptor-only declaration.

### Validation and review guidance

Focused tests, the full sequential suite, frontend typecheck/build, and lint passed. Search guards show removed lifecycle names only in deletion docs and negative tests. Review `pkg/gojamodules/codesign` first, then the deleted `experiments-js` tree, retained `pkg/codesign/labrunner`, Workbench presets, and `analysis/02-deferred-hard-cut-closure-audit.md`.

### Future guard

Do not restore direct `.run()`, callback execution, script-owned artifacts, sweeps, or comparisons. Add domain semantics to closed codesign specs/built-ins; add scientific matrices to experiment plans; add cross-run statistics to `researchctl analysis`.
