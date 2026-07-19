#!/usr/bin/env python3
import argparse, json, sqlite3
from pathlib import Path

PROTOTYPE_RUNS = {
    "bm25": "run_b57ed9283ef071e616e00f82e420f0cf",
    "vector": "run_c010c5b9b69e3009a32f062b2675074e",
    "rrf": "run_df3cce0d3068587675f5441e01f15002",
}

def ids(hits, camel=False):
    key = "chunkId" if camel else "chunk_id"
    return [h[key] for h in hits]

def docs(hits, camel=False):
    key = "documentRevisionId" if camel else "document_revision_id"
    return [h[key] for h in hits]

def native_traces(path):
    run=json.load(open(path))
    attempt=run["export"]["attempts"][0]
    return run, {t["value"]["queryCardId"]: t["value"] for t in attempt["traces"]}

def prototype_traces(db, run_id):
    rows=db.execute("SELECT query_card_id,trace_json FROM experiment_query_traces WHERE run_id=? ORDER BY query_card_id",(run_id,))
    return {card:json.loads(raw) for card,raw in rows}

def metrics_native(run):
    return {m["name"]:m["value"] for m in run["export"]["attempts"][0]["metrics"]}

def metrics_prototype(db, run_id):
    raw=db.execute("SELECT metrics_json FROM experiment_run_summaries WHERE run_id=?",(run_id,)).fetchone()[0]
    return json.loads(raw)

def main():
    p=argparse.ArgumentParser(); p.add_argument("--db",required=True); p.add_argument("--results",required=True); p.add_argument("--out",required=True); a=p.parse_args()
    db=sqlite3.connect(a.db); report={"schemaVersion":"researchctl-rag-parity/v1","methods":{}}
    for method,run_id in PROTOTYPE_RUNS.items():
        native_run,native=native_traces(Path(a.results)/f"{method}-run.json")
        prototype=prototype_traces(db,run_id)
        discrepancies=[]; accepted=[]
        all_cards=sorted(set(native)|set(prototype))
        for card in all_cards:
            if card not in native or card not in prototype:
                discrepancies.append({"cardId":card,"kind":"missing-card"}); continue
            n,pv=native[card],prototype[card]
            # Compare every declared channel by name.
            nch={c["name"]:c for c in n["channels"]}
            for name,phits in pv["channels"].items():
                if name not in nch:
                    discrepancies.append({"cardId":card,"kind":"missing-channel","channel":name}); continue
                if ids(nch[name]["hits"],True)!=ids(phits):
                    discrepancies.append({"cardId":card,"kind":"channel-rank","channel":name})
            if docs(n["results"],True)!=docs(pv["results"]):
                discrepancies.append({"cardId":card,"kind":"final-document-rank"})
            if ids(n["results"],True)!=ids(pv["results"]):
                difference={"cardId":card,"kind":"final-chunk-rank"}
                if method=="rrf" and docs(n["results"],True)==docs(pv["results"]):
                    difference["reason"]="historical RRF representative chunk depended on Go map iteration; native runner deterministically selects the channel contribution winner"
                    accepted.append(difference)
                else: discrepancies.append(difference)
            if n["relevance"]["firstRelevantRank"] != pv.get("firstRelevantRank",0):
                discrepancies.append({"cardId":card,"kind":"first-relevant-rank"})
            if abs(n["relevance"]["relevantDocumentRecallAtResults"]-pv.get("recallAtResults",0))>1e-15:
                discrepancies.append({"cardId":card,"kind":"recall"})
        nm=metrics_native(native_run); pm=metrics_prototype(db,run_id)
        metric_map={"rag.query_count":"queries","rag.answerable_query_count":"answerableQueries","rag.mean_reciprocal_rank":"meanReciprocalRank","rag.mean_relevant_document_recall_at_10":"meanRelevantRecallAtResults"}
        metric_diffs=[]
        for new,old in metric_map.items():
            if abs(float(nm[new])-float(pm[old]))>1e-15: metric_diffs.append({"native":new,"prototype":old,"nativeValue":nm[new],"prototypeValue":pm[old]})
        report["methods"][method]={"prototypeRunId":run_id,"nativeRunId":native_run["runId"],"cardCount":len(all_cards),"traceDiscrepancies":discrepancies,"acceptedTraceDifferences":accepted,"metricDiscrepancies":metric_diffs,"nativeMetrics":nm,"prototypeMetrics":pm}
    Path(a.out).write_text(json.dumps(report,indent=2)+"\n")
    count=sum(len(v["traceDiscrepancies"])+len(v["metricDiscrepancies"]) for v in report["methods"].values())
    print(f"parity discrepancies: {count}")
    raise SystemExit(1 if count else 0)
if __name__=="__main__": main()
