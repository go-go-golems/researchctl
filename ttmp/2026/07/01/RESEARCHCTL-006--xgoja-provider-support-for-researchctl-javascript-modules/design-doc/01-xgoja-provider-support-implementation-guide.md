---
Title: xgoja Provider Support Implementation Guide
Ticket: RESEARCHCTL-006
Status: active
Topics:
    - researchctl
    - go-go-goja
    - xgoja
    - javascript-bindings
    - implementation-guide
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ../../../../../../../../../../code/wesen/go-go-golems/goja-text/pkg/xgoja/providers/text/text.go
      Note: External provider pattern with HelpSource
    - Path: ../../../../../../../go-go-goja/pkg/xgoja/providerapi/module.go
      Note: xgoja provider module contract
    - Path: ../../../../../../../go-go-goja/pkg/xgoja/providerapi/provider_registry.go
      Note: xgoja provider package registry contract
    - Path: ../../../../../../../go-go-goja/pkg/xgoja/providers/core/core.go
      Note: Minimal native module provider pattern
    - Path: pkg/gojamodules/codesign/module.go
      Note: Existing codesign NativeModule and TypeScriptDeclarer implementation
    - Path: pkg/gojamodules/researchctl/module.go
      Note: Existing researchctl NativeModule and TypeScriptDeclarer implementation
    - Path: pkg/research/projectio/load.go
      Note: Current safe project JavaScript loader boundary
ExternalSources: []
Summary: Design and implementation guide for packaging researchctl and codesign JavaScript modules as an xgoja/v2 provider package.
LastUpdated: 2026-07-01T12:39:16.384843705-07:00
WhatFor: Guide a new intern through implementing xgoja provider support for the researchctl JavaScript modules.
WhenToUse: Read before adding pkg/xgoja/providers/researchctl or xgoja example specs.
---


# xgoja Provider Support Implementation Guide

## Executive summary

`researchctl` now has two go-go-goja native JavaScript modules:

1. `require("researchctl")` builds trusted research project graphs.
2. `require("codesign")` runs explicit CPU/GPU codesign simulations, sweeps, comparisons, callbacks, and artifact-writing workflows.

Both modules are implemented as `modules.NativeModule` adapters and are registered with `modules.Register`. That is enough for direct Go runtimes that import the packages. It is not enough for xgoja-generated binaries. xgoja/v2 does not scan arbitrary Go packages for global module registrations; it builds generated applications from a declarative `xgoja.yaml` that selects provider packages, provider-owned runtime modules, sources, commands, and artifacts.

RESEARCHCTL-006 should add a provider package, most likely `pkg/xgoja/providers/researchctl`, that exposes both native modules to xgoja as selectable runtime modules. The provider should also carry TypeScript declarations and provider help docs so generated workbench binaries can expose `researchctl`, `codesign`, `run`, `repl`, and `jsverbs` commands with documentation and editor support.

This is a packaging and runtime-integration task. It should not change the core safety boundary: project loading remains restricted to `require("researchctl")`; xgoja-generated workbench binaries may explicitly select both `researchctl` and `codesign` because they are execution contexts, not passive project loaders.

## Problem statement and scope

### The user problem

A user can currently use the modules in repository-owned Go tests and curated runtime factories, but they cannot easily generate a standalone xgoja binary that includes the modules. The executable jsverbs examples added in RESEARCHCTL-003 require a host that imports the researchctl module packages and whitelists both modules. The repository README can show examples, but a user still needs to write the host by hand.

xgoja solves that problem for other go-go-golems modules by compiling generated binaries from `xgoja.yaml`. The missing piece is the provider package that tells xgoja:

- which Go package registers the researchctl modules,
- which runtime modules exist,
- which aliases they should use in JavaScript,
- which TypeScript descriptors should be emitted,
- which help/source assets belong with the provider.

### In scope

RESEARCHCTL-006 should cover:

- provider package implementation for `researchctl` and `codesign` runtime modules;
- provider tests for registration, module resolution, TypeScript descriptors, and loader factories;
- xgoja example spec selecting both modules and the existing jsverbs examples;
- documentation for generated-binary usage;
- updated module-authoring skill instructions so future module work includes xgoja/v2 provider packaging when appropriate.

### Out of scope

Do not implement these in this ticket unless a later requirement changes the scope:

- changing project `.js` loading to expose `codesign`;
- moving core `researchctl validate/apply/render` commands into jsverbs;
- adding project-local executable plugin runtime;
- adding host-service-backed providers for databases, HTTP, auth, or filesystem access;
- changing the JavaScript APIs implemented in RESEARCHCTL-003.

## Current-state architecture

### Native module layer already exists

The `researchctl` JavaScript module is implemented in `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/researchctl/module.go`. It declares module name `researchctl`, implements `modules.NativeModule`, implements `modules.TypeScriptDeclarer`, wires exports, and registers itself globally:

- `module.go:17` asserts `modules.NativeModule`.
- `module.go:18` asserts `modules.TypeScriptDeclarer`.
- `module.go:39-45` exports `project`, `fromSpec`, and `validate`.
- `module.go:47` calls `modules.Register(&module{})`.

The `codesign` JavaScript module is implemented in `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/codesign/module.go`. It follows the same adapter pattern:

- `module.go:15` asserts `modules.NativeModule`.
- `module.go:16` asserts `modules.TypeScriptDeclarer`.
- `module.go:25-40` exports `runSpec`, `sweepSpec`, `expandSweep`, `runSweep`, `compareMetric`, `reduceValues`, `validateRun`, `toSpec`, `run`, `manifest`, `writeArtifacts`, `configHash`, and `summarize`.
- `module.go:43` calls `modules.Register(&module{})`.

These modules can be used by any Go process that imports their packages before constructing a go-go-goja runtime. They are not currently packaged as provider modules for xgoja.

### Project loading has a deliberate safety boundary

Project loading uses `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/projectio/load.go`. The key runtime setup is:

- `load.go:35-39` creates a go-go-goja runtime factory and calls `UseModuleMiddleware(engine.MiddlewareOnly("researchctl"))`.
- `load.go:53-75` executes the trusted project file and extracts either a plain spec or a builder with `toSpec()`.

This boundary is intentional. Project files are graph definitions. They should not run simulations, write artifacts, or reach broader host capabilities during load. xgoja support must preserve that boundary by making `codesign` available only in generated binaries that explicitly select it.

### There is no current xgoja provider package

A repository scan found no `pkg/xgoja/...` files under `researchctl`. That means no provider package currently calls `providerapi.ProviderRegistry.Package`, no module descriptors exist for xgoja, and no example `xgoja.yaml` selects the researchctl modules.

### xgoja/v2 provider architecture

xgoja/v2 uses a provider registry. Providers are Go packages that contribute entries such as runtime modules, help sources, jsverb sources, command-set providers, and package capabilities.

The important APIs are in go-go-goja:

- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providerapi/module.go:13-23` defines `ModuleSetupContext`. This is passed to the provider module when xgoja creates a CommonJS loader for one selected runtime module instance.
- `providerapi/module.go:41-50` defines `providerapi.Module`. The fields we need are `Name`, `DefaultAs`, `Description`, `TypeScript`, and `NewModuleFactory`.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providerapi/provider_registry.go:31-60` registers a provider package and validates entries.
- `provider_registry.go:63-72` resolves modules by provider package ID and module name.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providerapi/help.go:9-20` defines `providerapi.HelpSource`, which can carry Glazed markdown docs into generated binaries.

The xgoja help system is authoritative for the current v2 spec. Run these before implementing:

```bash
xgoja help --all
xgoja help user-guide
xgoja help xgoja-v2-reference
xgoja help provider-runtime-config-and-host-services
xgoja help migrating-xgoja-provider-engine-api
```

The xgoja user guide describes the key `xgoja.yaml` sections:

- `providers`: Go packages and registration functions.
- `runtime.modules`: provider-owned CommonJS modules selected into `require(...)`.
- `sources`: jsverbs, help, assets, and script source sets.
- `commands`: built-in commands such as `builtin.run`, `builtin.repl`, `builtin.jsverbs`, or provider command sets.
- `artifacts`: generated binaries, declaration files, and embedded outputs.

## Reference implementation patterns

### Pattern 1: go-go-goja core provider

The core provider in `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providers/core/core.go` wraps already-registered native modules as xgoja provider modules.

Important evidence:

- `core.go:35-44` loops over module names, calls `modules.GetModule`, appends provider entries, and registers the provider package.
- `core.go:47-56` maps `modules.NativeModule` to `providerapi.Module`.
- `core.go:59-65` preserves TypeScript descriptors when a module implements `modules.TypeScriptDeclarer`.

This is the closest pattern for `researchctl`. The researchctl provider can be mostly identical because both existing modules are simple native module adapters with TypeScript declarations.

### Pattern 2: goja-text external provider with help source

The goja-text provider in `/home/manuel/code/wesen/go-go-golems/goja-text/pkg/xgoja/providers/text/text.go` demonstrates an external package provider.

Important evidence:

- `text.go:10-13` blank-imports module packages so their `init()` registrations run.
- `text.go:27-42` registers modules and appends a `providerapi.HelpSource`.
- `text.go:45-63` uses the same native-module wrapper and TypeScript preservation helpers as the core provider.

This pattern matters because `researchctl` should likely include provider-owned help docs. Users of generated workbench binaries need API help without knowing about the source repository.

## Proposed architecture

### Package layout

Implement the provider under `pkg/xgoja/providers/researchctl`:

```text
pkg/xgoja/providers/researchctl/
  doc.go
  researchctl.go
  researchctl_test.go
  doc/
    doc.go
    researchctl-js-user-guide.md
    researchctl-js-api-reference.md
    codesign-js-user-guide.md
    codesign-js-api-reference.md
```

The provider package should be importable by xgoja generated code:

```go
import "github.com/go-go-golems/researchctl/pkg/xgoja/providers/researchctl"
```

The provider-owned help docs may initially copy or curate the four Glazed help pages from `cmd/researchctl/doc`. Avoid importing `cmd/researchctl/doc` from `pkg/xgoja/providers/researchctl`: packages under `cmd` are command-facing and should not become a library dependency. A future cleanup may move shared docs into `pkg/doc`, but the provider should not depend on a `cmd` package.

### Runtime module selection model

A generated workbench binary should be able to choose either one or both modules:

```yaml
runtime:
  modules:
    - provider: researchctl
      name: researchctl
      as: researchctl
    - provider: researchctl
      name: codesign
      as: codesign
```

This makes module exposure explicit. A generated binary that only wants project graph construction can select only `researchctl`. A workbench binary that runs experiments can select both.

### Safety model

There are two runtime categories:

```mermaid
flowchart TD
    ProjectJS[Trusted project .js file] --> Loader[projectio.LoadProjectJS]
    Loader --> SafeRuntime[go-go-goja runtime with only researchctl]
    SafeRuntime --> GraphSpec[ResearchProjectSpec]

    XGojaSpec[xgoja.yaml] --> XGojaBuild[xgoja generated binary]
    XGojaBuild --> WorkbenchRuntime[explicit runtime modules]
    WorkbenchRuntime --> ResearchModule[require researchctl]
    WorkbenchRuntime --> CodesignModule[require codesign]
    CodesignModule --> Sim[simulations sweeps artifacts]
```

The project loader remains safe because its module middleware is hard-coded to `researchctl`. The xgoja-generated binary is an explicit execution environment because the user selected `codesign` in `runtime.modules`.

### Provider data flow

```mermaid
sequenceDiagram
    participant Spec as xgoja.yaml
    participant Gen as xgoja planner/generator
    participant Prov as pkg/xgoja/providers/researchctl
    participant Reg as providerapi.ProviderRegistry
    participant RT as generated runtime
    participant JS as JavaScript

    Spec->>Gen: providers + runtime.modules
    Gen->>Prov: import package and call Register
    Prov->>Reg: Package("researchctl", Module(...), HelpSource(...))
    Gen->>Reg: ResolveModule("researchctl", "codesign")
    RT->>Prov: NewModuleFactory(ModuleSetupContext)
    Prov-->>RT: require.ModuleLoader
    JS->>RT: require("codesign")
    RT-->>JS: module exports
```

## API sketch

### Provider package

```go
package researchctl

import (
    "fmt"

    "github.com/dop251/goja_nodejs/require"
    "github.com/go-go-golems/go-go-goja/modules"
    "github.com/go-go-golems/go-go-goja/pkg/tsgen/spec"
    "github.com/go-go-golems/go-go-goja/pkg/xgoja/providerapi"
    _ "github.com/go-go-golems/researchctl/pkg/gojamodules/codesign"
    _ "github.com/go-go-golems/researchctl/pkg/gojamodules/researchctl"
    helpdoc "github.com/go-go-golems/researchctl/pkg/xgoja/providers/researchctl/doc"
)

const PackageID = "researchctl"

var moduleNames = []string{
    "researchctl",
    "codesign",
}

func Register(registry *providerapi.ProviderRegistry) error {
    entries := make([]providerapi.Entry, 0, len(moduleNames)+1)
    for _, name := range moduleNames {
        mod := modules.GetModule(name)
        if mod == nil {
            return fmt.Errorf("researchctl module %q is not registered", name)
        }
        entries = append(entries, nativeModuleEntry(mod))
    }
    entries = append(entries, providerapi.HelpSource{
        Name:        "runtime-api",
        Description: "researchctl and codesign JavaScript API help pages",
        FS:          helpdoc.FS(),
        Root:        ".",
    })
    return registry.Package(PackageID, entries...)
}

func nativeModuleEntry(mod modules.NativeModule) providerapi.Module {
    return providerapi.Module{
        Name:        mod.Name(),
        DefaultAs:   mod.Name(),
        Description: mod.Doc(),
        TypeScript:  nativeModuleTypeScript(mod),
        NewModuleFactory: func(providerapi.ModuleSetupContext) (require.ModuleLoader, error) {
            return mod.Loader, nil
        },
    }
}

func nativeModuleTypeScript(mod modules.NativeModule) *spec.Module {
    declarer, ok := mod.(modules.TypeScriptDeclarer)
    if !ok {
        return nil
    }
    return declarer.TypeScriptModule()
}
```

This provider has no runtime config at first. It should not implement `XGojaConfigSectionCapability` unless future modules need provider setup values before `require(...)` is available.

### Provider help doc package

```go
package doc

import "embed"

//go:embed *.md
var docFS embed.FS

func FS() embed.FS { return docFS }
```

The initial markdown files can be copied from the existing CLI docs, but the provider docs should be reviewed for xgoja context. They should explicitly say that generated binaries select modules through `runtime.modules`.

### xgoja example spec

Add `examples/xgoja/researchctl-jsverbs/xgoja.yaml`:

```yaml
schema: xgoja/v2
name: researchctl-jsverbs

app:
  name: researchctl-jsverbs
  envPrefix: RESEARCHCTL_JSVERBS

go:
  module: xgoja.generated/researchctl-jsverbs
  version: "1.26"

workspace:
  mode: auto

providers:
  - id: researchctl
    import: github.com/go-go-golems/researchctl/pkg/xgoja/providers/researchctl
    register: Register

runtime:
  modules:
    - provider: researchctl
      name: researchctl
      as: researchctl
    - provider: researchctl
      name: codesign
      as: codesign

sources:
  - id: examples
    kind: jsverbs
    from:
      dir: ../../jsverbs
  - id: researchctl-runtime-help
    kind: help
    provider: researchctl
    source: runtime-api

commands:
  - id: run
    type: builtin.run
    name: run
  - id: repl
    type: builtin.repl
    name: repl
  - id: verbs
    type: builtin.jsverbs
    name: verbs
    sources: [examples]

artifacts:
  - id: binary
    type: binary
    output: dist/researchctl-jsverbs
  - id: dts
    type: declarations
    output: dist/researchctl-jsverbs.d.ts
```

The exact declaration artifact type should be checked against `xgoja help xgoja-v2-reference` and the current local `xgoja` implementation before committing. If the artifact type name differs, adjust the example to the supported spelling.

### Example generated usage

After implementation, the intended user flow should be:

```bash
xgoja doctor -f examples/xgoja/researchctl-jsverbs/xgoja.yaml
xgoja gen-dts -f examples/xgoja/researchctl-jsverbs/xgoja.yaml --out /tmp/researchctl-xgoja.d.ts
xgoja build -f examples/xgoja/researchctl-jsverbs/xgoja.yaml
./examples/xgoja/researchctl-jsverbs/dist/researchctl-jsverbs verbs list
./examples/xgoja/researchctl-jsverbs/dist/researchctl-jsverbs verbs codesign run-canonical
./examples/xgoja/researchctl-jsverbs/dist/researchctl-jsverbs repl
```

## Implementation phases

### Phase 1: Add provider package

Create `pkg/xgoja/providers/researchctl`. Start with the simple core-provider pattern, not a configurable provider. The provider should:

1. blank-import both goja module packages;
2. define `PackageID = "researchctl"`;
3. list module names `researchctl` and `codesign`;
4. call `modules.GetModule` for each name;
5. wrap each module as `providerapi.Module`;
6. preserve TypeScript descriptors;
7. return `registry.Package(PackageID, entries...)`.

Pseudocode:

```go
for _, name := range []string{"researchctl", "codesign"} {
    mod := modules.GetModule(name)
    if mod == nil {
        return fmt.Errorf("researchctl module %q is not registered", name)
    }
    entries = append(entries, nativeModuleEntry(mod))
}
return registry.Package(PackageID, entries...)
```

### Phase 2: Add help docs as provider source

Decide where the provider help docs live. Recommended first implementation:

- create `pkg/xgoja/providers/researchctl/doc`;
- copy or curate the four API docs:
  - `researchctl-js-user-guide.md`,
  - `researchctl-js-api-reference.md`,
  - `codesign-js-user-guide.md`,
  - `codesign-js-api-reference.md`;
- add `doc.FS()`;
- register a `providerapi.HelpSource` called `runtime-api`.

Avoid importing `cmd/researchctl/doc` from `pkg`. If duplication becomes painful, move shared docs to `pkg/doc/runtimeapi` later and make both `cmd/researchctl/doc` and the xgoja provider import that shared package.

### Phase 3: Add provider tests

Add `pkg/xgoja/providers/researchctl/researchctl_test.go`.

Test 1: registration and descriptors.

```go
func TestRegisterResearchctlProvider(t *testing.T) {
    registry := providerapi.NewProviderRegistry()
    require.NoError(t, Register(registry))

    pkg := registry.Packages()
    assert.Equal(t, PackageID, pkg[0].ID)

    for _, name := range []string{"researchctl", "codesign"} {
        mod, ok := registry.ResolveModule(PackageID, name)
        require.True(t, ok)
        assert.NotEmpty(t, mod.Description)
        assert.NotNil(t, mod.TypeScript)
    }

    _, ok := registry.ResolveHelpSource(PackageID, "runtime-api")
    assert.True(t, ok)
}
```

Use standard library assertions if this repository does not use `testify`.

Test 2: loader factories.

```go
func TestProviderModuleFactories(t *testing.T) {
    registry := providerapi.NewProviderRegistry()
    _ = Register(registry)

    for _, moduleName := range []string{"researchctl", "codesign"} {
        mod, _ := registry.ResolveModule(PackageID, moduleName)
        loader, err := mod.NewModuleFactory(providerapi.ModuleSetupContext{
            Context: context.Background(),
            Name: moduleName,
            As: moduleName,
        })
        require.NoError(t, err)
        require.NotNil(t, loader)
    }
}
```

If xgoja exposes a convenient runtime factory around provider module descriptors, add a stronger require smoke test. Otherwise the existing gojamodule integration tests already cover `require(...)` behavior, and provider tests should focus on provider registration and factory availability.

### Phase 4: Add xgoja example

Create:

```text
examples/xgoja/researchctl-jsverbs/
  README.md
  xgoja.yaml
```

The README should explain:

- why this example exists;
- how it differs from the generic go-go-goja `cmd/jsverbs-example` host;
- which modules are exposed;
- how to run `doctor`, `gen-dts`, `build`, and jsverbs commands;
- where generated artifacts go;
- why `codesign` is selected only in this explicit workbench binary.

### Phase 5: Documentation updates

Update:

- `README.md` with a short xgoja provider section;
- `cmd/researchctl/doc/codesign-js-user-guide.md` and `researchctl-js-user-guide.md` with xgoja generated-binary usage;
- `examples/jsverbs/README.md` to point users at the xgoja example once it exists;
- the module-authoring skill if more xgoja-specific lessons are learned during implementation.

### Phase 6: Validation

Run:

```bash
GOWORK=off go test ./pkg/xgoja/providers/researchctl ./pkg/gojamodules/... -count=1
GOWORK=off go test ./... -count=1
make logcopter-check
make lint
xgoja doctor -f examples/xgoja/researchctl-jsverbs/xgoja.yaml
xgoja gen-dts -f examples/xgoja/researchctl-jsverbs/xgoja.yaml --out /tmp/researchctl-xgoja.d.ts
```

Run `xgoja build` if build time and local module replacement constraints allow it:

```bash
xgoja build -f examples/xgoja/researchctl-jsverbs/xgoja.yaml
```

## Decision records

### Decision: Provide one provider package for both modules

- **Context:** `researchctl` and `codesign` are separate CommonJS modules with different safety profiles, but they are part of one Go repository and one generated-workbench use case.
- **Options considered:** one provider package per module; one provider package containing both modules; only expose `researchctl` and leave `codesign` hand-wired.
- **Decision:** Create one provider package, `pkg/xgoja/providers/researchctl`, with two selectable runtime modules: `researchctl` and `codesign`.
- **Rationale:** xgoja users can still select modules independently in `runtime.modules`, while implementation and documentation remain centralized.
- **Consequences:** The provider package must document the safety difference clearly. Tests must verify both descriptors. A generated project-loader binary can select only `researchctl`; a workbench binary can select both.
- **Status:** proposed.

### Decision: Keep project loading separate from xgoja workbench runtimes

- **Context:** `codesign` can execute simulations and write artifacts. Project `.js` loading should stay a graph-construction step.
- **Options considered:** expose both modules in project loading; keep only `researchctl` in project loading; add a project-file flag that enables `codesign`.
- **Decision:** Keep project loading restricted to `researchctl`. xgoja-generated binaries may expose `codesign` only when explicitly selected.
- **Rationale:** This preserves the RESEARCHCTL-003 safety boundary and avoids surprise side effects when validating or rendering a project file.
- **Consequences:** Some users need an xgoja workbench or CLI command for simulations instead of running simulations during graph load. Documentation must show the correct workflow.
- **Status:** proposed.

### Decision: Start without provider runtime config

- **Context:** xgoja providers can expose public Glazed config sections, internal xgoja config sections, and host services. The two researchctl modules currently do not require setup config.
- **Options considered:** implement config capabilities now; start with plain module descriptors; design a future config schema for artifact roots and safe modes.
- **Decision:** Start with plain module descriptors and no provider capabilities.
- **Rationale:** The current modules are already configured through JavaScript options (`writeArtifacts({ out })`, `runSweep({ out })`) and do not need host services.
- **Consequences:** The provider is small and easy to validate. Future work can add provider capabilities if generated hosts need global artifact roots, profile selection, or policy injection.
- **Status:** proposed.

### Decision: Use provider-local help docs first

- **Context:** Existing Glazed help docs live under `cmd/researchctl/doc`, but provider packages should not import command packages.
- **Options considered:** import `cmd/researchctl/doc`; duplicate/curate provider-local docs; move docs to a shared `pkg/doc` package now.
- **Decision:** Use provider-local docs in `pkg/xgoja/providers/researchctl/doc` for the first provider implementation.
- **Rationale:** It avoids `pkg` depending on `cmd` and keeps xgoja provider docs explicitly framed for generated binaries.
- **Consequences:** Some content may duplicate CLI docs until a later shared-doc refactor. Reviewers must check docs do not drift from actual APIs.
- **Status:** proposed.

## Testing strategy

### Unit-level provider tests

Provider tests should run quickly and not invoke the xgoja binary:

- `Register` succeeds.
- `registry.Packages()` contains exactly the provider package.
- `ResolveModule("researchctl", "researchctl")` succeeds.
- `ResolveModule("researchctl", "codesign")` succeeds.
- both modules have non-empty descriptions.
- both modules have TypeScript descriptors.
- `ResolveHelpSource("researchctl", "runtime-api")` succeeds after help docs are added.

### Runtime-level tests

Native module runtime tests already exist under `pkg/gojamodules`. Do not duplicate all of them in provider tests. Add only one smoke path if the provider factory can be used directly in a runtime setup.

Suggested smoke scripts:

```javascript
const researchctl = require("researchctl");
const p = researchctl.project("provider smoke").goal("works", g => g.id("G"));
JSON.stringify(p.toSpec());
```

```javascript
const codesign = require("codesign");
const run = codesign.runSpec("provider smoke")
  .experiment("EXP")
  .backend("cpu-sim")
  .topology(t => t.cpu("cpu0"))
  .workload(w => w.fixed({ count: 1, interarrivalNs: 0 }).stage("s", { computeUnits: 1, supportedDevices: ["cpu0"] }))
  .policy("first_available")
  .metrics(m => m.requestCount());
run.run({ runId: "provider-smoke" }).metrics[0].value;
```

### xgoja CLI validation

The example spec should be validated by xgoja itself:

```bash
xgoja doctor -f examples/xgoja/researchctl-jsverbs/xgoja.yaml
```

If xgoja and local module resolution are stable in CI, add:

```bash
xgoja gen-dts -f examples/xgoja/researchctl-jsverbs/xgoja.yaml --out /tmp/researchctl-xgoja.d.ts
```

Only add `xgoja build` to CI if build time and network/module-cache behavior are acceptable.

## Risks, alternatives, and open questions

### Risk: xgoja artifact schema spelling may differ

The example `artifacts` block should be checked against the installed xgoja version. The design uses an illustrative `type: declarations`; the implementation must verify the exact supported declaration artifact type with `xgoja help xgoja-v2-reference` or existing examples.

### Risk: help docs drift

If provider-local docs duplicate command docs, they can drift. Keep the initial provider docs short and xgoja-specific, or schedule a follow-up refactor to move shared runtime API docs into `pkg/doc`.

### Risk: generated binary imports local module incorrectly

xgoja generated workspaces need to resolve `github.com/go-go-golems/researchctl`. The example should use `workspace.mode: auto` first. If local workspace resolution fails, document the required `workspace` setting or `go.work` behavior.

### Alternative: add a dedicated `researchctl verbs` command instead

A `researchctl verbs` command could host the jsverbs examples directly. That would be useful, but it would not solve generated xgoja binary packaging, TypeScript declaration generation, or provider docs. It can be a future convenience after the provider exists.

### Alternative: split providers

Separate providers (`researchctl-project` and `researchctl-codesign`) would make the safety boundary obvious at the package level. The downside is more boilerplate and less convenient generated workbench specs. One provider with independently selectable modules is the better first implementation.

## Intern implementation checklist

1. Read this design and `sources/01-source-map.md`.
2. Run `xgoja help --all`, then read `user-guide`, `xgoja-v2-reference`, and `provider-runtime-config-and-host-services`.
3. Implement `pkg/xgoja/providers/researchctl` by copying the core provider pattern and replacing module names.
4. Add provider-local help docs or a minimal provider help source.
5. Add provider tests.
6. Add `examples/xgoja/researchctl-jsverbs/xgoja.yaml` and README.
7. Validate with Go tests and `xgoja doctor`.
8. Update README/help docs.
9. Update docmgr diary, changelog, and tasks.
10. Commit provider code and docs separately if the diff is large.

## References

- `sources/01-source-map.md` — evidence map for this design.
- `/home/manuel/.pi/agent/skills/go-go-goja-module-authoring/SKILL.md` — updated module-authoring workflow with xgoja/v2 provider guidance.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/researchctl/module.go` — existing project graph module.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/codesign/module.go` — existing codesign module.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/projectio/load.go` — current safe project loader boundary.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providerapi/module.go` — provider module contract.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providerapi/provider_registry.go` — provider registry contract.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providers/core/core.go` — minimal native-module provider pattern.
- `/home/manuel/code/wesen/go-go-golems/goja-text/pkg/xgoja/providers/text/text.go` — external provider with help source pattern.
- `xgoja help user-guide` — xgoja/v2 user guide.
- `xgoja help xgoja-v2-reference` — xgoja/v2 schema reference.
- `xgoja help provider-runtime-config-and-host-services` — provider config and host-service design reference.
