---
Title: 'Glossary Addendum: Experiment Implementation Terms'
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
      Note: Guide whose terms are clarified by the glossary addendum
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/bridge.js
      Note: Source provenance for bridge/glue-code language
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/lib/codesign-bridge.js
      Note: Source provenance for run-manifest bridge behavior
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/projects/offload-breakeven.project.js
      Note: Source provenance for offload hypothesis wording
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/tier3-ladder.js
      Note: Source provenance for hardware ladder and promote-to-Blackwell language
ExternalSources: []
Summary: Glossary addendum explaining selected terms used in the CPU/GPU codesign experiment implementation guide, including why each term was chosen and where it came from.
LastUpdated: 2026-06-30T14:28:43.745213414-07:00
WhatFor: Use when reviewing the implementation guide language or aligning future ticket docs on terminology.
WhenToUse: Read when a phrase such as hardware ladder, offload hypothesis, graduate a policy, bridge files, product idea, or thin bridge feels ambiguous.
---


# Glossary Addendum: Experiment Implementation Terms

## Goal

This glossary explains a small set of phrases used in the CPU/GPU codesign experiment implementation guide. For each phrase, it records:

- what I meant by the phrase,
- where the idea came from,
- whether the wording is borrowed from a source, adapted from a source, or chosen as my own shorthand,
- how to use or avoid the phrase in future documents.

I did **not** read or modify the existing glossary file. This document is a second glossary/addendum, as requested.

## Context

The implementation guide combines three sources of terminology:

1. The user-provided CPU/GPU architecture conversation in `sources/01-chatgpt-cpu-gpu-codesign-architectures.md` and the copied reference `sources/02-reference-js-implementation/reference-docs/01-cpu-gpu-codesign-architectures.md`.
2. The JavaScript reference implementation, especially:
   - `sources/02-reference-js-implementation/combined/tier3-ladder.js`
   - `sources/02-reference-js-implementation/combined/tier2-program.js`
   - `sources/02-reference-js-implementation/combined/bridge.js`
   - `sources/02-reference-js-implementation/combined/lib/codesign-bridge.js`
   - `sources/02-reference-js-implementation/combined/projects/offload-breakeven.project.js`
3. My synthesis while writing the implementation guide, especially when naming architectural boundaries and workflow steps.

The important distinction: some words are literal names from source files, some are adapted from source text, and some are my explanatory phrasing.

## Quick Reference Table

| Term | Short meaning | Origin of wording | Should future docs keep it? |
| --- | --- | --- | --- |
| hardware ladder | A staged sequence of increasingly expensive/realistic hardware backends | Adapted from `tier3-ladder.js` and the architecture source's tiered hardware recommendation | Yes, but define it on first use |
| offload hypothesis | A research claim about when work should move from CPU to accelerator/GPU | Adapted from the offload break-even project and CPU/GPU architecture context | Yes |
| graduate a policy | Promote a scheduling policy from cheap validation tiers to more expensive hardware tiers | My phrase, based on `tier3-ladder.js` using “Promote to Blackwell” | Use carefully; define as “promote” if unclear |
| bridge files | Files whose purpose is to glue simulation outputs to researchctl project/evidence inputs | Literal file names and comments: `bridge.js`, `codesign-bridge.js`, “glue code” | Yes |
| crucial | Important enough that the design would be wrong or much less useful without it | My emphasis word, not a domain term | Avoid overusing; replace with “required” when possible |
| product idea | The user-visible workflow/value proposition, not merely an implementation detail | My product/design synthesis | Use only when discussing user-facing workflow value |
| thin bridge | A small adapter layer that translates between two domains without owning either domain | My architecture phrase, backed by the small bridge files and their “glue code” role | Yes, but explain it as an adapter |

## Term Entries

## Hardware ladder

### Definition

A **hardware ladder** is a staged validation sequence where the same scheduling or placement idea is tested first on cheap, deterministic, and easy-to-debug environments, then gradually on more expensive and realistic hardware.

In this project, the ladder is approximately:

```text
CPU simulator
  -> trace replay
  -> Apple MLX / unified memory
  -> cheap CUDA hardware such as RTX/L4/A10
  -> H100/H200 short runs
  -> Blackwell/B200/GB200 final validation
```

### What I meant in the guide

When the guide says “hardware ladder,” it means: do not spend Blackwell time until the scheduler policy has already survived cheaper validation stages. Each rung answers a different question:

- CPU simulator: does the policy make coherent scheduling decisions under a cost model?
- trace replay: does it handle realistic arrival/stage patterns?
- MLX/M-series: does it behave sensibly with unified memory?
- cheap CUDA: does it survive real launch/copy/stream costs?
- H100/H200: does it survive a closer datacenter GPU proxy?
- Blackwell: does it work on the final target?

### Where the term came from

The word **ladder** was chosen in direct reference to the JavaScript file:

```text
sources/02-reference-js-implementation/combined/tier3-ladder.js
```

That file defines `TIERS` and a project named `Hardware validation ladder`. It also contains the decision title `Promote to Blackwell only after the H100 tier confirms the ranking`. So “ladder” was not invented from nowhere; it was already present in the reference implementation as a named concept.

The architecture source also uses tiered reasoning, even if not always with the exact word “ladder”: it recommends pure CPU simulation first, then MLX/M-series, then cheaper NVIDIA/RTX/cloud devices, then H100/H200, then Blackwell final runs.

### How to use the term

Use “hardware ladder” when talking about **validation sequence**, not when talking about a hardware taxonomy in general.

Good:

> Run the policy on the hardware ladder before paying for Blackwell validation.

Less precise:

> The hardware ladder includes every accelerator in the world.

For broad hardware catalogs, use “hardware matrix” or “backend matrix” instead.

## Offload hypothesis

### Definition

An **offload hypothesis** is a research claim about when work should be executed on the CPU versus offloaded to a GPU, accelerator, NPU, FPGA, or other backend.

A typical offload hypothesis is:

> GPU offload wins once compute cost exceeds transfer and launch overhead.

### What I meant in the guide

When the guide says “offload hypothesis,” it refers to the claim under test, not the scheduling implementation itself. The implementation runs experiments to produce evidence that supports, rejects, or refines the hypothesis.

In `researchctl` terms, the offload hypothesis is represented as a `HypothesisSpec`, linked to one or more `ExperimentSpec` entries and eventually to `EvidenceSpec` artifacts.

### Where the term came from

The phrase is adapted from the provided source context and from the reference project:

```text
sources/02-reference-js-implementation/combined/projects/offload-breakeven.project.js
```

That file creates a project named `CPU/GPU offload break-even` and defines the hypothesis:

```text
GPU offload wins once compute exceeds transfer overhead
```

The architecture source also repeatedly frames the problem as CPU/GPU placement, CPU/GPU split, host-device overlap, memory placement, and “when GPU offload beats CPU execution after transfer overhead is included.”

### How to use the term

Use the term when referring to the **claim being tested**.

Example:

```text
H-001 is the offload hypothesis. EXP-001 tests it using a two-device simulator. EVD-001 records the run manifest as evidence.
```

Do not use it as a synonym for “offload policy.” The policy is the algorithm; the hypothesis is the claim about expected behavior.

## Graduate a policy

### Definition

To **graduate a policy** means to promote a scheduling or placement policy from a cheaper validation tier to a more expensive or realistic hardware tier after it has passed the earlier tier’s checks.

For example:

```text
cpu-sim policy validation passes
  -> graduate the policy to MLX
  -> graduate it to cheap CUDA
  -> graduate it to H100/H200
  -> graduate it to Blackwell final validation
```

### What I meant in the guide

I used “graduate” as shorthand for “advance to the next rung of the hardware ladder.” The word implies that the policy has earned the right to be tested in a more expensive environment because it already met criteria in a cheaper one.

### Where the term came from

This exact phrase was my wording. It was not a literal term copied from the source files.

However, it was based on the reference implementation’s concept in:

```text
sources/02-reference-js-implementation/combined/tier3-ladder.js
```

That file uses the decision title:

```text
Promote to Blackwell only after the H100 tier confirms the ranking
```

“Graduate” is therefore my metaphorical synonym for “promote after confirmation.” I chose it because it conveys staged qualification: the policy must pass one tier before moving to the next.

### How to use the term

Use it in prose when explaining workflow. For more formal specifications, prefer “promote” or “advance.”

Informal prose:

> Once the policy has stable simulator evidence, graduate it to the MLX backend.

More formal acceptance criterion:

> Promote the policy to the next backend only if p95 latency ranking and task distribution remain within the configured tolerance.

## Bridge files

### Definition

**Bridge files** are files that connect two otherwise separate domains. In this ticket, the domains are:

1. the codesign simulation domain, and
2. the `researchctl` research graph domain.

A bridge file does not own the simulator and does not own the research graph. It translates between them.

### What I meant in the guide

When I wrote “bridge files,” I meant the specific JavaScript files whose job is to glue simulation results to researchctl artifacts:

```text
sources/02-reference-js-implementation/combined/bridge.js
sources/02-reference-js-implementation/combined/lib/codesign-bridge.js
```

The most important one for implementation is `lib/codesign-bridge.js`, which defines:

- `runExperimentSim(codesignApp)`,
- `writeRunManifest(filePath, run)`,
- `readRunManifest(filePath)`.

### Where the term came from

The term comes from literal file names in the reference implementation:

- `bridge.js`
- `codesign-bridge.js`

It is also supported by the comment in `combined/bridge.js`, which describes the bridge as “glue code that lives alongside project scripts, not inside either core.” That wording directly shaped the guide’s interpretation.

### How to use the term

Use “bridge files” when pointing to these source references. Use “bridge layer” when discussing the architectural concept.

Example:

> The bridge files show how a simulator run becomes a run manifest, and how that manifest later becomes researchctl evidence.

## “Crucial”

### Definition

In the phrase “crucial product idea,” I used **crucial** in its ordinary English sense: essential, decisive, or important enough that the design would be substantially wrong without it.

It is not a special technical term in this project.

### What I meant in the guide

I meant that the separation between simulation and research graph is not a cosmetic design preference. It is a central requirement:

- experiments are side-effectful and produce artifacts,
- project loading should remain deterministic and safe,
- the research graph should refer to artifacts as evidence,
- future MLX/CUDA/eBPF backends should produce the same manifest shape without rewriting `ResearchProjectSpec`.

That separation is “crucial” because merging these concerns would make the product harder to test, harder to trust, and harder to extend.

### Where the word came from

This was my emphasis word. It was not copied from a specific source file. I chose it while synthesizing the guide because the bridge/separation concept appeared repeatedly in the reference implementation:

- `codesign-kernel.js` owns simulation behavior.
- `researchctl-engine.js` owns graph workflow behavior.
- `codesign-bridge.js` converts between them.
- project files read manifests rather than running simulations as a side effect.

### How to use or avoid the word

Use “crucial” sparingly. If a document can be more precise, prefer a stronger engineering statement.

Instead of:

> This is crucial.

Prefer:

> This is required to keep project loading deterministic and to prevent experiment side effects during validation.

## Product idea

### Definition

A **product idea** is the user-facing workflow or value proposition that the implementation supports. It is not merely an internal code detail.

In this ticket, the product idea is:

> A researcher should be able to define a CPU/GPU offload hypothesis, run cheap staged experiments, capture manifests, turn them into evidence, check completion gates, render reports, and decide when to spend more expensive hardware time.

### What I meant in the guide

When I wrote “product idea,” I meant the workflow-level concept that makes the system useful to a person. The code packages are implementation. The product idea is the research loop that the user experiences.

### Where the term came from

This was my synthesis, not a phrase copied from the JavaScript files.

I inferred it by combining:

- the architecture source’s recommendation to avoid expensive Blackwell validation until cheaper experiments are done,
- `tier3-ladder.js`, which encodes tiered validation and a “Promote to Blackwell” decision,
- `offload-breakeven.project.js`, which reads a manifest and turns it into project status/evidence,
- the existing Go `researchctl` features: `validate`, `apply`, `check-done`, and `render`.

### How to use the term

Use “product idea” when discussing why the system should exist or what workflow it enables.

Example:

> The product idea is not just a simulator; it is a research workflow that records why a scheduler policy is ready for the next hardware tier.

If discussing package design only, use “architecture idea,” “design choice,” or “implementation detail” instead.

## Thin bridge

### Definition

A **thin bridge** is a small adapter layer that translates between two domains without becoming a large framework of its own.

In this system, the thin bridge translates:

```text
codesign RunResult / metrics / event count
  -> run_manifest.json
  -> researchctl EvidenceSpec / patch plan
```

It should not contain the simulator. It should not contain graph validation. It should only translate outputs and references.

### What I meant in the guide

When I wrote “thin bridge,” I meant that the integration layer should stay intentionally small. It should:

- run or receive a simulation result,
- write a compact manifest,
- read that manifest later,
- summarize metrics,
- produce evidence or a patch plan.

It should **not**:

- implement scheduling policies,
- own device models,
- validate the entire research graph,
- mutate hand-authored project files by default,
- embed hardware-specific profiling code.

### Where the term came from

The exact phrase “thin bridge” was my architecture wording. It is grounded in the reference files:

```text
sources/02-reference-js-implementation/combined/bridge.js
sources/02-reference-js-implementation/combined/lib/codesign-bridge.js
```

The source comment in `bridge.js` says the bridge is “glue code that lives alongside project scripts, not inside either core.” That is essentially the same idea as “thin bridge”: small, adjacent glue between two cores.

### Why “thin” matters

The bridge must stay thin because the project needs to support future backends:

- CPU simulator,
- trace replay,
- MLX,
- CUDA,
- ROCm,
- edge accelerators,
- FPGA/spatial compute,
- Blackwell final validation.

If the bridge grows backend-specific logic, every backend will need graph-specific changes. If the bridge stays thin, every backend only needs to produce the same manifest contract.

### How to use the term

Use “thin bridge” when emphasizing the adapter should stay small.

Example:

> Keep `pkg/research/experimentrun` as a thin bridge: it should translate manifests into evidence patch plans, not run CUDA or implement scheduling.

## Recommended Terminology Going Forward

Use these phrases consistently:

- **hardware ladder** for staged backend validation,
- **offload hypothesis** for the research claim,
- **policy** or **scheduler policy** for the algorithm that chooses devices,
- **promote** or **graduate** for moving a policy to the next hardware tier,
- **bridge layer** for the architecture boundary,
- **bridge files** for the JavaScript references,
- **run manifest** for compact experiment output consumed by `researchctl`,
- **patch plan** for proposed research graph updates.

Avoid using:

- “crucial” without explaining the concrete invariant,
- “product idea” when discussing low-level code only,
- “bridge” to mean a large integration subsystem.

## Related References

- `sources/02-reference-js-implementation/combined/tier3-ladder.js`
- `sources/02-reference-js-implementation/combined/bridge.js`
- `sources/02-reference-js-implementation/combined/lib/codesign-bridge.js`
- `sources/02-reference-js-implementation/combined/projects/offload-breakeven.project.js`
- `sources/02-reference-js-implementation/reference-docs/01-cpu-gpu-codesign-architectures.md`
- `design-doc/01-cpu-gpu-codesign-experiment-implementation-guide.md`
