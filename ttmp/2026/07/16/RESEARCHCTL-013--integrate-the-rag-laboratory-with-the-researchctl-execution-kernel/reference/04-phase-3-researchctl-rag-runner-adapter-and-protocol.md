---
Title: Phase 3 researchctl RAG runner adapter and protocol
Ticket: RESEARCHCTL-013
Status: active
Topics:
    - architecture
    - experiments
    - implementation-guide
    - researchctl
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://cmd/researchctl/cmds/rag_experiment.go
      Note: Operator run-rag command (commit 55b8302)
    - Path: repo://pkg/rag/experimentjs/spec_loader.go
      Note: Pure exported JavaScript specification loader (commit 4478ce4)
    - Path: repo://pkg/rag/labrunner/process.go
      Note: Strict external NDJSON worker protocol (commit 4478ce4)
    - Path: repo://pkg/rag/labrunner/resolver.go
      Note: Verified project-local and catalog input resolution (commit 4478ce4)
    - Path: repo://pkg/rag/labrunner/runner.go
      Note: Shared-kernel RAG runner and sink translation (commit 4478ce4)
    - Path: repo://pkg/rag/labrunner/runner_test.go
      Note: Deterministic lifecycle retry partial evidence metric and artifact acceptance
    - Path: repo://pkg/rag/labrunner/ttc_catalog.go
      Note: Immutable read-only TTC catalog and lineage adapter (commit 4478ce4)
ExternalSources: []
Summary: Implemented researchctl RAG runner, verified input/TTC resolvers, sink translation, process protocol, JavaScript loader, CLI registration, and deterministic lifecycle acceptance.
LastUpdated: 2026-07-17T00:55:00-04:00
WhatFor: Use to implement or operate a RAG execution worker against researchctl-owned lifecycle and storage.
WhenToUse: Read before changing the RAG runner adapter, stdio worker, TTC resolver, artifact staging, run-rag CLI, or Phase 4 native TTC bridge.
---


# Phase 3 researchctl RAG runner adapter and protocol

## Result

Phase 3 adds a complete domain adapter without adding RAG vocabulary to `pkg/lab` or SQLite. `pkg/rag/labrunner.Runner` implements `lab.Runner`, decodes the frozen domain payload, checks executable capabilities, resolves and verifies immutable inputs, invokes a domain executor, translates domain observations into `ObservationSink`, and completes the attempt only after the executor returns successfully.

The adapter supports in-process executors for tests and a strict external NDJSON process boundary for the real cross-repository worker. The process boundary avoids local Go module replacements and keeps rag-evaluation-system free to own retrieval dependencies. Phase 4 will provide/use the real TTC worker; Phase 3 freezes and tests the researchctl side.

## Package map

| File | Responsibility |
|---|---|
| `pkg/rag/labrunner/types.go` | Public executor, resolver, observer, event, metric, trace, artifact DTOs |
| `pkg/rag/labrunner/runner.go` | `lab.Runner` implementation and sink observer |
| `pkg/rag/labrunner/resolver.go` | Project-local digest/size/path verification and catalog delegation |
| `pkg/rag/labrunner/ttc_catalog.go` | Immutable read-only prototype TTC catalog resolution and lineage metadata |
| `pkg/rag/labrunner/input.go` | Content-addressed project-local input staging |
| `pkg/rag/labrunner/process.go` | Strict `researchctl-rag-runner-stdio/v1` process executor |
| `pkg/rag/experimentjs/spec_loader.go` | Pure exported JavaScript specification loader |
| `cmd/researchctl/cmds/rag_experiment.go` | `researchctl experiment run-rag` operator command |

## Runner flow

```text
lab.AttemptRequest
    │
    ├── verify domain + schema
    ├── decode rag-retrieval-spec/v1
    ├── structural/capability validation
    ├── convert ArtifactRef → InputReference
    ├── resolver.Resolve
    │     ├── project-local file: path + size + SHA-256
    │     └── TTC catalog: immutable SQLite read-only query
    ├── ValidateResolvedLineage
    ├── executor.Execute
    │     └── Observer
    │           ├── Event      → sink.AppendEvent
    │           ├── QueryTrace → sink.RecordTrace
    │           ├── Metric     → sink.RecordMetric
    │           └── Artifact   → safe write + sink.RecordArtifact
    └── sink.CompleteAttempt(succeeded)
```

Any executor error is returned to `internal/labsqlite.Execute`. The adapter does not close the attempt or run on error. Core orchestration records a detached terminal failure, handles retry/timeout/cancellation/panic, and selects a successful attempt.

## Trace kind versus trace schema

The JSON object uses schema version:

`rag-query-trace/v1`

The generic core trace-kind field uses:

`rag-query-trace.v1`

This distinction is required because generic observation names allow letters, digits, dots, underscores, and hyphens but not `/`. An initial test used the schema version as the kind and failed with `invalid trace kind "rag-query-trace/v1"`; the separate constant now prevents that mismatch.

## Input resolution

### Project-local files

`VerifiedInputResolver` resolves URIs through `lab.ResolveArtifactPath`, rejects path traversal and symlinks, requires a regular file, verifies optional size, computes SHA-256, compares the expected digest, and only then returns bytes/path to the executor.

`StageInput` copies an external source into:

```text
<artifact-root>/inputs/<role>/<sha256>[.<extension>]
```

The operation is idempotent and rejects a content-addressed conflict.

### TTC SQLite catalog

`OpenTTCSQLiteCatalog` uses WAL-aware SQLite read-only options:

```text
mode=ro&_query_only=1
```

It does not migrate or write catalog rows. `immutable=1` is deliberately forbidden because SQLite then ignores committed records still present in an existing WAL; Phase 5 exposed this with the expansion dataset. The resolver observes existing WAL/SHM state without creating a new database. It resolves only known role/table mappings and records parent IDs/status as metadata. `ValidateResolvedLineage` checks:

- Chunk set → corpus snapshot.
- BM25/embedding/representation → chunk set.
- Evaluation dataset → corpus snapshot.

Tests compare database size/modification time and assert no sidecar creation.

## Observation translation

The sink observer never writes SQLite directly. It delegates to core methods, so core allocates authoritative sequences, timestamps, ordinals, digests, and verification records.

Artifacts have a strict leaf name and are written under:

```text
runs/<run-id>/<attempt-id>/rag/<name>
```

The sink then verifies actual bytes before recording them. Domain-provided digests are not trusted.

A successful adapter invocation records a terminal payload containing query trace, metric, artifact, and resolved-input counts. Required-measure validation occurs inside core attempt completion. Missing required metrics therefore turn an apparent executor success into a failed attempt.

## Process protocol

Protocol version:

`researchctl-rag-runner-stdio/v1`

Researchctl writes exactly one request JSON object followed by newline to stdin:

```json
{
  "protocolVersion": "researchctl-rag-runner-stdio/v1",
  "request": {
    "specification": {},
    "inputs": {"byRole": {}},
    "datasetSplit": "development"
  }
}
```

The worker writes one NDJSON frame per observation to stdout:

```json
{"type":"event","event":{"type":"rag.execution.started","payload":{}}}
{"type":"trace","trace":{"schemaVersion":"rag-query-trace/v1"}}
{"type":"metric","metric":{"name":"rag.query_count","value":20,"numericProjection":20,"unit":"queries"}}
{"type":"artifact","artifact":{"role":"rag-metrics","kind":"rag-metrics","name":"metrics.json","data":"BASE64"}}
{"type":"error","error":"domain failure"}
```

Rules:

- Stdout is protocol-only. Non-JSON contamination fails the attempt.
- Stderr is diagnostic-only and included when the process exits unsuccessfully.
- The executable and each argument are passed directly to `exec.CommandContext`; no shell interpolation occurs.
- A start failure wraps `lab.ErrLaunchFailure`.
- Context timeout/cancellation is returned as the original context error.
- Scanner frames are bounded to 32 MiB.
- Artifact bytes use normal Go JSON base64 encoding for `[]byte`.

## JavaScript loader

`pkg/rag/experimentjs.LoadSpec` loads `.js` files that export a plain already-authored value:

```javascript
module.exports = {
  schemaVersion: "rag-retrieval-spec/v1",
  // ...
};
```

It does not provide `require("rag")`. Authoring remains in rag-evaluation-system; its `exportSpecification()` output becomes this plain value. The loader JSON-stringifies the value, applies strict canonical decoding, and runs structural validation.

## CLI

The command is:

```text
researchctl experiment run-rag <exported-specification.js>
```

Required flags:

- `--project`
- `--inputs <artifact-refs.json>`
- `--experiment-id <id>`
- `--runner <executable>`

Optional flags:

- `--database`
- `--ttc-database`
- repeated `--runner-arg`
- `--runner-has-embedder`
- `--runner-has-reranker`
- `--max-attempts`
- `--timeout`
- `--output`

The input file is a strict JSON array of `lab.ArtifactRef`. Catalog-backed references use namespace `rag-eval-ttc`; project-local references use URI, digest, and size.

## Tested failure semantics

Tests cover:

- Successful run with events, one query trace, all required metrics, verified artifact, and valid run export.
- Runner error after a partial trace.
- Panic classification by core.
- Missing required metric.
- First attempt failure followed by second attempt success under one run.
- Process launch failure.
- Process cancellation/deadline.
- Protocol stdout contamination.
- Digest corruption.
- Traversal and symlink input rejection.
- TTC lineage mismatch.
- Read-only TTC catalog no-mutation behavior.
- Strict JavaScript extension/unknown-field rejection.
- CLI command/flag registration.

## Validation

Passed:

```bash
GOWORK=off go test ./... -count=1
GOWORK=off go test -race ./pkg/rag/labrunner ./pkg/rag/spec ./internal/labsqlite -count=1
GOWORK=off go vet ./...
GOWORK=off golangci-lint run
pnpm --dir web/workbench typecheck
pnpm --dir web/workbench test
```

## Phase 4 boundary

Phase 3 proves the adapter and process contract using deterministic executors. It deliberately does not claim native TTC retrieval parity. Phase 4 must add or invoke the real rag-evaluation-system process worker, pass the frozen TTC catalog/artifacts, execute the 20-card BM25/vector/RRF plans, and compare every query trace and metric with prototype evidence.
