#!/usr/bin/env bash
set -euo pipefail
cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl

gofmt -w pkg/codesign cmd/researchctl/cmds pkg/gojamodules/codesign
GOWORK=off go test ./pkg/codesign/... ./cmd/researchctl/cmds ./pkg/gojamodules/codesign -count=1
make logcopter-generate
make logcopter-check
docmgr doctor --ticket RESEARCHCTL-003 --stale-after 30
