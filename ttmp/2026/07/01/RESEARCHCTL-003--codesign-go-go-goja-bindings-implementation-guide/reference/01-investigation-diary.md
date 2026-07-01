---
Title: Investigation diary
Ticket: RESEARCHCTL-003
Status: active
Topics:
    - researchctl
    - cpu-gpu-codesign
    - go-go-goja
    - javascript-bindings
    - implementation-guide
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ../../../../../../../go-go-goja/pkg/replapi/app.go
      Note: Future workbench session facade for codesign-enabled REPL runtimes
    - Path: ../../../../../../../go-go-goja/pkg/replhttp/handler.go
      Note: JSON REPL HTTP API relevant to a future combined workbench
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle/00-readme.md
      Note: Original bundle overview describing the two IDE prototypes and combined workflow
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle/03-combined-codesign-researchctl/lib/codesign-bridge.js
      Note: Reference bridge from run result to persisted manifest
ExternalSources: []
Summary: Chronological diary for designing the codesign go-go-goja native module implementation.
LastUpdated: 2026-07-01T09:42:08.773319165-07:00
WhatFor: Read this before resuming RESEARCHCTL-003 or implementing `pkg/gojamodules/codesign`.
WhenToUse: Use when reviewing why the module API is function-first, why project loading remains restricted, and how the old UI prototypes map to the Go runtime.
---


# Diary

## Goal

Capture the investigation and design work for a new `require("codesign")` go-go-goja native module in `researchctl`. The diary records the prompt context, source material inspected, decisions made, and validation/delivery steps for the RESEARCHCTL-003 implementation guide.

## Step 1: Create Ticket and Design the Codesign Native Module Guide

I created a new docmgr ticket for the codesign go-go-goja bindings and wrote a detailed intern-facing implementation guide. The guide treats the old browser IDEs and JavaScript prototypes as workflow and UX references, while using the current Go `pkg/codesign/*` packages as the execution source of truth.

The central design is a new `pkg/gojamodules/codesign` package that registers `require("codesign")`. The first API should be function-first: validate a run spec, run the deterministic simulator, build manifests, write artifacts, compute config hashes, and summarize metrics. Fluent run builders can be added after the plain object API is stable.

### Prompt Context

**User prompt (verbatim):** "Create a new ticket to implement the go-go-goja bindings for codesign. Use the attached documents / JSX prototypes / specs to work it out, since it's already been designed out.

Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable."

**Assistant interpretation:** Create a new docmgr ticket for implementing `require("codesign")`, inspect the existing prototypes/specs/current code, write a clear intern-facing design and implementation guide, store it in the ticket, and upload the ticket bundle to reMarkable.

**Inferred user intent:** The user wants the next implementation package planned before coding: a precise module contract, architecture boundaries, file-level plan, and validation strategy that connects the old IDE/prototype work to the new Go runtime and future go-go-goja workbench.

**Commit (code):** N/A — documentation/design ticket only in this step.

### What I did

- Created ticket `RESEARCHCTL-003` titled `Codesign go-go-goja bindings implementation guide`.
- Added primary design doc: `design-doc/01-codesign-go-go-goja-bindings-implementation-guide.md`.
- Added this diary: `reference/01-investigation-diary.md`.
- Added source map: `sources/01-source-map.md`.
- Inspected the existing `require("researchctl")` module:
  - `pkg/gojamodules/researchctl/module.go`
  - `pkg/gojamodules/researchctl/builders.go`
  - `pkg/gojamodules/researchctl/testdata/researchctl.d.ts.golden`
- Inspected the project loader boundary:
  - `pkg/research/projectio/load.go`
- Inspected current codesign runtime packages:
  - `pkg/codesign/spec/types.go`
  - `pkg/codesign/registry/types.go`
  - `pkg/codesign/devices/devices.go`
  - `pkg/codesign/policies/policies.go`
  - `pkg/codesign/simulator/simulator.go`
  - `pkg/codesign/artifacts/manifest.go`
  - `pkg/research/experimentrun/bridge.go`
  - `cmd/researchctl/cmds/experiment.go`
- Inspected original zip/prototype references:
  - `sources/codesign-researchctl-bundle/00-readme.md`
  - `03-combined-codesign-researchctl/lib/codesign-bridge.js`
  - `03-combined-codesign-researchctl/runs/exp-001-two-device.run.js`
- Inspected go-go-goja REPL/API files relevant to a future workbench:
  - `go-go-goja/pkg/replapi/app.go`
  - `go-go-goja/pkg/replhttp/handler.go`
  - `go-go-goja/pkg/replsession/types.go`

### Why

- The current Go runtime is complete enough to expose to JavaScript, but only `researchctl` is currently registered as a go-go-goja module.
- The old combined JavaScript prototype already established the desired workflow: run simulation deliberately, persist a small manifest, then let researchctl consume the manifest as evidence.
- A design guide is needed before implementation so the module boundary, error semantics, TypeScript declarations, and runtime safety rules are explicit.

### What worked

- The existing `pkg/gojamodules/researchctl` package provides a direct implementation pattern: `modules.NativeModule`, `modules.TypeScriptDeclarer`, `Loader`, `init()+modules.Register`, and go-go-goja runtime tests.
- The Go codesign runtime already has clean package boundaries. The binding can remain thin and should not duplicate simulation logic.
- The old IDEs are useful as UX references even though they are not React/JSX applications and should not be treated as the runtime source of truth.

### What didn't work

- There is no existing `pkg/gojamodules/codesign` package.
- There is no machine-readable replapi OpenAPI spec yet; the relevant contracts are Go DTOs and HTTP handlers.
- The attached prototype bundle does not contain React/JSX source files; it contains self-contained HTML/JavaScript IDE prototypes using CodeMirror and Chart.js. The design guide therefore describes concepts from those prototypes rather than a JSX port.

### What I learned

- The safest initial API is a plain object function API. It maps directly onto `codesignspec.RunSpec` and current Go results.
- Fluent run builders are useful for notebook ergonomics, but they should be a second phase because they increase API surface.
- `codesign` must not be enabled in `.js` project-file loading by default. Otherwise loading a project could run simulations or write artifacts.

### What was tricky to build

- The module needs two different runtime profiles. Project loading should remain restricted to `researchctl`, but a future workbench/notebook runtime should enable both `researchctl` and `codesign`.
- `RunResult` conversion requires care. Returning Go-backed structs from `codesign.run` is simple; accepting arbitrary plain-object run results back into `manifest` or `writeArtifacts` is a separate compatibility choice that should be tested explicitly if implemented.
- Artifact writing is a host filesystem side effect. The module should be treated as a deliberate capability, not a universally safe module.

### What warrants a second pair of eyes

- Review whether `manifest` and `writeArtifacts` should accept only Go-backed `RunResult` values or support plain-object round trips.
- Review whether the first implementation should include fluent builders or defer them until after the function API is merged.
- Review whether a future `researchctl.experiment.importManifestPlan` helper belongs in the `researchctl` module, the `codesign` module, or a separate combined module.

### What should be done in the future

- Implement `pkg/gojamodules/codesign` following the guide.
- Add runtime integration tests for `require("codesign")`.
- Add TypeScript declarations and golden tests.
- Add combined examples using `require("researchctl")` and `require("codesign")` in an explicit workbench/jsverbs runtime.

### Code review instructions

- Start with `design-doc/01-codesign-go-go-goja-bindings-implementation-guide.md`.
- Cross-check the proposed module registration pattern against `pkg/gojamodules/researchctl/module.go`.
- Cross-check proposed runtime behavior against `pkg/codesign/simulator/simulator.go` and `pkg/codesign/artifacts/manifest.go`.
- Cross-check bridge semantics against `pkg/research/experimentrun/bridge.go` and the original `lib/codesign-bridge.js` prototype.

### Technical details

Recommended first validation commands for the future implementation:

```bash
GOWORK=off go test ./pkg/gojamodules/codesign -count=1
GOWORK=off go test ./pkg/codesign/... ./pkg/gojamodules/... -count=1
GOWORK=off go test ./... -count=1
make logcopter-generate
make logcopter-check
make lint
```
