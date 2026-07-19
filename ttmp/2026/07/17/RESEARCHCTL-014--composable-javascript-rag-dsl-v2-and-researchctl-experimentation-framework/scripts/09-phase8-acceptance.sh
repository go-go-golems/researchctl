#!/usr/bin/env bash
set -euo pipefail

RESEARCHCTL_REPO="${RESEARCHCTL_REPO:-/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl}"
RAG_REPO="${RAG_REPO:-/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system}"
SOL2_REPO="${SOL2_REPO:-/home/manuel/workspaces/2026-07-13/rag-eval-ttc/2026-07-09--transcript-rag-sol2}"
TMP="$(mktemp -d /tmp/researchctl-014-phase8.XXXXXX)"
trap 'rm -rf "$TMP"' EXIT

cd "$RESEARCHCTL_REPO"
if go list -deps ./... | grep -E 'rag-evaluation-system|researchctl/pkg/rag'; then
  echo 'researchctl depends on a RAG package' >&2; exit 1
fi
if rg -n -i '\b(rag|retriev|embedd|rerank|corpus|chunk)\b' --glob '!ttmp/**' --glob '!go.sum' --glob '!go.mod' .; then
  echo 'RAG vocabulary remains in researchctl active tree' >&2; exit 1
fi
go test ./... -count=1
go test -race ./... -count=1
go vet ./...
GOWORK=off go test ./... -count=1
GOWORK=off go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2 run ./...
GOWORK=off go run golang.org/x/vuln/cmd/govulncheck@latest ./...
go test ./internal/labsqlite -run 'TestGenericProcessRunnerCompletesLaboratoryRunAndExport|TestExecuteCodesignRetryAndExportImportRoundTrip' -count=1

cd "$RAG_REPO"
for path in pkg/raglab cmd/rag-lab-worker internal/services/immutableretrieval; do test ! -e "$path"; done
if find .bin -maxdepth 1 -type f -name '*rag*lab*' -print -quit 2>/dev/null | grep -q .; then
  echo 'retired binary remains' >&2; exit 1
fi
if rg -n 'rag-retrieval-spec/v1|rag-query-trace/v1|researchctl-rag-runner-stdio/v1|rag-lab-worker|run-rag|/api/v1/lab|rag-lab-js|exportSpecification|rawChunks|fail-closed|experiment_specs|experiment_runs|experiment_run_events|experiment_run_summaries|experiment_query_traces' \
  --glob '!ttmp/**' --glob '!internal/web/dist/**' --glob '!**/*_test.go' .; then
  echo 'retired RAG identifier remains in active non-test tree' >&2; exit 1
fi
if find pkg cmd internal -type f \( -iname '*compat*' -o -iname '*legacy*rag*' -o -iname '*deprecated*rag*' \) -print -quit | grep -q .; then
  echo 'compatibility runtime file remains' >&2; exit 1
fi

go test ./... -count=1
go test -race ./... -count=1
go vet ./...
GOWORK=off go test ./... -count=1
GOWORK=off go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2 run ./...
GOWORK=off go run golang.org/x/vuln/cmd/govulncheck@latest ./...

go test ./internal/db -run TestCleanBaselineExcludesRetiredExperimentLifecycle -count=1
go test ./internal/api -run 'TestRetiredExperimentLifecycleRoutesAreRemoved|TestRAGArtifactCatalogRouteIsReadOnly' -count=1
go test ./pkg/ragcontract -run 'TestStrictDecodersRejectUnknownAndTrailingValues|TestSchemasAreValidJSON|TestRetiredRuntimeIsAbsent' -count=1
go test ./pkg/researchctladapter -run TestWrapExecuteAndReconstructCanonicalSpecification -v -count=1

go test ./pkg/ragcontract -run '^$' -fuzz '^FuzzDecodePipelineNeverPanics$' -fuzztime=1s
go test ./pkg/ragcontract -run '^$' -fuzz '^FuzzCanonicalRawIsIdempotent$' -fuzztime=1s
go test ./pkg/ragcontract -run '^$' -fuzz '^FuzzManifestValidationNeverPanics$' -fuzztime=1s
go test ./pkg/ragcompiler -run '^$' -fuzz '^FuzzNormalizeNeverPanics$' -fuzztime=1s
go test ./pkg/ragoperators -run '^$' -fuzz '^FuzzChunkRangesNeverSplitUTF8$' -fuzztime=1s

python3 - <<'PY'
import json, pathlib
from jsonschema.validators import validator_for
root = pathlib.Path('pkg/ragcontract/schema')
for path in sorted(root.glob('*.json')):
    schema = json.loads(path.read_text())
    validator_for(schema).check_schema(schema)
measurements = json.loads(pathlib.Path('experiments/final-measurements-v1.json').read_text())
assert measurements['benchmarkClaim'] is False
assert measurements['productFixture']['providerCost'] == 0
assert measurements['studyFixture']['providerCost'] == 0
assert measurements['fuzzSmoke']['failures'] == 0
PY

xgoja doctor -f examples/xgoja/rag-v2/xgoja.yaml
xgoja gen-dts -f examples/xgoja/rag-v2/xgoja.yaml --out "$TMP/rag-v2.d.ts"
grep -F 'export function pipeline' "$TMP/rag-v2.d.ts"
grep -F 'export const version: "v2"' "$TMP/rag-v2.d.ts"
if grep -E 'exportSpecification|rawChunks|function experiment' "$TMP/rag-v2.d.ts"; then
  echo 'retired declaration generated' >&2; exit 1
fi

go build -o "$TMP/rag-eval" ./cmd/rag-eval
go build -o "$TMP/rag-worker" ./cmd/rag-worker
go build -o "$TMP/rag-product-server" ./cmd/rag-product-server
for slug in rag-study-workflow rag-preview-workflow rag-product-runtime rag-operator-authoring rag-v2-cutover rag-v2-api-reference; do "$TMP/rag-eval" help "$slug" >/dev/null; done
if go list -deps ./pkg/ragproduct ./cmd/rag-product-server | grep -E 'researchctl|pkg/researchctladapter'; then
  echo 'product target imports research lifecycle' >&2; exit 1
fi

pnpm --dir web exec biome check src/services/api.ts src/storybook/MockApiProvider.tsx src/components/pages/EvaluationPage/EvaluationPage.tsx
pnpm --dir web typecheck
pnpm --dir web build

go test ./pkg/ragproduct -run TestProductLatencyProfile -v -count=1
go test ./pkg/ragproduct -run '^$' -bench BenchmarkPreparedProductQuery -benchmem -count=1

cd "$SOL2_REPO"
test ! -e ttmp/2026/07/10/TRANSCRIPT-RAG-SUMMARIZATION--multi-representation-transcript-rag-with-summaries/scripts/playground

echo 'RESEARCHCTL-014 Phase 8 acceptance: PASS'
