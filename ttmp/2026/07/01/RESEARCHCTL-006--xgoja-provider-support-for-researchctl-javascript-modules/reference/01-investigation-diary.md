---
Title: Investigation Diary
Ticket: RESEARCHCTL-006
Status: active
Topics:
    - researchctl
    - go-go-goja
    - xgoja
    - javascript-bindings
    - implementation-guide
DocType: reference
Intent: long-term
Owners: []
RelatedFiles:
    - Path: ../../../../../../../../../../.pi/agent/skills/go-go-goja-module-authoring/SKILL.md
      Note: Updated skill with xgoja provider guidance
    - Path: README.md
      Note: Top-level xgoja provider documentation
    - Path: cmd/researchctl/doc/codesign-js-user-guide.md
      Note: Codesign JS xgoja usage docs
    - Path: cmd/researchctl/doc/researchctl-js-user-guide.md
      Note: Researchctl JS xgoja usage docs
    - Path: examples/xgoja/researchctl-jsverbs/README.md
      Note: xgoja example usage documentation
    - Path: examples/xgoja/researchctl-jsverbs/xgoja.yaml
      Note: xgoja generated host example spec
    - Path: pkg/xgoja/providers/researchctl/doc/doc.go
      Note: Embedded provider help docs
    - Path: pkg/xgoja/providers/researchctl/researchctl.go
      Note: Implemented provider module registration
    - Path: pkg/xgoja/providers/researchctl/researchctl_test.go
      Note: Provider tests for registration and factories
    - Path: ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/design-doc/01-xgoja-provider-support-implementation-guide.md
      Note: Primary implementation guide
    - Path: ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/scripts/01-source-review-commands.sh
      Note: Ticket-local source review script
    - Path: ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/scripts/02-validate-and-upload.sh
      Note: Ticket-local validation and upload script
    - Path: ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/scripts/03-implementation-validation.sh
      Note: Full implementation validation script
    - Path: ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/sources/01-source-map.md
      Note: Evidence source map
ExternalSources: []
Summary: Chronological diary for RESEARCHCTL-006 xgoja provider support planning.
LastUpdated: 2026-07-01T12:39:16.384843705-07:00
WhatFor: Record how the xgoja provider support guide was researched and written.
WhenToUse: Read before implementing or resuming RESEARCHCTL-006.
---




# Diary

## Goal

This diary records the investigation and planning work for packaging the `researchctl` and `codesign` JavaScript modules as xgoja/v2 provider modules.

## Step 1: Update Module Authoring Skill and Create xgoja Provider Ticket

The initial question exposed a gap in the existing module-authoring guidance. The `go-go-goja-module-authoring` skill covered native `modules.NativeModule` adapters well, but it only mentioned xgoja once and did not explain the modern xgoja/v2 provider workflow. I updated the skill first so future module work starts with the correct distinction: native module registration is necessary, but generated xgoja binaries need provider packages.

I then created RESEARCHCTL-006 and wrote a detailed implementation guide for a new intern. The guide maps the current researchctl modules, the safe project-loader boundary, xgoja provider APIs, provider implementation patterns, proposed package layout, API sketches, decision records, implementation phases, and validation strategy.

### Prompt Context

**User prompt (verbatim):** "ok, update the skill (indicating where to find the docs, etc...), then create a new docmgr ticket about implementing xgoja support, and Create  a detailed analysis / design / implementation guide that is for a new intern, explaining all the parts of the system needed to understand what it is, with prose paragraphs and bullet point sand pseudocode and diagrams and api references and file references. It should be very clear and technical. Store in the ticket and the nupload to remarkable."

**Assistant interpretation:** Update the local go-go-goja module authoring skill with xgoja/v2 provider guidance, then create a ticket and write a comprehensive design/implementation guide for adding xgoja provider support for the researchctl JavaScript modules, store it in docmgr, and upload it to reMarkable.

**Inferred user intent:** The user wants the implementation plan to be teachable and executable by a new intern, and wants the deliverable available both in the repo ticket workspace and on reMarkable.

**Commit (code):** N/A — documentation and skill update only at this step.

### What I did

- Updated `/home/manuel/.pi/agent/skills/go-go-goja-module-authoring/SKILL.md` with:
  - xgoja/v2 provider packaging criteria,
  - authoritative `xgoja help ...` topics to read,
  - key local xgoja provider API source files,
  - a minimal provider package pattern,
  - a minimal `xgoja.yaml` pattern,
  - provider test expectations,
  - validation commands.
- Ran `xgoja help --all` and reviewed the available xgoja topics.
- Created ticket `RESEARCHCTL-006` titled `xgoja provider support for researchctl JavaScript modules`.
- Added the primary design doc:
  - `ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/design-doc/01-xgoja-provider-support-implementation-guide.md`
- Added the source map:
  - `ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/sources/01-source-map.md`
- Added ticket-local scripts:
  - `scripts/01-source-review-commands.sh`
  - `scripts/02-validate-and-upload.sh`
- Rewrote `tasks.md` into phased implementation tasks.

### Why

- The existing native modules are not enough for xgoja-generated binaries. xgoja/v2 uses provider packages and `runtime.modules` selections.
- The implementation guide needs to explain the distinction between safe project loading and explicit workbench execution so `codesign` does not accidentally become available in project file loading.
- A new intern needs more than a task list; they need an architecture map, evidence, pseudocode, API references, decision records, and validation commands.

### What worked

- `xgoja help --all` confirmed the installed xgoja has current v2 docs for providers, runtime modules, sources, commands, artifacts, and provider runtime config.
- Existing researchctl code already has clean native-module adapters for both modules.
- Existing go-go-goja provider examples (`providers/core` and goja-text's provider) provide a near-copyable pattern for provider implementation.

### What didn't work

- The first attempt to run a shell snippet with `printf '--- ...'` failed because Bash treated the leading `--` in the format string as an option. I reran it with `printf '%s\n' '--- ...'`.

### What I learned

- The `go-go-goja-module-authoring` skill was not fully obsolete, but it predated or under-documented the current xgoja/v2 provider workflow.
- The provider package likely needs provider-local help docs or a shared non-`cmd` docs package; importing `cmd/researchctl/doc` from `pkg/xgoja/providers/researchctl` would be the wrong dependency direction.
- xgoja's provider API separates runtime module descriptors from command sets and help sources. The first researchctl provider can stay simple and expose only modules plus a help source.

### What was tricky to build

- The design needed to be clear about two module exposure models that coexist:
  - project loading uses `engine.MiddlewareOnly("researchctl")` and should remain side-effect safe;
  - xgoja-generated workbench binaries may explicitly expose both `researchctl` and `codesign`.
- The guide also needed to avoid over-designing provider runtime config. The current modules do not need host services or setup config, so the first provider should not implement capability interfaces prematurely.

### What warrants a second pair of eyes

- Confirm the exact xgoja artifact type for generated TypeScript declarations before implementing the example `xgoja.yaml`.
- Review whether provider-local docs should duplicate the four existing help docs or whether the repo should first move runtime API docs into a shared `pkg/doc` package.
- Review the proposed provider package ID `researchctl` before external users depend on it.

### What should be done in the future

- Implement the provider package and xgoja example according to the guide.
- Add `xgoja doctor` and `xgoja gen-dts` validation to CI if the xgoja binary is available in the CI environment.

### Code review instructions

- Start with the updated skill file:
  - `/home/manuel/.pi/agent/skills/go-go-goja-module-authoring/SKILL.md`
- Then read the primary guide:
  - `ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/design-doc/01-xgoja-provider-support-implementation-guide.md`
- Then inspect the source map and tasks.
- Validate the ticket with:
  - `docmgr doctor --ticket RESEARCHCTL-006 --stale-after 30`

### Technical details

Key commands used:

```bash
rg -n "xgoja|provider|Provider|host-capability" /home/manuel/.pi/agent/skills/go-go-goja-module-authoring/SKILL.md
xgoja help --all
xgoja help user-guide
xgoja help xgoja-v2-reference
xgoja help provider-runtime-config-and-host-services
docmgr ticket create-ticket --ticket RESEARCHCTL-006 --title "xgoja provider support for researchctl JavaScript modules" --topics researchctl,go-go-goja,xgoja,javascript-bindings,implementation-guide
docmgr doc add --ticket RESEARCHCTL-006 --doc-type design-doc --title "xgoja Provider Support Implementation Guide"
docmgr doc add --ticket RESEARCHCTL-006 --doc-type reference --title "Investigation Diary"
```

## Step 2: Validate and Upload the xgoja Provider Guide

After writing the guide and source map, I validated the ticket with docmgr and uploaded the documentation bundle to reMarkable. The upload bundle includes the implementation guide, source map, task checklist, and investigation diary so the reader can understand both the proposed implementation and the evidence trail behind it.

The first doctor run found a vocabulary warning for the new `xgoja` topic. I added `xgoja` to the ticket vocabulary and reran doctor successfully before uploading.

### Prompt Context

**User prompt (verbatim):** (same as Step 1)

**Assistant interpretation:** Complete ticket validation and deliver the finished guide to reMarkable.

**Inferred user intent:** The user wants the guide available on the device after docmgr validation passes.

**Commit (code):** N/A — documentation delivery step.

### What I did

- Added the missing vocabulary topic:
  - `docmgr vocab add --category topics --slug xgoja --description "xgoja generated goja runtime provider and binary tooling"`
- Reran:
  - `docmgr doctor --ticket RESEARCHCTL-006 --stale-after 30`
- Uploaded a reMarkable bundle containing:
  - design doc,
  - source map,
  - tasks,
  - investigation diary.

### Why

- The ticket should pass docmgr hygiene before being treated as a handoff deliverable.
- The reMarkable bundle gives the implementation guide a portable review format with a table of contents.

### What worked

- `docmgr doctor --ticket RESEARCHCTL-006 --stale-after 30` passed after adding the `xgoja` vocabulary topic.
- Upload succeeded with:
  - `OK: uploaded RESEARCHCTL-006 xgoja Provider Support Guide.pdf -> /ai/2026/07/01/RESEARCHCTL-006`

### What didn't work

- Initial doctor reported:
  - `unknown_topics — unknown topics: [xgoja]`
- I fixed it by adding `xgoja` to the docmgr topics vocabulary.

### What I learned

- The repository vocabulary did not yet include xgoja even though earlier design docs mentioned xgoja patterns. Future xgoja work can now use the topic without warnings.

### What was tricky to build

- The upload itself was straightforward. The main hygiene detail was resolving vocabulary before upload so the ticket bundle represents a clean docmgr state.

### What warrants a second pair of eyes

- Confirm the reMarkable bundle ordering is ideal for review: design guide first, source map second, tasks third, diary last.

### What should be done in the future

- Upload an implementation update after the provider package and xgoja example are actually built.

### Code review instructions

- Validate with `docmgr doctor --ticket RESEARCHCTL-006 --stale-after 30`.
- Review the uploaded bundle path `/ai/2026/07/01/RESEARCHCTL-006` if needed.

### Technical details

Upload command:

```bash
remarquee upload bundle \
  ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/design-doc/01-xgoja-provider-support-implementation-guide.md \
  ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/sources/01-source-map.md \
  ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/tasks.md \
  ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/reference/01-investigation-diary.md \
  --name "RESEARCHCTL-006 xgoja Provider Support Guide" \
  --remote-dir "/ai/2026/07/01/RESEARCHCTL-006" \
  --toc-depth 2 \
  --non-interactive
```

## Step 3: Implement Provider Package Foundation

This step implemented the first concrete xgoja provider package for the two JavaScript modules. The provider follows the go-go-goja core-provider and goja-text patterns: it blank-imports the native modules, resolves them from the global module registry, converts them into `providerapi.Module` descriptors, preserves TypeScript descriptors, and registers a provider-owned help source.

The provider is intentionally configuration-free. Both modules already accept runtime options through JavaScript calls, and no host services are required to construct their CommonJS loaders.

### Prompt Context

**User prompt (verbatim):** "go ahead, add tasks, implement it task by task, commit at appropriate intervals, keep a detailed diary"

**Assistant interpretation:** Start implementing RESEARCHCTL-006 according to the guide, update tasks as phases complete, commit focused chunks, and keep the ticket diary detailed.

**Inferred user intent:** The user wants execution, not only design: provider code, examples, validation, and documentation should land in reviewable commits.

**Commit (code):** ad3bbcb590365e630eccb4f88bde6afd0040e396 — "Implement xgoja provider package"

### What I did

- Added `pkg/xgoja/providers/researchctl`.
- Added provider docs package `pkg/xgoja/providers/researchctl/doc`.
- Copied the four JavaScript API help pages into the provider docs package for embedding:
  - `researchctl-js-user-guide.md`
  - `researchctl-js-api-reference.md`
  - `codesign-js-user-guide.md`
  - `codesign-js-api-reference.md`
- Implemented `Register(registry *providerapi.ProviderRegistry) error` with `PackageID = "researchctl"`.
- Blank-imported both native module packages so their `init()` registrations run.
- Wrapped `researchctl` and `codesign` native modules as `providerapi.Module` entries.
- Preserved TypeScript descriptors from `modules.TypeScriptDeclarer`.
- Registered `providerapi.HelpSource{Name: "runtime-api"}`.
- Added provider tests for package registration, module resolution, descriptions, TypeScript descriptors, module factories, and embedded help docs.
- Marked completed Phase 1, Phase 2, and provider-test tasks in `tasks.md`.

### Why

- xgoja-generated binaries need provider modules; global `modules.Register` alone is insufficient because generated apps select provider packages and runtime modules from `xgoja.yaml`.
- The provider should be small and boring first, so the generated-binary integration has a stable foundation before adding examples and CLI validation.

### What worked

- Focused validation passed:
  - `GOWORK=off go test ./pkg/xgoja/providers/researchctl ./pkg/gojamodules/... -count=1`
- Logcopter generation/check passed:
  - `make logcopter-generate`
  - `make logcopter-check`

### What didn't work

- N/A

### What I learned

- The existing native modules already expose all data xgoja needs for a first provider: module name, documentation string, loader, and TypeScript descriptor.
- Provider-local help docs are the least risky first step because `pkg/xgoja/providers/researchctl` should not import command-package docs from `cmd/researchctl/doc`.

### What was tricky to build

- The dependency direction for documentation needed care. Importing `cmd/researchctl/doc` from a provider package would make a reusable `pkg` package depend on `cmd`, so the provider embeds its own docs for now.
- The module factory test intentionally checks factory availability instead of duplicating all runtime behavior, because the gojamodule tests already exercise `require(...)` and runtime execution in depth.

### What warrants a second pair of eyes

- Review the provider package ID `researchctl` before external users depend on it.
- Review whether provider-local help docs should remain copied or move to a shared non-`cmd` documentation package later.

### What should be done in the future

- Add the xgoja example spec and validate it with `xgoja doctor`.
- Add README/help updates showing how to select this provider in generated binaries.

### Code review instructions

- Start with `pkg/xgoja/providers/researchctl/researchctl.go`.
- Then review `pkg/xgoja/providers/researchctl/researchctl_test.go`.
- Then inspect `pkg/xgoja/providers/researchctl/doc` for embedded help docs.
- Validate with:
  - `GOWORK=off go test ./pkg/xgoja/providers/researchctl ./pkg/gojamodules/... -count=1`
  - `make logcopter-check`

### Technical details

The provider follows this pattern:

```go
mod := modules.GetModule(name)
entries = append(entries, providerapi.Module{
    Name: mod.Name(),
    DefaultAs: mod.Name(),
    Description: mod.Doc(),
    TypeScript: nativeModuleTypeScript(mod),
    NewModuleFactory: func(providerapi.ModuleSetupContext) (require.ModuleLoader, error) {
        return mod.Loader, nil
    },
})
```

## Step 4: Add xgoja Example Spec and User-Facing Docs

This step added the generated-host example that proves the provider can be selected by xgoja/v2. The example config selects the new `researchctl` provider, exposes both runtime modules, scans the existing executable jsverbs examples, includes provider help docs as a help source, and declares both binary and TypeScript declaration artifacts.

I also updated the README and JavaScript user guides so users can find the xgoja path from the normal project documentation. The normal safety boundary is still emphasized: the generated host is an explicit workbench runtime, while project `.js` loading remains restricted to `require("researchctl")`.

### Prompt Context

**User prompt (verbatim):** (same as Step 3)

**Assistant interpretation:** Continue implementing RESEARCHCTL-006 task by task after the provider package foundation.

**Inferred user intent:** The user wants a complete provider integration, including a working xgoja spec and user-facing instructions.

**Commit (code):** 69206559c62458efc0a4e81296784d5523fcb930 — "Add xgoja researchctl jsverbs example"

### What I did

- Added `examples/xgoja/researchctl-jsverbs/xgoja.yaml`.
- Added `examples/xgoja/researchctl-jsverbs/README.md`.
- Configured the xgoja spec with:
  - provider `researchctl`,
  - local `module.replace: ../../..`,
  - runtime modules `researchctl` and `codesign`,
  - jsverbs source `../../jsverbs`,
  - provider help source `runtime-api`,
  - built-in `run`, `repl`, and `jsverbs` commands,
  - `binary` and `dts` artifacts.
- Updated `README.md` to describe xgoja, jsverbs, and plugins together.
- Updated `examples/jsverbs/README.md` to point at the generated xgoja host example.
- Updated `cmd/researchctl/doc/researchctl-js-user-guide.md` with an xgoja workbench section.
- Updated `cmd/researchctl/doc/codesign-js-user-guide.md` with xgoja generated-host commands.
- Re-copied the updated user guides into the provider-local help docs.
- Added `scripts/03-implementation-validation.sh` for the full implementation validation sequence.

### Why

- Provider code is only half of xgoja support. Users need a concrete `xgoja.yaml` that shows how to select the provider, runtime modules, sources, commands, and artifacts.
- The example also gives future CI a stable target for `xgoja doctor`, `gen-dts`, and optional build validation.

### What worked

- `xgoja doctor -f examples/xgoja/researchctl-jsverbs/xgoja.yaml` passed and reported explicit replacement of the local researchctl module.
- `xgoja gen-dts -f examples/xgoja/researchctl-jsverbs/xgoja.yaml --out /tmp/researchctl-jsverbs.d.ts` passed and emitted declarations for both `codesign` and `researchctl`.
- `xgoja build -f examples/xgoja/researchctl-jsverbs/xgoja.yaml` passed and produced `dist/researchctl-jsverbs`.
- Generated binary smoke commands passed:
  - `./dist/researchctl-jsverbs verbs research validate-fixture-project`
  - `./dist/researchctl-jsverbs verbs codesign run-canonical`

### What didn't work

- N/A

### What I learned

- The correct xgoja declaration artifact type is `type: dts`; this was confirmed from existing xgoja examples and by running `xgoja gen-dts` successfully.
- Provider help sources are accepted in `sources` using `from.provider.provider` and `from.provider.source`, matching the provider-shipped help docs example.

### What was tricky to build

- The example spec needs `module.replace: ../../..` because it lives under `examples/xgoja/researchctl-jsverbs` and should resolve the local checkout rather than a released module.
- The generated binary writes to `dist/researchctl-jsverbs` at the repository root based on the artifact output path. That output is ignored by git and should not be committed.

### What warrants a second pair of eyes

- Review whether the binary artifact should list the help source under `sources`. The doctor accepts it, but generated help behavior should be manually checked if provider help is critical in the generated binary.
- Review whether the example should include `eval` as well as `run`, `repl`, and `jsverbs`.

### What should be done in the future

- Consider adding the xgoja `doctor` and `gen-dts` checks to CI if the xgoja binary is available there.

### Code review instructions

- Start with `examples/xgoja/researchctl-jsverbs/xgoja.yaml`.
- Then read `examples/xgoja/researchctl-jsverbs/README.md`.
- Then inspect the README and Glazed help doc changes.
- Validate with:
  - `xgoja doctor -f examples/xgoja/researchctl-jsverbs/xgoja.yaml`
  - `xgoja gen-dts -f examples/xgoja/researchctl-jsverbs/xgoja.yaml --out /tmp/researchctl-jsverbs.d.ts`
  - `xgoja build -f examples/xgoja/researchctl-jsverbs/xgoja.yaml`

### Technical details

Successful smoke output included:

```text
./dist/researchctl-jsverbs verbs research validate-fixture-project
issueCount=0 ok=true

./dist/researchctl-jsverbs verbs codesign run-canonical
latencyP95=115100 eventCount=502 accelTasks=87 cpuTasks=13
```

## Step 5: Tighten Provider Factory Test and Run Full Validation

This step tightened the provider test to do more than check for a non-nil loader. The test now creates a Goja runtime, registers the provider-created CommonJS loaders, calls `require("researchctl")` and `require("codesign")`, and verifies representative exports from both modules.

After that, I reran the full validation script for the implemented provider and generated-host example. The script covers focused provider/gojamodule tests, all repository tests, logcopter, lint, xgoja doctor, xgoja TypeScript declaration generation, xgoja build, generated-binary smoke commands, and docmgr doctor.

### Prompt Context

**User prompt (verbatim):** "continue"

**Assistant interpretation:** Continue from the implemented xgoja provider/example work, finish remaining validation/bookkeeping, and prepare the work for final delivery.

**Inferred user intent:** The user wants the implementation carried forward to a completed, validated state without stopping at the earlier partial commits.

**Commit (code):** cd5b8835c97287590f58825d57adcd37b947c225 — "Test xgoja provider module factories"

### What I did

- Updated `pkg/xgoja/providers/researchctl/researchctl_test.go` so provider module factories are registered in a Goja `require.Registry` and loaded via `require(...)`.
- Avoided importing the full xgoja `app` runtime package in the provider test because that pulled many additional indirect dependencies into `go.mod`/`go.sum`.
- Reverted unintended `go.mod`/`go.sum` changes caused by the attempted heavier test shape.
- Ran the full implementation validation script:
  - `./ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/scripts/03-implementation-validation.sh`
- Marked final validation tasks complete in `tasks.md`.

### Why

- A non-nil loader proves the factory returns something, but not that xgoja-style registration will actually make modules available to JavaScript. Registering the factory loaders in Goja's CommonJS registry gives a stronger test without duplicating xgoja app internals.
- Keeping `go.mod` stable matters because this provider package should stay lightweight and should not force command/runtime-application dependencies into the researchctl module solely for tests.

### What worked

- Focused provider test passed:
  - `GOWORK=off go test ./pkg/xgoja/providers/researchctl -count=1`
- Full validation script passed:
  - `GOWORK=off go test ./pkg/xgoja/providers/researchctl ./pkg/gojamodules/... -count=1`
  - `GOWORK=off go test ./... -count=1`
  - `make logcopter-check`
  - `make lint`
  - `xgoja doctor -f examples/xgoja/researchctl-jsverbs/xgoja.yaml`
  - `xgoja gen-dts -f examples/xgoja/researchctl-jsverbs/xgoja.yaml --out /tmp/researchctl-jsverbs.d.ts`
  - `xgoja build -f examples/xgoja/researchctl-jsverbs/xgoja.yaml`
  - `./dist/researchctl-jsverbs verbs research validate-fixture-project`
  - `./dist/researchctl-jsverbs verbs codesign run-canonical`
  - `docmgr doctor --ticket RESEARCHCTL-006 --stale-after 30`

### What didn't work

- The first attempt imported `github.com/go-go-golems/go-go-goja/pkg/xgoja/app` in the provider test and used `NewRuntimeFactory`. `GOWORK=off go test ./pkg/xgoja/providers/researchctl -count=1` failed with:

```text
go: updates to go.mod needed; to update it:
	go mod tidy
```

- Running `GOWORK=off go mod tidy` showed many extra indirect dependencies that were not appropriate for this small provider test, including xgoja app/runtime transitive dependencies. I replaced the test with a direct Goja `require.Registry` check and reverted the `go.mod`/`go.sum` changes.

### What I learned

- The provider factory can be validated directly at the CommonJS loader boundary: create the loader from `NewModuleFactory`, register it under the selected alias, enable `require`, and run JS that imports the module.
- This is a good middle ground between a shallow factory nil-check and a heavyweight generated-runtime test.

### What was tricky to build

- The tricky part was choosing the correct test boundary. Using xgoja's app runtime factory would be closest to generated runtime behavior, but it changes module dependency hygiene. The direct Goja registry test still exercises the provider-owned factory output and the actual `require(...)` path while keeping dependencies stable.

### What warrants a second pair of eyes

- Review whether the direct Goja registry test is sufficient, or whether a heavier app-runtime integration test should live in a separate package/build tag later.
- Review the generated binary artifact path (`dist/researchctl-jsverbs`) and ensure it remains ignored.

### What should be done in the future

- If xgoja exposes a lighter test helper for provider runtime plans, consider switching to that helper.

### Code review instructions

- Review `pkg/xgoja/providers/researchctl/researchctl_test.go`, especially `TestProviderModuleFactoriesLoadThroughGojaRequire`.
- Confirm `go.mod` and `go.sum` did not change.
- Validate with the implementation script:
  - `./ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/scripts/03-implementation-validation.sh`

### Technical details

The final test registers provider-created loaders directly:

```go
loader, err := mod.NewModuleFactory(providerapi.ModuleSetupContext{Context: context.Background(), Name: name, As: name})
requireRegistry.RegisterNativeModule(name, loader)
requireRegistry.Enable(vm)
_, err = vm.RunString(`const researchctl = require("researchctl"); const codesign = require("codesign");`)
```

## Step 6: Upload Final Implementation Bundle

This step delivered the completed RESEARCHCTL-006 implementation notes to reMarkable. I bundled the design guide, source map, investigation diary, tasks, and changelog so the uploaded PDF captures both the original plan and the final implementation/validation trail.

The upload used the standard dry-run-first workflow. After the real upload, I listed the remote folder to verify that the final implementation bundle is present alongside the earlier design guide.

### Prompt Context

**User prompt (verbatim):** (same as Step 5)

**Assistant interpretation:** Complete the remaining delivery/bookkeeping after implementation and validation.

**Inferred user intent:** The user wants the finished work packaged and reviewable outside the git repository as well as committed in the codebase.

**Commit (code):** d98a2c7496d281066951ca53a01da7752860dea5 — "Docs: record RESEARCHCTL-006 final delivery"

### What I did

- Ran a dry-run bundle upload for the RESEARCHCTL-006 docs.
- Uploaded `RESEARCHCTL-006 xgoja Provider Support Implementation.pdf` to `/ai/2026/07/01/RESEARCHCTL-006`.
- Verified the reMarkable remote folder listing.
- Marked the final upload task complete in `tasks.md`.

### Why

- The implementation changed code, examples, tests, and docs; the uploaded bundle keeps the design rationale, source evidence, diary, validation commands, and changelog together for review.

### What worked

- Dry-run succeeded and listed all intended source documents.
- Upload succeeded:
  - `OK: uploaded RESEARCHCTL-006 xgoja Provider Support Implementation.pdf -> /ai/2026/07/01/RESEARCHCTL-006`
- Verification listing showed:
  - `RESEARCHCTL-006 xgoja Provider Support Guide`
  - `RESEARCHCTL-006 xgoja Provider Support Implementation`

### What didn't work

- N/A

### What I learned

- The implementation bundle is distinct from the earlier guide upload, which makes it clear which PDF is the pre-implementation design and which one includes the final validation diary and changelog.

### What was tricky to build

- The upload itself was straightforward; the main care point was including both planning and execution documents so the PDF is self-contained.

### What warrants a second pair of eyes

- Confirm whether the earlier design-only PDF should remain in the folder or be superseded operationally by the implementation bundle.

### What should be done in the future

- N/A

### Code review instructions

- Open the reMarkable folder `/ai/2026/07/01/RESEARCHCTL-006` and use `RESEARCHCTL-006 xgoja Provider Support Implementation` for final review.
- Cross-check the uploaded bundle against the latest git commits if reviewing implementation details.

### Technical details

Upload commands used:

```bash
remarquee upload bundle --dry-run ... \
  --name "RESEARCHCTL-006 xgoja Provider Support Implementation" \
  --remote-dir "/ai/2026/07/01/RESEARCHCTL-006" \
  --toc-depth 2

remarquee upload bundle ... \
  --name "RESEARCHCTL-006 xgoja Provider Support Implementation" \
  --remote-dir "/ai/2026/07/01/RESEARCHCTL-006" \
  --toc-depth 2

remarquee cloud ls /ai/2026/07/01/RESEARCHCTL-006 --long --non-interactive
```
