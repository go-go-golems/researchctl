---
Title: Glossary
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
      Note: Glossary clarifies terminology used by the guide
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/lib/codesign-bridge.js
      Note: Source for bridge files and thin bridge terms
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/projects/offload-breakeven.project.js
      Note: Source for offload hypothesis term
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/tier3-ladder.js
      Note: Source for hardware ladder and policy graduation terms
ExternalSources: []
Summary: Glossary for RESEARCHCTL-002 implementation-guide terminology, including definitions and provenance.
LastUpdated: 2026-06-30T21:19:41.26888632-07:00
WhatFor: Use this to keep the CPU/GPU codesign experiment guide terminology precise and reviewable.
WhenToUse: Read when reviewing or editing the RESEARCHCTL-002 guide, especially if a term sounds product-y or ambiguous.
---


# Glossary

## Goal

Define the terms used in the RESEARCHCTL-002 CPU/GPU codesign experiment implementation guide, and explain where each definition came from. This glossary is intentionally explicit about provenance: some terms come from the user-provided architecture note, some from the JavaScript reference implementation, and some are authoring terms introduced by the guide to describe the design.

## Context

The guide combines three evidence streams:

1. The user-provided CPU/GPU architecture conversation copied to `sources/01-chatgpt-cpu-gpu-codesign-architectures.md` and `sources/02-reference-js-implementation/reference-docs/01-cpu-gpu-codesign-architectures.md`.
2. The JavaScript reference implementation copied to `sources/02-reference-js-implementation/`, especially `combined/codesign-kernel.js`, `combined/lib/codesign-bridge.js`, `combined/runs/exp-001-two-device.run.js`, `combined/projects/offload-breakeven.project.js`, `combined/tier2-program.js`, and `combined/tier3-ladder.js`.
3. The current Go `researchctl` implementation, especially `pkg/research/spec/types.go`, `pkg/research/filesystem/plan.go`, `pkg/research/rules/rules.go`, and `pkg/research/render/render.go`.

## Quick Reference

| Term | Short definition | Main provenance |
| --- | --- | --- |
| Hardware ladder | A staged sequence of increasingly realistic and expensive hardware targets used to validate a policy before final Blackwell-class runs. | CPU/GPU architecture source + `combined/tier3-ladder.js`. |
| Offload hypothesis | A research claim about when work should move from CPU to accelerator/GPU after setup, transfer, queueing, and compute costs are considered. | CPU/GPU architecture source + `combined/projects/offload-breakeven.project.js`. |
| Graduate a policy | Promote a scheduling policy from a cheaper validation tier to a more expensive or realistic tier after evidence shows it is worth testing further. | Derived from the hardware ladder concept and `tier3-ladder.js`. |
| Bridge files | Source files that connect the codesign runtime domain to the researchctl graph/artifact domain. | `combined/bridge.js` and `combined/lib/codesign-bridge.js`. |
| Crucial | Used in the guide to mean architecturally decisive: if this boundary is wrong, the rest of the product becomes unsafe or hard to extend. | Authoring emphasis based on the bridge/source separation seen in the JS reference. |
| Product idea | The user-visible workflow or value proposition, not just a code mechanism: turn experiment runs into research evidence and decisions. | Derived from the requested `researchctl` purpose and the combined reference implementation. |
| Thin bridge | A deliberately small adapter that translates run results into manifests/evidence without merging simulator internals into the research graph. | `lib/codesign-bridge.js` and current `researchctl` graph boundaries. |

## Terms

### Hardware ladder

**Definition:** A hardware ladder is a staged validation path that starts on the cheapest backend capable of testing the current question, then moves upward to more realistic and expensive hardware only after the policy has survived cheaper tests. In this ticket, the ladder is: CPU simulator → trace replay → Apple MLX/unified memory → cheap CUDA RTX/L4/A10/L40S → H100/H200 short runs → Blackwell/B200 final validation.

**How I came to this definition:** The user-provided architecture source explicitly recommends separating policy validation from final hardware validation and says to prototype on pure CPU, then MLX/M-series, then cheaper CUDA devices, then Hopper-class checks, then final Blackwell. The JavaScript reference makes that idea executable in `combined/tier3-ladder.js`, which defines tiers named `cpu_sim`, `mlx`, `rtx_consumer`, `h100`, and `b200` and creates one experiment per tier.

**Why it matters:** The goal is to avoid spending scarce Blackwell time on policy ideas that could have failed earlier in a CPU simulator or cheap GPU run. The ladder is a cost-control and risk-reduction structure.

**Concrete reference:**

- `sources/01-chatgpt-cpu-gpu-codesign-architectures.md`
- `sources/02-reference-js-implementation/combined/tier3-ladder.js`

### Offload hypothesis

**Definition:** An offload hypothesis is a testable research claim about when a workload stage should run on CPU versus GPU/accelerator. It must account for compute speed, accelerator setup cost, host-device transfer cost, queue depth, and policy behavior. A simple form is: “GPU offload wins once compute cost exceeds transfer and launch/setup overhead.”

**How I came to this definition:** The architecture source frames the research problem around CPU/GPU placement, memory transfer, queueing, batching, and scheduler policy. The reference project `combined/projects/offload-breakeven.project.js` encodes the claim: `GPU offload wins once compute exceeds transfer overhead`. The run script `combined/runs/exp-001-two-device.run.js` tests that claim with a CPU, accelerator, fixed workload, `min_finish_time` policy, and metrics such as `latency_p95` and `tasks_by_device`.

**Why it matters:** `researchctl` should not only run benchmarks; it should attach each experiment to a hypothesis. That is what makes the output research evidence rather than loose performance data.

**Concrete reference:**

- `sources/02-reference-js-implementation/combined/projects/offload-breakeven.project.js`
- `sources/02-reference-js-implementation/combined/runs/exp-001-two-device.run.js`
- `pkg/research/spec/types.go` (`HypothesisSpec`, `ExperimentSpec`, `EvidenceSpec`)

### Graduate a policy

**Definition:** To graduate a policy is to move a scheduling/offload policy from one validation tier to the next because the evidence at the cheaper tier was good enough to justify more expensive testing. For example, a `min_finish_time` scheduler can graduate from `cpu-sim` to MLX or CUDA only after simulator evidence shows stable latency and device-choice behavior.

**How I came to this definition:** This is a design term introduced in the guide from the hardware ladder idea. The architecture source says to prototype on cheap tiers before final Blackwell validation. `combined/tier3-ladder.js` turns this into a sequence of tier experiments and a decision titled `Promote to Blackwell only after the H100 tier confirms the ranking`.

**Why it matters:** Graduation creates a review gate. It prevents “we ran a toy sim once” from becoming “book expensive Blackwell time now.” In `researchctl`, graduation should eventually be represented by evidence, decisions, and completion rules.

**Concrete reference:**

- `sources/02-reference-js-implementation/combined/tier3-ladder.js`
- `pkg/research/rules/rules.go` for the current completion-gate pattern

### Bridge files

**Definition:** Bridge files are source files whose job is to connect two domains without collapsing them into one: the codesign experiment runtime and the researchctl graph/artifact workflow. They run or read experiment results, summarize them, and expose the subset needed by project scripts or graph evidence.

**How I came to this definition:** The reference bundle contains files literally named `bridge.js` and `lib/codesign-bridge.js`. `lib/codesign-bridge.js` defines `runExperimentSim`, `writeRunManifest`, and `readRunManifest`. The top-level `combined/bridge.js` shows a sandbox-style require bridge exposing both `researchctl` and `@codesign/core`.

**Why it matters:** These files demonstrate the intended boundary. Simulation code should not directly mutate research graph files, and project loading should not secretly run simulations. The bridge converts run results into manifests and graph-ready evidence.

**Concrete reference:**

- `sources/02-reference-js-implementation/combined/bridge.js`
- `sources/02-reference-js-implementation/combined/lib/codesign-bridge.js`

### “Crucial”

**Definition:** In the phrase “crucial product idea,” “crucial” means architecturally decisive: the idea is not incidental wording or polish. If the implementation gets this boundary wrong, later MLX/CUDA/eBPF/plugin work becomes harder, less safe, or less testable.

**How I came to this definition:** This is my authoring emphasis in the guide, based on reading the reference implementation. The important observation is that `codesign-kernel.js` and `researchctl-engine.js` are separate, and `lib/codesign-bridge.js` connects them with a compact manifest. That separation is the implementation boundary the guide is trying to protect.

**Why it matters:** The guide uses “crucial” to tell the intern: do not treat the bridge as a throwaway helper. It is the central seam that keeps side-effectful experiment execution separate from deterministic project graph loading and validation.

**Concrete reference:**

- `sources/02-reference-js-implementation/combined/codesign-kernel.js`
- `sources/02-reference-js-implementation/combined/researchctl-engine.js`
- `sources/02-reference-js-implementation/combined/lib/codesign-bridge.js`

### Product idea

**Definition:** A product idea is the user-visible workflow or value proposition the code is meant to support. In this ticket, the product idea is: define a research hypothesis, run a cheap CPU/GPU codesign experiment, capture a run manifest, import that manifest as evidence, check completion gates, render a report, and decide whether to graduate the policy to a more expensive hardware tier.

**How I came to this definition:** The term is not a struct or function name. It is a product/design abstraction derived from the user’s request, the architecture source, and the combined reference implementation. The source files show the workflow in pieces: `exp-001-two-device.run.js` runs an experiment, `codesign-bridge.js` writes a manifest, and `offload-breakeven.project.js` reads that manifest into a research project.

**Why it matters:** Without the product idea, the implementation could devolve into a simulator library or a benchmark runner. With the product idea, the work stays focused on research workflow: evidence, decisions, and staged validation.

**Concrete reference:**

- User request for an “actual experiment implementation part”
- `sources/02-reference-js-implementation/combined/runs/exp-001-two-device.run.js`
- `sources/02-reference-js-implementation/combined/projects/offload-breakeven.project.js`
- `sources/02-reference-js-implementation/combined/tier2-program.js`

### Thin bridge

**Definition:** A thin bridge is a small adapter layer that translates between two systems using stable, minimal data. Here, it turns a codesign `RunResult` into a compact `run_manifest.json` and helper methods such as `hasMetric`, `metricValue`, and `summary`, without exposing the entire simulator object graph to `researchctl`.

**How I came to this definition:** `combined/lib/codesign-bridge.js` is only a small file. It runs the app, extracts metric IDs, provides metric helpers, writes a JSON manifest with `runId`, `eventCount`, and `metrics`, and reads that manifest back. It does not implement scheduling, validation, report rendering, or project mutation. That smallness is why the guide calls it “thin.”

**Why it matters:** A thin bridge is easier to test and replace. Later, `cpu-sim`, MLX, CUDA, ROCm, or eBPF-derived runs can all produce the same manifest shape without forcing `researchctl` to know their backend internals.

**Concrete reference:**

- `sources/02-reference-js-implementation/combined/lib/codesign-bridge.js`
- Proposed guide section “Bridge and run manifests” in `design-doc/01-cpu-gpu-codesign-experiment-implementation-guide.md`

## Usage Examples

### Replacing ambiguous language in the guide

If “crucial product idea” feels too abstract, rewrite it as:

> The key workflow boundary is the bridge between side-effectful experiment execution and deterministic research graph loading. The bridge writes a compact run manifest, and `researchctl` consumes that manifest as evidence.

### Translating glossary terms into implementation work

- **Hardware ladder** becomes `RunManifest.Backend` and tiered experiment fixtures.
- **Offload hypothesis** becomes a `HypothesisSpec` linked to `ExperimentSpec.Hypotheses`.
- **Graduate a policy** becomes a `DecisionSpec` based on evidence from cheaper tiers.
- **Bridge files** become Go packages such as `pkg/codesign/artifacts` and `pkg/research/experimentrun`.
- **Thin bridge** becomes a manifest API, not a direct simulator-to-project mutation API.

## Related

- `design-doc/01-cpu-gpu-codesign-experiment-implementation-guide.md`
- `reference/01-investigation-diary.md`
- `sources/02-reference-js-implementation/00-manifest.md`
