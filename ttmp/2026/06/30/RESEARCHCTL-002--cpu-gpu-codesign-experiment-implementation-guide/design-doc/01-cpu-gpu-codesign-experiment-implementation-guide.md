---
Title: CPU GPU codesign experiment implementation guide
Ticket: RESEARCHCTL-002
Status: active
Topics:
    - researchctl
    - cpu-gpu-codesign
    - experiments
    - architecture
    - implementation-guide
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: pkg/gojamodules/researchctl/builders.go
      Note: Current trusted JavaScript project builder API
    - Path: pkg/research/filesystem/plan.go
      Note: Current plan-based filesystem output model
    - Path: pkg/research/spec/types.go
      Note: Current Go research graph IR to integrate with
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/codesign-kernel.js
      Note: Primary JavaScript codesign simulator reference
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/lib/codesign-bridge.js
      Note: Reference bridge from simulation run to manifest/evidence
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/projects/offload-breakeven.project.js
      Note: Concrete researchctl project consuming run manifest
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/combined/runs/exp-001-two-device.run.js
      Note: Concrete two-device experiment run
ExternalSources: []
Summary: Intern-facing design and implementation guide for turning the JavaScript CPU/GPU codesign reference implementation into a Go/researchctl experiment runtime.
LastUpdated: 2026-06-30T14:28:43.645441542-07:00
WhatFor: Use this to implement the actual CPU/GPU codesign experiment layer on top of researchctl.
WhenToUse: Read before adding codesign simulation packages, experiment run commands, artifact manifests, or graph/evidence integration.
---


# CPU GPU codesign experiment implementation guide

## Executive Summary

This guide explains how to implement the actual CPU/GPU codesign experiment system now that `researchctl` has a project graph, JavaScript grammar, validation, safe filesystem apply, completion rules, report rendering, jsverbs examples, and embedded help. The implementation target is not “run one benchmark once.” The target is a repeatable research loop: define an offload hypothesis, run a cheap simulator or backend experiment, record a manifest, turn the manifest into `researchctl` evidence, check whether the experiment is done, render a report, and only then decide whether to graduate the policy to more expensive hardware.

The user-provided architecture document recommends a hardware ladder: start with a pure CPU simulator and trace replay, then test unified-memory behavior with Apple MLX/M-series, then CUDA on cheaper RTX/L4/A10-class hardware, then H100/H200, and only finally use Blackwell-class systems. The JavaScript reference implementation already encodes the first step of that ladder. Its `codesign-kernel.js` contains a small event-stream simulator, a plugin registry for devices/policies/metrics, a fixed workload model, device estimates, scheduling decisions, and metrics. Its `researchctl-engine.js` contains an earlier browser prototype of the graph/validation/apply/check-done/render workflow. Its bridge files show the crucial product idea: experiment runs and research project graphs are separate domains, and a thin bridge turns run results into artifact manifests, evidence, metrics, and decisions.

The Go implementation should preserve that separation. Add a `pkg/codesign` domain package for simulation specs, interpreters, event streams, policies, devices, and metric reducers. Add a `pkg/research/experimentrun` or `pkg/research/artifacts` package for durable run manifests and graph patching. Add CLI commands such as `researchctl experiment run`, `researchctl experiment import-manifest`, and `researchctl experiment ladder`. Keep `pkg/research/spec` as the research graph IR, keep JavaScript project files as trusted graph definitions, and keep filesystem writes plan-based.

The first intern milestone should implement the JavaScript reference’s pure CPU simulator in Go and integrate it with `researchctl` artifacts. It should not attempt MLX, CUDA, eBPF, CUPTI, Nsight, or Blackwell immediately. Those become later backends once the simulator produces stable manifests and research graph evidence.

## Scope

### In scope

- Explain the JavaScript reference implementation and how it maps to the Go codebase.
- Define a Go package architecture for CPU/GPU offload experiments.
- Define experiment specs, run manifests, event formats, metrics, and bridge APIs.
- Define CLI commands and filesystem layout.
- Define pseudocode for the simulator, metric reducers, manifest writer, and graph patching.
- Define a phased implementation plan for a new intern.
- Define tests and smoke commands.

### Out of scope for the first implementation milestone

- Running real CUDA, MLX, ROCm, FPGA, Hailo, Coral, or Blackwell experiments.
- Implementing eBPF/USDT/CUPTI/Metal trace collection.
- Implementing project-local executable plugins.
- Building a full web IDE.
- Optimizing simulation performance beyond small reproducible runs.

Those are intentionally later phases. The first milestone creates the stable experiment vocabulary and artifact loop.

## Source Material and File Map

### Primary source files copied into the ticket

The curated source directory is:

```text
ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/02-reference-js-implementation/
```

The most important files are:

| File | Why it matters |
| --- | --- |
| `combined/codesign-kernel.js` | Primary simulation reference. Defines event streams, plugin registry, simulator interpreter, topology/workload/app builders, simple devices, policies, bandwidth-aware devices, and metrics. |
| `combined/researchctl-engine.js` | Browser prototype of researchctl-style validation, status, apply dry-run, check-done, and report rendering. Useful for behavior shape, but the Go implementation is now more authoritative. |
| `combined/lib/codesign-bridge.js` | Shows the bridge contract: run a codesign app, compute metrics, write/read a run manifest. |
| `combined/runs/exp-001-two-device.run.js` | Concrete two-device run script that creates CPU and accelerator devices, runs `min_finish_time`, computes `latency_p95` and `tasks_by_device`, and writes a run manifest. |
| `combined/projects/offload-breakeven.project.js` | Concrete research project script that reads a run manifest and turns it into experiment status, required metrics, success criteria, and evidence. |
| `combined/tier2-program.js` | Shows a higher-level pattern where one project contains several backed experiments and a decision. |
| `combined/tier3-ladder.js` | Shows the hardware validation ladder: CPU simulator, MLX, consumer RTX, H100/H200, B200/GB200. |
| `codesign-bench-ide/core.js` | Earlier standalone simulator core. Useful to cross-check domain behavior. |
| `researchctl-bench-ide/engine.js` | Earlier standalone researchctl prototype. Useful to understand original UI behavior. |
| `reference-docs/01-cpu-gpu-codesign-architectures.md` | Source architecture conversation that motivates the hardware ladder, eBPF/USDT instrumentation, and backend choices. |

### Current Go codebase files to understand first

| File | Current responsibility |
| --- | --- |
| `pkg/research/spec/types.go` | Typed research graph IR. Defines `ResearchProjectSpec`, `ExperimentSpec`, `EvidenceSpec`, `DecisionSpec`, `ReportSpec`, and related structs. |
| `pkg/research/validate/structural.go` | Structural graph validation: root fields, IDs, enums, references, review rule tolerance, dependency cycles. |
| `pkg/research/graph/graph.go` | Graph index and reference index. Used by validation, completion rules, and rendering. |
| `pkg/research/filesystem/plan.go` | Plan-based filesystem layout for project graph outputs. |
| `pkg/research/filesystem/write.go` | Safe write execution with generated marker and conflict protection. |
| `pkg/research/rules/rules.go` | Built-in completion rules for experiments, decisions, and hypotheses. |
| `pkg/research/render/render.go` | Markdown report block renderer. |
| `pkg/gojamodules/researchctl/builders.go` | Trusted JavaScript fluent builder API exposed as `require("researchctl")`. |
| `cmd/researchctl/cmds/*.go` | CLI entrypoints for validate, export, status, apply, check-done, render, and help. |

## Mental Model: Two Graphs, One Bridge

The system has two distinct but connected models.

1. The **codesign experiment model** describes machines, tasks, scheduling policies, runs, events, metrics, and artifacts.
2. The **researchctl graph model** describes research claims, hypotheses, experiments, evidence, decisions, reports, and completion rules.

Do not merge these into one mega-struct. The reference implementation avoids that mistake: `codesign-kernel.js` runs simulations, while `researchctl-engine.js` models research workflow, and `codesign-bridge.js` converts run results into the subset the research graph needs.

```mermaid
flowchart LR
  subgraph Codesign[Codesign experiment domain]
    Topology[Topology: CPU/GPU/NPU devices]
    Workload[Workload: requests and stages]
    Policy[Policy: scheduling decision]
    Simulator[Simulator interpreter]
    Events[Event stream]
    Metrics[Metric reducers]
  end

  subgraph Bridge[Bridge / artifact layer]
    Manifest[run_manifest.json]
    Summary[metric summary]
    Patch[research graph patch]
  end

  subgraph Research[researchctl graph]
    Hypothesis[Hypothesis]
    Experiment[ExperimentSpec]
    Evidence[EvidenceSpec]
    Decision[DecisionSpec]
    Report[ReportSpec]
  end

  Topology --> Simulator
  Workload --> Simulator
  Policy --> Simulator
  Simulator --> Events
  Events --> Metrics
  Metrics --> Manifest
  Events --> Manifest
  Manifest --> Summary
  Manifest --> Patch
  Patch --> Evidence
  Experiment --> Manifest
  Hypothesis --> Experiment
  Evidence --> Hypothesis
  Evidence --> Decision
  Decision --> Report
```

The bridge is where the actual research value appears. A simulator run by itself is just data. A `researchctl` project by itself is just intent. The bridge turns data into evidence attached to a hypothesis.

## What the JavaScript Reference Implements

### Event stream

`combined/codesign-kernel.js` begins with `EventStream` and `GroupedEventStream` at line 2. These are intentionally small query wrappers over an array of events. They support:

- `ofType(type)` for filtering by event type.
- `where(pred)` for arbitrary predicates.
- `count()` for event counts.
- `sum(sel)`, `mean(sel)`, and `percentile(sel, p)` for metric reduction.
- `groupBy(key)` for per-device or per-stage aggregations.

The Go implementation should keep this model simple. Use a slice of events and a small query/reducer API. Do not introduce a database or streaming engine for the first milestone.

Suggested Go package:

```text
pkg/codesign/events
```

Suggested Go API:

```go
type Event struct {
    RunID     string         `json:"runId" yaml:"runId"`
    EventID   string         `json:"eventId" yaml:"eventId"`
    EventType string         `json:"eventType" yaml:"eventType"`
    TsNS      int64          `json:"tsNs" yaml:"tsNs"`
    RequestID string         `json:"requestId,omitempty" yaml:"requestId,omitempty"`
    TaskID    string         `json:"taskId,omitempty" yaml:"taskId,omitempty"`
    DeviceID  string         `json:"deviceId,omitempty" yaml:"deviceId,omitempty"`
    Metadata  map[string]any `json:"metadata,omitempty" yaml:"metadata,omitempty"`
}

type Stream []Event

func (s Stream) OfType(t string) Stream
func (s Stream) Count() int
func (s Stream) Percentile(selector func(Event) float64, p float64) float64
func (s Stream) GroupBy(key func(Event) string) GroupedStream
```

### Plugin registry

`combined/codesign-kernel.js` defines `InMemoryRegistry` at line 46. It registers factories for:

- device types,
- policy types,
- metric types.

The reference methods are `device(type, factory)`, `policy(type, factory)`, `metric(type, factory)`, then `createDevice`, `createPolicy`, and `createMetric`. This is enough for a first Go implementation too.

Suggested package:

```text
pkg/codesign/registry
```

Suggested Go API:

```go
type DeviceFactory func(DeviceSpec) (Device, error)
type PolicyFactory func(PolicySpec) (Policy, error)
type MetricFactory func(MetricSpec) (Metric, error)

type Registry struct {
    devices map[string]DeviceFactory
    policies map[string]PolicyFactory
    metrics map[string]MetricFactory
}

func (r *Registry) RegisterDevice(kind string, f DeviceFactory) error
func (r *Registry) RegisterPolicy(kind string, f PolicyFactory) error
func (r *Registry) RegisterMetric(kind string, f MetricFactory) error
func (r *Registry) CreateDevice(spec DeviceSpec) (Device, error)
func (r *Registry) CreatePolicy(spec PolicySpec) (Policy, error)
func (r *Registry) CreateMetric(spec MetricSpec) (Metric, error)
```

Keep the registry in-process for now. Later, executable plugins can adapt into the same interfaces.

### Simulator interpreter

`SimpleSimulatorInterpreter` starts at `combined/codesign-kernel.js:73`. It is the heart of the reference implementation. For each request and each stage, it:

1. emits `run_started`,
2. creates runtime devices from topology specs,
3. initializes per-device state,
4. creates the policy,
5. emits `request_submitted`,
6. builds a task for each workload stage,
7. filters compatible candidate devices,
8. asks the policy to choose a device,
9. emits `scheduler_decision`,
10. runs the device,
11. emits `task_started`,
12. emits `task_completed`,
13. emits `request_completed`,
14. emits `run_finished`,
15. computes metrics from the final event stream.

The Go implementation should preserve this event vocabulary because it maps directly to metrics and future trace collectors.

Pseudocode:

```text
run(spec):
  runID = deterministic or timestamp id
  events = []
  emit(run_started, ts=0)

  devices = registry.createDevices(spec.topology.devices)
  state = initialize busyUntilNs/tasksCompleted per device
  policy = registry.createPolicy(spec.policy)

  for i in 0 .. workload.count-1:
    requestID = "req-i"
    requestStart = i * workload.interarrivalNs
    requestNow = requestStart
    emit(request_submitted, requestStart, requestID)

    for each stage in workload.stages:
      task = build task from stage/request
      state.nowNs = requestNow
      candidates = devices where device.canRun(task)
      if candidates empty: error

      decision = policy.choose(task, candidates, state)
      device = deviceByID(decision.chosenDeviceId)
      emit(scheduler_decision, requestNow, task, device, scores, reason)

      result = device.run(task, state)
      emit(task_started, result.startNs, task, device)
      emit(task_completed, result.finishNs, task, device, duration)
      requestNow = result.finishNs

    emit(request_completed, requestNow, requestID, latency = requestNow-requestStart)

  emit(run_finished, max event timestamp)
  metrics = spec.metrics.map(metric.compute(EventStream(events)))
  return RunResult(runID, events, metrics)
```

### Device model

The reference implements two important device families.

`simpleSimPlugin()` begins around `combined/codesign-kernel.js:272`. Its `simple_device` uses:

```text
durationNs = setupNs + ceil(task.computeUnits / speed)
startNs    = max(state.nowNs, deviceState.busyUntilNs)
finishNs   = startNs + durationNs
score      = finishNs
```

`bandwidthAwareDevicePlugin()` begins around `combined/codesign-kernel.js:383`. Its `bandwidth_device` adds transfer cost:

```text
transferNs = ceil((task.bytesIn + task.bytesOut) / bandwidthBytesPerNs)
computeNs  = ceil(task.computeUnits / computeUnitsPerNs)
finishNs   = startNs + setupNs + transferNs + computeNs
```

The first Go milestone should implement both. They are enough to model the core offload break-even question:

- small tasks may stay on CPU because accelerator setup dominates,
- large compute-heavy tasks move to accelerator,
- transfer-heavy tasks may stay on CPU even if accelerator compute is faster.

Suggested Go API:

```go
type Device interface {
    ID() string
    CanRun(Task) bool
    Estimate(Task, State) Estimate
    Run(Task, *State) TaskResult
}

type SimpleDeviceConfig struct {
    Speed   float64 `json:"speed" yaml:"speed"`
    SetupNS int64   `json:"setupNs,omitempty" yaml:"setupNs,omitempty"`
    Lanes   int     `json:"lanes,omitempty" yaml:"lanes,omitempty"`
}

type BandwidthDeviceConfig struct {
    Speed              float64 `json:"speed" yaml:"speed"`
    BandwidthBytesPerNS float64 `json:"bandwidthBytesPerNs" yaml:"bandwidthBytesPerNs"`
    SetupNS            int64   `json:"setupNs,omitempty" yaml:"setupNs,omitempty"`
}
```

### Policy model

The reference has three useful policies.

- `first_available`: choose the first compatible candidate.
- `min_finish_time`: ask each device for an estimate and choose the lowest finish time.
- `prefer_accel_unless_small`: use CPU below a threshold, otherwise prefer accelerator.
- `round_robin`: useful for demonstrating stateful policy behavior.

The first production milestone should implement at least `first_available` and `min_finish_time`. `round_robin` and `prefer_accel_unless_small` are good test fixtures.

Suggested Go API:

```go
type Policy interface {
    ID() string
    Choose(task Task, candidates []Device, state State) (Decision, error)
}

type Decision struct {
    TaskID         string             `json:"taskId" yaml:"taskId"`
    ChosenDeviceID string            `json:"chosenDeviceId" yaml:"chosenDeviceId"`
    CandidateScores map[string]float64 `json:"candidateScores" yaml:"candidateScores"`
    Reason         string             `json:"reason" yaml:"reason"`
}
```

### Metrics

`defaultMetricsPlugin()` computes:

- `request_count`,
- `latency_p95`,
- `tasks_by_device`.

These should become built-in metric reducers. They are enough to support the first report and decision:

- Did the run complete the expected number of requests?
- What is p95 latency?
- Which device actually handled the tasks?

Suggested Go API:

```go
type Metric interface {
    ID() string
    Compute(events events.Stream) (MetricResult, error)
}

type MetricResult struct {
    ID    string `json:"id" yaml:"id"`
    Value any    `json:"value" yaml:"value"`
    Unit  string `json:"unit,omitempty" yaml:"unit,omitempty"`
}
```

### Bridge and run manifests

`combined/lib/codesign-bridge.js` is the most important product integration file. It defines:

- `runExperimentSim(codesignApp)`,
- `writeRunManifest(filePath, run)`,
- `readRunManifest(filePath)`.

The manifest intentionally persists only the subset that a project script needs later:

```json
{
  "runId": "...",
  "eventCount": 123,
  "metrics": [
    { "id": "latency_p95", "value": 1234, "unit": "ns" }
  ]
}
```

This is the right default. Full event traces can be large and may be optional artifacts; the manifest should stay small and stable.

Suggested package:

```text
pkg/codesign/artifacts
```

Suggested Go structs:

```go
type RunManifest struct {
    SchemaVersion int            `json:"schemaVersion" yaml:"schemaVersion"`
    RunID         string         `json:"runId" yaml:"runId"`
    ExperimentID  spec.ID        `json:"experimentId" yaml:"experimentId"`
    ProjectID     string         `json:"projectId,omitempty" yaml:"projectId,omitempty"`
    Backend       string         `json:"backend" yaml:"backend"` // cpu-sim, mlx, cuda, etc.
    StartedAt     time.Time      `json:"startedAt" yaml:"startedAt"`
    EventCount    int            `json:"eventCount" yaml:"eventCount"`
    Metrics       []MetricResult `json:"metrics" yaml:"metrics"`
    Artifacts     []ArtifactRef  `json:"artifacts,omitempty" yaml:"artifacts,omitempty"`
    ConfigHash    string         `json:"configHash,omitempty" yaml:"configHash,omitempty"`
}

type ArtifactRef struct {
    Type string `json:"type" yaml:"type"`
    Path string `json:"path" yaml:"path"`
    Description string `json:"description,omitempty" yaml:"description,omitempty"`
}
```

### Project script pattern

`combined/runs/exp-001-two-device.run.js` defines a run. It constructs a CPU and accelerator, a fixed workload with one `infer` stage, uses `min_finish_time`, requests `latency_p95` and `tasks_by_device`, then writes a manifest.

`combined/projects/offload-breakeven.project.js` defines a project. It reads the manifest, sets experiment status to `review` or `blocked`, marks required metrics based on the manifest, writes success criteria containing metric summaries, and creates evidence.

The Go implementation should preserve this two-step workflow:

1. `experiment run` writes artifacts.
2. `project load/validate/render/check-done` reads artifacts and reflects their existence in the graph.

Do not hide run execution inside ordinary project loading. Project loading should stay deterministic and safe. Running experiments is side-effectful and belongs in explicit commands.

## Proposed Go Architecture

### Package overview

```text
pkg/codesign/
  spec/               # TopologySpec, WorkloadSpec, PolicySpec, MetricSpec, RunSpec
  events/             # Event, Stream, grouping, percentiles
  registry/           # Device/policy/metric factory registry
  simulator/          # SimpleSimulatorInterpreter
  devices/            # simple_device, bandwidth_device
  policies/           # first_available, min_finish_time, round_robin, prefer_accel_unless_small
  metrics/            # request_count, latency_p95, tasks_by_device
  artifacts/          # RunManifest read/write, artifact paths, config hashing

pkg/research/experimentrun/
  bridge.go           # Convert RunManifest into EvidenceSpec/graph patch suggestions
  patch.go            # Safe project patch model, not direct mutation at first

cmd/researchctl/cmds/
  experiment.go       # researchctl experiment subcommands
```

This keeps the domain simulator independent from the research graph. That matters because future MLX/CUDA/eBPF backends should reuse the same manifest shape without importing graph validation internals.

### Domain spec

The codesign spec should mirror the JavaScript builders but be typed and serializable.

```go
type RunSpec struct {
    SchemaVersion int          `json:"schemaVersion" yaml:"schemaVersion"`
    Kind          string       `json:"kind" yaml:"kind"` // CodesignRun
    Name          string       `json:"name" yaml:"name"`
    ExperimentID  spec.ID      `json:"experimentId" yaml:"experimentId"`
    Backend       string       `json:"backend" yaml:"backend"` // cpu-sim for v1
    Topology      TopologySpec `json:"topology" yaml:"topology"`
    Workload      WorkloadSpec `json:"workload" yaml:"workload"`
    Policy        PolicySpec   `json:"policy" yaml:"policy"`
    Metrics       []MetricSpec `json:"metrics" yaml:"metrics"`
}

type TopologySpec struct {
    Devices []DeviceSpec `json:"devices" yaml:"devices"`
}

type DeviceSpec struct {
    ID     string         `json:"id" yaml:"id"`
    Type   string         `json:"type" yaml:"type"`
    Config map[string]any `json:"config,omitempty" yaml:"config,omitempty"`
}

type WorkloadSpec struct {
    Type           string      `json:"type" yaml:"type"`
    Count          int         `json:"count" yaml:"count"`
    InterarrivalNS int64       `json:"interarrivalNs" yaml:"interarrivalNs"`
    Stages         []StageSpec `json:"stages" yaml:"stages"`
}

type StageSpec struct {
    ID               string   `json:"id" yaml:"id"`
    ComputeUnits     float64  `json:"computeUnits" yaml:"computeUnits"`
    BytesIn          int64    `json:"bytesIn,omitempty" yaml:"bytesIn,omitempty"`
    BytesOut         int64    `json:"bytesOut,omitempty" yaml:"bytesOut,omitempty"`
    SupportedDevices []string `json:"supportedDevices,omitempty" yaml:"supportedDevices,omitempty"`
}

type PolicySpec struct {
    ID     string         `json:"id" yaml:"id"`
    Type   string         `json:"type" yaml:"type"`
    Config map[string]any `json:"config,omitempty" yaml:"config,omitempty"`
}

type MetricSpec struct {
    ID     string         `json:"id" yaml:"id"`
    Type   string         `json:"type" yaml:"type"`
    Config map[string]any `json:"config,omitempty" yaml:"config,omitempty"`
}
```

### Filesystem layout

`researchctl apply` currently writes project graph scaffolding through `pkg/research/filesystem/plan.go`. The experiment runtime should use that layout rather than invent a second one.

Recommended layout for one experiment:

```text
experiments/EXP-001_two-device-break-even/
  experiment.yaml          # generated from ResearchProjectSpec.ExperimentSpec
  runbook.md               # generated scaffold, then human reviewed
  runs/
    2026-06-30T21-45-00Z_cpu-sim/
      run.yaml             # CodesignRun spec actually executed
      run_manifest.json    # stable manifest used by researchctl bridge
      events.jsonl         # optional full event trace
      metrics.json         # optional expanded metrics
      summary.md           # generated human summary
```

The manifest path should be referenced by `EvidenceSpec.ArtifactRefs` after import:

```yaml
evidence:
  - id: EVD-EXP-001-20260630
    summary: CPU simulator run for two-device break-even experiment.
    kind: codesign_run_manifest
    status: processed
    supports: [H-001]
    artifactRefs:
      - experiments/EXP-001_two-device-break-even/runs/2026-06-30T21-45-00Z_cpu-sim/run_manifest.json
```

### CLI commands

Add an `experiment` command group.

```text
researchctl experiment run <run-spec.yaml> --out <project-root>
researchctl experiment run-project <project-file> <experiment-id> --backend cpu-sim --out <project-root>
researchctl experiment import-manifest <project-file> <manifest.json> --dry-run
researchctl experiment ladder <project-file> <hypothesis-id> --out <project-root>
```

Minimum viable commands:

1. `researchctl experiment run <run-spec.yaml> --out <dir>`
   - Reads a `CodesignRun` spec.
   - Runs the CPU simulator.
   - Writes `run_manifest.json` and optional `events.jsonl`.
   - Prints the manifest path and metrics.

2. `researchctl experiment import-manifest <project> <manifest.json> --dry-run`
   - Reads a project and manifest.
   - Suggests `EvidenceSpec` and possible `ExperimentSpec.Status` changes.
   - Does not mutate the project in v1; emits a patch plan.

3. `researchctl experiment scaffold-run <project> <experiment-id>`
   - Uses an experiment’s `ConfigPath` to locate or write a starter `CodesignRun` YAML.
   - This helps interns avoid manually inventing run specs.

### Graph patching model

Do not directly edit user project files at first. Emit a patch plan. This matches `apply --dry-run` safety philosophy.

Suggested patch type:

```go
type ProjectPatchPlan struct {
    ProjectPath string        `json:"projectPath" yaml:"projectPath"`
    Patches     []ProjectPatch `json:"patches" yaml:"patches"`
}

type ProjectPatch struct {
    Operation string `json:"operation" yaml:"operation"` // add-evidence, update-experiment-status
    Path      string `json:"path" yaml:"path"`
    Reason    string `json:"reason" yaml:"reason"`
    Value     any    `json:"value" yaml:"value"`
}
```

Patch example:

```json
{
  "operation": "add-evidence",
  "path": "evidence",
  "reason": "run_manifest.json contains latency_p95 and tasks_by_device for EXP-001",
  "value": {
    "id": "EVD-EXP-001-20260630T214500Z",
    "summary": "CPU simulator run completed for EXP-001",
    "kind": "codesign_run_manifest",
    "status": "processed",
    "supports": ["H-001"],
    "artifactRefs": ["experiments/EXP-001_two-device-break-even/runs/.../run_manifest.json"]
  }
}
```

Later, a `--write-project` or `project patch apply` command can safely apply patches after tests and review.

## Experiment Implementation Walkthrough for an Intern

### Step 1: Read the project graph model

Start with `pkg/research/spec/types.go`. The critical structs are:

- `ResearchProjectSpec` around line 56,
- `ExperimentSpec` around line 141,
- `EvidenceSpec` around line 214,
- `DecisionSpec` below the evidence types,
- `ReportSpec` and `ReviewRuleSpec` after decisions.

Your simulator should not alter these structs directly. It should produce artifacts that can later become evidence.

### Step 2: Implement `pkg/codesign/spec`

Create a new package with typed structs for codesign run specs. Use strict YAML/JSON decoders similar to `pkg/research/spec/types.go`.

Validation rules for v1:

- `kind` must be `CodesignRun`.
- `schemaVersion` must be `1`.
- `name` must be non-empty.
- `experimentId` must be non-empty.
- topology must contain at least one device.
- workload count must be positive.
- workload stages must be non-empty.
- each stage must have positive compute units.
- policy type must be registered.
- metric types must be registered.

### Step 3: Implement event stream reducers

Port `EventStream` from `codesign-kernel.js:2` into Go. Keep the API tiny and test it thoroughly.

Test cases:

- `OfType("request_completed")` returns only request completion events.
- `Percentile(latency, 95)` returns stable p95 for odd/even event counts.
- `GroupBy(deviceID).Count()` returns tasks per device.

### Step 4: Implement registry and built-ins

Port `InMemoryRegistry` from `codesign-kernel.js:46`.

Register built-ins in a function like:

```go
func DefaultRegistry() *registry.Registry {
    r := registry.New()
    devices.RegisterSimple(r)
    devices.RegisterBandwidth(r)
    policies.RegisterFirstAvailable(r)
    policies.RegisterMinFinishTime(r)
    policies.RegisterRoundRobin(r)
    metrics.RegisterDefault(r)
    return r
}
```

### Step 5: Implement the simulator

Port `SimpleSimulatorInterpreter` from `codesign-kernel.js:73`.

Important invariants:

- Event IDs must be stable within a run.
- `requestNow` advances after each stage.
- Device `busyUntilNs` is updated only when a task runs.
- A policy can inspect estimates without mutating device state.
- `scheduler_decision` must include candidate scores and reason.
- `task_completed` must include `durationNs`.
- `request_completed` must include `latencyNs`.

### Step 6: Implement manifests

Port the spirit of `lib/codesign-bridge.js:17`. The manifest should not contain every event by default. Store:

- run ID,
- experiment ID,
- backend,
- timestamp,
- event count,
- metrics,
- artifact refs,
- config hash.

Write full event traces separately as JSONL when `--events` or a config flag asks for it.

### Step 7: Implement CLI command `experiment run`

Command behavior:

```text
researchctl experiment run examples/runs/offload-breakeven.yaml --out ./scratch
```

Flow:

```text
load run spec
validate run spec
create registry with built-ins
run simulator
compute metrics
choose run directory under --out
write run.yaml
write run_manifest.json
optionally write events.jsonl
print structured result
```

Return JSON like:

```json
{
  "runId": "run-...",
  "manifestPath": "experiments/EXP-001.../runs/.../run_manifest.json",
  "eventCount": 402,
  "metrics": [
    { "id": "latency_p95", "value": 12345, "unit": "ns" },
    { "id": "tasks_by_device", "value": { "cpu0": 5, "accel0": 95 }, "unit": "tasks" }
  ]
}
```

### Step 8: Implement manifest import as patch planning

Use project graph facts:

- Find `ExperimentSpec` by manifest experiment ID.
- Find hypotheses linked by `ExperimentSpec.Hypotheses`.
- Build an evidence item supporting those hypotheses.
- Reference the manifest path in `ArtifactRefs`.
- Suggest experiment status `review` if required metrics are present.

Pseudocode:

```text
importManifest(project, manifest):
  idx = graph.NewIndex(project)
  exp = idx.Find(manifest.ExperimentID)
  if missing or not experiment: error

  evidenceID = stableEvidenceID(exp.ID, manifest.RunID)
  evidence = EvidenceSpec{
    ID: evidenceID,
    Summary: "Codesign run " + manifest.RunID + " for " + exp.Title,
    Kind: "codesign_run_manifest",
    Status: "processed",
    Supports: exp.Hypotheses,
    ArtifactRefs: [manifest.RelativePath],
    Metadata: {
      backend: manifest.Backend,
      metrics: manifest.Metrics,
      eventCount: manifest.EventCount,
    },
  }

  patches = [add evidence]
  if manifest has every required exp metric:
    patches += [update experiment status to review]
  return patch plan
```

### Step 9: Create examples

Add examples that mirror the JavaScript files:

```text
examples/codesign/runs/offload-breakeven.yaml
examples/codesign/runs/transfer-bound.yaml
examples/codesign/projects/offload-breakeven.project.js
```

The YAML run equivalent of `runs/exp-001-two-device.run.js` should look like:

```yaml
schemaVersion: 1
kind: CodesignRun
name: two-device break-even
experimentId: EXP-001
backend: cpu-sim
topology:
  devices:
    - id: cpu0
      type: simple_device
      config:
        speed: 1
    - id: accel0
      type: simple_device
      config:
        speed: 10
        setupNs: 500
workload:
  type: fixed
  count: 100
  interarrivalNs: 100
  stages:
    - id: infer
      computeUnits: 10000
      supportedDevices: [cpu0, accel0]
policy:
  id: min_finish_time
  type: min_finish_time
metrics:
  - id: latency_p95
    type: latency_p95
  - id: tasks_by_device
    type: tasks_by_device
```

## Hardware Ladder Strategy

The source architecture document argues that Blackwell GPU time is expensive and should be saved for final validation. The implementation should encode a ladder rather than a single backend.

```mermaid
flowchart TD
  A[CPU simulator] --> B[Trace replay]
  B --> C[Apple MLX / unified memory]
  C --> D[Cheap CUDA: RTX/L4/A10/L40S]
  D --> E[H100/H200 short runs]
  E --> F[Blackwell final validation]

  A --> R[researchctl evidence]
  B --> R
  C --> R
  D --> R
  E --> R
  F --> R
```

For the first milestone, implement only `cpu-sim`. But define `RunManifest.Backend` now so later backends fit naturally.

Suggested backend names:

- `cpu-sim`,
- `trace-replay`,
- `mlx`,
- `cuda-rtx`,
- `cuda-l4`,
- `cuda-h100`,
- `cuda-blackwell`,
- `rocm`,
- `edge-accelerator`,
- `fpga-sim`.

### What each backend eventually contributes

| Backend | What it tests | First artifact shape |
| --- | --- | --- |
| `cpu-sim` | Scheduling policy, setup cost, transfer cost, queueing | synthetic event stream + manifest |
| `trace-replay` | Realistic arrival/stage sequences from captured traces | replayed event stream + manifest |
| `mlx` | Unified memory CPU/GPU placement | MLX timing manifest |
| `cuda-rtx` | CUDA launch/copy/stream behavior cheaply | CUPTI/Nsight-derived manifest |
| `cuda-h100` | Hopper-era GPU behavior before Blackwell | profiler summary manifest |
| `cuda-blackwell` | final target validation | final evidence manifest |
| `edge-accelerator` | Hailo/Coral/M5Stack-style static pipeline behavior | FPS/W and latency manifest |
| `fpga-sim` | deterministic/spatial pipeline behavior | latency/jitter manifest |

## Decision Records

### Decision 1: Keep codesign runtime separate from research graph

- **Context:** The JavaScript reference has a simulation kernel and a researchctl engine with a bridge between them.
- **Options considered:** Merge run specs into `ResearchProjectSpec`; keep all experiment state external; create a separate codesign domain with bridge artifacts.
- **Decision:** Create separate `pkg/codesign` packages and connect them to `researchctl` through manifests and patch plans.
- **Rationale:** Simulation/backends will grow independently from the research graph. CUDA/MLX/eBPF integrations should not import graph validation just to produce metrics.
- **Consequences:** There is one more package boundary, but artifacts are more reusable and easier to test.
- **Status:** proposed.

### Decision 2: Store small run manifests by default, not full event traces

- **Context:** `lib/codesign-bridge.js` writes `runId`, `eventCount`, and metrics rather than the entire event stream.
- **Options considered:** Persist all events in the manifest; persist only metrics; persist metrics plus event count and artifact refs.
- **Decision:** Manifest contains summary data and points to optional full traces.
- **Rationale:** Project scripts and completion rules need stable summaries. Full traces may be large and backend-specific.
- **Consequences:** Debugging deep scheduling behavior requires opening `events.jsonl` when present.
- **Status:** proposed.

### Decision 3: Use patch plans before mutating project files

- **Context:** `researchctl apply` already uses plan-based writes and conflict detection.
- **Options considered:** Directly rewrite project YAML after import; require manual updates only; emit patch plans first.
- **Decision:** Emit patch plans for manifest import in v1.
- **Rationale:** Research project files may be hand-authored or JavaScript-generated. Blind mutation would be risky.
- **Consequences:** Users apply evidence manually at first, but the safety model stays consistent.
- **Status:** proposed.

### Decision 4: Implement CPU simulator before real hardware backends

- **Context:** The architecture source recommends cheap policy validation before expensive hardware.
- **Options considered:** Start with CUDA; start with MLX; start with pure CPU simulator.
- **Decision:** Start with pure CPU simulator.
- **Rationale:** It is deterministic, cheap, CI-friendly, and already specified by the JavaScript reference.
- **Consequences:** Results are not final hardware performance; they are policy and workflow evidence.
- **Status:** proposed.

## Phased Implementation Plan

### Phase A: Codesign spec and event stream

Files to add:

```text
pkg/codesign/spec/types.go
pkg/codesign/spec/types_test.go
pkg/codesign/events/events.go
pkg/codesign/events/events_test.go
```

Deliverables:

- `CodesignRun` YAML/JSON structs.
- strict decode helpers.
- event stream query helpers.
- percentile and group-by tests.

Validation:

```bash
GOWORK=off go test ./pkg/codesign/spec ./pkg/codesign/events -count=1
```

### Phase B: Registry, devices, policies, metrics

Files to add:

```text
pkg/codesign/registry/registry.go
pkg/codesign/devices/simple.go
pkg/codesign/devices/bandwidth.go
pkg/codesign/policies/first_available.go
pkg/codesign/policies/min_finish_time.go
pkg/codesign/policies/round_robin.go
pkg/codesign/metrics/default.go
```

Deliverables:

- default registry,
- simple device,
- bandwidth-aware device,
- first available policy,
- min finish time policy,
- p95 latency metric,
- tasks-by-device metric.

Validation:

- Unit test device estimates.
- Unit test policy choices.
- Unit test metrics from hand-built event streams.

### Phase C: Simulator interpreter

Files to add:

```text
pkg/codesign/simulator/interpreter.go
pkg/codesign/simulator/interpreter_test.go
```

Deliverables:

- run loop matching `SimpleSimulatorInterpreter`,
- deterministic run ID option for tests,
- stable event vocabulary,
- run result with metrics.

Golden test scenario:

- CPU speed 1,
- accelerator speed 10,
- accelerator setup 500 ns,
- 100 requests,
- one infer stage,
- min_finish_time,
- metrics: `latency_p95`, `tasks_by_device`.

### Phase D: Artifacts and manifests

Files to add:

```text
pkg/codesign/artifacts/manifest.go
pkg/codesign/artifacts/write.go
pkg/codesign/artifacts/read.go
pkg/codesign/artifacts/manifest_test.go
```

Deliverables:

- manifest read/write,
- relative artifact path helper,
- optional events JSONL writer,
- config hash helper.

### Phase E: CLI experiment commands

Files to add:

```text
cmd/researchctl/cmds/experiment.go
examples/codesign/runs/offload-breakeven.yaml
```

Commands:

```bash
researchctl experiment run examples/codesign/runs/offload-breakeven.yaml --out ./scratch --output json
researchctl experiment import-manifest examples/projects/simulation_sprint.js ./scratch/.../run_manifest.json --dry-run --output json
```

### Phase F: Research graph bridge

Files to add:

```text
pkg/research/experimentrun/bridge.go
pkg/research/experimentrun/patch.go
pkg/research/experimentrun/bridge_test.go
```

Deliverables:

- convert manifest to evidence patch,
- detect required metric availability,
- suggest status updates,
- test project patch output.

### Phase G: Reports and completion integration

Enhance:

- `pkg/research/rules/rules.go`,
- `pkg/research/render/render.go`,
- `cmd/researchctl/doc/*.md`,
- `README.md`.

Deliverables:

- `check-done` can account for run manifest evidence.
- reports can include codesign metric summaries.
- help pages explain experiment commands.

## Testing Strategy

### Unit tests

- Spec decoding rejects unknown fields.
- Event stream reducers handle empty streams.
- Percentile math is deterministic.
- Device estimates do not mutate state.
- Device run mutates only the chosen device state.
- Policies return valid candidate IDs.
- Metrics compute expected values.
- Manifest read/write round-trips.
- Bridge patch plans are stable.

### Golden tests

Create a golden manifest for the two-device run:

```text
pkg/codesign/testdata/offload_breakeven_manifest.golden.json
```

Create a golden patch plan:

```text
pkg/research/experimentrun/testdata/offload_breakeven_patch.golden.json
```

### CLI smoke tests

```bash
TMP=$(mktemp -d)
GOWORK=off go run ./cmd/researchctl experiment run examples/codesign/runs/offload-breakeven.yaml --out "$TMP" --output json
find "$TMP" -type f | sort
GOWORK=off go run ./cmd/researchctl experiment import-manifest examples/projects/simulation_sprint.js "$TMP/.../run_manifest.json" --dry-run --output json
```

### End-to-end research loop smoke test

```text
1. validate project
2. apply project to output dir
3. scaffold or run experiment
4. write manifest
5. import manifest as patch plan
6. manually update project fixture or apply patch once supported
7. check-done EXP-001
8. render report RPT-001
```

## Common Pitfalls for the Intern

### Do not run experiments during project load

Project files can be JavaScript, but `projectio.LoadProject` should remain a loader. It should not run simulations, write manifests, or call hardware. Side effects belong in explicit `experiment run` commands.

### Do not put every event into the research graph

The graph needs evidence and artifact references. It does not need one `EvidenceSpec` per task. Keep detailed traces as artifacts.

### Do not implement CUDA first

CUDA is tempting but will slow the project before the workflow is stable. The CPU simulator proves the research loop and CI behavior first.

### Do not couple policy to device IDs too tightly

The reference `prefer_accel_unless_small` checks whether IDs contain `cpu` or `accel`. That is acceptable as a toy policy, but production policy should use device metadata/capabilities.

### Do not skip conflict-safe writes

Generated experiment artifacts can be written freely into run directories, but project graph files may be hand-authored. Reuse plan/patch behavior.

## API Reference Summary

### Codesign run spec

```go
spec.ReadRun(path) (*RunSpec, error)
spec.WriteRunYAML(w io.Writer, run *RunSpec) error
```

### Registry

```go
registry.New() *Registry
registry.Default() *Registry
r.RegisterDevice(kind string, f DeviceFactory) error
r.RegisterPolicy(kind string, f PolicyFactory) error
r.RegisterMetric(kind string, f MetricFactory) error
```

### Simulator

```go
simulator.New(registry *registry.Registry) *Interpreter
interpreter.Run(ctx context.Context, run *codesignspec.RunSpec) (*RunResult, error)
```

### Artifacts

```go
artifacts.WriteManifest(path string, manifest RunManifest) error
artifacts.ReadManifest(path string) (*RunManifest, error)
artifacts.WriteEventsJSONL(path string, events []events.Event) error
```

### Bridge

```go
experimentrun.PlanManifestImport(project *researchspec.ResearchProjectSpec, manifest *artifacts.RunManifest, opts Options) (ProjectPatchPlan, error)
```

### CLI

```text
researchctl experiment run <run-spec.yaml> --out <dir> --output json
researchctl experiment import-manifest <project> <manifest.json> --dry-run --output json
researchctl experiment scaffold-run <project> <experiment-id> --out <dir>
```

## Suggested First PR Breakdown

### PR 1: Codesign core domain

- Add `pkg/codesign/spec`.
- Add `pkg/codesign/events`.
- Add registry, devices, policies, metrics.
- Add unit tests.

### PR 2: CPU simulator

- Add simulator interpreter.
- Add two-device fixture.
- Add golden run result or manifest.

### PR 3: Manifest artifacts

- Add manifest structs and read/write helpers.
- Add event JSONL writer.
- Add CLI `experiment run`.

### PR 4: Research bridge

- Add manifest import patch planner.
- Add CLI `experiment import-manifest --dry-run`.
- Add docs and smoke tests.

### PR 5: Report/check-done integration

- Teach completion rules about manifest evidence if needed.
- Add report block for codesign metrics.
- Update README/help.

## Review Checklist

A reviewer should ask:

- Can the simulator run without touching the research graph?
- Can the manifest be read without replaying the run?
- Are event names and metric names stable?
- Does every generated artifact have a deterministic path?
- Does manifest import produce a patch plan rather than mutating hand-authored project files?
- Do tests prove CPU-vs-accelerator, transfer-bound, and policy-comparison scenarios?
- Can this later support MLX/CUDA without changing `ResearchProjectSpec`?

## References

### Curated source references

- `sources/02-reference-js-implementation/00-manifest.md`
- `sources/02-reference-js-implementation/combined/codesign-kernel.js`
- `sources/02-reference-js-implementation/combined/researchctl-engine.js`
- `sources/02-reference-js-implementation/combined/lib/codesign-bridge.js`
- `sources/02-reference-js-implementation/combined/runs/exp-001-two-device.run.js`
- `sources/02-reference-js-implementation/combined/projects/offload-breakeven.project.js`
- `sources/02-reference-js-implementation/combined/tier2-program.js`
- `sources/02-reference-js-implementation/combined/tier3-ladder.js`
- `sources/02-reference-js-implementation/reference-docs/01-cpu-gpu-codesign-architectures.md`

### Current implementation references

- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/spec/types.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/filesystem/plan.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/filesystem/write.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/researchctl/builders.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/rules/rules.go`
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/render/render.go`

## Implementation status after Phases B-G

The initial Go implementation now covers the full deterministic `cpu-sim` loop described in this guide.

- `pkg/codesign/registry` defines runtime extension contracts for devices, policies, and metrics.
- `pkg/codesign/devices`, `pkg/codesign/policies`, and `pkg/codesign/metrics` provide the built-in two-device simulation vocabulary.
- `pkg/codesign/simulator` runs `CodesignRun` YAML specs and emits lifecycle events plus metric results.
- `pkg/codesign/artifacts` writes the copied run spec, manifest, optional JSONL event stream, and config hash into deterministic run directories.
- `researchctl experiment run` executes the simulator; `researchctl experiment scaffold-run` writes a starter run YAML from a project experiment; `researchctl experiment import-manifest --dry-run` plans graph patches from a manifest.
- `pkg/research/experimentrun` is the thin bridge from run manifests to evidence/status patch plans.
- The report renderer now has a `codesign-metrics` block, and the completion rule understands manifest-backed metric evidence when such evidence is present.

The implementation remains intentionally conservative: manifest import is still dry-run/plan-only, and the simulator is the deterministic CPU backend rather than a real MLX/CUDA/eBPF backend. That keeps CI fast and makes the first evidence loop reviewable before adding host-specific instrumentation.
