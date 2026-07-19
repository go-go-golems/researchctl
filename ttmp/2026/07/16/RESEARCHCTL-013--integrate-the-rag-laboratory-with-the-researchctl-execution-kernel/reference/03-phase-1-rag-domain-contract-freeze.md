---
Title: Phase 1 RAG domain contract freeze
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
    - Path: repo://pkg/rag/spec/lab.go
      Note: Core specification construction input envelope and requested measures
    - Path: repo://pkg/rag/spec/manifests.go
      Note: Catalog manifest identity and lineage contracts
    - Path: repo://pkg/rag/spec/schema/rag-retrieval-v1.schema.json
      Note: Strict JSON authoring schema
    - Path: repo://pkg/rag/spec/spec_test.go
      Note: Contract normalization validation capability and identity tests
    - Path: repo://pkg/rag/spec/trace.go
      Note: Frozen per-query evidence shape
    - Path: repo://pkg/rag/spec/types.go
      Note: Frozen pure RAG payload and input vocabulary
    - Path: repo://pkg/rag/spec/validation.go
      Note: Pure structural normalization and executable capability contract
ExternalSources: []
Summary: Frozen v1 RAG payload, input manifests, lineage, measures, traces, events, artifacts, validation codes, canonical fixtures, and execution identity.
LastUpdated: 2026-07-16T22:00:00-04:00
WhatFor: Authoritative contract reference for implementing the RAG DSL exporter, observation-only executor, researchctl adapter, fixtures, and parity tests.
WhenToUse: Use whenever encoding, validating, executing, importing, or reviewing rag-retrieval/v1 evidence.
---


# Phase 1 RAG domain contract freeze

## Status and authority

This document freezes the initial `rag-retrieval/v1` contract. The executable Go authority is `pkg/rag/spec`; the JSON authorities are embedded schemas and golden fixtures under `fixtures/rag-contract-v1/`. Prototype DTOs, database rows, fingerprints, and report prose are characterization sources, not compatibility contracts.

The v1 scope is deliberately narrow: raw chunks, BM25, vector retrieval, reciprocal-rank fusion, document collapse, optional explicitly configured reranking, and declared retrieval metrics. Filters, generated representations, and parent-chunk collapse remain representable for authoring/migration but fail v1 capability validation.

## Package boundary decision

The wire contract initially lives in:

`researchctl/pkg/rag/spec`

This is a domain package, not part of `pkg/lab`. It may import the generic laboratory package to construct the envelope, while `pkg/lab` must never import it. The rag-evaluation-system DSL will export JSON matching this contract and maintain cross-repository golden fixtures rather than making either repository depend on an unpushed local module revision.

This location follows the existing `pkg/codesign/spec` pattern and avoids introducing absolute `replace` directives or coupling the core to the prototype’s large dependency graph. A future standalone small RAG contract module remains possible without changing the JSON contract.

## Version constants

```go
Domain              = "rag-retrieval"
DomainSchemaVersion = "rag-retrieval/v1"
SchemaVersion       = "rag-retrieval-spec/v1"
TraceSchemaVersion  = "rag-query-trace/v1"
RunnerVersion       = "rag-retrieval-runner/v1"
```

A change to field meaning, normalization, executable semantics, required inputs, metric formula, or trace interpretation requires a new schema/runner version or an explicitly compatible additive change reviewed against the frozen vectors.

## Payload contract

The top-level payload contains:

- `schemaVersion`
- `name`
- `dataset.split`
- ordered `representations`
- `retrieval`
- `metrics`
- optional string `tags`

Representation and channel arrays preserve authored order because order appears in traces and operator output. Set-like fields are normalized:

- Filter source/document/content-type IDs sort and deduplicate.
- Metric cutoffs sort and deduplicate.
- Empty maps/slices normalize to omission where allowed.
- Core input references sort by role before execution identity hashing.

The strict JSON decoder:

- Rejects unknown fields.
- Rejects duplicate object keys.
- Rejects trailing JSON values.
- Rejects non-NFC strings.
- Rejects unpaired Unicode surrogates.
- Rejects integers outside interoperable IEEE-754 safe range.
- Applies researchctl canonical JSON before Go decoding.

## Input roles and kinds

| Role | Kind | v1 requirement |
|---|---|---|
| `corpus-snapshot` | `rag-corpus-snapshot` | always required |
| `chunk-set` | `rag-chunk-set` | always required |
| `evaluation-dataset` | `rag-evaluation-dataset` | always required |
| `bm25-index` | `rag-bm25-index` | required by any BM25 channel |
| `embedding-set` | `rag-embedding-set` | required by any vector channel |
| `representation-set` | `rag-representation-set` | reserved for future materialized representations |
| `reranker-model` | `model` | optional when model bytes can be held in project custody |

Unknown or duplicate roles fail envelope validation. Every input must satisfy the generic core digest-or-catalog requirement. Input array order is not identity-bearing; role-sorted order is canonical.

## Manifest contracts

The following domain manifests are frozen as Go DTOs:

- `rag-corpus-snapshot-manifest/v1`
- `rag-chunk-set-manifest/v1`
- `rag-bm25-index-manifest/v1`
- `rag-embedding-set-manifest/v1`
- `rag-evaluation-dataset-manifest/v1`
- `rag-representation-set-manifest/v1`

Identity is `sha256` over strict canonical JSON via `lab.ContentDigestJSON`. The manifest must identify actual scientific content. In particular, the BM25 manifest includes a verified tree digest, and the embedding manifest includes vector bytes digest, dimensions, provider, model, and model revision where available.

Required parent links are:

```text
chunk-set.corpusSnapshotDigest == selected corpus digest
bm25.chunkSetDigest            == selected chunk-set digest
embedding.chunkSetDigest       == selected chunk-set digest
evaluation.corpusSnapshotDigest == selected corpus digest
representation.chunkSetDigest  == selected chunk-set digest
```

`ValidateManifestLineage` checks these relationships after independent file/digest verification. A prototype database foreign key or local path is not proof of lineage.

## Structural validation codes

| Code | Meaning |
|---|---|
| `RAG_SPEC_NIL` | No payload was supplied |
| `RAG_SCHEMA_UNSUPPORTED` | Payload schema version is not supported |
| `RAG_REQUIRED` | Required value or collection is absent |
| `RAG_NAME_INVALID` | Name violates bounded contract syntax |
| `RAG_NAME_DUPLICATE` | Representation/channel name is duplicated |
| `RAG_VALUE_INVALID` | Enum, number, cutoff, filter, or relation value is invalid |
| `RAG_REFERENCE_UNKNOWN` | Channel/fusion reference cannot be resolved |
| `RAG_EXECUTION_UNSUPPORTED` | Structurally valid feature is not executable by v1 |
| `RAG_EMBEDDER_REQUIRED` | Vector channel lacks explicit compatible embedder |
| `RAG_RERANKER_REQUIRED` | Reranking lacks explicit compatible reranker |

Input/lineage errors use stable prefixes such as `RAG_INPUT_REQUIRED`, `RAG_INPUT_KIND`, `RAG_INPUT_ROLE`, `RAG_LINEAGE_CHUNK_SET`, and `RAG_LINEAGE_EVALUATION`.

## Capability matrix

| Capability | v1 |
|---|---|
| Raw chunks | supported |
| BM25 | supported |
| Vector retrieval | supported with explicit embedder |
| Multiple channels | supported with RRF |
| Weighted RRF | supported |
| No collapse | supported |
| Document collapse | supported |
| Reranking | supported with explicit compatible reranker |
| Global/channel filters | rejected until applied and traced in every channel |
| Summary representation | rejected |
| Question representation | rejected |
| Parent-chunk collapse | rejected |
| Unknown metrics/backend/fusion | rejected |

Capability validation runs before native retrieval. It never silently removes an unsupported field.

## Requested measures

Every native v1 run requires:

- `rag.query_count` (`number`, `queries`)
- `rag.answerable_query_count` (`number`, `queries`)
- `rag.wall_clock_duration_ms` (`number`, `ms`)

Plan-dependent required measures include:

- `rag.mean_reciprocal_rank`
- `rag.mean_relevant_document_recall_at_<k>`
- `rag.mean_precision_at_<k>`
- `rag.mean_ndcg_at_<k>`

Ratio metrics use unit `ratio`; cutoff metrics carry canonical `{"cutoff": k}` config. All are required because a run that claims to execute the selected metric plan must emit its declared measurements before successful completion.

## Trace contract

One `rag-query-trace/v1` record is emitted per selected evaluation card. It preserves:

- Card ID, query, and dataset split.
- Channel name/backend and ranked hits.
- Chunk and document-revision identity.
- Fusion inputs/results.
- Optional reranker candidate and result ranks.
- Exact final result list used by metrics.
- Expected relevance identities, first relevant rank, and recall.
- Embedding, retrieval, fusion, reranking, and total durations.

The trace intentionally omits full chunk text from the frozen hit DTO. Text can be hydrated from the verified chunk set or stored in a bounded verified artifact. This prevents routine trace records from repeating large corpus content.

Embedded trace schema:

`pkg/rag/spec/schema/rag-query-trace-v1.schema.json`

Golden example:

`fixtures/rag-contract-v1/rag-query-trace.json`

## Event and artifact vocabulary

Event names:

- `rag.execution.started`
- `rag.query.started`
- `rag.query.completed`
- `rag.reranker.started`
- `rag.reranker.completed`
- `rag.execution.completed`

Artifact roles/kinds:

- `rag-specification` / `rag-retrieval-specification`
- `rag-query-traces` / `rag-query-trace-bundle`
- `rag-metrics` / `rag-metrics`

The core allocates recorded sequences, timestamps, ordinals, digests, and sizes. Domain events may carry producer ordering/time only as non-authoritative evidence.

## Frozen identity fixture

The real-TTC fixture uses the frozen corpus, chunk, BM25, embedding, and baseline evaluation references. Its authoritative researchctl specification ID is:

`sha256:83d973f9b3268d110e9f23f29b62c1b0ae2dc173aff35279e546619b49a1de34`

The prototype weighted-RRF specification ID appears only in provenance:

`sha256:145943f4cd1c66df2d8f96f8b5c3dd2e2b07b6d8f005d31925c3a588d6625f51`

Fixture files:

- `rag-domain-specification.json`
- `researchctl-execution-specification.json`
- `expected-identity.json`
- `rag-query-trace.json`
- `rag-retrieval-v1.schema.json`
- `rag-query-trace-v1.schema.json`

Regeneration command:

```bash
GOWORK=off go run \
  ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/scripts/01-generate-rag-contract-fixtures.go
```

A fixture diff requires explicit contract review. Do not automatically update expected identity after an unexplained change.

## Prototype-to-target mapping

| Prototype | Target |
|---|---|
| `raglab.ExperimentSpecification` | pure `rag-retrieval-spec/v1` domain config |
| Prototype fingerprint | `SpecificationRecord.Provenance.prototypeSpecificationId` |
| Prototype corpus/chunk/index IDs | verified `ArtifactRef` inputs and domain manifests |
| `evaluation_dataset_id` | `evaluation-dataset` input plus `dataset.split` |
| Prototype random run ID | external provenance for import; new core run ID for native execution |
| Prototype run events | imported events or native sink events |
| `experiment_query_traces` row | generic trace kind `rag-query-trace/v1` |
| Prototype summary JSON | explicit generic metrics plus terminal payload |
| Prototype artifact path | project-local verified artifact URI/digest/size |
| Prototype laboratory façade | pure authoring exporter plus researchctl runner adapter |

## API references

```go
func DecodeJSON(io.Reader) (*Specification, error)
func Normalize(Specification) Specification
func ValidateStructural(*Specification) ValidationResult
func ValidateCapabilities(*Specification, Capabilities) ValidationResult
func ValidateInputEnvelope(Specification, []lab.ArtifactRef) error
func BuildSpecification(Specification, []lab.ArtifactRef, json.RawMessage) (lab.SpecificationRecord, error)
func RequestedMeasures(MetricPlan) []lab.MeasureDefinition
func ManifestIdentity(any) (string, []byte, error)
func ValidateManifestLineage(...) error
```

## Validation performed

The contract implementation passed:

```bash
GOWORK=off go test ./pkg/rag/spec ./pkg/lab -count=1
GOWORK=off go test -race ./pkg/rag/spec -count=1
GOWORK=off go vet ./pkg/rag/spec
GOWORK=off golangci-lint run ./pkg/rag/spec/...
```

The first frozen-ID test intentionally failed with:

```text
identity changed: got sha256:bc0e151dc6ce28c4eada3feefd950b0893264a5201587724ed4e808c0d3cf6f3, want REPLACE_ME
```

The observed synthetic-fixture identity was then frozen in the unit test. The separate real-TTC fixture identity is `sha256:83d973...` as stated above.

## Review checklist

- Confirm no RAG type was added to `pkg/lab`.
- Confirm domain config contains no run/attempt/timestamp/path authority.
- Confirm input role sorting makes input order non-identity-bearing.
- Confirm representation/channel order remains intentionally identity-bearing.
- Confirm all unsupported executable features fail capability validation.
- Confirm metric names/formulas match the future executor before Phase 2 exits.
- Confirm schema and Go validation do not disagree on accepted values.
- Confirm manifest digests describe actual bytes rather than only logical database rows.
