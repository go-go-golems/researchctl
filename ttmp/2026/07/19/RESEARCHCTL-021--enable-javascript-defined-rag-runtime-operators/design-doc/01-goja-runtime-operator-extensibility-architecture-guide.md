---
Title: Goja runtime operator extensibility architecture guide
Ticket: RESEARCHCTL-021
Status: active
Topics:
    - rag
    - researchctl
    - javascript-bindings
    - architecture
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/processrunner/runner.go
      Note: |-
        Durable runner frame import into immutable laboratory evidence.
        Durable laboratory runner-frame import boundary
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-worker/main.go
      Note: |-
        Researchctl stdio worker protocol and provider loading boundary.
        Worker protocol and provider lifecycle boundary
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/gojamodules/rag/module.go
      Note: |-
        Current JavaScript study-building module and descriptor conversion boundary.
        Current Goja compile-time descriptor module
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/engine.go
      Note: |-
        Go execution loop, operator lookup, traces, metrics, and observer behavior.
        Runtime node execution and environment boundary
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/registry.go
      Note: |-
        Native runtime operator registry used by workers.
        Current native runtime operator boundary
ExternalSources: []
Summary: Hand-off architecture guide for allowing safe, reproducible JavaScript-defined RAG runtime operators through Goja.
LastUpdated: 0001-01-01T00:00:00Z
WhatFor: Give the in-house Goja expert an evidence-based current-state map and a concrete design/prototype plan.
WhenToUse: Read before proposing any JavaScript runtime operator implementation or relaxing the native operator boundary.
---


# Goja runtime operator extensibility architecture guide

## Executive summary

RAG JavaScript currently defines **what a study is**, not **how arbitrary runtime work executes**. The `rag` Goja module converts JavaScript calls into a canonical pipeline IR. The resulting JSON is persisted in a researchctl specification and later executed by `rag-worker`. At that point the source JavaScript callback no longer exists; the Go engine looks up each operator reference in `ragoperators.NativeRegistry()` and invokes Go code.

This is why a JavaScript lambda cannot currently implement the Flash combined-preparation experiment. Adding JavaScript runtime operators is feasible, but it is a platform feature—not merely a DSL convenience. The solution must package immutable JavaScript source with the study, execute it in a controlled Goja realm inside the worker, expose narrowly scoped host capabilities, and make every source/config/capability version part of canonical identity, cache identity, prepared-corpus identity, checkpoints, traces, and laboratory evidence.

This guide recommends a phased design: first ship a deterministic fixture-only JavaScript operator prototype with no network/filesystem access; then add typed RAG values and observability; only later add capability-gated provider calls. Do not allow arbitrary `require()`, host-object escape hatches, or implicit access to providers/secrets.

## 1. Current architecture

### 1.1 Compile-time JavaScript

`pkg/gojamodules/rag/module.go` exposes study, pipeline, descriptor, retrieval, and product builders to Goja. Calls such as:

```javascript
rag.representations.structuredSummary("summary", {
  generator: rag.generation.structured("generator-primary", {
    prompt: "ttc-summary-v1",
    outputSchema: "transcript-rag-summary/v1"
  })
})
```

construct `ragmodel.Descriptor` values. They are serialized into canonical `ragcontract.PipelineIR` nodes. JavaScript closures are not serialized; only data is. `ragcompiler` validates operator references/config fields, normalizes JSON, and creates a stable study/specification identity.

### 1.2 Native execution

At runtime, `ragengine.Engine` receives canonical pipeline IR and walks nodes in order. It calls `Registry.Lookup(node.Operator)`. The native registry in `pkg/ragoperators/registry.go` contains Go implementations such as `representations.structured-summary/v1`, `embed.model/v1`, `retrieve.vector/v1`, and `generate.answer/v1`.

The engine creates an `Environment` holding the manifest resolver, schema validator, generator, embedder, reranker, cache, progress emitter, trace, usage, and concurrency settings. Native operators are responsible for type checking, cancellation, deterministic ordering, and artifact materialization.

### 1.3 Researchctl process boundary

`cmd/rag-worker/main.go` decodes a generic researchctl stdio request, resolves canonical corpus/evaluation artifacts, validates lineage and providers, runs the engine, and emits hello/event/trace/metric/artifact/complete frames. `researchctl/pkg/lab/processrunner` persists those frames into immutable attempts. Therefore a JavaScript runtime operator must work inside the worker—not only in the study compiler—to obtain the same lifecycle, durable observations, and resumability properties.

## 2. Why a lambda is insufficient today

A lambda could be accepted syntactically during study construction, but without a new packaging/runtime contract it fails every important execution requirement:

| Requirement | Why a compile-time lambda cannot satisfy it |
|---|---|
| Re-execution | The worker receives JSON IR, not the original Goja closure. |
| Reproducibility | Closures can capture mutable ambient state and have no canonical digest. |
| Caching | Existing cache identity binds native operator/version/config/model/prompt/schema/settings, not executable source. |
| Checkpoints | Query/prepared identities cannot prove which lambda produced data. |
| Security | A generic closure could access an unrestricted `require`, host objects, secrets, or filesystem. |
| Cancellation | Go context cancellation cannot interrupt arbitrary JS unless the runtime is explicitly instrumented. |
| Observability | There is no defined JS-to-runner event/trace/metric/artifact bridge. |
| Provider policy | Provider profiles, concurrency gates, redaction, and cost accounting currently live in Go. |

The desired feature is consequently **serializable JavaScript operator modules**, not raw callback transport.

## 3. Proposed product model

Introduce a new operator reference family, for example:

```json
{
  "kind": "javascript.operator",
  "version": "v1"
}
```

with canonical config:

```json
{
  "module": {
    "digest": "sha256:...",
    "schemaVersion": "rag-javascript-operator-module/v1",
    "entry": "prepareCombined"
  },
  "inputSchema": {"chunks": "rag-chunk-set-manifest/v2"},
  "outputSchema": {"representations": "rag-representation-set-manifest/v2"},
  "capabilities": ["rag.values", "rag.observe"],
  "config": {"batchSize": 2}
}
```

The source must be staged as an immutable artifact, content-addressed, included in the execution specification, and copied into the worker’s allowed artifact root. The module digest and entry point must be explicit. Never identify an operator by source path alone.

### 3.1 Minimal module shape

```javascript
export function prepareCombined(ctx, inputs, config) {
  // inputs are JSON-compatible typed values, not Go host objects.
  const chunks = ctx.values.decode("chunks", inputs.chunks);
  const output = chunks.map((chunk) => ({
    id: chunk.id,
    summary: chunk.text.slice(0, 80),
  }));
  ctx.observe.progress({ phase: "prepare", completed: output.length, total: chunks.length });
  return ctx.values.encode("representations", output);
}
```

The exact syntax/module format is a design choice for the Goja expert: ESM-like transpiled source, CommonJS-like exports, or a project-local constrained module loader. The first prototype should choose one minimal format and avoid general package resolution.

## 4. Runtime realm and capability design

Create a fresh Goja runtime per operator invocation or per bounded worker execution, with no ambient globals beyond standard ECMAScript and explicit `ctx` APIs. Do not pass Go pointers or mutable native objects into JavaScript.

### 4.1 Capability tiers

| Tier | Exposed capability | Initial status |
|---|---|---|
| 0 | Pure JSON transforms and typed value codecs | required for prototype |
| 1 | Progress, trace, metric, and artifact emission | required for prototype |
| 2 | Read-only prepared/corpus/query values | required for useful RAG nodes |
| 3 | Cache via namespaced typed get/put | later |
| 4 | Provider calls through named profile-bound methods | later, explicit approval |
| 5 | Filesystem/network/process access | prohibited |

Provider access must never be a generic HTTP client. Instead expose a typed method such as `ctx.providers.generate({provider: "generator-preparation-flash", ...})`; the Go host resolves provider identity, applies concurrency gates, schemas, usage, redaction, and cancellation.

### 4.2 Host API principles

- JSON-compatible values only at the JS boundary.
- Validate every input/output with declared schema/type codecs.
- The host owns all goroutines, I/O, locks, and provider calls.
- The JavaScript runtime cannot retain callbacks after invocation.
- Every emitted observation is size-limited, redacted, and attributed to operator/module digest.
- A capability not declared in canonical config does not exist in `ctx`.

## 5. Determinism and identity

A JavaScript operator must be reproducible even if its source is moved or the repository changes. Identity should bind:

```text
operator kind/version
+ module artifact digest
+ entrypoint
+ canonical operator config
+ declared capability ABI version
+ input artifact digests
+ output schema digest
+ native host bridge version
+ effective provider settings fingerprints (when provider capability is used)
```

This identity belongs in:

1. pipeline normalization/specification identity;
2. generation/cache identity where applicable;
3. prepared-corpus manifest identity for static nodes;
4. query-checkpoint identity for query-dependent nodes;
5. trace/artifact metadata and laboratory events.

A host bridge ABI version is essential. Changing `ctx.values` semantics or provider codec behavior must invalidate old results even when the module source is unchanged.

## 6. Cancellation, time, and resource controls

Goja does not inherently make arbitrary JavaScript safe to run forever. The Goja expert should evaluate interruption support and implement layered controls:

- derive a per-invocation deadline from the engine context;
- invoke runtime interruption when context is cancelled;
- reject unbounded recursion/large arrays through input and output limits;
- meter instruction/time only if the Goja integration supports it reliably;
- ensure no Go host call blocks without context propagation;
- terminate the realm after each invocation/failure.

A runaway script must become a normal structured operator error, be redacted, cancel siblings consistently, and not leave a half-written cache/checkpoint artifact.

## 7. Typed value and output contract

Do not make raw internal structs public to JavaScript. Define codec names and canonical JSON forms for RAG ports:

- `chunks/v1`
- `representations/v1`
- `embeddings/v1`
- `query/v1`
- `evidence/v1`
- `answer/v1`

The JS host verifies input port types before invocation and output port types after invocation. The operator declaration states exactly which ports it reads/writes. For example, the future Flash combined-preparation operator would declare `chunks -> representations` and emit summaries/questions with stable parent chunk IDs.

## 8. Integrating provider calls later

The Flash experiment is a useful stress case but should not be phase one. Once fixture-only operators are safe, expose a narrow `generateStructured` capability:

```javascript
const result = await ctx.providers.generateStructured({
  provider: "generator-preparation-flash",
  prompt: "ttc-combined-preparation-v1",
  outputSchema: "rag-combined-preparation/v1",
  input: batch
});
```

The host must:

1. resolve profile/model/prompt/schema manifests before invocation;
2. enforce provider-specific maximum in-flight calls;
3. include effective settings in identity;
4. validate structured output in Go;
5. aggregate usage/cost safely;
6. reject missing/unknown capability/provider names;
7. never expose credentials to JavaScript.

The JavaScript module receives decoded response data only.

## 9. Prototype plan

### Phase A — fixture transform

Implement `javascript.operator/v1` with a staged source artifact, one exported deterministic JSON transform, no providers, no cache, and a hard timeout. Prove canonical source identity and replay equivalence.

### Phase B — RAG port codecs and observations

Add chunks/representations codecs and durable progress/trace/metric emission. Reimplement a harmless native transform in JS and compare native/JS outputs byte-for-byte.

### Phase C — static prepared-corpus integration

Allow a JS operator to produce static prepared values. Bind module ABI/source/config to prepared manifests, add corruption/reopen tests, and verify warm reuse.

### Phase D — capability-gated provider generation

Add the named Flash structured-generation bridge. Reimplement the combined preparation experiment as JS only after provider/cancellation/concurrency/security tests pass.

### Phase E — developer UX

Add `rag.javascript.operator({module, entry, capabilities, config})`, TypeScript declarations, compile-time validation, bundle/stage commands, and a `rag-worker --capabilities` descriptor that lists supported JavaScript ABI/capabilities.

## 10. Test matrix

At minimum, require:

- identical source/config produces identical compiled identity;
- whitespace/source change changes module digest;
- undeclared import/capability/provider fails before execution;
- malformed JS output fails strict port codec validation;
- unknown/missing output ports fail;
- cancellation interrupts a busy script and leaves no checkpoint/cache write;
- progress is throttled/redacted and durable through researchctl;
- provider calls never reveal credentials and obey configured maximum in-flight;
- prepared warm reuse and query resume remain identity-safe;
- old native studies execute unchanged;
- native versus fixture-JS operator overhead is measured.

## 11. Alternatives

### Keep native-only operators

Safest and simplest, but every experiment needs Go implementation/release. This remains appropriate for high-risk, provider-heavy primitives.

### Allow arbitrary callback serialization

Rejected. Closures capture noncanonical state, cannot be replayed safely, and create an uncontrolled host boundary.

### Run a separate Node.js worker

Possible, but duplicates provider/profile/checkpoint/lab-frame behavior and loses the existing Goja/xgoja integration. It should not be the first path when an in-house Goja expert is available.

### Use JS only to generate native operator config

This is current behavior. It is useful but does not enable custom execution semantics.

## 12. Recommendation to the Goja expert

Start with a design/prototype review, not a broad runtime feature merge. The key questions are: Goja interruption semantics, safe module loader shape, host-function confinement, and a minimal typed ABI that does not leak internal Go objects. Deliver a fixture-only vertical slice first. If it cannot provide deterministic interruption and capability confinement, retain native operators for provider-backed work and use JS only as the existing compile-time DSL.

## References

- `pkg/gojamodules/rag/module.go`
- `pkg/ragoperators/registry.go`
- `pkg/ragengine/engine.go`
- `cmd/rag-worker/main.go`
- `researchctl/pkg/lab/processrunner/runner.go`
- RESEARCHCTL-020 Flash batching experiment design
