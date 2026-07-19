#!/usr/bin/env bash
set -euo pipefail

root=$(git rev-parse --show-toplevel)
cd "$root"

GOWORK=off go test ./pkg/rag/spec ./pkg/rag/experimentjs ./pkg/rag/labrunner ./internal/labsqlite ./cmd/researchctl/cmds -count=1
GOWORK=off go test -race ./pkg/rag/labrunner ./pkg/rag/spec ./internal/labsqlite -count=1
GOWORK=off go vet ./pkg/rag/... ./cmd/researchctl/cmds
GOWORK=off golangci-lint run ./pkg/rag/... ./cmd/researchctl/cmds/...

expected='sha256:83d973f9b3268d110e9f23f29b62c1b0ae2dc173aff35279e546619b49a1de34'
fixture='ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/fixtures/rag-contract-v1/expected-identity.json'
python3 - "$fixture" "$expected" <<'PY'
import json, sys
value=json.load(open(sys.argv[1]))
assert value['schemaVersion']=='rag-retrieval/v1', value
assert value['specificationId']==sys.argv[2], value
PY

printf 'OK: Phase 3 RAG adapter acceptance passed\n'
printf 'OK: contract identity %s\n' "$expected"
printf 'OK: runner, resolver, stdio protocol, sink, lifecycle, security, and CLI checks passed\n'
