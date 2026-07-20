---
Title: Investigation diary
Ticket: RESEARCHCTL-021
Status: active
Topics:
    - rag
    - researchctl
    - javascript-bindings
    - architecture
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/gojamodules/rag/module.go
      Note: Compile-time Goja module boundary.
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/registry.go
      Note: Native runtime operator registration boundary.
ExternalSources: []
Summary: Handoff diary for JavaScript-defined RAG runtime operator extensibility.
WhatFor: Record the current boundary and planned Goja platform work for expert review.
WhenToUse: Read before beginning RESEARCHCTL-021 implementation.
---

# Diary

## Goal

Capture the current JavaScript/Go RAG execution boundary and hand off a safe architecture for JavaScript-defined runtime operators to the in-house Goja expert.

## Step 1: Create a Goja extensibility handoff ticket and guide

Created RESEARCHCTL-021 as a separate architecture ticket after clarifying that current JavaScript functions construct canonical pipeline IR but do not execute inside `rag-worker`. The guide distinguishes a compile-time JS descriptor from a serializable, sandboxed JS runtime module, which is the capability required to implement future flexible operators in JavaScript.

The handoff guide recommends a fixture-only Goja prototype before allowing provider calls. It maps the native registry, engine, worker, and researchctl process-runner boundaries, then defines the identity, sandbox, cancellation, typed-codec, cache, checkpoint, and observability work needed before JavaScript can safely participate in real RAG execution.

### Prompt Context

**User prompt (verbatim):** "Createa new separate docmgr ticket and add a detailed guide explaining the current situation, as a way to pick this up later to actually allow this flexibility to be done in JS, we'll hand it off to our in house goja expert to go over."

**Assistant interpretation:** Create a new ticket and detailed technical handoff guide explaining why JavaScript cannot currently define executable RAG operators, and propose a safe Goja-based path for enabling that flexibility later.

**Inferred user intent:** Let a Goja specialist review a complete, evidence-based architecture instead of rediscovering the current compile-time/runtime boundary during the future implementation.

### What I did

- Created RESEARCHCTL-021 with design and diary documents.
- Added twelve tasks spanning module identity, sandboxing, codecs, cancellation, provider capability gating, prototype, tests, UX, and security review.
- Wrote an architecture guide with current-state file references, module contract pseudocode, capability tiers, and a phased prototype plan.

### Why

- A JavaScript lambda is not currently retained in canonical study IR or available to the worker.
- Passing unrestricted host objects or a general `require()` into Goja would bypass identity, profile, concurrency, checkpoint, and credential controls.

### What worked

- The existing source boundaries are clear: `pkg/gojamodules/rag/module.go` compiles JS descriptors, `pkg/ragoperators/registry.go` resolves native runtime implementations, and `cmd/rag-worker/main.go` owns provider/runtime lifecycle.

### What didn't work

- N/A; this ticket intentionally creates a handoff design rather than prematurely implementing a JavaScript execution feature.

### What I learned

- The appropriate abstraction is a staged content-addressed JavaScript operator module plus a constrained Goja host ABI, not callback serialization.
- Provider access must remain a Go-host capability so profile resolution, effective-settings identity, concurrency, redaction, and usage accounting remain authoritative.

### What was tricky to build

- The apparent simple request—“define operators in JS”—spans compilation, artifact staging, worker execution, sandboxing, deterministic identity, and immutable laboratory evidence. The guide separates these concerns so the specialist can validate them independently.

### What warrants a second pair of eyes

- Goja interruption behavior and the feasibility of safe hard cancellation.
- Module-loader confinement and prevention of Go host-object escape.
- The minimum stable typed ABI before exposing provider capabilities.

### What should be done in the future

- Have the Goja expert review the guide and choose a prototype module format.
- Implement only the fixture-only vertical slice before considering Flash/provider access.

### Code review instructions

- Start with the guide’s current architecture section and linked files.
- Review identity/capability requirements before reviewing proposed JavaScript syntax.
- Require replay, cancellation, and capability-denial tests before any provider-enabled implementation.

### Technical details

```text
current: JS DSL -> canonical pipeline IR -> Go native registry -> worker execution
future:  JS module artifact -> canonical module identity -> constrained Goja realm -> typed host capabilities -> worker evidence
```
