---
Title: Investigation diary
Ticket: RESEARCHCTL-EXPERIMENT-ANALYSIS
Status: active
Topics:
    - researchctl
    - experiments
    - evaluation
    - javascript-bindings
    - implementation-guide
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: ""
LastUpdated: 2026-07-22T19:25:21.206298722-04:00
WhatFor: ""
WhenToUse: ""
---

# Investigation diary

## Goal

Record the evidence and decisions used to create the intern-facing design for **RESEARCHCTL-EXPERIMENT-ANALYSIS** and place it in the wider experiment-platform convergence program.

## Step 1: Establish the ticket and implementation guide

This step created the ticket as a focused child of the multi-repository convergence program. The guide explains the existing systems, proposed contracts, pseudocode, diagrams, implementation phases, tests, deletion rules, and neighboring tickets so an intern can begin without reconstructing the architecture from Git history.

No production code was changed. The architecture is proposed work; current files are referenced as evidence and implementation entry points.

### Prompt Context

**User prompt (verbatim):** "Create all the tickets with docmgr, then for each ticket, Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable.


That way we will have everything. Have all the tickets reference each other so that if someone stumbles upon one ticket, they'll know what this is all about."

**Assistant interpretation:** Create the umbrella and all directed tickets, write self-contained technical guides, cross-link them, validate docmgr state, and publish the complete set to reMarkable.

**Inferred user intent:** Preserve a coherent program plan before more ad-hoc implementation occurs, while making every workstream independently discoverable and approachable by a new engineer.

### What I did
- Created `RESEARCHCTL-EXPERIMENT-ANALYSIS` with docmgr in the researchctl repository.
- Added a long-term design/implementation guide and this diary.
- Mapped the ticket to all nine sibling/program tickets.
- Grounded the guide in current repository packages and public contracts.

### Why
- The convergence crosses repository boundaries and needs explicit ownership and sequencing.
- Standalone guides reduce the chance that an implementer recreates generic functionality in a workload package.

### What worked
- Existing greenfield contracts provided concrete API and file anchors.
- The ticket scope could be expressed as one independently testable capability: Reproducible JS analysis, statistics, charts, and reports.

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
- Validate documentation with `docmgr doctor --ticket RESEARCHCTL-EXPERIMENT-ANALYSIS --stale-after 30`.

### Technical details
- Program umbrella: `EXPERIMENT-PLATFORM-CONVERGENCE`.
- Ticket responsibility: Reproducible JS analysis, statistics, charts, and reports.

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

## Step 4: Implement immutable experiment analysis and cross-repository acceptance

### Prompt Context

**User prompt (verbatim):** "Continue working toward the active thread goal."

**Active objective interpreted:** Complete every remaining convergence prerequisite, including reproducible Researchctl analysis, before deleting Scraper's legacy lifecycle.

### What I implemented

- Added `pkg/experimentanalysis` with deterministic datasets built from selected immutable attempts, explicit failed/missing run preservation, selected metric admission, closed JS specifications, unit-aware reducers, run-sampling confidence intervals, quantiles, ratios, comparisons, and baseline ambiguity rejection.
- Added write-once analysis publication: selected dataset, canonical JSON/CSV table, inspectable SVG chart spec rendering, Markdown report, and result manifest with source/dataset/file digests.
- Added `researchctl analysis validate|run|show|render` and the Glazed help topic `researchctl-experiment-analysis`.
- Added checked-in generic Workflow V3 analysis and a cross-repository smoke that executes four runs, resumes them, preserves failed-operation metrics, regenerates byte-identical analysis, and renders table/SVG/Markdown artifacts.
- Added bounded privacy behavior: only metric names explicitly referenced by the analysis can enter the published dataset; oversized metrics/datasets fail; tests plant and exclude `SECRET_ANALYSIS_CANARY`.

### Decisions

- JavaScript is a closed declarative analysis specification rather than a general DataFrame or arbitrary SQL runtime. Go owns immutable run selection, grouping, statistical semantics, chart rendering, and publication.
- Failed runs remain in completeness counts. Missing values remain absent. Mixed units fail. Mean confidence intervals identify `run` as the sampling unit.
- Analysis publication is write-once and idempotent for identical bytes. It never mutates laboratory records.

### Failures and resolutions

The pre-existing Scraper-runner smoke failed with Python `AssertionError`. Inspection showed each selected attempt now publishes four verified artifacts, not three, because external-operation work added a separate manifest artifact. The assertions and summary were updated from three to four; this was stale acceptance evidence, not a runtime regression.

The first SVG placed points at x=70 and x=770, clipping centered endpoint labels at an 800-pixel document width. Rendering now keeps points inside 110..690, adds a visible chart title and x-axis label, and uses bounded margins.

The first `go test` requested `go mod tidy` because the new focused tests introduced direct `testify` use. Module changes are reviewed as intentional test dependency declaration.

### Exact acceptance commands

```text
GOWORK=off go test ./pkg/experimentanalysis ./cmd/researchctl/cmds -count=1
KEEP_SMOKE_WORK=1 .../01-smoke-scraper-workflow-runner.sh
.../RESEARCHCTL-EXPERIMENT-ANALYSIS.../scripts/01-smoke-reproducible-analysis.sh
researchctl analysis validate examples/lab/scraper-workflow-analysis.js --output json
researchctl analysis run ... # run twice; canonical command outputs compared with cmp
researchctl analysis show ...
researchctl analysis render ...
```

Cross-repository result:
```text
PASS: four Workflow V3 runs resumed and regenerated byte-identical tables, SVG, and Markdown with failed-operation evidence
```

### Review instructions

1. Read `pkg/experimentanalysis/types.go`, `dataset.go`, `reduce.go`, `loader.go`, and `publish.go` in that order.
2. Verify failed and missing runs in `analysis_test.go`; check the privacy canary is absent from every published file.
3. Run the ticket smoke and inspect `chart-retries.svg` at document size.
4. Confirm `analysis run` uses read-only laboratory mode and exact project/experiment links.

## Step 5: Add explicit within-run reduction for query-scoped domain metrics

The first scripted TTC analysis failed closed with:
```text
reducer mrr: run ... has ambiguous metric rag.mrr
```
Each RAG run contains one `rag.mrr` per query scope. Treating those query observations as independent replicates would violate the sampling contract. I added `scope`/`scopePrefix` selection and mandatory `withinRun` aggregation for repeated matches. TTC declares `scopePrefix: "rag.query."` and `withinRun: "mean"`; Researchctl first computes one mean MRR per run, then computes cross-run summaries over the three replicates. Undeclared ambiguity still fails.

Focused tests construct two queries per run and prove the resulting reducer has `n=2` runs, not four query observations. This preserves the run as the uncertainty sampling unit while permitting deliberate domain-to-run projection.
