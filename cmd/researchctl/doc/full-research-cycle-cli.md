---
Title: "Full CLI research cycle with researchctl and codesign"
Slug: "research-cycle-cli"
Short: "Plan a research question, run a codesign experiment, attach generated evidence, and render a report from the CLI."
Topics:
- researchctl
- codesign
- experiments
- tutorial
Commands:
- validate
- status
- apply
- render
- experiment run
- experiment import-manifest
Flags:
- project
- out
- events
- project-id
- dry-run
IsTopLevel: false
IsTemplate: false
ShowPerDefault: true
SectionType: Tutorial
---

A complete research cycle starts with a question, turns that question into a structured research graph, runs an executable experiment, records the generated evidence, and renders a report. `researchctl` owns the research graph and report workflow. `codesign` owns deterministic CPU/GPU simulation experiments that produce artifacts you can cite as evidence.

This tutorial uses only CLI commands. It creates a small offload break-even study in `/tmp`, validates the project graph, runs a JavaScript codesign experiment, plans an evidence import from the generated run manifest, and renders the report skeleton. The same pattern scales to larger `experiments-js/ch*/` programs.

## What you will build

The finished workspace contains two source files and generated evidence artifacts. The project file describes the investigation. The experiment file executes a concrete simulation loop.

```text
/tmp/researchctl-cycle-tutorial/
  project.js                 # researchctl project graph
  offload-study.js           # codesign experiment program
  artifacts/offload/         # generated run evidence
  generated/                 # dry-run/apply output target
  report.md                  # rendered report skeleton
```

The workflow teaches a practical boundary:

| Layer | Use it for | Source of truth |
| --- | --- | --- |
| `researchctl` project | Goals, questions, hypotheses, planned experiments, reports | `project.js`, `project.yaml`, or `project.json` |
| `codesign` experiment | Device/workload/policy simulation and metrics | `experiment.js` |
| generated artifacts | Evidence from a specific run | `run.yaml`, `run_manifest.yaml`, `events.yaml`, `program_manifest.yaml` |
| rendered report | Human-facing explanation of the current graph | Markdown from `researchctl render` |

## Prerequisites

You need the `researchctl` CLI in your `PATH`. If you are working inside the repository instead of using an installed binary, replace each `researchctl` command with:

```bash
GOWORK=off go run ./cmd/researchctl
```

The tutorial writes only to `/tmp/researchctl-cycle-tutorial`, so it is safe to rerun after removing that directory.

## Step 1 — Create a clean tutorial workspace

A dedicated workspace keeps project source, experiment source, and generated artifacts separate from your repository checkout. This makes it obvious which files are authored inputs and which files are generated evidence.

```bash
rm -rf /tmp/researchctl-cycle-tutorial
mkdir -p /tmp/researchctl-cycle-tutorial
cd /tmp/researchctl-cycle-tutorial
```

## Step 2 — Write the research project

A research project is the study plan. It does not run simulations. It names the goal, question, hypothesis, planned experiment, and report that will later refer to generated evidence.

Create `project.js`:

```bash
cat > project.js <<'EOF'
const { project } = require("researchctl");

module.exports = project("PRJ-OFFLOAD-BREAKEVEN", "Offload break-even study")
  .goal("Decide when accelerator offload pays for inference", g => g.id("G-OFFLOAD"))
  .question("When does accelerator setup overhead stop dominating latency?", q => q
    .id("Q-OFFLOAD")
    .hypothesize("H-OFFLOAD"))
  .hypothesis("The accelerator wins once request compute is large enough to amortize setup overhead", h => h
    .id("H-OFFLOAD")
    .testedBy("EXP-OFFLOAD"))
  .experiment("CPU versus accelerator offload sweep", e => e
    .id("EXP-OFFLOAD")
    .status("planned")
    .tests("H-OFFLOAD")
    .metric("latency_p95", { required: true })
    .metric("tasks_by_device", { required: true }))
  .report("Offload decision memo", r => r
    .id("R-OFFLOAD")
    .includes("G-OFFLOAD")
    .includes("EXP-OFFLOAD")
    .block("summary")
    .block("evidence"));
EOF
```

This file uses `require("researchctl")`. Project loading intentionally does not expose `require("codesign")`; project files define the graph and should not run simulations or write artifacts.

## Step 3 — Validate and inspect the project graph

Validation checks the graph shape before any experiment work begins. It catches duplicate IDs, invalid references, missing fields, and schema problems early.

```bash
researchctl validate project.js --output json
```

A valid project returns no issues:

```json
{
  "issues": null
}
```

Summarize the project to confirm that the graph contains the entities you expect:

```bash
researchctl status --project project.js --output yaml
```

Expected shape:

```yaml
name: Offload break-even study
counts:
  experiments: 1
  goals: 1
  hypotheses: 1
  questions: 1
  reports: 1
statuses:
  draft: 3
  planned: 1
```

The exact ordering of map keys can differ, but the counts should match the project you wrote.

## Step 4 — Preview generated project files

`apply` materializes a research graph into deterministic local files. Start with `--dry-run` so you can inspect the planned writes before touching the filesystem.

```bash
researchctl apply project.js \
  --dry-run \
  --out generated \
  --output json
```

Use the dry-run plan to check where researchctl would create project files. When the plan looks right, run the same command without `--dry-run`:

```bash
researchctl apply project.js --out generated --output json
```

In a real project, the generated directory becomes the structured workspace for generated project artifacts. Hand-authored analysis still belongs in normal source-controlled files or ticket docs.

## Step 5 — Write the codesign experiment program

A codesign experiment is executable evidence. It builds `CodesignRun` values, runs them through the simulator, writes YAML artifacts, and writes a small summary artifact.

Create `offload-study.js`:

```bash
cat > offload-study.js <<'EOF'
const codesign = require("codesign");
const ctx = codesign.context();

function buildRun(computeUnits) {
  return codesign.runSpec("offload compute=" + computeUnits)
    .experiment("EXP-OFFLOAD")
    .backend("cpu-sim")
    .topology(t => t
      .cpu("cpu0", { speed: 1 })
      .accelerator("accel0", { speed: 10, setupNs: 500 }))
    .workload(w => w
      .fixed({ count: 40, interarrivalNs: 100 })
      .stage("infer", { computeUnits, supportedDevices: ["cpu0", "accel0"] }))
    .policy("min_finish_time")
    .metrics(m => m
      .latencyP95("latency_p95")
      .tasksByDevice("tasks_by_device"));
}

const cases = [];
for (const computeUnits of [500, 2000, 10000]) {
  const run = buildRun(computeUnits);
  const validation = run.validate();
  if (validation.issues && validation.issues.length) {
    throw new Error(JSON.stringify(validation.issues, null, 2));
  }

  const result = run.run({ runId: "compute-" + computeUnits });
  codesign.writeArtifacts(run, result, {
    out: ctx.out,
    events: ctx.events,
    projectId: ctx.projectId,
  });

  cases.push({
    caseId: "compute-" + computeUnits,
    runId: result.runId,
    values: { computeUnits },
    metrics: result.metrics,
  });
}

const comparison = codesign.compareMetric(
  { sweepId: "offload-compute-loop", cases },
  "latency_p95",
  { baselineCase: "compute-500", lowerIsBetter: true }
);

codesign.writeYamlArtifact("experiment_summary", {
  experimentId: "EXP-OFFLOAD",
  hypothesisId: "H-OFFLOAD",
  cases,
  comparison,
}, { out: ctx.out, path: "experiment_summary.yaml" });
EOF
```

This file uses `require("codesign")`, so it is an experiment program, not a project file. The `codesign.context()` call reads CLI flags such as `--out`, `--events`, and `--project-id`. Plain JavaScript loops replace a separate sweep DSL.

## Step 6 — Run the experiment and write artifacts

Run experiment programs with `researchctl experiment run`. This uses the path-backed experiment runner, so relative imports and provenance work for larger files under `experiments-js/` as well.

```bash
researchctl experiment run offload-study.js \
  --out artifacts/offload \
  --events \
  --project-id OFFLOAD-TUTORIAL \
  --output yaml
```

The command returns the entry path, output directory, program manifest path, and runtime context:

```yaml
entry: /tmp/researchctl-cycle-tutorial/offload-study.js
out: /tmp/researchctl-cycle-tutorial/artifacts/offload
programManifestPath: program/program_manifest.yaml
context:
  entry: /tmp/researchctl-cycle-tutorial/offload-study.js
  out: /tmp/researchctl-cycle-tutorial/artifacts/offload
  events: true
  projectId: OFFLOAD-TUTORIAL
```

The generated output includes normalized run artifacts and program provenance:

```bash
find artifacts/offload -maxdepth 6 -type f | sort
```

Important files:

```text
artifacts/offload/program/program_manifest.yaml
artifacts/offload/experiment_summary.yaml
artifacts/offload/experiments/EXP-OFFLOAD/runs/compute-500_cpu-sim/run.yaml
artifacts/offload/experiments/EXP-OFFLOAD/runs/compute-500_cpu-sim/run_manifest.yaml
artifacts/offload/experiments/EXP-OFFLOAD/runs/compute-500_cpu-sim/events.yaml
```

The experiment summary is the first place to inspect the sweep result:

```bash
sed -n '1,120p' artifacts/offload/experiment_summary.yaml
```

## Step 7 — Plan an evidence import from a run manifest

A run manifest is generated evidence for one concrete simulator run. `import-manifest` currently plans graph patches in dry-run mode. This lets you inspect how a manifest would become evidence before mutating the project graph.

Choose one run manifest:

```bash
MANIFEST=$(find artifacts/offload -name run_manifest.yaml | sort | head -1)
echo "$MANIFEST"
```

Plan the import:

```bash
researchctl experiment import-manifest project.js "$MANIFEST" \
  --dry-run \
  --output yaml
```

Expected shape:

```yaml
projectName: Offload break-even study
experimentId: EXP-OFFLOAD
patches:
  - operation: add-evidence
    path: evidence
    reason: codesign run manifest can be attached as processed evidence
  - operation: update-experiment-status
    path: experiments[0].status
    reason: manifest contains all required experiment metrics
    value: review
```

The current command is intentionally a planning tool. It shows how generated evidence connects back to the research graph: the manifest references `EXP-OFFLOAD`, the project experiment tests `H-OFFLOAD`, and the planned evidence supports that hypothesis.

## Step 8 — Render the report skeleton

Rendering turns the current graph into Markdown. Before evidence import is made persistent, the report is still a skeleton, but it confirms that the report definition is valid and ready to receive evidence-backed writing.

```bash
researchctl render R-OFFLOAD --project project.js > report.md
sed -n '1,80p' report.md
```

Expected shape:

```markdown
# Offload decision memo

## Summary

| Kind | Count |
| --- | ---: |
| experiment | 1 |
| goal | 1 |
| hypothesis | 1 |
| question | 1 |
| report | 1 |

## Evidence

- No evidence selected.
```

In a full project, you would persist the evidence patch, write interpretation prose, and rerender or commit the final report. The key point is that `researchctl` keeps the claim/evidence/report graph coherent while `codesign` produces the experiment evidence.

## Complete command sequence

This compact sequence repeats the whole cycle after the two source files exist.

```bash
cd /tmp/researchctl-cycle-tutorial

researchctl validate project.js --output json
researchctl status --project project.js --output yaml
researchctl apply project.js --dry-run --out generated --output json
researchctl apply project.js --out generated --output json

researchctl experiment run offload-study.js \
  --out artifacts/offload \
  --events \
  --project-id OFFLOAD-TUTORIAL \
  --output yaml

MANIFEST=$(find artifacts/offload -name run_manifest.yaml | sort | head -1)
researchctl experiment import-manifest project.js "$MANIFEST" \
  --dry-run \
  --output yaml

researchctl render R-OFFLOAD --project project.js > report.md
```

## When to use each tool

Use `researchctl` when you are managing the structure of an investigation. It answers questions such as: What are we trying to learn? Which hypothesis does this experiment test? Which evidence supports the claim? What report should be rendered?

Use `codesign` when you are modeling runtime behavior. It answers questions such as: How does latency change when compute grows? Which device gets the work under this policy? How do metrics change across a loop of cases?

Use the REPL or workbench for scratch exploration. Use an experiment script when the result needs to be rerun, reviewed, committed, or cited. The script is the experiment source of truth; YAML artifacts are generated evidence.

## Troubleshooting

| Problem | Cause | Solution |
| --- | --- | --- |
| `require("codesign")` fails in `project.js` | Project loading intentionally exposes only `researchctl`. | Put simulator code in an experiment script and run it with `researchctl experiment run`. |
| `validation.issues.length` fails because `issues` is null | Valid runs can export `issues: null`. | Guard with `if (validation.issues && validation.issues.length)`. |
| `researchctl experiment run foo.yaml` fails | Authored YAML run files are no longer the experiment input. | Write a JavaScript experiment program and run `researchctl experiment run foo.js`. |
| Artifacts are written into the wrong directory | The script did not use `ctx.out` or the CLI omitted `--out`. | Pass `--out` and write artifacts with `{ out: ctx.out }`. |
| `import-manifest` refuses to run without `--dry-run` | The command currently plans graph patches but does not mutate project files. | Use `--dry-run`, inspect the plan, and apply/persist evidence with the project workflow once mutation support is added. |
| `render` shows no evidence | The import plan was not persisted into the project graph. | Treat the rendered report as a skeleton until evidence patches are applied. |

## See Also

- `researchctl-getting-started` — First steps for validation, apply, check, and render.
- `researchctl-js-user-guide` — JavaScript grammar for project graph files.
- `researchctl-js-api-reference` — Project builder API reference.
- `codesign-js-user-guide` — JavaScript experiment programs and artifact writing.
- `codesign-js-api-reference` — Codesign builder, runner, artifact, and comparison APIs.
- `codesign-experiments` — Codesign experiment command overview.
