# Tasks

## Phase 0 — Project Planning and Tracking

- [x] Create docmgr ticket `RESEARCHCTL-001`.
- [x] Import `researchctl_grammar_api_core_spec.md` into ticket sources.
- [x] Import `ChatGPT-CPU-GPU_Codesign_Architectures(1).md` into ticket sources as context.
- [x] Write intern-facing design and implementation guide.
- [x] Write imported source context summary.
- [x] Start chronological investigation diary.
- [x] Upload authored design bundle to reMarkable.
- [x] Expand this task list into detailed phases and implementation checkpoints.

## Phase 1 — Core IR Package (`pkg/research/spec`)

### 1.1 Package skeleton

- [x] Create `pkg/research/spec` package.
- [x] Add package documentation explaining that the IR is the canonical project graph representation.
- [x] Define `ResearchProjectSpec` root type.
- [x] Define shared scalar aliases: `ID`, `Status`, `Priority`, `Confidence`, and JSON metadata types.
- [x] Define constants for supported schema version and `kind: ResearchProject`.

### 1.2 Entity types

- [x] Define `GoalSpec`.
- [x] Define `QuestionSpec`.
- [x] Define `HypothesisSpec`.
- [x] Define `WorkPackageSpec`.
- [x] Define `ExperimentSpec`.
- [x] Define `ArtifactExpectationSpec`.
- [x] Define `MetricExpectationSpec`.
- [x] Define `SourceSpec`.
- [x] Define `SourceClaimSpec`.
- [x] Define `EvidenceSpec`.
- [x] Define `DecisionSpec`.
- [x] Define `ReportSpec` and report block specs.
- [x] Define `ReviewRuleSpec`.
- [x] Define `ViewSpec`.
- [x] Define `PluginUseSpec`.

### 1.3 Serialization helpers

- [x] Add JSON/YAML struct tags to all public IR types.
- [x] Add `ReadProject(path string)` helper.
- [x] Add `DecodeProjectYAML(io.Reader)` helper.
- [x] Add `DecodeProjectJSON(io.Reader)` helper.
- [x] Add `WriteProjectYAML(io.Writer, *ResearchProjectSpec)` helper.
- [x] Add `WriteProjectJSON(io.Writer, *ResearchProjectSpec, pretty bool)` helper.
- [x] Ensure empty slices serialize consistently where golden tests require stable output.

### 1.4 Initial tests and fixtures

- [x] Create `testdata/fixtures/valid_minimal_project/project.yaml`.
- [x] Create `testdata/fixtures/valid_simulation_sprint/project.yaml`.
- [x] Add YAML round-trip test for the minimal fixture.
- [x] Add JSON round-trip test for the minimal fixture.
- [x] Add test that `schemaVersion` and `kind` survive round-trip.
- [x] Add test that all entity arrays survive round-trip.

### 1.5 Phase validation

- [x] Run `gofmt ./pkg/research/spec`.
- [x] Run `GOWORK=off go test ./...`.
- [x] Commit Phase 1 with a focused commit message.
- [x] Update diary with Phase 1 implementation notes, failures, and validation output.

## Phase 2 — Graph Index and Structural Validation

### 2.1 Graph index package

- [x] Create `pkg/research/graph` package.
- [x] Define `NodeKind` constants for every entity type.
- [x] Define `Node` wrapper with ID, kind, title/path, and source pointer.
- [x] Define `Reference` with `From`, `To`, `Kind`, and `Path`.
- [x] Implement `NewIndex(project *spec.ResearchProjectSpec)`.
- [x] Implement `Find(id spec.ID)`.
- [x] Implement `MustFind(id spec.ID)` or avoid panics and document the choice.
- [x] Implement reference extraction for goals → questions.
- [x] Implement reference extraction for questions → hypotheses and sources.
- [x] Implement reference extraction for hypotheses → experiments, evidence, decisions.
- [x] Implement reference extraction for work packages → dependencies, blockers, inputs, outputs.
- [x] Implement reference extraction for experiments → hypotheses and work packages.
- [x] Implement reference extraction for sources → hypotheses and experiments.
- [x] Implement reference extraction for evidence → supports/rejects/inconclusive IDs.
- [x] Implement reference extraction for decisions → evidence, supersedes, follow-ups.
- [x] Implement reference extraction for reports/views/review rules as needed.

### 2.2 Validation result model

- [x] Create `pkg/research/validate` package.
- [x] Define `Severity` constants: error, warning, info.
- [x] Define `Issue` with severity, code, path, entity ID, and message.
- [x] Define `Result` with issue list and `OK()` helper.
- [x] Add helpers for adding errors and warnings.
- [x] Add stable sorting for validation issues.
- [x] Add JSON/YAML tags to validation output for Glazed command use.

### 2.3 Structural validators

- [x] Validate supported schema version.
- [x] Validate `kind == ResearchProject`.
- [x] Validate non-empty project name.
- [x] Validate non-empty entity IDs.
- [x] Validate global ID uniqueness across entity types.
- [x] Validate references point to existing IDs.
- [x] Validate status enum values.
- [x] Validate priority enum values.
- [x] Validate confidence enum values.
- [x] Validate required fields per entity type.
- [x] Validate report blocks reference known entities.
- [x] Validate review rules reference known rule types or defer plugin-backed checks cleanly.
- [x] Validate work-package dependency cycles.

### 2.4 Invalid fixtures

- [x] Create `testdata/fixtures/invalid_duplicate_ids/project.yaml`.
- [x] Create `testdata/fixtures/invalid_missing_reference/project.yaml`.
- [x] Create `testdata/fixtures/invalid_status/project.yaml`.
- [x] Create `testdata/fixtures/invalid_cycle/project.yaml`.
- [x] Add golden validation output for each invalid fixture.

### 2.5 Phase validation

- [x] Run `gofmt ./pkg/research/graph ./pkg/research/validate`.
- [x] Run `GOWORK=off go test ./...`.
- [x] Commit Phase 2 with a focused commit message.
- [x] Update diary with Phase 2 implementation notes, failures, and validation output.

## Phase 3 — Glazed CLI Skeleton

### 3.1 Root command

- [x] Create `cmd/researchctl/cmds/root.go` or equivalent package.
- [x] Replace empty `cmd/researchctl/main.go` with root command execution.
- [x] Add Glazed logging initialization.
- [x] Add stable command help text.
- [x] Add global `--project` flag where appropriate.
- [x] Add global output integration through Glazed defaults.

### 3.2 `validate` command

- [x] Implement `researchctl validate <project.yaml|project.json>`.
- [x] Load project through `pkg/research/spec`.
- [x] Run structural validation.
- [x] Emit validation issues as Glazed rows.
- [x] Return non-zero exit status on validation errors.
- [x] Add command tests for valid and invalid fixtures.

### 3.3 `export` command

- [x] Implement `researchctl export <project.yaml|project.json> --format yaml|json`.
- [x] Confirm YAML → JSON conversion.
- [x] Confirm JSON → YAML conversion.
- [x] Add pretty JSON option if not already covered by output mode.
- [x] Add tests for deterministic output.

### 3.4 `status` placeholder

- [x] Implement minimal `researchctl status --project <path>`.
- [x] Emit counts by entity type.
- [x] Emit counts by status where useful.
- [x] Add tests for the simulation sprint fixture.

### 3.5 Phase validation

- [x] Run `gofmt ./cmd/researchctl ./pkg/research/...`.
- [x] Run `GOWORK=off go test ./...`.
- [x] Run smoke commands against fixtures.
- [x] Commit Phase 3 with a focused commit message.
- [x] Update diary with Phase 3 implementation notes, failures, and validation output.

## Phase 4 — go-go-goja Grammar Module

### 4.1 Native module skeleton

- [x] Create `pkg/gojamodules/researchctl` package.
- [x] Implement `modules.NativeModule` with name `researchctl`.
- [x] Add compile-time interface assertion.
- [x] Implement module `Doc()`.
- [x] Implement `Loader(*goja.Runtime, *goja.Object)`.
- [x] Register the module in `init()`.
- [x] Add direct require test through go-go-goja runtime factory.

### 4.2 Builder API

- [x] Implement `project(name)` export.
- [x] Implement `fromSpec(spec)` export.
- [x] Implement `validate(spec)` export.
- [x] Implement `ProjectBuilder.describe()`.
- [x] Implement `ProjectBuilder.goal()`.
- [x] Implement `ProjectBuilder.question()`.
- [x] Implement `ProjectBuilder.hypothesis()`.
- [x] Implement `ProjectBuilder.workPackage()`.
- [x] Implement `ProjectBuilder.experiment()`.
- [x] Implement `ProjectBuilder.source()`.
- [x] Implement `ProjectBuilder.evidence()`.
- [x] Implement `ProjectBuilder.decision()`.
- [x] Implement `ProjectBuilder.report()`.
- [x] Implement `ProjectBuilder.reviewRule()`.
- [x] Implement `ProjectBuilder.view()`.
- [x] Implement `ProjectBuilder.toSpec()`.

### 4.3 Entity builder methods

- [x] Implement `GoalBuilder` methods.
- [x] Implement `QuestionBuilder` methods.
- [x] Implement `HypothesisBuilder` methods.
- [x] Implement `WorkPackageBuilder` methods.
- [x] Implement `ExperimentBuilder` methods.
- [x] Implement `SourceBuilder` methods.
- [x] Implement `EvidenceBuilder` methods.
- [x] Implement `DecisionBuilder` methods.
- [x] Implement `ReportBuilder` methods.
- [x] Implement `ReviewRuleBuilder` methods.
- [x] Implement `ViewBuilder` methods.

### 4.4 TypeScript declaration surface

- [x] Implement `modules.TypeScriptDeclarer`.
- [x] Add initial declaration for `ResearchProjectSpec`.
- [x] Add declaration for `project()`, `fromSpec()`, and `validate()`.
- [x] Add declaration for all builder interfaces used by fixtures.
- [x] Add golden `.d.ts` test.

### 4.5 Phase validation

- [x] Add JavaScript fixture that creates a minimal project.
- [x] Add JavaScript fixture that creates the simulation sprint project.
- [x] Test JS fixture → Go `ResearchProjectSpec` equality with YAML fixture.
- [x] Run `GOWORK=off go test ./...`.
- [x] Commit Phase 4 with a focused commit message.
- [x] Update diary with Phase 4 implementation notes, failures, and validation output.

## Phase 5 — Project Loader and `apply --dry-run`

### 5.1 Project loading

- [x] Create loader package or command helper for project inputs.
- [x] Load `.yaml` and `.yml` files.
- [x] Load `.json` files.
- [x] Load trusted `.js` project files through go-go-goja.
- [x] Decide whether `.ts` is rejected with a clear message or transpiled in this phase.
- [x] Add tests for every supported extension.

### 5.2 Filesystem planning

- [x] Create `pkg/research/filesystem` package.
- [x] Define `Plan` and `FilePlan` types.
- [x] Implement deterministic slugging.
- [x] Implement path generation for `research/project.yaml`.
- [x] Implement path generation for `research/hypotheses.yaml`.
- [x] Implement path generation for decisions.
- [x] Implement path generation for sources.
- [x] Implement path generation for reports.
- [x] Implement path generation for views.
- [x] Implement path generation for experiments.
- [x] Include generated-file markers in generated Markdown.

### 5.3 `apply --dry-run`

- [x] Implement `researchctl apply <project> --dry-run`.
- [x] Emit planned files as Glazed rows.
- [x] Include action field: create, update-generated, skip-existing, conflict.
- [x] Add tests for deterministic dry-run output.

### 5.4 Phase validation

- [x] Run `GOWORK=off go test ./...`.
- [x] Run `researchctl apply` dry-run smoke command against JS and YAML fixtures.
- [x] Commit Phase 5 with a focused commit message.
- [x] Update diary with Phase 5 implementation notes, failures, and validation output.

## Phase 6 — Safe Filesystem Writer

### 6.1 Write behavior

- [x] Implement write execution from a `filesystem.Plan`.
- [x] Create parent directories as needed.
- [x] Write new files.
- [x] Update generated files.
- [x] Skip existing hand-authored files by default.
- [x] Report conflicts without partially corrupting output.
- [x] Implement `--force` behavior.
- [x] Ensure write operation is idempotent.

### 6.2 Templates

- [x] Add default experiment YAML template.
- [x] Add default experiment runbook Markdown template.
- [x] Add default decision Markdown template.
- [x] Add default source-card template.
- [x] Add default report Markdown template.
- [x] Add default status/view Markdown template.

### 6.3 Integration tests

- [x] Test first apply creates expected tree.
- [x] Test second apply is idempotent.
- [x] Test hand-authored file is not overwritten.
- [x] Test generated file is updated safely.
- [x] Test `--force` overwrites where documented.

### 6.4 Phase validation

- [x] Run `GOWORK=off go test ./...`.
- [x] Commit Phase 6 with a focused commit message.
- [x] Update diary with Phase 6 implementation notes, failures, and validation output.

## Phase 7 — Review Rules, `check-done`, and Reports

### 7.1 Review rules

- [ ] Create `pkg/research/rules` package.
- [ ] Implement done-experiment rule.
- [ ] Implement accepted-decision rule.
- [ ] Implement supported/rejected-hypothesis rule.
- [ ] Add rule registry in `pkg/research/plugin` or equivalent.
- [ ] Add tests for each rule.

### 7.2 `check-done` command

- [ ] Implement `researchctl check-done <entity-id>`.
- [ ] Run structural validation before review validation.
- [ ] Emit actionable rule failures as rows.
- [ ] Return non-zero on failed gates.
- [ ] Add incomplete and complete fixture tests.

### 7.3 Report rendering

- [ ] Create `pkg/research/render` package.
- [ ] Implement report block renderer interface.
- [ ] Implement summary block.
- [ ] Implement hypotheses block.
- [ ] Implement experiments block.
- [ ] Implement evidence block.
- [ ] Implement decisions block.
- [ ] Implement source cards block.
- [ ] Implement risks block.
- [ ] Implement `researchctl render <report-id>`.
- [ ] Add golden Markdown tests.

### 7.4 Phase validation

- [x] Run `GOWORK=off go test ./...`.
- [ ] Run `check-done` smoke commands against fixtures.
- [ ] Run `render` smoke command against fixture report.
- [ ] Commit Phase 7 with a focused commit message.
- [ ] Update diary with Phase 7 implementation notes, failures, and validation output.

## Phase 8 — jsverbs Examples and Plugin Scaffolding

### 8.1 jsverbs examples

- [ ] Add `examples/jsverbs` directory.
- [ ] Add jsverb that builds a minimal project.
- [ ] Add jsverb that validates a fixture project.
- [ ] Add jsverb that renders a status summary.
- [ ] Add tests that scan the jsverbs directory.
- [ ] Add tests that invoke at least one jsverb through go-go-goja.

### 8.2 Plugin scaffolding

- [ ] Define plugin registry contracts for templates.
- [ ] Define plugin registry contracts for review rules.
- [ ] Define plugin registry contracts for report blocks.
- [ ] Define plugin registry contracts for source importers.
- [ ] Define plugin registry contracts for evidence validators.
- [ ] Define plugin registry contracts for view renderers.
- [ ] Add custom review rule example.
- [ ] Add custom report block example.
- [ ] Add tests for plugin registration and duplicate plugin errors.

### 8.3 Phase validation

- [x] Run `GOWORK=off go test ./...`.
- [ ] Run jsverbs smoke commands.
- [ ] Commit Phase 8 with a focused commit message.
- [ ] Update diary with Phase 8 implementation notes, failures, and validation output.

## Phase 9 — Documentation, Help, and Release Readiness

### 9.1 User documentation

- [ ] Replace placeholder README content with current `researchctl` overview.
- [ ] Document the project graph model.
- [ ] Document YAML project format.
- [ ] Document JavaScript grammar format.
- [ ] Document CLI commands.
- [ ] Document safe filesystem writer behavior.
- [ ] Document trusted-input boundary for JavaScript project files.

### 9.2 Embedded help

- [ ] Add Glazed help pages for getting started.
- [ ] Add Glazed help page for project YAML reference.
- [ ] Add Glazed help page for JavaScript grammar API.
- [ ] Add Glazed help page for validation and completion rules.
- [ ] Wire help pages into `cmd/researchctl`.

### 9.3 CI and release checks

- [ ] Ensure `make test` passes.
- [ ] Ensure `make lint` passes or document current blockers.
- [ ] Ensure `make logcopter-check` passes.
- [ ] Update GitHub workflow smoke commands to exercise real CLI behavior.
- [ ] Confirm GoReleaser binary path points at `cmd/researchctl`.

### 9.4 Final validation and handoff

- [ ] Run `GOWORK=off go test ./... -count=1`.
- [ ] Run CLI smoke test suite.
- [ ] Run `docmgr doctor --ticket RESEARCHCTL-001 --stale-after 30`.
- [ ] Upload updated final ticket bundle to reMarkable.
- [ ] Commit final docs and code.
- [ ] Push branch to `wesen/task/benchmark-cpu-inference`.
- [ ] Prepare PR summary and review instructions.

## Deferred Phase 10 — Project-Local Executable Plugin Runtime

This phase is intentionally deferred until the core graph, CLI, JavaScript grammar, filesystem writer, review rules, reports, and jsverbs examples are stable. See `design-doc/02-deferred-project-local-plugin-runtime-design.md`.

### 10.1 Protocol and config

- [ ] Define researchctl NDJSON stdio protocol frames.
- [ ] Define handshake validation.
- [ ] Define request, response, event, capabilities, command specs, notes, and errors.
- [ ] Reserve and document `researchctl.plugins.yaml` config.
- [ ] Implement plugin config parser.
- [ ] Implement strictness modes: off, warn, error.

### 10.2 Runtime client

- [ ] Start project-local plugin processes.
- [ ] Read handshake with timeout.
- [ ] Route request/response frames by request ID.
- [ ] Route stream event frames by stream ID.
- [ ] Capture stderr tail on handshake/runtime failures.
- [ ] Terminate process groups on close.
- [ ] Add protocol-contamination tests for non-JSON stdout.

### 10.3 Plugin-backed operations

- [ ] Implement `validate.review` op.
- [ ] Implement `source.import` op.
- [ ] Implement `evidence.import` op.
- [ ] Implement `report.render_block` op.
- [ ] Implement `view.render` op.
- [ ] Implement `command.run` op.

### 10.4 Patch and dry-run integration

- [ ] Define `spec_patch` schema.
- [ ] Validate plugin-proposed graph patches.
- [ ] Merge plugin patches into `apply --dry-run` planning.
- [ ] Ensure plugin patches pass core validation before filesystem writes.
- [ ] Add safe-write tests for plugin-proposed changes.

### 10.5 Examples and documentation

- [ ] Add Python source importer plugin example.
- [ ] Add Node report block plugin example.
- [ ] Add Bash validation plugin example.
- [ ] Add `researchctl plugins list` command.
- [ ] Add `researchctl plugins doctor` command.
- [ ] Add `researchctl plugin run <command>` command.
- [ ] Add plugin authoring help page.
