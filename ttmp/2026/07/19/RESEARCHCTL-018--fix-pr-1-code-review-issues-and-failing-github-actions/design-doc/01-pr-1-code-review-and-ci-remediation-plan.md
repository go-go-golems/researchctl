---
Title: 'PR #1 code review and CI remediation plan'
Ticket: RESEARCHCTL-018
Status: active
Topics:
    - ci
    - security
    - code-review
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: repo://Makefile
      Note: logcopter-check/lint/gosec/govulncheck targets define the local gate
    - Path: repo://cmd/researchctl/cmds/export.go
      Note: export format validation (P2 review)
    - Path: repo://cmd/researchctl/cmds/import_run.go
      Note: import-run needs to stage artifacts into laboratory custody
    - Path: repo://pkg/research/filesystem/plan.go
      Note: BuildPlan where duplicate-path detection will be added
    - Path: repo://ttmp/2026/07/18/RESEARCHCTL-015--qualify-real-providers-and-execute-a-complete-rag-dsl-v2-research-run/scripts/01-live-reranker-probe.go
      Note: stray script importing non-module package, breaks ./... tooling
ExternalSources: []
Summary: ""
LastUpdated: 2026-07-19T13:31:38.496117605-04:00
WhatFor: ""
WhenToUse: ""
---






# PR #1 code review and CI remediation plan

## Executive Summary

<!-- Provide a high-level overview of the design proposal -->

## Problem Statement

<!-- Describe the problem this design addresses -->

## Proposed Solution

<!-- Describe the proposed solution in detail -->

## Design Decisions

<!-- Document key design decisions and rationale -->

## Alternatives Considered

<!-- List alternative approaches that were considered and why they were rejected -->

## Implementation Plan

<!-- Outline the steps to implement this design -->

## Open Questions

<!-- List any unresolved questions or concerns -->

## References

<!-- Link to related documents, RFCs, or external resources -->
