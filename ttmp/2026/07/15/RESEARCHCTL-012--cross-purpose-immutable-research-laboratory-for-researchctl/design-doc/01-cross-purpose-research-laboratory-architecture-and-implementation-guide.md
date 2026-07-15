---
Title: Cross-purpose research laboratory architecture and implementation guide
Ticket: RESEARCHCTL-012
Status: active
Topics:
    - researchctl
    - experiments
    - architecture
    - javascript-bindings
    - implementation-guide
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/services/experimentrun/service.go
      Note: Source for immutable specification reuse, append-only runs, traces, events, and terminal summaries
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/catalog.go
      Note: Source for generic catalog separation and domain-specific compatibility validation
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/laboratory.go
      Note: Uncommitted proposed façade for explicit read-only, persist, and start operations
    - Path: repo://cmd/researchctl/cmds/experiment.go
      Note: Shows the current codesign-specific runner and dry-run-only manifest import
    - Path: repo://pkg/research/experimentrun/bridge.go
      Note: Prototype codesign manifest-to-evidence patch planner that may be deleted after the walking-skeleton cutover
    - Path: repo://pkg/research/plugin/registry.go
      Note: Defines existing extension points and demonstrates the missing runner/domain boundary
    - Path: repo://pkg/research/spec/types.go
      Note: Defines the mutable research graph and current experiment-plan contract
    - Path: repo://ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/fixtures/agent-eval/rag-session-attribution-v1/fixture-manifest.yaml
      Note: Concrete Phase 0 agent-evaluation fixture for the proposed generic laboratory
ExternalSources: []
Summary: Revised architecture and walking-skeleton implementation guide for a domain-neutral research laboratory with core-owned execution identity, project-local append-only storage, run attempts, verifiable artifacts, portable run exports, privilege-separated JavaScript APIs, and remodelled domain adapters.
LastUpdated: 2026-07-15T19:05:00Z
WhatFor: Use this document to implement a coherent shared laboratory kernel in researchctl, using the codesign and RAG prototypes as evidence and disposable reference workloads rather than compatibility contracts.
WhenToUse: Read before changing project identity, experiment execution, laboratory persistence, run-export schemas, runner framing, JavaScript capabilities, domain adapters, or the phased implementation plan.
---



# Cross-purpose research laboratory architecture and implementation guide

## Executive summary

`researchctl` already models the intellectual structure of an investigation: goals, questions, hypotheses, work packages, experiments, sources, evidence, decisions, reports, review rules, and views. It also validates that graph, materializes deterministic project files, renders reports, exposes a JavaScript authoring API, and serves a browser workbench. Its experiment execution path, however, is specialized for CPU/GPU codesign. The `experiment run` command invokes the codesign JavaScript runner directly, and `experiment import-manifest` understands only a codesign run manifest and can only produce a dry-run patch plan.

`rag-evaluation-system` has independently developed the missing execution semantics: canonical immutable experiment specifications, content-derived identities, compatibility validation against immutable artifacts, distinct append-only runs, ordered events, immutable traces, and terminal summaries that cannot be replaced. Its typed RAG builder and laboratory façade make authoring pure and side effects explicit. These semantics are broadly useful, but their current implementation is coupled to RAG artifact types such as corpus snapshots, chunk sets, embedding sets, BM25 indexes, and evaluation datasets.

The proposed architecture moves the **generic execution kernel** into `researchctl` while leaving domain vocabulary and execution in adapters. `researchctl` becomes the cross-purpose control plane and run ledger. Domain plans compile into one core-owned, versioned execution identity; executions produce append-only runs and attempts; completed executions can be exported as portable, idempotently importable run bundles. The mutable research graph remains distinct from the append-only ledger. The graph records evolving questions, confidence, decisions, and reports; the ledger records what was requested, attempted, produced, and reviewed.

The current codesign and RAG implementations are prototypes and evidence sources, not contracts that constrain the target. Their fixtures are retained to expose real structured metrics, artifact lineage, lifecycle failures, and identity hazards, but the implementation may change their schemas, APIs, output layouts, fingerprints, and commands to produce a more coherent ecosystem. No compatibility shim or identity-preserving migration is required unless a later deployment requirement establishes one.

The revised design has eight principal components:

1. A core-owned execution identity envelope whose identity-bearing bytes are distinct from display metadata and whose domain payload is normalized by a pure, versioned domain canonicalizer.
2. Verifiable artifact references with digests, sizes, bounded locations, and domain catalog validation.
3. A project-local SQLite ledger with explicit migrations, application-enforced append-only records, runs, attempts, events, artifacts, structured metrics, traces, summaries, and reviews.
4. Separate contracts for execution specifications, completed run exports, and live runner framing.
5. Core-assigned run, attempt, and event identities, with producer identities and timestamps retained only as source metadata.
6. A shared NDJSON request/response/stream framing model, preferably reusing devctl v2 transport conventions while defining laboratory-specific operations and events.
7. Pure JavaScript authoring through `require("researchctl")` and a separately enabled privileged `require("researchctl/lab")` capability for persistence or execution.
8. Remodelled codesign, RAG, and coding-agent adapters that prove the generic kernel without forcing prototype concepts into it.

Implementation follows a walking skeleton rather than building several horizontal infrastructure layers first. The first executable slice imports one codesign-derived run export into a project-local ledger, links it to a graph experiment, and queries it through the CLI. Native execution, RAG remodelling, external runners, agent evaluation, JavaScript capabilities, and the workbench build outward from that proven slice.

## Problem statement and scope

### The problem

The current repositories implement different portions of a common research workflow:

- `researchctl` manages the research graph and human-facing outputs.
- `researchctl` codesign packages execute deterministic CPU/GPU simulations and write domain-specific artifacts.
- `rag-evaluation-system` persists immutable retrieval artifacts and append-only experiment runs.
- `go-minitrace` converts and queries coding-agent transcripts.
- The diary workflow records an agent's explicit progress, decisions, failures, and changed assumptions.

These tools can already be composed manually, but they do not share an experiment identity, run ledger, manifest contract, or runner interface. Each integration therefore has to decide independently how to name a run, record provenance, link evidence to a hypothesis, prevent result mutation, compare repetitions, and expose results in a workbench.

The duplication has concrete costs:

1. A codesign run manifest cannot represent a RAG run or an agent-evaluation run, and should not become the generic schema merely because it exists.
2. The current import bridge constructs `codesign_run_manifest` evidence directly, making the research graph depend on the producer's schema.
3. RAG's strong immutable-run semantics are unavailable to codesign and agent evaluation.
4. The researchctl workbench cannot display a common run timeline or compare metrics across domains.
5. An agent evaluator's findings have no first-class candidate/adjudicated distinction comparable to RAG's candidate versus human-approved relevance judgments.
6. The current CLI cannot delegate experiment execution to an external domain runner.

### Scope

This ticket defines the architecture and implementation sequence for a **domain-neutral laboratory kernel** in researchctl. It covers:

- generic specification and identity contracts;
- append-only persistence;
- verifiable artifact and domain compatibility interfaces;
- separate execution-specification and completed-run-export contracts;
- runner interfaces, shared NDJSON framing, supervision, and security;
- JavaScript APIs;
- integration with the existing research graph, renderer, and workbench;
- coherent remodelling paths for the codesign and RAG prototypes, without an assumed compatibility requirement;
- a first agent/skill-evaluation adapter using go-minitrace and diaries;
- test, cutover, and operational rollout strategy.

### Non-goals

The first version will not:

- move RAG retrieval algorithms into researchctl;
- move codesign simulation algorithms out of their current packages;
- make the research project graph immutable;
- require all artifacts to be stored inside the researchctl SQLite database;
- provide a distributed scheduler;
- treat evaluator-agent findings as accepted truth without adjudication;
- preserve prototype codesign or RAG schemas, fingerprints, commands, package boundaries, or artifact layouts by default;
- claim that a locally owned SQLite file is tamper-proof;
- expose arbitrary host execution to untrusted JavaScript or ordinary project-loading runtimes.

## Terms and mental model

### Research graph

The research graph is the mutable description of what the team is trying to learn. It contains hypotheses, confidence, evidence links, decisions, and reports. These legitimately change as the investigation progresses.

### Graph experiment

A graph experiment is the mutable research-planning entity already represented by `pkg/research/spec.ExperimentSpec`. It explains why an execution is relevant, which hypotheses it tests, which outputs are expected, and how success will be interpreted.

### Execution specification

An execution specification is the canonical, identity-bearing description of one requested experimental configuration. It names the domain contract, immutable inputs, normalized domain configuration, requested measurements, controlled factors, and intervention revisions. Display names, notes, paths, run IDs, observations, and review judgments are not identity-bearing.

### Run and attempt

A run is one scientific replicate of an execution specification. Starting the same specification twice creates two distinct run IDs. An attempt is one operational effort to execute a run. Retries, launch failures, process crashes, and cancellation races create distinct attempts without pretending that they are new scientific replicates.

### Run export

A run export is a portable, immutable bundle describing one completed or terminal run, including its canonical execution specification or a resolvable specification artifact, attempts, observations, artifact identities, and terminal outcome. It is separate from the live runner protocol and supports idempotent offline import.

### Artifact

An artifact is immutable or versioned evidence referenced by identity and a bounded location. The core records role, kind, digest, byte size, schema, media type, producer, and location. Domain adapters resolve and validate domain lineage. File and directory outputs require a verifiable digest before a successful run can close.

### Event, trace, metric, and summary

An event records a lifecycle transition. A trace records ordered domain detail, such as a RAG query trace, a simulator event stream, or a coding-agent tool-call analysis. A metric is a named measured value. A terminal summary closes the run and cannot be replaced.

### Adjudication

An adjudication accepts, revises, or rejects a candidate judgment. RAG relevance labels and coding-agent skill issues both require this boundary: automated output is evidence, not authority.

## Current-state architecture

## 1. researchctl research graph

`pkg/research/spec/types.go:56-73` defines `ResearchProjectSpec` with goals, questions, hypotheses, work packages, experiments, sources, evidence, decisions, reports, review rules, and views. `HypothesisSpec` records tested-by links, evidence, decisions, confidence, and reversal conditions (`types.go:112-123`). `ExperimentSpec` already names hypotheses, work packages, configuration/runbook paths, expected artifacts, metrics, and success criteria (`types.go:141-153`).

This is already the correct high-level vocabulary for managing a research program. It should remain the source of truth for the **meaning** of an experiment, not become the storage format for every run event.

The JavaScript module exposes fluent builders for the same graph. `pkg/gojamodules/researchctl/builders.go:9-103` adds project methods for every major entity and calls `validate.ValidateProject` from `.validate()`. This gives the proposed laboratory a natural JavaScript home without requiring a second unrelated authoring module.

## 2. researchctl deterministic workspace materialization

`pkg/research/filesystem/plan.go:41-102` materializes the graph into deterministic files: `research/project.yaml`, `research/hypotheses.yaml`, experiment definitions and runbooks, decisions, sources, reports, and views. The planner classifies existing files and refuses to overwrite hand-authored content unless forced (`plan.go:105-120` and following).

This planner should continue to manage generated **project structure**. Run artifacts belong under a separate append-only run root and must not be regenerated by `apply`.

## 3. researchctl experiment execution is codesign-specific

`cmd/researchctl/cmds/experiment.go:13-17` describes the command as “Run and import CPU/GPU codesign experiments.” The run command invokes `experimentjs.RunFile` directly (`experiment.go:20-44`). The import command reads `artifacts.RunManifest`, calls the codesign-specific bridge, and rejects non-dry-run operation (`experiment.go:55-83`).

`pkg/research/experimentrun/bridge.go:32-67` constructs a `codesign_run_manifest` evidence node, embeds backend/event/metric data directly in research graph metadata, and plans an experiment transition to `review`. This is useful behavior, but the package name is misleading: it is an import planner, not a persistent experiment-run service.

## 4. researchctl plugin registry has no runner extension

`pkg/research/plugin/registry.go:27-67` defines extension points for review rules, templates, report blocks, source importers, evidence validators, and views. The registry has no domain adapter, artifact resolver, experiment runner, or manifest importer. Registrations are in-process; the CLI does not currently discover an external runner.

## 5. RAG immutable experiment specifications

`rag-evaluation-system/internal/services/experimentrun/service.go:80-118` validates and normalizes a specification, calculates a fingerprint, canonicalizes configuration and manifest JSON, detects fingerprint conflicts, and reuses an existing specification if its stored canonical manifest matches. This is the central behavior to generalize.

The current persisted `Specification` is RAG-specific (`service.go:26-36`): it stores corpus snapshot, chunk set, BM25 artifact, embedding set, and evaluation dataset IDs as top-level columns. The generic researchctl model must instead store versioned domain configuration and generic artifact references.

## 6. RAG append-only run service

`service.go:167-190` creates a distinct run and an initial `created` event in one transaction. `AppendEvent` assigns a monotonically increasing sequence and refuses to append after a terminal summary (`service.go:192-221`). Query traces are immutable and also rejected after completion (`service.go:224-239`). `CompleteRun` validates the terminal status and rejects a second terminal summary (`service.go:241-260` and following).

These are useful prototype invariants, but the target re-expresses them with explicit attempts, authoritative ingestion order, verified artifacts, and project-local ownership rather than moving the service unchanged.

## 7. RAG typed builder and compatibility checks

`pkg/raglab/builder.go:19-35` creates a pure builder with defaults. Builder calls accumulate issues rather than performing persistence. It supports named reusable fragments (`builder.go:10-54`) and typed artifacts (`builder.go:56-87`). Validation checks required inputs, retrieval channels, result counts, representation identity, fusion policy, filters, and metrics (`builder.go:138` onward).

`pkg/raglab/catalog.go:19-28` hides database implementation behind `ArtifactCatalog`. `ValidateCompatibility` then proves that selected artifacts belong to the same immutable lineage (`catalog.go:34-68`). This split should be preserved: core structure and identity are generic, while domain adapters enforce domain lineage.

The newest `pkg/raglab/laboratory.go` makes side effects explicit. `OpenSQLite` deliberately does not run migrations (`laboratory.go:44-57`). `Persist` validates before writing and refuses writes in read-only mode (`laboratory.go:74-90`). `Start` reuses/persists the specification, creates a distinct run, and appends `submitted` (`laboratory.go:92-107`). The actual executor remains pending. At investigation time this file and its test are untracked in the RAG worktree; they are design evidence, not yet a stable public dependency.

## Gap analysis

| Capability | researchctl today | RAG today | Required shared platform |
| --- | --- | --- | --- |
| Research graph | Strong | Not primary | Keep in researchctl |
| JS project DSL | Strong, pure graph builder | RAG-specific builder prototype | Keep pure builders; isolate privileged lab capabilities |
| Stable project identity | Missing; project has only a name | Not applicable | Add explicit project ID before storing run links |
| Execution identity | No shared contract | Content-derived but RAG-specific | Core-owned identity envelope plus pure domain canonicalizer |
| Runs and attempts | Codesign run ID only | Append-only runs; no attempt model | Distinct scientific runs and operational attempts |
| Artifact compatibility | Expected artifact names only | Strong RAG lineage checks | Verifiable core refs plus domain catalog validators |
| Runner abstraction | Codesign direct call | Executor pending | In-process and external runners with core-assigned identity |
| Exchange contract | Codesign-only manifest | Internal run records | Separate execution-spec and completed-run-export schemas |
| Evidence attachment | Dry-run codesign patch plan | Separate API/UI | Project-local run links without source mutation |
| Human adjudication | Decisions/review rules | RAG candidate/frozen protocol | Generic candidate judgment/adjudication records |
| Workbench | Existing graph/workbench | RAG trace UI | Generic run views plus domain panels |
| Agent evaluation | Manual composition | Not supported | Agent adapter, go-minitrace, diary, tests |

## Proposed architecture

```mermaid
flowchart TD
    Graph[Mutable ResearchProject graph] --> Link[Project experiment/run links]
    PureJS[Pure JS/domain builders] --> Canonicalizer[Pure versioned domain canonicalizer]
    Canonicalizer --> Identity[Core execution identity envelope]
    Identity --> Lab[Laboratory service]
    Lab --> Ledger[(Project-local SQLite ledger)]
    Lab --> Attempt[Run and attempt controller]
    Attempt --> InProc[In-process reference runner]
    Attempt --> External[External runner over shared NDJSON framing]
    InProc --> Observations[Events, artifacts, metrics, traces, summary]
    External --> Observations
    Observations --> Ledger
    Ledger --> Export[Portable run export]
    Export --> Import[Idempotent transactional importer]
    Import --> Ledger
    Ledger --> Projection[Evidence projection]
    Projection --> Link
    Graph --> UI[Reports and workbench]
    Ledger --> UI
```

The architecture has six ownership boundaries:

1. The **research graph** explains why work is being done and owns stable project and graph-experiment identities.
2. The **domain canonicalizer** deterministically converts typed domain plans into canonical domain bytes without I/O or mutable catalog access.
3. The **laboratory kernel** owns final execution identity, run/attempt identity, ingestion order, lifecycle invariants, and portable exports.
4. The **domain validator and runner** understand domain configuration, artifact lineage, and execution.
5. The **artifact layer** verifies immutable outputs and resolves bounded locations or external catalog identities.
6. The **evidence projection** links append-only observations back into the evolving graph without rewriting authored JavaScript.

## Initial package layout

Start with a small public contract and keep implementation packages internal until the API has survived multiple domains:

```text
pkg/lab/
├── specification.go       # identity-bearing execution contract
├── artifacts.go           # verifiable refs and catalog interfaces
├── observations.go        # events, structured metrics, traces, summaries
├── export.go              # completed run-export contract
├── adapter.go             # canonicalizer, validator, runner interfaces
└── laboratory.go          # narrow public service interface

internal/labsqlite/        # migrations, stores, queries, append-only enforcement
internal/labrunner/        # in-process and NDJSON process control
internal/adapters/codesign/
internal/adapters/rag/
internal/adapters/agenteval/
```

Promote implementation subpackages only after the codesign-derived import slice, native execution, and RAG remodelling demonstrate stable boundaries. The existing `pkg/research/experimentrun` bridge may be deleted or replaced outright; it is prototype code and does not require a compatibility package.

## Generic execution specification contract

The identity-bearing value and the stored presentation record are deliberately separate. This avoids a self-referential fingerprint and prevents renaming or adding notes from creating a scientifically different specification.

```go
type ExecutionIdentity struct {
    SchemaVersion       string              `json:"schemaVersion"`
    IdentityScheme      string              `json:"identityScheme"`
    Domain              string              `json:"domain"`
    DomainSchemaVersion string              `json:"domainSchemaVersion"`
    Inputs              []ArtifactRef       `json:"inputs"`
    DomainConfig        json.RawMessage     `json:"domainConfig"`
    RequestedMeasures   []MeasureDefinition `json:"requestedMeasures"`
    Factors             json.RawMessage     `json:"factors,omitempty"`
}

type SpecificationRecord struct {
    ID                string            `json:"id"`
    CanonicalIdentity json.RawMessage   `json:"canonicalIdentity"`
    DisplayName       string            `json:"displayName"`
    Provenance        Provenance        `json:"provenance,omitempty"`
    Labels            map[string]string `json:"labels,omitempty"`
}
```

### Identity and canonicalization rules

1. The core owns the final identity algorithm and hashes only `ExecutionIdentity`; `SpecificationRecord.ID` is not part of its own hash input.
2. The domain canonicalizer is selected by `(domain, domainSchemaVersion)` and must be retained for old readable versions.
3. `Canonicalize(raw json.RawMessage)` is pure and deterministic. It receives no context, clock, catalog, environment, or filesystem access.
4. Domain canonicalization decides which domain arrays are ordered and which are sets. The core never guesses by sorting arbitrary arrays.
5. The core canonicalizes the final envelope with one documented JSON algorithm, stores the exact bytes, and compares them whenever an ID is reused.
6. Identity-scheme changes are explicit. A published identity is never silently reinterpreted.
7. Display names, notes, labels, source paths, and other presentation metadata are excluded from identity.
8. Actual runner build, resolved model version, host environment, timestamps, output paths, failures, observations, and judgments belong to runs or attempts, not the execution identity.
9. Requested model/provider policy, intervention revision, immutable code or skill revision, measurement definitions, controlled factors, and deterministic seeds belong in identity when they change the intended experiment.
10. Prototype RAG fingerprints and codesign config hashes are test evidence only. The target identity scheme does not need to reproduce them.

## Artifact model

```go
type ArtifactRef struct {
    Role          string            `json:"role"`
    Kind          string            `json:"kind"`
    ID            string            `json:"id,omitempty"`
    Digest        string            `json:"digest,omitempty"`
    SizeBytes     *int64            `json:"sizeBytes,omitempty"`
    SchemaVersion string            `json:"schemaVersion,omitempty"`
    URI           string            `json:"uri,omitempty"`
    MediaType     string            `json:"mediaType,omitempty"`
    Producer      string            `json:"producer,omitempty"`
    Metadata      map[string]string `json:"metadata,omitempty"`
}
```

Artifact rules:

1. File outputs require a digest and byte size before a successful terminal summary is accepted.
2. Directory outputs require a versioned tree manifest and digest; hashing an implementation-dependent directory traversal is not sufficient.
3. Relative URIs resolve beneath a configured project artifact root after traversal and symlink checks.
4. External catalog references identify the catalog namespace and immutable ID. The domain validator states why that external ID is immutable and may resolve a manifest digest.
5. The ledger records verification result and time separately from the producer's claim.
6. Mutable paths and presentation metadata do not substitute for immutable identity.

Domain contracts are split so identity construction cannot accidentally perform mutable validation:

```go
type Canonicalizer interface {
    Domain() string
    SchemaVersion() string
    Canonicalize(json.RawMessage) (json.RawMessage, error)
}

type Validator interface {
    ValidateSpecification(context.Context, ExecutionIdentity) ValidationReport
    ValidateArtifacts(context.Context, ExecutionIdentity, ArtifactCatalog) ValidationReport
}
```

RAG may validate corpus/chunk/index lineage after its prototype schema is remodelled. Codesign may validate topology and workload support while changing its current manifest and metric shapes. Agent evaluation validates scenario, prompt, intervention, rubric, repository base, and isolation boundaries.

## Project-local SQLite ledger

The first implementation uses one explicit laboratory database per project, defaulting to `<project-root>/.researchctl/lab.sqlite`. A future shared catalog may index several project-local ledgers, but project identity, relative artifact paths, backup, and evidence links remain unambiguous in v1.

The schema below is a directional minimum; Phase 0 must freeze a complete migration fixture before implementation:

```sql
CREATE TABLE lab_metadata (
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);

CREATE TABLE lab_specifications (
  id TEXT PRIMARY KEY,
  identity_scheme TEXT NOT NULL,
  schema_version TEXT NOT NULL,
  domain TEXT NOT NULL,
  domain_schema_version TEXT NOT NULL,
  canonical_identity_json TEXT NOT NULL,
  display_name TEXT NOT NULL,
  provenance_json TEXT NOT NULL,
  labels_json TEXT NOT NULL,
  created_at TEXT NOT NULL,
  UNIQUE(identity_scheme, id)
);

CREATE TABLE lab_runs (
  id TEXT PRIMARY KEY,
  specification_id TEXT NOT NULL REFERENCES lab_specifications(id),
  replicate_index INTEGER,
  created_at TEXT NOT NULL,
  parent_run_id TEXT REFERENCES lab_runs(id)
);

CREATE TABLE lab_run_attempts (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL REFERENCES lab_runs(id),
  attempt_index INTEGER NOT NULL,
  runner_name TEXT NOT NULL,
  requested_runner_version TEXT,
  resolved_runner_version TEXT,
  environment_json TEXT NOT NULL,
  created_at TEXT NOT NULL,
  UNIQUE(run_id, attempt_index)
);

CREATE TABLE lab_events (
  attempt_id TEXT NOT NULL REFERENCES lab_run_attempts(id),
  sequence INTEGER NOT NULL,
  event_type TEXT NOT NULL,
  producer_sequence INTEGER,
  producer_occurred_at TEXT,
  recorded_at TEXT NOT NULL,
  payload_json TEXT NOT NULL,
  PRIMARY KEY(attempt_id, sequence)
);

CREATE TABLE lab_artifacts (
  attempt_id TEXT NOT NULL REFERENCES lab_run_attempts(id),
  ordinal INTEGER NOT NULL,
  role TEXT NOT NULL,
  kind TEXT NOT NULL,
  artifact_id TEXT,
  uri TEXT,
  digest TEXT,
  size_bytes INTEGER,
  schema_version TEXT,
  media_type TEXT,
  producer TEXT,
  metadata_json TEXT NOT NULL,
  verified_at TEXT,
  verification_json TEXT NOT NULL,
  PRIMARY KEY(attempt_id, ordinal)
);

CREATE TABLE lab_metrics (
  attempt_id TEXT NOT NULL REFERENCES lab_run_attempts(id),
  ordinal INTEGER NOT NULL,
  name TEXT NOT NULL,
  scope TEXT,
  value_kind TEXT NOT NULL,
  value_json TEXT NOT NULL,
  numeric_projection REAL,
  text_projection TEXT,
  unit TEXT,
  metadata_json TEXT NOT NULL,
  PRIMARY KEY(attempt_id, ordinal)
);

CREATE TABLE lab_traces (
  attempt_id TEXT NOT NULL REFERENCES lab_run_attempts(id),
  trace_kind TEXT NOT NULL,
  ordinal INTEGER NOT NULL,
  trace_json TEXT NOT NULL,
  PRIMARY KEY(attempt_id, trace_kind, ordinal)
);

CREATE TABLE lab_attempt_summaries (
  attempt_id TEXT PRIMARY KEY REFERENCES lab_run_attempts(id),
  status TEXT NOT NULL CHECK(status IN ('succeeded','failed','cancelled','abandoned')),
  summary_json TEXT NOT NULL,
  producer_finished_at TEXT,
  recorded_at TEXT NOT NULL
);

CREATE TABLE lab_run_summaries (
  run_id TEXT PRIMARY KEY REFERENCES lab_runs(id),
  selected_attempt_id TEXT REFERENCES lab_run_attempts(id),
  status TEXT NOT NULL CHECK(status IN ('succeeded','failed','cancelled','abandoned')),
  summary_json TEXT NOT NULL,
  recorded_at TEXT NOT NULL
);

CREATE TABLE lab_reviews (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL REFERENCES lab_runs(id),
  subject_kind TEXT NOT NULL,
  subject_id TEXT NOT NULL,
  decision TEXT NOT NULL,
  supersedes_review_id TEXT REFERENCES lab_reviews(id),
  reviewer TEXT,
  review_json TEXT NOT NULL,
  created_at TEXT NOT NULL
);

CREATE TABLE lab_run_imports (
  source_namespace TEXT NOT NULL,
  external_run_id TEXT NOT NULL,
  run_id TEXT NOT NULL REFERENCES lab_runs(id),
  export_digest TEXT NOT NULL,
  imported_at TEXT NOT NULL,
  PRIMARY KEY(source_namespace, external_run_id),
  UNIQUE(export_digest)
);
```

Project/run links use the stable project ID added to `ResearchProjectSpec` and the existing graph experiment ID. They are project-local but still explicit records.

Every evidence table receives update/delete rejection triggers. Service methods also reject post-terminal writes. SQLite triggers provide **application-enforced append-only semantics**, not tamper-proof storage: a database owner can alter the file or remove triggers. If stronger audit guarantees become necessary, add hash-chained events and signed exports as a later threat-modelled feature.

SQLite initialization must explicitly configure and test foreign keys, busy timeout, journal mode, transaction isolation, and read-only `query_only` behavior. Opening read-only must not create the database, its parent directory, migration rows, or WAL files.

### Run and attempt lifecycle

```mermaid
stateDiagram-v2
    [*] --> RunCreated
    RunCreated --> AttemptCreated: start or retry
    AttemptCreated --> Submitted: process accepted
    AttemptCreated --> Failed: launch failure
    Submitted --> Running: runner started
    Submitted --> Cancelled: cancelled before start
    Running --> Running: event/artifact/metric/trace
    Running --> Succeeded: verified terminal summary
    Running --> Failed: runner or verification failure
    Running --> Cancelled: cancellation acknowledged
    Running --> Abandoned: lease/owner lost
    Failed --> AttemptCreated: retry same run
    Cancelled --> AttemptCreated: retry same run
    Abandoned --> AttemptCreated: recover/retry
    Succeeded --> RunSucceeded: select successful attempt
    Failed --> RunFailed: close without retry
    Cancelled --> RunCancelled: close without retry
    Abandoned --> RunAbandoned: close without retry
```

Authoritative state is derived from attempts, ordered ledger events, and write-once summaries. Producer sequence and timestamps are evidence, not ledger authority. A retry never appends to a terminal attempt.

## Laboratory API

```go
type OpenMode string
const (
    OpenReadOnly OpenMode = "read-only"
    OpenReadWrite OpenMode = "read-write"
    OpenExecute OpenMode = "execute"
)

type OpenOptions struct {
    ProjectRoot string
    Database    string // defaults to <ProjectRoot>/.researchctl/lab.sqlite
    ArtifactRoot string // defaults to <ProjectRoot>/.researchctl/artifacts
    Mode        OpenMode
}

func OpenProject(OpenOptions) (*Laboratory, error)
func (l *Laboratory) Canonicalize(context.Context, DraftSpecification) (ExecutionIdentity, error)
func (l *Laboratory) Validate(context.Context, ExecutionIdentity) ValidationReport
func (l *Laboratory) Persist(context.Context, SpecificationRecord) (PersistResult, error)
func (l *Laboratory) CreateRun(context.Context, string, RunOptions) (*Run, error)
func (l *Laboratory) StartAttempt(context.Context, string, StartOptions) (*Attempt, error)
func (l *Laboratory) ImportRunExport(context.Context, RunExport, ImportOptions) (ImportResult, error)
func (l *Laboratory) ExportRun(context.Context, string) (RunExport, error)
func (l *Laboratory) Review(context.Context, Review) error
```

The public service is narrow; event allocation, artifact verification, attempt completion, and run closure are mediated by an internal observation sink so runners cannot bypass lifecycle checks.

Opening an existing laboratory never runs migrations implicitly. Schema creation and migration use explicit commands and default project-local paths:

```bash
researchctl lab init --project project.js
researchctl lab migrate --project project.js --dry-run
researchctl lab migrate --project project.js
researchctl lab status --project project.js --read-only
```

Read-only workbench and report commands open SQLite in actual read-only/query-only mode and fail clearly when the schema version is unsupported.

## Separate exchange contracts

Three versioned contracts must not be conflated:

1. `researchctl-execution-spec/v1` is the canonical identity-bearing request.
2. `researchctl-run-export/v1` is a completed or terminal portable run bundle.
3. The live runner protocol is an ephemeral request/response/event stream whose frames are ingested into the ledger.

A run export includes the complete canonical specification so it can be imported into an empty project-local ledger:

```yaml
schemaVersion: researchctl-run-export/v1
source:
  namespace: agent-eval-local
  externalRunId: holdout-2026-07-15-01
specification:
  id: sha256:...
  identityScheme: researchctl-execution-identity/v1
  canonicalIdentity:
    schemaVersion: researchctl-execution-spec/v1
    domain: agent-eval
    domainSchemaVersion: agent-eval/v1
    inputs: []
    domainConfig: {}
    requestedMeasures: []
  displayName: Cross-workspace session discovery
run:
  id: run-01J...
  replicateIndex: 1
attempts:
  - id: attempt-01J...
    index: 1
    runner:
      name: pi-agent-eval
      requestedVersion: git:abc123
      resolvedVersion: git:abc123
    environment: {}
    events: []
    artifacts:
      - role: native-transcript
        kind: pi-session-jsonl
        uri: runs/run-01J/session.jsonl
        digest: sha256:...
        sizeBytes: 301204
    metrics:
      - name: acceptance_score
        valueKind: number
        value: 1
        unit: ratio
      - name: failures_by_kind
        valueKind: object
        value: {tool_schema: 0, hidden_subprocess: 1}
        unit: count
    traces: []
    terminalSummary:
      status: succeeded
      recordedAt: 2026-07-15T14:32:00Z
      payload: {outcome: passed}
runSummary:
  status: succeeded
  selectedAttemptId: attempt-01J...
  payload: {notes: "Exact PR session identified with turn evidence."}
```

The importer canonicalizes and verifies the embedded execution identity, verifies available artifact digests, validates graph links, and writes the entire import transactionally. `(source.namespace, externalRunId)` and the canonical export digest make import idempotent. Reimporting identical bytes returns the existing run; reusing an external ID with different bytes is a conflict. `--dry-run` reports every planned row, path verification, warning, and conflict.

## Project graph integration

Add a required stable `ID` to `ResearchProjectSpec`. The existing `ExperimentSpec.ID` remains the graph-experiment identity. The graph experiment may point to an execution-spec source path or builder output, but completed runs are linked in the project-local ledger rather than written back into JavaScript.

```sql
CREATE TABLE project_experiment_runs (
  project_id TEXT NOT NULL,
  experiment_id TEXT NOT NULL,
  run_id TEXT NOT NULL REFERENCES lab_runs(id),
  relation TEXT NOT NULL DEFAULT 'evidence',
  created_at TEXT NOT NULL,
  PRIMARY KEY(project_id, experiment_id, run_id, relation)
);
```

Loading a project verifies that the database metadata project ID matches the authored project ID. Renderer and workbench join the graph with linked runs. A person may later promote stable interpretation into an authored `EvidenceSpec` or decision, but raw execution observations remain in the ledger.

```bash
researchctl experiment import-run \
  --project project.js \
  --experiment EXP-XWORKSPACE \
  --dry-run run-export.yaml

researchctl experiment attach-run \
  --project project.js \
  --experiment EXP-XWORKSPACE \
  --run run-01J...

researchctl render R-SKILL --project project.js
```

## Runner architecture

### In-process reference runner

The codesign prototype becomes a disposable reference workload. Reshape its run specification, metrics, and artifact output as needed, then execute it through the same observation sink used by external runners. It does not need to preserve the current command flags, config hash, manifest layout, or artifact tree.

### External runner framing

Reuse devctl v2's proven transport conventions where practical: handshake first, request/response correlation, declared operations, deadline context, stream IDs, stderr for logs, and clean NDJSON stdout. Define laboratory semantics as a versioned operation over that framing rather than pretending generic devctl events already provide run lifecycle semantics.

```json
{"type":"handshake","protocol_version":"v2","plugin_name":"agent-eval","capabilities":{"ops":["lab.run.v1"],"streams":["lab.observations.v1"]}}
{"type":"request","request_id":"req-1","op":"lab.run.v1","ctx":{"repo_root":"/workspace","deadline_ms":3600000,"dry_run":false},"input":{"run_id":"run-01J","attempt_id":"attempt-01J","specification":{}}}
{"type":"response","request_id":"req-1","ok":true,"output":{"stream_id":"stream-1"}}
{"type":"event","stream_id":"stream-1","event":"lab.lifecycle","producer_sequence":1,"payload":{"kind":"worker_started"}}
{"type":"event","stream_id":"stream-1","event":"lab.artifact","producer_sequence":2,"payload":{"role":"transcript","uri":"runs/run-01J/session.jsonl","digest":"sha256:...","sizeBytes":301204}}
{"type":"event","stream_id":"stream-1","event":"lab.metric","producer_sequence":3,"payload":{"name":"acceptance_score","valueKind":"number","value":1,"unit":"ratio"}}
{"type":"event","stream_id":"stream-1","event":"lab.summary","producer_sequence":4,"payload":{"status":"succeeded"}}
{"type":"event","stream_id":"stream-1","event":"end","ok":true}
```

The laboratory assigns run ID, attempt ID, and ledger sequence before launching the process. It retains producer sequence separately. The process controller enforces frame-size limits, exact request/stream ownership, schema validation, deadline/cancellation, process-group termination, stderr capture, artifact path boundaries, secret redaction policy, and one terminal attempt summary. A runner crash, protocol violation, timeout, or artifact verification failure creates a failed or abandoned attempt through the controller even when no producer summary arrives.

Security is part of this phase, not deferred work. Runner discovery uses an explicit project configuration or allowlist; untrusted JavaScript cannot select arbitrary executables, environment variables, or host paths.

## Domain adapter and runner contracts

```go
type Runner interface {
    Name() string
    Domains() []DomainVersion
    Start(context.Context, AttemptRequest, ObservationSink) error
}

type ObservationSink interface {
    AppendEvent(context.Context, EventInput) (Event, error)
    RecordArtifact(context.Context, ArtifactInput) (Artifact, error)
    RecordMetric(context.Context, MetricInput) (Metric, error)
    RecordTrace(context.Context, TraceInput) (Trace, error)
    CompleteAttempt(context.Context, AttemptSummary) error
}
```

The laboratory owns versioned canonicalizer, validator, and runner registries. The existing `pkg/research/plugin.Registry` remains focused on graph review, rendering, sources, and views; execution capabilities have a different security and lifecycle boundary.

## JavaScript API and capability split

`require("researchctl")` remains pure. It may build a graph project and execution specifications, but loading a project for validation, status, rendering, or filesystem planning cannot open a database or launch a process.

```js
const research = require("researchctl");
const agentEval = require("agent-eval");

const domainPlan = agentEval.scenario("Cross-workspace session discovery")
  .prompt(agentEval.artifact("prompt", "sha256:..."))
  .skill(agentEval.artifact("skill-snapshot", "sha256:..."))
  .rubric(agentEval.artifact("rubric", "sha256:..."))
  .arm("skill-diary")
  .requestedModel("umans-glm-5.2")
  .build();

const spec = research.execution("Cross-workspace session discovery")
  .domain(domainPlan)
  .measure("acceptance_score", m => m.unit("ratio").required())
  .measure("failures_by_kind", m => m.valueKind("object").unit("count"))
  .build();
```

A separate module contains privileged operations and is registered only in explicitly capable runtimes such as the trusted REPL or a dedicated execution command:

```js
const lab = require("researchctl/lab");
const opened = lab.openProject({root: ".", mode: "execute"});
const persisted = opened.persist(spec);
const run = opened.createRun(persisted.id, {replicate: 1});
opened.startAttempt(run.id, {runner: "agent-eval"});
```

Safety rules:

- Builders remain pure Go-backed references hidden behind typed wrappers.
- `.build()` returns an immutable wrapper around identity-bearing bytes plus separate display metadata.
- `projectio.LoadProjectJS` enables `researchctl` but never `researchctl/lab`.
- CLI execution and trusted workbench runtimes opt into the privileged module explicitly.
- The privileged module still honors laboratory open mode, runner allowlists, project path boundaries, and secret policy.
- Domain modules return typed domain plans; arbitrary JSON is an escape hatch for schema tooling, not the primary API.
- TypeScript declarations and runtime export parity are tested separately for pure and privileged modules.

## Domain integration 1: codesign-derived reference workload

Codesign is the first walking-skeleton workload because it already produces structured events, scalar and map-valued metrics, and artifacts. It is not a compatibility target. Its API and output model may be simplified to make the shared contracts coherent:

```js
const research = require("researchctl");
const codesign = require("codesign");

const plan = codesign.runSpec("Offload break-even")
  .backend("cpu-sim")
  .topology(...)
  .workload(...)
  .policy("min_finish_time")
  .metrics(m => m.latencyP95("latency_p95"))
  .build();

const spec = research.execution("Offload break-even")
  .domain(plan)
  .measure("latency_p95", m => m.valueKind("number").unit("ns").required())
  .measure("utilization_by_device", m => m.valueKind("object").unit("ratio"))
  .build();
```

Remodelling steps:

1. Characterize one existing run, including map-valued metrics, as design evidence.
2. Write a new `researchctl-run-export/v1` fixture from that evidence; do not adapt the legacy manifest as the permanent core schema.
3. Implement the first offline import, project link, and CLI query vertical slice.
4. Reshape the codesign runner behind `ObservationSink`, letting the laboratory allocate run and attempt identity.
5. Replace the current artifact layout with project-root-relative, digest-verified outputs if that simplifies invariants.
6. Delete the codesign-specific bridge and flags once the new vertical slice covers the useful prototype behavior; no compatibility window is required.

## Domain integration 2: remodelled RAG domain

RAG retains typed domain vocabulary, but its current database columns, fingerprints, façade, and builder details are prototype inputs rather than migration constraints:

```js
const research = require("researchctl");
const rag = require("rag");

const ragPlan = rag.experiment("TTC hybrid retrieval")
  .corpus(rag.corpusSnapshot("ttc-v1"))
  .chunks(rag.chunkSet("chunks-v1"))
  .bm25(rag.bm25Index("bm25-v1"))
  .embeddings(rag.embeddingSet("embeddings-v1"))
  .evaluation(rag.evaluationDataset("ttc-eval-v1"))
  .retrieval(r => r
    .channel("lexical", c => c.bm25().topK(50))
    .channel("semantic", c => c.vector().topK(50))
    .fuseRRF(60)
    .results(10))
  .metrics(m => m.precisionAt(5, 10).recallAt(10).ndcgAt(10).mrr())
  .build();

const spec = research.execution("TTC hybrid retrieval")
  .domain(ragPlan)
  .build();
```

Remodelling steps:

1. Extract the useful invariants from the prototype: immutable artifact lineage, pure typed authoring, distinct runs, ordered events, write-once summaries, and read-only open.
2. Design a RAG domain payload against the new execution identity rather than copying RAG table columns into the core.
3. Decide which RAG artifacts remain in a domain catalog and give each a verifiable immutable manifest identity.
4. Implement canonicalization and lineage validation against that remodelled catalog.
5. Execute one TTC-style baseline through the generic run/attempt and observation contracts.
6. Replace or delete the prototype run service and untracked laboratory façade after the new path passes domain tests. Existing prototype fingerprints and row IDs need not survive.

## Domain integration 3: coding-agent skill evaluation

The agent adapter runs controlled baseline, skill, and skill-plus-diary arms.

```js
const research = require("researchctl");
const agentEval = require("agent-eval");

const scenario = agentEval.scenario("Cross-workspace discovery")
  .task("task.md")
  .fixture("fixture-manifest.yaml")
  .rubric("rubric.yaml")
  .arm("baseline")
  .arm("skill")
  .arm("skill-diary")
  .acceptance("acceptance.sh")
  .build();

const spec = research.execution("go-minitrace skill evaluation")
  .domain(scenario)
  .measure("acceptance_score", m => m.valueKind("number").unit("ratio").required())
  .measure("failures_by_kind", m => m.valueKind("object").unit("count").required())
  .measure("time_to_first_query", m => m.valueKind("number").unit("seconds"))
  .build();
```

The runner produces:

```text
runs/<run-id>/
├── run-export.yaml
├── prompt.md
├── skill-snapshot/
├── native-session.jsonl
├── diary.md
├── acceptance-results.json
├── minitrace/
├── query-results/
├── evaluator-report.md
└── terminal-summary.json
```

The diary is an intervention, not neutral telemetry. Baseline, skill, and skill-plus-diary must be distinct specifications or factors. The evaluator compares objective tests, transcript behavior, and diary claims. Candidate skill issues require human adjudication before becoming accepted evidence or skill changes.

## Workbench design

Generic workbench views:

- research graph and linked runs;
- specification list and canonical JSON;
- specification diff;
- run list grouped by domain/specification;
- ordered events;
- artifacts and hashes;
- metric table and comparisons;
- terminal summary;
- candidate-review and superseding-review queue;
- project evidence attachment.

Domain panels:

- RAG rankings, query traces, relevance judgments, and metric cutoffs;
- codesign latency/device charts and simulator events;
- agent transcript, tool failures, diary checkpoints, acceptance output, and issue cards.

The generic server must render unknown domain payloads as structured JSON rather than failing. Domain panels enhance known payloads but are not required to inspect a run.

## Decision records

### Decision: researchctl owns the generic laboratory kernel

- **Context:** researchctl already owns the graph, project loading, validation, rendering, deterministic workspace generation, CLI, and workbench.
- **Options considered:** separate ledgers in every domain; a new repository; a kernel inside researchctl.
- **Decision:** implement the kernel in researchctl, keeping the initial public package narrow and implementation packages internal.
- **Rationale:** execution evidence belongs beside the graph that interprets it, and premature extraction would duplicate CLI, JS, and workbench integration.
- **Consequences:** researchctl gains SQLite and runner security responsibilities; extraction remains possible after multiple domains prove the boundary.
- **Status:** accepted.

### Decision: prototypes inform the design but do not constrain it

- **Context:** codesign and RAG were prototypes, and preserving their identities, schemas, layouts, or commands would force accidental complexity into the target.
- **Options considered:** strict backward compatibility; one-time import compatibility; clean remodelling and hard cutover.
- **Decision:** prefer coherent target contracts and permit hard cutovers. Preserve prototype fixtures only as evidence of real data shapes and failure modes.
- **Rationale:** there is no deployment requirement for compatibility, and the ticket should not create one implicitly.
- **Consequences:** old fingerprints and commands may disappear; any future compatibility requirement must be stated, scoped, and tested separately.
- **Status:** accepted.

### Decision: keep the research graph mutable and the ledger append-only

- **Context:** hypotheses and decisions evolve, while recorded execution observations must not be rewritten by ordinary application paths.
- **Options considered:** make the whole project immutable; store runs in project files; separate graph and ledger.
- **Decision:** separate the mutable graph from a project-local append-only ledger and link them by stable project, experiment, and run IDs.
- **Rationale:** this preserves history without preventing interpretation from evolving or machine-editing authored JavaScript.
- **Consequences:** `ResearchProjectSpec` needs a stable ID; renderer and workbench join two sources.
- **Status:** accepted.

### Decision: core owns execution identity; domains own pure canonicalization

- **Context:** core-owned generic sorting leaks semantic guesses, while domain-owned final hashes fragment identity rules and complicate tooling.
- **Options considered:** core normalizes everything; each domain calculates final IDs; domains canonicalize payloads and core hashes the versioned envelope.
- **Decision:** domain canonicalizers produce deterministic payload bytes without I/O; the core canonicalizes and hashes the final envelope.
- **Rationale:** domain semantics remain local while one inspectable identity scheme governs the ecosystem.
- **Consequences:** canonicalizers are versioned and retained; display metadata is excluded; prototype identities need not be reproduced.
- **Status:** accepted.

### Decision: distinguish scientific runs from operational attempts

- **Context:** launch failures, retries, crashes, timeouts, and cancellation races cannot be represented honestly by a single idealized run lifecycle.
- **Options considered:** every process attempt is a run; mutate one run across retries; run plus attempt records.
- **Decision:** one run represents a scientific replicate and has one or more immutable attempts.
- **Rationale:** this separates experimental repetition from orchestration recovery and matches the observed agent-evaluation launch failures.
- **Consequences:** events and raw observations attach to attempts; the run summary selects or explains terminal attempts.
- **Status:** accepted.

### Decision: separate execution specifications, run exports, and live framing

- **Context:** one “manifest” cannot simultaneously serve identity, online streaming, and self-contained offline import without ambiguity.
- **Options considered:** one universal manifest; database-only integration; three versioned contracts.
- **Decision:** define an execution-spec schema, a completed-run-export schema, and a live protocol operation.
- **Rationale:** each contract gains clear completeness, authority, and idempotency rules.
- **Consequences:** runners do not directly dictate ledger rows; offline exports include canonical spec bytes; import digests become first-class.
- **Status:** accepted.

### Decision: default to a project-local laboratory

- **Context:** a shared database introduces unresolved project identity, relative path, backup, and ownership questions.
- **Options considered:** one global ledger; user-selected shared DB; project-local DB with later federation.
- **Decision:** default to `<project>/.researchctl/lab.sqlite` and a project-local artifact root.
- **Rationale:** v1 becomes portable, bounded, and easy to back up; a later catalog can federate read models.
- **Consequences:** projects need stable IDs and explicit export/import for movement between roots.
- **Status:** accepted.

### Decision: use structured JSON as the authoritative metric value

- **Context:** existing codesign metrics already emit maps, while numeric/text-only columns lose data.
- **Options considered:** scalar-only metrics; domain-specific metric tables; canonical JSON plus optional scalar projections.
- **Decision:** store canonical `value_json` and `value_kind`, with numeric/text projections for indexing.
- **Rationale:** this preserves scalar, object, array, and distribution-like outputs without domain leakage.
- **Consequences:** comparison code validates compatible value kinds and units rather than assuming every metric is a float.
- **Status:** accepted.

### Decision: isolate privileged JavaScript laboratory capabilities

- **Context:** project loading executes trusted JavaScript for validation and rendering; exposing process/database operations from the same module makes reads unexpectedly side-effecting.
- **Options considered:** one module with flags; CLI-only execution; pure `researchctl` plus explicitly enabled `researchctl/lab`.
- **Decision:** keep `researchctl` pure and register `researchctl/lab` only in trusted execution-capable runtimes.
- **Rationale:** capability availability becomes structural rather than dependent only on runtime booleans.
- **Consequences:** project loader and normal validators cannot execute; DTS and module-parity tests cover both surfaces separately.
- **Status:** accepted.

### Decision: reuse devctl v2 framing conventions with lab-specific semantics

- **Context:** devctl already solves handshake, request correlation, streams, deadlines, and stdout contamination, but it does not define laboratory lifecycle or evidence.
- **Options considered:** invent a new protocol; use devctl unchanged; share framing and define `lab.run.v1` operations/events.
- **Decision:** directly reuse `github.com/go-go-golems/devctl/pkg/protocol` v2 frame types and validation conventions, define `lab.run.v1`/`lab.observations.v1` payloads in researchctl, and implement a laboratory-specific supervisor rather than reusing `devctl/pkg/runtime` unchanged.
- **Rationale:** the public protocol package is small and already supplies the correct envelope, while the current runtime lacks laboratory frame-size, environment, artifact, terminal-summary, and recovery enforcement.
- **Consequences:** researchctl gains a devctl protocol dependency; later supervisor extraction remains possible after both tools' security contracts align.
- **Status:** accepted.

### Decision: opening a laboratory never performs implicit migrations

- **Context:** read-only commands and workbench sessions must not alter evidence stores.
- **Options considered:** auto-migrate on open; explicit init/migrate commands.
- **Decision:** migrations are explicit and support dry-run; read-only uses actual SQLite read-only/query-only configuration.
- **Rationale:** operational changes remain reviewable and tests can prove that reads create no files or WAL state.
- **Consequences:** upgrade errors must name the required migration and remediation command.
- **Status:** accepted.

### Decision: automated judgments remain candidates until reviewed

- **Context:** RAG labels and agent-evaluator findings can be plausible but wrong, while deterministic acceptance checks may be mechanically authoritative.
- **Options considered:** trust all automation; require review for every value; distinguish deterministic validations from candidate judgments.
- **Decision:** deterministic validations retain their measured result; interpretive judgments remain candidates and receive append-only reviews that may supersede earlier reviews.
- **Rationale:** automation stays useful without silently redefining human conclusions.
- **Consequences:** reports and workbench distinguish measurement, candidate interpretation, and current reviewed interpretation.
- **Status:** accepted.

## Implementation plan

## Phase 0: Contract decisions and prototype characterization

**Status:** complete. The accepted contract is frozen in `reference/02-phase-0-contract-freeze.md`; schemas, canonicalization vectors, policies, protocol frames, and codesign/RAG characterizations pass the Phase 0 acceptance script.

Detailed tasks:

1. Accept or revise every proposed decision record in this document.
2. Define the required `ResearchProjectSpec.ID` format, project schema-version change, validation, serialization, and fixture update strategy.
3. Freeze schema fixtures for `researchctl-execution-spec/v1` and `researchctl-run-export/v1`.
4. Specify exact identity-bearing fields, canonical JSON rules, number handling, Unicode handling, empty-value normalization, and test vectors.
5. Specify run versus attempt semantics for launch failure, retry, timeout, cancellation, process crash, stale ownership, and successful-attempt selection.
6. Specify file digest, directory tree manifest, artifact-root path, symlink, external catalog, and verification rules.
7. Specify structured metric value kinds, units, scalar projections, comparison compatibility, and correction/supersession policy.
8. Specify project-local database ownership, metadata keys, SQLite pragmas, read-only behavior, backup boundary, and migration versioning.
9. Inspect devctl v2 implementation packages and decide whether to import, extract, or independently mirror only its public framing contract.
10. Define runner executable allowlisting, environment capture, secret redaction, output-size limits, and cancellation policy before process execution work.
11. Characterize one codesign run containing scalar and map-valued metrics; record which prototype fields are useful and which are discarded.
12. Characterize one RAG run and artifact lineage; record reusable invariants without preserving prototype IDs or table shapes.
13. Keep the existing agent-evaluation fixture and holdout as lifecycle, artifact, and adjudication evidence.
14. Record explicitly that no prototype backward compatibility or identity migration is in scope unless a new requirement is approved.

Primary evidence:

- `pkg/research/spec/types.go`
- `pkg/codesign/artifacts/manifest.go`
- `pkg/codesign/registry/types.go`
- `pkg/codesign/metrics/metrics.go`
- RAG `internal/experimentspec/specification.go`
- RAG `internal/services/experimentrun/service.go`
- RAG `pkg/raglab/catalog.go`
- ticket `fixtures/agent-eval/rag-session-attribution-v1/`

**Exit criterion:** accepted ADRs and checked-in schema/test fixtures remove ambiguity about identity, attempts, artifacts, metrics, project ownership, import idempotency, and runner security.

## Phase 1: Codesign-derived offline import walking skeleton

**Status:** complete. Project schema v2, frozen Go contracts, append-only project-local SQLite storage, verified transactional import, idempotency, and read-only queries pass the Phase 1 walking-skeleton tests.

Detailed tasks:

1. Add stable project ID to the graph schema, builders, validators, YAML/JSON fixtures, filesystem templates, and TypeScript declarations.
2. Add the minimal `pkg/lab` public value contracts for execution identity, artifact refs, observations, and run exports.
3. Add `internal/labsqlite` migration infrastructure and metadata validation.
4. Create specification, run, attempt, event, artifact, structured metric, trace, summary, import, review, and project-link tables needed by the first slice.
5. Add append-only update/delete triggers and service-level post-terminal checks.
6. Implement explicit `researchctl lab init`, `lab migrate --dry-run`, `lab migrate`, and read-only `lab status`.
7. Produce a new `researchctl-run-export/v1` fixture from one codesign-derived prototype run instead of treating the old manifest as the target schema.
8. Implement strict run-export decoding, canonical export digest calculation, and schema diagnostics.
9. Implement workspace-bounded artifact path resolution and digest/size verification for the fixture.
10. Implement `experiment import-run --dry-run` with planned rows, graph-link validation, artifact checks, and conflict reporting.
11. Implement transactional real import and rollback on any invalid observation, artifact, or graph link.
12. Implement import idempotency by source namespace/external run ID and export digest.
13. Implement CLI queries for specification, run, attempt, artifacts, and structured metrics.
14. Add tests for a fresh database, repeated identical import, conflicting external ID, partial-import rollback, missing graph experiment, path escape, digest mismatch, and actual read-only open.

**Exit criterion:** a user can initialize a project-local laboratory, dry-run and import one self-contained codesign-derived run export, link it to a graph experiment, query its structured observations, and reimport it idempotently.

## Phase 2: Native execution through runs, attempts, and the observation sink

**Status:** complete. The execute-mode laboratory assigns run/attempt/ledger identities, validates append-only observations, executes the in-process codesign reference runner with retry/cancellation/timeout handling, verifies project-local artifacts, and round-trips canonical exports through an empty database.

Detailed tasks:

1. Implement the laboratory service over the Phase 1 store with explicit read-only, read-write, and execute modes.
2. Implement core-assigned run IDs, attempt IDs, attempt indexes, ledger event sequences, and recorded timestamps.
3. Implement the internal `ObservationSink` with event, artifact, metric, trace, and terminal-summary validation.
4. Reshape the codesign prototype into an in-process reference runner; remove assumptions that conflict with the new contracts.
5. Preserve both scalar and object-valued codesign metrics through canonical `value_json`.
6. Write output artifacts beneath the project artifact root and verify digest/size before successful completion.
7. Implement launch failure, runner error, protocol-equivalent observation error, and artifact verification failure as terminal attempts.
8. Implement retry of failed/cancelled/abandoned attempts without mutating earlier attempts.
9. Implement run closure and successful-attempt selection rules.
10. Implement context cancellation and timeout behavior for in-process execution.
11. Implement `researchctl experiment run` through the laboratory rather than direct `experimentjs.RunFile` invocation.
12. Implement canonical `ExportRun` and prove that export → empty database import preserves the new contract.
13. Add concurrency tests for sequence allocation and competing attempt completion.
14. Add crash/failure-path tests ensuring no terminal attempt accepts later writes.

**Exit criterion:** one codesign-derived experiment executes natively through a run and attempt, records verified observations, retries safely after an injected failure, and round-trips through a canonical run export.

## Phase 3: Remodel RAG onto the shared kernel

**Status:** not started.

Detailed tasks:

1. Align the parent workspace Go version so cross-workspace integration tests run without `GOWORK=off` workarounds.
2. Decide the target ownership of corpus snapshots, chunk sets, retrieval indexes, embedding sets, representation sets, and evaluation datasets.
3. Define immutable manifest identities for every retained RAG catalog artifact.
4. Define a new RAG domain payload against `ExecutionIdentity`; do not copy database column layout into the core.
5. Implement a pure, versioned RAG canonicalizer.
6. Implement structural RAG validation separately from read-only artifact lineage validation.
7. Implement the remodelled RAG artifact catalog and lineage checks.
8. Implement a RAG runner through `ObservationSink`, including query traces, structured metrics, costs, and terminal summary.
9. Execute one TTC-style baseline and verify artifact lineage failure cases.
10. Add repeat-run tests proving same execution identity but distinct runs and attempts.
11. Replace or delete the prototype RAG run service, fingerprint code, and untracked laboratory façade where superseded.
12. Document any retained RAG-specific package boundaries and why they remain domain concerns.

**Exit criterion:** a remodelled RAG baseline is authored, validated, executed, exported, imported, and queried through the shared kernel with no RAG vocabulary in core ledger contracts.

## Phase 4: External runner framing, supervision, and security

**Status:** not started.

Detailed tasks:

1. Inspect devctl v2 handshake, request/response, stream, process, and cancellation implementation for reusable package boundaries.
2. Record the final transport decision: direct reuse, shared extraction, or compatible independent implementation.
3. Define JSON schemas and conformance fixtures for `lab.run.v1` requests and `lab.observations.v1` stream events.
4. Implement handshake timeout, capability validation, request correlation, stream ownership, frame-size bounds, and clean-stdout enforcement.
5. Translate producer events into core-assigned ledger sequences while retaining producer sequence/timestamp metadata.
6. Validate every artifact, metric, trace, and summary frame before persistence.
7. Implement process-group startup, deadline propagation, cancellation, graceful termination, forced kill, and wait/reap behavior.
8. Capture bounded stderr and process metadata as verified attempt artifacts.
9. Convert runner exit, malformed frames, missing terminal summary, timeout, and controller crash recovery into explicit terminal/abandoned attempts.
10. Add project configuration for runner executable allowlists, fixed arguments, permitted environment keys, working directory, and output root.
11. Implement secret redaction and environment identity capture without persisting credential values.
12. Add path traversal, symlink escape, oversized frame, stdout contamination, duplicate summary, out-of-order producer sequence, and cancellation-race tests.
13. Publish a tiny external reference runner and protocol conformance test suite.

**Exit criterion:** a standalone runner completes and fails under supervision with deterministic ledger outcomes, and the security/conformance suite rejects unsafe or malformed behavior.

## Phase 5: Coding-agent evaluation and append-only review

**Status:** partially evidenced, implementation not started. Two external experiments and one durable fixture already exist, but they are not yet represented through the kernel.

Detailed tasks:

1. Define versioned scenario, arm, prompt, intervention, model-request, fixture, rubric, acceptance, and isolation contracts.
2. Model baseline, skill-only, and skill-plus-diary as distinct execution identities; treat the diary as an intervention.
3. Implement clean-worktree and bounded-source preparation with immutable manifests and checksums.
4. Launch a fresh agent through the external runner and represent provider/model resolution or launch failure as attempts.
5. Capture native transcript, prompt, skill snapshot, environment facts, acceptance output, evaluator inputs, saved SQL, reports, and stderr as verified artifacts.
6. Run go-minitrace conversion and only saved report-bearing SQL queries.
7. Record objective acceptance results separately from evaluator interpretations.
8. Store scalar timing/scores and structured failure/category metrics without flattening them.
9. Emit candidate issue/recommendation records with stable subjects and evidence references.
10. Implement append-only reviews that accept, revise, reject, or supersede candidate interpretations.
11. Import the existing observed fixture and holdout documentation as test inputs where their retained artifacts are sufficient.
12. Run all three arms on one isolated holdout and render a reviewed promotion decision.
13. Export the completed experiment and verify idempotent import into a clean project.

**Exit criterion:** one controlled three-arm evaluation records retries and artifacts honestly, distinguishes measurements from candidate judgments, and ends with a traceable reviewed decision.

## Phase 6: Pure JavaScript authoring and privileged laboratory capability

**Status:** not started.

Detailed tasks:

1. Add pure `research.execution()` and artifact/measure builders to `require("researchctl")`.
2. Add typed domain-plan integration for the remodelled codesign, RAG, and agent-evaluation modules.
3. Ensure `.build()` separates canonical identity bytes from display name, provenance, and labels.
4. Add `require("researchctl/lab")` as a separate native module for open/persist/create-run/start-attempt/export/import/review operations.
5. Keep `projectio.LoadProjectJS` restricted to pure modules and add a regression test that privileged require fails there.
6. Enable the privileged module only in explicitly trusted CLI/REPL runtime factories.
7. Enforce project root, open mode, runner allowlist, and environment policy in every privileged JS operation.
8. Generate and golden-test separate TypeScript declarations for pure and privileged surfaces.
9. Add Go/JS canonical identity byte-parity tests for all three domains.
10. Add typed-wrapper misuse, mutation-after-build, cross-runtime object, and unauthorized-execution tests.
11. Document CLI-first execution as the default workflow and privileged JS as an explicit trusted automation API.

**Exit criterion:** pure project/spec loading cannot write or execute, while an explicitly privileged runtime can perform the same laboratory workflow as the CLI with byte-identical identities.

## Phase 7: Reports and workbench read models

**Status:** not started.

Detailed tasks:

1. Add read APIs with pagination for specifications, runs, attempts, events, artifacts, metrics, traces, summaries, links, candidates, and reviews.
2. Add graph experiment pages that join project-local run links without mutating the graph source.
3. Add specification identity inspection and canonical diff views.
4. Add run-group and attempt timelines that expose retries, launch failures, cancellation, and abandonment.
5. Add artifact verification, digest, size, media, and bounded-location views.
6. Add structured metric rendering for scalar, object, array, and unknown value kinds.
7. Add generic trace JSON views that never fail on unknown domains.
8. Add domain-enhanced RAG, codesign, and agent-evaluation panels only after generic views work.
9. Add comparison views that reject incompatible units/value kinds and explain why.
10. Add candidate/review queues and display current interpretation plus superseded review history.
11. Update report rendering to include selected immutable run evidence and reviewed interpretation.
12. Prove through filesystem and SQLite assertions that read-only workbench/report startup creates or changes no laboratory files.

**Exit criterion:** an operator can inspect and compare every implemented domain through generic views, understand attempt history and artifact trust, and use domain panels only as enhancements.

## Phase 8: Hard cutover, operations, and release readiness

**Status:** not started.

Detailed tasks:

1. Remove superseded codesign-only experiment command paths, legacy manifest bridge, and obsolete artifact layouts.
2. Remove superseded RAG specification/run services and untracked façade code; do not leave inactive compatibility shims.
3. Remove temporary adapters used only to characterize prototypes.
4. Add laboratory backup, restore, canonical export, import, and integrity-check commands.
5. Define retention and archival policy for large artifacts while preserving ledger identity and explicit missing/archived state.
6. Add migration dry-run, backup-before-migrate, rollback/recovery, and unsupported-version playbooks.
7. Add `researchctl lab doctor` checks for schema, triggers, foreign keys, broken links, missing artifacts, digest mismatches, orphan runs, and stale attempts.
8. Add canonicalization property/fuzz tests, import fuzz tests, SQLite concurrency tests, protocol conformance tests, and path-boundary security tests.
9. Run full unit, integration, end-to-end, race/static-analysis, and clean-worktree smoke suites.
10. Update README, embedded help, examples, intern guide, diary, changelog, and operational documentation to the final APIs.
11. Perform security review of executable selection, environment capture, secrets, artifact paths, workbench writes, and privileged Goja modules.
12. Decide whether multi-project federation or tamper-evident hash chaining deserves a new follow-up ticket rather than expanding v1.

**Exit criterion:** prototype paths are gone, operations and recovery are documented and tested, security review is complete, and the coherent laboratory workflow is the only supported execution path.

## Testing strategy

### Unit and property tests

- pure domain canonicalization and core envelope canonicalization;
- identity stability, conflict detection, numeric/Unicode/empty-value vectors, and fuzz properties;
- artifact ref, digest, tree-manifest, size, and path-boundary validation;
- scalar, object, array, and unknown structured metric values;
- core event sequence allocation versus producer sequence retention;
- run/attempt transition and retry rules;
- write-after-terminal and duplicate-summary rejection;
- versioned canonicalizer, validator, and runner selection;
- execution-spec and run-export schema validation;
- pure/privileged JS builder validation, parity, and capability denial.

### Database and import tests

- migrations from empty database and migration dry-run output;
- actual read-only/query-only open with no files or WAL state created;
- append-only triggers and service-level post-terminal checks;
- transactional rollback on partial import;
- identical-import idempotency and conflicting external-ID rejection;
- concurrent event allocation and attempt completion;
- duplicate specification reuse with canonical byte comparison;
- run/attempt pagination and joins;
- stable project/run link uniqueness and project-ID mismatch;
- stale/abandoned attempt recovery;
- backup, restore, and integrity checks.

### Prototype characterization and cutover tests

- codesign-derived fixture preserves representative scalar and map-valued observations in the new schema;
- remodelled RAG tests preserve lineage invariants without preserving prototype IDs or tables;
- old codesign-specific command/bridge paths are absent after cutover;
- superseded RAG services and façade paths are absent after cutover;
- unknown domain payload and structured metrics remain inspectable as JSON;
- no domain package is imported by the core contract or SQLite implementation.

### End-to-end tests

1. Offline walking skeleton: initialize, dry-run import, import, query, link, export, and idempotently reimport a codesign-derived run.
2. Native reference execution: fail one attempt, retry the same run, verify artifacts, export, and import into a clean project.
3. Remodelled RAG baseline: validate lineage, execute, preserve structured traces/metrics, and reject mismatched artifacts.
4. Agent skill experiment: run three arms, convert transcript, evaluate, review candidates, and render a decision.
5. Read-only workbench: open an existing database without migration, file creation, WAL creation, or writes.
6. External runner: validate success, launch failure, crash, cancellation, timeout, malformed frames, path escape, and duplicate summary.

### Acceptance matrix

| Requirement | Acceptance evidence |
| --- | --- |
| Same identity reuses specification | Two equivalent drafts persist the same canonical identity bytes and spec ID |
| Presentation does not change identity | Renaming or adding notes leaves spec ID unchanged |
| Runs and attempts differ | Two replicates have different run IDs; a retry adds an attempt under one run |
| Ledger authority is explicit | Core sequence/timestamps remain authoritative while producer metadata is retained |
| Evidence is append-only | SQL update/delete and post-terminal writes fail through tested application paths |
| Import is self-contained and idempotent | Empty DB import succeeds; identical reimport reuses; conflicting external ID fails |
| Structured metrics survive | Codesign-derived object metrics round-trip without flattening |
| Artifacts are verifiable | Digest, size, tree manifest, and path escape checks behave deterministically |
| Cross-domain core | Core tests use no RAG/codesign/agent-eval imports |
| RAG lineage remains a domain invariant | Mismatched chunk/index/evaluation refs fail remodelled validation |
| Agent reproducibility | Export identifies prompt, intervention, requested model, fixture, rubric, and observed environment |
| Human authority is explicit | Candidate interpretations do not become reviewed conclusions automatically |
| JS capability separation | Project loading cannot require `researchctl/lab`; trusted runtime can |
| Workbench extensibility | Unknown domains render generic data; known domains only enhance it |

## Operational workflows

### Author and validate a project

```bash
researchctl validate project.js --output json
researchctl status --project project.js --output yaml
researchctl apply project.js --dry-run --out generated --output json
researchctl apply project.js --out generated --output json
```

### Initialize and run an experiment

```bash
researchctl lab init --project project.js
researchctl experiment validate experiment.js --project project.js
researchctl experiment run experiment.js \
  --project project.js \
  --runner codesign-reference
```

### Import an externally executed run

```bash
researchctl experiment import-run \
  --project project.js \
  --experiment EXP-XWORKSPACE \
  --dry-run \
  runs/run-01J/run-export.yaml

researchctl experiment import-run \
  --project project.js \
  --experiment EXP-XWORKSPACE \
  runs/run-01J/run-export.yaml
```

### Render a report with run evidence

```bash
researchctl render R-SKILL --project project.js > report.md
```

## Risks and mitigations

### Domain leakage into the core

**Risk:** RAG artifact names or codesign backend assumptions enter generic tables/API.

**Mitigation:** core tests define synthetic domains; dependency checks forbid imports from domain packages; domain payload is versioned and opaque to the ledger.

### Fingerprint drift

**Risk:** normalization changes split previously identical specs or collide distinct specs.

**Mitigation:** version identity schemes and domain canonicalizers, preserve exact canonical bytes, compare on reuse, maintain cross-language test vectors, and never reinterpret a published scheme.

### Dependency and release coupling

**Risk:** researchctl imports every domain project and becomes difficult to release.

**Mitigation:** execution specs and run exports are stable data boundaries; external runners use versioned operations; in-process runners remain reference implementations rather than privileged domain dependencies.

### Unsafe runner execution

**Risk:** user-selected executable paths or untrusted JS launch arbitrary processes.

**Mitigation:** privileged-module separation, explicit executable/argument/environment allowlists, artifact-root path and symlink validation, structured framing, frame limits, process-group cancellation, secret redaction, and security tests in the runner phase rather than at the end.

### Project graph and ledger divergence

**Risk:** a run exists but is not linked to the intended experiment, or authored evidence points at the wrong run.

**Mitigation:** authored stable project ID, database project-ID metadata, import validation of project/experiment IDs and requested measures, explicit links, and doctor/workbench views for orphan runs and broken links.

### Overwriting historical evidence

**Risk:** corrected metrics or evaluator opinions replace original observations.

**Mitigation:** append-only observations and reviews; terminal attempt/run summaries are immutable; corrections append a new record that explicitly supersedes the earlier subject or review.

### Prototype overfitting

**Risk:** codesign or RAG prototype types become permanent generic contracts merely because they already exist.

**Mitigation:** treat prototypes as characterization fixtures, require synthetic-domain core tests, permit hard cutovers, and delete superseded bridges/services after each vertical slice.

### Local append-only is not tamper-proof

**Risk:** SQLite triggers prevent ordinary application updates but a database owner can modify the file or drop triggers.

**Mitigation:** state the threat model precisely, verify triggers and integrity through `lab doctor`, retain canonical run exports, and defer hash chaining/signatures to a separate requirement if tamper evidence becomes necessary.

### Artifact retention and disappearance

**Risk:** large transcripts, traces, or indexes are pruned while ledger rows still imply that evidence is locally available.

**Mitigation:** use explicit available/archived/missing verification state, retain digest and archival locator, make pruning an audited operation, and never silently delete the only verified copy.

### Workspace Go-version drift

**Risk:** parent `go.work` prevents package testing even when modules compile independently.

**Evidence:** the initial RAG package test failed because `go.work` declared Go 1.25 while workspace modules require 1.26.x; `GOWORK=off go test ./pkg/raglab/...` passed.

**Mitigation:** align workspace Go version before integrated tests and run module-isolated tests to separate workspace configuration from code failures.

## Alternatives considered

### Keep independent experiment systems

Rejected because every domain would continue to duplicate identity, run lifecycle, manifests, workbench views, and evidence linkage.

### Move all RAG functionality into researchctl

Rejected because RAG retrieval algorithms and artifact lineage are domain concerns. Only generic durability and authoring semantics belong in the core.

### Create a new laboratory repository

Viable, but not preferred initially. It would force researchctl to consume a second core for the graph/run join while duplicating CLI, JS provider, and workbench integration. Extraction can occur later if other non-researchctl consumers justify it.

### Store runs directly in project YAML/JavaScript

Rejected because run histories are append-heavy, machine-generated, and potentially large. Machine-editing project.js is unsafe, and immutable traces do not belong in a mutable planning graph.

### Use Go plugins for every domain

Rejected as the primary cross-repository boundary because build/platform constraints and dependency coupling are worse than a versioned manifest/process protocol. Compile-time adapters remain useful for bundled domains.

### Use only files, no SQLite ledger

Rejected because atomic event sequencing, attempt closure, append-only constraints, idempotent imports, queries, comparisons, and concurrent workbench access are significantly harder to guarantee over loose files. Canonical run exports remain portable artifacts, not the sole working store.

## Phase 0 questions resolved

1. Canonical identity uses RFC 8785/JCS behavior plus mandatory NFC, rejection of unpaired surrogates, and safe IEEE-754 integers; larger integers use decimal strings.
2. Researchctl directly reuses `devctl/pkg/protocol` v2 envelopes but owns lab payloads and its hardened supervisor.
3. Project schema v2 requires an authored ID matching `^PRJ-[A-Z0-9][A-Z0-9._-]{2,63}$`; the transition is a hard cutover.
4. Directory identity uses sorted regular-file entries in `researchctl-artifact-tree/v1`, with SHA-256 over JCS-canonical manifest bytes; v1 rejects symlinks.
5. Attempt environment requires OS and architecture and records available runtime/executable/container digests; paths are project-relative where possible.
6. Secret metadata records only allowlisted key name and presence, never value or a stable value hash.
7. Active controllers heartbeat at most every 15 seconds; an unrenewed 60-second lease makes a non-terminal attempt eligible for abandonment.
8. Measurement correction appends a metric with `supersedesOrdinal`; interpretive correction appends or supersedes a review.
9. V1 performs no automatic pruning. Explicit archival retains digest, manifest, and availability state; retention automation waits for Phase 8.
10. Deterministic schema, digest, acceptance-script, and protocol checks may feed run outcome. Model-generated labels, issue cards, relevance judgments, and recommendations remain candidates until reviewed.

The normative details and frozen digests are in `reference/02-phase-0-contract-freeze.md`.

## Intern reading order

1. Read this document through “Current-state architecture.”
2. Read researchctl `pkg/research/spec/types.go` to understand the mutable graph.
3. Read `pkg/gojamodules/researchctl/builders.go` to understand JS-to-Go builder wiring.
4. Read `pkg/research/filesystem/plan.go` and templates to understand generated project artifacts.
5. Read `cmd/researchctl/cmds/experiment.go`, `pkg/research/experimentrun/bridge.go`, `pkg/codesign/registry/types.go`, and `pkg/codesign/metrics/metrics.go` to see current coupling and structured metric evidence.
6. Read RAG `internal/experimentspec/specification.go` and `internal/services/experimentrun/service.go` for useful prototype invariants, not target APIs.
7. Read RAG `pkg/raglab/builder.go` and `catalog.go` for typed authoring and compatibility-validation patterns.
8. Read the uncommitted `pkg/raglab/laboratory.go` only as design evidence that may be deleted.
9. Review every Phase 0 decision and schema fixture before writing core types.
10. Implement the Phase 1 offline import walking skeleton before adding native or external execution.

## References

### researchctl

- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/spec/types.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/researchctl/builders.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/filesystem/plan.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/filesystem/templates.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/plugin/registry.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/cmds/experiment.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/experimentrun/bridge.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/doc/full-research-cycle-cli.md`

### rag-evaluation-system

- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/experimentspec/specification.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/services/experimentrun/service.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/db/migrations.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/types.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/builder.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/catalog.go`
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/raglab/laboratory.go` (uncommitted at investigation time)
- `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/ttmp/2026/07/14/RAGEVAL-RAG-DSL-001--typed-fluent-javascript-rag-laboratory-module/design-doc/01-typed-fluent-rag-module-design-and-implementation-guide.md`

### Related tickets

- `RESEARCHCTL-009` — JS-only codesign experiment authoring hard cutover.
- `RESEARCHCTL-010` — workbench example browser and path-backed experiment runner.
- `RAGEVAL-TTC-LAB-001` — immutable TTC baseline and experiment runs.
- `RAGEVAL-RAG-DSL-001` — typed fluent RAG module and laboratory façade.
