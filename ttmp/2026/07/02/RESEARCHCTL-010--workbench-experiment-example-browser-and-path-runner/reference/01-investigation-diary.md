---
Title: Investigation diary
Ticket: RESEARCHCTL-010
Status: active
Topics:
    - researchctl
    - cpu-gpu-codesign
    - architecture
    - implementation-guide
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ttmp/2026/07/02/RESEARCHCTL-010--workbench-experiment-example-browser-and-path-runner/scripts/01-source-evidence.sh
      Note: Evidence capture script for intern guide
    - Path: ttmp/2026/07/02/RESEARCHCTL-010--workbench-experiment-example-browser-and-path-runner/sources/01-source-evidence.txt
      Note: Line-numbered evidence bundle used by the design guide
ExternalSources: []
Summary: ""
LastUpdated: 0001-01-01T00:00:00Z
WhatFor: ""
WhenToUse: ""
---


# Diary

## Goal

This diary records the research and design work for adding a directory-backed `experiments-js` example browser and path-based JavaScript experiment runner to the researchctl web workbench.

## Step 1: Create the ticket and map the workbench/example-runner architecture

I created RESEARCHCTL-010 to capture the implementation plan for loading `experiments-js` examples into the web UI. The key design constraint is that these examples are not just text snippets. They are file-backed JavaScript programs with relative helper imports, `codesign.context()` output handling, artifact writes, and provenance generation.

I inspected the current backend workbench routes, path-safety helper, frontend preset model, frontend API clients, in-process JS experiment runner, and representative experiment files. The result is a detailed intern-facing guide that explains the existing system and proposes concrete backend and frontend APIs.

### Prompt Context

**User prompt (verbatim):** "Create a new docmgr ticket to implement this.

Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable."

**Assistant interpretation:** Create a new docmgr ticket for adding a workbench UI feature that can browse `experiments-js` examples by directory and run selected examples correctly. Write a detailed intern-oriented design and implementation guide, store it in the ticket, and upload the deliverable bundle to reMarkable.

**Inferred user intent:** The user wants implementation-ready documentation that a new contributor can follow without prior context about the workbench, JS runner, or experiment tree.

**Commit (code):** N/A — this step creates research/design documentation, not implementation code.

### What I did

- Created ticket `RESEARCHCTL-010` with title `Workbench experiment example browser and path runner`.
- Added design doc `design-doc/01-intern-guide-workbench-experiment-example-browser-and-js-runner.md`.
- Added this diary document.
- Added ticket tasks for architecture mapping, API design, guide writing, validation, and reMarkable upload.
- Created evidence script:
  - `scripts/01-source-evidence.sh`
- Ran the evidence script to generate:
  - `sources/01-source-evidence.txt`
- Wrote a detailed design guide covering:
  - current workbench server architecture;
  - path safety;
  - existing file read API;
  - current frontend preset model;
  - current REPL model;
  - in-process `experimentjs.RunFile` runner;
  - why examples should be executed by path rather than pasted into the REPL;
  - proposed `GET /api/workbench/examples` endpoint;
  - proposed `POST /api/workbench/experiments/run-js` endpoint;
  - frontend TypeScript DTOs and UI state;
  - pseudocode and implementation phases;
  - testing strategy and open questions.

### Why

The workbench currently has static frontend presets but no directory-backed discovery mechanism. The `experiments-js` tree already contains the examples users want to run. A design document is useful before implementation because the obvious approach — loading file content into the REPL and evaluating it — is not the correct runtime for these files. Path-backed execution is needed to preserve relative imports and program provenance.

### What worked

- `docmgr ticket create-ticket` created the ticket workspace successfully under:
  - `ttmp/2026/07/02/RESEARCHCTL-010--workbench-experiment-example-browser-and-path-runner/`
- `docmgr doc add` created both the design doc and diary doc.
- The source evidence script ran successfully and generated a 2328-line evidence file.
- The guide now has concrete file references, API sketches, pseudocode, diagrams, implementation phases, test plans, and decision records.

### What didn't work

- I initially tried to list the ticket path under `ttmp/2026/07/01/...`, but `docmgr` created the new ticket under `ttmp/2026/07/02/...` because the current session date is 2026-07-02. The command failure was:

```text
find: ‘ttmp/2026/07/01/RESEARCHCTL-010--workbench-experiment-example-browser-and-path-runner’: No such file or directory
```

The ticket path was corrected to the generated `2026/07/02` location.

### What I learned

- The workbench already has a safe file-read endpoint that can load selected example source into the editor.
- The missing backend pieces are a catalog endpoint and a path-backed experiment run endpoint.
- The UI needs to remember both source text and selected file path. Source text is for reading/editing; file path is for correct execution.
- `experimentjs.RunFile` is the right boundary to reuse because it already injects `codesign.context()`, resolves relative modules through the entry path, and writes program provenance.

### What was tricky to build

The tricky design point is the distinction between source inspection and execution. If the UI only loads source into the REPL, a full experiment can fail or behave differently because the REPL cell is not the same as a module file located under `experiments-js/ch*/`. The guide therefore separates `POST /api/workbench/files/read` for inspection from `POST /api/workbench/experiments/run-js` for execution.

A second tricky point is filesystem safety. The user asked to point the UI to a directory, but arbitrary directory browsing can expose the host filesystem. The design requires workspace-relative roots and reuse of `resolveWorkspacePath`.

### What warrants a second pair of eyes

- Review whether the examples catalog should include only `experiments-js/ch*/*.js` or all `.js` files under a selected root.
- Review whether the response should expose `experimentjs.Result` directly or use a smaller workbench-specific DTO.
- Review the UX around edited source: first implementation runs saved files by path, not unsaved editor content.

### What should be done in the future

- Implement the proposed backend endpoints.
- Add frontend example browser controls.
- Consider a later `Save` or `Run editor as temp file` feature if users need to edit examples in the browser before running them.
- Consider artifact viewers linked directly from the run result.

### Code review instructions

- Start with the design guide:
  - `ttmp/2026/07/02/RESEARCHCTL-010--workbench-experiment-example-browser-and-path-runner/design-doc/01-intern-guide-workbench-experiment-example-browser-and-js-runner.md`
- Use the evidence file for line-referenced source context:
  - `ttmp/2026/07/02/RESEARCHCTL-010--workbench-experiment-example-browser-and-path-runner/sources/01-source-evidence.txt`
- Key implementation files to review before coding:
  - `pkg/workbench/server/workbench.go`
  - `pkg/workbench/server/paths.go`
  - `pkg/codesign/experimentjs/runner.go`
  - `web/workbench/src/App.tsx`
  - `web/workbench/src/api/workbench.ts`
  - `web/workbench/src/presets.ts`

### Technical details

Primary proposed APIs:

```http
GET /api/workbench/examples?root=experiments-js
```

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

Main design decision:

```text
Browse and inspect examples through file APIs; run examples by path through experimentjs.RunFile.
```
