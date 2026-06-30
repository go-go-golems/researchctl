---
Title: Investigation diary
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
    - Path: ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/design-doc/01-initial-implementation-design-and-intern-guide.md
      Note: |-
        Main design deliverable produced from this investigation.
        Main design deliverable produced from the investigation
    - Path: ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/reference/02-imported-source-context.md
      Note: Imported source summary produced during investigation
    - Path: ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/sources/02-cpu-gpu-codesign-architectures-context.md
      Note: Context imported source read for motivation and examples.
    - Path: ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/sources/01-researchctl-grammar-api-core-spec.md
      Note: Primary imported source read for the design.
ExternalSources: []
Summary: Chronological investigation diary for RESEARCHCTL-001.
LastUpdated: 2026-06-30T11:45:00-07:00
WhatFor: Record what was imported, inspected, and decided while preparing the initial implementation guide.
WhenToUse: Read when resuming the ticket or reviewing why the implementation plan is shaped around go-go-goja, Glazed, and jsverbs.
---


# Diary

## Goal

This diary captures the creation of the RESEARCHCTL-001 ticket and the evidence-gathering work behind the initial `researchctl` implementation design.

## Step 1: Import Source Material and Map the Existing Runtime Pieces

The first step established the ticket workspace, imported the two local source documents, and inspected the local code that will shape the implementation. The primary input is the grammar API spec. The CPU/GPU codesign transcript is context that explains the research workflows that `researchctl` must eventually support.

I then inspected `researchctl`, `go-go-goja`, `goja-bleve`, and `goja-text` to identify concrete implementation patterns. The key conclusion is that `researchctl` should be built as a Go CLI using Glazed/Cobra, should use go-go-goja to execute trusted JavaScript or TypeScript-derived project definitions, and should use jsverbs/xgoja patterns for script-authored command surfaces and provider registration.

### Prompt Context

**User prompt (verbatim):** "Create a docmgr ticket for researchctl initial implementation.

Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable.

First, import ~/Downloads/ChatGPT-CPU-GPU_Codesign_Architectures(1).md and more importantly ~/Downloads/researchctl_grammar_api_core_spec.md (the first doc is for contexet). 

Read them, then do your analysis and planning. We are going to use go-go-goja/ to do that, using the glazed command framework, with jsverbs. Look at example APIs like ~/code/wesen/go-go-golems/goja-text and goja-bleve and such."

**Assistant interpretation:** Create a structured docmgr ticket in `researchctl`, import the two downloaded Markdown sources into the ticket, inspect existing go-go-goja/Glazed/jsverbs/provider examples, write a detailed implementation guide for a new intern, and upload the ticket documents to reMarkable.

**Inferred user intent:** The user wants implementation-ready architecture documentation before coding begins, with enough concrete file/API references that a new engineer can safely start building the first `researchctl` core.

### What I did

- Created ticket `RESEARCHCTL-001` in `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp`.
- Added three docs: the main design doc, this investigation diary, and imported source context.
- Copied the source documents into the ticket `sources/` directory.
- Read the primary grammar spec headings and key sections: scope, IR, fluent API, plugin API, validation, CLI commands, filesystem output, phases, tests, risks, and first implementation target.
- Inspected `go-go-goja` files for runtime factory, native modules, jsverbs, jsverbs CLI wiring, xgoja provider APIs, and Glazed command registration.
- Inspected `goja-bleve` and `goja-text` examples for native module and provider registration patterns.

### Why

- The design must be grounded in imported source material and existing code patterns, not in a fresh architecture invented in isolation.
- The first implementation needs to fit the local ecosystem: Go binaries, Glazed commands, go-go-goja runtime ownership, jsverbs command discovery, and xgoja provider packaging.

### What worked

- `docmgr ticket create-ticket` and `docmgr doc add` created the expected ticket structure and documents.
- The imported grammar spec was specific enough to derive a phased implementation plan.
- `go-go-goja` already has the runtime, module, provider, and jsverbs primitives needed to host the fluent grammar implementation.

### What didn't work

- A first attempt to print many source files in one shell command hit output truncation. The evidence collection was narrowed to the key files and line ranges needed for the design.

### What I learned

- The grammar API spec should be treated as product scope, while the CPU/GPU document should be treated as domain context.
- `go-go-goja/pkg/jsverbs` already maps JavaScript functions into Glazed commands, so `researchctl` can reuse that concept for project examples and plugin smoke tests instead of inventing a second command DSL.
- `goja-bleve` demonstrates a strong pattern for Go-backed JavaScript modules: explicit module name, `modules.NativeModule`, optional TypeScript declaration support, xgoja provider registration, and generated jsverb smoke tests.

### What was tricky to build

- The main ambiguity is how to reconcile a TypeScript-first spec with a Go binary implementation. The recommended approach is to implement the stable IR and interpreters in Go, expose a JavaScript grammar module through go-go-goja, and treat TypeScript declarations as developer ergonomics rather than the runtime source of truth.
- Another tricky point is plugin scope. The spec describes plugins broadly, but the first implementation should only include in-process trusted plugin hooks and examples. External service sync and dynamic untrusted plugin loading should remain out of scope.

### What warrants a second pair of eyes

- The decision to make Go the canonical implementation language while exposing a JavaScript/TypeScript grammar layer should be reviewed against the user's expectations for TypeScript project files.
- The proposed filesystem writer policy should be reviewed carefully because overwrite behavior can destroy hand-authored research notes if implemented too aggressively.

### What should be done in the future

- Implement the first ticket tasks in small phases: IR, validation, JS grammar module, filesystem writer, Glazed commands, jsverbs examples, and reports.
- Add golden fixtures before writing broad CLI behavior.

### Code review instructions

- Start with the main design doc: `ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/design-doc/01-initial-implementation-design-and-intern-guide.md`.
- Review the imported spec: `ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/sources/01-researchctl-grammar-api-core-spec.md`.
- Validate ticket hygiene with `docmgr doctor --ticket RESEARCHCTL-001 --stale-after 30`.

### Technical details

Commands used during setup included:

```bash
docmgr ticket create-ticket --ticket RESEARCHCTL-001 --title "Initial researchctl implementation design" --topics researchctl,go-go-goja,glazed,jsverbs,architecture
docmgr doc add --ticket RESEARCHCTL-001 --doc-type design-doc --title "Initial Implementation Design and Intern Guide"
docmgr doc add --ticket RESEARCHCTL-001 --doc-type reference --title "Investigation diary"
docmgr doc add --ticket RESEARCHCTL-001 --doc-type reference --title "Imported Source Context"
cp /home/manuel/Downloads/researchctl_grammar_api_core_spec.md ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/sources/
cp '/home/manuel/Downloads/ChatGPT-CPU-GPU_Codesign_Architectures(1).md' ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/sources/02-cpu-gpu-codesign-architectures-context.md
```
