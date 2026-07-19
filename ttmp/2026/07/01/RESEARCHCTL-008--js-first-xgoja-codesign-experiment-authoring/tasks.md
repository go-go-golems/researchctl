# Tasks

## Completed

- [x] Create RESEARCHCTL-008 ticket workspace for JS-first xgoja codesign experiment authoring.
- [x] Review xgoja help surface and the researchctl xgoja provider implementation.
- [x] Review the two Obsidian deep dives for the research graph API and codesign API.
- [x] Create ticket-local source review script (`scripts/01-source-review-and-xgoja-surface.sh`).
- [x] Create JS-first xgoja proof fixture (`scripts/fixtures/02-pipelined-overlap.js`).
- [x] Create executable proof script (`scripts/02-run-js-first-pipelined-smoke.sh`).
- [x] Verify the standalone xgoja host can run a JS script that defines a custom `jsDevice`, writes artifacts, and reports a latency improvement.
- [x] Write the intern-facing design/implementation guide.
- [x] Fix frontmatter validation issue found by `docmgr doctor`.
- [x] Add ticket validation script (`scripts/03-validate-ticket.sh`).
- [x] Run `scripts/03-validate-ticket.sh` and confirm `docmgr doctor` passes.
- [x] Add shared JS-first experiment authoring brief under `experiments-js/SHARED-BRIEF.md`.
- [x] Add ch17 disaggregation experiment designs and runnable D1-D3 JS scripts.
- [x] Add ch18 KV-cache / prefill-decode experiment designs and runnable H1/H2/A3/KV1/C1-C2 JS scripts.

## Follow-up candidates

- [ ] Create `experiments-js/lib/devices.js` with reusable `pipelinedDevice`, `divergenceDevice`, and `accessPatternDevice` fragments.
- [ ] Move the proof fixture into a canonical `experiments-js/ch10/pipelined-overlap.js` experiment.
- [ ] Add a JS program provenance helper that records entry script and local helper hashes.
- [ ] Add a jsverbs command wrapper for the canonical experiment.
- [ ] Update research graph experiment nodes to point at JS experiment programs and expect `codesign_program_manifest` artifacts.
