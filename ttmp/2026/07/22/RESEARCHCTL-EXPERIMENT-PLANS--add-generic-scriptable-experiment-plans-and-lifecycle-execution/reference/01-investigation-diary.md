---
Title: Investigation diary
Ticket: RESEARCHCTL-EXPERIMENT-PLANS
Status: active
Topics:
    - researchctl
    - experiments
    - javascript-bindings
    - implementation-guide
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://README.md
      Note: Public command and plan overview (commit 10dc747)
    - Path: repo://cmd/researchctl/cmds/experiment_plan.go
      Note: |-
        Public plan CLI (commit 83e83b5)
        Complete plan commands and explicit child rerun (commit 10dc747)
    - Path: repo://cmd/researchctl/doc/experiment-plans.md
      Note: Embedded operator tutorial and troubleshooting (commit 10dc747)
    - Path: repo://internal/labsqlite/experiment_plan_test.go
      Note: |-
        Six-run retry and resume integration proof (commit 83e83b5)
        Partial resume and retry-versus-replicate proofs (commit 10dc747)
    - Path: repo://pkg/experimentplan/plan.go
      Note: Canonical validation normalization identity and ordering (commit 83e83b5)
    - Path: repo://pkg/experimentplanjs/loader.go
      Note: Pure JavaScript plan loader (commit 83e83b5)
    - Path: repo://pkg/experimentservice/service.go
      Note: Bounded execution resume and status projection (commit 83e83b5)
    - Path: repo://pkg/gojamodules/researchctl/experiment_plan.go
      Note: Pure JavaScript plan builder (commit 83e83b5)
ExternalSources: []
Summary: ""
LastUpdated: 2026-07-22T19:25:19.870979457-04:00
WhatFor: ""
WhenToUse: ""
---



# Investigation diary

## Goal

Record the evidence and decisions used to create the intern-facing design for **RESEARCHCTL-EXPERIMENT-PLANS** and place it in the wider experiment-platform convergence program.

## Step 1: Establish the ticket and implementation guide

This step created the ticket as a focused child of the multi-repository convergence program. The guide explains the existing systems, proposed contracts, pseudocode, diagrams, implementation phases, tests, deletion rules, and neighboring tickets so an intern can begin without reconstructing the architecture from Git history.

No production code was changed. The architecture is proposed work; current files are referenced as evidence and implementation entry points.

### Prompt Context

**User prompt (verbatim):** "Create all the tickets with docmgr, then for each ticket, Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable.


That way we will have everything. Have all the tickets reference each other so that if someone stumbles upon one ticket, they'll know what this is all about."

**Assistant interpretation:** Create the umbrella and all directed tickets, write self-contained technical guides, cross-link them, validate docmgr state, and publish the complete set to reMarkable.

**Inferred user intent:** Preserve a coherent program plan before more ad-hoc implementation occurs, while making every workstream independently discoverable and approachable by a new engineer.

### What I did
- Created `RESEARCHCTL-EXPERIMENT-PLANS` with docmgr in the researchctl repository.
- Added a long-term design/implementation guide and this diary.
- Mapped the ticket to all nine sibling/program tickets.
- Grounded the guide in current repository packages and public contracts.

### Why
- The convergence crosses repository boundaries and needs explicit ownership and sequencing.
- Standalone guides reduce the chance that an implementer recreates generic functionality in a workload package.

### What worked
- Existing greenfield contracts provided concrete API and file anchors.
- The ticket scope could be expressed as one independently testable capability: Generic cases, factors, replicates, ordering, scheduling, and resume.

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
- Validate documentation with `docmgr doctor --ticket RESEARCHCTL-EXPERIMENT-PLANS --stale-after 30`.

### Technical details
- Program umbrella: `EXPERIMENT-PLATFORM-CONVERGENCE`.
- Ticket responsibility: Generic cases, factors, replicates, ordering, scheduling, and resume.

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

## Step 4: Build the canonical plan contract and first execution slice

This step began the production implementation after the cleanup gate. It adds a domain-neutral plan DTO, strict validation and canonicalization, deterministic scheduling, a bounded laboratory execution service, pure JavaScript authoring, CLI commands, and a six-run echo example. The first focused test run exposed three useful integration defects before any commit was made.

### Prompt Context

**User prompt (verbatim):** "do 1."

**User prompt (verbatim):** "keep a detailed diary as you work, commit at appropriate intervals"

**Assistant interpretation:** Fully implement `RESEARCHCTL-EXPERIMENT-PLANS`, continuously record implementation evidence and failures, and make focused code/documentation commits.

**Inferred user intent:** Move from the accepted intern guide to a complete, reviewable control-plane implementation without losing the reasoning and debugging trail.

**Commit (code):** `83e83b592248bd4cc30cd3fdb1a90614a3f41606` — `feat: add generic experiment plans`

### What I did
- Added initial `pkg/experimentplan`, `pkg/experimentservice`, and `pkg/experimentplanjs` packages.
- Extended the `researchctl` JS module with experiment-plan builders and TypeScript declarations.
- Added plan validation, explanation, execution, and status commands.
- Added a generic echo matrix example and initial focused tests.
- Ran `gofmt` and the focused package test set.

### Why
- The existing laboratory owns custody but lacks a declarative multi-case scheduler.
- A pure contract and scheduler must be tested independently before SQLite and process-runner integration.

### What worked
- Contract tests, JS module tests, labsqlite tests, and most command compilation passed on the first focused run.
- The compiler confirmed the new package boundaries do not introduce import cycles.
- Replacing pre-launched goroutines with an admission-controlled worker pool made fail-fast deterministic while preserving bounded parallelism.
- Returning a JSON-parsed plain JavaScript projection from `toSpec()` prevented `json.RawMessage` from becoming a numeric array.
- The corrected focused test set and focused golangci-lint run passed with zero issues.
- The SQLite integration test creates six runs, records seven attempts after one injected launch failure, resumes all six without duplication, and reports six terminal desired runs.

### What didn't work
The first focused command was:

```bash
GOWORK=off go test ./pkg/experimentplan ./pkg/experimentservice ./pkg/experimentplanjs ./pkg/gojamodules/researchctl ./internal/labsqlite ./cmd/researchctl/cmds -count=1
```

It failed in three places:

```text
TestExecuteFailFastStopsPendingWork: pending item started after failure
TestLoadPureJavaScriptPlan: cases[0].factors: must be a JSON object: json: cannot unmarshal array into Go value of type map[string]interface {}
TestExperimentDoesNotRegisterRetiredDomainCommand: unexpected domain-specific experiment command "explain-plan"
```

The fail-fast fixture used a nondeterministic goroutine call counter, so the fifth scheduled goroutine could become the first executor. The JS factors failure indicates Goja exported `json.RawMessage` bytes as a numeric array when serializing a Go-backed plan. The command test's exact allowlist correctly needs updating for the accepted public commands.

### What I learned
- Launching one goroutine per desired item does not preserve deterministic fail-fast admission even with a capacity-one semaphore.
- Go-backed `json.RawMessage` values must not be handed directly to JavaScript as byte slices when the result will be JSON-stringified.
- Exact command registration tests are valuable hard-cut guards and should be updated, not weakened.

### What was tricky to build
- The scheduler must combine deterministic schedule order with bounded parallelism and stop admitting new items after fail-fast cancellation. A worker-pool admission loop is a better fit than pre-launching all goroutines.
- The JS builder needs a plain-JavaScript projection for `toSpec`, while Go callers still need typed normalized values.

### What warrants a second pair of eyes
- Plan identity versus schedule policy identity.
- Terminal failed-run resume semantics and active-run recovery refusal.
- Whether blocked ordering should remain replicate-major as implemented.

### What should be done in the future
- Add the full CLI/process-runner smoke workflow, explicit lifecycle/rerun behavior, user-facing help documentation, and final all-repository validation.

### Code review instructions
- Start with `pkg/experimentplan/plan.go` and `pkg/experimentservice/service.go`.
- Run the focused command above.

### Technical details
- Code commit: `83e83b592248bd4cc30cd3fdb1a90614a3f41606`.
- Focused validation: `GOWORK=off go test ./pkg/experimentplan ./pkg/experimentservice ./pkg/experimentplanjs ./pkg/gojamodules/researchctl ./internal/labsqlite ./cmd/researchctl/cmds -count=1`.
- Focused lint: zero issues.

## Step 5: Complete lifecycle commands, recovery semantics, and operator documentation

This step completed the operator-facing lifecycle around the plan core. It added explicit child reruns, partial-completion reconciliation tests, active-run refusal, fail-fast and continue-on-error tests, a runnable CLI help tutorial, and a real six-run process-worker smoke test.

The implementation keeps terminal runs immutable. Resume skips terminal desired identities; an active identity stops execution and requires recovery; an intentional rerun creates a child run with a new replicate index and records the parent and operator reason in the immutable attempt environment.

### Prompt Context

**User prompt (verbatim):** (same as Step 4)

**Assistant interpretation:** Continue through the complete accepted lifecycle, document it for operators, verify real command behavior, and commit a second focused increment.

**Inferred user intent:** Deliver a usable experiment product rather than stopping after internal packages pass unit tests.

**Commit (code):** `10dc7476b5929f67545e7f2e043b83bb71bbaa8f` — `feat: complete experiment plan lifecycle`

### What I did
- Added `experiment rerun <run-id> --reason <code>` with parent-run linkage and reason custody.
- Added service tests for fail-fast false, fail-fast true, bounded concurrency, active-run refusal, and status projections.
- Added an SQLite partial-completion test: two pre-existing desired runs resume while four missing runs execute.
- Added CLI validation/explanation/help tests and rerun-environment custody tests.
- Added `researchctl help researchctl-experiment-plans` and README command/reference documentation.
- Built `researchctl` and the echo worker, initialized a temporary laboratory, validated and explained the example, executed six runs, inspected six terminal runs, resumed six without execution, and created one explicit child rerun.

### Why
- Resume behavior must be demonstrated against durable SQLite identities, not only fake in-memory state.
- Operators need a deliberate route for repeating terminal work without mutating prior scientific evidence.
- The new commands need embedded help that explains replicate-versus-attempt semantics and recovery failures.

### What worked
- The real smoke produced plan digest `sha256:99ae17a9a60b1ebdd87d3cf3d3951f9970a75d2e19c06d671ce659b3a0392eb1`.
- First execution reported `executed: 6`; status reported `terminal: 6`; second execution reported `resumed: 6` and `executed: 0`.
- The explicit rerun succeeded and its exported run carried the original `parentRunId`.
- Focused tests, race tests for the scheduler/SQLite integration, and focused lint passed.

### What didn't work
- N/A in this increment. The earlier fail-fast and Goja serialization failures were resolved before this lifecycle commit.

### What I learned
- A child rerun can preserve immutable parent evidence using the existing `parent_run_id` and automatic next replicate index; the required reason belongs in operational attempt environment rather than canonical scientific identity.
- A read-only `plan-status` can derive the complete view from the plan plus existing specification/replicate identities; no mutable plan-status table is required.

### What was tricky to build
- The rerun runner must derive its supported domain/version from the stored parent specification, not trust new operator flags for scientific identity.
- A partial plan and a later full plan have different plan digests but still reconcile shared desired runs correctly because resume keys are specification identity plus replicate index.

### What warrants a second pair of eyes
- Review whether child reruns should eventually be excluded from default statistical samples through an explicit analysis policy.
- Review the current active-run policy, which refuses all automatic recovery rather than inspecting leases.

### What should be done in the future
- Run full repository validation, inspect generated outputs and module tidiness, finish ticket bookkeeping, and perform the completion audit.

### Code review instructions
- Review `NewExperimentRerunCommand`, `rerunEnvironment`, and the new embedded help page.
- Run `go test -race ./pkg/experimentservice ./internal/labsqlite -count=1`.
- Follow the exact smoke commands in `researchctl help researchctl-experiment-plans`.

### Technical details
- Lifecycle commit: `10dc7476b5929f67545e7f2e043b83bb71bbaa8f`.
- Manual smoke used only temporary project/database paths and the bundled echo worker.

## Step 6: Tighten strictness and complete repository validation

This step audited the implementation against the full completion contract rather than relying on focused green tests. It generated and committed package log areas, tightened JavaScript policy/specification decoding so unknown fields cannot disappear during Goja conversion, ran the complete repository test/build/lint/generation suite, and updated the design guide from proposal language to implemented evidence.

The final architecture remains domain neutral. The plan artifact is content-addressed beneath the laboratory artifact root; durable resume and status derive from immutable specification and replicate identities; no second mutable plan-state store was introduced.

### Prompt Context

**User prompt (verbatim):** (same as Step 4)

**Assistant interpretation:** Finish all validation and documentation obligations, record every corrective increment, and do not declare completion from partial evidence.

**Inferred user intent:** Leave a production-quality, fully auditable implementation that the next cross-repository integration ticket can consume directly.

**Commit (code):** `1dae2cdfc986a575241a211b6f8d3ffae7a04b54` — `chore: add experiment plan log areas`

**Commit (code):** `1cba3803a75d64a088c4635a6f42337c2cc56976` — `fix: enforce strict JavaScript plan policies`

### What I did
- Ran `make build`, which generated logcopter areas for all three new packages, and committed them.
- Replaced Goja `ExportTo` policy decoding with JSON `DisallowUnknownFields` decoding.
- Added a regression test proving unknown JavaScript ordering fields fail rather than disappear.
- Ran the complete test suite, race tests for scheduler/SQLite, generation/build, lint, logcopter check, module tidy check, domain-neutral source guard, and diff checks.
- Updated the design guide with actual package ownership, commits, completion evidence, and implemented phase status.

### Why
- JavaScript object conversion can silently ignore unknown struct fields unless the JSON boundary is explicitly strict.
- Generated files must be committed so `make build` is reproducible and leaves no unexplained working-tree output.
- Completion requires repository-level evidence after the last behavior change.

### What worked
- `GOWORK=off go test ./... -count=1` passed.
- `GOWORK=off go test -race ./pkg/experimentservice ./internal/labsqlite -count=1` passed.
- `make build`, `make lint`, and `make logcopter-check` passed; lint reported zero issues.
- `GOWORK=off go mod tidy` produced no `go.mod` or `go.sum` change.
- The domain-neutral guard found no `rag`, `retrieval`, `embedding`, or `codesign` reference in plan core packages.

### What didn't work
- `make build` initially left three untracked generated `logcopter.go` files. This was expected generator output but would have violated the clean-tree completion criterion. I inspected and committed them in `1dae2cd` before rerunning generation checks.
- No test, race, build, lint, module, or domain-boundary failure remained after the strict-decoding fix.

### What I learned
- The Goja builder boundary needs the same strictness as file decoding; otherwise a fluent API can be less safe than a raw JSON DTO.
- Generated package logging areas are part of repository completeness even when the new packages do not emit logs yet.

### What was tricky to build
- Strict decoding had to preserve arbitrary domain JSON inside `json.RawMessage` while rejecting unknown fields in Researchctl-owned wrappers. Decoding concrete policy/specification structs with `DisallowUnknownFields` preserves that boundary.

### What warrants a second pair of eyes
- Review plan digest scope: schedule policy participates in the plan artifact digest, while display names do not participate in specification identity.
- Review whether a future active-run lease recovery policy belongs in Researchctl or the runner integration ticket.

### What should be done in the future
- Consume this API from `EXPERIMENT-PLATFORM-SCRAPER-RUNNER`; remove domain-owned loops only after their acceptance fixtures pass.

### Code review instructions
- Review commits in order: `83e83b5`, `10dc747`, `1dae2cd`, `1cba380`.
- Start at `pkg/experimentplan/plan.go`, then `pkg/experimentservice/service.go`, then the JS and CLI adapters.
- Re-run the commands listed under “What worked.”

### Technical details
- Full validation was run after the final behavior commit.
- Generated-code check leaves no additional output.
