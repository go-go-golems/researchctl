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
    - Path: cmd/researchctl/cmds/experiment.go
      Note: Phases E/F experiment CLI commands (commit c5915cbb4cccc0cd802fd12a040fa949a9848017)
    - Path: pkg/codesign/artifacts/manifest.go
      Note: Phase D run manifest and artifact writer (commit a80435ecfe0710622067b46583dddc4b68b64e1d)
    - Path: pkg/codesign/events/events.go
      Note: Phase A event stream helpers (commit fb6bdb24c866843d12706945bf3c39c4bd98aded)
    - Path: pkg/codesign/registry/types.go
      Note: Phase B registry contracts (commit 628d6e86f08c4a0c3f82e50b815f64add68cbf39)
    - Path: pkg/codesign/simulator/simulator.go
      Note: Phase C deterministic CPU simulator (commit 932e6d1d6451d812bde005b06f3555da38eb2272)
    - Path: pkg/codesign/spec/types.go
      Note: Phase A codesign run spec and validation (commit fb6bdb24c866843d12706945bf3c39c4bd98aded)
    - Path: pkg/research/experimentrun/bridge.go
      Note: Phase F manifest import patch planner (commit c5915cbb4cccc0cd802fd12a040fa949a9848017)
    - Path: pkg/research/render/render.go
      Note: Phase G codesign metric report block (commit 62fe51e36fb6960474fe23b7258dff426ed097c5)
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

## Step 6: Implement Phase B Registry, Devices, Policies, and Metrics

Phase B added the runtime extension layer that the simulator needs before it can execute a run spec. The new registry package defines the contracts for devices, scheduling policies, and metrics, while the built-in packages provide deterministic implementations of the two-device offload vocabulary from the JavaScript reference.

The goal was to keep all built-ins small and testable: devices estimate without mutating state, only selected devices mutate when a task runs, policies choose from precomputed candidates, and metrics reduce event streams without knowing about the simulator internals.

### Prompt Context

**User prompt (verbatim):** "continue all phases"

**Assistant interpretation:** Continue implementing the RESEARCHCTL-002 phases sequentially, with tests, commits, and diary/bookkeeping updates.

**Inferred user intent:** The user wants the implementation guide turned into working Go code across all remaining phases, not just another planning pass.

**Commit (code):** 628d6e86f08c4a0c3f82e50b815f64add68cbf39 — "Implement codesign registry devices policies and metrics"

### What I did

- Added `pkg/codesign/registry` with `Device`, `Policy`, `Metric`, factories, runtime structs, and duplicate-safe registration.
- Added built-in devices: `simple_device` and `bandwidth_device`.
- Added built-in policies: `first_available`, `min_finish_time`, `round_robin`, and `prefer_accel_unless_small`.
- Added built-in metrics: `request_count`, `latency_p95`, and `tasks_by_device`.
- Added `pkg/codesign/builtin` to assemble the default registry.
- Added focused tests for registration, estimates, state mutation, policy choice, no-candidate errors, and metric reducers.

### Why

- The simulator should depend on interfaces and registered built-ins rather than hard-coded switch statements.
- This mirrors the JavaScript reference registry while keeping future real backends and custom policies extensible.

### What worked

- Focused `pkg/codesign/...` tests passed.
- Logcopter generation produced the expected package log files.

### What didn't work

- N/A

### What I learned

- Keeping `Estimate` side-effect free makes policy tests straightforward and prevents scheduling decisions from accidentally advancing device clocks.

### What was tricky to build

- `round_robin` needs internal policy state while other policies are stateless. The registry creates policy instances per run so that state does not leak across simulations.

### What warrants a second pair of eyes

- Review the exact `bandwidth_device` cost model before treating it as anything more than a simple simulator approximation.

### What should be done in the future

- Add richer cost models only after the deterministic `cpu-sim` loop is validated end to end.

### Code review instructions

- Start with `pkg/codesign/registry/types.go`, then review the built-ins in `devices`, `policies`, and `metrics`.
- Validate with `GOWORK=off go test ./pkg/codesign/... -count=1`.

### Technical details

- This phase intentionally does not execute run specs; it only provides runtime objects and reducers for Phase C.

## Step 7: Implement Phase C CPU Simulator Interpreter

Phase C connected the Phase A spec/event model and the Phase B registry into an executable deterministic simulator. The interpreter now builds devices and policies from a `CodesignRun`, schedules fixed workloads, emits lifecycle events, and computes configured metrics.

This created the first end-to-end experiment runtime while still staying local, deterministic, and CI-friendly.

### Prompt Context

**User prompt (verbatim):** (same as Step 6)

**Assistant interpretation:** Continue through the implementation phases after Phase B.

**Inferred user intent:** The user wants the guide's simulator pseudocode implemented as production Go with validation tests.

**Commit (code):** 932e6d1d6451d812bde005b06f3555da38eb2272 — "Implement codesign CPU simulator interpreter"

### What I did

- Added `pkg/codesign/simulator`.
- Implemented `Interpreter.Run(ctx, spec)` with deterministic run IDs for tests.
- Emitted `run_started`, `request_submitted`, `scheduler_decision`, `task_started`, `task_completed`, `request_completed`, and `run_finished` events.
- Included candidate scores, decision reason, task duration, and request latency in event metadata.
- Added simulator tests against the two-device fixture, including event counts, ordering, p95 latency, device routing, and no-candidate errors.

### Why

- The simulator is the first executable proof that the run spec, registry, devices, policies, metrics, and event stream contracts fit together.

### What worked

- The compute-heavy two-device fixture routes most tasks to the accelerator under `min_finish_time`.
- Metric reducers work on the event stream produced by the simulator.

### What didn't work

- N/A

### What I learned

- Keeping simulator output as events plus metrics makes later artifact writing and graph bridging simple; they do not need simulator internals.

### What was tricky to build

- The scheduler needs candidate estimates without mutating devices, then must mutate only the selected device. The registry device interface made that separation explicit.

### What warrants a second pair of eyes

- Review event timestamps and duration semantics before using these numbers for real performance claims.

### What should be done in the future

- Persist run outputs as durable artifacts and manifests.

### Code review instructions

- Start with `pkg/codesign/simulator/simulator.go` and `pkg/codesign/simulator/simulator_test.go`.
- Validate with `GOWORK=off go test ./pkg/codesign/simulator -count=1`.

### Technical details

- The simulator currently supports the deterministic `fixed` workload style used by the reference run.

## Step 8: Implement Phases D-F Artifacts, Experiment CLI, and Manifest Bridge

Phases D through F turned the simulator into an operator-facing workflow. Runs can now be executed from the CLI, persisted into deterministic artifact directories, and converted into research graph patch plans without mutating hand-authored project files.

The bridge remains deliberately thin: it reads a manifest, finds the matching experiment, creates evidence metadata, and suggests a status transition when required metrics are present.

### Prompt Context

**User prompt (verbatim):** (same as Step 6)

**Assistant interpretation:** Continue from simulator execution into artifact persistence, CLI workflow, and research graph import planning.

**Inferred user intent:** The user wants the actual CPU/GPU experiment loop to be usable from `researchctl`, including evidence handoff back into the research project graph.

**Commit (code):** a80435ecfe0710622067b46583dddc4b68b64e1d — "Implement codesign run artifacts and manifests"

**Commit (code):** c5915cbb4cccc0cd802fd12a040fa949a9848017 — "Add codesign experiment CLI and manifest bridge"

### What I did

- Added `pkg/codesign/artifacts` with `RunManifest`, `ArtifactRef`, manifest JSON helpers, event JSONL helpers, config hashing, and deterministic run artifact writing.
- Added golden manifest tests for the offload break-even fixture.
- Added `researchctl experiment` with `run`, `scaffold-run`, and dry-run `import-manifest` subcommands.
- Added `examples/codesign/runs/offload-breakeven.yaml`.
- Added `pkg/research/experimentrun` with patch-plan types, stable evidence ID generation, required-metric detection, and golden patch-plan tests.
- Added CLI tests for successful runs, invalid specs, scaffolded specs, and manifest import.

### Why

- The user-facing experiment loop needs durable outputs, not just in-memory simulator results.
- Manifest import must be reviewable before writing to project YAML because research graphs are hand-authored source material.

### What worked

- `experiment run` writes `run.yaml`, `run_manifest.json`, and optional `events.jsonl`.
- `experiment import-manifest --dry-run` emits an `add-evidence` patch and an `update-experiment-status` patch when the manifest covers required metrics.

### What didn't work

- `make lint` initially failed because one artifact test file had compact one-line `if` statements that were not gofmt-formatted. Running `gofmt -w pkg/codesign/artifacts/manifest_test.go` fixed it.

### What I learned

- The manifest path should be treated as provenance and kept in `EvidenceSpec.ArtifactRefs`; the full event stream remains an artifact, not graph content.

### What was tricky to build

- The CLI import command should not mutate project files yet. I made it require `--dry-run` so callers cannot accidentally assume persistence exists before safe patch application is designed.

### What warrants a second pair of eyes

- Review whether stable evidence IDs should include a config hash prefix in addition to experiment ID and run ID.

### What should be done in the future

- Add a safe `--apply` mode only after patch application can preserve comments/formatting or use generated graph fragments.

### Code review instructions

- Review `pkg/codesign/artifacts/manifest.go`, then `cmd/researchctl/cmds/experiment.go`, then `pkg/research/experimentrun/bridge.go`.
- Validate with `GOWORK=off go test ./pkg/codesign/artifacts ./pkg/research/experimentrun ./cmd/researchctl/cmds -count=1`.

### Technical details

Smoke command shape:

```bash
researchctl experiment run examples/codesign/runs/offload-breakeven.yaml --out /tmp/run --events --run-id smoke-001
researchctl experiment import-manifest testdata/fixtures/codesign_manifest_project/project.yaml /tmp/run/experiments/EXP-001/runs/smoke-001_cpu-sim/run_manifest.json --dry-run
```

## Step 9: Implement Phase G Reports, Completion Integration, and Docs

Phase G connected manifest-backed experiment outputs to the review and reporting layers. Reports can now render codesign metric summaries, and completion rules understand manifest-backed evidence well enough to verify that any attached manifest evidence covers required experiment metrics.

I also documented the new experiment workflow in the README, embedded Glazed help, the implementation guide, and the glossary.

### Prompt Context

**User prompt (verbatim):** (same as Step 6)

**Assistant interpretation:** Finish the remaining implementation phase by integrating the experiment loop with reports, review rules, and user-facing documentation.

**Inferred user intent:** The user wants an end-to-end implementation that is discoverable, reviewable, and validated, not only runtime packages.

**Commit (code):** 62fe51e36fb6960474fe23b7258dff426ed097c5 — "Render codesign metrics and document experiment workflow"

### What I did

- Added the `codesign-metrics` report block.
- Added a manifest-backed fixture project and golden Markdown report.
- Extended the `done-experiment` rule to recognize manifest-backed evidence and required manifest metrics.
- Added rule tests for manifest-backed experiment completion.
- Added `cmd/researchctl/doc/codesign-experiments.md`.
- Updated `README.md`, the RESEARCHCTL-002 guide, and the glossary.

### Why

- The experiment workflow is incomplete unless results can appear in reports and completion gates.
- Documentation makes the new CLI loop discoverable through both README and embedded help.

### What worked

- Render golden tests passed with the new codesign metric table.
- The manifest-backed completion fixture passes `check-done`.

### What didn't work

- The first report rendering showed `No codesign metric evidence selected` because YAML decoded metric objects as the named `spec.JsonObject` type, not plain `map[string]any`. I updated render and rules helpers to handle both forms.

### What I learned

- Metadata helpers must account for `spec.JsonObject` when reading YAML-backed projects. Otherwise evidence metadata looks present in debug output but fails type assertions.

### What was tricky to build

- Report block filtering uses graph nodes and report block references. The metric block had to preserve the existing selection behavior while reading nested, weakly typed metadata.

### What warrants a second pair of eyes

- Review whether `codesign-metrics` should format structured metric values as inline JSON or as nested tables for readability.

### What should be done in the future

- Add richer report blocks once real hardware backends introduce more metric families.

### Code review instructions

- Review `pkg/research/render/render.go`, `pkg/research/rules/rules.go`, and `testdata/fixtures/codesign_manifest_evidence_project/project.yaml`.
- Validate with `GOWORK=off go test ./pkg/research/render ./pkg/research/rules -count=1`.

### Technical details

Validation and smoke commands run:

```bash
GOWORK=off go test ./... -count=1
make test
make logcopter-check
make lint
researchctl experiment run examples/codesign/runs/offload-breakeven.yaml --out /tmp/run --events --run-id smoke-001
researchctl experiment import-manifest testdata/fixtures/codesign_manifest_project/project.yaml /tmp/run/experiments/EXP-001/runs/smoke-001_cpu-sim/run_manifest.json --dry-run
researchctl check-done EXP-001 --project testdata/fixtures/codesign_manifest_evidence_project/project.yaml
researchctl render RPT-CODESIGN --project testdata/fixtures/codesign_manifest_evidence_project/project.yaml
```
