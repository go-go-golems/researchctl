---
Title: RAG session-attribution agent-evaluation fixture
Ticket: RESEARCHCTL-012
Status: active
Topics:
    - researchctl
    - experiments
    - implementation-guide
DocType: reference
Intent: long-term
Owners: []
RelatedFiles: []
ExternalSources: []
Summary: "Observed external-agent run fixture with immutable inputs, native transcript, acceptance checks, evaluator evidence, and corrected Codex parent/subagent identity semantics."
LastUpdated: 2026-07-15T10:48:00-04:00
WhatFor: "Use as the first Phase 0 agent-evaluation fixture for researchctl manifest, ledger, runner, evaluator, and adjudication implementation."
WhenToUse: "Read before implementing or testing the agent-evaluation adapter and before replaying the rag-session-attribution scenario."
---

# RAG session-attribution agent-evaluation fixture

This directory preserves the first observed external-agent run used to evaluate the `go-minitrace-transcript-analysis` skill. A fresh Pi worker running `umans-glm-5.2` had to identify which historical Pi or Codex session implemented recent work in `rag-evaluation-system`. The run completed successfully and then underwent a separate transcript-based process evaluation.

## What this fixture is

This is an **observed-run fixture**. It preserves enough material to:

- verify the worker's required answer and artifact contract;
- inspect the exact skill and prompt supplied to the worker;
- convert the worker's native Pi session again;
- rerun the saved worker and evaluator SQL;
- inspect launch failures and worker recovery;
- test future researchctl manifest, ledger, and adjudication contracts.

It is not yet a hermetic replay fixture. The original target repository and native Pi/Codex source stores are referenced by absolute path rather than copied in full. Those stores are mutable and now contain later investigation sessions that could leak the answer to a new worker.

## Observed run

- Worker session: `019f660a-3432-7af5-9d80-74180578f966`
- Model: `umans-glm-5.2`, high thinking
- Arm: skill plus diary
- Skill revision: `064f187`
- Duration: 510 seconds
- Turns: 33
- Tool calls: 48
- Tool failures: 1
- Evaluation score: 39/45

The worker correctly identified Codex session `019f4805-c991-70b3-ae0d-855c389d79d7` as the implementation session. It distinguished the auto-review and later Pi investigation sessions, matched transcript commit operations against Git history, and explained the repository's untracked RAG laboratory files.

## Important correction

The worker described three July 14 Codex sources as same-ID resume rollouts. Native `session_meta` disproves that description. They are distinct subagent sessions with unique `payload.id` values and a shared `parent_thread_id`. The current converter maps them to the parent normalized ID, which creates the archive-path collision. The attribution conclusion remains unchanged. The corrected evaluator report preserves this distinction.

## Directory structure

```text
rag-session-attribution-v1/
├── fixture-manifest.yaml
├── expected.json
├── environment.json
├── acceptance.sh
├── checksums.sha256
├── 01-fixture-guide.md
├── inputs/
│   ├── prompt.txt
│   └── skill-snapshot.tar
├── launch-attempts/
└── observed-run/
    ├── native-session.jsonl
    ├── worker-report.txt
    ├── diary.txt
    ├── evaluator-report.txt
    ├── worker-convert.json
    ├── queries/
    ├── meta-queries/
    └── meta-results/
```

## Run acceptance checks

```bash
./acceptance.sh
```

The script verifies required artifacts, worker session identity, normalized turn/tool counts, implementation/review/investigation IDs, source path, saved SQL count, evaluation score, and the parent/subagent correction.

To check another run with the same output contract:

```bash
./acceptance.sh /path/to/run-output
```

## Rebuild the worker minitrace archive

```bash
go-minitrace convert pi \
  --source-session observed-run/native-session.jsonl \
  --output-dir /tmp/rag-session-attribution-worker
```

Run a preserved evaluator query:

```bash
go-minitrace query run \
  --archive-glob '/tmp/rag-session-attribution-worker/active/*/*.minitrace.json' \
  --sql-file observed-run/meta-queries/02-failures.sql \
  --output json
```

## Artifact policy

The original 60 MB `events.jsonl` streaming-delta capture is excluded. The 300 KB native Pi session contains the observable behavior required for offline evaluation. Normalized worker archives are also excluded because they are rebuildable from the preserved native session; conversion metadata remains in `worker-convert.json`.

All preserved files are covered by `checksums.sha256`. Updating an observed artifact requires a new fixture version or an explicit appended correction; do not silently replace evidence.

## Next fixture work

1. Snapshot a bounded native-session source set and repository state so worker replay cannot read later reports.
2. Add baseline and skill-only arms with multiple repetitions.
3. Add a patched-skill regression run using revision `58bc1a3` or later.
4. Create a separate holdout scenario whose expected answer is unavailable to the worker.
5. Import the fixture through the future `researchctl-run-manifest/v1` path and preserve evaluator findings as candidate adjudications.
