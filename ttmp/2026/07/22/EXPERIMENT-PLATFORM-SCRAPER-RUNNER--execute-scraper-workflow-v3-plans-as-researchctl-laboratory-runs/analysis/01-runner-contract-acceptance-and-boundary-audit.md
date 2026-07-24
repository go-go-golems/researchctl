---
Title: Runner contract acceptance and boundary audit
Ticket: EXPERIMENT-PLATFORM-SCRAPER-RUNNER
Status: active
Topics:
    - researchctl
    - experiments
    - architecture
DocType: analysis
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://pkg/lab/processrunner/runner_test.go
      Note: Graceful cancellation and protocol host proofs
    - Path: repo://ttmp/2026/07/22/EXPERIMENT-PLATFORM-SCRAPER-RUNNER--execute-scraper-workflow-v3-plans-as-researchctl-laboratory-runs/sources/smoke/01-summary.json
      Note: Observed cross-repository acceptance summary
    - Path: ws://scraper/pkg/researchrunner/runner_test.go
      Note: Contract custody privacy and cancellation proofs
    - Path: ws://scraper/ttmp/2026/07/22/SCRAPER-WORKFLOW-OBSERVATIONS--publish-canonical-workflow-v3-telemetry-and-experiment-observations/sources/smoke/01-summary.json
      Note: Successor observation acceptance evidence
ExternalSources: []
Summary: Evidence that the Researchctl-to-Scraper runner preserves ownership, identity, retries, cancellation, artifacts, and resume without shared internals.
LastUpdated: 2026-07-23T12:45:00-04:00
WhatFor: Review and rerun the cross-repository acceptance contract before changing either side of the process boundary.
WhenToUse: Use before RAG lowering, observation enrichment, or runner protocol changes.
---



# Runner contract acceptance and boundary audit

## Verdict

The bridge is production-shaped and domain neutral. Researchctl schedules cases, replicates, and attempts through its immutable laboratory. Scraper executes one subordinate Workflow V3 run per Researchctl attempt. The bridge exchanges canonical JSON and NDJSON frames only; neither repository imports the other's runtime or database package.

The first acceptance workload contains no RAG, model-provider, embedding, reranking, or TTC type. Its only domain payload is a small JSON value transformed by a versioned JavaScript package.

## Identity chain

Every accepted execution retains:

```text
Researchctl specification ID
  -> Researchctl run ID + replicate index
    -> Researchctl attempt ID + index
      -> opaque Scraper Workflow run ID
        -> Workflow plan digest
        -> registry generation
        -> task package name/version/bundle digest
        -> node attempt identities
        -> external-operation identities
        -> output artifact digests
```

The opaque Workflow ID is a deterministic hash of the Researchctl run and attempt IDs. It does not reuse either ID or reveal them in filenames. A new Researchctl attempt therefore creates a distinct Workflow database/run and preserves an earlier crashed attempt's subordinate evidence.

## Contract validation

The runner rejects before submission when any of these disagree:

- protocol, domain, or schema version;
- Workflow plan digest;
- plan catalog digest versus contract catalog digest;
- host catalog digest;
- ordered package name/version/bundle identities;
- plan input names versus selector bindings;
- resolved role/kind/ID selectors;
- input schema, SHA-256 digest, or size;
- required output observation policy;
- unknown fields or trailing JSON values.

Researchctl verifies artifact-root input paths before process launch. Scraper independently reads and verifies the same digest/size before staging bytes into its CAS. Final outputs are read through the CAS verifier, bounded, emitted as artifact frames, and independently digested and verified by Researchctl.

## Failure and retry boundaries

| Failure | Owner | Recorded behavior |
|---|---|---|
| retryable task failure | Scraper | another Workflow node attempt; same Researchctl attempt |
| external operation failure | Scraper | immutable operation completion plus aggregate metric/export |
| terminal Workflow failure | Scraper then Researchctl | complete status `failed`; Researchctl may start another attempt |
| runner crash after submission | Researchctl | failed attempt; next attempt creates another Workflow run |
| Researchctl timeout | both | runner interrupt, durable Workflow cancellation, Researchctl `failed` with `kind=timeout` |
| contract/input/catalog mismatch | bridge | closed error code, no Workflow submission |
| output canary | Researchctl process runner | frame rejected and content redacted |

No bridge code converts an internal Workflow retry into a Researchctl attempt.

## Observation privacy

Allowed frames contain only:

- lineage IDs and digests;
- terminal status;
- integer attempt/retry/operation counts;
- closed failure class, code, and retryable flag;
- registry generation;
- explicit final output bytes;
- canonical bounded external-operation JSONL and manifest;
- compact terminal result identity.

Task error messages, task inputs, provider bodies, completion keys, arbitrary event payloads, database rows, secret environment values, and stderr content are not projected. Scraper unit tests place a canary inside malformed input and prove it does not appear in any frame. Researchctl's generic process runner scans every frame and artifact byte sequence for configured canaries.

## Cross-repository smoke evidence

`scripts/01-smoke-scraper-workflow-runner.sh` freshly builds all three binaries and proves:

- generated Scraper contract equals the contract embedded in the Researchctl plan;
- 2 cases × 2 replicates produce 4 successful scientific runs;
- one runner killed after `workflow.submitted` produces one Researchctl retry;
- 5 distinct subordinate Workflow databases remain, including the crashed attempt;
- every selected attempt records `workflow.retries = 1`;
- every selected attempt records one failed external operation;
- every selected attempt has 3 verified artifacts;
- a second invocation executes 0 and resumes 4;
- timeout is classified as Researchctl `failed` / `kind=timeout`;
- the timed-out subordinate Workflow is durably `canceled`.

The committed summary is `sources/smoke/01-summary.json`.

## Ownership and deletion guards

Searches must remain empty:

```bash
# Researchctl must not import Scraper runtime packages.
rg 'go-go-golems/scraper' --glob '*.go' .

# Scraper runner must not import Researchctl packages.
rg 'go-go-golems/researchctl' --glob '*.go' pkg/researchrunner cmd/scraper-workflow-runner

# Integration core must remain workload-neutral.
rg -i 'rag|embedding|rerank|ttc|geppetto' \
  pkg/researchrunner cmd/scraper-workflow-runner pkg/taskpackages/researchfixture
```

The completed observations phase moved the hard domain contract to `scraper-workflow-execution/v2` and requires canonical `scraper-workflow-observations/v1` metrics, traces, and artifact custody. It did not move Workflow lifecycle ownership into Researchctl. RAG lowering may generate v2 configs but must not add RAG fields to this bridge contract.
