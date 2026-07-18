#!/usr/bin/env bash
set -euo pipefail

RAG_REPO="${RAG_REPO:-/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system}"
cd "$RAG_REPO"

git merge-base --is-ancestor ede0374080ea9643f2ea2ab9b2ab6ae0a00ed5d9 HEAD
test "$(git status --porcelain)" = ""

# The native RAG runtime remains RAG-owned and consumes no researchctl internals.
! go list -deps ./pkg/ragoperators ./pkg/ragengine ./cmd/rag-worker | grep -F 'go-go-golems/researchctl'
! rg -n 'raglab|rag-query-trace/v1|rag-retrieval-spec/v1' pkg/ragoperators pkg/ragengine cmd/rag-worker

test -f pkg/ragoperators/registry.go
test -f pkg/ragengine/engine.go
test -f cmd/rag-worker/main.go

go test ./pkg/ragcontract ./pkg/ragcompiler ./pkg/ragmodel ./pkg/ragoperators ./pkg/ragengine ./cmd/rag-worker -count=1
go test -race ./pkg/ragcontract ./pkg/ragcompiler ./pkg/ragmodel ./pkg/ragoperators ./pkg/ragengine ./cmd/rag-worker -count=1
go vet ./pkg/ragcontract ./pkg/ragcompiler ./pkg/ragmodel ./pkg/ragoperators ./pkg/ragengine ./cmd/rag-worker
GOWORK=off go test ./pkg/ragcontract ./pkg/ragcompiler ./pkg/ragmodel ./pkg/ragoperators ./pkg/ragengine ./cmd/rag-worker -count=1
GOWORK=off go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2 run ./pkg/ragcontract ./pkg/ragcompiler ./pkg/ragmodel ./pkg/ragoperators ./pkg/ragengine ./cmd/rag-worker

go test ./pkg/ragengine -run '^$' -bench BenchmarkEngineRawBM25 -benchmem -count=1

echo "RESEARCHCTL-014 Phase 4 acceptance: PASS"
