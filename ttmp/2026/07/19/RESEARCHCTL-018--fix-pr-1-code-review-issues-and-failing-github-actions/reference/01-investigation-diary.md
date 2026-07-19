---
Title: Investigation diary
Ticket: RESEARCHCTL-018
Status: active
Topics:
    - ci
    - security
    - code-review
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: "Chronological diary of fixing PR #1 failing CI checks and open Codex review comments."
LastUpdated: 2026-07-19T13:31:38.554190893-04:00
WhatFor: "Recording the step-by-step investigation and fixes for PR #1 CI/review remediation."
WhenToUse: "When resuming work on RESEARCHCTL-018."
---

# Investigation diary

## Goal

Fix every failing GitHub Actions check on PR #1 (`task/benchmark-cpu-inference`
→ `main`, go-go-golems/researchctl) and resolve every open Codex code-review
comment, so the PR can merge green. Keep a detailed diary and commit at
appropriate intervals.

## Step 1: Triage PR #1 failures and open review comments

I gathered the PR's status-check rollup, the failing-job logs, and all pull-request
review comments via `gh`. The PR head is `5aa29e4` (local `task/benchmark-cpu-inference`
is one docs commit ahead at `cff08be`). I reproduced every failure locally.

### Prompt Context

**User prompt (verbatim):** "Address the code review issues and the failing github actions in https://github.com/go-go-golems/researchctl/pull/1 , in researchctl/. Create a new docmgr ticket for it and keep a detailed diary asy ou work, committing at appropriate intervals"

**Assistant interpretation:** Fix the failing CI checks and the open code-review comments on PR #1 of the researchctl repo, working in the `researchctl/` directory. Create a docmgr ticket and maintain a diary, committing as I go.

**Inferred user intent:** Get PR #1 to a mergeable, all-green state with all review feedback addressed, documented in a proper ticket with a diary.

### What I did
- Inspected both `researchctl` checkouts (workspace + `~/code/wesen/...`); used the workspace one which is on `task/benchmark-cpu-inference`.
- `gh pr view 1` to get status check rollup, reviews, and comments.
- Pulled logs for each failing job: test (logcopter-check), lint (golangci-lint typecheck), Go Vulnerability Check, GoSec, CodeQL.
- Listed all PR review comments; identified the 3 unaddressed Codex comments on commit `5aa29e4`.
- Created docmgr ticket RESEARCHCTL-018 with design doc + diary.

### Why
A precise root-cause map is needed before touching code: several checks share one root cause (the stray probe script), and the review comments need file-anchored context.

### What worked
- `gh api .../actions/jobs/<id>/logs` gave full failure text for every job.
- Local reproduction matched CI exactly for gosec (`G115/G703/G201/G302`) and the logcopter/lint/govulncheck root causes.

### What didn't work
- `gh run view --log-failed` returned empty for several runs; had to fall back to `gh api .../actions/jobs/<id>/logs`.
- `gh pr view 1 --repo ...` initially errored on Projects-classic deprecation; switched to `--json`.

### What I learned
- 5 checks fail but only ~3 root causes: (1) stray ttmp probe script importing a non-module package, (2) 3 untracked generated logcopter.go files, (3) genuine gosec/CodeQL findings + 3 review issues.
- The probe script `01-live-reranker-probe.go` is an ad-hoc RESEARCHCTL-015 artifact; it should not be in the `./...` build graph.

### What was tricky to build
- Distinguishing "failing check" from "CodeQL annotation wesen already responded to". The 4 CodeQL path-injection annotations on `load.go`/`spec/types.go`/`paths.go:64`/`workbench.go:430` were already answered; only `paths.go:59` shows up as a failing CodeQL *check*. The Codex comments split into 3 already-fixed (on `363b2ee`) and 3 open (on `5aa29e4`).
- The `write` tool resolves paths relative to the harness cwd (`benchmark-cpu-inference/`), not the `researchctl/` subdir I `cd` into for bash; my first design-doc and Step-1 diary writes landed in the wrong tree and had to be relocated. Subsequent diary appends used `cd researchctl && cat >>` so they were correct.

### What warrants a second pair of eyes
- The decision to use a `//go:build manual` tag rather than deleting the probe script (preserves investigation record; confirm that's desired).
- The `#nosec` approach for G115/G703/G201 (correct code, pattern-matched tooling).

### What should be done in the future
- Consider a follow-up to make `safeIDSegment` injective so ID-to-path collisions are impossible by construction (out of scope here).

### Code review instructions
- Start at `ttmp/2026/07/19/RESEARCHCTL-018--.../design-doc/01-pr-1-code-review-and-ci-remediation-plan.md` for the full plan.
- Validate triage: `gh pr view 1 --repo go-go-golems/researchctl --json statusCheckRollup` should still show the 5 failures pre-fix.

### Technical details
Failing checks on `5aa29e4`:
- test → `logcopter-check`: `generated file is not current: pkg/codesign/labrunner/logcopter.go`
- lint → typecheck ×3 on `01-live-reranker-probe.go` (`ragcontract`/`ragoperators`/`ragproviders`)
- Go Vulnerability Check → same probe breaks `govulncheck ./...`
- GoSec → probe SSA error + G115 (artifacts.go:330), G703 (input.go:28), G201×2 (migrations.go:198-199), G302 (runner.go:267)
- CodeQL → 1 high: path-injection `pkg/workbench/server/paths.go:59`

Open Codex comments on `5aa29e4`:
- P1 `import_run.go:46` copy imported artifacts into laboratory custody
- P1 `slug.go:43` reject colliding generated paths
- P2 `export.go:22` reject unsupported export formats

## Step 2: Fix B — commit missing generated logcopter.go files

The `test` workflow failed at `make logcopter-check` because three generated
`logcopter.go` files existed on disk (from local `go generate`) but were never
committed. I regenerated them and committed them, which makes the committed tree
match what `logcopter-gen` produces.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Commit the three untracked generated logcopter.go files so CI's logcopter-check passes.

**Inferred user intent:** Unblock the `test` check with a minimal generated-code commit.

**Commit (code):** 6ec6b42 — "fix(ci): commit generated logcopter.go for labrunner, lab, processrunner"

### What I did
- `GOWORK=off go generate ./...` (regenerates all logcopter.go).
- `git add pkg/codesign/labrunner/logcopter.go pkg/lab/logcopter.go pkg/lab/processrunner/logcopter.go`.
- Verified `make logcopter-check` exits 0 locally.

### Why
logcopter-gen is deterministic; the only reason CI saw stale files is that these three were never added to git while their sibling packages were.

### What worked
- `git ls-files --others --exclude-standard` cleanly enumerated exactly the 3 missing files.

### What didn't work
- N/A.

### What I learned
- The repo's convention is to commit generated logcopter.go files (most packages already do); these three packages were simply missed when the lab/ and labrunner code was added.

### What was tricky to build
- None; pure generated-code commit.

### What warrants a second pair of eyes
- Confirm the committed generated files match the pinned `logcopter v0.1.0` tool output on CI's Linux runner (they do locally on macOS; logcopter output is platform-independent Go).

### What should be done in the future
- Consider a CI step that fails the PR if `go generate` produces untracked files, to catch this earlier.

### Code review instructions
- `git show 6ec6b42 --stat` — only the 3 generated files.
- Validate: `make logcopter-check` exits 0.

### Technical details
Files committed:
- `pkg/codesign/labrunner/logcopter.go`
- `pkg/lab/logcopter.go`
- `pkg/lab/processrunner/logcopter.go`

## Step 3: Fix A — exclude stray reranker probe script from build graph

A one-off RESEARCHCTL-015 investigation script,
`01-live-reranker-probe.go`, is `package main` under `./...` and imports
`github.com/go-go-golems/rag-evaluation-system`, a sibling repo that is not a
dependency of researchctl. That single file broke `go build ./...`,
`golangci-lint` (typecheck), `govulncheck ./...` (load), and the gosec SSA build.
I added a `//go:build manual` build tag so it is excluded from the default
tooling graph while preserving the investigation artifact.

### Prompt Context

**User prompt (verbatim):** (see Step 1)

**Assistant interpretation:** Make the probe script stop breaking ./... tooling without deleting it.

**Inferred user intent:** Unblock lint/govulncheck/gosec without losing the RESEARCHCTL-015 investigation record.

**Commit (code):** f377f7c — "fix(ci): exclude stray reranker probe script from default build graph"

### What I did
- Added `//go:build manual` + an explanatory comment block to the top of the probe file.
- Verified `go build ./...`, `golangci-lint run`, `govulncheck ./...` all exit 0.
- Verified the gosec SSA build error for the probe is gone (only the 5 genuine findings remain).

### Why
Deleting would lose the investigation record; adding rag-evaluation-system as a real dependency would be wrong (it's a sibling repo, not a researchctl dependency). A build tag is the idiomatic Go way to exclude optional, environment-specific code.

### What worked
- All four previously-broken tools now pass on the default build graph.

### What didn't work
- N/A.

### What I learned
- `gosec ./...` honors Go build tags, so tagging the file also fixed the gosec "Error building the SSA representation of the package main" that was masking the real findings.

### What was tricky to build
- The edit tool failed on the long ttmp path (ENOENT); used a Python script to do the in-place header insertion instead.

### What warrants a second pair of eyes
- The decision to keep (tag) rather than delete the probe script. It is a closed-ticket artifact; if the investigation is fully captured in RESEARCHCTL-015 docs, deletion is also acceptable.

### What should be done in the future
- Move ad-hoc investigation scripts that need external sibling repos into a `_manual/` directory or a separate module so they never re-enter `./...` by default.

### Code review instructions
- `git show f377f7c` — only the probe file header changes.
- Validate: `go build ./... && golangci-lint run && govulncheck ./...` all exit 0.

### Technical details
The tag is `manual`; to build/run the probe explicitly:
`go run -tags manual ./ttmp/2026/07/18/RESEARCHCTL-015--.../scripts/01-live-reranker-probe.go`
(requires a sibling checkout of rag-evaluation-system with the three packages built).
