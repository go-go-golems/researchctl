# Changelog

## 2026-07-19

- Initial workspace created


## 2026-07-19

Created isolated Flash combined/batched preparation speed experiment. Added implementation design, diary, and fifteen tasks; baseline preserves primary-GLM query-time behavior and treats batch response cardinality as strict.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/represent.go — Current preparation baseline

## 2026-07-19

Implemented combined Flash summary/question preparation in RAG commit af06136. A bounded batch-2 Flash prototype succeeded on canonical one-document and compact ten-document cold/warm runs; recorded speed-only report, including provider-profile confound and no-adoption recommendation.

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/combined_prepare.go — Combined preparation operator

## 2026-07-19

Added named model-ID generator routing in RAG commit 6403add so Flash preparation and primary answer providers can coexist. Focused/full RAG lint/vet/tests passed. The first routed one-document live attempt timed out at 120s in primary query-time generation, so no clean speed comparison yet; report updated.

