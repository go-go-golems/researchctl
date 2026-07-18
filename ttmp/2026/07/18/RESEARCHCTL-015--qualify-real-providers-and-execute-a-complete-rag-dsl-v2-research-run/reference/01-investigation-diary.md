---
Title: Investigation diary
Ticket: RESEARCHCTL-015
Status: active
Topics:
    - architecture
    - experiments
    - implementation-guide
    - researchctl
    - security
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: Chronological record of the real-provider RAG DSL v2 qualification design, evidence gathering, ticket setup, validation, and delivery.
LastUpdated: 2026-07-18T18:00:00-04:00
WhatFor: Preserve the reasoning, commands, evidence, gaps, and continuation instructions behind RESEARCHCTL-015.
WhenToUse: Read before implementing or resuming any RESEARCHCTL-015 phase.
---

# Diary

## Goal

This diary records the creation and design of RESEARCHCTL-015. The ticket's implementation goal is one complete RAG DSL v2 candidate run through researchctl using real generation, embedding, reranking, schema, cache, manifest, trace, metric, and artifact components, with no fixture provider in the acceptance path.

## Step 1: Establish the real-provider ticket and implementation architecture

The investigation began by separating two facts that had been easy to conflate: RAG DSL v2 has complete provider interfaces and native operators, but the checked-in worker host constructs deterministic fixture providers. The design work therefore focused on the host/provider boundary rather than reopening the DSL, compiler, engine, or researchctl ownership decisions completed by RESEARCHCTL-014.

I created RESEARCHCTL-015, inspected the current worker, product runtime, operators, contracts, adapter, documentation, Geppetto provider APIs, and historical real-provider probes, then wrote an intern-facing implementation guide. The proposed end state uses a shared RAG-owned provider-set loader, exact public manifests, private endpoint/credential references, real Geppetto embedding and generation adapters, a strict real reranker adapter, a schema registry, a persistent content-addressed cache, provider-aware preflight, and one exported candidate run with `fixtureProviders: false`.

### Prompt Context

**User prompt (verbatim):**

> ok, create a new ticket with the endgoal of having a v2 run with all the proper real building blocks.
>
> Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable.
>
> Create the new ticket, and create the detailed analysis / design / implementation guide.

**Assistant interpretation:** Create a new docmgr ticket following RESEARCHCTL-014, investigate the exact fixture-only gap, design a complete real-provider v2 execution profile, write a detailed intern-ready architecture and implementation guide, maintain ticket bookkeeping and a diary, validate the ticket, and upload the resulting bundle to reMarkable.

**Inferred user intent:** Move from architecture and deterministic parity evidence to a concrete, reviewable implementation plan for a genuine end-to-end RAG v2 research run in which summaries, questions, embeddings, reranking, and grounded generation use exact real model services.

### What I did

- Read the ticket-research, diary, docmgr, textbook-writing, and reMarkable delivery requirements.
- Ran:

  ```bash
  cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl
  docmgr status --summary-only
  docmgr ticket list
  docmgr vocab list
  ```

- Confirmed RESEARCHCTL-014 is complete and RESEARCHCTL-015 was the next available ticket ID.
- Created the ticket and documents:

  ```bash
  docmgr ticket create-ticket \
    --ticket RESEARCHCTL-015 \
    --title 'Qualify real providers and execute a complete RAG DSL v2 research run' \
    --topics architecture,experiments,implementation-guide,researchctl,security

  docmgr doc add --ticket RESEARCHCTL-015 \
    --doc-type design-doc \
    --title 'Real-provider RAG DSL v2 architecture and implementation guide'

  docmgr doc add --ticket RESEARCHCTL-015 \
    --doc-type reference \
    --title 'Investigation diary'
  ```

- Inspected current source with line-numbered evidence, including:
  - `cmd/rag-worker/main.go:72-132`;
  - `cmd/rag-product-server/main.go:35-58`;
  - `pkg/ragoperators/types.go:112-161`;
  - `pkg/ragcontract/manifests.go:85-102`;
  - `pkg/ragoperators/represent.go:40-174,284-354`;
  - `pkg/ragoperators/rank.go:235-372`;
  - `pkg/ragcompiler/registry.go:101-121`;
  - `pkg/ragproduct/runtime.go:26-34,105-130`;
  - `pkg/researchctladapter/run.go:42-145`.
- Confirmed the worker constructs `NewFixtureProviders()` and does not bind a reranker.
- Confirmed the reference product host also constructs fixtures, while `ragproduct.Bindings` already supports explicit real providers.
- Inspected current Geppetto embedding and inference interfaces under `/home/manuel/code/wesen/go-go-golems/geppetto`.
- Inspected the earlier Geppetto/Ollama embedding resolver and private tunnel playbook as reusable evidence, not compatibility contracts.
- Inspected the saved llama.cpp BGE reranker probe, including exact index mapping, finite negative scores, and complete-cardinality requirements.
- Found that `RAGEVAL-QWEN-RERANK-001`'s design file is still a template and therefore cannot be treated as implementation evidence.
- Wrote the primary design with current-state architecture, gap table, package layout, host config, provider-set API, capability descriptor, exact manifests, prompt/schema registry, adapter pseudocode, cache design, sequence and trust-boundary diagrams, qualification protocol, phased implementation, tests, decisions, risks, acceptance checklist, and file references.

### Why

- RESEARCHCTL-014 deliberately proved canonical semantics with fixtures. Real service integration changes operational, security, cost, and reproducibility requirements but does not justify changing the established semantic ownership boundaries.
- The current model and prompt manifest contracts already contain most identity fields required for qualification. The design should use those contracts rather than invent parallel provider identity.
- A shared host package lets `rag-worker` and the product reference host use the same exact adapters while keeping provider dependencies out of contracts, compiler, operators, and researchctl.
- A candidate qualification run is the correct first claim. Real providers remove fixture limitations but do not create human adjudication or holdouts.

### What worked

- `docmgr` created the ticket, index, tasks, changelog, design document, and diary cleanly.
- The current source has narrow provider interfaces and explicit product bindings, so no engine redesign is needed for the first implementation.
- Historical evidence provides two concrete starting points:
  - a previously verified Geppetto/Ollama `nomic-embed-text` path at 768 dimensions;
  - a previously probed llama.cpp `/v1/rerank` response contract with exact model/server observations.
- Existing compiler metadata already names provider/resource requirements by operator family.
- Existing researchctl adapter options already carry worker arguments and secret environment names.

### What didn't work

- The `RAGEVAL-QWEN-RERANK-001` design document contained only generated headings and comments. It provided no usable serving or protocol evidence. The design therefore relies on the completed BGE llama.cpp probe and requires a fresh Phase 0 provider selection rather than assuming Qwen support.
- No current source package provides a complete real generation adapter for all three v2 request kinds. This is a confirmed implementation gap, not merely missing command-line wiring.
- No current worker capability record describes exact generator, embedder, reranker, model, prompt, schema, or cache availability. Existing preflight proves only protocol, runner, and domain.

### What I learned

- The host replacement point is narrow: preserve the worker's protocol, canonical decode, staged input, and lineage validation, then replace fixture construction with a validated provider set.
- The product runtime already demonstrates the desired dependency-injection shape. The worker can mirror it without importing product lifecycle.
- The native operators provide stronger semantic validation than a generic provider library should: embedding dimensions and non-finite checks, reranker completeness and stable ordering, structured summary schema checks, and answer source-citation validation are already present.
- Real generation requires a typed adapter around Geppetto turns and usage results; exposing `require("geppetto")` to study JavaScript would violate the pure-authoring boundary.
- Persistent cache behavior is part of evidence interpretation because a real generated representation may be newly sampled or reused. Cache outcome is already recorded in derivation lineage.

### What was tricky to build

- The phrase “all proper real building blocks” had to be converted into a testable acceptance definition. The guide makes every stage explicit: real summaries, questions, corpus/query embeddings, reranking, grounded answer generation, schemas, cache, exact manifests, citations, usage/cost, researchctl custody, export, and reconstruction.
- Public scientific identity and private deployment configuration overlap around provider selection. The solution is two linked records: exact public model/prompt manifests in canonical execution and host-only endpoint/credential references checked against those manifests at startup.
- Capability preflight must become provider-aware without making researchctl RAG-aware. The guide proposes a RAG-owned hello extension or separate capability probe consumed only by `pkg/researchctladapter`, followed by worker-side revalidation.
- Existing real-provider code belongs to retired or non-v2 subsystems. The guide treats it as extraction evidence and explicitly rejects restoring old lifecycle packages.

### What warrants a second pair of eyes

- Whether the public runner hello can safely carry an ignored RAG extension or should be paired with a separate `rag-worker capabilities` command.
- Whether `GenerationResult`, `Usage`, and `RerankScore` can represent all real provider token and cost telemetry or require a versioned contract change.
- How each selected service proves exact model identity when operational configuration uses a mutable tag.
- Whether the first persistent cache should fail or quarantine a corrupt entry, and how that outcome appears in traces.
- Whether the selected generator can guarantee structured output and source citation IDs without provider-specific hidden behavior.

### What should be done in the future

- Execute the implementation phases in order, beginning with service/model probes and exact manifest freeze.
- Do not begin full-corpus real generation until bounded smoke and cancellation tests pass.
- Open the separate benchmark-freeze ticket only after the complete real-provider candidate run succeeds.

### Code review instructions

- Start with the design sections “System orientation,” “Current state and evidence,” and “Proposed architecture.”
- Verify the fixture gap directly in `cmd/rag-worker/main.go:126-128` and `cmd/rag-product-server/main.go:48-49`.
- Compare the proposed `ProviderSet` to `pkg/ragproduct.Bindings` and `ragengine.Options`.
- Check that no proposed dependency points from researchctl, contracts, compiler, or pure authoring packages toward provider implementations.
- Review every decision record, especially provider capability preflight, endpoint/identity separation, no fallback, and candidate-only scientific status.
- Validate ticket health with:

  ```bash
  docmgr doctor --ticket RESEARCHCTL-015 --stale-after 30
  docmgr validate frontmatter --doc \
    ttmp/2026/07/18/RESEARCHCTL-015--qualify-real-providers-and-execute-a-complete-rag-dsl-v2-research-run/design-doc/01-real-provider-rag-dsl-v2-architecture-and-implementation-guide.md \
    --suggest-fixes
  ```

### Technical details

- Proposed provider config schema: `rag-provider-host-config/v1`.
- Proposed public capability schema: `rag-provider-capabilities/v1`.
- Existing runner protocol: `researchctl-runner-stdio/v1`.
- Existing runner identity: `rag-worker/v2`.
- Existing domain: `rag-pipeline/v2` with `rag-pipeline-execution/v2` config.
- Existing trace: `rag-query-trace/v2`.
- Existing model manifest: `rag-model-manifest/v1`.
- Existing prompt manifest: `rag-prompt-manifest/v1`.
- Acceptance labels: `candidate`, `benchmarkClaim: false`, `fixtureProviders: false`.

## Step 2: Validate and publish the design bundle

After writing the design, I validated all ticket frontmatter, checked ticket health, inspected Markdown fences and placeholders, and performed the required reMarkable dry run. The real bundle upload then completed successfully at the ticket-specific remote path.

The published PDF contains the ticket overview, 8,395-word design guide, task tracker, investigation diary, and changelog with a level-two table of contents. Provider implementation remains open; this publication records the implementation-ready design baseline.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Complete ticket bookkeeping and deliver the requested guide to reMarkable after validation.

**Inferred user intent:** Make the plan available as a durable, reviewable document before implementation begins.

### What I did

- Validated `index.md`, the design guide, and the diary with `docmgr validate frontmatter`.
- Ran `docmgr doctor --ticket RESEARCHCTL-015 --stale-after 30`; all checks passed.
- Verified balanced Markdown code fences and ran `git diff --check`.
- Ran the bundle dry run with the five ticket documents.
- Uploaded:

  ```text
  RESEARCHCTL-015 Real Provider RAG v2 Design.pdf
  -> /ai/2026/07/18/RESEARCHCTL-015
  ```

### Why

- Frontmatter and relationship validation keep the ticket searchable and continuation-friendly.
- The dry run confirms document ordering and destination before rendering and upload.
- Bundling the overview, design, tasks, diary, and changelog gives the reviewer architecture and execution context in one PDF.

### What worked

- All frontmatter validations passed.
- `docmgr doctor` reported all checks passed.
- The reMarkable upload returned:

  ```text
  OK: uploaded RESEARCHCTL-015 Real Provider RAG v2 Design.pdf -> /ai/2026/07/18/RESEARCHCTL-015
  ```

### What didn't work

- The first documentation commit attempt stopped at the staged whitespace check:

  ```text
  ttmp/2026/07/18/RESEARCHCTL-015--qualify-real-providers-and-execute-a-complete-rag-dsl-v2-research-run/changelog.md:27: new blank line at EOF.


  Command exited with code 2
  ```

  The failing command was `git diff --cached --check`. I removed the extra blank line generated at the end of `changelog.md`, staged the corrected ticket, and reran the check before committing.

### What I learned

- The design bundle is 11,000+ words across overview, guide, diary, and tasks, which remains navigable with a level-two table of contents.
- Ticket-specific publication makes this design distinguishable from RESEARCHCTL-014's completed architecture package.

### What was tricky to build

- The bundle had to preserve enough implementation detail for an intern while keeping task status clear: documentation setup is complete, but every provider implementation phase remains open. The index and task tracker state that distinction explicitly.

### What warrants a second pair of eyes

- Review the proposed capability negotiation before implementation because it is the only part that may interact with the generic runner hello shape.
- Review the proposed provider telemetry mapping before freezing adapters because current RAG usage interfaces may not represent every reranker and embedding billing field.

### What should be done in the future

- Begin Phase 0 with bounded live service probes and exact model revision freeze.

### Code review instructions

- Read the reMarkable bundle or the design document from the start through the Phase 0 exit gate.
- Compare open tasks P0.1-P0.5 with the “Risks and open questions” section before selecting services.
- Rerun `docmgr doctor --ticket RESEARCHCTL-015 --stale-after 30` after subsequent documentation changes.

### Technical details

- Remote directory: `/ai/2026/07/18/RESEARCHCTL-015`.
- Bundle name: `RESEARCHCTL-015 Real Provider RAG v2 Design.pdf`.
- ToC depth: 2.
- Validation result: all docmgr checks passed.

## Step 3: Qualify candidate embedding, generation, and reranking services

I resumed at Phase 0 after the reusable Geppetto reranker landed on main. Rather than building a RAG-local HTTP client, I made bounded live calls against the available Ollama and llama.cpp services, captured immutable model-byte evidence and response behavior, and selected Geppetto as the host-side provider boundary.

The probes establish an implementation-ready candidate profile: 768-dimensional `nomic-embed-text` embeddings, schema-shaped `qwen3:8b` generation at temperature zero, and complete BGE cross-encoder scores through Geppetto's merged llama.cpp reranker. They qualify service availability and transport semantics only; P0.5 still owns the final prompt, schema, sampling, truncation, tokenization, and pricing freeze.

### Prompt Context

**User prompt (verbatim):** "merged and rebased. Continue with rag dsl / researchctl stuff"

**Assistant interpretation:** Resume the real-provider RAG DSL v2 work now that its Geppetto dependency is merged, beginning from the next safe ticket phase.

**Inferred user intent:** Turn the completed fixture-backed RAG DSL v2 architecture into a concrete, real-provider candidate run without reopening established ownership boundaries.

### What I did

- Refreshed the RAG integration worktree and confirmed `origin/main` is an ancestor of the current branch.
- Probed local Ollama `0.6.6`:
  - `nomic-embed-text:latest` digest `0a109f...c45e59f` returned two finite 768-dimensional vectors;
  - `qwen3:8b` digest `e4b5fd...bfe173` returned a valid JSON-schema-shaped payroll summary with `done_reason: stop`.
- Probed the Mac-hosted BGE llama.cpp server:
  - binary `version: 1 (cb295bf59)`;
  - loaded blob `10a8e2...a9c44cd`;
  - explicit `top_n: 3` returned each input index exactly once, with finite positive and negative scores and `73` prompt/total tokens.
- Added `reference/02-live-provider-probe-evidence.md`, related the key RAG and Geppetto files, updated the changelog, and checked off P0.1-P0.4.

### Why

- Adapter construction needs exact service and model evidence before configuration or manifests are designed around mutable tags.
- The merged Geppetto reranker already provides secure transport, cancellation, bounded IO, caller-ID mapping, and usage propagation. Reimplementing that machinery in RAG would violate the intended dependency ownership.

### What worked

- Local Ollama served both candidate embedding and schema-constrained generation requests successfully.
- The BGE endpoint proved complete index coverage and finite raw scores, including negative values; this matches the RAG operator's complete-score invariant.
- The RAG workspace's Go workspace resolves the merged sibling Geppetto `pkg/rerank` package, so adapter development can begin against the actual public API.

### What didn't work

- The first attempt to query `http://127.0.0.1:8012/version` returned:

  ```text
  curl: (22) The requested URL returned error: 404
  Expecting value: line 1 column 1 (char 0)
  ```

  I did not treat that as a version result. I instead inspected the running server process and ran `/Applications/Ollama.app/Contents/Resources/llama-server --version`, which returned the exact build revision.

### What I learned

- The candidate embedding and generation services expose full immutable Ollama digests through `/api/tags`; manifests can bind those bytes rather than mutable tags.
- llama.cpp's `/v1/models` exposes the loaded blob path and model metadata but not an independently named semantic digest, so the host must bind the observed blob digest and binary revision in the model manifest and detect drift during qualification.
- `qwen3:8b` can satisfy a small JSON-schema probe, but it has not yet proved all RAG generation contracts.

### What was tricky to build

- Public scientific identity and private endpoint configuration must remain distinct even in evidence. The solution records digests, protocol behavior, and adapter choice in the ticket while reserving actual endpoint/tunnel details for the future host-only profile and environment references.
- The reranking task was originally described as a strict RAG-local HTTP adapter. Since Geppetto now owns that reusable primitive, the RAG implementation must be a deliberately thin domain adapter that requests complete coverage and records domain traces rather than a second transport implementation.

### What warrants a second pair of eyes

- Review whether the model-manifest contract needs an explicit `serverBuild`/loaded-blob field to make the llama.cpp binding auditable without overloading `ModelID`.
- Review the proposed zero-cost policy for local services before any run serializes provider cost.
- Review the P0.5 prompt/schema freeze before operators are connected to a real generator.

### What should be done in the future

- Complete P0.5, then implement `pkg/ragproviders` configuration, manifests, schema validation, endpoint policy, cache, and `ProviderSet` in Phase 1.
- Implement a Geppetto-backed RAG reranker adapter in Phase 4; do not revive the obsolete RAG-local HTTP design.

### Code review instructions

- Start with `reference/02-live-provider-probe-evidence.md` and compare the selected profile to the Phase 0 and Phase 4 sections of the design guide.
- Verify RAG-owned complete-score enforcement in `pkg/ragoperators/rank.go` and Geppetto transport ownership in `pkg/rerank/llamacpp/provider.go`.
- Confirm the model digests and BGE score/index observations using the recorded probe commands before creating public manifests.

### Technical details

- Embedding response: two 768-dimensional finite vectors; `prompt_eval_count: 17`.
- Generation response: `prompt_eval_count: 33`, `eval_count: 15`, `total_duration: 16381491579` ns.
- Rerank response: indices `0,2,1`; scores `1.171582818031311`, `-10.97952651977539`, `-11.006840705871582`; `prompt_tokens == total_tokens == 73`.

## Step 4: Add the thin Geppetto-to-RAG reranker adapter

I added the first RAG-side integration point for the merged Geppetto reranker. The new adapter has no endpoint, credential, HTTP-client, or provider-construction capability. It converts hydrated source evidence into Geppetto documents using immutable chunk IDs and always requests one score per submitted candidate.

The adapter is intentionally smaller than the retired direct-client design. Geppetto validates transport and provider response shape; RAG validates that the returned IDs are the submitted chunks and leaves final result trimming to the native rerank operator. The RAG module now pins the merged Geppetto revision, so this compiles under `GOWORK=off` rather than accidentally relying on the sibling workspace.

### Prompt Context

**User prompt (verbatim):** (same as Step 3)

**Assistant interpretation:** Continue the real-provider RAG DSL implementation after qualifying the selected services.

**Inferred user intent:** Reuse the newly merged Geppetto primitive safely and make tangible progress toward a complete RAG candidate run.

**Commit (code):** `232536b` — "feat(rag): add Geppetto reranker adapter"

### What I did

- Added `pkg/ragproviders/geppetto/reranker.go` and its focused tests.
- Forced Geppetto `TopN` to the hydrated candidate count, ignoring RAG's final display limit until after complete-score validation.
- Pinned Geppetto to `v0.13.8-0.20260718223621-4c0b1f9b779e` in the RAG module.
- Ran the pre-commit module-isolated package suite, lint, and vet successfully.

### Why

- RAG needs a domain adapter for immutable evidence IDs and complete-score semantics, not another llama.cpp transport client.
- A module-isolated dependency pin prevents a passing local workspace from masking a missing published package.

### What worked

- Focused adapter tests prove forced complete coverage, chunk-ID mapping, negative-score preservation, and malformed provider-result rejection.
- `GOWORK=off go test ./pkg/... ./internal/...` plus lint and vet passed in the hook after pinning the merged Geppetto revision.

### What didn't work

- The first commit attempt failed because the old module requirement did not contain `pkg/rerank`:

  ```text
  no required module provides package github.com/go-go-golems/geppetto/pkg/rerank; to add it:
    go get github.com/go-go-golems/geppetto/pkg/rerank
  ```

  The failure occurred under `GOWORK=off`, which was correct. I resolved it with `GOWORK=off go get github.com/go-go-golems/geppetto@4c0b1f9b779ea554850082a484e82e74c1bdd38c` and reran the hook.

### What I learned

- The merged Geppetto commit is available through the Go proxy as an immutable pseudo-version, so RAG no longer needs a local Geppetto replacement to compile the adapter.
- The current `ragoperators.Reranker` interface returns only scores, so provider usage/cost/request-ID propagation remains an explicit P4.2 trace-contract task rather than metadata that can be silently dropped.

### What was tricky to build

- `RerankRequest.Results` is a final RAG output limit, whereas provider `TopN` controls response cardinality. Passing it through would violate the complete-score invariant. The adapter instead sets `TopN` to every candidate and lets `rerank.cross-encoder/v1` trim only after it validates all scores.

### What warrants a second pair of eyes

- Review the upcoming reranker telemetry extension: the current score-only interface cannot represent Geppetto usage, cost, duration, or request ID.
- Review whether RAG needs an explicit model-manifest field for the llama.cpp server build and loaded blob digest.

### What should be done in the future

- Complete P0.5 and Phase 1 host configuration before wiring this adapter into a worker profile.
- Complete P4.2 with real cancellation and usage/trace propagation coverage.

### Code review instructions

- Start at `pkg/ragproviders/geppetto/reranker.go` and compare its forced `TopN` with `pkg/ragoperators/rank.go` final-limit behavior.
- Run `GOWORK=off go test ./pkg/ragproviders/geppetto ./pkg/ragoperators -count=1`.
- Confirm `go.mod` pins the merged Geppetto revision.

### Technical details

- Adapter error prefixes are `RAG_GEPPETTO_RERANK_*`; they avoid echoing query text or chunk IDs.
- The implementation deliberately does not construct a network client or configure a provider profile.
