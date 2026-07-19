#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../../../../../.." && pwd)"
cd "$ROOT"

OUT="ttmp/2026/07/02/RESEARCHCTL-010--workbench-experiment-example-browser-and-path-runner/sources/01-source-evidence.txt"
mkdir -p "$(dirname "$OUT")"

{
  echo "# RESEARCHCTL-010 source evidence"
  echo "# generated: $(date -u +%Y-%m-%dT%H:%M:%SZ)"
  echo

  echo "## Workbench backend routing"
  nl -ba pkg/workbench/server/workbench.go | sed -n '1,130p'
  echo

  echo "## Workbench backend file and project handlers"
  nl -ba pkg/workbench/server/workbench.go | sed -n '130,360p'
  echo

  echo "## Workbench path safety"
  nl -ba pkg/workbench/server/paths.go | sed -n '1,120p'
  echo

  echo "## Workbench server and REPL mount"
  nl -ba pkg/workbench/server/server.go | sed -n '1,230p'
  echo

  echo "## Serve command"
  nl -ba cmd/researchctl/cmds/serve.go | sed -n '1,100p'
  echo

  echo "## Existing workbench tests"
  nl -ba pkg/workbench/server/server_test.go | sed -n '1,270p'
  echo

  echo "## Frontend app state and preset UI"
  nl -ba web/workbench/src/App.tsx | sed -n '1,330p'
  echo

  echo "## Frontend static presets"
  nl -ba web/workbench/src/presets.ts | sed -n '1,260p'
  echo

  echo "## Frontend workbench API client"
  nl -ba web/workbench/src/api/workbench.ts | sed -n '1,180p'
  echo

  echo "## Frontend REPL API client"
  nl -ba web/workbench/src/api/replapi.ts | sed -n '1,160p'
  echo

  echo "## Experiment JS runner"
  nl -ba pkg/codesign/experimentjs/runner.go | sed -n '1,260p'
  echo

  echo "## Experiment CLI run command"
  nl -ba cmd/researchctl/cmds/experiment.go | sed -n '1,220p'
  echo

  echo "## Representative experiment using context and helper require"
  nl -ba experiments-js/ch10-pipelining/pipelined-overlap.js | sed -n '1,180p'
  echo

  echo "## Shared helper provenance"
  nl -ba experiments-js/lib/devices.js | sed -n '1,140p'
  echo

  echo "## Existing experiment catalog"
  find experiments-js -path 'experiments-js/ch*/*.js' | sort
} > "$OUT"

echo "$OUT"
