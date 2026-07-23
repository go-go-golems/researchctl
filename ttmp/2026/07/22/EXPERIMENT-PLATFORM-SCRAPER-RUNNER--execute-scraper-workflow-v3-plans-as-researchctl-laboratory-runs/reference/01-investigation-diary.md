---
Title: Investigation diary
Ticket: EXPERIMENT-PLATFORM-SCRAPER-RUNNER
Status: active
Topics:
    - researchctl
    - experiments
    - architecture
    - implementation-guide
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://cmd/researchctl/doc/scraper-workflow-runner.md
      Note: Researchctl operator guide (commit eb5ca64)
    - Path: repo://examples/lab/scraper-workflow-plan.js
      Note: Two-case two-replicate acceptance plan (commit e9fd199)
    - Path: repo://pkg/lab/processrunner/runner.go
      Note: Graceful child interruption (commit e9fd199)
    - Path: repo://ttmp/2026/07/22/EXPERIMENT-PLATFORM-SCRAPER-RUNNER--execute-scraper-workflow-v3-plans-as-researchctl-laboratory-runs/scripts/01-smoke-scraper-workflow-runner.sh
      Note: Cross-repository crash retry resume and timeout smoke
    - Path: ws://scraper/cmd/scraper-workflow-runner/main_test.go
      Note: Strict host configuration validation (commit 55c3ecd)
    - Path: ws://scraper/pkg/doc/topics/scraper-researchctl-runner.md
      Note: Scraper operator guide (commit d0da880)
    - Path: ws://scraper/pkg/researchrunner/runner.go
      Note: Strict bridge and observation projection (commit 917e5b6)
    - Path: ws://scraper/pkg/taskpackages/researchfixture/package.go
      Note: Deterministic retry and failed-operation package (commit 917e5b6)
ExternalSources: []
Summary: ""
LastUpdated: 2026-07-22T19:25:20.556843564-04:00
WhatFor: ""
WhenToUse: ""
---



# Investigation diary

## Goal

Record the evidence and decisions used to create the intern-facing design for **EXPERIMENT-PLATFORM-SCRAPER-RUNNER** and place it in the wider experiment-platform convergence program.

## Step 1: Establish the ticket and implementation guide

This step created the ticket as a focused child of the multi-repository convergence program. The guide explains the existing systems, proposed contracts, pseudocode, diagrams, implementation phases, tests, deletion rules, and neighboring tickets so an intern can begin without reconstructing the architecture from Git history.

No production code was changed. The architecture is proposed work; current files are referenced as evidence and implementation entry points.

### Prompt Context

**User prompt (verbatim):** "Create all the tickets with docmgr, then for each ticket, Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable.


That way we will have everything. Have all the tickets reference each other so that if someone stumbles upon one ticket, they'll know what this is all about."

**Assistant interpretation:** Create the umbrella and all directed tickets, write self-contained technical guides, cross-link them, validate docmgr state, and publish the complete set to reMarkable.

**Inferred user intent:** Preserve a coherent program plan before more ad-hoc implementation occurs, while making every workstream independently discoverable and approachable by a new engineer.

### What I did
- Created `EXPERIMENT-PLATFORM-SCRAPER-RUNNER` with docmgr in the researchctl repository.
- Added a long-term design/implementation guide and this diary.
- Mapped the ticket to all nine sibling/program tickets.
- Grounded the guide in current repository packages and public contracts.

### Why
- The convergence crosses repository boundaries and needs explicit ownership and sequencing.
- Standalone guides reduce the chance that an implementer recreates generic functionality in a workload package.

### What worked
- Existing greenfield contracts provided concrete API and file anchors.
- The ticket scope could be expressed as one independently testable capability: Generic Researchctl-to-Scraper runner vertical slice.

### What didn't work
- N/A. No implementation or runtime validation was attempted in this documentation-only step.

### What I learned
- The repositories are closer to the target internally than the prior TTC path suggested; the largest deficit is the canonical integration route.

### What was tricky to build
- The guides must be self-contained without duplicating ownership. This was handled by giving each ticket one primary capability, linking the complete program map, and making predecessor/successor relationships explicit.

### What warrants a second pair of eyes
- Public schema names, package deletion lists, and the exact boundary between RAG factor expansion and Researchctl scheduling should be reviewed before implementation.

### What should be done in the future
- Review and accept the design, then implement phases in dependency order with the ticket's acceptance tests.

### Code review instructions
- Begin with the ticket's `design-doc/` guide and its “Program context” section.
- Validate documentation with `docmgr doctor --ticket EXPERIMENT-PLATFORM-SCRAPER-RUNNER --stale-after 30`.

### Technical details
- Program umbrella: `EXPERIMENT-PLATFORM-CONVERGENCE`.
- Ticket responsibility: Generic Researchctl-to-Scraper runner vertical slice.

## Step 2: Rewrite the briefs as textbook-style intern guides

The first drafts were structurally correct but too compressed. They named responsibilities and implementation phases without spending enough time teaching the foundational concepts, tracing real code, or showing how an intern would validate each claim. This revision expanded every guide into a teaching document rather than leaving it as an architecture summary.

The revised guides now introduce the domain vocabulary before APIs, walk through current source packages, show concrete identity and failure traces, provide pseudocode and data structures, explain common mistakes, and end with onboarding exercises. The ticket-research workflow remains responsible for evidence, bookkeeping, validation, and reMarkable publication; the textbook-authoring style governs the prose.

### Prompt Context

**User prompt (verbatim):** "these guides are much too concise / terse. Read the skill on writing guides for interns, and update them."

**User prompt (verbatim):** "write in a textbook authoring style as well"

**User prompt (verbatim):** "it's ticket-research-docmgr-remarkable skill"

**Assistant interpretation:** Replace concise RFC-style briefs with long-form, foundational, intern-oriented teaching guides while continuing to follow the ticket research, docmgr, diary, validation, and publication workflow.

**Inferred user intent:** Ensure the ticket set can genuinely onboard implementers without relying on the prior conversation or requiring them to rediscover the systems.

### What I did
- Loaded the full-blown intern research/design and textbook-authoring guidance, while retaining the pinned ticket-research workflow as the delivery contract.
- Expanded conceptual foundations, code tours, worked traces, API references, implementation routes, debugging guidance, common mistakes, and onboarding checklists.
- Preserved program navigation in every ticket.

### Why
- A list of recommendations does not teach the invariants that an implementer must preserve.
- The program spans three repositories and several identity/lifecycle layers; foundational explanation is required before implementation advice.

### What worked
- Existing canonical contracts and integration tests provide concrete teaching anchors.
- Textbook-style worked flows make responsibility boundaries easier to evaluate than responsibility tables alone.

### What didn't work
- The initial drafts were approximately architecture-brief length and did not meet the requested exhaustive intern-guide standard.

### What I learned
- Each guide needs both a local implementation path and the complete cross-program context; either one alone is insufficient.

### What was tricky to build
- Expansion had to add depth without duplicating ownership or introducing analogies. The solution was to teach using exact identities, state transitions, source files, schemas, and failure windows.

### What warrants a second pair of eyes
- Review whether each guide provides enough real source-level orientation for an intern and whether proposed package names should be accepted before implementation.

### What should be done in the future
- Review the expanded guides, then implement in dependency order. Add experiments to each ticket as its implementation starts.

### Code review instructions
- Read the technology-primer and guided-source-tour sections before reviewing proposed APIs.
- Check that all bullet points are complete technical statements and diagrams preserve actual system boundaries.

### Technical details
- Style: foundational prose, concrete examples, no analogies, precise diagrams, worked traces, and executable validation routes.

## Step 3: Validate and publish the program guide bundle

The ticket passed docmgr validation and its guide was included in the ordered ten-document program bundle. The dry run confirmed document ordering and destination; the real upload completed successfully.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Complete ticket bookkeeping and deliver all guides as one navigable PDF.

**Inferred user intent:** Make the complete program available as a durable reading package rather than scattered repository files.

### What I did
- Ran `docmgr doctor --ticket <ticket> --stale-after 30`.
- Performed a reMarkable bundle dry run with all ten guides in dependency order.
- Uploaded `Scriptable Experiment Platform Intern Guides` to `/ai/2026/07/22/EXPERIMENT-PLATFORM-CONVERGENCE`.

### Why
- A single bundle provides a table of contents across repository boundaries.

### What worked
- All ticket doctor checks passed and the upload reported success.

### What didn't work
- N/A.

### What I learned
- Cross-repository tickets remain locally owned while one ordered publication can present the program coherently.

### What was tricky to build
- Document order needed to follow dependency order rather than repository or alphabetical order.

### What warrants a second pair of eyes
- Review the PDF at normal reMarkable size for code-block and diagram readability.

### What should be done in the future
- Re-upload with `--force` only after accepted content revisions, because overwrite removes annotations.

### Code review instructions
- Verify ticket frontmatter, program links, design guide, tasks, and changelog.

### Technical details
- Remote destination: `/ai/2026/07/22/EXPERIMENT-PLATFORM-CONVERGENCE`.

## Step 4: Implement the versioned bridge and prove the first cross-repository matrix

This step implemented the canonical process bridge rather than linking either repository's Go internals. Scraper now owns a strict `scraper-workflow-execution/v1` decoder, exact task-package verification, duplicate input digest verification, subordinate Workflow execution, sanitized observation projection, verified output copying, external-operation export, and cancellation. Researchctl continues to use its generic process runner and laboratory; its only runtime change is a graceful interrupt window before forced child termination.

The deterministic acceptance package intentionally performs one failed external operation and one retry before publishing its output. A two-case, two-replicate Researchctl plan proved that this internal recovery remains one Researchctl attempt, while a runner killed after `workflow.submitted` causes an honest second Researchctl attempt and a distinct fifth Workflow run.

### Prompt Context

**User prompt (verbatim):** "next phase"

**Assistant interpretation:** Implement `EXPERIMENT-PLATFORM-SCRAPER-RUNNER`, the next dependency-ordered convergence phase, completely across both repositories.

**Inferred user intent:** Establish the first production-quality domain-neutral connection between experiment custody and durable workflow execution before RAG-specific lowering begins.

**Commit (Scraper):** `917e5b661d562a7b76d27b75f03f059b4ae2f10e` — `feat: add Researchctl Workflow V3 runner`

**Commit (Researchctl):** `e9fd1994dc5f66b0d684e78fdadf7b3917e72f0c` — `feat: integrate graceful external workflow runners`

### What I did
- Added the `scraper-workflow-runner` executable and strict local wire types for `researchctl-runner-stdio/v1`.
- Added `WorkflowExecution`, exact package identities, input selectors, observation policy, lineage, closed errors, terminal mapping, and bounded export logic.
- Added a versioned `research-runner-fixture` package with two JavaScript tasks and a host-owned external-operation module.
- Added `workflow researchctl-config` to compile a pure Workflow V3 script and bindings into a portable domain config.
- Added unit tests for success, internal retry, failed operation, permanent failure, input/catalog mismatch, secret non-disclosure, cancellation fencing, and strict unknown fields.
- Changed Researchctl's process runner to interrupt workers before `WaitDelay` forces termination and exposed `--runner-cancel-grace` on external execution and plan commands.
- Added a two-case, two-replicate Researchctl project/plan and a cross-repository smoke script.

### Why
- A package import would couple release cycles and tempt either database to become the other's source of truth.
- Researchctl cancellation previously killed a child immediately, giving the child no opportunity to fence subordinate durable work.
- Exact plan, catalog, package, bundle, input, and output identities are required before copied observations can be trusted.

### What worked
- Four desired plan runs completed with five metrics and three verified artifacts each.
- Every Workflow run recorded one internal retry, two admitted external operations, one failed operation, and one successful operation.
- Re-running the same plan resumed all four identities and executed zero runners.
- The cross smoke's post-submission crash produced exactly one Researchctl run with two attempts and five total Workflow databases.
- A 300 ms Researchctl timeout interrupted the runner, which left the subordinate Workflow durably `canceled`; Researchctl recorded a closed `timeout` failure kind.

### What didn't work
- The first fixture attempt set `ExternalOperationCompletion.CompletedAt`, but completion time is store-owned. Workflow converted the resulting host error into `WORKFLOW_TASK_EXECUTION`. Removing the caller-owned timestamp fixed the boundary.
- The publish task initially shared one CommonJS file whose top level imported `fixture:operation`. The publish task did not declare that authority, so runtime loading failed with `GoError: Invalid module`. Splitting transform and publish into separate bundle files preserved least authority and fixed execution.
- The first Researchctl example used unsupported `ordering.blockFactors`; strict JavaScript policy decoding correctly rejected it with `json: unknown field "blockFactors"`. Blocked ordering is round-robin in the implemented contract, so the invalid field was removed.
- The first timeout assertion expected a terminal status named `timed-out`. Researchctl intentionally stores status `failed` with terminal payload `kind: timeout`; the smoke now checks both the generic status and the closed classification.
- The first crash smoke exited before starting Scraper and proved only a launch failure. It was replaced with a proxy that forwards `hello` and `workflow.submitted`, kills the real runner, and then allows the Researchctl retry to start a new subordinate run.

### What I learned
- A task bundle file's top-level imports are part of every export's authority, even if one function never calls the imported module.
- Cancellation correctness requires two layers: Researchctl must grant process grace, and Scraper must use a non-canceled cleanup context to persist workflow cancellation.
- Cross-repository contract drift can be tested without imports by freshly compiling Scraper's domain config and comparing it to the config embedded in Researchctl's pure plan.

### What was tricky to build
- The runner must emit useful retry and operation evidence without forwarding arbitrary task messages. It exports closed class/code fields, integer aggregates, canonical operation JSONL, and explicitly selected artifacts only.
- A runner crash after submission creates honest duplicate work on retry. Opaque IDs include the Researchctl attempt ID so each subordinate database and run remains distinct and auditable.
- The process runner's normal frame sink uses the attempt context, but cancellation cleanup cannot. Scraper performs its cancellation transaction with a bounded background context before exiting nonzero.

### What warrants a second pair of eyes
- Review the duplicated data-only protocol structs against Researchctl's wire fixture and the strict drift smoke.
- Review whether future catalogs need a signed package manifest in addition to exact package/bundle digests.
- Review the initial no-adoption decision: later attempts never reconnect to earlier Workflow runs.

### What should be done in the future
- Add canonical Workflow observation semantics in `SCRAPER-WORKFLOW-OBSERVATIONS` without changing the process boundary.
- RAG lowering should produce this portable execution envelope rather than importing runner internals.

### Code review instructions
- In Scraper, start with `pkg/researchrunner/runner.go`, then `pkg/taskpackages/researchfixture` and `pkg/workflowv3product/fixture_module.go`.
- In Researchctl, review `pkg/lab/processrunner/runner.go` and the example plan.
- Run the ticket's `scripts/01-smoke-scraper-workflow-runner.sh`.

### Technical details
- Runner identity: `scraper-workflow-runner@v1`.
- Domain: `scraper-workflow` / `scraper-workflow-execution/v1`.
- Successful fixture evidence: one output artifact plus external-operation JSONL and manifest.

## Step 5: Complete acceptance, documentation, and both-repository validation

This step reconciled the design guide with the implemented boundary, added operator documentation in both repositories, committed reproducible crash/timeout/resume evidence, and ran the complete local validation contracts. The final audit found no cross-module runtime imports and no RAG/TTC concepts in the integration core.

The ticket remains intentionally small in ownership despite broad evidence: richer observation vocabulary belongs to the next Scraper observations phase, while RAG-specific plan generation belongs to RAG lowering. This runner is complete as the stable process and custody boundary those phases consume.

### Prompt Context

**User prompt (verbatim):** (same as Step 4)

**Assistant interpretation:** Do not stop after a successful smoke; finish docs, tests, generation, downstream checks, focused commits, and clean completion evidence in both repositories.

**Inferred user intent:** Make the integration safe for the next phase to depend upon without residual setup knowledge or unverified assumptions.

**Commit (Scraper):** `55c3ecd8f323430147716c94e3cde30d742dd5da` — `test: harden workflow runner host configuration`

**Commit (Scraper docs):** `d0da880c1f12682709b4cddd25c84c2c9bd3a4bd` — `docs: document Researchctl workflow runner`

**Commit (Researchctl docs):** `eb5ca643a8bee44693d2e5f800bebf4a74a8d2f6` — `docs: record Workflow V3 runner integration`

### What I did
- Added complete embedded help and README guidance to both products.
- Added the contract/boundary audit and reconciled all implementation phases and completion evidence in the design guide.
- Added strict duplicate host-capacity tests and committed generated logging areas.
- Ran full tests, race tests, builds, web checks, lint, module tidy, generation checks, contract drift smoke, import/workload guards, downstream RAG tests, and docmgr validation.

### Why
- A cross-repository executable is not complete if its contract can drift silently or its setup exists only in a session transcript.
- Both repository release pipelines must build and test their half independently.

### What worked
- Researchctl full tests, focused race tests, build, lint, module tidy, logcopter checks, and help tests passed.
- Scraper `make validate`, focused race tests, lint, module tidy, logcopter checks, help tests, and all four binary builds passed.
- RAG's current workflow and preparation-workflow packages passed against the workspace, proving no premature break.
- Boundary scans found no Researchctl import in the Scraper bridge, no Scraper import in Researchctl, and no workload-specific concepts in the bridge.
- Both repository trees were clean after focused commits.

### What didn't work
- The first Scraper help test asserted the literal metric key `workflow.external_operations.failed`, but the guide described the concept rather than listing that key. It failed despite correct help. The assertion now uses the stable operator phrase `external-operation counts`; exact metric names remain covered by contract tests.
- The final shell help smoke piped Go's `flag` output directly into `grep -q` under `pipefail`. Once grep found its match it closed the pipe, the runner help process exited with SIGPIPE (`141`), and the audit command failed despite correct output. Capturing each complete help response before searching removed the pipeline artifact; all command/help smokes then passed.

### What I learned
- Contract drift tests should compare canonical generated data; operator documentation tests should assert user-facing concepts.
- The integration can remain versioned and independently released without a shared schema package as long as strict fixtures are regenerated and compared in acceptance.

### What was tricky to build
- Completion evidence spans two Git histories, two build systems, one external downstream repository, and one owning docmgr ticket. The report names each artifact and commit explicitly rather than collapsing them into “cross-repo tests passed.”

### What warrants a second pair of eyes
- Review signal behavior on non-Linux hosts; tests use portable `os.Interrupt`, while production deployments are currently Linux.
- Review whether future output sizes require streaming artifact frames rather than the existing bounded frame contract.

### What should be done in the future
- Start `SCRAPER-WORKFLOW-OBSERVATIONS` and consume existing authoritative records; do not modify runner lifecycle ownership.

### Code review instructions
- Review the owning design guide and boundary audit first.
- Run the cross smoke, then each repository's full validation commands.

### Technical details
- Cross summary: `sources/smoke/01-summary.json`.
- Scraper repository-local diary: `SCRAPER-WORKFLOW-V3-PRODUCT-CUTOVER/reference/02-researchctl-runner-implementation-diary.md`.
