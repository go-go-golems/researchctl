#!/usr/bin/env bash
#
# 01-source-review-and-xgoja-surface.sh
# Captures the source-review commands used to ground the JS-first/xgoja design.
# It lists the provider files, selected xgoja host commands, and the key docs
# that separate project-graph loading from side-effectful experiment execution.
set -euo pipefail

_d="$(cd "$(dirname "$0")" && pwd)"
while [ "$_d" != / ] && [ ! -f "$_d/go.mod" ]; do _d="$(dirname "$_d")"; done
REPO_ROOT="$_d"
cd "$REPO_ROOT"

printf '== xgoja provider files ==\n'
find pkg/xgoja/providers/researchctl -maxdepth 3 -type f | sort

printf '\n== example xgoja spec ==\n'
sed -n '1,120p' examples/xgoja/researchctl-jsverbs/xgoja.yaml

printf '\n== generated host commands ==\n'
./dist/researchctl-jsverbs --help | sed -n '1,80p'

printf '\n== generated host run help ==\n'
./dist/researchctl-jsverbs run --help | sed -n '1,80p'

printf '\n== selected module docs mention xgoja ==\n'
grep -Rni "xgoja" cmd/researchctl/doc pkg/xgoja/providers/researchctl/doc examples/xgoja/researchctl-jsverbs/README.md | head -40
