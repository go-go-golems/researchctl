#!/usr/bin/env bash
set -euo pipefail

cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl

GOWORK=off go test ./pkg/xgoja/providers/researchctl ./pkg/gojamodules/... -count=1
GOWORK=off go test ./... -count=1
make logcopter-check
make lint
xgoja doctor -f examples/xgoja/researchctl-jsverbs/xgoja.yaml
xgoja gen-dts -f examples/xgoja/researchctl-jsverbs/xgoja.yaml --out /tmp/researchctl-jsverbs.d.ts
xgoja build -f examples/xgoja/researchctl-jsverbs/xgoja.yaml
./dist/researchctl-jsverbs verbs research validate-fixture-project
./dist/researchctl-jsverbs verbs codesign run-canonical

docmgr doctor --ticket RESEARCHCTL-006 --stale-after 30
