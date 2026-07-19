#!/usr/bin/env bash
set -euo pipefail

RAG_REPO="${RAG_REPO:-/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system}"
TMP="$(mktemp -d /tmp/researchctl-014-phase7.XXXXXX)"
trap 'rm -rf "$TMP"' EXIT
cd "$RAG_REPO"

# Product execution must be independently distributable and lifecycle-neutral.
if go list -deps ./pkg/ragproduct ./cmd/rag-product-server | grep -E 'researchctl|pkg/researchctladapter'; then
  echo 'product target imports research lifecycle code' >&2
  exit 1
fi
if rg -n 'github.com/go-go-golems/researchctl|pkg/researchctladapter' pkg/ragproduct cmd/rag-product-server; then
  echo 'product source imports research lifecycle code' >&2
  exit 1
fi

go test ./... -count=1
go test -race ./pkg/ragcontract ./pkg/ragcompiler ./pkg/ragmodel ./pkg/ragoperators ./pkg/ragengine ./pkg/ragproduct ./cmd/rag-product-server -count=1
go vet ./...
GOWORK=off go test ./... -count=1
GOWORK=off go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2 run ./...

go test ./pkg/ragproduct -run 'TestLoadRejectsUnknownAndInvalidPolicies|TestRuntimePreparedConcurrentCitationsAndRequestValidation|TestArtifactBackedTraceAndCancellation|TestDeclaredProviderFailurePolicies|TestQualificationPreservesExactProductPipelineAndBindings|TestProductLatencyProfile' -v -count=1
go test ./cmd/rag-product-server -run TestHTTPReferenceHost -count=1
go test ./pkg/ragproduct -run '^$' -bench BenchmarkPreparedProductQuery -benchmem -count=1 >"$TMP/benchmark.txt"
grep -F 'BenchmarkPreparedProductQuery' "$TMP/benchmark.txt"
go build -o "$TMP/rag-product-server" ./cmd/rag-product-server

# Product and qualification schemas/contracts remain discoverable.
grep -F 'rag-product-plan/v2' pkg/ragcontract/schema/rag-product-plan-v2.schema.json
grep -F 'rag-product-qualification/v1' pkg/ragproduct/qualification.go

echo 'RESEARCHCTL-014 Phase 7 acceptance: PASS'
