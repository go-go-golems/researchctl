# Tasks

## Completed setup and documentation

### Source import and curation

- [x] Create RESEARCHCTL-002 ticket workspace.
- [x] Copy CPU/GPU codesign architecture Markdown into `sources/`.
- [x] Extract `codesign-researchctl-bundle.zip` into `sources/`.
- [x] Curate useful JavaScript reference implementation files into `sources/02-reference-js-implementation/`.
- [x] Write curated source manifest.
- [x] Keep diary step for import/curation.

### Analysis and design guide

- [x] Read the curated JavaScript reference implementation.
- [x] Map reference implementation components to current Go `researchctl` components.
- [x] Identify experiment runtime packages and CLI commands needed for actual implementation.
- [x] Write architecture explanation for a new intern.
- [x] Include diagrams, pseudocode, API sketches, and file references.
- [x] Define phased implementation plan and validation strategy.
- [x] Update diary with analysis/design step.

### Glossary and delivery

- [x] Create standalone glossary for implementation language.
- [x] Relate guide and key source files through docmgr.
- [x] Update changelog.
- [x] Run `docmgr doctor --ticket RESEARCHCTL-002 --stale-after 30`.
- [x] Upload ticket bundle to reMarkable.

## Implementation Phase A — Codesign run spec and event stream

### A.1 `pkg/codesign/spec`

- [x] Create `pkg/codesign/spec` package.
- [x] Define `RunSpec` with `schemaVersion`, `kind`, `name`, `experimentId`, `backend`, `topology`, `workload`, `policy`, and `metrics`.
- [x] Define `TopologySpec`, `DeviceSpec`, `WorkloadSpec`, `StageSpec`, `PolicySpec`, and `MetricSpec`.
- [x] Define constants for supported schema version and `CodesignRun` kind.
- [x] Add strict YAML decoder and JSON decoder helpers.
- [x] Add `ReadRun`, `WriteRunYAML`, and `WriteRunJSON` helpers.
- [x] Add structural validation for root fields, device IDs/types, workload count/stages, stage compute units, policy type, and metric IDs/types.
- [x] Add a valid two-device YAML fixture mirroring `exp-001-two-device.run.js`.
- [x] Add invalid fixtures for missing root fields and invalid workload/stages.
- [x] Add spec decode/validation tests.

### A.2 `pkg/codesign/events`

- [x] Create `pkg/codesign/events` package.
- [x] Define `Event` with run ID, event ID, event type, timestamp, request/task/device fields, and metadata.
- [x] Define `Stream` helpers: `OfType`, `Where`, `Count`, `Sum`, `Mean`, `Percentile`, and `GroupBy`.
- [x] Define `GroupedStream` helpers: `Count` and `Mean`.
- [x] Ensure percentile behavior is deterministic for empty, single, odd, and even event sets.
- [x] Add event stream unit tests.

### A.3 Phase A validation and bookkeeping

- [x] Run `GOWORK=off go test ./pkg/codesign/spec ./pkg/codesign/events -count=1`.
- [x] Run `GOWORK=off go test ./... -count=1`.
- [x] Update diary with Phase A implementation details and validation output.
- [x] Update changelog and doc relations.
- [x] Commit Phase A.

## Implementation Phase B — Registry, devices, policies, and metrics

### B.1 Registry

- [x] Create `pkg/codesign/registry` package.
- [x] Define `Device`, `Policy`, and `Metric` interfaces.
- [x] Define `DeviceFactory`, `PolicyFactory`, and `MetricFactory` types.
- [x] Implement duplicate-safe registration for devices, policies, and metrics.
- [x] Implement `CreateDevice`, `CreatePolicy`, and `CreateMetric`.
- [x] Add duplicate/missing-factory tests.

### B.2 Devices

- [x] Create `pkg/codesign/devices` package.
- [x] Implement `simple_device` using speed/setup cost.
- [x] Implement `bandwidth_device` using speed/setup cost plus transfer bytes and bandwidth.
- [x] Ensure `Estimate` does not mutate device state.
- [x] Ensure `Run` mutates only the selected device state.
- [x] Add unit tests for estimates and state mutation.

### B.3 Policies

- [x] Create `pkg/codesign/policies` package.
- [x] Implement `first_available`.
- [x] Implement `min_finish_time`.
- [x] Implement `round_robin`.
- [x] Implement `prefer_accel_unless_small` as a demonstration policy.
- [x] Add tests for each policy.

### B.4 Metrics

- [x] Create `pkg/codesign/metrics` package.
- [x] Implement `request_count`.
- [x] Implement `latency_p95`.
- [x] Implement `tasks_by_device`.
- [x] Add metric reducer tests using hand-built events.

### B.5 Phase B validation and bookkeeping

- [x] Run focused package tests.
- [x] Run `GOWORK=off go test ./... -count=1`.
- [x] Update diary/changelog/doc relations.
- [x] Commit Phase B.

## Implementation Phase C — CPU simulator interpreter

### C.1 Simulator core

- [x] Create `pkg/codesign/simulator` package.
- [x] Define `State`, `DeviceState`, `Task`, `Estimate`, `TaskResult`, `Decision`, and `RunResult` types.
- [x] Implement `Interpreter.Run` matching the JavaScript `SimpleSimulatorInterpreter` event flow.
- [x] Emit `run_started`, `request_submitted`, `scheduler_decision`, `task_started`, `task_completed`, `request_completed`, and `run_finished`.
- [x] Include candidate scores and decision reason in `scheduler_decision` metadata.
- [x] Include duration in `task_completed` metadata.
- [x] Include latency in `request_completed` metadata.
- [x] Add deterministic run ID option for tests.

### C.2 Simulator tests

- [x] Add two-device min-finish-time fixture test.
- [x] Assert event order and event counts.
- [x] Assert p95 latency metric is present.
- [x] Assert `tasks_by_device` routes majority to accelerator for compute-heavy workload.
- [x] Add no-candidate-device error test.

### C.3 Phase C validation and bookkeeping

- [x] Run simulator package tests.
- [x] Run `GOWORK=off go test ./... -count=1`.
- [x] Update diary/changelog/doc relations.
- [x] Commit Phase C.

## Implementation Phase D — Artifacts and manifests

### D.1 Manifest package

- [x] Create `pkg/codesign/artifacts` package.
- [x] Define `RunManifest`, `MetricResult`, and `ArtifactRef`.
- [x] Add manifest schema version and backend fields.
- [x] Implement manifest read/write JSON helpers.
- [x] Implement optional events JSONL writer.
- [x] Implement config hash helper.
- [x] Add round-trip and JSONL tests.

### D.2 Manifest integration

- [x] Convert simulator `RunResult` to `RunManifest`.
- [x] Write `run.yaml`, `run_manifest.json`, and optional `events.jsonl` into deterministic run directories.
- [x] Add golden manifest for offload break-even run.

### D.3 Phase D validation and bookkeeping

- [x] Run artifact package tests.
- [x] Run `GOWORK=off go test ./... -count=1`.
- [ ] Update diary/changelog/doc relations.
- [ ] Commit Phase D.

## Implementation Phase E — Experiment CLI commands

### E.1 Command structure

- [x] Add `researchctl experiment` command group.
- [x] Add `researchctl experiment run <run-spec.yaml> --out <dir> --output json|yaml`.
- [x] Add `researchctl experiment scaffold-run <project> <experiment-id> --out <dir>`.
- [x] Wire command group into root command.
- [x] Add examples under `examples/codesign/runs/`.

### E.2 CLI tests and smoke commands

- [x] Add command tests for `experiment run`.
- [x] Add command tests for invalid run specs.
- [x] Smoke run offload-breakeven YAML into a temp directory.
- [x] Confirm output manifest path exists.

### E.3 Phase E validation and bookkeeping

- [x] Run command tests.
- [x] Run `GOWORK=off go test ./... -count=1`.
- [ ] Update diary/changelog/doc relations.
- [ ] Commit Phase E.

## Implementation Phase F — Research graph manifest bridge

### F.1 Patch planner

- [x] Create `pkg/research/experimentrun` package.
- [x] Define `ProjectPatchPlan` and `ProjectPatch`.
- [x] Implement manifest import patch planning.
- [x] Find experiment by manifest experiment ID.
- [x] Link generated evidence to experiment hypotheses.
- [x] Reference manifest path in `EvidenceSpec.ArtifactRefs`.
- [x] Suggest experiment status update to `review` when required metrics are available.
- [x] Add stable evidence ID generation.

### F.2 CLI import command

- [x] Add `researchctl experiment import-manifest <project> <manifest.json> --dry-run`.
- [x] Emit patch plan as JSON/YAML.
- [x] Return non-zero for missing experiment or structurally invalid project.
- [x] Add golden patch-plan tests.

### F.3 Phase F validation and bookkeeping

- [x] Run focused tests.
- [x] Run `GOWORK=off go test ./... -count=1`.
- [ ] Update diary/changelog/doc relations.
- [ ] Commit Phase F.

## Implementation Phase G — Reports, completion rules, docs, and release checks

### G.1 Completion and rendering integration

- [x] Teach completion rules how to recognize manifest-backed evidence if needed.
- [x] Add report block support for codesign metric summaries.
- [x] Add fixture project that includes manifest-backed evidence.
- [x] Add render golden test with codesign metrics.

### G.2 Documentation and help

- [x] Update README with experiment commands.
- [x] Add embedded help page for codesign experiments.
- [x] Update RESEARCHCTL-002 guide with implementation status.
- [x] Update glossary if new terms become API names.

### G.3 Final validation and delivery

- [x] Run `make test`.
- [x] Run `make lint`.
- [x] Run `make logcopter-check`.
- [x] Run CLI smoke test for the full experiment loop.
- [x] Run `docmgr doctor --ticket RESEARCHCTL-002 --stale-after 30`.
- [x] Upload updated RESEARCHCTL-002 bundle to reMarkable.
- [x] Commit final docs.
- [ ] Push branch.
