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
Summary: ""
LastUpdated: 2026-07-19T13:31:38.554190893-04:00
WhatFor: ""
WhenToUse: ""
---

# Investigation diary

## Goal

<!-- What is the purpose of this reference document? -->

## Context

<!-- Provide background context needed to use this reference -->

## Quick Reference

<!-- Provide copy/paste-ready content, API contracts, or quick-look tables -->

## Usage Examples

<!-- Show how to use this reference in practice -->

## Related

<!-- Link to related documents or resources -->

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
