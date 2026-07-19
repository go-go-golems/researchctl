#!/usr/bin/env bash
set -euo pipefail

RAG_REPO="${RAG_REPO:-/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system}"
cd "$RAG_REPO"

git merge-base --is-ancestor 4d50083850069fc9c6a2404c07599130b4125ef6 HEAD
git merge-base --is-ancestor f6d93b51d23ba6abdc2182d3735582fb1ce3733d HEAD
test "$(git status --porcelain)" = ""

# Pure authoring packages must not gain I/O, provider, execution, or researchctl dependencies.
! go list -f '{{join .Imports "\n"}}' ./pkg/ragmodel | grep -E '(os|io/fs|net/|database|sqlite|bleve|geppetto|researchctl)'
! rg -n 'raglab|rag-retrieval-spec/v1|rag-query-trace/v1|exportSpecification|rawChunks|meanRelevantRecall|abstention' \
  pkg/gojamodules/rag pkg/xgoja/providers/rag examples/rag-v2 \
  --glob '!**/*_test.go'

for example in 01-product.js 02-five-variant-study.js 03-fragment.js 04-explain.js 05-preview.js; do
  test -f "examples/rag-v2/$example"
done

go test ./pkg/ragmodel ./pkg/gojamodules/rag ./pkg/xgoja/providers/rag ./pkg/ragcompiler ./pkg/ragcontract -count=1
go test -race ./pkg/ragmodel ./pkg/gojamodules/rag ./pkg/xgoja/providers/rag ./pkg/ragcompiler ./pkg/ragcontract -count=1
go vet ./pkg/ragmodel ./pkg/gojamodules/rag ./pkg/xgoja/providers/rag ./pkg/ragcompiler ./pkg/ragcontract
GOWORK=off go test ./pkg/ragmodel ./pkg/gojamodules/rag ./pkg/xgoja/providers/rag ./pkg/ragcompiler ./pkg/ragcontract -count=1
GOWORK=off go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2 run ./pkg/ragmodel ./pkg/gojamodules/rag ./pkg/xgoja/providers/rag ./pkg/ragcompiler ./pkg/ragcontract

xgoja doctor -f examples/xgoja/rag-v2/xgoja.yaml
rm -f /tmp/researchctl-014-rag-v2.d.ts
xgoja gen-dts -f examples/xgoja/rag-v2/xgoja.yaml --out /tmp/researchctl-014-rag-v2.d.ts
grep -F 'export function pipeline' /tmp/researchctl-014-rag-v2.d.ts
grep -F 'export const version: "v2"' /tmp/researchctl-014-rag-v2.d.ts

echo "RESEARCHCTL-014 Phase 3 acceptance: PASS"
