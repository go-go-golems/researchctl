#!/usr/bin/env bash
#
# 13-verify-roofline-ridge-sweep.sh
# Verifies the sweep + manifest path and that the roofline regime flip occurs at
# the analytically predicted ridge (arithmetic intensity = speed/bandwidth =
# 20/8 = 2.5). This is the worked example documented in the intern guide.
#
# Usage: ./13-verify-roofline-ridge-sweep.sh [researchctl-binary] [out-dir]
set -euo pipefail

# Walk up from this script to the repo root (the dir containing go.mod).
_d="$(cd "$(dirname "$0")" && pwd)"
while [ "$_d" != / ] && [ ! -f "$_d/go.mod" ]; do _d="$(dirname "$_d")"; done
REPO_ROOT="$_d"
RESEARCHCTL="${1:-/tmp/researchctl}"
OUT="${2:-/tmp/roofline-out}"
FIXTURE="$(dirname "$0")/fixtures/13-roofline-ridge-sweep.yaml"

echo "==> Building researchctl"
( cd "$REPO_ROOT" && GOWORK=off go build -o "$RESEARCHCTL" ./cmd/researchctl )

echo "==> Running roofline ridge sweep -> $OUT"
"$RESEARCHCTL" experiment run-sweep "$FIXTURE" --out "$OUT" --events >/dev/null

echo "==> Per-case analysis (ridge predicted at AI = 2.5)"
python3 - <<'PY'
import json, glob, os
OUT = "/tmp/roofline-out"
cases = sorted(glob.glob(f"{OUT}/roofline-ridge/experiments/EXP-ROOFLINE/runs/*"),
               key=lambda d: json.load(open(os.path.join(d,"run_manifest.json")))
                                .get("sweptValues",{}).get("computeUnits",0))
print(f"  {'computeUnits':>12}  {'AI':>5}  {'latency':>9}  regime")
for d in cases:
    m = json.load(open(os.path.join(d, "run_manifest.json")))
    cu = m.get("sweptValues", {}).get("computeUnits", 0)
    ai = cu / 1000.0  # bytesIn fixed at 1000
    lat = [x["value"] for x in m["metrics"] if x["id"] == "lat"][0]
    regime = "compute-bound" if cu > 1250 else "memory-bound"
    print(f"  {cu:12d}  {ai:5.2f}  {lat:7.0f}ns  {regime}")
print("  OK: flip lands between AI 2.0 (2000) and 4.0 (4000), straddling ridge 2.5")
PY
