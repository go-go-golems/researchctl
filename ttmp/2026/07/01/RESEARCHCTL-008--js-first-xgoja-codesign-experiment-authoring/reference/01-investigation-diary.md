---
Title: Investigation diary
Ticket: RESEARCHCTL-008
Status: active
Topics:
    - cpu-gpu-codesign
    - go-go-goja
    - xgoja
    - javascript-bindings
    - experiments
    - simulation
    - implementation-guide
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: experiments-js/SHARED-BRIEF.md
      Note: Shared JS-first experiment authoring constraints
    - Path: experiments-js/ch17-disaggregation/DESIGN.md
      Note: ch17 disaggregation experiment design and deferred D4 note
    - Path: experiments-js/ch17-disaggregation/d1-disaggregated-pd.js
      Note: Validated ch17 D1 experiment
    - Path: experiments-js/ch18-kv-cache/DESIGN.md
      Note: ch18 KV-cache experiment design
    - Path: experiments-js/ch18-kv-cache/c1c2-kv-tiering-transfer.js
      Note: Validated ch18 KV tiering experiment
    - Path: ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/design-doc/01-intern-guide-js-first-xgoja-codesign-experiment-authoring.md
      Note: Primary JS-first xgoja experiment-authoring guide
    - Path: ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/scripts/fixtures/02-pipelined-overlap.js
      Note: Executable proof fixture used during the design work
    - Path: ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/tasks.md
      Note: Checklist updated for ch17/ch18 experiment batch
ExternalSources: []
Summary: Chronological diary for the JS-first xgoja codesign experiment-authoring redesign.
LastUpdated: 2026-07-01T00:00:00Z
WhatFor: Read before resuming RESEARCHCTL-008 or implementing experiments-js helpers.
WhenToUse: Use when reviewing why the architecture moved from YAML-first specs to JS-first xgoja experiment programs.
---


# Diary

## Goal

Capture the investigation, design, validation, and delivery work for moving codesign experiment authoring from hand-authored YAML specs to JS-first xgoja experiment programs. The diary records prompt context, source material inspected, decisions made, failures encountered, scripts created, validation commands, commits, and follow-up work.

## Step 1: Create JS-first xgoja experiment-authoring ticket and intern guide

I created RESEARCHCTL-008 to reassess the experiment authoring architecture after the researchctl and codesign JavaScript APIs, xgoja provider support, and standalone generated host were added. The result is a new intern-facing design and implementation guide that treats JavaScript programs, not YAML files, as the primary authoring surface for exploratory codesign experiments.

The work also produced a ticket-local proof fixture: a standalone JavaScript file executed by `./dist/researchctl-jsverbs run` that defines a custom `jsDevice` for transfer/compute overlap, compares it against the built-in serial `bandwidth_device`, writes normal codesign artifacts, and reports a 1.2× latency improvement. This proved the central architectural claim before it was documented.

### Prompt Context

**User prompt (verbatim):** "create a new docmgr tickte to do this, and Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable.


Commit at appropriate intervals, and keep a detailed diarya s you work"

**Assistant interpretation:** Create a new docmgr ticket for the JS-first/xgoja experiment-authoring redesign, write a detailed intern-facing design/implementation guide with diagrams, pseudocode, API references, and file references, keep scripts and diary inside the ticket, commit incrementally, and upload the resulting guide to reMarkable.

**Inferred user intent:** Replace the earlier YAML-first experiment-authoring mindset with a clearer JS-first architecture that uses xgoja standalone hosts and the newly implemented `codesign` APIs to create custom devices, policies, metrics, and experiment programs without returning to Go for every exploratory change.

**Commit (docs/scripts):** `ba7629e` — "RESEARCHCTL-008: design JS-first xgoja experiment authoring"

### What I did

- Created docmgr ticket `RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring`.
- Added design doc `design-doc/01-intern-guide-js-first-xgoja-codesign-experiment-authoring.md`.
- Read and incorporated the current xgoja surface (`xgoja help --all`, `xgoja help user-guide`, `xgoja help xgoja-v2-reference`).
- Inspected the researchctl xgoja provider implementation at `pkg/xgoja/providers/researchctl/researchctl.go`.
- Inspected the current example xgoja host spec at `examples/xgoja/researchctl-jsverbs/xgoja.yaml` and the generated host command surface (`run`, `repl`, `verbs`, `types`, `modules`).
- Read the two Obsidian deep dives supplied by the user:
  - `/home/manuel/code/wesen/go-go-golems/go-go-parc/Projects/2026/07/01/ARTICLE - Researchctl Codesign API - Implementation and Usage Deep Dive.md`
  - `/home/manuel/code/wesen/go-go-golems/go-go-parc/Projects/2026/07/01/ARTICLE - Researchctl API - Implementation and Usage Deep Dive.md`
- Created ticket scripts:
  - `scripts/01-source-review-and-xgoja-surface.sh`
  - `scripts/fixtures/02-pipelined-overlap.js`
  - `scripts/02-run-js-first-pipelined-smoke.sh`
  - `scripts/03-validate-ticket.sh`
- Ran the JS-first proof fixture through `./dist/researchctl-jsverbs run` and confirmed it writes artifacts to `/tmp/researchctl-008-js-first-pipelined`.
- Wrote the guide around the proven model: project graph JS remains side-effect-free, experiment JS becomes the explicit execution layer, YAML/JSON become generated artifacts or legacy inputs, and program provenance becomes mandatory for callback experiments.
- Updated `tasks.md` with completed work and follow-up candidates.
- Updated `changelog.md` and related key files through docmgr.
- Ran `docmgr doctor --ticket RESEARCHCTL-008 --stale-after 30` via `scripts/03-validate-ticket.sh` and confirmed all checks pass.

### Why

The previous architecture treated YAML as canonical and JavaScript as a convenience. After the JS APIs and xgoja provider were implemented, that no longer matches the system's strengths. The next experiments need custom functions — callback devices, callback policies, callback metrics, generated sweeps, and reusable fragments — not static configuration. xgoja gives us a standalone execution host for those programs, so the architecture should use that directly instead of forcing functions into YAML.

### What worked

- The generated xgoja host already exposes the needed command surface: `run <file>`, `repl`, and `verbs`.
- The provider already exposes both `researchctl` and `codesign`, which means no new provider work was required for the proof.
- The proof fixture worked on the first run after writing it: serial latency was `12000`, pipelined latency was `10000`, and improvement was `1.2`.
- `codesign.writeArtifacts` wrote ordinary `run.yaml`, `run_manifest.json`, and `events.jsonl` artifacts even though the treatment used a JavaScript-defined `jsDevice`.
- The guide could be grounded in a real script rather than only a proposed architecture.

### What didn't work

- The first `docmgr doctor` run failed because I wrote `ExternalSources` frontmatter as a list of `{Path, Note}` maps. Docmgr expected a string-compatible shape there and reported:
  - `YAML/frontmatter syntax error`
  - `line 37: cannot unmarshal !!map into string`
- I fixed the issue by moving the two Obsidian article references into `RelatedFiles` and setting `ExternalSources: []`.
- The validation script initially printed `OK` even after doctor reported the frontmatter error because `docmgr doctor` returned a non-failing exit status for that report. The frontmatter issue was still caught in the output and fixed before commit.

### What I learned

- xgoja's `run` command is enough for the JS-first experiment-program model because it runs a JavaScript file in a fresh runtime and adds the script directory to module resolution roots. That means experiment trees can have `lib/` helpers without bundling everything into one file.
- The architecture should not try to make YAML richer. Most YAML richness already exists; the missing part is functions. Functions belong in JS files, not in YAML strings.
- `run.yaml` is insufficient provenance for callback experiments because the callback source is not captured by the normal spec. JS-first artifacts need a program manifest with entry-script and helper-file hashes.
- The side-effect boundary from the Obsidian deep dives remains correct: project graph JS gets `require("researchctl")`; experiment programs get `require("codesign")`; project loading should not execute experiments.

### What was tricky to build

- The main tricky part was not writing JavaScript; it was choosing the correct architectural center. A YAML-first design with inline JS source would technically work, but it creates a confused artifact: a data file that is also a program. The xgoja provider makes a cleaner split possible, so the guide needed to argue for the split explicitly.
- The provenance issue required careful wording. The system can already write artifacts for a `jsDevice` run, but those artifacts are not fully reproducible unless they also record the script and helper sources that defined the callback. The guide therefore separates "smoke run works today" from "review evidence needs program provenance."

### What warrants a second pair of eyes

- Review the proposed `experiments-js/` directory layout before creating it in the repository. The guide suggests chapter-based directories, but the final taxonomy should match how the team wants to run and review experiments.
- Review the `codesign_program_manifest` artifact proposal. It may belong as a JS helper first, but if it becomes central to evidence review it should probably move into Go or xgoja host services.
- Review whether the existing `dist/researchctl-jsverbs` host should remain the working host or whether a dedicated `researchctl-experiments` host should be created earlier.

### What should be done in the future

- Create `experiments-js/lib/devices.js` with reusable `pipelinedDevice`, `divergenceDevice`, and `accessPatternDevice` fragments.
- Promote the proof fixture into a canonical `experiments-js/ch10/pipelined-overlap.js` experiment.
- Add a program-provenance helper that records entry script hash, local helper hashes, selected xgoja modules, and callback IDs.
- Add jsverbs wrappers after the plain `run <file.js>` path is stable.
- Update research graph experiment nodes to point `.config(...)` at JS experiment programs and expect a `codesign_program_manifest` artifact.

### Code review instructions

- Start with `design-doc/01-intern-guide-js-first-xgoja-codesign-experiment-authoring.md` and read sections 2, 5, 8, 9, and 15.
- Run `scripts/02-run-js-first-pipelined-smoke.sh` to verify the proof fixture still works.
- Run `scripts/03-validate-ticket.sh` to run source review, smoke proof, and `docmgr doctor`.
- Review `scripts/fixtures/02-pipelined-overlap.js` as the minimal example of the new model.
- Cross-check the guide's xgoja claims against `examples/xgoja/researchctl-jsverbs/xgoja.yaml` and `pkg/xgoja/providers/researchctl/researchctl.go`.

### Technical details

The proof fixture executes through:

```bash
./dist/researchctl-jsverbs run \
  ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/scripts/fixtures/02-pipelined-overlap.js
```

The custom device formula in the treatment run is:

```javascript
const transfer = Math.ceil((task.bytesIn + task.bytesOut) / bandwidthBytesPerNs);
const compute = Math.ceil(task.computeUnits / speed);
const duration = Math.max(transfer, compute);
```

The serial baseline uses the built-in `bandwidth_device`, whose duration is:

```text
duration = ceil(bytes / bandwidthBytesPerNs) + ceil(computeUnits / speed)
```

The smoke run writes artifacts under:

```text
/tmp/researchctl-008-js-first-pipelined/experiments/EXP-JS-FIRST-PIPELINE/runs/
```

## Step 2: Validate and Commit ch17/ch18 JS-First Experiment Batch

This step reviewed the remaining untracked `experiments-js` source files and separated legitimate experiment source/design work from generated scratch output. The ch17 and ch18 experiment scripts run through `dist/researchctl-jsverbs`, while the generated `s/` run-output directory is intentionally ignored by the RESEARCHCTL-007 `.gitignore` update.

The ch17 design originally marked D4 as complete without a matching script. Before committing, I corrected that document to state that D1–D3 are implemented and D4 remains a deferred design note.

### Prompt Context

**User prompt (verbatim):** "restart and test, commit everything that seems legit and useful to commit"

**Assistant interpretation:** After testing the workbench, inspect the worktree and commit source/design assets that are useful and validated, but avoid committing generated scratch output.

**Inferred user intent:** The user wants the repository to retain meaningful experiment work while keeping generated artifacts and noise out of git.

**Commit (code):** N/A — pending commit for experiment batch at time of diary entry.

### What I did

- Inspected untracked files under `experiments-js` and `s/`.
- Classified `s/experiments/.../run.yaml` and `run_manifest.json` as generated run output and left it ignored.
- Validated the ch17/ch18 scripts with `./dist/researchctl-jsverbs run`:
  - `experiments-js/ch17-disaggregation/d1-disaggregated-pd.js`;
  - `experiments-js/ch17-disaggregation/d2-pool-sizing.js`;
  - `experiments-js/ch17-disaggregation/d3-batching.js`;
  - `experiments-js/ch18-kv-cache/h1-heterogeneous-hardware.js`;
  - `experiments-js/ch18-kv-cache/h2-phase-specific-parallelism.js`;
  - `experiments-js/ch18-kv-cache/a3-admission-control.js`;
  - `experiments-js/ch18-kv-cache/kv1-kv-cache-sizing.js`;
  - `experiments-js/ch18-kv-cache/c1c2-kv-tiering-transfer.js`.
- Corrected `experiments-js/ch17-disaggregation/DESIGN.md` so D4 is clearly deferred rather than incorrectly marked complete.
- Added task checklist entries for the shared brief and ch17/ch18 experiment batches.

### Why

- The experiment files are source/design deliverables, not generated output.
- The generated `s/` tree is reproducible scratch output and should not be committed.
- Design docs should not overclaim implementation status.

### What worked

All targeted ch17/ch18 scripts executed successfully through the JS-first host. Representative terminal tails included:

```text
"disaggregationLowersP95": true
"bestConfig": "2P:1D"
"heteroGoodputHigher": true
"tpGoodputHigher": true
"admissionLatencyBounded": true
"gqa8RatioCorrect": true
```

### What didn't work

- The ch17 design included a D4 complete marker without a D4 script. I corrected the design rather than committing a misleading status.

### What I learned

- The ch17/ch18 source batch is executable and follows the JS-first host constraints.
- `s/` is an output destination used by some experiment runs and should remain outside version control.

### What was tricky to build

- The worktree mixed source files, design docs, and generated artifacts. The main risk was accidentally committing reproducible run outputs while leaving useful JS experiment source untracked.

### What warrants a second pair of eyes

- Review ch17 D4’s deferred design and decide whether to implement it as a follow-up or remove it from the current chapter scope.
- Review the ch18 experiment metrics for whether the simplified simulator models are strong enough for the associated book claims.

### What should be done in the future

- Add a batch runner script for `experiments-js/ch17-disaggregation` and `experiments-js/ch18-kv-cache`.
- Add a generated-artifact output convention that defaults outside the repo or under ignored paths.

### Code review instructions

- Start with `experiments-js/SHARED-BRIEF.md` for authoring constraints.
- Review `experiments-js/ch17-disaggregation/DESIGN.md` and the D1-D3 scripts.
- Review `experiments-js/ch18-kv-cache/DESIGN.md` and the five ch18 scripts.
- Validate with the `./dist/researchctl-jsverbs run <file.js>` commands listed above.

### Technical details

The scripts were run from the repository root so their relative helper imports resolve against `experiments-js/lib`.

## Step 2: Implement the full experiment program via parallel subagents and aggregate results

I built the shared `experiments-js/lib/` foundation (devices.js, metrics.js) and the canonical ch10 pipelined-overlap demo experiment, then spawned six worker subagents in parallel — one per analyzed chapter group (ch5-8, ch9/11/12, ch15, ch17, ch18, ch19). Each subagent read the shared brief and the demo as reference, created its directory, wrote an upfront DESIGN.md, implemented each experiment as a self-documenting .js file with a full docstring, ran it through the xgoja host, and wrote a REPORT.md.

Two subagents (ch17, ch18) were killed by a SIGTERM timeout (exit 143) mid-work — they had committed partial work before being killed. I re-ran just those two at concurrency 2; both completed cleanly (ch17 got D4 + REPORT, ch18 got the A3 metric fix + REPORT). All 36 experiments pass a smoke test. I then aggregated all per-chapter reports into a single validated-results vault article and pushed it.

### Prompt Context

**User prompt (verbatim):** "(see Step 1) ... Ok, per chapter (the ones we have analyzed), go ahead and spawn a subagent, and have them write and run the different experiments. First, have them each create a directory and analyze and write an upfront design / analysis document, then implement and run their experiments, and then write a full report."
**User prompt (verbatim, follow-ups):** "each experiment should also get a full write up in a docstring inside the code, so that the full context is given." / "why 3 subagents, and not one per chapter?" / "maybe we want to run one up front as well to serve as demo and then have the other subagents use it as reference" / "continue" / "redo agent 4 and 5, why did they fail?" / "do it"

**Assistant interpretation:** Build the lib + demo first as a reference, then spawn one subagent per chapter group (not 3) to implement/run/report each experiment with full docstrings, fix the two that timed out, then aggregate all results into a vault report.

**Inferred user intent:** A complete, validated, reproducible experiment program — one agent per chapter, demo-first for consistency, every experiment self-documenting, with an aggregated results deliverable.

**Commits:** `4b578c5` (lib+demo), `1ab177a` (ch5-8), `7d3de24` (ch9/11/12), `d3b074c` (ch15), `f230d6a` (ch17/18 partial), `2665d91` (ch19), `07daf70` (ch17 finish), `10025a7` (ch18 finish), `c57b83c` (cleanup); vault `86c721e`.

### What I did
- Built `experiments-js/lib/devices.js` (pipelined/divergence/accessPattern/reuseAmplifier) and `lib/metrics.js` (goodput/tailLatency/idleFraction/throughput).
- Wrote the canonical ch10 P1 demo (`pipelined-overlap.js`) with a full docstring + REPORT.md; ran it; validated the overlap signature (speedup 1.08->1.8->1.31).
- Wrote `experiments-js/SHARED-BRIEF.md` documenting the runtime constraints (no fs/path/process/crypto), the API surface, and the deliverable contract.
- Probed the runtime to confirm the no-fs constraint (decisive for the lib/provenance design).
- Spawned 6 worker subagents in parallel (concurrency 3) with per-chapter task briefs.
- Diagnosed agents 4/5 as SIGTERM timeouts (exit 143), found their partial commits, re-ran at concurrency 2.
- Smoke-tested all 36 experiments (36/36 pass).
- Aggregated all per-chapter REPORTs into a vault article with the actual results table.

### Why
A demo-first approach ensures the parallel subagents produce consistent deliverables (docstring format, lib usage, report structure). One agent per chapter keeps each experiment family coherent. The aggregate vault report turns 36 scattered results into one reviewable validated-program deliverable.

### What worked
- The demo-first pattern: every subagent mirrored the ch10 docstring/lib/report structure, producing consistent output.
- The lib helpers: 4 device fragments + 4 metric fragments covered every custom formula needed; no subagent had to reinvent a device.
- Re-running only the failed agents at lower concurrency completed them without a second timeout.
- All 34/36 hypotheses validated; the 2 partials have clear explanations.

### What didn't work
- Agents 4 and 5 timed out (exit 143, SIGTERM) under concurrency-3 parallelism — the second-wave agents hit the runtime ceiling. Mitigation: re-run at concurrency 2.
- The ch18 A3 admission-control experiment had a metric bug (goodput counted rejected requests); the re-run fixed it with primary-served-only callback metrics.
- The probe initially failed on `require("fs")` (Invalid module) — confirmed the no-filesystem constraint, which shaped the whole lib/provenance design.

### What I learned
- Exit 143 = SIGTERM/timeout, not a code error. Partial commits survive a kill, so re-running only the unfinished work is the correct recovery.
- The xgoja goja runtime exposes no fs/path/process/crypto — experiment scripts are pure-compute plus codesign.writeArtifacts (Go-side file IO). Provenance hashing must be Go-side or a simple JS content hash; no crypto.subtle.
- The `max(transfer,compute)` overlap formula validated identically across 3 independent experiments (P1, S2, E11) — strong evidence it is a faithful model, not a coincidence.
- Multi-slot concurrency is the one genuine fidelity gap: closure state across sweep cases is unreliable; a Go multi_slot_device (RESEARCHCTL-003 D1) is the correct fix.

### What was tricky to build
- The demo-first reference had to be correct, not illustrative — a broken demo would have misled 6 parallel agents. I ran it 3 times to fix the regime-field bug before publishing it as the reference.
- Choosing 6 agents (one per chapter group) over 3 — the user's pushback ("why 3, not one per chapter") was right: chapter groups have distinct physics and conflating them would muddy the reports.
- The SHARED-BRIEF had to encode the runtime constraints precisely, or subagents would attempt `require("fs")` and fail.

### What warrants a second pair of eyes
- The ch18 H2 TP model approximates throughput doubling, not intra-request compute splitting (the simulator dispatches one task to one device). The 7.14x goodput is partly baseline-overload relief, not pure TP speedup.
- The ch17 D4 SJF policyCallback is functionally equivalent to min_finish_time for device selection; true request reordering needs a future workload-level queue.
- The ch5 E5 compression crossover wasn't reached; the model is correct but the tested decompression overhead was too small to cross the ridge.

### What should be done in the future
- Promote the validated `pipelined_device` (max(transfer,compute)) to a Go device now that 3 experiments validate it.
- Implement the Go `multi_slot_device` (RESEARCHCTL-003 D1) to unblock E8 and fix multi-slot state reset.
- Add a Go-side program-provenance helper (script+helper hashes) so callback experiments become review-grade evidence.
- Add a workload-level priority queue so true SJF (request reordering) is expressible for HOL-blocking experiments.

### Code review instructions
- Start with `experiments-js/SHARED-BRIEF.md` and `experiments-js/ch10-pipelining/REPORT.md` (the reference).
- Run `for f in experiments-js/ch*/*.js; do ./dist/researchctl-jsverbs run "$f"; done` (all 36 pass).
- Review the lib fragments in `experiments-js/lib/devices.js` and `lib/metrics.js` for generality and determinism.
- Cross-check the vault article's results table against the per-chapter `REPORT.md` files.

### Technical details
- 36 experiments, 12 chapter directories, 9 REPORT.md files, 9 DESIGN.md files (ch5-8 centralized docs in ch05-storage).
- Shared lib: 4 device fragments (pipelined, divergence, accessPattern, reuseAmplifier), 4 metric fragments (goodput, tailLatency, idleFraction, throughput).
- Vault article: 3546 words, no analogies, no AI-slop, results table of 36 rows.
- All commits pushed to `task/benchmark-cpu-inference`; vault pushed to `go-go-parc` main.
