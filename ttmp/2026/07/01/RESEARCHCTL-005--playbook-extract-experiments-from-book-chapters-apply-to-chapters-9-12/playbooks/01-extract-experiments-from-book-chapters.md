---
Title: Playbook — Extracting codesign experiments from book chapters
Ticket: RESEARCHCTL-005
Status: active
Topics:
  - cpu-gpu-codesign
  - experiments
  - implementation-guide
  - researchctl
  - simulation
  - playbook
DocType: playbook
Intent: long-term
Owners: []
RelatedFiles:
  - /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/codesign/devices/devices.go:The device Estimate formula IS the cost model — map chapter concepts here
  - /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/codesign/policies/policies.go:Scheduling policies map offload/queueing decisions
  - /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/codesign/registry/types.go:Device/Policy/Metric interfaces — the extension point when built-ins are insufficient
  - /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/codesign/spec/types.go:RunSpec YAML — the experiment authoring surface
ExternalSources:
  - /home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown:Extracted book chapters (the source of truth for concepts)
Summary: >
  A repeatable methodology for reading a GPU-performance book chapter and
  turning its concepts into codesign simulation experiments: read for the
  quantitative claim, map it to a device cost formula / policy / metric,
  classify it (runnable today vs needs extension), state a falsifiable
  hypothesis, run a one-parameter sweep, and verify the simulated result
  against an analytic prediction before trusting it.
LastUpdated: 2026-07-01
---

# Playbook — Extracting codesign experiments from book chapters

## Purpose

This playbook defines a repeatable method for turning a GPU-performance book
chapter into a set of codesign simulation experiments in `researchctl`. It is
the procedure used to derive the chapter 5–8 catalog (RESEARCHCTL-004) and is
applied here to chapters 9–12. The goal is consistency: two people reading the
same chapter with this playbook produce the same experiment catalog with the
same runnable/extension verdicts.

The codesign simulator answers one question well: *does this quantitative
relationship hold across a sweep of one parameter?* It does not measure real
hardware. The playbook is built around that strength and that limit.

## Environment Assumptions

- The book is available as clean per-chapter Markdown
  (`/home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/NN-chapter-*.md`),
  extracted by the `epub-extract` tool.
- `researchctl` is built: from the worktree run
  `GOWORK=off go build -o /tmp/researchctl ./cmd/researchctl`.
- You have read the codesign model once: the simulator loop in
  `pkg/codesign/simulator/simulator.go`, the device `Estimate` formulas in
  `pkg/codesign/devices/devices.go`, and the `Device`/`Policy`/`Metric`
  interfaces in `pkg/codesign/registry/types.go`.

## The core mapping (memorize this)

Every chapter concept reduces to a choice of **device cost formula**,
**workload shape**, and **policy**. The device's `Estimate` method is the cost
model. The single most useful device is `bandwidth_device`, whose formula
separates transfer cost from compute cost and therefore expresses arithmetic
intensity (the roofline x-axis):

```go
transfer = ceil((bytesIn + bytesOut) / bandwidthBytesPerNs)
compute  = ceil(computeUnits / computeUnitsPerNs)
duration = setupNs + transfer + compute      // serial, no overlap
```

Two structural facts bound what is expressible today:
1. Stages within a request run serially — no inter-stage overlap.
2. Each device is single-slot — one `BusyUntilNS`.

A concept is **runnable today** if it maps to a cost formula, a workload, and a
policy that the built-in registry provides. It **needs extension** if its cost
model requires a formula the built-in devices cannot express (overlap, multiple
slots, access-pattern inflation, divergence). Extensions are new device types
implementing `registry.Device` and registered in `pkg/codesign/builtin`; the
dispatch loop does not change.

## Commands

### 1. Read the chapter for quantitative claims

```bash
# Open the chapter; read it in full.
$EDITOR /home/manuel/code/wesen/2026-06-30--ai-systems-ocr/markdown/NN-chapter-*.md
```

While reading, collect every sentence that states or implies a quantitative
relationship: "halving bytes doubles arithmetic intensity", "~2× from removing
a divergent branch", "sparsity halves memory traffic", "overlap hides latency".
These are candidate hypotheses. Discard qualitative advice that has no
measurable form.

For each candidate, write down the **measurable quantity** (a metric), the
**independent variable** (the swept parameter), and the **predicted direction**
(latency down, throughput up, regime flips).

### 2. Map each claim to simulator primitives

Build a three-column table as you go:

| Chapter claim | Simulator primitive | Runnable today? |
|---|---|---|
| "halve bytes via FP16" | `bandwidth_device`, halve `bytesIn`/`bytesOut` | yes |
| "overlap transfer with compute" | needs `pipelined_device` (`max` not `+`) | no — extension |

If the claim maps to a choice of device config + workload + policy, it is
runnable. If it requires a new duration formula, mark it extension and name the
device type it implies.

### 3. State a falsifiable hypothesis

For each runnable experiment, write one sentence: *"As X increases, metric Y
does Z, because <cost-formula reasoning>."* The "because" must cite the device
formula. If you cannot cite the formula, the hypothesis is not yet grounded.

### 4. Write the run spec and a one-parameter sweep

```bash
# Author a base CodesignRun YAML in the ticket scripts/ dir.
$EDITOR .../scripts/NN-<concept>.yaml

# Run it once to confirm it validates and produces metrics.
/tmp/researchctl experiment run .../scripts/NN-<concept>.yaml \
  --out /tmp/chNN-out --run-id base-001

# Write a sweep script that varies ONE field and prints the metric.
$EDITOR .../scripts/NN-<concept>-sweep.sh
bash .../scripts/NN-<concept>-sweep.sh /tmp/researchctl
```

Vary exactly one parameter. Hold topology, policy, and all other workload
fields fixed. The sweep script shells the variation because the sweep spec
(RESEARCHCTL-003 E2) is not yet implemented; this is the faithful manual form.

### 5. Verify against an analytic prediction

Before trusting a sweep, compute what the device formula predicts and confirm
the simulated output matches. Example for the roofline: the regime flips where
`transfer == compute`, i.e. at arithmetic intensity = `computeUnitsPerNs /
bandwidthBytesPerNs`. If the simulated flip does not match that point, either
the spec or the mapping is wrong — do not proceed to conclusions.

### 6. Classify and record

For each experiment, record in the design doc:
- chapter concept + the verbatim quantitative claim,
- the hypothesis (one sentence, formula-cited),
- primitives used,
- runnable-today vs extension (with the device type an extension implies),
- the researchctl setup (the YAML + sweep command),
- the analytic prediction and whether the run matched it.

## Decision rules

- **Prefer sweeps over single runs.** A single number proves nothing; a
  one-parameter sweep shows the relationship, which is the research finding.
- **Verify analytically first.** The simulator is deterministic and its device
  formulas are simple arithmetic. Compute the predicted crossover/direction by
  hand; only then run the sweep to confirm.
- **Be honest about fidelity.** The built-in model cannot overlap transfer with
  compute and is single-slot. If a chapter concept is about *overlap*
  (pipelining, GDS prefetch, ILP), the simulator shows *dominance*, not the
  speedup from overlapping. State that explicitly. Do not present a dominance
  result as an overlap speedup.
- **Mark extensions by the device type they imply.** "Needs a multi-slot
  device", "needs an access-pattern device", "needs a pipelined device". This
  makes the extension list actionable and connects to RESEARCHCTL-003.
- **Drop concepts that have no measurable form.** Advice like "profile with
  Nsight" is process, not a simulatable relationship.

## Exit Criteria

The playbook run on a chapter is complete when:
- every quantitative claim in the chapter is in the mapping table,
- each runnable experiment has a validated YAML + a sweep that matches an
  analytic prediction,
- each extension experiment names the device type it requires,
- the design doc records all of the above with the researchctl setup.

## Notes

- The chapter-12 "roofline-guided scheduling" section is a forcing function: it
  tells you which family of experiment a concept belongs to (memory-bound →
  overlap/precision experiments; compute-bound → fusion/launch-overhead
  experiments; in-between → concurrency experiments). Use it to sanity-check
  your mapping.
- Re-run with a fixed `--run-id` to confirm determinism (identical metrics).
- Keep sweep scripts in the ticket `scripts/` directory with a numeric prefix
  so execution order is preserved.
