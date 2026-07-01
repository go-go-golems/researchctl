---
Title: Source map for codesign go-go-goja bindings
Ticket: RESEARCHCTL-003
Status: active
Topics:
    - researchctl
    - cpu-gpu-codesign
    - go-go-goja
    - javascript-bindings
DocType: source
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: Source files and prototypes used to design the codesign native module bindings.
---

# Source map for codesign go-go-goja bindings

This source map records the documents, prototypes, and Go implementation files used to design the `require("codesign")` go-go-goja native module.

## Original zip / UI prototypes

Original extracted bundle root:

```text
ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle/
```

Relevant files:

- `00-readme.md` — describes the two interactive IDEs and the combined codesign/researchctl workflow.
- `01-codesign-bench-ide/codesign-bench.html` — simulator IDE UX prototype: editable plugins/scripts/streams and timeline/metric/chart outputs.
- `01-codesign-bench-ide/core.js` — JavaScript simulator kernel reference.
- `01-codesign-bench-ide/plugins-*.js` — device, policy, metric plugin examples.
- `02-researchctl-bench-ide/researchctl-bench.html` — research graph IDE UX prototype: graph, validate, check-done, status, apply, render.
- `02-researchctl-bench-ide/builders.js` — JavaScript-facing researchctl grammar prototype.
- `02-researchctl-bench-ide/engine.js` — JavaScript reference graph engine.
- `03-combined-codesign-researchctl/lib/codesign-bridge.js` — reference bridge that converts run results into persisted manifest data.
- `03-combined-codesign-researchctl/runs/exp-001-two-device.run.js` — reference run script for the two-device break-even scenario.
- `03-combined-codesign-researchctl/projects/offload-breakeven.project.js` — reference project consuming persisted metrics.

## Current Go implementation

- `pkg/codesign/spec/types.go` — `CodesignRun` input schema, strict decoders, validation.
- `pkg/codesign/events/events.go` — event stream model and reducer helpers.
- `pkg/codesign/registry/types.go` — device, policy, metric interfaces and factory registry.
- `pkg/codesign/devices/devices.go` — `simple_device` and `bandwidth_device` built-ins.
- `pkg/codesign/policies/policies.go` — built-in scheduling policies.
- `pkg/codesign/metrics/metrics.go` — built-in event reducers.
- `pkg/codesign/builtin/builtin.go` — default registry assembly.
- `pkg/codesign/simulator/simulator.go` — deterministic `cpu-sim` interpreter.
- `pkg/codesign/artifacts/manifest.go` — manifest and artifact writer.
- `pkg/research/experimentrun/bridge.go` — manifest-to-research patch planner.
- `cmd/researchctl/cmds/experiment.go` — CLI workflow for scaffold/run/import.

## Existing go-go-goja binding patterns

- `pkg/gojamodules/researchctl/module.go` — existing `require("researchctl")` module registration, TypeScript declaration, loader, and conversion pattern.
- `pkg/gojamodules/researchctl/builders.go` — fluent JS builder pattern for research graph specs.
- `pkg/research/projectio/load.go` — restricted project-file runtime using `engine.MiddlewareOnly("researchctl")`.
- `go-go-goja/pkg/replapi/app.go` — persistent REPL application facade.
- `go-go-goja/pkg/replhttp/handler.go` — JSON HTTP API for sessions/evaluation.
- `go-go-goja/pkg/replsession/types.go` — DTO contract used by REPL/web UI responses.

## Design conclusion

The new module should expose the current Go codesign runtime to JavaScript as `require("codesign")`. It should not port the old browser simulator kernel. The old IDEs and scripts define the desired workflow and UI shape, while the Go packages are now the execution source of truth.
