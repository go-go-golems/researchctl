---
Title: Investigation diary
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
    - Path: ../../../../../../../../../../Downloads/repl-ide(2).jsx
      Note: Prototype that shaped the design
    - Path: ../../../../../../../go-go-goja/proto/goja/replapi/v1/replapi.proto
      Note: Schema gap analysis for live widgets
    - Path: .devctl.yaml
      Note: devctl plugin registration
    - Path: .gitignore
      Note: |-
        Ignore generated s/ scratch run outputs
        Generated devctl state/workspace ignore rules
    - Path: Makefile
      Note: Frontend validation targets
    - Path: README.md
      Note: devctl operator workflow documentation
    - Path: cmd/researchctl/cmds/commands_test.go
      Note: Serve command help registration test
    - Path: cmd/researchctl/cmds/root.go
      Note: Serve command registration
    - Path: cmd/researchctl/cmds/serve.go
      Note: Phase 1 serve command
    - Path: devctl/researchctl_workbench_plugin.py
      Note: devctl protocol plugin and service launch plan
    - Path: pkg/workbench/server/paths.go
      Note: Phase 2 workspace path guard
    - Path: pkg/workbench/server/server.go
      Note: Phase 1 backend server skeleton and replapi mounting
    - Path: pkg/workbench/server/server_test.go
      Note: |-
        Phase 1 health/session/protobuf REPL tests
        Phase 2 endpoint and project-loader safety tests
        Phase 3 scaffold/import/events endpoint tests
        Regression coverage for sourceKind inline validation
    - Path: pkg/workbench/server/workbench.go
      Note: |-
        Phase 2 file and project graph endpoint handlers
        Phase 3 experiment and artifact endpoint handlers
        Inline sourceKind normalization fix
    - Path: ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/design-doc/01-backend-server-and-react-repl-visualizer-port-study.md
      Note: |-
        Primary design study produced from this investigation
        Primary design study created in Step 1
    - Path: ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/design-doc/02-repl-live-widgets-and-codesign-visualizer-integration-design.md
      Note: New REPL live-widget and codesign visualizer integration design
    - Path: ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/reference/02-legacy-ide-and-api-evidence-inventory.md
      Note: |-
        Evidence inventory for current APIs and legacy IDE behavior
        Evidence inventory created in Step 1
    - Path: ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/tasks.md
      Note: |-
        Detailed phase/task tracking
        Phase 2 tasks marked complete
        Phase 3 tasks marked complete
        Phase 4 checklist completion
        Phase 5 checklist completion
        Phase 5B checklist additions
        Preset task completion
        Phase 7 devctl support task
    - Path: web/workbench/package.json
      Note: Preset test wired into frontend test script
    - Path: web/workbench/src/App.tsx
      Note: |-
        Phase 4 React workbench shell and session picker
        Default REPL preset and CodeMirror integration
        Runtime result card now renders JsonInspector
        REPL notebook panel wiring
        Default project DSL and validation handling fix
        Tab-aware preset selection and editor source loading
    - Path: web/workbench/src/api/replapi.ts
      Note: |-
        Schema-first replapi frontend client
        Phase 5B session history/bindings/docs/export/restore API clients
    - Path: web/workbench/src/api/workbench.ts
      Note: Validation response contract helper
    - Path: web/workbench/src/codesign.test.ts
      Note: Phase 5A visualizer transform tests
    - Path: web/workbench/src/codesign.ts
      Note: Phase 5A codesign result guards and transforms
    - Path: web/workbench/src/components/CodesignVisualizers.tsx
      Note: Phase 5A visualizer cards/tables/charts
    - Path: web/workbench/src/components/JsonInspector.tsx
      Note: |-
        Runtime JSON inspector with raw/tree modes and copy button
        Export-safe raw/tree JSON inspector updates
    - Path: web/workbench/src/components/ReplNotebookPanel.tsx
      Note: REPL notebook panel
    - Path: web/workbench/src/components/WorkbenchCodeEditor.tsx
      Note: CodeMirror editor wrapper
    - Path: web/workbench/src/components/WorkbenchWidgets.tsx
      Note: Reusable metric/timeline/graph/table widgets
    - Path: web/workbench/src/presets.test.ts
      Note: Preset catalog invariant tests
    - Path: web/workbench/src/presets.ts
      Note: Typed startup preset catalog
    - Path: web/workbench/src/styles/workbench.css
      Note: |-
        Legacy bench IDE styling reused for React workbench
        CodeMirror and visualizer styling
        JSON inspector dark devtools-like styling
        REPL notebook panel styling
        Preset description styling
ExternalSources: []
Summary: Chronological diary for RESEARCHCTL-007 backend server and React workbench planning.
LastUpdated: 2026-07-01T13:12:00-07:00
WhatFor: Record the investigation steps, evidence, and design decisions behind the workbench port study.
WhenToUse: Read before continuing implementation or reviewing the design.
---














# Diary

## Goal

This diary records the investigation and planning work for porting the legacy researchctl/codesign browser IDE prototypes to a Go backend plus React editor, REPL, and visualizer application.

## Step 1: Create Ticket and Study Current APIs

I created RESEARCHCTL-007 and used it as a focused workspace for the port study. The first investigation pass read the newly implemented `researchctl` and `codesign` JavaScript user guides/API references, the go-go-goja `replapi` protobuf JSON notes, and the legacy IDE bundle inventory.

The main conclusion is that the legacy “JSX IDE” assets are not actually React/JSX sources in this repository. They are self-contained HTML/JavaScript prototypes. That changes the porting strategy: preserve their workflows and visual outputs, but use the current Go packages, go-go-goja modules, and `replapi` transport as the runtime source of truth.

### Prompt Context

**User prompt (verbatim):** "Ok, let's create a new ticket back in researchctl, which has significantly changed since we last looked, as all the apis have been implemented (and have a user guide + api reference). Read those, and then search for the JSX IDE + visualizers that are in there, and study how we could use the replapi + the codesign / researchctl APIs to port the system over as a backend server + frontend editor / REPL / visualizer app, using our own react and all."

**Assistant interpretation:** Create a new docmgr ticket in the current researchctl worktree, read the current user/API documentation, locate the legacy IDE/visualizer assets, and write a design study for a backend server plus React frontend that uses go-go-goja replapi and the researchctl/codesign APIs.

**Inferred user intent:** The user wants an evidence-backed implementation plan for turning the prototype IDE experience into a real researchctl web workbench now that the backend APIs exist.

**Commit (code):** N/A — documentation/planning only so far.

### What I did

- Switched from the old `main` checkout to the active researchctl worktree at `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl`.
- Created ticket `RESEARCHCTL-007` titled `Port JSX bench IDEs to researchctl backend and React REPL visualizer`.
- Added the primary design doc: `design-doc/01-backend-server-and-react-repl-visualizer-port-study.md`.
- Added the investigation diary: `reference/01-investigation-diary.md`.
- Added an evidence inventory: `reference/02-legacy-ide-and-api-evidence-inventory.md`.
- Read these current researchctl docs:
  - `cmd/researchctl/doc/researchctl-js-user-guide.md`
  - `cmd/researchctl/doc/researchctl-js-api-reference.md`
  - `cmd/researchctl/doc/codesign-js-user-guide.md`
  - `cmd/researchctl/doc/codesign-js-api-reference.md`
- Read go-go-goja REPL API evidence:
  - `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/doc/04-repl-usage.md`
  - `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/replhttp/proto_handler.go`
  - `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/replapi/app.go`
- Searched for JSX/React/visualizer sources and found the relevant legacy prototypes under the RESEARCHCTL-002 bundle.
- Wrote the design study with backend architecture, frontend component map, endpoint sketch, decision records, phased plan, tests, risks, and open questions.

### Why

- A new ticket keeps this planning work separate from the completed API implementation tickets.
- Reading the new docs first prevents designing against obsolete prototype APIs.
- The old browser IDEs still define useful UX behavior, but the newly implemented Go APIs should now own execution, validation, artifacts, and REPL state.

### What worked

- `docmgr` ticket creation and document creation worked cleanly.
- The current docs provide enough API surface to design a real workbench.
- Repository search clearly identified the legacy IDE assets and confirmed there is no React/JSX source tree to literally port.
- The go-go-goja REPL API now has schema-first protobuf JSON routes and TypeScript bindings, which gives the React frontend a strong typed transport for session/evaluation behavior.

### What didn't work

- Attempting to switch `/home/manuel/code/wesen/go-go-golems/researchctl` to `task/benchmark-cpu-inference` failed because that branch is already checked out in `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl`:

```text
fatal: 'task/benchmark-cpu-inference' is already used by worktree at '/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl'
```

- The first attempted read of a RESEARCHCTL-006 design file used the wrong filename:

```text
ENOENT: no such file or directory, access '/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/design-doc/01-xgoja-provider-support-for-researchctl-javascript-modules.md'
```

### What I learned

- The active researchctl implementation lives in the benchmark worktree, not the older `main` checkout.
- `researchctl` now has a clean split between passive project graph construction and explicit workbench execution.
- `replapi` is now a strong fit for the frontend REPL because it already covers sessions, evaluation, history, bindings, docs, and exports through protobuf JSON.
- The legacy IDEs should be mined for visual behavior and workflow sequencing, not reused as runtime implementation.

### What was tricky to build

- The prompt used “JSX IDE,” but the repository evidence showed no JSX/React sources. I handled this by documenting the mismatch explicitly and treating the legacy HTML/JS IDEs as UX references.
- The architecture needs two JavaScript runtime policies: safe project loading with only `researchctl`, and explicit workbench REPL execution with both `researchctl` and `codesign`. Collapsing them would be easier, but would violate the safety boundary documented in the user guides and implemented in `projectio.LoadProjectJS`.

### What warrants a second pair of eyes

- The proposed `researchctl serve` runtime factory and `repldb` store setup should be checked against the exact current go-go-goja APIs before implementation.
- The proposed handwritten workbench JSON endpoints may eventually deserve protobuf/OpenAPI schemas; reviewers should decide whether that should happen in Phase 1 or after the endpoint surface stabilizes.
- File write endpoints need careful path and symlink escape review before they are enabled.

### What should be done in the future

- Implement Phase 1 of the design: `researchctl serve`, `pkg/workbench/server`, and `replapi` mounting with `researchctl`/`codesign` modules available in explicit workbench sessions.
- Add frontend fixtures for `RunResult`, `SweepResult`, metric comparison, project specs, and manifest import plans before building visual components.

### Code review instructions

- Start with `reference/02-legacy-ide-and-api-evidence-inventory.md` to see the evidence map.
- Then review `design-doc/01-backend-server-and-react-repl-visualizer-port-study.md`, especially the safety-boundary decision records and phased implementation plan.
- Validate doc hygiene with:

```bash
docmgr --root ttmp doctor --ticket RESEARCHCTL-007 --stale-after 30
```

### Technical details

Key commands used:

```bash
cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl
docmgr --root ttmp ticket create-ticket --ticket RESEARCHCTL-007 --title "Port JSX bench IDEs to researchctl backend and React REPL visualizer" --topics researchctl,cpu-gpu-codesign,go-go-goja,javascript-bindings,architecture
docmgr --root ttmp doc add --ticket RESEARCHCTL-007 --doc-type design-doc --title "Backend server and React REPL visualizer port study"
docmgr --root ttmp doc add --ticket RESEARCHCTL-007 --doc-type reference --title "Investigation diary"
docmgr --root ttmp doc add --ticket RESEARCHCTL-007 --doc-type reference --title "Legacy IDE and API evidence inventory"
rg -n "JSX|jsx|React|react|visual|Visualizer|chart|canvas|svg|IDE|ide|CodeMirror|monaco|plot|timeline|stream|dag|graph" ...
```

## Step 2: Upload the Workbench Port Study to reMarkable

After the user asked whether the report had been uploaded, I confirmed it had not been uploaded yet and completed the reMarkable delivery. I bundled the design study, evidence inventory, investigation diary, and tasks into one PDF with a table of contents.

The upload succeeded to the ticket-specific folder `/ai/2026/07/01/RESEARCHCTL-007`, so the planning package is now available on the device/cloud alongside the earlier researchctl ticket bundles.

### Prompt Context

**User prompt (verbatim):** "did you upload to remarkable?"

**Assistant interpretation:** Confirm upload status and, since it had not been done, upload the RESEARCHCTL-007 document bundle to reMarkable.

**Inferred user intent:** The user expected the completed ticket research deliverable to be available on reMarkable for reading/review.

**Commit (code):** N/A — documentation/upload bookkeeping only.

### What I did

- Ran a dry-run bundle upload for the RESEARCHCTL-007 docs.
- Uploaded the bundle with:

```bash
remarquee upload bundle \
  ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/design-doc/01-backend-server-and-react-repl-visualizer-port-study.md \
  ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/reference/02-legacy-ide-and-api-evidence-inventory.md \
  ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/reference/01-investigation-diary.md \
  ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/tasks.md \
  --name "RESEARCHCTL-007 Web Workbench Port Study" \
  --remote-dir "/ai/2026/07/01/RESEARCHCTL-007" \
  --toc-depth 2 \
  --non-interactive
```

### Why

- The ticket-research workflow expects a bundled reMarkable handoff for long-form design deliverables.

### What worked

- Dry-run showed the expected four markdown files in the bundle.
- Real upload succeeded with:

```text
OK: uploaded RESEARCHCTL-007 Web Workbench Port Study.pdf -> /ai/2026/07/01/RESEARCHCTL-007
```

### What didn't work

- N/A.

### What I learned

- I had completed validation and commit in Step 1 but skipped the upload handoff until the user explicitly asked.

### What was tricky to build

- N/A; this was delivery bookkeeping rather than implementation.

### What warrants a second pair of eyes

- N/A.

### What should be done in the future

- For future ticket-research deliverables, perform the reMarkable upload before final handoff unless explicitly told not to.

### Code review instructions

- No code review needed. Verify by checking the upload success message above if needed.

### Technical details

- Remote path: `/ai/2026/07/01/RESEARCHCTL-007`
- Bundle name: `RESEARCHCTL-007 Web Workbench Port Study.pdf`

## Step 3: Implement Phase 1 Serve Skeleton Against the Local go-go-goja REPL API

This step started implementation rather than only planning. I added the first backend slice for the workbench: a `pkg/workbench/server` package that normalizes local paths, opens a persistent `repldb` store, constructs a `replapi.App`, mounts the REPL HTTP handler under `/api/sessions`, and exposes a small `/api/workbench/health` endpoint. I also added a `researchctl serve` command with local workspace/artifact/session-db flags.

A key correction happened during this step: I initially inspected the published `github.com/go-go-golems/go-go-goja v0.10.1` module cache because that is what `researchctl/go.mod` currently requires. The user pointed out that the active workspace has `../go-go-goja`, which contains the newly implemented protobuf `replapi`. I corrected validation to use a temporary `go.work` containing only local `researchctl` and local `go-go-goja`, avoiding the stale module cache and avoiding the incompatible sibling `./goja` checkout.

### Prompt Context

**User prompt (verbatim):** "Add detailed tasks and phases so that we can keep track of where you are precisely. Then work on them one by one, keeping a detailed diary as you go."

**Follow-up user prompt (verbatim):** "there's ./go-go-goja/ right? why look at the old version?"

**Assistant interpretation:** Expand RESEARCHCTL-007 into detailed task phases, start implementing Phase 1, and keep diary/changelog status precise; correct the dependency/source-of-truth mistake by using the local sibling go-go-goja checkout.

**Inferred user intent:** The user wants granular implementation tracking and expects workbench implementation to integrate with the freshly implemented local protobuf replapi rather than an old released module.

**Commit (code):** N/A — pending commit for Phase 1 at time of diary entry.

### What I did

- Rewrote `tasks.md` into detailed phases 0–7.
- Added `pkg/workbench/server/server.go`:
  - `Config`, `Server`, `HealthResponse`.
  - path normalization for workspace, artifacts dir, and session DB.
  - persistent `repldb.Open` setup.
  - `replapi.New(..., replapi.WithStore(store))` setup.
  - runtime factory restricted to explicit workbench modules: `researchctl` and `codesign`.
  - REPL handler mounting under `/api/sessions` and `/api/sessions/`.
  - `/api/workbench/health`.
- Added `pkg/workbench/server/server_test.go`:
  - verifies health returns absolute normalized paths.
  - verifies session creation returns protobuf JSON with `schemaVersion`.
  - verifies evaluating JavaScript can `require("researchctl")` and `require("codesign")` in an explicit workbench session.
- Added `cmd/researchctl/cmds/serve.go` with `--addr`, `--workspace`, `--artifacts`, and `--session-db`.
- Registered `serve` in `cmd/researchctl/cmds/root.go`.
- Added a command registration/help test in `cmd/researchctl/cmds/commands_test.go`.

### Why

- Phase 1 establishes the backend seam the React app will use later.
- Mounting `replapi` avoids inventing a second REPL transport.
- Restricting the workbench runtime to `researchctl` and `codesign` keeps the explicit execution environment focused while preserving the separate safe project-loader path.
- Using a temporary local `go.work` validates against the actual protobuf replapi implementation in `../go-go-goja` without introducing a local `replace` into `researchctl/go.mod`.

### What worked

- Targeted Phase 1 validation passed with a temporary two-module workfile:

```bash
GOWORK="$tmp/go.work" go test ./pkg/workbench/server ./cmd/researchctl/cmds -count=1
```

- Full repository validation also passed with the same temporary local workfile:

```bash
GOWORK="$tmp/go.work" go test ./... -count=1
```

- The server test confirms the local protobuf handler by asserting `schemaVersion` appears in create/evaluate responses.

### What didn't work

- I first looked at the module cache for `github.com/go-go-golems/go-go-goja@v0.10.1`, which still has the old JSON-only handler. That was the wrong source of truth for this workspace.
- Updating and using the parent `go.work` directly exposed an unrelated sibling `./goja` mismatch:

```text
# github.com/dop251/goja_nodejs/goutil
../../../../go/pkg/mod/github.com/dop251/goja_nodejs@v0.0.0-20260212111938-f56ff5bcf14/goutil/argtypes.go:14:10: undefined: goja.IsNumber
../../../../go/pkg/mod/github.com/dop251/goja_nodejs@v0.0.0-20260212111938-f56ff5bcf14/goutil/argtypes.go:81:11: undefined: goja.IsBigInt
../../../../go/pkg/mod/github.com/dop251/goja_nodejs@v0.0.0-20260212111938-f56ff5bcf14/goutil/argtypes.go:94:10: undefined: goja.IsString
```

- The fix was to use a temporary `go.work` with only:

```text
go 1.26.1

use (
  /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl
  /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja
)
```

### What I learned

- `researchctl/go.mod` still points to `go-go-goja v0.10.1`, but the active integration target is the sibling checkout.
- The parent workspace includes a local `goja` checkout that is not compatible with the goja_nodejs version used by the local go-go-goja module, so local validation should avoid that sibling until the workspace is reconciled.
- The local protobuf `replhttp.NewHandler` shares the same function name as the old JSON handler, so tests need to assert response shape (`schemaVersion`) rather than only compile.

### What was tricky to build

- The same import path and handler name exist in both old and new go-go-goja versions. Without a local-workspace-aware validation command, the code can silently compile against the old behavior. The test now checks protobuf JSON shape so this mismatch is visible.
- The runtime factory needs to expose `codesign` for workbench sessions without changing the existing project-loader boundary. I kept that separation by implementing server setup in a new package and leaving `pkg/research/projectio/load.go` untouched.

### What warrants a second pair of eyes

- Confirm whether `researchctl/go.mod` should temporarily use a local `replace`, wait for a go-go-goja release containing GOJA-067, or rely on workspace-only validation until the dependency is released.
- Review whether the workbench runtime should allow only `researchctl`/`codesign`, or also a small safe module set for convenience.
- Check `researchctl serve` default bind address and whether `127.0.0.1:8080` is acceptable before adding frontend serving.

### What should be done in the future

- Phase 2 should add workspace path validation before any file read/write endpoint.
- Once GOJA-067 is merged/released, update `researchctl/go.mod` to a version that contains protobuf replapi so `GOWORK=off` validation exercises the same transport shape.

### Code review instructions

- Start with `pkg/workbench/server/server.go` and verify the runtime construction/mounting behavior.
- Then inspect `pkg/workbench/server/server_test.go`, especially the `schemaVersion` assertions and module availability evaluation.
- Finally inspect `cmd/researchctl/cmds/serve.go` and root command registration.

### Technical details

Validation command used:

```bash
tmp=$(mktemp -d)
cat > "$tmp/go.work" <<'WORK'
go 1.26.1

use (
  /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl
  /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja
)
WORK
GOWORK="$tmp/go.work" go test ./pkg/workbench/server ./cmd/researchctl/cmds -count=1
GOWORK="$tmp/go.work" go test ./... -count=1
```

## Step 4: Implement Phase 2 Workspace Files and Project Graph Endpoints

This step added the first non-REPL workbench APIs. The backend can now safely read and write files under the configured workspace, validate project files or inline project source, summarize project graph counts/statuses, render reports, and build deterministic apply plans without writing generated files.

The important behavioral check is that project validation still uses the safe project-loader boundary. A workbench REPL session can require `codesign`, but `/api/workbench/projects/validate` cannot; the test intentionally tries to require `codesign` from an inline project and expects the loader to reject it.

### Prompt Context

**User prompt (verbatim):** (see Step 3)

**Assistant interpretation:** Continue the detailed phased implementation by completing the next backend slice after the serve skeleton.

**Inferred user intent:** The user wants implementation to proceed phase-by-phase with precise task status and enough diary context to resume or review.

**Commit (code):** N/A — pending commit for Phase 2 at time of diary entry.

### What I did

- Added `pkg/workbench/server/paths.go`:
  - rejects empty paths, absolute paths, and parent traversal;
  - resolves workspace symlinks;
  - checks existing ancestors for write paths to avoid symlink escapes.
- Added `pkg/workbench/server/workbench.go` endpoints:
  - `POST /api/workbench/files/read`
  - `POST /api/workbench/files/write`
  - `POST /api/workbench/projects/validate`
  - `POST /api/workbench/projects/status`
  - `POST /api/workbench/projects/render`
  - `POST /api/workbench/projects/apply-plan`
- Added request/response DTOs for file, project, render, apply-plan, and status responses.
- Added inline project-source support by writing temporary project files under the workspace and loading them through `projectio.LoadProject`.
- Extended `pkg/workbench/server/server_test.go` with:
  - file write/read smoke test;
  - `../` path rejection test;
  - project validate/status/render/apply-plan tests;
  - project-loader safety test proving `codesign` is unavailable during project validation.

### Why

- The React frontend needs structured operations for project files and graph views that are not naturally REPL evaluations.
- File endpoints must be guarded before any editor can write to the workspace.
- Project endpoints should reuse existing Go packages rather than shell out to CLI commands.

### What worked

Validation passed with the local go-go-goja temporary workfile:

```bash
GOWORK="$tmp/go.work" go test ./pkg/workbench/server ./cmd/researchctl/cmds -count=1
GOWORK="$tmp/go.work" go test ./... -count=1
```

The endpoint tests cover both the happy path and the key boundary condition: `codesign` is available in explicit REPL sessions but unavailable in project validation.

### What didn't work

- The project validation response encoded empty issues as `null`, not `[]`, in this path. I adjusted the test to accept both shapes, matching existing CLI test behavior.
- The `codesign` blocked-module error from go-go-goja currently reports `GoError: Invalid module ...` rather than including the requested module name. The test therefore asserts rejection and `Invalid module`, not a precise `codesign` string.

### What I learned

- Inline project source is easiest to keep semantically identical to path-based loading by writing a temporary file and calling `projectio.LoadProject`; this preserves the same JavaScript loader/middleware path.
- Apply-plan responses include absolute `rootDir` when the workbench resolves the output root. That is useful for backend correctness but the frontend may want to display a workspace-relative label.

### What was tricky to build

- Safe write path handling must allow missing leaf files while still rejecting symlink escapes. The implementation resolves the nearest existing ancestor for writes and checks it remains under the real workspace root.
- The project endpoint loader must support both saved project files and inline editor contents without accidentally widening module access.

### What warrants a second pair of eyes

- Review `resolveWorkspacePath` carefully for symlink edge cases, especially if nested writable directories are symlinks.
- Decide whether `files/write` should support optimistic concurrency or refuse overwriting existing files unless the caller supplies an expected hash.
- Decide whether inline project temp files should use a dedicated `.researchctl/tmp` directory rather than `os.MkdirTemp` directly under the workspace.

### What should be done in the future

- Phase 3 should add experiment/artifact endpoints using the same path guard.
- Add response schemas/protobuf/OpenAPI once endpoint shapes stabilize.

### Code review instructions

- Start in `pkg/workbench/server/paths.go` for path safety.
- Review `pkg/workbench/server/workbench.go` endpoint handlers and ensure each project operation delegates to the existing Go packages.
- Review `pkg/workbench/server/server_test.go` for the safety and project endpoint coverage.

### Technical details

Current Phase 2 endpoint examples:

```bash
curl -X POST /api/workbench/files/read -d '{"path":"project.js"}'
curl -X POST /api/workbench/projects/validate -d '{"path":"project.js"}'
curl -X POST /api/workbench/projects/render -d '{"path":"project.js","reportId":"RPT-1"}'
curl -X POST /api/workbench/projects/apply-plan -d '{"path":"project.js","out":"generated"}'
```

## Step 5: Implement Phase 3 Experiment and Artifact Endpoints

This step completed the backend endpoints needed to connect project experiments to codesign artifacts. The workbench can now scaffold a starter `CodesignRun` for a selected experiment, preview manifest import patches, and load event streams for visualization.

I intentionally kept actual manifest mutation out of scope. The endpoint returns the same `ProjectPatchPlan` shape as the CLI dry-run import so the future React UI can present a review/approval step before any project graph changes are written.

### Prompt Context

**User prompt (verbatim):** (see Step 3)

**Assistant interpretation:** Continue the next detailed implementation phase after file/project endpoints.

**Inferred user intent:** The user wants the workbench backend to progress methodically toward the legacy IDE workflow: experiment scaffolding, artifact reading, and manifest-to-evidence preview.

**Commit (code):** N/A — pending commit for Phase 3 at time of diary entry.

### What I did

- Added `POST /api/workbench/experiments/scaffold-run`.
- Added `POST /api/workbench/experiments/import-manifest-plan`.
- Added `GET /api/workbench/artifacts/events?path=...`.
- Added helper functions in `pkg/workbench/server/workbench.go`:
  - `findExperiment` using the research graph index;
  - `scaffoldRunSpec` mirroring the CLI starter spec behavior;
  - `safeSegment` for scaffold output paths.
- Extended server tests with:
  - scaffold-run endpoint fixture and filesystem assertion;
  - manifest JSON fixture producing an `add-evidence` patch;
  - events JSONL fixture read through the artifact endpoint.

### Why

- The original combined prototype separated expensive/special experiment runs from cheap project graph commands. These endpoints preserve that workflow in the Go backend.
- Manifest import must remain preview-first because the current CLI import is also dry-run only.
- Event streams are needed by the frontend timeline/table visualizers.

### What worked

Validation passed with the same local go-go-goja temporary workfile:

```bash
GOWORK="$tmp/go.work" go test ./pkg/workbench/server ./cmd/researchctl/cmds -count=1
GOWORK="$tmp/go.work" go test ./... -count=1
```

### What didn't work

- N/A.

### What I learned

- The server-side scaffold behavior can mirror the CLI without shelling out, but longer term the scaffold helper should probably move into a shared package to avoid drift between CLI and workbench.
- The manifest import endpoint is mostly a thin composition of safe path resolution, `artifacts.ReadManifest`, and `experimentrun.PlanManifestImport`.

### What was tricky to build

- The endpoint needs to return paths useful to the UI while writing files under a safe absolute workspace path. It currently returns a workspace-relative-ish path composed from the requested `out` plus deterministic experiment subpath.
- Event stream reading uses a GET query parameter, so path validation has to handle missing/empty query values clearly.

### What warrants a second pair of eyes

- Review the duplicated scaffold helper against `cmd/researchctl/cmds/experiment.go`; if the scaffold spec evolves, both paths need to stay aligned or move to a shared package.
- Review artifact/event path policy before exposing this beyond localhost.

### What should be done in the future

- Add a reviewed mutation endpoint only after the React manifest import preview exists.
- Consider adding pagination/filtering for large event streams before loading full traces into the browser.

### Code review instructions

- Review the new experiment/artifact handlers in `pkg/workbench/server/workbench.go`.
- Review the Phase 3 portion of `pkg/workbench/server/server_test.go` for manifest and event fixtures.
- Validate with the local go-go-goja temporary workfile commands above.

### Technical details

Endpoint sketches:

```bash
curl -X POST /api/workbench/experiments/scaffold-run \
  -d '{"path":"project.js","experimentId":"EXP-1","out":"generated"}'

curl -X POST /api/workbench/experiments/import-manifest-plan \
  -d '{"path":"project.js","manifestPath":"artifacts/manifest.json"}'

curl '/api/workbench/artifacts/events?path=artifacts/events.jsonl'
```

## Step 6: Build Phase 4 React Workbench Foundation with Legacy Styling

This step added the first React/Vite frontend for the workbench and intentionally reused the visual language from the legacy bench IDE prototypes. The new shell keeps the old dark palette, green accent, monospace-heavy tabs/editor/console, status pills, metric cards, graph preview, table styling, and device timeline widget rather than introducing a fresh application style.

The frontend is still a foundation slice: it wires real API clients for protobuf `replapi` sessions and workbench project endpoints, but the richer codesign visualizers and graph editing workflows remain later phases. The important outcome is that the app now has a typed, validated frontend skeleton that visually resembles the prototype the user wanted preserved.

### Prompt Context

**User prompt (verbatim):** "reuse the styling of the existing JSX and its widgets and such as much as possible."

**Assistant interpretation:** When building the React workbench, carry over the legacy bench IDE's visual design and widgets instead of creating an unrelated UI.

**Inferred user intent:** The user wants continuity with the earlier prototype so the new backend-backed workbench feels like a port/evolution of the JSX/HTML IDE rather than a redesign.

**Commit (code):** N/A — pending commit for Phase 4 at time of diary entry.

### What I did

- Added a pnpm workspace and root workbench scripts.
- Added `web/workbench` with Vite, React, TypeScript, and local `replapi-types` dependency.
- Added protobuf-backed frontend API helpers for:
  - listing sessions;
  - creating sessions;
  - evaluating source through `/api/sessions/{id}/evaluate`.
- Added workbench API helpers for health, project validation, and project status.
- Added a React app shell with:
  - topbar, status pill, health/run actions;
  - tabbed editor pane;
  - preset row and session picker;
  - console log area;
  - visualization cards for metrics, graph preview, artifact timeline, and runtime result table fallback.
- Adapted legacy prototype CSS tokens/widgets into `web/workbench/src/styles/workbench.css`.
- Added IBM Plex Sans/Mono font links to match the old HTML prototype.
- Added Makefile frontend targets and validated with `make frontend-check`.
- Captured a visual smoke screenshot: `researchctl-workbench-phase4-updated.png`.

### Why

- The backend now exposes enough workbench and REPL endpoints for a frontend foundation.
- Reusing the old styling reduces design risk and preserves recognizable affordances from the prototype: tabs, console, metrics, timeline, graph lanes/nodes, and status pills.
- Local `replapi-types` keeps frontend transport schema-first instead of treating REPL responses as untyped JSON.

### What worked

Frontend validation passed:

```bash
make frontend-check
```

This runs:

```bash
pnpm workbench:typecheck
pnpm workbench:test
pnpm workbench:build
```

The Vite dev app loaded at `http://127.0.0.1:5173/`. The only initial browser console issue was a missing `/favicon.ico`, fixed with an inline SVG favicon.

### What didn't work

Initial typecheck failed with:

```text
src/App.tsx(7,8): error TS2882: Cannot find module or type declarations for side-effect import of './styles/workbench.css'.
src/api/replapi.ts(40,48): error TS2345: Argument of type 'unknown' is not assignable to parameter of type 'JsonValue'.
src/api/replapi.ts(51,43): error TS2345: Argument of type 'unknown' is not assignable to parameter of type 'JsonValue'.
src/resultGuards.test.ts(1,20): error TS2591: Cannot find name 'node:assert/strict'. Do you need to install type definitions for node? Try `npm i --save-dev @types/node` and then add 'node' to the types field in your tsconfig.
```

Fixes:

- Added `"types": ["node", "vite/client"]` to the workbench `tsconfig.json`.
- Cast decoded response bodies to `JsonValue` before `fromJson(...)`.

### What I learned

- The published/local `replapi-types` package exports compiled `dist/`, and the sibling checkout already has that built, so a local `file:` dependency works for Phase 4.
- Vite/React can preserve the old prototype styling cleanly by treating the HTML prototype CSS as the source design system and moving widgets into small React components.

### What was tricky to build

- The frontend must use typed protobuf JSON decoding while still working with `fetch`, whose `response.json()` returns `unknown`. The solution was to keep the transport helper strict and cast only at the protobuf JSON boundary.
- The first screenshot did not show the timeline in the initial viewport, so the card order was changed to surface the legacy device timeline earlier.
- The old prototype used font links directly in the HTML; the new Vite app needed those links copied into `index.html` to better match the visual weight and spacing.

### What warrants a second pair of eyes

- Review whether the local `file:../../../go-go-goja/web/packages/replapi-types` dependency is acceptable long-term or should become a versioned npm dependency once the PR/package version is published.
- Review the visual fidelity against the old `codesign-bench.html`, especially as Phase 5 replaces placeholder timeline/graph data with real event streams.
- Review whether the session picker should grow into a richer session history panel in Phase 5/6.

### What should be done in the future

- Phase 5 should replace placeholder visual data with real codesign events and metrics.
- Phase 6 should turn project validation/status into a real graph editor and manifest import review UI.
- Phase 7 should add production embedding so `researchctl serve` can serve the built SPA from the Go binary.

### Code review instructions

- Start at `web/workbench/src/App.tsx` for the shell and API wiring.
- Review `web/workbench/src/styles/workbench.css` against the legacy prototype styling.
- Review `web/workbench/src/api/replapi.ts` for schema-first protobuf JSON decoding.
- Validate with `make frontend-check`.

### Technical details

Key files:

- `web/workbench/package.json`: frontend scripts and dependencies.
- `web/workbench/src/api/replapi.ts`: protobuf REPL API client.
- `web/workbench/src/api/workbench.ts`: researchctl workbench endpoint client.
- `web/workbench/src/components/WorkbenchWidgets.tsx`: reusable cards, metric row, timeline, graph preview, status pill, data table.
- `web/workbench/src/styles/workbench.css`: legacy bench-inspired design system.

## Step 7: Design REPL Live Widgets and Codesign Visualizer Integration

This step paused the Phase 5 implementation work to incorporate the additional REPL prototype the user pointed to at `~/Downloads/repl-ide(2).jsx`. The new design document captures how to borrow the prototype's session/sidebar/cell/live-widget model while preserving the existing dark codesign bench shell built in Phase 4.

The most important outcome is a two-stage plan: render codesign `RunResult`, `SweepResult`, `MetricComparison`, and artifact event streams immediately from `ExecutionReport.resultJson`, then add schema-first `replapi` widget/event support later for true server-side live widgets like `interactive({ a: slider(...) }, fn)`.

### Prompt Context

**User prompt (verbatim):** "Look at ~/Downloads/repl-ide(2).jsx as well for inspiration on how to do the REPL part with live widgets if appropriate.

Create a new design document on how to incorporate all these new features."

**Assistant interpretation:** Inspect the downloaded REPL IDE prototype, extract relevant live-widget and notebook UX ideas, and write a new docmgr design doc for incorporating them into RESEARCHCTL-007.

**Inferred user intent:** The user wants implementation to be guided by a fuller design before continuing Phase 5, especially for REPL live widgets and notebook-style interaction.

**Commit (code):** N/A — documentation-only step pending commit at time of diary entry.

### What I did

- Read `~/Downloads/repl-ide(2).jsx`, focusing on:
  - mock backend session/evaluate/history/bindings/docs/export/restore shape;
  - widget helpers (`widget`, `table`, `chart`, `html`, `slider`, `interactive`);
  - `sendWidgetEvent` live-control flow;
  - cell cards and five-tab details;
  - sessions/bindings/reference/sidebar layout.
- Cross-checked current go-go-goja `replapi` support and confirmed current schema covers sessions, cell reports, console, bindings, docs, history, export, and restore, but not first-class widget payloads/events.
- Created `design-doc/02-repl-live-widgets-and-codesign-visualizer-integration-design.md`.
- Related the new design doc to the downloaded JSX prototype, current React shell, frontend REPL client, workbench widgets, go-go-goja proto/handler, and codesign API reference.

### Why

- The downloaded prototype contains a richer REPL UX than the current Phase 4 shell.
- True live widgets require an explicit transport design; adding ad hoc frontend/backend JSON would undermine the schema-first `replapi` direction.
- The design lets Phase 5 continue with immediate codesign visualizers while keeping server-side live widget callbacks as a deliberate GOJA follow-up.

### What worked

- The prototype's five-tab cell model maps cleanly onto current go-go-goja `CellReport` fields.
- The current `ExecutionReport.resultJson` field is enough for first-pass codesign run/sweep visualizers.
- The design doc now distinguishes frontend-only live controls from server-side Goja widget callbacks.

### What didn't work

- Current `replapi` has no widget envelope or widget event route, so arbitrary `interactive(...)` callbacks cannot be faithfully implemented yet without a schema extension.

### What I learned

- `repl-ide(2).jsx` is not only a style reference; it is a strong interaction reference for notebook-like REPL sessions.
- The current protobuf schema already supports more of the prototype than the Phase 4 UI exposes: bindings, docs, history, export, restore, runtime/provenance details.

### What was tricky to build

- The styling direction needs reconciliation. The downloaded REPL prototype uses a cream/retro palette, while the existing workbench intentionally uses the dark codesign bench palette. The design resolves this by preserving the current dark shell and borrowing the prototype's semantics/widgets rather than its full palette.
- Live widgets need a lifetime/persistence model. In-memory handler references are fine in a mock but need explicit expiry/restore semantics in production.

### What warrants a second pair of eyes

- Review the proposed protobuf widget messages before implementing them in go-go-goja.
- Review whether widget helpers should be globals (`table`, `chart`, `interactive`) or namespaced under a `workbench` module.
- Review HTML widget security constraints before enabling any raw HTML rendering.

### What should be done in the future

- Implement Phase 5A codesign visualizers from existing `resultJson` shapes.
- Implement Phase 5B notebook/session panels using current `replapi` routes.
- Open a GOJA follow-up for schema-first live widget support if server-side `interactive(...)` is still desired.

### Code review instructions

- Start with `design-doc/02-repl-live-widgets-and-codesign-visualizer-integration-design.md`.
- Compare the evidence against `~/Downloads/repl-ide(2).jsx` and current `go-go-goja/proto/goja/replapi/v1/replapi.proto`.
- Validate documentation with `docmgr --root ttmp doctor --ticket RESEARCHCTL-007 --stale-after 30`.

### Technical details

The design proposes two implementation tracks:

1. shape-driven frontend visualizers now (`RunResult`, `SweepResult`, `MetricComparison`, event streams);
2. protobuf `WidgetPayload`/`WidgetView`/`WidgetEvent` support later for true server-side live widgets.

## Step 8: Implement Phase 5A Codesign Visualizers and CodeMirror Editing

This step implemented the first shape-driven codesign visualizers and upgraded the workbench editor from a plain textarea to CodeMirror with JavaScript syntax highlighting. The frontend now detects codesign-like `RunResult`, `SweepResult`, and `MetricComparison` data returned from REPL `resultJson` and renders domain-specific cards rather than forcing users to inspect raw JSON.

The CodeMirror upgrade preserves the existing dark bench style while adding line numbers, JavaScript highlighting, bracket matching, active-line highlighting, and better editing behavior for both the project and REPL tabs.

### Prompt Context

**User prompt (verbatim):** "add codemirror syntax highlighting for the editor/repl."

**Assistant interpretation:** Add CodeMirror to the current workbench editor surface so project and REPL JavaScript source is syntax-highlighted instead of edited in a raw textarea.

**Inferred user intent:** The user wants the REPL/editor portion of the workbench to feel like a real IDE while continuing the Phase 5 visualizer implementation.

**Commit (code):** N/A — pending commit for Phase 5A at time of diary entry.

### What I did

- Added TypeScript codesign result guards/transforms in `web/workbench/src/codesign.ts`.
- Added tests in `web/workbench/src/codesign.test.ts` for:
  - `RunResult` extraction;
  - metric-card expansion;
  - timeline derivation from `task_started`/`task_completed`;
  - scheduler decision extraction;
  - event filtering/table rows;
  - sweep rows and comparison bars.
- Added `web/workbench/src/components/CodesignVisualizers.tsx` for:
  - codesign metrics;
  - device timeline;
  - event stream filters/table;
  - scheduler-decision table;
  - sweep cases;
  - metric comparison chart/table.
- Updated the default REPL preset to run a deterministic codesign run and return plain JSON projections plus a small sweep/comparison preview object.
- Added CodeMirror dependencies and `web/workbench/src/components/WorkbenchCodeEditor.tsx`.
- Replaced the textarea editor with the CodeMirror wrapper in `web/workbench/src/App.tsx`.
- Updated CSS so CodeMirror fills the existing editor well and uses the dark bench theme variables.

### Why

- Phase 5A is about making REPL results immediately useful for codesign work: metric cards, timelines, scheduler tables, and comparisons.
- CodeMirror is needed for an IDE-quality REPL/editor experience and follows the user's explicit request.
- Shape-driven visualizers can ship without waiting on a future `replapi` widget schema extension.

### What worked

Frontend validation passed:

```bash
make frontend-check
```

The browser smoke confirmed CodeMirror was mounted:

```js
{
  cmEditors: 1,
  cmLines: 21,
  sample: 'const researchctl = require("researchctl");'
}
```

The Playwright smoke also confirmed the deterministic REPL run displays Phase 5 visualizer cards such as `Codesign metrics`, `Scheduler decisions`, and `Sweep cases`.

### What didn't work

The first deterministic REPL preset returned a final parenthesized object literal:

```js
({ runResult, sweepResult, comparison });
```

Current go-go-goja rewrite transformed that into invalid JavaScript:

```text
SyntaxError: SyntaxError: (anonymous): Line 20:64 Unexpected token ; (and 1 more errors)
```

Changing the preset to assign `bundle` avoided the syntax issue, but then persistent binding capture tried to persist non-JSON-serializable module/builder/result objects and failed with:

```text
promise rejected: GoError: value is not JSON serializable
```

Wrapping the script in an IIFE removed top-level binding capture, but returning full native codesign objects still hit:

```text
promise rejected: GoError: value is not JSON serializable
```

The working preset now returns plain JSON projections for `runResult`, and a small plain sweep/comparison preview. This keeps the UI smoke deterministic while leaving the deeper native sweep serialization issue for a follow-up.

### What I learned

- Current REPL `resultJson` is enough for frontend shape-driven visualization, but only if the returned value is plain JSON data.
- Native codesign result objects may need explicit conversion before returning from REPL cells.
- CodeMirror adds a substantial frontend bundle-size increase; the production build warned that the JS chunk is larger than 500 kB.

### What was tricky to build

- The REPL's binding-capture behavior means example scripts should avoid top-level native module/builder objects if those objects are not serializable. Wrapping examples in an IIFE is safer for demo presets.
- The visualizer needs to handle wrapper result shapes because `ExecutionReport.resultJson` commonly contains `{ result: ... }` rather than the raw last expression directly.
- CodeMirror styling needs explicit height propagation through `.cm-theme`, `.cm-editor`, and `.cm-scroller` to fill the existing flex-based editor well.

### What warrants a second pair of eyes

- Review the default REPL preset projection strategy and decide whether codesign module APIs should expose a formal `toJSON`/plain result helper.
- Review the chunk-size impact of CodeMirror and decide whether to code-split the editor in a later phase.
- Review the known go-go-goja rewrite edge case for final parenthesized object literals.

### What should be done in the future

- Add a GOJA follow-up for safe serialization of native codesign result/sweep values in REPL sessions.
- Add production-grade Playwright automation rather than the manual browser smoke used here.
- Consider CodeMirror autocompletion snippets for `researchctl`, `codesign`, and future workbench widget helpers.

### Code review instructions

- Start with `web/workbench/src/codesign.ts` and `web/workbench/src/components/CodesignVisualizers.tsx` for the visualizer logic.
- Review `web/workbench/src/components/WorkbenchCodeEditor.tsx` and the CodeMirror CSS overrides in `web/workbench/src/styles/workbench.css`.
- Validate with `make frontend-check`.
- For manual smoke, run `researchctl serve` with a temporary `go.work` pointing to the local sibling go-go-goja, start Vite, open `/`, switch to REPL, and run the default preset.

### Technical details

New frontend dependencies:

- `@uiw/react-codemirror`
- `@codemirror/lang-javascript`
- `@codemirror/theme-one-dark`
- `@codemirror/view`

## Step 9: Add Runtime JSON Inspector with Raw/Tree Toggle and Copy

This step replaced the runtime result table with a devtools-style JSON inspector. REPL results, including the `runResult` bundle from the deterministic codesign preset, can now be viewed either as pretty raw JSON or as an expandable parsed tree.

The inspector also includes a clipboard copy button so users can quickly copy the exact JSON payload for debugging, sharing, or pasting into docs/tests.

### Prompt Context

**User prompt (verbatim):** "render runResult JSON as toggle between raw json / parsed json in tree structure (like in devtools), and add "copy to clipboard" icon to it."

**Assistant interpretation:** Add a JSON viewer for REPL runtime results with raw and parsed-tree modes, and include a copy control.

**Inferred user intent:** The user wants better inspection/debugging of codesign `runResult` JSON than a flat table or visualizer-only rendering.

**Commit (code):** N/A — pending commit for JSON inspector at time of diary entry.

### What I did

- Added `web/workbench/src/components/JsonInspector.tsx`.
- Added raw JSON and parsed-tree toggle modes.
- Added a copy-to-clipboard icon button with clipboard API and textarea fallback.
- Rendered the inspector in the Runtime result card, unwrapping protobuf REPL `{ result: ... }` payloads so `runResult` appears in the tree.
- Added CSS for devtools-like tree nodes, disclosure triangles, primitive colors, and the copy toolbar.

### Why

- Codesign visualizers summarize the run, but users still need to inspect/copy exact JSON.
- A tree view is easier to navigate than a flat `key/value` table for nested `runResult.events`, metrics, sweep cases, and comparisons.

### What worked

Validation passed:

```bash
make frontend-check
```

Browser smoke confirmed:

```js
{
  parsed: true,
  raw: true,
  copy: true,
  treeText: 'Object(3)runResult: Object(3)runId: "workbench-demo"events: Array(102)...'
}
```

The Raw JSON toggle and copy button were clicked successfully in Playwright.

### What didn't work

- N/A.

### What I learned

- The existing REPL protobuf JSON wrapper is easiest to inspect after unwrapping the top-level `result` field.
- A dedicated inspector is preferable to overloading the generic table component for nested runtime data.

### What was tricky to build

- The tree needs to handle arrays, objects, primitives, `null`, and `undefined` while keeping nested values readable in the existing dark theme.
- Clipboard writes need a fallback path for browsers or contexts where `navigator.clipboard.writeText` is unavailable.

### What warrants a second pair of eyes

- Review whether the Runtime result card should default to the whole returned bundle or specifically focus the `runResult` sub-object when present.
- Review whether large event arrays need lazy rendering/virtualization in the JSON tree.

### What should be done in the future

- Add search/filter inside the JSON tree for large runs.
- Consider a one-click "copy runResult only" action if users frequently return `{ runResult, sweepResult, comparison }` bundles.

### Code review instructions

- Review `web/workbench/src/components/JsonInspector.tsx` and the JSON inspector styles in `web/workbench/src/styles/workbench.css`.
- Validate with `make frontend-check`.
- Smoke by running the default REPL preset, checking Parsed tree/Raw JSON toggles, and clicking the copy button.

### Technical details

The inspector uses native `<details>/<summary>` for expandable nodes, which keeps the implementation lightweight and accessible without adding another dependency.

## Step 10: Add REPL Notebook Panel for History, Bindings, Docs, Export, and Restore

This step added the first notebook-style REPL side panel using the current schema-first `replapi` routes. The workbench can now refresh session history, bindings, docs, session snapshots, exports, and restore actions without inventing a researchctl-specific REPL transport.

The implementation also hardened the JSON inspector for exported sessions: export payloads default to raw JSON view, BigInt values stringify safely, and large arrays/objects are capped in the parsed tree so the browser does not try to render an unbounded devtools tree.

### Prompt Context

**User prompt (verbatim):** "go ahead"

**Assistant interpretation:** Continue with the next RESEARCHCTL-007 phase, specifically the planned Phase 5B notebook-style REPL panels.

**Inferred user intent:** The user wants the workbench REPL to move beyond single-result display toward a richer IDE/notebook loop with session metadata and inspection panels.

**Commit (code):** N/A — pending commit for Phase 5B at time of diary entry.

### What I did

- Extended `web/workbench/src/api/replapi.ts` with schema-decoded clients for:
  - `GET /api/sessions/{id}`;
  - `POST /api/sessions/{id}/restore`;
  - `GET /api/sessions/{id}/history`;
  - `GET /api/sessions/{id}/bindings`;
  - `GET /api/sessions/{id}/docs`;
  - `GET /api/sessions/{id}/export`.
- Added `web/workbench/src/components/ReplNotebookPanel.tsx` with:
  - refresh/export/restore toolbar;
  - history rows that can load source back into the REPL editor;
  - bindings list;
  - docs list;
  - export rendering through `JsonInspector`.
- Wired the panel into `web/workbench/src/App.tsx` and added session-summary update plumbing.
- Hardened `JsonInspector` for export payloads:
  - optional `defaultMode` prop;
  - BigInt-safe raw JSON stringification;
  - capped parsed-tree rendering for large arrays/objects.
- Added REPL notebook CSS in `web/workbench/src/styles/workbench.css`.

### Why

- The downloaded REPL prototype emphasized sessions, bindings, docs, history, and export/restore as core notebook affordances.
- Current go-go-goja `replapi` already supports these routes, so the workbench should use them before adding any new live-widget transport.
- Export payloads can contain large nested values and BigInt IDs, so the generic JSON inspector needed to be made safer.

### What worked

Frontend validation passed:

```bash
make frontend-check
```

Browser smoke confirmed the panel rendered after a deterministic REPL run with:

```js
{
  notebook: true,
  history: true,
  bindings: true,
  docs: true,
  exportButton: true,
  historyRows: 1,
  bindingRows: 0
}
```

`bindingRows` was expected to be zero for the current default preset because the preset uses an IIFE to avoid persisting non-serializable top-level native objects.

### What didn't work

- Clicking export in the first smoke attempt made the browser page unresponsive. The likely cause was rendering a large export payload through the parsed-tree view by default.
- The fix was to make session exports default to raw JSON mode and cap parsed-tree rendering for large arrays/objects.
- The Playwright browser close command then timed out, so dev server processes were stopped from the shell instead.

### What I learned

- The existing `replapi` route set is sufficient for a useful notebook side panel.
- Session exports include values that require BigInt-safe JSON stringification in the frontend.
- Tree inspectors should not eagerly render unbounded nested exports.

### What was tricky to build

- The default codesign preset intentionally avoids top-level bindings, so the bindings panel may be empty even though history/export work correctly. That is a consequence of the earlier serialization workaround for native Goja values.
- Export UI needs different defaults than runtime-result UI: runtime results benefit from tree-first inspection, while full session exports should start raw-first to avoid heavy rendering.

### What warrants a second pair of eyes

- Review restore semantics: current UI calls `POST /api/sessions/{id}/restore`, which restores the current session according to the backend API rather than importing pasted export JSON.
- Review whether session exports should get a dedicated download button in addition to copyable raw JSON.
- Review if tree caps should be configurable or lazy-rendered instead of fixed at 100 array entries / 160 object properties.

### What should be done in the future

- Add a proper cell scrollback UI that renders every `CellReport`, not just history rows.
- Add docs/reference snippets for built-in `researchctl`, `codesign`, and future widget helpers.
- Add a dedicated pasted-export restore flow if backend semantics support it.

### Code review instructions

- Review `web/workbench/src/api/replapi.ts` for route/schema mapping.
- Review `web/workbench/src/components/ReplNotebookPanel.tsx` for notebook panel behavior.
- Review `web/workbench/src/components/JsonInspector.tsx` for BigInt and large-tree safeguards.
- Validate with `make frontend-check`.

### Technical details

The implementation intentionally uses current generated `replapi-types` schemas and avoids adding a widget-specific route or researchctl-specific REPL transport.

## Step 11: Fix Opening-Page Inline Project Validation

This step fixed the opening-page `Validate Graph` failure. The frontend sends inline project source with `sourceKind: "inline"`, but the backend previously treated every `sourceKind` as a literal temporary file extension. That produced a temporary `project.inline`, and `projectio.LoadProject` correctly rejected it as an unsupported project file extension.

The backend now normalizes `inline`, `js`, and `javascript` source kinds to `.js`, while still preserving explicit JSON/YAML source kinds and legacy extension behavior.

### Prompt Context

**User prompt (verbatim):** "HTTP 400: {"error":"unsupported project file extension \".inline\""}
 

When clicking "Validate Graph" on the opening page"

**Assistant interpretation:** The opening workbench graph validation button fails because the backend mishandles the inline source kind sent by the frontend.

**Inferred user intent:** The user expects the default project editor content to validate successfully from the opening page.

**Commit (code):** N/A — pending commit for bugfix at time of diary entry.

### What I did

- Added `inlineProjectExtension` in `pkg/workbench/server/workbench.go`.
- Mapped `""`, `"inline"`, `"js"`, and `"javascript"` to `.js`.
- Mapped `json`, `yaml`, and `yml` to their expected extensions.
- Added a regression assertion to `TestProjectEndpointsAndLoaderSafety` for `sourceKind: "inline"`.

### Why

- `sourceKind` describes the request transport/source mode, not always a file extension.
- The frontend's default inline JavaScript should be loaded through the safe JavaScript project loader.

### What worked

Validation passed:

```bash
GOWORK="$TMP/go.work" go test ./pkg/workbench/server -count=1
GOWORK="$TMP/go.work" go test ./pkg/workbench/server ./cmd/researchctl/cmds -count=1
make frontend-check
```

### What didn't work

- N/A after the normalization fix.

### What I learned

- The inline project endpoint had been tested with `sourceKind: "js"`, but the frontend uses `sourceKind: "inline"`, so the exact frontend request shape needed a regression test.

### What was tricky to build

- The backend needs to support both semantic source kinds (`inline`) and extension-like source kinds (`js`, `json`, `yaml`). The helper keeps that policy explicit and centralized.

### What warrants a second pair of eyes

- Review whether the frontend should send `sourceKind: "js"` instead, or whether `inline` should remain the semantic default now that the backend supports it.

### What should be done in the future

- Add an end-to-end browser smoke that clicks opening-page `Validate Graph` so this exact mismatch is caught outside unit tests.

### Code review instructions

- Review `inlineProjectExtension` in `pkg/workbench/server/workbench.go`.
- Review the inline regression in `pkg/workbench/server/server_test.go`.
- Validate with the commands listed above.

### Technical details

The failing request created a temporary path equivalent to:

```text
.researchctl-inline-*/project.inline
```

The fixed path is:

```text
.researchctl-inline-*/project.js
```

## Step 12: Retest and Complete Opening-Page Validate Graph Flow

This step restarted the workbench and tested the opening-page `Validate Graph` button in a browser. The previous backend `.inline` extension bug was fixed, but the first browser retest exposed a second mismatch: the default editor source was an object-literal sketch rather than the actual `researchctl` builder export format, and the frontend expected a `valid` boolean even though the backend returns `{issues:[...]}`.

The workbench now starts with a valid builder-style project, derives validation success from backend issues, and shows `project valid` with goal/experiment/report counts after clicking `Validate Graph`.

### Prompt Context

**User prompt (verbatim):** "restart and test, commit everything that seems legit and useful to commit"

**Assistant interpretation:** Restart the local workbench services, verify the Validate Graph bug in-browser, then commit related fixes and any legitimate untracked work while excluding generated/noisy artifacts.

**Inferred user intent:** The user wants a working validated UI state and a clean, useful git history rather than leaving fixes or source assets uncommitted.

**Commit (code):** N/A — pending commit for frontend validation fix at time of diary entry.

### What I did

- Restarted `researchctl serve` and Vite on `127.0.0.1:8080` and `127.0.0.1:5173` with a temporary local `go.work` including sibling `go-go-goja`.
- Browser-tested the opening page with Playwright.
- Confirmed the original `.inline` HTTP 400 was gone.
- Found the remaining validation response contained schema issues from the default source:
  - `kind must be "ResearchProject"`;
  - `project name is required`;
  - `schemaVersion must be 1`.
- Replaced the default project editor source with the working builder DSL:
  - `const { project } = require("researchctl")`;
  - `module.exports = project("...").goal(...).experiment(...).report(...)`.
- Updated frontend validation handling to derive success from the backend `issues` array instead of a non-existent `valid` boolean.
- Added `s/` to `.gitignore` because it contains generated run-output scratch artifacts.

### Why

- The UI must use the same project shape as `projectio.LoadProject` expects.
- The frontend API model should match the Go validation response contract.
- Generated run outputs should not remain as persistent untracked noise.

### What worked

Frontend validation passed:

```bash
make frontend-check
```

Browser smoke after restart showed:

```js
{
  statusBadge: "OK",
  containsProjectValid: true,
  containsInlineError: false,
  counts: { goals: true, experiments: true, reports: true }
}
```

### What didn't work

- The first browser retest after the backend fix returned HTTP 200 but still showed `ERROR` because validation issues were present and the frontend interpreted the response using the wrong shape.

### What I learned

- There were two independent bugs in the opening-page validation path: backend inline-extension normalization and frontend validation contract/default-source mismatch.
- The backend tests covered the builder DSL, so aligning the default source with that DSL is safer than preserving the object-literal sketch.

### What was tricky to build

- The HTTP-level fix was not sufficient because a successful 200 response can still represent an invalid project. The UI needed to treat the backend validation result as structured issues and distinguish transport failures from validation failures.

### What warrants a second pair of eyes

- Review whether the default project should include richer linked questions/hypotheses/work packages, or stay minimal for fast validation.
- Review whether `validationIsOK` should live next to all workbench API helpers or in a separate result-guard module.

### What should be done in the future

- Add a formal browser/E2E smoke that clicks `Validate Graph` and asserts `project valid` plus nonzero counts.

### Code review instructions

- Review `web/workbench/src/App.tsx` for the default project source and validation log behavior.
- Review `web/workbench/src/api/workbench.ts` for the validation response model.
- Review `.gitignore` to confirm generated `s/` artifacts should stay ignored.
- Validate with `make frontend-check` and a browser click on `Validate Graph`.

### Technical details

The successful smoke used:

```bash
GOWORK="$SMOKE_ROOT/go.work" go run ./cmd/researchctl serve --addr 127.0.0.1:8080 --workspace "$WORKDIR"
pnpm --dir web/workbench dev
```

## Step 13: Add Discoverable Startup Presets Across Workbench Tabs

This step made the preset dropdown real and discoverable. Previously the UI showed a single hard-coded “CPU/GPU inference benchmark” option whose `onChange` did nothing, so users could not discover or load alternate examples from the interface.

The workbench now has a tab-aware preset catalog: project graph presets, REPL visualizer presets, a manifest JSON preview, and an event-stream JSONL preview. Switching tabs changes the available preset list, selecting a preset loads its source into the editor, and the UI explains what the selected preset demonstrates.

### Prompt Context

**User prompt (verbatim):** "Add all kinds of presets to the web UI when you start it (or present the already existing ones? I don't know how to make things appear in the UI)"

**Assistant interpretation:** Make the preset selector visible and useful at startup by exposing multiple concrete presets in the UI and wiring selection to editor content.

**Inferred user intent:** The user wants a discoverable workbench where they can choose examples without editing source manually or knowing hidden presets.

**Commit (code):** N/A — pending commit for preset UI at time of diary entry.

### What I did

- Added `web/workbench/src/presets.ts` with a typed `WorkbenchPreset` catalog.
- Added project presets:
  - CPU/GPU inference benchmark;
  - disaggregated prefill/decode graph;
  - KV-cache tuning graph.
- Added REPL presets:
  - codesign visualizer demo;
  - roofline arithmetic-intensity sweep;
  - prefill/decode comparison.
- Added preview presets:
  - codesign run manifest JSON;
  - events JSONL stream.
- Updated `App.tsx` so the preset dropdown is tab-aware, selecting an option loads source, and manifest/streams tabs show a disabled “Preview Only” action instead of pretending to validate/run.
- Added a preset description row and CSS.
- Added `web/workbench/src/presets.test.ts` and wired it into `pnpm test`.

### Why

- The old dropdown looked like a preset UI but did not actually present choices or mutate editor content.
- Users need examples for both project-graph authoring and REPL visualizer output shapes.
- Manifest and stream tabs are not fully interactive yet, but preview presets make their intended data shapes visible.

### What worked

Validation passed:

```bash
make frontend-check
```

Browser smoke confirmed each tab exposes presets:

```js
project: 3 presets
repl: 3 presets
manifest: 1 preset
streams: 1 preset
```

Browser smoke also validated all project presets:

```text
project-cpu-gpu: OK · project valid
project-disaggregation: OK · project valid
project-kv-cache: OK · project valid
```

All REPL presets evaluated successfully through the workbench session:

```text
repl-codesign-default: eval ok
repl-roofline: eval ok
repl-disaggregation: eval ok
```

### What didn't work

- The first disaggregated project preset used unsupported builder calls (`question().relatesTo(...)` and `hypothesis().answers(...)`). The browser validation caught this as a Goja `TypeError`.
- I fixed the preset to use the documented/tested builder methods: `question().hypothesize(...)` and `hypothesis().testedBy(...)`.

### What I learned

- The preset catalog should be tested as its own unit because presets are executable user-facing examples, not just labels.
- A working UI preset needs three things: source, visible label/description, and an `onChange` path that actually updates the editor.

### What was tricky to build

- The manifest and stream tabs are not full workflows yet. The safest behavior is to show preview source and disable the run button with a clear “Preview Only” label, rather than accidentally validating stale project source from a non-project tab.

### What warrants a second pair of eyes

- Review whether the current preset scripts are the right default set, or whether chapter-specific JS experiments should be surfaced directly in the dropdown later.
- Review the prefill/decode REPL preset’s simplified comparison logic before treating it as more than a visualization demo.

### What should be done in the future

- Add a formal Playwright test that asserts preset option counts, project validation, and REPL preset evaluation.
- Add file-backed presets loaded from `experiments-js` or backend endpoints once the workbench has a project/file picker.

### Code review instructions

- Start with `web/workbench/src/presets.ts` for the catalog.
- Review `web/workbench/src/App.tsx` for tab-aware selection and source loading.
- Review `web/workbench/src/presets.test.ts` for catalog invariants.
- Validate with `make frontend-check` and browser smoke on the preset dropdown.

### Technical details

The preset selector keeps one selected preset per tab so switching between Project, REPL, Manifest, and Streams preserves the user’s last choice for each tab.

## Step 14: Add devctl Support for Running and Restarting the Workbench System

This step added a repo-local `devctl` plugin so the backend and frontend can be started, stopped, restarted, logged, and inspected through one workflow. The plugin returns a launch plan with two supervised services: `backend` for `researchctl serve` and `frontend` for the Vite workbench.

The implementation also avoids the stale parent `go.work` problem by creating an isolated `var/devctl/gowork/go.work` when sibling `../go-go-goja` exists. That lets devctl use local `replapi` changes while keeping the repo root free from manual temporary workspace setup.

### Prompt Context

**User prompt (verbatim):** "add devctl support to run / start / restart the system"

**Assistant interpretation:** Add devctl configuration and plugin support so the workbench system can be launched and lifecycle-managed through devctl commands.

**Inferred user intent:** The user wants a repeatable one-command developer workflow instead of manually starting `researchctl serve` and Vite, plus service-specific restart/start controls.

**Commit (code):** N/A — pending commit for devctl support at time of diary entry.

### What I did

- Read installed devctl help topics for the current plugin protocol and command behavior.
- Added `.devctl.yaml` with the `researchctl-workbench` plugin registration.
- Added `devctl/researchctl_workbench_plugin.py` implementing:
  - `config.mutate` for service URLs, ports, workspace, and go.work path metadata;
  - `validate.run` for required files/tools, frontend dependencies, local `go-go-goja` detection, and port warnings;
  - `launch.plan` for supervised `backend` and `frontend` services.
- Added `.gitignore` rules for generated `.devctl/` state/logs and `var/devctl/` workspace/go.work files.
- Added README documentation for:
  - `devctl plugins list`;
  - `devctl validate`;
  - `devctl plan`;
  - `devctl up --force`;
  - `devctl status`;
  - `devctl logs`;
  - `devctl restart backend`;
  - `devctl stop-service frontend`;
  - `devctl start frontend`;
  - `devctl down`.

### Why

- Manual start commands were easy to get wrong because the backend often needs an isolated local workspace to avoid the stale parent `go.work`.
- devctl gives a consistent process supervisor, log paths, service status, and single-service restart/start behavior.

### What worked

Validation and lifecycle tests passed:

```bash
python3 -m py_compile devctl/researchctl_workbench_plugin.py
devctl plugins list
devctl plan
devctl down || true
devctl up --force
curl -fsS http://127.0.0.1:8080/api/workbench/health
curl -fsS http://127.0.0.1:5173/
devctl restart backend
devctl stop-service frontend
devctl start frontend
devctl status --tail-lines 5
```

Final devctl status showed both services alive:

```text
backend: alive
frontend: alive
```

### What didn't work

- The first `devctl up --force` attempt failed because `go work init` detected the stale parent workspace:

```text
go: /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go.work already exists
```

- I fixed the shell plan by running the workspace initialization as `GOWORK=off go work init ...` inside `var/devctl/gowork`.
- The installed devctl version uses `devctl logs --tail`, not `--tail-lines`; `--tail-lines` applies to `devctl status`.

### What I learned

- `devctl restart <service>` re-runs planning and restarts only the named supervised service.
- `devctl start <service>` works after `devctl stop-service <service>` as long as the service exists in state.
- Go workspace initialization can still see enclosing workspaces unless `GOWORK=off` is set for the `go work init` command itself.

### What was tricky to build

- The plugin stdout must remain protocol-only, while service commands are free to log normally because devctl captures those as service logs. Keeping that boundary clean was important for `devctl plugins list` to work reliably.
- The backend command needs both local sibling module support and a fallback to `GOWORK=off` when the sibling repo is absent.

### What warrants a second pair of eyes

- Review whether port conflicts should be validation errors instead of warnings. They are currently warnings because a running devctl-managed service also makes the port appear occupied.
- Review whether default ports should become `.devctl.override.yaml` examples for developers who already use 8080/5173.

### What should be done in the future

- Add a small CI-safe plugin smoke that runs `devctl plugins list` and `devctl plan` if devctl is installed.
- Consider adding a profile for backend-only or frontend-only development.

### Code review instructions

- Review `.devctl.yaml` first for plugin registration.
- Review `devctl/researchctl_workbench_plugin.py` for protocol responses and service commands.
- Review `.gitignore` for generated devctl state exclusions.
- Review the README devctl section for operator commands.
- Validate with the lifecycle commands listed above.

### Technical details

The service names are stable and intended for lifecycle commands:

```bash
devctl restart backend
devctl stop-service frontend
devctl start frontend
```
