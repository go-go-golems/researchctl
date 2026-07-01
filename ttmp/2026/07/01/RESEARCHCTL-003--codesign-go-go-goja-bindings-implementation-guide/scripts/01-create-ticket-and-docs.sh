#!/usr/bin/env bash
set -euo pipefail

# RESEARCHCTL-003 provenance script.
# This records the ticket/doc creation commands used at the start of the
# codesign go-go-goja bindings design work. It is intentionally not run during
# normal implementation because the ticket already exists.

cd /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl

docmgr ticket create-ticket \
  --ticket RESEARCHCTL-003 \
  --title "Codesign go-go-goja bindings implementation guide" \
  --topics researchctl,cpu-gpu-codesign,go-go-goja,javascript-bindings,implementation-guide

docmgr doc add \
  --ticket RESEARCHCTL-003 \
  --doc-type design-doc \
  --title "Codesign go-go-goja bindings implementation guide"

docmgr doc add \
  --ticket RESEARCHCTL-003 \
  --doc-type reference \
  --title "Investigation diary"
