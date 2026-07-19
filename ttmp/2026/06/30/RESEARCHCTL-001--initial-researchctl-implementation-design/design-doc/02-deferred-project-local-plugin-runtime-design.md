---
Title: Deferred Project-Local Plugin Runtime Design
Ticket: RESEARCHCTL-001
Status: active
Topics:
    - researchctl
    - go-go-goja
    - glazed
    - jsverbs
    - architecture
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ../../../../../../../../../../code/wesen/go-go-golems/devctl/docs/plugin-authoring.md
      Note: |-
        Reference protocol for NDJSON stdio plugin authoring.
        Reference NDJSON stdio plugin authoring rules
    - Path: ../../../../../../../../../../code/wesen/go-go-golems/devctl/pkg/protocol/types.go
      Note: |-
        Reference frame, handshake, request, response, event, capability, and command shapes.
        Reference protocol frame shapes
    - Path: ../../../../../../../../../../code/wesen/go-go-golems/devctl/pkg/runtime/client.go
      Note: |-
        Reference client runtime for request/response routing and stream events.
        Reference runtime request/response routing
    - Path: pkg/research/validate/structural.go
      Note: |-
        Current validation behavior that must remain plugin-tolerant until runtime support exists.
        Prepared unknown review rule types for future plugin capability resolution
ExternalSources: []
Summary: Later design for project-local researchctl plugins using an NDJSON stdio protocol while keeping the current core plugin-tolerant.
LastUpdated: 2026-06-30T12:45:00-07:00
WhatFor: Preserve the deferred plugin runtime design without blocking Phase 3 through Phase 7 implementation.
WhenToUse: Read before implementing project-local plugins, dynamic project commands, plugin-backed review rules, or plugin-backed source/evidence importers.
---


# Deferred Project-Local Plugin Runtime Design

## Executive Summary

`researchctl` should eventually allow each created research project to carry its own plugins. These plugins should be ordinary executable scripts or binaries that communicate with `researchctl` through newline-delimited JSON over stdio. The model should follow the proven `devctl` pattern: project configuration declares plugins, each plugin sends an initial handshake, stdout is protocol-only, stderr is for human logs, and the host sends typed requests for declared operations.

This feature should not be implemented in the initial core phases. The current work should only prepare for it by keeping the IR extensible, keeping validation results protocol-friendly, treating unknown review rule types as non-fatal until plugins are available, and preserving clean package boundaries. The first implementation must remain useful without plugins.

The future plugin runtime should make project-local extensions possible without giving plugins direct authority over core state. Plugins should propose graph patches, validation issues, imported sources, imported evidence, report blocks, view renderings, and dynamic commands. `researchctl` should remain responsible for validation, conflict detection, dry-run output, safe writes, and final filesystem changes.

## Problem Statement

The initial `researchctl` core can validate and render generic research graphs. Real research projects will need domain-specific behavior. A CPU/GPU codesign project may need source importers for vendor architecture notes, evidence importers for benchmark output, review rules for calibration completeness, and report blocks for hardware capability matrices. A biomedical literature project, compiler project, or robotics project would need different importers and review gates.

Hard-coding these behaviors into the core would make `researchctl` too large and too domain-specific. Requiring all extensions to be compiled Go packages would also make project-local experimentation slow. The right extension point is a project-local plugin protocol. A project should be able to version its scripts with its research files and declare exactly which operations those scripts provide.

The design challenge is to add this extensibility without weakening the core invariants:

- core validation must work without plugins;
- plugins must not write arbitrary project files behind `researchctl`'s back;
- dry-run behavior must remain reliable;
- plugin failures must be isolated and actionable;
- stdout protocol contamination must be detected clearly;
- future plugin-backed rules must not make current projects invalid before the runtime exists.

## Reference Pattern from devctl

The `devctl` repository provides the reference pattern. Its plugin authoring guide states three non-negotiable rules:

- stdout is protocol only;
- stderr is for human logs and progress;
- the first stdout frame must be a handshake.

The protocol uses four frame types:

```go
type FrameType string

const (
    FrameHandshake FrameType = "handshake"
    FrameRequest   FrameType = "request"
    FrameResponse  FrameType = "response"
    FrameEvent     FrameType = "event"
)
```

A plugin declares capabilities in its handshake. The host only calls operations declared in `capabilities.ops`. Requests carry a request ID, operation name, context, and JSON input. Responses carry the same request ID, success state, output, warnings, notes, or structured error. Events can be routed by stream ID for long-running work.

`researchctl` should not copy `devctl` blindly. It should copy the protocol discipline and adapt operation names and payloads to research graph semantics.

## Proposed Architecture

The future plugin runtime should add one layer outside the core packages:

```mermaid
flowchart TD
  CORE["researchctl core\nIR, graph, validation, writers, renderers"]
  CLI["Glazed CLI"]
  PM["Plugin manager"]
  P1["Project plugin process\nPython / Node / Bash / Go"]
  CFG["researchctl.plugins.yaml"]
  PROJ["Research project files"]

  CLI --> CORE
  CLI --> PM
  PM --> CFG
  PM <--> P1
  P1 -->|NDJSON response: patch/issues/rendered block| PM
  PM -->|typed extension result| CORE
  CORE --> PROJ

  style CORE fill:#fff,stroke:#111,stroke-width:1.5px
  style PM fill:#fff,stroke:#E8470C,stroke-width:1.5px
```

The package boundary should be explicit:

```text
pkg/research/pluginruntime/
  protocol/       # frames, handshake validation, request/response/event structs
  config/         # researchctl.plugins.yaml parsing and profiles/overrides later
  runtime/        # process startup, handshake, routing, timeouts, close
  manager/        # capability registry, op dispatch, plugin ordering

pkg/research/plugin/
  contracts.go    # in-process semantic contracts used by core and adapters
```

The core packages should not import `pluginruntime`. The CLI and higher-level orchestration can import both.

## Configuration

Reserve this file name now, but do not load it until the plugin runtime phase:

```text
researchctl.plugins.yaml
```

A future project can contain:

```yaml
plugins:
  - id: cpu-gpu-source-importer
    path: python3
    args: ["./research/plugins/import_sources.py"]
    priority: 10
    env:
      PYTHONUNBUFFERED: "1"

  - id: report-blocks
    path: node
    args: ["./research/plugins/report_blocks.mjs"]
    priority: 20

strictness: warn
```

`strictness` should control how undeclared or failing plugin-backed extensions are treated:

| Strictness | Behavior |
|---|---|
| `off` | Do not load project-local plugins. |
| `warn` | Plugin failures and unresolved plugin-backed rule types are warnings unless core validation fails. |
| `error` | Plugin failures and unresolved plugin-backed rule types are errors. |

The initial implementation does not need this config parser. The current code only needs to avoid treating unknown plugin-backed rule types as fatal before this file exists.

## Protocol Shape

### Handshake

```json
{
  "type": "handshake",
  "protocol_version": "v1",
  "plugin_name": "cpu-gpu-source-importer",
  "capabilities": {
    "ops": [
      "source.import",
      "evidence.import",
      "validate.review",
      "report.render_block",
      "command.run"
    ],
    "commands": [
      {
        "name": "import-nvidia-docs",
        "help": "Import NVIDIA source cards into the project graph"
      }
    ]
  }
}
```

### Request

```json
{
  "type": "request",
  "request_id": "cpu-gpu-source-importer-1",
  "op": "validate.review",
  "ctx": {
    "project_root": "/abs/project",
    "research_root": "/abs/project/research",
    "cwd": "/abs/project",
    "deadline_ms": 30000,
    "dry_run": true
  },
  "input": {
    "project": { "schemaVersion": 1, "kind": "ResearchProject" },
    "entity_id": "EXP-001",
    "target_state": "done"
  }
}
```

### Response

```json
{
  "type": "response",
  "request_id": "cpu-gpu-source-importer-1",
  "ok": true,
  "output": {
    "issues": [
      {
        "severity": "error",
        "code": "missing_calibration_evidence",
        "path": "experiments[0]",
        "entityId": "EXP-001",
        "message": "Experiment requires calibration evidence before it can be marked done."
      }
    ]
  }
}
```

### Event

```json
{
  "type": "event",
  "stream_id": "source-import-1",
  "event": "progress",
  "level": "info",
  "message": "Imported 12 source claims"
}
```

## Operation Families

### Project construction and mutation

| Operation | Purpose | Output |
|---|---|---|
| `project.template.apply` | Apply a domain template to a new project. | `spec_patch` |
| `project.mutate` | Propose graph updates from local project context. | `spec_patch` |
| `project.normalize` | Normalize tags, IDs, paths, metadata, and derived fields. | `spec_patch` plus issues |

Plugins should not write `project.yaml` directly. They should return patches.

### Sources and evidence

| Operation | Purpose | Output |
|---|---|---|
| `source.import` | Import sources from local paths, URLs, or domain catalogs. | `sources` or `spec_patch` |
| `source.extract_claims` | Extract claims from existing source cards. | `source_claims` or `spec_patch` |
| `evidence.import` | Convert run outputs, CSV, JSON, profiler traces, or notes into evidence nodes. | `evidence` or `spec_patch` |
| `evidence.validate` | Check whether evidence has required artifacts and metadata. | validation issues |

### Validation and completion gates

| Operation | Purpose | Output |
|---|---|---|
| `validate.structural.extra` | Add domain-specific structural checks. | validation issues |
| `validate.review` | Add entity completion checks. | validation issues |
| `check.done` | Provide a domain-specific done gate. | validation issues |

Core validation should always run first. Plugin validation can only add issues; it should not hide core issues.

### Rendering and views

| Operation | Purpose | Output |
|---|---|---|
| `report.render_block` | Render a plugin-defined report block. | Markdown string plus optional artifact refs |
| `view.render` | Render a project view. | Markdown or structured rows |
| `status.decorate` | Add status annotations or domain-specific status rows. | rows or Markdown |

### Dynamic commands

| Operation | Purpose | Output |
|---|---|---|
| `command.run` | Run a plugin-declared project-local command. | command-specific structured output |

Examples:

```bash
researchctl plugin run import-nvidia-docs
researchctl plugin run summarize-evidence
researchctl plugin run check-hardware-matrix
```

## Patch Model

Plugins should propose graph patches rather than writing files directly.

A future patch payload can start with a conservative shape:

```json
{
  "spec_patch": {
    "add": {
      "sources": [],
      "evidence": [],
      "reviewRules": []
    },
    "update": [
      {
        "id": "EXP-001",
        "set": {
          "metadata.calibration_backend": "cuda"
        }
      }
    ],
    "remove": []
  }
}
```

`researchctl` should apply patches through the same validation and filesystem-planning path as built-in commands. Dry-run output should include plugin-proposed changes.

## Plugin Types to Build First

### Source importer plugins

These import external or local research inputs into `SourceSpec` and `SourceClaimSpec` nodes. For the CPU/GPU codesign project, a source importer could read vendor documentation, architecture notes, benchmark writeups, or local Markdown summaries.

### Evidence importer plugins

These convert measurement artifacts into `EvidenceSpec` nodes. Examples include benchmark JSON, CSV tables, simulator run manifests, profiler trace summaries, and generated charts.

### Domain review-rule plugins

These enforce project-specific completion semantics. For a CPU/GPU experiment, a plugin could require:

- at least one raw run artifact;
- device profile metadata;
- latency metric units;
- transfer byte metric units;
- calibration evidence;
- a decision node that records whether the result changes the plan.

### Report block plugins

These render domain-specific report sections such as hardware matrices, metric comparison tables, scheduler-regret summaries, offload-boundary summaries, and failure-case catalogs.

### Template plugins

These create domain-specific project skeletons, such as `cpu-gpu-codesign-sprint`, `source-research-pipeline`, or `benchmark-comparison`.

### Command plugins

These expose project-local operational commands while keeping the command protocol structured. Commands are declared in the handshake so `researchctl plugins list` and help output can show them.

## What Must Change Now

The executable plugin runtime should be deferred. The current implementation should only make the core plugin-tolerant:

1. Keep `PluginUseSpec`, metadata, config, and options fields in the IR.
2. Keep validation issue payloads stable and JSON/YAML serializable.
3. Treat unknown review rule types as warnings, not errors, until plugin capability resolution exists.
4. Keep core packages independent from any future stdio plugin runtime.
5. Document `researchctl.plugins.yaml` as a reserved future config name, but do not load it.
6. Ensure future filesystem planning can accept plugin-proposed patches instead of allowing direct plugin writes.

## Decision Records

### Decision: Defer executable plugin runtime

- **Context:** Project-local plugins are important, but the initial phases still need IR, validation, CLI, JavaScript grammar, filesystem writing, review rules, and reports.
- **Options considered:** Implement plugin runtime immediately; ignore plugins until much later; prepare the core now and defer execution.
- **Decision:** Prepare the core now and defer executable plugin runtime to a later phase.
- **Rationale:** The current system can stay simple while avoiding design dead ends. Plugin execution introduces process lifecycle, timeouts, protocol validation, failure modes, trust boundaries, and patch semantics that should not block the core.
- **Consequences:** Unknown plugin-backed rule types must not be fatal today. Later work must add protocol tests before enabling project-local plugin execution.
- **Status:** accepted

### Decision: Plugins propose graph patches, not file writes

- **Context:** Plugins may import sources, evidence, rules, and report blocks. If they write project files directly, dry-run and safe-write guarantees break.
- **Options considered:** Allow arbitrary file writes; restrict plugins to read-only validation; let plugins propose patches.
- **Decision:** Let plugins propose typed graph patches that `researchctl` applies through core validation and filesystem planning.
- **Rationale:** This preserves dry-run behavior, conflict detection, and safe writes.
- **Consequences:** A patch schema is required before mutation plugins can ship.
- **Status:** proposed

### Decision: Unknown review rule types are warnings before plugin resolution exists

- **Context:** The IR already includes `ReviewRuleSpec`. Project-local plugins will eventually provide custom rule types. Current validation cannot know those capabilities.
- **Options considered:** Reject unknown types; silently accept unknown types; warn until plugin resolution exists.
- **Decision:** Warn for unknown rule types in the current core.
- **Rationale:** This keeps projects forward-compatible while still surfacing likely typos.
- **Consequences:** Once plugin configuration and capability resolution exist, strictness can promote unresolved rule types to errors.
- **Status:** accepted

## Deferred Implementation Plan

### Phase P1: Protocol package

- Define frames, handshake, request, response, event, capabilities, commands, errors, and notes.
- Validate handshake shape.
- Enforce stdout protocol-only behavior.
- Add protocol golden tests.

### Phase P2: Plugin config and discovery

- Add `researchctl.plugins.yaml` parser.
- Add plugin priority ordering.
- Add strictness mode.
- Add `researchctl plugins list`.
- Add `researchctl plugins doctor`.

### Phase P3: Runtime client

- Start plugin process.
- Read handshake with timeout.
- Route request/response by request ID.
- Route events by stream ID.
- Capture stderr tail on failures.
- Terminate process groups on close.

### Phase P4: Read-only operations

- Implement `validate.review`.
- Implement `report.render_block`.
- Implement `view.render`.
- Add tests with Python, Bash, and Node example plugins.

### Phase P5: Patch operations

- Define `spec_patch` schema.
- Implement patch validation.
- Integrate plugin patches into `apply --dry-run`.
- Add safe-write integration.

### Phase P6: Dynamic commands

- Add command declarations in handshake.
- Add `researchctl plugin run <command>`.
- Add help output for plugin commands.
- Add structured command output.

## Open Questions

1. Should plugin protocol version be `v1` for `researchctl` or reuse `devctl`'s `v2` frame names?
2. Should plugin config live at project root as `researchctl.plugins.yaml` or under `research/plugins.yaml`?
3. Should JavaScript project definitions and stdio plugins share the same trust flag?
4. Should plugin-proposed patches support JSON Patch, a custom graph patch, or entity-oriented add/update/remove blocks?
5. Should plugin commands become top-level dynamic commands or live under `researchctl plugin run` only?

## References

- `/home/manuel/code/wesen/go-go-golems/devctl/docs/plugin-authoring.md`
- `/home/manuel/code/wesen/go-go-golems/devctl/pkg/protocol/types.go`
- `/home/manuel/code/wesen/go-go-golems/devctl/pkg/runtime/client.go`
- `/home/manuel/code/wesen/go-go-golems/devctl/pkg/runtime/factory.go`
- `/home/manuel/code/wesen/go-go-golems/devctl/pkg/config/config.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/validate/structural.go`
