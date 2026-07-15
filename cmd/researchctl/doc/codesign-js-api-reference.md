---
Title: "Codesign JavaScript API Reference"
Slug: "codesign-js-api-reference"
Short: "Reference for the require(\"codesign\") run, artifact, comparison, YAML, and callback APIs."
Topics:
- codesign
- javascript
- api-reference
- experiments
Commands:
- experiment
- experiment run
Flags:
- out
- events
IsTopLevel: false
IsTemplate: false
ShowPerDefault: true
SectionType: GeneralTopic
---

The `require("codesign")` module builds CPU/GPU codesign specifications. The authoritative CLI path loads one exported `RunSpecBuilder` and executes it through the project-local laboratory. The module also retains direct simulator, comparison, callback, and legacy YAML helpers for explicitly selected REPL/jsverbs/workbench runtimes; those direct calls do not create authoritative ledger evidence.

Do not use this module while loading research project `.js` files. Project loading exposes only `require("researchctl")` so graph construction stays side-effect-free. For native execution, export one builder and invoke `researchctl experiment run <experiment.js> --project <project>`.

## Module exports

| Export | Signature | Purpose |
| --- | --- | --- |
| `context` | `context(): RuntimeContext` | Returns context in legacy/direct hosts; the native CLI specification loader does not provide execution IDs or output paths. |
| `runSpec` | `runSpec(name: string): RunSpecBuilder` | Starts a fluent `CodesignRun` builder. |
| `validateRun` | `validateRun(input: RunSpecLike): ValidationResult` | Validates a run builder or plain run spec. |
| `toSpec` | `toSpec(input: RunSpecLike): RunSpec` | Converts a builder or plain input into a normalized run spec. |
| `run` | `run(input: RunSpecLike, options?: RunOptions): RunResult` | Executes an exploratory direct run outside the authoritative laboratory path. |
| `manifest` | `manifest(input, result, options?): RunManifest` | Builds a manifest without writing files. |
| `writeArtifacts` | `writeArtifacts(input, result, options?): WriteResult` | Writes `run.yaml`, `run_manifest.yaml`, and optional `events.yaml`. |
| `toYaml` | `toYaml(value): string` | Serializes a JavaScript value to YAML text. |
| `loadYaml` | `loadYaml(path): unknown` | Loads a YAML file through the Go-side runtime helper. |
| `writeYamlArtifact` | `writeYamlArtifact(type, value, options?): ArtifactRef` | Writes an arbitrary script-owned YAML artifact. |
| `registerSource` | `registerSource(path): void` | Registers a helper source file for `program_manifest.yaml`. |
| `registerCallbackSource` | `registerCallbackSource(kind, id, source): void` | Records where a callback device/policy/metric came from. |
| `configHash` | `configHash(input: RunSpecLike): string` | Hashes the normalized run spec. |
| `summarize` | `summarize(result: RunResult): string` | Produces a compact metric summary. |
| `compareMetric` | `compareMetric(result, metricId, options?): MetricComparison` | Compares one metric across a JavaScript loop-produced case table. |
| `reduceValues` | `reduceValues(values: number[]): Record<string, number>` | Computes `count`, `min`, `max`, and `mean`. |

There is no `sweepSpec`, `runSweep`, or `expandSweep` export. Sweeps are plain JavaScript loops.

## Core types

```typescript
type JsonObject = Record<string, unknown>;

type RunSpecLike = RunSpec | RunSpecBuilder | { toSpec(): RunSpec };

interface RuntimeContext {
  entry?: string;
  out?: string;
  events?: boolean;
  projectId?: string;
  runId?: string;
  strict?: boolean;
}

interface RunSpec {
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

interface RunResult {
  runId: string;
  events: Event[];
  metrics: MetricResult[];
}
```

The API returns lowerCamel JSON-shaped objects. Go structs are converted through JSON/YAML so JavaScript code sees `runId`, `eventType`, and `startNs` rather than Go field names.

## RunSpecBuilder

`RunSpecBuilder` describes one executable run. Each method returns the builder.

| Method | Purpose |
| --- | --- |
| `experiment(id)` | Sets `experimentId`, which links artifacts back to research graph experiments. |
| `backend(name)` | Sets the backend. Current built-in backend is `cpu-sim`. |
| `topology(fn)` | Configures devices through a `TopologyBuilder`. |
| `workload(fn)` | Configures arrivals and stages through a `WorkloadBuilder`. |
| `policy(type, config?)` | Selects a Go policy implementation. |
| `policyCallback(id, callback)` | Registers a JavaScript policy callback for this runtime. |
| `metrics(fn)` | Configures metrics through a `MetricsBuilder`. |
| `use(fragment)` | Applies a reusable `(builder) => void` fragment. |
| `validate()` | Returns validation issues. |
| `toSpec()` | Returns the plain `RunSpec`. |
| `run(options?)` | Executes the run and returns a `RunResult`. |

## TopologyBuilder

| Method | Device type | Notes |
| --- | --- | --- |
| `device(id, type, config?)` | Custom registered type | Use when you know the Go device type. |
| `cpu(id, config?)` | `simple_device` | CPU-family preset. |
| `accelerator(id, config?)` | `bandwidth_device` | GPU-like preset. |
| `bandwidthDevice(id, config)` | `bandwidth_device` | Explicit compute plus transfer model. |
| `gpu(id, config?)` | `bandwidth_device` | Generic GPU preset. |
| `appleMSeries(id, config?)` | `bandwidth_device` | Apple-family preset. |
| `nvidiaBlackwell(id, config?)` | `bandwidth_device` | NVIDIA-family preset. |
| `disaggregatedMemory(id, config?)` | `bandwidth_device` | Disaggregated-memory preset. |
| `jsDevice(id, callback, config?)` | `js_device` | Runtime-local JavaScript callback device. |
| `use(fragment)` | n/a | Applies a reusable topology fragment. |

`jsDevice` callback signature:

```typescript
(phase: "estimate", task: unknown, state: unknown, fallback: unknown) => unknown
```

Return an estimate-like object with `startNs`, `durationNs`, `finishNs`, and optional `score`. If the callback returns `null`, `undefined`, or an invalid object, the fallback estimate is used.

## WorkloadBuilder

| Method | Purpose |
| --- | --- |
| `fixed({ count, interarrivalNs? })` | Deterministic evenly spaced arrivals. |
| `poisson({ count, meanInterarrivalNs, seed? })` | Deterministic pseudo-random interarrival arrivals. |
| `bursty({ bursts, burstSize, intraBurstInterarrivalNs?, gapNs })` | Groups of arrivals separated by gaps. |
| `trace({ arrivalsNs })` | Explicit arrival timestamps. |
| `openLoop({ count, interarrivalNs })` | Externally paced arrivals. |
| `closedLoop({ clients?, requestsPerClient?, requests?, thinkNs? })` | Client/request expansion with think time. |
| `type(kind, config?)` | Selects a custom registered workload type. |
| `stage(id, config)` | Appends a stage. |
| `use(fragment)` | Applies a reusable workload fragment. |

## Metrics and policies

Built-in policies include `first_available`, `min_finish_time`, `round_robin`, and `prefer_accel_unless_small`.

Metric builders include `requestCount`, `latencyP95`, `tasksByDevice`, `taskTimeByDevice`, `deviceUtilization`, `metric`, and `callback`.

Metric callback signature:

```typescript
(events: Event[]) => unknown | { value: unknown; unit?: string }
```

## Legacy/direct YAML artifact APIs

`writeArtifacts(input, result, options?)` writes:

```text
experiments/<experimentId>/runs/<runId>_<backend>/run.yaml
experiments/<experimentId>/runs/<runId>_<backend>/run_manifest.yaml
experiments/<experimentId>/runs/<runId>_<backend>/events.yaml   # when events:true
```

Options:

| Field | Purpose |
| --- | --- |
| `out` | Output root. Defaults to `.`. |
| `events` | Writes `events.yaml` when true. |
| `startedAt` | RFC3339 timestamp used in manifest. |
| `projectId` | Optional project provenance. |

Use `writeYamlArtifact(type, value, options?)` for script-owned summaries:

```javascript
codesign.writeYamlArtifact("experiment_summary", summary, {
  out: ctx.out,
  path: "experiment_summary.yaml",
});
```

## Direct-host program provenance

The legacy direct experiment host writes:

```text
program/program_manifest.yaml
```

Register helper files and callback locations explicitly:

```javascript
codesign.registerSource("../lib/devices.js");
codesign.registerCallbackSource("device", "pipe0", "../lib/devices.js:pipelinedDevice");
```

The program manifest records the entry script hash, helper hashes, selected runtime modules, and callback source references.

## Plain JavaScript loops instead of sweep specs

```javascript
const cases = [];
for (const speed of [10, 20, 40]) {
  const run = buildRun({ speed });
  const result = run.run({ runId: `speed-${speed}` });
  codesign.writeArtifacts(run, result, { out: ctx.out, events: ctx.events });
  cases.push({ caseId: `speed-${speed}`, runId: result.runId, values: { speed }, metrics: result.metrics });
}

const comparison = codesign.compareMetric({ sweepId: "speed-loop", cases }, "latency_p95", {
  baselineCase: "speed-10",
  lowerIsBetter: true,
});
```

`compareMetric` expects an object with `cases[]`; each case needs `caseId`, `runId`, `values`, and `metrics`.

## Callback policies

```javascript
.policyCallback("choose-fastest", (task, candidateDeviceIds, state, scores) => {
  return candidateDeviceIds.reduce((best, id) => scores[id] < scores[best] ? id : best);
})
```

A callback may also return `{ deviceId }`. The scheduler records the choice in the event stream.

## See also

- `codesign-js-user-guide`
- `codesign-experiments`
- `researchctl-js-user-guide`
- `researchctl-js-api-reference`
