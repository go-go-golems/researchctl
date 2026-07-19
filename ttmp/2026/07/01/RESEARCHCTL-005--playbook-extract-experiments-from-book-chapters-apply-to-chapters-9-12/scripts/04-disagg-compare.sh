#!/usr/bin/env bash
# Chapter 17 disaggregated prefill/decode: colocated (1 shared device) vs
# disaggregated (prefill device + decode device + KV transfer stage).
# Prints p95 latency, request count, and goodput (requests completed within
# a latency SLO). Per the playbook: vary ONE thing (topology), verify the
# simulated ordering matches the analytic prediction (disaggregated < colocated
# latency, because the heavy prefill no longer blocks decode on the same slot).
set -euo pipefail
RESEARCHCTL="${1:-/tmp/researchctl}"
HERE="$(cd "$(dirname "$0")" && pwd)"
OUT="$(mktemp -d)"
[ -x "$RESEARCHCTL" ] || { echo "build researchctl first"; exit 1; }

# Latency SLO for "goodput" (ns). Generous; the point is the relative ordering.
SLO_NS=30000

# --- Colocated baseline (single shared device) ---
CO="$OUT/colocated.yaml"
cp "$HERE/03-disaggregated-pd.yaml" "$CO"
"$RESEARCHCTL" experiment run "$CO" --out "$OUT" --events --run-id colocated >/dev/null 2>&1 || true

# --- Disaggregated: prefill device (fast compute) + decode device (high bw) + KV transfer ---
DG="$OUT/disaggregated.yaml"
cat > "$DG" <<EOF
schemaVersion: 1
kind: CodesignRun
name: disaggregated PD goodput (ch17) - disaggregated
experimentId: EXP-DISAGG-CH17
backend: cpu-sim
topology:
  devices:
    - id: prefill0
      type: bandwidth_device
      config: { speed: 30, bandwidthBytesPerNs: 8, setupNs: 200 }
    - id: decode0
      type: bandwidth_device
      config: { speed: 12, bandwidthBytesPerNs: 16, setupNs: 100 }
workload:
  type: fixed
  count: 40
  interarrivalNs: 1200
  stages:
    - id: prefill
      computeUnits: 12000
      bytesIn: 4096
      bytesOut: 2048
      supportedDevices: [prefill0]
    - id: kv_transfer
      computeUnits: 200
      bytesIn: 2048
      bytesOut: 2048
      supportedDevices: [decode0]
    - id: decode
      computeUnits: 800
      bytesIn: 2048
      bytesOut: 128
      supportedDevices: [decode0]
policy: { id: bystage, type: first_available }
metrics:
  - { id: latency_p95, type: latency_p95 }
  - { id: request_count, type: request_count }
EOF
"$RESEARCHCTL" experiment run "$DG" --out "$OUT" --events --run-id disaggregated >/dev/null 2>&1 || true

extract() { python3 -c "import json,glob,sys
try:
  m=json.load(open(glob.glob('$OUT/experiments/*/runs/$1_cpu-sim/run_manifest.json')[0]))['metrics']
  lat=next(x['value'] for x in m if x['id']=='latency_p95')
  cnt=next(x['value'] for x in m if x['id']=='request_count')
  print(lat,cnt)
except Exception as e:
  print('?',0)
" 2>/dev/null; }

# Goodput from events: count request_completed events with latencyNs <= SLO
goodput() {
python3 -c "
import json,glob
try:
  ev=open(glob.glob('$OUT/experiments/*/runs/$1_cpu-sim/events.jsonl')[0]).read().strip().split(chr(10))
  n=0
  for line in ev:
    e=json.loads(line)
    if e.get('eventType')=='request_completed':
      if e.get('metadata',{}).get('latencyNs',1e18)<=$SLO_NS: n+=1
  print(n)
except Exception:
  print(0)
"
}

c_lat=$(extract colocated | awk '{print $1}')
c_good=$(goodput colocated)
d_lat=$(extract disaggregated | awk '{print $1}')
d_good=$(goodput disaggregated)

printf "%-15s %-14s %-10s\n" variant latency_p95 goodput_le_${SLO_NS}ns
printf "%-15s %-14s %-10s\n" colocated    "$c_lat" "$c_good/40"
printf "%-15s %-14s %-10s\n" disaggregated "$d_lat" "$d_good/40"
echo
echo "Predicted (analytic): disaggregated latency should be lower because the heavy"
echo "prefill no longer occupies the single slot that decode needs; the decode device"
echo "runs the light decode stage on its own slot. Goodput (within SLO) should rise."
echo "Artifacts: $OUT"
