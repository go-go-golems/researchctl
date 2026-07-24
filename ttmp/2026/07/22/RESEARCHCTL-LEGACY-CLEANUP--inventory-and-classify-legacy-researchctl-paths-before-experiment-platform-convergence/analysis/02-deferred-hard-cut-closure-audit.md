---
Title: Deferred hard-cut closure audit
Ticket: RESEARCHCTL-LEGACY-CLEANUP
Status: complete
Topics: [researchctl, architecture, refactor]
DocType: analysis
Intent: long-term
Summary: Evidence that superseded direct codesign execution and analysis lifecycles were deleted after canonical replacements passed acceptance.
LastUpdated: 2026-07-24
---

# Deferred hard-cut closure audit

## Disposition

The deferred deletion gate is satisfied. Researchctl experiment plans now own cases, factors, replicates, ordering, attempts, resume, and run identity. The generic laboratory owns immutable execution evidence. `researchctl analysis` owns selected-run datasets, unit/missingness-aware reduction, comparisons, confidence intervals, and write-once publication. Scripted TTC acceptance proves these surfaces together through Workflow V3.

## Deleted lifecycle

- `experiments-js/`: prototype scripts that looped over direct simulation and wrote self-asserted reports.
- `examples/jsverbs/codesign.js`: direct execution, sweep, callback, comparison, and artifact verbs.
- `pkg/codesign/compare` and `pkg/codesign/sweeps`: competing cross-run analysis/case scheduling.
- `pkg/codesign/experimentjs/runner.go`: authoring-VM execution and program-manifest side effects.
- Goja `run`, builder `.run()`, artifact writers, summaries, comparisons, reducers, callback devices/policies/metrics, and callback provenance.
- Workbench presets that executed simulations and comparisons in the browser.

## Retained canonical domain

Codesign specification schemas, built-in devices/workloads/policies/metrics, simulator semantics, and the thin laboratory runner remain. `experiment run` is a one-specification convenience command over authoritative laboratory custody, not a second persistence or analysis lifecycle. Descriptor builders now provide only closed authoring, validation, canonical export/hash, and bounded source/config helpers.

## Guards

Active-source searches permit removed names only in explicit deletion documentation and negative API tests. There are no imports of deleted compare/sweep packages, no executable `.run()` call, no script-owned result writer, no callback runtime registry, and no `experiments-js` caller.

## Acceptance evidence

- Focused codesign, command, Goja, and xgoja tests pass.
- Full sequential Go test suite passes after removing stale jsverb/provider expectations.
- GolangCI-Lint passes with zero issues; deletion of the now-unused callback registry was required.
- Workbench typecheck and production build pass; presets return specifications and validation only.
- Generation and TypeScript declaration golden are synchronized.
- Canonical experiment-plan/analysis acceptance and thin scripted TTC acceptance were completed before this hard cut.

## Review

Review the deletion diff by ownership boundary: descriptor-only Goja API, canonical laboratory runner retention, deleted prototype corpus, and Workbench preset behavior. A regression is any new authoring-VM execution, script-owned custody, case scheduler, comparison reducer, or callback runtime that bypasses canonical laboratory/analysis authority.
