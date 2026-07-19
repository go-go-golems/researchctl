---
Title: codesign researchctl bundle README original extraction
Ticket: RESEARCHCTL-002
Status: active
Topics:
    - researchctl
    - cpu-gpu-codesign
    - experiments
DocType: source
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: "Original extracted bundle README from the source zip."
---

# codesign-bench / researchctl-bench bundle

Everything from this thread: two interactive IDEs, the scripts and test
harnesses that validated them, and the combined codesign+researchctl
experiments and tooling pattern from the later turns.

## 00-reference-docs/

The two source docs everything else derives from: the CPU/GPU codesign
architecture chat (devices, eBPF hooks, hardware tiers) and the researchctl
design/intern guide (the research-graph DSL spec).

## 01-codesign-bench-ide/

The simulator sandbox. Open `codesign-bench.html` directly in a browser --
it's fully self-contained (CodeMirror + Chart.js load from cdnjs, everything
else is inline). Left side edits Plugins/Script/Streams against the
`@codesign/core` kernel; right side shows metrics, a device timeline, and
charts.

- `core.js` -- the simulator kernel (builders, interpreter, event stream)
- `plugins-*.js` -- base + extension device/policy/metric plugins
- `script-*.js`, `streams-*.js` -- the preset scripts loaded into the IDE
- `controller.js` -- the IDE's UI wiring (not part of the kernel)
- `test-harness.js` -- run with `node test-harness.js`; validates every
  preset combination against the kernel with zero implementation assumptions
- `smoke-test.js` -- Playwright script that drove the actual browser and
  produced `screenshots/`

## 02-researchctl-bench-ide/

The research-graph sandbox. Open `researchctl-bench.html` the same way.
Left side: Grammar/Engine (read-only reference) + Project (editable, with
presets). Right side: Graph / Validate / Check-Done / Status / Apply /
Render -- six views computed from one build, each showing its own pipeline
of named steps.

- `builders.js` -- the JS-facing grammar layer (`require("researchctl")`)
- `engine.js` -- the Go-core equivalent: index, validators, review rules,
  apply-plan builder, report renderer
- `project-*.js` -- the four preset projects
- `controller.js` -- IDE UI wiring
- `test-harness.js` -- `node test-harness.js`; asserts the engine's behavior
  against the predictions made about it in conversation, not just "doesn't
  crash"
- `smoke-test.js` -- the Playwright script behind `screenshots/`

## 03-combined-codesign-researchctl/

Where the two systems get wired together.

- `bridge.js` -- the glue: `runExperimentSim()` turns a codesign `RunResult`
  into something a researchctl Experiment/Evidence pair can use, plus a
  merged `require()` that resolves both `"@codesign/core"` and
  `"researchctl"`
- `tier1-smoke.js` / `tier2-program.js` / `tier3-ladder.js` -- the
  simple-to-real-research progression: a plumbing smoke test, one project
  with three sim-backed experiments converging on a decision, and a
  five-tier hardware validation ladder (cpu_sim -> MLX -> RTX -> H100 ->
  Blackwell)
- `project-edge-accelerator.js` -- M5Stack-style tightly-coupled NPU vs MCU
  vs cloud-offload-over-a-constrained-uplink
- `project-ebpf-overhead.js` -- a project with **no** codesign involvement,
  proving researchctl treats sim-backed and real-hardware-backed research
  identically
- `portfolio.js` -- rolls all of the above up into one status table
- `test-harness.js`, `test-portfolio.js` -- `node test-harness.js` /
  `node test-portfolio.js`; every number quoted about these examples in
  conversation came from actually running these

### tool-workflow-pattern subfolder

The "many projects, many times over" answer: decoupling the expensive
simulation step from the cheap, frequent researchctl commands.

```
fake-modules/   stand-ins for require("@codesign/core") / require("researchctl")
lib/            codesign-bridge.js -- the one reusable piece, written once
runs/           one file per experiment; the ONLY place @codesign/core gets touched
projects/       one file per research effort; pure researchctl, reads persisted JSON
cli/            a thin shim standing in for the real Go `researchctl` binary
```

Try it:

```bash
cd 03-combined-codesign-researchctl
node cli/researchctl.js validate projects/offload-breakeven.project.js   # OK, instant -- no sim run yet
node cli/researchctl.js check-done EXP-001 --project projects/offload-breakeven.project.js  # NOT DONE, no metrics declared yet
node runs/exp-001-two-device.run.js                                       # the deliberate, possibly-expensive step
node cli/researchctl.js check-done EXP-001 --project projects/offload-breakeven.project.js  # six of seven gates now pass
```

## Running anything

Everything here is plain Node (no build step, no npm install -- zero external
dependencies besides what's already in the repo). `cd` into the relevant
numbered folder and run the `.js` file directly. The two `.html` files need
nothing but a browser; double-click or `open` them.
