# Changelog

## 2026-07-20

- Initial workspace created


## 2026-07-20

Created evidence-backed scraper integration architecture and intern implementation guide. Confirmed rag-evaluation-system already uses scraper v0.0.4 for durable intake; designed nested researchctl/scraper/RAG lifecycle, per-batch operations, validated shards, selective retry, and final atomic prepared publication. Added probes proving manual retry leaves finalizer canceled and one scheduler process remains sequential.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/design-doc/01-scraper-workflow-engine-integration-architecture-and-implementation-guide.md — Primary architecture and implementation guide
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/reference/01-investigation-diary.md — Chronological investigation evidence
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/scripts/01-probe-scraper-retry-descendants.go — Failure recovery probe
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/scripts/02-probe-scraper-single-process-concurrency.go — Concurrency probe


## 2026-07-20

Validated frontmatter and ticket structure; docmgr doctor passed. Dry-run and final upload succeeded for RESEARCHCTL-022 Workflow Orchestration Integration Guide.pdf at /ai/2026/07/20/RESEARCHCTL-022.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/design-doc/01-scraper-workflow-engine-integration-architecture-and-implementation-guide.md — Validated and delivered primary guide
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/reference/01-investigation-diary.md — Recorded validation and delivery evidence


## 2026-07-20

Ticket closed


## 2026-07-20

Added a second architecture guide for typed progress events, existing go-go-goja connected EventEmitters, researchctl post-commit replay, SSE dashboards, and optional Redis Streams/Watermill scale-out. Revised the scraper integration design to add the four-layer event plane, bounded fan-out, Goja safety, replay, transport, and event-specific implementation/test phases.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/design-doc/01-scraper-workflow-engine-integration-architecture-and-implementation-guide.md — Revised scraper integration design
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/design-doc/02-eventemitter-progress-events-and-live-dashboard-architecture.md — New EventEmitter progress and live dashboard architecture guide
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/reference/01-investigation-diary.md — Recorded event architecture research and failures


## 2026-07-20

Validated the reopened ticket and published the revised architecture bundle, including both scraper and EventEmitter/dashboard guides plus the diary, to /ai/2026/07/20/RESEARCHCTL-022/RESEARCHCTL-022 Event Progress Architecture Revision.pdf without overwriting the original bundle.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/design-doc/01-scraper-workflow-engine-integration-architecture-and-implementation-guide.md — Validated revised primary design
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/design-doc/02-eventemitter-progress-events-and-live-dashboard-architecture.md — Validated and delivered new progress architecture
- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/20/RESEARCHCTL-022--integrate-resumable-workflow-orchestration-for-long-running-rag-preparation/reference/01-investigation-diary.md — Recorded validation and upload evidence


## 2026-07-20

Ticket closed


## 2026-07-20

Backfilled implementation diary: durable RAG combined-preparation workflow, real Flash smoke evidence, typed progress contract, and verified scraper PR #9.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/pkg/labprogress/progress.go — Researchctl progress contract
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/preparationworkflow/workflow.go — Durable RAG batch workflow


## 2026-07-20

Addressed scraper PR #9 review findings, verified all CI checks, advanced RAG to reviewed scraper revision, and backfilled diary Step 5.

### Related Files

- /home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/scraper/pkg/engine/store/sqlite/migrations/004_workflow_snapshot_touches.sql — Review fix
- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/go.mod — Reviewed scraper pin


## 2026-07-20

Backfilled durable embedding implementation, real provider artifact evidence, and explicit one-provider-request embedding cardinality bound (RAG commits 81fa3e4 through f8154e8).

### Related Files

- /home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/preparationworkflow/workflow.go — Durable embedding operation bound

