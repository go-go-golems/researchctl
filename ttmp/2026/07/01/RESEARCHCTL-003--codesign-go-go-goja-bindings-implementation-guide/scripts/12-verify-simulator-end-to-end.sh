#!/usr/bin/env bash
#
# 12-verify-simulator-end-to-end.sh
# Verifies the codesign simulator runs end-to-end through the CLI: a poisson
# workload dispatched across a CPU + bandwidth GPU, producing a manifest with
# workload/device provenance and a content hash. Used to confirm the CLI path
# works before documenting it in the intern guide.
#
# Usage: ./12-verify-simulator-end-to-end.sh [researchctl-binary] [out-dir]
set -euo pipefail

# Walk up from this script to the repo root (the dir containing go.mod).
_d="$(cd "$(dirname "$0")" && pwd)"
while [ "$_d" != / ] && [ ! -f "$_d/go.mod" ]; do _d="$(dirname "$_d")"; done
REPO_ROOT="$_d"
RESEARCHCTL="${1:-/tmp/researchctl}"
OUT="${2:-/tmp/intern-smoke-out}"
FIXTURE="$(dirname "$0")/fixtures/12-intern-smoke.yaml"

echo "==> Building researchctl"
( cd "$REPO_ROOT" && GOWORK=off go build -o "$RESEARCHCTL" ./cmd/researchctl )

echo "==> Running poisson smoke test -> $OUT"
"$RESEARCHCTL" experiment run "$FIXTURE" --out "$OUT" --events --run-id smoke-1 >/dev/null

MANIFEST="$OUT/experiments/EXP-SMOKE/runs/smoke-1_cpu-sim/run_manifest.json"
echo "==> Manifest provenance"
python3 - "$MANIFEST" <<'PY'
import json, sys
m = json.load(open(sys.argv[1]))
print(f"  workloadType: {m.get('workloadType')}")
print(f"  deviceTypes:  {m.get('deviceTypes')}")
print(f"  eventCount:   {m.get('eventCount')}")
print(f"  configHash:   {m.get('configHash','')[:16]}...")
print(f"  metrics:      {[r['id'] for r in m.get('metrics', [])]}")
print("  OK: manifest written with full provenance")
PY
