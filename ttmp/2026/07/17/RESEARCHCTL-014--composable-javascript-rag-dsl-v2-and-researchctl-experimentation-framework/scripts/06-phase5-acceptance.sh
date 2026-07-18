#!/usr/bin/env bash
set -euo pipefail

RESEARCHCTL_REPO="${RESEARCHCTL_REPO:-/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl}"
RAG_REPO="${RAG_REPO:-/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system}"
TMP="$(mktemp -d /tmp/researchctl-014-phase5.XXXXXX)"
SCRATCH=""
cleanup() {
  rm -rf "$TMP"
  if [[ -n "$SCRATCH" ]]; then rm -rf "$SCRATCH"; fi
}
trap cleanup EXIT

cd "$RESEARCHCTL_REPO"
git merge-base --is-ancestor 222862ab4450d76d794a505a767ba78f453f9d0d HEAD
test "$(git status --porcelain | grep -v 'scripts/06-phase5-acceptance.sh' || true)" = ""
! go list -deps ./... | grep -E 'rag-evaluation-system|researchctl/pkg/rag'
! rg -n -i '\b(rag|retriev|embedd|rerank|corpus|chunk)\b' --glob '!ttmp/**' --glob '!go.sum' --glob '!go.mod' .
test ! -e pkg/rag
test ! -e cmd/researchctl/cmds/rag_experiment.go

go test ./... -count=1
go test -race ./pkg/lab/... ./internal/labsqlite ./cmd/researchctl/cmds -count=1
go test ./internal/labsqlite -run 'TestExecuteCodesignRetryAndExportImportRoundTrip|TestGenericProcessRunnerCompletesLaboratoryRunAndExport|TestGenericProcessRunnerSecretCanaryCannotEnterErrorsExportsOrArtifacts' -count=1
go vet ./...
GOWORK=off go test ./... -count=1
GOWORK=off go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2 run ./...
go build -o "$TMP/researchctl" ./cmd/researchctl

cd "$RAG_REPO"
git merge-base --is-ancestor 5356822659a7e62acf1e82fe71d1efdf25dd916f HEAD
git merge-base --is-ancestor 2a049db2742378febb8e24b3d30668fd99571ef6 HEAD
test "$(git status --porcelain)" = ""

test "$(go list -f '{{join .Imports "\n"}}' ./pkg/researchctladapter | grep -c 'github.com/go-go-golems/researchctl/pkg/lab')" -ge 1
! go list -deps ./pkg/ragcontract ./pkg/ragcompiler ./pkg/ragmodel ./pkg/ragoperators ./pkg/ragengine | grep researchctl
! rg -n 'rag-retrieval-spec/v1|rag-query-trace/v1|run-rag' pkg/researchctladapter cmd/rag-eval examples/rag-v2

go test ./... -count=1
go test -race ./pkg/ragcontract ./pkg/ragcompiler ./pkg/ragmodel ./pkg/ragoperators ./pkg/ragengine ./pkg/researchctladapter ./cmd/rag-worker ./cmd/rag-eval/cmds/study ./cmd/rag-eval/cmds/preview -count=1
go vet ./...
GOWORK=off go test ./... -count=1
GOWORK=off go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2 run ./...

go build -o "$TMP/rag-worker" ./cmd/rag-worker
go build -o "$TMP/rag-eval" ./cmd/rag-eval
"$TMP/rag-eval" help rag-study-workflow >/dev/null
"$TMP/rag-eval" help rag-preview-workflow >/dev/null
"$TMP/rag-eval" study validate examples/rag-v2/06-raw-study.js \
  --inputs examples/rag-v2/inputs-ttc-catalog.json \
  --ttc-database data/rag-eval.db --output json >"$TMP/validate.json"
grep -F '"valid": true' "$TMP/validate.json"

"$TMP/rag-eval" preview examples/rag-v2/06-raw-study.js \
  --inputs examples/rag-v2/inputs-ttc-catalog.json \
  --ttc-database data/rag-eval.db \
  --query 'What is reciprocal rank fusion?' --variant raw \
  --researchctl-command "$TMP/researchctl" --worker-command "$TMP/rag-worker" \
  --spec-output-dir "$TMP/specs" >"$TMP/preview.json"
python3 - "$TMP/preview.json" <<'PY'
import json, sys
value = json.load(open(sys.argv[1]))
assert value["schemaVersion"] == "rag-preview-result/v1"
assert value["result"]["specificationId"].startswith("sha256:")
assert value["result"]["output"]["status"] == "succeeded"
print(value["scratch"])
PY
SCRATCH="$(python3 -c 'import json,sys; print(json.load(open(sys.argv[1]))["scratch"])' "$TMP/preview.json")"

echo "RESEARCHCTL-014 Phase 5 acceptance: PASS"
