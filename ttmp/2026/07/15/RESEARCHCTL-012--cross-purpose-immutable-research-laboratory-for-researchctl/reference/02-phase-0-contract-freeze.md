---
Title: Phase 0 contract freeze
Ticket: RESEARCHCTL-012
Status: complete
Topics:
    - researchctl
    - experiments
    - architecture
    - javascript-bindings
    - implementation-guide
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/code/wesen/go-go-golems/devctl/pkg/protocol/types.go
      Note: Accepted v2 framing envelope
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/services/experimentrun/service.go
      Note: Prototype immutable specification and append-only run invariants
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/catalog.go
      Note: Prototype artifact lineage validation boundary
    - Path: repo://pkg/codesign/artifacts/testdata/offload_breakeven_manifest.golden.yaml
      Note: Concrete scalar and object metric prototype evidence
    - Path: repo://pkg/codesign/metrics/metrics.go
      Note: Shows structured map-valued metric outputs
    - Path: repo://ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/fixtures/lab-contracts/v1/execution-spec.schema.json
      Note: Frozen execution identity schema
    - Path: repo://ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/fixtures/lab-contracts/v1/run-export.schema.json
      Note: Frozen self-contained run export schema
ExternalSources: []
Summary: Accepted Phase 0 contracts for project identity, canonical execution identity, runs and attempts, structured metrics, verifiable artifacts, project-local SQLite, runner framing and security, plus frozen schemas and prototype characterizations.
LastUpdated: 2026-07-15T19:05:00Z
WhatFor: Provide the normative decisions and executable fixtures required to begin the Phase 1 offline-import walking skeleton without reopening foundational contracts.
WhenToUse: Read before implementing project schema v2, pkg/lab contracts, SQLite migrations, run-export decoding, artifact verification, runner supervision, or domain canonicalizers.
---


# Phase 0 contract freeze

## Goal

This document freezes the v1 decisions needed to implement the researchctl laboratory. It is normative for Phase 1 unless a later decision record explicitly supersedes a section. Codesign and RAG are characterized as prototypes; neither is a compatibility target.

Executable fixtures live in:

```text
ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/
├── fixtures/lab-contracts/v1/
└── scripts/
    ├── 01-jcs.mjs
    ├── 02-validate-phase0-contracts.py
    └── 03-phase0-acceptance.sh
```

## Accepted decisions

All decision records in the primary design are accepted for v1:

1. `researchctl` owns the initial laboratory kernel.
2. Codesign and RAG prototypes inform but do not constrain the target.
3. The research graph remains mutable and the execution ledger is application-enforced append-only.
4. Domains canonicalize their own payloads; the core owns final execution identity.
5. A scientific run and an operational attempt are different records.
6. Execution specifications, completed run exports, and live runner framing are separate contracts.
7. The v1 laboratory is project-local.
8. Canonical JSON is the authoritative metric value representation.
9. Pure and privileged JavaScript modules are separate capabilities.
10. Runner transport uses devctl v2 frame types with laboratory-specific operations and payloads.
11. Migrations are explicit and never run during read-only open.
12. Automated interpretations remain candidates until reviewed; deterministic validations remain measurements.

## 1. Project identity and schema transition

### Decision

`ResearchProjectSpec` gains a required authored `id` in project schema version 2.

The syntax is:

```text
^PRJ-[A-Z0-9][A-Z0-9._-]{2,63}$
```

Examples:

```text
PRJ-RESEARCHCTL-LAB
PRJ-TTC-RAG
PRJ-AGENT-SKILL-EVAL
```

Rules:

- The ID is stable across renames, source-file moves, clones, and generated workspace relocation.
- It is never derived implicitly from project name, path, Git remote, or content hash.
- Project schema v2 requires it in YAML, JSON, and JavaScript builders.
- This is a hard cutover. Existing v1 fixtures are updated in Phase 1; no automatic migration shim is required.
- Laboratory metadata stores the project ID and rejects a graph whose ID differs from the database owner.

## 2. Execution identity

### Identity-bearing envelope

`researchctl-execution-spec/v1` contains exactly these identity-bearing top-level fields:

- `schemaVersion`
- `identityScheme`
- `domain`
- `domainSchemaVersion`
- `inputs`
- `domainConfig`
- `requestedMeasures`
- optional `factors`

The following never affect execution identity:

- display name;
- notes, labels, and presentation provenance;
- run or attempt IDs;
- timestamps;
- output paths;
- actual runner build or host environment;
- observations, failures, summaries, candidates, or reviews.

Requested intervention versions, immutable code/skill revisions, requested model policy, seeds, and controlled factors belong in identity when changing them changes the intended experiment.

### Canonical bytes

The identity scheme is `researchctl-execution-identity/v1`.

Canonical bytes use RFC 8785 JSON Canonicalization Scheme behavior, with additional v1 restrictions:

1. Strings and object keys must already be Unicode NFC.
2. Unpaired UTF-16 surrogates are rejected.
3. Object keys sort by UTF-16 code units, as required by JCS.
4. Arrays preserve order. The core never guesses that an array is a set.
5. A domain canonicalizer sorts and deduplicates only fields its domain schema explicitly defines as sets.
6. Numbers use ECMAScript JSON number serialization.
7. Non-finite numbers are rejected.
8. Integers outside `[-9007199254740991, 9007199254740991]` are rejected and must be encoded as decimal strings.
9. Null, empty arrays, empty objects, and omission are distinct unless the versioned domain canonicalizer normalizes them before core canonicalization.

The final ID is:

```text
sha256("researchctl-execution-identity/v1" || 0x00 || canonical_identity_json)
```

and is rendered as `sha256:<lowercase hex>`.

The codesign fixture identity is frozen as:

```text
sha256:d273fcce1dfa8e4481f83b021b2334b55803f797d57ede8e237c09ed86ccc653
```

### Domain canonicalizer registry

Canonicalizers are registered by the exact pair `(domain, domainSchemaVersion)`.

A canonicalizer:

- accepts and returns JSON bytes;
- is pure and deterministic;
- receives no context, clock, catalog, filesystem, network, or environment;
- rejects unknown fields for its version;
- returns NFC-normalized, domain-normalized JSON;
- is retained as long as persisted specifications of that version remain readable.

There is no “latest” fallback when reading or hashing persisted specifications. Unknown versions fail with an actionable unsupported-version error.

Catalog and lineage validation is a separate, context-aware operation and cannot alter canonical bytes.

## 3. Run and attempt lifecycle

### Scientific run

A run is one scientific replicate of one execution specification. Starting the same specification twice creates different run IDs and incremented or explicitly selected replicate indexes.

### Operational attempt

An attempt is one controller-owned effort to execute a run. Attempts have monotonically increasing indexes within the run. A retry creates a new attempt and never appends to or mutates a terminal attempt.

Terminal attempt statuses are:

- `succeeded`
- `failed`
- `cancelled`
- `abandoned`

Rules:

- Failure before process start is a failed attempt.
- Runner non-zero exit, malformed frames, missing terminal summary, invalid observation, or artifact-verification failure is a failed attempt.
- Cancellation requested and acknowledged or enforced by the controller is cancelled.
- Lost controller ownership or an expired lease is abandoned.
- Local/external controllers emit a heartbeat at most every 15 seconds while work is active.
- A non-terminal attempt with no renewed lease for 60 seconds is eligible for abandonment by recovery tooling.
- A run succeeds only by selecting one succeeded attempt.
- A run may close failed, cancelled, or abandoned when no retry will occur.
- Producer sequences and timestamps are retained as source metadata; ledger sequence and `recordedAt` are authoritative.
- Attempt and run summaries are write-once.

IDs use ULID payloads:

```text
run_<26-character uppercase Crockford ULID>
attempt_<26-character uppercase Crockford ULID>
```

## 4. Metrics

Metric values are canonical JSON. Supported v1 value kinds are:

- `null`
- `boolean`
- `number`
- `string`
- `object`
- `array`

Rules:

- `valueKind` must match the JSON value.
- `value_json` is authoritative in storage.
- Numeric and text projections are optional indexes, never alternative truth.
- A unit is an opaque case-sensitive token in v1. Comparisons require exact unit equality; no automatic unit conversion occurs.
- Comparisons also require compatible value kinds and domain comparison semantics.
- Objects and arrays are rendered generically and interpreted only by domain-aware comparison code.
- Corrections append a new metric with a new ordinal and `supersedesOrdinal`; old values remain readable.
- Interpretive disagreement belongs in review records, not metric mutation.

The codesign characterization proves why object metrics are required: `tasks_by_device` is `{ "accel0": 87, "cpu0": 13 }`.

## 5. Artifacts

### File artifacts

A verified file artifact records:

- project-artifact-root-relative POSIX URI;
- `sha256:<lowercase hex>` digest over exact file bytes;
- byte size;
- role and kind;
- optional schema version and media type;
- verification status and ledger verification timestamp.

Absolute paths, `..` segments, NUL bytes, and path components resolving through symlinks outside the artifact root are rejected.

### Directory artifacts

Directory artifacts use `researchctl-artifact-tree/v1`:

- entries are sorted by normalized POSIX relative path;
- v1 entries are regular files only;
- symlinks, devices, sockets, and hard-link ambiguity are rejected;
- each entry records path, SHA-256 digest, byte size, and optional media type;
- the directory digest is SHA-256 over the JCS-canonical tree manifest.

The example tree digest is frozen as:

```text
sha256:5a03bcfbd8f39987aefc5e9c64bb6e5f0e8fc9ab5752d71530dd34654d8567c0
```

### External catalogs

An execution input may use a catalog namespace and immutable ID instead of a local digest only when the domain contract documents that the ID is immutable and versioned. Mutable catalog IDs require a manifest digest. Catalog resolution is validation, not canonicalization.

A successful attempt cannot close until every required output artifact is verified. Missing optional artifacts remain explicit observations or summary warnings.

Retention later changes availability state to `archived` or `missing`; it never removes identity, digest, or historical verification records silently.

## 6. Project-local SQLite policy

Defaults:

```text
Database:      <project>/.researchctl/lab.sqlite
Artifact root: <project>/.researchctl/artifacts
```

Required metadata keys:

- `schema_version`
- `project_id`
- `created_at`
- `identity_scheme`

Read-write policy:

```text
PRAGMA foreign_keys = ON
PRAGMA journal_mode = WAL
PRAGMA synchronous = NORMAL
PRAGMA busy_timeout = 5000
```

Sequence allocation, terminal completion, and import use explicit transactions. Sequence allocation uses `BEGIN IMMEDIATE` in v1 to serialize competing appenders.

Read-only policy:

- open SQLite with `mode=ro`;
- set `PRAGMA query_only = ON`;
- never create the database or parent directory;
- never run migration code;
- never create WAL or journal files;
- report unsupported schema with the exact migration command required.

Backup captures a transactionally consistent database image plus artifact manifests. Ordinary SQLite ownership is application-enforced append-only, not tamper-proof. Hash chaining and signatures are out of scope for v1.

## 7. Runner framing and security

### Framing decision

Researchctl will directly reuse the public frame types and validation conventions from `github.com/go-go-golems/devctl/pkg/protocol` v2:

- handshake first;
- request/response correlation by `request_id`;
- declared operations and streams;
- request context with repo root, cwd, deadline, and dry-run;
- streamed `event` frames by `stream_id`;
- stderr for human logs;
- NDJSON-only stdout.

Laboratory payloads are researchctl-owned:

```text
operation: lab.run.v1
stream:    lab.observations.v1
events:    lab.lifecycle, lab.artifact, lab.metric, lab.trace, lab.summary, end
```

Researchctl will not directly reuse `devctl/pkg/runtime` for v1 supervision. The current runtime is valuable evidence for handshake routing and process groups, but it does not enforce the laboratory's frame-size, environment, artifact, terminal-summary, and attempt-recovery rules. A later shared supervisor extraction is allowed after both tools' requirements align.

### Runner policy

- Executable path and fixed arguments come from explicit project configuration.
- No shell interpolation is used.
- Working directory must resolve beneath an approved project root.
- Only allowlisted environment keys are forwarded.
- Secret values are never persisted or hashed. Reproducibility metadata records only secret key name and presence.
- Maximum frame size is 8 MiB.
- Captured stderr is capped at 10 MiB and stored as a verified artifact.
- Handshake timeout defaults to 2 seconds.
- Attempt deadline is explicit; the example default is 1 hour.
- Cancellation sends SIGTERM to the process group, waits 5 seconds, then sends SIGKILL.
- Runner-provided run/attempt IDs must exactly match controller-assigned IDs.
- One attempt summary is accepted. Any later producer frame is a protocol failure.

## 8. Prototype characterizations

### Codesign

Retained requirements:

- scalar and object metric support;
- generic event ingestion;
- immutable run-spec/output artifacts;
- producer identity retained as metadata.

Discarded details:

- legacy run-manifest schema;
- `ConfigHash` as cross-domain identity;
- producer-authoritative run IDs;
- direct JavaScript lifecycle ownership;
- mutable unverified paths;
- codesign-specific graph evidence metadata.

### RAG

Retained requirements:

- pure typed domain authoring;
- artifact lineage validation;
- immutable artifact manifests;
- reusable specification identity;
- distinct runs;
- append-only events/traces;
- write-once summaries;
- candidate versus reviewed interpretation.

Discarded details:

- RAG columns in the generic specification table;
- `rag-eval-experiment-spec/v1` identity;
- prototype row IDs;
- query-card-specific generic trace assumptions;
- the untracked laboratory façade;
- candidate relevance data treated as accepted truth.

Candidate evaluation datasets may be used only by an explicitly exploratory arm. Accepted benchmark runs require a frozen dataset manifest.

## 9. Frozen fixture inventory

| File | Purpose |
| --- | --- |
| `execution-spec.schema.json` | Normative execution identity envelope schema |
| `run-export.schema.json` | Normative self-contained completed-run export schema |
| `execution-spec.codesign.json` | Valid identity fixture with structured measures |
| `run-export.codesign.json` | Two-attempt run export with launch failure, retry, scalar/object metrics, and verified artifact |
| `canonicalization-vectors.json` | Positive and rejection vectors for JCS/NFC/safe-number rules |
| `tree-manifest.example.json` | Directory artifact contract |
| `codesign-characterization.json` | Retained/discarded codesign observations |
| `rag-characterization.json` | Retained/discarded RAG invariants and lineage example |
| `runner-policy.example.json` | Executable/environment/frame/cancellation policy |
| `sqlite-policy.json` | Database ownership and pragma policy |
| `protocol-frames.ndjson` | devctl v2 envelope with lab-specific operation/event payloads |
| `expected-identities.json` | Frozen execution, export, and tree digests |
| `checksums.sha256` | Integrity list for the fixture package |

The codesign run export digest is frozen as:

```text
sha256:ecfb46ed3fecbd0259d47b57a9959fbbcb6cc56d787aea933717ea63f816699b
```

## Validation

Run from the researchctl repository root:

```bash
ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/scripts/03-phase0-acceptance.sh
```

The acceptance script verifies fixture checksums, both JSON schemas, canonicalization and rejection vectors, frozen identities, artifact bytes, tree entries, attempt/event ordering, structured metric kinds, selected attempt consistency, runner policy, SQLite policy, protocol frames, prototype disposition, and Phase 0 task completion.

## Phase 1 handoff

Phase 1 begins with project schema v2 and the offline-import walking skeleton. It must consume these fixtures directly rather than redefine the contracts in code. Any implementation discovery that requires changing a frozen field or digest must first update this reference, the schemas, vectors, expected identities, and changelog as one reviewed contract change.
