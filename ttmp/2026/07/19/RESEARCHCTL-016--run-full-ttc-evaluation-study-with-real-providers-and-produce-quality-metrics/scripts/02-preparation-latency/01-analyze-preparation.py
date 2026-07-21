#!/usr/bin/env python3
"""Analyze durable RAG preparation timing without exporting prompts or source text.

The script reads only operation metadata, result timing, cache/provider booleans,
artifact sizes, and researchctl progress timestamps. It intentionally never
copies input_json, generated representations, embedding vectors, provider
configuration, or credentials into its outputs.
"""

from __future__ import annotations

import argparse
import csv
import json
import math
import sqlite3
import statistics
from collections import Counter, defaultdict
from datetime import datetime, timezone
from pathlib import Path


def parse_time(value: str) -> datetime:
    value = value.rstrip("Z") + ("+00:00" if value.endswith("Z") else "")
    return datetime.fromisoformat(value)


def percentile(values: list[float], p: float) -> float | None:
    if not values:
        return None
    ordered = sorted(values)
    index = (len(ordered) - 1) * p
    low, high = math.floor(index), math.ceil(index)
    if low == high:
        return ordered[low]
    return ordered[low] + (ordered[high] - ordered[low]) * (index - low)


def phase(op_id: str) -> str:
    if op_id.startswith("combined-"):
        return "combined"
    if op_id.startswith("embedding-"):
        return "embedding"
    return op_id


def svg_line(path: Path, title: str, series: dict[str, list[tuple[float, float]]], x_label: str, y_label: str) -> None:
    width, height, left, right, top, bottom = 1000, 520, 85, 35, 55, 75
    plot_w, plot_h = width - left - right, height - top - bottom
    all_points = [p for points in series.values() for p in points]
    if not all_points:
        path.write_text("<svg xmlns='http://www.w3.org/2000/svg' width='1000' height='200'><text x='20' y='40'>No data</text></svg>\n")
        return
    max_x = max(x for x, _ in all_points) or 1
    max_y = max(y for _, y in all_points) or 1
    colors = ["#1f77b4", "#d62728", "#2ca02c", "#9467bd"]
    lines = [f"<svg xmlns='http://www.w3.org/2000/svg' width='{width}' height='{height}' viewBox='0 0 {width} {height}'>",
             "<rect width='100%' height='100%' fill='white'/>",
             f"<text x='{width/2}' y='30' text-anchor='middle' font-family='sans-serif' font-size='22'>{title}</text>"]
    for i in range(6):
        y = top + plot_h - plot_h * i / 5
        value = max_y * i / 5
        lines += [f"<line x1='{left}' y1='{y:.1f}' x2='{left+plot_w}' y2='{y:.1f}' stroke='#ddd'/>",
                  f"<text x='{left-10}' y='{y+4:.1f}' text-anchor='end' font-family='sans-serif' font-size='12'>{value:.0f}</text>"]
    for i in range(6):
        x = left + plot_w * i / 5
        value = max_x * i / 5
        lines += [f"<line x1='{x:.1f}' y1='{top}' x2='{x:.1f}' y2='{top+plot_h}' stroke='#eee'/>",
                  f"<text x='{x:.1f}' y='{top+plot_h+22}' text-anchor='middle' font-family='sans-serif' font-size='12'>{value:.1f}</text>"]
    for idx, (name, points) in enumerate(series.items()):
        color = colors[idx % len(colors)]
        coords = " ".join(f"{left + x/max_x*plot_w:.1f},{top+plot_h-y/max_y*plot_h:.1f}" for x, y in points)
        lines.append(f"<polyline fill='none' stroke='{color}' stroke-width='2.5' points='{coords}'/>")
        lines.append(f"<line x1='{left+20+idx*190}' y1='{height-24}' x2='{left+50+idx*190}' y2='{height-24}' stroke='{color}' stroke-width='3'/>")
        lines.append(f"<text x='{left+58+idx*190}' y='{height-19}' font-family='sans-serif' font-size='13'>{name}</text>")
    lines += [f"<text x='{left+plot_w/2}' y='{height-42}' text-anchor='middle' font-family='sans-serif' font-size='14'>{x_label}</text>",
              f"<text transform='translate(20 {top+plot_h/2}) rotate(-90)' text-anchor='middle' font-family='sans-serif' font-size='14'>{y_label}</text>", "</svg>"]
    path.write_text("\n".join(lines) + "\n")


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--workflow-db", required=True)
    parser.add_argument("--lab-db", required=True)
    parser.add_argument("--out-dir", required=True)
    args = parser.parse_args()
    out = Path(args.out_dir)
    out.mkdir(parents=True, exist_ok=True)
    db = sqlite3.connect(f"file:{args.workflow_db}?mode=ro", uri=True)
    db.row_factory = sqlite3.Row
    lab = sqlite3.connect(f"file:{args.lab_db}?mode=ro", uri=True)
    lab.row_factory = sqlite3.Row

    workflow = dict(db.execute("select id,status,created_at,updated_at from workflows order by created_at desc limit 1").fetchone())
    ops = list(db.execute("select id,status,queue_key,retry_state_json,created_at,updated_at from ops"))
    results = list(db.execute("select op_id,error_json,completed_at,data_json from results order by completed_at"))
    now = datetime.now(timezone.utc)
    start = parse_time(workflow["created_at"])

    status = Counter((phase(r["id"]), r["status"]) for r in ops)
    failures = Counter()
    for row in ops:
        if row["status"] == "failed":
            state = json.loads(row["retry_state_json"])
            failures[state.get("LastError") or "unknown"] += 1

    cache = Counter()
    representation_counts = Counter()
    successes = []
    completion_groups: dict[str, Counter] = defaultdict(Counter)
    for row in results:
        if row["error_json"] != "null":
            continue
        p = phase(row["op_id"])
        completed = parse_time(row["completed_at"])
        successes.append((completed, p))
        completion_groups[row["completed_at"]][p] += 1
        if p == "combined":
            value = json.loads(row["data_json"])
            cache[(bool(value.get("cacheHit")), bool(value.get("providerCall")))] += 1
        elif p == "embedding":
            value = json.loads(row["data_json"])
            representation_counts[len(value.get("representations", []))] += 1

    cycles = sorted((parse_time(ts), counts) for ts, counts in completion_groups.items())
    gaps = [(cycles[i][0] - cycles[i-1][0]).total_seconds() for i in range(1, len(cycles))]
    mixed_cycles = sum(1 for _, counts in cycles if counts["combined"] and counts["embedding"])
    barrier_width = Counter(sum(counts.values()) for _, counts in cycles)

    progress_rows = list(lab.execute("select producer_occurred_at,recorded_at from lab_events where event_type='rag.preparation.progress/v1' order by sequence"))
    progress_times = [parse_time(r["recorded_at"]) for r in progress_rows]
    progress_gaps = [(progress_times[i] - progress_times[i-1]).total_seconds() for i in range(1, len(progress_times))]

    throughput = []
    buckets: dict[int, Counter] = defaultdict(Counter)
    for completed, p in successes:
        bucket = int((completed - start).total_seconds() // 1800)
        buckets[bucket][p] += 1
    cumulative = Counter()
    for bucket in range(max(buckets.keys(), default=-1) + 1):
        cumulative.update(buckets[bucket])
        throughput.append({"elapsed_hours": (bucket + 1) * 0.5,
                           "combined_interval": buckets[bucket]["combined"],
                           "embedding_interval": buckets[bucket]["embedding"],
                           "combined_cumulative": cumulative["combined"],
                           "embedding_cumulative": cumulative["embedding"]})

    artifact = db.execute("select count(*) n,coalesce(sum(length(body)),0) bytes,coalesce(avg(length(body)),0) avg_bytes,max(length(body)) max_bytes from artifacts").fetchone()
    recent = {}
    for hours in (1, 4):
        cutoff = now.timestamp() - hours * 3600
        recent[str(hours)] = Counter(p for completed, p in successes if completed.timestamp() >= cutoff)

    metrics = {
        "schemaVersion": "rag-preparation-latency-analysis/v1",
        "checkpointUtc": now.isoformat(),
        "workflow": workflow,
        "elapsedHours": (now - start).total_seconds() / 3600,
        "operationStatus": [{"phase": p, "status": s, "count": n} for (p, s), n in sorted(status.items())],
        "failureReasons": dict(failures),
        "successfulResults": dict(Counter(p for _, p in successes)),
        "combinedCacheResults": [{"cacheHit": hit, "providerCall": call, "count": count} for (hit, call), count in sorted(cache.items())],
        "embeddingRepresentationsPerRequest": dict(representation_counts),
        "schedulerCycles": {
            "count": len(cycles), "mixedPhaseCycles": mixed_cycles, "completionWidth": dict(barrier_width),
            "gapSeconds": {"mean": statistics.mean(gaps) if gaps else None, "p50": percentile(gaps, .5), "p90": percentile(gaps, .9), "p95": percentile(gaps, .95), "max": max(gaps, default=None)},
            "gapsOver60Seconds": sum(1 for gap in gaps if gap > 60),
        },
        "progressEvents": {"count": len(progress_times), "gapSeconds": {"p50": percentile(progress_gaps, .5), "p95": percentile(progress_gaps, .95), "max": max(progress_gaps, default=None)}},
        "recentThroughput": {hours: dict(counts) for hours, counts in recent.items()},
        "artifacts": {"count": artifact["n"], "bytes": artifact["bytes"], "averageBytes": artifact["avg_bytes"], "maxBytes": artifact["max_bytes"]},
        "limitations": [
            "SQLite records completion timestamps, not provider request start/end spans; cycle gaps are upper-bound cycle durations, not exact per-request latency.",
            "Operations completed after the checkpoint are absent.",
            "No prompts, source text, generated text, vectors, provider headers, endpoints, or credentials are exported.",
        ],
    }
    (out / "metrics.json").write_text(json.dumps(metrics, indent=2, sort_keys=True) + "\n")
    with (out / "cycles.csv").open("w", newline="") as f:
        writer = csv.writer(f)
        writer.writerow(["completed_at", "gap_seconds", "combined", "embedding", "total"])
        for i, (completed, counts) in enumerate(cycles):
            gap = "" if i == 0 else (completed - cycles[i-1][0]).total_seconds()
            writer.writerow([completed.isoformat(), gap, counts["combined"], counts["embedding"], sum(counts.values())])
    with (out / "throughput.csv").open("w", newline="") as f:
        writer = csv.DictWriter(f, fieldnames=list(throughput[0]) if throughput else ["elapsed_hours"])
        writer.writeheader()
        writer.writerows(throughput)
    svg_line(out / "cumulative-throughput.svg", "Durable preparation completion over time",
             {"combined": [(r["elapsed_hours"], r["combined_cumulative"]) for r in throughput],
              "embedding": [(r["elapsed_hours"], r["embedding_cumulative"]) for r in throughput]},
             "elapsed hours", "successful operations")
    svg_line(out / "interval-throughput.svg", "Durable preparation throughput per 30 minutes",
             {"combined": [(r["elapsed_hours"], r["combined_interval"]) for r in throughput],
              "embedding": [(r["elapsed_hours"], r["embedding_interval"]) for r in throughput]},
             "elapsed hours", "operations per 30 minutes")
    print(json.dumps({"outDir": str(out), "checkpointUtc": metrics["checkpointUtc"], "successes": metrics["successfulResults"], "failures": metrics["failureReasons"]}, sort_keys=True))


if __name__ == "__main__":
    main()
