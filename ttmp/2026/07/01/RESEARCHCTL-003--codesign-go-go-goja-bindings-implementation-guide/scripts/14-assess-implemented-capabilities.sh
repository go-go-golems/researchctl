#!/usr/bin/env bash
#
# 14-assess-implemented-capabilities.sh
# Honest capability assessment: greps the Go source to report which device,
# policy, metric, and workload types are ACTUALLY registered as built-ins,
# versus the device families requested in 03-requested-codesign-api-extensions.md.
# This is the gap analysis that grounded the intern guide's honesty section.
#
# Run this whenever the implemented surface changes to keep the capability
# matrix in the intern guide (doc 04, section 13.1) accurate.
set -euo pipefail

# Walk up from this script to the repo root (the dir containing go.mod).
_d="$(cd "$(dirname "$0")" && pwd)"
while [ "$_d" != / ] && [ ! -f "$_d/go.mod" ]; do _d="$(dirname "$_d")"; done
REPO_ROOT="$_d"
PKG="$REPO_ROOT/pkg/codesign"

echo "==> Built-in device types (registered in devices/devices.go)"
grep -oE 'Type[A-Za-z]+\s+=\s+"[a-z_]+"' "$PKG/devices/devices.go" | grep -oE '"[a-z_]+"' | sed 's/^/  /'

echo ""
echo "==> Device-family presets (devicefamilies/families.go) — note: all wrap the above 2 types"
grep -oE 'Type: "[a-z_]+"' "$PKG/devicefamilies/families.go" | sort -u | sed 's/^/  /'

echo ""
echo "==> Built-in workload types (workloads/workloads.go)"
grep -oE 'Type[A-Za-z]+\s+=\s+"[a-z_]+"' "$PKG/workloads/workloads.go" | grep -oE '"[a-z_]+"' | sed 's/^/  /'

echo ""
echo "==> Built-in policy types (policies/policies.go)"
grep -oE 'Type[A-Za-z]+\s+=\s+"[a-z_]+"' "$PKG/policies/policies.go" | grep -oE '"[a-z_]+"' | sed 's/^/  /'

echo ""
echo "==> Built-in metric types (metrics/metrics.go)"
grep -oE 'Type[A-Za-z]+\s+=\s+"[a-z_]+"' "$PKG/metrics/metrics.go" | grep -oE '"[a-z_]+"' | sed 's/^/  /'

echo ""
echo "==> JS callback types (gojamodules/codesign/callbacks.go)"
grep -oE 'callback[A-Za-z]+Type = "[a-z_]+"' "$REPO_ROOT/pkg/gojamodules/codesign/callbacks.go" | sed 's/^/  /'

echo ""
echo "==> Requested device families NOT in devices/ (still only stage metadata or JS callbacks):"
for family in multi_slot_device access_pattern_device divergence_device pipelined_device; do
  if grep -rq "\"$family\"" "$PKG/devices/" 2>/dev/null; then
    echo "  $family: IMPLEMENTED as Go device"
  else
    echo "  $family: NOT a Go device (expressible via js_device / stage metadata only)"
  fi
done

echo ""
echo "==> Comparison reductions (compare/compare.go)"
grep -oE 'func [A-Za-z]+\(' "$PKG/compare/compare.go" | sed 's/^/  /'
echo "  (only CompareMetric + Reductions; crossover_point/regime NOT built-in)"
