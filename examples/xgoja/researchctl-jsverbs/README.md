# researchctl xgoja jsverbs example

This example shows how to generate a standalone xgoja binary that exposes the repository's two JavaScript modules:

- `require("researchctl")` for trusted research project graph construction.
- `require("codesign")` for explicit workbench/runtime simulation, plain-loop comparisons, callbacks, YAML helpers, and artifact writing.

The example also scans `examples/jsverbs`, so the generated binary can run executable examples. The primary product runner for experiments is now `researchctl experiment run <experiment.js>`; this generated host remains useful for REPL/jsverbs exploration.

## Validate the spec

```bash
xgoja doctor -f examples/xgoja/researchctl-jsverbs/xgoja.yaml
```

The provider entry uses `module.replace: ../../..` so the generated workspace resolves the local researchctl checkout instead of a released module version.

## Generate TypeScript declarations

```bash
xgoja gen-dts \
  -f examples/xgoja/researchctl-jsverbs/xgoja.yaml \
  --out /tmp/researchctl-jsverbs.d.ts
```

The declarations include both runtime modules because both are selected under `runtime.modules`.

## Build and run

```bash
xgoja build -f examples/xgoja/researchctl-jsverbs/xgoja.yaml
./examples/xgoja/researchctl-jsverbs/dist/researchctl-jsverbs verbs list
./examples/xgoja/researchctl-jsverbs/dist/researchctl-jsverbs verbs research validate-fixture-project
./examples/xgoja/researchctl-jsverbs/dist/researchctl-jsverbs verbs codesign run-canonical
```

Use a temporary output directory for artifact-writing examples:

```bash
./examples/xgoja/researchctl-jsverbs/dist/researchctl-jsverbs \
  verbs codesign write-canonical-artifacts \
  --out /tmp/researchctl-jsverbs-runs
```

## Safety boundary

This generated binary is an explicit workbench runtime. It selects both modules on purpose. The normal `researchctl` project loader still exposes only `require("researchctl")` when it loads `.js` project files, so project validation/rendering does not run simulations or write artifacts by surprise.
