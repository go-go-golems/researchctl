#!/usr/bin/env bash
#
# 02-run-js-first-pipelined-smoke.sh
# Executes a standalone JS-first xgoja experiment that defines a custom
# jsDevice for transfer/compute overlap and writes artifacts. This is the proof
# fixture for the proposed JS-first experiment-authoring architecture.
set -euo pipefail

_d="$(cd "$(dirname "$0")" && pwd)"
while [ "$_d" != / ] && [ ! -f "$_d/go.mod" ]; do _d="$(dirname "$_d")"; done
REPO_ROOT="$_d"
cd "$REPO_ROOT"

HOST="./dist/researchctl-jsverbs"
if [ ! -x "$HOST" ]; then
  echo "missing $HOST; build it with: xgoja build -f examples/xgoja/researchctl-jsverbs/xgoja.yaml" >&2
  exit 1
fi

SCRIPT="ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/scripts/fixtures/02-pipelined-overlap.js"
"$HOST" run "$SCRIPT"

printf '\n== written artifacts ==\n'
find /tmp/researchctl-008-js-first-pipelined -maxdepth 5 -type f | sort
