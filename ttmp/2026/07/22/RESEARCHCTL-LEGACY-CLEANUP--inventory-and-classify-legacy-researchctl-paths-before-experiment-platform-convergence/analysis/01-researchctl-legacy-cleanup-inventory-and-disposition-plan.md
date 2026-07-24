---
Title: Researchctl legacy cleanup inventory and disposition plan
Ticket: RESEARCHCTL-LEGACY-CLEANUP
Status: active
Topics:
    - researchctl
    - architecture
    - refactor
    - implementation-guide
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://cmd/researchctl/cmds/experiment.go
      Note: |-
        Contains authoritative codesign run plus removable manifest-import command
        Retired manifest command removed; canonical experiment commands remain
    - Path: repo://pkg/gojamodules/codesign/api.go
      Note: Deferred direct execution API
    - Path: repo://pkg/lab/runtime.go
      Note: |-
        Canonical generic execution boundary to retain
        Canonical generic execution boundary retained
    - Path: repo://pkg/workbench/server/workbench.go
      Note: |-
        Second manifest-import-plan surface
        Retired manifest-plan route removed; active Workbench routes remain
ExternalSources: []
Summary: Evidence-backed classification of Researchctl code to retain, remove immediately, or remove after experiment-plan replacement work.
LastUpdated: 2026-07-22T23:45:00-04:00
WhatFor: Review cleanup boundaries before deleting legacy manifest import and direct codesign execution surfaces.
WhenToUse: Read with the convergence umbrella and before starting RESEARCHCTL-EXPERIMENT-PLANS.
---




# Researchctl legacy cleanup inventory and disposition plan

## Executive summary

Researchctl's generic core is coherent and should remain intact: the research graph, domain-neutral laboratory, immutable SQLite custody, external process runner, artifact verification, generic run import, and pure project JavaScript authoring. The cleanup problem is concentrated in CPU/GPU codesign prototype surfaces that predate authoritative laboratory execution.

One cluster is safe to remove immediately: the dry-run-only `experiment import-manifest` command, its `pkg/research/experimentrun` graph-patch bridge, and the matching Workbench endpoint. The repository README explicitly describes this command as an older prototype cleanup path, and current authoritative execution already links laboratory runs to project experiments transactionally.

A larger direct codesign API cannot be removed yet. `RunSpecBuilder.run()`, `codesign.run`, YAML artifact helpers, comparison/sweep packages, and dozens of scripts still execute simulations outside laboratory custody. These should be frozen and removed after `RESEARCHCTL-EXPERIMENT-PLANS` can express cases, factors, replicates, scheduling, analysis, and publication.

The approved immediate tranche was implemented in commit `2384a949cca75368e3ae4dd279da622311faabf5`; deferred paths remain protected by their named replacement gates.

## Program navigation

- Umbrella: `EXPERIMENT-PLATFORM-CONVERGENCE`.
- Cleanup siblings: `SCRAPER-LEGACY-CLEANUP` and `RAG-EVAL-LEGACY-CLEANUP`.
- Replacement owner: `RESEARCHCTL-EXPERIMENT-PLANS`.
- Integration successor: `EXPERIMENT-PLATFORM-SCRAPER-RUNNER`.
- Analysis successor: `RESEARCHCTL-EXPERIMENT-ANALYSIS`.

The umbrella and Researchctl tickets are under this repository's `ttmp/2026/07/22/`. Scraper and RAG cleanup documents live in the sibling repositories' corresponding dated ticket directories.

## Method

The audit inspected command registration, package imports, legacy markers, Workbench routes, JS examples, codesign APIs, package sizes, and the complete Go test suite. Classification uses three categories:

- **Retain canonical**: already matches the target architecture.
- **Remove immediately**: has an authoritative replacement and no required production role.
- **Remove later**: active behavior remains, but a named ticket supplies the replacement and deletion gate.

Baseline command:

```bash
cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl
GOWORK=off go test ./... -count=1
```

Result: all packages passed before cleanup.

## Current command topology

`cmd/researchctl/cmds/root.go:28-36` registers project validation/export/status, laboratory commands, apply/check/render, experiment commands, and the Workbench server. `cmd/researchctl/cmds/experiment.go:19-24` currently exposes four subcommands:

```text
experiment run             codesign-specific authoritative laboratory execution
experiment execute-spec    generic external-domain laboratory execution
experiment import-manifest older dry-run graph-patch preview
experiment import-run      generic immutable run import
```

The generic target should retain `execute-spec` and `import-run` as low-level primitives while adding generic plan execution above them. The codesign-specific `run` remains until plans can load domain-authored specifications.

## Retain as canonical

### Research project graph

Retain `pkg/research/spec`, `graph`, `validate`, `projectio`, `filesystem`, `rules`, and `render`. These packages model hypotheses, evidence, decisions, reports, and safe project materialization. They do not duplicate laboratory execution.

### Domain-neutral laboratory

Retain `pkg/lab`, `pkg/lab/processrunner`, `internal/labsqlite`, `cmd/researchctl/cmds/lab.go`, `external_experiment.go`, and `import_run.go`. These packages already separate specifications, runs, replicates, attempts, metrics, traces, artifacts, and runner capabilities.

### Pure project JS

Retain `pkg/gojamodules/researchctl` and the corresponding xgoja provider. Project authoring is side-effect-free and narrower than experiment execution.

### Codesign domain semantics

Retain codesign specifications, simulator, devices, policies, workloads, metrics, and the canonical specification loader during the experiment-plan work. Codesign is a valid domain implementation; the cleanup target is its non-authoritative lifecycle, not its simulation semantics.

## Immediate removals completed

### 1. Dry-run manifest graph-patch command

**Problem.** `NewExperimentImportManifestCommand` reads a generated codesign run manifest and returns a proposed research-graph patch. It supports only `--dry-run` (`cmd/researchctl/cmds/experiment.go:102-130`). The README calls it an older prototype cleanup path. New runs already create project/experiment/run links through the laboratory.

**Remove.** Delete:

- registration at `cmd/researchctl/cmds/experiment.go:23`;
- `NewExperimentImportManifestCommand`;
- command tests and help references;
- `pkg/research/experimentrun/bridge.go`, tests, doc, and logcopter file.

**Why safe.** Repository search found its production consumers only in the command and Workbench endpoint. The authoritative laboratory and generic import path do not call it.

### 2. Workbench import-manifest-plan endpoint

**Problem.** `pkg/workbench/server/workbench.go:109` registers `POST /api/workbench/experiments/import-manifest-plan`, implemented around `experimentrun.PlanManifestImport`. This preserves the same prototype in a second surface.

**Remove.** Delete request DTO, handler, route, and server test. Search found no current frontend call; only Go server/tests reference the route.

### 3. Documentation that teaches manifest patching

Remove or rewrite README and help sections listing `import-manifest`. Preserve historical rationale in this ticket and Git history, not active command documentation.

## Remove later after named replacement

### 1. Direct codesign execution APIs

`pkg/gojamodules/codesign` exports `codesign.run`, builder `.run()`, and `writeYamlArtifact`. Many `experiments-js/` and `examples/jsverbs/codesign.js` files invoke them directly. These executions return results and write files without creating authoritative laboratory runs.

**Replacement.** `RESEARCHCTL-EXPERIMENT-PLANS` must provide multi-case plans, factors, replicates, deterministic ordering, resume, and output custody. `RESEARCHCTL-EXPERIMENT-ANALYSIS` must replace script-owned comparison/report artifacts.

**Deletion gate.** Every retained codesign study compiles to canonical specifications and runs through the laboratory. Representative direct scripts have plan equivalents and equivalent result checks.

**Later removal.** Remove direct run/artifact exports, direct-context APIs, `pkg/codesign/sweeps` and `compare` if no longer needed as pure helpers, and obsolete jsverbs/examples/docs.

### 2. Codesign-specific `researchctl experiment run`

The command at `cmd/researchctl/cmds/experiment.go:28-100` is currently the authoritative codesign path. Keep it until generic plan loading can select the codesign domain module and runner. Then replace it with `run-plan` and retain any codesign convenience as a thin domain compiler, not a lifecycle owner.

### 3. Workbench codesign execution assumptions

The Workbench imports codesign contracts and exposes domain-specific endpoints. Do not delete the server wholesale. After plan and analysis APIs land, inventory each codesign endpoint and either express it as a generic plan/query operation or move it to a domain-specific plugin.

## Explicitly out of scope

- `HypothesisSuperseded` and `DecisionSuperseded` are current domain statuses, not legacy code.
- Generated frontend dependencies containing “legacy” are unrelated.
- Codesign simulation itself remains a supported domain example.
- Historical ticket evidence remains in Git/docmgr.

## Completed deletion tranche

```text
cmd/researchctl/cmds/experiment.go
  - unregister/delete import-manifest only
cmd/researchctl/cmds/commands_test.go
  - remove command presence and behavior tests
pkg/research/experimentrun/
  - delete package
pkg/workbench/server/workbench.go
  - delete import-manifest request/route/handler
pkg/workbench/server/server_test.go
  - delete route test
README.md and cmd/researchctl/doc/full-research-cycle-cli.md
  - remove active instructions
```

Expected validation:

```bash
GOWORK=off go test ./... -count=1
rg -n 'import-manifest|PlanManifestImport|StableEvidenceID' \
  --glob '!ttmp/**' --glob '!*.sum' .
```

The second command should return only deliberately retained historical references, ideally none in active source/docs.

## Deferred cutover sequence

1. Implement canonical `ExperimentPlan` DTO and JS builder.
2. Run generic fixture plans through `Laboratory.Execute`.
3. Add codesign case compilation without direct execution.
4. Migrate representative `experiments-js` scripts.
5. Add analysis replacements for comparison/YAML artifacts.
6. Remove direct run and artifact exports.
7. Remove codesign-only command/workbench lifecycle code.
8. Add negative tests preventing direct execution APIs from returning.

## Implementation result: immediate tranche completed

Commit `2384a949cca75368e3ae4dd279da622311faabf5` completed the approved immediate tranche. The CLI no longer registers `experiment import-manifest`; `pkg/research/experimentrun` is deleted; the Workbench no longer mounts `POST /api/workbench/experiments/import-manifest-plan`; matching tests and active documentation are removed or rewritten. The canonical `experiment run`, `execute-spec`, `import-run`, laboratory, artifact-events endpoint, and project loading behavior remain.

Fresh verification after deletion:

- `GOWORK=off go test ./... -count=1` passed.
- `make build` passed, including generation and all-package compilation.
- `make lint` passed with zero issues.
- focused command, Workbench, and research-package tests passed.
- repository search outside historical tickets found no `import-manifest`, `PlanManifestImport`, `StableEvidenceID`, or `experimentrun` reference.
- `go mod tidy` produced no module-file change.

Direct codesign execution remains intentionally active under the replacement gates already recorded in this report.

## Risks

Removing manifest import may affect an undocumented manual Workbench workflow. The search found no frontend caller, but the deletion commit should run Workbench server tests and inspect API documentation. Removing direct codesign APIs later is much larger because they are heavily used; it must not be bundled into the immediate tranche.

## Review checklist

- Confirm laboratory run links fully replace graph-patch intent.
- Confirm no operator relies on the Workbench manifest-plan endpoint.
- Accept the immediate deletion file list.
- Accept `RESEARCHCTL-EXPERIMENT-PLANS` and `RESEARCHCTL-EXPERIMENT-ANALYSIS` as deletion gates for direct APIs.
- Do not begin the deferred cut until representative experiments migrate.

## References

- `README.md:123`
- `cmd/researchctl/cmds/experiment.go:19-130`
- `pkg/research/experimentrun/bridge.go:14-100`
- `pkg/workbench/server/workbench.go:86-109,307-340`
- `pkg/gojamodules/codesign/api.go`
- `pkg/gojamodules/codesign/builders.go`
- `experiments-js/`
- `EXPERIMENT-PLATFORM-CONVERGENCE`
- `RESEARCHCTL-EXPERIMENT-PLANS`
- `RESEARCHCTL-EXPERIMENT-ANALYSIS`
