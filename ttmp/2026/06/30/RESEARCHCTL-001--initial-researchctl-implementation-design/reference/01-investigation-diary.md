---
Title: Investigation diary
Ticket: RESEARCHCTL-001
Status: active
Topics:
    - researchctl
    - go-go-goja
    - glazed
    - jsverbs
    - architecture
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: README.md
      Note: Phase 9 README
    - Path: cmd/researchctl/cmds/validate.go
      Note: Phase 3 validate command
    - Path: cmd/researchctl/doc/getting-started.md
      Note: Phase 9 embedded help
    - Path: examples/jsverbs/research.js
      Note: Phase 8 jsverbs examples
    - Path: examples/projects/simulation_sprint.js
      Note: Phase 4 JavaScript project fixture
    - Path: pkg/gojamodules/researchctl/module.go
      Note: Phase 4 native module
    - Path: pkg/research/filesystem/plan.go
      Note: Phase 5 filesystem planning
    - Path: pkg/research/filesystem/slug.go
      Note: Deterministic slugging and safe ID path segment generation
    - Path: pkg/research/filesystem/write.go
      Note: Phase 6 safe filesystem writer
    - Path: pkg/research/graph/graph.go
      Note: Phase 2 graph index implementation
    - Path: pkg/research/plugin/registry.go
      Note: Phase 8 plugin contracts
    - Path: pkg/research/projectio/load.go
      Note: Reviewed Phase 3/4 loader and restricted native module exposure
    - Path: pkg/research/render/render.go
      Note: Phase 7 report rendering
    - Path: pkg/research/rules/rules.go
      Note: Phase 7 completion rules
    - Path: pkg/research/spec/types.go
      Note: Phase 1 IR implementation
    - Path: pkg/research/spec/types_test.go
      Note: Phase 1 round-trip tests
    - Path: pkg/research/validate/result.go
      Note: Structured validation result model
    - Path: pkg/research/validate/structural.go
      Note: Phase 2 structural validator implementation
    - Path: ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/design-doc/01-initial-implementation-design-and-intern-guide.md
      Note: |-
        Main design deliverable produced from this investigation.
        Main design deliverable produced from the investigation
    - Path: ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/reference/02-imported-source-context.md
      Note: Imported source summary produced during investigation
    - Path: ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/sources/01-researchctl-grammar-api-core-spec.md
      Note: Primary imported source read for the design.
    - Path: ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/sources/02-cpu-gpu-codesign-architectures-context.md
      Note: Context imported source read for motivation and examples.
ExternalSources: []
Summary: Chronological investigation diary for RESEARCHCTL-001.
LastUpdated: 2026-06-30T11:45:00-07:00
WhatFor: Record what was imported, inspected, and decided while preparing the initial implementation guide.
WhenToUse: Read when resuming the ticket or reviewing why the implementation plan is shaped around go-go-goja, Glazed, and jsverbs.
---








# Diary

## Goal

This diary captures the creation of the RESEARCHCTL-001 ticket and the evidence-gathering work behind the initial `researchctl` implementation design.

## Step 1: Import Source Material and Map the Existing Runtime Pieces

The first step established the ticket workspace, imported the two local source documents, and inspected the local code that will shape the implementation. The primary input is the grammar API spec. The CPU/GPU codesign transcript is context that explains the research workflows that `researchctl` must eventually support.

I then inspected `researchctl`, `go-go-goja`, `goja-bleve`, and `goja-text` to identify concrete implementation patterns. The key conclusion is that `researchctl` should be built as a Go CLI using Glazed/Cobra, should use go-go-goja to execute trusted JavaScript or TypeScript-derived project definitions, and should use jsverbs/xgoja patterns for script-authored command surfaces and provider registration.

### Prompt Context

**User prompt (verbatim):** "Create a docmgr ticket for researchctl initial implementation.

Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable.

First, import ~/Downloads/ChatGPT-CPU-GPU_Codesign_Architectures(1).md and more importantly ~/Downloads/researchctl_grammar_api_core_spec.md (the first doc is for contexet). 

Read them, then do your analysis and planning. We are going to use go-go-goja/ to do that, using the glazed command framework, with jsverbs. Look at example APIs like ~/code/wesen/go-go-golems/goja-text and goja-bleve and such."

**Assistant interpretation:** Create a structured docmgr ticket in `researchctl`, import the two downloaded Markdown sources into the ticket, inspect existing go-go-goja/Glazed/jsverbs/provider examples, write a detailed implementation guide for a new intern, and upload the ticket documents to reMarkable.

**Inferred user intent:** The user wants implementation-ready architecture documentation before coding begins, with enough concrete file/API references that a new engineer can safely start building the first `researchctl` core.

### What I did

- Created ticket `RESEARCHCTL-001` in `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp`.
- Added three docs: the main design doc, this investigation diary, and imported source context.
- Copied the source documents into the ticket `sources/` directory.
- Read the primary grammar spec headings and key sections: scope, IR, fluent API, plugin API, validation, CLI commands, filesystem output, phases, tests, risks, and first implementation target.
- Inspected `go-go-goja` files for runtime factory, native modules, jsverbs, jsverbs CLI wiring, xgoja provider APIs, and Glazed command registration.
- Inspected `goja-bleve` and `goja-text` examples for native module and provider registration patterns.

### Why

- The design must be grounded in imported source material and existing code patterns, not in a fresh architecture invented in isolation.
- The first implementation needs to fit the local ecosystem: Go binaries, Glazed commands, go-go-goja runtime ownership, jsverbs command discovery, and xgoja provider packaging.

### What worked

- `docmgr ticket create-ticket` and `docmgr doc add` created the expected ticket structure and documents.
- The imported grammar spec was specific enough to derive a phased implementation plan.
- `go-go-goja` already has the runtime, module, provider, and jsverbs primitives needed to host the fluent grammar implementation.

### What didn't work

- A first attempt to print many source files in one shell command hit output truncation. The evidence collection was narrowed to the key files and line ranges needed for the design.

### What I learned

- The grammar API spec should be treated as product scope, while the CPU/GPU document should be treated as domain context.
- `go-go-goja/pkg/jsverbs` already maps JavaScript functions into Glazed commands, so `researchctl` can reuse that concept for project examples and plugin smoke tests instead of inventing a second command DSL.
- `goja-bleve` demonstrates a strong pattern for Go-backed JavaScript modules: explicit module name, `modules.NativeModule`, optional TypeScript declaration support, xgoja provider registration, and generated jsverb smoke tests.

### What was tricky to build

- The main ambiguity is how to reconcile a TypeScript-first spec with a Go binary implementation. The recommended approach is to implement the stable IR and interpreters in Go, expose a JavaScript grammar module through go-go-goja, and treat TypeScript declarations as developer ergonomics rather than the runtime source of truth.
- Another tricky point is plugin scope. The spec describes plugins broadly, but the first implementation should only include in-process trusted plugin hooks and examples. External service sync and dynamic untrusted plugin loading should remain out of scope.

### What warrants a second pair of eyes

- The decision to make Go the canonical implementation language while exposing a JavaScript/TypeScript grammar layer should be reviewed against the user's expectations for TypeScript project files.
- The proposed filesystem writer policy should be reviewed carefully because overwrite behavior can destroy hand-authored research notes if implemented too aggressively.

### What should be done in the future

- Implement the first ticket tasks in small phases: IR, validation, JS grammar module, filesystem writer, Glazed commands, jsverbs examples, and reports.
- Add golden fixtures before writing broad CLI behavior.

### Code review instructions

- Start with the main design doc: `ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/design-doc/01-initial-implementation-design-and-intern-guide.md`.
- Review the imported spec: `ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/sources/01-researchctl-grammar-api-core-spec.md`.
- Validate ticket hygiene with `docmgr doctor --ticket RESEARCHCTL-001 --stale-after 30`.

### Technical details

Commands used during setup included:

```bash
docmgr ticket create-ticket --ticket RESEARCHCTL-001 --title "Initial researchctl implementation design" --topics researchctl,go-go-goja,glazed,jsverbs,architecture
docmgr doc add --ticket RESEARCHCTL-001 --doc-type design-doc --title "Initial Implementation Design and Intern Guide"
docmgr doc add --ticket RESEARCHCTL-001 --doc-type reference --title "Investigation diary"
docmgr doc add --ticket RESEARCHCTL-001 --doc-type reference --title "Imported Source Context"
cp /home/manuel/Downloads/researchctl_grammar_api_core_spec.md ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/sources/
cp '/home/manuel/Downloads/ChatGPT-CPU-GPU_Codesign_Architectures(1).md' ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/sources/02-cpu-gpu-codesign-architectures-context.md
```

## Step 2: Expand Implementation Tracking into Phase-Level Tasks

The original task list was too coarse for implementation work. It described the right major outcomes, but it did not make progress measurable at the level needed for task-by-task commits, diary updates, and review. I expanded it into a phase plan that separates the IR, fixtures, graph indexing, validation, CLI, go-go-goja module, filesystem writer, review rules, jsverbs examples, documentation, and final validation.

The resulting `tasks.md` is now suitable as the ticket's implementation control surface. Each phase has concrete checkboxes, phase validation commands, commit checkpoints, and diary-update reminders, so future work can mark progress precisely and avoid losing track of partially completed subsystems.

### Prompt Context

**User prompt (verbatim):** "signficantly expand the tasks list so we can more precisely track how far we are and what is left to do."

**Assistant interpretation:** Replace the coarse seven-item task list with a detailed phase-by-phase implementation checklist.

**Inferred user intent:** The user wants implementation progress to be trackable at fine granularity before coding starts, so each phase can be committed and documented independently.

### What I did

- Rewrote `tasks.md` with phases 0 through 9.
- Broke the implementation into package-level, command-level, fixture-level, test-level, and documentation-level tasks.
- Added explicit phase validation steps for `GOWORK=off go test ./...`, smoke commands, commits, and diary updates.
- Preserved already completed planning/import/upload work as checked items in Phase 0.

### Why

- The previous list was useful as an overview but too broad for precise tracking.
- The implementation will touch several subsystems, and each subsystem needs its own completion criteria.
- Detailed tasks reduce the risk of implementing CLI behavior before the IR and validation semantics are stable.

### What worked

- The design document already had enough implementation structure to convert into a detailed task list.
- The expanded checklist now mirrors the recommended implementation order from the design guide.

### What didn't work

- N/A

### What I learned

- The task list should be treated as the project control plane, not a summary. It needs to be detailed enough that a reviewer can tell exactly which package or behavior is incomplete.

### What was tricky to build

- The main tricky part was choosing task granularity. Too much detail would make the checklist noisy, while too little would not improve tracking. I used package boundaries, command boundaries, and validation checkpoints as the organizing units.

### What warrants a second pair of eyes

- Review whether Phase 4's JavaScript builder scope is too broad for one phase. If implementation feels large, split Phase 4 into minimal `project()/toSpec()` support first and full entity builders second.

### What should be done in the future

- Start Phase 1 and check tasks as they are completed.
- Keep each implementation commit tied to one phase or a clear subset of a phase.

### Code review instructions

- Start with `ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/tasks.md`.
- Confirm that the phases align with `design-doc/01-initial-implementation-design-and-intern-guide.md`.
- Validate ticket hygiene with `docmgr doctor --ticket RESEARCHCTL-001 --stale-after 30`.

### Technical details

The expanded task list now contains these top-level phases:

```text
Phase 0 — Project Planning and Tracking
Phase 1 — Core IR Package
Phase 2 — Graph Index and Structural Validation
Phase 3 — Glazed CLI Skeleton
Phase 4 — go-go-goja Grammar Module
Phase 5 — Project Loader and apply --dry-run
Phase 6 — Safe Filesystem Writer
Phase 7 — Review Rules, check-done, and Reports
Phase 8 — jsverbs Examples and Plugin Scaffolding
Phase 9 — Documentation, Help, and Release Readiness
```

## Step 3: Implement Phase 1 Core IR and Fixtures

Phase 1 established the canonical Go representation of a research project. This is the base layer for every later command and JavaScript API: YAML, JSON, validation, filesystem writing, and rendering all depend on the same `ResearchProjectSpec` structure rather than parallel ad hoc maps.

The implementation intentionally stayed data-focused. It added the root project type, every first-version entity type from the spec, serialization helpers, and two valid fixtures. The tests prove that the minimal fixture and the simulation-sprint fixture can be read and round-tripped through YAML and JSON.

### Prompt Context

**User prompt (verbatim):** "Phase 1 and Phase 2 in their entirety. Don't stop until you have checked it all off."

**Assistant interpretation:** Implement all Phase 1 and Phase 2 tasks, mark the checklist items complete, commit at appropriate intervals, and keep the diary updated.

**Inferred user intent:** The user wants the foundation of `researchctl` completed rather than partially planned, with durable tracking and commits.

**Commit (code):** pending at time of diary entry — "Implement research project IR"

### What I did

- Created `pkg/research/spec`.
- Defined `ResearchProjectSpec` and all first-version entity specs.
- Added scalar aliases and constants for IDs, statuses, priorities, confidence values, schema version, and project kind.
- Added YAML and JSON serialization helpers.
- Added valid minimal and simulation-sprint fixtures under `testdata/fixtures`.
- Added round-trip tests for YAML and JSON.
- Ran `gofmt -w pkg/research/spec`.
- Ran `GOWORK=off go test ./...` successfully.

### Why

- Later validation and CLI code need a stable typed IR.
- Fixtures are needed before validators so failures can be tested against known project shapes.

### What worked

- `gopkg.in/yaml.v3` with `KnownFields(true)` provides strict YAML decoding.
- JSON decoding uses `DisallowUnknownFields()` for the same reason.
- The simulation-sprint fixture exercises every major entity array.

### What didn't work

- Running `go get` without `GOWORK=off` failed because the outer WSM `go.work` file still has an older Go directive than some workspace modules require.

Exact error:

```text
go: module ../go-go-goja listed in go.work file requires go >= 1.26.1, but go.work lists go 1.25; to update it:
	go work use
go: module ../glazed listed in go.work file requires go >= 1.25.0, but go.work lists go 1.25; to update it:
	go work use
go: module . listed in go.work file requires go >= 1.25.0, but go.work lists go 1.25; to update it:
	go work use
```

The fix was to rerun dependency commands with `GOWORK=off`.

### What I learned

- The repository should keep using `GOWORK=off` for per-module validation until the workspace `go.work` file is refreshed.
- Strict decode behavior is useful this early because schema drift should fail loudly.

### What was tricky to build

- The imported spec is TypeScript-shaped, while the implementation is Go. The translation required choosing concrete Go names for fields such as `workPackages`, `sourceRefs`, and `reviewRules` while preserving JSON/YAML names exactly.
- Some spec fields are intentionally extensible. I used `map[string]any` only for metadata/config/options, keeping core graph fields strongly typed.

### What warrants a second pair of eyes

- Review whether `EvidenceSpec.SourceRefs` should be part of the first IR. It is useful for source-claim evidence, but the imported spec excerpt emphasized `artifactRefs` more strongly.
- Review whether strict unknown-field decoding is the desired default for all user-facing commands.

### What should be done in the future

- Add schema migration support before accepting schema versions beyond 1.
- Decide whether generated empty slices should be emitted or omitted consistently for long-term golden output.

### Code review instructions

- Start with `pkg/research/spec/types.go`.
- Then read `testdata/fixtures/valid_minimal_project/project.yaml` and `testdata/fixtures/valid_simulation_sprint/project.yaml`.
- Validate with `GOWORK=off go test ./...`.

### Technical details

Validation command:

```bash
GOWORK=off go test ./...
```

## Step 4: Implement Phase 2 Graph Index and Structural Validation

Phase 2 turned the IR into a checkable graph. The new graph package indexes every entity by ID and records all first-version references, while the validation package converts graph problems into stable, structured issues that later Glazed commands can emit as rows.

This phase also added invalid fixtures and golden validation output. The important behavior is now testable: duplicate IDs fail, missing references fail, invalid enum values fail, and work-package dependency cycles fail. Valid fixtures continue to pass.

### Prompt Context

**User prompt (verbatim):** (same as Step 3)

**Assistant interpretation:** Continue through Phase 2 completely, checking off all graph and validation tasks.

**Inferred user intent:** The user wants the project foundation to include not only data types but also correctness checks before CLI and scripting work begins.

**Commit (code):** pending at time of diary entry — "Implement research project validation"

### What I did

- Created `pkg/research/graph`.
- Added `NodeKind`, `Node`, `Reference`, duplicate ID tracking, and `Index`.
- Implemented `NewIndex`, `Find`, `NodesByKind`, and stable ID listing.
- Avoided a panic-based `MustFind`; callers get `(Node, bool)` from `Find` instead.
- Extracted references for goals, questions, hypotheses, work packages, experiments, sources, evidence, decisions, reports, and views.
- Created `pkg/research/validate`.
- Added structured validation `Issue` and `Result` types with stable sorting.
- Implemented structural validation for root fields, IDs, duplicate IDs, references, required fields, enum values, review rule types, report refs, and work-package dependency cycles.
- Added invalid fixtures for duplicate IDs, missing references, invalid status, and dependency cycles.
- Added golden validation JSON files and tests.
- Ran `GOWORK=off go test ./...` successfully.

### Why

- The CLI should not own validation logic. Validation must be a reusable package used by Go commands, JavaScript APIs, filesystem writers, and future sync/report tooling.
- Golden validation outputs make command behavior less ambiguous before Glazed rows are added.

### What worked

- Indexing references separately from validation keeps graph construction simple and makes missing-reference validation generic.
- Stable sorting of validation issues makes golden files deterministic.
- The full simulation-sprint fixture still passes after adding strict structural validation.

### What didn't work

- N/A

### What I learned

- Global ID uniqueness is easy to enforce once every entity type is indexed into one namespace.
- Dependency cycle validation should only traverse known work-package IDs; missing dependency references are already reported by the generic reference validator.

### What was tricky to build

- The dependency-cycle error path is tied to the node where the cycle is detected, not necessarily the edge that introduced it. That is acceptable for Phase 2 because the message includes the cycle path, but the error path may be refined later.
- Review rule type validation is necessarily provisional. The package includes known built-in rule types and plugin-placeholder types, but Phase 8 should replace or extend this with the real plugin registry.

### What warrants a second pair of eyes

- Review the list of known review rule types in `pkg/research/validate/structural.go`. It may be too permissive or too provisional.
- Review whether `DecisionSpec.FollowUps` should be allowed to point to any entity type or only work packages/questions.

### What should be done in the future

- Add path-aware expected-kind checks for references if the product wants stronger constraints than “ID exists”.
- Add schema version migration before accepting schema versions beyond 1.

### Code review instructions

- Start with `pkg/research/graph/graph.go` to understand how IDs and references are extracted.
- Then review `pkg/research/validate/structural.go` for validation semantics.
- Inspect invalid fixtures under `testdata/fixtures/invalid_*` and their `validation.golden.json` files.
- Validate with `GOWORK=off go test ./...`.

### Technical details

Validation command:

```bash
GOWORK=off go test ./...
```

## Step 5: Defer Project-Local Plugin Runtime but Prepare the Core

After Phase 1 and Phase 2, we revisited the plugin model. The new requirement is that created research projects may eventually carry their own scripts or plugins, similar to `devctl`. I inspected the `devctl` plugin authoring docs and protocol/runtime files, then wrote a second design document that preserves the later design without pulling process execution into the current implementation phases.

The immediate code change is deliberately small: unknown review rule types now produce warnings instead of errors. This makes the current IR forward-compatible with plugin-defined review rules while still surfacing likely typos. The executable plugin runtime remains deferred.

### Prompt Context

**User prompt (verbatim):** "Ok, create a second design document for this (for later), and then update the current design document and potentially code to do the necessary changes."

**Assistant interpretation:** Document the later project-local plugin runtime design, update the current implementation guide to reserve compatibility points, and make any small code changes needed now.

**Inferred user intent:** The user wants to validate the plugin direction without derailing the current implementation, while ensuring current code does not make later plugin-backed rules impossible.

**Commit (code):** pending at time of diary entry — "Plan deferred project plugin runtime"

### What I did

- Added `design-doc/02-deferred-project-local-plugin-runtime-design.md`.
- Updated the current implementation guide with a deferred project-local plugin section.
- Added a deferred Phase 10 task section for executable plugin runtime work.
- Changed unknown review rule type validation from error to warning.
- Added `testdata/fixtures/valid_plugin_defined_rule/project.yaml`.
- Added a test proving unknown plugin-defined rules warn but do not fail validation.
- Fixed work-package cycle validation traversal order to keep golden output deterministic.
- Ran `GOWORK=off go test ./...` successfully.

### Why

- Project-local plugin execution adds process lifecycle, protocol validation, timeouts, trust boundaries, and patch semantics. It should not block the current core implementation.
- The current core should nevertheless accept plugin-backed declarations as forward-compatible metadata.

### What worked

- The existing validation result shape is already suitable as a future plugin payload.
- The existing `ReviewRuleSpec` is sufficient to represent plugin-backed rule declarations.
- Treating unknown rule types as warnings preserves strict visibility without blocking forward-compatible specs.

### What didn't work

- The new test run exposed nondeterminism in dependency-cycle validation. The cycle detector iterated a Go map, so the golden output sometimes reported the cycle from `WP-001` and sometimes from `WP-002`.

Exact failing symptom:

```text
validation output mismatch
want: workPackages[0].dependsOn / WP-001
got:  workPackages[1].dependsOn / WP-002
```

The fix was to sort work-package IDs before traversing dependency cycles.

### What I learned

- Golden validation tests are useful beyond their immediate target; they caught nondeterministic traversal after an unrelated plugin-rule test was added.
- Plugin compatibility mostly requires validation policy changes now, not runtime changes.

### What was tricky to build

- The main design tension is strictness. Unknown review rule types can be typos, but they can also be valid future plugin-backed rules. The chosen compromise is warning now, with future strictness modes once plugin capability resolution exists.

### What warrants a second pair of eyes

- Review whether unknown rule types should warn only when the rule type contains a namespace such as `cpu-gpu.*`, or whether every unknown type should warn.
- Review whether the reserved plugin config name should be `researchctl.plugins.yaml`, `.researchctl/plugins.yaml`, or both.

### What should be done in the future

- Do not implement process plugins until the deferred Phase 10 prerequisites are intentionally started.
- When Phase 10 begins, use the deferred design document as the protocol guide.

### Code review instructions

- Read `design-doc/02-deferred-project-local-plugin-runtime-design.md` first.
- Review the new compatibility section in `design-doc/01-initial-implementation-design-and-intern-guide.md`.
- Review `pkg/research/validate/structural.go` for the warning behavior and deterministic cycle traversal.
- Validate with `GOWORK=off go test ./...`.

### Technical details

Validation command:

```bash
GOWORK=off go test ./...
```

## Step 6: Implement Phase 3 CLI Skeleton

Phase 3 introduced the first executable `researchctl` command surface. The root command now executes through Cobra, initializes Glazed logging flags, and provides `validate`, `export`, `status`, and a Phase 5 placeholder for `apply --dry-run`.

The implementation is intentionally thin. It delegates project loading to a reusable loader package, validation to `pkg/research/validate`, and serialization to `pkg/research/spec`. The CLI does not own graph semantics. That keeps the command layer replaceable and makes the same core usable from the future JavaScript grammar layer.

### Prompt Context

**User prompt (verbatim):** "phase 3 and 4 do it"

**Assistant interpretation:** Implement all Phase 3 and Phase 4 checklist items, commit at appropriate intervals, and keep the diary and task tracking updated.

**Inferred user intent:** The user wants the CLI and go-go-goja grammar surface implemented now, building on the completed IR and validation layers.

**Commit (code):** pending at time of diary entry — "Implement researchctl CLI and JS grammar"

### What I did

- Replaced the empty `cmd/researchctl/main.go` with root command execution.
- Added `cmd/researchctl/cmds` with root, validate, export, status, apply placeholder, and output helpers.
- Added Glazed logging flag initialization on the root command.
- Added `pkg/research/projectio` to load YAML, JSON, and trusted JavaScript project files.
- Added command tests for valid validation, invalid validation, export, and status.
- Ran smoke commands for `validate`, `export`, and `status`.

### Why

- Phase 3 needs a usable command surface before filesystem writing and review gates are added.
- Keeping project loading separate prepares Phase 4 JavaScript loading and Phase 5 apply behavior.

### What worked

- The CLI can validate YAML fixtures and return non-zero on validation errors.
- The CLI can export a JavaScript-created project as JSON.
- The status command reports entity counts and status counts from the simulation sprint fixture.

### What didn't work

- Initial test runs failed because new imports were not represented in `go.mod`/`go.sum` after adding CLI and go-go-goja packages. Running `GOWORK=off go get ...` and `GOWORK=off go mod tidy` resolved the dependency set.

### What I learned

- The project now requires Go 1.26.1 because `go-go-goja v0.10.1` requires it.
- The CLI is currently Cobra-based with Glazed logging and structured JSON/YAML output helpers. Later Glazed row integration can replace or wrap these commands if needed.

### What was tricky to build

- Loading JavaScript project files required wrapping scripts in a CommonJS-like `module.exports` shim because `vm.RunScript` does not provide Node's module variables automatically.
- The loader must run inside the go-go-goja runtime so `require("researchctl")` is available.

### What warrants a second pair of eyes

- Review whether Phase 3 should use full Glazed command interfaces now or whether Cobra plus Glazed logging and structured output is acceptable until command behavior stabilizes.
- Review whether `apply --dry-run` should remain a placeholder or be removed until Phase 5.

### What should be done in the future

- Phase 5 should replace the apply placeholder with real filesystem planning.
- Phase 3 command output should be harmonized with Glazed output modes if richer table/CSV behavior is required.

### Code review instructions

- Start with `cmd/researchctl/cmds/root.go` and `cmd/researchctl/main.go`.
- Review `cmd/researchctl/cmds/validate.go`, `export.go`, and `status.go`.
- Review `pkg/research/projectio/load.go` for project file loading.
- Validate with `GOWORK=off go test ./...` and smoke commands.

### Technical details

Smoke commands:

```bash
GOWORK=off go run ./cmd/researchctl validate testdata/fixtures/valid_minimal_project/project.yaml --output json
GOWORK=off go run ./cmd/researchctl export examples/projects/minimal.js --format json
GOWORK=off go run ./cmd/researchctl status --project testdata/fixtures/valid_simulation_sprint/project.yaml --output json
```

## Step 7: Implement Phase 4 go-go-goja Grammar Module

Phase 4 added the JavaScript-facing authoring layer. Scripts can now call `require("researchctl")`, create a project with a fluent builder, add graph entities, call `toSpec()`, and validate the result through the same Go validation package used by the CLI.

The grammar module follows the existing go-go-goja native module pattern: it implements `modules.NativeModule`, registers itself in `init()`, exposes exports through a loader, and implements `modules.TypeScriptDeclarer` for declaration generation. The builder API is backed by Go structs rather than a parallel JavaScript data model.

### Prompt Context

**User prompt (verbatim):** (same as Step 6)

**Assistant interpretation:** Complete the go-go-goja native module and JavaScript builder API phase.

**Inferred user intent:** The user wants `researchctl` project definitions to be scriptable and compatible with the go-go-goja/jsverbs ecosystem.

**Commit (code):** pending at time of diary entry — "Implement researchctl CLI and JS grammar"

### What I did

- Created `pkg/gojamodules/researchctl`.
- Implemented `modules.NativeModule` with module name `researchctl`.
- Implemented `project(name)`, `fromSpec(spec)`, and `validate(spec)` exports.
- Implemented `ProjectBuilder` with fluent methods for all first-version entities.
- Implemented entity builder methods for goals, questions, hypotheses, work packages, experiments, sources, evidence, decisions, reports, review rules, and views.
- Implemented `toSpec()` and builder-local `validate()`.
- Implemented initial TypeScript declaration support and a golden declaration test.
- Added JavaScript project fixtures under `examples/projects`.
- Added go-go-goja runtime tests and project-loader tests.

### Why

- The imported spec is grammar-oriented. A Go-only CLI would not satisfy the intended authoring experience.
- JavaScript project files allow reusable project templates and later jsverbs examples without adding Node.js as a runtime dependency.

### What worked

- Direct `require("researchctl")` tests pass through `engine.NewRuntimeFactoryBuilder().UseModuleMiddleware(engine.MiddlewareOnly("researchctl"))`.
- JavaScript fixtures load through the CLI/project loader and validate with the Go validator.
- TypeScript declaration text is covered by a golden file.

### What didn't work

- The first JavaScript project loader implementation returned an empty spec because it exported a Go-backed object through generic JSON encoding outside the VM. The fix was to call `toSpec()` inside the VM and use `vm.ExportTo` into `spec.ResearchProjectSpec` before leaving the owner callback.

### What I learned

- Go-backed builder objects are convenient for fluent APIs, but exporting them must happen inside the VM where goja understands the object wrappers.
- The native module should keep JavaScript ergonomics thin and immediately map back to the Go IR.

### What was tricky to build

- Variadic builder methods such as `.asks("Q-001")`, `.testedBy("EXP-001")`, and `.block("summary", "GOAL-001")` required explicit Go function signatures that goja can call naturally.
- JavaScript option objects for artifact/source-claim methods are currently accepted as `map[string]any`; this is sufficient for fixtures but should get stronger codecs later.

### What warrants a second pair of eyes

- Review whether builder defaults such as `StatusDraft`, `PriorityP2`, and `ConfidenceUnknown` are the right defaults.
- Review whether `module.exports` shim loading should move into a reusable go-go-goja helper later.
- Review TypeScript declarations; they are intentionally broad for this phase and should become stricter as the API stabilizes.

### What should be done in the future

- Phase 8 should add jsverbs examples that use this module directly.
- Later phases should add stronger option-object decoding and richer TypeScript declarations.

### Code review instructions

- Start with `pkg/gojamodules/researchctl/module.go`.
- Then review `pkg/gojamodules/researchctl/builders.go`.
- Review `examples/projects/minimal.js` and `examples/projects/simulation_sprint.js`.
- Validate with `GOWORK=off go test ./...`.

### Technical details

Validation command:

```bash
GOWORK=off go test ./...
```

## Step 8: Review Phase 3/4 and Implement Phase 5 Filesystem Planning

Before starting Phase 5, I reviewed the Phase 3/4 implementation. The main issue I found was that JavaScript project loading created a go-go-goja runtime without narrowing default native modules. Since project files are trusted local code but still should receive only the capabilities they need, I changed the loader to use `engine.MiddlewareOnly("researchctl")`. That keeps the Phase 4 grammar available while avoiding accidental access to unrelated default modules.

Phase 5 then introduced deterministic filesystem planning. The new `pkg/research/filesystem` package converts a `ResearchProjectSpec` into a plan of files with explicit actions. The `apply --dry-run` command now loads YAML, JSON, or trusted JavaScript projects, validates the graph, builds the plan, and emits structured JSON/YAML that lists each planned file and action.

### Prompt Context

**User prompt (verbatim):** "this was work by your little brother (the last 2 phases or so), review the previous implementation work by your little brother, change things that might be a bit off

then 5-6"

**Assistant interpretation:** Review and tighten the previous Phase 3/4 work, then implement Phase 5 and Phase 6 completely.

**Inferred user intent:** The user wants quality control on the recently added CLI/JS grammar before adding filesystem planning and writes.

**Commit (code):** 0762177680ce8d49f034a4b5be35688d20f10522 — "Implement filesystem apply planning and writes"

### What I did

- Reviewed Phase 3/4 loader and CLI behavior.
- Restricted JavaScript project runtime module exposure to `researchctl` with `engine.MiddlewareOnly("researchctl")`.
- Created `pkg/research/filesystem`.
- Added deterministic slugging and safe ID-segment sanitization so generated paths cannot be escaped by IDs containing separators.
- Added `Plan`, `FilePlan`, and action constants.
- Implemented path generation for project YAML, hypotheses YAML, experiments, decisions, sources, reports, and views.
- Added generated-file markers to generated Markdown and YAML.
- Replaced the `apply --dry-run` placeholder with real plan generation.
- Added package tests for dry-run path/action planning.
- Added CLI tests for `apply --dry-run`.
- Added loader tests for JSON and TypeScript rejection.

### Why

- Phase 5 must make file changes inspectable before Phase 6 writes anything.
- The plan object is the boundary that future plugin patches can join later.
- Dry-run output must expose the same actions that writing will use.

### What worked

- The plan includes the expected files for the simulation-sprint fixture.
- Dry-run smoke against a YAML fixture produced create actions for project, hypotheses, experiment, decision, source, report, and view files.
- JavaScript project loading still works after restricting module middleware.

### What didn't work

- N/A

### What I learned

- Restricting module middleware in the loader is a low-cost safety improvement that does not interfere with the current grammar examples.
- Planning needs content and action classification together; otherwise Phase 6 would have to recompute file state.

### What was tricky to build

- The path layout has both machine-readable and human-readable needs. I used generated YAML for `research/project.yaml`, `research/hypotheses.yaml`, and each experiment's `experiment.yaml`, and generated Markdown for source cards, decisions, reports, views, and runbooks.
- IDs participate in filenames for traceability, but raw IDs cannot be trusted as path segments. The filesystem package now sanitizes IDs separately from title slugs, preserving common uppercase IDs like `EXP-001` while removing path separators.
- The task list asked for Glazed rows. The current CLI emits structured JSON/YAML plan data through the existing command output helper, which preserves machine readability. If richer Glazed table/CSV behavior is required, Phase 9 can convert these commands to full Glazed command implementations.

### What warrants a second pair of eyes

- Review the exact generated path layout before later phases rely on it.
- Review whether source cards should be `.md` or `.yaml`; I chose Markdown source cards because Phase 6 explicitly asked for a source-card template.

### What should be done in the future

- Add generated-file headers to any future templates.
- Add plugin patch integration to the same `filesystem.Plan` path later.

### Code review instructions

- Start with `pkg/research/filesystem/plan.go`.
- Review `pkg/research/filesystem/templates.go` for generated file content.
- Review `cmd/researchctl/cmds/apply.go` for command flow.
- Validate with `GOWORK=off go test ./...` and `researchctl apply --dry-run` smoke commands.

### Technical details

Smoke command:

```bash
GOWORK=off go run ./cmd/researchctl apply testdata/fixtures/valid_simulation_sprint/project.yaml --dry-run --out /tmp/researchctl-apply --output json
```

## Step 9: Implement Phase 6 Safe Filesystem Writer

Phase 6 made the filesystem plan executable. The writer creates parent directories, writes new generated files, updates files that contain the generated marker, skips up-to-date generated files, refuses to overwrite hand-authored files by default, and supports `--force` for intentional overwrites.

This keeps generated project material reproducible while protecting handwritten research notes. It also makes `apply` idempotent: running it a second time over the same output directory reports skip actions instead of rewriting unchanged files.

### Prompt Context

**User prompt (verbatim):** (same as Step 8)

**Assistant interpretation:** Complete safe filesystem writing and Phase 6 tests after planning is in place.

**Inferred user intent:** The user wants `apply` to actually materialize project files safely, not only print a plan.

**Commit (code):** 0762177680ce8d49f034a4b5be35688d20f10522 — "Implement filesystem apply planning and writes"

### What I did

- Implemented `filesystem.Execute` for executing a plan.
- Added conflict preflight so conflicts fail before any writes occur.
- Added parent directory creation.
- Added create/update-generated/update-forced/skip-existing behavior.
- Added `--force` to `researchctl apply`.
- Added default templates for experiment YAML, experiment runbook, decision Markdown, source-card Markdown, report Markdown, and view Markdown.
- Added tests for first apply, second idempotent plan, hand-authored conflict, generated-file update, and force behavior.
- Added CLI test that `apply` writes files.
- Ran full test suite and smoke commands.

### Why

- Safe writes are required before later phases can generate reports or views confidently.
- Conflict preflight prevents partial project corruption when one hand-authored file blocks an apply.

### What worked

- First apply creates files.
- Second plan skips unchanged files.
- Hand-authored files produce conflict actions and execution errors.
- Generated files can be updated.
- `--force` converts hand-authored conflicts into forced updates.

### What didn't work

- N/A

### What I learned

- A generated marker is sufficient for the first safe-write policy. More complex hand-edit preservation can be deferred until real editing workflows demand it.

### What was tricky to build

- The writer must preflight conflicts before writing any files. Without this, a plan with several creates and one conflict could partially apply and leave the project in a confusing state.
- Force semantics needed a distinct `update-forced` action internally. Dry-run still includes the required create/update/skip/conflict style actions, while forced writes are explicit when requested.

### What warrants a second pair of eyes

- Review whether forced writes should require an additional prompt in interactive contexts later.
- Review whether generated marker detection should require the marker on the first line only.

### What should be done in the future

- Add richer templates once review rules and report rendering are implemented.
- Consider preserving hand-edit regions inside generated Markdown if needed.

### Code review instructions

- Start with `pkg/research/filesystem/write.go`.
- Then review `pkg/research/filesystem/plan_test.go`.
- Review `cmd/researchctl/cmds/apply.go` for force and dry-run behavior.
- Validate with `GOWORK=off go test ./...` and real `apply` smoke commands.

### Technical details

Validation commands:

```bash
GOWORK=off go test ./...
GOWORK=off go run ./cmd/researchctl apply examples/projects/minimal.js --out /tmp/researchctl-apply --output json
```

## Step 10: Implement Phase 7 Review Rules and Report Rendering

Phase 7 added the first completion semantics on top of the structural graph validator. `researchctl check-done` now validates the project first, finds one entity by ID, applies matching review rules, emits actionable findings, and returns non-zero when gates fail.

The same phase added Markdown report rendering. Reports select graph entities and compose typed blocks such as summary, hypotheses, experiments, evidence, decisions, source cards, and risks. The renderer is intentionally registry-based so future plugin report blocks can join the same dispatch path.

### Prompt Context

**User prompt (verbatim):** "phase 7 8 9"

**Assistant interpretation:** Implement the next three ticket phases: review rules/reports, jsverbs/plugin scaffolding, and documentation/release readiness.

**Inferred user intent:** The user wants the prototype brought to a complete first usable milestone rather than stopping at filesystem apply.

**Commit (code):** aaa9b707c34559db9d4c70972c977c300cdc4728 — "Implement review rules reports jsverbs and docs"

### What I did

- Added `pkg/research/plugin` registry contracts used by review rules and report rendering.
- Added `pkg/research/rules` with built-in `done-experiment`, `accepted-decision`, and `resolved-hypothesis` gates.
- Added `researchctl check-done <entity-id> --project <file>`.
- Added complete and incomplete fixture projects for completion-rule tests.
- Added `pkg/research/render` with Markdown report block rendering.
- Added `researchctl render <report-id> --project <file>`.
- Added golden Markdown report tests.
- Added CLI tests and smoke commands for `check-done` and `render`.

### Why

- Structural validation proves the graph is well-formed; completion rules prove a specific entity is ready for a workflow transition.
- Reports make the graph useful to humans by turning selected nodes into reviewable Markdown.

### What worked

- `check-done` succeeds for the complete fixture and fails with actionable hints for the incomplete fixture.
- `render` produces stable Markdown that matches the golden fixture.
- The registry boundary worked for both built-in review rules and report blocks.

### What didn't work

- Initially, failing commands printed a full help suggestion in addition to the structured failure. I set `SilenceUsage: true` on the root command so validation-style failures do not dump usage text.

### What I learned

- The existing `graph.Index` stores source pointers, which made per-entity rule checks and renderer dispatch straightforward.
- Review rules should run after structural validation; otherwise missing references can hide or distort completion failures.

### What was tricky to build

- The rule registry needed to be generic enough for Phase 8 plugin scaffolding but concrete enough to support Phase 7 immediately. I put the contracts in `pkg/research/plugin` and kept built-ins in `pkg/research/rules` and `pkg/research/render`.
- Report blocks need sensible default selection. If a block has explicit refs it renders those; otherwise it falls back to report includes and then all graph nodes of the relevant kind.

### What warrants a second pair of eyes

- Review whether the built-in rule criteria are strict enough for real teams. They are intentionally simple v1 gates.
- Review the report block output format before downstream docs or PDFs depend on it.

### What should be done in the future

- Add richer artifact/result checks once experiments can record produced artifacts.
- Add custom report block rendering through the deferred executable plugin runtime.

### Code review instructions

- Start with `pkg/research/rules/rules.go` and `cmd/researchctl/cmds/check_done.go`.
- Then review `pkg/research/render/render.go` and `cmd/researchctl/cmds/render.go`.
- Validate with `GOWORK=off go test ./... -count=1`, `researchctl check-done`, and `researchctl render` smoke commands.

### Technical details

Smoke commands:

```bash
GOWORK=off go run ./cmd/researchctl check-done EXP-DONE --project testdata/fixtures/complete_done_project/project.yaml --output json
GOWORK=off go run ./cmd/researchctl render RPT-DONE --project testdata/fixtures/complete_done_project/project.yaml
```

## Step 11: Implement Phase 8 jsverbs Examples and Plugin Scaffolding

Phase 8 added examples for the go-go-goja/jsverbs layer without moving core command behavior into JavaScript. The examples exercise the same `require("researchctl")` module used by JavaScript project files and prove that scripts can build, validate, and summarize project graphs.

The plugin scaffolding also became explicit. The registry now has contracts for templates, review rules, report blocks, source importers, evidence validators, and view renderers, plus examples for a custom review rule and report block.

### Prompt Context

**User prompt (verbatim):** (same as Step 10)

**Assistant interpretation:** Add JavaScript verb examples and in-process plugin scaffolding after Phase 7 core behavior is in place.

**Inferred user intent:** The user wants researchctl to align with the surrounding go-go-goja/jsverbs ecosystem while keeping the executable plugin runtime deferred.

**Commit (code):** aaa9b707c34559db9d4c70972c977c300cdc4728 — "Implement review rules reports jsverbs and docs"

### What I did

- Added `examples/jsverbs/research.js`.
- Added jsverbs for building a minimal project, validating a fixture-style project, and rendering a status summary.
- Added jsverbs scan tests.
- Added a go-go-goja invocation test that runs a jsverb with only the `researchctl` module exposed.
- Added `examples/plugins/researchctlplugins` with a custom tag review rule and one-line summary report block.
- Added registry duplicate-registration tests.

### Why

- jsverbs should be an example and extension surface, not the core implementation mechanism.
- In-process plugin contracts make future executable plugin adapters easier to write because they already have stable Go interfaces to target.

### What worked

- `jsverbs.ScanDir` discovers all three researchctl example verbs.
- `registry.InvokeInRuntime` successfully invokes the validation jsverb inside a go-go-goja runtime.
- Duplicate plugin registration tests catch accidental type/name collisions.

### What didn't work

- The first jsverbs attempt used kebab-case names in `__verb__`, but jsverbs expects the actual JavaScript function name there. The scan failed with `research.js references unknown function "build-minimal-project"`. I changed the metadata calls to `buildMinimalProject`, `validateFixtureProject`, and `renderStatusSummary`; jsverbs still exposes the expected kebab-case command names.
- The validation jsverb initially read `result.issues.length`, but exported Go structs expose `Issues` in this runtime path. I made the example accept either `issues` or `Issues`.

### What I learned

- jsverbs discovery and invocation are sensitive to the difference between JavaScript function names and CLI verb names.
- Reusing a caller-owned runtime is the right smoke-test shape for future host integration because it lets the host control module middleware.

### What was tricky to build

- The default jsverbs runtime would not know about the local `researchctl` module unless the test imports it and builds a runtime with `engine.MiddlewareOnly("researchctl")`. The test now mirrors the intended trusted module boundary.

### What warrants a second pair of eyes

- Review whether jsverbs examples should grow into a dedicated `researchctl verbs` command later or remain examples only.
- Review the plugin contracts before the deferred process runtime uses them as stable adapter targets.

### What should be done in the future

- Add executable plugin adapters for the contracts in the deferred Phase 10.
- Add source importer and view renderer examples once those workflows are implemented.

### Code review instructions

- Start with `examples/jsverbs/research.js` and `pkg/gojamodules/researchctl/jsverbs_test.go`.
- Then review `pkg/research/plugin/registry.go` and `examples/plugins/researchctlplugins/examples.go`.
- Validate with `GOWORK=off go test ./pkg/gojamodules/researchctl -run 'TestResearchctlJsverb' -count=1`.

### Technical details

Original failing scan:

```text
scan jsverbs: research.js references unknown function "build-minimal-project"
```

## Step 12: Implement Phase 9 Documentation, Help, and Release Readiness

Phase 9 turned the prototype into a first usable milestone. I replaced the placeholder README, added embedded Glazed help pages, wired help into the Cobra root, updated CI smoke commands, corrected GoReleaser paths, and ran the release-readiness validation suite.

This phase also exposed some cleanup work from earlier phases. `make lint` found a few issues in existing and new code, including an unchecked file close, exhaustive switch omissions, and one unused renderer helper. I fixed those before considering the milestone complete.

### Prompt Context

**User prompt (verbatim):** (same as Step 10)

**Assistant interpretation:** Finish documentation, help, CI/release readiness, validations, and final handoff tasks for the current milestone.

**Inferred user intent:** The user wants the branch to be reviewable and close to PR-ready after phases 7 through 9.

**Commit (code):** aaa9b707c34559db9d4c70972c977c300cdc4728 — "Implement review rules reports jsverbs and docs"

### What I did

- Rewrote `README.md` with overview, graph model, YAML format, JavaScript grammar, CLI commands, safe writer behavior, trusted-input boundary, rules, reports, jsverbs, and development commands.
- Added embedded Glazed help pages for getting started, YAML reference, JavaScript grammar, and validation/completion rules.
- Wired help pages into `cmd/researchctl` with `help.NewHelpSystem()` and `help_cmd.SetupCobraRootCommandE`.
- Added required help-related `go.sum` entries via `go get`/`go mod tidy`.
- Updated GitHub Actions smoke commands to exercise real `validate`, `apply --dry-run`, `check-done`, and `render` behavior.
- Updated `.goreleaser.yaml` from template `XXX` values to `researchctl` and `./cmd/researchctl`.
- Ran `make test`, `make logcopter-check`, `make lint`, `GOWORK=off go test ./... -count=1`, CLI smoke commands, jsverbs smoke tests, and `docmgr doctor`.

### Why

- A CLI milestone is not review-ready without user-facing documentation and validation commands that prove real behavior.
- Glazed help pages make the CLI self-documenting and exportable later.
- CI and GoReleaser still contained template placeholders and needed to match the actual binary path.

### What worked

- `make test` passes.
- `make logcopter-check` passes after generating logcopter files.
- `make lint` passes after cleanup.
- `GOWORK=off go test ./... -count=1` passes.
- Help topic lookup works with `researchctl help researchctl-getting-started`.
- `docmgr doctor --ticket RESEARCHCTL-001 --stale-after 30` passes.

### What didn't work

- `make logcopter-check` initially failed with `logcopter-gen: generated file is not current: .../pkg/gojamodules/researchctl/logcopter.go`. I ran `make logcopter-generate` and reran the check successfully.
- `make lint` initially failed with:
  - `pkg/research/spec/types.go:290:15: Error return value of f.Close is not checked (errcheck)`
  - `pkg/research/filesystem/write.go:29:3: missing cases in switch of type filesystem.Action: filesystem.ActionConflict (exhaustive)`
  - `pkg/research/validate/result.go:77:2: missing cases in switch of type validate.Severity: validate.SeverityInfo (exhaustive)`
  - `pkg/research/render/render.go:96:6: func titleOf is unused (unused)`
- A smoke summary script attempted `len(validate.issues)` while validation emits `null` for no issues. The CLI itself succeeded; the summary script was corrected mentally to treat null as zero.

### What I learned

- Wiring Glazed help pulls in additional help/rendering dependency checks, so `go.sum` must be refreshed when the help system is imported.
- The logcopter check is useful even for packages without explicit logging because generated coverage files must stay current.

### What was tricky to build

- Glazed help should be wired once on the root command after child commands and logging flags are configured. I added docs through a small embedded `cmd/researchctl/doc` package to keep the CLI wiring clean.
- Release readiness touched generated files, dependencies, docs, workflows, and command behavior. Running validation in the right order made failures easier to isolate: generate first, then test, logcopter-check, lint, full count=1 tests, smoke commands, doctor.

### What warrants a second pair of eyes

- Review the added indirect dependencies from Glazed help wiring.
- Review the GitHub Actions smoke commands for CI runtime assumptions.
- Review whether `validate` should emit `[]` instead of `null` for empty issue lists in a future polish pass.

### What should be done in the future

- Add a first-class CLI smoke script if the project wants repeatable local smoke checks outside GitHub Actions.
- Implement deferred executable plugin runtime from Phase 10 when the core contracts settle.

### Code review instructions

- Start with `README.md` and `cmd/researchctl/doc/*.md` for user-facing documentation.
- Review `cmd/researchctl/cmds/root.go` for help wiring and command registration.
- Review `.github/workflows/push.yml` and `.goreleaser.yaml` for release readiness.
- Validate with `make test`, `make logcopter-check`, `make lint`, `GOWORK=off go test ./... -count=1`, and the CLI smoke commands below.

### Technical details

Validation commands run:

```bash
make test
make logcopter-check
make lint
GOWORK=off go test ./... -count=1
GOWORK=off go test ./pkg/gojamodules/researchctl -run 'TestResearchctlJsverb' -count=1
GOWORK=off go run ./cmd/researchctl validate testdata/fixtures/valid_simulation_sprint/project.yaml --output json
GOWORK=off go run ./cmd/researchctl apply testdata/fixtures/valid_simulation_sprint/project.yaml --dry-run --out "$TMP" --output json
GOWORK=off go run ./cmd/researchctl check-done EXP-DONE --project testdata/fixtures/complete_done_project/project.yaml --output json
GOWORK=off go run ./cmd/researchctl render RPT-DONE --project testdata/fixtures/complete_done_project/project.yaml
GOWORK=off go run ./cmd/researchctl help researchctl-getting-started
docmgr doctor --ticket RESEARCHCTL-001 --stale-after 30
```
