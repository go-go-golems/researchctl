---
Title: "Researchctl JavaScript API Reference"
Slug: "researchctl-js-api-reference"
Short: "Reference for the require(\"researchctl\") project-graph builder API."
Topics:
- researchctl
- javascript
- api-reference
- project-graph
Commands:
- validate
- apply
- render
Flags: []
IsTopLevel: false
IsTemplate: false
ShowPerDefault: true
SectionType: GeneralTopic
---

The `require("researchctl")` module exposes a fluent builder for `ResearchProject` specs. It is available to trusted project JavaScript files loaded by `researchctl validate`, `researchctl apply`, `researchctl status`, and `researchctl render`.

This API only constructs and validates project graphs. It does not run experiments, access the filesystem directly, or expose the side-effectful `codesign` module during project loading.

## Module exports

| Export | Signature | Purpose |
| --- | --- | --- |
| `project` | `project(id: string, name: string): ProjectBuilder` | Creates a schema-v2 project builder with a stable authored project ID and display name. |
| `fromSpec` | `fromSpec(spec: ResearchProjectSpec): ProjectBuilder` | Wraps an existing plain project spec in a builder. |
| `validate` | `validate(specOrBuilder): ValidationResult` | Validates a plain spec or builder and returns structured issues. |

A builder can be exported directly because the loader calls `toSpec()` when needed.

```javascript
const { project, validate } = require("researchctl");

const p = project("PRJ-API-REFERENCE", "API reference example")
  .goal("Document the API", g => g.id("GOAL-DOCS"));

const result = validate(p);
module.exports = p;
```

## ProjectBuilder

`ProjectBuilder` owns the top-level graph. Every entity method appends one entity and returns the project builder, so calls can be chained.

| Method | Signature | Notes |
| --- | --- | --- |
| `describe` | `describe(text: string): this` | Sets the project description. |
| `goal` | `goal(title: string, build?: (g: GoalBuilder) => void): this` | Adds a goal. Defaults: status `draft`, priority `P2`. |
| `question` | `question(text: string, build?: (q: QuestionBuilder) => void): this` | Adds a question. Defaults: status `draft`, priority `P2`. |
| `hypothesis` | `hypothesis(claim: string, build?: (h: HypothesisBuilder) => void): this` | Adds a hypothesis. Defaults: status `open`, priority `P2`, confidence `unknown`. |
| `workPackage` | `workPackage(title: string, build?: (w: WorkPackageBuilder) => void): this` | Adds an implementation or research work package. |
| `experiment` | `experiment(title: string, build?: (e: ExperimentBuilder) => void): this` | Adds an experiment node. |
| `source` | `source(title: string, build?: (s: SourceBuilder) => void): this` | Adds a source. Defaults: status `unread`. |
| `evidence` | `evidence(summary: string, build?: (e: EvidenceBuilder) => void): this` | Adds evidence. Defaults: status `raw`. |
| `decision` | `decision(title: string, build?: (d: DecisionBuilder) => void): this` | Adds a decision. Defaults: status `proposed`, confidence `unknown`. |
| `report` | `report(title: string, build?: (r: ReportBuilder) => void): this` | Adds a renderable report. |
| `reviewRule` | `reviewRule(name: string, build?: (r: ReviewRuleBuilder) => void): this` | Adds a completion or review rule. |
| `view` | `view(title: string, build?: (v: ViewBuilder) => void): this` | Adds a saved view. |
| `toSpec` | `toSpec(): ResearchProjectSpec` | Returns the plain JSON-shaped project spec. |
| `validate` | `validate(): ValidationResult` | Validates the current builder state. |

## Entity builders

Entity builders mutate one entity and return that same entity builder. Use them inside the callback passed to the top-level method.

### GoalBuilder

| Method | Purpose |
| --- | --- |
| `id(value)` | Sets the stable entity ID. |
| `description(text)` | Adds explanatory text. |
| `priority(value)` | Sets priority such as `P1`, `P2`, or `P3`. |
| `status(value)` | Sets lifecycle status such as `draft`, `active`, `done`. |
| `asks(...questionIds)` | Links the goal to questions. |
| `tag(...tags)` | Adds tags. |

### QuestionBuilder

| Method | Purpose |
| --- | --- |
| `id(value)` | Sets the stable entity ID. |
| `priority(value)` | Sets priority. |
| `status(value)` | Sets lifecycle status. |
| `hypothesize(...hypothesisIds)` | Links hypotheses that answer the question. |
| `sources(...sourceIds)` | Links sources that inform the question. |
| `tag(...tags)` | Adds tags. |

### HypothesisBuilder

| Method | Purpose |
| --- | --- |
| `id(value)` | Sets the stable entity ID. |
| `priority(value)` | Sets priority. |
| `status(value)` | Sets hypothesis status, commonly `open`, `supported`, or `rejected`. |
| `testedBy(...experimentIds)` | Links experiments that test the hypothesis. |
| `evidence(...evidenceIds)` | Links evidence. |
| `decision(...decisionIds)` | Links decisions based on the hypothesis. |
| `confidence(value)` | Sets confidence, for example `unknown`, `low`, `medium`, `high`. |
| `reversalCondition(text)` | Records what would change the conclusion. |
| `tag(...tags)` | Adds tags. |

### WorkPackageBuilder

| Method | Purpose |
| --- | --- |
| `id(value)` | Sets the stable entity ID. |
| `kind(value)` | Classifies work, for example `implementation`, `research`, or `docs`. |
| `priority(value)` | Sets priority. |
| `status(value)` | Sets lifecycle status. |
| `owner(value)` | Assigns an owner. |
| `team(value)` | Assigns a team. |
| `dependsOn(...ids)` | Records dependencies. |
| `blocks(...ids)` | Records work blocked by this package. |
| `input(...ids)` | Links input entities. |
| `output(...ids)` | Links output entities. |
| `accepts(...criteria)` | Adds acceptance criteria. |
| `tag(...tags)` | Adds tags. |

### ExperimentBuilder

| Method | Purpose |
| --- | --- |
| `id(value)` | Sets the stable entity ID. |
| `priority(value)` | Sets priority. |
| `status(value)` | Sets lifecycle status. |
| `tests(...hypothesisIds)` | Links hypotheses under test. |
| `implementedBy(...workPackageIds)` | Links implementation work. |
| `config(path)` | Points to experiment configuration such as a `CodesignRun` YAML file. |
| `runbook(path)` | Points to run instructions. |
| `expectsArtifact(type, options?)` | Adds an expected artifact. Options: `{ required?: boolean, description?: string }`. |
| `metric(name, options?)` | Adds an expected metric. Options: `{ unit?: string, required?: boolean }`. |
| `success(...criteria)` | Adds success criteria. |
| `tag(...tags)` | Adds tags. |

### SourceBuilder

| Method | Purpose |
| --- | --- |
| `id(value)` | Sets the stable entity ID. |
| `kind(value)` | Sets source kind such as `paper`, `markdown`, `url`, or `code`. |
| `url(value)` | Sets the remote URL. |
| `localPath(value)` | Sets a local source path. |
| `status(value)` | Sets source status. |
| `claim(text, options?)` | Adds a source claim. Options: `{ id?: string, confidence?: string, action?: string }`. |
| `linksHypothesis(...ids)` | Links source to hypotheses. |
| `linksExperiment(...ids)` | Links source to experiments. |
| `tag(...tags)` | Adds tags. |

### EvidenceBuilder

| Method | Purpose |
| --- | --- |
| `id(value)` | Sets the stable entity ID. |
| `kind(value)` | Sets evidence kind, such as `raw`, `processed`, or `measurement`. |
| `status(value)` | Sets evidence review status. |
| `supports(...hypothesisIds)` | Records supported hypotheses. |
| `rejects(...hypothesisIds)` | Records rejected hypotheses. |
| `inconclusiveFor(...hypothesisIds)` | Records hypotheses not resolved by this evidence. |
| `artifact(...paths)` | Links artifact paths. |
| `source(...sourceIds)` | Links source entities. |
| `tag(...tags)` | Adds tags. |

### DecisionBuilder

| Method | Purpose |
| --- | --- |
| `id(value)` | Sets the stable entity ID. |
| `status(value)` | Sets decision status, such as `proposed` or `accepted`. |
| `conclusion(text)` | Records the decision outcome. |
| `evidence(...ids)` | Links supporting evidence. |
| `confidence(value)` | Sets confidence. |
| `reversalCondition(text)` | Records what would reverse the decision. |
| `supersedes(...decisionIds)` | Links older decisions replaced by this one. |
| `followUp(...ids)` | Links follow-up work. |
| `tag(...tags)` | Adds tags. |

### ReportBuilder

| Method | Purpose |
| --- | --- |
| `id(value)` | Sets the report ID used by `researchctl render`. |
| `status(value)` | Sets report status. |
| `description(text)` | Describes the report audience and scope. |
| `includes(...ids)` | Lists graph entities included by the report. |
| `block(type, ...refs)` | Adds a report block, optionally scoped to refs. |
| `tag(...tags)` | Adds tags. |

Common block types include `summary`, `hypotheses`, `experiments`, `evidence`, `decisions`, `source-cards`, `codesign-metrics`, and `risks`.

### ReviewRuleBuilder

| Method | Purpose |
| --- | --- |
| `id(value)` | Sets the rule ID. |
| `type(value)` | Sets the rule implementation type. |
| `appliesTo(...kinds)` | Selects entity kinds the rule checks. |
| `targetState(value)` | Records the state the rule gates or recommends. |

### ViewBuilder

| Method | Purpose |
| --- | --- |
| `id(value)` | Sets the view ID. |
| `type(value)` | Sets the view type. |
| `description(text)` | Describes the saved view. |
| `refs(...ids)` | Lists entity refs included in the view. |

## ValidationResult

Validation returns structured issues instead of throwing for ordinary graph problems.

```typescript
type ValidationResult = {
  issues: Array<{
    severity: string;
    code: string;
    path: string;
    entityId?: string;
    message: string;
  }>;
};
```

Treat `severity === "error"` as blocking. Warnings identify incomplete or plugin-dependent graph features that may still be valid in a larger runtime.

## Failure modes and constraints

| Constraint | Why it exists | What to do |
| --- | --- | --- |
| JavaScript files are trusted code | The loader executes the file to produce a graph. | Only load files from trusted repositories or collaborators. |
| Only `researchctl` is exposed during project load | Project loading must not run simulations or write artifacts. | Use `researchctl experiment` or an explicit workbench runtime for execution. |
| IDs should be stable | Generated files and graph links depend on stable IDs. | Set `.id(...)` on every entity that other entities reference. |
| Validation is separate from building | Builders allow incremental construction. | Run `validate()` or `researchctl validate` before applying output. |

## See Also

- `researchctl-js-user-guide`
- `researchctl-project-yaml`
- `researchctl-validation-rules`
- `codesign-js-api-reference`
