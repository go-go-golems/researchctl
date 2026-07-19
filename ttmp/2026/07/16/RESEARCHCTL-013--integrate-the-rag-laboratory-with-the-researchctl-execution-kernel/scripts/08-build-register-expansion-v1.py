#!/usr/bin/env python3
"""Build a corrected immutable expansion dataset and optionally register it.

The v0 registry truncated five apostrophe-containing queries. The source trace
artifact retains their full authored text. This script replaces query text by
card ID, writes candidate:ttc-expansion-v1, and inserts without updating v0.
"""
import argparse, json, sqlite3
from pathlib import Path

p=argparse.ArgumentParser(); p.add_argument('--db',required=True); p.add_argument('--traces',required=True); p.add_argument('--out',required=True); p.add_argument('--register',action='store_true'); a=p.parse_args()
con=sqlite3.connect(a.db)
row=con.execute("SELECT corpus_snapshot_id,manifest_json FROM evaluation_datasets WHERE id='candidate:ttc-expansion-v0'").fetchone()
if not row: raise SystemExit('candidate:ttc-expansion-v0 is missing')
corpus,raw=row; manifest=json.loads(raw); source=json.load(open(a.traces)); queries={t['id']:t['query'] for t in source['traces']}
changed=[]
for card in manifest['cards']:
    expected=queries.get(card['id'])
    if expected is None: raise SystemExit(f"trace query missing for {card['id']}")
    if card['query']!=expected:
        changed.append({'id':card['id'],'old':card['query'],'new':expected}); card['query']=expected
manifest['datasetStatus']='candidate'; encoded=json.dumps(manifest,sort_keys=True,separators=(',',':'),ensure_ascii=False)
Path(a.out).write_text(json.dumps({'id':'candidate:ttc-expansion-v1','corpusSnapshotId':corpus,'changedQueries':changed,'manifest':manifest},indent=2,ensure_ascii=False)+'\n')
if a.register:
    existing=con.execute("SELECT manifest_json FROM evaluation_datasets WHERE id='candidate:ttc-expansion-v1'").fetchone()
    if existing and existing[0]!=encoded: raise SystemExit('candidate:ttc-expansion-v1 conflict')
    if not existing:
        con.execute("INSERT INTO evaluation_datasets(id,schema_version,corpus_snapshot_id,status,manifest_json,query_count) VALUES(?,?,?,?,?,?)",('candidate:ttc-expansion-v1','rag-eval-evaluation-dataset/v1',corpus,'candidate',encoded,len(manifest['cards'])))
        con.commit()
print(json.dumps({'id':'candidate:ttc-expansion-v1','queryCount':len(manifest['cards']),'changedQueryCount':len(changed),'registered':a.register}))
