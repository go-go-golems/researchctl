---
Title: "Researchctl JavaScript User Guide"
Slug: "researchctl-js-user-guide"
Short: "Build research project graphs with the trusted require(\"researchctl\") JavaScript grammar."
Topics:
- researchctl
- javascript
- go-go-goja
- project-graph
Commands:
- validate
- apply
- render
Flags: []
IsTopLevel: false
IsTemplate: false
ShowPerDefault: true
SectionType: Tutorial
---

The `researchctl` JavaScript API builds the same research project graph that YAML and JSON project files describe. Use it when a project benefits from reusable fragments, generated IDs, repeated evidence patterns, or templates shared across related investigations.

The API is intentionally narrow in project-loading contexts. A trusted project `.js` file can `require("researchctl")`, but it cannot `require("codesign")`, run experiments, or write artifacts during project load. That boundary keeps graph loading predictable while still letting authors use JavaScript as a graph-construction language.

## When to use JavaScript instead of YAML

Choose JavaScript when the project has repetition or generation logic that would make YAML noisy. The builder API lets you keep the graph readable while extracting repeated status, priority, tags, source links, or report blocks into ordinary functions.

Choose YAML when the graph is mostly hand-authored data and should remain easy to edit without executing code.

| Use JavaScript when | Use YAML when |
| --- | --- |
| Several entities share the same structure. | The project is small and mostly static. |
| IDs, tags, or links are generated from data. | Reviewers prefer a data-only diff. |
| You want reusable project templates. | The file may come from an untrusted source. |

## Minimal project

A project file exports either a builder or the plain spec returned by `toSpec()`. Exporting the builder is usually nicer because validation commands can still call `toSpec()` internally.

```javascript
const { project } = require("researchctl");

module.exports = project("PRJ-ACCELERATOR-OFFLOAD", "Accelerator offload investigation")
  .describe("Track claims, evidence, experiments, and decisions for an offload study.")
  .goal("Choose the first backend", g => g
    .id("GOAL-001")
    .status("active")
    .priority("P1")
    .asks("Q-001"))
  .question("Does the simulator predict the observed break-even point?", q => q
    .id("Q-001")
    .status("active")
    .priority("P1")
    .hypothesize("H-001"))
  .hypothesis("The CPU simulator is sufficient for first-order offload tradeoffs", h => h
    .id("H-001")
    .status("open")
    .priority("P1")
    .confidence("unknown"))
  .experiment("Run the offload break-even sweep", e => e
    .id("EXP-001")
    .status("planned")
    .priority("P1")
    .tests("H-001")
    .config("experiments/EXP-001/run.yaml")
    .expectsArtifact("codesign_manifest")
    .metric("latency_p95", { unit: "ns" })
    .success("Manifest contains latency_p95 and tasks_by_device metrics"));
```

Run the usual project commands against the JavaScript file:

```bash
researchctl validate project.js
researchctl apply project.js --out research --dry-run
researchctl render RPT-001 --project project.js
```

## Generate an xgoja workbench host

Use xgoja when you want a standalone binary that exposes `require("researchctl")` to `run`, `repl`, or `jsverbs` commands. The repository ships a provider package and an example spec:

```bash
xgoja doctor -f examples/xgoja/researchctl-jsverbs/xgoja.yaml
xgoja build -f examples/xgoja/researchctl-jsverbs/xgoja.yaml
./dist/researchctl-jsverbs verbs research validate-fixture-project
```

The xgoja example deliberately selects both `researchctl` and `codesign` for workbench use. The normal project loader still exposes only `researchctl`.

## Reusable fragments

JavaScript is most useful when you define small functions that receive entity builders. Keep fragments focused: one fragment should apply one policy, one tagging convention, or one repeated set of links.

```javascript
const { project } = require("researchctl");

const p1 = b => b.priority("P1").status("active").tag("codesign", "runtime");
const sourceClaim = (id, confidence) => s => s
  .claim(`Claim ${id} from the source`, { id, confidence })
  .tag("source-claim");

module.exports = project("PRJ-FRAGMENTED", "Fragmented project")
  .goal("Make the work reproducible", g => p1(g).id("GOAL-REPRO"))
  .source("Reference design note", s => sourceClaim("SRC-CLAIM-001", "medium")(s)
    .id("SRC-001")
    .kind("markdown")
    .localPath("docs/reference.md"));
```

This pattern keeps generated graph files deterministic while avoiding copy/paste drift between entities.

## Model the research lifecycle

The graph becomes useful when entities are linked. A good JavaScript project does not only list nodes; it records how questions motivate hypotheses, how experiments test hypotheses, how evidence supports or rejects claims, and how decisions depend on evidence.

```javascript
module.exports = project("PRJ-LIFECYCLE", "Lifecycle example")
  .question("Which scheduler policy should ship?", q => q
    .id("Q-SCHED")
    .hypothesize("H-MIN-FINISH"))
  .hypothesis("Min-finish-time scheduling reduces p95 latency", h => h
    .id("H-MIN-FINISH")
    .testedBy("EXP-SCHED-SWEEP"))
  .experiment("Compare scheduler policies", e => e
    .id("EXP-SCHED-SWEEP")
    .tests("H-MIN-FINISH")
    .expectsArtifact("codesign_manifest")
    .metric("latency_p95", { unit: "ns" }))
  .evidence("Sweep manifest shows lower p95 for min-finish-time", e => e
    .id("E-SCHED-001")
    .kind("processed")
    .status("reviewed")
    .supports("H-MIN-FINISH")
    .artifact("artifacts/experiments/EXP-SCHED-SWEEP/runs/run-001_cpu-sim/run_manifest.yaml"))
  .decision("Use min-finish-time as the baseline scheduler", d => d
    .id("D-SCHED-BASELINE")
    .status("accepted")
    .confidence("medium")
    .evidence("E-SCHED-001")
    .conclusion("Use min-finish-time until hardware traces contradict the simulator."));
```

## Reports and review rules

Reports define what `researchctl render` should include. Review rules define completion gates that `researchctl check-done` and report rendering can use to explain missing work.

```javascript
module.exports = project("PRJ-REPORT", "Report example")
  .report("Codesign status report", r => r
    .id("RPT-CODESIGN")
    .status("active")
    .description("Summarize hypotheses, experiments, evidence, and codesign metrics.")
    .includes("GOAL-001", "H-001", "EXP-001")
    .block("summary")
    .block("hypotheses", "H-001")
    .block("experiments", "EXP-001")
    .block("codesign-metrics", "EXP-001")
    .block("risks"))
  .reviewRule("Experiment requires reviewed evidence", rr => rr
    .id("RR-EXP-EVIDENCE")
    .type("experiment_has_reviewed_evidence")
    .appliesTo("experiment")
    .targetState("review"));
```

Unknown review rule types are treated as warnings by the core validator so future plugin-backed rules can appear in a project before their runtime adapter is available.

## Validate early

The builder is fluent, but it does not make every graph semantically valid. Call `validate()` inside tests or run `researchctl validate` in scripts so broken IDs, missing links, and invalid statuses are caught before generated files are applied.

```javascript
const { project } = require("researchctl");

const p = project("PRJ-VALIDATION", "Validation example")
  .goal("Pick a backend", g => g.id("GOAL-001").asks("Q-001"));

const result = p.validate();
if (result.issues.length > 0) {
  throw new Error(JSON.stringify(result.issues, null, 2));
}

module.exports = p;
```

## Troubleshooting

| Problem | Cause | Solution |
| --- | --- | --- |
| `require("codesign")` fails in a project file | Project loading exposes only `researchctl` to avoid side effects. | Run codesign scripts in an explicit workbench/jsverbs runtime, or use `researchctl experiment run` from the CLI. |
| `validate` reports duplicate IDs | A fragment or loop generated the same ID twice. | Centralize ID generation and include the entity kind or loop key in each ID. |
| Rendered reports omit an entity | The report does not include the entity ID or block type. | Add `.includes(...)` or a `.block(type, refs...)` entry to the report builder. |
| `apply` wants to rewrite many files | Generated output changed after JavaScript logic changed. | Review the dry-run patch plan before applying, and keep fragments deterministic. |

## See Also

- `researchctl-js-api-reference`
- `researchctl-project-yaml`
- `researchctl-validation-rules`
- `codesign-js-user-guide`
