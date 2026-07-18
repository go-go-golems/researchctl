#!/usr/bin/env bash
set -euo pipefail

RESEARCHCTL_REPO="${RESEARCHCTL_REPO:-/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl}"
RAG_REPO="${RAG_REPO:-/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system}"
SOL2_REPO="${SOL2_REPO:-/home/manuel/workspaces/2026-07-13/rag-eval-ttc/2026-07-09--transcript-rag-sol2}"
TMP="$(mktemp -d /tmp/researchctl-014-phase6.XXXXXX)"
trap 'rm -rf "$TMP"' EXIT

cd "$RESEARCHCTL_REPO"
! go list -deps ./... | grep -E 'rag-evaluation-system|researchctl/pkg/rag'
! rg -n -i '\b(rag|retriev|embedd|rerank|corpus|chunk)\b' --glob '!ttmp/**' --glob '!go.sum' --glob '!go.mod' .
go test ./... -count=1
go vet ./...
go build -o "$TMP/researchctl" ./cmd/researchctl

cd "$RAG_REPO"
test ! -e pkg/raglab
test ! -e cmd/rag-lab-worker
test ! -e internal/services/immutableretrieval
if rg -n 'rag-retrieval-spec/v1|researchctl-rag-runner-stdio/v1|github.com/go-go-golems/rag-evaluation-system/pkg/raglab' \
  --glob '!ttmp/**' --glob '!experiments/rag-sol2/README.md' .; then
  echo "retired RAG identifier remains in active tree" >&2
  exit 1
fi

go test ./... -count=1
go test -race ./pkg/ragcontract ./pkg/ragcompiler ./pkg/ragmodel ./pkg/ragoperators ./pkg/ragengine ./pkg/researchctladapter ./cmd/rag-worker -count=1
go vet ./...
GOWORK=off go test ./... -count=1
GOWORK=off go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2 run ./...

go build -o "$TMP/rag-worker" ./cmd/rag-worker
go build -o "$TMP/rag-eval" ./cmd/rag-eval
"$TMP/rag-eval" study validate experiments/rag-sol2/study.js \
  --inputs experiments/rag-sol2/inputs.json \
  --ttc-database data/rag-eval.db --output json >"$TMP/validate.json"
python3 - "$TMP/validate.json" experiments/rag-sol2/candidate-result.json <<'PY'
import json, sys
validation = json.load(open(sys.argv[1]))
assert validation["valid"] is True
assert validation["variants"] == 5
assert validation["cells"] == 10
result = json.load(open(sys.argv[2]))
assert result["schemaVersion"] == "rag-sol2-candidate-matrix-result/v1"
assert result["status"] == "candidate"
assert result["benchmarkClaim"] is False
assert result["fixtureProviders"] is True
assert len(result["cells"]) == 10
assert all(c["queryCount"] == 148 for c in result["cells"])
assert len({(c["variant"], c["collapse"]) for c in result["cells"]}) == 10
PY

go test ./pkg/ragoperators -run 'TestRagSol2|TestEvaluate' -count=1
go test ./pkg/researchctladapter -run TestRagSol2FiveVariantsByTwoCollapseModes -count=1

cd "$SOL2_REPO"
test ! -e ttmp/2026/07/10/TRANSCRIPT-RAG-SUMMARIZATION--multi-representation-transcript-rag-with-summaries/scripts/playground
! rg -n 'canonicalStringify|hashId|retrieveAndFuse|evaluateRetrieval' --glob '!ttmp/**' .

echo "RESEARCHCTL-014 Phase 6 acceptance: PASS"
