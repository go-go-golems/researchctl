#!/usr/bin/env bash
set -euo pipefail

# Bookkeeping/upload command pattern used for RESEARCHCTL-003 design updates.
# This records the repeatable validation/upload flow. It is safe to run doctor;
# upload should be run only when a new bundle is intended.

cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl
TICKET=RESEARCHCTL-003
ROOT=ttmp/2026/07/01/RESEARCHCTL-003--codesign-go-go-goja-bindings-implementation-guide

docmgr doctor --ticket "$TICKET" --stale-after 30

# Upload pattern used after each substantial design update:
remarquee upload bundle \
  "$ROOT/design-doc/01-codesign-go-go-goja-bindings-implementation-guide.md" \
  "$ROOT/design-doc/02-composable-fluent-builder-api-examples.md" \
  "$ROOT/design-doc/03-requested-codesign-api-extensions.md" \
  "$ROOT/sources/01-source-map.md" \
  "$ROOT/reference/01-investigation-diary.md" \
  "$ROOT/tasks.md" \
  --name "RESEARCHCTL-003 Integrated Codesign Goja API Design" \
  --remote-dir "/ai/2026/07/01/RESEARCHCTL-003" \
  --toc-depth 2 \
  --non-interactive
