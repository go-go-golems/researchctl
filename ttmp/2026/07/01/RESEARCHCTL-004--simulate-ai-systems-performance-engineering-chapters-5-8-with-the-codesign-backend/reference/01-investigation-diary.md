---
Title: Investigation Diary
Ticket: RESEARCHCTL-004
Status: active
Topics:
  - cpu-gpu-codesign
  - experiments
  - simulation
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
Summary: >
  Chronological study diary: read AI Systems Performance Engineering chapters
  5-8 in full, mapped their concepts to the researchctl codesign simulation
  primitives, and validated the mapping with a runnable roofline experiment.
LastUpdated: 2026-07-01
---

# Diary — RESEARCHCTL-004

## Goal

Study `~/workspaces/2026-06-30/benchmark-cpu-inference/researchctl`, read AI
Systems Performance Engineering chapters 5-8 in full, and produce a catalog of
experiments/prototypes that simulate chapter concepts with the codesign
backend, plus an intern guide. Keep a diary, store experiments in the ticket
`scripts/`, document the researchctl setup (CLI + JS API), upload to reMarkable.

## Step 1: Orient on the researchctl system (its real current state, not the bootstrap)

The PARC project report (2026-06-30) describes researchctl at bootstrap: an
empty CLI. The actual worktree on `task/benchmark-cpu-inference` has advanced
far past that.

### Prompt Context

**User prompt (verbatim):** "Study ~/workspaces/2026-06-30/benchmark-cpu-
inference/researchctl/ and make a list of experiments that could be create to
examine/simulate some of the things in chapter 5, 6, 7, 8 potentially. Study in
depth, read the chapters in full, keep a diary as you study, if you write any
experiments store them in the scripts folder of the ticket, look for docs on
the researchctl setup (CLI tool but also JS API)..."

**Assistant interpretation:** Map chapter concepts to researchctl's codesign
simulation primitives; design experiments; document both the CLI and the JS API.

**Inferred user intent:** A grounded, intern-ready research plan that shows
exactly which chapter ideas are simulatable today, which need API extension,
and how to run each with researchctl.

### What I did
- Read the PARC bootstrap report (historical, now superseded by the code).
- Walked the real worktree: `pkg/codesign/{spec,registry,devices,policies,
  metrics,simulator,events,artifacts}`, `cmd/researchctl/cmds`, the docs under
  `cmd/researchctl/doc/`, and the goja module `pkg/gojamodules/researchctl`.
- Ran the existing `offload-breakeven.yaml` example end-to-end and inspected
  `run_manifest.json` + `events.jsonl` to ground my understanding in real
  artifacts.

### What I learned
- researchctl has a real `codesign` simulation backend with an extensible
  registry of devices / policies / metrics. The CLI is
  `researchctl experiment run/scaffold-run/import-manifest`.
- Two built-in device types are the key modeling primitives:
  - `simple_device`: duration = setupNs + ceil(computeUnits/speed). Pure compute.
  - `bandwidth_device`: duration = setupNs + transfer + compute, where
    transfer = ceil((bytesIn+bytesOut)/bandwidthBytesPerNs) and
    compute = ceil(computeUnits/computeUnitsPerNs). This separates bandwidth
    from compute and is the primitive that lets us express arithmetic
    intensity (the roofline).
- Four policies: first_available, min_finish_time, round_robin,
  prefer_accel_unless_small (with a compute-size threshold).
- Three metrics: request_count, latency_p95, tasks_by_device.

### What warrants a second pair of eyes
- The registry is extensible via DeviceFactory/PolicyFactory/MetricFactory, so
  chapter concepts that don't map to built-ins (e.g. coalesced vs strided
  access, warp divergence, true multi-slot occupancy) require NEW device
  types — the doc must be honest about which experiments are runnable today
  vs which require extension.

### Code review instructions
- Start: `pkg/codesign/devices/devices.go`, `policies/policies.go`,
  `simulator/simulator.go`, `registry/types.go`.

## Step 2: Map chapters 5-8 concepts to simulation primitives

### Prompt Context
**User prompt (verbatim):** (same as Step 1; "read the chapters in full".)
**Assistant interpretation:** Establish a precise, honest mapping of each
chapter concept to (a) a runnable built-in today, or (b) an extension.
**Inferred user intent:** Avoid hand-waving; be explicit about fidelity limits.

### What I did
- Read ch5 (storage I/O), ch6 (architecture/occupancy/roofline), ch7 (memory
  access patterns), ch8 (occupancy/warp divergence/ILP) in full from the
  extracted markdown.
- Built a concept→primitive mapping table (captured in the design doc).

### Key mapping findings
- **Ch5 storage pipeline:** maps cleanly. A "storage" bandwidth_device feeds a
  "gpu" device; GDS-vs-staged transfer = whether a transfer stage exists;
  num_workers = parallelism; GPU starvation % = derived from event timeline.
- **Ch6 roofline:** maps cleanly via `bandwidth_device` arithmetic intensity.
- **Ch6 occupancy:** partially maps. Single-slot `BusyUntilNS` limits true
  multi-warp latency hiding, but `lanes` on simple_device hints at intended
  concurrency; a multi-slot device extension would model occupancy honestly.
- **Ch7 coalesced vs strided/random:** needs a NEW device type that inflates
  transferred bytes by an access-pattern multiplier (stride / randomness).
- **Ch8 warp divergence:** needs a NEW device that scales effective work by a
  divergence fraction; predication/remediation = reducing that fraction.
- **Ch8 ILP/dual-issue:** needs a NEW device that models two pipelines
  (math + memory) issuing independently per cycle.

### What was tricky to build
- The `bandwidth_device` duration formula combines transfer and compute
  serially (transfer THEN compute, no overlap). This is enough for a roofline
  (it determines WHICH term dominates) but it CANNOT model overlap of transfer
  with compute (which is what GDS prefetch / ILP actually do). The doc flags
  this as the single biggest fidelity gap and proposes a `pipelined_device`.

## Step 3: Validate the mapping with a runnable roofline experiment

### What I did
- Wrote `scripts/01-roofline-arithmetic-intensity.yaml` (a bandwidth_device
  GPU stage) and `scripts/02-roofline-sweep.sh` that sweeps computeUnits vs
  transferred bytes and prints transferNs/computeNs/regime.
- Built researchctl and ran both.

### What worked
- The sweep reproduces the roofline ridge exactly: as arithmetic intensity
  crosses the point where transferNs == computeNs, the regime label flips from
  memory-bound to compute-bound. This is deterministic and matches ch6.

### What didn't work
- Nothing broke; the only limit is that the bandwidth_device cannot express
  transfer/compute overlap, so the experiment shows dominance, not the
  speedup from overlapping (which is a ch4/ch11 concept anyway).

### What should be done in the future
- Implement the proposed `codesign` goja fluent module (currently only the
  `researchctl` project-graph module exists in `pkg/gojamodules/`); the design
  doc RESEARCHCTL-003/02 already specifies it. Sweeps become JS loops then.
- Add the multi-slot, access-pattern, divergence, and pipelined device types.

## Step 4: Write the intern guide + experiment catalog and upload to reMarkable

### What I did
- Wrote the design doc (intern guide) with the full concept→experiment catalog,
  API references (CLI + JS), diagrams, pseudocode, file references, and the
  proposed device-type extensions.
- Ran docmgr doctor; uploaded the bundle to reMarkable.

### What should be done in the future
- Implement the extension device types and re-run the marked experiments.
