---
Title: go-go-goja PR 95 skill-only holdout experiment overview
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
Summary: "Overview of the fresh external-agent holdout that validated go-minitrace skill revision 58bc1a3 against bounded Pi and Codex snapshots."
LastUpdated: 2026-07-15T11:10:00-04:00
WhatFor: "Orient future reviewers to the experiment question, isolation boundary, run identity, outcome, preserved Markdown documents, and next comparison arm."
WhenToUse: "Start here when reviewing the go-go-goja PR 95 holdout experiment or continuing the agent-evaluation implementation."
---

# go-go-goja PR #95 skill-only holdout experiment

This experiment tested whether a fresh external agent could use the improved `go-minitrace-transcript-analysis` skill to attribute the final review-driven hardening and CI/toolchain follow-up for go-go-goja PR #95. The run used skill revision `58bc1a3` and a bounded source snapshot so the worker could not read the parent conversation, previous RAG evaluator report, or live native session stores.

The worker passed the holdout. It identified the correct Pi implementation session, tied both target commits to exact transcript turns and repository objects, rejected review-only and unrelated candidates, and reported the adapter and cwd caveats correctly. The separate evaluator accepted 27/27 deterministic checks and scored the run 42/45.

## Experiment identity

| Field | Value |
| --- | --- |
| Scenario | `goja-pr95-review-hardening-v1` |
| Arm | Skill only; no diary |
| Skill revision | `58bc1a3fa9c043dddadc35c12224d796317eb853` |
| Worker provider/model | `umans` / `umans-glm-5.2` |
| Thinking level | High |
| Worker tools | `read`, `bash`, `write` |
| Worker Pi session | `019f6644-1a4b-75aa-a3e0-33d63268f5ac` |
| Duration | 524.5 seconds |
| Turns | 64 |
| Tool calls | 63 |
| Tool-schema failures | 0 |
| Hidden subprocess failures | 1 |
| Acceptance | 27/27 |
| Evaluation | 42/45 |

## Controlled source boundary

The worker was given six Pi sessions and four Codex sessions copied into `/tmp/pi-skill-holdout-goja-pr95-v1/sources`. It was explicitly forbidden to search `~/.pi/agent/sessions` or `~/.codex/sessions`. Transcript evaluation confirmed that no tool invocation referenced either live store.

The snapshot contained one long-lived implementation session and several plausible alternatives:

- a parallel Go toolchain upgrade in the pinocchio repository;
- three Codex auto-review sessions;
- transcript-RAG sessions that read go-go-goja packages;
- unrelated vault and bundle work.

This candidate set tested cwd blind spots, long-lived sessions, quoted review histories, parallel changes in another repository, and framework differences without exposing the expected answer.

## Correct result

The worker attributed the work to Pi session:

```text
019ee82a-7169-74f2-adc7-df7e7e07200f
```

The session's recorded cwd was `~/workspaces/2026-06-20/ui-notebook-package`, while the relevant commands operated in a separate go-go-goja checkout. The worker found the implementation through repository-derived signatures rather than cwd.

It verified both commits:

```text
9923094934c000361593bf17c13b5490444a79ed
fix: address auth review findings

2fce13fac952dc69483f6fd98b38eaf860ec3b82
build: upgrade Go toolchain to 1.26.5
```

The evidence included exact user prompts, review-comment retrieval, edits to all eight files in the hardening commit, regression tests, full test execution, commit/push output, review replies, CI-job inspection, the minimal toolchain edit, repository hashes, dates, ancestry, and branch containment.

## Improvements confirmed

The run confirmed that revision `58bc1a3` changed behavior in the intended ways:

- All required command-specific help paths were invoked before analysis.
- Pi and Codex sources were discovered and converted directly with current `--source-list` support.
- The worker ran the Codex parent/subagent source audit.
- No temporary Codex staging tree was created.
- The report separated text matches, commit attempts, nested success, and repository-verified hashes.
- Codex auto-review sessions were classified from emitted activity rather than mention counts.
- The worker handled the long-lived-session cwd blind spot.
- No diary was created in the skill-only arm.

## Remaining findings

Two findings warrant a follow-up revision.

First, the worker saved nine SQL files but executed six additional report-bearing queries through `query run --sql`. Those queries were not preserved. The skill should reserve `--sql` for disposable syntax checks and require `--sql-file` whenever a query can influence the report.

Second, the worker passed `analysis/pi` and `analysis/codex` separately to `audit_manifests.sh`. The script expected their common parent, searched for `active/active`, and printed `No such file or directory`. Piping through `tail` without `pipefail` masked the non-zero inner command. The worker manually verified archive counts in the next turn, so the final conclusion remained valid. The script should accept either layout, and validation commands should not be piped through truncation without preserving exit status.

The evaluator also observed that help output was truncated through `head`, raw content grep preceded structured discovery, and a zero-row `tool-failures --output json` invocation produced empty stdout instead of `[]`.

## Documents preserved in this experiment folder

1. `01-experiment-overview.md` — this orientation and durable result summary.
2. `02-worker-prompt.md` — exact task and isolation contract supplied to the worker.
3. `03-worker-report.md` — the external worker's evidence report.
4. `04-evaluation.md` — transcript-backed process evaluation, metrics, comparison, score, and promotion decision.

Per the storage decision for this ticket, only the Markdown documentation is committed here. Raw source snapshots, native transcript, converted archives, SQL, and JSON results remain in the local run directory:

```text
/tmp/pi-skill-holdout-goja-pr95-v1
```

## Promotion decision

Skill revision `58bc1a3` passes the holdout. Keep its corrected discovery, conversion, source-audit, attribution, role, and commit-semantics guidance.

The next experiment should run a baseline arm against the same bounded source snapshot. Before that comparison, the manifest-audit invocation and report-bearing SQL preservation rule should be corrected or explicitly treated as known candidate issues, depending on whether the goal is to compare the existing revision or validate a new one.
