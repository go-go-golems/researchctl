# Tasks

## Phase 0 — Containment and clean baseline

- [x] Restore `experiments/real-provider-v2/inputs.json` to catalog input bindings <!-- t:r019-01 -->
- [x] Remove unrelated local manifest formatting changes and inventory intentional diffs <!-- t:r019-02 -->
- [x] Preserve sanitized exploratory scripts and profile fragments under the ticket <!-- t:r019-03 -->
- [x] Decide whether to revert `b06d8d6` concurrency or repair it in place <!-- t:r019-04 -->

## Phase 1 — Race-safe bounded concurrency

- [x] Add maximum-in-flight and cancellation tests with a counting generator <!-- t:r019-05 -->
- [x] Replace one-goroutine-per-item with a fixed worker pool or limited errgroup <!-- t:r019-06 -->
- [x] Aggregate usage and cost on a single coordinator goroutine <!-- t:r019-07 -->
- [x] Cancel sibling work on the first error and preserve deterministic ordering <!-- t:r019-08 -->
- [x] Pass `go test -race ./pkg/ragoperators -count=1` <!-- t:r019-09 -->

## Phase 2 — Exact profile and manifest identity

- [x] Open the Geppetto profile registry once per ProviderSet <!-- t:r019-10 -->
- [x] Default to `~/.config/pinocchio/profiles.yaml` with explicit source override <!-- t:r019-11 -->
- [x] Resolve generator, embedding, and reranker through profiles <!-- t:r019-12 -->
- [x] Validate exact profile engine/model manifest agreement before provider work <!-- t:r019-13 -->
- [x] Verify declared manifest digests or replace placeholder identity policy <!-- t:r019-14 -->
- [x] Compute and expose redacted effective-settings fingerprints <!-- t:r019-15 -->
- [x] Validate `gpt-5-nano-low` through Geppetto OpenAI Responses <!-- t:r019-16 -->

## Phase 3 — Cache identity v2

- [x] Define named generation cache identity and envelope contracts <!-- t:r019-17 -->
- [x] Include model, prompt, schema, adapter, and effective-settings fingerprints <!-- t:r019-18 -->
- [x] Add corruption, profile-change, and inference-parameter cache tests <!-- t:r019-19 -->

## Phase 4 — Durable progress

- [x] Add a progress sink to the operator environment <!-- t:r019-20 -->
- [x] Emit throttled representation phase progress <!-- t:r019-21 -->
- [x] Emit query start/completion events with index and count <!-- t:r019-22 -->
- [x] Serialize concurrent progress through one worker event writer <!-- t:r019-23 -->
- [ ] Add a researchctl event-following command or rag-eval progress wrapper <!-- t:r019-24 -->

## Phase 5 — Prepared corpus persistence

- [x] Define `rag-prepared-corpus-manifest/v1` and artifact layout <!-- t:r019-25 -->
- [x] Persist representations and embeddings atomically <!-- t:r019-26 -->
- [x] Choose and implement reopenable versus rebuilt Bleve index strategy <!-- t:r019-27 -->
- [x] Validate prepared bundle identity and corruption behavior <!-- t:r019-28 -->

## Phase 6 — Query-level resume

- [x] Define query checkpoint identity and envelope <!-- t:r019-29 -->
- [x] Persist successful query traces, metrics, and answers atomically <!-- t:r019-30 -->
- [x] Reuse validated checkpoints on replacement attempts <!-- t:r019-31 -->
- [x] Prove resumed and uninterrupted final results are identical <!-- t:r019-32 -->

## Phase 7 — Canonical bounded benchmark

- [x] Build a canonical ten-query subset from TTC relevance judgments <!-- t:r019-33 -->
- [x] Build the corresponding canonical document subset with lineage <!-- t:r019-34 -->
- [x] Run cold/warm one-document tests under two minutes <!-- t:r019-35 -->
- [ ] Run cold/warm ten-document tests under four minutes <!-- t:r019-36 -->
- [ ] Demonstrate interrupt-after-query-3 and resume <!-- t:r019-37 -->
- [x] Compare primary, `gpt-5-nano-low`, and Umans Flash profiles <!-- t:r019-38 -->
- [x] Write measured timing report and full 148-query estimate <!-- t:r019-39 -->

## Phase 8 — Authorization and delivery

- [ ] Run full unit, race, vet, security, and cutover checks <!-- t:r019-40 -->
- [x] Review acceptance evidence and decide whether RESEARCHCTL-016 may resume <!-- t:r019-41 -->
- [x] Update diary, changelog, relations, and reMarkable bundle <!-- t:r019-42 -->
