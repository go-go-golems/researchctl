---
Title: Successor handoff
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
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/rank.go
      Note: Reranker trace telemetry follow-up
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/generation.go
      Note: Generation adapter needing live proof
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/provider_set.go
      Note: Current host construction and lifecycle
ExternalSources: []
Summary: Candid continuation guide for completing the real-provider RAG DSL v2 candidate run.
LastUpdated: 2026-07-19T00:23:00-04:00
WhatFor: Resume implementation without re-deriving repository state or trusting incomplete claims.
WhenToUse: Read before modifying provider-host, worker, or real-provider qualification code.
---


# Successor handoff: RESEARCHCTL-015

## Bottom line

The project is **not** at a complete real-provider candidate run. The RAG CLI migration is complete and enforced; the real-provider host foundation exists and has recent security/conformance hardening. It is **not wired into the RAG worker**, real Ollama generation has not been proven through the adapter, reranker telemetry is not represented in the RAG trace contract, and no complete candidate run has been executed.

Do not claim benchmark results. The ticket policy remains `candidate`, `benchmarkClaim: false`.

## Workspaces

- RAG implementation: `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system`
  - Branch: `task/rag-eval-ttc`
- Geppetto source in the same workspace: `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/geppetto`
- Researchctl ticket/docs: `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/18/RESEARCHCTL-015--qualify-real-providers-and-execute-a-complete-rag-dsl-v2-research-run`

## Read first

1. `design-doc/01-real-provider-rag-dsl-v2-architecture-and-implementation-guide.md`
2. `reference/03-initial-provider-policy.md`
3. `reference/02-live-provider-probe-evidence.md`
4. `reference/01-investigation-diary.md` — Steps 6–9 cover the most recent work.
5. `tasks.md` and `changelog.md`

## Completed implementation

### Geppetto / RAG adapter

- Geppetto reusable llama.cpp reranker landed upstream; RAG pins it via a pseudo-version.
- RAG adapter: `pkg/ragproviders/geppetto/reranker.go`.
- Invariant: request `TopN == len(candidates)`, preserve caller chunk IDs and finite raw scores (including negative), reject incomplete/malformed output.
- Commit: `232536b`.

### Native Glazed CLI migration

- All application-owned `rag-eval` leaves are now native Glazed commands.
- Direct-Cobra compatibility adapter was deleted.
- `Makefile` requires `glazed-lint` for `./cmd/rag-eval/...`.
- Relevant commits: `ae9ba32`, `153089e`, `61362e7`, `49fb117`, `2a53826`.
- Validation passed: `make lint`, `make test`, `make logcopter-check`.

### Real-provider host foundation

Existing package: `pkg/ragproviders/`.

- `config.go`: strict host config decode, environment references, relative contained paths, single YAML document.
  - Commit: `c531c1d`.
  - Failure IDs: `RAG_PROVIDER_CONFIG_MULTIPLE_DOCUMENTS`, `RAG_PROVIDER_CONFIG_PATH_ABSOLUTE`, `RAG_PROVIDER_CONFIG_PATH_ESCAPE`.
- `cache.go`: disk cache implementation; concurrent replacement and oversized-entry behavior tested.
  - Commit: `fc4e079`.
- `schemas.go`: JSON Schema registry rejects concatenated output values.
  - Commit: `259911f`.
- `manifests.go`: duplicate model IDs, duplicate prompt text files, and missing prompt source are rejected.
  - Commit: `06cd909`.
- `provider_set.go`: constructs embedding, generation, reranking, manifests, schemas, cache.
- Example host config: `experiments/real-provider-v2/provider-config.example.yaml`.
- Native inspection command: `rag-eval providers validate --provider-config <path>`.

## Real-service evidence already collected

See `reference/02-live-provider-probe-evidence.md` for exact requests/evidence.

- Embeddings: local Ollama `nomic-embed-text:latest`, 768 dimensions.
- Generation: local Ollama `qwen3:8b`, schema-shaped JSON response observed manually.
- Reranker: local llama.cpp BGE server with finite complete scores and usage.

These are **qualification probes**, not a complete worker run.

## Do next, in order

### 1. Finish Phase 1 ProviderSet tests

Add tests for:

- unknown provider kind;
- provider kind/model-manifest compatibility;
- missing manifests/schema/cache directories;
- bad endpoint policy / absent secret redaction;
- `ProviderSet.Close()` idempotence and all closers;
- prompt manifests whose output schema does not exist.

Do not add fallbacks. Errors must remain explicit and must not echo credentials or prompt/corpus text.

### 2. Prove the real generation adapter

Inspect `pkg/ragproviders/geppetto/generation.go` against Geppetto’s actual Ollama implementation:

- `geppetto/pkg/steps/ai/ollama/engine.go`
- `geppetto/pkg/inference/engine/factory/*`

The current adapter was initially constructed against an OpenAI-compatible `/v1` assumption. Verify schema-shaped output, temperature zero, internally consumed streaming, cancellation, final usage/finish reason, and error handling with a local integration test. Do not accept a manual curl result as adapter proof.

### 3. Wire ProviderSet into the execution host

Current `rag-worker` and `rag-product-server` must receive provider configuration only via native Glazed settings/host configuration. Do **not** reintroduce `flag` or direct Cobra `Flags()` definitions.

The canonical RAG DSL/Goja execution must continue to receive providers through host injection only; it must not own endpoints, environment variables, credentials, or HTTP capability.

### 4. Add reranker trace telemetry (P4.2)

Current `ragoperators.Reranker` returns only scores. Extend the relevant interface and trace contract deliberately so usage, unknown cost, duration, and request ID survive into RAG traces. Do not fabricate zero cost.

Key files:

- `pkg/ragoperators/types.go`
- `pkg/ragoperators/rank.go`
- `pkg/ragcontract/trace.go`
- `pkg/ragengine/engine.go`

### 5. Execute candidate qualification

Only after 1–4:

1. Copy/fill host config outside canonical input artifacts.
2. Set endpoint/credential environment variables.
3. Run `rag-eval providers validate --provider-config <host-config>`.
4. Execute the worker against the candidate DSL study.
5. Preserve manifests, model digests, output artifacts, traces, and redacted provider evidence in RESEARCHCTL-015.
6. Update diary/tasks/changelog immediately after each focused commit.

## Non-negotiable constraints

- RAG owns chunk/evidence identity, manifests, truncation, score completeness, traces, citations, and evaluation.
- Geppetto owns provider transport, profile construction, endpoint security, and provider usage.
- No fallback providers.
- Caller-owned reranker IDs and raw finite scores are preserved.
- Host-only configuration owns endpoints and credentials.
- Candidate only: no scientific benchmark claim without holdouts/adjudication/freeze protocol.
- Use native Glazed commands. `make lint` must continue to pass command-directory Glazed lint.

## Validation commands

```bash
cd /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system
GOWORK=off go test ./pkg/ragproviders/... -count=1
make lint
make test
make logcopter-check
```

## Known risk / candid note

The recent CLI migration prioritized getting the enforcement boundary in place and has compacted several rewritten command implementations. Review the native command output behavior—especially writer commands and the `study` Cobra output bridge—before treating the migration as broadly polished. The migration does pass the current test/lint suite, but real-provider execution is the priority, not further CLI refactoring.
