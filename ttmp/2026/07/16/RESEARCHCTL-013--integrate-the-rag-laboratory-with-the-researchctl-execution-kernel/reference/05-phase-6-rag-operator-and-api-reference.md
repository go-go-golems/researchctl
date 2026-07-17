---
Title: Phase 6 RAG Operator and API Reference
Ticket: RESEARCHCTL-013
Status: complete
Topics:
    - researchctl
    - experiments
    - architecture
    - implementation-guide
DocType: reference
Intent: ""
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/code/wesen/go-go-golems/go-go-parc/Projects/2026/07/16/ARTICLE - Full TTC RAG Laboratory and go-go-parc Corpus Research Report.md
      Note: Reviewed report corrected against implementation
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcontract/README.md
      Note: RAG-owned DTO and worker boundary documentation
    - Path: repo://cmd/researchctl/doc/rag-api-reference.md
      Note: Versioned RAG contracts and trace/metric reference
    - Path: repo://cmd/researchctl/doc/rag-laboratory.md
      Note: Embedded end-to-end operator tutorial
    - Path: repo://cmd/researchctl/doc/rag-operator-playbook.md
      Note: Provider, import, parity, and incident guidance
    - Path: repo://examples/lab/rag-retrieval.js
      Note: Pure authoring example
    - Path: repo://internal/labsqlite/query.go
      Note: Generic provenance and scientific-status read model
ExternalSources: []
Summary: ""
LastUpdated: 0001-01-01T00:00:00Z
WhatFor: ""
WhenToUse: ""
---


# Phase 6 RAG Operator and API Reference

## Purpose

Phase 6 turns the completed contract and parity work into an operator-facing surface. It documents the pure authoring API, versioned trace/metric contracts, execution and import workflows, provider constraints, explicit unsupported-feature process, provenance/status output, and the boundary between candidate evidence and benchmark claims.

## Delivered surfaces

| Surface | Path | Purpose |
|---|---|---|
| User tutorial | `cmd/researchctl/doc/rag-laboratory.md` | Author, execute, inspect, export, and import RAG runs. |
| API reference | `cmd/researchctl/doc/rag-api-reference.md` | Specification, manifests, traces, metrics, and NDJSON protocol. |
| Operator playbook | `cmd/researchctl/doc/rag-operator-playbook.md` | Providers, secrets, external import, parity, incidents, and completion gate. |
| Mirrored runtime docs | `pkg/xgoja/providers/researchctl/doc/rag-*.md` | Keep generated/runtime distributions aligned with CLI documentation. |
| Pure example | `examples/lab/rag-retrieval.js` | Lifecycle-free `rag-retrieval-spec/v1` authoring. |
| Input example | `examples/lab/rag-inputs.json` | Immutable TTC catalog roles and identities. |
| RAG repository overview | `rag-evaluation-system/README.md` | Cross-repository ownership and worker usage. |
| DTO boundary reference | `rag-evaluation-system/pkg/ragcontract/README.md` | Observation-only API and protocol behavior. |

The pages use valid Glazed help frontmatter and are discoverable as `rag-laboratory`, `rag-api-reference`, and `rag-operator-playbook`.

## CLI contract

The native command is:

```bash
researchctl experiment run-rag <experiment.js> \
  --project <project> \
  --experiment-id <experiment> \
  --inputs <inputs.json> \
  --ttc-database <catalog.sqlite> \
  --runner <worker> \
  --runner-arg=<arg> \
  --timeout <duration>
```

The program exports data only. The runner is an explicit executable, receives no laboratory database handle, and communicates over `researchctl-rag-runner-stdio/v1`. Researchctl invokes it directly rather than through a shell.

External evidence uses `experiment import-run`. Operators must dry-run first, then import transactionally, export the imported run, and verify canonical reconstruction.

## Provenance and evaluation status output

`lab runs list` now includes:

```json
{
  "evidenceOrigin": "native",
  "sourceNamespace": "ledger",
  "evaluationStatus": "candidate"
}
```

Imported runs use `evidenceOrigin: imported` and retain their external `sourceNamespace`. Evaluation status comes from the canonical domain configuration tag. Missing historical/domain status is displayed as `unknown`, never guessed. `lab runs show` remains the full authoritative canonical export.

The status vocabulary is intentionally scientific rather than operational:

- `candidate`: provisional development data or judgments;
- `frozen`: explicitly frozen membership, judgments, and protocol;
- `unknown`: no declared status.

Run terminal status is separate. A successful run over a candidate dataset is still candidate evidence.

## Provider and secret rules

Embedding and reranking claims require provider implementation/version, model identity/digest where available, dimensions or request schema, endpoint behavior, tokenization/truncation, and request parameters. Real reranker parity remains deferred until these are frozen.

Secrets must not enter specifications, manifests, traces, artifact metadata, captured environment JSON, or command history. Operators provide them to a supervised worker through an environment or secret manager with diagnostic redaction. Missing capability fails before observations; no provider may be substituted silently.

## Unsupported-feature process

Filters, generated representations, and parent-chunk collapse remain authorable but are rejected. Enabling any unsupported feature requires this sequence:

1. Freeze semantic and trace representation.
2. Add capability declaration and validation.
3. Implement the behavior in every affected retrieval channel.
4. Record sufficient evidence to detect leakage or degradation.
5. Add golden, negative, cancellation, and protocol tests.
6. Update the API reference and operator playbook.
7. Remove the rejection only after all gates pass.

Filter support additionally requires pre/post-filter evidence and proof that no out-of-scope candidate reaches fusion.

## Reviewed report corrections

The Obsidian report `ARTICLE - Full TTC RAG Laboratory and go-go-parc Corpus Research Report.md` now states:

- the source inventory is large, while the selected immutable baseline snapshot contains 200 documents;
- specification IDs are content-derived, while run IDs are fresh replicate ULIDs;
- the implemented relevance grade is `1_PARTIAL`, not `1_INCOMPLETE`;
- filters are rejected rather than executed;
- expansion v0 was standalone external evidence, while corrected immutable v1 is both imported and rerun natively;
- reusable frontend components live in `packages/rag-evaluation-site`, while application pages live in `web`;
- the vault corpus remains design/inventory work, not an implemented evaluated corpus;
- candidate results are not frozen/adjudicated benchmark results.

## RESEARCHCTL-012 reconciliation

RESEARCHCTL-012 Phase 3 is closed as the architecture-level parent ledger. Contract, canonicalization, validation, catalog resolution, lineage, observation execution, baseline execution, repeated-run behavior, and package-boundary documentation are complete through RESEARCHCTL-013.

The two prototype deletion tasks were explicitly moved to RESEARCHCTL-013 Phase 7 rather than being claimed as completed cleanup. This leaves one active implementation ledger and preserves the coherent-cutover rule.

## Validation

```bash
GOWORK=off go test ./internal/labsqlite ./pkg/rag/labrunner ./cmd/researchctl/cmds -count=1
go run ./cmd/researchctl help --list | rg 'rag-'
go run ./cmd/researchctl help rag-laboratory
cmp cmd/researchctl/doc/rag-laboratory.md pkg/xgoja/providers/researchctl/doc/rag-laboratory.md
node -e "require('./examples/lab/rag-retrieval.js')"
python3 -m json.tool examples/lab/rag-inputs.json
```

Full repository tests, race tests, vet, lint, docmgr validation, and diff hygiene are Phase 6 exit requirements.
