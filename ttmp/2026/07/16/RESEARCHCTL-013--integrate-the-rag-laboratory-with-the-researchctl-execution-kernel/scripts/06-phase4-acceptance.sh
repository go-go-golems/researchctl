#!/usr/bin/env bash
set -euo pipefail

root=$(git rev-parse --show-toplevel)
rag_repo=${RAG_REPO:-/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system}
source_fixture="$root/ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/experiments/phase4-native-ttc"
compare="$root/ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/scripts/04-compare-phase4-parity.py"
roundtrip="$root/ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel/scripts/05-verify-native-roundtrip.go"

temporary=$(mktemp -d)
trap 'rm -rf "$temporary"' EXIT
mkdir -p "$temporary/case/specs" "$temporary/case/results" "$temporary/bin"
cp "$source_fixture/project.yaml" "$temporary/case/project.yaml"
cp "$source_fixture/inputs.json" "$temporary/case/inputs.json"
cp "$source_fixture"/specs/*.js "$temporary/case/specs/"

cd "$root"
GOWORK=off go build -o "$temporary/bin/researchctl" ./cmd/researchctl
(cd "$rag_repo" && go build -o "$temporary/bin/rag-lab-worker" ./cmd/rag-lab-worker)
curl -fsS --max-time 5 http://127.0.0.1:11435/api/tags >/dev/null

"$temporary/bin/researchctl" lab init --project "$temporary/case/project.yaml" --output json > "$temporary/case/results/lab-init.json"
for method in bm25 vector rrf; do
  capability=()
  if [[ "$method" != bm25 ]]; then capability+=(--runner-has-embedder); fi
  "$temporary/bin/researchctl" experiment run-rag "$temporary/case/specs/$method.js" \
    --project "$temporary/case/project.yaml" --experiment-id EXP-001 \
    --inputs "$temporary/case/inputs.json" --ttc-database "$rag_repo/data/rag-eval.db" \
    --runner "$temporary/bin/rag-lab-worker" --runner-arg=--db --runner-arg="$rag_repo/data/rag-eval.db" \
    "${capability[@]}" --timeout 5m --output json > "$temporary/case/results/$method-run.json"
done

"$compare" --db "$rag_repo/data/rag-eval.db" --results "$temporary/case/results" --out "$temporary/case/results/parity-report.json"
GOWORK=off go run "$roundtrip" --result "$temporary/case/results/bm25-run.json" \
  --artifact-root "$temporary/case/.researchctl/artifacts" --out "$temporary/case/results/roundtrip-report.json"
"$temporary/bin/researchctl" lab status --project "$temporary/case/project.yaml" --output json > "$temporary/case/results/lab-status.json"
"$temporary/bin/researchctl" lab runs list --project "$temporary/case/project.yaml" --output json > "$temporary/case/results/runs-list.json"

python3 - "$temporary/case/results" <<'PY'
import json, pathlib, sys
root=pathlib.Path(sys.argv[1])
expected={
 'bm25':(0.7473684210526316,0.7631578947368421),
 'vector':(0.8070175438596492,0.7894736842105263),
 'rrf':(0.8201754385964911,0.8157894736842105),
}
for method,(mrr,recall) in expected.items():
 value=json.load(open(root/f'{method}-run.json')); attempt=value['export']['attempts'][0]
 metrics={m['name']:m['value'] for m in attempt['metrics']}
 assert value['status']=='succeeded' and len(attempt['traces'])==20
 assert metrics['rag.query_count']==20 and metrics['rag.answerable_query_count']==19
 assert abs(metrics['rag.mean_reciprocal_rank']-mrr)<1e-15
 assert abs(metrics['rag.mean_relevant_document_recall_at_10']-recall)<1e-15
status=json.load(open(root/'lab-status.json')); runs=json.load(open(root/'runs-list.json'))
assert status['counts']['lab_runs']==3 and status['counts']['lab_run_summaries']==3
assert status['counts']['lab_run_attempts']==3 and status['counts']['lab_attempt_summaries']==3
assert len(runs)==3
assert json.load(open(root/'roundtrip-report.json'))['byteIdentical'] is True
parity=json.load(open(root/'parity-report.json'))
assert all(not v['traceDiscrepancies'] and not v['metricDiscrepancies'] for v in parity['methods'].values())
print('OK: 3 native methods, 60 traces, exact document/metric parity, no active attempts, byte-identical round trip')
PY
if [[ -n "${SIZE_REPORT:-}" ]]; then
  python3 - "$temporary/case" "$SIZE_REPORT" <<'PY'
import json,pathlib,sys
root=pathlib.Path(sys.argv[1]); output=pathlib.Path(sys.argv[2])
def size(path): return path.stat().st_size if path.exists() else 0
def tree_size(path): return sum(p.stat().st_size for p in path.rglob('*') if p.is_file())
db=root/'.researchctl/lab.sqlite'
exports={name:size(root/f'results/{name}-run.json') for name in ('bm25','vector','rrf')}
report={
  'schemaVersion':'researchctl-rag-storage-measurement/v1',
  'cardCountPerRun':20,
  'runCount':3,
  'traceCount':60,
  'database':{'mainBytes':size(db),'walBytes':size(pathlib.Path(str(db)+'-wal')),'shmBytes':size(pathlib.Path(str(db)+'-shm'))},
  'artifactTreeBytes':tree_size(root/'.researchctl/artifacts'),
  'runExportBytes':exports,
}
report['database']['totalBytes']=sum(report['database'].values())
output.parent.mkdir(parents=True,exist_ok=True); output.write_text(json.dumps(report,indent=2)+'\n')
print('storage measurement:',json.dumps(report,sort_keys=True))
PY
fi

GOWORK=off go test ./internal/labsqlite -run 'Test(ConcurrentSequenceAllocationCompletionAndPostTerminalRejection|ExecuteCancellationTimeoutAndArtifactFailureBecomeTerminalAttempts|ExecuteContextCancellationClosesAttemptAndRun|CancelledAndAbandonedAttemptsCanRetryUnderSameRun)' -count=1
GOWORK=off go test ./pkg/rag/labrunner -run 'TestRunner(Failure|Retry|Missing)' -count=1
printf 'OK: Phase 4 native TTC acceptance passed\n'
