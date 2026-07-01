#!/usr/bin/env bash
set -euo pipefail
cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl

GOWORK=off go test ./... -count=1
make test
make logcopter-check
make lint
docmgr doctor --ticket RESEARCHCTL-003 --stale-after 30
