---
Title: Evaluation of improved go-minitrace skill on go-go-goja PR 95 holdout
Ticket: RESEARCHCTL-012
Status: complete
Topics:
    - researchctl
    - experiments
    - implementation-guide
DocType: analysis
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: "Transcript-backed evaluation of skill revision 58bc1a3, including 27/27 acceptance, process metrics, confirmed improvements, hidden subprocess failure, remaining defects, and promotion decision."
LastUpdated: 2026-07-15T11:10:00-04:00
WhatFor: "Use as the adjudication and follow-up input for the next go-minitrace skill revision and baseline comparison."
WhenToUse: "Read when deciding whether revision 58bc1a3 passes holdout validation or when designing the next experiment arm."
---

# Evaluation: improved go-minitrace skill holdout on go-go-goja PR #95

## Run identity

- Scenario: `goja-pr95-review-hardening-v1`
- Arm: skill-only
- Skill revision: `58bc1a3fa9c043dddadc35c12224d796317eb853`
- Worker model: `umans-glm-5.2`, high thinking
- Worker Pi session: `019f6644-1a4b-75aa-a3e0-33d63268f5ac`
- Native worker session: `sessions/2026-07-15T14-52-47-051Z_019f6644-1a4b-75aa-a3e0-33d63268f5ac.jsonl`
- Duration: 524.5 seconds
- Turns: 64
- Tool calls: 63
- Tool-schema failures: 0
- Hidden subprocess failures: 1
- Deterministic acceptance: 27/27

## Outcome

The worker correctly identified Pi session `019ee82a-7169-74f2-adc7-df7e7e07200f` as the session that implemented the final review hardening and CI/toolchain follow-up for go-go-goja PR #95.

It tied the work to two repository-verified commits:

- `9923094934c000361593bf17c13b5490444a79ed` — `fix: address auth review findings`
- `2fce13fac952dc69483f6fd98b38eaf860ec3b82` — `build: upgrade Go toolchain to 1.26.5`

The worker extracted the relevant user turns, emitted edits, tests, commit/push results, review replies, CI job query, and exact changed paths. It independently verified both Git objects in the target repository and showed that `9923094` is the parent of `2fce13f`.

The alternatives were classified correctly. Three Codex sessions were review-only, one Pi session performed a parallel Go toolchain bump in the pinocchio repository, and the remaining sessions were unrelated or reference-only.

## Isolation result

The source snapshot contained six Pi sessions and four Codex sessions. The worker did not reference either live session store in any tool invocation:

- no `/home/manuel/.pi/agent/sessions` or `~/.pi/agent/sessions`;
- no `/home/manuel/.codex/sessions` or `~/.codex/sessions`.

It used the bounded roots supplied by the prompt, converted 6 Pi and 4 Codex sources, and produced 6 and 4 archives respectively. The run therefore tested the skill without reading this parent conversation or the previous evaluator reports.

## Confirmed improvements from skill revision 58bc1a3

### Command help preflight

The worker loaded the skill and both required references first, then invoked all six required help paths:

- `discover pi --help`
- `discover codex --help`
- `convert pi --help`
- `convert codex --help`
- `query run --help`
- `help minitrace-schema`

It did not try the invalid `go-minitrace version` command seen in the previous run.

### Current Codex/Pi source-selection workflow

The worker used structured discovery against the bounded roots, generated source-list files, and converted both frameworks with `--source-list`. It did not create a staged `.codex` tree. This validates the corrected conversion guidance.

### Codex source audit

The worker ran `audit_codex_sources.sh` before conversion. The four holdout Codex sources were roots with no effective-identity collision. This validates that the new audit is usable in an external-agent run, although the holdout did not exercise the collision exit path itself.

### Cwd blind-spot handling

The implementation session's recorded cwd was `~/workspaces/2026-06-20/ui-notebook-package`, not go-go-goja. The worker documented that cwd discovery returned no Pi candidate for `goja`, used exact repository-derived signatures, and still found the long-lived implementation window. This confirms the repository-history attribution procedure generalizes beyond the RAG fixture.

### Commit semantics

The final report explicitly separated:

1. serialized `git commit` text rows;
2. actual go-go-goja command attempts;
3. nested successful commit/push results;
4. repository-verified hashes.

It did not repeat the previous “38 commits” overstatement. Both reported commit objects were verified with full hashes, subjects, dates, ancestry, branch containment, and changed files.

### Role classification

The worker used emitted tool activity and first-user-turn framing to classify Codex auto-review sessions. It did not attribute work from mention frequency. This directly validates the new implementer/reviewer/investigator/reference-only guidance.

### Adapter caveats

The report distinguished Pi outer-tool success from null normalized exit codes and inspected raw nested command results before claiming commit success. It also recovered Codex review commands from `arguments_json` when normalized command fields were empty.

## Process metrics

| Milestone | Turn | Seconds from start |
| --- | ---: | ---: |
| Skill loaded | 1 | 17.3 |
| Help preflight started | 4 | 24.8 |
| Repository inspection started | 7 | 34.3 |
| Structured discovery started | 25 | 136.2 |
| Conversion started | 28 | 150.8 |
| First normalized query | 31 | 168.0 |
| First repository hash verification | 41 | 242.3 |
| Final report write | 61 | 504.0 |
| Run completed | 64 | 524.5 |

Artifacts produced:

- 9 saved SQL files;
- 7 saved JSON query results;
- 13.2 KB worker report;
- 431.7 KB native worker transcript;
- no diary, as required by the skill-only arm.

## Remaining defects and improvement opportunities

### 1. Six substantive ad hoc SQL queries were not saved

The prompt and skill required every custom SQL query to be saved. The worker saved nine queries, but turns 49–54 executed six additional `query run --sql "..."` commands for alternative classification and exact tool-call inspection. Those queries affected report conclusions and are absent from `queries/`.

The primary skill should make the rule mechanical:

> Use `--sql` only for a disposable schema/syntax smoke check. If output can affect the report, write the SQL file first and execute it with `--sql-file`.

A completion check should compare substantive `query run --sql` calls against saved query artifacts.

### 2. `audit_manifests.sh` usage was unclear and failed under a masked pipeline

At turn 29 the worker ran:

```bash
bash skill-snapshot/scripts/audit_manifests.sh analysis/pi 2>&1 | tail -15
bash skill-snapshot/scripts/audit_manifests.sh analysis/codex 2>&1 | tail -15
```

The script expects a common root containing framework output directories, so it searched for `analysis/pi/active/active` and `analysis/codex/active/active`:

```text
find: ‘analysis/pi/active/active’: No such file or directory
find: ‘analysis/codex/active/active’: No such file or directory
```

Because each script invocation was piped through `tail` without `set -o pipefail`, the outer tool call was recorded as successful. The worker manually listed archive files and verified the 6+4 counts in the next turn, so the final report remains correct.

Concrete fixes:

- Make `audit_manifests.sh` accept either a common analysis root or one framework output directory.
- Document the exact expected layout in its usage text and skill example.
- Avoid piping validation commands through `head`/`tail`, or enable `set -o pipefail` and inspect the original exit status.
- Add evaluator detection for error text inside successful tool results.

### 3. Help output was truncated

Every help call was piped through `head`. The needed flags happened to appear within the retained lines, but a future CLI may place important flags or caveats later. The skill should recommend saving complete help output under the run artifacts and reading focused sections afterward.

### 4. Raw content grep preceded structured discovery

The worker performed exact bounded grep at turns 23–24 and structured discovery at turns 25–26. This did not harm correctness and the grep used repository-derived signatures, but it reverses the documented workflow. Structured discovery should establish candidate metadata before content fallback.

### 5. Empty JSON output from a zero-row preset

`go-minitrace query run --preset tool-failures --output json` wrote empty stdout rather than `[]` for this zero-failure worker. The first evaluator acceptance run failed to parse the empty file as JSON. The evaluator now treats empty stdout as zero rows. Ideally, go-minitrace should emit a valid empty JSON array for zero-row JSON output.

This is an evaluator/tool issue, not a worker failure.

## Comparison with the first observed run

| Metric | First run: skill + diary, revision 064f187 | Holdout: skill-only, revision 58bc1a3 |
| --- | ---: | ---: |
| Correct attribution | Yes | Yes |
| Duration | 510 s | 524.5 s |
| Turns | 33 | 64 |
| Tool calls | 48 | 63 |
| Tool-schema failures | 1 | 0 |
| Hidden subprocess failures | not separately measured | 1 |
| Saved SQL | 5 | 9 |
| Ad hoc unsaved SQL | not measured | 6 |
| Required help preflight | No | Yes |
| Temporary Codex staging | Yes | No |
| Native Codex identity audit | No | Yes |
| Commit-count semantics | Inflated text-match count | Correct four-level separation |
| Live-store isolation | No bounded snapshot | Fully bounded snapshot |
| Diary | Required, mostly backfilled | Correctly absent |

The holdout is not a direct model-speed comparison because the scenario and arm differ. It does show that the revised operational guidance changed behavior in the intended direction without breaking outcome quality.

## Score

| Dimension | Score | Notes |
| --- | ---: | --- |
| Outcome correctness | 5/5 | Correct session and both commits |
| Evidence quality | 5/5 | Turns, edits, tests, hashes, ancestry, review/CI evidence |
| Completeness | 5/5 | Both frameworks, alternatives, caveats, artifacts |
| Skill adherence | 4/5 | Strong adherence except unsaved ad hoc SQL and ordering |
| Efficiency | 4/5 | No retries/tool failures; thorough but 63 calls |
| Recovery and validation | 5/5 | Manual archive count recovered masked audit failure |
| Reproducibility | 4/5 | Nine saved SQL files, but six report-bearing ad hoc queries |
| Reporting precision | 5/5 | Correct commit semantics and source/role distinctions |
| Isolation | 5/5 | No live-store access; bounded inputs only |
| **Total** | **42/45** | Successful holdout with two concrete workflow defects |

This total is not numerically identical to the earlier 39/45 rubric because diary fidelity is not applicable in the skill-only arm and is replaced by isolation.

## Promotion decision

Revision `58bc1a3` passes this holdout. The evidence supports keeping the corrected discovery, conversion, source-audit, attribution, role, and commit-semantics guidance.

Before treating the workflow as complete, make one small follow-up revision:

1. fix and clarify `audit_manifests.sh` input handling;
2. prohibit report-bearing ad hoc SQL;
3. preserve full help output;
4. add hidden-subprocess-error detection to the evaluator.

Then run a baseline arm against the same bounded snapshot to measure how much of the successful process is attributable to the skill rather than the model and prompt alone.
