#!/usr/bin/env python3
import argparse,json,sqlite3
from pathlib import Path
p=argparse.ArgumentParser();p.add_argument('--db',required=True);p.add_argument('--dataset',required=True);p.add_argument('--traces',required=True);p.add_argument('--out',required=True);a=p.parse_args()
dataset=json.load(open(a.dataset)); traces=json.load(open(a.traces)); cards={c['id']:c for c in dataset['cards']}; by_id={t['id']:t for t in traces['traces']}
missing=sorted(set(cards)-set(by_id)); extra=sorted(set(by_id)-set(cards)); query_mismatches=[id for id,c in cards.items() if id in by_id and c['query']!=by_id[id]['query']]
con=sqlite3.connect(a.db); chunk_set='sha256:ef7bdab76583f092d7bc50c9f501fe8c17739d395fcb37d0eaaba5a09c7c9392'; snapshot='sha256:be434a1422487d33e324b5f3833067dcc530efab2df0fea2f7e7bfa9ca86f409'
chunks={row[0]:row[1] for row in con.execute('SELECT id,document_revision_id FROM immutable_chunks WHERE chunk_set_id=?',(chunk_set,))}; docs={row[0] for row in con.execute('SELECT document_revision_id FROM corpus_snapshot_documents WHERE snapshot_id=?',(snapshot,))}
unknown_chunks=[]; wrong_parents=[]
for id in cards:
 t=by_id.get(id)
 if not t:continue
 for method in ('bm25','vector','hybrid'):
  for hit in t[method]:
   parent=chunks.get(hit['chunk_id'])
   if parent is None:unknown_chunks.append({'cardId':id,'method':method,'chunkId':hit['chunk_id']})
   elif parent!=hit['document_revision_id']:wrong_parents.append({'cardId':id,'method':method,'chunkId':hit['chunk_id'],'observed':hit['document_revision_id'],'catalog':parent})
unknown_relevance=sorted({doc for c in cards.values() for doc in c['relevantDocumentRevisionIds'] if doc not in docs})
report={'schemaVersion':'researchctl-rag-expansion-validation/v1','datasetCardCount':len(cards),'sourceTraceCount':len(by_id),'selectedTraceCount':len(set(cards)&set(by_id)),'missingCardIds':missing,'extraTraceIds':extra,'queryMismatches':query_mismatches,'unknownChunkHits':unknown_chunks,'wrongDocumentParents':wrong_parents,'unknownRelevantDocumentRevisionIds':unknown_relevance,'ok':not(missing or query_mismatches or unknown_chunks or wrong_parents or unknown_relevance)}
Path(a.out).write_text(json.dumps(report,indent=2)+'\n');print(json.dumps({k:report[k] for k in ('datasetCardCount','sourceTraceCount','selectedTraceCount','extraTraceIds','ok')}));raise SystemExit(0 if report['ok'] else 1)
