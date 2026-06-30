---
Title: Imported researchctl Grammar API Core Spec
Ticket: RESEARCHCTL-001
Status: active
Topics:
  - researchctl
  - architecture
DocType: reference
Intent: imported-source
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: Imported primary source specification for the researchctl grammar API core.
LastUpdated: 2026-06-30T11:55:00-07:00
WhatFor: Preserve the primary source specification inside the ticket workspace.
WhenToUse: Read as the source material for the initial implementation design.
---

# Spec 05 - researchctl Grammar API Core

**Document status:** Proposed  
**Audience:** Tooling engineers, simulator engineers, research leads, plugin authors  
**Primary deliverable:** A first core API for managing research projects as a claim/evidence/decision graph  
**Related specs:** Spec 01 - Research CLI and Experiment Template; Spec 02 - Event and Metric Schema; Spec 03 - Discrete-Event Simulator Core; Spec 04 - `simlab run` and Manifest Writer

## 1. Executive summary

`researchctl` should become more than a command-line helper that creates folders and validates metadata. It should expose a small, stable grammar for research projects. That grammar should let teams describe goals, questions, hypotheses, work packages, experiments, sources, evidence, decisions, reports, views, and review rules as a single project graph.

The core design is this:

```text
researchctl core
= ProjectSpec IR
+ fluent grammar API
+ plugin registry
+ validators
+ interpreters
```

The IR is the source of truth. The CLI, filesystem writer, issue tracker sync, dashboard renderer, weekly report generator, and completeness checker are all interpreters over the same graph. This mirrors the simulation runtime design: `simlab` has evented applications and metrics; `researchctl` has claim/evidence/decision graphs and project views.

The first version should be intentionally small. It should support TypeScript project definitions, YAML export/import, validation, filesystem rendering, basic status reporting, and plugin-defined review rules and report blocks. It should not attempt to solve issue tracker sync, dashboards, source search, or reMarkable upload in the first implementation.

## 2. Problem statement and scope

The research system already has several artifacts: experiment specs, simulator configs, run manifests, metrics, reports, and decision records. The missing piece is a programmable project layer that gives those artifacts a shared structure. Without that layer, each team can create useful files while still losing the connection between a question, the hypothesis that answers it, the experiment that tests it, the evidence that resulted, and the decision that changed the plan.

`researchctl` should manage that connection directly. The core object is not a folder, ticket, or report. The core object is a graph:

```text
goal -> question -> hypothesis -> experiment -> evidence -> decision -> follow-up
```

The first implementation should provide a minimal grammar for this graph and a few interpreters that make the graph useful immediately.

### In scope for the first core version

1. Define a `ResearchProjectSpec` IR.
2. Provide a fluent TypeScript builder that emits the IR.
3. Provide a plugin registry for templates, review rules, report blocks, source importers, evidence validators, view renderers, and sync targets.
4. Provide built-in validators for graph integrity and completion gates.
5. Provide a filesystem writer that creates experiment, hypothesis, decision, source-card, and report files.
6. Provide a Markdown renderer for reports and status views.
7. Provide `researchctl apply`, `researchctl validate`, `researchctl check-done`, `researchctl render`, and `researchctl status` commands over the same core.
8. Include examples that external developers can copy to define projects and plugins.

### Out of scope for the first core version

1. GitHub, GitLab, Linear, Notion, or Jira synchronization.
2. Live dashboards.
3. Online source search.
4. Notebook execution.
5. Experiment execution through `simlab`.
6. Parquet or DuckDB result indexing.
7. Authentication, cloud storage, and device upload.
8. Rich web UI.

Those systems should be added as plugins or interpreters after the core graph has stabilized.

## 3. Current-state analysis

The current design already defines the operational pieces around `researchctl` and `simlab`:

1. Spec 01 defines `researchctl` as a CLI that creates experiment directories, validates metadata, manages hypotheses, creates decisions, and checks whether experiments are complete.
2. Spec 02 defines a canonical event and metric schema for simulation runs.
3. Spec 03 defines the simulator core around requests, tasks, devices, links, schedulers, and event emission.
4. Spec 04 defines the `simlab run` command and run manifest writer.

Those pieces are necessary but not sufficient. They define how to create and run experiments, but they do not yet define the project-level grammar that connects experiments to questions, sources, evidence, decisions, reports, and review rules. The new `researchctl` core fills that gap.

## 4. Gap analysis

The current project model has these gaps:

1. **No single project IR.** Experiment YAML, hypothesis registries, decision logs, and reports can drift because there is no shared graph model.
2. **No compositional grammar.** Users can create files, but they cannot express relationships fluently, such as `hypothesis(...).testedBy(...).evidence(...)`.
3. **No project plugin model.** External developers can add simulator metrics and policies, but there is no equivalent mechanism for adding review rules, report blocks, source importers, or custom project templates.
4. **No interpreter boundary.** Filesystem output, issue sync, status rendering, and report generation should be different interpretations of the same project graph, not separate ad hoc tools.
5. **No explicit completion semantics.** A done experiment should satisfy review rules. Those rules should be declarative, reusable, and extensible.
6. **No first-class evidence graph.** Run results, charts, source claims, failure cases, and reports should all become typed evidence linked to hypotheses and decisions.

The proposed design addresses these gaps by making the claim/evidence/decision graph the central product of `researchctl`.

## 5. Proposed architecture

### 5.1 Architecture overview

```mermaid
flowchart TB
  TS[TypeScript fluent API] --> IR[ResearchProjectSpec IR]
  YAML[YAML project files] --> IR
  CLI[researchctl CLI] --> IR

  IR --> VALIDATE[Validation engine]
  IR --> REGISTRY[Plugin registry]

  REGISTRY --> RULES[Review rule plugins]
  REGISTRY --> REPORTS[Report block plugins]
  REGISTRY --> SOURCES[Source importer plugins]
  REGISTRY --> VIEWS[View renderer plugins]
  REGISTRY --> SYNC[Sync target plugins]

  VALIDATE --> FS[Filesystem writer]
  VALIDATE --> STATUS[Status renderer]
  VALIDATE --> REPORTER[Markdown report renderer]
  VALIDATE --> CHECK[check-done engine]

  FS --> FILES[Project files]
  REPORTER --> DOCS[Reports]
  STATUS --> DASH[Terminal and Markdown status]
  CHECK --> GATES[Completion gates]
```

The core package owns only the IR, builders, registry, validators, and local interpreters. Everything that touches external systems should be a plugin.

### 5.2 Package boundaries

```text
packages/
  researchctl-core/
    src/
      spec.ts
      builder.ts
      registry.ts
      validate.ts
      graph.ts
      interpreters/
        filesystem.ts
        markdown.ts
        status.ts
      rules/
        default-rules.ts
      templates/
        default-templates.ts
      cli/
        apply.ts
        validate.ts
        check-done.ts
        render.ts
        status.ts
    examples/
      01_simulation_sprint_project.ts
      02_source_to_experiment_pipeline.ts
      03_custom_review_rule_plugin.ts
      04_custom_report_block_plugin.ts
```

### 5.3 Stable core entities

The first core version should support these entities:

```text
Goal
  High-level objective.

Question
  A specific uncertainty that must be resolved.

Hypothesis
  A testable claim that can be supported, rejected, or left inconclusive.

WorkPackage
  An executable unit of work assigned to a person or team.

Experiment
  A structured procedure that produces evidence.

Source
  A paper, vendor doc, repo, benchmark, or note with extracted claims.

Evidence
  A run, metric, chart, failure case, source claim, report, or other artifact that informs a hypothesis.

Decision
  A conclusion based on evidence, with confidence and reversal condition.

Report
  A rendered document made from selected project graph nodes.

ReviewRule
  A reusable gate that determines whether an entity can advance state.

View
  A projection of the project graph: board, table, timeline, graph, or report.
```

## 6. Project IR

The IR should be serializable to JSON and YAML. TypeScript builders compile to this structure. CLI commands can read or write this structure. Plugins should receive this structure as their stable input.

```ts
export type JsonValue =
  | string
  | number
  | boolean
  | null
  | JsonValue[]
  | { [key: string]: JsonValue };

export type JsonObject = { [key: string]: JsonValue };

export type Id =
  | `GOAL-${number}`
  | `Q-${number}`
  | `H-${number}`
  | `WP-${number}`
  | `EXP-${number}`
  | `SRC-${number}`
  | `EVD-${number}`
  | `DEC-${number}`
  | `RPT-${number}`
  | string;

export type Status =
  | "draft"
  | "planned"
  | "active"
  | "blocked"
  | "running"
  | "analyzing"
  | "review"
  | "done"
  | "archived";

export type Priority = "P0" | "P1" | "P2" | "P3";
export type Confidence = "low" | "medium" | "high" | "unknown";

export interface ResearchProjectSpec {
  schemaVersion: 1;
  kind: "ResearchProject";
  name: string;
  description?: string;

  plugins: PluginUseSpec[];

  goals: GoalSpec[];
  questions: QuestionSpec[];
  hypotheses: HypothesisSpec[];
  workPackages: WorkPackageSpec[];
  experiments: ExperimentSpec[];
  sources: SourceSpec[];
  evidence: EvidenceSpec[];
  decisions: DecisionSpec[];
  reports: ReportSpec[];
  reviewRules: ReviewRuleSpec[];
  views: ViewSpec[];

  metadata?: JsonObject;
}
```

### 6.1 Entity interfaces

```ts
export interface GoalSpec {
  id: Id;
  title: string;
  description?: string;
  status: Status;
  priority: Priority;
  asks: Id[];
  tags?: string[];
}

export interface QuestionSpec {
  id: Id;
  text: string;
  status: Status;
  priority: Priority;
  hypotheses: Id[];
  sourceRefs?: Id[];
  tags?: string[];
}

export interface HypothesisSpec {
  id: Id;
  claim: string;
  status: "open" | "supported" | "rejected" | "inconclusive" | "superseded";
  priority: Priority;
  testedBy: Id[];
  evidence: Id[];
  decisions: Id[];
  confidence: Confidence;
  reversalCondition?: string;
  tags?: string[];
}

export interface WorkPackageSpec {
  id: Id;
  title: string;
  kind:
    | "implementation"
    | "experiment"
    | "analysis"
    | "source_research"
    | "report"
    | "review"
    | "ops"
    | string;
  status: Status;
  priority: Priority;
  owner?: string;
  team?: string;
  dependsOn: Id[];
  blocks: Id[];
  inputs: Id[];
  outputs: Id[];
  acceptanceCriteria: string[];
  tags?: string[];
}
```

### 6.2 Experiment, source, evidence, and decision interfaces

```ts
export interface ExperimentSpec {
  id: Id;
  title: string;
  status: Status;
  priority: Priority;
  hypotheses: Id[];
  workPackages: Id[];
  configPath?: string;
  runbookPath?: string;
  expectedArtifacts: ArtifactExpectationSpec[];
  metrics: MetricExpectationSpec[];
  successCriteria: string[];
  tags?: string[];
}

export interface ArtifactExpectationSpec {
  type:
    | "run_manifest"
    | "summary"
    | "timeline"
    | "chart"
    | "report"
    | "decision"
    | "source_card"
    | string;
  required: boolean;
  description?: string;
}

export interface MetricExpectationSpec {
  name: string;
  unit?: string;
  required: boolean;
  threshold?: {
    op: "<" | "<=" | ">" | ">=" | "==" | "!=";
    value: number;
  };
}

export interface SourceSpec {
  id: Id;
  title: string;
  kind:
    | "paper"
    | "vendor_doc"
    | "repo"
    | "blog"
    | "benchmark"
    | "internal_note"
    | string;
  url?: string;
  localPath?: string;
  status: "unread" | "skimmed" | "read" | "extracted" | "rejected";
  claims: SourceClaimSpec[];
  linkedHypotheses: Id[];
  linkedExperiments: Id[];
  tags?: string[];
}

export interface SourceClaimSpec {
  id: string;
  text: string;
  confidence: Confidence;
  action?: string;
}

export interface EvidenceSpec {
  id: Id;
  kind:
    | "run"
    | "sweep"
    | "metric"
    | "chart"
    | "failure_case"
    | "source_claim"
    | "report"
    | string;
  status: "raw" | "processed" | "reviewed" | "accepted" | "rejected";
  supports: Id[];
  rejects: Id[];
  inconclusiveFor: Id[];
  artifactRefs: string[];
  summary?: string;
  confidence: Confidence;
  metadata?: JsonObject;
}

export interface DecisionSpec {
  id: Id;
  title: string;
  status: "draft" | "accepted" | "reversed" | "superseded";
  basedOn: Id[];
  conclusion: string;
  confidence: Confidence;
  reversalCondition: string;
  followUps: Id[];
  owner?: string;
}
```

### 6.3 Reports, review rules, and views

```ts
export interface ReportSpec {
  id: Id;
  title: string;
  kind: "one_pager" | "weekly" | "experiment_report" | "decision_report" | string;
  status: Status;
  includes: Id[];
  outputPath?: string;
  blocks: ReportBlockSpec[];
}

export type ReportBlockSpec =
  | { type: "summary"; title?: string }
  | { type: "hypotheses"; ids?: Id[] }
  | { type: "experiments"; ids?: Id[] }
  | { type: "evidence"; ids?: Id[] }
  | { type: "decisions"; ids?: Id[] }
  | { type: "open_questions"; ids?: Id[] }
  | { type: "source_cards"; ids?: Id[] }
  | { type: "risks"; title?: string }
  | { type: string; config?: JsonObject };

export interface ReviewRuleSpec {
  id: string;
  name: string;
  appliesTo: "experiment" | "hypothesis" | "decision" | "workPackage" | string;
  when?: JsonObject;
  requires: ReviewRequirementSpec[];
}

export interface ReviewRequirementSpec {
  type:
    | "has_owner"
    | "has_hypothesis"
    | "has_evidence"
    | "has_report"
    | "has_decision"
    | "has_artifact"
    | "has_reviewer"
    | "custom";
  config?: JsonObject;
}

export interface ViewSpec {
  id: string;
  title: string;
  kind: "board" | "table" | "timeline" | "report" | "graph" | string;
  source:
    | "workPackages"
    | "experiments"
    | "hypotheses"
    | "decisions"
    | "sources"
    | string;
  groupBy?: string;
  filter?: JsonObject;
  sortBy?: string[];
}
```

## 7. Fluent grammar API

The fluent API should make project construction readable and compositional. It should compile to `ResearchProjectSpec`; it should not own persistence or side effects directly.

```ts
export interface Researchctl {
  project(name: string): ProjectBuilder;
  fromSpec(spec: ResearchProjectSpec): ProjectBuilder;
  plugin(plugin: ResearchProjectPlugin): this;
}

export interface ProjectBuilder {
  use(plugin: ResearchProjectPlugin | string, config?: JsonObject): this;
  describe(description: string): this;

  goal(title: string, build?: (g: GoalBuilder) => GoalBuilder): this;
  question(text: string, build?: (q: QuestionBuilder) => QuestionBuilder): this;
  hypothesis(claim: string, build?: (h: HypothesisBuilder) => HypothesisBuilder): this;
  workPackage(title: string, build?: (w: WorkPackageBuilder) => WorkPackageBuilder): this;
  experiment(title: string, build?: (e: ExperimentBuilder) => ExperimentBuilder): this;
  source(title: string, build?: (s: SourceBuilder) => SourceBuilder): this;
  evidence(summary: string, build?: (e: EvidenceBuilder) => EvidenceBuilder): this;
  decision(title: string, build?: (d: DecisionBuilder) => DecisionBuilder): this;
  report(title: string, build?: (r: ReportBuilder) => ReportBuilder): this;
  reviewRule(name: string, build: (r: ReviewRuleBuilder) => ReviewRuleBuilder): this;
  view(title: string, build: (v: ViewBuilder) => ViewBuilder): this;

  toSpec(): ResearchProjectSpec;
  validate(): ProjectValidationResult;
  write(options?: ProjectWriteOptions): Promise<ProjectWriteResult>;
  render(options?: ProjectRenderOptions): Promise<ProjectRenderResult>;
  sync(options?: ProjectSyncOptions): Promise<ProjectSyncResult>;
}
```

### 7.1 Builder interfaces

```ts
export interface GoalBuilder {
  id(id: Id): this;
  description(text: string): this;
  priority(priority: Priority): this;
  status(status: Status): this;
  asks(...questionIds: Id[]): this;
  tag(...tags: string[]): this;
}

export interface QuestionBuilder {
  id(id: Id): this;
  priority(priority: Priority): this;
  status(status: Status): this;
  hypothesize(...hypothesisIds: Id[]): this;
  sources(...sourceIds: Id[]): this;
  tag(...tags: string[]): this;
}

export interface HypothesisBuilder {
  id(id: Id): this;
  priority(priority: Priority): this;
  status(status: HypothesisSpec["status"]): this;
  testedBy(...experimentIds: Id[]): this;
  evidence(...evidenceIds: Id[]): this;
  decision(...decisionIds: Id[]): this;
  confidence(confidence: Confidence): this;
  reversalCondition(condition: string): this;
  tag(...tags: string[]): this;
}

export interface WorkPackageBuilder {
  id(id: Id): this;
  kind(kind: WorkPackageSpec["kind"]): this;
  priority(priority: Priority): this;
  status(status: Status): this;
  owner(owner: string): this;
  team(team: string): this;
  dependsOn(...ids: Id[]): this;
  blocks(...ids: Id[]): this;
  input(...ids: Id[]): this;
  output(...ids: Id[]): this;
  accepts(...criteria: string[]): this;
  tag(...tags: string[]): this;
}
```

```ts
export interface ExperimentBuilder {
  id(id: Id): this;
  priority(priority: Priority): this;
  status(status: Status): this;
  tests(...hypothesisIds: Id[]): this;
  implementedBy(...workPackageIds: Id[]): this;
  config(path: string): this;
  runbook(path: string): this;
  expectsArtifact(type: ArtifactExpectationSpec["type"], options?: {
    required?: boolean;
    description?: string;
  }): this;
  metric(name: string, options?: {
    unit?: string;
    required?: boolean;
    threshold?: MetricExpectationSpec["threshold"];
  }): this;
  success(...criteria: string[]): this;
  tag(...tags: string[]): this;
}

export interface SourceBuilder {
  id(id: Id): this;
  kind(kind: SourceSpec["kind"]): this;
  url(url: string): this;
  localPath(path: string): this;
  status(status: SourceSpec["status"]): this;
  claim(text: string, options?: {
    id?: string;
    confidence?: Confidence;
    action?: string;
  }): this;
  linksHypothesis(...ids: Id[]): this;
  linksExperiment(...ids: Id[]): this;
  tag(...tags: string[]): this;
}
```

## 8. Plugin API

Plugins should add behavior without modifying the core. They should be ordinary packages that register components.

```ts
export interface ResearchProjectPlugin {
  name: string;
  version: string;
  register(registry: ResearchProjectRegistry): void;
}

export interface ResearchProjectRegistry {
  template(name: string, factory: TemplateFactory): void;
  reviewRule(type: string, factory: ReviewRuleFactory): void;
  reportBlock(type: string, factory: ReportBlockFactory): void;
  sourceImporter(type: string, factory: SourceImporterFactory): void;
  evidenceValidator(type: string, factory: EvidenceValidatorFactory): void;
  viewRenderer(type: string, factory: ViewRendererFactory): void;
  syncTarget(type: string, factory: SyncTargetFactory): void;
}
```

### 8.1 Plugin component contracts

```ts
export interface ProjectTemplate {
  apply(project: ProjectBuilder): ProjectBuilder;
}

export interface ReviewRule {
  check(project: ResearchProjectSpec, entityId: Id): ReviewCheckResult;
}

export interface ReviewCheckResult {
  ok: boolean;
  errors: string[];
  warnings: string[];
}

export interface ReportBlockRenderer {
  render(project: ResearchProjectSpec, block: ReportBlockSpec): string | Promise<string>;
}

export interface SourceImporter {
  import(input: SourceImportInput): SourceSpec[] | Promise<SourceSpec[]>;
}

export interface SourceImportInput {
  query?: string;
  url?: string;
  path?: string;
  metadata?: JsonObject;
}

export interface EvidenceValidator {
  validate(project: ResearchProjectSpec, evidence: EvidenceSpec): ReviewCheckResult;
}

export interface ViewRenderer {
  render(project: ResearchProjectSpec, view: ViewSpec): string | Promise<string>;
}

export interface SyncTarget {
  push(project: ResearchProjectSpec): Promise<SyncResult>;
  pull?(): Promise<ResearchProjectSpec>;
}

export interface SyncResult {
  ok: boolean;
  created: number;
  updated: number;
  errors: string[];
}
```

## 9. Validation model

Validation has two layers.

### 9.1 Structural validation

Structural validation checks that the graph is well-formed:

1. IDs are unique across the project.
2. References point to existing entities.
3. Required fields exist.
4. Entity statuses are valid.
5. Dependencies do not contain cycles unless explicitly allowed.
6. Reports include existing entities.
7. Review rules reference known requirement types.

### 9.2 Review validation

Review validation checks whether an entity may advance to a target state. For example, an experiment may not become `done` unless it has linked evidence, a report, and a decision.

Default rules:

```text
Done experiment requires:
  - at least one linked hypothesis or exploratory tag
  - at least one evidence item
  - required artifacts satisfied
  - required metrics listed
  - non-empty success criteria
  - decision linked or expected
  - owner assigned

Accepted decision requires:
  - at least one evidence item
  - conclusion text
  - confidence value
  - reversal condition

Supported or rejected hypothesis requires:
  - at least one evidence item
  - at least one decision or status note
```

## 10. CLI commands over the grammar

The CLI should be a thin interpreter over the core.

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

### 10.1 `researchctl apply`

`apply` should compile a TypeScript project definition or read a YAML spec, validate it, and write the corresponding filesystem layout.

```text
project.ts -> ProjectSpec -> validate -> filesystem writer -> files
```

Pseudocode:

```ts
async function applyProject(inputPath: string, options: ApplyOptions) {
  const project = await loadProject(inputPath);
  const spec = project.toSpec ? project.toSpec() : project;

  const validation = validateProject(spec);
  if (!validation.ok && !options.force) {
    throw new ValidationError(validation.errors);
  }

  const plan = buildFilesystemPlan(spec, options.outputDir);
  if (options.dryRun) {
    return plan;
  }

  await writeFilesystemPlan(plan);
  return { ok: true, filesWritten: plan.files.length };
}
```

### 10.2 `researchctl check-done`

`check-done` should run structural validation plus review rules for a single entity.

```ts
async function checkDone(project: ResearchProjectSpec, entityId: Id) {
  const entity = findEntity(project, entityId);
  const structural = validateProject(project);
  const applicableRules = findRulesForEntity(project, entity);

  const ruleResults = applicableRules.map(rule => rule.check(project, entityId));

  return combineValidationResults([structural, ...ruleResults]);
}
```

### 10.3 `researchctl render`

`render` should render reports and views through registered report-block and view-renderer plugins.

```ts
async function renderReport(project: ResearchProjectSpec, reportId: Id) {
  const report = findReport(project, reportId);
  const blocks = [];

  for (const block of report.blocks) {
    const renderer = registry.reportBlock(block.type);
    blocks.push(await renderer.render(project, block));
  }

  return blocks.join("\n\n");
}
```

## 11. Filesystem output

The first interpreter should write deterministic local files.

```text
research/
  project.yaml
  hypotheses.yaml
  decisions/
    DEC-001_<slug>.md
  sources/
    SRC-001_<slug>.yaml
  reports/
    RPT-001_<slug>.md
  views/
    team-board.md

experiments/
  EXP-001_<slug>/
    experiment.yaml
    README.md
    runbook.md
    decision.md
    artifacts.md
    config.yaml
```

The filesystem writer should be idempotent. It must not overwrite manually edited files unless `--force` is passed or the file is known to be generated.

Recommended generated-file header:

```text
<!-- generated-by: researchctl -->
<!-- source: research/project.yaml -->
<!-- entity: EXP-001 -->
```

## 12. Decision records

### Decision: ProjectSpec is the source of truth

- **Context:** The system must support a CLI, filesystem output, reports, dashboards, and future issue sync without duplicating project state across tools.
- **Options considered:** Store state in markdown files only; store state in issue tracker only; store state in a typed IR and render other outputs from it.
- **Decision:** Use `ResearchProjectSpec` as the source of truth.
- **Rationale:** A typed IR allows validation, graph traversal, plugin interpretation, and deterministic output generation. Markdown files remain useful renderings, but they should not define the semantics alone.
- **Consequences:** The system needs import/export and migration logic. Manual edits to generated markdown must either be blocked, preserved in non-generated regions, or treated as external notes.
- **Status:** proposed

### Decision: Fluent TypeScript API plus YAML IR

- **Context:** Users need a readable composition API, but generated project state must remain portable and tool-neutral.
- **Options considered:** YAML only; TypeScript only; TypeScript builder that emits YAML/JSON IR.
- **Decision:** Provide a fluent TypeScript builder and serialize the result to YAML/JSON IR.
- **Rationale:** TypeScript gives strong API ergonomics and plugin composition. YAML keeps the project inspectable, diffable, and usable from non-TypeScript tools.
- **Consequences:** The build path must execute TypeScript safely enough for local developer workflows. A future restricted declarative mode may be needed for untrusted project specs.
- **Status:** proposed

### Decision: Review rules are plugins

- **Context:** Completion criteria will vary across teams and project types.
- **Options considered:** Hard-code all validation rules; make review rules pure YAML; expose review rules as plugin components.
- **Decision:** Built-in rules cover the common path, and plugins may register custom review rules.
- **Rationale:** Review rules need code-level flexibility. Some checks inspect artifacts, reports, or external systems. A plugin contract keeps that flexibility isolated from the core.
- **Consequences:** The system must distinguish structural validation from plugin-defined review validation. Plugin failures must be reported clearly and should not corrupt project state.
- **Status:** proposed

### Decision: Filesystem writer comes before issue sync

- **Context:** The project needs immediate value without credentials, external services, or sync semantics.
- **Options considered:** Build issue sync first; build local filesystem output first; build only in-memory API first.
- **Decision:** Implement local filesystem output first.
- **Rationale:** Files are easy to inspect, version, diff, and review. They also provide stable fixtures for tests. Issue sync can become a later interpreter.
- **Consequences:** Teams may initially duplicate status in GitHub/GitLab manually. The local graph must remain the authoritative source until sync is implemented.
- **Status:** proposed

### Decision: Evidence is first-class

- **Context:** Research projects often produce charts, run manifests, reports, and source claims without linking them to hypotheses or decisions.
- **Options considered:** Attach artifacts directly to experiments; attach evidence directly to decisions; model evidence as its own entity.
- **Decision:** Model `EvidenceSpec` as a first-class entity.
- **Rationale:** Evidence can support, reject, or be inconclusive for different hypotheses. It can also be reused across reports and decisions.
- **Consequences:** More metadata is required, but result interpretation becomes explicit and auditable.
- **Status:** proposed

## 13. Examples

### 13.1 Simulation sprint project

```ts
import { researchctl, defaultResearchPlugin } from "@researchctl/core";

const project = researchctl
  .project("cpu-gpu-codesign-simulation-sprint")
  .use(defaultResearchPlugin())
  .describe(
    "Simulation-first research sprint for CPU/GPU/tiny-accelerator scheduling policies."
  )

  .goal("Build a minimal research simulation lab", g =>
    g
      .id("GOAL-001")
      .priority("P0")
      .asks("Q-001", "Q-002")
      .tag("simulation", "research-factory")
  )

  .question("When does accelerator offload beat CPU execution?", q =>
    q
      .id("Q-001")
      .priority("P0")
      .hypothesize("H-001")
      .tag("offload", "scheduling")
  )

  .hypothesis(
    "Accelerator offload wins only when compute cost dominates transfer and setup cost.",
    h =>
      h
        .id("H-001")
        .priority("P0")
        .testedBy("EXP-001")
        .confidence("unknown")
        .reversalCondition(
          "If accelerator wins for low-compute tasks under realistic setup cost."
        )
        .tag("offload", "break-even")
  )

  .workPackage("Implement simple simulator core", w =>
    w
      .id("WP-001")
      .kind("implementation")
      .priority("P0")
      .owner("Simulator Team")
      .accepts(
        "Can run fixed workload.",
        "Emits canonical events.",
        "Produces summary metrics."
      )
      .output("EXP-001")
  )

  .experiment("CPU versus accelerator break-even", e =>
    e
      .id("EXP-001")
      .priority("P0")
      .status("planned")
      .tests("H-001")
      .implementedBy("WP-001")
      .config("experiments/EXP-001/config.yaml")
      .runbook("experiments/EXP-001/runbook.md")
      .expectsArtifact("run_manifest", { required: true })
      .expectsArtifact("summary", { required: true })
      .expectsArtifact("decision", { required: true })
      .metric("latency.p95_ms", { unit: "ms", required: true })
      .metric("throughput.completed_rps", { required: true })
      .success(
        "Compare CPU-only, accelerator-only, and cost-model policies.",
        "Identify at least one offload break-even region.",
        "Write a decision with reversal condition."
      )
      .tag("offload", "P0")
  );

const spec = project.toSpec();
```

### 13.2 Source research to experiment pipeline

```ts
const project = researchctl
  .project("heterogeneous-inference-research")

  .source("CUDA Graphs documentation", s =>
    s
      .id("SRC-001")
      .kind("vendor_doc")
      .url("https://docs.nvidia.com/")
      .status("extracted")
      .claim(
        "Graph execution can reduce repeated launch overhead for fixed workloads.",
        {
          id: "C-001",
          confidence: "medium",
          action: "Create experiment varying launch overhead and graph reuse."
        }
      )
      .linksHypothesis("H-010")
      .tag("cuda", "launch-overhead", "source")
  )

  .question("When does launch overhead dominate inference latency?", q =>
    q
      .id("Q-010")
      .priority("P1")
      .sources("SRC-001")
      .hypothesize("H-010")
      .tag("launch-overhead")
  )

  .hypothesis(
    "For small repeated GPU tasks, graph-style execution improves p95 latency by reducing per-launch overhead.",
    h =>
      h
        .id("H-010")
        .priority("P1")
        .testedBy("EXP-010")
        .confidence("unknown")
        .reversalCondition(
          "If batching or CPU execution dominates graph-style launch optimization."
        )
  )

  .experiment("Launch overhead and graph reuse sweep", e =>
    e
      .id("EXP-010")
      .priority("P1")
      .tests("H-010")
      .config("experiments/EXP-010/config.yaml")
      .expectsArtifact("summary", { required: true })
      .expectsArtifact("chart", {
        required: true,
        description: "p95 latency versus launch overhead."
      })
      .metric("latency.p95_ms", { required: true })
      .metric("launch_overhead_fraction", { required: true })
      .success(
        "Show decision boundary where graph-style execution helps.",
        "Compare against CPU-only and standard GPU policies."
      )
  );
```

### 13.3 Custom review rule plugin

```ts
export function strictDecisionPlugin(): ResearchProjectPlugin {
  return {
    name: "strict-decision-rules",
    version: "0.1.0",

    register(registry: ResearchProjectRegistry): void {
      registry.reviewRule("accepted_decision_requires_reversal_condition", () => ({
        check(project: ResearchProjectSpec, entityId: Id) {
          const decision = project.decisions.find(d => d.id === entityId);

          if (!decision || decision.status !== "accepted") {
            return { ok: true, errors: [], warnings: [] };
          }

          if (!decision.reversalCondition?.trim()) {
            return {
              ok: false,
              errors: [
                `Decision ${decision.id} is accepted but has no reversal condition.`
              ],
              warnings: []
            };
          }

          if (decision.basedOn.length === 0) {
            return {
              ok: false,
              errors: [
                `Decision ${decision.id} is accepted but has no linked evidence.`
              ],
              warnings: []
            };
          }

          return { ok: true, errors: [], warnings: [] };
        }
      }));
    }
  };
}
```

## 14. Implementation phases

### Phase 0 - IR and validation

Deliverables:

1. TypeScript interfaces for `ResearchProjectSpec` and all entity types.
2. JSON Schema export.
3. Structural validation for IDs, references, required fields, and cycles.
4. Fixture projects for valid and invalid cases.

Acceptance criteria:

1. `validateProject(validProject)` passes.
2. Duplicate IDs fail.
3. Missing references fail.
4. Invalid statuses fail.

### Phase 1 - Fluent builder and filesystem writer

Deliverables:

1. Fluent TypeScript builder.
2. `toSpec()` serialization.
3. `researchctl apply project.ts`.
4. Deterministic filesystem writer.
5. Default experiment, source, decision, and report templates.

Acceptance criteria:

1. Example project compiles to valid YAML.
2. Files are written to deterministic paths.
3. Re-running `apply` is idempotent.
4. Existing hand-edited files are not overwritten without `--force`.

### Phase 2 - Review rules and reports

Deliverables:

1. Built-in review rules.
2. `researchctl check-done`.
3. Markdown report renderer.
4. Built-in report blocks for summary, hypotheses, experiments, evidence, decisions, source cards, and risks.

Acceptance criteria:

1. Incomplete experiments fail `check-done` with actionable errors.
2. Complete fixture experiment passes.
3. Reports render from the graph without manual assembly.

### Phase 3 - Plugin scaffolding

Deliverables:

1. Plugin registry.
2. `researchctl plugin new` scaffold.
3. Custom review rule example.
4. Custom report block example.
5. Plugin validation and error handling.

Acceptance criteria:

1. External plugin can register a review rule.
2. External plugin can register a report block.
3. Plugin failure reports a clear error without corrupting output.

### Phase 4 - Views and sync targets

Deliverables:

1. Board view renderer.
2. Table view renderer.
3. Graph view renderer.
4. Sync target interface.
5. Optional GitHub/GitLab sync prototype.

Acceptance criteria:

1. `researchctl status` produces a useful board from the graph.
2. Views are generated without extra state.
3. Sync target can be added as a plugin without core changes.

## 15. Test strategy

### 15.1 Unit tests

1. Builder creates expected IR.
2. IDs are preserved and auto-generated IDs are deterministic.
3. Structural validation catches duplicate IDs.
4. Structural validation catches missing references.
5. Review rule matching works by entity type and status.
6. Filesystem paths are deterministic.
7. Report blocks render expected Markdown.
8. Plugin registration resolves component types correctly.

### 15.2 Integration tests

1. `researchctl apply examples/01_simulation_sprint_project.ts` writes the expected tree.
2. `researchctl validate research/project.yaml` passes for valid fixtures.
3. `researchctl check-done EXP-001` fails before evidence and passes after evidence is added.
4. `researchctl render RPT-001` creates a report with expected sections.
5. A custom review rule plugin participates in validation.
6. A custom report block plugin renders into a report.

### 15.3 Golden tests

Maintain fixture projects:

```text
fixtures/
  valid_minimal_project/
  valid_simulation_sprint/
  invalid_duplicate_ids/
  invalid_missing_reference/
  incomplete_done_experiment/
  plugin_custom_review_rule/
```

Each fixture should have expected validation output and expected rendered files.

### 15.4 Compatibility tests

1. Project YAML generated by the builder can be read back into the builder.
2. Older schema versions either migrate or fail with a clear error.
3. Unknown plugin components fail during validation, not during partial file writing.

## 16. Risks, alternatives, and open questions

### 16.1 Risks

1. **The fluent API could become too large.** Keep the first version narrow and rely on `metadata` fields for non-core extensions.
2. **Generated files and hand edits can conflict.** Use generated-file headers and avoid overwriting non-generated files by default.
3. **TypeScript project execution can run arbitrary code.** Treat TypeScript project files as trusted local developer inputs. Add a declarative YAML-only mode for untrusted contexts.
4. **Review rules can become inconsistent across plugins.** Built-in rules should remain conservative, and plugin rule output should always include actionable errors.
5. **Graph state can drift from experiment run outputs.** Evidence importers should later read `simlab` manifests and add evidence nodes automatically.

### 16.2 Alternatives considered

1. **Markdown-only project model.** This is easy to read but hard to validate and sync.
2. **Issue-tracker-only model.** This uses existing project-management tools but makes local reproducibility and offline work harder.
3. **Database-first model.** This enables queries but adds operational complexity too early.
4. **YAML-only declarative model.** This is portable, but less expressive for templates, plugins, and reusable project construction.

### 16.3 Open questions

1. Should ID allocation be global across entity types or per entity prefix?
2. Should generated Markdown preserve hand-edited regions through fenced markers?
3. Should `researchctl apply` execute TypeScript directly or require precompiled JavaScript?
4. Should source cards be stored as YAML, Markdown with frontmatter, or both?
5. Should evidence nodes be manually written first, or imported from `simlab` run manifests in Phase 2?
6. What is the minimum issue tracker sync contract that will not constrain future GitHub, GitLab, Linear, and Jira implementations?

## 17. First implementation target

The first shippable version should prove the grammar and plugin boundaries.

```text
V0 must support:
  - ProjectSpec IR
  - Fluent project builder
  - project.toSpec()
  - project.validate()
  - researchctl apply
  - researchctl validate
  - researchctl check-done
  - researchctl render
  - filesystem output
  - built-in review rules
  - built-in report blocks
  - custom review rule plugin example
  - custom report block plugin example
```

It should not support external service sync. It should not run experiments. It should not index result lakes. Those belong to later interpreters.

## 18. Key points

- `researchctl` should manage a claim/evidence/decision graph, not just a directory tree.
- `ResearchProjectSpec` should be the source of truth for validation, rendering, status, and future sync.
- The fluent TypeScript API should compile to YAML/JSON IR so the project remains inspectable and portable.
- Review rules should be plugins because completion semantics vary by team and project type.
- The first interpreter should be local filesystem output because it is easy to version, diff, and test.
- Evidence should be first-class because the same result can support, reject, or be inconclusive for different hypotheses.

## 19. References

- Spec 01 - Research CLI and Experiment Template.
- Spec 02 - Event and Metric Schema.
- Spec 03 - Discrete-Event Simulator Core.
- Spec 04 - `simlab run` and Manifest Writer.
- Uploaded writing style guide for structure, decision records, and evidence-backed design prose.
- Uploaded deliverable checklist for validation and handoff expectations.
