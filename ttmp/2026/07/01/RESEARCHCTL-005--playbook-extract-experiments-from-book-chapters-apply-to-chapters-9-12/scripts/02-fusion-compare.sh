#!/usr/bin/env bash
# Chapter 9 kernel-fusion comparison: unfused (2 serial stages with an
# intermediate round-trip) vs fused (1 stage). Prints latency and the analytic
# arithmetic-intensity check.
#
# Per the playbook: vary ONE thing (fusion vs not), verify the simulated
# ordering matches the analytic prediction, THEN trust the result.
#
# bandwidth_device: speed=20 (computeUnitsPerNs), bandwidthBytesPerNs=8, setupNs=200
# transfer = ceil(bytes/bw); compute = ceil(cu/speed); duration = setup + transfer + compute
set -euo pipefail
RESEARCHCTL="${1:-/tmp/researchctl}"
HERE="$(cd "$(dirname "$0")" && pwd)"
OUT="$(mktemp -d)"

[ -x "$RESEARCHCTL" ] || { echo "build researchctl first (GOWORK=off go build -o /tmp/researchctl ./cmd/researchctl)"; exit 1; }

BW=8; SPEED=20; SETUP=200

# --- Fused: 1 stage. cu=4000, bytesIn=1024, bytesOut=512 -> bytes=1536 ---
FUSED="$OUT/fused.yaml"
cp "$HERE/01-kernel-fusion.yaml" "$FUSED"
f_bytes=1536; f_cu=4000
f_transfer=$(awk "BEGIN{printf \"%d\", ($f_bytes+$BW-1)/$BW}")
f_compute=$(awk "BEGIN{printf \"%d\", ($f_cu+$SPEED-1)/$SPEED}")
f_dur=$((SETUP + f_transfer + f_compute))
f_ai=$(awk "BEGIN{printf \"%.3f\", $f_cu/$f_bytes}")

# --- Unfused: 2 stages. stage1: cu=2000, bytesIn=1024, bytesOut=512 (intermediate).
#                       stage2: cu=2000, bytesIn=512 (reads intermediate), bytesOut=512 ---
UNFUSED="$OUT/unfused.yaml"
cat > "$UNFUSED" <<EOF
schemaVersion: 1
kind: CodesignRun
name: unfused (ch9)
experimentId: EXP-FUSION-CH9
backend: cpu-sim
topology:
  devices:
    - id: gpu0
      type: bandwidth_device
      config: { speed: 20, bandwidthBytesPerNs: 8, setupNs: 200 }
workload:
  type: fixed
  count: 64
  interarrivalNs: 0
  stages:
    - id: s1
      computeUnits: 2000
      bytesIn: 1024
      bytesOut: 512
      supportedDevices: [gpu0]
    - id: s2
      computeUnits: 2000
      bytesIn: 512
      bytesOut: 512
      supportedDevices: [gpu0]
policy: { id: only_gpu, type: first_available }
metrics:
  - { id: latency_p95, type: latency_p95 }
  - { id: request_count, type: request_count }
EOF
# unfused per-request bytes touched = 1024 + 512 (s1 out) + 512 (s2 in) + 512 (s2 out) = 2560
# unfused total computeUnits = 4000 (2000+2000)
u_bytes=2560; u_cu=4000
u_transfer=$(awk "BEGIN{printf \"%d\", ($u_bytes+$BW-1)/$BW}")
u_compute=$(awk "BEGIN{printf \"%d\", ($u_cu+$SPEED-1)/$SPEED}")
# unfused has TWO setup overheads (one per stage)
u_dur=$((SETUP*2 + u_transfer + u_compute))
u_ai=$(awk "BEGIN{printf \"%.3f\", $u_cu/$u_bytes}")

printf "%-10s %-8s %-8s %-10s %-10s %-12s %-8s\n" variant bytes cu AI transferNs durationNs latency_p95
"$RESEARCHCTL" experiment run "$FUSED"   --out "$OUT" --run-id fused   >/dev/null 2>&1 || true
"$RESEARCHCTL" experiment run "$UNFUSED" --out "$OUT" --run-id unfused >/dev/null 2>&1 || true
f_lat=$(python3 -c "import json,glob;print(next(m['value'] for m in json.load(open(glob.glob('$OUT/experiments/*/runs/fused_cpu-sim/run_manifest.json')[0]))['metrics'] if m['id']=='latency_p95'))" 2>/dev/null||echo "?")
u_lat=$(python3 -c "import json,glob;print(next(m['value'] for m in json.load(open(glob.glob('$OUT/experiments/*/runs/unfused_cpu-sim/run_manifest.json')[0]))['metrics'] if m['id']=='latency_p95'))" 2>/dev/null||echo "?")

printf "%-10s %-8s %-8s %-10s %-10s %-12s %-8s\n" fused   "$f_bytes" "$f_cu" "$f_ai" "$f_transfer" "$f_dur" "$f_lat"
printf "%-10s %-8s %-8s %-10s %-10s %-12s %-8s\n" unfused "$u_bytes" "$u_cu" "$u_ai" "$u_transfer" "$u_dur" "$u_lat"
echo
echo "Predicted (analytic): fused AI ($f_ai) > unfused AI ($u_ai) -> fused latency should be lower."
echo "Artifacts: $OUT"
