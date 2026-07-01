# Tasks

## Completed setup, design, and delivery

### Ticket setup and source review

- [x] Create RESEARCHCTL-003 ticket workspace.
- [x] Add primary design document.
- [x] Add investigation diary.
- [x] Create source map for attached documents, IDE prototypes, bridge prototypes, current Go runtime, and go-go-goja REPL/module references.
- [x] Inspect existing `require("researchctl")` module implementation.
- [x] Inspect current `pkg/codesign/*` runtime implementation.
- [x] Inspect original zip package IDE/prototype structure.
- [x] Inspect go-go-goja `replapi`, `replhttp`, and `replsession` APIs relevant to future workbench runtimes.

### Design guide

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

### Bookkeeping and delivery

- [x] Relate key files through docmgr.
- [x] Update changelog.
- [x] Run `docmgr doctor --ticket RESEARCHCTL-003 --stale-after 30`.
- [x] Upload ticket bundle to reMarkable.
- [x] Commit ticket docs.
- [x] Push branch.


## Script provenance

- [x] Add retroactive ticket scripts for ticket creation, source review, docmgr upload, Phase 1 file creation provenance, and Phase 1 validation.
- [x] Store scripts under the RESEARCHCTL-003 `scripts/` directory.

## Implementation Phase 1 — Base `codesign` native module and single-run fluent grammar

### 1.1 Module skeleton

- [x] Create `pkg/gojamodules/codesign` package.
- [x] Add `doc.go` explaining the native module purpose and safety boundary.
- [x] Add `module.go` implementing `modules.NativeModule`.
- [x] Add `modules.TypeScriptDeclarer` implementation.
- [x] Register the module with `init()` and `modules.Register(&module{})`.
- [x] Export `runSpec`, `validateRun`, `toSpec`, `run`, `manifest`, `writeArtifacts`, `configHash`, and `summarize`.
- [x] Ensure consumers must explicitly blank-import the module package before runtime creation.

### 1.2 Conversion and service API

- [x] Add conversion helpers that accept plain JS objects, builder objects with `toSpec()`, and Go-backed values where practical.
- [x] Decode `CodesignRun` values through JSON-shaped lowerCamel keys rather than Go reflected field names.
- [x] Decode run options: `{ runId?: string }`.
- [x] Decode manifest/artifact options: `{ out?: string, events?: boolean, startedAt?: string, projectId?: string }`.
- [x] Implement `validateRun(input)` returning `codesign/spec.ValidationResult` without throwing for validation issues.
- [x] Implement `toSpec(input)` returning a JSON-shaped `RunSpec` object.
- [x] Implement `run(input, options)` using `builtin.NewRegistry()` and `simulator.New(...).Run(...)`.
- [x] Implement `manifest(input, result, options)` using `artifacts.ManifestFromRun`.
- [x] Implement `writeArtifacts(input, result, options)` using `artifacts.WriteRunArtifacts`.
- [x] Implement `configHash(input)` using `artifacts.ConfigHash`.
- [x] Implement `summarize(result)` for metric summary strings.

### 1.3 Fluent builder grammar

- [x] Implement `codesign.runSpec(name)` root builder.
- [x] Implement root builder methods: `experiment`, `backend`, `policy`, `topology`, `workload`, `metrics`, `use`, `validate`, `toSpec`, and `run`.
- [x] Implement no-op or documented handling for deferred root metadata helpers such as `tag` and `meta`.
- [x] Implement `TopologyBuilder` with `device`, `cpu`, `accelerator`, `bandwidthDevice`, and `use`.
- [x] Implement `WorkloadBuilder` with `fixed`, `stage`, and `use`.
- [x] Keep future workload methods (`poisson`, `bursty`, `trace`, `openLoop`, `closedLoop`, `type`) out of Phase 1 or make them explicit unsupported errors.
- [x] Implement `MetricsBuilder` with `metric`, `latencyP95`, `requestCount`, `tasksByDevice`, and `use`.
- [x] Ensure `.use(fragment)` accepts ordinary JS functions on root and nested builders.
- [x] Ensure builder-created specs normalize to the same shape as `testdata/codesign/valid_two_device/run.yaml`.

### 1.4 TypeScript declarations

- [x] Add `pkg/gojamodules/codesign/testdata/codesign.d.ts.golden`.
- [x] Declare `RunSpec`, topology/workload/stage/policy/metric interfaces, events, metric results, run manifests, write results, and builder interfaces.
- [x] Declare all Phase 1 service functions.
- [x] Declare Phase 1 builder methods.
- [x] Leave extension APIs either omitted or clearly marked as future in comments.
- [x] Add a TypeScript golden test.

### 1.5 Runtime integration tests

- [x] Add runtime helper that builds a go-go-goja runtime with `engine.MiddlewareOnly("codesign")`.
- [x] Test `require("codesign")` loads successfully.
- [x] Test object API `codesign.run(spec, { runId })` on the canonical two-device fixture.
- [x] Test fluent builder API produces the canonical metrics: 502 events, `latency_p95=115100`, `tasks_by_device.accel0=87`, `tasks_by_device.cpu0=13`.
- [x] Test `.use(fragment)` on topology, workload, metrics, and root builders.
- [x] Test `validateRun` returns issues for an invalid run instead of throwing.
- [x] Test `writeArtifacts` writes `run.yaml`, `run_manifest.json`, and `events.jsonl` into a temp directory.
- [x] Test `configHash` matches the artifact package hash for the same spec.

### 1.6 Phase 1 validation and bookkeeping

- [x] Run `gofmt -w pkg/gojamodules/codesign`.
- [x] Run `GOWORK=off go test ./pkg/gojamodules/codesign -count=1`.
- [x] Run `GOWORK=off go test ./pkg/gojamodules/... -count=1`.
- [x] Run `GOWORK=off go test ./... -count=1`.
- [x] Run `make logcopter-generate`.
- [x] Run `make logcopter-check`.
- [x] Update diary with Phase 1 implementation notes and validation output.
- [x] Update changelog and doc relations.
- [x] Commit Phase 1.
- [x] Push branch.

## Implementation Phase 2 — Workload registry and richer workload grammar

### 2.1 Go workload registry

- [ ] Add workload interface and factory registration to `pkg/codesign/registry`.
- [ ] Define request iteration type that captures request ID/index, arrival timestamp, and stages.
- [ ] Implement built-in `fixed` workload through the registry, preserving current behavior.
- [ ] Modify `pkg/codesign/simulator` to dispatch workload generation through the registry.
- [ ] Preserve deterministic output for the existing fixed two-device fixture.

### 2.2 Built-in workload families

- [ ] Implement deterministic `poisson` workload with `meanInterarrivalNs`, `count`, and `seed`.
- [ ] Implement `bursty` workload with `bursts`, `burstSize`, intra-burst spacing, and `gapNs`.
- [ ] Implement `trace` workload from inline `arrivalsNs`.
- [ ] Decide whether file-backed trace replay belongs in core or CLI-only code; document the decision.
- [ ] Implement `openLoop` as an explicit alias/shape for arrival-rate-driven submission.
- [ ] Implement or defer `closedLoop` with a clear design note.

### 2.3 JS builder and tests

- [ ] Add workload builder methods for implemented workload families.
- [ ] Add TypeScript declarations for workload methods and config types.
- [ ] Add go-go-goja tests for `poisson`, `bursty`, and inline `trace` specs.
- [ ] Add simulator tests proving deterministic seeds and arrival timestamps.

### 2.4 Phase 2 validation and bookkeeping

- [ ] Run focused workload/simulator/module tests.
- [ ] Run `GOWORK=off go test ./... -count=1`.
- [ ] Run logcopter generation/checks.
- [ ] Update diary, changelog, and doc relations.
- [ ] Commit Phase 2.
- [ ] Push branch.

## Implementation Phase 3 — Sweeps and aggregate artifacts

### 3.1 Sweep spec and path patching

- [ ] Define `CodesignSweep` / `SweepSpec` Go types.
- [ ] Define `SweepAxis` with field path and values.
- [ ] Implement deterministic matrix expansion.
- [ ] Implement field-path patching for positional paths and ID selector paths.
- [ ] Derive deterministic child run IDs from base spec plus swept values.
- [ ] Add sweep validation for empty axes, invalid paths, and unsupported value types.

### 3.2 Sweep execution and manifests

- [ ] Add sweep runner wrapping the single-run simulator and artifact writer.
- [ ] Write one child run manifest per matrix row.
- [ ] Define and write a first-class `SweepManifest` aggregate artifact.
- [ ] Include axes, swept values, child manifest paths, metrics, and config hashes in the aggregate manifest.
- [ ] Add caching/skip behavior based on content hash if in scope.

### 3.3 CLI and JS binding

- [ ] Add `researchctl experiment sweep <sweep.yaml> --out <dir>`.
- [ ] Add `codesign.sweepSpec(name)` builder.
- [ ] Add `codesign.sweep(input, options)` service function.
- [ ] Add TypeScript declarations and examples.
- [ ] Add golden sweep manifest tests.

### 3.4 Phase 3 validation and bookkeeping

- [ ] Run focused sweep tests.
- [ ] Run full repository tests and logcopter checks.
- [ ] Update diary, changelog, and doc relations.
- [ ] Commit Phase 3.
- [ ] Push branch.

## Implementation Phase 4 — Comparison and reduction metrics

### 4.1 Aggregate metric model

- [ ] Define comparison/reduction metric interfaces over `SweepManifest`.
- [ ] Define storage shape for `comparisonMetrics` in sweep manifests.
- [ ] Implement metric lookup helpers for nested values such as `tasks_by_device.gpu0`.

### 4.2 Built-in comparison metrics

- [ ] Implement `delta_vs_baseline`.
- [ ] Implement `crossover_point`.
- [ ] Implement `regime` / dominance classification.
- [ ] Implement `ratio`.
- [ ] Add tests for each comparison metric using small hand-built sweep manifests.

### 4.3 JS builder integration

- [ ] Add `comparisonMetrics(m => ...)` to `SweepBuilder`.
- [ ] Add TypeScript declarations for comparison metric config.
- [ ] Add JS examples for offload break-even and bandwidth ridge point.

### 4.4 Phase 4 validation and bookkeeping

- [ ] Run focused comparison metric tests.
- [ ] Run full repository tests and logcopter checks.
- [ ] Update diary, changelog, and doc relations.
- [ ] Commit Phase 4.
- [ ] Push branch.

## Implementation Phase 5 — Device families and device-derived metrics

### 5.1 Device families

- [ ] Implement `multi_slot_device` with slot availability tracking.
- [ ] Implement `access_pattern_device` with coalesced/strided/random effective byte modeling.
- [ ] Implement `divergence_device` with divergence-factor compute inflation.
- [ ] Implement `pipelined_device` with transfer/compute overlap using `max(math, memory)` behavior.
- [ ] Add stage fields needed by these models to `StageSpec` without breaking existing fixtures.
- [ ] Register all new devices in `pkg/codesign/builtin`.

### 5.2 Device metrics

- [ ] Implement `occupancy` metric for multi-slot devices.
- [ ] Implement `idle_fraction` metric.
- [ ] Implement or define `overlap_efficiency` metric for pipelined devices.
- [ ] Ensure event metadata carries enough timing components for these metrics.

### 5.3 JS builder integration

- [ ] Add topology helpers: `multiSlot`, `accessPatternDevice`, `divergenceDevice`, and `pipelinedDevice`.
- [ ] Add stage config TypeScript fields for access pattern, divergence, and pipeline inputs.
- [ ] Add examples and tests for each device family.

### 5.4 Phase 5 validation and bookkeeping

- [ ] Run device family and metric tests.
- [ ] Run full repository tests and logcopter checks.
- [ ] Update diary, changelog, and doc relations.
- [ ] Commit Phase 5.
- [ ] Push branch.

## Implementation Phase 6 — JavaScript callback devices, policies, and metrics

### 6.1 Runtime ownership design

- [ ] Design how callback registries are scoped to one goja runtime/session.
- [ ] Decide how simulator loops safely call back into goja while respecting runtime ownership.
- [ ] Define Go adapters for JS device, policy, and metric callbacks.
- [ ] Document cancellation, panic/throw propagation, and callback lifecycle.

### 6.2 Callback APIs

- [ ] Implement `codesign.registerDevice(type, callbacks)`.
- [ ] Implement `codesign.registerPolicy(type, callbacks)`.
- [ ] Implement `codesign.registerMetric(type, callbacks)`.
- [ ] Ensure built-in Go types and JS callback types can be used in the same run.
- [ ] Add TypeScript declarations for callback views: `TaskView`, `StateView`, `EstimateView`, `DecisionView`, and `MetricResult`.

### 6.3 Tests and examples

- [ ] Add JS-callback device test for a notebook-defined divergence model.
- [ ] Add JS-callback policy test.
- [ ] Add JS-callback metric test.
- [ ] Test thrown JS errors propagate as Go/module errors with useful messages.
- [ ] Test callback registrations do not leak across separate runtimes.

### 6.4 Phase 6 validation and bookkeeping

- [ ] Run focused callback module tests.
- [ ] Run full repository tests and logcopter checks.
- [ ] Update diary, changelog, and doc relations.
- [ ] Commit Phase 6.
- [ ] Push branch.

## Implementation Phase 7 — Research lifecycle integration and final docs

### 7.1 Applied manifest import

- [ ] Design safe application for `ProjectPatchPlan` or generated graph fragments.
- [ ] Add `experiment import-manifest --apply` behind an explicit flag if safe.
- [ ] Preserve dry-run behavior as the default.
- [ ] Record evidence nodes from run and sweep manifests.

### 7.2 Machine-evaluable verdicts

- [ ] Define metric condition syntax for experiment success criteria.
- [ ] Implement condition evaluation against run and sweep metrics.
- [ ] Record pass/fail verdict metadata on evidence or experiment status updates.
- [ ] Move experiment status toward `review` or `done` only when criteria are satisfied.

### 7.3 Docs, examples, and workbench prep

- [ ] Update README with `require("codesign")` examples.
- [ ] Update embedded Glazed help for codesign experiments and JavaScript bindings.
- [ ] Add examples under `examples/jsverbs` or a new `examples/codesign-js` directory.
- [ ] Add a workbench/replapi design note if implementation is deferred.
- [ ] Upload final RESEARCHCTL-003 bundle to reMarkable.

### 7.4 Final validation and delivery

- [ ] Run `GOWORK=off go test ./... -count=1`.
- [ ] Run `make test`.
- [ ] Run `make logcopter-check`.
- [ ] Run `make lint`.
- [ ] Run `docmgr doctor --ticket RESEARCHCTL-003 --stale-after 30`.
- [ ] Update final diary and changelog.
- [ ] Commit final docs.
- [ ] Push branch.
