---
Title: Glossary for implementation language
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
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/design-doc/01-cpu-gpu-codesign-experiment-implementation-guide.md
      Note: Terms being clarified
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/lib/codesign-bridge.js
      Note: Source for bridge/thin bridge explanation
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/projects/offload-breakeven.project.js
      Note: Source for offload hypothesis example
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/tier3-ladder.js
      Note: Source for hardware ladder/promote-to-Blackwell language
ExternalSources: []
Summary: Glossary explaining selected terms used in the CPU/GPU codesign experiment implementation guide, including source/rationale for each term.
LastUpdated: 2026-06-30T14:28:43.745213414-07:00
WhatFor: Use to clarify non-obvious wording and metaphors in the RESEARCHCTL-002 implementation guide.
WhenToUse: Read when reviewing or editing the implementation guide language, especially before turning terms into API names or task labels.
---


# Glossary for Implementation Language

## Goal

This glossary explains selected terms used in the RESEARCHCTL-002 CPU/GPU codesign experiment implementation guide. For each term, it states what the term means in this ticket, where the definition came from, and whether the term is a source term, a derived metaphor, or my own explanatory label.

## Context

The guide combines three kinds of language:

- **Source language** from the provided CPU/GPU architecture conversation and JavaScript reference implementation.
- **Implementation language** from the current Go `researchctl` codebase.
- **Explanatory language** I chose while writing the guide to make architecture boundaries clearer for a new intern.

Not every phrase is intended to become an API name. Some phrases are teaching metaphors or prose labels. If a term should be promoted into a package, command, or file name, prefer the explicit API names proposed in the guide.

## Quick Reference Table

| Term | Meaning in this ticket | Origin / why this word |
| --- | --- | --- |
| hardware ladder | A staged sequence of increasingly expensive and realistic hardware backends used to validate a scheduling policy. | Derived from the source doc’s phrase “Cheap architecture ladder” and from `tier3-ladder.js`; chosen because each step climbs toward more expensive/final validation. |
| offload hypothesis | A research claim about when work should move from CPU to an accelerator. | Derived from the source project examples and research graph concepts: e.g. “GPU offload wins once compute exceeds transfer overhead.” |
| graduate a policy | Move a scheduling policy from a cheaper validation tier to a more expensive/realistic tier after it passes evidence gates. | My prose label, inspired by the ladder model and `tier3-ladder.js` language about promoting to Blackwell after H100 confirmation. |
| bridge files | Reference JS files that connect the codesign simulator domain to the researchctl graph/artifact domain. | Concrete file-based term for `bridge.js` and `lib/codesign-bridge.js` in the curated source tree. |
| crucial | Very important because downstream design depends on it; not a formal technical term. | Ordinary English emphasis I used to flag the central architecture boundary. |
| product idea | A user-visible design insight about how the tool should behave, not just an internal implementation detail. | My explanatory label for the core workflow value: simulation data becomes research evidence. |
| thin bridge | A small adapter layer that translates run outputs into manifests/evidence without merging the simulator and graph models. | Standard software-architecture wording used here because the reference bridge file is intentionally small and narrow. |

## Detailed Entries

### hardware ladder

**Definition in this ticket:** A hardware ladder is the ordered validation path for CPU/GPU codesign policies. It starts with cheap, controllable environments and moves toward expensive, high-fidelity hardware only after earlier stages produce useful evidence.

In the guide, the ladder is:

1. pure CPU simulator,
2. trace replay,
3. Apple MLX / unified memory,
4. cheap CUDA hardware such as RTX/L4/A10/L40S,
5. H100/H200 short runs,
6. Blackwell final validation.

**Where it came from:** This is partly source language and partly a derived label. The provided CPU/GPU architecture document contains the phrase “Cheap architecture ladder for CPU-GPU codesign.” The curated reference implementation also has `sources/02-reference-js-implementation/combined/tier3-ladder.js`, which explicitly models tiers such as `cpu_sim`, `mlx`, `rtx_consumer`, `h100`, and `b200`.

**Why “ladder”:** I used “ladder” because the validation process climbs one rung at a time. Each rung is more expensive and more realistic than the previous one. The metaphor matters: you do not jump directly to Blackwell if the policy fails in the simulator. You climb only when the evidence justifies it.

**Not intended meaning:** It does not mean a Kubernetes-style scheduling ladder, a compiler pass ladder, or a formal standards term. It is a local project metaphor grounded in the source document and JS example file.

### offload hypothesis

**Definition in this ticket:** An offload hypothesis is a testable research claim about when a workload stage should run on CPU versus an accelerator such as GPU, NPU, FPGA, or an edge accelerator.

Example:

> GPU offload wins once compute cost exceeds transfer and launch overhead.

This is a hypothesis because it can be supported or rejected by experiments. It is about “offload” because the central decision is whether work leaves the CPU path and moves to another device.

**Where it came from:** This comes from both the research graph model and the JavaScript reference projects. The current Go model has `HypothesisSpec` and `ExperimentSpec` in `pkg/research/spec/types.go`. The reference file `combined/projects/offload-breakeven.project.js` contains the claim “GPU offload wins once compute exceeds transfer overhead” and links it to experiment `EXP-001`.

**Why this phrase:** I used “offload hypothesis” instead of just “hypothesis” because the project’s experiment domain is specifically CPU/GPU/off-CPU placement. The qualifier helps distinguish these claims from unrelated research claims.

**Not intended meaning:** It does not mean the implementation must only support GPU offload. The same pattern should later apply to MLX, ROCm, NPU, FPGA, edge accelerators, or trace replay.

### graduate a policy

**Definition in this ticket:** To graduate a policy means to move a scheduling policy from one validation tier to the next after it has enough evidence at the current tier. For example, after a policy behaves correctly in the CPU simulator, it can graduate to MLX or cheap CUDA; after it survives H100/H200 checks, it can graduate to Blackwell validation.

**Where it came from:** This is my explanatory phrase, not a direct source term. It is based on the hardware ladder concept and the source file `combined/tier3-ladder.js`, whose final decision text says to “Promote to Blackwell only after the H100 tier confirms the ranking.” I chose “graduate” because it suggests passing a stage and becoming eligible for the next one.

**Why not just “promote”:** “Promote” appears in the reference project language and is also a good word. I used “graduate” in the guide to emphasize evidence-based progression. If this becomes an API or command, `promote` may be clearer than `graduate` because it is shorter and already appears in the reference language.

**Not intended meaning:** It does not mean automatic production deployment. It only means “ready for the next experiment tier.” A policy can graduate to H100 and still fail before Blackwell.

### bridge files

**Definition in this ticket:** Bridge files are the JavaScript reference files that connect two otherwise separate domains:

- the **codesign simulation domain**, which produces runs, events, and metrics;
- the **researchctl graph domain**, which tracks hypotheses, experiments, evidence, decisions, and reports.

The bridge files translate run results into run manifests and evidence-ready summaries.

**Where it came from:** This is a concrete file-based label. The curated source tree includes:

- `sources/02-reference-js-implementation/combined/bridge.js`
- `sources/02-reference-js-implementation/combined/lib/codesign-bridge.js`

The second file defines `runExperimentSim`, `writeRunManifest`, and `readRunManifest`. Those functions are the clearest example of the bridge role.

**Why this phrase:** I used “bridge files” because these files literally bridge the simulator and research graph. It is not just a metaphor; it corresponds to named source files in the bundle.

**Not intended meaning:** It does not mean all files containing integration code are automatically “bridge files.” In this ticket, it refers to the small adapter layer between simulation output and researchctl evidence/artifacts.

### crucial

**Definition in this ticket:** “Crucial” means that a point is structurally important enough that the rest of the design depends on it. In the phrase “crucial product idea,” I meant: if we get this idea wrong, the implementation will likely mix responsibilities and become hard to extend.

**Where it came from:** This is ordinary English emphasis I chose while writing the guide. It is not a term from the source files, not a formal architecture pattern, and not intended as an API name.

**Why this word:** I used it to direct the intern’s attention to the central boundary: experiment runtimes should produce artifacts/manifests; researchctl should consume those artifacts as evidence. That boundary is more important than any individual struct name.

**Alternative wording:** If the word feels too dramatic, “central,” “load-bearing,” or “design-critical” would be more precise.

### product idea

**Definition in this ticket:** A product idea is a user-visible workflow insight: what the tool is for, how a user experiences it, and what value the system provides beyond internal code structure.

In this ticket, the product idea is:

> A CPU/GPU experiment run should not just emit benchmark numbers. It should become research evidence that can update experiment status, support or reject hypotheses, justify decisions, and render into reports.

**Where it came from:** This is my explanatory label. It is derived from how the JavaScript reference combines `codesign-kernel.js`, `codesign-bridge.js`, and `offload-breakeven.project.js`. The source implementation demonstrates a product workflow even though it does not call it a “product idea.”

**Why this phrase:** I chose “product idea” to distinguish the workflow from a pure implementation detail. “Write a manifest” is implementation. “Turn simulation results into evidence for a research decision” is product behavior.

**Not intended meaning:** It does not mean product-management roadmap language, market positioning, or UX copy. It means the core user-facing concept the implementation must preserve.

### thin bridge

**Definition in this ticket:** A thin bridge is a small adapter layer that translates between domains without owning either domain. It should know just enough about simulator output and researchctl evidence to produce manifests or patch plans.

In the proposed Go design, the thin bridge should:

- read a run manifest,
- find the matching `ExperimentSpec`,
- create or suggest an `EvidenceSpec`,
- attach artifact references,
- suggest status updates when required metrics are present.

It should not:

- implement scheduling policies,
- compute simulator metrics itself,
- perform structural graph validation from scratch,
- mutate hand-authored project files without a plan,
- embed CUDA/MLX/eBPF backend logic.

**Where it came from:** This is standard software-architecture phrasing applied to the concrete reference files. `combined/lib/codesign-bridge.js` is short and narrow: it runs a codesign app, summarizes metrics, and writes/reads a manifest. That smallness is why I called it “thin.”

**Why this phrase:** “Thin bridge” communicates both connection and restraint. The bridge connects the simulator to researchctl, but it should stay small. If it grows too large, it becomes a second simulator or a second graph engine.

**Not intended meaning:** It does not mean “unimportant.” Thin can still be load-bearing. In this design, the bridge is thin but important because it preserves domain separation.

## Usage Guidance

When editing the implementation guide:

- Keep **hardware ladder** if discussing staged validation across backends.
- Use **offload hypothesis** only for testable CPU/accelerator placement claims.
- Prefer **promote** or **graduate** consistently if turning the idea into UI text.
- Use **bridge** for the adapter between run artifacts and graph evidence.
- Avoid using **crucial** too often; reserve it for load-bearing design points.
- Use **product idea** only when describing user-visible workflow value.
- Use **thin bridge** when emphasizing that the adapter should stay small and not absorb simulator or graph responsibilities.

## Related Files

- `design-doc/01-cpu-gpu-codesign-experiment-implementation-guide.md`
- `sources/02-reference-js-implementation/combined/tier3-ladder.js`
- `sources/02-reference-js-implementation/combined/lib/codesign-bridge.js`
- `sources/02-reference-js-implementation/combined/projects/offload-breakeven.project.js`
- `sources/02-reference-js-implementation/reference-docs/01-cpu-gpu-codesign-architectures.md`

## Additional API Terms Introduced During Implementation

### `CodesignRun`

The serializable YAML/JSON input document consumed by the codesign simulator. It came from the JavaScript run examples in the reference bundle and is now a Go type in `pkg/codesign/spec`.

### `cpu-sim`

The deterministic, CI-friendly backend used for the first implementation. It models device scheduling and timing without depending on GPU drivers, hardware counters, MLX, CUDA, or eBPF.

### `run_manifest.json`

The compact artifact that bridges the simulator world into the research graph world. It records run ID, experiment ID, backend, event count, metrics, artifact paths, and a config hash.

### Patch plan

A reviewable, non-mutating description of graph changes that would add manifest-backed evidence and possibly move an experiment to review. It preserves the guide's “thin bridge” principle by keeping manifest import separate from direct project-file mutation.
