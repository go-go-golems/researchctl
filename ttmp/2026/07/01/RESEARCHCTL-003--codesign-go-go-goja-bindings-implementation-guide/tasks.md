# Tasks

## Ticket setup and source review

- [x] Create RESEARCHCTL-003 ticket workspace.
- [x] Add primary design document.
- [x] Add investigation diary.
- [x] Create source map for attached documents, IDE prototypes, bridge prototypes, current Go runtime, and go-go-goja REPL/module references.
- [x] Inspect existing `require("researchctl")` module implementation.
- [x] Inspect current `pkg/codesign/*` runtime implementation.
- [x] Inspect original zip package IDE/prototype structure.
- [x] Inspect go-go-goja `replapi`, `replhttp`, and `replsession` APIs relevant to future workbench runtimes.

## Design guide

- [x] Explain the problem and current state for a new intern.
- [x] Define the proposed JavaScript API for `require("codesign")`.
- [x] Correct the API to preserve the original `createResearch().app(...)` fluent prototype shape as the primary API.
- [x] Define TypeScript-facing data types and function signatures.
- [x] Explain runtime boundaries and security constraints.
- [x] Explain why project-file loading should stay restricted to `researchctl`.
- [x] Provide Go package layout and implementation pseudocode.
- [x] Provide test strategy and validation checklist.
- [x] Add decision records for major API choices.
- [x] Add open questions and future workbench considerations.

- [x] Add revised no-compatibility composable fluent builder API examples.
- [x] Update primary guide to point to `runSpec(name)` plus `.use(fragment)` grammar.
- [x] Integrate requested API extensions from `03-requested-codesign-api-extensions.md` into the composable grammar design.
- [x] Add examples for workload generators, sweeps, comparison metrics, device families, JS callbacks, and aggregate artifacts.

## Bookkeeping and delivery

- [x] Relate key files through docmgr.
- [x] Update changelog.
- [x] Run `docmgr doctor --ticket RESEARCHCTL-003 --stale-after 30`.
- [x] Upload ticket bundle to reMarkable.
- [x] Commit ticket docs.
- [x] Push branch.
