# Tasks

## Phase 0 — Planning and evidence baseline

- [x] Read current researchctl and codesign JavaScript user guides and API references.
- [x] Inventory the legacy JSX/HTML IDE and visualizer bundle.
- [x] Map replapi, go-go-goja, researchctl, and codesign APIs to backend/frontend app responsibilities.
- [x] Write phased implementation plan, validation strategy, and risks.
- [x] Upload the planning bundle to reMarkable.

## Phase 1 — Backend serve skeleton and REPL mounting

- [x] Add `pkg/workbench/server` package with a `Config`, `Server`, and `New` constructor.
- [x] Normalize `workspace`, `artifacts`, and `session DB` paths and create required directories.
- [x] Open a `repldb.Store` and construct a `replapi.App` with persistent sessions.
- [x] Build a go-go-goja runtime factory that exposes explicit workbench modules (`researchctl` and `codesign`).
- [x] Mount `replhttp.NewHandler(app)` under `/api/sessions` and `/api/sessions/`.
- [x] Add `/api/workbench/health` returning workspace/artifact/session-db metadata.
- [x] Add `cmd/researchctl/cmds/serve.go` with `--addr`, `--workspace`, `--artifacts`, and `--session-db` flags.
- [x] Register `serve` in the root command.
- [x] Add backend tests for health, session creation, and evaluating `require("researchctl")` / `require("codesign")` in an explicit workbench session.
- [x] Validate Phase 1 with a temporary `go.work` that points at local `../go-go-goja`: `go test ./pkg/workbench/server ./cmd/researchctl/cmds -count=1` and `go test ./... -count=1`.

## Phase 2 — Workspace file and project graph endpoints

- [x] Add safe relative-path validation that rejects absolute paths, parent traversal, and symlink escapes.
- [x] Add `POST /api/workbench/files/read` for safe workspace file reads.
- [x] Add `POST /api/workbench/files/write` for safe workspace file writes.
- [x] Add `POST /api/workbench/projects/validate` for project path or inline source validation.
- [x] Add `POST /api/workbench/projects/status` for graph counts and status summary.
- [x] Add `POST /api/workbench/projects/render` for report preview.
- [x] Add `POST /api/workbench/projects/apply-plan` for deterministic file plan preview without writing.
- [x] Add tests for unsafe paths and project-loader safety (`codesign` unavailable during project validation).

## Phase 3 — Experiment/artifact workbench endpoints

- [x] Extract reusable scaffold/run helper logic from CLI-only experiment command code where needed.
- [x] Add `POST /api/workbench/experiments/scaffold-run`.
- [x] Add `POST /api/workbench/experiments/import-manifest-plan` around `experimentrun.PlanManifestImport`.
- [x] Add `GET /api/workbench/artifacts/events` for safe `events.jsonl` reads.
- [x] Add fixture tests for a manifest import preview producing `add-evidence` and optional status updates.
- [x] Keep actual manifest mutation out of scope until the dry-run plan has review UI.

## Phase 4 — React workbench foundation

- [x] Add `web/workbench` Vite + React + TypeScript scaffold.
- [x] Add package scripts for dev, typecheck, test, and build.
- [x] Add frontend API client for replapi sessions using generated `replapi-types` when the dependency version is available.
- [x] Add frontend API client for researchctl workbench endpoints.
- [x] Reuse the legacy bench IDE visual language for tokens, topbar, tabs, editor wells, console, cards, metric widgets, timelines, graph previews, status pills, and tables.
- [x] Add session picker, editor shell, output panel, and JSON/table fallback renderer.
- [x] Add frontend typecheck/test validation to Makefile or CI.

## Phase 5 — Codesign visualizers

- [x] Add `RunResult` shape guards and fixtures.
- [x] Add metric cards for scalar and map metrics.
- [x] Add device timeline derived from `task_started` / `task_completed` events.
- [x] Add event table with filters for event type, request, task, and device.
- [x] Add scheduler decision table focused on `scheduler_decision` metadata.
- [x] Add sweep result table and metric comparison chart.
- [x] Add CodeMirror JavaScript syntax highlighting for the project and REPL editor.
- [x] Add REPL notebook panel for history, bindings, docs, export, and restore using current `replapi` routes.
- [x] Add export rendering through the runtime JSON inspector with raw-mode default and capped tree rendering for large values.
- [x] Add tab-aware startup presets for project graphs, REPL visualizer examples, run manifests, and event streams.
- [x] Add Playwright smoke covering a deterministic codesign REPL run.

## Phase 6 — Research graph editor and manifest import UI

- [ ] Add project file open/save UI.
- [ ] Add graph lane renderer for goals, questions, hypotheses, experiments, evidence, decisions, and reports.
- [ ] Add entity inspector cards/forms for current `ResearchProjectSpec` fields.
- [ ] Add validation/check-done/status/apply/render tabs.
- [ ] Add manifest import preview UI for `ProjectPatchPlan`.
- [ ] Add deep links from experiment nodes to run manifests and visualizers.

## Phase 7 — Production packaging and handoff

- [x] Add devctl-managed dev startup/restart workflow for backend and frontend services.
- [ ] Add frontend build embedding with `go:embed` or documented dev-only serving fallback.
- [ ] Add `researchctl serve --open` optional browser launch.
- [ ] Add end-to-end smoke test for `researchctl serve` plus built frontend.
- [ ] Update user guide/API reference docs for the workbench server.
- [ ] Update RESEARCHCTL-007 design docs and diary with final implementation evidence.
- [ ] Run `docmgr --root ttmp doctor --ticket RESEARCHCTL-007 --stale-after 30`.
- [ ] Upload final implementation bundle to reMarkable.
