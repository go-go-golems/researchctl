---
Title: xgoja Provider Source Map
Ticket: RESEARCHCTL-006
Status: active
Topics:
    - researchctl
    - go-go-goja
    - xgoja
    - javascript-bindings
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: Evidence map for designing xgoja provider support for the researchctl and codesign JavaScript modules.
LastUpdated: 2026-07-01T12:39:16.384843705-07:00
WhatFor: Provide source anchors for the RESEARCHCTL-006 design guide.
WhenToUse: Read before implementing the xgoja provider package.
---

# xgoja Provider Source Map

## Local researchctl module evidence

- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/researchctl/module.go:17` implements `modules.NativeModule`; line 18 implements `modules.TypeScriptDeclarer`; line 47 registers with `modules.Register`.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/researchctl/module.go:39` wires exports `project`, `fromSpec`, and `validate`.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/codesign/module.go:15` implements `modules.NativeModule`; line 16 implements `modules.TypeScriptDeclarer`; line 43 registers with `modules.Register`.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/codesign/module.go:25` wires the side-effectful runtime exports such as `runSpec`, `sweepSpec`, `runSweep`, `writeArtifacts`, and `summarize`.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/projectio/load.go:35` creates the JavaScript project-loader runtime; line 38 restricts it to `engine.MiddlewareOnly("researchctl")`.
- There is currently no `pkg/xgoja/...` provider package in `researchctl`; `find pkg -path '*xgoja*' -type f` returned no files.

## xgoja provider API evidence

- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providerapi/module.go:13` defines `ModuleSetupContext`, including selected module name, alias, config, host services, runtime owner, and closer registration.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providerapi/module.go:41` defines `providerapi.Module`; line 50 is the `NewModuleFactory` loader factory.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providerapi/provider_registry.go:31` registers provider packages; line 63 resolves modules by provider package ID and module name.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providerapi/help.go:9` defines `HelpSource` for provider-owned Glazed help docs.

## Provider implementation patterns

- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providers/core/core.go:35` loops over module names, loads registered native modules, and registers provider modules.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providers/core/core.go:47` converts a `modules.NativeModule` into a `providerapi.Module` with description, TypeScript descriptor, and loader factory.
- `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja/pkg/xgoja/providers/core/core_test.go:9` tests provider registration and module resolution.
- `/home/manuel/code/wesen/go-go-golems/goja-text/pkg/xgoja/providers/text/text.go:27` is an external-provider example; line 36 appends a `providerapi.HelpSource`.

## xgoja help topics to read

Run these commands before implementing:

```bash
xgoja help --all
xgoja help user-guide
xgoja help xgoja-v2-reference
xgoja help provider-runtime-config-and-host-services
xgoja help migrating-xgoja-provider-engine-api
```

Important concepts from those topics:

- `schema: xgoja/v2` is the native configuration schema.
- `providers` selects Go packages and registration functions.
- `runtime.modules` selects provider-owned runtime modules and aliases them into `require(...)`.
- `sources` describes jsverbs/help/assets/script source sets.
- `commands` selects built-in commands such as `builtin.run`, `builtin.repl`, and `builtin.jsverbs` or provider command sets.
- `artifacts` declares generated outputs such as binaries and TypeScript declaration files.
