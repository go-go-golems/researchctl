#!/usr/bin/env bash
set -euo pipefail

cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl

docmgr doctor --ticket RESEARCHCTL-006 --stale-after 30

remarquee upload bundle \
  ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/design-doc/01-xgoja-provider-support-implementation-guide.md \
  ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/sources/01-source-map.md \
  ttmp/2026/07/01/RESEARCHCTL-006--xgoja-provider-support-for-researchctl-javascript-modules/reference/01-investigation-diary.md \
  --name "RESEARCHCTL-006 xgoja Provider Support Guide" \
  --remote-dir "/ai/2026/07/01/RESEARCHCTL-006" \
  --toc-depth 2 \
  --non-interactive 2>&1
