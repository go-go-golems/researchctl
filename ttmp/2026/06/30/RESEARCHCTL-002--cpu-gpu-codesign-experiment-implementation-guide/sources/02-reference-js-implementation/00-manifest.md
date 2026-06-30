---
Title: Reference JavaScript implementation manifest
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
Summary: "Curated source manifest for copied JavaScript reference implementation files."
---

# Reference JavaScript Implementation Manifest

This directory is a curated copy of the JavaScript reference implementation from `/home/manuel/Downloads/codesign-researchctl-bundle.zip`. The full zip was also extracted under `sources/codesign-researchctl-bundle/`; this curated directory collects the files most useful for the experiment implementation guide.

## `combined/`

The combined reference is the primary source for implementing the real experiment path in Go/researchctl.

- `codesign-kernel.js` — CPU/GPU scheduling and simulation kernel: devices, tasks, policies, sweeps, metrics, and result summaries.
- `researchctl-engine.js` — prototype graph engine: validation, apply planning, check-done, rendering, status, and graph helpers.
- `researchctl-builders.js` — JavaScript fluent builder API parallel to the Go `require("researchctl")` module.
- `bridge.js` and `lib/codesign-bridge.js` — bridge layer between codesign simulations and researchctl graph entities/evidence.
- `portfolio.js`, `test-portfolio.js` — multi-project/portfolio orchestration examples.
- `tier1-smoke.js`, `tier2-program.js`, `tier3-ladder.js` — staged example programs showing an implementation ladder from smoke test to richer experiment workflow.
- `project-ebpf-overhead.js`, `project-edge-accelerator.js`, `projects/offload-breakeven.project.js` — concrete research project examples.
- `runs/exp-001-two-device.run.js` — concrete run script for the core two-device offload experiment.
- `cli/researchctl.js` — prototype CLI entrypoint behavior.
- `fake-modules/` — browser/prototype module shims that clarify intended module boundaries.

## `codesign-bench-ide/`

This is the lower-level simulation IDE prototype. It is useful for understanding the experiment domain before integrating with researchctl.

- `core.js` — standalone codesign simulation core.
- `plugins-*.js` — policy plugin examples: bandwidth, round-robin, prefer-accelerator, queue-pressure.
- `script-*.js` — scenario programs for CPU vs accelerator, transfer-bound workloads, policy comparison, sweep runs, three-device setups, and ad-hoc exploration.
- `streams-*.js` — derived stream/report computations for decisions, mean duration, P95, and task count.
- `controller.js`, `test-harness.js`, `smoke-test.js` — browser IDE/controller and test harness behavior.

## `researchctl-bench-ide/`

This is the researchctl-side IDE prototype. It is useful for mapping the browser prototype concepts into the Go implementation.

- `engine.js` — earlier prototype of validation/apply/render/check-done behavior.
- `builders.js` — earlier fluent project builder API.
- `project-*.js` — broken, before, after, and full-chain fixtures for validation and completion-rule behavior.
- `controller.js`, `test-harness.js`, `smoke-test.js` — IDE/controller and smoke test behavior.

## `reference-docs/`

- `00-bundle-readme.md` — bundle-level inventory.
- `01-cpu-gpu-codesign-architectures.md` — copied source architecture context.
- `02-initial-researchctl-intern-guide.md` — prior researchctl design/intern guide from RESEARCHCTL-001.
