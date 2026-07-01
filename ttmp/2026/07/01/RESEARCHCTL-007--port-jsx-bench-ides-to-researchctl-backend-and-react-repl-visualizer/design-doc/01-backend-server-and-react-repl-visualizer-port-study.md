---
Title: Backend server and React REPL visualizer port study
Ticket: RESEARCHCTL-007
Status: active
Topics:
    - researchctl
    - cpu-gpu-codesign
    - go-go-goja
    - javascript-bindings
    - architecture
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: cmd/researchctl/doc/codesign-js-api-reference.md
      Note: |-
        Current codesign JavaScript run/sweep/artifact/comparison API reference
        Current codesign run/sweep/artifact/comparison API surface
    - Path: cmd/researchctl/doc/codesign-js-user-guide.md
      Note: |-
        Current codesign workbench guide and side-effect boundary
        Current side-effectful codesign workbench guide
    - Path: cmd/researchctl/doc/researchctl-js-api-reference.md
      Note: |-
        Current research graph builder API reference
        Current research graph builder API surface
    - Path: cmd/researchctl/doc/researchctl-js-user-guide.md
      Note: |-
        Current researchctl JavaScript guide and project-loader safety boundary
        Current project graph JavaScript guide and safety boundary
    - Path: pkg/codesign/artifacts/manifest.go
      Note: |-
        Manifest and artifact writer source of truth
        Artifact and manifest source of truth
    - Path: pkg/codesign/simulator/simulator.go
      Note: |-
        Go simulator source of truth for run events and metrics
        RunResult event/metric source of truth
    - Path: pkg/gojamodules/codesign/module.go
      Note: |-
        Native go-go-goja codesign module registration and exports
        codesign native module exports for workbench REPL sessions
    - Path: pkg/gojamodules/researchctl/module.go
      Note: |-
        Native go-go-goja researchctl module registration and exports
        researchctl native module exports for graph construction
    - Path: pkg/research/experimentrun/bridge.go
      Note: |-
        Manifest-to-research-graph patch planner
        Manifest import patch planner
    - Path: pkg/research/projectio/load.go
      Note: |-
        Safe JavaScript project-loader runtime restricted to researchctl
        Safe project loader restricted to researchctl
    - Path: ttmp/2026/07/01/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle/00-readme.md
      Note: Legacy IDE and combined-workflow bundle overview
    - Path: ttmp/2026/07/01/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle/01-codesign-bench-ide/controller.js
      Note: Legacy codesign visualizer/controller behavior
    - Path: ttmp/2026/07/01/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle/02-researchctl-bench-ide/controller.js
      Note: Legacy research graph IDE controller behavior
ExternalSources: []
Summary: Design study for replacing the original browser-only bench IDE prototypes with a researchctl Go backend, schema-first replapi transport, and React editor/REPL/visualizer frontend.
LastUpdated: 2026-07-01T13:12:00-07:00
WhatFor: Guide implementation of a researchctl web workbench.
WhenToUse: Read before adding `researchctl serve`, backend workbench endpoints, or a React workbench frontend.
---


# Backend server and React REPL visualizer port study

## Executive summary

`researchctl` now has the runtime pieces that the original browser prototypes were waiting for: a safe `require("researchctl")` project graph API, a side-effectful `require("codesign")` workbench API, deterministic Go codesign runs/sweeps/artifacts, and a go-go-goja `replapi` HTTP transport with generated TypeScript bindings. The old self-contained browser IDEs should therefore be treated as UX references, not runtime code to port.

The recommended product shape is a Go backend started by `researchctl serve` and a repo-owned React frontend. The backend should mount the schema-first go-go-goja REPL API under `/api/sessions`, configure its runtime factory with the `researchctl` and `codesign` native modules for explicit workbench sessions, expose small researchctl-specific endpoints for project files/manifests/patch previews, and serve the built React app. The frontend should provide three connected surfaces: a project graph editor/visualizer, a REPL/script workbench for codesign runs and callback prototypes, and run/sweep visualizers for metrics, timelines, event streams, comparison tables, and manifest import previews.

The most important design constraint is preserving the existing safety split. Passive project loading remains restricted to `require("researchctl")`; explicit REPL/workbench execution may expose `require("codesign")` because users expect side effects there.

## Problem statement and scope

### Problem

The original codesign/researchctl bundle contains useful interaction patterns: editor panes, presets, graph views, validation pipelines, metric cards, timelines, charts, stream queries, and a combined workflow where expensive simulations are separated from cheap project validation/rendering. Those prototypes are browser-only HTML/JavaScript and duplicate runtime logic that now exists in Go.

The task is to study how to replace that prototype stack with:

1. a Go backend that owns go-go-goja runtimes, session lifecycle, filesystem/artifact policy, and researchctl codesign APIs;
2. a React frontend that owns editing, layout, visualization, and user interactions;
3. schema-first transport where existing generated `replapi-types` decode REPL payloads in TypeScript.

### Scope

In scope:

- backend command and package design for `researchctl serve`;
- frontend application architecture and component map;
- API boundaries between `replapi`, `researchctl`, and `codesign`;
- migration plan from legacy prototype behaviors to current APIs;
- phased implementation and validation plan.

Out of scope for the first implementation:

- hardware backends beyond the current deterministic `cpu-sim`;
- multi-user auth, shared remote workspaces, or cloud persistence;
- replacing the CLI commands;
- making project-file loading expose `codesign`;
- porting the old browser simulator kernel.

## Evidence-backed current state

### Current research graph API

The research graph JavaScript API builds the same graph that YAML/JSON files describe. The user guide says JavaScript is for reusable fragments, generated IDs, repeated evidence patterns, and shared templates (`cmd/researchctl/doc/researchctl-js-user-guide.md:21-35`). The same guide states the crucial safety boundary: trusted project `.js` files can `require("researchctl")`, but cannot `require("codesign")`, run experiments, or write artifacts during project load (`cmd/researchctl/doc/researchctl-js-user-guide.md:21-23`).

The API reference shows that `ProjectBuilder` owns the graph and exposes entity methods for goals, questions, hypotheses, work packages, experiments, sources, evidence, decisions, reports, review rules, views, `toSpec`, and `validate` (`cmd/researchctl/doc/researchctl-js-api-reference.md:45-64`). Entity builders expose stable IDs, statuses, links, metrics, artifacts, and report blocks (`cmd/researchctl/doc/researchctl-js-api-reference.md:123-192`).

The loader enforces this boundary in Go: `pkg/research/projectio/load.go:35-39` builds a go-go-goja runtime with `engine.MiddlewareOnly("researchctl")`.

### Current codesign workbench API

The codesign guide describes `require("codesign")` as the interactive workbench API. It builds `CodesignRun`/`CodesignSweep` specs, executes the deterministic Go simulator, writes artifacts, and computes comparison summaries (`cmd/researchctl/doc/codesign-js-user-guide.md:23-25`). It is intentionally side-effectful, so it is not available during project loading (`cmd/researchctl/doc/codesign-js-user-guide.md:23-25`).

The current JS API supports:

- one-run builders and `.run()` (`cmd/researchctl/doc/codesign-js-user-guide.md:29-53`);
- run validation before execution (`cmd/researchctl/doc/codesign-js-user-guide.md:58-69`);
- artifact writing and manifest capture (`cmd/researchctl/doc/codesign-js-user-guide.md:71-88`);
- workload families (`fixed`, `poisson`, `bursty`, `trace`, `openLoop`, `closedLoop`) (`cmd/researchctl/doc/codesign-js-user-guide.md:90-113`);
- sweeps and comparisons (`cmd/researchctl/doc/codesign-js-user-guide.md:115-155`);
- device-family builders and callback devices/policies/metrics (`cmd/researchctl/doc/codesign-js-user-guide.md:158-205`).

The native module wiring already exposes the needed functions. `pkg/gojamodules/codesign/module.go:25-40` sets exports such as `runSpec`, `sweepSpec`, `expandSweep`, `runSweep`, `compareMetric`, `validateRun`, `run`, `manifest`, `writeArtifacts`, `configHash`, and `summarize`. Execution goes through the Go simulator: `pkg/gojamodules/codesign/api.go:50-62` validates, builds a registry, and calls `simulator.New(...).Run(...)`.

### Current simulator and artifact shape

`pkg/codesign/simulator/simulator.go:21-25` defines the JSON-shaped run result as `{ runId, events, metrics }`. The interpreter validates specs, emits event types such as `run_started`, `request_submitted`, `scheduler_decision`, `task_started`, `task_completed`, `request_completed`, and `run_finished`, and computes configured metrics (`pkg/codesign/simulator/simulator.go:54-172`).

`pkg/codesign/artifacts/manifest.go:32-47` defines durable `RunManifest` fields: schema version, run ID, experiment ID, project ID, backend, workload type, device types, sweep provenance, started timestamp, event count, metrics, artifact refs, and config hash. The writer persists a deterministic layout under `experiments/<experimentId>/runs/<runId>_<backend>/` with `run.yaml`, `run_manifest.json`, and optional `events.jsonl` (`pkg/codesign/artifacts/manifest.go:156-183`).

`pkg/research/experimentrun/bridge.go:32-67` plans graph patches from a manifest. It creates processed evidence, links it to the experiment hypotheses, and proposes experiment status updates when required metrics are present.

### Current replapi transport

The go-go-goja REPL service now has a schema-first protobuf JSON transport. The REPL usage doc says `replhttp.NewHandler(app)` exposes generated protobuf JSON under `/api/...` and removed old hand-written JSON envelopes before public adoption (`go-go-goja/pkg/doc/04-repl-usage.md:371-375`). The documented routes cover session list/create/get/delete, evaluate, restore, history, bindings, docs, and export (`go-go-goja/pkg/doc/04-repl-usage.md:377-390`). TypeScript clients decode with `fromJson` and generated schemas from `replapi-types` (`go-go-goja/pkg/doc/04-repl-usage.md:392-405`).

The handler implementation matches this route table: `go-go-goja/pkg/replhttp/proto_handler.go:29-147` defines all `/api/sessions` endpoints and `writeProtoJSON` emits protobuf JSON (`go-go-goja/pkg/replhttp/proto_handler.go:152-166`).

### Legacy IDE behavior worth preserving

The bundle README describes two IDEs and the combined workflow:

- `01-codesign-bench-ide` is a simulator sandbox: left side edits Plugins/Script/Streams, right side shows metrics, a device timeline, and charts (`sources/codesign-researchctl-bundle/00-readme.md:29-44`).
- `02-researchctl-bench-ide` is a research-graph sandbox: left side shows Grammar/Engine/Project, right side has Graph, Validate, Check-Done, Status, Apply, and Render views (`sources/codesign-researchctl-bundle/00-readme.md:46-62`).
- `03-combined-codesign-researchctl` wires the two systems: a bridge turns codesign `RunResult` into researchctl experiment/evidence data, while separate run and project scripts preserve the cheap/expensive workflow split (`sources/codesign-researchctl-bundle/00-readme.md:64-108`).

A scan found no React/JSX/TSX source in the current repository. The “JSX IDE” should be interpreted as the old JavaScript-facing browser prototypes and their visualizer concepts, not as a component tree to migrate literally.

## Proposed architecture

### High-level diagram

```text
┌─────────────────────────────────────────────────────────────────────┐
│ React workbench                                                     │
│                                                                     │
│  Project editor/graph     REPL/script editor      Visualizers       │
│  - entity cards/forms     - Monaco/CodeMirror      - timeline       │
│  - graph lanes/edges      - session picker         - metric cards   │
│  - validation panels      - evaluate cells         - charts/tables  │
│  - import preview         - bindings/docs          - manifests      │
└───────────────┬──────────────────────┬──────────────────────────────┘
                │ protobuf JSON         │ workbench JSON
                │ /api/sessions/*       │ /api/workbench/*
┌───────────────▼──────────────────────▼──────────────────────────────┐
│ researchctl serve (Go net/http)                                      │
│                                                                     │
│  replhttp.NewHandler(replapi.App)                                    │
│  - persistent go-go-goja sessions                                    │
│  - runtime factory imports researchctl/codesign modules              │
│  - protobuf JSON schema consumed through replapi-types               │
│                                                                     │
│  workbench handlers                                                  │
│  - read/write trusted workspace files                                │
│  - validate/status/apply/render project specs                        │
│  - run/scaffold/import codesign manifests via Go packages            │
│  - serve artifact/event files safely                                 │
└───────────────┬──────────────────────────────────────────────────────┘
                │
┌───────────────▼──────────────────────────────────────────────────────┐
│ Core packages                                                        │
│  pkg/gojamodules/researchctl   pkg/gojamodules/codesign              │
│  pkg/research/*                pkg/codesign/*                        │
│  go-go-goja replapi/replhttp/repldb/replsession                      │
└──────────────────────────────────────────────────────────────────────┘
```

### Backend package layout

Add a web workbench without changing the existing CLI packages first:

```text
cmd/researchctl/cmds/serve.go             # Cobra command wiring
pkg/workbench/server/server.go            # net/http mux assembly
pkg/workbench/server/repl.go              # replapi app/factory/store setup
pkg/workbench/server/projects.go          # project load/validate/status/apply/render APIs
pkg/workbench/server/experiments.go       # run, run-sweep, scaffold, import-manifest APIs
pkg/workbench/server/artifacts.go         # safe artifact/event read APIs
web/workbench/                            # React/Vite/TS frontend
web/workbench/src/api/repl.ts             # replapi-types based client
web/workbench/src/api/workbench.ts        # researchctl-specific endpoints
web/workbench/src/features/repl/*         # editor + session/evaluate UI
web/workbench/src/features/project/*      # graph/forms/validation/apply/render UI
web/workbench/src/features/codesign/*     # run/sweep visualizers
```

Use the standard library `http.ServeMux`. There is no need for a third-party HTTP framework.

### Backend runtime setup

The backend should build two kinds of runtime contexts:

1. **Project-load runtime**: existing `projectio.LoadProjectJS` path, restricted to `researchctl` only. Use this for validating and rendering trusted project `.js` files.
2. **Workbench REPL runtime**: a `replapi.App` runtime factory that explicitly imports the `researchctl` and `codesign` native modules. Use this for user-triggered REPL/script execution.

Sketch:

```go
func NewWorkbenchServer(cfg Config) (*Server, error) {
    // Ensure module packages are imported in this package:
    // _ "github.com/go-go-golems/researchctl/pkg/gojamodules/researchctl"
    // _ "github.com/go-go-golems/researchctl/pkg/gojamodules/codesign"

    factory, err := engine.NewRuntimeFactoryBuilder().Build()
    if err != nil { return nil, err }

    store, err := repldb.Open(cfg.SessionDBPath) // exact API to confirm during implementation
    if err != nil { return nil, err }

    app, err := replapi.New(factory, cfg.Logger, replapi.WithStore(store))
    if err != nil { return nil, err }

    replHandler, err := replhttp.NewHandler(app)
    if err != nil { return nil, err }

    mux := http.NewServeMux()
    mux.Handle("/api/sessions/", replHandler)
    mux.Handle("/api/sessions", replHandler)
    mountWorkbenchHandlers(mux, cfg)
    mountFrontend(mux, cfg)
    return &Server{Handler: mux}, nil
}
```

Implementation must confirm the exact current `engine.RuntimeFactoryBuilder` and `repldb` construction APIs in the local `go-go-goja` version before coding. The architectural point is stable: reuse `replapi.App` instead of inventing a second REPL transport.

### Backend endpoint shape

Keep REPL evaluation on the existing protobuf JSON API. Add only researchctl-specific endpoints that are not naturally REPL operations.

| Endpoint | Method | Purpose | Uses |
| --- | --- | --- | --- |
| `/api/sessions` and `/api/sessions/{id}/*` | existing | Session lifecycle, evaluate, history, bindings, docs, export | `replhttp.NewHandler(app)` |
| `/api/workbench/files/read` | `POST` | Read a workspace file by safe relative path | filesystem guard |
| `/api/workbench/files/write` | `POST` | Save a workspace file by safe relative path | filesystem guard |
| `/api/workbench/projects/validate` | `POST` | Validate a project path or inline source | `projectio.LoadProject`, `validate.ValidateProject` |
| `/api/workbench/projects/status` | `POST` | Return graph counts/status summary | `pkg/research/graph`, status command logic |
| `/api/workbench/projects/apply-plan` | `POST` | Preview deterministic file writes | `pkg/research/filesystem` |
| `/api/workbench/projects/render` | `POST` | Render one report block/document | `pkg/research/render` |
| `/api/workbench/experiments/scaffold-run` | `POST` | Create starter run spec for experiment | `scaffoldRunSpec` logic extracted from CLI |
| `/api/workbench/experiments/import-manifest-plan` | `POST` | Preview evidence/status patch plan | `experimentrun.PlanManifestImport` |
| `/api/workbench/artifacts/events` | `GET` | Read an `events.jsonl` stream for visualization | `artifacts.ReadEventsJSONL` |

Avoid an early duplicate `/api/workbench/experiments/run` endpoint if the REPL can already run `codesign.run(...)` and return `RunResult`. Add a dedicated endpoint later only for non-JavaScript form-driven execution or stricter server-side path policy around `writeArtifacts`.

### React frontend architecture

#### Shell

- `WorkbenchApp`: layout, routing, session/workspace selection.
- `LeftPane`: project tree, presets/examples, open editors.
- `CenterPane`: Monaco/CodeMirror editor tabs for project JS/YAML, run scripts, stream queries, markdown reports.
- `RightPane`: visualizer tabs.
- `BottomPanel`: logs, validation issues, transport errors, command history.

#### REPL/script feature

- `SessionPicker`: create/list/restore/delete sessions through `replapi-types` schemas.
- `ReplEditor`: source cell editor with `Run` and `Run selected` actions.
- `EvaluationHistory`: decoded history and outputs.
- `BindingsDocsPanel`: use `/api/sessions/{id}/bindings` and `/api/sessions/{id}/docs` to surface loaded `researchctl`/`codesign` APIs.
- `ResultRouter`: detects result shapes and chooses visualizers.

Result routing should handle at least:

| Result shape | Visualizer |
| --- | --- |
| `RunResult { runId, events, metrics }` | `RunResultView` with metric cards, timeline, event table |
| `SweepResult { cases }` | `SweepTable`, `MetricComparisonChart` |
| `MetricComparison { rows, reductions }` | comparison table + chart |
| `ProjectBuilder` or plain project spec | graph view + validation action |
| `ValidationResult { issues }` | issue list |
| primitive/object/array | JSON/table fallback |

#### Project graph feature

- `ProjectGraphView`: lane/group layout for goals, questions, hypotheses, experiments, evidence, decisions, reports.
- `EntityInspector`: edits selected entity fields.
- `ValidationPanel`: structural issues and review gates.
- `ApplyPlanPanel`: deterministic file write preview.
- `RenderPreview`: markdown report preview.
- `ManifestImportPanel`: shows `ProjectPatchPlan` from `experimentrun.PlanManifestImport` and proposed evidence/status changes.

The graph view should preserve the old prototype's emphasis on lanes and labeled edges, but it should consume current `ResearchProjectSpec` rather than the old browser `engine.js` shape.

#### Codesign visualizer feature

- `MetricCards`: scalar and map metrics.
- `DeviceTimeline`: derive bars from `task_started`/`task_completed` events grouped by `deviceId`.
- `EventTable`: filter by event type, request, task, device.
- `SchedulerDecisionTable`: focus `scheduler_decision` metadata.
- `MetricBarChart`: tasks/time/utilization by device.
- `SweepMatrix`: axes, case IDs, metric values, improvement ratios.
- `ArtifactManifestView`: run metadata, config hash, artifact refs.

### Example frontend-to-backend flow

#### Interactive codesign run

1. User opens a workbench session.
2. Frontend calls `POST /api/sessions` and stores `session.id`.
3. User edits a script:

```js
const codesign = require("codesign");
const run = codesign.runSpec("two-device break-even")
  .experiment("EXP-001")
  .backend("cpu-sim")
  .topology(t => t.cpu("cpu0").accelerator("accel0", { speed: 10, setupNs: 500 }))
  .workload(w => w.fixed({ count: 100, interarrivalNs: 100 })
    .stage("infer", { computeUnits: 10000, supportedDevices: ["cpu0", "accel0"] }))
  .policy("min_finish_time")
  .metrics(m => m.latencyP95().tasksByDevice().deviceUtilization());

run.run({ runId: "ui-run-001" });
```

4. Frontend posts `EvaluateRequest` to `/api/sessions/{id}/evaluate`.
5. Frontend decodes `EvaluateResponse` with `replapi-types`.
6. `ResultRouter` identifies `{ runId, events, metrics }` and renders metric cards/timeline/table.

#### Persist and import a run

1. User evaluates `codesign.writeArtifacts(run, result, { out: "artifacts", events: true, projectId: "..." })` or uses a future dedicated backend action.
2. Frontend receives `WriteResult.manifestPath`.
3. Frontend calls `/api/workbench/experiments/import-manifest-plan` with project path and manifest path.
4. Backend calls `experimentrun.PlanManifestImport`.
5. Frontend previews `add-evidence` and `update-experiment-status` patches before any mutation.

#### Safe project validation

1. User edits `project.js`.
2. Frontend calls `/api/workbench/projects/validate` with a workspace path or saved content.
3. Backend runs existing project loading path, which exposes only `researchctl`.
4. Frontend renders graph and validation issues.

## Gap analysis

| Need | Current support | Gap | Recommendation |
| --- | --- | --- | --- |
| Persistent REPL sessions | `replapi.App` and `replhttp.NewHandler` | Need server construction in researchctl and store path policy. | Add `pkg/workbench/server/repl.go`. |
| Frontend TypeScript route types | `replapi-types` npm package | Researchctl-specific endpoints have no schema yet. | Start with handwritten TS types; consider protobuf or OpenAPI after endpoint shapes stabilize. |
| Codesign run visualization | `RunResult.events` and `metrics` are JSON-shaped | No React components yet. | Build visualization components around current result shape. |
| Project graph visualization | Graph model and validation exist in Go | No browser endpoint/component yet. | Add `/api/workbench/projects/*` endpoints and graph lane renderer. |
| Artifact import mutation | Dry-run patch planner exists | Actual mutation is not implemented; CLI also only supports dry-run. | Keep UI preview-only initially; add reviewed apply later. |
| File editing | Not in current backend | Need workspace root/safe path restrictions. | Explicit workspace root, deny absolute/parent/symlink escapes. |
| xgoja packaging | RESEARCHCTL-006 plans provider support | Not required for server if direct Go imports are used. | Keep xgoja as optional distribution path, not prerequisite for web app. |

## Design decisions

### Decision: Use `replapi` as the REPL transport, not custom evaluate endpoints

- **Context:** The frontend needs to evaluate JavaScript cells and inspect sessions, history, bindings, docs, and exports.
- **Options considered:** Build new researchctl-specific `/eval` endpoints; embed the existing `replhttp.NewHandler`; shell out to `goja-repl`.
- **Decision:** Embed `replapi.App` and mount `replhttp.NewHandler` under `/api/sessions`.
- **Rationale:** The schema-first protobuf JSON API already exists, has generated TypeScript bindings, and includes the lifecycle endpoints a workbench needs.
- **Consequences:** Frontend can rely on `replapi-types`; backend must configure runtime modules carefully.
- **Status:** proposed.

### Decision: Preserve separate safe project loading and side-effectful workbench execution

- **Context:** Project files are graph definitions; codesign runs can write artifacts and execute callbacks.
- **Options considered:** Expose both modules everywhere; expose only `researchctl` everywhere; keep two runtime policies.
- **Decision:** Keep project loading restricted to `researchctl`; expose `researchctl` and `codesign` only in explicit REPL/workbench sessions.
- **Rationale:** This matches current documentation and avoids accidental simulation/artifact writes during validation/rendering.
- **Consequences:** The frontend must choose the correct backend path: project validation endpoints for project files, REPL evaluation for experiments/scripts.
- **Status:** proposed.

### Decision: React owns visualization; Go owns execution and durable artifacts

- **Context:** The old IDE mixed kernel, controller, and visualization in browser JavaScript.
- **Options considered:** Port browser kernel into React; render charts server-side; use Go execution plus React visualizers.
- **Decision:** React renders visualizations from JSON/protobuf-decoded results; Go owns simulation, manifests, project validation, and filesystem writes.
- **Rationale:** Current Go packages are tested source of truth. Visualization logic changes more quickly and belongs in frontend components.
- **Consequences:** Need stable JSON result-shape adapters and visual regression/smoke tests.
- **Status:** proposed.

### Decision: Add dedicated workbench endpoints only for non-REPL operations

- **Context:** Codesign can already run in JavaScript through the REPL; research graph commands need filesystem and project context.
- **Options considered:** Everything through REPL; everything through REST; hybrid.
- **Decision:** Hybrid. Use REPL for scripts/callbacks; use workbench REST for safe file/project/artifact operations.
- **Rationale:** This avoids duplicating codesign APIs while giving the UI structured server-side operations for file and graph workflows.
- **Consequences:** Frontend has two clients: generated replapi client and handwritten workbench client.
- **Status:** proposed.

## Implementation plan

### Phase 1: Backend skeleton and REPL mounting

1. Add `cmd/researchctl/cmds/serve.go` with flags:
   - `--addr` default `127.0.0.1:0` or `127.0.0.1:8080`;
   - `--workspace` default current directory;
   - `--artifacts` default `<workspace>/artifacts`;
   - `--session-db` default `<workspace>/.researchctl/workbench.sqlite`.
2. Add `pkg/workbench/server` with `New(Config) (http.Handler, error)`.
3. Import `pkg/gojamodules/researchctl` and `pkg/gojamodules/codesign` for runtime registration.
4. Construct a `replapi.App` and mount `replhttp.NewHandler`.
5. Add smoke test: create session, evaluate `require("researchctl")` and `require("codesign")` availability.

### Phase 2: Project and artifact endpoints

1. Add file read/write endpoints with workspace path validation.
2. Add project validate/status/render/apply-plan endpoints that call packages, not CLI subprocesses.
3. Extract reusable CLI helper logic where necessary; avoid duplicating unexported command code.
4. Add manifest import preview endpoint around `experimentrun.PlanManifestImport`.
5. Add event/artifact read endpoint for `events.jsonl`.

### Phase 3: React app foundation

1. Add `web/workbench` with Vite, React, TypeScript, pnpm workspace wiring.
2. Add `replapi-types` dependency and generated-schema decode helpers.
3. Build session list/create/evaluate/history UI.
4. Add generic JSON/table fallback output renderer.
5. Add dev proxy to backend and production static serving plan.

### Phase 4: Codesign visualizers

1. Implement `RunResultView`: metric cards, device timeline, event table.
2. Implement `SweepResultView`: case table, axis chips, metric chart.
3. Implement `MetricComparisonView`.
4. Port stream-query presets as editable snippets that run against the last result in the REPL session.
5. Add UI smoke tests against a deterministic run ID.

### Phase 5: Research graph editor/visualizer

1. Implement project file opening/saving.
2. Implement graph lanes and edge rendering for current `ResearchProjectSpec`.
3. Add validation/check-done/status/apply/render tabs.
4. Add manifest import preview and evidence/status patch display.
5. Add deep links from experiment nodes to run manifests and visualizers.

### Phase 6: Production packaging

1. Add `go generate` or Makefile target to build frontend assets.
2. Embed `web/workbench/dist` with `go:embed`.
3. Add `researchctl serve --open` optional browser launch.
4. Add CI: Go tests, frontend typecheck, frontend tests, build/embed smoke.

## Testing and validation strategy

### Backend tests

- `go test ./pkg/workbench/server ./cmd/researchctl/cmds -count=1`
- Handler tests using `httptest`:
  - create session;
  - evaluate `const codesign = require("codesign"); typeof codesign.runSpec`;
  - evaluate a deterministic run and assert `runId`, event count, metrics;
  - validate a fixture project JS and assert project-loader boundary;
  - reject unsafe file paths (`../`, absolute paths, symlink escape);
  - manifest import preview returns `add-evidence` for a fixture manifest.

### Frontend tests

- TypeScript compile and unit tests for result-shape guards.
- Component tests for:
  - `RunResultView` with fixture JSON;
  - `ProjectGraphView` with fixture project spec;
  - `ManifestImportPanel` with fixture patch plan.
- Playwright smoke:
  - start `researchctl serve`;
  - create REPL session;
  - run canned codesign script;
  - assert metric cards and timeline bars render;
  - validate canned project and assert graph lanes render.

### Golden fixtures

Use existing fixture style from repository tests:

- `testdata/workbench/run_result_two_device.json`
- `testdata/workbench/events_two_device.jsonl`
- `testdata/workbench/project_simulation_sprint.json`
- `testdata/workbench/manifest_import_plan.json`

## Risks, alternatives, and open questions

### Risks

1. **Runtime capability leakage:** If the same runtime policy is reused for project loading and REPL execution, `codesign` could become available during passive validation. Keep explicit factory construction paths and tests.
2. **Filesystem escape:** A web editor can write files. Workspace path normalization and symlink handling must be tested before enabling write endpoints.
3. **Long-running scripts:** REPL evaluation may run expensive sweeps or nonterminating JS callbacks. The server needs context cancellation/timeouts before broader use.
4. **Large event streams:** Full `events.jsonl` traces can be large. UI should page/filter events and backend should stream or cap responses.
5. **BigInt transport:** `replapi-types` decodes `int64` protobuf fields as `bigint`; React state and JSON serialization must use protobuf JSON helpers or explicit formatting.

### Alternatives considered

- **All REST, no REPL:** Simpler for form-driven operations, but loses callback devices/policies/metrics and exploratory scripts.
- **All REPL, no workbench endpoints:** Flexible, but weak for safe file handling, project graph operations, and artifact path policy.
- **Port the old browser kernel:** Rejected because current Go packages are now implemented and tested.
- **Use xgoja-generated binary as the server foundation:** Useful later for distribution, but direct Go embedding is simpler for `researchctl serve`.

### Open questions

1. What exact persistence store API should `researchctl serve` use for `repldb` in the currently pinned go-go-goja version?
2. Should researchctl-specific workbench endpoints be protobuf-defined now, or is handwritten JSON acceptable until the surface stabilizes?
3. Should the first frontend use Monaco for richer TS/JS support, or CodeMirror to match the old prototypes and keep bundle size lower?
4. How should actual project mutation be gated after `import-manifest-plan`, given the current CLI supports only dry-run import?
5. Should `researchctl serve` be local-only by default with an explicit `--listen-public`/auth warning?

## References

- `reference/02-legacy-ide-and-api-evidence-inventory.md`
- `cmd/researchctl/doc/researchctl-js-user-guide.md`
- `cmd/researchctl/doc/researchctl-js-api-reference.md`
- `cmd/researchctl/doc/codesign-js-user-guide.md`
- `cmd/researchctl/doc/codesign-js-api-reference.md`
- `go-go-goja/pkg/doc/04-repl-usage.md`
- `pkg/gojamodules/researchctl/module.go`
- `pkg/gojamodules/codesign/module.go`
- `pkg/research/projectio/load.go`
- `pkg/codesign/simulator/simulator.go`
- `pkg/codesign/artifacts/manifest.go`
- `pkg/research/experimentrun/bridge.go`
