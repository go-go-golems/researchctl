---
Title: Imported Source Context
Ticket: RESEARCHCTL-001
Status: active
Topics:
    - researchctl
    - go-go-goja
    - glazed
    - jsverbs
    - architecture
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/sources/02-cpu-gpu-codesign-architectures-context.md
      Note: |-
        Context import describing the research program that motivates researchctl.
        Imported CPU/GPU codesign context document
    - Path: ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/sources/01-researchctl-grammar-api-core-spec.md
      Note: |-
        Primary imported specification for the researchctl grammar API core.
        Imported primary grammar API specification
ExternalSources: []
Summary: Imported local source documents and summarized their role in the RESEARCHCTL-001 design.
LastUpdated: 2026-06-30T11:45:00-07:00
WhatFor: Orient implementers to the two imported source documents before reading the design guide.
WhenToUse: Read before the implementation guide when you need to know which ideas came from which source document.
---


# Imported Source Context

## Goal

This reference records the source material imported for RESEARCHCTL-001 and explains how each document informs the initial `researchctl` implementation design. The primary input is `researchctl_grammar_api_core_spec.md`; the CPU/GPU codesign conversation is contextual material that explains why a research project graph matters.

## Imported files

| Imported file | Ticket copy | Role in this ticket |
|---|---|---|
| `/home/manuel/Downloads/researchctl_grammar_api_core_spec.md` | `sources/01-researchctl-grammar-api-core-spec.md` | Primary product and API specification. It defines the `ResearchProjectSpec` IR, fluent grammar API, plugin contracts, validation model, CLI commands, filesystem output, implementation phases, tests, risks, and first target. |
| `/home/manuel/Downloads/ChatGPT-CPU-GPU_Codesign_Architectures(1).md` | `sources/02-cpu-gpu-codesign-architectures-context.md` | Context document. It motivates research tooling for CPU/GPU codesign work, simulation-first experiment planning, device models, schedulers, observability, run manifests, result storage, reports, and done-checking. |

## Key facts from the grammar API spec

The grammar API spec states that `researchctl` should manage a project graph, not just a directory tree. Its central model is:

```text
goal -> question -> hypothesis -> experiment -> evidence -> decision -> follow-up
```

The proposed core is:

```text
researchctl core
= ProjectSpec IR
+ fluent grammar API
+ plugin registry
+ validators
+ interpreters
```

The first implementation is explicitly scoped to local, testable pieces:

- `ResearchProjectSpec` IR
- fluent TypeScript builder
- YAML/JSON import/export
- plugin registry shape
- structural validation
- review validation
- filesystem writer
- Markdown/status rendering
- `researchctl apply`, `validate`, `check-done`, `render`, `status`, and export commands

The first version is explicitly not responsible for external issue tracker sync, live dashboards, online search, notebook execution, experiment execution, result lake indexing, auth/cloud storage, device upload, or a rich web UI.

## Key facts from the CPU/GPU context document

The CPU/GPU document is not a direct implementation spec for `researchctl`. Its value is that it describes the kind of research program `researchctl` must support.

The document repeatedly returns to these research-management needs:

- projects need explicit hypotheses, experiments, evidence, decisions, and reports;
- simulation-first work needs reproducible run manifests and result artifacts;
- scheduler, device-model, memory, batching, edge, FPGA, observability, and calibration work need different evidence types;
- completion gates matter because an experiment is not done merely because code ran;
- reports should connect source claims, run outputs, decisions, and follow-up work.

This context justifies the spec's emphasis on a claim/evidence/decision graph and on review rules. The initial implementation should therefore make the graph and validation model solid before adding integrations.

## Usage notes

Read the imported grammar spec as the authoritative product source. Read the CPU/GPU conversation as product context. If the two documents conflict, prefer the grammar spec for implementation scope and use the CPU/GPU document only to derive examples, fixtures, and documentation language.
