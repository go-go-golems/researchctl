# Changelog

## 2026-07-19

- Initial workspace created


## 2026-07-19

T1.1: study-full.js validates with full catalog inputs; study explain confirms 13 operators including rerank.cross-encoder and generate.answer.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/real-provider-v2/study-full.js — Full study with rerank and answer


## 2026-07-19

T1.2: verified Mac reranker tunnel (127.0.0.1:18012 healthy), local Ollama has qwen3:8b and nomic-embed-text:latest.


## 2026-07-19

T1.3: initialized fresh researchctl laboratory at /tmp/researchctl-016.db; provider config verified at /tmp/researchctl-015-real-provider-host/providers.yaml.


## 2026-07-19

T2.1-T2.2: bounded preview run_01KXXHMWZ0MRTQH8QF14BG7Y4M succeeded with 25 operators, 11 artifacts, 1 trace; trace contains rerank.cross-encoder (1 entry) and generate.answer (succeeded). This confirms the full pipeline works through researchctl with real providers.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/real-provider-v2/study-full.js — Bounded preview confirmed rerank+answer through researchctl


## 2026-07-21

Measured v9 preparation latency and storage growth, documented scheduler barrier and source-bearing payload defect, stopped invalid run, and added an intern-ready repair guide plus redacted analysis scripts

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/19/RESEARCHCTL-016--run-full-ttc-evaluation-study-with-real-providers-and-produce-quality-metrics/design-doc/02-why-full-ttc-durable-preparation-is-slow-analysis-and-optimization-guide.md — Primary analysis and implementation guide
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/19/RESEARCHCTL-016--run-full-ttc-evaluation-study-with-real-providers-and-produce-quality-metrics/scripts/02-preparation-latency/01-analyze-preparation.py — Reproducible evidence extraction


## 2026-07-21

Published the preparation latency analysis and investigation diary as a bundled PDF to reMarkable /ai/2026/07/21/RESEARCHCTL-016

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/19/RESEARCHCTL-016--run-full-ttc-evaluation-study-with-real-providers-and-produce-quality-metrics/design-doc/02-why-full-ttc-durable-preparation-is-slow-analysis-and-optimization-guide.md — Uploaded primary analysis guide

