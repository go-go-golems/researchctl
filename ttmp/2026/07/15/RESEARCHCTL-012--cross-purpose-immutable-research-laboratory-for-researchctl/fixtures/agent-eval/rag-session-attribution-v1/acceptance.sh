#!/usr/bin/env bash
set -euo pipefail

FIXTURE_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
RUN_DIR="${1:-${FIXTURE_DIR}/observed-run}"
EXPECTED="${FIXTURE_DIR}/expected.json"

python3 - "${EXPECTED}" "${RUN_DIR}" <<'PY'
import json
import pathlib
import sys

expected_path = pathlib.Path(sys.argv[1])
run_dir = pathlib.Path(sys.argv[2])
expected = json.loads(expected_path.read_text())

failures = []
checks = []

def check(name, condition, detail):
    checks.append({"name": name, "passed": bool(condition), "detail": detail})
    if not condition:
        failures.append(name)

report_path = run_dir / "worker-report.txt"
evaluator_path = run_dir / "evaluator-report.txt"
session_path = run_dir / "native-session.jsonl"
diary_path = run_dir / "diary.txt"
queries_dir = run_dir / "queries"
convert_path = run_dir / "worker-convert.json"

for path in [report_path, evaluator_path, session_path, diary_path, convert_path]:
    check(f"artifact:{path.name}", path.is_file() and path.stat().st_size > 0,
          str(path))

report = report_path.read_text() if report_path.is_file() else ""
evaluator = evaluator_path.read_text() if evaluator_path.is_file() else ""

implementation = expected["implementation"]
check("implementation-session-id",
      implementation["session_id"] in report,
      implementation["session_id"])
check("implementation-source-path",
      implementation["source_path"] in report,
      implementation["source_path"])
check("implementation-framework",
      "Codex" in report,
      "Codex")
check("review-session-role",
      expected["review"]["session_id"] in report and "REVIEWER" in report,
      expected["review"]["session_id"])
check("investigation-session-role",
      expected["investigation"]["session_id"] in report and "INVESTIGATION" in report,
      expected["investigation"]["session_id"])
check("confidence",
      "Very high" in report or "VERY HIGH" in report,
      "very high confidence")

query_count = len(list(queries_dir.glob("*.sql"))) if queries_dir.is_dir() else 0
check("saved-worker-queries",
      query_count >= expected["required_worker_queries"],
      f"found {query_count}")

first_line = ""
if session_path.is_file():
    with session_path.open() as f:
        first_line = f.readline()
try:
    session_meta = json.loads(first_line)
except json.JSONDecodeError:
    session_meta = {}
check("worker-session-id",
      session_meta.get("id") == expected["worker_session_id"],
      str(session_meta.get("id")))

try:
    conversion = json.loads(convert_path.read_text())
except (json.JSONDecodeError, FileNotFoundError):
    conversion = []
session_rows = [row for row in conversion if row.get("session_id")]
check("worker-turn-count",
      bool(session_rows) and session_rows[0].get("turn_count") == expected["expected_worker_turns"],
      str(session_rows[0].get("turn_count") if session_rows else None))
check("worker-tool-call-count",
      bool(session_rows) and session_rows[0].get("tool_call_count") == expected["expected_worker_tool_calls"],
      str(session_rows[0].get("tool_call_count") if session_rows else None))

check("evaluation-score",
      expected["expected_evaluation_score"] in evaluator,
      expected["expected_evaluation_score"])
check("parent-subagent-correction",
      "Post-evaluation correction: Codex child identity" in evaluator,
      "corrected parent/subagent normalization diagnosis")

result = {
    "scenario_id": expected["scenario_id"],
    "run_dir": str(run_dir),
    "passed": not failures,
    "passed_checks": sum(1 for c in checks if c["passed"]),
    "total_checks": len(checks),
    "failures": failures,
    "checks": checks,
}
print(json.dumps(result, indent=2))
if failures:
    raise SystemExit(1)
PY
