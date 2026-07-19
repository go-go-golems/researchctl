---
Title: Initial Implementation Design and Intern Guide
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
    - Path: ../../../../../../../../../../code/wesen/go-go-golems/goja-bleve/pkg/module.go
      Note: Reference native module pattern for Go-backed JavaScript APIs
    - Path: ../../../../../../../../../../code/wesen/go-go-golems/goja-text/pkg/xgoja/providers/text/text.go
      Note: Reference xgoja provider registration pattern
    - Path: ../../../../../../../go-go-goja/pkg/engine/factory.go
      Note: Runtime factory builder API that will host trusted JavaScript project definitions
    - Path: ../../../../../../../go-go-goja/pkg/jsverbs/command.go
      Note: Glazed command bridge for JavaScript verbs
    - Path: ../../../../../../../go-go-goja/pkg/jsverbs/runtime.go
      Note: Runtime invocation path for scanned JavaScript verbs
    - Path: cmd/researchctl/main.go
      Note: Current empty CLI entry point that the implementation guide expands into Glazed commands
    - Path: go.mod
      Note: Canonical module path for the new researchctl implementation
    - Path: ttmp/2026/06/sources/02-cpu-gpu-codesign-architectures-context.md
      Note: Imported context for the CPU/GPU codesign research program.
    - Path: ttmp/2026/06/sources/01-researchctl-grammar-api-core-spec.md
      Note: Imported primary grammar API specification.
ExternalSources: []
Summary: Design and implementation guide for the first researchctl core using Go, go-go-goja, Glazed, and jsverbs.
LastUpdated: 2026-06-30T11:50:00-07:00
WhatFor: Give a new intern enough technical context to implement the initial researchctl core safely.
WhenToUse: Use before coding RESEARCHCTL-001 or reviewing the first implementation PRs.
---


# Initial Implementation Design and Intern Guide

## Executive Summary

`researchctl` is the command-line and scripting layer for managing research projects as structured graphs. The first implementation should not try to run simulations, sync issue trackers, build dashboards, or upload reports. It should prove one smaller idea: a research project can be represented as a typed graph of goals, questions, hypotheses, work packages, experiments, sources, evidence, decisions, reports, review rules, and views, and every local command can interpret that same graph.

The imported grammar spec defines the product target. It says the core is a `ProjectSpec` IR plus a fluent grammar API, plugin registry, validators, and interpreters. The current `researchctl` repository is only a Go template bootstrap. The implementation work is therefore greenfield, but it should not be invented from scratch. The surrounding workspace already contains the pieces we should use: `go-go-goja` for JavaScript runtime hosting, `glazed` for structured Go CLI commands, and `jsverbs` for exposing JavaScript functions as command verbs.

The recommended architecture is a Go-first core with a JavaScript/TypeScript-facing grammar layer:

1. Implement the canonical IR, validation, graph traversal, filesystem writer, and renderers in Go.
2. Expose the grammar as a go-go-goja native module, probably `require("researchctl")`, so JavaScript project definitions can construct the same IR.
3. Use Glazed/Cobra for first-class CLI commands: `apply`, `validate`, `check-done`, `render`, `status`, and `export`.
4. Use jsverbs for example projects, smoke tests, and script-authored command surfaces once the core model is stable.
5. Keep all external integrations out of the first version.

The initial implementation succeeds when a new project definition can be loaded, normalized into `ResearchProjectSpec`, validated, written to deterministic local files, rendered as Markdown, and tested through golden fixtures.

## Problem Statement and Scope

Research projects accumulate many artifacts: source notes, design questions, hypotheses, experiment configs, run manifests, charts, reports, and decisions. Without a shared project model, those artifacts drift. A hypothesis can become disconnected from the experiment that tested it. A report can describe an outcome without linking the evidence that supports it. A decision can be accepted without a reversal condition. A directory can look complete while the research is not complete.

The imported grammar spec states the missing object directly:

```text
goal -> question -> hypothesis -> experiment -> evidence -> decision -> follow-up
```

`researchctl` should make this graph explicit. The first version is not a general project-management system. It is a local, versionable research graph tool with a CLI, a scripting API, validation, and deterministic file output.

### In scope for RESEARCHCTL-001

- Define Go structs for `ResearchProjectSpec` and all first-version entities.
- Provide JSON/YAML serialization for the IR.
- Provide structural validation for IDs, references, required fields, status values, reports, and cycles.
- Provide review validation for completion gates such as `check-done`.
- Provide a fluent JavaScript grammar module through go-go-goja.
- Provide a Glazed CLI over the same core.
- Provide a deterministic filesystem writer.
- Provide a Markdown renderer for status and reports.
- Provide jsverbs examples that exercise the grammar and command boundary.
- Provide golden fixtures and integration tests.

### Out of scope for RESEARCHCTL-001

- GitHub, GitLab, Linear, Notion, or Jira synchronization.
- Live dashboards.
- Online source search.
- Notebook execution.
- Running experiments through `simlab`.
- Parquet, DuckDB, or result-lake indexing.
- Authentication, cloud storage, and device upload.
- Dynamic untrusted plugin execution.

The out-of-scope list is not a rejection of those features. It is the boundary that keeps the first implementation testable.

## Current-State Analysis

### The researchctl repository

The repository currently contains standard go-go-golems project plumbing and an empty command entry point:

- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/go.mod`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/main.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/Makefile`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/`

The module path is already correct:

```go
module github.com/go-go-golems/researchctl
```

The current `cmd/researchctl/main.go` is empty:

```go
package main

func main() {

}
```

That means the first implementation can choose package boundaries cleanly without preserving older runtime behavior.

### The imported grammar spec

The source document `sources/01-researchctl-grammar-api-core-spec.md` defines the target model. The most important line is the decomposition of the core:

```text
researchctl core
= ProjectSpec IR
+ fluent grammar API
+ plugin registry
+ validators
+ interpreters
```

The spec also defines a clear first command set:

```bash
researchctl init
researchctl apply project.ts
researchctl validate project.yaml
researchctl check-done EXP-001
researchctl render RPT-001
researchctl status
researchctl export --format yaml
researchctl export --format json
```

The first implementation target includes the IR, fluent builder, `toSpec`, validation, filesystem output, built-in review rules, built-in report blocks, and custom plugin examples. It explicitly excludes external service sync and experiment execution.

### The CPU/GPU context document

The source document `sources/02-cpu-gpu-codesign-architectures-context.md` describes a research program around CPU/GPU codesign, device models, scheduler policies, memory-transfer experiments, edge accelerators, FPGA-style pipelines, monitoring hooks, calibration, validation, reports, and study harnesses. It motivates the need for a research graph because the same project can contain:

- a high-level goal such as evaluating CPU/GPU placement policies;
- questions about scheduling, batching, and transfer break-even points;
- hypotheses about when one backend wins over another;
- experiments that generate runs, metrics, charts, and failure cases;
- evidence from source documents and measured runs;
- decisions about which policy, backend, or hardware tier to use next.

For implementation, treat this document as example material. Do not encode CPU/GPU-specific assumptions into the core IR. The core should support that research program because it supports any structured research program.

### go-go-goja runtime foundations

`go-go-goja` provides the runtime hosting layer. The important facts are:

- `modules.NativeModule` defines the basic Go-backed CommonJS module shape: `Name()`, `Doc()`, and `Loader(*goja.Runtime, *goja.Object)` in `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/modules/common.go`.
- `engine.NewRuntimeFactoryBuilder()` composes runtime modules, module middlewares, require options, and runtime initializers before creating immutable factories in `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/engine/factory.go`.
- `RuntimeModuleRegistrar` can register modules with access to the runtime context, event loop, owner, closer registry, and value bag in `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/engine/runtime_modules.go`.
- Runtime calls are owner-mediated. Code that touches the VM should execute through `runtime.Owner.Call` or `runtime.Owner.Post`, not through arbitrary goroutines.

These details matter because `researchctl apply project.ts` must execute trusted project definitions without leaking runtime resources and without accessing the goja VM unsafely.

### Glazed command framework foundations

Glazed is the CLI framework used across go-go-golems projects. It lets commands expose structured output instead of printing ad hoc text. `cmd/jsverbs-example/main.go` in `go-go-goja` shows the shape:

- create a Cobra root command;
- initialize logging through Glazed logging helpers;
- build `cmds.Command` values;
- add them to Cobra with `cli.AddCommandsToRootCommand`;
- use `types.Row` for structured output.

`researchctl` should follow this pattern for commands that emit project nodes, validation errors, status rows, and filesystem plans.

### jsverbs foundations

`jsverbs` scans JavaScript source files, infers verbs from top-level functions, builds Glazed command descriptions, and invokes those functions inside a go-go-goja runtime. The relevant files are:

- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/jsverbs/command.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/jsverbs/runtime.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/jsverbscli/command.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/jsverbscli/runtime.go`

The important behavior is that a registry can scan source, build commands, and invoke a selected function with values parsed by Glazed. `researchctl` does not need to reimplement this. It should use jsverbs for examples and optionally for user-defined local verbs after the core model is stable.

### goja-bleve and goja-text as API examples

`goja-bleve` demonstrates a high-quality native module pattern:

- define a module name such as `bleve`;
- implement `modules.NativeModule`;
- optionally implement `modules.TypeScriptDeclarer`;
- register a CommonJS loader;
- install exports in one place;
- expose builder objects with terminal `.build()` methods;
- provide xgoja provider registration;
- validate through generated jsverb smoke commands.

Key files:

- `/home/manuel/code/wesen/go-go-golems/goja-bleve/pkg/module.go`
- `/home/manuel/code/wesen/go-go-golems/goja-bleve/pkg/provider.go`
- `/home/manuel/code/wesen/go-go-golems/goja-bleve/pkg/api_search.go`

`goja-text` demonstrates how one provider package can expose multiple native modules and help sources:

- `/home/manuel/code/wesen/go-go-golems/goja-text/pkg/xgoja/providers/text/text.go`

The `researchctl` grammar module should use these patterns. It should expose builder functions to JavaScript, return Go-backed wrapper objects where necessary, provide TypeScript declarations, and make lifecycle and validation explicit.

## Proposed Architecture

The first version should have four layers:

```mermaid
flowchart TD
  CLI["Glazed/Cobra CLI\ncmd/researchctl"]
  JS["JavaScript grammar module\nrequire('researchctl')"]
  JSVERBS["jsverbs examples and smoke verbs"]
  CORE["Go core packages\nIR, graph, validation, writers, renderers"]
  IO["Local files\nYAML, JSON, Markdown"]

  CLI --> CORE
  CLI --> JS
  JSVERBS --> JS
  JS --> CORE
  CORE --> IO

  subgraph Core["researchctl internal core"]
    SPEC["spec package"]
    GRAPH["graph package"]
    VALIDATE["validate package"]
    RULES["rules package"]
    FS["filesystem interpreter"]
    MD["markdown renderer"]
  end

  CORE --> SPEC
  CORE --> GRAPH
  CORE --> VALIDATE
  CORE --> RULES
  CORE --> FS
  CORE --> MD
```

The Go core owns correctness. The JavaScript grammar owns authoring ergonomics. The CLI owns user interaction. The filesystem writer owns deterministic local artifacts. This separation keeps the project testable.

### Proposed package layout

```text
researchctl/
  cmd/researchctl/
    main.go
    cmds/
      root.go
      apply.go
      validate.go
      check_done.go
      render.go
      status.go
      export.go

  pkg/research/
    spec/
      types.go
      ids.go
      status.go
      yaml.go
      jsonschema.go
    graph/
      index.go
      refs.go
      cycles.go
    validate/
      structural.go
      review.go
      result.go
    rules/
      default_rules.go
    render/
      markdown.go
      status.go
      report_blocks.go
    filesystem/
      plan.go
      writer.go
      paths.go
      templates.go
    plugin/
      registry.go
      contracts.go

  pkg/gojamodules/researchctl/
    module.go
    builders.go
    wrappers.go
    provider.go
    typescript.go

  examples/
    projects/
      simulation_sprint.js
      source_to_experiment.js
    jsverbs/
      project_status.js
      validate_fixture.js

  testdata/
    fixtures/
      valid_minimal_project/
      valid_simulation_sprint/
      invalid_duplicate_ids/
      invalid_missing_reference/
      incomplete_done_experiment/
```

This layout deliberately keeps the `pkg/research` core independent from goja. If the JavaScript layer is removed, the CLI should still load YAML and run validation. If the CLI is removed, Go tests should still validate the IR and filesystem writer.

## The Core IR

The IR should be implemented as Go structs that mirror the imported TypeScript spec. The Go implementation should use explicit JSON/YAML tags and avoid loose maps except in `Metadata` and plugin configuration.

A minimal version of the root type should look like this:

```go
type ResearchProjectSpec struct {
    SchemaVersion int               `json:"schemaVersion" yaml:"schemaVersion"`
    Kind          string            `json:"kind" yaml:"kind"`
    Name          string            `json:"name" yaml:"name"`
    Description   string            `json:"description,omitempty" yaml:"description,omitempty"`

    Plugins      []PluginUseSpec    `json:"plugins,omitempty" yaml:"plugins,omitempty"`
    Goals        []GoalSpec         `json:"goals,omitempty" yaml:"goals,omitempty"`
    Questions    []QuestionSpec     `json:"questions,omitempty" yaml:"questions,omitempty"`
    Hypotheses   []HypothesisSpec   `json:"hypotheses,omitempty" yaml:"hypotheses,omitempty"`
    WorkPackages []WorkPackageSpec  `json:"workPackages,omitempty" yaml:"workPackages,omitempty"`
    Experiments  []ExperimentSpec   `json:"experiments,omitempty" yaml:"experiments,omitempty"`
    Sources      []SourceSpec       `json:"sources,omitempty" yaml:"sources,omitempty"`
    Evidence     []EvidenceSpec     `json:"evidence,omitempty" yaml:"evidence,omitempty"`
    Decisions    []DecisionSpec     `json:"decisions,omitempty" yaml:"decisions,omitempty"`
    Reports      []ReportSpec       `json:"reports,omitempty" yaml:"reports,omitempty"`
    ReviewRules  []ReviewRuleSpec   `json:"reviewRules,omitempty" yaml:"reviewRules,omitempty"`
    Views        []ViewSpec         `json:"views,omitempty" yaml:"views,omitempty"`

    Metadata map[string]any         `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}
```

Use string aliases for identifiers and status values:

```go
type ID string

type Status string
const (
    StatusDraft     Status = "draft"
    StatusPlanned   Status = "planned"
    StatusActive    Status = "active"
    StatusBlocked   Status = "blocked"
    StatusRunning   Status = "running"
    StatusAnalyzing Status = "analyzing"
    StatusReview    Status = "review"
    StatusDone      Status = "done"
    StatusArchived  Status = "archived"
)
```

The intern should not start by implementing every convenience method. Start with data types, round-trip serialization, and validation fixtures. If the IR cannot round-trip cleanly, every higher layer will inherit ambiguity.

## Graph Indexing and Validation

Validation should be two-stage.

### Stage 1: structural validation

Structural validation checks whether the graph is internally well-formed. It should not decide whether research is complete.

Structural checks:

- `schemaVersion` is supported.
- `kind` is `ResearchProject`.
- root `name` is non-empty.
- every entity ID is non-empty.
- IDs are unique across the whole project, not only within each entity type.
- references point to existing IDs.
- statuses and enum-like fields are valid.
- report blocks reference existing entities.
- review rules reference known rule types.
- work-package dependencies do not contain cycles unless a future field explicitly allows them.

Pseudocode:

```go
func ValidateProject(spec *ResearchProjectSpec) ValidationResult {
    idx := graph.NewIndex(spec)
    result := ValidationResult{}

    result.Add(checkRoot(spec))
    result.Add(checkUniqueIDs(idx))
    result.Add(checkRequiredFields(spec))
    result.Add(checkEnumValues(spec))
    result.Add(checkReferences(idx))
    result.Add(checkDependencyCycles(idx))
    result.Add(checkReportBlocks(idx))
    result.Add(checkReviewRules(spec))

    return result
}
```

The graph index should be built once and reused:

```go
type Index struct {
    ByID map[spec.ID]Node
    Refs []Reference
}

type Reference struct {
    From spec.ID
    To   spec.ID
    Kind string
    Path string
}
```

The `Path` field is important for actionable errors. A validation error should say `experiments[0].hypotheses[1] references missing H-009`, not only `missing reference`.

### Stage 2: review validation

Review validation decides whether an entity may advance to a target state. The imported spec gives concrete default rules:

```text
Done experiment requires:
  - at least one linked hypothesis or exploratory tag
  - at least one evidence item
  - required artifacts satisfied
  - required metrics listed
  - non-empty success criteria
  - decision linked or expected
  - owner assigned
```

This should be implemented as built-in review rules. The CLI command `researchctl check-done EXP-001` should run structural validation plus rules applicable to `EXP-001`.

Pseudocode:

```go
func CheckDone(spec *ResearchProjectSpec, entityID spec.ID, registry *plugin.Registry) ValidationResult {
    result := validate.ValidateProject(spec)
    if !result.OK() {
        return result
    }

    idx := graph.NewIndex(spec)
    entity := idx.MustFind(entityID)
    for _, rule := range registry.RulesFor(entity.Kind(), "done") {
        result.Add(rule.Check(spec, entityID))
    }
    return result
}
```

## JavaScript Grammar Module

The grammar module should be a Go-backed CommonJS module exposed through go-go-goja. JavaScript authors should be able to write:

```javascript
const research = require("researchctl")

module.exports = research.project("CPU/GPU scheduler study")
  .describe("Compare placement policies across CPU simulation, MLX, and CUDA.")
  .goal("Understand offload decision boundaries", g => g
    .id("GOAL-001")
    .priority("P0")
    .asks("Q-001"))
  .question("When does GPU offload beat CPU execution?", q => q
    .id("Q-001")
    .hypothesize("H-001"))
  .hypothesis("GPU offload wins once compute exceeds transfer overhead", h => h
    .id("H-001")
    .testedBy("EXP-001")
    .confidence("unknown"))
  .experiment("Copy-vs-compute break-even", e => e
    .id("EXP-001")
    .tests("H-001")
    .expectsArtifact("run_manifest", { required: true })
    .metric("latency_ms", { required: true })
    .success("Produces a threshold curve with at least three input sizes"))
```

The module should export two kinds of API:

1. builder entry points such as `project(name)` and `fromSpec(spec)`;
2. utility functions such as `validate(spec)`, `read(path)`, `write(spec, options)`, and `render(spec, options)` if needed by examples.

The native module pattern should follow `goja-bleve`:

```go
type module struct{}

var _ modules.NativeModule = (*module)(nil)
var _ modules.TypeScriptDeclarer = (*module)(nil)

func (module) Name() string { return "researchctl" }

func (m *module) Loader(vm *goja.Runtime, moduleObj *goja.Object) {
    rt := newRuntime(vm)
    exports := moduleObj.Get("exports").(*goja.Object)
    rt.installExports(exports)
}

func (m *moduleRuntime) installExports(exports *goja.Object) {
    m.mustSet(exports, "project", m.project)
    m.mustSet(exports, "fromSpec", m.fromSpec)
    m.mustSet(exports, "validate", m.validate)
}
```

Builder objects can be Go-backed wrapper objects. The implementation should avoid storing mutable global state. Each builder instance should own one in-progress spec. Terminal methods such as `toSpec()` should export plain JavaScript objects that serialize cleanly to JSON/YAML.

### TypeScript declarations

TypeScript declarations should be generated from or colocated with the module. `goja-bleve/pkg/module.go` implements `modules.TypeScriptDeclarer`, and `goja-text` propagates TypeScript declarations through its provider. `researchctl` should do the same.

The declaration does not need to be perfect in Phase 0. It must be accurate enough for examples:

```ts
export function project(name: string): ProjectBuilder;
export function fromSpec(spec: ResearchProjectSpec): ProjectBuilder;
export function validate(spec: ResearchProjectSpec): ValidationResult;
```

Later phases can expand declarations for every builder method.

## CLI Architecture

The CLI should be Glazed-first. Commands that produce lists should emit structured rows. Commands that render documents can write text, but they should still support explicit output paths and dry-run modes.

Root command responsibilities:

- initialize logging;
- install help pages;
- register commands;
- provide global flags for project file path, root directory, and output format where appropriate.

Recommended commands:

```text
researchctl init
researchctl apply <project.js|project.yaml> [--out DIR] [--dry-run] [--force]
researchctl validate <project.yaml|project.js>
researchctl check-done <entity-id> [--project project.yaml]
researchctl render <report-id> [--project project.yaml] [--out report.md]
researchctl status [--project project.yaml]
researchctl export --format yaml|json [--project project.js]
researchctl verbs ...     # optional later jsverbs bridge
```

`apply` command flow:

```mermaid
sequenceDiagram
  participant User
  participant CLI as researchctl apply
  participant Loader as Project loader
  participant Core as Go core
  participant FS as Filesystem writer

  User->>CLI: researchctl apply project.js --out research/
  CLI->>Loader: load project.js through go-go-goja
  Loader->>Core: return ResearchProjectSpec
  Core->>Core: structural validation
  Core->>FS: build filesystem plan
  FS-->>CLI: planned paths
  CLI->>FS: write plan unless --dry-run
  CLI-->>User: structured rows: file, action, status
```

Validation output should be structured:

```go
type ValidationIssue struct {
    Severity string `json:"severity"`
    Code     string `json:"code"`
    Path     string `json:"path"`
    EntityID string `json:"entityId,omitempty"`
    Message  string `json:"message"`
}
```

That shape lets Glazed render errors as tables, JSON, YAML, or CSV.

## Filesystem Writer

The filesystem writer is the first interpreter. It should produce deterministic local files from the graph.

Target output shape:

```text
research/
  project.yaml
  hypotheses.yaml
  decisions/
    DEC-001_accept_cuda_first.md
  sources/
    SRC-001_nvidia_blackwell_compatibility.yaml
  reports/
    RPT-001_weekly_summary.md
  views/
    team-board.md

experiments/
  EXP-001_copy_vs_compute_break_even/
    experiment.yaml
    runbook.md
    artifacts/
    notes.md
```

The writer should never write directly from scattered command logic. It should build a plan first:

```go
type FilePlan struct {
    Path      string
    Action    string // create, update-generated, skip-existing, conflict
    Content   []byte
    Generated bool
}

type WritePlan struct {
    Files []FilePlan
}
```

`--dry-run` prints the plan. Normal execution writes only safe files. `--force` is required to overwrite files that do not contain a generated marker.

This policy is necessary because research projects accumulate hand-written notes. A tool that overwrites them is not safe enough for daily use.

## Plugin Model

The imported spec defines broad plugin contracts: templates, review rules, report blocks, source importers, evidence validators, view renderers, and sync targets. The first implementation should define these interfaces in Go but only implement in-process trusted plugins.

Initial Go contracts:

```go
type Registry struct {
    templates          map[string]TemplateFactory
    reviewRules        map[string]ReviewRuleFactory
    reportBlocks       map[string]ReportBlockFactory
    sourceImporters    map[string]SourceImporterFactory
    evidenceValidators map[string]EvidenceValidatorFactory
    viewRenderers      map[string]ViewRendererFactory
}

type ReviewRule interface {
    Check(ctx context.Context, project *spec.ResearchProjectSpec, entityID spec.ID) validate.Result
}

type ReportBlockRenderer interface {
    Render(ctx context.Context, project *spec.ResearchProjectSpec, block spec.ReportBlockSpec) (string, error)
}
```

Do not implement network-loaded plugins in the first version. The examples can be ordinary Go packages and JavaScript scripts. Dynamic plugin loading can come later after the registry semantics are tested.

### Deferred project-local executable plugins

A later design document, `02-deferred-project-local-plugin-runtime-design.md`, defines a project-local plugin runtime based on the `devctl` NDJSON stdio pattern. That runtime should be deferred until after the core IR, validation, CLI, JavaScript grammar, filesystem writer, review rules, and report renderer are stable.

The current implementation should still prepare for that future runtime in small ways:

- keep `PluginUseSpec`, `metadata`, `config`, and `options` fields in the IR;
- keep validation issues JSON/YAML serializable so plugin validators can eventually return the same payload shape;
- treat unknown review rule types as warnings, not errors, until plugin capability resolution exists;
- keep core packages independent from any future stdio process runtime;
- reserve `researchctl.plugins.yaml` as a future project-local plugin config name, but do not load it in the initial phases;
- design filesystem writing around plans and patches so future plugins can propose graph changes instead of writing files directly.

The important rule is that the core owns the graph. Future plugins should propose typed graph patches, validation issues, imported sources, imported evidence, report blocks, view renderings, or dynamic command results. `researchctl` should remain responsible for validation, conflict detection, dry-run output, safe writes, and final filesystem updates.

## jsverbs Role

jsverbs should not be the core implementation mechanism for `apply` and `validate`. The core commands should be normal Go/Glazed commands so that they are predictable and easy to test. jsverbs should be used for:

- copyable examples;
- smoke commands embedded in generated or example hosts;
- proving that JavaScript-authored project definitions can call `require("researchctl")`;
- later user-extensible local verbs that operate on project specs.

A good first jsverb fixture might look like:

```javascript
const research = require("researchctl")

export function minimalProject() {
  return research.project("minimal")
    .goal("Ship the first core", g => g.id("GOAL-001").priority("P0"))
    .toSpec()
}

export function validateMinimal() {
  return research.validate(minimalProject())
}
```

The fixture should be exposed through a test or example command and should produce structured output.

## Implementation Phases

### Phase 0: IR and serialization

Deliverables:

- `pkg/research/spec` with all root and entity structs.
- JSON/YAML read and write helpers.
- Fixture files for valid and invalid specs.
- Round-trip tests.

Acceptance criteria:

- A minimal project YAML loads into `ResearchProjectSpec`.
- Writing the spec back to YAML is deterministic enough for golden tests.
- Unknown fields either round-trip through metadata or fail clearly, depending on the chosen strictness.

### Phase 1: graph index and structural validation

Deliverables:

- `pkg/research/graph` index.
- `pkg/research/validate` result types.
- Unique ID checks.
- Reference checks.
- Required field checks.
- Status checks.
- Dependency cycle checks.

Acceptance criteria:

- Duplicate IDs fail.
- Missing references fail with path-specific messages.
- Invalid statuses fail.
- A valid simulation-sprint fixture passes.

### Phase 2: Glazed CLI skeleton

Deliverables:

- Cobra root command.
- Glazed logging setup.
- `validate` command.
- `export` command.
- structured validation output.

Acceptance criteria:

- `researchctl validate testdata/fixtures/valid_minimal_project/project.yaml --output json` emits no errors.
- `researchctl validate testdata/fixtures/invalid_missing_reference/project.yaml --output json` emits machine-readable errors.
- `GOWORK=off go test ./...` passes.

### Phase 3: go-go-goja grammar module

Deliverables:

- `pkg/gojamodules/researchctl` native module.
- `project(name)` builder.
- entity builder methods for goal, question, hypothesis, work package, experiment, source, evidence, decision, and report.
- `toSpec()`.
- TypeScript declaration snapshot.

Acceptance criteria:

- A JavaScript project file can construct the same IR as a YAML fixture.
- Module tests execute through go-go-goja runtime factory.
- TypeScript declarations include the public builder surface used by examples.

### Phase 4: apply and filesystem writer

Deliverables:

- project loader for YAML, JSON, and trusted JavaScript.
- filesystem plan builder.
- safe writer with dry-run and force behavior.
- default templates for experiment, source, decision, and report files.

Acceptance criteria:

- `researchctl apply examples/projects/simulation_sprint.js --dry-run --output json` emits a deterministic file plan.
- Running `apply` twice is idempotent.
- Existing hand-written files are not overwritten unless `--force` is supplied.

### Phase 5: review rules and reports

Deliverables:

- built-in review rules.
- `check-done` command.
- Markdown report renderer.
- built-in report blocks.

Acceptance criteria:

- An incomplete done experiment fails with actionable errors.
- A complete fixture experiment passes.
- `researchctl render RPT-001` emits a report from graph nodes without manual assembly.

### Phase 6: jsverbs examples and plugin examples

Deliverables:

- jsverbs fixture directory.
- custom review rule example.
- custom report block example.
- tests that scan and invoke example verbs.

Acceptance criteria:

- jsverbs can call `require("researchctl")` and return structured project data.
- Example plugin registration participates in validation or rendering.

## Decision Records

### Decision: Go owns the canonical core

- **Context:** The imported spec is TypeScript-shaped, but the repository is a Go binary project and the local ecosystem already uses Go, Glazed, and go-go-goja.
- **Options considered:** Implement the core in TypeScript and shell out from Go; implement the core in Go and expose JavaScript bindings; implement everything as YAML-only Go code.
- **Decision:** Implement the canonical IR, validators, writers, and renderers in Go, and expose a JavaScript grammar module through go-go-goja.
- **Rationale:** Go gives strong local CLI integration, simple tests, and direct reuse of Glazed. go-go-goja still gives JavaScript authoring ergonomics without making Node.js a runtime dependency.
- **Consequences:** TypeScript declarations must be maintained, and the JavaScript grammar layer must map cleanly to Go structs. The core remains usable without JavaScript.
- **Status:** proposed

### Decision: ProjectSpec is the source of truth

- **Context:** The project will have YAML files, generated Markdown, reports, views, and eventually sync targets.
- **Options considered:** Store truth in Markdown files, store truth in a SQLite database, store truth in issue trackers, or store truth in a serializable IR.
- **Decision:** Treat `ResearchProjectSpec` as the source of truth for validation, rendering, filesystem output, and future sync.
- **Rationale:** A serializable IR is easy to diff, test, generate, and inspect. It keeps interpreters separate from state.
- **Consequences:** Generated files must clearly indicate that they are derived. Hand-authored notes should link back to IDs in the IR.
- **Status:** proposed

### Decision: Filesystem writer before external sync

- **Context:** The spec includes future issue tracker and dashboard integrations, but first-version scope must stay local and testable.
- **Options considered:** Start with GitHub/Linear sync, start with a database, or start with deterministic files.
- **Decision:** Implement deterministic filesystem output first.
- **Rationale:** Local files are versionable, reviewable, and easy to test with golden fixtures.
- **Consequences:** Sync target abstractions can be designed later from proven graph semantics instead of guessed from a first integration.
- **Status:** proposed

### Decision: Safe writes by default

- **Context:** Research directories will contain generated files and hand-authored notes.
- **Options considered:** Always overwrite, never overwrite, or overwrite only generated files unless forced.
- **Decision:** Build a write plan and overwrite only files marked as generated. Require `--force` for other overwrites.
- **Rationale:** This protects handwritten research context while still allowing idempotent regeneration.
- **Consequences:** Generated files need stable headers or markers. The writer must classify conflicts and report them clearly.
- **Status:** proposed

### Decision: jsverbs is an extension and example layer, not the core command layer

- **Context:** The user wants to use jsverbs, and go-go-goja already has jsverbs command discovery. The core commands still need deterministic behavior and direct testing.
- **Options considered:** Build every `researchctl` command as jsverbs; avoid jsverbs entirely; use Go commands for core behavior and jsverbs for examples/extensions.
- **Decision:** Use Go/Glazed for core commands and jsverbs for examples, smoke tests, and later user-defined verbs.
- **Rationale:** Core commands should be stable and testable without scanning JavaScript. jsverbs remains valuable for script-authored workflows and examples.
- **Consequences:** The project needs both Go command tests and jsverbs integration tests.
- **Status:** proposed

## Testing Strategy

### Unit tests

- `spec`: enum validation, YAML/JSON round-trip, deterministic ID handling.
- `graph`: indexing, reference extraction, cycle detection.
- `validate`: duplicate ID, missing reference, required field, invalid status, report block checks.
- `rules`: done experiment, accepted decision, supported/rejected hypothesis.
- `filesystem`: path generation, slugging, generated marker detection, conflict behavior.
- `render`: report blocks and status views.
- `gojamodules/researchctl`: builder methods and `toSpec()`.

### Integration tests

- `researchctl validate` against valid and invalid fixtures.
- `researchctl export --format yaml` from a JavaScript project file.
- `researchctl apply --dry-run` produces the expected file plan.
- `researchctl apply` writes a fixture tree and a second run is idempotent.
- `researchctl check-done EXP-001` fails before evidence and passes after evidence is added.
- jsverbs fixture scans, registers commands, and invokes a command that returns a project spec or validation result.

### Golden tests

Maintain fixture directories:

```text
testdata/fixtures/
  valid_minimal_project/
  valid_simulation_sprint/
  invalid_duplicate_ids/
  invalid_missing_reference/
  incomplete_done_experiment/
  plugin_custom_review_rule/
```

Each fixture should include input files, expected validation output, and expected rendered files.

## API Reference for the Intern

### Core APIs to implement first

```go
func ReadProject(path string) (*spec.ResearchProjectSpec, error)
func WriteProjectYAML(w io.Writer, project *spec.ResearchProjectSpec) error
func ValidateProject(project *spec.ResearchProjectSpec) validate.Result
func CheckDone(project *spec.ResearchProjectSpec, entityID spec.ID, registry *plugin.Registry) validate.Result
func BuildFilesystemPlan(project *spec.ResearchProjectSpec, opts filesystem.Options) (filesystem.Plan, error)
func RenderReport(project *spec.ResearchProjectSpec, reportID spec.ID, registry *plugin.Registry) (string, error)
```

### JavaScript APIs to expose first

```ts
const research = require("researchctl")

research.project(name: string): ProjectBuilder
research.fromSpec(spec: ResearchProjectSpec): ProjectBuilder
research.validate(spec: ResearchProjectSpec): ValidationResult
```

### CLI APIs to expose first

```bash
researchctl validate <project.yaml|project.json|project.js>
researchctl export <project.js> --format yaml|json
researchctl apply <project.yaml|project.js> --dry-run
```

Implement `check-done`, `render`, and `status` after the first loader/validator/export loop is stable.

## File References

Primary ticket sources:

- `ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/sources/01-researchctl-grammar-api-core-spec.md`
- `ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/sources/02-cpu-gpu-codesign-architectures-context.md`

Current `researchctl` repository files:

- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/go.mod`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/main.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/Makefile`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/`

Runtime and CLI implementation references:

- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/modules/common.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/engine/factory.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/engine/runtime_modules.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/jsverbs/command.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/jsverbs/runtime.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/jsverbscli/command.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/jsverbscli/runtime.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/cmd/jsverbs-example/main.go`

Example native-module/provider references:

- `/home/manuel/code/wesen/go-go-golems/goja-bleve/pkg/module.go`
- `/home/manuel/code/wesen/go-go-golems/goja-bleve/pkg/provider.go`
- `/home/manuel/code/wesen/go-go-golems/goja-bleve/pkg/api_search.go`
- `/home/manuel/code/wesen/go-go-golems/goja-text/pkg/xgoja/providers/text/text.go`

## Open Questions

1. Should IDs be globally unique across all entity types or unique within each prefix? The spec implies global uniqueness; this guide recommends global uniqueness.
2. Should JavaScript project files be `.js`, `.ts`, or both in the first version? The recommended first implementation is `.js` execution with TypeScript declarations, then `.ts` transpilation later.
3. Should generated Markdown preserve hand-edited regions with fenced markers? This is useful but can be delayed if the first writer skips existing hand-written files.
4. Should source cards be YAML, Markdown with frontmatter, or both? The first writer can generate YAML for machine state and Markdown reports for humans.
5. Should plugins be only Go packages in Phase 1, or should JavaScript plugins register rule callbacks? Start with Go built-ins and JavaScript examples; add JavaScript callbacks only after core validation is stable.

## Near-Term Task List

- [ ] Implement `pkg/research/spec` with the root IR and entity structs.
- [ ] Add YAML/JSON round-trip fixtures.
- [ ] Implement `pkg/research/graph` indexing and reference extraction.
- [ ] Implement structural validation and validation result rows.
- [ ] Build the Glazed root command and `validate` command.
- [ ] Implement the go-go-goja `researchctl` native module with `project()`, `fromSpec()`, `validate()`, and `toSpec()`.
- [ ] Add the first JavaScript project fixture.
- [ ] Implement filesystem planning and `apply --dry-run`.
- [ ] Add safe write behavior and idempotence tests.
- [ ] Implement built-in review rules and `check-done`.
- [ ] Implement Markdown report rendering.
- [ ] Add jsverbs smoke examples.

## References

- Imported primary spec: `../sources/01-researchctl-grammar-api-core-spec.md`
- Imported context: `../sources/02-cpu-gpu-codesign-architectures-context.md`
- go-go-goja runtime builder: `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/engine/factory.go`
- go-go-goja module registry: `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/modules/common.go`
- go-go-goja jsverbs runtime: `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/jsverbs/runtime.go`
- go-go-goja jsverbs command bridge: `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/jsverbs/command.go`
- goja-bleve module example: `/home/manuel/code/wesen/go-go-golems/goja-bleve/pkg/module.go`
- goja-bleve provider example: `/home/manuel/code/wesen/go-go-golems/goja-bleve/pkg/provider.go`
- goja-text provider example: `/home/manuel/code/wesen/go-go-golems/goja-text/pkg/xgoja/providers/text/text.go`
