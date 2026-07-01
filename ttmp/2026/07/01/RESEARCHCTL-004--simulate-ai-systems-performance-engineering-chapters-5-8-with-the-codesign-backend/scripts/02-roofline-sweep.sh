#!/usr/bin/env bash
# Sweep the arithmetic intensity (AI = computeUnits / bytesTransferred) of a
# single GPU stage and print the compute-time vs transfer-time breakdown.
#
# This reproduces, in the simulator, the Chapter 6 roofline idea: for a
# bandwidth_device, task duration = setupNs + transfer + compute where
#   transfer = ceil((bytesIn+bytesOut)/bandwidthBytesPerNs)
#   compute  = ceil(computeUnits/computeUnitsPerNs)
# As AI grows, the device transitions from transfer-dominated (memory-bound)
# to compute-dominated (compute-bound). The crossover (ridge point) is where
# transfer == compute.
#
# Usage:
#   ./02-roofline-sweep.sh [path/to/researchctl-binary]
set -euo pipefail

RESEARCHCTL="${1:-/tmp/researchctl}"
HERE="$(cd "$(dirname "$0")" && pwd)"
BASE="$HERE/01-roofline-arithmetic-intensity.yaml"
OUT="$(mktemp -d)"

if [ ! -x "$RESEARCHCTL" ]; then
  echo "building researchctl..." >&2
  ( cd "$HERE/../../../../../.." && GOWORK=off go build -o "$RESEARCHCTL" ./cmd/researchctl ) || {
    echo "ERROR: could not build researchctl. Pass the binary path as \$1." >&2; exit 1; }
fi

# bandwidth_device config: computeUnitsPerNs=20, bandwidthBytesPerNs=8, setupNs=1000
COMP_PER_NS=20
BW_PER_NS=8
SETUP_NS=1000

printf "%-8s %-10s %-10s %-10s %-12s %-12s %-10s\n" \
  "bytesIn" "bytesOut" "CU" "AI" "transferNs" "computeNs" "regime"

for cu in 200 500 1000 2000 4000 8000 16000 32000; do
  for bin_bout in "1024 128" "16384 2048"; do
    set -- $bin_bout
    BIN=$1; BOUT=$2
    BYTES=$((BIN+BOUT))
    # arithmetic intensity = FLOPs per byte
    AI=$(awk "BEGIN{printf \"%.3f\", $cu/$BYTES}")
    TRANSFER=$(awk "BEGIN{printf \"%d\", ($BYTES + $BW_PER_NS - 1)/$BW_PER_NS}")
    COMPUTE=$(awk "BEGIN{printf \"%d\", ($cu + $COMP_PER_NS - 1)/$COMP_PER_NS}")
    if [ "$TRANSFER" -gt "$COMPUTE" ]; then REGIME="memory-bound"; else REGIME="compute-bound"; fi

    # materialize a run spec with these numbers
    RUN="$OUT/run-cu${cu}-b${BIN}.yaml"
    sed -e "s/computeUnits: 8000/computeUnits: $cu/" \
        -e "s/bytesIn: 1024/bytesIn: $BIN/" \
        -e "s/bytesOut: 128/bytesOut: $BOUT/" "$BASE" > "$RUN"

    "$RESEARCHCTL" experiment run "$RUN" --out "$OUT" --run-id "cu${cu}-b${BIN}" >/dev/null 2>&1 || true

    printf "%-8s %-10s %-10s %-10s %-12s %-12s %-10s\n" \
      "$BIN" "$BOUT" "$cu" "$AI" "$TRANSFER" "$COMPUTE" "$REGIME"
  done
done

echo
echo "Artifacts under: $OUT"
