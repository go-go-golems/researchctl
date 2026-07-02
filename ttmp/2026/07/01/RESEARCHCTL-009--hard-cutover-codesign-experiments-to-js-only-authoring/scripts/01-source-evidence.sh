#!/usr/bin/env bash
set -euo pipefail
cd "$(git rev-parse --show-toplevel)"
echo "== CLI YAML input surface =="
nl -ba cmd/researchctl/cmds/experiment.go | sed -n '30,170p'
echo "== RunSpec YAML codec and validation =="
nl -ba pkg/codesign/spec/types.go | sed -n '21,150p'
echo "== Artifact writer currently emits YAML run spec and JSON manifest =="
nl -ba pkg/codesign/artifacts/manifest.go | sed -n '32,210p'
echo "== Go sweep execution bypasses JS callback registry =="
nl -ba pkg/codesign/sweeps/sweeps.go | sed -n '21,145p'
echo "== JS module exports and callback-aware run path =="
nl -ba pkg/gojamodules/codesign/module.go | sed -n '25,42p'
nl -ba pkg/gojamodules/codesign/api.go | sed -n '32,62p'
echo "== JS builders expose function-valued devices, policies, metrics =="
nl -ba pkg/gojamodules/codesign/builders.go | sed -n '12,115p'
nl -ba pkg/gojamodules/codesign/builders.go | sed -n '292,318p'
echo "== Callback registry implementation =="
nl -ba pkg/gojamodules/codesign/callbacks.go | sed -n '14,85p'
echo "== xgoja provider modules =="
nl -ba pkg/xgoja/providers/researchctl/researchctl.go | sed -n '17,34p'
echo "== Shared JS-first runtime constraints =="
nl -ba experiments-js/SHARED-BRIEF.md | sed -n '1,60p'
