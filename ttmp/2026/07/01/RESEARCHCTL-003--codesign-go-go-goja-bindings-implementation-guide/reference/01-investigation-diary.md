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
    - Path: cmd/researchctl/doc/codesign-js-api-reference.md
      Note: Glazed API reference for codesign JS module
    - Path: cmd/researchctl/doc/codesign-js-user-guide.md
      Note: Glazed user guide for codesign JS module
    - Path: cmd/researchctl/doc/researchctl-js-api-reference.md
      Note: Glazed API reference for researchctl JS module
    - Path: cmd/researchctl/doc/researchctl-js-user-guide.md
      Note: Glazed user guide for researchctl JS module
    - Path: examples/codesign/sweeps/offload-speed-sweep.yaml
      Note: Sweep example and smoke-test fixture
    - Path: examples/jsverbs/README.md
      Note: Runnable command catalog for both JavaScript APIs
    - Path: examples/jsverbs/codesign.js
      Note: Executable jsverbs examples for the codesign JavaScript API
    - Path: examples/jsverbs/research.js
      Note: Executable jsverbs examples for the researchctl JavaScript API
    - Path: pkg/codesign/compare/compare.go
      Note: Sweep comparison and reduction helpers
    - Path: pkg/codesign/devicefamilies/families.go
      Note: Device-family presets
    - Path: pkg/codesign/sweeps/sweeps.go
      Note: Sweep expansion and execution
    - Path: pkg/codesign/workloads/workloads.go
      Note: Built-in workload registry implementations
    - Path: pkg/gojamodules/codesign/api.go
      Note: Phase 1 service functions for run
    - Path: pkg/gojamodules/codesign/builders.go
      Note: Phase 1 fluent builder grammar
    - Path: pkg/gojamodules/codesign/callbacks.go
      Note: JavaScript callback device/policy/metric runtime bridge
    - Path: pkg/gojamodules/codesign/convert.go
      Note: Phase 1 JavaScript-to-Go conversion helpers
    - Path: pkg/gojamodules/codesign/module.go
      Note: Phase 1 native module registration and exports
    - Path: pkg/gojamodules/codesign/module_test.go
      Note: Phase 1 go-go-goja runtime integration tests
    - Path: pkg/gojamodules/researchctl/jsverbs_test.go
      Note: Scan and runtime coverage for the executable jsverbs examples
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

## Step 2: Correct the Binding Design to Match the Original Fluent API

I revisited the original codesign prototype API after the mismatch was pointed out. The earlier guide made the plain-object function API primary and treated fluent builders as a later enhancement. That does not match the prototype contract closely enough. The original `@codesign/core` style is centered on `createResearch().app(...)`, plugin declarations, callback-based topology/workload builders, and an app-level `run()` method.

I updated the design guide so the fluent API is now the primary JavaScript authoring API, backed by lower-level object functions for direct `CodesignRun` values. This preserves the old notebook/IDE ergonomics while still using the Go runtime as the implementation source of truth.

### Prompt Context

**User prompt (verbatim):** "this doesn't match the original JSX API, no?"

**Assistant interpretation:** The proposed `codesign` binding API should be checked against the original prototype API and corrected if the design guide drifted from it.

**Inferred user intent:** The user wants the future go-go-goja bindings to preserve the already-designed JavaScript authoring surface rather than inventing a different low-level-only API.

**Commit (code):** N/A — documentation correction step.

### What I did

- Re-read `01-codesign-bench-ide/core.js` and `03-combined-codesign-researchctl/fake-modules/codesign-core.js`.
- Confirmed the original API shape:
  - `codesign.createResearch()`
  - `.app(name)`
  - `.use(codesign.simpleSimPlugin())`
  - `.use(codesign.defaultMetricsPlugin())`
  - `.topology(t => t.simpleCpu(...))`
  - `.workload(w => { w.fixed(...); w.stage(...); })`
  - `.policy("min_finish_time")`
  - `.metric("latency_p95", "latency_p95")`
  - `.run()`
- Updated the design guide to make this fluent API primary.
- Kept the plain-object API as a lower-level service layer, not the replacement API.
- Updated the TypeScript API sketch and decision record.

### Why

- The original prototype was already designed around builder ergonomics. A function-only API would be easier to implement but would lose compatibility with the existing examples and user expectations.

### What worked

- The Go runtime can still remain the source of truth. The builder layer only has to construct `codesignspec.RunSpec` and delegate to the same run/manifest/artifact functions.

### What didn't work

- The previous design phrasing incorrectly implied builders could be deferred. That was too far from the original prototype API.

### What I learned

- “JSX prototype” in the prompt should be read as “the original JavaScript-facing prototype API,” not as React component source. The implementation should preserve the API shape even though the old bundle is vanilla HTML/JS.

### What was tricky to build

- The corrected design needs two layers without duplicating semantics: fluent authoring API on top, object/spec API below. The guide now states that both should call the same Go service operations.

### What warrants a second pair of eyes

- Review exact plugin names and builder method names before implementation. The guide now lists the obvious prototype-compatible names, but implementation should verify every old example.

### What should be done in the future

- Add a compatibility test that ports `runs/exp-001-two-device.run.js` nearly verbatim to `require("codesign")` and expects the same metrics.

### Code review instructions

- Compare the updated API section in the design doc against `sources/codesign-researchctl-bundle/01-codesign-bench-ide/core.js` and `03-combined-codesign-researchctl/runs/exp-001-two-device.run.js`.

### Technical details

The target compatibility example is:

```javascript
const codesign = require("codesign");
const sim = codesign.createResearch().app("two-device")
  .use(codesign.simpleSimPlugin())
  .use(codesign.defaultMetricsPlugin())
  .topology(t => { t.simpleCpu("cpu0", { speed: 1 }); t.simpleAccelerator("accel0", { speed: 10, setupNs: 500 }); })
  .workload(w => { w.fixed({ count: 100, interarrivalNs: 100 }); w.stage("infer", { computeUnits: 10000, supportedDevices: ["cpu0", "accel0"] }); })
  .policy("min_finish_time")
  .metric("latency_p95", "latency_p95")
  .metric("tasks_by_device", "tasks_by_device");
const result = sim.run({ runId: "run-test" });
```

## Step 3: Redesign Around a Better Composable Fluent Grammar

I revised the API design again after the clarification that exact compatibility is not required. The goal is now to keep the important property of the original work — a JavaScript fluent builder with scoped lambdas — while improving the grammar for composition, testing, and future workbench use.

The revised target is `codesign.runSpec(name)` plus nested builders and `.use(fragment)`. Fragments are ordinary JavaScript functions that receive a builder and add topology, workload, metrics, or root-level settings. This preserves the authoring feel of the prototype without carrying over prototype-specific fake plugin concepts.

### Prompt Context

**User prompt (verbatim):** "yes, we want a JS fluent builder pattern (composable and customizable base grammar + lambdas)

potentially improve the original approach. try again and give me a bunch of examples."

**User prompt (verbatim):** "no need for compatibility."

**Assistant interpretation:** Redesign the `codesign` JavaScript API as a better fluent builder grammar, not an exact compatibility layer for the original prototype, and provide many concrete examples.

**Inferred user intent:** The user wants the binding design to prioritize a composable JavaScript grammar that works well in notebooks/workbench scripts and can improve on the original prototype.

**Commit (code):** N/A — documentation/design correction step.

### What I did

- Added `design-doc/02-composable-fluent-builder-api-examples.md`.
- Updated the primary guide to point to the revised no-compatibility API target.
- Changed the key decision record from exact fluent compatibility to a cleaner composable fluent API.
- Proposed `codesign.runSpec(name)` as the primary builder constructor.
- Proposed `.topology(t => ...)`, `.workload(w => ...)`, `.metrics(m => ...)`, and `.use(fragment)` as the core lambda/composition model.
- Added examples for:
  - CPU-only smoke runs
  - two-device break-even runs
  - reusable topology fragments
  - reusable workload factories
  - policy comparison
  - compute-size sweeps
  - hardware-ladder spec families
  - manifest production
  - combined `researchctl` + `codesign` notebook cells
  - custom metric declarations

### Why

- The original API had good ergonomics but was designed as a browser prototype. The production module can keep the fluent/lambda style while making composition explicit and regular.
- `.use(fragment)` with plain JavaScript functions gives users customization without requiring a JS runtime plugin system in the first implementation.

### What worked

- The revised API compiles naturally to `codesignspec.RunSpec`.
- The service functions (`run`, `validateRun`, `manifest`, `writeArtifacts`) remain available and can be shared by builders and plain-object callers.

### What didn't work

- Exact compatibility is now intentionally not the goal. The previous correction toward exact `createResearch().app(...)` compatibility is superseded by the new design.

### What I learned

- The important durable requirement is not the original method names. It is the authoring model: fluent builders, lambdas for scoped construction, and composable fragments.

### What was tricky to build

- The design has to avoid creating a premature plugin runtime. Fragments solve most reuse needs by composing specs, while custom device/policy/metric implementations can remain a later phase.

### What warrants a second pair of eyes

- Review whether `runSpec(name)` is the right root name or whether `experimentRun(name)` would be clearer.
- Review whether `.use(fragment)` should be accepted on all nested builders or only the root builder.

### What should be done in the future

- Implement the builder API first, backed by the service functions.
- Add examples as executable go-go-goja integration tests.

### Code review instructions

- Start with `design-doc/02-composable-fluent-builder-api-examples.md`.
- Treat it as the current API target for implementation.
- Use `design-doc/01-codesign-go-go-goja-bindings-implementation-guide.md` for background and runtime boundaries.

### Technical details

The new target shape is:

```javascript
const run = codesign.runSpec("two-device break-even")
  .experiment("EXP-001")
  .backend("cpu-sim")
  .topology(t => t.cpu("cpu0", { speed: 1 }).accelerator("accel0", { speed: 10, setupNs: 500 }))
  .workload(w => w.fixed({ count: 100, interarrivalNs: 100 }).stage("infer", { computeUnits: 10000, supportedDevices: ["cpu0", "accel0"] }))
  .policy("min_finish_time")
  .metrics(m => m.latencyP95().tasksByDevice());

const result = codesign.run(run, { runId: "run-test" });
```

## Step 4: Integrate Requested Codesign API Extensions

I integrated the requested extension document into the current composable builder design. The important change is that the fluent grammar is no longer only a single-run authoring API. It now has explicit design space for workload generators, sweep specifications, comparison metrics, richer device families, JavaScript callback registrations, aggregate artifacts, and research lifecycle updates.

The integration keeps the same principle as the previous design: builders describe specifications and experiment families; service functions execute or materialize those specifications explicitly. The new extension examples show how `runSpec(name)` and `.use(fragment)` can scale from a small two-device run to sweeps, hardware-ladder families, notebook-defined callback devices, and aggregate manifests.

### Prompt Context

**User prompt (verbatim):** "Integrate /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/design-doc/03-requested-codesign-api-extensions.md"

**User prompt (verbatim):** "into your design"

**Assistant interpretation:** Merge the requirements from the requested extension document into the current RESEARCHCTL-003 builder/API design rather than leaving it as a standalone list.

**Inferred user intent:** The user wants the implementation guide to reflect the full desired API surface: not just the current fixed workload simulator binding, but the broader research API for sweeps, device models, JS callbacks, and artifact aggregation.

**Commit (code):** N/A — documentation integration step.

### What I did

- Read `design-doc/03-requested-codesign-api-extensions.md` completely.
- Added an integrated extension section to `design-doc/02-composable-fluent-builder-api-examples.md`.
- Updated `design-doc/01-codesign-go-go-goja-bindings-implementation-guide.md` to reference the integrated extension set.
- Added API sketches and examples for:
  - pluggable workload generators: `fixed`, `poisson`, `bursty`, `trace`, `openLoop`, `closedLoop`, and generic `type`.
  - `sweepSpec(name)` and aggregate sweep manifests.
  - comparison metrics: `deltaVsBaseline`, `crossoverPoint`, `regime`, and `ratio`.
  - device family builder helpers: `multiSlot`, `accessPatternDevice`, `divergenceDevice`, and `pipelinedDevice`.
  - JavaScript callback registrations: `registerDevice`, `registerPolicy`, and `registerMetric`.
  - sweep artifact and provenance shapes.
- Added revised implementation phasing so the extension dependencies are visible.

### Why

- The requested extension document defines the research capabilities that the builder grammar must grow into. If those requirements remain separate, implementers may build a narrow single-run binding that is hard to extend.
- Integrating them now keeps the initial API names and structure extension-ready.

### What worked

- The existing composable grammar adapts well to the extension set. Workload generators fit under `WorkloadBuilder`; sweeps fit as a separate `SweepBuilder`; device families fit under `TopologyBuilder`; JavaScript callbacks fit as runtime registration functions.

### What didn't work

- Nothing failed technically. The main design correction is conceptual: the single-run grammar is only phase 1, not the final API boundary.

### What I learned

- Sweeps are the key abstraction that turns shell loops into research artifacts. They need their own spec and aggregate manifest rather than being modeled only as arrays of runs in user JavaScript.
- JavaScript callback devices/policies/metrics are qualitatively different from builder fragments. Fragments compose specs; callbacks extend runtime behavior and require goja runtime ownership design.

### What was tricky to build

- The extension list mixes immediate binding concerns with simulator-core changes. I kept the JavaScript surface visible while making the implementation phases explicit so the first PR does not have to solve workloads, sweeps, device families, callbacks, and graph lifecycle updates all at once.

### What warrants a second pair of eyes

- Review the exact names for workload methods (`openLoop` vs `open-loop`, `closedLoop` vs `closed-loop`) before TypeScript declarations are generated.
- Review whether `sweepSpec(name)` belongs in the `codesign` module root or under an `experiments` namespace.
- Review callback registration safety before implementing JS-defined devices or policies.

### What should be done in the future

- Implement the phase 1 single-run builder first, but keep the TypeScript/API design compatible with future workload and sweep builders.
- Create follow-up implementation tickets for workload registry, sweep manifests, device families, and JS callback runtime once the base binding is merged.

### Code review instructions

- Start with `design-doc/03-requested-codesign-api-extensions.md` to understand the raw requested capabilities.
- Then read the integrated section in `design-doc/02-composable-fluent-builder-api-examples.md` to see how those capabilities map onto the builder grammar.
- Finally read the updated executive summary and implementation phasing in `design-doc/01-codesign-go-go-goja-bindings-implementation-guide.md`.

### Technical details

The revised extension-ready top-level API includes:

```typescript
runSpec(name): RunSpecBuilder
sweepSpec(name): SweepBuilder
run(input, options?): RunResult
sweep(input, options?): SweepResult
registerDevice(type, callbacks): void
registerPolicy(type, callbacks): void
registerMetric(type, callbacks): void
```

## Step 5: Add Retroactive Script Provenance

I added ticket-local scripts under the RESEARCHCTL-003 `scripts/` directory so the investigation, docmgr, upload, and Phase 1 implementation workflow is trackable from the ticket workspace. This was done retroactively because the first design and implementation steps used inline shell/Python commands rather than persisted scripts.

The scripts are not all meant to be replayed blindly. Some record one-time creation commands for an already-existing ticket; others are reusable validation or source-review scripts. The important point is that future reviewers can see which command shapes were used and where to continue.

### Prompt Context

**User prompt (verbatim):** "store scripts in the scripts/ folder of the ticket so that we can track your steps."

**User prompt (verbatim):** "(retroactively too)"

**Assistant interpretation:** Persist the ad-hoc command sequences and implementation workflow scripts inside the ticket's `scripts/` directory, including scripts representing earlier steps that were originally executed inline.

**Inferred user intent:** The user wants implementation work to be auditable and resumable through tracked ticket scripts rather than only terminal history.

**Commit (code):** N/A — ticket workflow/script provenance step.

### What I did

- Added `scripts/01-create-ticket-and-docs.sh` for the original docmgr ticket/doc creation commands.
- Added `scripts/02-source-review-commands.sh` for the source inspection commands used to examine the current Go runtime, old prototype bundle, and go-go-goja REPL APIs.
- Added `scripts/03-docmgr-bookkeeping-and-upload.sh` for the doctor/upload pattern used after design updates.
- Added `scripts/04-phase1-create-codesign-module-files.sh` to record the Phase 1 file set and validation commands for the current module implementation step.
- Added `scripts/05-phase1-validation.sh` as the focused Phase 1 validation runner.

### Why

- The ticket should contain executable or inspectable traces of non-trivial workflow steps.
- Persisted scripts make it easier to review and continue the work after context compaction.

### What worked

- The scripts directory now captures both retroactive design/bookkeeping steps and the current Phase 1 implementation validation path.

### What didn't work

- The earliest commands were not originally authored as standalone scripts, so the retroactive scripts record command patterns and provenance rather than being a perfect replay log of every prior tool call.

### What I learned

- For the remaining implementation phases, scripts should be created before or during the work, not reconstructed afterward.

### What was tricky to build

- Some commands are intentionally one-time operations, such as `docmgr ticket create-ticket`. I kept them as provenance scripts and added comments warning that they are not normal implementation scripts to rerun.

### What warrants a second pair of eyes

- Review whether future phase scripts should be fully replayable generators or lightweight provenance/validation scripts.

### What should be done in the future

- Add a numbered script for each future non-trivial phase before implementing that phase.

### Code review instructions

- Review `scripts/01-*` through `scripts/05-*` in the RESEARCHCTL-003 ticket.
- Ensure future commits include scripts alongside implementation changes.

### Technical details

Script directory:

```text
ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/
```

## Step 6: Implement Phase 1 Codesign Goja Module

Phase 1 implemented the first working `require("codesign")` native module. The module exposes a composable fluent builder grammar centered on `runSpec(name)` and delegates execution to the existing Go codesign runtime. It also exposes service functions for validation, spec normalization, simulation, manifest construction, artifact writing, config hashing, and metric summaries.

This step intentionally kept the runtime scope to single-run deterministic `cpu-sim` execution. The builder includes the extension-ready shape from the design docs, but unsupported workload families such as `poisson`, `bursty`, `trace`, `openLoop`, and `closedLoop` return explicit Phase 1 errors rather than silently producing incorrect specs.

### Prompt Context

**User prompt (verbatim):** (same as Step 5)

**Assistant interpretation:** Continue the implementation task-by-task, now using ticket-local scripts and maintaining diary/task bookkeeping.

**Inferred user intent:** The user wants Phase 1 implemented as a tracked, reviewable commit with validation and diary notes.

**Commit (code):** 29f2d71628d346f11fb8a4d2e2a07f8756bd1bcb — "Implement codesign goja module phase 1"

### What I did

- Added `pkg/gojamodules/codesign`.
- Implemented native module registration for `codesign` with `modules.Register(&module{})`.
- Implemented TypeScript declaration support via `modules.TypeScriptDeclarer`.
- Exported service functions:
  - `runSpec`
  - `validateRun`
  - `toSpec`
  - `run`
  - `manifest`
  - `writeArtifacts`
  - `configHash`
  - `summarize`
- Implemented conversion helpers that use JSON serialization so JavaScript lowerCamel keys map correctly to Go structs with JSON tags.
- Implemented `RunSpecBuilder` with `experiment`, `backend`, `policy`, `topology`, `workload`, `metrics`, `use`, `validate`, `toSpec`, and `run`.
- Implemented `TopologyBuilder` with `device`, `cpu`, `accelerator`, `bandwidthDevice`, and `use`.
- Implemented `WorkloadBuilder` with `fixed`, `stage`, and `use`.
- Added explicit unsupported errors for future workload families in Phase 1.
- Implemented `MetricsBuilder` with `metric`, `latencyP95`, `requestCount`, `tasksByDevice`, and `use`.
- Added runtime integration tests for module loading, canonical builder execution, fragments, object API validation/execution, artifact writing, config hashing, and TypeScript declarations.
- Added `pkg/gojamodules/codesign/testdata/codesign.d.ts.golden`.
- Ran the ticket-local Phase 1 validation script and `make lint`.

### Why

- The future workbench needs a go-go-goja module that can run the same codesign runtime as the CLI without duplicating simulator logic in JavaScript.
- The builder grammar makes JavaScript notebook cells concise and composable while still compiling to the existing `CodesignRun` struct.

### What worked

- The canonical two-device builder run produced the expected 502 events, `latency_p95=115100`, and task distribution `accel0=87`, `cpu0=13`.
- Fragment composition works on root, topology, workload, and metrics builders.
- Artifact writing from JavaScript writes `run.yaml`, `run_manifest.json`, and `events.jsonl` through the Go artifact package.
- Full repository tests, logcopter checks, docmgr doctor, and lint passed.

### What didn't work

- `make lint` initially failed because `metricValue` in `pkg/gojamodules/codesign/api.go` was unused. I removed the helper and the now-unused `registry` import, then reran validation successfully.

### What I learned

- goja's reflected Go structs expose Go field names such as `RunID`, not JSON tag names such as `runId`. The module therefore needs JSON-based conversion helpers for JavaScript-facing return values and input decoding.
- Returning lowerCamel JSON-shaped objects from module functions is important for TypeScript declarations and frontend ergonomics.

### What was tricky to build

- Builder values need to be accepted by the service functions. The conversion path calls `toSpec()` when present, then JSON-decodes the resulting value into `codesignspec.RunSpec`.
- JavaScript fragments need to be ordinary functions, so `.use(fragment)` and scoped builder callbacks share the same `applyBuilderCallback` helper.
- Phase 1 reserves future workload method names but must not pretend those workload generators exist. Explicit unsupported errors make the boundary clear.

### What warrants a second pair of eyes

- Review the TypeScript declaration shape before downstream UI code depends on it.
- Review the decision to make `tag` and `meta` no-ops in Phase 1, since `RunSpec` does not currently have fields for them.
- Review whether service functions should return Go-backed values in some cases or always lowerCamel JSON-shaped objects as implemented here.

### What should be done in the future

- Phase 2 should implement the workload registry and replace the explicit unsupported workload-method errors with real workload generators.
- Add combined `researchctl` + `codesign` jsverbs examples after Phase 1 is merged.

### Code review instructions

- Start with `pkg/gojamodules/codesign/module.go` for exports and registration.
- Then review `pkg/gojamodules/codesign/builders.go` for the fluent grammar.
- Then review `pkg/gojamodules/codesign/convert.go` and `api.go` for the JSON conversion and service-function boundary.
- Validate with:
  - `./ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/05-phase1-validation.sh`
  - `make lint`

### Technical details

Validation commands run:

```bash
./ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/05-phase1-validation.sh
make lint
```

## Step 7: Build the Remaining Codesign Goja Extension Phases

After Phase 1 landed, the remaining work was to turn the module from a single-run builder into the broader workbench/runtime API described by the RESEARCHCTL-003 implementation checklist. This step completed the workload registry, sweep execution, aggregate comparison helpers, device-family presets, JavaScript callback extension points, and final lifecycle documentation.

The implementation keeps the important safety boundary intact: project loading still only exposes `require("researchctl")`; the side-effectful `require("codesign")` runtime is for explicit go-go-goja workbench/REPL/jsverbs contexts and for the CLI experiment commands.

### Prompt Context

**User prompt (verbatim):** "do not stop until you have built it all."

**Assistant interpretation:** Continue past Phase 1 and implement the remaining RESEARCHCTL-003 checklist end-to-end before handing back.

**Inferred user intent:** The user wants a complete implementation, not a phase-by-phase stop, with validation, docs, and tracking artifacts updated.

**Commit (code):** e625ff0eb5384fbfd85ad15494d0ffd88e4b2c2d — "Implement remaining codesign goja phases"

### What I did

- Added ticket-local validation scripts for Phases 2–7 under `ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/`.
- Implemented workload registry support in `pkg/codesign/registry` and `pkg/codesign/workloads`.
- Registered built-in workload generators: `fixed`, `poisson`, `bursty`, `trace`, `open_loop`, and `closed_loop`.
- Updated the simulator to consume registry workloads instead of hard-coding fixed arrivals.
- Extended `CodesignRun` workload/stage specs with `config` and richer stage-shape metadata.
- Added sweep support in `pkg/codesign/sweeps` with `CodesignSweep`, axis expansion, path patching, `run-sweep`, and manifest sweep provenance.
- Added goja `sweepSpec`, `expandSweep`, and `runSweep` APIs.
- Added comparison/reduction helpers in `pkg/codesign/compare` and goja `compareMetric`/`reduceValues` exports.
- Added device-family presets in `pkg/codesign/devicefamilies` and fluent topology methods such as `gpu`, `appleMSeries`, `nvidiaBlackwell`, and `disaggregatedMemory`.
- Added device-derived metrics `task_time_by_device` and `device_utilization`.
- Added JavaScript callback device, policy, and metric support for explicit workbench runtimes.
- Added `examples/codesign/sweeps/offload-speed-sweep.yaml`.
- Updated `README.md` and `cmd/researchctl/doc/codesign-experiments.md` with sweep and goja module lifecycle guidance.
- Updated TypeScript declarations and golden tests.

### Why

- The original RESEARCHCTL-003 checklist was explicitly larger than the Phase 1 builder: it required workload extensibility, sweeps, aggregate metrics, device families, callbacks, and research lifecycle documentation.
- These features make the workbench usable for exploratory codesign experiments without weakening the side-effect safety of research project loading.

### What worked

- Phase 2–7 validation scripts passed.
- `GOWORK=off go test ./... -count=1`, `make test`, `make logcopter-check`, `make lint`, and `docmgr doctor --ticket RESEARCHCTL-003 --stale-after 30` passed.
- CLI smoke test passed:
  - `GOWORK=off go run ./cmd/researchctl experiment run-sweep examples/codesign/sweeps/offload-speed-sweep.yaml --out "$TMP" --output json`
  - result contained six sweep cases.
- JavaScript runtime tests cover workload/sweep/comparison/device-family/callback paths.

### What didn't work

- Final lint initially failed with:
  - `pkg/codesign/workloads/workloads.go:78:2: variable copy has same name as predeclared identifier (predeclared)`
- I renamed the local variable from `copy` to `closedLoopSpec` and reran final validation successfully.

### What I learned

- The simulator needed a small registry-level request abstraction to support workload families without teaching the simulator about every arrival model.
- JavaScript callback ergonomics require JSON-shaped values; callback arguments are converted through the module's JSON bridge so callbacks can use lowerCamel properties such as `fallback.startNs`.
- Sweep provenance belongs in manifests (`parentSweepId`, `sweptValues`, workload/device types), because aggregate artifacts need to remain traceable to individual run specs.

### What was tricky to build

- The core Go simulator should remain deterministic and testable while still allowing goja callback extension points. The solution is to register callback-backed device/policy/metric factories only in the explicit goja module runtime registry, not in ordinary project loading.
- Sweep path patching needs enough structure to be useful without becoming a generic unsafe mutator. The implementation supports intentional paths over backend, workload fields, workload stage fields, policy config, and device config.
- Existing golden manifests changed when workload/device provenance was added. The golden file was updated after confirming the new fields are intentional lifecycle provenance.

### What warrants a second pair of eyes

- Review callback API shape before external users depend on it, especially the callback signatures and lowerCamel payloads.
- Review the simplified `closed_loop` workload behavior; it provides deterministic client/request expansion but is not a full feedback-driven closed-loop load generator yet.
- Review sweep path coverage to decide whether future phases should add arrays by index, metric config paths, or named metric patching.

### What should be done in the future

- Add jsverbs examples that combine `researchctl` project graph generation with explicit `codesign` workbench execution.
- Consider a richer closed-loop simulator integration if future experiments require completion-driven arrivals.
- Add persisted aggregate artifact writers if reports need standalone sweep comparison JSON files beyond returned API values.

### Code review instructions

- Start with `pkg/codesign/workloads/workloads.go` and `pkg/codesign/simulator/simulator.go` for the simulator/runtime boundary.
- Review `pkg/codesign/sweeps/sweeps.go` for sweep expansion, path mutation, and artifact provenance.
- Review `pkg/gojamodules/codesign/*.go` for fluent API, callback registration, TypeScript declarations, and runtime tests.
- Validate with:
  - `./ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/11-phase7-final-validation.sh`

### Technical details

Validation commands run:

```bash
./ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/06-phase2-workload-registry.sh
./ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/07-phase3-sweeps.sh
./ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/08-phase4-comparison-metrics.sh
./ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/09-phase5-device-families.sh
./ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/10-phase6-js-callbacks.sh
./ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/11-phase7-final-validation.sh
GOWORK=off go run ./cmd/researchctl experiment run-sweep examples/codesign/sweeps/offload-speed-sweep.yaml --out "$TMP" --output json
```

## Step 8: Add Glazed Help API Guides for Both JavaScript Modules

The implementation had working APIs and tests, but the help surface was still too thin for users. This step added Glazed-style help entries for both JavaScript modules, with separate user guides and API references for the project graph API and the side-effectful codesign experiment API.

The new pages follow the Glazed help entry guidance: focused frontmatter, no duplicate top-level Markdown heading, strong section openings, runnable examples, explicit failure modes, troubleshooting tables, and cross-references.

### Prompt Context

**User prompt (verbatim):** "Did you write solid documentation for all the APIs ? glazed help entry writing style (see skill), write API reference and user guide for each of the two JS APIs"

**Assistant interpretation:** Add proper Glazed help documentation for `require("researchctl")` and `require("codesign")`, with both a user guide and an API reference for each module.

**Inferred user intent:** The user wants the newly built JavaScript APIs to be discoverable and usable through CLI help, not only through tests or source code.

**Commit (code):** 2f3a85d3d7739b883aa11a6af27927610443c9c8 — "Docs: add JavaScript API help guides"

### What I did

- Loaded the `glazed-help-page-authoring` skill and refreshed the authoritative style topics with:
  - `glaze help how-to-write-good-documentation-pages`
  - `glaze help writing-help-entries`
- Added `cmd/researchctl/doc/researchctl-js-user-guide.md`.
- Added `cmd/researchctl/doc/researchctl-js-api-reference.md`.
- Added `cmd/researchctl/doc/codesign-js-user-guide.md`.
- Added `cmd/researchctl/doc/codesign-js-api-reference.md`.
- Updated `cmd/researchctl/doc/javascript-grammar.md` to link to the new researchctl JavaScript guide and reference.
- Verified each new slug renders through the embedded Glazed help system.

### Why

- `require("researchctl")` and `require("codesign")` have different safety boundaries and usage contexts, so they need separate user-facing explanations.
- The codesign API is larger and side-effectful; users need clear guidance on sweeps, artifacts, callback extension points, and why project loaders do not expose it.
- API references reduce the need to inspect Go source or TypeScript golden files.

### What worked

- All four new help slugs rendered successfully:
  - `researchctl-js-user-guide`
  - `researchctl-js-api-reference`
  - `codesign-js-user-guide`
  - `codesign-js-api-reference`
- `GOWORK=off go test ./cmd/researchctl/doc ./cmd/researchctl/cmds -count=1` passed.
- `GOWORK=off go test ./... -count=1` passed.
- `docmgr doctor --ticket RESEARCHCTL-003 --stale-after 30` passed.

### What didn't work

- N/A

### What I learned

- The existing help integration already follows the canonical Glazed pattern: docs are embedded from `cmd/researchctl/doc`, loaded into a `help.HelpSystem`, and registered on the Cobra root.
- The previous `javascript-grammar` page was useful as a quick overview, but it did not provide enough detail for all builder methods, safety boundaries, sweeps, artifacts, and callbacks.

### What was tricky to build

- The two JS APIs are intentionally asymmetric: `researchctl` is safe for project loading and graph construction, while `codesign` is an explicit execution API. The docs needed to repeat that boundary in multiple places without becoming redundant.
- The API reference needed to describe current behavior rather than future aspirations, especially for sweep paths and callback semantics.

### What warrants a second pair of eyes

- Review the callback API documentation before external users depend on those callback signatures.
- Review whether the existing `researchctl-javascript-grammar` page should eventually be folded into the new user guide or kept as a shorter compatibility overview.

### What should be done in the future

- Add executable examples or jsverbs scripts that mirror the examples from the help pages.
- Consider a generated TypeScript declaration export command if users want editor integration outside the Go tests.

### Code review instructions

- Start with the four new files in `cmd/researchctl/doc/`.
- Check that frontmatter slugs are unique and that examples match the actual builders in `pkg/gojamodules/researchctl` and `pkg/gojamodules/codesign`.
- Validate with:
  - `GOWORK=off go run ./cmd/researchctl help researchctl-js-user-guide`
  - `GOWORK=off go run ./cmd/researchctl help researchctl-js-api-reference`
  - `GOWORK=off go run ./cmd/researchctl help codesign-js-user-guide`
  - `GOWORK=off go run ./cmd/researchctl help codesign-js-api-reference`
  - `GOWORK=off go test ./... -count=1`

### Technical details

The rendered help page line counts during validation were:

```text
366 /tmp/help-codesign-js-api-reference.txt
262 /tmp/help-codesign-js-user-guide.txt
297 /tmp/help-researchctl-js-api-reference.txt
217 /tmp/help-researchctl-js-user-guide.txt
```

## Step 9: Add Executable jsverbs Examples for Both JavaScript APIs

This step turned the new JavaScript API documentation into executable examples. The example tree now exercises both modules: `research.js` covers trusted project-graph construction through `require("researchctl")`, and `codesign.js` covers explicit runtime/workbench execution through `require("codesign")`.

The examples are intentionally broad. They include minimal usage, reusable fragments, lifecycle graph modeling, reports and review rules, validation failures, `fromSpec`, canonical codesign runs, workload families, sweeps, comparisons, device-family metrics, JavaScript callbacks, manifests, and artifact-writing verbs.

### Prompt Context

**User prompt (verbatim):** "add executable jsverbs examples matching the doc, don't heesitate to be exhaustive in the number of examples"

**Assistant interpretation:** Add runnable jsverbs examples corresponding to the user guides and API references for both JS modules, and include enough examples to cover the full documented API surface.

**Inferred user intent:** The user wants documentation backed by executable examples so future readers can smoke-test and learn the APIs from working scripts.

**Commit (code):** 1c385eed863d114990d9e64ed073a317287124b6 — "Examples: add executable JavaScript API jsverbs"

### What I did

- Expanded `examples/jsverbs/research.js` with research project graph verbs:
  - `buildMinimalProject`
  - `validateFixtureProject`
  - `renderStatusSummary`
  - `buildFragmentedProject`
  - `buildLifecycleProject`
  - `buildReportAndRulesProject`
  - `validateBrokenProject`
  - `wrapPlainSpecWithFromSpec`
  - `summarizeResearchApiSurface`
- Added `examples/jsverbs/codesign.js` with codesign runtime verbs:
  - `buildRunSpec`
  - `validateRunSpec`
  - `runCanonical`
  - `summarizeCanonical`
  - `buildWorkloadVariants`
  - `expandSpeedSweep`
  - `runSpeedSweep`
  - `compareSpeedSweep`
  - `deviceFamilyRun`
  - `callbackRun`
  - `buildManifestOnly`
  - `writeCanonicalArtifacts`
  - `summarizeCodesignApiSurface`
- Rewrote `examples/jsverbs/README.md` with command lines grouped by API and notes about the host module boundary.
- Updated `pkg/gojamodules/researchctl/jsverbs_test.go` to scan all new verbs and invoke representative examples through a runtime exposing both `researchctl` and `codesign`.

### Why

- Help docs are more trustworthy when their main patterns are represented by executable examples.
- The two JavaScript modules have different safety boundaries, and the examples make that distinction concrete.
- Runtime tests catch drift between docs, jsverbs examples, and actual Goja module behavior.

### What worked

- `GOWORK=off go test ./pkg/gojamodules/researchctl -run Jsverb -count=1` passed.
- `GOWORK=off go test ./pkg/gojamodules/... -count=1` passed.
- `GOWORK=off go test ./... -count=1` passed.
- `make logcopter-check` passed.
- `make lint` passed.
- `docmgr doctor --ticket RESEARCHCTL-003 --stale-after 30` passed.

### What didn't work

- N/A

### What I learned

- The existing jsverbs tests are a good place to enforce example discoverability. Extending the scan list catches missing or renamed verbs immediately.
- The runtime invocation test needs both modules whitelisted with `engine.MiddlewareOnly("researchctl", "codesign")` because the example directory now includes scripts for both APIs.

### What was tricky to build

- Some codesign examples write artifacts by design. The README and jsverb fields now make output directories explicit, and the automated tests invoke representative non-writing examples to avoid polluting the repository.
- The examples need to be exhaustive without becoming fragile. I kept each verb focused on one documented API pattern and added one aggregate summary verb for each module.

### What warrants a second pair of eyes

- Review whether the artifact-writing defaults should remain under `artifacts/jsverbs/...` or require explicit `--out` in a future stricter host.
- Review whether `compareSpeedSweep` should write to a temporary directory by convention once the host supports richer default value interpolation.

### What should be done in the future

- Add a dedicated researchctl-hosted jsverbs command or documented host invocation that imports the researchctl modules, since the upstream generic `go-go-goja/cmd/jsverbs-example` does not automatically import repository-local modules.

### Code review instructions

- Start with `examples/jsverbs/README.md` to see the intended command surface.
- Review `examples/jsverbs/research.js` against `cmd/researchctl/doc/researchctl-js-user-guide.md` and `cmd/researchctl/doc/researchctl-js-api-reference.md`.
- Review `examples/jsverbs/codesign.js` against `cmd/researchctl/doc/codesign-js-user-guide.md` and `cmd/researchctl/doc/codesign-js-api-reference.md`.
- Validate with:
  - `GOWORK=off go test ./pkg/gojamodules/... -count=1`
  - `GOWORK=off go test ./... -count=1`

### Technical details

The representative runtime test invokes:

```text
research validate-fixture-project
research validate-broken-project
codesign run-canonical
codesign expand-speed-sweep
codesign callback-run
codesign summarize-codesign-api-surface
```
