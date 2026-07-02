# Changelog

## 2026-07-01

- Initial workspace created


## 2026-07-01

Created JS-first xgoja experiment-authoring intern guide, source-review scripts, and a standalone pipelined jsDevice proof fixture. Validation passes; the proof fixture runs through dist/researchctl-jsverbs and writes normal codesign artifacts.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/design-doc/01-intern-guide-js-first-xgoja-codesign-experiment-authoring.md — Primary design and implementation guide
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/scripts/fixtures/02-pipelined-overlap.js — Executable proof that JS-first scripts can customize devices without Go changes


## 2026-07-01

Uploaded the JS-first xgoja guide + investigation diary bundle to reMarkable at /ai/2026/07/01/RESEARCHCTL-008-js-first-xgoja/RESEARCHCTL-008 JS First xgoja Guide.pdf.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/01/RESEARCHCTL-008--js-first-xgoja-codesign-experiment-authoring/design-doc/01-intern-guide-js-first-xgoja-codesign-experiment-authoring.md — Uploaded primary guide to reMarkable


## 2026-07-01

Validated and staged JS-first experiments for ch17 disaggregation (D1-D3) and ch18 KV-cache/prefill-decode tuning (H1, H2, A3, KV1, C1/C2); corrected ch17 D4 to deferred and kept generated s/ outputs ignored.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/experiments-js/SHARED-BRIEF.md — Authoring constraints
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/experiments-js/ch17-disaggregation/DESIGN.md — ch17 design
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/experiments-js/ch18-kv-cache/DESIGN.md — ch18 design


## 2026-07-01

Implemented the full 36-experiment program via 6 parallel subagents (one per chapter group) + demo-first reference; fixed 2 SIGTERM-timeout agents; smoke-tested all 36 (pass); aggregated results into a validated-results vault article (go-go-parc 86c721e).

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/experiments-js/ch10-pipelining/pipelined-overlap.js — Canonical reference demo for the JS-first workflow

