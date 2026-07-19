#!/usr/bin/env bash
set -euo pipefail
root=$(git rev-parse --show-toplevel)
rag_repo=${RAG_REPO:-/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system}
ticket="$root/ttmp/2026/07/16/RESEARCHCTL-013--integrate-the-rag-laboratory-with-the-researchctl-execution-kernel"
fixture="$ticket/experiments/phase5-expansion"
temporary=$(mktemp -d); trap 'rm -rf "$temporary"' EXIT
mkdir -p "$temporary/bin" "$temporary/case/specs" "$temporary/case/results" "$temporary/artifacts/traces" "$temporary/artifacts/metrics"
cp "$fixture/project.yaml" "$temporary/case/project.yaml"; cp "$fixture/inputs.json" "$temporary/case/inputs.json"; cp "$fixture/specs/rrf.js" "$temporary/case/specs/rrf.js"
cp "$rag_repo/data/artifacts/traces/ttc-expansion-v0.json" "$temporary/artifacts/traces/"
cp "$rag_repo/data/artifacts/metrics/ttc-expansion-v0-candidate.json" "$temporary/artifacts/metrics/"
python3 - "$rag_repo/data/rag-eval.db" "$temporary/rag-eval.db" <<'PY'
import sqlite3,sys
source=sqlite3.connect(sys.argv[1]); target=sqlite3.connect(sys.argv[2]); source.backup(target); target.close(); source.close()
PY
"$ticket/scripts/08-build-register-expansion-v1.py" --db "$temporary/rag-eval.db" --traces "$temporary/artifacts/traces/ttc-expansion-v0.json" --out "$temporary/dataset-v1.json" --register
python3 - "$temporary/dataset-v1.json" "$temporary/dataset-manifest-v1.json" <<'PY'
import json,sys
x=json.load(open(sys.argv[1]));open(sys.argv[2],'w').write(json.dumps(x['manifest'],indent=2,ensure_ascii=False)+'\n')
PY
"$ticket/scripts/10-validate-expansion-evidence.py" --db "$temporary/rag-eval.db" --dataset "$temporary/dataset-manifest-v1.json" --traces "$temporary/artifacts/traces/ttc-expansion-v0.json" --out "$temporary/case/results/validation-report.json"
cd "$root"
GOWORK=off go build -o "$temporary/bin/researchctl" ./cmd/researchctl
(cd "$rag_repo" && go build -o "$temporary/bin/rag-lab-worker" ./cmd/rag-lab-worker)
GOWORK=off go run "$ticket/scripts/07-transform-expansion-run.go" --traces "$temporary/artifacts/traces/ttc-expansion-v0.json" --metrics "$temporary/artifacts/metrics/ttc-expansion-v0-candidate.json" --dataset "$temporary/dataset-manifest-v1.json" --out "$temporary/artifacts/external-run.json"
"$temporary/bin/researchctl" lab init --project "$temporary/case/project.yaml" --output json > "$temporary/case/results/lab-init.json"
"$temporary/bin/researchctl" experiment import-run "$temporary/artifacts/external-run.json" --project "$temporary/case/project.yaml" --experiment EXP-001 --dry-run --output json > "$temporary/case/results/import-plan.json"
"$temporary/bin/researchctl" experiment import-run "$temporary/artifacts/external-run.json" --project "$temporary/case/project.yaml" --experiment EXP-001 --output json > "$temporary/case/results/import-result.json"
external_run=$(python3 -c 'import json;print(json.load(open("'$temporary'/case/results/import-result.json"))["runId"])')
"$temporary/bin/researchctl" lab runs show "$external_run" --project "$temporary/case/project.yaml" --output json > "$temporary/imported-show.json"
"$temporary/bin/researchctl" experiment run-rag "$temporary/case/specs/rrf.js" --project "$temporary/case/project.yaml" --experiment-id EXP-001 --inputs "$temporary/case/inputs.json" --ttc-database "$temporary/rag-eval.db" --runner "$temporary/bin/rag-lab-worker" --runner-arg=--db --runner-arg="$temporary/rag-eval.db" --runner-arg=--artifact-base --runner-arg="$rag_repo" --runner-has-embedder --timeout 10m --output json > "$temporary/native-run.json"
"$ticket/scripts/09-compare-expansion.py" --external-export "$temporary/artifacts/external-run.json" --imported-show "$temporary/imported-show.json" --native-run "$temporary/native-run.json" --source-metrics "$temporary/artifacts/metrics/ttc-expansion-v0-candidate.json" --out "$temporary/case/results/comparison-report.json"
GOWORK=off go run "$ticket/scripts/05-verify-native-roundtrip.go" --result "$temporary/native-run.json" --artifact-root "$temporary/case/.researchctl/artifacts" --out "$temporary/case/results/native-roundtrip.json"
"$temporary/bin/researchctl" lab status --project "$temporary/case/project.yaml" --output json > "$temporary/case/results/lab-status.json"
python3 - "$temporary/case/results" <<'PY'
import json,pathlib,sys
r=pathlib.Path(sys.argv[1]); validation=json.load(open(r/'validation-report.json')); comparison=json.load(open(r/'comparison-report.json')); status=json.load(open(r/'lab-status.json')); native=json.load(open(r/'native-roundtrip.json')); imported=json.load(open(r/'import-result.json'))
assert validation['ok'] and validation['selectedTraceCount']==148 and validation['sourceTraceCount']==150
assert comparison['traceCount']==148 and not comparison['blockingDiscrepancies'] and comparison['importReexportCanonicalIdentical']
assert native['byteIdentical'] and imported['rowCounts']['traces']==148
assert status['counts']['lab_runs']==2 and status['counts']['lab_run_summaries']==2 and status['counts']['lab_traces']==296
print('OK: 148 external traces imported, 148 native traces executed, metrics/ranks match, both runs terminal, round trips verified')
PY
if [[ -n "${SIZE_REPORT:-}" ]]; then
  python3 - "$temporary" "$SIZE_REPORT" <<'PY'
import json,pathlib,sys
root=pathlib.Path(sys.argv[1]); output=pathlib.Path(sys.argv[2])
def size(path): return path.stat().st_size if path.exists() else 0
def tree_size(path): return sum(p.stat().st_size for p in path.rglob('*') if p.is_file())
db=root/'case/.researchctl/lab.sqlite'
report={
  'schemaVersion':'researchctl-rag-storage-measurement/v1',
  'cardCount':148,
  'runCount':2,
  'traceCount':296,
  'database':{
    'mainBytes':size(db),
    'walBytes':size(pathlib.Path(str(db)+'-wal')),
    'shmBytes':size(pathlib.Path(str(db)+'-shm')),
  },
  'artifactTreeBytes':tree_size(root/'case/.researchctl/artifacts'),
  'externalRunExportBytes':size(root/'artifacts/external-run.json'),
  'nativeRunExportBytes':size(root/'native-run.json'),
}
report['database']['totalBytes']=sum(report['database'].values())
output.parent.mkdir(parents=True,exist_ok=True)
output.write_text(json.dumps(report,indent=2)+'\n')
print('storage measurement:',json.dumps(report,sort_keys=True))
PY
fi
printf 'OK: Phase 5 expansion acceptance passed\n'
