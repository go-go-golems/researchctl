---
Title: REPL live widgets and codesign visualizer integration design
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
    - Path: ../../../../../../../../../../Downloads/repl-ide(2).jsx
      Note: Downloaded REPL IDE prototype with live widgets
    - Path: ../../../../../../../go-go-goja/pkg/replhttp/proto_handler.go
      Note: Current protobuf JSON HTTP route implementation
    - Path: ../../../../../../../go-go-goja/proto/goja/replapi/v1/replapi.proto
      Note: Current protobuf REPL schema and extension point for widget payloads
    - Path: cmd/researchctl/doc/codesign-js-api-reference.md
      Note: Codesign RunResult
    - Path: web/workbench/src/App.tsx
      Note: Current Phase 4 React workbench shell to extend with REPL notebook UX
    - Path: web/workbench/src/api/replapi.ts
      Note: Current schema-first frontend REPL client
    - Path: web/workbench/src/components/WorkbenchWidgets.tsx
      Note: Current reusable dark workbench widget primitives
ExternalSources: []
Summary: Design for incorporating the legacy REPL IDE live-widget model and codesign visualizers into the researchctl React workbench.
LastUpdated: 2026-07-01T13:55:00-07:00
WhatFor: Guide the next frontend/backend phases after the initial React workbench shell.
WhenToUse: Read before implementing REPL cell history, bindings/docs panels, live widgets, codesign result visualizers, or replapi widget extensions.
---


# REPL live widgets and codesign visualizer integration design

## Executive summary

The existing RESEARCHCTL-007 workbench now has a Go `researchctl serve` backend, protobuf `replapi` mounting, safe project/file endpoints, experiment/artifact endpoints, and a React/Vite shell that intentionally preserves the dark codesign bench visual language. The next feature set should incorporate the richer REPL interaction model from `~/Downloads/repl-ide(2).jsx`: persistent sessions, a scrollback of evaluated cells, bindings/history/reference side panels, export/restore, five-tab cell details, and rich result widgets such as tables, charts, HTML blocks, and interactive slider-driven views.

The key design recommendation is to implement this in two layers:

1. **Immediate frontend visualizers** that require no `replapi` schema change. The React app can parse `ExecutionReport.resultJson`, recognize `codesign.RunResult`, `codesign.SweepResult`, `MetricComparison`, arrays, and simple widget envelopes, then render metric cards, timelines, event tables, scheduler-decision tables, sweep tables, and comparison charts.
2. **Schema-first live-widget support** added deliberately to go-go-goja `replapi` when true interactivity is needed. The downloaded REPL mock keeps widget handlers in memory and calls `sendWidgetEvent(sessionId, widgetRef, payload)`. That is useful UX, but the production version should define protobuf messages and HTTP routes before exposing live widget events.

This document explains what to borrow from the downloaded JSX prototype, what to keep from the current dark workbench, how to map prototype features onto current `replapi`, and what backend/frontend changes are required to make live widgets durable and safe.

## Problem statement

The current React workbench can create/list REPL sessions and evaluate source through generated `replapi-types`, but the REPL surface is still closer to a single script runner than a working notebook/IDE. The legacy `repl-ide(2).jsx` mock demonstrates a much richer programming loop:

- session list, session creation/deletion, export, and restore;
- a persistent cell console with jumpable history chips;
- a multiline editor plus one-line console input;
- binding-aware code display and suggestions;
- sidebar panels for bindings and helper reference;
- per-cell details for static, rewrite, runtime, and provenance reports;
- rich output widgets (`table`, `chart`, `html`, `interactive`);
- live controls where slider changes re-run a stored render function.

The workbench also needs codesign-specific outputs beyond generic JSON. A deterministic codesign run returns `{ runId, events, metrics }`, and sweeps return cases plus comparison rows. If those are shown only as raw JSON, the user loses the main value of the old bench IDE: immediate metric cards, device timelines, scheduler/event tables, and comparison charts.

The design challenge is to combine these ideas without regressing the existing architecture:

- passive project loading must remain restricted to `require("researchctl")`;
- explicit REPL/workbench sessions may expose `require("codesign")`;
- frontend transport should stay schema-first where possible;
- the dark bench visual language from the earlier codesign prototype should remain the default skin, while the downloaded REPL prototype contributes interaction patterns and widget semantics.

## Evidence from `~/Downloads/repl-ide(2).jsx`

### Mock backend mirrors the target REPL API

The JSX file states that its mock backend mirrors the go-go-goja HTTP API shape: sessions CRUD, evaluate, history, bindings, docs, export, and restore. The mock has methods for `listSessions`, `createSession`, `getSession`, `deleteSession`, `getHistory`, `getBindings`, `getDocs`, `exportSession`, `restoreSession`, `evaluate`, and `sendWidgetEvent`.

This maps closely to the current protobuf REPL API for all non-widget actions. Current go-go-goja `replapi.proto` includes session list/create/get/delete, restore, history, bindings, docs, export, `CellReport`, `ExecutionReport`, console capture, runtime binding changes, and provenance records. It does **not** currently include a widget envelope or widget-event route.

### Widget helper model

The prototype exposes helper names:

```js
widget(type, spec)
table(rows)
chart(spec)
html(raw)
slider(min, max, step?)
interactive(controls, fn)
```

Internally, those helpers wrap result values as objects with a private `__replWidget()` method that returns:

```ts
type WidgetPayload = {
  type: string;
  summary: string;
  views: Array<{
    viewType: "text" | "json" | "table" | "chart" | "html" | "interactive";
    label: string;
    data: unknown;
  }>;
  explain?: string;
};
```

Arrays of objects are automatically promoted to a table-plus-JSON widget. This is an excellent production pattern because it lets users write plain JavaScript and still get structured displays when the shape is obvious.

### Live interactive model

The prototype implements `interactive(controls, renderFn)` by:

1. assigning a transient `widgetRef`;
2. storing `renderFn` in `session.widgetHandlers`;
3. rendering initial params from control defaults;
4. sending slider changes through `sendWidgetEvent(sessionId, widgetRef, nextParams)`;
5. replacing the rendered value without re-evaluating the full cell source.

That is the right UX for fast parameter sweeps and visual exploration, but the production backend must handle it explicitly. In-memory function references are acceptable for a local development server, but the transport and persistence model must define what happens when sessions are restored, expired, or reloaded.

### Cell report UI model

The prototype’s `ConsoleEntry` renders each evaluated cell with:

- source display with binding-aware clickable identifiers;
- execution output and rich widget rendering;
- console output;
- details tabs for static, rewrite, runtime, and provenance;
- jump-to-cell history chips;
- binding flash/highlight when jumping to definitions.

This aligns very well with the existing go-go-goja `CellReport` shape. The current protobuf schema has fields for `staticReport`, `rewrite`, `execution`, `runtime`, and `provenance`. The React workbench should reuse this structure instead of inventing a separate cell model.

### UI layout model

The prototype layout has:

- a status strip with session ID, cell count, binding count, export, and restore;
- a left sidebar for sessions, bindings, and reference docs;
- a main editor panel;
- a console panel with evaluated cells and a small expression input;
- history chips for jumping to cells.

The current workbench already has a dark topbar/editor/console/visualization shell. The recommended integration is to port the layout **semantics** into the dark bench shell rather than switch the entire workbench to the prototype’s paper/retro palette.

## Current API fit and gaps

### Fits current `replapi` now

The following prototype features can be implemented using current `replapi` routes and generated TypeScript schemas:

| Feature | Current endpoint/schema | Notes |
| --- | --- | --- |
| Session list/create/delete | `/api/sessions`, `/api/sessions/{id}` | Already used in Phase 4 for create/list. |
| Session snapshot | `/api/sessions/{id}` | Use for full summary refresh and sidebar counts. |
| Evaluate cell | `/api/sessions/{id}/evaluate` | Already used; render `EvaluateResponse.cell`. |
| Restore session | `/api/sessions/{id}/restore` | Current handler restores an existing session ID. UI needs exact semantics verified. |
| History | `/api/sessions/{id}/history` | Use for jump chips and compact cell list. |
| Bindings | `/api/sessions/{id}/bindings` | Use for sidebar and code-display binding links. |
| Docs | `/api/sessions/{id}/docs` | Use for helper/module reference panel. |
| Export | `/api/sessions/{id}/export` | Use for export modal/text area. |
| Cell detail tabs | `CellReport` | Render existing static/rewrite/execution/runtime/provenance fields. |
| Console output | `ExecutionReport.console` | Already available in protobuf response. |

### Requires frontend-only shape recognition

The following codesign visualizers can be implemented by parsing `ExecutionReport.resultJson` without changing `replapi`:

| Shape | Recognition | Visualization |
| --- | --- | --- |
| `RunResult` | object with string `runId`, array `events`, array `metrics` | metric cards, event counts, device timeline, scheduler decisions, event table. |
| `RunManifest` | object with `schemaVersion`, `runId`, `experimentId`, `metrics`, `artifacts` | manifest summary, artifact links, import-plan action. |
| `SweepResult` | object with string `sweepId`, array `cases` | sweep cases table, metric cards per case, artifact path summary. |
| `MetricComparison` | object with `metricId`, `baselineCase`, `rows` | comparison bar/line chart and table. |
| object array | array where every element is a record | generic table plus JSON fallback. |
| primitive/scalar | string/number/boolean/null | monospace scalar result. |

The current frontend should prefer this shape recognition before rendering generic JSON.

### Requires `replapi` schema extension

True live widgets require backend and protobuf changes. Suggested additions:

```proto
message WidgetView {
  string view_type = 1;  // table, chart, json, html, interactive, codesign-run, codesign-sweep
  string label = 2;
  google.protobuf.Value data_json = 3;
}

message WidgetPayload {
  string id = 1;
  string type = 2;
  string summary = 3;
  repeated WidgetView views = 4;
  string explain = 5;
  bool interactive = 6;
}

message WidgetEventRequest {
  uint32 schema_version = 1;
  string widget_id = 2;
  google.protobuf.Value payload_json = 3;
}

message WidgetEventResponse {
  uint32 schema_version = 1;
  string widget_id = 2;
  google.protobuf.Value rendered_json = 3;
  repeated WidgetView views = 4;
}
```

Then either:

- add `WidgetPayload widget = ...` to `ExecutionReport`; and
- add `POST /api/sessions/{id}/widgets/{widget_id}/event`.

Until this exists, the React app should not pretend to support arbitrary server-side live widget callbacks. It can still support client-only controls for already-returned `RunResult` data, such as filtering events, choosing a metric, or selecting a sweep baseline.

## Proposed solution

## 1. Preserve one shell, add a richer REPL mode

Keep the dark workbench shell from Phase 4 as the main product style:

- dark topbar and status pills;
- left editor pane;
- right visualizer pane;
- metric/timeline/table/card language from the codesign bench prototype.

Add a richer REPL mode inside that shell:

```text
┌─────────────────────────────────────────────────────────────────────┐
│ topbar: researchctl Workbench · session · cells · bindings · status  │
├───────────────┬──────────────────────────────┬──────────────────────┤
│ left sidebar  │ editor + console scrollback  │ live visualizers      │
│ - sessions    │ - multiline editor           │ - detected widgets    │
│ - bindings    │ - evaluated cell cards       │ - codesign run/sweep  │
│ - docs        │ - one-line console input     │ - artifact/import     │
└───────────────┴──────────────────────────────┴──────────────────────┘
```

In compact mode, the current tabbed left pane can remain. In expanded REPL mode, the REPL tab should show a session/bindings/docs sidebar inspired by `repl-ide(2).jsx`.

## 2. Treat `CellReport` as the frontend notebook model

Every evaluation returns a `CellReport`. The React frontend should store and render cells as a chronological list:

```ts
type ReplCellView = {
  id: number;
  source: string;
  createdAt?: string;
  staticReport?: StaticReport;
  rewrite?: RewriteReport;
  execution?: ExecutionReport;
  runtime?: RuntimeReport;
  provenance?: ProvenanceRecord[];
};
```

Rendering rules:

1. Show source first, preserving monospace highlighting.
2. Show execution result or error inline.
3. Render console output under the result.
4. If `resultJson` is recognized, render a rich visualizer.
5. Provide details tabs for static/rewrite/runtime/provenance.
6. Let bindings/history panels jump to cell anchors.

This matches the downloaded prototype while using the current `replapi` contract.

## 3. Add shape-driven result renderers before schema-driven widgets

Implement a renderer registry in the frontend:

```ts
type ResultRenderer = {
  id: string;
  label: string;
  canRender(value: unknown): boolean;
  render(value: unknown, ctx: ReplRenderContext): ReactNode;
};

const renderers = [
  codesignRunRenderer,
  codesignSweepRenderer,
  metricComparisonRenderer,
  manifestRenderer,
  tableRenderer,
  genericWidgetEnvelopeRenderer,
  jsonRenderer,
];
```

This gives immediate value for Phase 5 without waiting on go-go-goja schema changes.

### Codesign run renderer

For `RunResult`:

- metric cards:
  - scalar metrics (`latency_p95`, `request_count`);
  - map metrics expanded into cards (`tasks_by_device.cpu0`, `tasks_by_device.accel0`);
- device timeline:
  - pair `task_started` and `task_completed` by `requestId/taskId/deviceId`;
  - fallback to `metadata.durationNs` if a start event is missing;
  - color by device family or ID (`cpu` green/accent, `gpu` blue, memory/io warn);
- event table:
  - filter by `eventType`, `requestId`, `taskId`, `deviceId`;
  - cap visible rows and keep JSON/details expandable;
- scheduler decision table:
  - only `eventType === "scheduler_decision"`;
  - show timestamp, request, task, selected/chosen device, reason, candidate scores.

### Codesign sweep renderer

For `SweepResult`:

- cases table with case ID, run ID, swept values, event count, selected metrics;
- metric picker selecting numeric metric IDs present across cases;
- comparison chart when a `MetricComparison` is also returned;
- baseline selector and `lowerIsBetter` toggle if the frontend computes comparison client-side.

### Artifact/event renderer

For `GET /api/workbench/artifacts/events` responses:

- reuse the same event table/timeline/scheduler decision renderer;
- show source path and event count;
- avoid loading very large event streams indefinitely; Phase 5 can cap rows, later backend pagination should be added.

## 4. Add a helper/reference panel

The downloaded prototype’s reference panel is especially useful for discovery. The production version should merge three sources:

1. `replapi` docs endpoint (`/api/sessions/{id}/docs`) for runtime bindings/JSDoc;
2. bundled module docs for `researchctl` and `codesign` APIs;
3. frontend-local snippets for widget conventions and common codesign scripts.

Suggested sections:

- REPL helpers: `table`, `chart`, `html`, `interactive` (once supported);
- researchctl graph builders;
- codesign run/sweep builders;
- artifact/import flow;
- common result shapes and how they render.

## 5. Introduce live widgets in two production stages

### Stage A: client-side live controls

Do this first. It requires no backend changes and still feels interactive:

- event table filters;
- metric picker for charting sweep cases;
- baseline/lower-is-better controls for locally computed comparisons;
- timeline zoom/window controls;
- device/task selectors.

These controls operate on already-returned JSON and do not call back into Goja.

### Stage B: server-side live widget callbacks

Do this only after the schema extension above lands in go-go-goja:

- install `widget/table/chart/html/slider/interactive` helpers into workbench REPL runtime;
- capture widget payloads into `ExecutionReport.widget`;
- store widget handler references in the session service with lifecycle/expiry rules;
- add `/api/sessions/{id}/widgets/{widget_id}/event`;
- return updated widget views as protobuf JSON;
- decide what export/restore means for transient handlers.

## Design decisions

### Decision 1: Keep dark bench shell; borrow REPL interaction semantics

**Context:** `repl-ide(2).jsx` uses a cream paper/retro palette, while the previous bench IDE and current React workbench use a dark technical palette.

**Options:**

1. Replace workbench styling with the downloaded retro palette.
2. Keep dark shell and port only semantics/widgets.
3. Support both themes immediately.

**Decision:** Keep the dark shell and port semantics/widgets. Add theme support later if desired.

**Rationale:** The user previously asked to reuse the existing JSX/bench styling and widgets; Phase 4 already established the dark codesign bench style. The downloaded REPL file is more valuable for interaction patterns than for a conflicting palette.

**Consequences:** The REPL panels should visually match current cards/tabs/status pills, not the inline `retro-*` CSS verbatim.

**Status:** Accepted.

### Decision 2: Render codesign shapes before adding generic live widgets

**Context:** Codesign runs and sweeps are the immediate workbench use case.

**Options:**

1. Extend `replapi` first, then render all outputs through widget payloads.
2. Recognize known result shapes in the frontend now, add widget schema later.

**Decision:** Recognize known result shapes now.

**Rationale:** `RunResult`, `SweepResult`, `RunManifest`, and `MetricComparison` have stable JSON shapes already documented by the codesign module. The frontend can render them today through `resultJson`.

**Consequences:** The first visualizers are shape-based and frontend-owned. Generic server-side live widgets remain a follow-up.

**Status:** Accepted.

### Decision 3: Make live widgets schema-first, not ad hoc JSON

**Context:** The mock prototype sends arbitrary widget event payloads to an in-memory handler.

**Options:**

1. Add a researchctl-only ad hoc endpoint for widget events.
2. Add widget messages/routes to go-go-goja `replapi`.
3. Keep all widgets client-only forever.

**Decision:** Add schema-first widget support to `replapi` when server-side interactivity is required.

**Rationale:** The REPL transport is already protobuf-first. Widget payloads belong to the REPL session contract, not to researchctl specifically.

**Consequences:** Requires a GOJA follow-up before arbitrary `interactive(...)` server callbacks are production-grade.

**Status:** Proposed.

### Decision 4: Use `CellReport` tabs as the notebook details model

**Context:** The downloaded prototype’s five-tab details match current go-go-goja reporting concepts.

**Decision:** Render current `CellReport` fields directly: Static, Rewrite, Execution, Runtime, Provenance.

**Rationale:** This avoids a second frontend-only report model and showcases the work already done in GOJA-067.

**Consequences:** Missing fields should show graceful empty states rather than blocking rendering.

**Status:** Accepted.

## API sketches

### Frontend result renderer registry

```ts
interface ReplRenderContext {
  sessionId: string;
  cellId: number;
  workbenchApi: WorkbenchApi;
}

interface ResultRenderer {
  id: string;
  label: string;
  canRender(value: unknown): boolean;
  render(value: unknown, ctx: ReplRenderContext): React.ReactNode;
}
```

### Widget helper envelope for frontend-only detection

Before protobuf widget support lands, a user can still return a plain object envelope:

```js
({
  __workbenchWidget: true,
  type: "chart",
  summary: "Latency sweep",
  views: [
    { viewType: "chart", label: "Latency", data: { type: "bar", data: rows } },
    { viewType: "table", label: "Rows", data: { rows } }
  ]
})
```

The frontend can detect this as a temporary, documented convention. It should not be the long-term backend protocol.

### Codesign deterministic REPL seed

Use this as the default REPL preset for Phase 5 smoke tests:

```js
const codesign = require("codesign");

const run = codesign.runSpec("two-device break-even")
  .experiment("EXP-001")
  .backend("cpu-sim")
  .topology(t => t.cpu("cpu0", { speed: 1 }).accelerator("accel0", { speed: 10, setupNs: 500 }))
  .workload(w => w.fixed({ count: 20, interarrivalNs: 100 }).stage("infer", { computeUnits: 10000, supportedDevices: ["cpu0", "accel0"] }))
  .policy("min_finish_time")
  .metrics(m => m.latencyP95().tasksByDevice().taskTimeByDevice().deviceUtilization());

const runResult = run.run({ runId: "workbench-demo" });

const sweep = codesign.sweepSpec("speed sweep")
  .base(run)
  .axis("accel speed", "topology.devices.accel0.config.speed", [5, 10, 20]);
const sweepResult = sweep.run();
const comparison = codesign.compareMetric(sweepResult, "latency_p95", { baselineCase: "case-001", lowerIsBetter: true });

({ runResult, sweepResult, comparison });
```

## Implementation plan

### Phase 5A: codesign visualizers without replapi changes

1. Add TypeScript codesign shapes and guards:
   - `RunResult`, `RunManifest`, `SweepResult`, `MetricComparison`;
   - `isRunResult`, `isSweepResult`, `isMetricComparison`;
   - extractors for wrapper objects such as `{ runResult, sweepResult, comparison }`.
2. Add transformations:
   - metrics to cards;
   - `task_started`/`task_completed` to timeline rows;
   - `scheduler_decision` to table rows;
   - filterable event table rows;
   - sweep cases and metric-comparison chart rows.
3. Add UI cards:
   - Codesign metrics;
   - Device timeline;
   - Event stream table with filters;
   - Scheduler decisions;
   - Sweep comparison table/chart.
4. Update the default REPL preset to return deterministic run/sweep/comparison data.
5. Add frontend tests for guards and transformations.
6. Add a Playwright smoke plan/script that starts backend + Vite and runs the deterministic REPL preset.

### Phase 5B: REPL notebook UX using current replapi

1. Add session sidebar:
   - list/create/delete;
   - active session counts;
   - refresh.
2. Add bindings panel:
   - use `/api/sessions/{id}/bindings`;
   - jump to defining/last-updated cell when available.
3. Add docs/reference panel:
   - use `/api/sessions/{id}/docs`;
   - merge static researchctl/codesign snippets.
4. Replace single last-result display with cell scrollback:
   - append every `EvaluateResponse.cell`;
   - render source, result, console, and details tabs.
5. Add export/restore UI:
   - export modal/text area;
   - restore flow after endpoint semantics are verified.

### Phase 5C: client-side live controls

1. Add filter controls for event stream cards.
2. Add metric picker and baseline controls for sweeps.
3. Add timeline zoom/device filter.
4. Persist view state per cell locally in React state.

### Phase 5D / GOJA follow-up: server-side live widgets

1. Add widget protobuf messages to go-go-goja.
2. Extend `ExecutionReport` with optional widget payload.
3. Add widget event endpoint.
4. Install widget helpers in explicit workbench REPL runtime.
5. Add runtime/session lifecycle rules for widget handlers.
6. Extend `replapi-types` and update frontend client.

## Testing and validation strategy

### Unit tests

- Type guards reject malformed objects and accept known fixtures.
- Timeline derivation pairs `task_started`/`task_completed` correctly.
- Scheduler decision rows extract `chosenDevice`, `reason`, and `candidateScores` from metadata.
- Sweep comparison chart rows preserve baseline marking.
- Generic table/JSON widget fallback does not throw on unknown shapes.

### Frontend build checks

- `make frontend-check` remains the Phase 5 baseline.
- Add tests under `web/workbench/src/*test.ts` for pure transformations.

### Backend/API checks

- Existing Go tests for `/api/sessions` and workbench artifact endpoints remain the backend baseline.
- Add a deterministic REPL smoke that evaluates the seed script and expects:
  - successful status;
  - a detected run result;
  - visible metric cards;
  - visible timeline rows;
  - visible scheduler table rows.

### Visual checks

- Use Playwright screenshot after running the deterministic preset.
- Verify the right-side visualizer pane has no raw-JSON-only rendering for common codesign results.

## Risks and mitigations

| Risk | Impact | Mitigation |
| --- | --- | --- |
| Shape-based frontend renderers drift from Go codesign structs. | Visualizer silently misses results. | Keep fixtures from real `codesign.run(...)` output and add tests. |
| Very large event streams freeze the browser. | Bad UX for long runs. | Cap rows client-side now; add backend pagination later. |
| Live widget callbacks become impossible to restore. | Export/restore semantics confusing. | Treat server-side handlers as ephemeral unless full replay semantics are specified. |
| Widget helpers collide with user globals. | Surprising REPL behavior. | Install helpers under a small namespace or document reserved helper names. |
| Generic HTML widgets create XSS risk. | Security issue. | Render HTML in sandboxed iframe or disable until trusted-local mode is explicit. |
| Recharts dependency increases bundle size. | Larger frontend. | Use lightweight CSS/SVG charts for Phase 5 unless Recharts is already justified. |

## Alternatives considered

### Alternative: Port `repl-ide(2).jsx` directly

Rejected. The mock backend duplicates behavior that now belongs in go-go-goja, and the styling conflicts with the existing dark bench shell. The component ideas are useful, but the code should be reimplemented around generated `replapi-types` and current workbench components.

### Alternative: Add generic widget schema before any codesign visualizers

Rejected for Phase 5. It delays the primary researchctl/codesign use case even though current `resultJson` is enough to render run/sweep outputs.

### Alternative: Only render raw JSON until widgets exist

Rejected. It discards the most valuable behavior from both legacy prototypes: immediate visual interpretation of metrics, timelines, scheduler decisions, and comparisons.

## Open questions

1. Should workbench helper functions (`table`, `chart`, `interactive`) be global names, namespaced under `workbench`, or exported from `require("workbench")`?
2. Should server-side `interactive(...)` widgets be replayable after restore, or explicitly ephemeral?
3. Should HTML widgets be supported at all, or only through sandboxed iframes in trusted-local mode?
4. Should `replapi` widget support live in go-go-goja core, or in an optional extension package?
5. How large can event streams become before backend pagination/filtering is mandatory?

## References

- `~/Downloads/repl-ide(2).jsx`: downloaded REPL prototype with live widgets and notebook-like UI.
- `design-doc/01-backend-server-and-react-repl-visualizer-port-study.md`: original backend/server/workbench design.
- `reference/02-legacy-ide-and-api-evidence-inventory.md`: evidence inventory for legacy bench IDEs and current APIs.
- `web/workbench/src/App.tsx`: current Phase 4 React shell.
- `web/workbench/src/components/WorkbenchWidgets.tsx`: current card/metric/timeline/table widget primitives.
- `web/workbench/src/api/replapi.ts`: generated-schema REPL frontend client.
- `go-go-goja/proto/goja/replapi/v1/replapi.proto`: current protobuf REPL schema.
- `go-go-goja/pkg/replhttp/proto_handler.go`: current protobuf JSON HTTP routes.
- `cmd/researchctl/doc/codesign-js-api-reference.md`: codesign result/sweep/comparison API reference.
