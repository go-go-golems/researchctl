---
Title: Composable fluent builder API examples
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
    - Path: pkg/codesign/simulator/simulator.go
      Note: Execution service called by builder and object APIs
    - Path: pkg/codesign/spec/types.go
      Note: RunSpec target produced by the fluent builder grammar
    - Path: pkg/gojamodules/researchctl/builders.go
      Note: Existing fluent builder implementation pattern to mirror
    - Path: ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle/01-codesign-bench-ide/core.js
      Note: Original fluent/lambda prototype that inspired the improved grammar
ExternalSources: []
Summary: Revised no-compatibility design for a composable JavaScript fluent builder grammar for the codesign go-go-goja module.
LastUpdated: 2026-07-01T17:10:00-07:00
WhatFor: Use this as the API design target for implementing `pkg/gojamodules/codesign` when prioritizing a better composable grammar over exact compatibility with the original prototype.
WhenToUse: Read before implementing builders, TypeScript declarations, and examples for `require("codesign")`.
---


# Composable fluent builder API examples

## Executive summary

The `codesign` go-go-goja module should expose a JavaScript fluent builder grammar, but it does not need to be source-compatible with the original browser prototype. This gives us room to make the API more composable, more regular, easier to test, and better suited to both notebooks and generated workbench UIs.

The improved grammar should have three layers:

1. **A plain-object service layer** for validation, simulation, manifests, and artifact writing.
2. **A fluent builder layer** for ergonomic authoring of `CodesignRun` specs.
3. **A fragment/composition layer** where users can define reusable topology, workload, policy, metric, and experiment fragments as ordinary JavaScript functions.

The builder should use lambdas for scoped construction, but every lambda should receive a small builder object with predictable methods. Builders should return `this` for chaining and should support `.use(fragment)` for composition. The result should be a grammar that is concise for simple examples and still structured enough for larger hardware-ladder experiments.

## Problem statement

The original prototype had the right broad idea: use JavaScript as a concise grammar for simulation setups. It used chains such as `createResearch().app(...).topology(t => ...).workload(w => ...)`. That shape is useful, but the details were prototype-driven. The next implementation can improve it.

The new API should satisfy these constraints:

- It should compile down to the existing Go `codesignspec.RunSpec` type.
- It should support reusable fragments without inventing a plugin runtime first.
- It should separate spec construction from execution.
- It should be readable in REPL/notebook cells.
- It should allow lambdas for local builder scopes.
- It should support a future workbench UI that can render and inspect intermediate specs.
- It should avoid accidental experiment execution during project loading.

## Proposed API shape

The module entrypoint remains simple:

```javascript
const codesign = require("codesign");
```

The primary constructor is `codesign.runSpec(name)`. A run spec builder is not itself a running simulator. It is an authoring object that can be validated, converted to a spec, and passed to execution functions.

```javascript
const run = codesign.runSpec("two-device break-even")
  .experiment("EXP-001")
  .backend("cpu-sim")
  .topology(t => t
    .cpu("cpu0", { speed: 1 })
    .accelerator("accel0", { speed: 10, setupNs: 500 }))
  .workload(w => w
    .fixed({ count: 100, interarrivalNs: 100 })
    .stage("infer", { computeUnits: 10000, supportedDevices: ["cpu0", "accel0"] }))
  .policy("min_finish_time")
  .metrics(m => m
    .latencyP95()
    .tasksByDevice());

const result = codesign.run(run, { runId: "run-test" });
```

The important difference from the old prototype is that execution is a module-level operation. The builder may still expose `.run()` as a convenience, but `codesign.run(builderOrSpec, options)` should be the canonical path. This keeps the service boundary clear and makes testing easier.

## API reference sketch

```typescript
export function runSpec(name: string): RunSpecBuilder;
export function fragment(name: string, fn: FragmentFn): Fragment;
export function compose(...fragments: Fragment[]): Fragment;

export function validateRun(input: RunSpecLike): ValidationResult;
export function toSpec(input: RunSpecLike): RunSpec;
export function run(input: RunSpecLike, options?: RunOptions): RunResult;
export function manifest(input: RunSpecLike, result: RunResult, options?: ManifestOptions): RunManifest;
export function writeArtifacts(input: RunSpecLike, result: RunResult, options?: WriteArtifactsOptions): WriteResult;
export function configHash(input: RunSpecLike): string;
export function summarize(result: RunResult): string;

export interface RunSpecBuilder {
  experiment(id: string): this;
  backend(name: string): this;
  tag(...tags: string[]): this;
  meta(key: string, value: unknown): this;
  topology(fn: (t: TopologyBuilder) => void | TopologyBuilder): this;
  workload(fn: (w: WorkloadBuilder) => void | WorkloadBuilder): this;
  policy(type: string, config?: JsonObject): this;
  metrics(fn: (m: MetricsBuilder) => void | MetricsBuilder): this;
  use(fragment: Fragment | FragmentFn): this;
  validate(): ValidationResult;
  toSpec(): RunSpec;
  run(options?: RunOptions): RunResult;
}

export interface TopologyBuilder {
  device(id: string, type: string, config?: JsonObject): this;
  cpu(id: string, config?: CpuConfig): this;
  accelerator(id: string, config?: AcceleratorConfig): this;
  bandwidthDevice(id: string, config: BandwidthDeviceConfig): this;
  group(name: string, fn: (t: TopologyBuilder) => void | TopologyBuilder): this;
  use(fragment: Fragment | FragmentFn): this;
}

export interface WorkloadBuilder {
  fixed(config: { count: number; interarrivalNs?: number }): this;
  poisson(config: { count: number; meanInterarrivalNs: number }): this; // future; can initially throw if unsupported
  stage(id: string, config: StageConfig): this;
  pipeline(fn: (p: PipelineBuilder) => void | PipelineBuilder): this;
  use(fragment: Fragment | FragmentFn): this;
}

export interface MetricsBuilder {
  metric(id: string, type?: string, config?: JsonObject): this;
  latencyP95(id?: string): this;
  requestCount(id?: string): this;
  tasksByDevice(id?: string): this;
  use(fragment: Fragment | FragmentFn): this;
}
```

A `RunSpecLike` is either a plain `RunSpec`, a `RunSpecBuilder`, or any object with `toSpec()`.

## Composition model

The central abstraction is a fragment. A fragment is a function that receives a builder and mutates it through the fluent API. It returns the builder or nothing. This lets users write ordinary JavaScript functions as reusable grammar extensions without a plugin runtime.

```javascript
const twoDeviceTopology = t => t
  .cpu("cpu0", { speed: 1 })
  .accelerator("accel0", { speed: 10, setupNs: 500 });

const inferWorkload = ({ count = 100, computeUnits = 10000 } = {}) => w => w
  .fixed({ count, interarrivalNs: 100 })
  .stage("infer", { computeUnits, supportedDevices: ["cpu0", "accel0"] });

const standardMetrics = m => m
  .latencyP95()
  .tasksByDevice();

const run = codesign.runSpec("break-even")
  .experiment("EXP-001")
  .backend("cpu-sim")
  .topology(twoDeviceTopology)
  .workload(inferWorkload({ count: 100 }))
  .policy("min_finish_time")
  .metrics(standardMetrics);
```

This is the core improvement over the prototype. Composition happens through normal JavaScript functions. There is no separate plugin registry unless a future phase needs one.

## Examples

### Example 1: minimal CPU-only smoke run

This is the smallest useful run. It validates that the module is loaded, the spec can be built, and the simulator can produce metrics.

```javascript
const codesign = require("codesign");

const smoke = codesign.runSpec("cpu smoke")
  .experiment("EXP-SMOKE")
  .backend("cpu-sim")
  .topology(t => t.cpu("cpu0", { speed: 1 }))
  .workload(w => w
    .fixed({ count: 10, interarrivalNs: 0 })
    .stage("infer", { computeUnits: 100, supportedDevices: ["cpu0"] }))
  .policy("first_available")
  .metrics(m => m.requestCount().latencyP95());

const validation = smoke.validate();
if (validation.issues.length) throw new Error(JSON.stringify(validation.issues));

const result = smoke.run({ runId: "smoke" });
console.log(result.metrics);
```

### Example 2: two-device break-even run

This is the canonical run from RESEARCHCTL-002, expressed in the new grammar.

```javascript
const run = codesign.runSpec("two-device break-even")
  .experiment("EXP-001")
  .backend("cpu-sim")
  .topology(t => t
    .cpu("cpu0", { speed: 1 })
    .accelerator("accel0", { speed: 10, setupNs: 500 }))
  .workload(w => w
    .fixed({ count: 100, interarrivalNs: 100 })
    .stage("infer", {
      computeUnits: 10000,
      supportedDevices: ["cpu0", "accel0"],
    }))
  .policy("min_finish_time")
  .metrics(m => m.latencyP95().tasksByDevice());

const result = codesign.run(run, { runId: "run-test" });
console.log(codesign.summarize(result));
```

Expected summary:

```text
latency_p95=115100, tasks_by_device={"accel0":87,"cpu0":13}
```

### Example 3: reusable topology fragments

Topology fragments should be plain functions. This keeps the grammar composable without adding a new module/plugin format.

```javascript
const laptopCpu = t => t.cpu("cpu0", { speed: 1, lanes: 1 });
const localGpu = t => t.accelerator("gpu0", { speed: 18, setupNs: 2000 });
const pcieGpu = t => t.bandwidthDevice("gpu-pcie", {
  speed: 24,
  bandwidthBytesPerNs: 16,
  setupNs: 5000,
});

const run = codesign.runSpec("topology fragments")
  .experiment("EXP-TOPO")
  .backend("cpu-sim")
  .topology(t => t.use(laptopCpu).use(localGpu).use(pcieGpu))
  .workload(w => w
    .fixed({ count: 50, interarrivalNs: 200 })
    .stage("encode", { computeUnits: 1200, bytesIn: 4096, bytesOut: 1024 })
    .stage("infer", { computeUnits: 20000, bytesIn: 1024, bytesOut: 256 }))
  .policy("min_finish_time")
  .metrics(m => m.latencyP95().tasksByDevice());
```

### Example 4: reusable workload factory

A workload factory is a function returning a fragment. This is useful for sweeps.

```javascript
function inferenceWorkload({ count, computeUnits, bytesIn = 0, bytesOut = 0 }) {
  return w => w
    .fixed({ count, interarrivalNs: 100 })
    .stage("infer", {
      computeUnits,
      bytesIn,
      bytesOut,
      supportedDevices: ["cpu0", "accel0"],
    });
}

const small = codesign.runSpec("small inference")
  .experiment("EXP-SMALL")
  .backend("cpu-sim")
  .topology(twoDeviceTopology)
  .workload(inferenceWorkload({ count: 100, computeUnits: 200 }))
  .policy("prefer_accel_unless_small", { threshold: 1000 })
  .metrics(standardMetrics);

const large = codesign.runSpec("large inference")
  .experiment("EXP-LARGE")
  .backend("cpu-sim")
  .topology(twoDeviceTopology)
  .workload(inferenceWorkload({ count: 100, computeUnits: 10000 }))
  .policy("prefer_accel_unless_small", { threshold: 1000 })
  .metrics(standardMetrics);
```

### Example 5: policy comparison

The same topology and workload can be reused across multiple policies.

```javascript
const base = b => b
  .backend("cpu-sim")
  .topology(twoDeviceTopology)
  .workload(inferenceWorkload({ count: 100, computeUnits: 10000 }))
  .metrics(standardMetrics);

const policies = ["first_available", "min_finish_time", "round_robin"];

const results = policies.map(policy => {
  const run = codesign.runSpec(`policy ${policy}`)
    .experiment(`EXP-${policy}`)
    .use(base)
    .policy(policy);

  return {
    policy,
    result: codesign.run(run, { runId: `run-${policy}` }),
  };
});

console.log(results.map(({ policy, result }) => ({ policy, metrics: result.metrics })));
```

This example demonstrates why `.use(fragment)` belongs on the root builder, not only on nested builders.

### Example 6: sweep over compute size

Sweeps should be ordinary JavaScript loops. The builder should not need a special sweep DSL in the first version.

```javascript
const sizes = [100, 500, 1000, 5000, 10000, 50000];

const sweep = sizes.map(size => {
  const run = codesign.runSpec(`compute-${size}`)
    .experiment(`EXP-CU-${size}`)
    .backend("cpu-sim")
    .topology(twoDeviceTopology)
    .workload(inferenceWorkload({ count: 100, computeUnits: size }))
    .policy("min_finish_time")
    .metrics(standardMetrics);

  const result = run.run({ runId: `run-cu-${size}` });
  return {
    size,
    latencyP95: result.metrics.find(m => m.id === "latency_p95").value,
    tasksByDevice: result.metrics.find(m => m.id === "tasks_by_device").value,
  };
});

console.log(JSON.stringify(sweep, null, 2));
```

### Example 7: hardware-ladder spec family

The hardware ladder can be modeled as a list of fragments. Each rung changes only the topology or backend details while the workload and metrics remain stable.

```javascript
const ladder = [
  {
    id: "cpu-sim",
    backend: "cpu-sim",
    topology: t => t.cpu("cpu0", { speed: 1 }),
  },
  {
    id: "local-accel-sim",
    backend: "cpu-sim",
    topology: twoDeviceTopology,
  },
  {
    id: "bandwidth-bound-sim",
    backend: "cpu-sim",
    topology: t => t
      .cpu("cpu0", { speed: 1 })
      .bandwidthDevice("gpu0", { speed: 25, bandwidthBytesPerNs: 8, setupNs: 5000 }),
  },
];

const runs = ladder.map(rung => codesign.runSpec(`ladder ${rung.id}`)
  .experiment(`EXP-LADDER-${rung.id}`)
  .backend(rung.backend)
  .topology(rung.topology)
  .workload(inferenceWorkload({ count: 100, computeUnits: 10000, bytesIn: 4096, bytesOut: 512 }))
  .policy("min_finish_time")
  .metrics(standardMetrics));
```

When real hardware backends are added, the same outer structure can stay in place. The backend and topology fragment will change, but the research graph can still consume the same manifest shape.

### Example 8: manifest production

The grammar should make evidence production explicit. Building a spec does not write anything. Running a spec does not write anything unless `writeArtifacts` is called.

```javascript
const run = codesign.runSpec("manifest example")
  .experiment("EXP-MANIFEST")
  .backend("cpu-sim")
  .topology(twoDeviceTopology)
  .workload(inferenceWorkload({ count: 100, computeUnits: 10000 }))
  .policy("min_finish_time")
  .metrics(standardMetrics);

const result = run.run({ runId: "manifest-run" });
const written = codesign.writeArtifacts(run, result, {
  out: "/tmp/researchctl-codesign",
  events: true,
});

console.log(written.manifestPath);
console.log(written.manifest.configHash);
```

### Example 9: combined researchctl and codesign notebook cell

This is the target workbench shape: one cell can build the research project and the run spec, execute the run, and return objects for UI panels.

```javascript
const researchctl = require("researchctl");
const codesign = require("codesign");

const project = researchctl.project("Offload break-even")
  .hypothesis("Accelerator wins for compute-heavy inference", h => h
    .id("H-001")
    .status("open")
    .priority("P1")
    .confidence("unknown"))
  .experiment("Two-device break-even", e => e
    .id("EXP-001")
    .status("planned")
    .priority("P1")
    .tests("H-001")
    .expectsArtifact("run_manifest")
    .metric("latency_p95", { unit: "ns" })
    .metric("tasks_by_device", { unit: "tasks" })
    .success("Accelerator handles a majority of tasks."));

const run = codesign.runSpec("two-device break-even")
  .experiment("EXP-001")
  .backend("cpu-sim")
  .topology(twoDeviceTopology)
  .workload(inferenceWorkload({ count: 100, computeUnits: 10000 }))
  .policy("min_finish_time")
  .metrics(standardMetrics);

const result = run.run({ runId: "run-test" });
const manifest = codesign.manifest(run, result);

({ project: project.toSpec(), run: run.toSpec(), result, manifest });
```

The workbench can render each returned object in a different panel.

### Example 10: custom metric declaration

Custom metric implementations should not be part of the first in-Goja module unless the Go registry supports JavaScript callbacks safely. The grammar can still allow metric declarations by type so Go-registered metrics can be selected.

```javascript
const run = codesign.runSpec("custom metric selector")
  .experiment("EXP-METRIC")
  .backend("cpu-sim")
  .topology(twoDeviceTopology)
  .workload(inferenceWorkload({ count: 100, computeUnits: 10000 }))
  .policy("min_finish_time")
  .metrics(m => m
    .metric("latency_p95", "latency_p95")
    .metric("tasks_by_device", "tasks_by_device")
    .metric("request_count", "request_count"));
```

A later phase can add JavaScript-defined metric callbacks, but that is a distinct runtime design because callbacks require holding JS functions and invoking them safely from Go.


## Integrated extension requirements from `03-requested-codesign-api-extensions.md`

The composable builder grammar is now the base grammar for a larger research API. `03-requested-codesign-api-extensions.md` adds requirements that should be reflected in the JavaScript surface even when the Go implementation lands in phases. The binding should be designed so the small two-device examples do not become a dead end. Workload generators, sweeps, comparison metrics, richer device families, JavaScript callback models, and aggregate artifacts should all fit the same grammar.

The design rule is: **builders describe specs and experiment families; service functions execute or materialize them explicitly**. A user should be able to author a single run, a sweep, or a callback-extended model with the same style of scoped lambdas and fragments.

### Workload generators

`WorkloadBuilder` should grow from the current `fixed(...)` shape into a registry-backed workload grammar. The JavaScript API should expose the built-in workload families directly and still allow generic `type(...)` construction for registered future types.

```typescript
export interface WorkloadBuilder {
  fixed(config: { count: number; interarrivalNs?: number }): this;
  poisson(config: { count: number; meanInterarrivalNs: number; seed?: number }): this;
  bursty(config: { bursts: number; burstSize: number; intraBurstInterarrivalNs?: number; gapNs: number }): this;
  trace(config: { arrivalsNs: number[] } | { path: string; column?: string }): this;
  openLoop(config: { count: number; interarrivalNs: number }): this;
  closedLoop(config: { clients: number; requestsPerClient: number; thinkNs?: number }): this;
  type(kind: string, config?: JsonObject): this;
  stage(id: string, config: StageConfig): this;
  use(fragment: Fragment | FragmentFn): this;
}
```

The current Go simulator only implements fixed arrivals. The binding design should nevertheless reserve these names now because arrival behavior is one of the main experiment variables. The Go side should eventually mirror the device registry with a workload registry.

#### Example: poisson arrival process

```javascript
const poissonServing = ({ count = 1000, meanInterarrivalNs = 500, seed = 1 } = {}) => w => w
  .poisson({ count, meanInterarrivalNs, seed })
  .stage("infer", {
    computeUnits: 10000,
    supportedDevices: ["cpu0", "gpu0"],
  });

const run = codesign.runSpec("poisson serving load")
  .experiment("EXP-POISSON")
  .backend("cpu-sim")
  .topology(t => t.cpu("cpu0", { speed: 1 }).accelerator("gpu0", { speed: 20, setupNs: 1000 }))
  .workload(poissonServing({ count: 1000, meanInterarrivalNs: 250, seed: 42 }))
  .policy("min_finish_time")
  .metrics(m => m.latencyP95().requestCount().tasksByDevice());
```

#### Example: bursty request stream

```javascript
const burstyChatTraffic = w => w
  .bursty({ bursts: 20, burstSize: 32, intraBurstInterarrivalNs: 5, gapNs: 50_000 })
  .stage("prefill", { computeUnits: 50000, supportedDevices: ["gpu0"] })
  .stage("decode", { computeUnits: 8000, supportedDevices: ["cpu0", "gpu0"] });
```

#### Example: replayed trace

```javascript
const traceReplay = arrivalsNs => w => w
  .trace({ arrivalsNs })
  .stage("infer", { computeUnits: 12000, bytesIn: 4096, bytesOut: 512 });

const run = codesign.runSpec("measured traffic replay")
  .experiment("EXP-TRACE")
  .backend("cpu-sim")
  .topology(twoDeviceTopology)
  .workload(traceReplay([0, 100, 130, 500, 10_000]))
  .policy("min_finish_time")
  .metrics(standardMetrics);
```

### Sweep and experiment-family grammar

Sweeps should be first-class. A sweep is not just a JavaScript loop; it is an experiment artifact with axes, deterministic child run IDs, child manifests, and an aggregate manifest.

```typescript
export function sweepSpec(name: string): SweepBuilder;
export function sweep(input: SweepLike, options?: SweepRunOptions): SweepResult;

export interface SweepBuilder {
  experiment(id: string): this;
  base(run: RunSpecLike | ((r: RunSpecBuilder) => void | RunSpecBuilder)): this;
  vary(field: string, values: unknown[], options?: { label?: string }): this;
  matrix(fn: (m: SweepMatrixBuilder) => void | SweepMatrixBuilder): this;
  comparisonMetrics(fn: (m: ComparisonMetricsBuilder) => void | ComparisonMetricsBuilder): this;
  toSpec(): SweepSpec;
  run(options?: SweepRunOptions): SweepResult;
}

export interface ComparisonMetricsBuilder {
  deltaVsBaseline(id: string, config: { baseline: string; metric: string }): this;
  crossoverPoint(id: string, config: { axis: string; condition: string }): this;
  regime(id: string, config: { computeMetric?: string; transferMetric?: string }): this;
  ratio(id: string, config: { numerator: string; denominator: string }): this;
}
```

The string `field` paths should support both positional paths and ID selectors:

```text
workload.stages[0].computeUnits
topology.devices[id=gpu0].config.bandwidthBytesPerNs
policy.config.threshold
workload.count
```

#### Example: compute-size offload sweep

```javascript
const base = codesign.runSpec("offload base")
  .experiment("EXP-OFFLOAD-SWEEP")
  .backend("cpu-sim")
  .topology(twoDeviceTopology)
  .workload(inferenceWorkload({ count: 100, computeUnits: 1000 }))
  .policy("min_finish_time")
  .metrics(standardMetrics);

const sweep = codesign.sweepSpec("offload break-even sweep")
  .experiment("EXP-OFFLOAD-SWEEP")
  .base(base)
  .vary("workload.stages[id=infer].computeUnits", [200, 500, 1000, 2000, 4000, 8000, 16000])
  .comparisonMetrics(m => m
    .crossoverPoint("gpu_majority_point", {
      axis: "workload.stages[id=infer].computeUnits",
      condition: "tasks_by_device.gpu0 > tasks_by_device.cpu0",
    }));

const result = codesign.sweep(sweep, { out: "/tmp/codesign-sweep", events: false });
console.log(result.sweepManifestPath);
console.log(result.comparisonMetrics);
```

#### Example: bandwidth and compute cross-product

```javascript
const sweep = codesign.sweepSpec("bandwidth ridge")
  .experiment("EXP-RIDGE")
  .base(r => r
    .backend("cpu-sim")
    .topology(t => t
      .cpu("cpu0", { speed: 1 })
      .bandwidthDevice("gpu0", { speed: 25, bandwidthBytesPerNs: 8, setupNs: 5000 }))
    .workload(w => w
      .fixed({ count: 100, interarrivalNs: 100 })
      .stage("infer", { id: "infer", computeUnits: 10000, bytesIn: 4096, bytesOut: 512 }))
    .policy("min_finish_time")
    .metrics(m => m.latencyP95().tasksByDevice()))
  .vary("workload.stages[id=infer].computeUnits", [1000, 5000, 10000, 50000])
  .vary("topology.devices[id=gpu0].config.bandwidthBytesPerNs", [4, 8, 16, 32])
  .comparisonMetrics(m => m.regime("memory_or_compute_bound", {
    computeMetric: "compute_ns",
    transferMetric: "transfer_ns",
  }));
```

### Device family grammar

The builder should expose convenient names for high-value built-in device families while keeping `device(id, type, config)` as the generic escape hatch.

```typescript
export interface TopologyBuilder {
  multiSlot(id: string, config: { speed: number; slots: number; setupNs?: number }): this;
  accessPatternDevice(id: string, config: { speed: number; bandwidthBytesPerNs: number; pattern?: string; setupNs?: number }): this;
  divergenceDevice(id: string, config: { speed: number; divergenceFactor?: number; setupNs?: number }): this;
  pipelinedDevice(id: string, config: { mathUnitsPerNs: number; bandwidthBytesPerNs: number; setupNs?: number }): this;
}
```

Stage config should reserve fields needed by these devices:

```typescript
export interface StageConfig {
  computeUnits: number;
  bytesIn?: number;
  bytesOut?: number;
  supportedDevices?: string[];
  accessPattern?: "coalesced" | "strided" | "random";
  stride?: number;
  divergenceFactor?: number;
  branchCount?: number;
  mathCycles?: number;
  memoryBytes?: number;
}
```

#### Example: occupancy / latency hiding

```javascript
const occupancyRun = codesign.runSpec("occupancy latency hiding")
  .experiment("EXP-OCCUPANCY")
  .backend("cpu-sim")
  .topology(t => t.multiSlot("gpu0", { speed: 20, slots: 8, setupNs: 500 }))
  .workload(w => w
    .fixed({ count: 1000, interarrivalNs: 10 })
    .stage("infer", { computeUnits: 10000, supportedDevices: ["gpu0"] }))
  .policy("first_available")
  .metrics(m => m
    .latencyP95()
    .metric("occupancy", "occupancy")
    .metric("idle_fraction", "idle_fraction"));
```

#### Example: coalesced vs strided memory access

```javascript
const memoryAccess = pattern => codesign.runSpec(`memory ${pattern}`)
  .experiment(`EXP-MEM-${pattern}`)
  .backend("cpu-sim")
  .topology(t => t.accessPatternDevice("gpu0", {
    speed: 25,
    bandwidthBytesPerNs: 16,
    pattern,
  }))
  .workload(w => w
    .fixed({ count: 100, interarrivalNs: 100 })
    .stage("load", {
      computeUnits: 1000,
      bytesIn: 8_000_000,
      accessPattern: pattern,
      stride: pattern === "strided" ? 8 : undefined,
      supportedDevices: ["gpu0"],
    }))
  .policy("first_available")
  .metrics(m => m.latencyP95());
```

#### Example: warp divergence

```javascript
const divergent = codesign.runSpec("warp divergence")
  .experiment("EXP-DIVERGENCE")
  .backend("cpu-sim")
  .topology(t => t.divergenceDevice("gpu0", { speed: 50, setupNs: 500 }))
  .workload(w => w
    .fixed({ count: 100, interarrivalNs: 100 })
    .stage("branchy-kernel", {
      computeUnits: 20000,
      divergenceFactor: 2.0,
      supportedDevices: ["gpu0"],
    }))
  .policy("first_available")
  .metrics(m => m.latencyP95());
```

#### Example: transfer/compute overlap with a pipelined device

```javascript
const overlap = codesign.runSpec("async overlap")
  .experiment("EXP-OVERLAP")
  .backend("cpu-sim")
  .topology(t => t.pipelinedDevice("gpu0", {
    mathUnitsPerNs: 40,
    bandwidthBytesPerNs: 16,
    setupNs: 1000,
  }))
  .workload(w => w
    .fixed({ count: 100, interarrivalNs: 100 })
    .stage("gds-prefetch-infer", {
      computeUnits: 50000,
      bytesIn: 16_000_000,
      bytesOut: 512,
      supportedDevices: ["gpu0"],
    }))
  .policy("first_available")
  .metrics(m => m.latencyP95().metric("overlap_efficiency", "overlap_efficiency"));
```

### JavaScript callback registrations

Fragments compose specs. Callback registrations extend runtime behavior. They should be per goja runtime/session and should not affect project loading by default.

```typescript
export function registerDevice(type: string, callbacks: JSDeviceCallbacks): void;
export function registerPolicy(type: string, callbacks: JSPolicyCallbacks): void;
export function registerMetric(type: string, callbacks: JSMetricCallbacks): void;

export interface JSDeviceCallbacks {
  canRun?: (task: TaskView, state: StateView) => boolean;
  estimate: (task: TaskView, state: StateView, config: JsonObject) => EstimateView;
  run?: (task: TaskView, state: StateView, config: JsonObject) => TaskResultView;
}

export interface JSPolicyCallbacks {
  choose: (task: TaskView, candidates: DeviceCandidateView[], state: StateView, config: JsonObject) => DecisionView;
}

export interface JSMetricCallbacks {
  compute: (events: Event[], config: JsonObject) => MetricResult;
}
```

The implementation must respect goja runtime ownership. The simulator has no goja dependency today. The callback layer will need an adapter that owns the goja callbacks and invokes them safely from the simulator loop.

#### Example: callback device

```javascript
codesign.registerDevice("notebook_divergence", {
  estimate(task, state, config) {
    const speed = config.speed ?? 50;
    const setupNs = config.setupNs ?? 0;
    const factor = task.divergenceFactor ?? task.config?.divergenceFactor ?? 1;
    return { durationNs: Math.ceil((task.computeUnits * factor) / speed) + setupNs };
  },
});

const run = codesign.runSpec("notebook divergence")
  .experiment("EXP-JS-DEVICE")
  .backend("cpu-sim")
  .topology(t => t.device("gpu0", "notebook_divergence", { speed: 50, setupNs: 500 }))
  .workload(w => w.fixed({ count: 100 }).stage("branchy", { computeUnits: 10000, divergenceFactor: 2 }))
  .policy("first_available")
  .metrics(m => m.latencyP95());
```

#### Example: callback policy

```javascript
codesign.registerPolicy("least_loaded_then_fastest", {
  choose(task, candidates, state) {
    const ranked = candidates
      .map(c => ({ id: c.id, finish: c.estimate.finishNs, queue: state.deviceStates[c.id]?.queueDepth ?? 0 }))
      .sort((a, b) => (a.queue - b.queue) || (a.finish - b.finish));
    return { chosenDeviceId: ranked[0].id, reason: "least queue depth, then finish time" };
  },
});
```

#### Example: callback metric

```javascript
codesign.registerMetric("gpu_idle_fraction_js", {
  compute(events) {
    const finished = events.filter(e => e.eventType === "task_completed" && e.deviceId === "gpu0");
    const totalDuration = finished.reduce((sum, e) => sum + (e.metadata?.durationNs ?? 0), 0);
    const end = Math.max(...events.map(e => e.tsNs));
    return { id: "gpu_idle_fraction_js", value: 1 - totalDuration / end, unit: "fraction" };
  },
});
```

### Artifact and provenance extensions

The JavaScript API should expose sweep artifacts and richer provenance without hiding the underlying manifest shapes.

```typescript
export interface SweepManifest {
  schemaVersion: number;
  kind: "CodesignSweepManifest";
  sweepId: string;
  experimentId: string;
  axes: SweepAxis[];
  rows: SweepRow[];
  comparisonMetrics?: MetricResult[];
}

export interface SweepRow {
  runId: string;
  configHash: string;
  sweptValues: JsonObject;
  manifestPath: string;
  metrics: MetricResult[];
}
```

Per-run manifests should record device types, workload type, swept values, and parent sweep ID when applicable. `configHash` should become the visible content address used for deterministic child run IDs and caching.

## Revised implementation phasing

The requested extensions are larger than a single binding adapter. The design should separate first implementation from extension-ready API shape:

1. **Phase 1 — Builder and single-run binding:** `runSpec`, fixed workload, built-in device helpers, built-in metrics, `run`, `manifest`, `writeArtifacts`.
2. **Phase 2 — Workload registry:** Go workload registry plus `poisson`, `bursty`, `trace`, `openLoop`, `closedLoop` builder methods.
3. **Phase 3 — Sweeps and aggregate manifests:** `sweepSpec`, matrix expansion, deterministic child run IDs, sweep manifest, CLI/API support.
4. **Phase 4 — Comparison metrics:** reductions over sweep manifests.
5. **Phase 5 — Device families:** `multi_slot_device`, `access_pattern_device`, `divergence_device`, `pipelined_device`, and related metrics.
6. **Phase 6 — JS callback registry:** per-runtime/session JS devices, policies, and metrics, with explicit runtime ownership and error propagation design.
7. **Phase 7 — Research lifecycle integration:** applied manifest import, machine-evaluable success criteria, verdict recording, and status updates.

This phasing is not meant to weaken the requested capabilities. It makes the dependency order visible so the binding can be implemented without mixing a Go simulator redesign, a JavaScript callback runtime, and a sweep artifact system into one unreviewable patch.

## Implementation notes

### Builder objects should be thin

Each builder should hold a pointer to the Go spec it is constructing. It should not run the simulator internally except for the convenience `.run()` method. It should not own a separate registry. The Go built-in registry remains the execution default.

### Fragments should be plain functions

A fragment does not need a special class. The implementation can represent a named fragment for docs and debugging, but `.use(fn)` should accept any callable JavaScript value.

Pseudocode:

```go
func (m *moduleRuntime) applyFragment(builder *goja.Object, fragment goja.Value) error {
    fn, ok := goja.AssertFunction(fragment)
    if !ok {
        return fmt.Errorf("fragment must be a function")
    }
    _, err := fn(goja.Undefined(), builder)
    return err
}
```

### `toSpec()` is the boundary

Every builder should eventually produce the same plain `RunSpec` object. Tests should compare builder-created specs to fixture specs. Simulation should call `valueToRunSpec`, which accepts either a plain object or an object with `toSpec()`.

### Execution remains explicit

`run.run()` is allowed as a convenience, but project loading must not enable `codesign`. Workbench and REPL runtimes can enable it intentionally.

## Design decisions

### Decision: improve the fluent API instead of preserving compatibility

- **Context:** The original prototype established a fluent grammar, but the exact API was written for a browser prototype.
- **Options considered:** Preserve exact `createResearch().app(...)` compatibility; switch to low-level functions only; define a cleaner fluent grammar with fragments and lambdas.
- **Decision:** Define a cleaner fluent grammar centered on `runSpec(name)`, scoped lambdas, and `.use(fragment)` composition.
- **Rationale:** This preserves the important authoring style while improving composability and reducing prototype-specific concepts such as fake plugins.
- **Consequences:** Old scripts will need small edits, but new scripts will be easier to compose and test.
- **Status:** accepted.

### Decision: fragments before plugin runtime

- **Context:** The original API had `.use(plugin)`, but the Go runtime currently has built-in registries rather than project-local executable plugins.
- **Options considered:** Recreate JS plugin objects; expose Go registry mutation from JS; use plain function fragments first.
- **Decision:** Implement `.use(fragment)` for builder composition first. Defer JS-defined runtime device/policy/metric plugins.
- **Rationale:** Most reuse needs are spec fragments, not new simulator implementations. Runtime plugins require a separate safety and lifecycle design.
- **Consequences:** Users can compose topologies/workloads/policies/metrics immediately. Custom device/policy code remains a future phase.
- **Status:** accepted.

### Decision: service functions stay available

- **Context:** Fluent builders are ergonomic, but generated UIs and tests often prefer plain objects.
- **Options considered:** Only builder API; only object API; both layers.
- **Decision:** Provide both. Builders are the primary authoring surface; service functions are the execution and integration surface.
- **Rationale:** Both layers compile to `RunSpec` and call the same Go runtime, so there is no semantic duplication.
- **Consequences:** TypeScript declarations are larger, but the implementation remains clean if builders are thin.
- **Status:** accepted.

## Implementation plan changes

Compared to the first RESEARCHCTL-003 guide, implementation should now prioritize builders in phase 1:

1. Implement module skeleton and `runSpec(name)` builder.
2. Implement `TopologyBuilder`, `WorkloadBuilder`, and `MetricsBuilder`.
3. Implement `.use(fragment)` on root and nested builders.
4. Implement `toSpec()`, `validate()`, and `run()` on the root builder.
5. Implement service functions `validateRun`, `toSpec`, `run`, `manifest`, `writeArtifacts`, `configHash`, and `summarize`.
6. Add TypeScript declarations for both builder and service APIs.
7. Add examples that exercise composition, policy comparison, sweeps, and combined researchctl/codesign notebook usage.

The acceptance test should not be old-script source compatibility. The acceptance test should be behavioral: the new grammar must produce the canonical two-device spec and the same simulator metrics.
