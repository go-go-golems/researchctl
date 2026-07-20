# Tasks

## TODO

- [x] Freeze experiment scope: speed-only; Flash only for preparation; retain primary GLM answer path <!-- t:hchg -->
- [x] Design combined summary-plus-questions schema with stable per-chunk response IDs <!-- t:jhud -->
- [x] Design multi-chunk request contract and deterministic batching/response cardinality rules <!-- t:s0ru -->
- [x] Implement a combined preparation operator without altering the existing operators <!-- t:yj21 -->
- [ ] Add explicit Flash preparation provider profile and manifest identity checks <!-- t:jiey -->
- [x] Add batch-size factor with 1, 2, 4, and bounded token-budget variants <!-- t:ptjz -->
- [x] Preserve one output summary and configured question count per input chunk <!-- t:1ixh -->
- [ ] Add unit tests for batching, ordering, cardinality, malformed output, cancellation, and cache identity <!-- t:qgo0 -->
- [ ] Add prepared-corpus/cache identity fields for combined schema, batch configuration, and Flash effective settings <!-- t:x5nk -->
- [x] Create canonical speed-only TTC corpus subsets and run cold/warm preparation matrix <!-- t:j2xy -->
- [ ] Measure provider calls, preparation wall time, per-stage timing, throughput, cache behavior, and failures <!-- t:kxpc -->
- [x] Compare single-chunk baseline against combined and multi-document batch configurations <!-- t:aheq -->
- [ ] Write speed report and adoption recommendation without quality claims <!-- t:8cg2 -->
- [ ] Run focused/full/race/lint/vet/security validation and update diary/changelog <!-- t:9nz1 -->
- [ ] Validate ticket documentation and publish final evidence bundle <!-- t:ye5i -->
