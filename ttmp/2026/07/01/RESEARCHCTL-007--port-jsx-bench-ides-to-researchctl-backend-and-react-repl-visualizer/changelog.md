# Changelog

## 2026-07-01

- Initial workspace created


## 2026-07-01

Created RESEARCHCTL-007 workbench port study: read current researchctl/codesign JS guides and API references, inventoried the legacy HTML/JS IDE visualizers, mapped replapi plus researchctl/codesign APIs to a Go backend and React frontend architecture, and wrote phased implementation/validation guidance.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/design-doc/01-backend-server-and-react-repl-visualizer-port-study.md — Primary backend server and React workbench design study
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/reference/01-investigation-diary.md — Investigation diary for ticket creation and API/IDE study
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/reference/02-legacy-ide-and-api-evidence-inventory.md — Legacy IDE and API evidence inventory


## 2026-07-01

Uploaded RESEARCHCTL-007 Web Workbench Port Study bundle to reMarkable at /ai/2026/07/01/RESEARCHCTL-007.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/design-doc/01-backend-server-and-react-repl-visualizer-port-study.md — Included in uploaded reMarkable bundle
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/reference/01-investigation-diary.md — Recorded reMarkable upload handoff
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/reference/02-legacy-ide-and-api-evidence-inventory.md — Included in uploaded reMarkable bundle


## 2026-07-01

Phase 1 implementation: added researchctl serve backend skeleton, mounted local protobuf replapi sessions, exposed explicit researchctl/codesign workbench modules, added health endpoint and tests, and validated against local ../go-go-goja with a temporary two-module go.work.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/cmds/serve.go — Serve CLI command
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/workbench/server/server.go — Workbench server skeleton
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/workbench/server/server_test.go — Protobuf REPL and module availability tests
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/tasks.md — Phase 1 tasks marked complete


## 2026-07-01

Phase 2 implementation: added workspace path guard, file read/write endpoints, project validate/status/render/apply-plan endpoints, inline project source loading, unsafe path tests, and project-loader safety coverage.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/workbench/server/paths.go — Workspace path safety
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/workbench/server/server_test.go — Endpoint validation tests
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/workbench/server/workbench.go — Workbench file/project endpoints
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/tasks.md — Phase 2 checklist completion


## 2026-07-01

Phase 3 implementation: added experiment scaffold-run, import-manifest-plan, and artifact events endpoints with tests for scaffold output, add-evidence patch preview, and events JSONL reading.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/workbench/server/server_test.go — Phase 3 endpoint tests
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/workbench/server/workbench.go — Experiment/artifact endpoint implementation
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/tasks.md — Phase 3 checklist completion


## 2026-07-01

Phase 4 implementation: added a Vite/React/TypeScript workbench foundation with protobuf replapi client, workbench endpoint client, legacy bench IDE styling/widgets, session picker, and Makefile frontend validation.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/Makefile — frontend-check target
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/App.tsx — React workbench shell
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/api/replapi.ts — Typed replapi client
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/styles/workbench.css — Legacy styling reuse


## 2026-07-01

Added design doc for incorporating repl-ide(2).jsx REPL notebook/live-widget concepts into the researchctl workbench while preserving schema-first replapi and the current dark bench shell.

### Related Files

- /home/manuel/Downloads/repl-ide(2).jsx — Design source prototype
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/proto/goja/replapi/v1/replapi.proto — Current replapi schema boundary
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/design-doc/02-repl-live-widgets-and-codesign-visualizer-integration-design.md — New live-widget integration design


## 2026-07-01

Phase 5A implementation: added shape-driven codesign visualizers for REPL resultJson, tests for run/sweep/comparison transforms, and CodeMirror JavaScript highlighting for the project/REPL editor.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/App.tsx — Default preset and editor wiring
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/codesign.ts — Codesign shape guards/transforms
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/components/CodesignVisualizers.tsx — Codesign visualizer UI
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/components/WorkbenchCodeEditor.tsx — CodeMirror editor integration


## 2026-07-01

Added runtime JSON inspector for REPL runResult payloads with raw JSON/tree toggle and copy-to-clipboard button.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/App.tsx — Runtime result integration
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/components/JsonInspector.tsx — JSON inspector component
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/styles/workbench.css — JSON inspector styling


## 2026-07-01

Phase 5B implementation: added REPL notebook panel for history, bindings, docs, export, and restore using existing replapi routes; hardened JSON inspector for exports.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/App.tsx — Notebook panel integration
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/api/replapi.ts — New replapi client methods
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/components/JsonInspector.tsx — Export-safe inspector
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/components/ReplNotebookPanel.tsx — Notebook panel UI


## 2026-07-01

Fixed opening-page Validate Graph failure by mapping inline project sourceKind to .js before loading temporary project files; added regression coverage.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/workbench/server/server_test.go — inline validation regression
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/workbench/server/workbench.go — sourceKind normalization


## 2026-07-01

Completed browser retest for opening-page Validate Graph: default source now uses the project builder DSL, frontend validation reads backend issues, and generated s/ scratch output is ignored.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/.gitignore — Generated scratch output ignore rule
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/App.tsx — Default source and validation status
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/api/workbench.ts — Validation issue model


## 2026-07-01

Added tab-aware startup presets for project graphs, REPL visualizer demos, manifest JSON, and event-stream JSONL; selecting presets now loads editor source and preset catalog tests run in frontend-check.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/App.tsx — Preset UI wiring
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/presets.test.ts — Preset coverage
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/web/workbench/src/presets.ts — Preset catalog


## 2026-07-01

Added devctl support for running and lifecycle-managing the workbench: backend/frontend launch plan, validation, isolated local go.work handling, docs, and ignored runtime state.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/.devctl.yaml — Plugin registration
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/README.md — Usage docs
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/devctl/researchctl_workbench_plugin.py — devctl plugin

