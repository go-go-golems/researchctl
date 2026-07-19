# researchctl jsverbs examples

This directory contains executable JavaScript verbs that mirror the Glazed help pages for both native modules:

- `research.js` exercises the trusted project-graph API exposed as `require("researchctl")`.
- `codesign.js` exercises the explicit workbench/runtime API exposed as `require("codesign")`.

A host must import the researchctl Go modules and expose the matching go-go-goja native modules. The repository tests do this directly with `engine.MiddlewareOnly("researchctl", "codesign")`.

For a generated host instead of a hand-written one, use `examples/xgoja/researchctl-jsverbs`. That xgoja/v2 example selects the repository provider, exposes both runtime modules, scans this directory as a jsverbs source set, and builds a standalone `researchctl-jsverbs` binary.

## Research graph examples

These verbs match `researchctl-js-user-guide` and `researchctl-js-api-reference`:

```bash
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs list
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs research build-minimal-project
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs research validate-fixture-project
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs research render-status-summary
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs research build-fragmented-project
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs research build-lifecycle-project
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs research build-report-and-rules-project
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs research validate-broken-project
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs research wrap-plain-spec-with-from-spec
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs research summarize-research-api-surface
```

## Codesign runtime examples

These verbs match `codesign-js-user-guide` and `codesign-js-api-reference`:

```bash
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs codesign build-run-spec
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs codesign validate-run-spec
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs codesign run-canonical
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs codesign summarize-canonical
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs codesign build-workload-variants
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs codesign expand-speed-sweep
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs codesign run-speed-sweep --out /tmp/researchctl-jsverbs-sweeps
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs codesign compare-speed-sweep
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs codesign device-family-run
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs codesign callback-run
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs codesign build-manifest-only
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs codesign write-canonical-artifacts --out /tmp/researchctl-jsverbs-runs
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs codesign summarize-codesign-api-surface
```

The two writing examples default to `artifacts/jsverbs/...` if no `--out` flag is supplied. Prefer a temporary output directory while experimenting.

## Validation

The researchctl test suite scans this directory and invokes representative verbs through go-go-goja. Run:

```bash
GOWORK=off go test ./pkg/gojamodules/... -count=1
```
