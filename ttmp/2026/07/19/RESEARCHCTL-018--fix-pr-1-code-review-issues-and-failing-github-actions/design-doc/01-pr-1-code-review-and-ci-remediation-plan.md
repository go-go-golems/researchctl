---
title: PR #1 code review and CI remediation plan
doc_type: design-doc
ticket: RESEARCHCTL-018
topics:
  - ci
  - security
  - code-review
status: in-progress
---

# PR #1 code review and CI remediation plan

## Executive summary

PR #1 (`task/benchmark-cpu-inference` → `main`, go-go-golems/researchctl) is the
foundational implementation of `researchctl` + `codesign`. The most recent push
(`5aa29e4`) fails 5 of 8 status checks and has 3 unaddressed Codex review
comments. This ticket fixes every failing check and every open review comment so
the PR can merge green.

The failures cluster into three root causes:

1. **A stray ttmp script breaks the build graph.** `ttmp/.../scripts/01-live-reranker-probe.go`
   imports `github.com/go-go-golems/rag-evaluation-system/pkg/{ragcontract,ragoperators,ragproviders}`,
   which is not a dependency of this module. This single file makes `go build
   ./...`, `golangci-lint`, `govulncheck`, and the gosec SSA build all fail.
2. **Stale generated files.** Three `logcopter.go` files exist on disk but were
   never committed, so CI's `logcopter-check` reports the tree is not current.
3. **Genuine security/tooling findings** (G115, G703, G201, G302, CodeQL
   path-injection) plus three real code-review issues (import custody, path
   collision, export format validation).

All fixes are local, additive, and covered by regression tests.

## Problem statement and scope

**Scope:** make every status check on PR #1 pass and resolve every open Codex
review comment, without changing the public CLI surface or data formats.

**Out of scope:** the CodeQL annotations that wesen already responded to on
`db2f747`/`5aa29e4` (load.go, spec/types.go, workbench paths.go:64, workbench.go
430) — those are accepted-as-intentional or already hardened and are not
flagged as failing checks.

## Current-state architecture (evidence)

### CI surface

- `.github/workflows/push.yml` runs `make logcopter-check`, `go generate`,
  generated-files-uptodate, `go test ./...`, and smoke commands.
- `.github/workflows/lint.yml` runs `golangci-lint run`.
- `.github/workflows/dependency-scanning.yml` runs `dependency-review`,
  `govulncheck ./...`, and `gosec -exclude=G101,G304,G301,G306,G204 -exclude-dir=.history ./...`.
- `.github/workflows/codeql-analysis.yml` runs CodeQL Go analysis.

### Failing checks (on commit `5aa29e4`, run 29694736603 + siblings)

| Check | Workflow | Failure |
|---|---|---|
| test | golang-pipeline | `logcopter-check`: `generated file is not current: pkg/codesign/labrunner/logcopter.go` |
| lint | golangci-lint | typecheck: `01-live-reranker-probe.go` imports non-module package `rag-evaluation-system/pkg/ragcontract` (×3) |
| Go Vulnerability Check | dependency-scanning | same probe script breaks `govulncheck ./...` load |
| GoSec Security Scan | dependency-scanning | probe SSA build error + G115/G703/G201×2/G302 |
| CodeQL | codeql-analysis | 1 high: "Uncontrolled data used in path expression" `pkg/workbench/server/paths.go:59` |

### The stray probe script

`ttmp/2026/07/18/RESEARCHCTL-015--qualify-real-providers-and-execute-a-complete-rag-dsl-v2-research-run/scripts/01-live-reranker-probe.go`
imports three packages from `github.com/go-go-golems/rag-evaluation-system`, a
sibling repo that is **not** in `researchctl`'s `go.mod`. It is an ad-hoc
investigation script from ticket RESEARCHCTL-015. Because it lives under a
`scripts/` directory that is still a valid Go package (`package main`), every
`./...` tool picks it up.

### Stale logcopter files

`git ls-files --others --exclude-standard` shows exactly three untracked
generated files:

- `pkg/codesign/labrunner/logcopter.go`
- `pkg/lab/logcopter.go`
- `pkg/lab/processrunner/logcopter.go`

All other `logcopter.go` files in the tree are already tracked. The
logcopter-gen tool regenerates them fine locally (`make logcopter-check` passes
after `go generate`), but the committed tree is missing them.

### Gosec findings (reproduced locally)

- `pkg/lab/artifacts.go:330` G115 — `uint64(count)` where `count` is `int64`
  (from `reflect.Value.Int()` in `fileLinkCount`). Guarded by `count >= 0` but
  gosec still flags the widening conversion.
- `pkg/codesign/labrunner/input.go:28` G703 — taint path traversal from
  `os.ReadFile(sourcePath)` to `SafeInputURI`/`PrepareArtifactPath`. The path is
  a caller-supplied CLI argument; the destination is content-addressed and
  sanitized, but gosec flags the unguarded read.
- `internal/labsqlite/migrations.go:198-199` G201 ×2 — `fmt.Sprintf` building
  DDL trigger names interpolated into `CREATE TRIGGER`. Inputs come from the
  hardcoded `immutableTables` slice (trusted), but gosec pattern-matches the
  `Sprintf(... CREATE TRIGGER ...)` shape.
- `pkg/lab/processrunner/runner.go:267` G302 — `os.OpenFile(..., 0o644)`
  creating an artifact file; gosec wants `0600` or less.

### CodeQL finding

`pkg/workbench/server/paths.go:59` — the `filepath.Join(realCheckPath,
remainingPath)` in the `allowMissingLeaf` branch. The function already performs
symlink eval + `isWithin` checks and carries an inline `codeql[go/path-injection]`
comment, but CodeQL still reports the join as uncontrolled. The companion
`paths.go:64` annotation was already accepted by wesen as hardened; the `:59`
finding is the same join's start line.

### Open Codex review comments (commit `5aa29e4`)

1. **P1 — Copy imported artifacts into laboratory custody**
   (`cmd/researchctl/cmds/import_run.go:46`). `import-run` verifies artifacts
   relative to the source bundle dir but persists their unchanged relative URIs,
   whose resolution base is the project artifact root. Deleting/moving the
   source bundle leaves the imported run's artifacts missing. The round-trip
   test (`internal/labsqlite/execution_test.go:92`) currently calls
   `copyTree(laboratory.ArtifactRoot(), target.ArtifactRoot())` manually to work
   around this.

2. **P1 — Reject colliding generated paths** (`pkg/research/filesystem/slug.go:43`).
   `safeIDSegment` maps both `EXP.A` and `EXP-A` to `EXP-A`, so two distinct
   valid entity IDs can collapse to the same directory/file and `Execute`
   silently overwrites the earlier one.

3. **P2 — Reject unsupported export formats** (`cmd/researchctl/cmds/export.go:22`).
   The `default` branch emits JSON for any `--format` value (e.g. `toml`),
   silently mislabeling output. Should handle `json` explicitly and error on
   unknown formats.

## Gap analysis / proposed fixes

### Fix A — neutralize the stray probe script (unblocks test/lint/govulncheck/gosec)

**Decision:** add a build tag so the probe is excluded from the default build
graph. Rationale: the script is a one-off investigation artifact from a closed
ticket; it should not be part of `./...` tooling. Deleting it would lose the
investigation record; leaving it untainted requires either adding
`rag-evaluation-system` as a dependency (wrong: it is a sibling repo, not a
real dependency of researchctl) or moving it out of any `package main`
directory. A build tag (`//go:build manual`) is the least-invasive fix and is
the idiomatic Go way to exclude optional, environment-dependent scripts.

`gosec` is invoked as `gosec ... ./...` and honors build tags, so tagging the
file also fixes the gosec SSA build error. `govulncheck ./...` and
`golangci-lint` likewise skip tagged-out files.

### Fix B — commit the three missing logcopter.go files (unblocks test)

Regenerate with `make logcopter-generate` and `git add` the three untracked
files. No source change beyond generated code.

### Fix C — gosec findings

- **G115 (artifacts.go:330):** the conversion is already value-guarded. Add a
  targeted `#nosec G115` with a justification comment, because the `count >= 0`
  guard is the correct semantic fix and gosec cannot prove it statically.
- **G703 (input.go:28):** `StageProgramInput` is a library helper invoked from a
  CLI with a caller-chosen path. The real protection is that the *destination*
  is content-addressed and sandboxed by `PrepareArtifactPath`. Annotate with
  `#nosec G703` documenting that the destination is content-addressed and the
  source is a CLI-supplied local file.
- **G201 (migrations.go:198-199):** the table names come from a hardcoded
  constant slice, not user input. Annotate with `#nosec G201` documenting the
  trusted constant source.
- **G302 (runner.go:267):** artifact files are content-addressed outputs in a
  private artifact root; `0600` is acceptable. Change `0o644` → `0o600`.

### Fix D — CodeQL path-injection (paths.go:59)

The function is already correct (symlink eval + `isWithin`). CodeQL does not
credit the runtime checks. Since `paths.go:64` already carries an accepted
`codeql[go/path-injection]` comment and the `:59` finding is the same join,
extend the suppression comment to cover the join line. If CodeQL still
re-reports, mark the alert as used/accepted on the PR (the logic is genuinely
safe — `realCheckPath` is canonicalized and `remainingPath` is a checked
relative suffix).

### Fix E — P1: copy imported artifacts into laboratory custody

`import-run` will stage verified artifact files under the target
`store.ArtifactRoot()` before calling `store.Import`, and rewrite the persisted
artifact URIs to the staged locations. Concretely: after
`lab.VerifyRunExportArtifacts(baseDir, *export)`, for each verified artifact,
copy (or hardlink-reject) the source file into
`lab.PrepareArtifactPath(artifactRoot, uri)` and keep the same relative URI
(which already resolves under the artifact root). This makes the import
self-contained and removes the manual `copyTree` from the round-trip test.

### Fix F — P1: reject colliding generated paths

In `BuildPlan`, after computing all `entityFilename`-derived paths, detect
duplicate planned paths and return an error (a new `ActionConflict`-style
error) instead of letting `Execute` silently overwrite. This is the
"detect duplicate planned paths before writing" option from the review; it is
safer than trying to make `safeIDSegment` injective (which would change
filenames for existing projects).

### Fix G — P2: reject unsupported export formats

In `export.go`, handle `json` explicitly and return an error for any other
format.

## Decision records

### DR-1: build tag vs delete for the probe script

- Context: probe script breaks `./...` tooling.
- Options: (a) delete it; (b) add `//go:build manual`; (c) add
  `rag-evaluation-system` as a real dependency.
- Decision: (b) `//go:build manual`.
- Rationale: preserves the investigation artifact; does not introduce a false
  dependency; idiomatic Go exclusion.
- Consequences: script only builds with `-tags manual` and a sibling checkout;
  CI never sees it. Status: accepted.

### DR-2: detect duplicates vs injective slug encoding

- Context: `EXP.A`/`EXP-A` collapse.
- Options: (a) make `safeIDSegment` injective; (b) detect duplicate planned
  paths in `BuildPlan`.
- Decision: (b).
- Rationale: (a) would change filenames for already-applied projects and is
  risky; (b) is a pure plan-time check that fails fast with a clear error and
  no behavior change for non-colliding graphs. Status: accepted.

### DR-3: gosec annotations vs refactor

- Context: G115/G703/G201 are pattern-matched on code that is already safe.
- Decision: use scoped `#nosec` with justification comments (and the `0600`
  permission fix for G302).
- Rationale: the underlying code is correct; refactoring to dodge the
  pattern (e.g. replacing `fmt.Sprintf` DDL with a static map) would add
  complexity for no security gain. Status: accepted.

## Phased implementation plan

1. **Fix A** — tag the probe script; verify build/lint/govulncheck/gosec SSA
   errors clear.
2. **Fix B** — commit missing logcopter.go; verify `make logcopter-check`
   passes clean.
3. **Fix C** — gosec: `0600` for G302; `#nosec` for G115/G703/G201 with
   justifications.
4. **Fix D** — extend CodeQL suppression comment on paths.go.
5. **Fix G** — export format validation (smallest, isolate first).
6. **Fix F** — duplicate-path detection in `BuildPlan` + test.
7. **Fix E** — artifact custody copy in `import-run` + remove manual
   `copyTree` from round-trip test.
8. Run full `make lint`, `make gosec`, `make govulncheck`, `go test ./...`
   locally; push and confirm all checks green.
9. Reply to the three Codex review comments with the fixing commit.

## Testing and validation strategy

- `go test ./pkg/research/filesystem/...` — new duplicate-path test.
- `go test ./cmd/researchctl/cmds/...` — new export-format test + import-custody test.
- `go test ./internal/labsqlite/...` — round-trip test no longer needs manual copyTree.
- `make logcopter-check`, `make lint`, `make gosec`, `make govulncheck` all
  exit 0 locally.
- GitHub Actions all green on the pushed commit.

## Risks, alternatives, open questions

- **Risk:** `#nosec` comments can mask real future regressions. Mitigation:
  each carries a dated justification and references the exact guard.
- **Risk:** copy-on-import changes artifact layout for imported runs. Mitigation:
  relative URIs are unchanged; only the physical file is staged under the
  artifact root, which is the intended resolution base.
- **Open:** whether `safeIDSegment` should be made injective in a follow-up
  (out of scope here; tracked as a future follow-up).

## References (key files)

- `ttmp/2026/07/18/RESEARCHCTL-015--.../scripts/01-live-reranker-probe.go` — stray script
- `Makefile` — logcopter-check / lint / gosec / govulncheck targets
- `.github/workflows/{push,lint,dependency-scanning,codeql-analysis}.yml`
- `pkg/lab/artifacts.go` — fileLinkCount (G115), VerifyRunExportArtifacts
- `pkg/codesign/labrunner/input.go` — StageProgramInput (G703)
- `internal/labsqlite/migrations.go` — immutableTables triggers (G201)
- `pkg/lab/processrunner/runner.go` — recordArtifact (G302)
- `pkg/workbench/server/paths.go` — resolveWorkspacePath (CodeQL)
- `cmd/researchctl/cmds/export.go` — export format (P2 review)
- `pkg/research/filesystem/{slug,plan}.go` — path collision (P1 review)
- `cmd/researchctl/cmds/import_run.go` — import custody (P1 review)
- `internal/labsqlite/import.go` — Store.Import
- `internal/labsqlite/execution_test.go` — round-trip test with manual copyTree
