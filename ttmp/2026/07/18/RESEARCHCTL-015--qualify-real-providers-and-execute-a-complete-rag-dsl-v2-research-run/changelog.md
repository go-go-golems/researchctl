# Changelog

## 2026-07-18

- Initial workspace created


## 2026-07-18

Created the real-provider RAG v2 ticket, mapped the fixture-only host gap, and wrote the intern-facing architecture and phased implementation guide.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/18/RESEARCHCTL-015--qualify-real-providers-and-execute-a-complete-rag-dsl-v2-research-run/design-doc/01-real-provider-rag-dsl-v2-architecture-and-implementation-guide.md — Primary RESEARCHCTL-015 design deliverable
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-worker/main.go — Primary fixture-only worker evidence
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/types.go — Provider interface boundary


## 2026-07-18

Validated the ticket and published the design bundle to /ai/2026/07/18/RESEARCHCTL-015/RESEARCHCTL-015 Real Provider RAG v2 Design.pdf.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/18/RESEARCHCTL-015--qualify-real-providers-and-execute-a-complete-rag-dsl-v2-research-run/design-doc/01-real-provider-rag-dsl-v2-architecture-and-implementation-guide.md — Published primary design guide
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/18/RESEARCHCTL-015--qualify-real-providers-and-execute-a-complete-rag-dsl-v2-research-run/reference/01-investigation-diary.md — Recorded validation and publication evidence

## 2026-07-18

Phase 0: qualified local Ollama embedding/generation and Mac-hosted BGE llama.cpp reranking services; selected Geppetto-backed candidate provider adapters.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/geppetto/pkg/rerank/rerank.go — Selected reusable reranker boundary
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/types.go — Adapter contracts

## 2026-07-18

P4.1: added the thin Geppetto-to-ragoperators reranker adapter with complete chunk-ID score coverage (commit 232536b).

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/go.mod — Pin merged Geppetto reranker revision for module-isolated builds
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/reranker.go — RAG domain adapter

## 2026-07-18

P0.5: froze initial exact model, prompt, schema, sampling, truncation, tokenization, and unknown-cost policy for the candidate profile.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/18/RESEARCHCTL-015--qualify-real-providers-and-execute-a-complete-rag-dsl-v2-research-run/reference/03-initial-provider-policy.md — Phase 0 policy freeze

## 2026-07-18

Phase 1: completed strict host configuration, registries, output schemas, endpoint policy, cache hardening, and ProviderSet qualification coverage (commit ed3418e).

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/provider_set.go — Validates provider kinds, manifest compatibility, prompt schemas, endpoint policy, and lifecycle
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/provider_set_test.go — Proves Phase 1 ProviderSet qualification failures and idempotent resource closure

## 2026-07-18

Generation-adapter qualification found a blocking Geppetto behavior: the OpenAI-compatible engine forces stream=true, so the current RAG adapter cannot prove the required non-streaming request policy.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/geppetto/pkg/steps/ai/openai/engine_openai.go — Forces stream=true regardless of configured Chat.Stream
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/generation.go — Adapter requires a non-streaming provider request

## 2026-07-18

Policy change: removed the non-streaming transport requirement. Generation may consume a provider stream internally and must return one complete schema-validated result with final usage, finish reason, and cancellation/error handling.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/18/RESEARCHCTL-015--qualify-real-providers-and-execute-a-complete-rag-dsl-v2-research-run/reference/03-initial-provider-policy.md — Revised generation transport policy
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/generation.go — Current synchronous RAG facade consumes Geppetto streaming output

## 2026-07-18

Generation adapter now has streamed-transport conformance coverage: complete structured result assembly, zero temperature/schema request shape, final usage and finish reason, cancellation, and provider-body redaction (commit bb6b4d5).

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/generation.go — Normalizes non-cancellation provider errors without exposing provider response bodies
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/generation_test.go — Exercises the Geppetto OpenAI-compatible streamed transport through the RAG generator facade

## 2026-07-18

P3.5: executed the opt-in live Ollama adapter probe for structured-summary, synthetic-question, and grounded-answer generation through the streamed Geppetto facade (commit 0e4b707).

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/generation_test.go — Opt-in live qwen3:8b probe covers all three RAG generation request kinds

## 2026-07-18

Completed generation cost/contract state and real-worker provider selection: unknown provider cost remains absent, reported cost is preserved, answer requests carry canonical kind/query/schema, and rag-worker requires an explicit native Glazed fixtures or real profile (commits 632f727, 0bebde3).

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-worker/main.go — Native Glazed provider profile/config selection and ProviderSet injection
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/types.go — Nil distinguishes unknown generation cost from explicit zero cost
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/generation.go — Maps optional Geppetto cost and safe result decoding
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/adapter_test.go — Fixtures are an explicit worker test profile at the process boundary

## 2026-07-18

P3.4: completed generation contract edge coverage for question cardinality mismatch and valid abstention, complementing existing schema/citation/context/cancellation/provider-redaction coverage (commit 7e21c1a).

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/operators_test.go — Generation operator cardinality, context, citation, and abstention contract coverage

## 2026-07-18

P5.3: real worker now revalidates provider-backed execution requirements after loading ProviderSet and before engine execution (commit a43b68d).

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-worker/main.go — Enforces ProviderSet requirements before engine execution
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/provider_set.go — Checks model, prompt, schema, cache, dimensions, and reranker policy requirements

## 2026-07-18

P5.2: added a non-secret rag-provider-capabilities/v1 descriptor and real-worker adapter preflight via rag-worker --capabilities (commit ef21c45).

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/provider_set.go — Builds deterministic public capability descriptor
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/run.go — Preflights required real-provider capabilities before run allocation

## 2026-07-18

Completed product-host provider injection and process-boundary profile coverage: product server uses explicit Glazed fixtures/real profiles, fixture profile rejects host config, real profile requires it, and existing worker cancellation/lineage/protocol plus provider secret-redaction coverage remains green (commit d5bbb80).

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-product-server/main.go — Shared ProviderSet injection without researchctl dependency
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-product-server/main_test.go — Explicit profile requirement coverage

## 2026-07-18

P6.1: added real-provider v2 candidate study/product JS, host config example, public model/prompt manifests, prompt sources, JSON Schemas, catalog input bindings, and operator README (commit 3ed78f9).

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/real-provider-v2 — Candidate study, product, manifests, prompts, schemas, and non-secret host configuration

## 2026-07-18

P6.2: ran bounded real-provider preview through researchctl with one large chunk and audited the complete query trace: all 23 operators succeeded, six retrieval channels, seven collapses, one hydrated result, usage 2,185 input and 181 output tokens, and no fabricated provider cost.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/real-provider-v2/preview.js — Bounded preview study exercising the full retrieval trace with real generation and embeddings
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/18/RESEARCHCTL-015--qualify-real-providers-and-execute-a-complete-rag-dsl-v2-research-run/reference/05-bounded-preview-evidence.md — Successful researchctl preview export and trace evidence

## 2026-07-18

P2.1-P2.3 and P4.2: added embedding and reranker adapter conformance coverage, including order/count/dimensions/finite values, cancellation, complete chunk mapping, finite scores, limits, malformed responses, and an opt-in live Ollama embedding probe; reranker live probe remains blocked by unavailable host service.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/embeddings_test.go — Embedding adapter conformance and live probe
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/reranker_test.go — Reranker conformance coverage


## 2026-07-18

P2.1: confirmed the Geppetto embedding adapter implementation is complete and covered by the new conformance/live test path.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/embeddings.go — Geppetto embedding adapter
## 2026-07-18

P6.3-P6.5: executed a bounded one-record candidate-labeled real-provider study through researchctl with fixtureProviders false, verified 11 artifacts and 23 operator events, proved byte-identical specification reconstruction and input SHA-256 custody, and wrote the bounded candidate report. This is execution evidence, not a benchmark claim; full-catalog and reranker/product runs remain open.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/real-provider-v2/study.js — Bounded candidate execution
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/run.go — Researchctl execution/export integration
## 2026-07-18

P3.2: made summary, synthetic-question, grounded-answer, and default generation prompt layouts explicit with stable renderer tests; full lint/vet/test hook passed.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/generation.go — Exact generation prompt renderers
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/prompt_test.go — Prompt layout conformance tests
## 2026-07-18

P7.2: added and validated Glazed help slug rag-real-provider-operator-playbook with host setup, explicit real profile, capability preflight, preview/candidate commands, custody reconstruction, Mac-hosted provider guidance, and troubleshooting.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-eval/doc/07-real-provider-rag-v2-operator-playbook.md — Operator-facing real-provider runbook


## 2026-07-18

Acceptance preparation: full go test, race, vet, five short fuzz campaigns, govulncheck, and logcopter checks passed; gosec remains nonzero with ten repository findings, so P7.1 stays open.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/run.go — Security and subprocess acceptance review
## 2026-07-18

P7.3: ran retired-runtime cutover test and explicit profile acceptance checks; retired paths/identifiers are absent, worker/product provider-profile flags are required, and no implicit fixture/default branch remains.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-product-server/main.go — Required explicit provider profile
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-worker/main.go — Required explicit provider profile
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcontract/cutover_test.go — Retired runtime absence assertions
## 2026-07-18

P7.1: completed declared-scope acceptance gates after adding justified security annotations for validated artifact-root and explicit subprocess boundaries; full tests, race, vet, fuzz, lint, gosec, govulncheck, logcopter, and GOWORK=off isolation passed. Govulncheck reports one uncalled vulnerability in a required module for owner review.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/adapter.go — Validated artifact-root boundary
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/run.go — Explicit subprocess boundary
## 2026-07-18

P7.4: completed diary/changelog/tasks bookkeeping, docmgr doctor validation, and uploaded the final research bundle to reMarkable at /ai/2026/07/19/RESEARCHCTL-015. P4.3 remains explicitly blocked by unavailable reranker service.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-eval/doc/07-real-provider-rag-v2-operator-playbook.md — Published operator playbook
## 2026-07-19

P4.3: connected to Mac host mimimi-2.local, verified remote llama.cpp /v1/rerank health, opened SSH tunnel 18012->8012, and executed the native RAG rerank.cross-encoder/v1 operator with a complete RerankingTrace and two real source-evidence candidates.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/rank.go — Complete RerankingTrace emitted by live operator probe
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/geppetto/reranker.go — Real provider adapter
## 2026-07-19

Ticket closed