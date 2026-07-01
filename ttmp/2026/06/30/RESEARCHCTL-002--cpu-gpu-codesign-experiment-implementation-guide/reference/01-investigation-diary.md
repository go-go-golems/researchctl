---
Title: Investigation diary
Ticket: RESEARCHCTL-002
Status: active
Topics:
    - researchctl
    - cpu-gpu-codesign
    - experiments
    - architecture
    - implementation-guide
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ../../../../../../../../../../Downloads/ChatGPT-CPU-GPU_Codesign_Architectures(1).md
      Note: Original CPU/GPU codesign architecture context
    - Path: ../../../../../../../../../../Downloads/codesign-researchctl-bundle.zip
      Note: Original zipped JavaScript/reference implementation bundle
    - Path: pkg/codesign/events/events.go
      Note: Phase A event stream helpers (commit fb6bdb24c866843d12706945bf3c39c4bd98aded)
    - Path: pkg/codesign/spec/types.go
      Note: Phase A codesign run spec and validation (commit fb6bdb24c866843d12706945bf3c39c4bd98aded)
    - Path: testdata/codesign/valid_two_device/run.yaml
      Note: Two-device run fixture mirroring JavaScript reference (commit fb6bdb24c866843d12706945bf3c39c4bd98aded)
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/00-manifest.md
      Note: Curated source manifest for useful JavaScript reference files
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/bridge.js
      Note: Reference bridge between codesign runs and researchctl graph outputs
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/codesign-kernel.js
      Note: Primary CPU/GPU scheduling simulation reference
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/researchctl-engine.js
      Note: Reference graph validation/apply/render/check-done engine
ExternalSources: []
Summary: Chronological diary for the CPU/GPU codesign experiment implementation guide.
LastUpdated: 2026-06-30T14:28:43.745213414-07:00
WhatFor: Read when resuming RESEARCHCTL-002 or reviewing why the guide focuses on the JavaScript reference implementation and researchctl integration.
WhenToUse: Use before editing the implementation guide, source manifest, or reMarkable bundle.
---



# Diary

## Goal

Capture the investigation and documentation work for turning the CPU/GPU codesign architecture context and JavaScript reference implementation bundle into a clear intern-facing implementation guide for the actual experiment implementation.

## Step 1: Create Ticket and Import Source Bundle

I created a new docmgr ticket for the experiment implementation guide and imported the two user-provided source artifacts: the CPU/GPU codesign architecture Markdown file and the zipped `codesign-researchctl` bundle. This gives the guide a stable ticket workspace and keeps the original sources next to the analysis document.

The zip was extracted under the ticket's `sources/` directory so future readers can inspect the complete original bundle. I also began curating the most relevant JavaScript reference files into a smaller `sources/02-reference-js-implementation/` tree so the final guide can point interns to concrete files without forcing them to scan the whole archive.

### Prompt Context

**User prompt (verbatim):** "So create a new ticket now to focus on the actual experiment implementation part. See ~/Downloads/codesign-researchctl-bundle.zip where we have zipped it all, and use that to complete ~/Downloads/ChatGPT-CPU-GPU_Codesign_Architectures(1).md .

Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable.

Kepe a diary as you work."

**Assistant interpretation:** Create a new docmgr ticket, use the zip and CPU/GPU architecture document as source material, produce a detailed intern-facing analysis/design/implementation guide, keep a diary, and upload the result to reMarkable.

**Inferred user intent:** The user wants to move from building researchctl infrastructure to designing the actual CPU/GPU codesign experiment implementation, grounded in the provided JavaScript reference prototype.

**Commit (code):** N/A — documentation/source import only so far.

### What I did

- Created ticket `RESEARCHCTL-002` titled `CPU GPU codesign experiment implementation guide`.
- Added a primary design doc: `design-doc/01-cpu-gpu-codesign-experiment-implementation-guide.md`.
- Added this diary: `reference/01-investigation-diary.md`.
- Copied `/home/manuel/Downloads/ChatGPT-CPU-GPU_Codesign_Architectures(1).md` to `sources/01-chatgpt-cpu-gpu-codesign-architectures.md`.
- Extracted `/home/manuel/Downloads/codesign-researchctl-bundle.zip` under `sources/codesign-researchctl-bundle/`.
- Curated useful reference files into `sources/02-reference-js-implementation/`.
- Wrote `sources/02-reference-js-implementation/00-manifest.md` explaining why each copied file group matters.

### Why

- The source bundle contains multiple prototype layers. A curated source directory makes the final guide easier to navigate and lets it cite the files that matter most.
- Keeping the full extracted bundle preserves provenance while the curated tree provides a practical review set.

### What worked

- The zip contained a complete layered prototype: low-level codesign bench IDE, researchctl bench IDE, and a combined codesign/researchctl implementation.
- The combined layer has the most relevant files for the actual implementation: `codesign-kernel.js`, `researchctl-engine.js`, `researchctl-builders.js`, bridge files, project examples, and run scripts.

### What didn't work

- N/A

### What I learned

- The reference implementation is not a single file. It is a ladder of prototypes: simulation core, researchctl graph engine, and combined experiment programs.
- The final guide should teach the intern how to separate domain simulation logic from research graph bookkeeping, then show where the bridge translates simulation outputs into evidence and decisions.

### What was tricky to build

- The bundle already existed inside the ticket after extraction, but the user specifically asked to copy useful files out of the original into `sources/`. To avoid ambiguity, I created a curated `02-reference-js-implementation` tree rather than relying only on the raw extracted archive.
- The useful files span three prototype directories. I preserved their grouping so file paths still communicate which layer each file belongs to.

### What warrants a second pair of eyes

- Review the curated source list before the final guide is written. If screenshots or HTML IDE files should also be treated as primary evidence, they can be added to the curated tree.
- Review whether the final guide should target implementation inside the Go `researchctl` repo, a companion experiment package, or both.

### What should be done in the future

- Read and summarize the curated JavaScript files.
- Write the intern-facing design/implementation guide with architecture diagrams, pseudocode, API/file references, and a phased implementation plan.
- Relate the final guide and key source files with docmgr.
- Upload the completed ticket bundle to reMarkable.

### Code review instructions

- Start with `sources/02-reference-js-implementation/00-manifest.md`.
- Then inspect `sources/02-reference-js-implementation/combined/codesign-kernel.js` and `sources/02-reference-js-implementation/combined/researchctl-engine.js`.
- Validate source import by listing `sources/02-reference-js-implementation/` and checking the manifest paths.

### Technical details

Curated copy root:

```text
ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/
```

## Step 2: Analyze Reference Implementation and Write Intern Guide

I read the curated JavaScript reference implementation with special attention to the combined codesign/researchctl layer. The key design lesson is that the simulation domain and the research graph domain must remain separate: the simulator produces runs, events, metrics, and manifests; the research graph consumes those manifests as evidence for hypotheses and decisions.

I then wrote the primary implementation guide for a new intern. The guide explains the two-domain architecture, maps the JavaScript reference files onto the current Go codebase, proposes new Go packages, sketches APIs and pseudocode, defines a filesystem/artifact layout, and breaks the work into small PR-sized phases.

### Prompt Context

**User prompt (verbatim):** "continue"

**Assistant interpretation:** Continue from source curation into the analysis/design guide and ticket delivery work.

**Inferred user intent:** The user wants the actual guide completed, not only the source bundle imported.

**Commit (code):** N/A — documentation-only analysis step.

### What I did

- Read key JavaScript reference files:
  - `sources/02-reference-js-implementation/combined/codesign-kernel.js`
  - `sources/02-reference-js-implementation/combined/researchctl-engine.js`
  - `sources/02-reference-js-implementation/combined/lib/codesign-bridge.js`
  - `sources/02-reference-js-implementation/combined/runs/exp-001-two-device.run.js`
  - `sources/02-reference-js-implementation/combined/projects/offload-breakeven.project.js`
  - `sources/02-reference-js-implementation/combined/tier2-program.js`
  - `sources/02-reference-js-implementation/combined/tier3-ladder.js`
- Cross-checked the current Go `researchctl` implementation:
  - `pkg/research/spec/types.go`
  - `pkg/research/filesystem/plan.go`
  - `pkg/gojamodules/researchctl/builders.go`
  - `pkg/research/rules/rules.go`
  - `pkg/research/render/render.go`
- Replaced the primary design doc with a full intern-facing implementation guide.
- Updated `tasks.md` to reflect source curation, analysis, guide writing, and delivery tasks.

### Why

- The JavaScript reference implementation contains the actual experiment semantics that are not yet present in Go.
- The final guide needed to explain both the reference prototype and the intended production Go structure so an intern can implement it without rediscovering the architecture.

### What worked

- `codesign-kernel.js` provides a clean minimal simulator to port: event stream, registry, interpreter, devices, policies, and metrics.
- `lib/codesign-bridge.js` cleanly separates run execution from research graph evidence by writing a compact run manifest.
- The current Go `researchctl` graph model already has the experiment, evidence, decision, report, and filesystem primitives needed to host the experiment artifacts.

### What didn't work

- N/A

### What I learned

- The most important implementation boundary is the bridge: do not run experiments while loading project files, and do not stuff every simulator event into the research graph.
- A CPU simulator backend is the right first milestone because it is deterministic, cheap, and CI-friendly.

### What was tricky to build

- The guide needed to be concrete enough for implementation without pretending the JavaScript prototype maps one-to-one to Go. I treated the JavaScript files as behavioral references and the Go files as authoritative integration points.
- The source architecture document includes many hardware tiers and instrumentation ideas. I kept those as a backend ladder and explicitly scoped the first milestone to `cpu-sim`.

### What warrants a second pair of eyes

- Review the proposed package split (`pkg/codesign/*` plus `pkg/research/experimentrun`) before implementation begins.
- Review whether manifest import should remain patch-plan-only for v1 or whether a safe project patch writer should be included in the same milestone.

### What should be done in the future

- Implement the proposed Phase A/B packages first: codesign spec, event stream, registry, devices, policies, and metrics.
- Add CLI `researchctl experiment run` only after the simulator has stable package tests.

### Code review instructions

- Start with `design-doc/01-cpu-gpu-codesign-experiment-implementation-guide.md`.
- Cross-check the guide's claims against `sources/02-reference-js-implementation/combined/codesign-kernel.js` and `sources/02-reference-js-implementation/combined/lib/codesign-bridge.js`.
- Use the phased implementation plan as the future PR checklist.

### Technical details

The primary guide is:

```text
ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/design-doc/01-cpu-gpu-codesign-experiment-implementation-guide.md
```

## Step 3: Add Glossary for Ambiguous Guide Terms

I added a focused glossary because several terms in the implementation guide are product/design shorthand rather than Go type names. The glossary defines each term, explains where the definition came from, and points back to the concrete source files or guide sections that justify it.

This makes the guide easier to review: if someone disagrees with a term like “thin bridge” or “graduate a policy,” they now have a specific definition and provenance to challenge rather than a vague phrase embedded in prose.

### Prompt Context

**User prompt (verbatim):** "Create a glossary for the terms (explain what you mean by this term, and how you came to this definition / where you have it from)

- hardware ladder
- offload hypothesis
- graduate a policy
- bridge files
- "crucial" (as in crucial product idea)
- product idea
- thin bridge"

**Assistant interpretation:** Add a glossary document to the ticket that defines the requested terms and records their provenance from the source docs, JavaScript reference implementation, and guide authoring choices.

**Inferred user intent:** The user wants the implementation guide terminology to be precise and traceable, especially where the language is product/design shorthand rather than code.

**Commit (code):** N/A — documentation-only glossary step.

### What I did

- Created `reference/02-glossary.md` in RESEARCHCTL-002.
- Defined each requested term:
  - hardware ladder
  - offload hypothesis
  - graduate a policy
  - bridge files
  - crucial
  - product idea
  - thin bridge
- Added provenance for each term, pointing to source material such as:
  - `sources/01-chatgpt-cpu-gpu-codesign-architectures.md`
  - `sources/02-reference-js-implementation/combined/tier3-ladder.js`
  - `sources/02-reference-js-implementation/combined/lib/codesign-bridge.js`
  - `sources/02-reference-js-implementation/combined/projects/offload-breakeven.project.js`
  - current Go `researchctl` graph files where relevant.

### Why

- Some terms are not literal API symbols. They need definitions so an intern or reviewer can distinguish implementation requirements from metaphor.
- Provenance makes the terminology auditable.

### What worked

- The requested terms map cleanly to either the source architecture document, the JavaScript reference implementation, or explicit authoring choices in the guide.
- The glossary now provides rewrite guidance for the phrase “crucial product idea” in case future docs should use plainer language.

### What didn't work

- N/A

### What I learned

- “Product idea” and “crucial” are the least code-like terms; they need the most explicit provenance and replacement wording.
- “Thin bridge” is well grounded in `lib/codesign-bridge.js`, which is intentionally small and manifest-oriented.

### What was tricky to build

- The glossary needed to avoid retroactively pretending every phrase came from the source files. I separated terms that came directly from source material from terms introduced by the implementation guide as design language.

### What warrants a second pair of eyes

- Review whether the glossary should replace “crucial product idea” in the primary guide with the plainer sentence suggested in the glossary.

### What should be done in the future

- Add new terms as implementation begins, especially names for manifest patching, event traces, backend tiers, and completion gates.

### Code review instructions

- Review `reference/02-glossary.md`.
- Check each provenance claim against the referenced source file.
- Confirm whether terms should remain in the main guide or be rewritten with more literal names.

### Technical details

Glossary path:

```text
ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/reference/02-glossary.md
```

## Step 3: Create Glossary Addendum for Ambiguous Terms

I created a second glossary document rather than reading or modifying the existing glossary file. The addendum focuses on seven phrases from the implementation guide that could otherwise sound like unexplained jargon or accidental wording.

The glossary records each term's meaning, where the wording came from, whether it was copied from the reference implementation or chosen as my own shorthand, and how future documents should use or avoid it. In particular, it clarifies that “hardware ladder” is grounded in `tier3-ladder.js`, while phrases such as “graduate a policy,” “product idea,” and “thin bridge” are my synthesis based on the reference implementation and the architecture source.

### Prompt Context

**User prompt (verbatim):** "Create a glossary for the terms (explain what you mean by this term, and how you came to this definition / where you have it from)

- hardware ladder
- offload hypothesis
- graduate a policy
- bridge files
- \"crucial\" (as in crucial product idea)
- product idea
- thin bridge

(for exampe, explain how you came to chose the idea of the word \"ladder\", or if you heard it elsewhere / it had been used before. Is the word chosen in reference to something specific?)

(there already is a glossary file, don't read it and create a second one ."

**Assistant interpretation:** Add a new glossary/addendum document explaining selected terminology and its provenance, without reading or editing the existing glossary.

**Inferred user intent:** The user wants the implementation guide's conceptual vocabulary to be auditable and not sound like unexplained metaphor or borrowed jargon.

**Commit (code):** N/A — documentation-only glossary step.

### What I did

- Created `reference/03-glossary-addendum-experiment-implementation-terms.md`.
- Defined and sourced the terms:
  - hardware ladder,
  - offload hypothesis,
  - graduate a policy,
  - bridge files,
  - crucial,
  - product idea,
  - thin bridge.
- Explicitly noted that I did not read or modify the existing glossary.
- Explained which terms came from source files and which were my synthesis.

### Why

- The implementation guide uses metaphorical and product/architecture language. The glossary makes that language precise and reviewable.
- The user specifically asked for provenance: where the terms came from and why those words were chosen.

### What worked

- `tier3-ladder.js` provided a direct provenance anchor for “hardware ladder.”
- `bridge.js` and `codesign-bridge.js` provided direct provenance anchors for “bridge files” and “thin bridge.”
- `offload-breakeven.project.js` provided a direct provenance anchor for “offload hypothesis.”

### What didn't work

- N/A

### What I learned

- Some of the guide's language was source-derived, while some was my own synthesis. Making that distinction explicit improves future review.

### What was tricky to build

- I needed to explain terms without consulting the existing glossary, because the user explicitly requested a second one. I used the implementation guide and already-curated source references instead.

### What warrants a second pair of eyes

- Review whether “graduate a policy” should be standardized as “promote a policy” in future, more formal docs.
- Review whether “product idea” is too broad and should be replaced with “user-facing workflow” in future specs.

### What should be done in the future

- Link this addendum from future implementation docs when these phrases are reused.

### Code review instructions

- Review `reference/03-glossary-addendum-experiment-implementation-terms.md`.
- Cross-check term provenance against `sources/02-reference-js-implementation/combined/tier3-ladder.js`, `bridge.js`, `lib/codesign-bridge.js`, and `projects/offload-breakeven.project.js`.

### Technical details

New glossary addendum:

```text
ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/reference/03-glossary-addendum-experiment-implementation-terms.md
```

## Step 3: Add a Glossary for Implementation Language

The guide used a few phrases that are useful but potentially ambiguous: some came from the source material, some were my own metaphors, and some were ordinary prose emphasis. I created a separate glossary rather than editing or reading any existing glossary files, per the user request.

The glossary explains each requested term, how I am using it in RESEARCHCTL-002, and where the term came from. It also marks which terms are source-derived and which are explanatory labels that should not automatically become API names.

### Prompt Context

**User prompt (verbatim):** "Create a glossary for the terms (explain what you mean by this term, and how you came to this definition / where you have it from)

- hardware ladder
- offload hypothesis
- graduate a policy
- bridge files
- \"crucial\" (as in crucial product idea)
- product idea
- thin bridge

(for exampe, explain how you came to chose the idea of the word \"ladder\", or if you heard it elsewhere / it had been used before. Is the word chosen in reference to something specific?)

(there already are glossary files, don't read them and create a new one ."

**Assistant interpretation:** Create a new glossary file for selected terms used in the implementation guide, explaining meaning and provenance, without reading existing glossary files.

**Inferred user intent:** The user wants the guide vocabulary to be auditable and explicit, especially where I introduced metaphors or emphasis words.

**Commit (code):** N/A — documentation-only glossary step.

### What I did

- Created a new reference doc: `reference/04-glossary-for-implementation-language.md`.
- Explained each requested term with definition, source/provenance, rationale, and non-intended meanings.
- Clarified which terms came from source files (`hardware ladder`, `bridge files`, `offload hypothesis`) and which were my explanatory wording (`graduate a policy`, `crucial`, `product idea`, `thin bridge`).
- Did not read any existing glossary files.

### Why

- Some words in the guide are intentionally metaphorical or explanatory and should not be mistaken for established API terminology.
- Provenance helps future editors decide whether to keep, rename, or formalize the terms.

### What worked

- The glossary can now be reviewed independently of the long design guide.
- The glossary points to concrete source files such as `tier3-ladder.js`, `lib/codesign-bridge.js`, and `offload-breakeven.project.js`.

### What didn't work

- N/A

### What I learned

- `hardware ladder` is partly source-derived: the architecture source used “Cheap architecture ladder,” and the reference implementation includes `tier3-ladder.js`.
- `graduate a policy` was my own prose choice; the source implementation more directly says “Promote to Blackwell.”

### What was tricky to build

- The glossary needed to distinguish source terms from explanatory labels without overclaiming that my phrasing was part of the original reference implementation.
- I avoided reading existing glossary files as requested, so this glossary is intentionally standalone rather than harmonized with prior glossary style.

### What warrants a second pair of eyes

- Review whether `graduate a policy` should be replaced by `promote a policy` in future user-facing text, since “promote” appears in the reference implementation.
- Review whether `product idea` should be softened to “workflow idea” if product-management connotations are distracting.

### What should be done in the future

- If the guide becomes implementation tasks or API names, convert only the precise terms (`hardware ladder`, `bridge`, `manifest`) and avoid turning prose emphasis into identifiers.

### Code review instructions

- Review `reference/04-glossary-for-implementation-language.md`.
- Cross-check the term origins against the guide and curated source files only if needed.

### Technical details

New glossary path:

```text
ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/reference/04-glossary-for-implementation-language.md
```

## Step 4: Expand Implementation Phases and Tasks

I converted the implementation guide's PR plan into an explicit task checklist in the RESEARCHCTL-002 ticket. The checklist now breaks the work into seven implementation phases: codesign run spec/events, registry/devices/policies/metrics, simulator interpreter, artifacts/manifests, experiment CLI, manifest-to-research bridge, and final report/completion/docs integration.

This turns the design guide into an execution plan that can be checked off phase by phase. It also gives each commit a natural boundary: one phase should be implemented, validated, documented, and committed before the next phase begins.

### Prompt Context

**User prompt (verbatim):** "adddetailed phases and then tasks per phase to the ticket and then implemment them one by one, committing at a ppropriate intervals and keeping a detailed diary."

**Assistant interpretation:** Expand the ticket tasks into detailed implementation phases, then start implementing those phases sequentially with commits and diary updates.

**Inferred user intent:** The user wants to move from design documentation into disciplined implementation work, while preserving the docmgr/diary workflow.

**Commit (code):** N/A — task planning only.

### What I did

- Rewrote `tasks.md` with implementation phases A through G.
- Added detailed subtask checklists for:
  - `pkg/codesign/spec`
  - `pkg/codesign/events`
  - registry/devices/policies/metrics
  - simulator interpreter
  - artifacts and manifests
  - experiment CLI commands
  - research manifest bridge
  - reports/completion/docs integration
- Added per-phase validation/bookkeeping tasks.

### Why

- The design guide was comprehensive but not directly checkable.
- Detailed task phases make it clear when to commit and what validation belongs to each phase.

### What worked

- The phases map directly to the guide's proposed PR breakdown and the JavaScript reference implementation layers.

### What didn't work

- N/A

### What I learned

- Phase A should be implemented first because every later simulator, registry, artifact, and CLI package needs the run spec and event stream vocabulary.

### What was tricky to build

- The task list needed to be detailed enough for execution without turning into a second design document. I kept architecture rationale in the guide and made `tasks.md` action-oriented.

### What warrants a second pair of eyes

- Review whether Phase E (`experiment scaffold-run`) should wait until after manifest import, or whether it belongs before `experiment run` UX stabilizes.

### What should be done in the future

- Implement Phase A next and check off its tasks only after tests pass.

### Code review instructions

- Review `tasks.md` in the RESEARCHCTL-002 ticket.
- Compare the phases against `design-doc/01-cpu-gpu-codesign-experiment-implementation-guide.md`.

### Technical details

Task file:

```text
ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/tasks.md
```

## Step 5: Implement Phase A Codesign Run Specs and Event Streams

Phase A created the first production Go packages for the CPU/GPU codesign experiment runtime. The new `pkg/codesign/spec` package defines the serializable `CodesignRun` input model that later simulator and CLI packages will consume. The new `pkg/codesign/events` package defines the event stream vocabulary and reducer helpers that mirror the JavaScript reference implementation's `EventStream` and `GroupedEventStream`.

This step intentionally stayed below the simulator layer. It gives later phases a typed run specification, strict decoders, structural validation, fixtures, and deterministic event stream operations without introducing devices, policies, metrics, or CLI side effects yet.

### Prompt Context

**User prompt (verbatim):** (same as Step 4)

**Assistant interpretation:** After creating detailed phases, implement the first phase and record the work with validation and commits.

**Inferred user intent:** The user wants implementation to proceed sequentially with clear checkpoints and diary evidence.

**Commit (code):** fb6bdb24c866843d12706945bf3c39c4bd98aded — "Implement codesign run specs and events"

### What I did

- Added `pkg/codesign/spec`.
- Defined `RunSpec`, `TopologySpec`, `DeviceSpec`, `WorkloadSpec`, `StageSpec`, `PolicySpec`, and `MetricSpec`.
- Added constants for schema version `1` and kind `CodesignRun`.
- Added strict YAML and JSON decoding helpers.
- Added `ReadRun`, `WriteRunYAML`, and `WriteRunJSON`.
- Added `ValidateRun` for root fields, topology, workload, stage values, policy type, metrics, duplicate device IDs, duplicate stage IDs, and supported-device references.
- Added `testdata/codesign/valid_two_device/run.yaml` mirroring the JavaScript `exp-001-two-device.run.js` scenario.
- Added invalid fixtures for missing root fields and invalid workload/stage structure.
- Added spec decode, round-trip, strict decoder, and validation tests.
- Added `pkg/codesign/events`.
- Defined `Event`, `Stream`, and `GroupedStream`.
- Added `OfType`, `Where`, `Count`, `Sum`, `Mean`, `Percentile`, `GroupBy`, grouped `Count`, and grouped `Mean`.
- Added event reducer tests, including deterministic nearest-rank percentile behavior.
- Ran logcopter generation/check so the new `pkg/codesign/*` packages have generated logcopter files.

### Why

- Every later phase needs a stable run spec and event vocabulary.
- The JavaScript reference starts with event stream helpers and run specs/builders; this Go implementation follows the same order but uses typed structs and strict decoding.

### What worked

- Focused tests passed for `pkg/codesign/spec` and `pkg/codesign/events`.
- Full repository tests passed with `GOWORK=off go test ./... -count=1`.
- `make logcopter-check` passed after running `make logcopter-generate`.

### What didn't work

- N/A

### What I learned

- The run spec can be kept independent from `pkg/research/spec` by using plain string experiment IDs for now. The bridge phase can map those IDs into `research/spec.ID` later.
- The JavaScript percentile behavior uses nearest-rank selection. I preserved that behavior instead of switching to interpolated percentiles, because later golden tests should match the reference model.

### What was tricky to build

- Strict YAML decoding with `KnownFields(true)` works well for typed structs while still allowing free-form `config` maps on devices, policies, and metrics.
- Validation should not mutate the run spec. I avoided filling an empty policy ID during validation so the validator remains side-effect free.

### What warrants a second pair of eyes

- Review whether `PolicySpec.ID` should become required in Phase B or stay optional with the policy type as the default runtime ID.
- Review whether `ExperimentID` should use `research/spec.ID` directly or remain a string to keep `pkg/codesign/spec` independent.

### What should be done in the future

- Implement Phase B: registry, devices, policies, and metrics.
- Reuse the `valid_two_device` fixture as the first simulator fixture in Phase C.

### Code review instructions

- Start with `pkg/codesign/spec/types.go`.
- Then review `pkg/codesign/events/events.go`.
- Validate with:
  - `GOWORK=off go test ./pkg/codesign/spec ./pkg/codesign/events -count=1`
  - `GOWORK=off go test ./... -count=1`
  - `make logcopter-check`

### Technical details

Validation commands run:

```bash
GOWORK=off go test ./pkg/codesign/spec ./pkg/codesign/events -count=1
GOWORK=off go test ./... -count=1
make logcopter-generate
make logcopter-check
```
