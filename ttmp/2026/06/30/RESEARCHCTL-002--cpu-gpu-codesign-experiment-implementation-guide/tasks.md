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

- [ ] Create `pkg/codesign/spec` package.
- [ ] Define `RunSpec` with `schemaVersion`, `kind`, `name`, `experimentId`, `backend`, `topology`, `workload`, `policy`, and `metrics`.
- [ ] Define `TopologySpec`, `DeviceSpec`, `WorkloadSpec`, `StageSpec`, `PolicySpec`, and `MetricSpec`.
- [ ] Define constants for supported schema version and `CodesignRun` kind.
- [ ] Add strict YAML decoder and JSON decoder helpers.
- [ ] Add `ReadRun`, `WriteRunYAML`, and `WriteRunJSON` helpers.
- [ ] Add structural validation for root fields, device IDs/types, workload count/stages, stage compute units, policy type, and metric IDs/types.
- [ ] Add a valid two-device YAML fixture mirroring `exp-001-two-device.run.js`.
- [ ] Add invalid fixtures for missing root fields and invalid workload/stages.
- [ ] Add spec decode/validation tests.

### A.2 `pkg/codesign/events`

- [ ] Create `pkg/codesign/events` package.
- [ ] Define `Event` with run ID, event ID, event type, timestamp, request/task/device fields, and metadata.
- [ ] Define `Stream` helpers: `OfType`, `Where`, `Count`, `Sum`, `Mean`, `Percentile`, and `GroupBy`.
- [ ] Define `GroupedStream` helpers: `Count` and `Mean`.
- [ ] Ensure percentile behavior is deterministic for empty, single, odd, and even event sets.
- [ ] Add event stream unit tests.

### A.3 Phase A validation and bookkeeping

- [ ] Run `GOWORK=off go test ./pkg/codesign/spec ./pkg/codesign/events -count=1`.
- [ ] Run `GOWORK=off go test ./... -count=1`.
- [ ] Update diary with Phase A implementation details and validation output.
- [ ] Update changelog and doc relations.
- [ ] Commit Phase A.

## Implementation Phase B — Registry, devices, policies, and metrics

### B.1 Registry

- [ ] Create `pkg/codesign/registry` package.
- [ ] Define `Device`, `Policy`, and `Metric` interfaces.
- [ ] Define `DeviceFactory`, `PolicyFactory`, and `MetricFactory` types.
- [ ] Implement duplicate-safe registration for devices, policies, and metrics.
- [ ] Implement `CreateDevice`, `CreatePolicy`, and `CreateMetric`.
- [ ] Add duplicate/missing-factory tests.

### B.2 Devices

- [ ] Create `pkg/codesign/devices` package.
- [ ] Implement `simple_device` using speed/setup cost.
- [ ] Implement `bandwidth_device` using speed/setup cost plus transfer bytes and bandwidth.
- [ ] Ensure `Estimate` does not mutate device state.
- [ ] Ensure `Run` mutates only the selected device state.
- [ ] Add unit tests for estimates and state mutation.

### B.3 Policies

- [ ] Create `pkg/codesign/policies` package.
- [ ] Implement `first_available`.
- [ ] Implement `min_finish_time`.
- [ ] Implement `round_robin`.
- [ ] Implement `prefer_accel_unless_small` as a demonstration policy.
- [ ] Add tests for each policy.

### B.4 Metrics

- [ ] Create `pkg/codesign/metrics` package.
- [ ] Implement `request_count`.
- [ ] Implement `latency_p95`.
- [ ] Implement `tasks_by_device`.
- [ ] Add metric reducer tests using hand-built events.

### B.5 Phase B validation and bookkeeping

- [ ] Run focused package tests.
- [ ] Run `GOWORK=off go test ./... -count=1`.
- [ ] Update diary/changelog/doc relations.
- [ ] Commit Phase B.

## Implementation Phase C — CPU simulator interpreter

### C.1 Simulator core

- [ ] Create `pkg/codesign/simulator` package.
- [ ] Define `State`, `DeviceState`, `Task`, `Estimate`, `TaskResult`, `Decision`, and `RunResult` types.
- [ ] Implement `Interpreter.Run` matching the JavaScript `SimpleSimulatorInterpreter` event flow.
- [ ] Emit `run_started`, `request_submitted`, `scheduler_decision`, `task_started`, `task_completed`, `request_completed`, and `run_finished`.
- [ ] Include candidate scores and decision reason in `scheduler_decision` metadata.
- [ ] Include duration in `task_completed` metadata.
- [ ] Include latency in `request_completed` metadata.
- [ ] Add deterministic run ID option for tests.

### C.2 Simulator tests

- [ ] Add two-device min-finish-time fixture test.
- [ ] Assert event order and event counts.
- [ ] Assert p95 latency metric is present.
- [ ] Assert `tasks_by_device` routes majority to accelerator for compute-heavy workload.
- [ ] Add no-candidate-device error test.

### C.3 Phase C validation and bookkeeping

- [ ] Run simulator package tests.
- [ ] Run `GOWORK=off go test ./... -count=1`.
- [ ] Update diary/changelog/doc relations.
- [ ] Commit Phase C.

## Implementation Phase D — Artifacts and manifests

### D.1 Manifest package

- [ ] Create `pkg/codesign/artifacts` package.
- [ ] Define `RunManifest`, `MetricResult`, and `ArtifactRef`.
- [ ] Add manifest schema version and backend fields.
- [ ] Implement manifest read/write JSON helpers.
- [ ] Implement optional events JSONL writer.
- [ ] Implement config hash helper.
- [ ] Add round-trip and JSONL tests.

### D.2 Manifest integration

- [ ] Convert simulator `RunResult` to `RunManifest`.
- [ ] Write `run.yaml`, `run_manifest.json`, and optional `events.jsonl` into deterministic run directories.
- [ ] Add golden manifest for offload break-even run.

### D.3 Phase D validation and bookkeeping

- [ ] Run artifact package tests.
- [ ] Run `GOWORK=off go test ./... -count=1`.
- [ ] Update diary/changelog/doc relations.
- [ ] Commit Phase D.

## Implementation Phase E — Experiment CLI commands

### E.1 Command structure

- [ ] Add `researchctl experiment` command group.
- [ ] Add `researchctl experiment run <run-spec.yaml> --out <dir> --output json|yaml`.
- [ ] Add `researchctl experiment scaffold-run <project> <experiment-id> --out <dir>`.
- [ ] Wire command group into root command.
- [ ] Add examples under `examples/codesign/runs/`.

### E.2 CLI tests and smoke commands

- [ ] Add command tests for `experiment run`.
- [ ] Add command tests for invalid run specs.
- [ ] Smoke run offload-breakeven YAML into a temp directory.
- [ ] Confirm output manifest path exists.

### E.3 Phase E validation and bookkeeping

- [ ] Run command tests.
- [ ] Run `GOWORK=off go test ./... -count=1`.
- [ ] Update diary/changelog/doc relations.
- [ ] Commit Phase E.

## Implementation Phase F — Research graph manifest bridge

### F.1 Patch planner

- [ ] Create `pkg/research/experimentrun` package.
- [ ] Define `ProjectPatchPlan` and `ProjectPatch`.
- [ ] Implement manifest import patch planning.
- [ ] Find experiment by manifest experiment ID.
- [ ] Link generated evidence to experiment hypotheses.
- [ ] Reference manifest path in `EvidenceSpec.ArtifactRefs`.
- [ ] Suggest experiment status update to `review` when required metrics are available.
- [ ] Add stable evidence ID generation.

### F.2 CLI import command

- [ ] Add `researchctl experiment import-manifest <project> <manifest.json> --dry-run`.
- [ ] Emit patch plan as JSON/YAML.
- [ ] Return non-zero for missing experiment or structurally invalid project.
- [ ] Add golden patch-plan tests.

### F.3 Phase F validation and bookkeeping

- [ ] Run focused tests.
- [ ] Run `GOWORK=off go test ./... -count=1`.
- [ ] Update diary/changelog/doc relations.
- [ ] Commit Phase F.

## Implementation Phase G — Reports, completion rules, docs, and release checks

### G.1 Completion and rendering integration

- [ ] Teach completion rules how to recognize manifest-backed evidence if needed.
- [ ] Add report block support for codesign metric summaries.
- [ ] Add fixture project that includes manifest-backed evidence.
- [ ] Add render golden test with codesign metrics.

### G.2 Documentation and help

- [ ] Update README with experiment commands.
- [ ] Add embedded help page for codesign experiments.
- [ ] Update RESEARCHCTL-002 guide with implementation status.
- [ ] Update glossary if new terms become API names.

### G.3 Final validation and delivery

- [ ] Run `make test`.
- [ ] Run `make lint`.
- [ ] Run `make logcopter-check`.
- [ ] Run CLI smoke test for the full experiment loop.
- [ ] Run `docmgr doctor --ticket RESEARCHCTL-002 --stale-after 30`.
- [ ] Upload updated RESEARCHCTL-002 bundle to reMarkable.
- [ ] Commit final docs.
- [ ] Push branch.
