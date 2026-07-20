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


## 2026-07-19

Attempted isolated batch-size-1 Flash cold run with named generator routing and Flash preparation/answer model identity. Run run_01KXYQFPGXPXDKZEGTPRM71WZ8 failed after 23.76s because Flash returned an invalid combined response for chunk:9c5743f84a0d7ecc (RAG_COMBINED_RESPONSE_ITEM). Strict cardinality/identity behavior correctly rejected it; no retry or fallback occurred.


## 2026-07-19

Completed strict-schema Flash batch matrix. Batch 1 cold succeeded in 137.57s; batch 2 in 116.93s (approximate preparation/process remainder 37.757s vs 54.316s, 30.5% reduction); both warm runs were ~0.20s. Batch 4 reached query-time Flash citation validation failure after preparation. Updated strict combined schema/prompt and diagnostic errors in RAG commit c99f214.


## 2026-07-19

Added combined-batch generation cache v2 envelope/identity in RAG commit 984c9d1. Identity binds operator, canonical batch config, chunk digest group, model/prompt/schema, and effective settings; cache batch-size invalidation test and focused race test pass.


## 2026-07-19

Completed named Flash generator routing, strict malformed/cancellation/cache/race tests, and durable combined-preparation provider-call events. Observation run run_01KXYRN6N9CRK4WPDH367BK9CG recorded one cold cache miss and one provider call without source text. Speed report updated with batch matrix and recommendation.


## 2026-07-19

Final validation passed: full RAG go test, focused race suites, vet, lint, and gosec (zero issues). Uploaded RESEARCHCTL-020 Flash Preparation Speed Report bundle to /ai/2026/07/19/RESEARCHCTL-020. Report records batch-2 30.5% bounded speed result and limits.


## 2026-07-19

Ticket closed


## 2026-07-19

Full-corpus batch-2 preparation candidate run run_01KXYSNZ39GAC2R3X4348YX6SB started against the full 2.15MB TTC corpus and emitted total=904 combined batches, but failed after 23.65s on strict Flash output cardinality (got 1 item, want 2). Successful earlier batch responses remain in the content-addressed cache (two entries); no automatic retry/fallback was performed.

