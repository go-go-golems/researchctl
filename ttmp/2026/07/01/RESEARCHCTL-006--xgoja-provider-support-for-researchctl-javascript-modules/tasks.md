---
Title: Tasks
Ticket: RESEARCHCTL-006
Status: active
Topics:
    - researchctl
    - go-go-goja
    - xgoja
    - javascript-bindings
    - implementation-guide
DocType: tasks
Intent: active
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: Implementation checklist for xgoja provider support for researchctl JavaScript modules.
LastUpdated: 2026-07-01T12:39:16.384843705-07:00
WhatFor: Track implementation phases for xgoja provider packaging.
WhenToUse: Use when implementing or reviewing RESEARCHCTL-006.
---

# Tasks

## Phase 1 — Provider package foundation

- [x] Create `pkg/xgoja/providers/researchctl/doc.go` or equivalent package documentation.
- [x] Create `pkg/xgoja/providers/researchctl/researchctl.go` with `const PackageID = "researchctl"`.
- [x] Blank-import `pkg/gojamodules/researchctl` and `pkg/gojamodules/codesign` so their `init()` registrations run.
- [x] Wrap both native modules as `providerapi.Module` entries using `modules.GetModule`.
- [x] Preserve `modules.TypeScriptDeclarer` descriptors in `providerapi.Module.TypeScript`.
- [x] Add clear errors if a module name is missing from the global module registry.

## Phase 2 — Provider help source and documentation packaging

- [x] Decide whether provider help docs live in `pkg/xgoja/providers/researchctl/doc` or a shared importable docs package.
- [x] Add provider-local Glazed help docs for the two runtime modules, or expose a safe shared FS from a non-`cmd` package.
- [x] Register a `providerapi.HelpSource` named `runtime-api`.
- [x] Ensure generated xgoja binaries can display the researchctl/codesign JS API docs when the help source is selected.

## Phase 3 — xgoja example spec and runnable source set

- [x] Add `examples/xgoja/researchctl-jsverbs/xgoja.yaml`.
- [x] Select provider `researchctl` and runtime modules `researchctl` and `codesign`.
- [x] Add a `jsverbs` source set pointing at `examples/jsverbs`.
- [x] Add built-in commands for `run`, `repl`, and `jsverbs`.
- [x] Add artifacts for binary output and optional TypeScript declarations.
- [x] Document example commands in `examples/xgoja/researchctl-jsverbs/README.md`.

## Phase 4 — Tests

- [x] Add provider registration tests verifying package ID, module resolution, descriptions, and TypeScript descriptors.
- [x] Add module factory tests that call `NewModuleFactory` and execute `require("researchctl")` and `require("codesign")` through goja.
- [x] Add example-spec tests or scripts for `xgoja doctor -f examples/xgoja/researchctl-jsverbs/xgoja.yaml`.
- [x] Add optional `xgoja gen-dts` validation if the local xgoja version is available in CI.

## Phase 5 — Safety boundary and docs

- [x] Document that project loading remains restricted to `require("researchctl")`.
- [x] Document that xgoja-generated workbench binaries may choose both modules explicitly.
- [x] Update README and Glazed help docs with xgoja usage examples.
- [x] Add decision records for provider package ID, docs packaging, and safe/runtime module boundaries.

## Phase 6 — Final validation and delivery

- [x] Run `GOWORK=off go test ./pkg/xgoja/providers/researchctl ./pkg/gojamodules/... -count=1`.
- [x] Run `GOWORK=off go test ./... -count=1`.
- [x] Run `make logcopter-check` and `make lint`.
- [x] Run `xgoja doctor -f examples/xgoja/researchctl-jsverbs/xgoja.yaml`.
- [x] Run `xgoja gen-dts -f examples/xgoja/researchctl-jsverbs/xgoja.yaml --out /tmp/researchctl-xgoja.d.ts` if supported.
- [x] Update diary, changelog, and related files.
- [ ] Upload final ticket bundle to reMarkable if requested.
