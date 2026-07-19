# Changelog

## 2026-07-01

- Initial workspace created


## 2026-07-01

Created intern-facing design guide for implementing go-go-goja bindings for codesign, including JS API, TypeScript contract, runtime boundaries, source map, diary, and validation plan.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/design-doc/01-codesign-go-go-goja-bindings-implementation-guide.md — Primary design and implementation guide
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/sources/01-source-map.md — Source provenance map for documents and prototypes


## 2026-07-01

Uploaded RESEARCHCTL-003 guide bundle to reMarkable at /ai/2026/07/01/RESEARCHCTL-003 as RESEARCHCTL-003 Codesign Goja Bindings Guide.pdf.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/design-doc/01-codesign-go-go-goja-bindings-implementation-guide.md — Uploaded primary guide


## 2026-07-01

Corrected the codesign goja binding design to preserve the original createResearch().app(...) fluent API as the primary JavaScript surface.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/design-doc/01-codesign-go-go-goja-bindings-implementation-guide.md — Updated API design and decision record


## 2026-07-01

Added revised no-compatibility composable fluent builder grammar with examples, centered on runSpec(name), scoped lambdas, and use(fragment).

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/design-doc/02-composable-fluent-builder-api-examples.md — Revised API target and examples


## 2026-07-01

Integrated requested codesign API extensions into the composable builder design: workload generators, sweeps, comparison metrics, device families, JS callbacks, artifacts, and lifecycle updates.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/design-doc/02-composable-fluent-builder-api-examples.md — Integrated extension section and examples
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/design-doc/03-requested-codesign-api-extensions.md — Raw requested extension list integrated into the design


## 2026-07-01

Expanded RESEARCHCTL-003 tasks into detailed implementation phases for the codesign go-go-goja module, workload registry, sweeps, comparison metrics, device families, JS callbacks, and lifecycle integration.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/tasks.md — Detailed implementation tracking checklist


## 2026-07-01

Added retroactive ticket-local scripts for RESEARCHCTL-003 source review, docmgr bookkeeping/upload, and Phase 1 implementation validation provenance.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/02-source-review-commands.sh — Source review command provenance
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/05-phase1-validation.sh — Reusable Phase 1 validation script


## 2026-07-01

Implemented Phase 1 codesign go-go-goja module with fluent runSpec builder, service functions, TypeScript declarations, artifacts integration, and runtime tests.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/codesign/builders.go — Composable fluent builder API
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/codesign/module.go — New native module entrypoint
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/codesign/module_test.go — Runtime integration coverage


## 2026-07-01

Phase 1 codesign goja module committed as 29f2d71628d346f11fb8a4d2e2a07f8756bd1bcb.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/codesign/module.go — Phase 1 commit entrypoint
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/codesign/module_test.go — Phase 1 validation tests


## 2026-07-01

Completed Phases 2-7: workload registry, sweeps, comparison metrics, device families, JavaScript callbacks, docs, examples, and final validation.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/README.md — Lifecycle documentation
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/codesign/sweeps/sweeps.go — Sweep execution
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/codesign/workloads/workloads.go — Workload generators
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/codesign/callbacks.go — Callback bridge


## 2026-07-01

Remaining RESEARCHCTL-003 phases committed as e625ff0eb5384fbfd85ad15494d0ffd88e4b2c2d after full validation.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/codesign/module.go — Final codesign module exports
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/reference/01-investigation-diary.md — Final implementation diary


## 2026-07-01

Added Glazed help user guides and API references for both JavaScript APIs: researchctl module and codesign module.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/doc/codesign-js-api-reference.md — Codesign JS API reference
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/doc/codesign-js-user-guide.md — Codesign JS user guide
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/doc/researchctl-js-api-reference.md — Researchctl JS API reference
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/doc/researchctl-js-user-guide.md — Researchctl JS user guide


## 2026-07-01

Added exhaustive executable jsverbs examples for the researchctl and codesign JavaScript APIs, with scan and runtime invocation tests.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/examples/jsverbs/codesign.js — Codesign JS examples
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/examples/jsverbs/research.js — Researchctl JS examples
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/researchctl/jsverbs_test.go — Executable example validation


## 2026-07-01

Added intern guide (doc 04): synthesizes the implemented JS/Go APIs into an onboarding doc explaining the simulator execution model, device cost formulas, workload/policy/metric registries, sweep+comparison layer, the JS callback bridge for novel cost formulas, and a sequenced first-pass experiment plan. States honestly which RESEARCHCTL-003 wants are implemented vs stub. Verified worked-example sweep runs and shows the roofline regime flip.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/codesign/devices/devices.go — Documents the two built-in cost formulas and their single-slot/serial limits


## 2026-07-01

Added verification scripts (12-14) and diary Steps 10-11: captured the intern-guide research retroactively as reproducible scripts (end-to-end smoke, roofline sweep, capability audit), fixed a go.mod walk-up path bug and a gofmt-spacing grep bug, recorded the implemented-vs-stub audit findings.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide/scripts/14-assess-implemented-capabilities.sh — Repeatable source-grep audit of registered device/policy/metric/workload types

