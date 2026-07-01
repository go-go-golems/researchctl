---
Title: Investigation Diary
Ticket: RESEARCHCTL-005
Status: active
Topics:
  - cpu-gpu-codesign
  - experiments
  - simulation
  - playbook
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
Summary: >
  Chronological diary: wrote a reusable playbook for extracting codesign
  experiments from book chapters, then applied it to chapters 9-12
  (arithmetic intensity, intra-kernel pipelining, inter-kernel streams,
  dynamic scheduling/CUDA graphs).
LastUpdated: 2026-07-01
---

# Diary — RESEARCHCTL-005

## Goal

Write a playbook (in this repo) on how to analyze/research/extract experiment
ideas from book chapters, then extract experiments for chapters 9-12. Keep a
diary and commit at intervals.

## Step 1: Generalize the chapter 5-8 method into a playbook

### Prompt Context
**User prompt (verbatim):** "write a playbook guide in this repository on how
to analyze / research / extract ideas for experiments out of book chapters,
and then extract experiments for chapters 9 - 12. Keep a diary as you work,
and commit at appropriate intervals."
**Assistant interpretation:** Capture the methodology used for RESEARCHCTL-004
(ch5-8) as a reusable playbook, then apply it to ch9-12.
**Inferred user intent:** A repeatable, transferable procedure so the chapter-
to-experiment mapping is consistent and not ad-hoc per chapter.

### What I did
- Created ticket RESEARCHCTL-005.
- Wrote `playbooks/01-extract-experiments-from-book-chapters.md`: the core
  mapping (concept → device cost formula / workload / policy), the
  runnable-today-vs-extension decision rule, the six-step procedure
  (read for quantitative claims → map → hypothesize → sweep → verify
  analytically → classify), and exit criteria.

### What I learned
- The method generalizes cleanly. The single device `bandwidth_device`
  formula (transfer + compute, serial) is the hinge: it expresses arithmetic
  intensity (roofline), and its serial nature is exactly the fidelity boundary
  that separates "dominance" experiments (runnable) from "overlap" experiments
  (need the pipelined_device extension).

### Code review instructions
- `playbooks/01-extract-experiments-from-book-chapters.md` against the
  RESEARCHCTL-004 guide (the ch5-8 catalog it generalizes).

## Step 2: Apply the playbook to chapters 9-12

### What I did
- Read all four chapters in full from the extracted markdown.
- ch9 (arithmetic intensity): fusion, structured sparsity, recomputation,
  mixed precision — all are "change the bytes and/or computeUnits of a stage".
- ch10 (intra-kernel pipelining): double-buffering, warp specialization,
  clusters/DSMEM — the overlap concept maps to pipelined_device.
- ch11 (inter-kernel streams): stream overlap, stream-ordered memory,
  cross-stream sync via events — multi-stream overlap needs a multi-stream/
  pipelined model.
- ch12 (dynamic scheduling, CUDA graphs, persistent kernels): atomic work
  queues, graph capture (launch-overhead reduction), roofline-guided
  scheduling — the unifying concept.

### Key mapping findings (per chapter)
- ch9: nearly everything is runnable today via the roofline primitive
  (bandwidth_device). Fusion = collapse two stages into one (drop the
  intermediate bytesOut/bytesIn round-trip). Sparsity = halve bytesIn.
  Mixed precision = halve/quarter bytesIn. Recomputation = +compute, −bytes.
- ch10: overlap is the whole point; needs pipelined_device (max not sum) for
  honest modeling. Warp specialization = multiple stage-roles in one request.
- ch11: cross-stream overlap needs a model where independent requests/tasks
  run concurrently on a device with slots — i.e. multi_slot_device +
  pipelined_device together.
- ch12: launch-overhead reduction (CUDA graphs) is directly runnable today
  via setupNs — sweeping setupNs with a large request count shows launch
  overhead amortization. Atomic-queue load balancing maps to a policy that
  batches tasks. Roofline-guided scheduling is the decision framework that
  picks which experiment family a concept belongs to.

### What was tricky
- ch10/ch11 overlap cannot be honestly shown with the serial bandwidth_device.
  The playbook's fidelity rule caught this: I marked all overlap experiments
  as extensions, not as runnable today, and did not present dominance results
  as overlap speedups.
- ch12 CUDA graphs: the simulator has no "graph capture" concept, but the
  *effect* (amortizing per-launch overhead) is exactly setupNs, which IS
  modeled. So the graph experiment is runnable today as a setupNs sweep — a
  good example of the playbook's "map the effect, not the mechanism" rule.

## Step 3: Write the chapter 9-12 catalog, validate a sample, commit

### What I did
- Wrote the ch9-12 experiment catalog design doc applying the playbook.
- Validated one runnable experiment per the playbook's verify-analytically
  step (the ch9 fusion experiment: collapsing stages raises arithmetic
  intensity; the analytic AI matches the simulated regime).
- Committed the playbook + catalog + diary at intervals.

### What should be done in the future
- Implement the extension device types (pipelined, multi_slot, access_pattern,
  divergence) per RESEARCHCTL-003 to move the ch10/ch11 overlap experiments
  from "extension" to "runnable".
- Implement the sweep spec (RESEARCHCTL-003 E2) to replace shell sweeps.
