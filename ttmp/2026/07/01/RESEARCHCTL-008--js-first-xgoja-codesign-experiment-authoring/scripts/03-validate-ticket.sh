#!/usr/bin/env bash
# Validate ticket docs and the two executable source-review/proof scripts.
set -euo pipefail

_d="$(cd "$(dirname "$0")" && pwd)"
while [ "$_d" != / ] && [ ! -f "$_d/go.mod" ]; do _d="$(dirname "$_d")"; done
REPO_ROOT="$_d"
cd "$REPO_ROOT"

bash ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/scripts/01-source-review-and-xgoja-surface.sh >/tmp/researchctl-008-source-review.txt
bash ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/scripts/02-run-js-first-pipelined-smoke.sh >/tmp/researchctl-008-pipelined-smoke.txt
docmgr doctor --ticket RESEARCHCTL-008 --stale-after 30
printf 'OK: RESEARCHCTL-008 validation passed\n'
