#!/usr/bin/env bash
set -euo pipefail

RAG_REPO="${RAG_REPO:-/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system}"
cd "$RAG_REPO"

git merge-base --is-ancestor ba8f0e97dc56cf9238478f2178e726426f39900b HEAD
test "$(git status --porcelain)" = ""

! rg -n 'rag-retrieval-spec/v1|rag-query-trace/v1' pkg/ragcontract
! go list -f '{{join .Imports "\n"}}' ./pkg/ragcontract | grep -E '(goja|bleve|sqlite|researchctl|geppetto|os|path/filepath)'

for schema in \
  rag-pipeline-ir-v2 \
  rag-product-plan-v2 \
  rag-study-v2 \
  rag-pipeline-execution-v2 \
  rag-query-trace-v2; do
  test -f "pkg/ragcontract/schema/${schema}.schema.json"
done

python3 - <<'PY'
import json
from pathlib import Path
p = Path("pkg/ragcompiler/testdata/identities.golden.json")
data = json.loads(p.read_text())
assert len(data["cells"]) == 10
assert len(set(data["cells"])) == 10
assert all(value.startswith("sha256:") for value in data["cells"])
PY

go test ./pkg/ragcontract ./pkg/ragcompiler -count=1
go test -race ./pkg/ragcontract ./pkg/ragcompiler -count=1
go vet ./pkg/ragcontract ./pkg/ragcompiler
GOWORK=off go test ./pkg/ragcontract ./pkg/ragcompiler -count=1
GOWORK=off go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2 run ./pkg/ragcontract ./pkg/ragcompiler

echo "RESEARCHCTL-014 Phase 2 acceptance: PASS"
