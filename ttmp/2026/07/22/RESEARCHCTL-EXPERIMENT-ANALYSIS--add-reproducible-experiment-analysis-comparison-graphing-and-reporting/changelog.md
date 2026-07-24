# Changelog

## 2026-07-22

- Initial workspace created


## 2026-07-22

Created and expanded the cross-linked textbook-style intern design and implementation guide; validated ticket with docmgr doctor

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/22/RESEARCHCTL-EXPERIMENT-ANALYSIS--add-reproducible-experiment-analysis-comparison-graphing-and-reporting/design-doc/01-reproducible-experiment-analysis-and-reporting-design-and-implementation-guide.md — Primary intern guide and implementation reference


## 2026-07-22

Published the expanded intern guide in the Scriptable Experiment Platform Intern Guides reMarkable bundle at /ai/2026/07/22/EXPERIMENT-PLATFORM-CONVERGENCE

## 2026-07-23

Implemented closed JS-defined immutable experiment analysis, unit-aware run-sampling reducers, deterministic tables/SVG/Markdown publication, CLI/help, privacy bounds, and cross-repository Workflow V3 acceptance.

### Related Files

- cmd/researchctl/cmds/analysis.go — Analysis CLI
- pkg/experimentanalysis/publish.go — Write-once artifact publication and chart rendering
- pkg/experimentanalysis/reduce.go — Missing-aware unit-safe statistical reducers
- pkg/experimentanalysis/types.go — Versioned analysis contracts


## 2026-07-23

Closed after full, race, lint, build, deterministic publication, privacy, and cross-repository Workflow V3 acceptance.

## 2026-07-23

Added explicit query-scope selection and within-run aggregation so domain observations reduce to one value per scientific run before cross-replicate statistics.

### Related Files

- pkg/experimentanalysis/reduce.go — Scope-aware two-level reduction preserving run sampling
