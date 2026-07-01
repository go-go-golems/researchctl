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
    - Path: ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/design-doc/01-backend-server-and-react-repl-visualizer-port-study.md
      Note: |-
        Primary design study produced from this investigation
        Primary design study created in Step 1
    - Path: ttmp/2026/07/01/RESEARCHCTL-007--port-jsx-bench-ides-to-researchctl-backend-and-react-repl-visualizer/reference/02-legacy-ide-and-api-evidence-inventory.md
      Note: |-
        Evidence inventory for current APIs and legacy IDE behavior
        Evidence inventory created in Step 1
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
