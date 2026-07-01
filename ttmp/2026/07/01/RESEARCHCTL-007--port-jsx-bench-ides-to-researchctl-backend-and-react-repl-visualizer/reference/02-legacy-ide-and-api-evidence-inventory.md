---
Title: Legacy IDE and API evidence inventory
Ticket: RESEARCHCTL-007
Status: active
Topics:
    - researchctl
    - cpu-gpu-codesign
    - go-go-goja
    - javascript-bindings
    - architecture
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ../../../../../../../go-go-goja/pkg/doc/04-repl-usage.md
      Note: Schema-first replapi HTTP route and TypeScript consumer documentation
    - Path: ../../../../../../../go-go-goja/pkg/replhttp/proto_handler.go
      Note: Actual protobuf JSON HTTP handler routes
    - Path: cmd/researchctl/doc/codesign-js-api-reference.md
      Note: Current codesign JavaScript API reference
    - Path: cmd/researchctl/doc/codesign-js-user-guide.md
      Note: Current codesign workbench JavaScript user guide
    - Path: cmd/researchctl/doc/researchctl-js-api-reference.md
      Note: Current research graph JavaScript API reference
    - Path: cmd/researchctl/doc/researchctl-js-user-guide.md
      Note: Current research graph JavaScript user guide
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle/00-readme.md
      Note: Legacy bundle overview for both IDE prototypes
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle/01-codesign-bench-ide/controller.js
      Note: Legacy codesign visualizer/controller behavior
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle/02-researchctl-bench-ide/controller.js
      Note: Legacy research graph visualizer/controller behavior
    - Path: ttmp/2026/07/01/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle/00-readme.md
      Note: Original bundle inventory for both IDE prototypes and combined workflow
    - Path: ttmp/2026/07/01/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle/01-codesign-bench-ide/controller.js
      Note: Legacy simulator IDE controller and visualizer behavior
    - Path: ttmp/2026/07/01/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle/02-researchctl-bench-ide/controller.js
      Note: Legacy research graph IDE controller and graph/report views
ExternalSources: []
Summary: Evidence inventory for porting the original browser IDE prototypes to a Go backend plus React editor/REPL/visualizer application.
LastUpdated: 2026-07-01T13:12:00-07:00
WhatFor: Map current APIs and legacy UI behavior before implementation.
WhenToUse: Read before designing or implementing a researchctl web workbench.
---


# Legacy IDE and API evidence inventory

## Goal

This reference records the evidence used to design a backend server plus React editor/REPL/visualizer application for `researchctl`. It ties the current Go/go-go-goja APIs to the old browser prototypes so implementers can preserve the useful workflows without reusing the legacy runtime code as source of truth.

## Context

The original prompt referred to “JSX IDE + visualizers.” The repository scan found no React/JSX/TSX application source in the current researchctl tree. The relevant legacy assets are self-contained HTML/JavaScript prototypes under the RESEARCHCTL-002 source bundle. Earlier RESEARCHCTL-003 notes already observed the same thing: the old bundle is useful as a UX/API reference, but the current Go packages and go-go-goja modules are the runtime source of truth.

## Quick Reference

### Current API boundary

| Area | Evidence | Porting implication |
| --- | --- | --- |
| Research graph JS API | `cmd/researchctl/doc/researchctl-js-user-guide.md:21-23` says the API builds YAML/JSON-equivalent research graphs and intentionally exposes only `require("researchctl")` during project loading. | Project editing/validation should call the safe research graph loader/API; do not expose side-effectful codesign runs during passive project load. |
| Research graph builder shape | `cmd/researchctl/doc/researchctl-js-api-reference.md:47-64` lists `ProjectBuilder` methods for goals, questions, hypotheses, work packages, experiments, sources, evidence, decisions, reports, review rules, views, `toSpec`, and `validate`. | The React graph editor can map these entities to forms/cards and can execute project JS through the backend for validation. |
| Research lifecycle | `cmd/researchctl/doc/researchctl-js-user-guide.md:102-130` explains question → hypothesis → experiment → evidence → decision links. | The visual graph should emphasize relationship edges, not just entity lists. |
| Codesign workbench API | `cmd/researchctl/doc/codesign-js-user-guide.md:23-25` says `codesign` is side-effectful and belongs in explicit workbench/REPL/jsverbs contexts. | The React REPL tab can expose `require("codesign")`; project-file validation must not. |
| One-run execution | `cmd/researchctl/doc/codesign-js-user-guide.md:29-53` shows `codesign.runSpec(...).run(...)`. | The first interactive workbench flow should let a user run a script cell and render the returned `RunResult`. |
| Artifact capture | `cmd/researchctl/doc/codesign-js-user-guide.md:71-88` and `cmd/researchctl/doc/codesign-js-api-reference.md:213-232` describe `writeArtifacts` layout. | Backend should own artifact roots, path policy, and optional event persistence. |
| Sweeps and comparisons | `cmd/researchctl/doc/codesign-js-user-guide.md:115-155` and API reference lines `174-198`, `234-250` document sweep expansion and metric comparison. | Frontend needs table/chart components for `SweepResult` and `MetricComparison`, not only one-run timelines. |
| Callback extensions | `cmd/researchctl/doc/codesign-js-user-guide.md:179-205` and API reference lines `253-263` document JS callback devices/policies/metrics. | REPL execution is essential because callback functions must live in a Goja runtime, not in static YAML alone. |
| REPL HTTP API | `go-go-goja/pkg/doc/04-repl-usage.md:371-413` documents protobuf JSON `/api/sessions` routes and TypeScript decoding through `replapi-types`. | The frontend can use generated TypeScript schemas for session lifecycle, evaluation, history, bindings, docs, and exports. |

### Legacy IDE assets

| Legacy asset | Evidence | Keep | Replace |
| --- | --- | --- | --- |
| `01-codesign-bench-ide` | Bundle README lines `29-44`: left side edits Plugins/Script/Streams against the codesign kernel; right side shows metrics, device timeline, charts. | Preserve the workbench layout: editor tabs, run button, metric cards, timeline, bar charts, stream queries. | Replace in-browser simulator kernel with Go `pkg/codesign/*` through `require("codesign")` in backend REPL. |
| `02-researchctl-bench-ide` | Bundle README lines `46-62`: left side Grammar/Engine/Project, right side Graph/Validate/Check-Done/Status/Apply/Render. | Preserve graph, validation, check-done, status, apply plan, and render previews. | Replace browser `engine.js` with Go `pkg/research/*` and CLI/server handlers. |
| Combined workflow | Bundle README lines `64-85`: `bridge.js` converts run results into researchctl Experiment/Evidence data and supports tiered validation examples. | Preserve deliberate split: run expensive experiment, persist artifacts, then import manifest into research graph. | Replace fake modules with real `require("codesign")`, `require("researchctl")`, and `pkg/research/experimentrun`. |
| Tool workflow pattern | Bundle README lines `87-108`: runs are separate from cheap researchctl commands. | Keep one artifact corpus and cheap project validation/rendering loop. | Do not make validation implicitly run simulations. |

### Current Go runtime evidence

| Package/file | Evidence | Meaning for the web app |
| --- | --- | --- |
| `pkg/gojamodules/researchctl/module.go` | Lines `39-45` wire `project`, `fromSpec`, and `validate`; lines `17-18` implement native module and TypeScript declarer. | Include this module in the backend REPL/runtime factory for graph authoring cells. |
| `pkg/research/projectio/load.go` | Lines `35-39` create a runtime factory restricted by `engine.MiddlewareOnly("researchctl")`. | Keep this boundary for project files and for any `/api/projects/validate` endpoint that evaluates trusted project JS. |
| `pkg/gojamodules/codesign/module.go` | Lines `25-40` expose `runSpec`, `sweepSpec`, `run`, `runSweep`, `writeArtifacts`, `compareMetric`, `summarize`, etc. | Include this module only in explicit workbench REPL sessions. |
| `pkg/gojamodules/codesign/api.go` | Lines `50-62` validate and run through the Go simulator; lines `91-119` write artifacts. | The backend can rely on the JS module instead of adding duplicate HTTP run endpoints initially. |
| `pkg/codesign/simulator/simulator.go` | Lines `54-172` execute deterministic runs and return `RunResult{runId, events, metrics}`. | The visualizer can detect this shape and render metrics/timelines. |
| `pkg/codesign/artifacts/manifest.go` | Lines `32-47` define manifest fields; lines `156-183` write run specs, manifests, and optional events JSONL. | The backend should return both immediate run results and durable artifact paths when requested. |
| `pkg/research/experimentrun/bridge.go` | Lines `32-67` plans graph patches from a manifest; lines `49-63` build processed evidence. | The React app should preview import patches before mutating project files. |
| `cmd/researchctl/cmds/experiment.go` | Lines `31-72`, `75-99`, `101-130`, and `132-167` implement run, run-sweep, import-manifest, and scaffold-run CLI flows. | Backend endpoints can wrap the same packages, not shell out to the CLI. |

## Usage Examples

### Detecting a codesign run result in React

```ts
type RunResultLike = {
  runId: string;
  events: Array<{ eventType: string; tsNs: bigint | number; deviceId?: string; metadata?: unknown }>;
  metrics: Array<{ id: string; value: unknown; unit?: string }>;
};

function isRunResult(value: unknown): value is RunResultLike {
  return !!value && typeof value === "object" &&
    typeof (value as any).runId === "string" &&
    Array.isArray((value as any).events) &&
    Array.isArray((value as any).metrics);
}
```

### Minimal frontend REPL call with generated schemas

```ts
import { fromJson } from "@bufbuild/protobuf";
import { EvaluateResponseSchema } from "replapi-types";

const body = await fetch(`/api/sessions/${sessionId}/evaluate`, {
  method: "POST",
  headers: { "Content-Type": "application/json" },
  body: JSON.stringify({ schemaVersion: 1, source }),
}).then(r => r.json());

const response = fromJson(EvaluateResponseSchema, body);
```

## Related

- `design-doc/01-backend-server-and-react-repl-visualizer-port-study.md`
- `RESEARCHCTL-003` source map and implementation guide for codesign go-go-goja bindings
- `GOJA-067` protobuf replapi schema and TypeScript package work
