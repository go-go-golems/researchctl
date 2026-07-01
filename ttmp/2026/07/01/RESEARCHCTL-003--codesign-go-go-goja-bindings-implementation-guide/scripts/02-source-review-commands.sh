#!/usr/bin/env bash
set -euo pipefail

# Commands used to inspect the current Go runtime, go-go-goja module patterns,
# and original zip prototype source material for RESEARCHCTL-003.

REPO=/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl
GOJA=/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/go-go-goja
BUNDLE="$REPO/ttmp/2026/06/30/RESEARCHCTL-002--cpu-gpu-codesign-experiment-implementation-guide/sources/codesign-researchctl-bundle"

cd "$REPO"

printf '\n== Existing researchctl goja module ==\n'
ls -R pkg/gojamodules/researchctl
rg -n 'modules.Register|TypeScriptModule|runSpec|require\("researchctl"\)' pkg/gojamodules/researchctl pkg/research/projectio examples/jsverbs -S || true

printf '\n== Current codesign Go runtime ==\n'
find pkg/codesign -maxdepth 2 -type f | sort
rg -n 'type RunSpec|type WorkloadSpec|type Device interface|func \(i \*Interpreter\) Run|type RunManifest' pkg/codesign pkg/research/experimentrun cmd/researchctl/cmds -S

printf '\n== Original bundle IDE/prototype files ==\n'
find "$BUNDLE" -maxdepth 3 -type f | sort | sed "s#^$BUNDLE/##"
rg -n 'createResearch|AppBuilder|TopologyBuilder|WorkloadBuilder|runExperimentSim|writeRunManifest' "$BUNDLE" -S

printf '\n== go-go-goja REPL/API references ==\n'
rg -n 'type App struct|func NewHandler|type EvaluateResponse|type CellReport' "$GOJA/pkg/replapi" "$GOJA/pkg/replhttp" "$GOJA/pkg/replsession" -S
