# Tasks

## Phase 0: Documentation baseline

- [x] Create RESEARCHCTL-009 ticket workspace
- [x] Capture line-numbered source evidence for the current JS/YAML split
- [x] Write intern-facing hard-cutover design and implementation guide
- [x] Write chronological investigation diary
- [x] Relate key source files and ticket artifacts
- [x] Upload design bundle to reMarkable
- [x] Commit documentation baseline

## Phase 1: In-process JavaScript experiment runner

- [x] Add `pkg/codesign/experimentjs` runner package
- [x] Execute `.js` experiment files with `require("codesign")` and relative `require(...)`
- [x] Provide a narrow runtime context to scripts (`codesign.context()`)
- [x] Reject non-`.js` experiment inputs
- [x] Add fixture tests for simple JS execution and callback-device execution

## Phase 2: CLI hard cutover

- [x] Replace `researchctl experiment run <run-spec.yaml>` with `researchctl experiment run <experiment.js>`
- [x] Remove public `run-sweep` command
- [x] Remove public `scaffold-run` command
- [x] Preserve `import-manifest` only if it reads generated manifests
- [x] Add command tests proving old YAML inputs fail and old commands are absent

## Phase 3: YAML-only artifacts and provenance

- [x] Convert run manifests from `run_manifest.json` to `run_manifest.yaml`
- [x] Convert event traces from `events.jsonl` to `events.yaml`
- [x] Add `program_manifest.yaml` with entry/helper hashes and callback source references
- [x] Add JavaScript APIs: `loadYaml`, `toYaml`, `writeYamlArtifact`, `registerSource`, `registerCallbackSource`
- [x] Update artifact tests and golden files

## Phase 4: Remove sweep/spec compatibility leftovers

- [x] Remove or stop exporting `codesign.sweepSpec`, `runSweep`, and `expandSweep`
- [x] Replace sweep API tests with plain JavaScript loop tests
- [x] Remove user-facing YAML run/sweep readers from CLI flow
- [x] Keep `RunSpec` structs and validation as internal IR

## Phase 5: Docs, examples, and end-to-end validation

- [x] Update codesign user guide and API reference to JS-only authoring
- [x] Update `experiments-js/SHARED-BRIEF.md` for the new CLI and YAML artifact contract
- [x] Update or remove xgoja-jsverbs references that imply it is the primary experiment runner
- [x] Run representative `experiments-js/ch*/` scripts through `researchctl experiment run`
- [x] Run `go test ./...`; the formerly unrelated workbench REPL-session failure is now fixed and the full suite passes
- [x] Update diary, changelog, doc relations, and commit final implementation state

## Phase 6: Existing experiment script migration

- [x] Update shared device helpers to self-register source and callback provenance
- [x] Update shared metric helpers to register source provenance
- [x] Migrate all chapter experiment scripts to use `codesign.context()` for `--out`, `--events`, and `--project-id`
- [x] Preserve old `/tmp/researchctl-js-first/...` output roots as fallback when scripts run outside the new CLI
- [x] Deduplicate repeated callback source refs in `program_manifest.yaml`
- [x] Run all 36 `experiments-js/ch*/*.js` scripts through `researchctl experiment run`
- [x] Run focused Go tests for runner, codesign JS module, and CLI
