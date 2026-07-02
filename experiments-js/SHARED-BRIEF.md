# Shared brief: JS-first chapter experiment implementation

You are implementing codesign simulation experiments for chapters of *AI Systems
Performance Engineering* (Fregly, O'Reilly 2025) using the JS-first xgoja
workflow. Read this brief fully before starting, then follow it exactly.

## What exists (use these; do not reinvent)

- **Primary runner:** `researchctl experiment run <file.js>` executes a JS file
  in a goja runtime exposing `require("codesign")`, `Math`, `JSON`, `console`,
  and relative `require("./..." / "../...")`. The old authored `run.yaml` /
  `sweep.yaml` path is gone. Use JavaScript programs as the source of truth.
- **CRITICAL runtime constraint (verified):** there is NO `fs`, `path`,
  `process`, or `crypto`. You CANNOT read or write files from JS directly. Run
  artifacts happen through `codesign.writeArtifacts(run, result, {out, events,
  projectId})`; script-owned YAML files go through `codesign.writeYamlArtifact`;
  source/provenance goes through `codesign.registerSource` and
  `codesign.registerCallbackSource`. Do not attempt `require("fs")` — it throws.
- **Shared library:** `experiments-js/lib/devices.js` exports
  `pipelinedDevice`, `divergenceDevice`, `accessPatternDevice`,
  `reuseAmplifierDevice`. `experiments-js/lib/metrics.js` exports
  `goodputMetric`, `tailLatencyMetric`, `idleFractionMetric`, `throughputMetric`.
  Use these. Add new fragments to these files if you need a new device/metric
  (keep them general, documented, deterministic).
- **Reference demo (READ FIRST, MIRROR ITS STRUCTURE):**
  `experiments-js/ch10-pipelining/pipelined-overlap.js` + its `REPORT.md`.
  Mirror the docstring format, the lib usage, the run/analyze/output shape, and
  the report structure.

## The codesign API surface (what you call)

```
codesign.runSpec(name) -> RunSpecBuilder
  .experiment(id) .backend("cpu-sim")
  .topology(t => t.cpu(id,cfg) | .gpu(id,cfg) | .bandwidthDevice(id,cfg)
            | .accelerator(id,cfg) | .nvidiaBlackwell(id,cfg) | .appleMSeries(id,cfg)
            | .disaggregatedMemory(id,cfg) | .jsDevice(id, fn, cfg) | .device(id,type,cfg)
            | .use(fragment))
  .workload(w => w.fixed({count,interarrivalNs}) | .poisson({count,meanInterarrivalNs,seed})
            | .bursty({bursts,burstSize,intraBurstInterarrivalNs,gapNs})
            | .trace({arrivalsNs}) | .openLoop({count,interarrivalNs})
            | .closedLoop({clients,requestsPerClient,thinkNs})
            | .stage(id, {computeUnits, bytesIn?, bytesOut?, supportedDevices?,
                          accessPattern?, stride?, divergenceFactor?, mathCycles?, memoryBytes?}))
  .policy("first_available"|"min_finish_time"|"round_robin"|"prefer_accel_unless_small", cfg?)
  .policyCallback(id, fn)
  .metrics(m => m.latencyP95(id) | .tasksByDevice(id) | .taskTimeByDevice(id)
            | .deviceUtilization(id) | .requestCount(id) | .callback(id, fn))
  .validate() -> {issues[]} ; .toSpec() ; .run({runId}) -> {runId, events[], metrics[]}
// Sweeps are plain JavaScript loops: build/run cases in `for`/`forEach`, then compare.
codesign.compareMetric({sweepId?, cases: [{caseId, runId, values, metrics}]}, metricId, {baselineCase, lowerIsBetter}) -> {rows[], reductions}
codesign.writeArtifacts(run, result, {out, events, startedAt?, projectId?}) -> {paths}
codesign.writeYamlArtifact(type, value, {out, path?}) -> {type,path}
codesign.context() -> {entry,out,events,projectId?,runId?,strict?}
codesign.registerSource(path); codesign.registerCallbackSource(kind,id,source)
codesign.configHash(run) ; codesign.summarize(result) ; codesign.reduceValues(nums)
```

Built-in device formulas:
- `simple_device`:  duration = setupNs + ceil(computeUnits / speed)
- `bandwidth_device`: duration = setupNs + ceil((bytesIn+bytesOut)/bandwidthBytesPerNs) + ceil(computeUnits / speed)
  (transfer + compute SUMMED, single-slot, serial stages)

## Built-in device cost formulas (memorize these)

```
simple_device:    duration = setupNs + ceil(computeUnits / speed)
bandwidth_device: duration = setupNs + ceil((bytesIn+bytesOut)/bw) + ceil(computeUnits/speed)
                   (transfer + compute SUMMED; single-slot; serial stages)
roofline ridge:   arithmetic intensity = computeUnits / (bytesIn+bytesOut);
                  ridge at AI = speed / bandwidthBytesPerNs
```

## Your deliverables (per chapter group)

1. **Create your directory:** `experiments-js/<your-group>/` (e.g.
   `experiments-js/ch05-storage/`). Put a `DESIGN.md` there first.
2. **DESIGN.md (upfront):** For your chapter group, list each experiment you will
   implement: its catalog ID, the book claim, the hypothesis, the device(s)/
   workload/policy/metrics needed, whether it needs a lib jsDevice or built-ins
   suffice, and the expected result. One short section per experiment.
3. **Implement** each experiment as a `.js` file with a FULL DOCSTRING header
   (mirror the demo's docstring: BOOK/CATALOG ID, HYPOTHESIS, WHY CUSTOM DEVICE
   IF ANY, WHAT IT TESTS, HOW IT WORKS, EXPECTED RESULT, USE OF RESULT, RUN,
   ARTIFACTS). Every experiment file MUST be self-documenting via its docstring.
4. **Run** every experiment via `researchctl experiment run <file.js> --out <dir>`.
   Capture the YAML/JSON command output and any script summary artifact.
5. **REPORT.md:** A full report per chapter group: hypothesis, setup, a results
   table, analysis, and a conclusion per experiment, plus an overall summary.
6. **Commit** your work with a clear message when done. Work ONLY under
   `experiments-js/<your-group>/` and (if adding general fragments)
   `experiments-js/lib/`. Do NOT touch ticket docs, the web/ tree, or any other
   experiment group's directory.

## Rules

- Determinism only: no Date.now(), no unseeded Math.random(). Use seeded poisson.
- Use stable experimentId/runId/device-id/stage-id values.
- Write artifacts to `/tmp/researchctl-js-first/<your-group>/<experiment>/` via
  `ctx.out` from `codesign.context()`.
- Validate before running where reasonable (`.validate()`).
- If an experiment needs a device formula the lib doesn't have, ADD it to
  `experiments-js/lib/devices.js` (documented, general) rather than inlining.
- If an experiment is genuinely blocked (needs a feature the runtime cannot
  express, e.g. true multi-slot concurrency with shared closure state across a
  multi-case loop), say so explicitly in DESIGN.md and REPORT.md and implement
  what you can; do not fake results.
- Keep each experiment file runnable on its own via the host.

## Output and artifacts

The CLI prints a command result containing the entry path, output root, runtime
context, and `program/program_manifest.yaml` path. Your script should write
review artifacts with `codesign.writeArtifacts` and `codesign.writeYamlArtifact`.
Generated run artifacts are YAML (`run.yaml`, `run_manifest.yaml`, `events.yaml`).
