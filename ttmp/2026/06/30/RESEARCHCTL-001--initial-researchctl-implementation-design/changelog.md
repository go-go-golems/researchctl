# Changelog

## 2026-06-30

- Initial workspace created


## 2026-06-30

Created initial implementation ticket, imported source documents, wrote intern-facing design guide, and recorded investigation diary.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/design-doc/01-initial-implementation-design-and-intern-guide.md — Primary design deliverable
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/reference/01-investigation-diary.md — Chronological investigation record
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/reference/02-imported-source-context.md — Imported source context


## 2026-06-30

Expanded tasks.md into phase-level implementation tracking with validation and commit checkpoints.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/reference/01-investigation-diary.md — Recorded task expansion rationale
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/tasks.md — Expanded implementation checklist


## 2026-06-30

Phase 1: implemented the core ResearchProjectSpec IR, serialization helpers, and valid fixtures.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/spec/types.go — Core IR and serialization helpers
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/testdata/fixtures/valid_minimal_project/project.yaml — Minimal valid fixture
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/testdata/fixtures/valid_simulation_sprint/project.yaml — Full valid fixture


## 2026-06-30

Phase 2: implemented graph indexing, structural validation, invalid fixtures, and golden validation outputs.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/graph/graph.go — Project graph index and reference extraction
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/validate/structural.go — Structural validation implementation
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/testdata/fixtures/invalid_missing_reference/project.yaml — Invalid reference fixture


## 2026-06-30

Added deferred project-local plugin runtime design and made review rule validation plugin-tolerant.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/validate/structural.go — Unknown review rule types now warn instead of fail
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/testdata/fixtures/valid_plugin_defined_rule/project.yaml — Fixture for plugin-defined review rule compatibility
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/design-doc/02-deferred-project-local-plugin-runtime-design.md — Deferred plugin runtime design


## 2026-06-30

Phase 3 and 4: implemented Cobra/Glazed-logging CLI skeleton, project loading, and go-go-goja researchctl grammar module.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/cmds/root.go — Root command and logging setup
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/main.go — CLI entry point
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/researchctl/builders.go — JavaScript fluent builder implementation
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/gojamodules/researchctl/module.go — go-go-goja native module exports
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/projectio/load.go — Project loader for YAML/JSON/JavaScript


## 2026-06-30

Phase 5 and 6: added filesystem planning, apply dry-run, safe writer, templates, force handling, and idempotence/conflict tests.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/cmd/researchctl/cmds/apply.go — Apply command with dry-run/write/force behavior
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/filesystem/plan.go — Filesystem planning and action classification
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/filesystem/templates.go — Generated file templates
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/filesystem/write.go — Safe plan execution


## 2026-06-30

Phases 7-9: added completion rules, report rendering, jsverbs/plugin examples, embedded help, README, CI smoke commands, and release readiness cleanup.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/README.md — User documentation
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/examples/jsverbs/research.js — jsverbs examples
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/plugin/registry.go — In-process plugin registry contracts
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/render/render.go — Markdown report block renderer
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/research/rules/rules.go — Built-in completion review rules


## 2026-06-30

Uploaded updated RESEARCHCTL-001 implementation bundle to reMarkable at /ai/2026/06/30/RESEARCHCTL-001.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/06/30/RESEARCHCTL-001--initial-researchctl-implementation-design/reference/01-investigation-diary.md — Final bundle content

