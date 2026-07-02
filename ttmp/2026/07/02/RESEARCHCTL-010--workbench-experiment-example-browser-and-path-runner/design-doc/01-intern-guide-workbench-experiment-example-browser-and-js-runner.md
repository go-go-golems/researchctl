---
Title: Intern guide - Workbench experiment example browser and JS runner
Ticket: RESEARCHCTL-010
Status: active
Topics:
    - researchctl
    - cpu-gpu-codesign
    - architecture
    - implementation-guide
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: experiments-js/ch10-pipelining/pipelined-overlap.js
      Note: Representative path-backed experiment with relative helper import and codesign.context usage
    - Path: pkg/codesign/experimentjs/runner.go
      Note: Path-backed JavaScript experiment runner to reuse from workbench
    - Path: pkg/workbench/server/paths.go
      Note: Workspace-relative path safety helper required by directory browsing
    - Path: pkg/workbench/server/workbench.go
      Note: Workbench backend route table and proposed examples/run-js endpoint home
    - Path: web/workbench/src/App.tsx
      Note: Frontend state and preset UI to extend with example browser controls
    - Path: web/workbench/src/api/workbench.ts
      Note: Frontend API client to extend for examples and run-js
ExternalSources: []
Summary: ""
LastUpdated: 0001-01-01T00:00:00Z
WhatFor: ""
WhenToUse: ""
---


# Intern guide: Workbench experiment example browser and JS runner

## Executive summary

The researchctl workbench currently has a useful but limited preset model. The frontend ships a small set of hard-coded example snippets in `web/workbench/src/presets.ts`, and the editor can validate project JavaScript or evaluate REPL JavaScript. The repository now also has a much larger `experiments-js/` tree containing 36 validated codesign experiment programs. Those programs are real files, use relative `require("../lib/...")` helper imports, use `codesign.context()` for output settings, and should be run through the same path-based runner as `researchctl experiment run <experiment.js>`.

This ticket designs a workbench feature that lets a user point the UI at a workspace directory such as `experiments-js`, browse discovered experiment files, load a selected program into the editor for reading/editing, and run the selected file through the real Go experiment runner. The central design point is that browsing and inspection can use the existing safe file APIs, but execution should be path-based, not inline REPL evaluation. Path-based execution preserves the file's directory context, relative imports, artifact output, and program provenance.

The implementation should add two backend APIs and a small frontend integration:

1. `GET /api/workbench/examples?root=experiments-js` returns a safe, workspace-relative catalog of `.js` experiment examples.
2. `POST /api/workbench/experiments/run-js` runs a selected workspace-relative `.js` file via `pkg/codesign/experimentjs.RunFile`.
3. The web UI extends the current preset selector with an examples directory picker and selected-file runner.

The intended user experience is:

```text
Open researchctl workbench
  -> choose Examples root: experiments-js
  -> select ch10-pipelining / pipelined-overlap.js
  -> inspect source in editor
  -> click Run selected file
  -> results and artifacts appear in the workbench
```

## Problem statement and scope

### User need

The user wants to load specific examples from `experiments-js` into the web UI. Today the UI only exposes a few static presets. It would be better to point the workbench at a directory and browse the experiment programs already present in the repository.

The desired feature is not only a better preset list. The examples are executable programs with relative imports and artifact contracts. The workbench therefore needs both:

- a way to discover and load example source files; and
- a way to run path-backed experiment files through the same runner as the CLI.

### In scope

This design covers:

- backend discovery of example files under a workspace-relative root;
- safe file loading for selected examples;
- path-based JS experiment execution from the workbench;
- frontend UI additions for browsing and running examples;
- response shape and TypeScript API client changes;
- tests for path safety, discovery, execution, and frontend catalog handling.

### Out of scope

This design does not require:

- a full file explorer for arbitrary repository files;
- writing edited files back to `experiments-js`;
- streaming live run progress over WebSockets;
- multi-user authentication or authorization;
- changing the primary CLI contract `researchctl experiment run <experiment.js>`;
- moving static presets out of `web/workbench/src/presets.ts`.

Those can be added later. The first implementation should stay focused on example discovery plus path-based execution.

## System map

### High-level runtime diagram

```text
Browser workbench UI
  |
  |  GET /api/workbench/examples?root=experiments-js
  v
researchctl workbench server
  |
  |  safe directory walk under workspace
  v
examples-js/ch*/*.js catalog

Browser workbench UI
  |
  |  POST /api/workbench/files/read { path }
  v
researchctl workbench server
  |
  |  safe file read under workspace
  v
editor source view

Browser workbench UI
  |
  |  POST /api/workbench/experiments/run-js { path, out, events, projectId }
  v
researchctl workbench server
  |
  |  experimentjs.RunFile(...)
  v
Goja JS runtime with require("codesign")
  |
  |  relative require("../lib/devices") works from entry file directory
  v
codesign simulator + YAML artifacts + program_manifest.yaml
```

### Key distinction: inline REPL versus path-backed experiment execution

The workbench has a REPL tab. The REPL is useful for small exploratory JavaScript snippets. It is not the correct execution mechanism for the full `experiments-js/ch*/` files.

The difference is file context:

- A REPL cell is just a string of source code. It does not naturally have the same path context as `experiments-js/ch10-pipelining/pipelined-overlap.js`.
- A real experiment file is loaded by path. The runner knows the entry path and can resolve relative `require(...)` statements from that file's directory.

This matters because representative experiments import shared helpers:

```javascript
const { pipelinedDevice } = require("../lib/devices");
```

A browser that merely pastes this file into the REPL editor may break relative imports. A browser that asks the server to run the file by path preserves the semantics.

## Current-state architecture with evidence

This section maps the current code so a new intern knows where to work.

### Backend workbench server

The local workbench server is implemented in `pkg/workbench/server`. The main server construction lives in `pkg/workbench/server/server.go`.

Evidence:

- `server.New` normalizes the workspace and artifacts directory, opens the REPL session database, builds a Goja runtime factory, mounts the REPL handler, and mounts workbench-specific endpoints (`pkg/workbench/server/server.go:44-88`).
- The Goja runtime used by the workbench REPL exposes only `researchctl` and `codesign` modules through `engine.MiddlewareOnly("researchctl", "codesign")` (`pkg/workbench/server/server.go:70-74`).
- `mountREPL` attaches the upstream REPL handler at `/api/sessions` and `/api/sessions/` (`pkg/workbench/server/server.go:128-131`).
- The researchctl wrapper adds `schemaVersion: 1` to REPL JSON object responses so the workbench API remains versioned (`pkg/workbench/server/server.go:162-219`).

The workbench-specific endpoint table is in `pkg/workbench/server/workbench.go`:

```go
func mountWorkbench(mux *http.ServeMux, config Config) {
    mux.HandleFunc("GET /api/workbench/health", ...)
    mux.HandleFunc("POST /api/workbench/files/read", handleFileRead(config))
    mux.HandleFunc("POST /api/workbench/files/write", handleFileWrite(config))
    mux.HandleFunc("POST /api/workbench/projects/validate", handleProjectValidate(config))
    mux.HandleFunc("POST /api/workbench/projects/status", handleProjectStatus(config))
    mux.HandleFunc("POST /api/workbench/projects/render", handleProjectRender(config))
    mux.HandleFunc("POST /api/workbench/projects/apply-plan", handleProjectApplyPlan(config))
    mux.HandleFunc("POST /api/workbench/experiments/scaffold-run", handleExperimentScaffoldRun(config))
    mux.HandleFunc("POST /api/workbench/experiments/import-manifest-plan", handleExperimentImportManifestPlan(config))
    mux.HandleFunc("GET /api/workbench/artifacts/events", handleArtifactEvents(config))
}
```

Evidence: `pkg/workbench/server/workbench.go:98-110`.

This is the right file to add the new routes:

```go
mux.HandleFunc("GET /api/workbench/examples", handleExamplesList(config))
mux.HandleFunc("POST /api/workbench/experiments/run-js", handleExperimentRunJS(config))
```

### Workspace path safety

All filesystem-facing workbench endpoints should use `resolveWorkspacePath` from `pkg/workbench/server/paths.go`.

Evidence:

- Empty paths are rejected (`pkg/workbench/server/paths.go:10-13`).
- Absolute paths are rejected (`pkg/workbench/server/paths.go:14-16`).
- `..` parent traversal is rejected (`pkg/workbench/server/paths.go:18-23`).
- The workspace root is resolved through `filepath.Abs` and `filepath.EvalSymlinks` (`pkg/workbench/server/paths.go:25-32`).
- The candidate path and nearest existing ancestor are checked to stay within the workspace (`pkg/workbench/server/paths.go:34-53`).

This function is important because the new examples endpoint will walk a directory controlled by a request parameter. The handler must not allow browsing outside the workbench workspace.

Use the existing helper exactly like current file read/write handlers do:

- `handleFileRead` resolves a requested path with `allowMissingLeaf=false` before reading (`pkg/workbench/server/workbench.go:117-130`).
- `handleFileWrite` resolves a requested path with `allowMissingLeaf=true` before writing (`pkg/workbench/server/workbench.go:134-155`).

### Existing file read API

The frontend can already read a specific workspace-relative file via:

```http
POST /api/workbench/files/read
Content-Type: application/json

{ "path": "experiments-js/ch10-pipelining/pipelined-overlap.js" }
```

The response shape is:

```json
{
  "path": "experiments-js/ch10-pipelining/pipelined-overlap.js",
  "content": "...file contents..."
}
```

Evidence:

- `pathRequest` defines `{ path string }` (`pkg/workbench/server/workbench.go:20-22`).
- `fileReadResponse` defines `{ path, content }` (`pkg/workbench/server/workbench.go:24-27`).
- `handleFileRead` reads the file and returns `fileReadResponse` (`pkg/workbench/server/workbench.go:117-130`).

The new feature should reuse this endpoint when loading source into the editor. There is no need to create a second file-content endpoint.

### Existing experiment-oriented workbench APIs

The workbench currently has older experiment endpoints:

- `POST /api/workbench/experiments/scaffold-run`
- `POST /api/workbench/experiments/import-manifest-plan`

Evidence: route registration at `pkg/workbench/server/workbench.go:107-109`.

Those endpoints were built around earlier YAML manifest/scaffold workflows. They are not enough for the new JS-only model because the intended execution path is now a JavaScript program file. The new endpoint should not resurrect authored YAML runs or sweeps. It should delegate to the JS file runner.

### CLI experiment runner path

The command-line implementation already knows how to run a JavaScript experiment file:

```bash
researchctl experiment run experiments-js/ch10-pipelining/pipelined-overlap.js \
  --out /tmp/out \
  --events \
  --project-id WORKBENCH
```

Evidence:

- `cmd/researchctl/cmds/experiment.go` defines `researchctl experiment run` (`cmd/researchctl/cmds/experiment.go:21-77`).
- The run command passes `Path`, `Out`, `Events`, and `ProjectID` into `experimentjs.RunFile` (`cmd/researchctl/cmds/experiment.go:191-201`).
- The command rejects YAML authoring inputs by delegating extension validation to the runner.

The workbench should reuse the same `pkg/codesign/experimentjs.RunFile` package rather than shelling out to `researchctl`.

### In-process experiment JavaScript runner

The in-process runner lives in `pkg/codesign/experimentjs/runner.go`.

Evidence:

- `Options` defines the file path, output root, event flag, and project id (`pkg/codesign/experimentjs/runner.go:18-24`).
- `RunFile` validates that the entry path is non-empty and has `.js` extension (`pkg/codesign/experimentjs/runner.go:41-48`).
- `RunFile` resolves the absolute entry path and creates a runtime with the `codesign` module (`pkg/codesign/experimentjs/runner.go:50-70`).
- The runner injects `__codesignContext` with `out`, `events`, and `projectId` before requiring the entry file (`pkg/codesign/experimentjs/runner.go:76-84`).
- The runner calls `rt.Require.Require(entry)` so the file is loaded as a module by path (`pkg/codesign/experimentjs/runner.go:86-88`).
- After execution, it writes `program/program_manifest.yaml` under the output root (`pkg/codesign/experimentjs/runner.go:90-117`).

This package is the right backend boundary for the new workbench execution endpoint.

### Representative experiment file

`experiments-js/ch10-pipelining/pipelined-overlap.js` is the canonical example for why path-backed execution matters.

Evidence:

- It imports the codesign module and a shared helper through a relative require (`experiments-js/ch10-pipelining/pipelined-overlap.js:91-92`).
- It reads output settings from `codesign.context()` (`experiments-js/ch10-pipelining/pipelined-overlap.js:94-97`).
- It writes artifacts through `codesign.writeArtifacts` and passes `OUT`, `EVENTS`, and `PROJECT_ID` (`experiments-js/ch10-pipelining/pipelined-overlap.js:164-165`).

The file is also useful for manual testing because it prints a compact summary and produces multiple run artifacts.

### Shared helper provenance

The shared helper file `experiments-js/lib/devices.js` registers provenance:

- It requires `codesign` (`experiments-js/lib/devices.js:26`).
- It calls `codesign.registerSource("../lib/devices.js")` (`experiments-js/lib/devices.js:28`).
- It registers callback source refs for helper-created devices (`experiments-js/lib/devices.js:30-32`).

This is another reason to execute files through the real runner: the program manifest should include the entry file hash, local helper source hashes, and callback source references.

### Frontend workbench app

The frontend app is in `web/workbench/src/App.tsx`.

Current state:

- The active tabs are `project`, `repl`, `manifest`, and `streams` (`web/workbench/src/App.tsx:35-44`).
- The app stores one source string per tab (`web/workbench/src/App.tsx:36-39`).
- The static preset dropdown is derived from `presetsForTab(activeTab)` (`web/workbench/src/App.tsx:64-65`).
- Selecting a preset calls `selectPreset`, updates selected preset state, and writes the preset source into the active editor (`web/workbench/src/App.tsx:94-100`).
- The UI renders the preset dropdown in the editor pane (`web/workbench/src/App.tsx:208-214`).
- `runRepl` creates or reuses a REPL session and evaluates the current REPL source (`web/workbench/src/App.tsx:132-160`).

Static presets live in `web/workbench/src/presets.ts`:

- `WorkbenchTab` is a union of `project`, `repl`, `manifest`, and `streams` (`web/workbench/src/presets.ts:1`).
- `WorkbenchPreset` contains `id`, `tab`, `label`, `description`, and `source` (`web/workbench/src/presets.ts:3-9`).
- `workbenchPresets` is a hard-coded array (`web/workbench/src/presets.ts:202-210`).
- `presetsForTab` filters by tab (`web/workbench/src/presets.ts:213-215`).

The new feature can be added without deleting static presets. Static presets are still useful for small examples. The discovered examples should be a second source of selectable editor content.

### Frontend API clients

The workbench API client is `web/workbench/src/api/workbench.ts`.

Current client functions:

- `getHealth()` calls `/api/workbench/health` (`web/workbench/src/api/workbench.ts:49-51`).
- `validateProject()` calls `/api/workbench/projects/validate` (`web/workbench/src/api/workbench.ts:57-60`).
- `getProjectStatus()` calls `/api/workbench/projects/status` (`web/workbench/src/api/workbench.ts:62-64`).

This is the right file to add:

```typescript
export async function listExamples(root: string): Promise<ExampleCatalogResponse>;
export async function readFile(path: string): Promise<FileReadResponse>;
export async function runExperimentFile(request: RunExperimentFileRequest): Promise<RunExperimentFileResponse>;
```

The REPL-specific client is `web/workbench/src/api/replapi.ts`; it should not be used to run full experiment files.

## Gap analysis

### Gap 1: no discoverable example catalog

The frontend can only show compile-time presets. There is no backend endpoint that walks `experiments-js` and returns the available experiment files. As a result, adding examples requires editing and rebuilding `web/workbench/src/presets.ts`.

### Gap 2: no path-backed JS experiment run endpoint

The backend exposes older experiment endpoints, but it does not expose a workbench endpoint equivalent to `researchctl experiment run <experiment.js>`. Without this endpoint, the frontend is tempted to evaluate loaded source in the REPL, which is the wrong runtime for files with relative imports.

### Gap 3: UI conflates source snippets and file-backed examples

The current preset model stores only source text. It does not track a selected file path. For directory examples, the UI needs to remember both:

- the displayed source; and
- the file path used for path-backed execution.

### Gap 4: result handling needs one more shape

`runRepl` stores an `EvaluateResponse`. Path-based experiment execution will return a different response shape, likely wrapping `experimentjs.Result`. The frontend should render the output summary and artifact locations separately from REPL cell results.

## Proposed architecture

### Backend API 1: examples catalog

Add:

```http
GET /api/workbench/examples?root=experiments-js&pattern=ch*/*.js
```

Initial implementation can make `pattern` optional and default to `ch*/*.js` under the requested root. If `root` is omitted, default to `experiments-js`.

Response:

```typescript
type ExampleCatalogResponse = {
  root: string;
  count: number;
  examples: ExampleEntry[];
};

type ExampleEntry = {
  path: string;          // workspace-relative slash path
  label: string;         // e.g. "ch10-pipelining / pipelined-overlap"
  directory: string;     // e.g. "ch10-pipelining"
  filename: string;      // e.g. "pipelined-overlap.js"
  size: number;
  modifiedAt: string;    // RFC3339 timestamp
};
```

Example response:

```json
{
  "root": "experiments-js",
  "count": 36,
  "examples": [
    {
      "path": "experiments-js/ch10-pipelining/pipelined-overlap.js",
      "label": "ch10-pipelining / pipelined-overlap",
      "directory": "ch10-pipelining",
      "filename": "pipelined-overlap.js",
      "size": 14932,
      "modifiedAt": "2026-07-02T12:00:00Z"
    }
  ]
}
```

Backend handler pseudocode:

```go
type examplesListResponse struct {
    Root     string         `json:"root"`
    Count    int            `json:"count"`
    Examples []exampleEntry `json:"examples"`
}

type exampleEntry struct {
    Path       string `json:"path"`
    Label      string `json:"label"`
    Directory  string `json:"directory"`
    Filename   string `json:"filename"`
    Size       int64  `json:"size"`
    ModifiedAt string `json:"modifiedAt"`
}

func handleExamplesList(config Config) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        root := strings.TrimSpace(r.URL.Query().Get("root"))
        if root == "" {
            root = "experiments-js"
        }

        rootPath, err := resolveWorkspacePath(config.Workspace, root, false)
        if err != nil { writeJSONError(w, http.StatusBadRequest, err); return }

        info, err := os.Stat(rootPath)
        if err != nil { writeJSONError(w, http.StatusInternalServerError, err); return }
        if !info.IsDir() { writeJSONError(w, http.StatusBadRequest, fmt.Errorf("root is not a directory")); return }

        entries := []exampleEntry{}
        err = filepath.WalkDir(rootPath, func(path string, d fs.DirEntry, walkErr error) error {
            if walkErr != nil { return walkErr }
            if d.IsDir() {
                name := d.Name()
                if name == "node_modules" || name == ".git" || name == "dist" {
                    return filepath.SkipDir
                }
                return nil
            }
            if filepath.Ext(d.Name()) != ".js" { return nil }
            rel, err := filepath.Rel(config.Workspace, path)
            if err != nil { return err }
            slash := filepath.ToSlash(rel)
            // Optional first pass: only include experiments-js/ch*/*.js.
            if root == "experiments-js" && !strings.Contains(slash, "/ch") {
                // More robust implementation should check path segments.
            }
            info, err := d.Info()
            if err != nil { return err }
            entries = append(entries, makeExampleEntry(slash, info))
            return nil
        })
        if err != nil { writeJSONError(w, http.StatusInternalServerError, err); return }

        sort.Slice(entries, func(i, j int) bool { return entries[i].Path < entries[j].Path })
        writeJSON(w, http.StatusOK, examplesListResponse{Root: filepath.ToSlash(root), Count: len(entries), Examples: entries})
    }
}
```

Important implementation notes:

- Use `resolveWorkspacePath` on the root.
- Reject roots that are not directories.
- Return workspace-relative slash paths, never absolute paths.
- Sort output for stable UI and stable tests.
- Consider a maximum result limit if the endpoint is later generalized beyond `experiments-js`.

### Backend API 2: run path-backed JS experiment

Add:

```http
POST /api/workbench/experiments/run-js
Content-Type: application/json

{
  "path": "experiments-js/ch10-pipelining/pipelined-overlap.js",
  "out": "artifacts/workbench/ch10-pipelining/pipelined-overlap",
  "events": true,
  "projectId": "WORKBENCH"
}
```

Response:

```typescript
type RunExperimentFileResponse = {
  path: string;
  out: string;
  result: {
    entry: string;
    out: string;
    programManifest: string;
  };
};
```

The exact `result` fields should mirror `experimentjs.Result` if possible. The handler can return the struct directly if its JSON tags are appropriate. If not, create a workbench-specific response DTO.

Backend handler pseudocode:

```go
type runJSExperimentRequest struct {
    Path      string `json:"path"`
    Out       string `json:"out"`
    Events    bool   `json:"events"`
    ProjectID string `json:"projectId"`
}

type runJSExperimentResponse struct {
    Path   string               `json:"path"`
    Out    string               `json:"out"`
    Result *experimentjs.Result `json:"result"`
}

func handleExperimentRunJS(config Config) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        var req runJSExperimentRequest
        if !decodeJSON(w, r, &req) { return }

        entryPath, err := resolveWorkspacePath(config.Workspace, req.Path, false)
        if err != nil { writeJSONError(w, http.StatusBadRequest, err); return }
        if filepath.Ext(entryPath) != ".js" {
            writeJSONError(w, http.StatusBadRequest, fmt.Errorf("experiment path must be a .js file"))
            return
        }

        outRel := strings.TrimSpace(req.Out)
        if outRel == "" {
            outRel = defaultWorkbenchExperimentOut(req.Path)
        }
        outPath, err := resolveWorkspacePath(config.Workspace, outRel, true)
        if err != nil { writeJSONError(w, http.StatusBadRequest, err); return }

        projectID := strings.TrimSpace(req.ProjectID)
        if projectID == "" {
            projectID = "WORKBENCH"
        }

        result, err := experimentjs.RunFile(r.Context(), experimentjs.Options{
            Path:      entryPath,
            Out:       outPath,
            Events:    req.Events,
            ProjectID: projectID,
        })
        if err != nil { writeJSONError(w, http.StatusBadRequest, err); return }

        writeJSON(w, http.StatusOK, runJSExperimentResponse{
            Path: filepath.ToSlash(req.Path),
            Out: filepath.ToSlash(outRel),
            Result: result,
        })
    }
}
```

Default output helper pseudocode:

```go
func defaultWorkbenchExperimentOut(path string) string {
    noExt := strings.TrimSuffix(filepath.ToSlash(path), ".js")
    noPrefix := strings.TrimPrefix(noExt, "experiments-js/")
    return filepath.ToSlash(filepath.Join("artifacts", "workbench", filepath.FromSlash(noPrefix)))
}
```

For example:

```text
experiments-js/ch10-pipelining/pipelined-overlap.js
  -> artifacts/workbench/ch10-pipelining/pipelined-overlap
```

### Frontend API additions

In `web/workbench/src/api/workbench.ts`, add types and functions:

```typescript
export type ExampleEntry = {
  path: string;
  label: string;
  directory: string;
  filename: string;
  size: number;
  modifiedAt: string;
};

export type ExampleCatalogResponse = {
  root: string;
  count: number;
  examples: ExampleEntry[];
};

export type FileReadResponse = {
  path: string;
  content: string;
};

export type RunExperimentFileRequest = {
  path: string;
  out?: string;
  events?: boolean;
  projectId?: string;
};

export type RunExperimentFileResponse = {
  path: string;
  out: string;
  result: unknown;
};

export async function listExamples(root = "experiments-js"): Promise<ExampleCatalogResponse> {
  const query = new URLSearchParams({ root });
  const response = await fetch(`/api/workbench/examples?${query}`);
  if (!response.ok) throw new Error(await response.text());
  return response.json();
}

export async function readFile(path: string): Promise<FileReadResponse> {
  return postJson<FileReadResponse>("/api/workbench/files/read", { path });
}

export async function runExperimentFile(request: RunExperimentFileRequest): Promise<RunExperimentFileResponse> {
  return postJson<RunExperimentFileResponse>("/api/workbench/experiments/run-js", request);
}
```

### Frontend state additions

In `App.tsx`, add state for example catalog and selected file:

```typescript
const [examplesRoot, setExamplesRoot] = useState("experiments-js");
const [examples, setExamples] = useState<ExampleEntry[]>([]);
const [selectedExamplePath, setSelectedExamplePath] = useState<string | undefined>();
const [lastExperimentRun, setLastExperimentRun] = useState<RunExperimentFileResponse | undefined>();
```

Add actions:

```typescript
async function refreshExamples() {
  setBusy(true);
  setTone("running");
  try {
    const catalog = await listExamples(examplesRoot);
    setExamples(catalog.examples);
    setTone("ok");
    pushLog("log", `loaded ${catalog.count} examples from ${catalog.root}`);
  } catch (error) {
    setTone("error");
    pushLog("error", error instanceof Error ? error.message : String(error));
  } finally {
    setBusy(false);
  }
}

async function loadSelectedExample(path: string) {
  setBusy(true);
  setTone("running");
  try {
    const file = await readFile(path);
    setActiveTab("repl");
    setReplSource(file.content);
    setSelectedExamplePath(file.path);
    setTone("ok");
    pushLog("log", `loaded example ${file.path}`);
  } catch (error) {
    setTone("error");
    pushLog("error", error instanceof Error ? error.message : String(error));
  } finally {
    setBusy(false);
  }
}

async function runSelectedExampleFile() {
  if (!selectedExamplePath) {
    pushLog("warn", "no path-backed example selected");
    return;
  }
  setBusy(true);
  setTone("running");
  try {
    const response = await runExperimentFile({
      path: selectedExamplePath,
      events: true,
      projectId: "WORKBENCH",
    });
    setLastExperimentRun(response);
    setTone("ok");
    pushLog("log", `ran ${response.path} -> ${response.out}`);
  } catch (error) {
    setTone("error");
    pushLog("error", error instanceof Error ? error.message : String(error));
  } finally {
    setBusy(false);
  }
}
```

### Frontend UI sketch

Add a section near the current preset row:

```tsx
<div className="example-row">
  <span className="preset-tag">Examples</span>
  <input
    aria-label="Examples root"
    value={examplesRoot}
    onChange={(event) => setExamplesRoot(event.target.value)}
  />
  <button className="tiny-btn" type="button" onClick={refreshExamples}>Scan</button>
</div>

<div className="example-row">
  <span className="preset-tag">File</span>
  <select
    aria-label="Example file"
    value={selectedExamplePath ?? ""}
    onChange={(event) => loadSelectedExample(event.target.value)}
  >
    <option value="">Choose example</option>
    {examples.map((example) => (
      <option key={example.path} value={example.path}>{example.label}</option>
    ))}
  </select>
  <button className="tiny-btn" type="button" disabled={!selectedExamplePath} onClick={runSelectedExampleFile}>
    Run file
  </button>
</div>
```

The editor can continue to show `replSource` for now. The key is that `selectedExamplePath` is preserved after loading the source. Running the path should call `runSelectedExampleFile`, not `runRepl`.

### Result display

The current `Runtime result` card renders the last REPL evaluation. Add another card or reuse `JsonInspector` for the last file-backed run:

```tsx
{lastExperimentRun ? (
  <Card title="Experiment file run" meta={lastExperimentRun.out}>
    <JsonInspector label="experimentRun" value={lastExperimentRun} />
  </Card>
) : null}
```

Later, the UI can read and visualize generated manifests/events from the returned artifact paths.

## API reference

### `GET /api/workbench/examples`

Purpose: list example JavaScript files below a workspace-relative directory.

Query parameters:

| Name | Required | Default | Description |
|---|---:|---|---|
| `root` | no | `experiments-js` | Workspace-relative directory to scan. Absolute paths and parent traversal are rejected. |
| `pattern` | no | implementation-defined | Optional future filter. First implementation may omit it. |

Success response:

```json
{
  "root": "experiments-js",
  "count": 36,
  "examples": [
    {
      "path": "experiments-js/ch10-pipelining/pipelined-overlap.js",
      "label": "ch10-pipelining / pipelined-overlap",
      "directory": "ch10-pipelining",
      "filename": "pipelined-overlap.js",
      "size": 14932,
      "modifiedAt": "2026-07-02T12:00:00Z"
    }
  ]
}
```

Error cases:

- `400` when `root` is absolute.
- `400` when `root` uses parent traversal.
- `400` when `root` is not a directory.
- `500` when filesystem traversal fails unexpectedly.

### `POST /api/workbench/files/read`

Already exists. Use it to load selected example source into the editor.

Request:

```json
{ "path": "experiments-js/ch10-pipelining/pipelined-overlap.js" }
```

Response:

```json
{
  "path": "experiments-js/ch10-pipelining/pipelined-overlap.js",
  "content": "..."
}
```

### `POST /api/workbench/experiments/run-js`

Purpose: run a selected JavaScript experiment file by path using the in-process experiment runner.

Request:

```json
{
  "path": "experiments-js/ch10-pipelining/pipelined-overlap.js",
  "out": "artifacts/workbench/ch10-pipelining/pipelined-overlap",
  "events": true,
  "projectId": "WORKBENCH"
}
```

Response:

```json
{
  "path": "experiments-js/ch10-pipelining/pipelined-overlap.js",
  "out": "artifacts/workbench/ch10-pipelining/pipelined-overlap",
  "result": {
    "entry": "/abs/path/to/experiments-js/ch10-pipelining/pipelined-overlap.js",
    "out": "/abs/path/to/artifacts/workbench/ch10-pipelining/pipelined-overlap",
    "programManifest": "/abs/path/to/artifacts/workbench/ch10-pipelining/pipelined-overlap/program/program_manifest.yaml"
  }
}
```

The exact nested `result` field names should follow `experimentjs.Result` unless a workbench DTO is clearer.

## Pseudocode: key flows

### Flow 1: scan examples

```text
User clicks Scan
  -> frontend listExamples("experiments-js")
  -> backend resolves root safely below workspace
  -> backend walks directory
  -> backend filters .js files, sorts by path
  -> backend returns ExampleEntry[]
  -> frontend stores entries and fills dropdown
```

### Flow 2: load source into editor

```text
User selects ch10-pipelining / pipelined-overlap
  -> frontend readFile(path)
  -> backend resolves path safely below workspace
  -> backend reads file content
  -> frontend switches to REPL/editor tab
  -> frontend sets editor source to content
  -> frontend remembers selectedExamplePath = path
```

This flow is for reading and editing. It does not execute the file.

### Flow 3: run selected path-backed file

```text
User clicks Run file
  -> frontend checks selectedExamplePath exists
  -> frontend POST /api/workbench/experiments/run-js
  -> backend resolves entry path safely
  -> backend resolves output directory safely
  -> backend calls experimentjs.RunFile
  -> runner loads file by absolute path
  -> runner injects codesign.context()
  -> experiment file resolves relative helpers
  -> experiment writes YAML artifacts
  -> runner writes program_manifest.yaml
  -> backend returns result
  -> frontend displays result and artifact paths
```

## Implementation plan

### Phase 1: backend examples catalog

Files:

- `pkg/workbench/server/workbench.go`
- `pkg/workbench/server/server_test.go`

Steps:

1. Add DTOs:
   - `examplesListResponse`
   - `exampleEntry`
2. Add route:
   - `GET /api/workbench/examples`
3. Implement `handleExamplesList(config)`.
4. Use `resolveWorkspacePath(config.Workspace, root, false)`.
5. Walk only inside the resolved root.
6. Include `.js` files and skip obvious heavy directories (`node_modules`, `.git`, `dist`, `build`).
7. Return stable sorted workspace-relative slash paths.

Tests:

- creates temp workspace with `experiments-js/ch10/foo.js` and `experiments-js/lib/helper.js`;
- verifies endpoint returns `.js` files sorted;
- verifies absolute path root is rejected;
- verifies `../` root is rejected;
- verifies non-directory root is rejected.

### Phase 2: backend path-based experiment run endpoint

Files:

- `pkg/workbench/server/workbench.go`
- `pkg/workbench/server/server_test.go`

Steps:

1. Import `pkg/codesign/experimentjs`.
2. Add DTOs:
   - `runJSExperimentRequest`
   - `runJSExperimentResponse`
3. Add route:
   - `POST /api/workbench/experiments/run-js`
4. Resolve `req.Path` with `allowMissingLeaf=false`.
5. Reject non-`.js` paths.
6. Resolve output directory with `allowMissingLeaf=true`.
7. Default missing output to `artifacts/workbench/<entry-without-experiments-js-prefix-and-ext>`.
8. Default missing project id to `WORKBENCH`.
9. Call `experimentjs.RunFile` with absolute paths.
10. Return JSON with relative request path, relative output, and runner result.

Tests:

- create a minimal JS experiment file in temp workspace;
- run endpoint;
- assert HTTP 200;
- assert `program/program_manifest.yaml` exists under output;
- assert YAML/non-JS path is rejected;
- assert parent traversal is rejected;
- assert relative helper import works in a fixture file.

### Phase 3: frontend API client

Files:

- `web/workbench/src/api/workbench.ts`
- optional `web/workbench/src/api/workbench.test.ts` if a test harness is added later.

Steps:

1. Add TypeScript DTOs for examples, file read, and run-js.
2. Add `listExamples(root)`.
3. Add `readFile(path)`.
4. Add `runExperimentFile(request)`.
5. Reuse existing `postJson` for POST endpoints.
6. Use `URLSearchParams` for the catalog query.

### Phase 4: frontend UI integration

Files:

- `web/workbench/src/App.tsx`
- `web/workbench/src/styles/workbench.css`

Steps:

1. Add example state: root, entries, selected path, last run.
2. Add `refreshExamples`, `loadSelectedExample`, and `runSelectedExampleFile` actions.
3. Add UI rows below the existing static preset row.
4. Keep the old static preset dropdown.
5. When an example is selected, load source into the editor and remember the path.
6. Add a `Run file` button for selected examples.
7. Add a result card for `lastExperimentRun`.
8. Keep `Run REPL` behavior unchanged for inline snippets.

### Phase 5: docs and manual validation

Files:

- `cmd/researchctl/doc/codesign-experiments.md` or a workbench doc if one exists.
- `README.md` only if the workbench section needs a short update.

Manual validation:

```bash
GOWORK=off go test ./pkg/workbench/server ./pkg/codesign/experimentjs ./cmd/researchctl/cmds -count=1
GOWORK=off go test ./... -count=1
```

Manual server validation:

```bash
GOWORK=off go run ./cmd/researchctl serve --addr 127.0.0.1:8080
```

Catalog smoke:

```bash
curl -s 'http://127.0.0.1:8080/api/workbench/examples?root=experiments-js' | jq '.count, .examples[0]'
```

Load source smoke:

```bash
curl -s -X POST http://127.0.0.1:8080/api/workbench/files/read \
  -H 'Content-Type: application/json' \
  -d '{"path":"experiments-js/ch10-pipelining/pipelined-overlap.js"}' | jq '.path, (.content | length)'
```

Run selected file smoke:

```bash
curl -s -X POST http://127.0.0.1:8080/api/workbench/experiments/run-js \
  -H 'Content-Type: application/json' \
  -d '{
    "path":"experiments-js/ch10-pipelining/pipelined-overlap.js",
    "out":"artifacts/workbench/ch10-pipelining/pipelined-overlap",
    "events":true,
    "projectId":"WORKBENCH"
  }' | jq '.'
```

Expected filesystem evidence:

```text
artifacts/workbench/ch10-pipelining/pipelined-overlap/program/program_manifest.yaml
artifacts/workbench/ch10-pipelining/pipelined-overlap/experiments/.../run.yaml
artifacts/workbench/ch10-pipelining/pipelined-overlap/experiments/.../run_manifest.yaml
```

## Decision records

### Decision: Execute examples by path, not by REPL source text

- **Context:** `experiments-js/ch*/` files are real modules with relative imports and provenance. The REPL evaluates source strings.
- **Options considered:** Paste source into REPL; run selected path through `experimentjs.RunFile`; shell out to `researchctl experiment run`.
- **Decision:** Run selected examples through the in-process `experimentjs.RunFile` API using the selected workspace-relative path.
- **Rationale:** This preserves relative `require(...)`, `codesign.context()`, artifact writes, and program manifest generation without spawning a subprocess.
- **Consequences:** The frontend must remember selected file path separately from editor source. Edited-but-unsaved source will not affect path-based runs unless a future save/run-temp-file feature is added.
- **Status:** proposed.

### Decision: Keep static presets and add discovered examples beside them

- **Context:** Static presets are useful for small demos and tests. Directory examples are larger file-backed programs.
- **Options considered:** Replace presets completely; merge discovered examples into the same array; show discovered examples in a separate UI row.
- **Decision:** Keep presets and add a separate examples root/file selector.
- **Rationale:** This avoids disrupting current tab behavior and makes the difference between inline snippets and file-backed examples visible.
- **Consequences:** The UI has two sources of editor content. Labels and logs must make clear whether a source came from a preset or from a selected file.
- **Status:** proposed.

### Decision: Use workspace-relative roots only

- **Context:** The user asked to point the UI at a directory. Directory selection can become a filesystem exposure risk if absolute paths are allowed.
- **Options considered:** Allow arbitrary absolute paths; allow only configured roots; allow workspace-relative roots with existing path safety.
- **Decision:** Accept only workspace-relative roots and use `resolveWorkspacePath`.
- **Rationale:** This matches existing file read/write safety and keeps the workbench scoped to the workspace served by `researchctl serve`.
- **Consequences:** To browse a directory outside the repository, the user should start `researchctl serve --workspace <dir>` if such a flag exists in the future, or start the server from the desired workspace.
- **Status:** proposed.

### Decision: Return catalog metadata but not file contents from the catalog endpoint

- **Context:** The examples directory can grow. Returning every file's content would be heavy and unnecessary for a dropdown.
- **Options considered:** Catalog includes all source content; catalog returns metadata only and file read is separate.
- **Decision:** Catalog returns metadata only. Source loading uses the existing file read endpoint.
- **Rationale:** This reuses existing API behavior, keeps the catalog lightweight, and supports lazy loading.
- **Consequences:** Selecting a file requires one additional request.
- **Status:** proposed.

### Decision: Default workbench outputs under `artifacts/workbench`

- **Context:** Experiments need an output root. The CLI requires or defaults `--out` behavior. The workbench should not write to random `/tmp` paths when the user runs from the UI.
- **Options considered:** Use experiment file fallback `/tmp/researchctl-js-first/...`; require user to type output; default under workspace artifacts.
- **Decision:** Default to `artifacts/workbench/<chapter>/<experiment>`.
- **Rationale:** This keeps outputs near other workbench artifacts, under the workspace path safety model, and easy to browse later.
- **Consequences:** Re-running the same experiment may overwrite or add artifacts under the same tree depending on simulator run ids. The UI should display the selected output root.
- **Status:** proposed.

## Testing strategy

### Backend unit tests

Add tests in `pkg/workbench/server/server_test.go`.

Test names:

```go
func TestExamplesEndpointListsWorkspaceJSFiles(t *testing.T)
func TestExamplesEndpointRejectsUnsafeRoots(t *testing.T)
func TestRunJSExperimentEndpointExecutesPathBackedProgram(t *testing.T)
func TestRunJSExperimentEndpointRejectsUnsafeAndNonJSPaths(t *testing.T)
func TestRunJSExperimentEndpointResolvesRelativeHelpers(t *testing.T)
```

Test fixture idea:

```javascript
// experiments-js/ch99-test/example.js
const codesign = require("codesign");
const helper = require("../lib/helper");
const ctx = codesign.context();
console.log(helper.label + ":" + ctx.projectId);
```

The endpoint test should assert:

- response status is 200;
- response body includes `path` and `result`;
- `program/program_manifest.yaml` exists;
- relative helper source appears in the program manifest if registered.

### Frontend tests

Current frontend tests include `presets.test.ts`, `codesign.test.ts`, and `resultGuards.test.ts` from `web/workbench/package.json`.

Add small tests if a test utility exists or can be introduced:

- DTO parsing for `ExampleCatalogResponse`;
- label generation function if implemented separately;
- state-independent helper such as `defaultOutForExamplePath(path)`.

Do not over-invest in DOM testing in the first implementation unless the project already has a React testing setup.

### End-to-end manual tests

1. Start server:

```bash
GOWORK=off go run ./cmd/researchctl serve --addr 127.0.0.1:8080
```

2. Open workbench in browser.
3. Set examples root to `experiments-js`.
4. Click Scan.
5. Select `ch10-pipelining / pipelined-overlap.js`.
6. Confirm editor loads source and logs the file path.
7. Click Run file.
8. Confirm result JSON appears.
9. Confirm artifacts exist under `artifacts/workbench/ch10-pipelining/pipelined-overlap`.
10. Confirm `program/program_manifest.yaml` includes the entry file and `experiments-js/lib/devices.js` source.

## Risks and mitigations

### Risk: inline edits do not affect path-backed runs

If the UI loads a file into the editor and the user edits the text, `Run file` will still execute the saved file on disk. This is correct for the first implementation, but it can surprise users.

Mitigation:

- Label the button `Run file`, not `Run editor`.
- Show the selected file path near the button.
- Add a future `Save` or `Run editor as temp file` feature if needed.

### Risk: directory traversal or symlink escape

The examples endpoint walks a user-provided root.

Mitigation:

- Use `resolveWorkspacePath` before walking.
- Return only workspace-relative paths.
- Keep tests for absolute path and parent traversal rejection.
- If walking follows symlinked directories in the future, verify every emitted file remains inside the workspace.

### Risk: large directories degrade UI performance

A generalized directory scanner could return too many files.

Mitigation:

- Default to `experiments-js`.
- Skip heavy directories.
- Add a max result count such as 500 if endpoint becomes generic.
- Add a filter or pattern later.

### Risk: workbench run endpoint diverges from CLI behavior

If the workbench manually reconstructs experiment execution, it could drift from `researchctl experiment run`.

Mitigation:

- Call `experimentjs.RunFile` directly.
- Keep the CLI and workbench endpoint tests focused on the same runner behavior.

### Risk: API shape churn

The frontend and backend are both evolving.

Mitigation:

- Keep DTOs small.
- Return stable top-level fields: `path`, `out`, `result`.
- Avoid exposing internal-only fields unless useful to the UI.

## Alternatives considered

### Alternative 1: Add all experiments as static presets

This would mean generating or manually adding 36 entries to `web/workbench/src/presets.ts`.

Rejected because:

- it requires frontend rebuilds when files change;
- it does not solve relative import execution;
- it duplicates source content in the frontend bundle;
- it does not scale to new directories.

### Alternative 2: Paste selected file content into the REPL and evaluate it

This is tempting because the REPL already runs JavaScript.

Rejected because:

- relative `require("../lib/...")` can fail without file context;
- program manifest entry path and helper hashes would be less meaningful;
- the REPL has different persistence and result semantics;
- the CLI runner is already the product path for experiments.

### Alternative 3: Shell out to `researchctl experiment run`

The backend could run the CLI as a subprocess.

Rejected for the first implementation because:

- it adds subprocess management and output parsing;
- it is slower and harder to test;
- it risks environment differences;
- the Go package `experimentjs.RunFile` already provides the needed behavior.

### Alternative 4: Browser local file picker

The frontend could use an `<input type="file">` or directory picker.

Rejected for now because:

- browser file APIs are client-local, while the server needs repository paths and helper files;
- selected files outside the server workspace would not necessarily be available to Goja module resolution;
- it complicates provenance and artifact paths.

## File reference map

| File | Why it matters |
|---|---|
| `pkg/workbench/server/workbench.go` | Add examples catalog and path-based experiment run endpoints. Existing workbench API handlers live here. |
| `pkg/workbench/server/paths.go` | Existing workspace path safety helper that new endpoints must use. |
| `pkg/workbench/server/server.go` | Workbench server construction, REPL mount, and schema response wrapper. Useful context for route ownership. |
| `pkg/workbench/server/server_test.go` | Existing backend integration tests; add examples/run-js endpoint tests here. |
| `cmd/researchctl/cmds/serve.go` | Starts the local workbench server. Manual validation begins here. |
| `cmd/researchctl/cmds/experiment.go` | CLI reference for how `researchctl experiment run` calls `experimentjs.RunFile`. |
| `pkg/codesign/experimentjs/runner.go` | In-process path-backed JavaScript experiment runner to reuse. |
| `experiments-js/ch10-pipelining/pipelined-overlap.js` | Canonical file-backed experiment example with relative helper require and `codesign.context()`. |
| `experiments-js/lib/devices.js` | Shared helper with source/callback provenance registration. |
| `web/workbench/src/App.tsx` | Main frontend app state, preset selection, REPL run action, and editor rendering. |
| `web/workbench/src/presets.ts` | Static preset model to keep and augment. |
| `web/workbench/src/api/workbench.ts` | Add frontend API calls for examples, file read, and run-js. |
| `web/workbench/src/api/replapi.ts` | Existing REPL client; useful contrast because full experiment files should not run here. |
| `web/workbench/src/styles/workbench.css` | Add styles for examples root/file selector rows. |

## Suggested implementation checklist for the intern

1. Read this document once end to end.
2. Run the current tests:

```bash
GOWORK=off go test ./pkg/workbench/server ./pkg/codesign/experimentjs ./cmd/researchctl/cmds -count=1
```

3. Implement `GET /api/workbench/examples`.
4. Add backend tests for catalog and path safety.
5. Implement `POST /api/workbench/experiments/run-js`.
6. Add backend tests for path-backed execution and unsafe path rejection.
7. Add frontend API client functions.
8. Add UI state and controls in `App.tsx`.
9. Add minimal CSS.
10. Manually run the workbench and select `experiments-js/ch10-pipelining/pipelined-overlap.js`.
11. Run full tests:

```bash
GOWORK=off go test ./... -count=1
cd web/workbench && pnpm test
```

12. Update docs if API names changed during implementation.

## Open questions

1. Should the examples endpoint include `README.md`, `REPORT.md`, or `DESIGN.md` files in addition to `.js` experiments? First implementation should probably stay `.js` only.
2. Should the UI allow editing and saving selected examples? This is useful but should be a separate feature because it changes the source-of-truth semantics.
3. Should path-based runs stream logs and progress? First implementation can return after completion because current experiments are short.
4. Should the examples root be persisted in local storage? This is convenient, but not required for a first implementation.
5. Should run results link directly to artifact viewers for `run_manifest.yaml` and `events.yaml`? This would be a good follow-up after path-backed execution exists.

## Appendix: source evidence artifact

The investigation script for this ticket is:

```text
ttmp/2026/07/02/RESEARCHCTL-010--workbench-experiment-example-browser-and-path-runner/scripts/01-source-evidence.sh
```

It writes line-numbered source excerpts to:

```text
ttmp/2026/07/02/RESEARCHCTL-010--workbench-experiment-example-browser-and-path-runner/sources/01-source-evidence.txt
```

Use that source evidence file when implementing or reviewing this feature. It captures the current route table, path safety helper, frontend app state, preset model, API clients, experiment runner, representative experiment, and helper provenance code.
