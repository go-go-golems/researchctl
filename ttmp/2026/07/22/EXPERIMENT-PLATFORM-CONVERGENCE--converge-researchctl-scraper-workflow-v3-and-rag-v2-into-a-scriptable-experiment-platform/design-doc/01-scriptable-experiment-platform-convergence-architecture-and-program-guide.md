---
Title: Scriptable experiment platform convergence architecture and program guide
Ticket: EXPERIMENT-PLATFORM-CONVERGENCE
Status: active
Topics:
    - architecture
    - researchctl
    - experiments
    - implementation-guide
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/code/wesen/go-go-golems/geppetto/pkg/js/modules/geppetto/module.go
      Note: Provider scripting boundary
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragcontract/types.go
      Note: Canonical RAG v2 domain contracts
    - Path: repo://pkg/lab/types.go
      Note: Domain-neutral experiment custody contracts
    - Path: ws://scraper/pkg/workflowv3/types.go
      Note: Durable workflow data-plane contracts
ExternalSources: []
Summary: Program architecture for converging Researchctl, Scraper Workflow V3, RAG v2, and Geppetto-backed operations into one scriptable experiment platform.
LastUpdated: 2026-07-22T23:15:00-04:00
WhatFor: Orient implementers, define ownership boundaries, order the child tickets, and prevent another use-case-specific experiment stack.
WhenToUse: Read first before implementing any child ticket in the experiment-platform convergence program.
---


# Scriptable experiment platform convergence architecture and program guide

## Executive summary

This ticket is the program-level home for a hard-cut convergence of four existing systems. Researchctl becomes the domain-neutral experiment control plane. Scraper Workflow V3 becomes the sole durable workflow execution plane. RAG v2 provides canonical RAG authoring, compilation, operators, and domain observations. Geppetto remains the provider/profile implementation used through thin RAG-owned workflow adapters. TTC is not the migration mechanism; it is the final acceptance workload.

The repositories already contain strong greenfield cores. The problem is that they are connected by multiple parallel paths: domain commands expand experiment matrices, RAG can execute directly, Workflow V3 is not yet Scraper's sole public product, and analysis often happens in ticket-local scripts. This program assembles one authoritative path and deletes superseded paths rather than preserving compatibility.

## Read this first: system vocabulary

- **Experiment**: a scientific question represented by cases, factors, replicates, observations, comparisons, and reports.
- **Case**: one immutable execution specification and one selected factor assignment.
- **Replicate**: an independent run of the same case.
- **Attempt**: a retry of a run after an execution failure. Attempts are not replicates.
- **Workflow**: one durable job graph used to execute a case.
- **Task**: a registered unit of domain work in a workflow.
- **External operation**: an admitted side effect such as an LLM request, embedding request, HTTP call, robot command, or laboratory instrument call.
- **Observation**: a generic or domain metric, trace, event, or artifact recorded for an experiment run.
- **Lowering**: compiling a domain plan, such as a RAG pipeline execution, into a Workflow V3 plan.

## Current architecture

The intended pieces already exist, but the control flow is fragmented.

```text
RAG JS study
  -> RAG compiler expands cells
  -> rag-eval study command loops over cells and replicates
  -> Researchctl executes one specification at a time
  -> rag-worker directly runs ragengine
  -> Researchctl records results

Separately:
Workflow JS -> Workflow V3 plan -> Workflow V3 runtime -> operation ledger

Separately:
TTC Go sweep -> Workflow V3 TTC package -> custom files -> Python analysis
```

Important evidence:

- Researchctl's domain-neutral laboratory contracts are in `researchctl/pkg/lab/types.go` and `researchctl/pkg/lab/runtime.go`.
- Immutable laboratory persistence and automatic replicate numbering are in `researchctl/internal/labsqlite/`.
- The generic external process runner is in `researchctl/pkg/lab/processrunner/`.
- Workflow V3 IR, runtime, persistence, and JS authoring are in `scraper/pkg/workflowv3/`, `pkg/workflowv3runtime/`, `pkg/workflowv3sqlite/`, and `pkg/gojamodules/workflow/`.
- Canonical RAG v2 contracts and compilation are in `rag-evaluation-system/pkg/ragcontract/`, `pkg/ragmodel/`, and `pkg/ragcompiler/`.
- RAG execution and domain metrics are in `pkg/ragengine/` and `pkg/ragoperators/`.
- Geppetto profile and provider surfaces are in `geppetto/pkg/engineprofiles/`, `pkg/inference/`, `pkg/embeddings/`, `pkg/rerank/`, and `pkg/js/modules/geppetto/`.

## Target architecture

```text
+---------------------------------------------------------------+
| Researchctl: experiment control plane                         |
| JS plan, cases, factors, replicates, ordering, resume,         |
| laboratory custody, queries, analysis, charts, reports         |
+-------------------------------+-------------------------------+
                                |
                    canonical execution specification
                                |
+-------------------------------v-------------------------------+
| Scraper Workflow V3: execution data plane                     |
| workflow plan, jobs, map/reduce, leases, retries, gates,       |
| budgets, artifacts, external operations, telemetry summary     |
+-------------------------------+-------------------------------+
                                |
                   registered domain task catalog
                                |
+-------------------------------v-------------------------------+
| RAG v2: domain toolkit                                         |
| JS authoring, canonical IR, lowering, chunking, generation,     |
| embedding, indexing, retrieval, answering, quality metrics      |
+-------------------------------+-------------------------------+
                                |
                         thin provider adapters
                                |
+-------------------------------v-------------------------------+
| Geppetto: provider and profile layer                           |
| inference, embeddings, reranking, usage, events, credentials    |
+---------------------------------------------------------------+
```

The dependency rule is strict: generic layers do not import domain layers. Researchctl stores opaque domain configuration. Scraper executes registered tasks without understanding RAG. RAG may depend on Scraper contracts and Geppetto. Geppetto remains independent.

## Responsibility matrix

| Concern | Owner | Explicit non-owner |
|---|---|---|
| Cases, factors, replicates, ordering | Researchctl | RAG, Scraper, TTC |
| Run/attempt custody and experiment artifacts | Researchctl | TTC |
| Jobs, leases, retries, gates, budgets | Scraper | Researchctl, RAG |
| External-operation admission and timing | Scraper | Researchctl |
| RAG pipeline semantics and quality metrics | RAG-eval | Researchctl, Scraper |
| Provider profiles and calls | Geppetto | Researchctl, Scraper |
| Workload-specific selections and hypotheses | TTC script | all core packages |
| Cross-run statistics and reports | Researchctl | ticket-local scripts |

## Canonical end-to-end flow

```pseudo
plan = evaluateExperimentScript()
validate(plan)

for scheduledCase in plan.schedule():
    for replicate in scheduledCase.replicates:
        if laboratory.hasTerminalRun(case.identity, replicate):
            continue

        specification = scheduledCase.specification
        run = laboratory.createRun(specification, replicate)
        result = runner.execute(run)

        // Scraper runner path
        workflowPlan = loadCanonicalWorkflow(specification.domainConfig)
        workflowRun = scraper.submit(workflowPlan, specification.inputs)
        scraper.waitForTerminal(workflowRun)
        emitWorkflowObservations(workflowRun)
        emitDomainObservations(workflowRun.outputs)

analysis = evaluateAnalysisScript(laboratory.query(plan.id))
publish(analysis.tables, analysis.figures, analysis.report)
```

## Identity model

Identities must compose rather than overwrite one another:

```text
project_id
  -> experiment_id
      -> experiment_plan_digest
          -> case_id / specification_id
              -> replicate_index / researchctl_run_id
                  -> researchctl_attempt_id
                      -> scraper_workflow_run_id
                          -> node_key / task_attempt
                              -> external_operation_id
```

Every bridge records parent and child identities explicitly. A retry increments an attempt; it never increments a replicate. A workflow retry does not create a new Researchctl run unless the entire run policy says so.

## Metric ownership

Scraper derives generic execution observations from durable records, for example `workflow.elapsed`, `workflow.retry_count`, and `workflow.external_operations.failed`. RAG tasks emit domain observations such as `rag.recall`, `rag.mrr`, `rag.chunks`, and `rag.answer.faithfulness`. Geppetto provides provider usage to the RAG adapter. Researchctl stores all observations and computes cross-run statistics without pretending to own their domain semantics.

## Program tickets and navigation

Every child ticket belongs to this program:

1. **EXPERIMENT-PLATFORM-CONVERGENCE** — this umbrella architecture and milestone ledger.
2. **RESEARCHCTL-EXPERIMENT-PLANS** — generic plan, scheduling, replicate, and resume semantics.
3. **SCRAPER-WORKFLOW-V3-PRODUCT-CUTOVER** — Workflow V3 as Scraper's sole public engine.
4. **EXPERIMENT-PLATFORM-SCRAPER-RUNNER** — generic Researchctl-to-Scraper vertical slice.
5. **SCRAPER-WORKFLOW-OBSERVATIONS** — canonical retry-aware workflow telemetry.
6. **RAG-V2-WORKFLOW-LOWERING** — compile RAG v2 executions into Workflow V3.
7. **RAG-GEPPETTO-WORKFLOW-OPERATIONS** — durable provider operations without changing Geppetto.
8. **RESEARCHCTL-EXPERIMENT-ANALYSIS** — reproducible query, reduction, graphing, and reports.
9. **RAG-V2-EXECUTION-CUTOVER** — delete competing RAG execution paths.
10. **TTC-SCRIPTED-EXPERIMENT-ACCEPTANCE** — final thin-script acceptance workload.

The cleanup stage adds three repository-owned workstreams beneath this umbrella:

- **RESEARCHCTL-LEGACY-CLEANUP** — remove the obsolete manifest graph-patch path now and gate direct codesign lifecycle deletion on experiment plans and analysis.
- **SCRAPER-LEGACY-CLEANUP** — freeze and classify the still-active old engine, then delete it only after the Workflow V3 product cutover.
- **RAG-EVAL-LEGACY-CLEANUP** — remove isolated TTC and compatibility code now while preserving direct RAG execution as a parity oracle until Workflow V3 lowering succeeds.

The Researchctl tickets are under `/home/manuel/workspaces/2026-06-30/benchmark-cpu-inference/researchctl/ttmp/2026/07/22/`. Scraper tickets are under the sibling `scraper/ttmp/2026/07/22/`. RAG tickets are under `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/ttmp/2026/07/22/`.

## Dependency graph

```text
                   +---------------------------+
                   | RESEARCHCTL-EXPERIMENT-   |
                   | PLANS                     |
                   +-------------+-------------+
                                 |
+------------------------+       |
| SCRAPER-WORKFLOW-V3-   |       |
| PRODUCT-CUTOVER        |       |
+-----------+------------+       |
            +------------v-------v----------------+
            | EXPERIMENT-PLATFORM-SCRAPER-RUNNER |
            +------------+------------------------+
                         / \
                        /   \
        +--------------v+   +v-------------------+
        | SCRAPER-       |   | RAG-V2-WORKFLOW-  |
        | OBSERVATIONS   |   | LOWERING           |
        +------+---------+   +----------+----------+
               |                        |
               |             +----------v----------+
               |             | RAG-GEPPETTO-       |
               |             | WORKFLOW-OPERATIONS |
               |             +----------+----------+
               |                        |
        +------v------------------------v----+
        | RESEARCHCTL-EXPERIMENT-ANALYSIS   |
        +-----------------+------------------+
                          |
               +----------v-----------+
               | RAG-V2-EXECUTION-    |
               | CUTOVER              |
               +----------+-----------+
                          |
               +----------v-----------+
               | TTC-SCRIPTED-        |
               | ACCEPTANCE           |
               +----------------------+
```

## Major decisions

### Decision: hard cut rather than compatibility migration

- **Context:** The repositories contain parallel generations of engines and adapters.
- **Options considered:** Preserve old commands with adapters; deprecate gradually; hard-cut after each replacement passes.
- **Decision:** Hard-cut each subsystem once its focused acceptance test passes.
- **Rationale:** The user explicitly does not require legacy compatibility, and compatibility layers would institutionalize the ambiguity this program removes.
- **Consequences:** Deletion maps and negative tests are mandatory. Feature branches may be disruptive.
- **Status:** accepted.

### Decision: two scripting levels

- **Context:** Both experiments and workflows need JS authoring.
- **Decision:** Researchctl scripts describe experiments; Scraper scripts describe one execution workflow. Domain modules contribute pure descriptors to either host.
- **Rationale:** This prevents Researchctl and Scraper from becoming competing schedulers.
- **Consequences:** Authoring values must compile to portable data before execution.
- **Status:** accepted.

### Decision: TTC is an acceptance test, not a migration foundation

- **Context:** TTC previously accumulated generic runner and analysis responsibilities.
- **Decision:** Build domain-neutral and deterministic slices first; port TTC last.
- **Rationale:** Every intermediate step must leave a reusable capability.
- **Consequences:** TTC-specific code receives no incremental compatibility fixes.
- **Status:** accepted.

## Implementation milestones

1. Agree on the canonical contracts and deletion maps in this document.
2. Land Researchctl experiment plans and Scraper Workflow V3 productization independently.
3. Prove a non-RAG Researchctl-to-Scraper run with retries and artifacts.
4. Publish canonical workflow observations.
5. Add deterministic RAG lowering and fixture tasks.
6. Add Geppetto-backed operation adapters.
7. Add Researchctl analysis and publication.
8. Hard-cut RAG execution and delete superseded code.
9. Pass the TTC scripted acceptance study.

## Program-level test strategy

Each child ticket has unit and integration tests. The program adds cross-repository contract fixtures:

- canonical JSON golden files for every boundary;
- runner handshake and cancellation tests;
- identity lineage assertions;
- retry-versus-replicate tests;
- secret-canary tests;
- crash/restart tests;
- deterministic analysis regeneration;
- a final real-provider study authorized separately from framework tests.

## Risks and controls

- **Risk: moving orchestration without simplifying it.** Control: delete the old owner in the same cutover.
- **Risk: generic contracts absorb RAG concepts.** Control: test with echo/sleep and HTTP fixture domains first.
- **Risk: two durable databases disagree.** Control: Researchctl owns experiment custody; Scraper owns workflow execution. Link by immutable IDs, do not mirror mutable state.
- **Risk: JS becomes an untyped bag of maps.** Control: Go-backed builders, generated TypeScript, strict canonical decoders, and pure authoring runtimes.
- **Risk: analysis repeats TTC's boundary mistake.** Control: standard observations derive from durable workflow records and include boundary definitions.

## Definition of program completion

The program is complete when a clean checkout can define, execute, resume, analyze, and publish the TTC study through JS without TTC-specific Go orchestration or ticket-local analysis scripts; all failed operations remain visible; quality and performance metrics share run identity; and the superseded execution paths are deleted.

## A foundational tour of the four layers

The architecture becomes easier to reason about when the reader follows one execution from intent to evidence. Consider a script that asks whether batching four chunks per LLM request is faster than batching two. The script does not perform the work. It constructs a durable description of the work and the comparison. Each lower layer receives a narrower responsibility.

Researchctl first turns the declared cases and replicates into scientific runs. It knows that `batch=2` and `batch=4` are two cases and that each needs three replicates. It does not know what a chunk is. Scraper receives one run's workflow plan and schedules its jobs. It knows that one node depends on another and that an external operation failed, but it does not know whether the operation summarized text. RAG-eval gives the jobs their domain meaning. It knows how chunks, representations, embeddings, indexes, and retrieval metrics relate. Geppetto performs the provider call selected by a resolved profile. It does not know that this call belongs to an experiment.

This narrowing is the central design property. A lower layer supplies facts to a higher layer, but it does not inherit the higher layer's policy.

```text
Question: Is batch=4 better than batch=2?
  Researchctl responsibility: construct six runs and compare their observations
  Scraper responsibility: execute each run durably and expose execution facts
  RAG responsibility: define the actual RAG jobs and quality measurements
  Geppetto responsibility: perform model/embedding/reranking calls
```

### What each layer must not do

Researchctl must not import `ragcontract` or understand retrieval metrics. If it does, biology and systems experiments become second-class. Scraper must not expand experiment matrices; otherwise retries, cases, and replicates become confused. RAG-eval must not open Researchctl's SQLite database or invent run custody. Geppetto must not emit Workflow V3 records directly because it is used by applications that do not use Scraper.

These negative responsibilities are not stylistic preferences. They are tests for architectural drift. Every new API should be reviewed by asking whether its types belong to the package's vocabulary.

## Reading the current repositories as an intern

The repositories contain both the target architecture and historical paths. An intern should begin with the target cores rather than reading directories alphabetically.

### Researchctl reading path

Read `pkg/lab/types.go` first. It defines the durable nouns: specification, run, attempt, metric, trace, and artifact. Then read `pkg/lab/runtime.go` to see the interfaces that create those records. Finally read `internal/labsqlite/execution.go` while following one test in `internal/labsqlite/execution_test.go`. This establishes what Researchctl already guarantees before experiment plans are added.

The project graph in `pkg/research/` solves a different problem: hypotheses, evidence, decisions, and reports. The convergence program should connect laboratory runs to that graph without merging their schemas. Scientific execution and scientific argument are related, but they have different lifecycles.

### Scraper reading path

Begin at `pkg/workflowv3/types.go`, then follow compilation through `pkg/workflowv3/compiler.go`. Read `pkg/gojamodules/workflow/authoring.go` to understand how JavaScript creates a plan without becoming the runtime. The execution path continues through `pkg/workflowv3runtime/engine.go`, `dispatcher.go`, and `pkg/workflowv3sqlite/`.

Only after that should the reader inspect `pkg/engine/`, `pkg/workflow/`, and site manifests. Those packages explain why a hard cut is needed, but they should not shape the new public contract.

### RAG-eval reading path

`pkg/ragcontract/README.md` states the canonical contract boundary. Follow with `pkg/ragmodel`, `pkg/gojamodules/rag`, and `pkg/ragcompiler`. The important sequence is authoring value, canonical IR, and executable domain plan. `pkg/ragoperators` contains semantics, while `pkg/ragengine` contains the current direct execution route that will be replaced as a production scheduler.

### Geppetto reading path

Because Geppetto is not being remodeled, read it to identify stable consumption points. Profiles are under `pkg/engineprofiles`; inference execution is under `pkg/inference`; embeddings and reranking have dedicated packages; provider usage events live under `pkg/events` and `pkg/observability`. The integration ticket should adapt those APIs rather than requesting new cross-framework concepts from Geppetto.

## A complete worked execution

The following trace shows the identities and transitions for one successful replicate after a task retry.

```text
1. experiment_plan_digest = sha256:plan
2. case_id               = batch-4-concurrency-2
3. specification_id      = sha256:spec
4. replicate_index       = 2
5. researchctl_run_id    = run-42
6. researchctl_attempt   = attempt-1
7. workflow_run_id       = wf-run-42-attempt-1
8. node summarize/item-3 attempt 1
9. external operation op-17 admitted
10. op-17 failed with class=timeout
11. node summarize/item-3 attempt 2
12. external operation op-18 admitted
13. op-18 succeeded with actual usage
14. workflow reaches terminal succeeded
15. Scraper projects retry-aware observations
16. Researchctl closes attempt-1 and selects it for run-42
17. analysis groups run-42 with the other batch-4/concurrency-2 replicates
```

Nothing in this sequence is disposable bookkeeping. The separate identities let an analyst ask whether the scientific replicate succeeded, whether execution needed retries, and how much provider work was consumed. Collapsing them into one `runId` makes those questions impossible to answer reliably.

## Contract review checklist

When a child ticket proposes a schema or API, review it with these questions:

1. Which repository owns every noun in the type?
2. Is the value authoring-time, execution-time, or analysis-time?
3. Does it participate in canonical identity?
4. Can it contain secrets or unbounded domain payloads?
5. Is it durable authority or a derived view?
6. What happens when the process crashes immediately before and after the write?
7. How is version compatibility handled when no legacy support is required?
8. Which child ticket deletes the superseded path?

## Intern program onboarding

A new engineer should not begin by implementing TTC. Their first week should build a controlled mental model:

- Run one Researchctl process-runner fixture and inspect its exported run.
- Run one Workflow V3 fixture through restart and inspect its terminal snapshot.
- Compile one RAG v2 example script and inspect canonical JSON without provider contact.
- Resolve one Geppetto profile in a test and identify which fields are secret.
- Draw the identity tree for one case, replicate, attempt, workflow run, task retry, and provider operation.
- Explain which repository owns each transition.

The program is ready for implementation only when reviewers can answer those questions consistently. The desired result is not merely fewer commands. It is a system in which each fact has one owner and each script compiles into an explicit durable contract.

## References

- `researchctl/README.md`
- `researchctl/pkg/lab/types.go`
- `researchctl/pkg/lab/runtime.go`
- `researchctl/internal/labsqlite/execution.go`
- `researchctl/pkg/lab/processrunner/`
- `scraper/pkg/workflowv3/`
- `scraper/pkg/workflowv3runtime/`
- `scraper/pkg/workflowv3sqlite/`
- `scraper/pkg/gojamodules/workflow/authoring.go`
- `rag-evaluation-system/pkg/ragcontract/README.md`
- `rag-evaluation-system/pkg/gojamodules/rag/README.md`
- `rag-evaluation-system/pkg/ragcompiler/`
- `rag-evaluation-system/pkg/ragengine/`
- `rag-evaluation-system/pkg/ragoperators/`
- `geppetto/pkg/js/modules/geppetto/`
