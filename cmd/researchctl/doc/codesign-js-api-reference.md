---
Title: "Codesign JavaScript API Reference"
Slug: "codesign-js-api-reference"
Short: "Reference for the require(\"codesign\") run, sweep, artifact, comparison, and callback APIs."
Topics:
- codesign
- javascript
- api-reference
- experiments
Commands:
- experiment
- experiment run
- experiment run-sweep
Flags:
- out
- events
IsTopLevel: false
IsTemplate: false
ShowPerDefault: true
SectionType: GeneralTopic
---

The `require("codesign")` module exposes the CPU/GPU codesign experiment runtime to explicit JavaScript workbench contexts. It builds JSON-shaped `CodesignRun` and `CodesignSweep` specs, executes the Go simulator, writes artifacts, computes config hashes, and compares sweep results.

Do not treat this module as a project-loading API. It can execute simulations and write files, so `researchctl` project JavaScript files intentionally receive only `require("researchctl")`.

## Module exports

| Export | Signature | Purpose |
| --- | --- | --- |
| `runSpec` | `runSpec(name: string): RunSpecBuilder` | Starts a fluent `CodesignRun` builder. |
| `sweepSpec` | `sweepSpec(name: string): SweepSpecBuilder` | Starts a fluent `CodesignSweep` builder. |
| `validateRun` | `validateRun(input: RunSpecLike): ValidationResult` | Validates a run builder or plain run spec. |
| `toSpec` | `toSpec(input: RunSpecLike): RunSpec` | Converts a builder or plain input into a JSON-shaped run spec. |
| `run` | `run(input: RunSpecLike, options?: RunOptions): RunResult` | Executes one run with the built-in simulator. |
| `manifest` | `manifest(input, result, options?): RunManifest` | Builds a manifest without writing files. |
| `writeArtifacts` | `writeArtifacts(input, result, options?): WriteResult` | Writes run YAML, manifest JSON, and optional events JSONL. |
| `configHash` | `configHash(input: RunSpecLike): string` | Hashes the normalized run spec. |
| `summarize` | `summarize(result: RunResult): string` | Produces a compact metric summary. |
| `expandSweep` | `expandSweep(input): SweepCase[]` | Expands sweep axes without running cases. |
| `runSweep` | `runSweep(input, options?): SweepResult` | Executes all sweep cases. |
| `compareMetric` | `compareMetric(result, metricId, options?): MetricComparison` | Compares one metric across sweep cases. |
| `reduceValues` | `reduceValues(values: number[]): Record<string, number>` | Computes `count`, `min`, `max`, and `mean`. |

## Core data types

The API returns lowerCamel JSON-shaped objects. This is intentional: Go structs are converted through JSON so JavaScript code sees `runId`, `eventType`, and `startNs` instead of Go field names.

```typescript
type JsonObject = Record<string, unknown>;

type RunSpecLike = RunSpec | RunSpecBuilder | { toSpec(): RunSpec };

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

## RunSpecBuilder

`RunSpecBuilder` describes one executable run. Each method returns the builder so calls can be chained.

| Method | Purpose |
| --- | --- |
| `experiment(id)` | Sets `experimentId`, which links artifacts back to research graph experiments. |
| `backend(name)` | Sets the backend. Current built-in backend is `cpu-sim`. |
| `tag(...tags)` | Reserved for fluent grammar symmetry; current `RunSpec` does not persist tags. |
| `meta(key, value)` | Reserved for fluent grammar symmetry; current `RunSpec` does not persist metadata. |
| `topology(fn)` | Configures devices through a `TopologyBuilder`. |
| `workload(fn)` | Configures workload arrivals and stages through a `WorkloadBuilder`. |
| `policy(type, config?)` | Selects a Go policy implementation. |
| `policyCallback(id, callback)` | Registers a JavaScript policy callback for this runtime. |
| `metrics(fn)` | Configures metrics through a `MetricsBuilder`. |
| `use(fragment)` | Applies a reusable `(builder) => void` fragment. |
| `validate()` | Returns validation issues. |
| `toSpec()` | Returns the plain `RunSpec`. |
| `run(options?)` | Executes the run and returns a `RunResult`. |

## TopologyBuilder

Topology methods append devices. Device IDs must be stable because workloads and event streams reference them.

| Method | Device type | Notes |
| --- | --- | --- |
| `device(id, type, config?)` | Custom registered type | Use when you already know the Go device type. |
| `cpu(id, config?)` | `simple_device` | Defaults to `speed: 1`, `lanes: 1`, family `cpu`. |
| `accelerator(id, config?)` | `bandwidth_device` | GPU-like preset; accepts speed, bandwidth, setup, lanes. |
| `bandwidthDevice(id, config)` | `bandwidth_device` | Explicit compute plus transfer model. |
| `gpu(id, config?)` | `bandwidth_device` | Generic GPU family preset. |
| `appleMSeries(id, config?)` | `bandwidth_device` | Unified-memory Apple-family preset. |
| `nvidiaBlackwell(id, config?)` | `bandwidth_device` | NVIDIA Blackwell-style preset. |
| `disaggregatedMemory(id, config?)` | `bandwidth_device` | Disaggregated-memory-style preset. |
| `jsDevice(id, callback, config?)` | `js_device` | Runtime-local JavaScript callback device. |
| `use(fragment)` | n/a | Applies a reusable topology fragment. |

`jsDevice` callback signature:

```typescript
(phase: "estimate", task: unknown, state: unknown, fallback: unknown) => unknown
```

Return an estimate-like object with `startNs`, `durationNs`, `finishNs`, and optional `score`. If the callback returns `null`, `undefined`, or an invalid object, the fallback estimate is used.

## WorkloadBuilder

Workloads define request arrivals. Stages define the per-request tasks.

| Method | Purpose |
| --- | --- |
| `fixed({ count, interarrivalNs? })` | Creates evenly spaced arrivals. |
| `poisson({ count, meanInterarrivalNs, seed? })` | Creates deterministic pseudo-random interarrival arrivals. |
| `bursty({ bursts, burstSize, intraBurstInterarrivalNs?, gapNs })` | Creates groups of arrivals separated by gaps. |
| `trace({ arrivalsNs })` | Uses explicit arrival timestamps. |
| `openLoop({ count, interarrivalNs })` | Creates externally paced fixed arrivals. |
| `closedLoop({ clients?, requestsPerClient?, requests?, thinkNs? })` | Creates deterministic client/request expansion with think time. |
| `type(kind, config?)` | Selects a custom registered workload type. |
| `stage(id, config)` | Appends a stage. |
| `use(fragment)` | Applies a reusable workload fragment. |

Stage config fields:

| Field | Meaning |
| --- | --- |
| `computeUnits` | Abstract compute work consumed by device speed. |
| `bytesIn`, `bytesOut` | Transfer sizes used by bandwidth devices. |
| `supportedDevices` | Optional allow-list of device IDs. Empty means every device can run the stage. |
| `accessPattern`, `stride`, `divergenceFactor`, `branchCount` | Metadata for richer experiments and future backends. |
| `mathCycles`, `memoryBytes` | Optional split compute/memory descriptors. |
| `config` | Free-form stage-specific metadata. |

## Policy and metric types

Built-in policies:

| Policy | Behavior |
| --- | --- |
| `first_available` | Chooses the first compatible device. |
| `min_finish_time` | Chooses the compatible device with the earliest estimated finish time. |

Built-in metrics:

| Metric builder | Metric type | Unit |
| --- | --- | --- |
| `requestCount(id?)` | `request_count` | `requests` |
| `latencyP95(id?)` | `latency_p95` | `ns` |
| `tasksByDevice(id?)` | `tasks_by_device` | `tasks` |
| `taskTimeByDevice(id?)` | `task_time_by_device` | `ns` |
| `deviceUtilization(id?)` | `device_utilization` | `ratio` |
| `metric(id, type?, config?)` | Custom registered metric | metric-specific |
| `callback(id, fn, config?)` | `js_metric` | callback-specific |

Metric callback signature:

```typescript
(events: Event[]) => unknown | { value: unknown; unit?: string }
```

If the callback returns `{ value, unit }`, the result uses that value and unit. Otherwise the raw return value becomes the metric value.

## SweepSpecBuilder

Sweeps expand a base run over Cartesian axes.

| Method | Purpose |
| --- | --- |
| `id(id)` | Sets the stable sweep ID. Defaults to the sweep name. |
| `base(input)` | Sets the base `RunSpec`. Accepts a builder or plain spec. |
| `axis(name, path, values)` | Adds one Cartesian axis. |
| `use(fragment)` | Applies a reusable sweep fragment. |
| `toSpec()` | Returns the plain `SweepSpec`. |
| `expand()` | Returns all expanded cases without running. |
| `run(options?)` | Runs all cases and returns a `SweepResult`. |

Supported path families:

| Path family | Example |
| --- | --- |
| Backend | `backend` |
| Workload fields | `workload.count`, `workload.interarrivalNs`, `workload.config.seed` |
| Stage fields by ID | `workload.stages.infer.computeUnits`, `workload.stages.infer.bytesIn` |
| Policy config | `policy.temperature`, `policy.threshold`, or another key under the policy config object |
| Device config by ID | `topology.devices.accel0.config.speed` |

Prefer named device and stage IDs over array indexes. This keeps sweeps stable when topology or workload order changes.

## Artifact APIs

### `manifest(input, result, options?)`

Builds a `RunManifest` without writing files.

Options:

| Field | Purpose |
| --- | --- |
| `startedAt` | RFC3339 timestamp. Defaults to current time. |
| `projectId` | Optional project provenance. |

### `writeArtifacts(input, result, options?)`

Writes artifacts and returns paths relative to `out`.

Options:

| Field | Purpose |
| --- | --- |
| `out` | Output root. Defaults to `.`. |
| `events` | Writes `events.jsonl` when true. |
| `startedAt` | RFC3339 timestamp used in manifest. |
| `projectId` | Optional project provenance. |

The write layout is deterministic:

```text
experiments/<experimentId>/runs/<runId>_<backend>/run.yaml
experiments/<experimentId>/runs/<runId>_<backend>/run_manifest.json
experiments/<experimentId>/runs/<runId>_<backend>/events.jsonl
```

## Comparison APIs

`compareMetric(result, metricId, options?)` reads one numeric metric across sweep cases.

Options:

| Field | Purpose |
| --- | --- |
| `baselineCase` | Case ID to compare against. Defaults to the first case. |
| `lowerIsBetter` | Computes improvement as baseline/value when true, value/baseline when false. |

The result contains rows with `metricValue`, `delta`, `ratio`, and `improvement`, plus reductions over all metric values.

`reduceValues(values)` returns:

```javascript
{ count: number, min: number, max: number, mean: number }
```

## Callback policies

`policyCallback(id, callback)` registers a runtime-local JavaScript policy. The callback receives the task, compatible device IDs, simulator state, and candidate scores.

```javascript
.policyCallback("choose-fastest", (task, candidateDeviceIds, state, scores) => {
  return candidateDeviceIds.reduce((best, id) => scores[id] < scores[best] ? id : best);
})
```

Return either a device ID string or an object `{ deviceId: string }`.

## ValidationResult

Validation returns issues instead of throwing for ordinary spec problems.

```typescript
interface ValidationResult {
  issues: Array<{ code: string; path: string; message: string }>;
}
```

`run()` throws when validation fails because executing an invalid spec would produce misleading artifacts.

## Troubleshooting

| Problem | Cause | Solution |
| --- | --- | --- |
| Unknown workload, policy, device, or metric type | The built-in registry does not include that type. | Use a built-in type, add a Go registry implementation, or use a JS callback where available. |
| JavaScript callback sees unexpected field names | Callback inputs must be JSON-shaped, not Go reflection values. | Use lowerCamel fields such as `fallback.startNs`, `task.computeUnits`, and `event.eventType`. |
| `compareMetric` says a metric is missing | The sweep cases did not compute that metric or it is non-numeric. | Add the metric to the base run and rerun the sweep. |
| `writeArtifacts` writes to `.` | No `out` option was supplied or it was blank. | Pass `out: "artifacts"` or another explicit directory. |
| Sweep expansion fails for a path | The path is not one of the intentionally supported mutation paths. | Use named stage/device paths listed above or add a Go path handler. |

## See Also

- `codesign-js-user-guide`
- `codesign-experiments`
- `researchctl-js-user-guide`
- `researchctl-js-api-reference`
