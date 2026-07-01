---
Title: Codesign go-go-goja bindings implementation guide
Ticket: RESEARCHCTL-003
Status: active
Topics:
    - researchctl
    - cpu-gpu-codesign
    - go-go-goja
    - javascript-bindings
    - implementation-guide
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: pkg/codesign/artifacts/manifest.go
      Note: Manifest and artifact writer API to expose to JavaScript
    - Path: pkg/codesign/simulator/simulator.go
      Note: Go simulation source of truth to expose through the codesign module
    - Path: pkg/codesign/spec/types.go
      Note: CodesignRun schema and validation source of truth
    - Path: pkg/gojamodules/researchctl/builders.go
      Note: Existing fluent builder implementation pattern for JavaScript-facing APIs
    - Path: pkg/gojamodules/researchctl/module.go
      Note: Existing go-go-goja native module registration and TypeScript declaration pattern
    - Path: pkg/research/experimentrun/bridge.go
      Note: Manifest-to-research patch planner that informs bridge boundaries
    - Path: pkg/research/projectio/load.go
      Note: Project-loader runtime boundary that should remain restricted to researchctl
ExternalSources: []
Summary: Intern-facing design and implementation guide for adding a go-go-goja native `codesign` module to researchctl.
LastUpdated: 2026-07-01T09:42:08.615632379-07:00
WhatFor: Use this when implementing `pkg/gojamodules/codesign`, TypeScript declarations, integration tests, and future workbench runtimes.
WhenToUse: Read before exposing codesign simulation, manifest, or artifact APIs to JavaScript through go-go-goja.
---


# Codesign go-go-goja bindings implementation guide

## Executive summary

This guide describes how to implement a go-go-goja native module named `codesign` for `researchctl`. The module will let trusted JavaScript scripts call the Go CPU/GPU codesign runtime through `require("codesign")`. The binding should expose a JavaScript fluent builder grammar, run-spec validation, deterministic in-memory simulation, manifest construction, and artifact writing. It should reuse the Go packages that already exist under `pkg/codesign/*`; it should not port the browser prototype simulator back into JavaScript.

Update: the exact original prototype API is not a compatibility requirement. The preferred design is now a cleaner composable builder grammar centered on `codesign.runSpec(name)`, scoped lambdas, and `.use(fragment)` composition. See `design-doc/02-composable-fluent-builder-api-examples.md` for the revised API target and examples. The requested extension set in `design-doc/03-requested-codesign-api-extensions.md` is now integrated into that grammar: workload registries, sweeps, comparison metrics, richer device families, JavaScript callback devices/policies/metrics, and aggregate artifacts should fit the same builder/service model.

The work is the next natural step after RESEARCHCTL-002. That ticket implemented the actual Go runtime: typed `CodesignRun` specs, event streams, device/policy/metric registries, a deterministic `cpu-sim` interpreter, durable run manifests, a CLI workflow, a manifest-to-research patch planner, completion rules, and codesign report rendering. RESEARCHCTL-003 should make that runtime available to go-go-goja, so a future workbench or REPL session can combine `require("researchctl")` and `require("codesign")` in one JavaScript environment.

The original zip package already contains the workflow design. The `01-codesign-bench-ide` prototype shows the simulator UI: editable scripts and streams on the left; metrics, timeline, and charts on the right. The `02-researchctl-bench-ide` prototype shows the graph UI: one project input deriving graph, validate, check-done, status, apply, and render views. The `03-combined-codesign-researchctl` prototype shows the bridge: run the expensive simulation deliberately, persist a small manifest, then let researchctl consume that manifest as evidence. The Go implementation now provides the runtime that those prototypes were pointing toward.

## Problem statement

`researchctl` currently exposes only the research graph module to go-go-goja. JavaScript can do this:

```javascript
const researchctl = require("researchctl");
const project = researchctl.project("Offload study")
  .hypothesis("Accelerator wins", h => h.id("H-001"))
  .experiment("Two-device break-even", e => e.id("EXP-001").tests("H-001"));
```

That module is implemented in `pkg/gojamodules/researchctl`. It is already used by `.js` project files, jsverbs examples, and tests. The loader in `pkg/research/projectio/load.go` deliberately restricts project-file execution to `engine.MiddlewareOnly("researchctl")` so project loading remains narrow and safe.

There is no equivalent `codesign` module yet. JavaScript cannot currently do this:

```javascript
const codesign = require("codesign");
const result = codesign.run(runSpec, { runId: "run-test" });
```

That absence matters for the combined workbench direction. The future workbench should let users edit project files, edit run specs, run simulations, inspect events, generate manifests, and plan manifest imports from a single UI. The go-go-goja `replapi` already provides a persistent JavaScript session layer with structured evaluation reports, runtime diffs, bindings, history, and HTTP endpoints. To use that session layer for codesign experiments, `codesign` must be a native module with a clear JavaScript API and generated TypeScript declarations.

The binding should solve four concrete problems:

1. **Expose the Go runtime to JavaScript.** JavaScript should call the same simulator and artifact writer that the CLI uses.
2. **Keep project loading safe.** `.js` research project files should keep access only to `researchctl` unless a specific runtime intentionally enables `codesign`.
3. **Support notebook/workbench use.** A REPL or web UI should evaluate cells that build run specs, run simulations, inspect metrics, and write artifacts.
4. **Preserve the manifest bridge design.** JavaScript should be able to produce or inspect manifest-shaped evidence without turning project load into experiment execution.

## Current state

### Existing `researchctl` goja module

The existing module is in:

```text
pkg/gojamodules/researchctl/
```

The key registration pattern is:

```go
const ModuleName = "researchctl"

type module struct{}

var _ modules.NativeModule = (*module)(nil)
var _ modules.TypeScriptDeclarer = (*module)(nil)

func (module) Name() string { return ModuleName }
func (module) Doc() string  { return "researchctl project graph builder and validation API" }

func (module) Loader(vm *goja.Runtime, moduleObj *goja.Object) {
    rt := &moduleRuntime{vm: vm}
    exports := moduleObj.Get("exports").(*goja.Object)
    rt.mustSet(exports, "project", rt.project)
    rt.mustSet(exports, "fromSpec", rt.fromSpec)
    rt.mustSet(exports, "validate", rt.validate)
}

func init() { modules.Register(&module{}) }
```

This pattern should be reused for `codesign`. The module adapter should be small: it should decode JavaScript values into Go structs, call pure Go service functions, and return JSON-shaped results. It should not implement simulation logic inside the loader.

### Existing codesign Go runtime

The Go runtime is already implemented. The important packages are:

| Package | Responsibility |
|---|---|
| `pkg/codesign/spec` | `CodesignRun` schema, strict YAML/JSON decoding, validation. |
| `pkg/codesign/events` | Event model and stream reducers. |
| `pkg/codesign/registry` | Device, policy, metric interfaces and factories. |
| `pkg/codesign/devices` | Built-in device models. |
| `pkg/codesign/policies` | Built-in scheduling policies. |
| `pkg/codesign/metrics` | Built-in metric reducers. |
| `pkg/codesign/builtin` | Default registry assembly. |
| `pkg/codesign/simulator` | Deterministic `cpu-sim` interpreter. |
| `pkg/codesign/artifacts` | Manifest and artifact writers. |
| `pkg/research/experimentrun` | Manifest-to-research patch planner. |
| `cmd/researchctl/cmds/experiment.go` | CLI commands for scaffold, run, and dry-run import. |

The JavaScript binding should call these packages directly. The command implementation is useful as a reference, but the module should not shell out to the CLI.

### Existing go-go-goja REPL API

The future workbench can use go-go-goja's REPL/session layer. The relevant files in the sibling `go-go-goja` repository are:

```text
go-go-goja/pkg/replapi/app.go
go-go-goja/pkg/replhttp/handler.go
go-go-goja/pkg/replsession/types.go
```

`replapi.App` exposes session creation, evaluation, snapshots, history, bindings, docs, export, and `WithRuntime`. `replhttp.NewHandler` exposes JSON endpoints such as `POST /api/sessions/{id}/evaluate`. `replsession.EvaluateResponse` returns a `CellReport` containing static analysis, rewrite information, execution output, console logs, runtime diffs, and provenance.

The `codesign` module should be designed so it works cleanly in that environment. A notebook cell should be able to define a run spec, call `codesign.run`, inspect the returned metrics, and then call `codesign.manifest` or `codesign.writeArtifacts`.

## Source prototype interpretation

The original zip package has three layers.

### Layer 1: `01-codesign-bench-ide`

This is the simulator sandbox. It has an HTML/CodeMirror UI and JavaScript simulator files. The UI shape matters more than the implementation language. It shows that users need to edit or select:

- device and policy plugins,
- run scripts,
- stream reducer scripts,
- scenario presets.

It also shows the output views that matter:

- metric cards,
- task counts by device,
- p95 latency,
- device timelines,
- charts,
- console output.

The Go binding should make those outputs available as plain JSON-compatible values. A future UI can render them with React, vanilla JavaScript, or another frontend. The native module should not know about charts.

### Layer 2: `02-researchctl-bench-ide`

This is the research graph sandbox. It shows that one project input can derive multiple views:

- graph,
- validation,
- check-done,
- status,
- apply plan,
- render.

`require("researchctl")` already covers the grammar part of this layer. The future workbench should enable `researchctl` and `codesign` together only in the notebook/workbench runtime. Project-file loading should remain limited to `researchctl` by default.

### Layer 3: `03-combined-codesign-researchctl`

This layer contains the strongest design signal for the binding. The key reference file is `lib/codesign-bridge.js`:

```javascript
function runExperimentSim(codesignApp) {
  const result = codesignApp.run();
  const metricIds = result.metrics.map(m => m.id);
  return {
    runResult: result,
    hasMetric: (id) => metricIds.includes(id),
    metricValue: (id) => (result.metrics.find(m => m.id === id) || {}).value,
    summary: () => result.metrics.map(m => `${m.id}=${JSON.stringify(m.value)}`).join(", ")
  };
}
```

The bridge writes a small run manifest rather than storing the full event stream in the research graph. The Go implementation has already formalized this pattern in `pkg/codesign/artifacts` and `pkg/research/experimentrun`. The new `codesign` module should expose the same boundary: run results in memory, manifests as compact evidence artifacts, and optional full events as artifact data.

## Proposed JavaScript API

The primary API should match the original prototype API closely. The original bundle does not expose a JSX component API; it exposes a fluent JavaScript domain API through `@codesign/core`. The compatibility target is the chain used by `03-combined-codesign-researchctl/runs/exp-001-two-device.run.js`:

```javascript
const codesign = require("codesign");

const sim = codesign.createResearch().app("two-device")
  .use(codesign.simpleSimPlugin())
  .use(codesign.defaultMetricsPlugin())
  .topology(t => {
    t.simpleCpu("cpu0", { speed: 1 });
    t.simpleAccelerator("accel0", { speed: 10, setupNs: 500 });
  })
  .workload(w => {
    w.fixed({ count: 100, interarrivalNs: 100 });
    w.stage("infer", { computeUnits: 10000, supportedDevices: ["cpu0", "accel0"] });
  })
  .policy("min_finish_time")
  .metric("latency_p95", "latency_p95")
  .metric("tasks_by_device", "tasks_by_device");

const result = sim.run({ runId: "run-test" });
```

The module should also expose lower-level plain-object functions. Those functions are useful for tests, generated UIs, and direct integration with `CodesignRun` YAML/JSON. They should be treated as the stable service layer under the fluent builder API, not as a replacement for the authoring grammar.

### Module entrypoint

```javascript
const codesign = require("codesign");
```

### API summary

```typescript
export type JsonObject = Record<string, unknown>;

export interface RunSpec {
  schemaVersion: number;
  kind: "CodesignRun";
  name: string;
  experimentId: string;
  backend: string;
  topology: TopologySpec;
  workload: WorkloadSpec;
  policy: PolicySpec;
  metrics?: MetricSpec[];
}

export interface TopologySpec {
  devices: DeviceSpec[];
}

export interface DeviceSpec {
  id: string;
  type: string;
  config?: JsonObject;
}

export interface WorkloadSpec {
  type: string;
  count: number;
  interarrivalNs: number;
  stages: StageSpec[];
}

export interface StageSpec {
  id: string;
  computeUnits: number;
  bytesIn?: number;
  bytesOut?: number;
  supportedDevices?: string[];
}

export interface PolicySpec {
  id?: string;
  type: string;
  config?: JsonObject;
}

export interface MetricSpec {
  id: string;
  type: string;
  config?: JsonObject;
}

export interface ValidationResult {
  issues: Array<{ code: string; path: string; message: string }>;
}

export interface Event {
  runId: string;
  eventId: string;
  eventType: string;
  tsNs: number;
  requestId?: string;
  taskId?: string;
  deviceId?: string;
  metadata?: JsonObject;
}

export interface MetricResult {
  id: string;
  value: unknown;
  unit?: string;
}

export interface RunResult {
  runId: string;
  events: Event[];
  metrics: MetricResult[];
}

export interface RunOptions {
  runId?: string;
}

export interface ManifestOptions {
  startedAt?: string;
  projectId?: string;
}

export interface WriteArtifactsOptions extends ManifestOptions {
  out?: string;
  events?: boolean;
}

export interface RunManifest {
  schemaVersion: number;
  runId: string;
  experimentId: string;
  projectId?: string;
  backend: string;
  startedAt: string;
  eventCount: number;
  metrics: MetricResult[];
  artifacts?: Array<{ type: string; path: string; description?: string }>;
  configHash?: string;
}

export interface WriteResult {
  rootDir: string;
  runDir: string;
  runSpecPath: string;
  manifestPath: string;
  eventsPath?: string;
  manifest: RunManifest;
}

export interface ResearchBuilder {
  use(plugin: CodesignPlugin): this;
  app(name: string): AppBuilder;
}

export interface AppBuilder {
  use(plugin: CodesignPlugin): this;
  topology(build: (t: TopologyBuilder) => void): this;
  workload(build: (w: WorkloadBuilder) => void): this;
  policy(type: string, config?: JsonObject): this;
  metric(id: string, type?: string, config?: JsonObject): this;
  toSpec(): RunSpec;
  validate(): ValidationResult;
  run(options?: RunOptions): RunResult;
  manifest(result: RunResult, options?: ManifestOptions): RunManifest;
  writeArtifacts(result: RunResult, options?: WriteArtifactsOptions): WriteResult;
}

export interface TopologyBuilder {
  device(id: string, type: string, config?: JsonObject): this;
  simpleCpu(id: string, config: { speed: number; lanes?: number }): this;
  simpleAccelerator(id: string, config: { speed: number; setupNs?: number; lanes?: number }): this;
  bandwidthDevice(id: string, config: { speed: number; bandwidthBytesPerNs: number; setupNs?: number }): this;
}

export interface WorkloadBuilder {
  fixed(config: { count: number; interarrivalNs: number }): this;
  stage(id: string, config: { computeUnits: number; bytesIn?: number; bytesOut?: number; supportedDevices?: string[] }): this;
}

export interface CodesignPlugin { name: string; }

export function createResearch(): ResearchBuilder;
export function simpleSimPlugin(): CodesignPlugin;
export function defaultMetricsPlugin(): CodesignPlugin;
export function bandwidthAwareDevicePlugin(): CodesignPlugin;
export function roundRobinPolicyPlugin(): CodesignPlugin;
export function preferAcceleratorUnlessSmallPlugin(): CodesignPlugin;

export function validateRun(spec: unknown): ValidationResult;
export function run(spec: unknown, options?: RunOptions): RunResult;
export function manifest(spec: unknown, result: unknown, options?: ManifestOptions): RunManifest;
export function writeArtifacts(spec: unknown, resultOrOptions?: unknown, options?: WriteArtifactsOptions): WriteResult;
export function configHash(spec: unknown): string;
export function summarize(result: unknown): string;
```

### Low-level object usage

The lower-level object API remains useful when the caller already has a YAML/JSON-shaped `CodesignRun` value.

```javascript
const codesign = require("codesign");

const runSpec = {
  schemaVersion: 1,
  kind: "CodesignRun",
  name: "two-device break-even",
  experimentId: "EXP-001",
  backend: "cpu-sim",
  topology: {
    devices: [
      { id: "cpu0", type: "simple_device", config: { speed: 1 } },
      { id: "accel0", type: "simple_device", config: { speed: 10, setupNs: 500 } },
    ],
  },
  workload: {
    type: "fixed",
    count: 100,
    interarrivalNs: 100,
    stages: [
      { id: "infer", computeUnits: 10000, supportedDevices: ["cpu0", "accel0"] },
    ],
  },
  policy: { id: "min_finish_time", type: "min_finish_time" },
  metrics: [
    { id: "latency_p95", type: "latency_p95" },
    { id: "tasks_by_device", type: "tasks_by_device" },
  ],
};

const validation = codesign.validateRun(runSpec);
if (validation.issues.length) throw new Error(JSON.stringify(validation.issues));

const result = codesign.run(runSpec, { runId: "run-test" });
console.log(codesign.summarize(result));

const manifest = codesign.manifest(runSpec, result);
console.log(manifest.metrics);
```

Expected metric result for the canonical fixture:

```json
[
  { "id": "latency_p95", "value": 115100, "unit": "ns" },
  { "id": "tasks_by_device", "value": { "accel0": 87, "cpu0": 13 }, "unit": "tasks" }
]
```

### Artifact-writing usage

```javascript
const result = codesign.run(runSpec, { runId: "smoke-001" });
const written = codesign.writeArtifacts(runSpec, result, {
  out: "/tmp/researchctl-codesign",
  events: true,
});

console.log(written.manifestPath);
console.log(written.eventsPath);
```

This should call `pkg/codesign/artifacts.WriteRunArtifacts`, not duplicate the artifact writer in JavaScript.

### Combined usage with `researchctl`

```javascript
const researchctl = require("researchctl");
const codesign = require("codesign");

const project = researchctl.project("Offload break-even")
  .hypothesis("Accelerator wins for compute-heavy inference", h =>
    h.id("H-001").status("open").priority("P1").confidence("unknown"))
  .experiment("Two-device break-even", e =>
    e.id("EXP-001")
      .status("planned")
      .priority("P1")
      .tests("H-001")
      .expectsArtifact("run_manifest")
      .metric("latency_p95", { unit: "ns" })
      .metric("tasks_by_device", { unit: "tasks" })
      .success("Accelerator handles a majority of tasks."));

const runResult = codesign.run(runSpec, { runId: "run-test" });
const runManifest = codesign.manifest(runSpec, runResult);

({ project: project.toSpec(), manifest: runManifest });
```

This example is for workbench and REPL sessions. It should not become the default `.js` project-file load behavior.

## Proposed Go package layout

Add a new module package:

```text
pkg/gojamodules/codesign/
├── doc.go
├── module.go
├── convert.go
├── api.go
├── builders.go              # optional first phase, or phase 2
├── module_test.go
├── typescript_test.go
└── testdata/
    └── codesign.d.ts.golden
```

Recommended responsibilities:

| File | Responsibility |
|---|---|
| `doc.go` | Package documentation. |
| `module.go` | `modules.NativeModule`, `modules.TypeScriptDeclarer`, `init()` registration, export wiring. |
| `convert.go` | `goja.Value` to `RunSpec`, `RunResult`, option structs; lowerCamel option decoding. |
| `api.go` | Pure module runtime methods: `validateRun`, `run`, `manifest`, `writeArtifacts`, `configHash`, `summarize`. |
| `builders.go` | Optional fluent builder API for runs. Keep out of the first PR if it delays the function API. |
| `module_test.go` | go-go-goja runtime integration tests using `require("codesign")`. |
| `typescript_test.go` | Golden test for generated declarations. |

The package should blank-import nowhere by default. Consumers that need the module should import it explicitly, as `pkg/research/projectio/load.go` does for `researchctl`.

## Module implementation sketch

### Registration

```go
package codesign

import (
    "fmt"

    "github.com/dop251/goja"
    "github.com/go-go-golems/go-go-goja/modules"
    ts "github.com/go-go-golems/go-go-goja/pkg/tsgen/spec"
)

const ModuleName = "codesign"

type module struct{}

var _ modules.NativeModule = (*module)(nil)
var _ modules.TypeScriptDeclarer = (*module)(nil)

func (module) Name() string { return ModuleName }
func (module) Doc() string  { return "CPU/GPU codesign run validation, simulation, and artifact API" }

func (module) Loader(vm *goja.Runtime, moduleObj *goja.Object) {
    rt := &moduleRuntime{vm: vm}
    exports := moduleObj.Get("exports").(*goja.Object)
    rt.mustSet(exports, "validateRun", rt.validateRun)
    rt.mustSet(exports, "run", rt.run)
    rt.mustSet(exports, "manifest", rt.manifest)
    rt.mustSet(exports, "writeArtifacts", rt.writeArtifacts)
    rt.mustSet(exports, "configHash", rt.configHash)
    rt.mustSet(exports, "summarize", rt.summarize)
}

func init() { modules.Register(&module{}) }

type moduleRuntime struct { vm *goja.Runtime }

func (m *moduleRuntime) mustSet(o *goja.Object, key string, value any) {
    if err := o.Set(key, value); err != nil {
        panic(m.vm.NewGoError(fmt.Errorf("codesign: set export %s: %w", key, err)))
    }
}
```

### Value conversion

The first API should accept plain JavaScript objects. Use `vm.ExportTo` for structs and keep all exported field names lowerCamel via JSON/YAML tags on the Go structs.

```go
func (m *moduleRuntime) valueToRunSpec(v goja.Value) (*codesignspec.RunSpec, error) {
    var run codesignspec.RunSpec
    if err := m.vm.ExportTo(v, &run); err != nil {
        return nil, fmt.Errorf("decode CodesignRun: %w", err)
    }
    return &run, nil
}
```

`RunResult` needs special care. In Go, `simulator.RunResult` contains `events.Stream` and `[]registry.MetricResult`. JavaScript may pass back either a Go-backed result returned by `codesign.run` or a plain object. The first implementation can keep this simple by returning Go-backed structs from `run` and accepting only those for `manifest` and `writeArtifacts`. If plain-object round-trip support is required, implement `valueToRunResult` explicitly and test it.

Recommended first version:

```go
func (m *moduleRuntime) run(v goja.Value, opts ...goja.Value) (*simulator.RunResult, error) {
    runSpec, err := m.valueToRunSpec(v)
    if err != nil { return nil, err }
    if validation := codesignspec.ValidateRun(runSpec); !validation.OK() {
        return nil, fmt.Errorf("codesign run validation failed with %d issue(s)", len(validation.Issues))
    }
    options, err := m.runOptions(opts...)
    if err != nil { return nil, err }
    reg, err := builtin.NewRegistry()
    if err != nil { return nil, err }
    simOptions := []simulator.Option{}
    if options.RunID != "" {
        simOptions = append(simOptions, simulator.WithRunID(options.RunID))
    }
    return simulator.New(reg, simOptions...).Run(context.Background(), runSpec)
}
```

A later workbench-specific runtime can use `replapi.WithRuntime` or host-provided context if cancellation needs to propagate from HTTP requests into the module. For the basic module adapter, a context supplied by the call path is not directly available through goja function signatures, so document this limitation.

### Options structs

Use lowerCamel option names in JavaScript:

```go
type runOptions struct {
    RunID string `json:"runId"`
}

type manifestOptions struct {
    StartedAt string `json:"startedAt"`
    ProjectID  string `json:"projectId"`
}

type writeArtifactsOptions struct {
    Out       string `json:"out"`
    Events    bool   `json:"events"`
    StartedAt string `json:"startedAt"`
    ProjectID  string `json:"projectId"`
}
```

Decode from `goja.Value` with `ExportTo`, apply defaults in Go, and reject invalid time strings with clear errors.

## Fluent run builder API

The fluent builder API is not optional if the goal is compatibility with the original prototype. It should be implemented in the first useful version, even if the lower-level function API is also present. The builder should construct the same `codesignspec.RunSpec` that the object API accepts, then delegate `run`, `manifest`, and `writeArtifacts` to the same Go service functions.

Target builder:

```javascript
const run = codesign.runSpec("two-device break-even")
  .experiment("EXP-001")
  .backend("cpu-sim")
  .device("cpu0", "simple_device", { speed: 1 })
  .device("accel0", "simple_device", { speed: 10, setupNs: 500 })
  .fixedWorkload({ count: 100, interarrivalNs: 100 })
  .stage("infer", { computeUnits: 10000, supportedDevices: ["cpu0", "accel0"] })
  .policy("min_finish_time")
  .metric("latency_p95")
  .metric("tasks_by_device")
  .toSpec();
```

Builder methods should mutate a Go `codesignspec.RunSpec` under the hood and return `this`, following the existing `researchctl` builder pattern and the original `AppBuilder` / `TopologyBuilder` / `WorkloadBuilder` API from `core.js`. The implementation should preserve the original method names where possible: `createResearch`, `app`, `use`, `topology`, `workload`, `simpleCpu`, `simpleAccelerator`, `fixed`, `stage`, `policy`, `metric`, `toSpec`, and `run`.

## Runtime integration strategy

There should be three runtime profiles:

| Runtime profile | Enabled modules | Use case |
|---|---|---|
| Project loader | `researchctl` only | Loading `.js` project files safely. |
| Workbench notebook | `researchctl`, `codesign`, selected safe modules | Interactive project/run exploration. |
| CLI/jsverbs examples | `researchctl`, optionally `codesign` | Scriptable examples and smoke tests. |

Do not change `pkg/research/projectio/load.go` to expose `codesign`. That loader currently uses:

```go
UseModuleMiddleware(engine.MiddlewareOnly("researchctl"))
```

Keep it that way. If a project file can call `codesign.run`, then merely loading a project could run an experiment and write artifacts. That violates the RESEARCHCTL-002 design boundary.

For tests and workbench runtime creation, use:

```go
factory, err := engine.NewRuntimeFactoryBuilder().
    UseModuleMiddleware(engine.MiddlewareOnly("researchctl", "codesign")).
    Build()
```

The test package must blank-import both modules if needed:

```go
import (
    _ "github.com/go-go-golems/researchctl/pkg/gojamodules/codesign"
    _ "github.com/go-go-golems/researchctl/pkg/gojamodules/researchctl"
)
```

## TypeScript declarations

The existing `researchctl` module implements `modules.TypeScriptDeclarer`. The `codesign` module should do the same. The declaration should be specific enough for UI authors to use without opening Go files.

Create:

```text
pkg/gojamodules/codesign/testdata/codesign.d.ts.golden
```

The golden declaration should include:

- `RunSpec`
- `TopologySpec`
- `DeviceSpec`
- `WorkloadSpec`
- `StageSpec`
- `PolicySpec`
- `MetricSpec`
- `ValidationResult`
- `Event`
- `MetricResult`
- `RunResult`
- `RunManifest`
- `WriteResult`
- exported functions
- builder interfaces if builders are included

Keep all TypeScript keys lowerCamel. Avoid exposing Go package names or Go field names in the public declaration.

## Error semantics

Use these rules consistently:

1. `validateRun(spec)` returns a validation result and does not throw for structural validation issues.
2. `run(spec, options)` throws if the spec cannot be decoded, if validation fails, if a factory is unknown, or if simulation fails.
3. `manifest(spec, result, options)` throws on nil/invalid inputs or invalid `startedAt`.
4. `writeArtifacts(spec, result, options)` throws on filesystem errors.
5. `configHash(spec)` throws if the spec cannot be decoded or serialized.
6. `summarize(result)` should be tolerant and return a string summary for known metric shapes; if the result cannot be decoded, it should throw.

This mirrors CLI behavior: validation can be inspected without running, while execution errors are exceptional.

## Security and side-effect boundaries

The module exposes artifact writing. That means it is not safe for arbitrary untrusted JavaScript. It must not be enabled in all runtimes by default.

Recommended policy:

- Project loader: `researchctl` only.
- Workbench local runtime: `researchctl` + `codesign`; optionally `fs` only when explicitly requested.
- REPL server: expose `codesign` only when the operator starts a workbench profile.
- CI tests: use temp directories for artifact writing.

Document this clearly in README/help text. A module that writes files must be an intentional host capability.

## Implementation phases

### Phase 1: Native module skeleton and function API

Files:

```text
pkg/gojamodules/codesign/doc.go
pkg/gojamodules/codesign/module.go
pkg/gojamodules/codesign/convert.go
pkg/gojamodules/codesign/api.go
pkg/gojamodules/codesign/module_test.go
pkg/gojamodules/codesign/typescript_test.go
pkg/gojamodules/codesign/testdata/codesign.d.ts.golden
```

Tasks:

- Register `codesign` as a go-go-goja native module.
- Export `validateRun`, `run`, `manifest`, `writeArtifacts`, `configHash`, and `summarize`.
- Implement conversion helpers for run specs and options.
- Implement TypeScript declaration output.
- Add `require("codesign")` runtime integration tests.
- Validate the canonical two-device fixture through JavaScript.

Acceptance tests:

```javascript
const codesign = require("codesign");
const result = codesign.run(twoDeviceRun, { runId: "run-test" });
result.events.length === 502;
result.metrics.find(m => m.id === "latency_p95").value === 115100;
```

### Phase 2: Artifact writing and manifest tests

Tasks:

- Test `codesign.manifest(runSpec, result)` against the golden manifest shape.
- Test `codesign.writeArtifacts(runSpec, result, { out, events: true })` using `t.TempDir()`.
- Verify `run.yaml`, `run_manifest.json`, and `events.jsonl` exist.
- Verify returned paths are slash-normalized.
- Verify `configHash` matches the Go artifact package.

Acceptance tests:

```javascript
const written = codesign.writeArtifacts(runSpec, result, { out: tmp, events: true });
written.manifest.eventCount === 502;
written.eventsPath.endsWith("events.jsonl");
```

### Phase 3: Optional fluent builder API

Tasks:

- Add `runSpec(name)` builder.
- Add methods for `experiment`, `backend`, `device`, `fixedWorkload`, `stage`, `policy`, `metric`, `toSpec`, `validate`, and `run`.
- Keep builder output identical to plain object input.
- Add TypeScript declarations for builder interfaces.

Acceptance tests:

- Builder-created spec deep-equals canonical fixture after normalization.
- Builder-created run produces the same metrics as object-created run.

### Phase 4: Combined researchctl/codesign examples

Tasks:

- Add `examples/jsverbs/codesign.js` or `examples/jsverbs/research-codesign.js`.
- Add a script that creates a research project with `researchctl`, runs `codesign`, and returns a manifest-like object.
- Add jsverbs scan/invoke tests if the script defines verbs.
- Do not enable `codesign` in project loader.

### Phase 5: Workbench/replapi preparation

Tasks:

- Add a short design note for `researchctl workbench serve` if not implemented in the same PR.
- Document runtime profile setup with `engine.MiddlewareOnly("researchctl", "codesign")`.
- Confirm REPL session evaluation works with `require("codesign")` in a test or small example.
- Keep the extension backlog from `03-requested-codesign-api-extensions.md` visible in the workbench plan: workload registry, sweeps, aggregate manifests, comparison metrics, device families, JavaScript callbacks, and applied experiment lifecycle updates.

## Pseudocode for tests

### Runtime test helper

```go
func newCodesignRuntime(t *testing.T) *engine.Runtime {
    t.Helper()
    factory, err := engine.NewRuntimeFactoryBuilder().
        UseModuleMiddleware(engine.MiddlewareOnly("codesign")).
        Build()
    require.NoError(t, err)
    rt, err := factory.NewRuntime(
        engine.WithStartupContext(context.Background()),
        engine.WithLifetimeContext(context.Background()),
    )
    require.NoError(t, err)
    t.Cleanup(func() { _ = rt.Close() })
    return rt
}
```

### In-memory run test

```go
ret, err := rt.Owner.Call(context.Background(), "codesign.run.fixture", func(_ context.Context, vm *goja.Runtime) (any, error) {
    script := `
      const codesign = require("codesign");
      const result = codesign.run(globalThis.fixture, { runId: "run-test" });
      ({ events: result.events.length, metrics: result.metrics });
    `
    vm.Set("fixture", fixtureMap)
    return vm.RunString(script)
})
```

### Artifact test

```go
vm.Set("tmp", tmpDir)
vm.Set("fixture", fixtureMap)
_, err := vm.RunString(`
  const codesign = require("codesign");
  const result = codesign.run(fixture, { runId: "run-test" });
  globalThis.written = codesign.writeArtifacts(fixture, result, { out: tmp, events: true });
`)
```

Then assert the files from `globalThis.written` exist from Go.

## Decision records

### Decision: expose Go runtime, not browser JavaScript kernel

- **Context:** The zip package contains a JavaScript simulator kernel, but RESEARCHCTL-002 implemented the simulator in Go.
- **Options considered:** Port the old JS kernel into go-go-goja; expose the Go runtime as a native module; shell out to `researchctl experiment run`.
- **Decision:** Expose the Go runtime as `require("codesign")`.
- **Rationale:** The Go runtime is now the tested source of truth and is used by the CLI. Native binding avoids duplicate simulation semantics.
- **Consequences:** The module adapter must handle Go/JS conversion carefully, but simulator behavior stays centralized.
- **Status:** proposed.

### Decision: keep project loader restricted to `researchctl`

- **Context:** `codesign.run` executes simulations and `writeArtifacts` writes files.
- **Options considered:** Enable `codesign` everywhere; enable it only in workbench/notebook runtimes.
- **Decision:** Keep `pkg/research/projectio/load.go` restricted to `researchctl`; enable `codesign` only in explicit runtimes.
- **Rationale:** Loading a project should not run experiments or write artifacts.
- **Consequences:** Project files remain pure graph definitions. Workbench sessions can opt into richer capabilities.
- **Status:** proposed.

### Decision: composable fluent API plus lower-level function API

- **Context:** The old prototypes use a fluent builder style, while the Go runtime already has typed specs. Exact source compatibility is not required.
- **Options considered:** Preserve exact `createResearch().app(...)` compatibility; start with only plain object functions; define a cleaner fluent grammar over a lower-level object API.
- **Decision:** Implement a composable fluent API centered on `runSpec(name)`, scoped lambdas, and `.use(fragment)` composition, backed by lower-level functions that operate on `codesignspec.RunSpec`-shaped objects.
- **Rationale:** This keeps the important authoring style while improving composition and removing prototype-specific fake-plugin concepts.
- **Consequences:** Old scripts need small edits, but new scripts are easier to compose, type, and test. The builder layer should be thin and delegate to the same service functions as `run(spec)`.
- **Status:** accepted.

### Decision: return validation results, throw execution errors

- **Context:** Users need to inspect validation issues without catching exceptions, but execution failures should stop scripts.
- **Options considered:** Throw for validation; return all errors as values; split validation from execution.
- **Decision:** `validateRun` returns issues; `run`, `manifest`, and `writeArtifacts` throw on errors.
- **Rationale:** This mirrors the CLI and gives workbench UIs a clean validation step.
- **Consequences:** Scripts should call `validateRun` before `run` when they want user-facing issue lists.
- **Status:** proposed.

## Documentation updates required

Add or update:

- `README.md` — mention `require("codesign")` for trusted workbench/runtime scripts.
- `cmd/researchctl/doc/codesign-experiments.md` — add JS module snippet after implementation.
- `examples/jsverbs/README.md` — document combined researchctl/codesign examples.
- `pkg/gojamodules/codesign/doc.go` — package-level Go docs.
- TypeScript declaration golden file.

## Validation checklist

Run these before committing implementation:

```bash
GOWORK=off go test ./pkg/gojamodules/codesign -count=1
GOWORK=off go test ./pkg/codesign/... ./pkg/gojamodules/... -count=1
GOWORK=off go test ./... -count=1
make logcopter-generate
make logcopter-check
make lint
```

If jsverbs examples are added, also run the jsverbs scan/invoke tests already used by `pkg/gojamodules/researchctl`.

## Open questions

1. Should `codesign.run` accept only plain object specs, or should it also accept a future builder object with `toSpec()`?
2. Should `manifest` accept plain-object run results, or only Go-backed results returned by `codesign.run`?
3. Should stable evidence ID generation be exposed from the module, or should it remain in `pkg/research/experimentrun`?
4. Should a `codesign.importManifestPlan(project, manifest, options)` helper live in `codesign`, `researchctl`, or a future `researchctl.experiment` namespace?
5. Should the workbench runtime expose filesystem writes by default, or require a separate capability flag before `writeArtifacts` is enabled?

## References

- `pkg/gojamodules/researchctl/module.go`
- `pkg/gojamodules/researchctl/builders.go`
- `pkg/research/projectio/load.go`
- `pkg/codesign/spec/types.go`
- `pkg/codesign/simulator/simulator.go`
- `pkg/codesign/artifacts/manifest.go`
- `pkg/research/experimentrun/bridge.go`
- `cmd/researchctl/cmds/experiment.go`
- `ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle/00-readme.md`
- `ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle/03-combined-codesign-researchctl/lib/codesign-bridge.js`
- `go-go-goja/pkg/replapi/app.go`
- `go-go-goja/pkg/replhttp/handler.go`
- `go-go-goja/pkg/replsession/types.go`
- `ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/design-doc/02-composable-fluent-builder-api-examples.md`
- `ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/design-doc/03-requested-codesign-api-extensions.md`
