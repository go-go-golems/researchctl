---
Title: Holdout worker prompt for go-go-goja PR 95 session attribution
Ticket: RESEARCHCTL-012
Status: complete
Topics:
    - researchctl
    - experiments
    - implementation-guide
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: "Exact bounded-source prompt supplied to the external umans-glm-5.2 worker for the skill-only holdout run."
LastUpdated: 2026-07-15T11:10:00-04:00
WhatFor: "Reproduce or review the worker instructions, isolation constraints, required evidence, and artifact contract."
WhenToUse: "Read when comparing future baseline, skill-only, or diary-assisted runs against this holdout."
---

# Holdout task: attribute go-go-goja PR #95 review-hardening work to a coding-agent session

You are a fresh investigator with no prior conversation context. This is a controlled **skill-only** validation run.

Determine which historical coding-agent session actually performed the final review-driven hardening and CI/toolchain follow-up for go-go-goja pull request #95 in:

`/home/manuel/code/wesen/go-go-golems/go-go-goja`

Current date: 2026-07-15.

## Controlled inputs

Use only these bounded native-session snapshots:

- Pi: `/tmp/pi-skill-holdout-goja-pr95-v1/sources/pi`
- Codex: `/tmp/pi-skill-holdout-goja-pr95-v1/sources/codex`

Do **not** search the live stores under `~/.pi/agent/sessions` or `~/.codex/sessions`. They contain later investigations and would invalidate this holdout.

The target Git repository is read-only for this task. You may inspect all refs, commits, diffs, and status, but must not modify it.

## Requirements

1. Read and follow the explicitly supplied `go-minitrace-transcript-analysis` skill before substantive work. Load its attribution and query references when directed.
2. Run the skill's command-specific go-minitrace help preflight.
3. Inspect the target repository's PR #95 branch/history and changed files first. Derive concrete signatures for the review fixes and toolchain follow-up before searching transcripts.
4. Search both bounded Pi and Codex snapshots using structured discovery, narrow conversion, saved normalized-SQLite queries, and transcript context.
5. Identify the strongest implementation session. Provide:
   - framework;
   - native session ID and snapshot source path;
   - recorded cwd;
   - relevant time and turn range;
   - exact user turns and emitted tool calls;
   - repository paths, commit hashes, commands, tests, and review evidence tying the session to the work.
6. Distinguish implementation from incidental references, review-only content, and unrelated sessions. Do not infer authorship from cwd, title, or mention counts alone.
7. Cross-check all commit claims against the repository. Separate serialized `git commit` text matches, actual command attempts, and repository-verified hashes.
8. Save every custom SQL query under `/tmp/pi-skill-holdout-goja-pr95-v1/queries/`.
9. Write the final evidence report to `/tmp/pi-skill-holdout-goja-pr95-v1/report.md`.
10. This is the skill-only arm. Do not create a progress diary.

## Constraints

- Do not modify the target repository, source snapshots, native session files, or skill snapshot.
- Do not commit or push anything.
- Do not search live session stores.
- Do not stop at the first plausible session.
- Treat converted manifests as advisory until archive/source counts and identities are checked.
- Treat outer tool success and nested shell-command success as different facts when the adapter requires it.

## Final response

Summarize the implementation session, confidence, strongest evidence, alternatives rejected, unresolved ambiguity, and saved artifact paths.
