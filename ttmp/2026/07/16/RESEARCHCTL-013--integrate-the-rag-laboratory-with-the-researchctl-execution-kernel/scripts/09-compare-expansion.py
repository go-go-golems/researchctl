#!/usr/bin/env python3
import argparse,json,statistics
from pathlib import Path
p=argparse.ArgumentParser();p.add_argument('--external-export',required=True);p.add_argument('--imported-show',required=True);p.add_argument('--native-run',required=True);p.add_argument('--source-metrics',required=True);p.add_argument('--out',required=True);a=p.parse_args()
ext=json.load(open(a.external_export)); imported=json.load(open(a.imported_show))['export']; native=json.load(open(a.native_run)); source_metrics=json.load(open(a.source_metrics))
ext_traces={t['value']['queryCardId']:t['value'] for t in ext['attempts'][0]['traces']}; nat_traces={t['value']['queryCardId']:t['value'] for t in native['export']['attempts'][0]['traces']}
def canonical(v):return json.dumps(v,sort_keys=True,separators=(',',':'),ensure_ascii=False)
def hit_ids(h):return [x['chunkId'] for x in h]
def doc_ids(h):return [x['documentRevisionId'] for x in h]
def result_for(trace,method):
 if method=='hybrid': return trace['results']
 return next(c['hits'] for c in trace['channels'] if c['name']==method)
def score(traces,method):
 answer=[]
 for trace in traces.values():
  relevant=set(trace['relevance']['expectedDocumentRevisionIds'] or [])
  if not relevant: continue
  hits=result_for(trace,method)
  ranks=[(i,hit['documentRevisionId']) for i,hit in enumerate(hits,1) if hit['documentRevisionId'] in relevant]
  found10={hit['documentRevisionId'] for hit in hits[:10]} & relevant
  answer.append((ranks,found10,relevant))
 def hit_at(k):return sum(bool(ranks) and ranks[0][0]<=k for ranks,_,_ in answer)/len(answer)
 return {'queries':len(traces),'answerable_queries':len(answer),'mean_reciprocal_rank':sum((1/ranks[0][0] if ranks else 0) for ranks,_,_ in answer)/len(answer),'mean_relevant_recall_at_10':sum(len(found)/len(rel) for _,found,rel in answer)/len(answer),'recall_at_1':hit_at(1),'recall_at_3':hit_at(3),'recall_at_10':hit_at(10)}
blocking=[];accepted=[]
for card in sorted(set(ext_traces)|set(nat_traces)):
 if card not in ext_traces or card not in nat_traces: blocking.append({'cardId':card,'kind':'missing-card'});continue
 e,n=ext_traces[card],nat_traces[card]
 if e['query']!=n['query']:blocking.append({'cardId':card,'kind':'query-text'})
 for method in ('bm25','vector'):
  if hit_ids(result_for(e,method))!=hit_ids(result_for(n,method)):blocking.append({'cardId':card,'kind':'channel-rank','method':method})
 if doc_ids(e['results'])!=doc_ids(n['results']):blocking.append({'cardId':card,'kind':'hybrid-document-rank'})
 elif hit_ids(e['results'])!=hit_ids(n['results']):accepted.append({'cardId':card,'kind':'hybrid-representative-chunk','reason':'native deterministic weighted-contribution selection replaces historical Go map-order selection'})
metric_comparison={}
for method in ('bm25','vector','hybrid'):
 observed=score(nat_traces,method); expected=source_metrics['methods'][method]; diffs={}
 for name,value in observed.items():
  if abs(float(value)-float(expected[name]))>1e-15:diffs[name]={'external':expected[name],'native':value}
 metric_comparison[method]={'external':expected,'native':observed,'differences':diffs}
 if diffs:blocking.append({'kind':'aggregate-metrics','method':method,'differences':diffs})
latencies=[t['timing']['totalMilliseconds'] for t in nat_traces.values()]
report={'schemaVersion':'researchctl-rag-expansion-comparison/v1','datasetId':'candidate:ttc-expansion-v1','status':'candidate','externalRunId':ext['run']['id'],'nativeRunId':native['runId'],'traceCount':len(nat_traces),'importReexportCanonicalIdentical':canonical(ext)==canonical(imported),'blockingDiscrepancies':blocking,'acceptedDifferences':accepted,'metrics':metric_comparison,'latencyMilliseconds':{'external':source_metrics['latency_ms'],'native':{'min':min(latencies),'max':max(latencies),'mean':statistics.mean(latencies),'p50':statistics.median(latencies)}}}
Path(a.out).write_text(json.dumps(report,indent=2)+'\n');print('blocking',len(blocking),'accepted',len(accepted),'import-identical',report['importReexportCanonicalIdentical'])
raise SystemExit(1 if blocking or not report['importReexportCanonicalIdentical'] else 0)
