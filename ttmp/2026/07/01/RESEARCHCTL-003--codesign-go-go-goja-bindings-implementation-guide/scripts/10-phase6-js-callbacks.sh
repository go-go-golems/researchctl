#!/usr/bin/env bash
set -euo pipefail
cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl

gofmt -w pkg/gojamodules/codesign
GOWORK=off go test ./pkg/gojamodules/codesign -count=1
GOWORK=off go test ./pkg/codesign/... ./pkg/gojamodules/... -count=1
make logcopter-generate
make logcopter-check
docmgr doctor --ticket RESEARCHCTL-003 --stale-after 30
