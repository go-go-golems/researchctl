# researchctl jsverbs examples

This directory contains executable JavaScript verbs for the trusted project-graph API exposed as `require("researchctl")`.

Codesign lifecycle verbs were removed. Codesign JavaScript now authors descriptors only; execute descriptors through Researchctl laboratory/plan commands and analyze immutable runs through `researchctl analysis`.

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

## Validation

The researchctl test suite scans this directory and invokes representative verbs through go-go-goja. Run:

```bash
GOWORK=off go test ./pkg/gojamodules/... -count=1
```
