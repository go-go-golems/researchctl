#!/usr/bin/env bash
set -euo pipefail

# Phase 1 implementation provenance script.
# The assistant originally created the module files through shell heredocs.
# This script records the target file set and validation commands for that step.
# The exact current source of truth is the files in pkg/gojamodules/codesign.

cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl
mkdir -p pkg/gojamodules/codesign/testdata

printf 'Phase 1 codesign module files:\n'
printf '  - pkg/gojamodules/codesign/doc.go\n'
printf '  - pkg/gojamodules/codesign/module.go\n'
printf '  - pkg/gojamodules/codesign/typescript.go\n'
printf '  - pkg/gojamodules/codesign/convert.go\n'
printf '  - pkg/gojamodules/codesign/api.go\n'
printf '  - pkg/gojamodules/codesign/builders.go (next)\n'
printf '  - pkg/gojamodules/codesign/module_test.go (next)\n'
printf '  - pkg/gojamodules/codesign/testdata/codesign.d.ts.golden (next)\n'

printf '\nCurrent status:\n'
git status --short -- pkg/gojamodules/codesign

printf '\nAfter implementation, validate with:\n'
printf '  gofmt -w pkg/gojamodules/codesign\n'
printf '  GOWORK=off go test ./pkg/gojamodules/codesign -count=1\n'
printf '  GOWORK=off go test ./pkg/gojamodules/... -count=1\n'
printf '  GOWORK=off go test ./... -count=1\n'
printf '  make logcopter-generate && make logcopter-check\n'
