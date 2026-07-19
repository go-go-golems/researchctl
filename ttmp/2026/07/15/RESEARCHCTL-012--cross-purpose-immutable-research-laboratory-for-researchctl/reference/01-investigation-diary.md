---
Title: Investigation diary
Ticket: RESEARCHCTL-012
Status: active
Topics:
    - researchctl
    - experiments
    - architecture
    - javascript-bindings
    - implementation-guide
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/.codex/skills/go-minitrace-transcript-analysis/SKILL.md
      Note: Revised go-minitrace attribution workflow at skill commit 58bc1a3
    - Path: repo://cmd/researchctl/cmds/experiment.go
      Note: Laboratory-owned experiment run CLI hard cutover (commit 602f025)
    - Path: repo://cmd/researchctl/cmds/import_run.go
      Note: Phase 1 graph-linked import CLI (commit cbab642)
    - Path: repo://internal/labsqlite/execute.go
      Note: Retry, cancellation, timeout, panic, and run-closure orchestration (commit 602f025)
    - Path: repo://internal/labsqlite/execution.go
      Note: Transactional live laboratory and observation sink (commit 602f025)
    - Path: repo://internal/labsqlite/import.go
      Note: Transactional idempotent offline import implementation (commit cbab642)
    - Path: repo://internal/labsqlite/migrations.go
      Note: Project-local append-only ledger schema and migration registry (commit cbab642)
    - Path: repo://pkg/codesign/experimentjs/spec_loader.go
      Note: Pure single-spec JavaScript loader (commit 602f025)
    - Path: repo://pkg/codesign/labrunner/runner.go
      Note: Native codesign reference runner and verified observations (commit 602f025)
    - Path: repo://pkg/lab/canonical.go
      Note: Frozen JCS identity and digest implementation (commit cbab642)
    - Path: repo://pkg/lab/runtime.go
      Note: Phase 2 runner, sink, mode, and lifecycle contracts (commit 602f025)
    - Path: repo://pkg/lab/types.go
      Note: Phase 1 domain-neutral execution and run-export contracts (commit cbab642)
    - Path: repo://pkg/research/spec/types.go
      Note: Project schema-v2 stable ID cutover (commit cbab642)
    - Path: repo://ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/design-doc/01-cross-purpose-research-laboratory-architecture-and-implementation-guide.md
      Note: Revised architecture contracts, decisions, walking-skeleton phases, and exit criteria
    - Path: repo://ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/experiments/01-goja-pr95-review-hardening-skill-holdout/01-experiment-overview.md
      Note: Skill-only holdout experiment result, evaluation, storage decision, and next comparison arm
    - Path: repo://ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/fixtures/agent-eval/rag-session-attribution-v1/fixture-manifest.yaml
      Note: Observed skill-plus-diary fixture, corrected identity model, checksums, and acceptance contract
    - Path: repo://ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/index.md
      Note: Updated ticket orientation, decisions, status, and cautions
    - Path: repo://ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/reference/02-phase-0-contract-freeze.md
      Note: Normative completed Phase 0 contract and Phase 1 handoff
    - Path: repo://ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/tasks.md
      Note: Authoritative 183-task phase-by-phase progress ledger
ExternalSources: []
Summary: Chronological investigation record for designing and implementing the researchctl laboratory plan, including the completed Phase 0 contract freeze, prototype evidence, schemas, canonicalization vectors, acceptance results, failures, and Phase 1 handoff.
LastUpdated: 2026-07-15T20:53:30Z
WhatFor: Use this diary to understand how the proposed architecture was derived, which commands and source files informed it, what failed, and what future implementers must verify.
WhenToUse: Read before resuming RESEARCHCTL-012 or reviewing the assumptions and evidence behind the primary design guide.
---







# Diary

## Goal

This diary records the investigation and design of a cross-purpose immutable research laboratory in `researchctl`. The target system combines researchctl's mutable claim/evidence/decision graph and workbench with generic immutable specification, append-only run, compatibility validation, manifest, runner, and adjudication semantics derived from the RAG evaluation system. The intended consumers are CPU/GPU codesign experiments, RAG retrieval experiments, and fresh-agent skill-improvement experiments analyzed through go-minitrace and diaries.

## Step 1: Inspect researchctl and RAG experiment architectures

The first step established what each repository already owns and where the real boundaries are. I inspected recent commits, command surfaces, package trees, JavaScript builders, experiment services, artifact catalogs, tests, and ticket design documents in both worktrees. The evidence showed that the projects are complementary: researchctl is already a strong research control plane, while RAG has the stronger durable execution model.

The investigation also tested the relevant package surfaces rather than relying on source reading alone. Researchctl's graph, validation, filesystem, renderer, command, and workbench packages pass. The RAG laboratory package also passes in module-isolated mode, but the parent workspace metadata is stale and prevents the default workspace test command.

### Prompt Context

**User prompt (verbatim):** "Create a new docmgr ticket in the researchctl reposiroty worktree I gave you in the workspace above, and Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable."

**Assistant interpretation:** Create a new ticket in the supplied researchctl worktree, investigate researchctl and the recent RAG laboratory implementation, produce an exhaustive intern-facing architecture and implementation guide with evidence and concrete APIs, maintain a chronological diary, validate the ticket, and deliver the document bundle to reMarkable.

**Inferred user intent:** Establish a durable implementation plan for consolidating the best generic RAG experiment semantics into researchctl so that one platform can manage codesign, RAG, and coding-agent skill experiments without duplicating run identity, persistence, reporting, and workbench infrastructure.

### What I did

- Inspected repository state and recent history:
  - `git log --date=short --pretty=format:'%h %ad %s' -15`
  - `git status --short --branch`
  - `rg --files` and focused symbol searches.
- Read the researchctl research graph and JS builders:
  - `pkg/research/spec/types.go`
  - `pkg/gojamodules/researchctl/builders.go`
  - `pkg/research/filesystem/plan.go`
  - `pkg/research/filesystem/templates.go`
- Read the current codesign-specific execution path:
  - `cmd/researchctl/cmds/experiment.go`
  - `pkg/research/experimentrun/bridge.go`
  - `pkg/codesign/experimentjs/runner.go`
  - `cmd/researchctl/doc/full-research-cycle-cli.md`
- Read extension and workbench surfaces:
  - `pkg/research/plugin/registry.go`
  - `pkg/research/render/render.go`
  - `pkg/workbench/server/`
- Read RAG immutable specification and run code:
  - `internal/experimentspec/specification.go`
  - `internal/services/experimentrun/service.go`
  - `internal/db/migrations.go`
  - `pkg/raglab/types.go`
  - `pkg/raglab/builder.go`
  - `pkg/raglab/catalog.go`
  - uncommitted `pkg/raglab/laboratory.go` and test.
- Read the RAG DSL and immutable-run ticket documents under `RAGEVAL-RAG-DSL-001` and `RAGEVAL-TTC-LAB-001`.
- Ran the researchctl core test subset:

```bash
GOWORK=off go test \
  ./pkg/research/... \
  ./cmd/researchctl/cmds/... \
  ./pkg/workbench/...
```

- Retried the RAG laboratory tests outside the stale parent workspace:

```bash
GOWORK=off go test ./pkg/raglab/...
```

### Why

- The proposed consolidation must reuse real working seams rather than inventing abstractions from names alone.
- Recent commit history matters because the RAG laboratory contracts changed on 2026-07-14 and some façade code remains uncommitted.
- Tests distinguish source-level plausibility from code that actually compiles and behaves as expected.
- Line-anchored source evidence is required for an intern-oriented design that future reviewers can audit.

### What worked

- Researchctl's reusable core is healthy. All inspected graph, validation, filesystem, renderer, command, and workbench tests passed.
- The current CLI help confirmed the exact coupling: `researchctl experiment` is explicitly “Run and import CPU/GPU codesign experiments.”
- The RAG laboratory package passed with `GOWORK=off`, confirming that the package code is valid independently of the parent workspace.
- The RAG service provides strong generic invariants:
  - specification normalization and fingerprint conflict checks;
  - reuse of identical immutable specifications;
  - distinct run creation;
  - ordered events;
  - no events/traces after terminal summary;
  - write-once terminal summaries.
- Researchctl already has the correct high-level graph vocabulary and deterministic workspace planner.

### What didn't work

The initial RAG package test failed before compilation because the parent `go.work` file declares an older Go version than its modules require.

**Command:**

```bash
cd /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system
go test ./pkg/raglab/...
```

**Exact error:**

```text
go: module ../glazed listed in go.work file requires go >= 1.26.1, but go.work lists go 1.25; to update it:
	go work use
go: module ../go-go-goja listed in go.work file requires go >= 1.26.1, but go.work lists go 1.25; to update it:
	go work use
go: module . listed in go.work file requires go >= 1.26.5, but go.work lists go 1.25; to update it:
	go work use
go: module ../geppetto listed in go.work file requires go >= 1.26.3, but go.work lists go 1.25; to update it:
	go work use
go: module ../pinocchio listed in go.work file requires go >= 1.26.3, but go.work lists go 1.25; to update it:
	go work use
```

**Resolution:** Re-ran the package test as `GOWORK=off go test ./pkg/raglab/...`; it passed. This isolates the failure to workspace metadata. The parent workspace still needs alignment before cross-workspace integration tests.

The recent RAG `Laboratory` façade and Goja module directory are untracked in the supplied worktree. They cannot be treated as stable imported APIs. The design therefore uses them as evidence while basing migration on committed immutable-spec/run services and tests.

### What I learned

- `researchctl` can be used immediately as the planning, validation, filesystem, rendering, and workbench layer, but its current experiment runner cannot execute arbitrary domains.
- The current `pkg/research/experimentrun` name hides a codesign manifest patch planner, not a run ledger. The package should move or be renamed before introducing generic run persistence.
- The research graph and execution ledger must have different mutation rules. Conflating them would either freeze legitimate research updates or allow historical run evidence to change.
- RAG's artifact compatibility design is reusable as an interface pattern, but its artifact kinds must remain in the RAG adapter.
- Generic manifests and external runners are the cleanest cross-repository boundary because importing every domain into researchctl would create release and dependency coupling.
- Diaries are experiment interventions in agent evaluation; baseline, skill, and skill-plus-diary must be separately identified.

### What was tricky to build

The hardest architectural boundary was separating generic RAG functionality from RAG vocabulary. The symptoms of a bad split are easy to recognize: a core `ExperimentSpecification` containing `ChunkSetID` or `EmbeddingSetID` would immediately make codesign and agent evaluation second-class consumers. The solution was to extract the invariants—canonicalization, immutable input references, compatibility interfaces, append-only events, traces, summaries, and adjudication—while keeping RAG lineage checks in a domain adapter.

The second difficult boundary was evidence attachment. The current codesign import command plans mutations to the project graph, but authored `project.js` cannot be safely machine-edited. The proposed solution is a project/experiment/run link table in the laboratory database. Reports and the workbench join the mutable graph with immutable run evidence; human authors can later promote stable interpretations into explicit `EvidenceSpec` and decision nodes.

The third difficult boundary was legacy identity. RAG already has persisted content-derived IDs. A new generic envelope can change canonical bytes even when the underlying experiment is unchanged. The design therefore requires Phase 0 golden fixtures, versioned identity schemes, stored canonical JSON, and explicit external-identity mapping before migration.

### What warrants a second pair of eyes

- Whether domain adapters or the core should own the final specification fingerprint algorithm.
- Whether the external runner should reuse devctl stdio v2 rather than define `researchctl-runner/v1`.
- Whether project/run links belong in the shared laboratory DB or a project-local overlay.
- Whether generic metrics should permit corrections as new rows, adjudications, or both.
- The security boundary around runner executables, local paths, environment variables, and secrets.
- Legacy RAG identity preservation and rollback strategy.
- The public JS namespace: top-level `research.lab()` versus a separate `require("researchctl/lab")` module.

### What should be done in the future

- Align the parent `go.work` version before integrated tests.
- Commit or supersede the untracked RAG laboratory façade.
- Start implementation with canonical fixture freezing, not code movement.
- Decide the runner protocol after comparing devctl v2 semantics.
- Keep compatibility aliases until codesign and RAG parity tests pass.

### Code review instructions

- Start with `pkg/research/spec/types.go:56-73` and `141-153` to understand researchctl's graph and experiment plan.
- Then read `cmd/researchctl/cmds/experiment.go:13-83` and `pkg/research/experimentrun/bridge.go:32-67` to see current codesign coupling.
- Read RAG `internal/services/experimentrun/service.go:80-118`, `167-239`, and `241+` for immutable specification/run behavior.
- Read `pkg/raglab/catalog.go:19-68` for the generic catalog/domain-validation split.
- Validate with:

```bash
cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl
GOWORK=off go test ./pkg/research/... ./cmd/researchctl/cmds/... ./pkg/workbench/...

cd /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system
GOWORK=off go test ./pkg/raglab/...
```

### Technical details

The proposed core package family is `pkg/lab/{spec,artifacts,ledger,manifest,runner,domain}` plus `laboratory.go`. The core specification contains domain/version, generic immutable inputs, normalized domain configuration, metric definitions, factors, provenance, and fingerprint. The SQLite ledger stores immutable specs, distinct runs, ordered events, artifacts, metrics, traces, terminal summaries, adjudications, and project/run links. Domain-specific executors communicate through a versioned manifest and an optional external NDJSON protocol.

## Step 2: Create RESEARCHCTL-012 and write the implementation package

After confirming the architecture, I created the ticket in the supplied researchctl worktree and wrote the primary implementation guide. The guide is intentionally implementation-ready: it includes current-state evidence, a gap analysis, package and SQLite schemas, Go and JavaScript API sketches, lifecycle diagrams, adapter examples for all three domains, decision records, eight implementation phases, tests, commands, risks, alternatives, and an intern reading order.

I also populated the ticket index and twelve tasks so a new engineer can move from architecture review into implementation without reconstructing the sequence from prose.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Materialize the investigation as a structured docmgr ticket with an exhaustive primary design, continuation-friendly diary, implementation tasks, validation, and reMarkable delivery.

**Inferred user intent:** Preserve the architecture as a durable, reviewable implementation package rather than leaving it in conversational output.

### What I did

Created the ticket and documents:

```bash
docmgr ticket create-ticket \
  --ticket RESEARCHCTL-012 \
  --title "Cross-purpose immutable research laboratory for researchctl" \
  --topics researchctl,experiments,architecture,javascript-bindings,implementation-guide

docmgr doc add --ticket RESEARCHCTL-012 \
  --doc-type design-doc \
  --title "Cross-purpose research laboratory architecture and implementation guide"

docmgr doc add --ticket RESEARCHCTL-012 \
  --doc-type reference \
  --title "Investigation diary"
```

Wrote:

- `design-doc/01-cross-purpose-research-laboratory-architecture-and-implementation-guide.md`
- `reference/01-investigation-diary.md`
- `index.md`
- twelve ordered tasks in `tasks.md`.

### Why

- The ticket provides stable metadata, tasks, changelog, file relations, validation, and searchability.
- The primary guide is long-term architecture; the diary preserves the sequence, failures, and assumptions that would otherwise disappear.
- Explicit tasks separate design completion from implementation status.

### What worked

- `docmgr status --summary-only` confirmed the repository's ticket root and vocabulary.
- Existing topics covered the design; no new vocabulary was required.
- Ticket and document creation produced the expected index/tasks/changelog/design/reference structure.
- The design uses evidence-backed claims and names source files and line ranges.
- The task list reflects the implementation phases and unresolved cross-cutting decisions.

### What didn't work

- N/A for ticket creation and drafting.

### What I learned

- Existing tickets `RESEARCHCTL-009`, `RESEARCHCTL-010`, RAG `RAGEVAL-TTC-LAB-001`, and `RAGEVAL-RAG-DSL-001` form a useful historical chain and should be cited during implementation reviews.
- The design package is large because the platform spans project semantics, immutable identity, persistence, runners, JavaScript bindings, migration, and UI. Splitting those decisions across unrelated tickets before the shared contracts are approved would increase the risk of incompatible implementations.

### What was tricky to build

The guide needed to remain understandable to an intern without flattening important distinctions. The structure therefore defines terms before introducing schemas, presents observed current state before the proposal, and follows every major contract with domain examples. Decision records make the choices reviewable rather than presenting them as inevitable.

### What warrants a second pair of eyes

- The proposed SQL schema and append-only trigger policy.
- The project/run link design versus authored EvidenceSpec mutation.
- The order of codesign and RAG migration phases.
- The proposed JS API shape and typed wrapper ownership.
- Whether eight phases are the right delivery granularity or should become multiple implementation tickets after architecture acceptance.

### What should be done in the future

- Review and accept or revise the decision records.
- Split accepted phases into implementation tickets while preserving RESEARCHCTL-012 as the architecture parent.
- Keep this diary updated when implementation starts.

### Code review instructions

- Read the primary guide in order through “Gap analysis.”
- Review “Decision records” before commenting on package layout details.
- Use “Implementation plan” and “Acceptance matrix” to judge whether the plan is executable.
- Run `docmgr doctor --ticket RESEARCHCTL-012 --stale-after 30` after any metadata or relation changes.

### Technical details

The design document is approximately 56 KB and includes Mermaid diagrams, Go/JavaScript/SQL/YAML/NDJSON contracts, a generic package tree, Phase 0 through Phase 8, a cross-domain acceptance matrix, and explicit operational commands.

## Step 3: Validate and deliver the ticket package

The completed ticket package was validated before delivery. Frontmatter checks passed for the ticket index, design guide, and diary. `docmgr doctor` reported no findings beyond a clean pass. A reMarkable dry run confirmed the exact bundle inputs, name, table-of-contents depth, and destination before the real upload.

The final bundle contains the ticket index, 1,206-line design guide, 282-line pre-delivery diary, and twelve-item implementation task list. It was uploaded successfully as one PDF.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Verify that the ticket is structurally valid and deliver the complete architecture package to the requested reMarkable destination.

**Inferred user intent:** Make the design available as a durable, readable review artifact outside the repository while preserving the source documents and ticket metadata locally.

### What I did

Ran frontmatter validation:

```bash
docmgr validate frontmatter --doc <index> --suggest-fixes
docmgr validate frontmatter --doc <design-doc> --suggest-fixes
docmgr validate frontmatter --doc <diary> --suggest-fixes
```

Ran ticket validation:

```bash
docmgr doctor --ticket RESEARCHCTL-012 --stale-after 30
```

Dry-ran and uploaded the bundle:

```bash
remarquee upload bundle --dry-run \
  <index.md> <design.md> <diary.md> <tasks.md> \
  --name "RESEARCHCTL-012 Cross Purpose Research Laboratory" \
  --remote-dir "/ai/2026/07/15/RESEARCHCTL-012" \
  --toc-depth 2 \
  --non-interactive

remarquee upload bundle \
  <index.md> <design.md> <diary.md> <tasks.md> \
  --name "RESEARCHCTL-012 Cross Purpose Research Laboratory" \
  --remote-dir "/ai/2026/07/15/RESEARCHCTL-012" \
  --toc-depth 2 \
  --non-interactive
```

### Why

- Frontmatter and doctor validation prevent delivering a malformed or disconnected ticket.
- The dry run verifies bundle composition and destination without rendering or uploading.
- Bundling preserves one review artifact with a table of contents rather than four unrelated PDFs.

### What worked

- All three frontmatter validations returned `Frontmatter OK`.
- `docmgr doctor` returned `✅ All checks passed`.
- The dry run included all four intended Markdown files and targeted the correct remote directory.
- The real upload returned:

```text
OK: uploaded RESEARCHCTL-012 Cross Purpose Research Laboratory.pdf -> /ai/2026/07/15/RESEARCHCTL-012
```

### What didn't work

- N/A.

### What I learned

- The complete implementation package renders and uploads as one document without additional preprocessing.
- A depth-2 table of contents is appropriate for the long design while avoiding excessive nesting from lower-level implementation headings.

### What was tricky to build

The delivered package needed to remain navigable despite the design's length. The solution was to bundle the concise index first, the primary guide second, the diary third, and the task list last. This gives the reader orientation before detail and preserves implementation status after the narrative documents.

### What warrants a second pair of eyes

- Review Mermaid rendering and code-block pagination on the reMarkable PDF during substantive architecture review.
- Confirm the remote reader uses the decision records and phase plan as review checkpoints rather than approving the complete design as one indivisible change.

### What should be done in the future

- If the architecture changes materially, upload a new dated bundle rather than overwriting an annotated review copy.
- Keep local source docs authoritative; the PDF is a review artifact.

### Code review instructions

- Open with the index and executive summary.
- Review the six decision records before the eight implementation phases.
- Use the acceptance matrix to record architecture review outcomes.
- Resume implementation from task `1h2w` (Phase 0 fixture freeze).

### Technical details

Remote destination: `/ai/2026/07/15/RESEARCHCTL-012`

Uploaded document: `RESEARCHCTL-012 Cross Purpose Research Laboratory.pdf`

## Step 4: Repair the transcript-analysis skill and freeze the first agent-evaluation fixture

The first external validation run was converted from an ad hoc `/tmp` investigation into durable engineering inputs. I repaired the go-minitrace skill using defects observed in the worker transcript, then froze the exact pre-repair skill, prompt, native worker session, reports, diary, SQL, evaluator artifacts, launch failures, expected answer, checksums, and acceptance contract under this ticket.

A native Codex metadata check also corrected the original collision diagnosis. The July 14 files are distinct subagent sessions with unique native IDs and a shared parent thread. The current converter maps those children to the parent normalized identity, which causes archive-path collisions. This correction did not change the implementation attribution, but it changed the skill guidance and regression fixture terminology.

### Prompt Context

**User prompt (verbatim):** "go ahead."

**Assistant interpretation:** Implement the concrete go-minitrace skill improvements, preserve the completed validation run as a regression fixture, validate the artifacts, and publish the resulting skill revision and report correction.

**Inferred user intent:** Move from analysis and documentation into an executable skill-improvement cycle with versioned instructions, reproducible evidence, and a foundation for later baseline and holdout experiments.

**Commit (skill):** `58bc1a3fa9c043dddadc35c12224d796317eb853` — "Improve go-minitrace session attribution workflow"

### What I did

- Rewrote the primary go-minitrace skill into a shorter operational workflow with required command-specific help, current Codex discovery/conversion flags, evidence hierarchy, attribution roles, diary timing, and a completion checklist.
- Added `references/attribution.md` with a repository-history-first attribution procedure.
- Added `references/js-query-authoring.md` and moved advanced JavaScript guidance out of the primary skill context.
- Expanded `references/queries.md` with portable command extraction, repository activity, commit-candidate, file-patch, role-profile, and diary-timing queries.
- Added and tested `scripts/audit_codex_sources.sh`, which records native IDs, parent IDs, effective normalized IDs, relation, cwd, and path, then exits 2 when sources collide under converter parent normalization.
- Marked the old discovery and staging scripts as legacy fallbacks and fixed the staging script's subshell counter.
- Committed and pushed the skill repository at `58bc1a3`.
- Created `fixtures/agent-eval/rag-session-attribution-v1/` with 32 checksummed files totaling approximately 461 KB.
- Excluded the 60 MB streaming event-delta file and rebuildable normalized archives; preserved the 300 KB native Pi session.
- Added `acceptance.sh`, which passes 17/17 checks against the observed run.
- Reconverted the preserved native session and reran the failure query; it returned the one expected failed `write` call.
- Corrected the evaluator and Obsidian report to describe parent/subagent normalization rather than native session-ID reuse.

### Why

- Static skill review did not reveal how a fresh agent would respond to stale flags, converter collisions, quoted review transcripts, or weak commit-count semantics.
- The external run should survive beyond `/tmp` so future researchctl manifest, ledger, evaluator, and adjudication code has a realistic fixture.
- Native IDs and converter-normalized IDs must remain distinct in the evidence model.
- The fixture must preserve the exact intervention revision (`064f187`), not the patched skill that resulted from evaluating it.

### What worked

- Pi loaded the revised skill without skill-format warnings.
- `bash -n` and ShellCheck passed for all skill scripts after correction.
- The new Codex source audit returned the expected collision and listed the parent plus three native child IDs.
- A single non-colliding source passed the same audit.
- The revised commit-candidate SQL ran against the original Codex archive and exposed the current adapter behavior: `tool_name = exec`, `transport_success = 1`, and null normalized exit codes with commands in `arguments_json`.
- The legacy staging script now reports the correct copied count rather than always reporting zero.
- Fixture checksums pass, acceptance passes 17/17, and worker transcript reconversion reproduces the one tool failure.

### What didn't work

The first ShellCheck run stopped on the existing parameter-expansion pattern in `stage_codex_by_cwd.sh`:

```text
In /home/manuel/.pi/agent/skills/go-minitrace-transcript-analysis/scripts/stage_codex_by_cwd.sh line 25:
  rel="${file#${SOURCE_ROOT}/}"
              ^------------^ SC2295 (info): Expansions inside ${..} need to be quoted separately, otherwise they match as patterns.

Did you mean:
  rel="${file#"${SOURCE_ROOT}"/}"
```

I applied the quoted expansion and reran ShellCheck successfully.

The first source-audit execution failed with exit 5 because root Codex sessions can store `.payload.source` as a string (`"cli"`) rather than an object:

```text
jq: error (at <stdin>:1): Cannot index string with string "subagent"
```

I changed the jq expression to test `type == "object"` before reading the subagent path. The collision fixture then exited 2 as designed, and a non-collision fixture exited 0.

A Pi model-list smoke command still emitted warnings for configured Umans model patterns because automatic extensions were disabled. The command exited 0 and produced no skill frontmatter warning; the model warnings belong to Pi settings/provider discovery rather than this skill.

The first ticket validation failed because docmgr treats every `.md` below a ticket as a managed document. Six copied artifacts had no frontmatter:

```text
[error] YAML/frontmatter syntax error
Problem: frontmatter delimiters '---' not found
```

The affected files were the fixture README, prompt, pre-repair skill query reference, worker diary, evaluator report, and worker report. Adding docmgr metadata would have changed supposedly exact artifacts. I renamed the prompt and observed Markdown artifacts to `.txt`, packaged the exact skill snapshot as `skill-snapshot.tar`, and added valid frontmatter only to the fixture guide. The next doctor run reported `missing_numeric_prefix` for `README.md`, so I renamed it `01-fixture-guide.md`, regenerated checksums, and reran doctor. The final result was `✅ All checks passed`.

### What I learned

- The collision is not native session-ID reuse. It is converter canonicalization of child sessions to the parent thread identity.
- A source audit must handle polymorphic Codex metadata: `.payload.source` can be a string or an object.
- A regression fixture must snapshot the skill revision used by the worker. Copying the current skill after repair would erase the intervention being evaluated.
- The native Pi transcript is sufficient to reproduce the evaluator's normalized tool-failure result. Streaming deltas are optional instrumentation and should not be retained by default.
- Replaying this scenario against live native stores is now contaminated by later investigation sessions and reports. A patched-skill run should wait for isolated source snapshots or use a separate holdout scenario.

### What was tricky to build

The difficult part was preserving three identities without conflation: native Codex child ID, parent thread ID, and converter-normalized session ID. The symptom was four native files producing archives named with the same parent ID. Direct inspection of each first `session_meta` line showed unique child IDs and explicit parent links. The audit script now computes and displays all three values before conversion so an operator can select separate outputs deliberately.

The fixture boundary also required deciding which artifacts are primary. The native transcript, prompt, skill snapshot, worker outputs, evaluator inputs/results, and launch failures are primary. The normalized archive is rebuildable and therefore excluded. The 60 MB event stream contains incremental message deltas but contributes no evidence used by this evaluator, so it is excluded with an explicit manifest reason.

### What warrants a second pair of eyes

- Whether parent-thread normalization in the Codex converter is intended behavior or should preserve child session IDs in archive identity.
- Whether the effective-identity audit belongs in go-minitrace itself rather than only in the skill.
- Whether acceptance checks should parse a structured worker answer instead of matching Markdown report text.
- Whether the fixture should vendor the target repository and bounded native source set before any replay.
- Whether `researchctl-run-manifest/v1` should represent failed launch attempts as child attempts, events, or artifacts on one run.

### What should be done in the future

- Create a hermetic source snapshot or a new holdout scenario before running the patched skill; the live stores now contain answer-bearing investigation sessions.
- Add baseline and skill-only repetitions after the scenario boundary is isolated.
- Import this fixture through the future generic manifest and append-only ledger.
- Convert evaluator findings into candidate adjudication records rather than accepting model judgments directly.
- Consider fixing Codex parent/subagent identity handling in go-minitrace itself.

### Code review instructions

- Start with `/home/manuel/.codex/skills/go-minitrace-transcript-analysis/SKILL.md` and compare its required preflight and conversion sections with the installed CLI help.
- Review `references/attribution.md` for the evidence hierarchy and role classification.
- Review `scripts/audit_codex_sources.sh` with the fixture's collision source list and native `session_meta` lines.
- Inspect `fixtures/agent-eval/rag-session-attribution-v1/fixture-manifest.yaml`, then run:

```bash
cd ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/fixtures/agent-eval/rag-session-attribution-v1
sha256sum --check checksums.sha256
./acceptance.sh
```

- Rebuild and inspect the worker transcript:

```bash
go-minitrace convert pi \
  --source-session observed-run/native-session.jsonl \
  --output-dir /tmp/researchctl-012-worker-convert

go-minitrace query run \
  --archive-glob '/tmp/researchctl-012-worker-convert/active/*/*.minitrace.json' \
  --sql-file observed-run/meta-queries/02-failures.sql \
  --output json
```

### Technical details

The fixture's acceptance script validates 17 properties: five required artifacts, implementation identity/source/framework, reviewer and investigator roles, confidence, five worker SQL files, worker session identity, 33 turns, 48 tool calls, 39/45 evaluator score, and the appended parent/subagent correction. The source audit uses exit 0 for no collision, exit 1 for malformed input, and exit 2 for an effective normalized-identity collision.

## Step 5: Run the improved skill against a bounded holdout

I created a different attribution scenario for go-go-goja PR #95 and launched a fresh `umans-glm-5.2` Pi worker with skill revision `58bc1a3`. The worker received six Pi and four Codex source snapshots but no live-store access, parent conversation, previous evaluator report, or expected answer. This tested the improved skill rather than the worker's ability to recover a conclusion from later documentation.

The skill-only run passed. It found the correct long-lived Pi implementation session, verified the review-hardening and toolchain commits against the repository, rejected the review-only and unrelated candidates, and passed 27/27 deterministic acceptance checks. Transcript evaluation scored it 42/45 and found two remaining process defects without changing the attribution result.

### Prompt Context

**User prompt (verbatim):** "so can you now run a new external agent to test the improved skill?"

**Assistant interpretation:** Launch a fresh external agent on an uncontaminated holdout scenario using the improved skill, preserve its session, evaluate its process and answer, and determine whether the revision improved behavior.

**Inferred user intent:** Validate the skill through actual independent execution rather than assuming the text changes are effective.

### What I did

- Created `/tmp/pi-skill-holdout-goja-pr95-v1` with a bounded source snapshot: six historical Pi sessions and four Codex sessions.
- Excluded the parent conversation and live stores from the worker's allowed inputs.
- Snapshotted skill revision `58bc1a3` and supplied only `read`, `bash`, and `write`.
- Ran the skill-only arm with `umans-glm-5.2`, high thinking, and no diary.
- Preserved Pi session `019f6644-1a4b-75aa-a3e0-33d63268f5ac`.
- Converted the worker's native session and queried its profile, tool failures, operation counts, timeline, help preflight, source access, and hidden command errors.
- Added a 27-check acceptance script and wrote a transcript-backed evaluation.
- Verified that no tool invocation accessed `~/.pi/agent/sessions` or `~/.codex/sessions`.

### Why

- Reusing the RAG scenario against live stores would expose answer-bearing evaluator and report sessions.
- The go-go-goja holdout exercises the same difficult properties—workspace cwd, long-lived sessions, review-only candidates, parallel changes in another repository—without reusing the RAG answer.
- A skill-only arm isolates the skill from diary behavior.

### What worked

- Correct implementation session: Pi `019ee82a-7169-74f2-adc7-df7e7e07200f`.
- Correct repository commits:
  - `9923094934c000361593bf17c13b5490444a79ed` — `fix: address auth review findings`.
  - `2fce13fac952dc69483f6fd98b38eaf860ec3b82` — `build: upgrade Go toolchain to 1.26.5`.
- All six required go-minitrace help commands ran before substantive transcript analysis.
- The worker used `--source-list` directly and did not stage Codex files.
- The Codex source audit ran and reported no parent/subagent collisions in this holdout.
- Commit reporting separated serialized matches, attempts, nested success, and verified hashes.
- Codex auto-review sessions were rejected from emitted activity rather than topic counts.
- The worker had zero tool-schema failures and correctly omitted a diary.
- Acceptance passed 27/27.

### What didn't work

The worker saved nine SQL files but executed six additional report-bearing ad hoc `--sql` queries. This violated the prompt and skill requirement to save every custom query. The missing queries were alternative-classification and exact tool-call drilldowns. The final evidence remains inspectable in the transcript, but the SQL artifact set is incomplete.

The manifest audit was invoked with the wrong directory level:

```text
find: ‘analysis/pi/active/active’: No such file or directory
find: ‘analysis/codex/active/active’: No such file or directory
```

The calls were piped through `tail` without `pipefail`, so the outer tool call appeared successful. The worker manually counted all 6 Pi and 4 Codex archives in the next turn, preserving the final conclusion. This is a hidden subprocess failure rather than a tool-schema failure.

The first evaluator acceptance invocation failed because `go-minitrace query run --preset tool-failures --output json` produced empty stdout for zero rows rather than `[]`:

```text
json.decoder.JSONDecodeError: Expecting value: line 1 column 1 (char 0)
```

I changed the evaluator to interpret empty stdout as zero rows. The acceptance suite then passed 27/27.

### What I learned

- Revision `58bc1a3` generalizes to a different repository and framework result.
- Required help, direct source-list conversion, source auditing, role classification, and precise commit semantics all changed external worker behavior as intended.
- Tool-level `success = 1` can hide a failed command when shell pipelines omit `pipefail`; evaluators must inspect error text inside successful results.
- The primary skill needs a mechanical rule that every report-bearing query uses `--sql-file`.
- `audit_manifests.sh` needs clearer input semantics or support for a single framework output directory.

### What was tricky to build

The source snapshot had to be difficult enough to test the skill but isolated from later answers. The selected set included a long-lived implementation session whose recorded cwd did not name go-go-goja, a parallel Go 1.26.5 upgrade in pinocchio, three Codex auto-review sessions, and unrelated RAG/vault sessions. The worker could derive the answer only by combining repository signatures, emitted operations, and Git verification.

The second challenge was distinguishing observed tool success from command success. The manifest-audit tool call was normalized as successful because `tail` returned zero. Reading the result text exposed the failed `find`. The evaluator now records one hidden subprocess failure in addition to zero tool-schema failures.

### What warrants a second pair of eyes

- Whether the 42/45 rubric weights reproducibility and hidden failures appropriately.
- Whether all six ad hoc queries materially affected the report and should count equally.
- Whether zero-row JSON output should be fixed in go-minitrace rather than normalized by evaluators.
- Whether the same bounded snapshot should be used for a baseline arm before changing the skill again.

### What should be done in the future

- Run a baseline arm against the same bounded snapshot.
- Fix or clarify `audit_manifests.sh` and prohibit report-bearing `--sql` calls.
- Preserve full help output rather than truncating it with `head`.
- Add hidden-error scanning to the generic evaluator.

### Code review instructions

- Start with the worker report and verify the two full hashes against go-go-goja.
- Read the evaluator's “Confirmed improvements” and “Remaining defects” sections.
- Convert the worker session under `/tmp/pi-skill-holdout-goja-pr95-v1/sessions/` and inspect turn 29 for the masked manifest-audit failure.
- Validate the local run with `/tmp/pi-skill-holdout-goja-pr95-v1/acceptance.py`.

### Technical details

The run took 524.5 seconds, produced 64 turns and 63 tool calls, saved nine SQL files and seven JSON results, and generated no streaming-delta artifact. First structured discovery occurred at 136.2 seconds, first normalized query at 168.0 seconds, and first repository hash verification at 242.3 seconds.

## Step 6: Preserve the experiment as Markdown ticket documentation

I stored the holdout as a readable experiment package under the ticket's `experiments/` folder. After initially preparing a complete archive in response to the first storage request, the user clarified that only the Markdown material should be kept. I removed the archive and data copies before staging anything and retained four managed documents.

The result is intentionally documentation-only: overview, worker prompt, worker report, and evaluator report. The local raw run remains under `/tmp` for immediate inspection, while the ticket records the experiment design, result, evidence narrative, process findings, and promotion decision.

### Prompt Context

**User prompt (verbatim):** "store the whole experiment run and the evaluation and all that in the ticket under an experiments/ folder, so we can keep track of your work in the future"

**Follow-up user prompt (verbatim):** "no, just the md stuff you wrote"

**Assistant interpretation:** Preserve the experiment's Markdown documentation under the ticket's `experiments/` folder, but do not commit raw sessions, source snapshots, converted archives, or binary bundles.

**Inferred user intent:** Keep a durable, human-readable project record without bloating the repository with experimental data.

### What I did

- Created `experiments/01-goja-pr95-review-hardening-skill-holdout/`.
- Added:
  - `01-experiment-overview.md`;
  - `02-worker-prompt.md`;
  - `03-worker-report.md`;
  - `04-evaluation.md`.
- Added valid docmgr frontmatter to each document.
- Recorded local raw-run paths and the documentation-only storage decision in the overview.
- Validated all four frontmatter blocks and reran `docmgr doctor`.

### Why

- Future work needs the experimental question, exact prompt, worker conclusion, evaluator findings, and promotion decision more than it needs 136 MB of copied session and archive data in Git.
- Managed Markdown remains searchable and reviewable through docmgr.
- The raw run can be regenerated or inspected locally while it remains available.

### What worked

- All four documents pass frontmatter validation.
- `docmgr doctor --ticket RESEARCHCTL-012 --stale-after 30` passes cleanly.
- The overview explains the bounded source design, run identity, correct result, confirmed improvements, remaining defects, and next arm.

### What didn't work

I initially created a 31 MB compressed archive containing the complete 136 MB run after the first storage instruction. The follow-up clarified that only Markdown should be committed. I deleted the archive and quick-view data directory before staging. No binary experiment artifact was committed.

### What I learned

- “Keep track of the experiment” means durable narrative and evaluation documents here, not raw-data retention in the ticket repository.
- Experiment folders under docmgr should contain numerically prefixed managed Markdown documents with frontmatter.

### What was tricky to build

The worker prompt and reports were originally plain Markdown artifacts. Under a docmgr ticket, every `.md` file is validated as a managed document. I preserved their bodies and added ticket metadata so they remain readable as experiment documents rather than hiding them in an archive or changing their extension.

### What warrants a second pair of eyes

- Whether the worker report should remain verbatim except for frontmatter or receive an appended correction section in future runs.
- Whether `/tmp` raw-run retention is sufficient or needs a separate non-Git artifact store.

### What should be done in the future

- Use the same four-document experiment shape for baseline and diary-assisted arms.
- Link future comparisons from the experiment overview.
- Decide separately whether raw artifacts need object storage or a researchctl artifact catalog.

### Code review instructions

- Read `01-experiment-overview.md` first.
- Compare `02-worker-prompt.md` with `03-worker-report.md` for contract adherence.
- Use `04-evaluation.md` for process metrics, defects, score, and promotion decision.
- Run `docmgr doctor --ticket RESEARCHCTL-012 --stale-after 30`.

### Technical details

The committed experiment package is Markdown-only. The complete local run remains at `/tmp/pi-skill-holdout-goja-pr95-v1` and is approximately 136 MB, including bounded source snapshots and rebuildable normalized archives.

## Step 7: Revise the laboratory architecture and replace the phase plan

A fresh review agreed with the graph/ledger and domain-adapter direction but found that the original design was too infrastructure-first and left identity, retries, offline import, structured metrics, project identity, and JavaScript privilege boundaries unresolved. I revised the architecture around core-owned execution identity, project-local storage, scientific runs plus operational attempts, verified artifacts, separate execution-spec/run-export/live-stream contracts, and a codesign-derived offline import walking skeleton.

The follow-up clarification that codesign and RAG were prototypes removed the need for compatibility shims or legacy identity preservation. The new plan treats both systems as evidence sources that may be remodelled or deleted, expands Phases 0–8 into 183 stable-ID tasks, and makes each phase exit gate describe an observable end-to-end capability.

### Prompt Context

**User prompt (verbatim):** "ok, update the design, update the phases and for each phase add detailed tasks so we can keep a precise overview of where we are at."

**Follow-up user prompt (verbatim):** "also, codesign was just a prototype, it's not something we necessarily need to preserve, nor is RAG. We can still manipulate and modify these to make a more coherent ecosystem, if that influences things."

**Assistant interpretation:** Revise RESEARCHCTL-012 using the fresh architecture critique, remove accidental compatibility constraints, replace the horizontal phase plan with walking-skeleton phases, and create a detailed task ledger that precisely exposes current and future status.

**Inferred user intent:** Make the ticket an operational source of truth for building a coherent laboratory from first principles rather than preserving prototype accidents, with enough task granularity to resume, delegate, and review each phase confidently.

### What I did

- Read the complete 1,209-line original design, complete 713-line diary, ticket index, changelog, and current task list.
- Rechecked concrete source evidence in:
  - `pkg/research/spec/types.go`;
  - `cmd/researchctl/cmds/experiment.go`;
  - `pkg/research/experimentrun/bridge.go`;
  - `pkg/codesign/artifacts/manifest.go`;
  - `pkg/codesign/registry/types.go`;
  - `pkg/codesign/metrics/metrics.go`;
  - RAG immutable-spec/run/catalog code;
  - installed devctl v2 protocol documentation.
- Rewrote the design contracts for:
  - identity-bearing execution specifications versus presentation records;
  - pure domain canonicalizers and core-owned hashes;
  - stable project identity;
  - project-local SQLite ownership;
  - runs versus attempts;
  - structured JSON metrics;
  - verified file/directory/catalog artifacts;
  - self-contained idempotent run exports;
  - devctl-style NDJSON framing with laboratory-specific semantics;
  - pure `researchctl` versus privileged `researchctl/lab` JavaScript modules.
- Added twelve decision records, including the accepted decision that prototypes do not constrain the target.
- Replaced the old horizontal implementation plan with nine walking-skeleton phases, each containing status, detailed tasks, and an observable exit criterion.
- Rewrote `tasks.md` as the authoritative progress view and ran:

```bash
docmgr task migrate --ticket RESEARCHCTL-012
```

- Preserved existing phase exit IDs and cross-cutting task IDs, while docmgr stamped 169 new stable task IDs.
- Updated `index.md` to reflect the revised architecture, prototype policy, and current Phase 0 status.
- Validated the index, design, and diary frontmatter and ran `git diff --check`.
- Dry-ran and uploaded a new four-document reMarkable bundle named `RESEARCHCTL-012 Revised Laboratory Architecture` without overwriting the earlier review PDF.

### Why

- Building specification, ledger, manifest, and JavaScript layers horizontally before exercising a real domain would make abstraction errors expensive.
- The original scalar metric columns could not preserve current codesign map-valued metrics, demonstrating that prototype evidence must pressure-test the generic model even when compatibility is not required.
- A self-contained offline import slice proves identity, persistence, artifact verification, graph linking, and querying before process supervision adds failure modes.
- Separating run from attempt is necessary to represent launch failures and retries already observed in the agent-evaluation fixture.
- Pure and privileged JavaScript modules make side-effect authority structural rather than relying only on runtime booleans.

### What worked

- The design now consistently distinguishes graph experiments, execution specifications, scientific runs, operational attempts, observations, run exports, and reviews.
- The user clarification allowed removal of compatibility windows, legacy identity mapping, parity gates, and inactive-shim planning.
- `docmgr task migrate` stamped all new checklist items successfully.
- Task reporting now shows 179 open and 4 complete tasks, including explicit Phase 0 evidence already finished.
- Frontmatter validation passed for the index, design, and diary.
- `git diff --check` passed.
- `docmgr doctor --ticket RESEARCHCTL-012 --stale-after 30` returned `✅ All checks passed`.
- The reMarkable upload returned `OK: uploaded RESEARCHCTL-012 Revised Laboratory Architecture.pdf -> /ai/2026/07/15/RESEARCHCTL-012`.

### What didn't work

During the preceding fresh review, my first repository commands used `ttmp/...` relative to the workspace parent instead of the nested `researchctl/` repository. They failed with:

```text
wc: ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/design-doc/01-cross-purpose-research-laboratory-architecture-and-implementation-guide.md: No such file or directory
fatal: not a git repository (or any of the parent directories): .git
```

I corrected subsequent shell commands with `cd researchctl` and file reads with the `researchctl/` prefix. No design files were changed by the failed commands.

The first final `git diff --check` found an extra blank line appended by the changelog command:

```text
ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/changelog.md:55: new blank line at EOF.
```

I removed it and reran successfully. The later changelog entry for reMarkable delivery appended the same extra EOF blank and produced the same message at line 65. I removed that blank as well. The final `git diff --check` and `docmgr doctor` passed after both corrections.

### What I learned

- Prototype freedom materially improves the design: legacy IDs and commands no longer distort core identity or rollout decisions.
- Codesign remains valuable because its object-valued metrics expose a real generic-schema requirement, not because its API deserves preservation.
- RAG remains valuable for lineage and append-only invariants, not as a package or table template.
- A completed run export must embed canonical execution identity bytes; an ID/fingerprint reference alone cannot support import into an empty ledger.
- SQLite triggers provide application-enforced append-only behavior, not tamper-proof evidence.
- Security belongs in the external-runner phase and JavaScript capability structure, not in a final hardening pass.

### What was tricky to build

The hardest part was replacing compatibility-oriented language without discarding useful prototype evidence. A clean cutover does not mean ignoring existing behavior: structured metrics, RAG lineage, write-once summaries, launch failures, and source-isolation artifacts still shape the target. The revised design therefore characterizes prototypes, writes new target-schema fixtures from them, and then permits deletion of obsolete code.

The task ledger also had to remain precise without losing continuity. Existing phase IDs were retained as new phase exit gates, existing experiment and cross-cutting task IDs were preserved, and every new atomic task received a stable docmgr ID. This gives future updates a durable target even though the phase content changed materially.

### What warrants a second pair of eyes

- The exact canonical JSON and identity-byte rules before they become published contracts.
- Whether project-local SQLite is the right v1 default for every intended workflow.
- Whether run/attempt separation is sufficient or also needs run groups for sweeps.
- The boundary for reusing or extracting devctl v2 framing code.
- The directory tree-manifest and external-catalog trust model.
- Whether 183 tasks are at the right granularity or some validation tasks should be grouped after Phase 0.

### What should be done in the future

- Complete Phase 0 decision review and check in schema fixtures before production code.
- Characterize one codesign run with object metrics and one RAG lineage/run example.
- Resolve the devctl framing reuse task before external-runner implementation.
- Do not add compatibility shims unless a concrete deployment requirement is approved later.

### Code review instructions

- Start with the revised executive summary and terms in `design-doc/01-cross-purpose-research-laboratory-architecture-and-implementation-guide.md`.
- Review all decision records before reviewing SQL or API sketches.
- Review the Phase 0–2 sequence to confirm that the offline import walking skeleton proves the right boundaries.
- Compare each design phase with the matching section in `tasks.md`; phase exit IDs are the durable top-level checkpoints.
- Validate with:

```bash
docmgr task list --ticket RESEARCHCTL-012
docmgr validate frontmatter --doc ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/index.md --suggest-fixes
docmgr validate frontmatter --doc ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/design-doc/01-cross-purpose-research-laboratory-architecture-and-implementation-guide.md --suggest-fixes
docmgr validate frontmatter --doc ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/reference/01-investigation-diary.md --suggest-fixes
docmgr doctor --ticket RESEARCHCTL-012 --stale-after 30
git diff --check
```

### Technical details

The revised design is 1,451 lines. The task ledger contains 183 tasks: four completed evidence/review tasks and 179 open implementation/decision tasks. Phase 0 is in progress; Phases 1–8 are not started. The first implementation exit is an idempotent offline import of a self-contained codesign-derived run export into a project-local ledger.

The revised review bundle is `RESEARCHCTL-012 Revised Laboratory Architecture.pdf` under `/ai/2026/07/15/RESEARCHCTL-012`.

## Step 8: Complete Phase 0 in one pass

Phase 0 moved from a reviewed proposal to a frozen, executable contract. I resolved every open architecture question, accepted all twelve decision records, wrote a normative contract reference, and checked in schemas, identity vectors, policy fixtures, protocol frames, and concrete codesign/RAG characterizations. The fixtures deliberately encode hard cases the implementation must preserve: object-valued metrics, a failed launch followed by a successful retry, producer versus ledger sequencing, verified artifacts, and candidate RAG judgments.

The phase now has one acceptance command rather than relying on prose review. It validates all fixture checksums and JSON schemas, recomputes the execution identity and export/tree digests, exercises positive and rejection canonicalization vectors, verifies artifact bytes and lifecycle consistency, checks runner/SQLite policy, parses protocol frames, and refuses to pass while any Phase 0 task or decision remains open.

### Prompt Context

**User prompt (verbatim):** "ok, that might be too much, but whatever, let's move on and do it."

**Follow-up user prompt (verbatim):** "work steadfastly do all phase 0 in one go"

**Assistant interpretation:** Complete every Phase 0 decision and artifact now, validate the full contract package, mark the phase complete, and leave Phase 1 ready for implementation without asking for incremental approvals.

**Inferred user intent:** Stop expanding the plan and turn the foundational architecture into a concrete, testable baseline from which implementation can proceed immediately.

**Commit (contracts):** `7d834bfd89ac07f61aae971fa38ad4046e3320c6` — "docs: freeze research laboratory phase 0 contracts"

### What I did

- Inspected current researchctl graph validation, JavaScript builders, codesign manifests, structured metrics, and existing run artifacts.
- Queried the live RAG prototype database for specification, run, summary, artifact, and evaluation-dataset evidence.
- Inspected devctl's public `pkg/protocol` and `pkg/runtime` implementations rather than relying only on help text.
- Created `reference/02-phase-0-contract-freeze.md` and froze:
  - project schema v2 and `PRJ-*` identity syntax;
  - RFC 8785/JCS plus NFC, scalar-Unicode, and safe-integer restrictions;
  - pure versioned domain canonicalizers;
  - run/attempt lifecycle, retry, heartbeat, lease, and terminal rules;
  - structured metric kinds and supersession;
  - file, directory-tree, and external-catalog artifact identity;
  - project-local SQLite pragmas and actual read-only behavior;
  - runner allowlists, environment/secret policy, frame/stderr limits, and cancellation;
  - direct devctl v2 protocol-envelope reuse with a researchctl-specific supervisor;
  - deterministic validation versus candidate interpretation boundaries.
- Added frozen JSON Schemas:
  - `fixtures/lab-contracts/v1/execution-spec.schema.json`;
  - `fixtures/lab-contracts/v1/run-export.schema.json`.
- Added a self-contained codesign execution specification and two-attempt run export with:
  - failed launch attempt;
  - successful retry;
  - scalar `latency_p95` metric;
  - object `tasks_by_device` metric;
  - verified run-spec artifact;
  - core and producer sequence/timestamp examples.
- Added JCS positive/rejection vectors, a directory tree manifest, SQLite/runner policies, devctl v2 lab frames, expected digests, and checksums.
- Added codesign and RAG characterization fixtures that explicitly list retained invariants and discarded prototype details.
- Added three ticket scripts:
  - `scripts/01-jcs.mjs`;
  - `scripts/02-validate-phase0-contracts.py`;
  - `scripts/03-phase0-acceptance.sh`.
- Marked all eighteen open Phase 0 tasks and the phase exit gate complete.
- Committed the frozen contract package as `7d834bfd89ac07f61aae971fa38ad4046e3320c6`.
- Ran:

```bash
ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/scripts/03-phase0-acceptance.sh
```

### Why

- Phase 1 needs exact bytes and failure semantics, not another layer of architecture prose.
- JCS test vectors prevent Go and JavaScript builders from silently producing different identities later.
- A run export with both launch failure and retry proves the run/attempt distinction before SQLite code exists.
- Codesign's map metric and RAG's nested metric/lineage structures ensure the core is genuinely cross-domain.
- Direct protocol-package reuse avoids duplicating devctl framing, while rejecting unmodified runtime reuse keeps laboratory security requirements explicit.
- Checksummed fixtures make later contract drift visible and intentional.

### What worked

- Both schemas validated through Python `jsonschema` Draft 2020-12 validation.
- The frozen execution ID is:

```text
sha256:d273fcce1dfa8e4481f83b021b2334b55803f797d57ede8e237c09ed86ccc653
```

- The frozen run-export digest is:

```text
sha256:ecfb46ed3fecbd0259d47b57a9959fbbcb6cc56d787aea933717ea63f816699b
```

- The frozen tree-manifest digest is:

```text
sha256:5a03bcfbd8f39987aefc5e9c64bb6e5f0e8fc9ab5752d71530dd34654d8567c0
```

- Four positive canonicalization vectors and three rejection vectors passed.
- All fifteen fixture checksums passed.
- Lifecycle validation confirmed two ordered attempts, contiguous ledger event sequences, a selected successful attempt, two value-kind-correct metrics, and verified artifact bytes.
- The acceptance script returned `OK: Phase 0 acceptance passed`.
- Ticket status now reports 22 complete and 161 open tasks; Phase 1 is the next unchecked phase.
- The new reMarkable review bundle uploaded successfully as `RESEARCHCTL-012 Phase 0 Contract Freeze.pdf` under `/ai/2026/07/15/RESEARCHCTL-012`.

### What didn't work

Two initial reads guessed filenames that do not exist:

```text
ENOENT: no such file or directory, access '/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/validate/validate.go'
ENOENT: no such file or directory, access '/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/researchctl/typescript.go'
```

I used `rg --files` and read the actual files `pkg/research/validate/structural.go` and `pkg/gojamodules/researchctl/module.go`.

The first checksum-generation command attempted to chmod the acceptance script from the fixture directory using an incorrect relative `../../scripts` path. It redirected the error and used `|| true`, so the mistake was hidden. I corrected permissions explicitly from the repository root and verified all three scripts with `stat`.

As in the preceding documentation step, `docmgr changelog update` appended an extra EOF blank line. Final verification reported:

```text
ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/changelog.md:77: new blank line at EOF.
```

I removed the extra line and reran `git diff --check`. The later delivery changelog update repeated the same behavior at line 87; I removed that EOF blank before the final commit as well.

### What I learned

- `devctl/pkg/protocol` is a small reusable envelope package, while `devctl/pkg/runtime` currently merges the full host environment and lacks laboratory frame-size and evidence checks. Reusing the first but not the second is the coherent v1 boundary.
- Existing RAG data confirms that nested metrics, storage maps, immutable lineage, and candidate judgments all need distinct representation; a scalar metric table would not work.
- The RAG evaluation dataset in the inspected database is still `candidate`, so the frozen contract permits it only for explicitly exploratory arms.
- Execution identity must reject unsafe integers and non-NFC/unpaired-surrogate strings to remain cross-language deterministic.
- A source manifest ID alone is insufficient for offline import; the run export must embed the full canonical execution identity.

### What was tricky to build

The central difficulty was making canonicalization concrete without implementing Phase 1 prematurely. The fixture helper follows JCS's ECMAScript serialization and UTF-16 key order while enforcing additional NFC, scalar-Unicode, and safe-integer constraints. Positive vectors prove stable bytes; rejection vectors prove that values likely to diverge across Go and JavaScript fail before hashing.

The second sharp edge was keeping prototype evidence useful without turning it into compatibility. The codesign and RAG characterization files preserve observed IDs and hashes as provenance but explicitly classify each behavior as retained or discarded. The target run export is newly authored against the frozen schema rather than a renamed legacy manifest.

### What warrants a second pair of eyes

- The project-ID regex and hard schema-v2 cutover before Phase 1 updates every fixture.
- Direct dependency on `devctl/pkg/protocol` versus extracting it into a smaller shared module later.
- JCS implementation parity when the Go implementation is added.
- The 15-second heartbeat and 60-second abandonment lease defaults.
- Catalog-only artifact identity and the exploratory exception for candidate RAG datasets.
- Whether the run-export schema should add more conditional JSON Schema checks for metric `valueKind`; the acceptance script enforces them now.

### What should be done in the future

- Begin Phase 1 with project schema v2 and use the frozen fixtures directly.
- Implement Go canonicalization against every positive and rejection vector before adding persistence.
- Do not change frozen fields or digests without updating the contract reference, schemas, expected identities, checksums, diary, and changelog together.

### Code review instructions

- Start with `reference/02-phase-0-contract-freeze.md`.
- Review `execution-spec.schema.json`, then `execution-spec.codesign.json` and `expected-identities.json`.
- Review `run-export.schema.json`, then the failed/successful attempts in `run-export.codesign.json`.
- Compare `codesign-characterization.json` and `rag-characterization.json` to their cited prototype evidence.
- Review `devctl/pkg/protocol/types.go` before approving the framing decision.
- Validate from the researchctl root:

```bash
ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/scripts/03-phase0-acceptance.sh
docmgr task list --ticket RESEARCHCTL-012
docmgr doctor --ticket RESEARCHCTL-012 --stale-after 30
git diff --check
```

### Technical details

Phase 0 adds two schemas, ten other data/policy/characterization files plus three artifact payloads, three executable validation scripts, and one normative reference document. The fixture package is protected by fifteen SHA-256 checksum entries. All twelve design decisions are accepted, all Phase 0 tasks are checked, and Phase 1 starts at task `y35d` (add stable project ID to Go graph types and schema constants).

Delivery: `/ai/2026/07/15/RESEARCHCTL-012/RESEARCHCTL-012 Phase 0 Contract Freeze.pdf`.

## Step 9: Implement and close the Phase 1 offline-import walking skeleton

Phase 1 turned the frozen contract into the first production walking skeleton. Project files now use schema v2 with stable authored `PRJ-*` IDs, `pkg/lab` computes the frozen canonical identities and validates strict run exports, and `internal/labsqlite` owns explicit migrations, append-only storage, verified imports, and read models.

The complete codesign-derived fixture now imports through `researchctl experiment import-run`, links to a real graph experiment, queries back with the same canonical export digest, and reimports without writing. Dry runs report exact row counts, artifact checks, warnings, and conflicts; real imports execute in one immediate transaction and roll back on a late observation failure.

### Prompt Context

**User prompt (verbatim):** "Continue the previously planned Phase 1 implementation for `researchctl`."

**Assistant interpretation:** Implement all Phase 1 project-schema, contract, SQLite, artifact-verification, import, query, and validation tasks against the frozen Phase 0 fixtures, then validate and record the phase exit.

**Inferred user intent:** Move steadfastly from frozen design into a usable, tested project-local ledger without adding compatibility shims or expanding the plan.

**Commit (code):** `cbab642cc8809dd44302f4e9fd28d015ebdbf5c3` — "feat: add laboratory offline import walking skeleton"

### What I did

- Cut the research graph to schema v2 and added required project IDs to Go types, validation, YAML fixtures, JS builders, TypeScript declarations, docs, examples, workbench presets, and status output.
- Added `pkg/lab` contracts for execution identities, specifications, runs, attempts, events, artifacts, structured metrics, traces, summaries, artifact trees, and import plans.
- Implemented JCS-compatible canonical JSON with UTF-16 key ordering, NFC/scalar-Unicode checks, safe-integer rejection, duplicate-key detection, and frozen SHA-256 identity/digest tests.
- Added strict versioned decoders and semantic validators for the execution and run-export contracts.
- Added workspace-bounded file and artifact-tree verification with traversal, symlink escape, hard-link, digest, and size checks.
- Added `internal/labsqlite` migration registry, metadata ownership, SQLite policy, all Phase 1 tables/indexes/constraints, and append-only update/delete triggers.
- Added `lab init`, `lab migrate`, `lab status`, `lab runs list`, `lab runs show`, and `experiment import-run` commands.
- Added dry-run/conflict planning, graph-link checks, immediate transactional import, export-identity conflict detection, exact idempotent reuse, and read-back reconstruction.
- Added tests for fixture identity parity, strict decoding, migration dry runs, no-mutation read-only opens, structured-metric round trips, rollback after a deliberately rejected late metric, project/experiment mismatch, artifact failures, and CLI end-to-end behavior.
- Marked all 30 Phase 1 tasks, including the exit gate, complete.

### Why

- A narrow offline import proves identity, custody checks, storage, graph linkage, queries, and idempotency before native runner lifecycle and concurrency are introduced in Phase 2.
- The hard schema-v2 cutover establishes project ownership now rather than propagating nullable or inferred project identity.
- Frozen fixture parity prevents the Go implementation from silently redefining the Phase 0 contract.
- Explicit migration and open modes ensure a read-only status/query path cannot create a database, migration, WAL, journal, or parent directory.

### What worked

- The Go execution identity, run-export digest, and artifact-tree digest exactly match all three Phase 0 frozen values.
- The imported run reconstructs to the same canonical digest, including the failed first attempt, successful retry, object-valued `tasks_by_device` metric, trace, and verified artifact.
- Sequential identical imports reuse the existing run and plan zero rows; conflicting bytes under the same external identity are reported and rejected.
- A test trigger rejecting the second metric proves the entire import—including run, attempts, earlier observations, summaries, import identity, and graph link—rolls back.
- `GOWORK=off go test ./... -count=1`, targeted race tests, `go vet`, `golangci-lint`, frontend typecheck/tests, `git diff --check`, and Phase 0 acceptance all pass.

### What didn't work

The first dependency/test command inherited the stale parent workspace version:

```text
go: module ../go-go-goja listed in go.work file requires go >= 1.26.1, but go.work lists go 1.25; to update it:
	go work use
go: module ../glazed listed in go.work file requires go >= 1.26.1, but go.work lists go 1.25; to update it:
	go work use
go: module . listed in go.work file requires go >= 1.26.5, but go.work lists go 1.25; to update it:
	go work use
```

I reran module operations and tests with `GOWORK=off`, matching the repository's Makefile.

The first CLI compile used guessed helper signatures (`writeOutput(command, ...)`, `projectio.Load`, and `validate.Structural`) and failed. Reading `common.go`, `projectio/load.go`, and `validate/structural.go` established the actual APIs: `command.OutOrStdout()`, `LoadProject`, and `ValidateProject`.

The first strict-decoder test showed duplicate keys were accepted:

```text
expected duplicate-key error, got <nil>
```

I made `decodeStrict` read and canonical-validate the complete byte stream before typed decoding.

The first ledger round-trip exposed nil slices:

```text
reconstructed digest sha256:d9e327df4271e2ca3cc69bd5d1edb15d70f39647f77c2193816eef907cec5d33 differs from imported sha256:ecfb46ed3fecbd0259d47b57a9959fbbcb6cc56d787aea933717ea63f816699b
```

The first attempt's empty artifacts, metrics, and traces had reconstructed as `null` rather than `[]`. Initializing all observation slices before querying restored byte-identical canonical export.

The first lint run reported an exhaustive `reflect.Kind` switch and a De Morgan simplification. I enumerated every reflect kind and simplified the filesystem-open condition; the rerun returned `0 issues`.

A read-only policy assertion initially expected `journal_mode=wal`, but an `immutable=1` connection correctly reports `delete`. I moved WAL/NORMAL assertions to a read-write connection and retained foreign-key, busy-timeout, query-only, write-rejection, and sidecar checks on the immutable read-only connection.

### What I learned

- Canonical round trips distinguish absent, `null`, and empty arrays; SQLite reconstruction must preserve contract-level emptiness exactly.
- `immutable=1` is the practical no-sidecar read-only mode for this project-local snapshot path, but it must not be reused later for a concurrently changing database without revisiting visibility semantics.
- Import idempotency requires both external identity and canonical export digest. Matching identity plus different bytes is a conflict, not an update.
- Artifact verification evidence must be exact and complete; the storage API rejects missing, duplicate, failed, or mismatched check sets rather than trusting callers.
- `BEGIN IMMEDIATE` plus an in-transaction identity recheck closes the concurrent identical-import race.

### What was tricky to build

Canonicalization was the sharpest cross-language boundary. Go's JSON encoder is not the identity contract, duplicate keys disappear during ordinary unmarshalling, UTF-16 key ordering differs from byte sorting in edge cases, and ECMAScript number formatting changes at `1e-6`. The implementation tokenizes the original stream, rejects ambiguous values before typed decoding, and runs directly against the frozen vectors and digests.

SQLite immutability required separating authored migrations from scientific rows. Metadata permits future schema-version updates while project ownership and keys remain immutable; all scientific/import/link tables reject update and delete. Read-only opens require an existing file, never call migrations, use query-only immutable mode, and are tested against directory-entry changes.

Atomic import also needed a late failure, not merely preflight rejection. The test installs a trigger that aborts the second metric insert in an otherwise valid new run and verifies every preceding row is absent afterward.

### What warrants a second pair of eyes

- `immutable=1` read visibility if Phase 7 introduces concurrent workbench readers while a writer is active.
- The migration-v1 trigger and composite foreign-key design before future migrations depend on it.
- Whether imported artifact verification should eventually retain both producer verification time and importer verification time as separate fields.
- The intentionally strict sequential attempt/event/artifact/metric ordinal validation.
- Whether Phase 2 should split `internal/labsqlite` write services before adding live observation concurrency.

### What should be done in the future

- Start Phase 2 at task `qq6j` with explicit execute mode and core-assigned run/attempt/event identities.
- Add transactional run/attempt creation and an `ObservationSink` that forbids post-terminal writes.
- Route the codesign reference runner through the ledger only after failed-attempt/retry and artifact-verification semantics pass independently.

### Code review instructions

- Start with `pkg/lab/types.go`, `pkg/lab/canonical.go`, and `pkg/lab/validation.go` for the public contract and frozen identity boundary.
- Review `internal/labsqlite/migrations.go` before `import.go`; verify triggers, uniqueness, project ownership, and transaction ordering.
- Review `cmd/researchctl/cmds/import_run.go` for project/experiment validation and artifact-root selection.
- Use `pkg/lab/lab_test.go`, `internal/labsqlite/store_test.go`, and `TestLaboratoryImportWalkingSkeleton` as executable review guides.
- Validate with:

```bash
GOWORK=off go test ./... -count=1
GOWORK=off go test -race ./pkg/lab ./internal/labsqlite ./cmd/researchctl/cmds -count=1
GOWORK=off go vet ./...
GOWORK=off golangci-lint run
pnpm workbench:typecheck
pnpm workbench:test
ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/scripts/03-phase0-acceptance.sh
```

### Technical details

Phase 1 adds approximately 3,100 implementation/test/documentation lines in 50 files. The default database is `<project>/.researchctl/lab.sqlite`; metadata records schema version 1, project ID, creation time, and identity scheme. Imports use `(source_namespace, external_run_id)` plus the canonical export digest, while graph linkage uses `(project_id, experiment_id, run_id, relation)`.

The next unchecked task is `qq6j`; ticket status is 52 complete and 131 open tasks.

**Commit (documentation):** `ba8e63854c82c9d3d74fc2041ff5c33226856d09` — "docs: record research laboratory phase 1 completion"

**Delivery:** `/ai/2026/07/15/RESEARCHCTL-012/RESEARCHCTL-012 Phase 1 Offline Import.pdf`

## Step 10: Execute native codesign runs through runs, attempts, and the observation sink

Phase 2 turned the import-only ledger into an executing laboratory. Execute mode now owns scientific runs, operational attempts, ledger event sequences, recorded timestamps, terminal summaries, retry, and run selection. Runners receive a narrow `ObservationSink`; they cannot allocate authoritative identities or write directly to SQLite.

The codesign reference path is now native rather than a legacy script-owned artifact flow. A JavaScript file exports one pure codesign specification, the CLI stages its exact bytes as a content-addressed input, and the Go runner records simulator events, scalar/object metrics, traces, and verified project-local artifacts before selecting a successful attempt. A failed launch followed by a successful retry exports and imports byte-identically through an empty database.

### Prompt Context

**User prompt (verbatim):** "do phase 2"

**Assistant interpretation:** Implement every Phase 2 service, runner, lifecycle, CLI, export, and concurrency task in one pass, validate the phase exit, and update the ticket.

**Inferred user intent:** Continue steadfastly from offline import to real laboratory-owned execution without reopening architecture planning or retaining the old CLI persistence model.

**Commit (code):** `602f02563e8143506ca8e4eb2f626962226f1b1c` — "feat: execute codesign runs through laboratory"

### What I did

- Added public execute-mode contracts in `pkg/lab/runtime.go`: open modes, runner/domain contracts, attempt requests, observation inputs, sink methods, execution options/results, and lifecycle errors.
- Extended `internal/labsqlite.Store` with explicit read-only, read-write/import, and execute modes plus the project artifact root.
- Added core ULID assignment for runs and attempts, hash assignment for specifications, atomic replicate/attempt/event/observation allocation, single-active-attempt enforcement, and write-once run closure.
- Implemented `Laboratory` methods for specification persistence, run/attempt creation, event/artifact/metric/trace recording, attempt completion, run selection, and canonical export.
- Preserved producer sequence/timestamp separately from ledger sequence and `recordedAt`.
- Enforced required metric name/value-kind/unit contracts before successful completion and rejected every post-terminal observation or duplicate summary.
- Added execution orchestration for launch failure, runner error/panic, invalid observation, artifact verification failure, timeout, cancellation, missing summary, retry, and final run closure.
- Added a pure codesign JS specification loader and content-addressed program staging.
- Added the in-process codesign reference runner with core run IDs, simulator event ingestion, scalar/object metrics, summary trace, project-local run-spec/event artifacts, and digest/size verification.
- Hard-cut `researchctl experiment run` from script-owned `--out`, `--events`, `--run-id`, `--project-id`, and `--strict` behavior to `--project`, `--database`, `--max-attempts`, and `--timeout` laboratory execution.
- Added `examples/lab/codesign-reference.js` and updated README plus embedded/mirrored codesign documentation.
- Added graph-link details to `lab runs show`.
- Added execution, retry, cancellation, timeout, panic, invalid-observation, artifact-failure, concurrency, terminal-race, required-measure, no-post-terminal-write, and empty-database round-trip tests.
- Marked all 25 Phase 2 tasks and the exit gate complete.

### Why

- The core must own scientific identity and lifecycle authority before adding RAG or external process runners.
- A sink boundary lets domain runners produce observations without bypassing ordering, validation, artifact custody, or terminal-state checks.
- Failed attempts must remain immutable evidence under the same run; retry cannot rewrite or discard operational failure.
- Staging exact program bytes before loading prevents execution identity from naming different source bytes than the code that ran.
- Native CLI execution removes the legacy ability for scripts to choose run IDs or output paths.

### What worked

- A codesign run records an injected launch failure as attempt 1 and succeeds through the real simulator as attempt 2 under the same run.
- Ledger sequences remain contiguous under 48 concurrent event writers while producer sequences remain independently retained.
- Twelve competing attempt completions produce exactly one winner; later event/artifact/metric/trace/summary writes all return `ErrAttemptTerminal`.
- Failed, cancelled, and abandoned attempts can retry when the parent execution context remains active; parent cancellation closes both attempt and run as cancelled.
- Timeouts, runner panics, malformed metrics, missing artifacts, and missing terminal summaries become explicit terminal failed attempts rather than partial open records.
- Native scalar `latency_p95` and object-valued `tasks_by_device` survive canonical export, verified artifact copy, import into an empty database, and byte-identical re-export.
- Full Go tests, targeted race tests, vet, golangci-lint, frontend typecheck/tests, Phase 0 acceptance, and `git diff --check` pass.

### What didn't work

The first ULID implementation assumed a newer API than the pinned `github.com/oklog/ulid` v1 package:

```text
internal/labsqlite/ids.go:5:51: undefined: ulid.Make
internal/labsqlite/ids.go:6:55: undefined: ulid.Make
```

I switched to `ulid.MustNew(ulid.Timestamp(time.Now().UTC()), crypto/rand.Reader)`, which is concurrency-safe and preserves the frozen uppercase Crockford payload.

The first JS loader used `vm.ExportTo` directly on the builder's converted return value. It produced a zero-valued run and validation reported ten issues, beginning with:

```text
codesign run validation failed with 10 issue(s): [{unsupported_schema_version schemaVersion schemaVersion must be 1} {invalid_kind kind kind must be "CodesignRun"} ...]
```

The existing codesign module normalizes through JavaScript JSON. I matched that boundary by calling `JSON.stringify` and decoding the exact JSON-shaped value.

After the CLI hard cutover, the old YAML-rejection test still passed removed `--out` and failed during flag parsing:

```text
expected .js rejection, got Error: unknown flag: --out
```

I updated the test to the new flags and added an explicit pre-open `.js` extension check so malformed input fails before database access.

The first complete validation run failed only because the removed-flag test searched for the substring `--strict`, which also matched the unrelated global `--strict-log-areas` flag. I changed the assertion to match the exact flag token `--strict `; the full rerun passed.

### What I learned

- Completion after cancellation must use a bounded context detached from the cancelled runner context; otherwise the ledger cannot record the cancellation that just occurred.
- Runner return errors and explicit terminal summaries are different signals. Once a summary exists it remains authoritative and cannot be overwritten by a later return path.
- A successful summary needs contract checks at closure, not only per-row validation. Required measures are therefore checked against the persisted specification immediately before summary insertion.
- One active attempt per run makes retry semantics unambiguous while immediate transactions keep attempt indexes and event sequences atomic.
- Direct JavaScript callback devices are runtime-bound prototype behavior. The native reference runner intentionally accepts only specs resolvable by the Go registry.
- Project-local output writes need a write-side path preparer; read-side symlink containment alone is insufficient against pre-planted symlink or hard-link destinations.

### What was tricky to build

The central lifecycle problem was preserving terminal evidence when execution context is no longer usable. Timeout and cancellation cause the runner context to fail exactly when the controller must append the terminal summary and close the run. The executor now uses the runner context only for work, then uses a short `context.WithoutCancel` persistence context for authoritative terminal writes.

Atomic observation allocation required more than unique constraints. Each append starts an immediate transaction, verifies the attempt is still non-terminal, allocates `MAX(ordinal)+1` or `MAX(sequence)+1`, and inserts before releasing the write lock. Completion follows the same lock and check, so concurrent append/completion races cannot write after the winning summary.

Program identity also had a TOCTOU edge. Loading the original file and staging it afterward could hash bytes different from those executed. The CLI now stages once, resolves the content-addressed copy under the artifact root, and loads that exact file.

### What warrants a second pair of eyes

- The 560-line initial execution service split before Phase 3 adds another domain adapter.
- Use of `context.WithoutCancel` with a five-second terminal-write bound and unbounded run close/export calls.
- Whether future execution specs need explicit required-output artifact definitions rather than relying on runner completion order.
- The choice to recover in-process runner panics into failed attempts.
- Native helper-module/source bundling: Phase 2 deliberately supports one self-contained JS specification; imported helper closure needs a later manifest contract.
- `immutable=1` read visibility if future workbench readers run concurrently with writers.

### What should be done in the future

- Begin Phase 3 at task `3pmi` by aligning the parent workspace Go version.
- Define remodelled RAG artifact ownership and a domain payload against `ExecutionIdentity` without copying prototype database columns.
- Implement the RAG canonicalizer, lineage validator, and runner through the same sink before deleting prototype RAG services.

### Code review instructions

- Start with `pkg/lab/runtime.go` for authority boundaries, then `internal/labsqlite/execution.go` for transactional invariants and `execute.go` for orchestration.
- Review `pkg/codesign/labrunner/runner.go` and `experimentjs/spec_loader.go` for the prototype hard cutover.
- Treat `internal/labsqlite/execution_test.go` as the executable lifecycle specification; focus on retry, concurrent allocation/completion, post-terminal rejection, cancellation, and round-trip tests.
- Review `cmd/researchctl/cmds/experiment.go` to confirm scripts no longer own run IDs or artifact roots.
- Validate with:

```bash
pnpm workbench:typecheck
pnpm workbench:test
GOWORK=off go test ./... -count=1
GOWORK=off go test -race ./pkg/lab ./internal/labsqlite ./pkg/codesign/labrunner ./pkg/codesign/experimentjs ./cmd/researchctl/cmds -count=1
GOWORK=off go vet ./...
GOWORK=off golangci-lint run
ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/scripts/03-phase0-acceptance.sh
```

### Technical details

Phase 2 adds roughly 2,100 implementation/test/documentation lines across 25 files. The native run writes program input under `.researchctl/artifacts/inputs/<sha256>/experiment.js` and attempt outputs beneath `.researchctl/artifacts/runs/<run>/<attempt>/`. Database schema v1 already contained the required run, attempt, observation, summary, and link tables, so no schema migration was needed.

Ticket status is 77 complete and 106 open tasks. The next unchecked task is `3pmi`.

**Commit (documentation):** `3f4c04973734bc6bf36e5a8312e9955d9f538456` — "docs: record research laboratory phase 2 completion"

**Delivery:** `/ai/2026/07/15/RESEARCHCTL-012/RESEARCHCTL-012 Phase 2 Native Execution.pdf`
