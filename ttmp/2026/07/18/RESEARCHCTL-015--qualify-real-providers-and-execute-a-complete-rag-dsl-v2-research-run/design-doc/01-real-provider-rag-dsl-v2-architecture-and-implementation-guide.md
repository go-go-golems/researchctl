---
Title: Real-provider RAG DSL v2 architecture and implementation guide
Ticket: RESEARCHCTL-015
Status: active
Topics:
    - architecture
    - experiments
    - implementation-guide
    - researchctl
    - security
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/code/wesen/go-go-golems/geppetto/pkg/embeddings/embeddings.go
      Note: Current Geppetto embedding provider API to adapt behind RAG interfaces
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-worker/main.go
      Note: Current process worker validation path and fixture-only provider construction point
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/rank.go
      Note: Cross-encoder reranking and grounded-answer citation validation
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go
      Note: Generated representation and embedding provider calls, schema checks, cache semantics, usage, and lineage
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/types.go
      Note: Canonical generator, embedder, reranker, manifest, schema, cache, and environment interfaces
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproduct/runtime.go
      Note: Existing explicit host binding and prepared runtime injection pattern
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/run.go
      Note: Worker preflight, worker arguments, secret environment propagation, and researchctl execution
ExternalSources: []
Summary: Intern-facing architecture and phased implementation plan for replacing the fixture-only RAG v2 host profile with exact real generator, embedding, reranking, schema, cache, manifest, and researchctl worker bindings and completing one fully traced candidate study run.
LastUpdated: 2026-07-18T18:00:00-04:00
WhatFor: Implement and qualify the first complete real-provider RAG DSL v2 research run without weakening canonical identity, evidence lineage, secret handling, or the researchctl boundary.
WhenToUse: Read before changing rag-worker provider wiring, adding generator/embedder/reranker adapters, creating model or prompt manifests, or claiming a RAG v2 run used real providers end to end.
---


# Real-provider RAG DSL v2 architecture and implementation guide

## Executive summary

RAG DSL v2 already has the semantic components required for a complete retrieval-augmented generation study: pure JavaScript authoring, canonical compilation, immutable corpus and evaluation inputs, generated representations, embeddings, lexical and vector indexes, channel-local collapse, weighted fusion, hydration, cross-encoder reranking, grounded answer generation, evaluation, structured traces, and generic researchctl execution. The remaining gap is at the host boundary. The checked-in `rag-worker` and reference product server construct `NewFixtureProviders()`. The worker can therefore prove graph, lineage, trace, and process behavior, but it cannot execute a fully real provider-backed pipeline.

This ticket will implement one explicit real-provider host profile and execute a bounded candidate study through the normal v2 path. The run must use a real structured-representation generator, real document and query embeddings, a real cross-encoder reranker, and a real grounded answer generator. It must use exact model and prompt manifests, a strict output-schema validator, a content-addressed cache, endpoint and credential references that never enter scientific specifications, and the existing researchctl process runner. The result must preserve source-evidence hydration, emit `rag-query-trace/v2`, record measured usage and cost, export through researchctl, reconstruct its canonical specification, and declare `fixtureProviders: false`.

The first successful run is a **qualified candidate run**, not automatically an adjudicated benchmark. This ticket proves that every real building block is wired, identified, validated, observable, and reproducible at the contract level. A benchmark claim still requires a separately frozen adjudication and holdout protocol.

### End state

At ticket completion, the following command shape must work with an explicitly selected provider profile:

```bash
rag-eval study run experiments/real-provider-v2/study.js \
  --inputs experiments/real-provider-v2/inputs.json \
  --project project.yaml \
  --experiment-id EXP-RAG-V2-REAL-001 \
  --researchctl-command researchctl \
  --worker-command rag-worker \
  --worker-arg=--provider-config \
  --worker-arg=/absolute/path/to/providers.yaml \
  --secret-env GENERATOR_API_KEY \
  --output json
```

The exact CLI spelling may be adjusted to the existing Glazed command conventions, but the lifecycle may not change:

```text
JavaScript study
  -> RAG compiler
  -> immutable input resolution
  -> generic researchctl specification and run
  -> process-boundary rag-worker
  -> real provider set
  -> canonical native operators
  -> traces, metrics, artifacts, usage, cost
  -> generic researchctl export and reconstruction
```

### Acceptance definition of “all proper real building blocks”

A complete acceptance cell contains all of these stages:

1. a frozen real corpus envelope and evaluation envelope;
2. native unitization and Unicode-safe chunking;
3. real structured summary generation;
4. real synthetic-question generation;
5. raw, summary, and question representation materialization;
6. real corpus and query embeddings from the same exact embedding manifest;
7. native BM25 and vector indexes;
8. BM25 and vector retrieval channels;
9. channel-local collapse before weighted RRF;
10. final collapse and exact source hydration;
11. a real cross-encoder reranker over hydrated source evidence;
12. real grounded answer generation with validated source citations;
13. target-aware retrieval and answer observations;
14. complete model, prompt, lineage, timing, usage, cost, failure, and cache traces;
15. researchctl run/attempt/artifact custody and canonical export reconstruction.

No fixture implementation may satisfy a provider interface in the acceptance process. No old `raglab` or `rag-sol2` runtime may be restored.

## 1. Problem statement

RESEARCHCTL-014 established a coherent RAG v2 architecture and deliberately used deterministic fixture providers to prove semantics before binding external services. This was appropriate for compiler and runtime validation: fixture summaries, questions, and 32-dimensional hash embeddings are deterministic, fast, cost-free, and easy to freeze. They prove that representation multiplicity, collapse, fusion, hydration, evaluation, and trace invariants work.

They do not prove that the standard worker can operate real model services. The current worker creates fixtures immediately before engine execution (`cmd/rag-worker/main.go:126-128`). The current reference product host does the same (`cmd/rag-product-server/main.go:48-49`). The fixture type implements generation only for structured summaries and synthetic questions; it does not implement a cross-encoder reranker, and its generation behavior is not a real answer model. Consequently, the final system has complete semantic ports but an intentionally incomplete host profile.

The missing work is not a redesign of the DSL or researchctl. It is a qualification and host-wiring project. It must answer these questions concretely:

- How does a worker resolve a public model reference to an exact manifest and a private operational endpoint?
- How are generator, embedder, and reranker adapters constructed without putting secrets or mutable URLs in canonical study JSON?
- How does preflight prove that the selected worker profile can satisfy all operators before allocating a run?
- How are model revisions, provider adapter versions, prompt bytes, output schemas, tokenization, truncation, request parameters, and pricing frozen?
- How are malformed, partial, non-finite, or untraceable provider responses rejected?
- How are expensive provider results cached without making cache state a hidden semantic input?
- How does one execute and inspect a candidate run in which every provider-backed stage is real?

## 2. Scope and non-goals

### 2.1 In scope

- A host-only real-provider configuration contract.
- A provider-set loader that resolves exact public manifests and private operational references.
- A Geppetto-backed embedding adapter, initially targeting the previously verified Ollama `nomic-embed-text` route if the model digest can be frozen.
- A Geppetto-backed text-generation adapter for structured summaries, synthetic questions, and grounded answers.
- A thin Geppetto-to-RAG cross-encoder adapter, initially binding the merged profile-backed Geppetto llama.cpp `/v1/rerank` provider selected during Phase 0.
- A non-fixture JSON Schema validator for structured provider output.
- A persistent content-addressed provider cache with observable hit/miss state and atomic writes.
- Provider capability reporting and exact execution preflight.
- Injection into `cmd/rag-worker` and `cmd/rag-product-server` without changing the engine's provider interfaces.
- Exact model and prompt manifests and checked-in non-secret profile examples.
- Unit, conformance, integration, process-boundary, race, security, and failure tests.
- A smoke run followed by one bounded candidate study through researchctl.
- A researchctl export, canonical reconstruction proof, trace audit, and measured resource/cost report.

### 2.2 Explicit non-goals

- No compatibility aliases for `pkg/raglab`, `rag-lab-worker`, or `rag-sol2`.
- No provider calls from JavaScript authoring or compilation.
- No RAG-specific provider knowledge in researchctl.
- No endpoint URL, API token, SSH hostname, or credential in `rag-pipeline-execution/v2`.
- No implicit fallback from a real provider to a fixture or another real provider.
- No claim that a candidate dataset is an adjudicated benchmark.
- No general multi-tenant provider control plane.
- No untrusted-worker sandbox; that remains a separate infrastructure problem.
- No long-lived online production deployment beyond proving the same provider set can construct `ragproduct.Runtime`.

## 3. System orientation for a new intern

A new developer should understand five boundaries before writing code.

### 3.1 Authoring boundary

`pkg/ragmodel` and `pkg/gojamodules/rag` turn JavaScript builder calls into Go-owned values. Configurator functions execute immediately. Compilation produces canonical data; it does not call providers. A model string in JavaScript is a logical manifest reference, not a network endpoint.

```javascript
const rag = require("rag");

const pipeline = rag.pipeline("real-all", p => p
  .corpus(rag.inputs.corpus("corpus"))
  .units(rag.units.agentsViewRuns())
  .chunks(rag.chunks.recursive({maxRunes: 1200, overlapRunes: 120}))
  .representations(rag.representations.all({
    summary: rag.representations.structuredSummary("summary-v1", {
      model: "generator-primary",
      prompt: "transcript-summary-v2",
      outputSchema: "transcript-rag-summary/v1"
    }),
    questions: rag.representations.syntheticQuestions("questions-v1", {
      model: "generator-primary",
      prompt: "transcript-questions-v2",
      count: 4
    })
  }))
  .embedding(rag.embeddings.model("embedding-primary", {
    dimensions: 768,
    normalize: "l2"
  })));
```

The exact builder syntax must follow the checked-in v2 declarations. The important invariant is that `generator-primary` and `embedding-primary` are stable public references resolved later by the host.

### 3.2 Contract and compiler boundary

`pkg/ragcontract` owns wire DTOs and manifests. `pkg/ragcompiler` owns registered operators, typed ports, defaults, required resources, graph validation, normalization, and identity. Provider qualification must not create a second configuration language for pipeline semantics.

The compiler already marks provider requirements (`pkg/ragcompiler/registry.go:101-121`):

- generated representations require model and prompt manifests, a generator, cache, and artifact store;
- embeddings require a model manifest and embedder;
- reranking requires a model manifest and reranker;
- answer generation requires model and prompt manifests and a generator.

The new host uses this metadata for preflight. It does not reinterpret operator behavior.

### 3.3 Operator and engine boundary

`pkg/ragoperators` defines narrow host interfaces (`types.go:112-158`):

```go
type TextGenerator interface {
    Generate(context.Context, GenerationRequest) (GenerationResult, error)
}

type Embedder interface {
    Embed(context.Context, string, []string) ([][]float64, Usage, error)
}

type Reranker interface {
    Rerank(context.Context, RerankRequest) ([]RerankScore, error)
}
```

The engine receives these through `ragengine.Options`. Operators remain responsible for semantic validation. For example, the embedding operator resolves the model manifest, checks vector count, dimensions, non-finite values, normalization, and model lineage (`represent.go:284-354`). The reranker checks exact tokenization and truncation policy, one score per candidate, stable ordering, and trace identity (`rank.go:240-310`). The answer operator verifies that every returned citation names hydrated evidence (`rank.go:318-372`).

Provider adapters should not duplicate these semantic checks, but they should reject malformed transport responses before values reach the operator.

### 3.4 Host boundary

A host constructs operational dependencies. `ragproduct.Bindings` already makes this explicit (`pkg/ragproduct/runtime.go:26-34`): corpus, manifests, schemas, generator, embedder, reranker, cache, and trace sink are passed in by the host. The worker needs the same construction discipline.

The host may know:

- local or remote endpoint locations;
- credential references;
- HTTP client policy;
- transport timeouts and response limits;
- profile registry locations;
- persistent cache directories;
- provider health and availability.

The canonical RAG execution may know:

- logical model and prompt references;
- exact public manifest digests;
- tokenization, truncation, dimensions, normalization, and request parameters;
- operator versions and semantic timeouts;
- usage and cost observations.

Private operational state and public scientific identity must remain separate.

### 3.5 Researchctl boundary

`pkg/researchctladapter` wraps canonical RAG execution as opaque `domainConfig`, stages immutable inputs, probes the worker, and invokes researchctl. Researchctl owns run allocation, attempts, retries, timestamps, artifact custody, observation framing, persistence, and export. It does not decode model manifests or know what an embedder is.

`CheckWorker` currently verifies protocol, runner version, and RAG domain (`pkg/researchctladapter/run.go:42-84`). The provider ticket will extend RAG-owned preflight without teaching researchctl about provider types.

## 4. Current state and evidence

### 4.1 Worker profile is fixture-only

`cmd/rag-worker/main.go:72-128` performs the correct generic and domain validations:

1. decode the request;
2. emit a `researchctl-runner-stdio/v1` hello;
3. verify protocol and domain;
4. strictly decode canonical execution;
5. open staged corpus and evaluation envelopes;
6. validate RAG lineage;
7. execute the engine.

At the last step it constructs `NewFixtureProviders()` and passes no reranker. This is the exact replacement point; the preceding custody and validation path should remain unchanged.

### 4.2 Product host is also fixture-only

`cmd/rag-product-server/main.go:48-49` constructs the same fixture resolver, schema validator, generator, and embedder. `pkg/ragproduct` itself is already host-neutral and verifies exact bindings before preparing the graph (`runtime.go:105-130`). Therefore provider construction belongs in a shared host package used by both binaries, not in `pkg/ragproduct`.

### 4.3 Contracts already represent exact provider semantics

`ragcontract.ModelManifest` contains:

- provider adapter version;
- model ID and model digest;
- dimensions;
- tokenization and truncation;
- normalization;
- provider implementation version;
- canonical request parameters.

`PromptManifest` contains prompt ID, template digest, input schema, and output schema (`pkg/ragcontract/manifests.go:85-102`). The provider ticket should populate and verify these contracts rather than introduce another model identity record.

### 4.4 Real embedding infrastructure has already been exercised

The repository's older embedding service resolves Geppetto embedding providers either directly or through profile registries (`internal/services/embedding/provider.go:16-125`). Geppetto's current `embeddings.Provider` supports single and batch generation and reports model name and dimensions. Its Ollama adapter validates outbound URLs, calls `/api/embeddings`, honors context, and bounds concurrency to four in its batch helper (`geppetto/pkg/embeddings/ollama.go:14-110`).

A prior operator playbook verified a loopback-only SSH tunnel to Mac-hosted Ollama and `nomic-embed-text` at 768 dimensions. That evidence proves feasibility; it is not a current v2 binding. This ticket may extract the provider-resolution logic into a clean v2 host package but must not revive the old laboratory lifecycle.

### 4.5 A real reranker protocol has already been probed

The earlier llama.cpp BGE probe recorded:

- llama-server build `1 (cb295bf59)` on Darwin arm64;
- model blob digest prefix `10a8e2b5…a9c44cd`;
- loopback `/v1/rerank` endpoint;
- 0.202822-second three-document request;
- finite negative relevance scores;
- response indices mapping to submitted documents;
- `top_n` changing response cardinality.

The v2 adapter must request a score for every submitted candidate, map response indices back to immutable chunk IDs, accept any finite score, reject missing or duplicate indices, and sort descending. The current `ragoperators.Reranker` interface and operator already enforce complete chunk-ID coverage after transport decoding.

### 4.6 Real generation infrastructure exists but needs a RAG adapter

Geppetto's provider-neutral `engine.Engine` accepts a context and a structured `turns.Turn` and returns an updated turn (`geppetto/pkg/inference/engine/engine.go:9-15`). The adapter must translate a RAG `GenerationRequest` into an exact prompt and turn, collect final text or structured output, token usage, finish reason, and provider cost, and validate shape before returning `GenerationResult`.

The RAG worker must not expose `require("geppetto")` or execute a JavaScript provider callback. Geppetto is used as a Go host library behind `TextGenerator`.

## 5. Gap analysis

| Area | Existing capability | Missing work |
| --- | --- | --- |
| Authoring | Typed model/prompt references | Complete real-provider example study and inputs |
| Contracts | Model and prompt manifests | Authoritative manifests for selected services and prompt files |
| Compiler | Required-resource metadata | Aggregate requirements for a compiled execution during preflight |
| Engine | Provider interfaces and strict semantic checks | None; retain current boundary unless tests find a contract gap |
| Worker | Strict protocol, input, lineage, trace, metric, artifact path | Provider config parsing, provider-set construction, capability report, close lifecycle |
| Embeddings | Geppetto providers and prior Ollama proof | RAG adapter, exact digest verification, usage conversion, bounded batching |
| Generation | Geppetto inference engine | Prompt renderer, structured output decoder, answer/citation decoder, usage/cost mapping |
| Reranking | v2 operator, prior llama.cpp probe, and merged Geppetto reranker | Thin RAG identity/trace adapter plus host profile config |
| Schemas | Fixture validator | General registry-backed JSON Schema validator |
| Cache | In-memory cache | Persistent content-addressed cache with atomic writes and secret-safe metadata |
| Product host | Explicit `Bindings` | Shared provider-set loader instead of fixtures |
| Study lifecycle | Researchctl adapter and worker process | Secret/config propagation and provider-aware RAG preflight |
| Evidence | v2 traces and manifests | Real-provider conformance traces, cost audit, exported candidate run |

## 6. Proposed architecture

### 6.1 Package layout

The recommended package layout is:

```text
pkg/ragproviders/
  config.go                 strict host-only config DTO and loader
  profile.go                resolved ProviderSet and lifecycle
  requirements.go           derive/check execution requirements
  manifests.go              file-backed exact manifest registry
  schemas.go                JSON Schema registry and validator
  cache.go                  atomic content-addressed provider cache
  redaction.go              provider-safe error normalization
  geppetto/
    embeddings.go           ragoperators.Embedder adapter
    generation.go           ragoperators.TextGenerator adapter
    reranker.go             ragoperators.Reranker identity/trace adapter
    prompts.go              exact prompt rendering and response decoding
    usage.go                token/cost mapping

cmd/rag-worker/
  main.go                   parse host flags, load ProviderSet, advertise/check, execute

cmd/rag-product-server/
  main.go                   same ProviderSet loader, product-owned request lifecycle

experiments/real-provider-v2/
  study.js
  product.js
  inputs.json
  provider-config.example.yaml
  manifests/
    models/*.json
    prompts/*.json
  prompts/*
  schemas/*
  README.md
```

`pkg/ragproviders` is host integration, not canonical domain semantics. It may import Geppetto and HTTP clients. `pkg/ragcontract`, `pkg/ragcompiler`, and `pkg/ragmodel` must not import it. `pkg/ragoperators` should continue to depend only on its interfaces.

### 6.2 Host-only configuration

A strict configuration file describes how public manifest references map to operational adapters:

```yaml
schemaVersion: rag-provider-host-config/v1
profileId: ttc-real-local-v1
manifests:
  modelsDir: /absolute/path/to/manifests/models
  promptsDir: /absolute/path/to/manifests/prompts
schemas:
  directory: /absolute/path/to/schemas
cache:
  kind: filesystem-content-addressed/v1
  directory: /absolute/path/to/cache
  maxEntryBytes: 4194304
providers:
  embedding-primary:
    kind: geppetto-embedding/v1
    modelManifest: ollama-nomic-embed-text-768-v1
    endpointRef: env:RAG_EMBEDDING_BASE_URL
  generator-primary:
    kind: geppetto-generation/v1
    modelManifest: selected-generator-v1
    endpointRef: env:RAG_GENERATOR_BASE_URL
    credentialRef: env:RAG_GENERATOR_API_KEY
  reranker-primary:
    kind: geppetto-reranker/v1
    modelManifest: bge-reranker-v2-m3-q4-v1
    profileRef: bge-reranker-local
```

The loader must reject unknown fields, relative manifest/schema/cache paths unless deliberately resolved against the config directory, duplicate logical references, unsupported adapter versions, missing environment references, and endpoint URLs outside an explicit allow policy.

The config file is operational input. The canonical execution binds exact public manifest digests. Changing an endpoint without changing semantic behavior does not change study identity; changing model bytes, adapter behavior, prompt bytes, tokenization, truncation, or request parameters requires a new manifest and therefore changes identity.

### 6.3 ProviderSet API

```go
type ProviderSet struct {
    ProfileID    string
    ProfileDigest string

    Manifests ragoperators.ManifestResolver
    Schemas   ragoperators.OutputSchemaValidator
    Generator ragoperators.TextGenerator
    Embedder  ragoperators.Embedder
    Reranker  ragoperators.Reranker
    Cache     ragoperators.Cache

    Capabilities Capabilities
    closeOnce sync.Once
    closeErr  error
}

func Load(ctx context.Context, path string, opts LoadOptions) (*ProviderSet, error)
func (p *ProviderSet) CheckExecution(execution ragcontract.PipelineExecution) error
func (p *ProviderSet) EngineOptions() ragengine.Options
func (p *ProviderSet) Close() error
```

`Load` performs only bounded startup work: strict config parsing, manifest/schema loading, adapter construction, endpoint policy validation, and optional cheap health checks. It must not embed the corpus or generate study data.

`CheckExecution` traverses normalized nodes and bindings, then confirms:

- every referenced model and prompt resolves;
- manifest digests match execution bindings;
- dimensions, tokenization, truncation, and output schemas agree with node config;
- every required provider capability is present;
- no fixture adapter is present when the execution requires the real-only profile;
- cache and schema capabilities exist for operators that require them.

### 6.4 Public provider profile descriptor

The worker hello should expose a non-secret RAG extension that the RAG adapter can inspect:

```json
{
  "type": "hello",
  "hello": {
    "protocolVersion": "researchctl-runner-stdio/v1",
    "runner": {"name":"rag-worker","resolvedVersion":"rag-worker/v2"},
    "domains": [{"domain":"rag-pipeline/v2","schemaVersion":"rag-pipeline-execution/v2"}],
    "extensions": {
      "ragProviderProfile": {
        "schemaVersion": "rag-provider-capabilities/v1",
        "profileId": "ttc-real-local-v1",
        "profileDigest": "sha256:...",
        "fixtureProviders": false,
        "capabilities": ["generator", "embedder", "reranker", "schema-validator", "persistent-cache"],
        "modelManifestDigests": ["sha256:..."],
        "promptManifestDigests": ["sha256:..."]
      }
    }
  }
}
```

The generic protocol fields remain unchanged. Researchctl may ignore the RAG extension. `pkg/researchctladapter` parses it and compares the exact execution requirements before allocation. The worker repeats `CheckExecution` after strict decoding. Preflight improves failure timing; worker-side validation remains authoritative.

If extending hello is incompatible with the public runner DTO, implement a separate RAG-owned `rag-worker capabilities --provider-config ... --output json` probe and call it before generic hello negotiation. Do not add provider fields to generic researchctl domain types.

### 6.5 Secrets and endpoint policy

Provider config stores references, not values:

```text
credentialRef: env:RAG_GENERATOR_API_KEY
endpointRef: env:RAG_GENERATOR_BASE_URL
```

The worker resolves these only in the host process. `researchctladapter.RunOptions.SecretEnvironment` already passes names to researchctl (`run.go:132-134`) so generic secret canaries can protect persistence. The implementation must maintain a redaction set containing resolved secret values and sensitive URL components.

Endpoint validation requirements:

- parse with `net/url`;
- allow only configured schemes;
- require an explicit allowlist for hostnames or loopback endpoints;
- reject userinfo in URLs;
- reject redirects to disallowed destinations;
- use a bounded HTTP client and response body;
- never include raw endpoint or authorization headers in traces or product errors;
- permit private loopback tunnels only when the host profile explicitly opts in.

### 6.6 Exact model manifests

A real embedding manifest should resemble:

```json
{
  "schemaVersion": "rag-model-manifest/v1",
  "digest": "sha256:<canonical-manifest-digest>",
  "parents": [],
  "providerAdapterVersion": "geppetto-embedding/v1",
  "modelId": "nomic-embed-text",
  "modelDigest": "sha256:<actual-model-blob-or-provider-revision>",
  "dimensions": 768,
  "tokenization": "nomic-embed-text:<frozen-revision>",
  "truncation": "provider-reject-or-frozen-policy",
  "normalization": "l2",
  "implementationVersion": "ollama:<exact-server-version>",
  "requestParameters": {"endpoint":"/api/embeddings","batchConcurrency":4}
}
```

Do not use `latest` as scientific identity. A mutable service tag may be used operationally only if startup verifies it resolves to the manifest's exact model digest. If the service cannot report a stable revision or the model bytes cannot be hashed, the manifest must state the strongest provider-issued immutable revision available and the qualification report must record the limitation.

A reranker manifest must additionally freeze input template, tokenizer, truncation, server adapter, context limit, and request protocol. A generation manifest must freeze model revision, sampling parameters, seed behavior, response format, and provider adapter version.

### 6.7 Prompt and schema registry

Prompts are checked-in files with exact bytes. A prompt manifest identifies:

- prompt ID;
- template digest;
- input schema;
- output schema.

The generator adapter renders only known prompt IDs from the registry. It does not accept an arbitrary prompt body from host environment or JavaScript.

Required first prompts:

```text
transcript-summary-v2
transcript-questions-v2
grounded-answer-with-source-citations-v1
```

The schema registry loads checked-in JSON Schemas by logical ID. It implements `ragoperators.OutputSchemaValidator` using a maintained JSON Schema library and strict format policy. Structured summaries must validate before materialization. The grounded answer decoder must validate answer text, abstention, finish reason, and citation chunk IDs before returning `GenerationResult`.

### 6.8 Geppetto embedding adapter

The adapter converts Geppetto `[][]float32` to RAG `[][]float64`, preserves ordering, and records measured usage when the provider exposes it.

```go
type Embedder struct {
    providers map[string]embeddings.Provider
    usage     UsageMeter
}

func (e *Embedder) Embed(
    ctx context.Context,
    modelID string,
    texts []string,
) ([][]float64, ragoperators.Usage, error) {
    provider := e.providers[modelID]
    if provider == nil {
        return nil, Usage{}, ErrModelUnavailable
    }

    vectors32, err := provider.GenerateBatchEmbeddings(ctx, texts)
    if err != nil {
        return nil, Usage{}, Redact(err)
    }
    vectors := convertFinite(vectors32)
    return vectors, e.usage.ForEmbedding(modelID, texts), nil
}
```

The existing embedding operator remains responsible for exact count, configured dimensions, finite values, L2 normalization, vector digests, and embedding-set manifests.

### 6.9 Geppetto generation adapter

The same generator interface serves three request kinds:

```text
representations.structured-summary
representations.synthetic-questions
answer
```

The adapter dispatches by request kind to a typed prompt renderer and response decoder. It must not put branching semantics in the model prompt alone.

Pseudocode:

```go
func (g *Generator) Generate(ctx context.Context, req GenerationRequest) (GenerationResult, error) {
    model := g.models.Resolve(req.Model)
    prompt := g.prompts.Resolve(req.Prompt)

    input := BuildTypedInput(req)
    rendered := prompt.Render(input)
    turn := turns.NewUserTurn(rendered)

    outputTurn, providerResult, err := RunInferenceWithResult(ctx, model.Engine, turn)
    if err != nil {
        return GenerationResult{}, RedactProviderError(err)
    }

    raw := ExtractFinalAssistantText(outputTurn)
    result := DecodeByKind(req.Kind, raw, req.Count, req.Evidence)
    result.InputTokens = providerResult.Usage.InputTokens
    result.OutputTokens = providerResult.Usage.OutputTokens
    result.Cost = g.pricing.Calculate(model.Manifest, providerResult.Usage)
    result.FinishReason = providerResult.FinishReason
    return result, nil
}
```

For grounded answers, the model output contract should be structured JSON rather than citation parsing from prose:

```json
{
  "answer": "...",
  "citationChunkIds": ["chunk:..."],
  "abstained": false
}
```

The adapter checks shape. The native answer operator checks that every citation ID belongs to hydrated evidence. This two-level validation is deliberate.

### 6.10 Geppetto cross-encoder reranker adapter

Geppetto owns the llama.cpp transport protocol: URL/redirect policy, bounded request and response IO, strict decoding, provider index-to-caller-ID mapping, cancellation, finite score validation, deterministic provider ordering, and provider usage. RAG must not recreate that client.

The RAG adapter supplies durable chunk IDs and exact already-truncated source-evidence text, then requires complete score coverage before handing results to the native operator:

```go
func (r *GeppettoReranker) Rerank(ctx context.Context, req RerankRequest) ([]RerankScore, error) {
    documents := make([]rerank.Document, len(req.Candidates))
    for i, candidate := range req.Candidates {
        documents[i] = rerank.Document{
            ID:   candidate.Chunk.Record.ID,
            Text: ApplyExactInputPolicy(candidate.Chunk.Text, req),
        }
    }

    response, err := r.provider.Rerank(ctx, rerank.Request{
        Model:     req.Model,
        Query:     req.Query,
        Documents: documents,
        TopN:      len(documents), // complete coverage, never final display limit
    })
    if err != nil { return nil, err }
    if len(response.Results) != len(documents) { return nil, errIncompleteScores }

    scores := make([]RerankScore, len(response.Results))
    for i, result := range response.Results {
        scores[i] = RerankScore{ChunkID: result.DocumentID, Score: result.Score}
    }
    return scores, nil
}
```

The adapter validates that Geppetto reports the manifest-selected provider/model and maps optional usage, cost, duration, and request ID into the RAG-owned observation path once the trace contract is extended or a demonstrated telemetry gap is resolved. The native operator remains authoritative for source-evidence identity, complete-score enforcement, final result limiting, stable RAG ordering, and `RerankingTrace` construction.

### 6.11 Persistent content-addressed cache

The fixture worker uses `NewMemoryCache()`, which disappears after each process. Real summary and question generation is expensive, and preparation may be repeated across cells or runs. The first real profile needs a persistent cache implementing the existing `ragoperators.Cache` interface.

Cache rules:

- the key is the canonical semantic digest already computed by the operator;
- values are exact serialized `GenerationResult` bytes;
- writes use temporary files, `fsync` where appropriate, and atomic rename;
- reads enforce maximum size and strict JSON decoding;
- paths are derived from validated hex digests, never user strings;
- entries contain no credential or endpoint;
- cache hit/miss remains visible in representation derivation traces;
- a corrupt entry is quarantined or fails explicitly according to a documented policy;
- concurrent writers for the same key produce one valid final value;
- provider/model/prompt/config identity must remain part of the key.

A cache accelerates execution but cannot change declared semantics. For nondeterministic generation, a hit reproduces a previous provider result. The study must record seed policy and cache outcome so a reviewer understands whether generation was newly sampled or reused.

## 7. End-to-end execution flow

```mermaid
sequenceDiagram
    participant JS as study.js
    participant C as ragcompiler
    participant A as researchctladapter
    participant R as researchctl
    participant W as rag-worker
    participant P as ProviderSet
    participant E as ragengine
    participant M as Model services

    JS->>C: pure typed study
    C-->>A: canonical execution cells
    A->>W: capability probe with provider config args
    W->>P: strict load manifests, schemas, adapters, cache
    P-->>W: public capability descriptor
    W-->>A: hello plus RAG profile extension
    A->>A: compare execution requirements
    A->>R: generic opaque specification
    R->>R: allocate run and stage immutable inputs
    R->>W: execute attempt
    W->>P: load and check exact execution
    W->>E: execute normalized graph with provider interfaces
    E->>M: summary and question generation
    M-->>E: structured outputs plus usage
    E->>M: corpus and query embeddings
    M-->>E: exact-dimension vectors plus usage
    E->>M: rerank hydrated candidates
    M-->>E: complete finite scores plus usage
    E->>M: grounded answer request
    M-->>E: structured answer and source citation IDs
    E-->>W: artifacts, query traces, metrics, usage, cost
    W-->>R: bounded NDJSON observations and completion
    R->>R: verify custody and commit after clean exit
    R-->>A: run result and exportable identity
```

### 7.1 Static and query-dependent provider work

`ragengine.Prepare` executes nodes that do not transitively depend on the query. In the complete pipeline:

| Stage | Static or query-dependent |
| --- | --- |
| Unitization and chunking | Static |
| Summary and question generation | Static |
| Corpus representation embeddings | Static |
| BM25 and vector index construction | Static |
| Query embedding | Query-dependent |
| Retrieval, collapse, fusion, hydration | Query-dependent |
| Reranking | Query-dependent |
| Grounded answer generation | Query-dependent |
| Evaluation | Query-dependent |

The worker's study engine may prepare static work once per cell; the product runtime retains prepared state across requests. The provider set and cache must be safe under both lifecycles.

### 7.2 Failure flow

```text
provider transport or shape failure
  -> adapter returns redacted typed error
  -> operator wraps stable RAG_* boundary code
  -> engine emits partial evidence and failure observation where available
  -> worker emits bounded error frame
  -> researchctl records failed attempt
  -> no successful completion is committed
```

There is no fixture fallback, provider fallback, lexical-only fallback, or unrecorded retry. If a retry is desired, it must be an explicit host/attempt policy with observable attempt identity.

## 8. Provider qualification protocol

A provider is not qualified merely because one HTTP request succeeds. Each adapter/model pair must have a qualification record containing the following evidence.

### 8.1 Common requirements

- exact adapter version;
- exact server implementation and version;
- exact model ID and digest or immutable provider revision;
- endpoint policy and credential-reference mechanism;
- request parameters and defaults;
- timeout, cancellation, retry, and maximum response behavior;
- malformed-response corpus;
- secret-canary scan;
- measured usage fields and pricing revision;
- one saved safe request/response shape without private content or credentials;
- deterministic or tolerance-based conformance expectations.

### 8.2 Embedding qualification

- empty input policy;
- batch ordering and cardinality;
- exact dimensions;
- finite values;
- normalization location;
- tokenizer and truncation policy;
- same model for corpus and query embeddings;
- repeated-input stability or measured tolerance;
- cancellation under an active batch;
- cache behavior if Geppetto-level caching is enabled.

### 8.3 Generation qualification

- exact prompt bytes and output schema;
- structured summary validity;
- exact synthetic question count;
- answer JSON validity;
- source citation ID validity;
- abstention behavior;
- seed/sampling behavior;
- input/output token reporting;
- finish reason mapping;
- context overflow behavior;
- refusal and provider safety-block behavior.

### 8.4 Reranker qualification

- input index to chunk-ID mapping;
- all candidate scores returned;
- duplicate, missing, out-of-range index rejection;
- finite scores, including valid negative scores;
- deterministic stable tie handling in the native operator;
- exact input template, tokenization, and truncation;
- context and candidate limits;
- timeout/cancellation;
- usage reporting.

## 9. First complete study design

The acceptance study should be intentionally small before any larger matrix.

### 9.1 Corpus and dataset

Use the existing frozen TTC corpus and evaluation envelope because their lineage and target mapping are already understood. Select a bounded candidate subset, for example 5-10 queries, with explicit `status: candidate`. The subset must include:

- one query expected to match lexical terms;
- one query expected to benefit from semantic retrieval;
- one query with multiple representations mapping to the same unit;
- one query requiring source citation hydration;
- one query where abstention is acceptable if evidence is weak.

Do not alter judgments to make the real pipeline look successful.

### 9.2 One acceptance cell

The first cell should use:

```text
units:          transcript.units.agents-view-runs/v1
chunks:         chunks.recursive/v1
representations: raw + structured-summary + synthetic-questions
embeddings:     real exact model, normalized as declared
index:          index.bleve-multi/v1
channels:       retrieve.bm25/v1 + retrieve.vector/v1
collapse:       collapse.parent/v1 independently per channel
fusion:         fusion.weighted-rrf/v1
final collapse: collapse.final/v1
hydration:      hydrate.source/v1
reranker:       rerank.cross-encoder/v1 with real model
answer:         generate.answer/v1 with real model and required/source citations
evaluation:     evaluate.retrieval/v1 or active registered evaluator
```

The study is not complete if it bypasses generated representations, vector retrieval, reranking, or answer generation.

### 9.3 Required run labels

```json
{
  "evaluation.status": "candidate",
  "benchmarkClaim": "false",
  "fixtureProviders": "false",
  "providerProfile": "ttc-real-local-v1",
  "qualificationStatus": "candidate-qualified"
}
```

Use the actual supported label location and types. The intent is mandatory even if the exact envelope uses strings.

### 9.4 Required result audit

For every query, verify:

- matched representation and parent lineage;
- one contribution per collapse key per channel;
- fusion contribution arithmetic;
- hydrated source chunk and citation;
- before/after reranking order and finite scores;
- answer citation IDs drawn only from hydrated evidence;
- model and prompt manifest digests;
- input/output/embedding tokens;
- cost or an explicit documented zero/local-unpriced policy;
- cache hit/miss;
- operator timing and provider failure state.

## 10. Implementation phases

### Phase 0: freeze the qualification target

1. Probe available embedding, generation, and reranking services.
2. Record server versions and exact model revisions/digests.
3. Choose one provider for each required interface.
4. Freeze prompt templates, output schemas, request parameters, tokenization, truncation, and pricing policy.
5. Decide whether local services are reached directly or through loopback SSH tunnels.
6. Write safe probe artifacts under this ticket's `scripts/` directory.

**Exit gate:** a reviewer can identify exact candidate services and explain how each model revision is verified. No production adapter code is written against an ambiguous `latest` identity.

### Phase 1: implement host config, manifests, schemas, and cache

1. Add strict `rag-provider-host-config/v1` decoding.
2. Add model/prompt file registries using existing `ragcontract` validation.
3. Add the JSON Schema registry.
4. Add persistent content-addressed cache.
5. Add endpoint allow policy, secret references, and redaction.
6. Add `ProviderSet` lifecycle and requirement checks.

**Exit gate:** a fixture-independent test profile loads entirely from temporary exact manifests and schemas; malformed config, path escape, missing secret, endpoint violation, and corrupt cache tests pass.

### Phase 2: implement and qualify real embedding

1. Adapt Geppetto `embeddings.Provider` to `ragoperators.Embedder`.
2. Verify model name/dimensions against the model manifest.
3. Add batch order, count, finite-value, context cancellation, and usage tests.
4. Run a bounded real probe through `embed.model/v1` and verify an embedding-set manifest.

**Exit gate:** the same exact model embeds corpus representations and a query; vectors have the declared dimensions and model manifest digest.

### Phase 3: implement and qualify real generation

1. Construct Geppetto engines from explicit host profile settings.
2. Add exact prompt registry and renderers.
3. Add summary, questions, and grounded-answer response decoders.
4. Map usage, finish reason, abstention, and cost.
5. Add structured-output, cardinality, citation, context-limit, cancellation, refusal, and secret tests.

**Exit gate:** all three `GenerationRequest.Kind` values execute against a real model and satisfy native operator validation.

### Phase 4: implement and qualify real reranking

1. Construct the selected Geppetto profile-backed reranker from host-only settings.
2. Add the thin RAG adapter that sends exact source evidence under caller-owned chunk IDs.
3. Require `TopN == len(candidates)`, then map Geppetto `DocumentID` results back to immutable chunks.
4. Test complete coverage, finite scores, timeout/cancellation, model mismatch, and provider usage propagation.
5. Capture exact model policy and RAG-owned rerank telemetry without duplicating Geppetto transport traces.

**Exit gate:** `rerank.cross-encoder/v1` produces a complete `RerankingTrace` from real scores over hydrated source evidence.

### Phase 5: wire worker and product hosts

1. Add provider flags to `rag-worker` and `rag-product-server`.
2. Load the provider set before advertising usable capabilities.
3. Extend RAG-owned capability preflight.
4. Pass exact `ragengine.Options`; remove unconditional fixture construction from real profiles.
5. Close provider registries, caches, and HTTP resources deterministically.
6. Preserve an explicitly named fixture profile for tests only, not as a fallback.

**Exit gate:** process-boundary tests prove a real-profile worker rejects missing capability before allocation and revalidates after startup. Product runtime constructs with the same exact provider bindings and has no researchctl dependency.

### Phase 6: execute smoke and candidate runs

1. Compile the complete one-cell study.
2. Run one query through preview and inspect every trace stage.
3. Run the bounded candidate dataset through researchctl.
4. Export and reconstruct the canonical specification.
5. Verify input bytes, artifact digests, traces, metrics, storage, usage, cost, and secret absence.
6. Record exact commands, run IDs, attempt IDs, durations, failures, and model service versions.

**Exit gate:** one successful exported run has `fixtureProviders: false` and evidence for every building block listed in the acceptance definition.

### Phase 7: harden and document

1. Run full tests, race tests, lint, vet, schema tests, fuzz targets, govulncheck, and dependency scans.
2. Add Glazed help for provider configuration and qualification.
3. Add an operator playbook for service/tunnel startup and safe shutdown.
4. Add a run interpretation guide distinguishing qualification from benchmarking.
5. Publish the final ticket bundle to reMarkable.

**Exit gate:** `docmgr doctor` passes, acceptance scripts are reproducible, and no fixture or secret appears in the candidate run except explicit negative assertions.

## 11. Test strategy

### 11.1 Unit tests

- strict provider config decode and unknown fields;
- environment and file reference resolution;
- manifest digest and model binding mismatch;
- endpoint allow/deny and redirect behavior;
- secret redaction in wrapped errors;
- schema registry loading and invalid structured output;
- cache traversal, corruption, atomicity, concurrency, and size limits;
- embedding count, dimensions, non-finite vectors, and usage conversion;
- generation kind dispatch, question count, answer citation schema, abstention, usage, and cost;
- reranker complete index mapping and finite scores;
- idempotent provider-set close.

### 11.2 Conformance tests

Use `httptest.Server` fixtures that mimic exact selected provider protocols. Save sanitized golden request and response bodies. A conformance fixture is not a model-quality fixture; it proves transport decoding and validation.

### 11.3 Process-boundary tests

- provider profile capability advertised before run allocation;
- missing model/prompt/reranker rejected by preflight;
- exact config and manifest rechecked in worker;
- secret environment forwarded but never persisted;
- cancellation reaches active provider calls;
- malformed provider response produces failed attempt and partial evidence;
- terminal completion occurs only after clean worker exit;
- artifact and trace frames remain bounded;
- canonical export reconstruction is byte-equivalent.

### 11.4 Product/study parity tests

Construct one product plan and its qualification study with the same exact provider set. Execute one fixed query against controlled conformance servers and compare `ResultTrace` values. The product binary must continue to import no researchctl package.

### 11.5 Live qualification tests

Live tests are opt-in and require explicit profile config. They must skip, not silently use fixtures, when services are unavailable.

```bash
RAG_PROVIDER_CONFIG=/abs/providers.yaml \
RAG_LIVE_PROVIDER_TESTS=1 \
go test ./pkg/ragproviders/... ./cmd/rag-worker -run Live -v -count=1
```

### 11.6 Full validation commands

```bash
go test ./pkg/ragcontract ./pkg/ragcompiler ./pkg/ragmodel \
  ./pkg/ragoperators ./pkg/ragengine ./pkg/ragproviders/... \
  ./pkg/researchctladapter ./pkg/ragproduct ./cmd/rag-worker \
  ./cmd/rag-product-server -count=1

go test -race ./pkg/ragproviders/... ./pkg/ragoperators \
  ./pkg/ragengine ./pkg/ragproduct ./cmd/rag-worker -count=1

go vet ./...
GOWORK=off go test ./... -count=1
GOWORK=off go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2 run ./...
govulncheck ./...
```

Also run the existing RAG v2 cutover and absence tests. Provider work must not restore retired packages or researchctl RAG dependencies.

## 12. Security model

### 12.1 Assets

- provider credentials;
- private endpoint topology;
- corpus and query text;
- generated representations and answers;
- model and prompt identities;
- research traces and artifacts;
- persistent cache entries.

### 12.2 Trust boundaries

```mermaid
flowchart LR
    S[Canonical study and immutable inputs] --> R[researchctl custody]
    R --> W[rag-worker process]
    W --> H[Host provider configuration]
    H --> P[External or local provider services]
    W --> O[Observations and artifacts]
    O --> R

    style H fill:#f5dff1,stroke:#85558c
    style P fill:#fff0d9,stroke:#a66a00
    style R fill:#e1f3e5,stroke:#3c7c4a
```

Researchctl trusts worker output only after generic frame and artifact checks. The worker trusts provider responses only after strict adapter and native operator validation. The canonical study never receives credentials.

### 12.3 Mandatory controls

- explicit endpoint allowlist;
- no URL userinfo;
- no arbitrary redirect following;
- bounded request and response sizes;
- context deadlines;
- secret references rather than secret values in config;
- secret-canary scans over stdout, stderr, traces, artifacts, exports, and cache metadata;
- cache permissions restricted to the executing user;
- canonical manifest files immutable during a run;
- no environment dump in diagnostics;
- no provider response body in product-facing errors;
- source/query text omitted from traces except canonical digests and allowed evidence artifacts.

## 13. Decision records

### Decision: add a shared RAG host provider package

- **Context:** The worker and product host need the same exact provider bindings, while operators and product runtime already depend on narrow interfaces.
- **Options considered:** implement providers directly in each command; add providers to `pkg/ragoperators`; create `pkg/ragproviders` used by hosts.
- **Decision:** Create `pkg/ragproviders` with adapter subpackages and a `ProviderSet` loader.
- **Rationale:** It centralizes operational policy without making contracts/operators depend on Geppetto or HTTP implementations.
- **Consequences:** Hosts gain one construction path; package dependency scans must keep `ragcontract`, `ragcompiler`, and `ragoperators` free of host dependencies.
- **Status:** proposed.

### Decision: use Geppetto as a Go library, not a JavaScript runtime dependency

- **Context:** Geppetto already provides embedding and inference abstractions, but RAG JavaScript must remain pure authoring.
- **Options considered:** call `require("geppetto")` from study files; call provider APIs directly in every adapter; wrap Geppetto Go interfaces behind RAG provider interfaces.
- **Decision:** Use Geppetto Go packages behind `ragoperators.TextGenerator` and `Embedder`.
- **Rationale:** This reuses proven provider/profile support while preserving the immediate-configurator and no-I/O authoring boundary.
- **Consequences:** Provider construction and turn translation require explicit Go adapters and conformance tests.
- **Status:** proposed.

### Decision: keep operational endpoints outside semantic identity

- **Context:** Loopback ports, SSH aliases, and credentials are deployment details, while model and adapter behavior affect scientific identity.
- **Options considered:** place full provider config in study JSON; omit provider identity entirely; bind public manifests in the study and private references in host config.
- **Decision:** Bind exact public manifests in canonical execution and keep endpoint/credential references in host config.
- **Rationale:** It preserves reproducibility without leaking secrets or making a port change create a different experiment.
- **Consequences:** Startup must prove that the operational service corresponds to the public manifest.
- **Status:** proposed.

### Decision: require exact provider capability before allocation and after startup

- **Context:** Current preflight checks protocol/domain but not actual generator/embedder/reranker/model availability.
- **Options considered:** fail only during execution; add generic provider types to researchctl; add a RAG-owned capability descriptor.
- **Decision:** Extend RAG-owned preflight with a public non-secret provider profile descriptor and repeat exact validation in the worker.
- **Rationale:** Incompatible workers fail before run allocation while researchctl remains domain-neutral.
- **Consequences:** Adapter and worker need a small profile-capability contract; generic protocol compatibility must be tested.
- **Status:** proposed.

### Decision: no fallback of any kind

- **Context:** A missing real provider could otherwise lead to fixture, lexical-only, or alternate-provider execution under the wrong identity.
- **Options considered:** fixture fallback; provider chain fallback; fail the attempt.
- **Decision:** Fail preflight or the attempt explicitly.
- **Rationale:** Scientific intent must match observed execution.
- **Consequences:** Availability is lower, but failures are interpretable and retryable through generic attempt policy.
- **Status:** accepted from RAG v2 architecture.

### Decision: use structured output for summaries and answers

- **Context:** Free-form model text makes schema and citation validation unreliable.
- **Options considered:** parse prose; prompt-only JSON without validation; structured JSON with checked-in schema.
- **Decision:** Require structured provider output and validate it before creating `GenerationResult`.
- **Rationale:** Native operators can enforce cardinality and evidence lineage only when adapter output is typed.
- **Consequences:** Provider adapters must support or emulate an exact structured-output contract and fail malformed generations.
- **Status:** proposed.

### Decision: preserve the existing native operator interfaces initially

- **Context:** The current interfaces already expose the information needed for the first real profile, but provider telemetry may reveal omissions.
- **Options considered:** redesign interfaces before integration; implement adapters first and change only for demonstrated gaps.
- **Decision:** Implement against current interfaces, adding a new version only if qualification proves a required semantic field cannot be represented.
- **Rationale:** Avoid speculative contract churn after RESEARCHCTL-014's completed cutover.
- **Consequences:** Usage or reranker telemetry that cannot be represented must be documented and addressed explicitly rather than hidden.
- **Status:** proposed.

### Decision: first completion is candidate qualification, not benchmark publication

- **Context:** Real providers remove fixture limitations but do not create adjudicated judgments or holdouts.
- **Options considered:** label the first complete run a benchmark; prohibit metrics; label it a candidate qualification run.
- **Decision:** Run metrics and traces but label the result candidate, `benchmarkClaim: false`, and `fixtureProviders: false`.
- **Rationale:** This proves operational and semantic completeness without overstating scientific evidence.
- **Consequences:** A separate benchmark-freeze ticket remains necessary for publication-quality comparisons.
- **Status:** accepted.

## 14. Alternatives considered

### Direct provider clients without Geppetto

This would reduce abstraction layers for one service but duplicate profile resolution, embedding providers, inference engines, usage handling, and security work already present in Geppetto. Direct clients remain appropriate only for a protocol Geppetto does not support; the selected llama.cpp reranker is no longer such a case.

### Reuse the old embedding service and old reranker packages unchanged

Those packages contain useful evidence and implementation details, but they belonged to removed prototype lifecycles and different contracts. Copying them unchanged would risk restoring ambiguous ownership. Extract the proven provider mechanics into v2 host adapters and write tests against current interfaces.

### Put providers in researchctl

Researchctl would then need RAG model, prompt, embedding, reranking, and trace semantics. This reverses the established dependency direction and makes generic lifecycle code domain-specific. It is rejected.

### Precompute all real artifacts outside the worker

Precomputing summaries, questions, and embeddings can be valuable later, but it would not prove that the v2 worker can execute every real building block. The acceptance run must exercise real provider interfaces inside the normal worker path. Produced immutable artifacts may then support future reuse.

### Use one general OpenAI-compatible client for every service

Embedding, generation, and reranking protocols have different response, cardinality, usage, and identity constraints. A shared HTTP substrate is acceptable; a single untyped adapter is not. Each RAG interface needs a strict protocol adapter.

### Make the provider profile part of `rag-pipeline-ir/v2`

This would mix deployment location and credentials with semantic graph intent. Exact public model/prompt manifests already provide the correct identity boundary. Host config remains separate.

## 15. Intern implementation workflow

A new intern should work in this order:

1. Read RESEARCHCTL-014's design, glossary, and final diary entries to understand the completed boundary.
2. Read `pkg/ragoperators/types.go`, then the embedding, reranking, and answer operators.
3. Read `pkg/ragengine/engine.go` and `prepared.go` to understand static versus query-dependent execution.
4. Read `cmd/rag-worker/main.go` and `pkg/researchctladapter/run.go` together.
5. Read `pkg/ragproduct/runtime.go` to see the existing host-injection pattern.
6. Run fixture tests and one fixture preview before changing code.
7. Implement host config/manifests/schemas/cache entirely against test doubles.
8. Add one provider adapter at a time, with conformance tests before live tests.
9. Wire the worker only after all adapters can be constructed and closed reliably.
10. Run one query and audit its entire trace before running a candidate dataset.

### Code review starting points

- Provider ownership: `pkg/ragproviders/profile.go` and imports.
- Secret safety: config loader, endpoint validator, redactor, worker stderr/error paths.
- Semantic identity: model/prompt manifests and `CheckExecution`.
- Embedding correctness: adapter plus `embed.model/v1` tests.
- Reranking correctness: index mapping, complete scores, native trace.
- Generation correctness: prompt bytes, output schemas, source citation IDs.
- Lifecycle: provider-set close, cancellation, worker clean exit, researchctl completion.
- Scientific honesty: labels, dataset status, failed-query handling, cost report.

## 16. Acceptance checklist

### Architecture

- [ ] Researchctl imports no RAG or provider package.
- [ ] JavaScript and compiler perform no provider I/O.
- [ ] Hosts construct providers explicitly through one shared package.
- [ ] Exact public manifests and private operational references remain separate.
- [ ] No retired runtime or compatibility alias returns.

### Providers

- [ ] Real structured summary generation succeeds.
- [ ] Real synthetic-question generation succeeds with exact count.
- [ ] Real corpus and query embeddings use one exact model manifest.
- [ ] Real cross-encoder returns complete finite scores.
- [ ] Real grounded answer generation returns valid source citation IDs.
- [ ] No fixture implementation is present in the acceptance process.

### Evidence

- [ ] Every generated representation records model/prompt lineage and cache outcome.
- [ ] Embedding and index artifacts record exact parent and model digests.
- [ ] Collapse occurs per channel before fusion.
- [ ] Reranking trace preserves before/after rank and retrieval score.
- [ ] Answers cite only hydrated source chunks.
- [ ] Usage, cost, duration, failure, and storage are reported.

### Worker and custody

- [ ] Provider capability mismatch fails before run allocation.
- [ ] Worker revalidates exact execution after allocation.
- [ ] Cancellation reaches active HTTP/inference calls.
- [ ] Completion commits only after clean process exit.
- [ ] Generic file and RAG manifest digests are both preserved.
- [ ] Export reconstruction reproduces canonical specification bytes.

### Security

- [ ] Config and manifest decoding reject unknown fields.
- [ ] Endpoints obey explicit allow policy.
- [ ] Credentials are references and never serialized.
- [ ] Secret-canary scans pass for stdout, stderr, trace, artifact, export, and cache metadata.
- [ ] Provider errors are redacted.
- [ ] Cache paths and file permissions are safe.

### Scientific status

- [ ] Run labels state `candidate` and `benchmarkClaim: false`.
- [ ] Run labels state `fixtureProviders: false`.
- [ ] Exact provider/model/prompt/tokenizer/truncation/request identities are published.
- [ ] Failures and abstentions remain in the denominator under a documented policy.
- [ ] No benchmark claim appears in docs or CLI output.

## 17. Risks and open questions

### Model digest availability

Ollama and hosted inference services differ in how they expose immutable model revisions. Phase 0 must determine whether each selected service can prove exact model identity. If a service exposes only a mutable alias, qualification is blocked until a stronger revision can be recorded.

### Generation determinism

Real generators may not be byte-deterministic even with fixed parameters. This does not invalidate a run, but identity and traces must record seed policy, request parameters, finish reason, and cache outcome. Reproducibility means reconstructing exact intent and observations, not promising identical stochastic output unless the provider guarantees it.

### Usage and pricing precision

The current `GenerationResult` has one scalar cost and token counts; embedding usage has `EmbeddingTokens`; reranker response usage is not directly represented in `RerankScore`. Qualification may reveal a justified contract extension. Any extension must be versioned and traced, not discarded.

### Static preparation duration and attempt timeouts

Real summary/question generation over a full corpus can exceed attempt limits. Begin with a bounded corpus/query set. Later durable preparation jobs may be necessary, but this ticket should first prove the complete path without introducing a second lifecycle.

### Tunnel availability

Loopback SSH tunnels are operational dependencies. A missing tunnel should fail provider health/preflight clearly. Tunnel details remain outside canonical identity, while the actual server/model revision remains inside the public manifest.

### Provider context limits

Summary, question, reranker, and answer models have different context limits and tokenizers. Truncation must be explicit and manifest-matched. Silent provider truncation is unacceptable because it changes behavior without trace evidence.

### Reranker protocol stability

The prior llama.cpp endpoint was marked subject to change. Geppetto owns the version-specific strict DTOs and conformance fixtures; the RAG profile must pin the server build, loaded model blob, Geppetto adapter revision, and model manifest so a transport drift fails qualification rather than silently changing a study.

## 18. Deliverables

1. `pkg/ragproviders` host integration package and adapter subpackages.
2. Strict provider config, capability, manifest, prompt, and schema artifacts.
3. Persistent content-addressed provider cache.
4. Real-provider wiring in `rag-worker` and reference product server.
5. Exact provider profile and complete example study.
6. Unit, conformance, process, race, security, parity, and live qualification tests.
7. Numbered acceptance scripts under this ticket.
8. One exported candidate run with every real stage and no fixture provider.
9. A run report with identities, traces, metrics, failures, usage, cost, storage, and limitations.
10. Updated Glazed help and operator playbook.
11. Updated investigation diary, tasks, changelog, file relations, and reMarkable bundle.

## 19. References

### Current RAG v2 implementation

- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-worker/main.go:72-132` — protocol/domain/input validation and current fixture construction.
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-product-server/main.go:35-58` — reference host's current fixture bindings.
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/types.go:112-161` — generator, embedder, reranker, manifest, schema, cache, and environment interfaces.
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcontract/manifests.go:85-102` — model and prompt manifest contracts.
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go:40-174` — generated representation requests, caching, schema validation, usage, and lineage.
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go:284-354` — embedding invocation and strict vector/materialization checks.
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/rank.go:235-310` — reranker model policy, complete-score invariant, and trace.
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/rank.go:313-372` — grounded answer generation and source citation validation.
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcompiler/registry.go:101-121` — required resources and capabilities by operator family.
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproduct/runtime.go:26-34,105-130` — host provider injection and prepared product construction.
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/run.go:42-145` — worker preflight, generic execution, worker args, secret environment, and output handling.
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/docs/guides/rag-product-runtime.md:1-77` — product lifecycle, policy, fixture limitation, and qualification.
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/docs/guides/rag-operator-authoring.md` — provider, manifest, cancellation, cost, and secret requirements.

### Proven provider evidence

- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/services/embedding/provider.go:16-125` — earlier Geppetto embedding profile resolution; evidence to extract, not an active v2 host.
- `/home/manuel/code/wesen/go-go-golems/geppetto/pkg/embeddings/embeddings.go:5-21` — current Geppetto embedding provider interface.
- `/home/manuel/code/wesen/go-go-golems/geppetto/pkg/embeddings/ollama.go:14-110` — current Ollama embedding adapter behavior.
- `/home/manuel/code/wesen/go-go-golems/geppetto/pkg/inference/engine/engine.go:9-15` — provider-neutral inference engine interface.
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/ttmp/2026/07/14/RAGEVAL-RAG-DSL-001--typed-fluent-javascript-rag-laboratory-module/reference/03-mimimi-ollama-tunnel-operator-playbook.md:34-187` — previously verified private Ollama embedding route.
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/ttmp/2026/07/15/RAGEVAL-RERANK-001--reranking-stage-for-the-immutable-ttc-rag-laboratory/scripts/02-llamacpp-bge-reranker-probe-results.md:1-67` — exact prior reranker request/response evidence.

### Predecessor architecture

- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/design-doc/01-composable-rag-dsl-v2-architecture-and-implementation-guide.md` — canonical v2 architecture and boundary decisions.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework/reference/01-investigation-diary.md` — implementation and acceptance history.
