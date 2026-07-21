#!/usr/bin/env python3
"""Run a source-free local Ollama embedding latency probe.

The request uses generated placeholder strings. The output records only timing,
vector cardinality/dimensions, and Ollama timing counters; vectors are discarded.
"""

from __future__ import annotations

import argparse
import json
import time
import urllib.request
from datetime import datetime, timezone
from pathlib import Path


def main() -> None:
    parser = argparse.ArgumentParser()
    parser.add_argument("--base-url", required=True, help="Operational endpoint; deliberately omitted from output")
    parser.add_argument("--model", default="nomic-embed-text:latest")
    parser.add_argument("--count", type=int, default=6)
    parser.add_argument("--out", required=True)
    args = parser.parse_args()
    # Approximate one raw chunk, one summary, and four questions without using corpus text.
    lengths = [1200, 500, 120, 120, 120, 120]
    inputs = [(f"synthetic embedding latency probe item {i} " + "x" * lengths[i % len(lengths)]) for i in range(args.count)]
    payload = json.dumps({"model": args.model, "input": inputs}).encode()
    request = urllib.request.Request(args.base_url.rstrip("/") + "/api/embed", data=payload, headers={"Content-Type": "application/json"})
    started = time.monotonic()
    with urllib.request.urlopen(request, timeout=240) as response:
        result = json.load(response)
    elapsed = time.monotonic() - started
    embeddings = result.pop("embeddings", [])
    report = {
        "schemaVersion": "local-embedding-latency-probe/v1",
        "recordedAt": datetime.now(timezone.utc).isoformat(),
        "model": args.model,
        "inputCount": len(inputs),
        "inputCharacters": sum(map(len, inputs)),
        "wallSeconds": elapsed,
        "vectorCount": len(embeddings),
        "dimensions": sorted({len(v) for v in embeddings}),
        "providerTimings": {k: v for k, v in result.items() if k.endswith("duration") or k.endswith("count")},
        "notice": "Synthetic strings only; vectors discarded; endpoint omitted from output.",
    }
    Path(args.out).write_text(json.dumps(report, indent=2, sort_keys=True) + "\n")
    print(json.dumps(report, sort_keys=True))


if __name__ == "__main__":
    main()
