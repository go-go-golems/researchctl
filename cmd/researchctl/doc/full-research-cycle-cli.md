---
Title: "Full CLI research cycle with researchctl and codesign"
Slug: "research-cycle-cli"
Short: "Plan a research question, run a codesign experiment through the laboratory, and render a report from the CLI."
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

This tutorial uses only CLI commands. It creates a small offload break-even study in `/tmp`, validates the project graph, runs a JavaScript codesign experiment through the authoritative laboratory, and renders the report skeleton. The same pattern scales to checked-in codesign descriptors, generic experiment plans, and reproducible analysis specifications.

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

A codesign experiment is executable evidence. The JavaScript file exports one pure `RunSpec`; the laboratory owns execution, retries, identities, observations, verified artifacts, and terminal summaries.

Create `offload-study.js`:

```bash
cat > offload-study.js <<'EOF'
const codesign = require("codesign");

module.exports = codesign.runSpec("offload compute=10000")
    .experiment("EXP-OFFLOAD")
    .backend("cpu-sim")
    .topology(t => t
      .cpu("cpu0", { speed: 1 })
      .accelerator("accel0", { speed: 10, setupNs: 500 }))
    .workload(w => w
      .fixed({ count: 40, interarrivalNs: 100 })
      .stage("infer", { computeUnits: 10000, supportedDevices: ["cpu0", "accel0"] }))
    .policy("min_finish_time")
    .metrics(m => m
      .latencyP95("latency_p95")
      .tasksByDevice("tasks_by_device"));
EOF
```

This file uses `require("codesign")`, so it is an experiment specification, not a project file. It deliberately does not call `.run()` or an artifact helper. Run separate authored specifications for distinct factor arms or replicates.

## Step 6 — Run the experiment and write artifacts

Initialize the project-local laboratory explicitly, then execute the specification through it.

```bash
researchctl lab init --project project.js
researchctl experiment run offload-study.js \
  --project project.js \
  --max-attempts 2 \
  --timeout 30s \
  --output yaml
```

The command returns laboratory-owned specification, run, attempt, status, and canonical export data:

```yaml
specificationId: sha256:...
runId: run_...
status: succeeded
selectedAttemptId: attempt_...
attempts:
  - id: attempt_...
    index: 1
    status: succeeded
```

Inspect the immutable ledger and verified project-local artifacts:

```bash
researchctl lab runs list --project project.js
researchctl lab runs show run_... --project project.js --output yaml
find .researchctl/artifacts -type f | sort
```

## Step 7 — Inspect the graph-linked run

Native execution inserts a project/experiment/run evidence link in the same transaction that creates the scientific run. No legacy manifest import is required.

Query the run and confirm its canonical specification, attempts, events, artifacts, scalar/object metrics, trace, summaries, and `EXP-OFFLOAD` link:

```bash
researchctl lab runs list --project project.js --output yaml
researchctl lab runs show run_... --project project.js --output yaml
```

## Step 8 — Render the report skeleton

Rendering turns the authored graph into Markdown. The immutable run remains linked in the laboratory; Phase 7 will join those read models directly into reports.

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

In a full project, write reviewed interpretation prose and explicit graph evidence before a decision. The laboratory measurement is immutable evidence, not an automatic interpretation.

## Complete command sequence

This compact sequence repeats the whole cycle after the two source files exist.

```bash
cd /tmp/researchctl-cycle-tutorial

researchctl validate project.js --output json
researchctl status --project project.js --output yaml
researchctl apply project.js --dry-run --out generated --output json
researchctl apply project.js --out generated --output json

researchctl lab init --project project.js
researchctl experiment run offload-study.js \
  --project project.js \
  --max-attempts 2 \
  --timeout 30s \
  --output yaml
researchctl lab runs list --project project.js --output yaml

researchctl render R-OFFLOAD --project project.js > report.md
```

## When to use each tool

Use `researchctl` when you are managing the structure of an investigation. It answers questions such as: What are we trying to learn? Which hypothesis does this experiment test? Which evidence supports the claim? What report should be rendered?

Use `codesign` when you are modeling runtime behavior. It answers questions such as: How does latency change when compute grows? Which device gets the work under this policy? How do metrics change across a loop of cases?

Use the REPL or workbench for scratch exploration. Use one exported experiment specification when the result needs to be rerun, reviewed, committed, or cited. The canonical execution identity and verified ledger export are the evidence contract.

## Troubleshooting

| Problem | Cause | Solution |
| --- | --- | --- |
| `require("codesign")` fails in `project.js` | Project loading intentionally exposes only `researchctl`. | Put simulator code in an experiment script and run it with `researchctl experiment run`. |
| The experiment exports an empty object | Native execution requires one builder/spec export. | Assign one `codesign.runSpec(...)` builder to `module.exports`. |
| `researchctl experiment run foo.yaml` fails | Authored YAML runs are not the native input. | Export one specification from `foo.js`. |
| The database does not exist | Read/write commands never initialize implicitly. | Run `researchctl lab init --project project.js`. |
| `render` does not show run metrics | Generic report joins arrive in Phase 7. | Inspect `lab runs show` and promote reviewed conclusions into graph evidence. |

## See Also

- `researchctl-getting-started` — First steps for validation, apply, check, and render.
- `researchctl-js-user-guide` — JavaScript grammar for project graph files.
- `researchctl-js-api-reference` — Project builder API reference.
- `codesign-js-user-guide` — JavaScript experiment programs and artifact writing.
- `codesign-js-api-reference` — Codesign builder, runner, artifact, and comparison APIs.
- `codesign-experiments` — Codesign experiment command overview.
