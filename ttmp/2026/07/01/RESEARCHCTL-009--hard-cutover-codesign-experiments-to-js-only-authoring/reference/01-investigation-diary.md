---
Title: Investigation diary
Ticket: RESEARCHCTL-009
Status: active
Topics:
    - cpu-gpu-codesign
    - go-go-goja
    - xgoja
    - javascript-bindings
    - experiments
    - simulation
    - refactor
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: cmd/researchctl/cmds/commands_test.go
      Note: Phase 2 command tests for JS run
    - Path: cmd/researchctl/cmds/experiment.go
      Note: Phase 2 CLI hard cutover from YAML run specs to JS experiment programs
    - Path: cmd/researchctl/doc/codesign-experiments.md
      Note: Phase 5 user-facing experiment command docs
    - Path: cmd/researchctl/doc/codesign-js-api-reference.md
      Note: Phase 5 codesign JS API reference
    - Path: cmd/researchctl/doc/codesign-js-user-guide.md
      Note: Phase 5 codesign JS user guide
    - Path: examples/jsverbs/codesign.js
      Note: Phase 5 plain-loop jsverbs example
    - Path: experiments-js/SHARED-BRIEF.md
      Note: Phase 5 updated experiment authoring contract
    - Path: experiments-js/ch10-pipelining/pipelined-overlap.js
      Note: Representative migrated chapter script using codesign.context output controls
    - Path: experiments-js/lib/devices.js
      Note: Shared callback device provenance registration
    - Path: experiments-js/lib/metrics.js
      Note: Shared callback metric source registration
    - Path: pkg/codesign/artifacts/manifest.go
      Note: Phase 3 YAML run manifest and events artifact writer
    - Path: pkg/codesign/artifacts/program.go
      Note: Phase 3 program provenance manifest schema and hashing helpers
    - Path: pkg/codesign/experimentjs/runner.go
      Note: |-
        Phase 1 in-process JavaScript experiment runner
        Program manifest callback-source de-duplication
    - Path: pkg/codesign/experimentjs/runner_test.go
      Note: Phase 1 runner behavior tests
    - Path: pkg/gojamodules/codesign/api.go
      Note: |-
        codesign.context implementation
        Phase 3 YAML helper and provenance registration APIs
    - Path: pkg/gojamodules/codesign/module.go
      Note: |-
        codesign.context export
        Phase 4 removed sweep exports from the JS module
    - Path: pkg/gojamodules/codesign/module_test.go
      Note: Phase 4 plain-loop comparison test replacing sweep builder test
    - Path: pkg/gojamodules/codesign/typescript.go
      Note: Phase 4 TypeScript surface without sweep builders
    - Path: pkg/workbench/server/server.go
      Note: Restores versioned JSON response contract for mounted workbench REPL routes
    - Path: pkg/workbench/server/workbench.go
      Note: Updated workbench event reader to YAML events
    - Path: ttmp/2026/07/01/RESEARCHCTL-009--hard-cutover-codesign-experiments-to-js-only-authoring/design-doc/01-hard-cutover-guide-js-only-codesign-experiment-authoring-with-yaml-artifacts.md
      Note: Primary design deliverable described by the diary
    - Path: ttmp/2026/07/01/RESEARCHCTL-009--hard-cutover-codesign-experiments-to-js-only-authoring/tasks.md
      Note: Ticket task state for the hard cutover design
ExternalSources: []
Summary: Chronological diary for the hard JS-only codesign experiment-authoring cutover design.
LastUpdated: 2026-07-01T00:00:00Z
WhatFor: Record why RESEARCHCTL-009 hard-cuts YAML experiment authoring while preserving YAML artifacts
WhenToUse: Read before implementing the experiment CLI, artifact writer, sweep removal, or JS runtime helper changes
---









# Diary

## Goal

Capture the investigation and design work for hard-cutting codesign experiment authoring to JavaScript-only programs, with sweeps expressed as JavaScript loops and generated evidence written as YAML artifacts. This diary records the prompts, source evidence, decisions, commands run, and follow-up implementation guidance for RESEARCHCTL-009.

## Step 1: Create hard-cutover ticket and intern-facing design guide

I created RESEARCHCTL-009 after reassessing the previous JS-first/YAML split against the user's updated constraints: no compatibility leftovers, sweeps as plain JavaScript loops, and YAML retained as the artifact format. The resulting guide keeps the useful middle of the existing system — the Go simulator, `RunSpec` as typed IR, and the JavaScript callback runtime — while removing the old public YAML run/sweep/scaffold authoring paths.

The main conclusion is that YAML should remain generated evidence, not authored executable input. JavaScript experiment programs become the only source of truth because the experiments depend on function-valued devices, policies, metrics, and comparisons. The guide also identifies the current sweep implementation as a correctness mismatch: the Go sweep executor uses the built-in registry, while JavaScript callbacks are registered only in the callback-aware goja module runtime.

### Prompt Context

**User prompt (verbatim):** "sweeps as plain js loop. hard cutover, no compatibility leftovers. still, keep yaml instead of json for any artifacts, we can load them as yaml from javascript too anyway."

**User prompt (verbatim, follow-up):** "create a new docmgr ticket, and Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable."

**Assistant interpretation:** Create a new docmgr ticket and write a detailed intern-facing design/implementation guide for a no-backwards-compatibility JS-only codesign experiment cutover. The guide must specify JavaScript loops instead of sweep YAML, preserve YAML as generated artifact format, and explain the relevant system architecture, APIs, pseudocode, implementation phases, and file references. Upload the resulting documentation bundle to reMarkable.

**Inferred user intent:** The user wants to turn the successful JS-first experiment convention into the only supported product path, eliminating the confusing YAML/JS split while preserving human-readable YAML evidence artifacts.

**Commit (code):** N/A — this step is documentation/design only.

### What I did

- Created docmgr ticket `RESEARCHCTL-009--hard-cutover-codesign-experiments-to-js-only-authoring`.
- Added design doc `design-doc/01-hard-cutover-guide-js-only-codesign-experiment-authoring-with-yaml-artifacts.md`.
- Added diary doc `reference/01-investigation-diary.md`.
- Created ticket evidence script `scripts/01-source-evidence.sh` that prints line-numbered source excerpts for the current CLI, spec package, artifact writer, sweep executor, JS module exports, callback builders, callback registry, xgoja provider, and shared JS-first brief.
- Re-read the RESEARCHCTL-008 intern guide and diary to understand the previous JS-first recommendation and what changed under the new hard-cutover constraint.
- Inspected and cited these key source files:
  - `cmd/researchctl/cmds/experiment.go` — old YAML-centered commands.
  - `pkg/codesign/spec/types.go` — `RunSpec` IR and YAML codec.
  - `pkg/codesign/artifacts/manifest.go` — current mixed YAML/JSON artifact writer.
  - `pkg/codesign/sweeps/sweeps.go` — old path-mutation sweep engine using built-ins.
  - `pkg/gojamodules/codesign/module.go` — JS module exports.
  - `pkg/gojamodules/codesign/builders.go` — builder API and callback registration surface.
  - `pkg/gojamodules/codesign/callbacks.go` — callback-aware registry.
  - `pkg/gojamodules/codesign/api.go` — callback-aware `codesign.run(...)` path.
  - `pkg/xgoja/providers/researchctl/researchctl.go` — xgoja provider modules.
  - `experiments-js/SHARED-BRIEF.md` — current JS-first constraints.
- Wrote a detailed design guide with:
  - executive summary;
  - problem statement and scope;
  - current-state source evidence;
  - proposed architecture diagram;
  - new CLI contract;
  - JavaScript experiment template;
  - plain-JS sweep loop model;
  - YAML-only artifact contract;
  - YAML loading helper API from JavaScript;
  - keep/refactor/remove matrix;
  - five decision records;
  - phased implementation plan;
  - test strategy and validation checklist;
  - file references.

### Why

The previous architecture was correct to move experiments toward JavaScript, but it still left YAML as an optional legacy/input path. Under the user's updated constraint, keeping that split would preserve the confusion. The hard cutover simplifies the model: `.js` files are programs, `RunSpec` is internal IR, and YAML files are generated review artifacts.

Sweeps specifically should be JavaScript loops because a sweep over callback devices must run inside the same goja module runtime that registered the callbacks. The current Go sweep engine calls `builtin.NewRegistry()` and therefore cannot faithfully execute `js_device`, `js_policy`, or `js_metric` cases.

### What worked

- `docmgr ticket create-ticket` and `docmgr doc add` created the workspace and documents cleanly.
- The source evidence confirmed the architectural mismatch clearly:
  - CLI `experiment run` reads YAML and uses a built-in registry.
  - JS `codesign.run` uses `moduleRuntime.registry()`, which registers callback devices, policies, and metrics.
  - Go `sweeps.Execute` uses `builtin.NewRegistry()`, so user-facing sweeps are not callback-safe.
- The user's YAML preference fits cleanly when YAML is treated as generated evidence rather than authored executable input.
- The existing `experiments-js/` program style already matches the proposed authoring model; most future implementation work is CLI/artifact/runtime cleanup, not rewriting the experiments.

### What didn't work

- No command failure occurred in this step.
- The only design correction was conceptual: the previous assistant's recommendation to keep YAML/JSON as optional legacy inputs is now too conservative because the user explicitly asked for no compatibility leftovers.

### What I learned

- The important distinction is not JavaScript versus YAML as syntax. The important distinction is source program versus generated evidence.
- `RunSpec` should not be removed. It is a typed simulator IR, not inherently a YAML commitment.
- YAML artifacts can remain valuable for review, and JavaScript can load them through a narrow Go-side `codesign.loadYaml(path)` helper without exposing general filesystem APIs.
- Removing `CodesignSweep` from the user surface is simpler than trying to retrofit callback-aware registries into a path-mutation DSL.

### What was tricky to build

- The tricky part was reconciling two seemingly opposite requirements: remove YAML from authoring, but keep YAML for artifacts. The solution is to define YAML's role precisely. YAML is allowed after execution as durable evidence; it is not allowed before execution as the executable experiment definition.
- Another subtle point is artifact provenance. A generated `run.yaml` can record `type: js_device` and `callbackId`, but it cannot record the JavaScript function body. The guide therefore requires `program_manifest.yaml` with entry/helper hashes and callback source references.
- Event output required a deliberate decision because the existing system writes `events.jsonl`. The user asked for YAML artifacts, so the design specifies `events.yaml` as either a YAML sequence or YAML document stream.

### What warrants a second pair of eyes

- Review whether `codesign.loadYaml(path)` should allow repository-root reads, artifact-root reads, or only artifact-root reads.
- Review whether `events.yaml` should be a single YAML sequence or a YAML document stream for large event traces.
- Review whether the runner should reuse xgoja provider code directly or implement a smaller goja runner package that installs only the `codesign` module for experiments.
- Review whether `codesign.sweepSpec`, `runSweep`, and `expandSweep` should be deleted immediately or hidden for one internal test-only step before removal.

### What should be done in the future

- Implement `researchctl experiment run <experiment.js>` in-process.
- Remove `run-sweep`, `scaffold-run`, and YAML run input branches.
- Convert artifacts to YAML-only outputs: `run.yaml`, `run_manifest.yaml`, `program_manifest.yaml`, `events.yaml`, and `experiment_summary.yaml`.
- Add `codesign.context()`, `loadYaml`, `toYaml`, `writeYamlArtifact`, `registerSource`, and `registerCallbackSource`.
- Convert tests and docs to JavaScript-only authoring.
- Run all `experiments-js/ch*/` scripts through the new CLI.

### Code review instructions

- Start with `design-doc/01-hard-cutover-guide-js-only-codesign-experiment-authoring-with-yaml-artifacts.md`.
- Pay special attention to:
  - the current-state evidence section;
  - the sweep decision record;
  - the YAML artifact contract;
  - the phased implementation guide.
- Run `scripts/01-source-evidence.sh` to reproduce the line-numbered source evidence.
- When implementation begins, review `cmd/researchctl/cmds/experiment.go`, `pkg/codesign/artifacts/manifest.go`, `pkg/gojamodules/codesign/module.go`, and `pkg/gojamodules/codesign/api.go` first.

### Technical details

Commands run:

```bash
cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl

docmgr status --summary-only

docmgr ticket create-ticket \
  --ticket RESEARCHCTL-009 \
  --title "Hard cutover codesign experiments to JS-only authoring" \
  --topics cpu-gpu-codesign,go-go-goja,xgoja,javascript-bindings,experiments,simulation,refactor

docmgr doc add \
  --ticket RESEARCHCTL-009 \
  --doc-type design-doc \
  --title "Hard Cutover Guide: JS-only codesign experiment authoring with YAML artifacts"

docmgr doc add \
  --ticket RESEARCHCTL-009 \
  --doc-type reference \
  --title "Investigation diary"
```

Evidence script path:

```text
ttmp/2026/07/01/RESEARCHCTL-009--hard-cutover-codesign-experiments-to-js-only-authoring/scripts/01-source-evidence.sh
```

Core design target:

```text
Authoring source of truth:        experiment.js
Internal simulator IR:            codesignspec.RunSpec structs
Generated durable artifacts:      YAML files
Sweep mechanism:                  ordinary JavaScript loops
Project graph config pointer:     path to experiment.js
No compatibility leftovers:       no hand-authored run.yaml or sweep.yaml entrypoints
```

## Step 2: Implement Phase 1 in-process JavaScript experiment runner

I implemented the first code phase of the hard cutover: an in-process JavaScript experiment runner that executes `.js` files with only the `codesign` module exposed, preserves script-relative `require(...)`, injects a narrow runtime context, and rejects non-JavaScript inputs. This turns the existing xgoja proof pattern into reusable Go code that the CLI can call in the next phase.

The key design choice was to execute the entry script through `rt.Require.Require(entryPath)` instead of reading the file and calling `vm.RunScript`. That mirrors xgoja's `builtin.run` implementation and preserves CommonJS behavior such as `module.exports`, `__filename`, `__dirname`, module cache behavior, and relative require anchoring.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Continue from the hard-cutover design and begin implementing the ticket task by task, committing focused slices and maintaining a detailed diary.

**Inferred user intent:** Move from design to implementation without losing traceability; each phase should have tests, a diary record, and a focused commit.

**Commit (code):** pending — Phase 1 runner implementation commit will follow this diary update.

### What I did

- Added `pkg/codesign/experimentjs/runner.go`.
- Added `pkg/codesign/experimentjs/runner_test.go`.
- Added `codesign.context()` to the JavaScript module export surface.
- Updated TypeScript declarations and the declaration golden file for `RuntimeContext` and `context()`.
- Added a module-level test confirming that `codesign.context()` defaults to an empty object when no runner context is injected.
- Implemented runner behavior:
  - resolve the entry script to an absolute path;
  - reject non-`.js` paths;
  - derive module roots with `engine.RequireOptionWithModuleRootsFromScript(entry, engine.DefaultModuleRootsOptions())`;
  - create a go-go-goja runtime exposing only `codesign`;
  - inject `__codesignContext` via a runtime initializer;
  - execute the script through `rt.Require.Require(entry)`.
- Added tests for:
  - a simple JS experiment using `codesign.context()` and `codesign.writeArtifacts`;
  - a callback-device experiment that imports a local helper with `require("./lib/devices")`;
  - rejection of a `.yaml` input path.
- Updated `tasks.md` to mark Phase 1 complete.

### Why

The hard cutover needs a stable in-process runner before the CLI can switch from YAML input to JavaScript input. Reusing the xgoja-style module loading path reduces risk because it matches the execution model already proven by `./dist/researchctl-jsverbs run <file.js>`.

### What worked

- The new runner correctly executes JavaScript files with `require("codesign")`.
- The runner supports relative helper imports through the script-derived module roots.
- Callback devices and callback metrics work inside the runner because the `codesign` module runtime registers callback types into its own registry.
- Focused tests pass with `GOWORK=off`:

```bash
GOWORK=off go test ./pkg/codesign/experimentjs ./pkg/gojamodules/codesign -count=1
```

Output:

```text
ok  	github.com/go-go-golems/researchctl/pkg/codesign/experimentjs	0.007s
ok  	github.com/go-go-golems/researchctl/pkg/gojamodules/codesign	0.024s
```

### What didn't work

- Running tests without `GOWORK=off` failed because the workspace file has an older Go version than the modules require:

```text
go: module ../go-go-goja listed in go.work file requires go >= 1.26.1, but go.work lists go 1.25; to update it:
	go work use
go: module ../glazed listed in go.work file requires go >= 1.25.0, but go.work lists go 1.25; to update it:
	go work use
go: module . listed in go.work file requires go >= 1.26.1, but go.work lists go 1.25; to update it:
	go work use
```

I did not edit `go.work` because that is a workspace-level concern outside this ticket. I reran with `GOWORK=off`, matching the existing researchctl build convention from prior work.

### What I learned

- The go-go-goja engine already provides the correct script-root helper: `engine.RequireOptionWithModuleRootsFromScript`.
- xgoja's `builtin.run` is the right behavioral reference: it requires the entry file as a module instead of running it as raw text.
- Injecting a Go struct directly into goja would expose Go-style field names, so the runner injects a plain map with JavaScript-style keys (`out`, `events`, `projectId`, `runId`, `strict`).

### What was tricky to build

- The main sharp edge was preserving relative `require(...)`. A raw `vm.RunScript` call can execute a file but does not provide the same CommonJS module context as `require`. The xgoja source confirmed that the generated host calls `rt.Require.Require(scriptPath)`, so the runner follows that pattern.
- Another subtlety was the runtime context shape. The script API should be `ctx.out`, not `ctx.Out`; therefore the injected value is a `map[string]any` even though the Go result uses a typed `RuntimeContext` struct.

### What warrants a second pair of eyes

- Review whether `researchctl experiment run` should expose only `codesign` or also `researchctl` in the experiment runtime. The current Phase 1 runner intentionally exposes only `codesign` to keep project graph loading and experiment execution separate.
- Review whether the runner result should capture a script-produced summary in Phase 2 or whether scripts should continue printing their own machine-readable summaries.

### What should be done in the future

- Wire `cmd/researchctl/cmds/experiment.go` to call `experimentjs.RunFile`.
- Remove `run-sweep` and `scaffold-run` from the command tree.
- Add YAML-only artifacts and program provenance in Phase 3.

### Code review instructions

- Start with `pkg/codesign/experimentjs/runner.go` and read `RunFile`.
- Then read `pkg/codesign/experimentjs/runner_test.go` to see the expected script contract.
- Review `pkg/gojamodules/codesign/api.go` and `module.go` for the `context()` export.
- Validate with:

```bash
GOWORK=off go test ./pkg/codesign/experimentjs ./pkg/gojamodules/codesign -count=1
```

### Technical details

The runner intentionally follows this flow:

```go
requireOpt, err := engine.RequireOptionWithModuleRootsFromScript(entry, engine.DefaultModuleRootsOptions())
factory, err := engine.NewRuntimeFactoryBuilder().
    WithRequireOptions(requireOpt).
    UseModuleMiddleware(engine.MiddlewareOnly("codesign")).
    WithRuntimeInitializers(contextInitializer{ctx: runtimeCtx}).
    Build()
...
_, err = rt.Owner.Call(ctx, "codesign.experiment.run", func(_ context.Context, vm *goja.Runtime) (any, error) {
    return rt.Require.Require(entry)
})
```

## Step 3: Implement Phase 2 CLI hard cutover

I replaced the public experiment command surface so `researchctl experiment run` now accepts JavaScript experiment programs instead of hand-authored YAML run specs. I also removed the public `run-sweep` and `scaffold-run` commands from the command tree, leaving `import-manifest` as the only non-run subcommand for the moment.

This is the first visible hard-cutover change: a YAML file passed to `researchctl experiment run` now fails before any simulator work starts. A JavaScript program is required, and the command delegates execution to the Phase 1 `experimentjs.RunFile` runner.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Continue implementing the hard-cutover ticket in focused phases; after adding the runner, wire the CLI to it and remove old compatibility commands.

**Inferred user intent:** Eliminate the YAML/JS split in the actual product command surface, not only in docs.

**Commit (code):** pending — Phase 2 CLI commit will follow this diary update.

### What I did

- Rewrote `cmd/researchctl/cmds/experiment.go`:
  - `NewExperimentCommand` now registers only `run` and `import-manifest`.
  - `NewExperimentRunCommand` now uses `Use: "run <experiment.js>"`.
  - The run command calls `experimentjs.RunFile`.
  - The run command exposes `--out`, `--events`, `--run-id`, `--project-id`, `--strict`, and `--output`.
  - Removed the public run-sweep command implementation.
  - Removed the public scaffold-run command implementation and its helper functions.
- Updated `cmd/researchctl/cmds/commands_test.go`:
  - Added a CLI test that creates a temporary JavaScript experiment and runs it through `researchctl experiment run`.
  - Added a CLI test proving YAML input is rejected with the `.js` error.
  - Added a CLI help test proving `run-sweep` and `scaffold-run` are absent.
- Updated `tasks.md` to mark Phase 2 complete.

### Why

The hard cutover must be enforced at the command boundary. If the old `run <run-spec.yaml>`, `run-sweep`, and `scaffold-run` commands remain visible, users will keep treating YAML as an authoring format. Removing those commands makes JavaScript experiment programs the only supported authoring path.

### What worked

Focused tests pass:

```bash
GOWORK=off go test ./cmd/researchctl/cmds ./pkg/codesign/experimentjs ./pkg/gojamodules/codesign -count=1
```

Output:

```text
ok  	github.com/go-go-golems/researchctl/cmd/researchctl/cmds	0.075s
ok  	github.com/go-go-golems/researchctl/pkg/codesign/experimentjs	0.012s
ok  	github.com/go-go-golems/researchctl/pkg/gojamodules/codesign	0.038s
```

The CLI test verifies that the JavaScript program receives `ctx.runId`, `ctx.projectId`, `ctx.out`, and `ctx.events`, runs a `codesign.runSpec`, and writes artifacts.

### What didn't work

No new command failure occurred in this step. The old JSON artifact names remain in the tests for now (`run_manifest.json`, `events.jsonl`) because YAML-only artifacts are Phase 3, not Phase 2.

### What I learned

- Removing `scaffold-run` also removes the only consumer of several helper functions in `experiment.go`, so the file becomes much simpler.
- The run command itself does not need to inspect file extensions. Keeping `.js` validation inside `experimentjs.RunFile` centralizes the input contract.

### What was tricky to build

- The main sequencing issue was avoiding Phase 3 leakage. The hard CLI cutover is separate from YAML-only artifact conversion. The tests intentionally still expect the current artifact file names so Phase 2 stays reviewable and focused.
- Another sharp edge is `import-manifest`: it still reads the current JSON manifest format. The design allows preserving it temporarily, but Phase 3 must update it to generated YAML manifests.

### What warrants a second pair of eyes

- Review whether `--output` should remain capable of JSON for the command result after the YAML artifact cutover. The artifacts will be YAML; command stdout can still be machine-readable JSON if useful, but the design leans YAML-first.
- Review whether `import-manifest` should be updated in Phase 3 or removed if generated YAML manifests are not yet importable.

### What should be done in the future

- Convert artifact writer outputs to YAML-only names.
- Add program provenance so the JavaScript source is captured next to generated `run.yaml`.
- Update documentation to remove the old YAML command examples.

### Code review instructions

- Start with `cmd/researchctl/cmds/experiment.go` and confirm only `run` and `import-manifest` are registered.
- Review `cmd/researchctl/cmds/commands_test.go` for the new command contract tests.
- Validate with:

```bash
GOWORK=off go test ./cmd/researchctl/cmds ./pkg/codesign/experimentjs ./pkg/gojamodules/codesign -count=1
```

### Technical details

The new command delegates to the runner:

```go
result, err := experimentjs.RunFile(cmd.Context(), experimentjs.Options{
    EntryPath: args[0],
    OutDir:    outDir,
    Events:    writeEvents,
    ProjectID: projectID,
    RunID:     runID,
    Strict:    strict,
})
```

## Step 4: Implement Phase 3 YAML artifacts and program provenance

I converted the core codesign artifact layer from mixed YAML/JSON outputs to YAML-only outputs and added the first program-provenance layer for JavaScript experiments. Run artifacts now write `run_manifest.yaml` and `events.yaml`, and the JavaScript experiment runner writes `program/program_manifest.yaml` with the entry script hash, explicitly registered helper source hashes, runtime module information, and callback source references.

This step also added narrow YAML helper APIs to `require("codesign")`: `toYaml`, `loadYaml`, `writeYamlArtifact`, `registerSource`, and `registerCallbackSource`. These preserve the no-`fs` runtime boundary while still allowing scripts to load and write YAML through controlled Go-side APIs.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Continue the hard-cutover implementation by making generated evidence YAML-only and adding provenance for JavaScript callback experiments.

**Inferred user intent:** Ensure that removing YAML authoring does not remove YAML reviewability; generated artifacts should remain YAML, and JavaScript callbacks should become reproducible evidence rather than untracked runtime behavior.

**Commit (code):** pending — Phase 3 artifact/provenance commit will follow this diary update.

### What I did

- Updated `pkg/codesign/artifacts/manifest.go`:
  - `WriteManifest` now writes YAML.
  - `ReadManifest` now reads YAML with known-field checking.
  - Replaced JSONL event helpers with `WriteEventsYAML` and `ReadEventsYAML`.
  - `WriteRunArtifacts` now emits `run_manifest.yaml` and optional `events.yaml`.
  - Event artifact refs now use type `events_yaml`.
- Added `pkg/codesign/artifacts/program.go`:
  - `ProgramManifest`;
  - `SourceRef`;
  - `RuntimeRef`;
  - `CallbackSource`;
  - `WriteProgramManifest`;
  - `SourceRefForPath` and SHA256 hashing helpers.
- Extended `pkg/codesign/experimentjs/runner.go`:
  - reads `__codesignRegisteredSources` and `__codesignRegisteredCallbackSources` after script execution;
  - resolves registered helper paths relative to cwd or the entry script directory;
  - writes `program/program_manifest.yaml` into the output root;
  - returns the program manifest path in the runner result.
- Extended `pkg/gojamodules/codesign/api.go` and `module.go`:
  - `toYaml(value)`;
  - `loadYaml(path)`;
  - `writeYamlArtifact(type, value, options)`;
  - `registerSource(path)`;
  - `registerCallbackSource(kind, id, source)`.
- Updated TypeScript declarations and golden declaration output.
- Replaced `offload_breakeven_manifest.golden.json` with `offload_breakeven_manifest.golden.yaml`.
- Updated artifact tests, runner tests, CLI tests, bridge tests, and the workbench artifact endpoint test data to use YAML artifact names.
- Updated `tasks.md` to mark Phase 3 complete.

### Why

The hard-cutover design says YAML should remain as generated evidence. This phase implements that directly. It also fixes the most important reproducibility gap in JS callback experiments: `run.yaml` can name a `js_device`, but only `program_manifest.yaml` can identify the JavaScript source file that defined its callback.

### What worked

Focused tests pass:

```bash
GOWORK=off go test ./pkg/codesign/artifacts ./pkg/codesign/experimentjs ./pkg/gojamodules/codesign ./cmd/researchctl/cmds ./pkg/research/experimentrun -count=1
GOWORK=off go test ./pkg/workbench/server -run TestExperimentAndArtifactEndpoints -count=1
```

Output:

```text
ok  	github.com/go-go-golems/researchctl/pkg/codesign/artifacts	0.046s
ok  	github.com/go-go-golems/researchctl/pkg/codesign/experimentjs	0.007s
ok  	github.com/go-go-golems/researchctl/pkg/gojamodules/codesign	0.029s
ok  	github.com/go-go-golems/researchctl/cmd/researchctl/cmds	0.051s
ok  	github.com/go-go-golems/researchctl/pkg/research/experimentrun	0.002s
ok  	github.com/go-go-golems/researchctl/pkg/workbench/server	0.016s
```

The runner callback test now registers `./lib/devices.js` and a `fastDevice` callback source, then verifies the generated program manifest contains `CodesignProgramManifest` and `fastDevice`.

### What didn't work

A broader workbench package test still fails independently:

```bash
GOWORK=off go test ./pkg/workbench/server -count=1
```

Failure:

```text
--- FAIL: TestREPLSessionUsesLocalProtobufJSONHandlerAndWorkbenchModules (0.01s)
    server_test.go:72: expected protobuf JSON schemaVersion in create response, got 
```

This failure is unrelated to the artifact YAML conversion; the specific artifact endpoint test that exercises manifest/event reads passes. I did not attempt to fix the REPL/protobuf session test as part of this ticket slice.

### What I learned

- YAML-only artifact conversion is mostly localized to the artifact package, but consumers such as import planning and workbench event reading must switch paths and readers too.
- `ConfigHash` can still use canonical JSON internally without exposing JSON as an artifact. It hashes the Go value, not a user-facing file.
- Explicit provenance registration is a practical first step. It avoids writing a JavaScript dependency parser before the artifact format is useful.

### What was tricky to build

- The main sequencing hazard was avoiding partial compatibility: if `ReadEventsJSONL` stayed around, new code might continue to use JSONL. I renamed the active helpers to `ReadEventsYAML` and `WriteEventsYAML` and updated code references.
- The program manifest cannot automatically know all helper files in this first implementation. Scripts must call `codesign.registerSource(...)` and `codesign.registerCallbackSource(...)`. That is deliberate and reviewable, but it must be documented before people rely on provenance.
- Registered source paths can be relative either to cwd or to the experiment entry directory. The runner handles both to support scripts run from the repo root and scripts that register local helpers with `./lib/...`.

### What warrants a second pair of eyes

- Review the path access policy for `loadYaml(path)`. It currently reads a cleaned path directly; a future hardening pass may restrict reads to the output root, repo root, or script directory.
- Review whether `program_manifest.yaml` should be written under `<out>/program/` or duplicated under each experiment-id directory when one script produces multiple experiment IDs.
- Review whether `run_manifest.yaml` should include an artifact ref to `program_manifest.yaml` immediately, or whether the top-level runner result is sufficient until manifest aggregation exists.

### What should be done in the future

- Update all docs and examples to refer to `run_manifest.yaml`, `events.yaml`, and `program_manifest.yaml`.
- Add source/callback registration calls to shared experiment libraries or templates.
- Decide whether `import-manifest` should accept only YAML paths after docs are updated.

### Code review instructions

- Start with `pkg/codesign/artifacts/manifest.go` for YAML artifact changes.
- Then read `pkg/codesign/artifacts/program.go` for the program manifest schema.
- Review `pkg/codesign/experimentjs/runner.go` for provenance collection and source path resolution.
- Review `pkg/gojamodules/codesign/api.go` for the new JavaScript helper APIs.
- Validate with:

```bash
GOWORK=off go test ./pkg/codesign/artifacts ./pkg/codesign/experimentjs ./pkg/gojamodules/codesign ./cmd/researchctl/cmds ./pkg/research/experimentrun -count=1
GOWORK=off go test ./pkg/workbench/server -run TestExperimentAndArtifactEndpoints -count=1
```

### Technical details

Generated artifact names now follow this shape:

```text
experiments/<experimentId>/runs/<runId>_<backend>/run.yaml
experiments/<experimentId>/runs/<runId>_<backend>/run_manifest.yaml
experiments/<experimentId>/runs/<runId>_<backend>/events.yaml
program/program_manifest.yaml
```

A script registers provenance explicitly:

```javascript
codesign.registerSource("./lib/devices.js");
codesign.registerCallbackSource("device", "js0", "./lib/devices.js:fastDevice");
```

## Step 5: Implement Phase 4 JavaScript sweep API removal

I removed the JavaScript-facing sweep builder and runner API from `require("codesign")`. The lower-level Go `pkg/codesign/sweeps` package remains for now as internal infrastructure and tests, but the user-facing JavaScript module no longer exports `sweepSpec`, `runSweep`, or `expandSweep`.

The replacement pattern is an ordinary JavaScript loop that builds and runs each case explicitly, then passes a loop-produced result object to `codesign.compareMetric`. This keeps the useful comparison reducer while removing the path-mutation sweep DSL from the experiment authoring surface.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Continue implementing the hard-cutover requirement that sweeps are plain JavaScript loops with no compatibility leftovers in the JS API.

**Inferred user intent:** Make the API itself teach the desired model: loops are programs, sweeps are not separate YAML or builder specs.

**Commit (code):** pending — Phase 4 JS sweep API removal commit will follow this diary update.

### What I did

- Removed `sweepSpec`, `expandSweep`, and `runSweep` exports from `pkg/gojamodules/codesign/module.go`.
- Removed `pkg/gojamodules/codesign/sweep.go` from the JavaScript module package.
- Replaced `TestCodesignSweepAndComparisonAPI` with `TestCodesignPlainLoopComparisonAPI`.
- Updated TypeScript declarations and the declaration golden file:
  - removed `SweepSpec`, `SweepCase`, `SweepOptions`, and `SweepSpecBuilder`;
  - introduced a smaller `ComparisonResult` shape for loop-produced results;
  - updated `compareMetric` to accept `ComparisonResult`.
- Confirmed there are no remaining `sweepSpec`, `runSweep`, or `expandSweep` references under `pkg/gojamodules/codesign`.
- Updated `tasks.md` to mark Phase 4 complete.

### Why

The current Go sweep engine uses static path mutation and a built-in registry. That is the wrong abstraction for callback experiments whose behavior lives in JavaScript functions registered in a goja runtime. Plain loops are clearer, callback-safe, and more general.

### What worked

Focused tests pass:

```bash
GOWORK=off go test ./pkg/gojamodules/codesign ./pkg/codesign/compare ./pkg/codesign/sweeps -count=1
```

Output:

```text
ok  	github.com/go-go-golems/researchctl/pkg/gojamodules/codesign	0.021s
ok  	github.com/go-go-golems/researchctl/pkg/codesign/compare	0.002s
ok  	github.com/go-go-golems/researchctl/pkg/codesign/sweeps	0.003s
```

The new module test builds two cases with `[5, 10].forEach(...)`, runs each one with a stable run id, creates a `{ sweepId, cases }` object, and passes that object to `codesign.compareMetric`.

### What didn't work

No command failure occurred in this step. Documentation and examples still mention `sweepSpec` and will be handled in Phase 5.

### What I learned

- `compareMetric` does not actually require the sweep builder; it only needs a result object with `cases`, `metrics`, and case ids. This made it easy to preserve comparison functionality while removing sweep authoring.
- Keeping lower-level Go sweep tests passing is useful until we decide whether to delete the `pkg/codesign/sweeps` package entirely. The hard-cutover requirement was about user-facing authoring, and the JS module no longer exposes the old sweep API.

### What was tricky to build

- The key distinction was user surface versus internal package. Removing the JavaScript exports and generated declarations satisfies the no-compatibility authoring requirement without forcing an unrelated large deletion of lower-level Go packages in the same commit.
- The TypeScript surface needed a replacement type for `compareMetric`; otherwise removing `SweepResult` would also remove the reducer from useful plain-loop workflows.

### What warrants a second pair of eyes

- Review whether `pkg/codesign/sweeps` should remain internal or be deleted in a later cleanup. It is no longer exposed through CLI or JS module authoring.
- Review whether `ComparisonResult` should be renamed to `CaseTable` or `RunCasesResult` to avoid preserving sweep vocabulary.

### What should be done in the future

- Update docs and examples to remove `sweepSpec`, `runSweep`, `CodesignSweep`, and YAML sweep examples.
- Convert examples/jsverbs/codesign.js to a plain-loop example or remove the sweep example.

### Code review instructions

- Start with `pkg/gojamodules/codesign/module.go` and confirm only `runSpec`/`run` style APIs remain.
- Review the deleted `pkg/gojamodules/codesign/sweep.go` to confirm no remaining caller needs it.
- Review `pkg/gojamodules/codesign/module_test.go` for the plain-loop comparison test.
- Validate with:

```bash
GOWORK=off go test ./pkg/gojamodules/codesign ./pkg/codesign/compare ./pkg/codesign/sweeps -count=1
```

### Technical details

The replacement loop shape is:

```javascript
const cases = [];
[5, 10].forEach((speed, idx) => {
  const caseId = "case-" + String(idx + 1).padStart(3, "0");
  const result = buildRun(speed).run({ runId: "LOOP-" + caseId });
  cases.push({ caseId, runId: result.runId, values: { speed }, metrics: result.metrics, manifest: { runId: result.runId } });
});
const loopResult = { sweepId: "plain-js-loop", cases };
const cmp = codesign.compareMetric(loopResult, "latency_p95", { baselineCase: "case-001", lowerIsBetter: true });
```

## Step 6: Update docs/examples and run final validation

I updated the user-facing documentation and examples so the repository now describes the hard-cutover model: `researchctl experiment run <experiment.js>`, plain JavaScript loops instead of sweep builders, and YAML generated artifacts. I also ran a representative existing experiment through the new CLI path and ran the full Go test suite to capture final validation status.

The implementation is now coherent across code, tests, docs, and ticket bookkeeping. The one remaining validation issue is an unrelated workbench REPL session test that fails with an empty `/api/sessions` create response; all codesign, CLI, artifact, bridge, and xgoja-provider packages pass.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Finish the ticket implementation by updating docs/examples, running representative scripts through the new CLI, running validation, and recording the outcome.

**Inferred user intent:** Make the implementation usable and discoverable, not just code-complete.

**Commit (code/docs):** pending — Phase 5 docs/validation commit will follow this diary update.

### What I did

- Rewrote `cmd/researchctl/doc/codesign-experiments.md` to describe JavaScript experiment programs and YAML generated artifacts.
- Rewrote `cmd/researchctl/doc/codesign-js-api-reference.md` to remove sweep builder APIs and add context/YAML/provenance helpers.
- Rewrote `cmd/researchctl/doc/codesign-js-user-guide.md` with the new CLI, YAML artifacts, plain-loop sweeps, and callback provenance registration.
- Copied the updated codesign JS docs to the xgoja provider doc mirror under `pkg/xgoja/providers/researchctl/doc/`.
- Updated `experiments-js/SHARED-BRIEF.md`:
  - primary runner is now `researchctl experiment run <file.js>`;
  - no authored `run.yaml`/`sweep.yaml` path;
  - generated run artifacts are `run.yaml`, `run_manifest.yaml`, and `events.yaml`;
  - program provenance is `program/program_manifest.yaml`;
  - sweeps are JavaScript loops.
- Updated `examples/jsverbs/codesign.js`:
  - replaced `codesign.sweepSpec(...)` with `speedLoopCases(...)`;
  - kept expand/run/compare verbs but implemented them with ordinary loops;
  - updated artifact wording to `run_manifest.yaml` and `events.yaml`.
- Updated `examples/xgoja/researchctl-jsverbs/README.md` to clarify that xgoja/jsverbs is now exploratory and the primary product runner is the CLI.
- Updated the README codesign section to the hard-cutover model.
- Ran a representative experiment through the new CLI:

```bash
GOWORK=off go run ./cmd/researchctl experiment run experiments-js/ch10-pipelining/pipelined-overlap.js \
  --out /tmp/researchctl-009-cli-smoke/ch10-pipelined \
  --events \
  --project-id RESEARCHCTL-009 \
  --output json
```

### Why

Without docs and examples, users would still discover stale `run-sweep`, `sweepSpec`, `run_manifest.json`, and `events.jsonl` instructions. This step makes the implementation and instructions consistent.

### What worked

- The representative ch10 experiment executed through the new CLI and printed its expected validated summary:
  - max speedup `1.8`;
  - peak near ridge arithmetic intensity;
  - overlap always lower or equal.
- The CLI returned the runner result with:
  - `entry` path;
  - `out` path;
  - `programManifestPath: program/program_manifest.yaml`;
  - runtime context including `projectId: RESEARCHCTL-009`.
- Full Go test suite with `GOWORK=off` passes all non-workbench-REPL packages.

### What didn't work

- `GOWORK=off go test ./... -count=1` still fails in `pkg/workbench/server`:

```text
--- FAIL: TestREPLSessionUsesLocalProtobufJSONHandlerAndWorkbenchModules (0.00s)
    server_test.go:72: expected protobuf JSON schemaVersion in create response, got 
FAIL
FAIL	github.com/go-go-golems/researchctl/pkg/workbench/server	0.050s
```

This failure was already observed during Phase 3 and is unrelated to the codesign artifact/CLI paths. The targeted workbench artifact endpoint test passes:

```bash
GOWORK=off go test ./pkg/workbench/server -run TestExperimentAndArtifactEndpoints -count=1
```

### What I learned

- Existing experiment scripts can run through the new CLI even before they are migrated to `ctx.out`; however, older scripts may still print summaries or use hardcoded output roots. The shared brief now tells future scripts to use `codesign.context()`.
- The docs existed in both command docs and provider docs; both copies must be kept synchronized until there is a single source of truth.

### What was tricky to build

- Avoiding stale references required checking multiple doc mirrors and examples. The important references under `cmd/researchctl/doc`, `pkg/xgoja/providers/researchctl/doc`, `experiments-js/SHARED-BRIEF.md`, `examples/jsverbs/codesign.js`, and `README.md` are now aligned.
- The representative ch10 script does not yet write all run artifacts to `ctx.out`; that is an experiment-script migration follow-up, not a runner failure. The runner still writes `program/program_manifest.yaml` to the requested output root.

### What warrants a second pair of eyes

- Review whether old experiment scripts should be batch-migrated to use `codesign.context()` and `writeYamlArtifact` for summaries.
- Review the unrelated workbench REPL session failure before claiming a fully green repository.
- Review whether provider docs should be generated from command docs instead of manually copied.

### What should be done in the future

- Migrate all `experiments-js/ch*/` scripts to use `ctx.out` and register callback provenance where applicable.
- Fix or quarantine the unrelated workbench REPL session test.
- Optionally remove the lower-level `pkg/codesign/sweeps` package if no internal code needs it.

### Code review instructions

- Start with the docs changed in `cmd/researchctl/doc/` and compare them with the provider mirror.
- Review `examples/jsverbs/codesign.js` for the plain-loop replacement.
- Review `experiments-js/SHARED-BRIEF.md` for the new authoring contract.
- Validate codesign-focused packages with:

```bash
GOWORK=off go test ./pkg/codesign/artifacts ./pkg/codesign/experimentjs ./pkg/gojamodules/codesign ./cmd/researchctl/cmds ./pkg/research/experimentrun ./pkg/xgoja/providers/researchctl -count=1
```

### Technical details

The new CLI smoke output included:

```json
{
  "entry": "/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/experiments-js/ch10-pipelining/pipelined-overlap.js",
  "out": "/tmp/researchctl-009-cli-smoke/ch10-pipelined",
  "programManifestPath": "program/program_manifest.yaml",
  "context": {
    "entry": "/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/experiments-js/ch10-pipelining/pipelined-overlap.js",
    "out": "/tmp/researchctl-009-cli-smoke/ch10-pipelined",
    "events": true,
    "projectId": "RESEARCHCTL-009"
  }
}
```

## Step 7: Migrate existing experiment scripts to the new CLI context and provenance model

I migrated the existing `experiments-js/ch*/*.js` scripts so they now honor the new `researchctl experiment run <experiment.js>` runtime context. Each script still has its original `/tmp/researchctl-js-first/...` fallback for direct host usage, but when run through the new CLI it writes artifacts under `ctx.out` and uses CLI-provided `ctx.events` and `ctx.projectId` values.

I also moved shared provenance registration into the reusable libraries. `experiments-js/lib/devices.js` now registers itself as a local source and registers each callback device source when a fragment is instantiated. `experiments-js/lib/metrics.js` registers itself as a local source for callback metric experiments. The runner now de-duplicates repeated callback source refs so looped experiments do not produce noisy repeated `pipe0` entries in `program_manifest.yaml`.

### Prompt Context

**User prompt (verbatim):** "go ahead"

**Assistant interpretation:** Proceed with the next stated follow-up: migrate all existing `experiments-js/ch*/` scripts to use `codesign.context()` and explicit provenance registration under the new JS-only CLI model.

**Inferred user intent:** The user wants the hard-cutover implementation applied to the actual 36-experiment program, not only to new examples and docs.

**Commit (code):** pending — experiment migration commit will follow this diary update.

### What I did

- Updated `experiments-js/lib/devices.js`:
  - requires `codesign`;
  - calls `codesign.registerSource("../lib/devices.js")`;
  - registers callback sources for `pipelinedDevice`, `divergenceDevice`, `accessPatternDevice`, and `reuseAmplifierDevice` using each device id.
- Updated `experiments-js/lib/metrics.js`:
  - requires `codesign`;
  - calls `codesign.registerSource("../lib/metrics.js")`.
- Mechanically migrated 35 chapter scripts with hardcoded `const OUT = "..."` to:

```javascript
const CTX = codesign.context();
const OUT = CTX.out || "<old /tmp fallback>";
const EVENTS = CTX.events === undefined ? true : CTX.events;
const PROJECT_ID = CTX.projectId || "<old project id>";
```

- Replaced all hardcoded artifact options like:

```javascript
{ out: OUT, events: true, projectId: "RESEARCHCTL-008" }
```

with:

```javascript
{ out: OUT, events: EVENTS, projectId: PROJECT_ID }
```

- Updated `pkg/codesign/experimentjs/runner.go` to de-duplicate callback source refs before writing `program_manifest.yaml`.
- Added Phase 6 to `tasks.md` and marked the migration tasks complete.

### Why

After the CLI hard cutover, the experiment program itself should not ignore `--out`, `--events`, or `--project-id`. The existing scripts were still valid JavaScript, but many wrote to hardcoded `/tmp/researchctl-js-first/...` locations. This migration makes the scripts first-class citizens of the new CLI runner while preserving old fallback behavior.

### What worked

All 36 chapter experiment scripts pass through the new CLI after migration:

```bash
GOWORK=off go build -o /tmp/researchctl-js-cutover ./cmd/researchctl
rm -rf /tmp/researchctl-009-experiments-migration2
mkdir -p /tmp/researchctl-009-experiments-migration2/logs
for f in $(find experiments-js -path 'experiments-js/ch*/*.js' | sort); do
  out="/tmp/researchctl-009-experiments-migration2/out/${f%.js}"
  /tmp/researchctl-js-cutover experiment run "$f" \
    --out "$out" \
    --events \
    --project-id RESEARCHCTL-009 \
    --output json
done
```

Summary:

```text
count=36 fail=0
program manifests=36
run manifests=54
events=54
```

Focused Go tests pass:

```bash
GOWORK=off go test ./pkg/codesign/experimentjs ./pkg/gojamodules/codesign ./cmd/researchctl/cmds -count=1
```

Output:

```text
ok  	github.com/go-go-golems/researchctl/pkg/codesign/experimentjs	0.012s
ok  	github.com/go-go-golems/researchctl/pkg/gojamodules/codesign	0.025s
ok  	github.com/go-go-golems/researchctl/cmd/researchctl/cmds	0.054s
```

I also checked a ch10 program manifest after de-duplication. It now has one `pipe0` callback source entry rather than one repeated entry per loop case.

### What didn't work

- I accidentally ran `gofmt` on two JavaScript files while formatting the Go runner change:

```text
experiments-js/lib/devices.js:26:1: expected 'package', found 'const'
experiments-js/lib/metrics.js:14:1: expected 'package', found 'const'
```

No files were changed by that failed formatting command. I reran `gofmt` only on `pkg/codesign/experimentjs/runner.go` and proceeded.

### What I learned

- Existing scripts can be migrated safely with a small context block because their artifact writing already goes through `codesign.writeArtifacts`.
- Program manifests can get noisy when a callback fragment is instantiated inside a loop. De-duplicating by `(kind, id, source)` keeps provenance readable.
- Centralizing helper source registration in `lib/devices.js` and `lib/metrics.js` is more reliable than requiring every experiment script to remember to register shared helpers manually.

### What was tricky to build

- The main tricky point was preserving fallback behavior. Direct xgoja/jsverbs usage has no CLI context, so `CTX.out || <old /tmp path>` keeps old workflows working while allowing the new CLI to control output.
- Some scripts use nested output roots such as `OUT + "/c1-tiering"`. The migration keeps those expressions intact and only replaces the hardcoded project/events settings.
- Callback metric provenance remains less precise than callback device provenance because metric helper functions do not know the metric id at construction time. The metric source file is still registered, and inline metric callbacks are covered by the entry script hash.

### What warrants a second pair of eyes

- Review whether `experiments-js/lib/metrics.js` should grow helper wrappers that also register metric callback IDs, similar to how device fragments now register device callback IDs.
- Review whether fallback `/tmp/researchctl-js-first/...` paths should remain long-term or whether scripts should require CLI context after all users migrate.
- Review the generated output directory convention. The smoke run used one output root per script (`/tmp/.../out/${f%.js}`), which keeps the 36 program manifests separate.

### What should be done in the future

- Consider adding a shared `experiments-js/lib/runtime.js` helper if scripts need more runtime defaults beyond `OUT`, `EVENTS`, and `PROJECT_ID`.
- Add a batch runner script under the ticket or `experiments-js/` if full-program validation should be one command.
- Improve callback metric provenance with metric-id-aware wrappers.

### Code review instructions

- Start with `experiments-js/lib/devices.js` and `experiments-js/lib/metrics.js`.
- Review any migrated chapter script and confirm the context block plus `writeArtifacts` options use `OUT`, `EVENTS`, and `PROJECT_ID`.
- Review `pkg/codesign/experimentjs/runner.go` for `dedupeCallbacks`.
- Validate with:

```bash
GOWORK=off go test ./pkg/codesign/experimentjs ./pkg/gojamodules/codesign ./cmd/researchctl/cmds -count=1
```

For full experiment validation, build the CLI and run all chapter scripts under an isolated output root as shown above.

### Technical details

Representative migrated artifact call:

```javascript
codesign.writeArtifacts(serialRun, serialRes, {
  out: OUT,
  events: EVENTS,
  projectId: PROJECT_ID,
});
```

Representative generated program manifest snippet:

```yaml
localSources:
  - path: /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/experiments-js/lib/devices.js
    hash: sha256:e81e25e34bb7828245024420f2b9f82e7d7b60d9a11b151cadb4f2f1d4cfb950
callbacks:
  - kind: device
    id: pipe0
    source: ../lib/devices.js:pipelinedDevice
```

## Step 8: Restore the workbench REPL versioned JSON response contract

I investigated the remaining workbench REPL test failure and restored the expected researchctl response contract without removing the HTTP REPL path. The upstream `go-go-goja/pkg/replhttp` handler still returns valid JSON responses, but it returns generic unversioned objects such as `{ "session": ... }`. Researchctl's workbench test and client contract expect the same response envelope to include a top-level `schemaVersion` field.

The fix wraps the upstream REPL HTTP handler at the researchctl boundary. The wrapper buffers JSON object responses under `/api/sessions`, adds `schemaVersion: 1` when it is missing, and otherwise preserves the upstream status code, headers, and payload shape. This keeps the workbench API versioned while avoiding a fork of the upstream `replhttp` handler.

### Prompt Context

**User prompt (verbatim):** "restore, investigate if needed."

**Assistant interpretation:** Restore the HTTP workbench REPL response contract and investigate the failure rather than leaving it as an unrelated caveat.

**Inferred user intent:** The user wants the repository fully green and wants the workbench REPL path kept operational, not deprecated.

**Commit (code):** pending — workbench REPL response contract commit will follow this diary update.

### What I did

- Verified `researchctl serve` still mounts the HTTP REPL routes:
  - `/api/sessions`
  - `/api/sessions/`
- Inspected `github.com/go-go-golems/go-go-goja v0.10.1`'s `pkg/replhttp/handler.go`.
- Confirmed upstream `POST /api/sessions` returns a plain JSON object with `session`, not a versioned envelope.
- Added `withSchemaVersion` in `pkg/workbench/server/server.go` and wrapped the upstream REPL handler before mounting it.
- Added a small buffered response writer and `addSchemaVersion` helper so JSON object responses get `schemaVersion: 1` if they do not already have one.
- Updated `tasks.md` to state the formerly unrelated REPL failure is now fixed.

### Why

The HTTP REPL remains an advertised workbench execution path, and clients need a stable response contract. Restoring the version field at the researchctl boundary is lower risk than changing upstream `go-go-goja` behavior, and it keeps the generic REPL package usable outside researchctl without researchctl-specific schema semantics.

### What worked

The specific failing test now passes:

```bash
GOWORK=off go test ./pkg/workbench/server -run TestREPLSessionUsesLocalProtobufJSONHandlerAndWorkbenchModules -count=1 -v
```

Output:

```text
=== RUN   TestREPLSessionUsesLocalProtobufJSONHandlerAndWorkbenchModules
--- PASS: TestREPLSessionUsesLocalProtobufJSONHandlerAndWorkbenchModules (0.01s)
PASS
ok  	github.com/go-go-golems/researchctl/pkg/workbench/server	0.019s
```

The focused package set also passes:

```bash
GOWORK=off go test ./pkg/workbench/server ./pkg/codesign/experimentjs ./pkg/gojamodules/codesign ./cmd/researchctl/cmds -count=1
```

The full repository test suite now passes:

```bash
GOWORK=off go test ./... -count=1
```

### What didn't work

The initial symptom was misleading. The test failure printed:

```text
expected protobuf JSON schemaVersion in create response, got ""
```

That did not mean the handler returned an empty body. The test decoded the response into a map before printing `createRec.Body.String()`, so the buffer had already been consumed. The real mismatch was an unversioned JSON object rather than a missing response.

### What I learned

- The workbench REPL route was still open and mounted; it had not been removed during the JS-only experiment runner work.
- `go-go-goja`'s `replhttp` handler intentionally returns generic JSON DTOs without a researchctl schema version.
- Researchctl can restore its own workbench API contract with a narrow wrapper instead of forking or duplicating the REPL handler.

### What was tricky to build

The subtle part was distinguishing an empty response from a consumed test buffer. Because the test decoded the recorder body before including it in the failure message, the printed body was empty even though the handler had returned JSON. Inspecting upstream `replhttp` and the test flow showed that the fix should add `schemaVersion`, not repair routing.

The wrapper also needed to preserve upstream status codes and headers. It buffers the response, copies headers except `Content-Length`, writes the original status, and only rewrites valid JSON object bodies that lack `schemaVersion`.

### What warrants a second pair of eyes

- Review whether all `/api/sessions` JSON object responses should be versioned, not only create/evaluate. The current wrapper versions all object responses from the REPL handler.
- Review whether the phrase “protobuf JSON” in the test name still reflects the implementation now that the underlying upstream DTOs are plain JSON with a researchctl schema marker.

### What should be done in the future

- If workbench clients need stricter versioned DTOs, introduce explicit researchctl response structs around the REPL API rather than a generic JSON-object wrapper.
- Consider adding direct tests for list/history/export response versioning if clients depend on those endpoints.

### Code review instructions

- Start in `pkg/workbench/server/server.go` at `withSchemaVersion`, `bufferedResponseWriter`, and `addSchemaVersion`.
- Confirm `New` wraps only the REPL handler, not the non-REPL workbench endpoints.
- Validate with:

```bash
GOWORK=off go test ./pkg/workbench/server -run TestREPLSessionUsesLocalProtobufJSONHandlerAndWorkbenchModules -count=1 -v
GOWORK=off go test ./... -count=1
```

### Technical details

The upstream handler still owns REPL behavior. Researchctl only adapts the JSON envelope:

```go
mountREPL(mux, withSchemaVersion(replHandler))
```

A response like:

```json
{"session":{"id":"..."}}
```

becomes:

```json
{"schemaVersion":1,"session":{"id":"..."}}
```
