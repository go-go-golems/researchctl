# researchctl jsverbs examples

These JavaScript verbs exercise the same trusted `require("researchctl")` module used by `.js` project files.

Smoke examples once a jsverbs host is available:

```bash
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs list
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs research build-minimal-project
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs research validate-fixture-project
GOWORK=off go run ../go-go-goja/cmd/jsverbs-example --dir ./examples/jsverbs research render-status-summary
```
