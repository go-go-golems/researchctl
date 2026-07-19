#!/usr/bin/env bash
set -euo pipefail

repo_root="$(git rev-parse --show-toplevel)"
ticket_rel="ttmp/2026/07/17/RESEARCHCTL-014--composable-javascript-rag-dsl-v2-and-researchctl-experimentation-framework"
ticket="$repo_root/$ticket_rel"

cd "$repo_root"

required_phases=(
  "Phase 0 — Baseline"
  "Phase 1 — Generic researchctl"
  "Phase 2 — Canonical RAG contract"
  "Phase 3 — Go-backed JavaScript DSL"
  "Phase 4 — Native RAG operator"
  "Phase 5 — RAG-owned researchctl adapter"
  "Phase 6 — rag-sol2 semantic parity"
  "Phase 7 — Product runtime"
  "Phase 8 — Final destructive cleanup"
)
for phase in "${required_phases[@]}"; do
  rg -q "$phase" "$ticket/tasks.md"
done

rg -qi 'researchctl.*remains fully domain-independent' \
  "$ticket/design-doc/01-composable-rag-dsl-v2-architecture-and-implementation-guide.md"
rg -q 'rag-evaluation-system/pkg/researchctladapter.*researchctl/pkg/lab' \
  "$ticket/reference/03-rag-dsl-v2-glossary-and-architecture-clarifications.md"
rg -q 'greenfield destructive cutover' "$ticket/sources/local/02-implementation-baseline.json"

node "$ticket/scripts/01-normalize-v2-spec.mjs" > /tmp/researchctl-014-phase0-probe.json
cmp "$ticket/sources/local/01-normalization-probe-output.json" /tmp/researchctl-014-phase0-probe.json

go test ./pkg/lab ./pkg/workbench/server ./pkg/rag/spec ./pkg/rag/labrunner -count=1

git diff --check

echo "RESEARCHCTL-014 Phase 0 acceptance: PASS"
