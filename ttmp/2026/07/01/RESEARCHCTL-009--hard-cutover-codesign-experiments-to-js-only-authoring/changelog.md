# Changelog

## 2026-07-01

- Initial workspace created


## 2026-07-01

Created hard JS-only codesign experiment cutover guide with YAML artifact contract, plain-JS sweep model, source evidence, and implementation phases

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-009--hard-cutover-codesign-experiments-to-js-only-authoring/design-doc/01-hard-cutover-guide-js-only-codesign-experiment-authoring-with-yaml-artifacts.md — Primary design deliverable
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-009--hard-cutover-codesign-experiments-to-js-only-authoring/reference/01-investigation-diary.md — Chronological work record


## 2026-07-01

Phase 1: added in-process JS experiment runner with codesign.context, relative require support, callback-device fixture tests, and .js-only input rejection

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/codesign/experimentjs/runner.go — New JS experiment runner
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/codesign/experimentjs/runner_test.go — Runner validation tests


## 2026-07-01

Phase 2: changed experiment CLI to run JavaScript experiment programs, removed public run-sweep/scaffold-run commands, and added command tests for JS-only behavior

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/cmds/commands_test.go — Command coverage for the cutover
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/cmds/experiment.go — CLI hard cutover


## 2026-07-01

Phase 3: converted codesign artifacts to YAML manifests/events, added program_manifest.yaml provenance, and exposed YAML/provenance JS helper APIs

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/codesign/artifacts/manifest.go — YAML artifact writer
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/codesign/artifacts/program.go — Program manifest provenance
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/codesign/api.go — JS YAML/provenance APIs


## 2026-07-01

Phase 4: removed JavaScript sweep builder/runner exports and replaced sweep API test with plain JavaScript loop comparison

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/codesign/module.go — Removed sweep exports
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/codesign/module_test.go — Plain-loop comparison coverage


## 2026-07-01

Phase 5: updated docs/examples/shared brief for JS-only experiment authoring, plain-loop sweeps, and YAML artifacts; ran ch10 CLI smoke and full go test with one unrelated workbench REPL failure

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/doc/codesign-experiments.md — Updated user-facing command guide
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/examples/jsverbs/codesign.js — Updated plain-loop example
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/experiments-js/SHARED-BRIEF.md — Updated authoring rules


## 2026-07-01

Phase 6: migrated all 36 existing experiment scripts to use codesign.context output controls and shared helper provenance; validated 36/36 through researchctl experiment run

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/experiments-js/lib/devices.js — Device provenance registration
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/experiments-js/lib/metrics.js — Metric source provenance
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/codesign/experimentjs/runner.go — Callback-source de-duplication


## 2026-07-01

Restored the workbench REPL versioned JSON response contract and confirmed GOWORK=off go test ./... passes

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/workbench/server/server.go — Versioned REPL response wrapper

