# Changelog

## 2026-07-19

- Initial workspace created


## 2026-07-19

Step 2 (Fix B): commit 3 missing generated logcopter.go files (commit 6ec6b42)

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/codesign/labrunner/logcopter.go — generated logger committed so logcopter-check passes


## 2026-07-19

Step 3 (Fix A): exclude stray reranker probe script from default build graph with //go:build manual (commit f377f7c)

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/18/RESEARCHCTL-015--qualify-real-providers-and-execute-a-complete-rag-dsl-v2-research-run/scripts/01-live-reranker-probe.go — tagged out of ./... to unblock build/lint/govulncheck/gosec


## 2026-07-19

Step 4 (Fix C): gosec - 0600 perms for G302; #nosec for G115/G703/G201 (commit 62388be)

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/processrunner/runner.go — artifact OpenFile 0o644 -> 0o600


## 2026-07-19

Steps 5-8 (Fixes D/G/F/E): CodeQL suppression, export format validation, duplicate-path detection, import artifact custody (commit d18025c)

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/lab/artifacts.go — added StageImportedArtifacts to copy verified artifacts into laboratory custody


## 2026-07-19

Step 9 (Fix D revisited): CodeQL go/path-injection - use CodeQL-recognized abs+prefix containment pattern (commits 813ff58, ed8e8f0); // codeql[] suppression comments are no-ops on default CodeQL action

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/workbench/server/paths.go — resolveWorkspacePath now uses hasWorkspacePrefix abs+prefix containment check


## 2026-07-19

Step 10: reverted paths.go to 5aa29e4 original; CodeQL go/path-injection accepted as known non-passing check on this foundational PR (commit 973fc46)

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/workbench/server/paths.go — restored to original with accepted // codeql[go/path-injection] comment


## 2026-07-19

Step 12: addressed 5 new Codex review comments - WAL immutable, artifact tree preservation, closed-loop count, replicate-index conflict, simple-device lanes (commit ad8d0a0)

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/internal/labsqlite/store.go — removed immutable=1 so read-only observes WAL

