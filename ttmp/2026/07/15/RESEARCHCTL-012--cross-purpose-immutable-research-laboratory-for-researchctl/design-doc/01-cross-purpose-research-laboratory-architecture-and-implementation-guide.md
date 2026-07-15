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
      Note: Current codesign manifest-to-evidence patch planner to migrate behind an adapter
    - Path: repo://pkg/research/plugin/registry.go
      Note: Defines existing extension points and demonstrates the missing runner/domain boundary
    - Path: repo://pkg/research/spec/types.go
      Note: Defines the mutable research graph and current experiment-plan contract
    - Path: repo://ttmp/2026/07/15/RESEARCHCTL-012--cross-purpose-immutable-research-laboratory-for-researchctl/fixtures/agent-eval/rag-session-attribution-v1/fixture-manifest.yaml
      Note: Concrete Phase 0 agent-evaluation fixture for the proposed generic laboratory
ExternalSources: []
Summary: Architecture and phased implementation guide for turning researchctl into a domain-neutral research laboratory with immutable specifications, append-only runs, generic manifests, JavaScript authoring APIs, and adapters for codesign, RAG evaluation, and coding-agent skill experiments.
LastUpdated: 2026-07-15T13:40:00-04:00
WhatFor: Use this document to implement the shared research laboratory kernel in researchctl and migrate the codesign, RAG, and agent-evaluation experiment workflows onto it without leaking domain-specific concepts into the core.
WhenToUse: Read before changing researchctl experiment execution, moving immutable experiment code out of rag-evaluation-system, adding runner plugins, defining generic manifests, or exposing the laboratory through require("researchctl").
---



# Cross-purpose research laboratory architecture and implementation guide

## Executive summary

`researchctl` already models the intellectual structure of an investigation: goals, questions, hypotheses, work packages, experiments, sources, evidence, decisions, reports, review rules, and views. It also validates that graph, materializes deterministic project files, renders reports, exposes a JavaScript authoring API, and serves a browser workbench. Its experiment execution path, however, is specialized for CPU/GPU codesign. The `experiment run` command invokes the codesign JavaScript runner directly, and `experiment import-manifest` understands only a codesign run manifest and can only produce a dry-run patch plan.

`rag-evaluation-system` has independently developed the missing execution semantics: canonical immutable experiment specifications, content-derived identities, compatibility validation against immutable artifacts, distinct append-only runs, ordered events, immutable traces, and terminal summaries that cannot be replaced. Its typed RAG builder and laboratory façade make authoring pure and side effects explicit. These semantics are broadly useful, but their current implementation is coupled to RAG artifact types such as corpus snapshots, chunk sets, embedding sets, BM25 indexes, and evaluation datasets.

The proposed architecture moves the **generic experiment kernel** into `researchctl` while leaving domain vocabulary and execution in adapters. `researchctl` becomes the cross-purpose control plane and run ledger. Codesign, RAG evaluation, and coding-agent skill evaluation compile domain-specific plans into one generic immutable experiment specification and emit one generic run manifest. The mutable research graph remains distinct from the immutable run ledger. The graph records evolving questions, confidence, decisions, and reports; the ledger records exactly what was executed and observed.

The design has six principal components:

1. A generic, versioned experiment specification with canonical normalization and a stable fingerprint.
2. Generic artifact references and a domain adapter boundary for lineage and compatibility checks.
3. A SQLite-backed append-only ledger for specifications, runs, events, artifacts, metrics, traces, terminal summaries, and adjudications.
4. A generic manifest envelope that every runner can emit and `researchctl` can import.
5. A runner registry and external NDJSON protocol so domain executors do not become compile-time dependencies of the core CLI.
6. A JavaScript laboratory API exposed by `require("researchctl")`, while domain modules such as `require("rag")`, `require("codesign")`, and `require("agent-eval")` retain typed, ergonomic builders that compile into the generic specification.

The first delivery should not start by moving RAG code. It should first stabilize the generic contracts—identity, canonicalization, artifact references, ledger schema, manifest protocol, and adapter interfaces—because those contracts determine whether existing RAG and codesign evidence can be migrated without identity drift.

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

1. A codesign run manifest cannot represent a RAG run or an agent-evaluation run.
2. The current import bridge constructs `codesign_run_manifest` evidence directly, making the research graph depend on the producer's schema.
3. RAG's strong immutable-run semantics are unavailable to codesign and agent evaluation.
4. The researchctl workbench cannot display a common run timeline or compare metrics across domains.
5. An agent evaluator's findings have no first-class candidate/adjudicated distinction comparable to RAG's candidate versus human-approved relevance judgments.
6. The current CLI cannot delegate experiment execution to an external domain runner.

### Scope

This ticket defines the architecture and implementation sequence for a **domain-neutral laboratory kernel** in researchctl. It covers:

- generic specification and identity contracts;
- append-only persistence;
- artifact and compatibility interfaces;
- generic manifests;
- runner interfaces and process protocol;
- JavaScript APIs;
- integration with the existing research graph, renderer, and workbench;
- migration paths for codesign and RAG;
- a first agent/skill-evaluation adapter using go-minitrace and diaries;
- test, compatibility, and rollout strategy.

### Non-goals

The first version will not:

- move RAG retrieval algorithms into researchctl;
- move codesign simulation algorithms out of their current packages;
- make the research project graph immutable;
- require all artifacts to be stored inside the researchctl SQLite database;
- provide a distributed scheduler;
- treat evaluator-agent findings as accepted truth without adjudication;
- remove existing codesign commands before compatibility is proven;
- expose arbitrary host execution to untrusted JavaScript without an explicit runner policy.

## Terms and mental model

### Research graph

The research graph is the mutable description of what the team is trying to learn. It contains hypotheses, confidence, evidence links, decisions, and reports. These legitimately change as the investigation progresses.

### Experiment specification

An experiment specification is the canonical description of one intended experiment configuration. It names the domain, versioned domain contract, immutable inputs, configuration, metrics, factors, and provenance that affect interpretation. Equivalent normalized specifications reuse one immutable identity.

### Run

A run is one execution attempt of a specification. Starting the same specification twice creates two distinct run IDs. This is necessary for stochastic agents, repeated performance trials, environment failures, and controlled replications.

### Artifact

An artifact is immutable or versioned evidence referenced by URI and identity. The core records kind, identifier, content hash, schema, media type, and provenance. Domain adapters resolve and validate domain lineage.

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

These are generic execution invariants and should move into researchctl with minimal semantic change.

## 7. RAG typed builder and compatibility checks

`pkg/raglab/builder.go:19-35` creates a pure builder with defaults. Builder calls accumulate issues rather than performing persistence. It supports named reusable fragments (`builder.go:10-54`) and typed artifacts (`builder.go:56-87`). Validation checks required inputs, retrieval channels, result counts, representation identity, fusion policy, filters, and metrics (`builder.go:138` onward).

`pkg/raglab/catalog.go:19-28` hides database implementation behind `ArtifactCatalog`. `ValidateCompatibility` then proves that selected artifacts belong to the same immutable lineage (`catalog.go:34-68`). This split should be preserved: core structure and identity are generic, while domain adapters enforce domain lineage.

The newest `pkg/raglab/laboratory.go` makes side effects explicit. `OpenSQLite` deliberately does not run migrations (`laboratory.go:44-57`). `Persist` validates before writing and refuses writes in read-only mode (`laboratory.go:74-90`). `Start` reuses/persists the specification, creates a distinct run, and appends `submitted` (`laboratory.go:92-107`). The actual executor remains pending. At investigation time this file and its test are untracked in the RAG worktree; they are design evidence, not yet a stable public dependency.

## Gap analysis

| Capability | researchctl today | RAG today | Required shared platform |
| --- | --- | --- | --- |
| Research graph | Strong | Not primary | Keep in researchctl |
| JS project DSL | Strong | RAG-specific builder under development | Add generic lab API; retain domain DSLs |
| Immutable spec identity | No | Strong but RAG-specific | Generic, versioned normalizer and fingerprint |
| Append-only runs/events | No | Strong | Move generic semantics into researchctl |
| Artifact compatibility | Expected artifact names only | Strong RAG lineage checks | Generic catalog plus domain validators |
| Runner abstraction | Codesign direct call | Executor pending | In-process and external runners |
| Manifest | Codesign only | Internal run records | Generic envelope and domain payload |
| Evidence attachment | Dry-run codesign patch plan | Separate API/UI | Project-to-run links without source mutation |
| Human adjudication | Decisions/review rules | RAG candidate/frozen protocol | Generic candidate judgment/adjudication records |
| Workbench | Existing graph/workbench | RAG trace UI | Generic run views plus domain panels |
| Agent evaluation | Manual composition | Not supported | Agent adapter, go-minitrace, diary, tests |

## Proposed architecture

```mermaid
flowchart TD
    Project[ResearchProject graph] --> Link[Project experiment/run links]
    JS[require researchctl] --> Builder[Generic experiment builder]
    RAG[require rag] --> Builder
    Code[require codesign] --> Builder
    Agent[require agent-eval] --> Builder

    Builder --> Normalize[Domain adapter normalize and validate]
    Normalize --> Spec[Immutable experiment specification]
    Spec --> Lab[Laboratory]
    Lab --> Ledger[(SQLite append-only ledger)]
    Lab --> Runner[Runner registry]
    Runner --> InProc[In-process runner]
    Runner --> External[External NDJSON runner]

    External --> Manifest[Generic run manifest]
    InProc --> Manifest
    Manifest --> Ledger
    Ledger --> Evidence[Evidence projection]
    Evidence --> Link
    Ledger --> Workbench[Workbench and reports]
    Project --> Workbench
```

The architecture has four ownership boundaries:

1. The **research graph** explains why work is being done.
2. The **laboratory kernel** proves which specification was executed and preserves observations.
3. The **domain adapter/runner** understands domain configuration and execution.
4. The **evidence projection** links immutable run evidence back into the evolving research graph.

## Generic package layout

Create a new package family rather than overloading `pkg/research/experimentrun`:

```text
pkg/lab/
├── spec/
│   ├── types.go
│   ├── normalize.go
│   ├── fingerprint.go
│   └── validation.go
├── artifacts/
│   ├── refs.go
│   ├── catalog.go
│   └── validation.go
├── ledger/
│   ├── store.go
│   ├── sqlite.go
│   ├── events.go
│   ├── traces.go
│   ├── metrics.go
│   ├── summaries.go
│   └── adjudications.go
├── manifest/
│   ├── schema.go
│   ├── read.go
│   ├── write.go
│   └── import.go
├── runner/
│   ├── registry.go
│   ├── protocol.go
│   ├── external.go
│   └── inprocess.go
├── domain/
│   ├── adapter.go
│   └── registry.go
└── laboratory.go
```

Move the existing codesign evidence bridge to `pkg/adapters/codesign/researchbridge` or rename it to `pkg/research/evidenceimport/codesign`. The current package name must be freed so “experiment run” consistently means the durable run model.

## Generic specification contract

```go
type Specification struct {
    SchemaVersion       string            `json:"schema_version"`
    Domain              string            `json:"domain"`
    DomainSchemaVersion string            `json:"domain_schema_version"`
    Name                string            `json:"name"`
    Inputs              []artifacts.Ref   `json:"inputs"`
    Configuration       json.RawMessage   `json:"configuration"`
    Metrics             []MetricDefinition `json:"metrics"`
    Factors             map[string]any    `json:"factors,omitempty"`
    Provenance          Provenance        `json:"provenance"`
    Fingerprint         string            `json:"fingerprint"`
}

type Provenance struct {
    Sources   []string          `json:"sources,omitempty"`
    Fragments []string          `json:"fragments,omitempty"`
    Tags      map[string]string `json:"tags,omitempty"`
    Notes     []string          `json:"notes,omitempty"`
}
```

### Canonicalization rules

1. Schema and domain versions are required and included in the fingerprint.
2. Inputs are sorted by role, kind, and ID unless the domain marks order as semantically meaningful.
3. Maps are serialized with lexicographically sorted keys using one canonical JSON implementation.
4. Duplicate set-like values are removed; ordered values preserve order.
5. Empty optional fields normalize to omission, not a mixture of null, empty array, and empty object.
6. Domain configuration is normalized by the registered adapter before core canonicalization.
7. The persisted canonical JSON is compared whenever an existing fingerprint is reused. A mismatch is a fatal fingerprint conflict.
8. The normalization algorithm has its own version. Changing it requires a new schema/identity version.

### What belongs in the specification

Include values that change the meaning or reproducibility of the experiment:

- immutable input artifact identities;
- domain configuration;
- metric definitions and cutoffs;
- experimental arm and intervention policy;
- skill or code revision;
- model/provider/thinking configuration for agent experiments;
- deterministic seed when the experiment promises deterministic replay;
- runner contract version.

Do not include observations:

- run ID;
- wall-clock start and end;
- generated metrics;
- output artifact paths;
- failure text;
- reviewer judgments.

## Artifact model

```go
type Ref struct {
    Role          string            `json:"role"`
    Kind          string            `json:"kind"`
    ID            string            `json:"id"`
    ContentHash   string            `json:"content_hash,omitempty"`
    SchemaVersion string            `json:"schema_version,omitempty"`
    URI           string            `json:"uri,omitempty"`
    MediaType     string            `json:"media_type,omitempty"`
    Metadata      map[string]string `json:"metadata,omitempty"`
}
```

The core validates identity completeness and hash syntax. A domain adapter validates semantic lineage through an `ArtifactCatalog`:

```go
type Catalog interface {
    Lookup(context.Context, Ref) (Metadata, error)
}

type Adapter interface {
    Name() string
    SchemaVersion() string
    Normalize(context.Context, json.RawMessage) (json.RawMessage, error)
    ValidateSpecification(context.Context, spec.Specification) ValidationReport
    ValidateArtifacts(context.Context, spec.Specification, artifacts.Catalog) ValidationReport
}
```

Examples:

- RAG validates that a BM25 index and embedding set belong to the selected chunk set and that the evaluation dataset belongs to the selected corpus snapshot.
- Codesign validates that topology, workload, backend, and metric definitions are supported by the selected simulator contract.
- Agent evaluation validates that the scenario fixture, task prompt, skill snapshot, rubric, and repository base commit form one declared experiment arm.

## SQLite ledger

The ledger should be a separate concern from project-file materialization. The minimum schema is:

```sql
CREATE TABLE lab_specifications (
  id TEXT PRIMARY KEY,
  fingerprint TEXT NOT NULL,
  identity_scheme TEXT NOT NULL,
  schema_version TEXT NOT NULL,
  domain TEXT NOT NULL,
  domain_schema_version TEXT NOT NULL,
  name TEXT NOT NULL,
  canonical_spec_json TEXT NOT NULL,
  created_at TEXT NOT NULL,
  UNIQUE(domain, identity_scheme, fingerprint)
);

CREATE TABLE lab_runs (
  id TEXT PRIMARY KEY,
  specification_id TEXT NOT NULL REFERENCES lab_specifications(id),
  runner_name TEXT NOT NULL,
  runner_version TEXT,
  replicate_index INTEGER,
  created_at TEXT NOT NULL
);

CREATE TABLE lab_run_events (
  run_id TEXT NOT NULL REFERENCES lab_runs(id),
  sequence INTEGER NOT NULL,
  event_type TEXT NOT NULL,
  occurred_at TEXT NOT NULL,
  payload_json TEXT NOT NULL,
  PRIMARY KEY(run_id, sequence)
);

CREATE TABLE lab_run_artifacts (
  run_id TEXT NOT NULL REFERENCES lab_runs(id),
  ordinal INTEGER NOT NULL,
  role TEXT NOT NULL,
  kind TEXT NOT NULL,
  artifact_id TEXT,
  uri TEXT NOT NULL,
  content_hash TEXT,
  schema_version TEXT,
  media_type TEXT,
  metadata_json TEXT NOT NULL,
  PRIMARY KEY(run_id, ordinal)
);

CREATE TABLE lab_run_metrics (
  run_id TEXT NOT NULL REFERENCES lab_runs(id),
  ordinal INTEGER NOT NULL,
  name TEXT NOT NULL,
  scope TEXT,
  numeric_value REAL,
  text_value TEXT,
  unit TEXT,
  metadata_json TEXT NOT NULL,
  PRIMARY KEY(run_id, ordinal)
);

CREATE TABLE lab_run_traces (
  run_id TEXT NOT NULL REFERENCES lab_runs(id),
  trace_kind TEXT NOT NULL,
  ordinal INTEGER NOT NULL,
  trace_json TEXT NOT NULL,
  PRIMARY KEY(run_id, trace_kind, ordinal)
);

CREATE TABLE lab_terminal_summaries (
  run_id TEXT PRIMARY KEY REFERENCES lab_runs(id),
  status TEXT NOT NULL CHECK(status IN ('succeeded','failed','cancelled')),
  summary_json TEXT NOT NULL,
  finished_at TEXT NOT NULL
);

CREATE TABLE lab_adjudications (
  id TEXT PRIMARY KEY,
  run_id TEXT NOT NULL REFERENCES lab_runs(id),
  subject_kind TEXT NOT NULL,
  subject_id TEXT NOT NULL,
  decision TEXT NOT NULL CHECK(decision IN ('accepted','revised','rejected')),
  reviewer TEXT,
  evidence_json TEXT NOT NULL,
  created_at TEXT NOT NULL
);
```

Add triggers that reject updates and deletes of specifications, runs, events, artifacts, traces, terminal summaries, and adjudications. Metrics should also be append-only; corrections create a new metric record or adjudication rather than rewriting history.

### Run lifecycle

```mermaid
stateDiagram-v2
    [*] --> Created
    Created --> Submitted: start
    Submitted --> Running: runner_started
    Running --> Running: event/artifact/metric/trace
    Running --> Succeeded: terminal summary
    Running --> Failed: terminal summary
    Running --> Cancelled: terminal summary
    Succeeded --> Adjudicated: human review
    Failed --> Adjudicated: human review
    Cancelled --> Adjudicated: human review
```

Current state is derived from ordered events and terminal summary existence. Do not repeatedly mutate a `status` column as the authority.

## Laboratory API

```go
type OpenOptions struct {
    Database       string
    AllowWrites    bool
    AllowExecution bool
}

type Laboratory struct {
    specs     SpecificationStore
    runs      RunStore
    artifacts artifacts.Catalog
    domains   *domain.Registry
    runners   *runner.Registry
}

func OpenSQLite(OpenOptions) (*Laboratory, error)
func (l *Laboratory) Validate(context.Context, spec.Specification) ValidationReport
func (l *Laboratory) Persist(context.Context, spec.Specification) (PersistResult, error)
func (l *Laboratory) Start(context.Context, spec.Specification, StartOptions) (*Run, error)
func (l *Laboratory) ImportManifest(context.Context, manifest.Manifest) (*Run, error)
func (l *Laboratory) Complete(context.Context, runID string, TerminalSummary) error
func (l *Laboratory) Adjudicate(context.Context, Adjudication) error
```

Opening an existing laboratory should not run migrations implicitly. Schema creation and migration use explicit CLI commands:

```bash
researchctl lab init --db research/lab.sqlite
researchctl lab migrate --db research/lab.sqlite --dry-run
researchctl lab migrate --db research/lab.sqlite
```

Read-only workbench and report commands must be able to open the database without mutation.

## Generic run manifest

All runners emit one envelope. Domain-specific details live under `domainPayload` and domain-specific trace records.

```yaml
schemaVersion: researchctl-run-manifest/v1
runId: run-01J...
specification:
  id: spec-...
  fingerprint: sha256:...
  domain: agent-eval
  domainSchemaVersion: agent-eval/v1
runner:
  name: pi-agent-eval
  version: git:abc123
status: succeeded
startedAt: 2026-07-15T14:00:00Z
finishedAt: 2026-07-15T14:32:00Z
artifacts:
  - role: native-transcript
    kind: pi-session-jsonl
    uri: runs/run-01J/session.jsonl
    contentHash: sha256:...
  - role: normalized-transcript
    kind: minitrace-archive
    uri: runs/run-01J/minitrace/
  - role: diary
    kind: markdown
    uri: runs/run-01J/diary.md
metrics:
  - name: acceptance_score
    numericValue: 1
    unit: ratio
  - name: tool_failures
    numericValue: 3
    unit: count
terminalSummary:
  outcome: passed
  notes: "Exact PR session identified with turn evidence."
domainPayload: {}
```

`researchctl experiment import-manifest` should become domain-neutral. The importer validates the envelope, checks the specification and artifact identities, writes ledger rows transactionally, and creates a project/run link. It should preserve `--dry-run`, but real import must be implemented.

## Project graph integration

Do not mutate authored `project.js` when a run completes. JavaScript source is not a safe machine-edit target, and the current import command is dry-run-only for good reason.

Instead add project/run links to the laboratory database:

```sql
CREATE TABLE project_experiment_runs (
  project_identity TEXT NOT NULL,
  experiment_id TEXT NOT NULL,
  run_id TEXT NOT NULL REFERENCES lab_runs(id),
  relation TEXT NOT NULL DEFAULT 'evidence',
  created_at TEXT NOT NULL,
  PRIMARY KEY(project_identity, experiment_id, run_id, relation)
);
```

The project graph loader remains authoritative for goals and hypotheses. Renderer and workbench join the graph with linked immutable runs. A user can later promote a run into an authored `EvidenceSpec` or decision when interpretation is stable.

Proposed commands:

```bash
researchctl experiment attach-run \
  --project project.js \
  --experiment EXP-XWORKSPACE \
  --run run-01J...

researchctl render R-SKILL \
  --project project.js \
  --lab research/lab.sqlite
```

## Runner architecture

### In-process runner

Keep an in-process adapter for current codesign compatibility. It wraps `experimentjs.RunFile`, converts its output into the generic manifest, and appends events through the laboratory.

### External runner

RAG and agent-evaluation executors should not become core CLI dependencies. Use an NDJSON stdio protocol:

```json
{"type":"handshake","protocol":"researchctl-runner/v1","runner":"agent-eval","version":"git:abc"}
{"type":"request","id":"req-1","operation":"start","runId":"run-01J","specification":{}}
{"type":"event","runId":"run-01J","sequence":1,"kind":"worker_started","payload":{}}
{"type":"artifact","runId":"run-01J","role":"transcript","uri":"runs/run-01J/session.jsonl","contentHash":"sha256:..."}
{"type":"metric","runId":"run-01J","name":"acceptance_score","numericValue":1,"unit":"ratio"}
{"type":"summary","runId":"run-01J","status":"succeeded","payload":{}}
```

The process runner enforces:

- one handshake before requests;
- exact run ID matching;
- monotonically increasing sequence numbers;
- bounded frame sizes;
- no stdout contamination;
- cancellation through context and process termination;
- stderr capture as an artifact;
- terminal summary exactly once.

A future implementation can reuse the devctl protocol if it provides the same lifecycle and artifact semantics. Do not invent a second incompatible protocol without comparing them explicitly.

## Domain adapter contracts

```go
type Adapter interface {
    Name() string
    SchemaVersion() string
    Normalize(context.Context, json.RawMessage) (json.RawMessage, error)
    ValidateSpecification(context.Context, spec.Specification) ValidationReport
    ValidateArtifacts(context.Context, spec.Specification, artifacts.Catalog) ValidationReport
}

type ExperimentRunner interface {
    Name() string
    Domains() []string
    Start(context.Context, RunRequest, EventSink) (manifest.Manifest, error)
}
```

The existing plugin registry should either grow dedicated domain/runner registries or the laboratory should own them. Do not add runners to `pkg/research/plugin.Registry` merely because it is named “plugin”; its current responsibilities are rendering and graph review, not execution security.

## JavaScript API

Extend `require("researchctl")` with generic experiment and laboratory builders while preserving the current project builder.

```js
const research = require("researchctl");

const spec = research.experiment("Cross-workspace session discovery")
  .domain("agent-eval", "agent-eval/v1")
  .input("scenario", research.artifact("scenario", "sha256:..."))
  .input("skill", research.artifact("skillSnapshot", "git:064f187"))
  .input("rubric", research.artifact("rubric", "sha256:..."))
  .factor("arm", "skill-diary")
  .factor("model", "gpt-5.6-terra")
  .metric("acceptance_score", m => m.unit("ratio").required())
  .metric("tool_failures", m => m.unit("count").required())
  .provenance(p => p.source("evals/project.js").tag("scenario", "cross-workspace"))
  .build();

const lab = research.lab({
  database: "research/lab.sqlite",
  allowWrites: true,
  allowExecution: true,
});

const validation = lab.validate(spec);
if (!validation.ok) throw new Error(JSON.stringify(validation.issues));

const persisted = lab.persist(spec);
const run = lab.start(spec, { runner: "agent-eval", replicate: 1 });
```

### JavaScript safety and representation

- Builders remain pure Go-backed references hidden behind typed wrappers.
- `.build()` returns an immutable specification wrapper.
- `lab` methods are the only side-effecting operations.
- Opening a lab defaults to read-only and execution-disabled.
- Domain modules return a typed domain plan that the generic builder accepts; they do not expose arbitrary JSON as the primary path.
- TypeScript declarations are generated and checked for parity with runtime exports.

## Domain integration 1: codesign

The existing codesign JS runner becomes the first compatibility adapter:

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

const spec = research.experiment("Offload break-even")
  .domain(plan)
  .metric("latency_p95", m => m.unit("ns").required())
  .build();
```

Migration steps:

1. Wrap `experimentjs.RunFile` in `codesign.AdapterRunner`.
2. Convert existing `RunManifest` into the generic manifest envelope.
3. Preserve current artifact layout during the compatibility period.
4. Make `researchctl experiment run` select the codesign adapter when the input exports a codesign domain plan.
5. Move `PlanManifestImport` to a codesign adapter package and test generic import parity.
6. Deprecate codesign-only flags only after generic runner parity.

## Domain integration 2: RAG

RAG retains its typed builder:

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

const spec = research.experiment("TTC hybrid retrieval")
  .domain(ragPlan)
  .build();
```

Migration steps:

1. Freeze and test the current RAG canonical specification/fingerprint behavior.
2. Add a RAG adapter that normalizes the existing domain plan and validates artifact lineage against the RAG catalog.
3. Import existing specifications/runs through a versioned migration preserving legacy IDs as external identities.
4. Keep RAG artifact tables and retrieval executor in `rag-evaluation-system`.
5. Replace RAG's internal run service only after generic ledger parity tests pass.
6. Commit or supersede the currently untracked `pkg/raglab/laboratory.go`; do not depend on an untracked file from researchctl.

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

const spec = research.experiment("go-minitrace skill evaluation")
  .domain(scenario)
  .metric("acceptance_score", m => m.unit("ratio").required())
  .metric("tool_failures", m => m.unit("count").required())
  .metric("time_to_first_query", m => m.unit("seconds"))
  .build();
```

The runner produces:

```text
runs/<run-id>/
├── manifest.yaml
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
- adjudication queue;
- project evidence attachment.

Domain panels:

- RAG rankings, query traces, relevance judgments, and metric cutoffs;
- codesign latency/device charts and simulator events;
- agent transcript, tool failures, diary checkpoints, acceptance output, and issue cards.

The generic server must render unknown domain payloads as structured JSON rather than failing. Domain panels enhance known payloads but are not required to inspect a run.

## Decision records

### Decision: researchctl owns the generic laboratory kernel

- **Context:** researchctl already owns the research graph, JS authoring, validation, rendering, deterministic workspace generation, and workbench.
- **Options considered:** keep separate ledgers in every domain; create a new repository; put the generic ledger in researchctl.
- **Decision:** implement the generic laboratory kernel in researchctl.
- **Rationale:** this places execution evidence beside the graph that interprets it and reuses existing UI/reporting surfaces.
- **Consequences:** researchctl gains a SQLite subsystem and runner security boundary; domain projects import stable generic packages or communicate by manifest/protocol.
- **Status:** proposed.

### Decision: keep the research graph mutable and the run ledger append-only

- **Context:** hypotheses and decisions evolve, while executed evidence must not change.
- **Options considered:** make the whole project immutable; store runs directly in project files; separate graph and ledger.
- **Decision:** separate mutable graph from append-only ledger and link them by project/experiment/run records.
- **Rationale:** this preserves honest run history without preventing research interpretation from evolving.
- **Consequences:** renderer/workbench must join two sources; authored project.js never needs machine mutation after a run.
- **Status:** proposed.

### Decision: domain DSLs compile into one generic specification

- **Context:** a fully generic DSL would lose RAG/codesign type safety; putting RAG concepts in the core would make it non-generic.
- **Options considered:** one untyped JSON DSL; one core DSL containing every domain; typed domain builders compiling to a generic envelope.
- **Decision:** keep domain builders and compile their immutable output into the generic specification.
- **Rationale:** authors retain domain vocabulary while the ledger receives one stable contract.
- **Consequences:** adapters must maintain JS/Go parity and version their normalized domain payloads.
- **Status:** proposed.

### Decision: use generic manifests as the primary cross-repository boundary

- **Context:** importing every domain runner creates dependency cycles and release coupling.
- **Options considered:** compile all domains into researchctl; Go plugins; manifests plus external runner protocol.
- **Decision:** manifests are required; external NDJSON runners are the default cross-repository execution path; in-process runners are compatibility optimizations.
- **Rationale:** a versioned data contract is easier to test, archive, and migrate than a shared process image.
- **Consequences:** protocol conformance and schema migration tests become release-critical.
- **Status:** proposed.

### Decision: opening a laboratory never performs implicit migrations

- **Context:** read-only commands and workbench sessions must not alter evidence stores.
- **Options considered:** auto-migrate on open; explicit init/migrate commands.
- **Decision:** migrations are explicit and support dry-run.
- **Rationale:** this matches the RAG laboratory's safety boundary and makes operational changes reviewable.
- **Consequences:** users must run migration commands during upgrades; errors must clearly name required migration versions.
- **Status:** proposed.

### Decision: automated judgments require adjudication

- **Context:** RAG relevance labels and agent-evaluator issue cards can be plausible but wrong.
- **Options considered:** trust evaluator output; store only human judgments; store candidates and append adjudications.
- **Decision:** preserve candidate output and append human adjudication.
- **Rationale:** this keeps automation useful without allowing it to redefine truth silently.
- **Consequences:** the workbench needs an adjudication queue and reports must distinguish candidate from accepted results.
- **Status:** proposed.

## Implementation plan

## Phase 0: Contract freeze and migration fixtures

1. Capture golden canonical RAG specifications, fingerprints, runs, events, traces, and summaries.
2. Capture codesign run manifests and experiment artifacts from existing fixtures.
3. Define one agent-evaluation fixture with baseline/skill/diary artifacts.
4. Add a design-level schema fixture for `researchctl-run-manifest/v1`.
5. Document identity and canonicalization rules before moving code.

**Primary files:**

- researchctl `pkg/codesign/artifacts/manifest.go`
- researchctl `pkg/research/experimentrun/bridge.go`
- RAG `internal/experimentspec/specification.go`
- RAG `internal/services/experimentrun/service.go`
- RAG `internal/db/migrations.go`

**Exit criterion:** golden fixtures detect any accidental identity or manifest drift.

## Phase 1: Generic specification and artifacts packages

1. Add `pkg/lab/spec` and `pkg/lab/artifacts`.
2. Implement canonical JSON, normalization, fingerprint conflict detection, and validation issues.
3. Add domain and identity-scheme versions.
4. Add adapter interfaces and a registry.
5. Test deterministic fingerprinting across map order, omitted fields, and repeated builds.

**Exit criterion:** a synthetic codesign, RAG, and agent spec can normalize and fingerprint without domain packages imported into core.

## Phase 2: SQLite append-only ledger

1. Add explicit migrations and `researchctl lab init/migrate` commands.
2. Implement immutable specification persistence and reuse.
3. Implement distinct runs and ordered events.
4. Implement artifacts, metrics, traces, terminal summaries, and adjudications.
5. Add triggers rejecting updates/deletes and post-terminal writes.
6. Add read APIs and pagination.

**Exit criterion:** concurrency and immutability tests pass; start twice yields distinct runs; terminal summary is write-once.

## Phase 3: Generic manifest and import

1. Add schema, reader, writer, validator, and canonical serializer.
2. Add import dry-run and transactional real import.
3. Add project/experiment/run link persistence.
4. Update renderer to project linked run evidence without mutating project.js.
5. Preserve the current codesign patch-plan output as a compatibility view.

**Exit criterion:** one generic importer accepts fixtures from all three domains.

## Phase 4: Laboratory and JavaScript API

1. Add `Laboratory`, explicit open modes, and runner/domain registries.
2. Expose `research.experiment`, `research.artifact`, and `research.lab`.
3. Implement hidden typed references and immutable `.build()` outputs.
4. Generate TypeScript declarations and parity tests.
5. Add JS integration tests for validate/persist/start/read-only rejection.

**Exit criterion:** equivalent Go and JS builders serialize to identical canonical specs.

## Phase 5: Codesign adapter migration

1. Wrap current JavaScript experiment runner.
2. Emit generic manifests while preserving legacy artifacts.
3. Move codesign-specific import logic out of the generic package.
4. Run existing experiments and compare metrics/artifacts byte-for-byte where appropriate.
5. Keep legacy CLI aliases during one release window.

**Exit criterion:** full CLI tutorial works through generic laboratory APIs with no loss of codesign evidence.

## Phase 6: RAG adapter migration

1. Implement RAG domain plan serialization and adapter validation.
2. Implement an artifact catalog backed by the existing RAG database.
3. Import legacy specs/runs preserving external identities and canonical payloads.
4. Switch new RAG runs to the generic ledger behind a feature flag.
5. Compare existing API/UI outputs and query traces.
6. Remove the duplicate internal run service only after parity.

**Exit criterion:** the existing TTC immutable baseline is readable and comparable through researchctl without result drift.

## Phase 7: Agent/skill-evaluation adapter

1. Define scenario, agent, arm, diary, intervention, and rubric contracts.
2. Implement clean-worktree preparation and fresh-agent launch.
3. Capture native transcript, tests, diary, environment, and skill snapshot.
4. Convert transcript with go-minitrace and run saved SQL evaluation queries.
5. Produce candidate issue cards and human adjudication packet.
6. Add baseline/skill/skill-plus-diary comparison report.

**Exit criterion:** one holdout scenario runs all arms and produces linked immutable evidence and an adjudicated promotion decision.

## Phase 8: Workbench and operational hardening

1. Add generic specification/run/event/artifact/metric views.
2. Add domain panel registration.
3. Add cancellation, timeout, log capture, and protocol diagnostics.
4. Add backup/export/import and schema migration playbooks.
5. Add security review for runner executable/path boundaries.

**Exit criterion:** an operator can inspect and compare codesign, RAG, and agent runs in one workbench.

## Testing strategy

### Unit tests

- canonical JSON and normalization;
- fingerprint stability and conflict detection;
- artifact ref validation;
- event sequence allocation;
- write-after-terminal rejection;
- terminal-summary uniqueness;
- domain registry and runner selection;
- manifest validation;
- JS builder validation and typed-ref misuse.

### Database tests

- migrations from empty database;
- migration dry-run output;
- append-only triggers;
- transaction rollback on partial import;
- concurrent event append behavior;
- duplicate specification reuse;
- run pagination and joins;
- project/run link uniqueness.

### Compatibility tests

- legacy codesign manifest to generic manifest;
- legacy RAG spec/run import with identity mapping;
- existing researchctl project validation/rendering unchanged;
- existing `researchctl experiment run` compatibility alias;
- unknown domain payload remains inspectable as JSON.

### End-to-end tests

1. Codesign offload tutorial: validate, run, import, render.
2. TTC RAG baseline: validate lineage, persist, start, execute, compare metrics.
3. Agent skill experiment: run three arms, convert transcript, evaluate, adjudicate, render decision.
4. Read-only workbench: open database without migration or writes.
5. External runner cancellation and malformed-frame rejection.

### Acceptance matrix

| Requirement | Acceptance evidence |
| --- | --- |
| Same spec reuses identity | Two persists return same spec ID and canonical JSON |
| Runs remain distinct | Two starts return different run IDs |
| Evidence is append-only | SQL update/delete and post-terminal writes fail |
| Cross-domain core | Core tests use no RAG/codesign imports |
| RAG lineage preserved | Mismatched chunk/index/evaluation refs fail validation |
| Codesign parity | Existing tutorial metrics match |
| Agent reproducibility | Manifest includes prompt, skill, model, fixture, rubric identities |
| Human authority | Candidate issues do not count as accepted until adjudicated |
| JS parity | Go and JS produce byte-identical canonical spec |
| Workbench extensibility | Unknown domain shows generic views; known domain enhances them |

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
researchctl lab init --db research/lab.sqlite
researchctl experiment validate experiment.js --lab research/lab.sqlite
researchctl experiment run experiment.js \
  --lab research/lab.sqlite \
  --runner codesign
```

### Import an externally executed run

```bash
researchctl experiment import-manifest \
  --lab research/lab.sqlite \
  --project project.js \
  --dry-run \
  runs/run-01J/manifest.yaml

researchctl experiment import-manifest \
  --lab research/lab.sqlite \
  --project project.js \
  runs/run-01J/manifest.yaml
```

### Render a report with run evidence

```bash
researchctl render R-SKILL \
  --project project.js \
  --lab research/lab.sqlite \
  > report.md
```

## Risks and mitigations

### Domain leakage into the core

**Risk:** RAG artifact names or codesign backend assumptions enter generic tables/API.

**Mitigation:** core tests define synthetic domains; dependency checks forbid imports from domain packages; domain payload is versioned and opaque to the ledger.

### Fingerprint drift

**Risk:** normalization changes split previously identical specs or collide distinct specs.

**Mitigation:** version identity schemes, preserve canonical JSON, compare on reuse, maintain golden fixtures, and import legacy IDs as explicit external identities.

### Dependency and release coupling

**Risk:** researchctl imports every domain project and becomes difficult to release.

**Mitigation:** generic manifests and external runners are the stable boundary; in-process runners are optional.

### Unsafe runner execution

**Risk:** user-selected executable paths or untrusted JS launch arbitrary processes.

**Mitigation:** explicit allowlist/configuration, local-file path boundary validation, read-only defaults, structured protocol, context cancellation, and security review.

### Project graph and ledger divergence

**Risk:** a run exists but is not linked to the intended experiment, or authored evidence points at the wrong run.

**Mitigation:** import validates experiment IDs and expected metrics; project/run links are explicit; workbench exposes orphan runs and broken links.

### Overwriting historical evidence

**Risk:** corrected metrics or evaluator opinions replace original observations.

**Mitigation:** append-only records and adjudications; terminal summaries are immutable; corrections cite superseded records.

### Uncommitted RAG API dependency

**Risk:** implementation depends on `pkg/raglab/laboratory.go` before it is committed/stable.

**Mitigation:** treat it as a design reference; port generic contracts from committed services and tests; stabilize the RAG façade separately.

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

Rejected because atomic event sequencing, append-only constraints, queries, comparisons, and concurrent workbench access are significantly harder to guarantee over loose files. Manifests remain portable exports, not the sole working store.

## Open questions

1. Should the generic core own fingerprint calculation, or should each domain provide a versioned identity scheme? The migration design must preserve existing RAG identities while giving new domains consistent rules.
2. Should the external runner protocol reuse devctl stdio v2 exactly, or define a narrower researchctl-runner protocol? Compare lifecycle, cancellation, and artifact semantics before choosing.
3. How should secrets and environment variables be represented so that reproducibility metadata is useful without storing credentials?
4. Should project/run links live in the main laboratory database or a project-local overlay database?
5. What is the retention policy for large transcript and trace artifacts? The ledger should store URIs/hashes, but operators need pruning and archival rules.
6. Should metric corrections be new metric rows, adjudications, or both?
7. How many releases should preserve legacy codesign CLI behavior?
8. Is a new generic module name (`require("researchctl/lab")`) clearer than adding top-level exports to `require("researchctl")`?
9. How should runner images/environment identities be normalized across local processes, containers, and remote execution?
10. Which candidate judgments require human adjudication by default, and which deterministic validations may be accepted automatically?

## Intern reading order

1. Read this document through “Current-state architecture.”
2. Read researchctl `pkg/research/spec/types.go` to understand the mutable graph.
3. Read `pkg/gojamodules/researchctl/builders.go` to understand JS-to-Go builder wiring.
4. Read `pkg/research/filesystem/plan.go` and templates to understand generated project artifacts.
5. Read `cmd/researchctl/cmds/experiment.go` and `pkg/research/experimentrun/bridge.go` to see the current codesign coupling.
6. Read RAG `internal/experimentspec/specification.go` and `internal/services/experimentrun/service.go` for canonical specs and append-only runs.
7. Read RAG `pkg/raglab/builder.go` and `catalog.go` for typed authoring and compatibility validation.
8. Read the uncommitted `pkg/raglab/laboratory.go` only as a proposed façade.
9. Implement Phase 0 fixtures before writing new core types.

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
