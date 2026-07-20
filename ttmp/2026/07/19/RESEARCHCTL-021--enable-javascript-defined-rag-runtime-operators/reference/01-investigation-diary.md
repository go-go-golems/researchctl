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
    - Path: abs:///home/manuel/code/wesen/go-go-golems/go-go-parc/Research/KB/Projects/widget-dsl.md
      Note: Map of the recent DSL experiments that shaped the design
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/gojamodules/rag/module.go
      Note: Compile-time Goja module boundary.
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/registry.go
      Note: Native runtime operator registration boundary.
    - Path: repo://ttmp/2026/07/19/RESEARCHCTL-021--enable-javascript-defined-rag-runtime-operators/design-doc/01-goja-runtime-operator-extensibility-architecture-guide.md
      Note: Primary deliverable produced by the investigation recorded here
    - Path: ws://go-go-goja/pkg/runtimeowner/runner.go
      Note: Cancellation behavior that made interrupt-aware VM invocation a prerequisite
ExternalSources: []
Summary: Handoff diary for JavaScript-defined RAG runtime operator extensibility.
LastUpdated: 0001-01-01T00:00:00Z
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

## Step 2: Deep architecture study and intern implementation guide

This step replaced the short handoff with an evidence-backed architecture and implementation guide. The investigation followed the complete study lifecycle—from `require("rag")`, typed descriptors, compiler normalization, and canonical identity through `rag-worker`, native dispatch, provider preflight, prepared state, checkpoints, and researchctl frame custody—so the proposed JavaScript boundary does not accidentally create a second runner or weaken scientific evidence.

The design also compared the recent Widget IR, typed fluent-builder, grammar, v2/v3 migration, codesign callback, and DMETA compiler experiments. Those examples led to a concrete recommendation: package complete JavaScript source graphs as verified artifacts; place typed declarations and implementation digests in a parallel v3 contract; invoke a generic Go adapter in a fresh constrained realm; return semantic drafts through Go-owned codecs/materializers; and expose provider work only through pre-bound, identity-aware host capabilities.

### Prompt Context

**User prompt (verbatim):** "Look at @researchctl/ttmp/2026/07/19/RESEARCHCTL-021--enable-javascript-defined-rag-runtime-operators and study it in depth, and look at /home/manuel/code/wesen/go-go-golems/go-go-parc/Research/KB/Projects/widget-dsl.md for links to other DSL examples that we have recently been experimenting with, and brainstorm and think hard about how we can make rag-eval much more flexible and powerful by allowing JS operators to be created, to avoid having to add go code each time we want to try out an experiment. The goal is to use JS to be flexible yet precise and reproducible about experimental ideas.

Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable."

**Assistant interpretation:** Study the existing RESEARCHCTL-021 handoff and recent JavaScript DSL/compiler work, redesign JavaScript-defined RAG runtime operators in depth, write an intern-oriented implementation guide into the ticket, validate the ticket, and upload the documentation bundle to reMarkable.

**Inferred user intent:** Make experimental RAG execution policy fast to iterate in JavaScript without sacrificing typed contracts, exact source identity, provider controls, replayability, cache/checkpoint correctness, or researchctl evidence custody.

### What I did

- Read the existing ticket index, guide, diary, tasks, and changelog before continuing.
- Traced the current RAG authoring, compilation, execution, prepared-state, checkpoint, provider, and researchctl paths with line-anchored source evidence.
- Inspected the in-progress combined summary/question operator as a concrete measure of the current cross-cutting Go extension tax.
- Studied the Widget DSL project map and the linked work on Widget IR, recipes, intent grammar, typed builders, v2/v3 cutovers, xgoja hosts, and layered compiler provenance.
- Inspected researchctl's codesign callback/source-manifest precedent and go-go-goja's runtime factory, module selection, ownership, cancellation, and close-time interruption behavior.
- Rewrote the primary guide with package/declaration/host-ABI contracts, API sketches, diagrams, identity formulas, capability tiers, security model, phased file-level implementation, test matrix, alternatives, decision records, and definition of done.

### Why

- The earlier guide correctly identified the compile-time/runtime split but did not give a new intern enough current-state detail or an implementation-ready contract.
- The motivating combined-preparation experiment demonstrates that experiment policy currently leaks across the authoring DSL, compiler, native registry, provider adapter, operator types, and materialization code.
- Reusing the engine and researchctl custody model is safer and more reproducible than introducing a second JavaScript runner.

### What worked

- Existing code has clean seams: compiler definitions are already separate from runtime implementations; engine dispatch is narrow; provider identities and concurrency limits are already host-owned; researchctl already verifies arbitrary artifact inputs and persists strict observation frames.
- The recent DSL work provided strong patterns for typed specs before builders, intent-to-IR lowering, executable golden examples, declaration parity, parallel clean breaks, and provenance-preserving passes.
- The codesign program manifest and runtime callbacks provided concrete local precedents while also clarifying why RAG needs packaged source rather than runtime-local callback IDs.

### What didn't work

- One exploratory read targeted a nonexistent guessed file:

  ```text
  ENOENT: no such file or directory, access '/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/spec.go'
  ```

  The actual specification wrapping implementation is in `pkg/researchctladapter/adapter.go` and execution CLI plumbing is in `pkg/researchctladapter/run.go`.

### What I learned

- `runtimeowner.Call` returns on context cancellation without proving that active JavaScript has unwound; close-time interruption exists, so an explicit interrupt-aware invocation primitive is a prerequisite rather than a detail.
- go-go-goja can disable selected default modules, but its factory still installs console, Buffer, URL, performance, and timer helpers; a reproducible operator realm needs explicit global policy.
- A source digest belongs in node and laboratory identity, not only in trace metadata. Otherwise prepared state and checkpoints can reuse results after implementation changes.
- The right provider API is a pre-bound capability such as structured generation over one declared model/prompt/schema, not a generic provider selector or HTTP client.

### What was tricky to build

- The main difficulty was preserving flexibility across four distinct planes: authoring/packaging, canonical compilation, runtime execution, and evidence custody. A design that solves only Goja invocation still fails replay, prepared-state invalidation, provider preflight, or researchctl reconstruction.
- The current v2 contract keys operators by logical `kind/version`; dynamic source implementations require complete implementation identity without turning ports/config into untyped `any`. The guide resolves this with a parallel v3 contract rather than a silent v2 semantic change.
- Provider-backed JavaScript needs concurrency without immediately committing to Promise/event-loop complexity. The proposed first capability is a synchronous Go-owned batch call: JavaScript chooses requests and batching; Go executes bounded concurrent provider work.

### What warrants a second pair of eyes

- The exact v3 placement of implementation identity: inside `OperatorRef` versus a distinct node implementation reference.
- Goja interruption thread-safety, exception mapping, and the guarantee that cancellation waits for actual VM unwind.
- Whether the current engine factory needs upstream options to omit console/performance/timers rather than replacing globals after construction.
- The first semantic output-draft contracts and which built-in port codecs should be supported before custom JSON values.
- The operational trust boundary and whether any deployment requires a separate JavaScript child process.

### What should be done in the future

- Build the phase-0 package/declaration fixture and interruption spike before integrating providers.
- Keep real-provider JavaScript operators opt-in until the security and benchmark phases pass.
- Reimplement the combined preparation experiment through the generic structured-generation capability as the first provider-backed acceptance case.

### Code review instructions

- Start with `design-doc/01-goja-runtime-operator-extensibility-architecture-guide.md`, especially Sections 4–8 for current state and Sections 9–20 for contracts and implementation phases.
- Verify source anchors in `pkg/ragcompiler/normalize.go`, `pkg/ragengine/engine.go`, `cmd/rag-worker/main.go`, `pkg/researchctladapter/adapter.go`, `researchctl/pkg/lab/processrunner/runner.go`, and `go-go-goja/pkg/runtimeowner/runner.go`.
- Review the decision records before reviewing API syntax; package identity, typed materialization, capability prebinding, and cancellation are the load-bearing choices.
- Validate documentation with `docmgr validate frontmatter` and `docmgr doctor --ticket RESEARCHCTL-021 --stale-after 30`.

### Technical details

```text
authoring JS
  -> source-graph package artifact
  -> v3 dynamic declaration + implementation identity
  -> researchctl verified input
  -> worker preflight
  -> fresh constrained Goja realm
  -> typed semantic drafts
  -> Go materialization and evidence
```

## Step 3: Validate and publish the research bundle

This step validated the ticket as a documentation deliverable and published the guide and investigation diary as one reMarkable PDF. Validation covered docmgr frontmatter and ticket health, Markdown parsing, balanced code fences, local ticket links, and document size reporting.

The upload used the requested single bundle operation and succeeded at the ticket-specific `/ai/2026/07/19/RESEARCHCTL-021` destination. No preliminary account/status probes or post-upload listing calls were made.

### Prompt Context

**User prompt (verbatim):** (same as Step 2)

**Assistant interpretation:** Complete quality checks and deliver the final guide bundle to reMarkable.

**Inferred user intent:** Leave a valid, navigable ticket artifact that can be read away from the repository and picked up by a new implementer.

### What I did

- Validated frontmatter for the index, guide, and diary with `docmgr validate frontmatter --suggest-fixes`.
- Ran `docmgr doctor --ticket RESEARCHCTL-021 --stale-after 30`.
- Parsed the guide and diary through Pandoc's GFM reader.
- Checked balanced fenced-code delimiters and local links with a small in-memory Python check.
- Uploaded the guide and diary with one `remarquee upload bundle` call.

### Why

- The ticket must be mechanically valid and continuation-friendly before handoff.
- A single PDF with a table of contents is easier to review on reMarkable than separate documents.

### What worked

- All three frontmatter validations reported `Frontmatter OK`.
- Docmgr reported `✅ All checks passed`.
- Pandoc parsed both Markdown documents successfully.
- The guide measured 2,603 lines and 102,978 bytes; the diary measured 198 lines and 14,850 bytes before this step was appended.
- Upload returned:

  ```text
  OK: uploaded RESEARCHCTL-021 - JavaScript-defined RAG Runtime Operators.pdf -> /ai/2026/07/19/RESEARCHCTL-021
  ```

### What didn't work

- N/A; validation and upload succeeded on the first attempt.

### What I learned

- The long-form guide remains parseable as standard GFM even with Mermaid and pseudocode blocks.
- The one-call bundle workflow can render and upload the complete guide and diary without preparatory cloud calls.

### What was tricky to build

- The upload instructions intentionally differ from a status/dry-run/list workflow: this delivery required exactly one bundle upload call. The command therefore included both documents, the final display name, destination, and ToC depth in one operation.

### What warrants a second pair of eyes

- Review the rendered PDF's very wide code/table sections on-device; the CLI reported success, but no post-success listing or visual inspection was requested or performed.

### What should be done in the future

- N/A for the documentation delivery. The implementation tasks intentionally remain open in `tasks.md`.

### Code review instructions

- Run `docmgr doctor --ticket RESEARCHCTL-021 --stale-after 30` from `researchctl/`.
- Open the uploaded PDF at `/ai/2026/07/19/RESEARCHCTL-021/RESEARCHCTL-021 - JavaScript-defined RAG Runtime Operators.pdf`.
- Confirm the architecture guide and investigation diary both appear in the PDF table of contents.

### Technical details

```bash
cd researchctl && remarquee upload bundle \
  ttmp/2026/07/19/RESEARCHCTL-021--enable-javascript-defined-rag-runtime-operators/design-doc/01-goja-runtime-operator-extensibility-architecture-guide.md \
  ttmp/2026/07/19/RESEARCHCTL-021--enable-javascript-defined-rag-runtime-operators/reference/01-investigation-diary.md \
  --name "RESEARCHCTL-021 - JavaScript-defined RAG Runtime Operators" \
  --remote-dir "/ai/2026/07/19/RESEARCHCTL-021" \
  --toc-depth 2
```
