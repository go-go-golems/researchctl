---
Title: 'Full TTC real-provider evaluation study: architecture and implementation guide'
Ticket: RESEARCHCTL-016
Status: active
Topics:
    - experiments
    - researchctl
    - rag
    - evaluation
DocType: design-doc
Intent: long-term
Owners: []
RelatedFiles:
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/rag-sol2/study.js
      Note: Fixture-only parity matrix (10 cells × 148 queries)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/real-provider-v2/base.js
      Note: Shared pipeline and retrieval plan
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/real-provider-v2/study-full.js
      Note: |-
        Full study with rerank and answer generation
        Full study with rerank and answer
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/experiments/real-provider-v2/study.js
      Note: Retrieval-only candidate study (no rerank/answer)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragengine/engine.go
      Note: Pipeline execution engine
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragoperators/evaluate.go
      Note: |-
        Metric evaluation (precision, recall, MRR, nDCG, hit-rate)
        Metric evaluation
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/ragproviders/provider_set.go
      Note: ProviderSet construction and execution preflight
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/ttc.go
      Note: |-
        TTC catalog resolver for corpus and evaluation datasets
        TTC catalog resolver
ExternalSources: []
Summary: Intern-facing guide for running the full 148-query TTC evaluation study with real providers and producing quality metrics.
LastUpdated: 2026-07-19T16:00:00-04:00
WhatFor: Enable a new engineer to understand the system and execute the first real quality evaluation.
WhenToUse: Read before starting work on RESEARCHCTL-016.
---


# Full TTC real-provider evaluation study

## 1. Executive summary

This ticket runs the first real-provider quality evaluation on the TTC (The Tree Center) evaluation set. The infrastructure is built and proven (RESEARCHCTL-015); the 148-query evaluation dataset exists in `data/rag-eval.db`; the real providers (Ollama `qwen3:8b`, `nomic-embed-text`, Mac BGE reranker) are qualified. What has never been done is running the full 148-query study with real providers to produce actual precision, recall, MRR, nDCG, and hit-rate numbers against the adjudicated relevance judgments.

The output will be the first candidate-quality evidence for the TTC RAG pipeline — not a benchmark claim, but real retrieval and answer quality measured against human-judged relevance.

## 2. Problem statement and scope

### What we have

- **200 TTC documents** imported into `data/rag-eval.db` as a single corpus snapshot (`sha256:be434a1422487d33e324b5f3833067dcc530efab2df0fea2f7e7bfa9ca86f409`).
- **148 evaluation queries** in `candidate:ttc-expansion-v1` with:
  - `expected-answerable` queries with relevant document revision IDs;
  - `unanswerable-in-declared-corpus` queries (negative controls);
  - `ambiguous-requires-policy-review` queries;
  - `unknown-requires-source-review` queries.
- **A fixture-only parity matrix** (`experiments/rag-sol2`) that ran 10 cells × 148 queries = 1,480 executions with deterministic fixture providers. This proved plumbing but produced no model-quality signal.
- **A bounded real-provider study** (`experiments/real-provider-v2`) that ran 1 record and 1 query with no relevance IDs. This proved the real provider path but produced no quality signal.
- **A full product run** that exercised reranking + answer generation on 1 record. This proved the complete pipeline but is not a study.

### What we need

1. Run the full 148-query study with real providers through researchctl.
2. Produce per-query and aggregate quality metrics (precision@5, recall@5, hit-rate@5, MRR, nDCG@5).
3. Record usage, cost, latency, and storage metrics.
4. Capture complete traces for inspection.
5. Export and verify reconstruction.

### What is out of scope

- Model tuning (chunk size, representation strategy, fusion weights) — that is a follow-up.
- Obsidian vault ingestion — that is RESEARCHCTL-017.
- Adjudicated benchmark status — this run remains `candidate` / `benchmarkClaim: false`.

## 3. System architecture

### Overview

The RAG evaluation system is a Go monorepo at `/home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system`. It compiles JavaScript study definitions into immutable pipeline IR, executes them through a worker process, and records all evidence through researchctl's laboratory.

```
┌─────────────────────────────────────────────────────────────────┐
│                    Study Authoring (JavaScript)                  │
│                                                                  │
│  study.js ──require("rag")──▶ Pipeline + QueryPlan + Variants    │
│                                  + Reranker + Generator           │
│                                      │                           │
│                                      ▼                           │
│                          compileStudy(inputs)                    │
│                                      │                           │
│                                      ▼                           │
│                    ragcontract.Study (typed IR)                  │
│                                      │                           │
└──────────────────────────────────────┼───────────────────────────┘
                                       │
                                       ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Input Resolution                              │
│                                                                  │
│  inputs.json ──▶ TTC catalog resolver ──▶ ResolvedInputs        │
│  (catalog refs)    (data/rag-eval.db)     (staged envelopes)    │
│                                      │                           │
│                                      ▼                           │
│              Expand(study, resolved) → []ExpandedCell             │
│                                      │                           │
│                                      ▼                           │
│            WrapExecution(cell) → SpecificationRecord             │
│                                      │                           │
└──────────────────────────────────────┼───────────────────────────┘
                                       │
                                       ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Researchctl Laboratory                        │
│                                                                  │
│  researchctl experiment execute-spec <spec.json>                │
│    --project project.yaml                                        │
│    --experiment-id EXP-001                                       │
│    --runner-command rag-worker                                    │
│    --runner-arg --provider-profile real                           │
│    --runner-arg --provider-config providers.yaml                 │
│                                      │                           │
│                                      ▼                           │
│              rag-worker (subprocess)                              │
│    ┌─────────────────────────────────┐                           │
│    │  1. Load ProviderSet             │                           │
│    │  2. CheckExecution preflight     │                           │
│    │  3. ragengine.Execute            │                           │
│    │     - corpus prep (chunk/embed)  │                           │
│    │     - per-query retrieval        │                           │
│    │     - rerank (Mac BGE)           │                           │
│    │     - answer generation (qwen3)  │                           │
│    │  4. Emit artifacts + traces      │                           │
│    └─────────────────────────────────┘                           │
│                                      │                           │
│                                      ▼                           │
│              Run + Attempts + Artifacts + Metrics + Traces        │
│                                      │                           │
└──────────────────────────────────────┼───────────────────────────┘
                                       │
                                       ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Evidence and Export                            │
│                                                                  │
│  researchctl lab runs list/show/export                           │
│  rag-eval study compile (reconstruction verification)            │
│  Quality metrics: precision, recall, MRR, nDCG, hit-rate        │
│  Usage: input/output tokens, embedding tokens, provider cost    │
│  Trace: rag-query-trace/v2 with all operator stages              │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### Key packages

| Package | Path | Responsibility |
|---|---|---|
| `ragcontract` | `pkg/ragcontract/` | Dependency-free wire contracts: `Study`, `ProductPlan`, `PipelineIR`, `QueryTrace`, `Measure` |
| `ragmodel` | `pkg/ragmodel/` | JavaScript-facing builders: `Study`, `Variant`, `Pipeline`, `QueryPlan`, `Descriptor` |
| `ragcompiler` | `pkg/ragcompiler/` | Normalization and expansion: `ExpandStudy`, `CompileProduct` |
| `ragoperators` | `pkg/ragoperators/` | Operator implementations: chunk, represent, embed, index, retrieve, collapse, fuse, hydrate, rerank, answer, evaluate |
| `ragengine` | `pkg/ragengine/` | Pipeline execution: `Execute(ctx, execution, corpus, dataset, trace, options)` |
| `ragproviders` | `pkg/ragproviders/` | Host configuration, `ProviderSet`, manifest registries, cache |
| `ragproviders/geppetto` | `pkg/ragproviders/geppetto/` | Geppetto adapters: `Generator`, `Embedder`, `Reranker` |
| `researchctladapter` | `pkg/researchctladapter/` | Bridge to researchctl: input resolution, specification wrapping, execution, export |
| `ragproduct` | `pkg/ragproduct/` | Online product runtime (not used for studies) |

### Key files for this study

- `experiments/real-provider-v2/base.js` — shared pipeline (chunk/embed/index) and retrieval plan (6 channels, RRF fusion, hydration)
- `experiments/real-provider-v2/study.js` — retrieval-only study (no rerank/answer)
- `experiments/real-provider-v2/study-full.js` — full study with rerank + answer generation
- `experiments/real-provider-v2/inputs.json` — catalog references to corpus snapshot and evaluation dataset
- `experiments/real-provider-v2/manifests/models/` — generator, embedder, reranker model manifests
- `experiments/real-provider-v2/manifests/prompts/` — summary, questions, grounded-answer prompt manifests
- `experiments/real-provider-v2/schemas/` — answer, questions, summary JSON schemas
- `experiments/real-provider-v2/provider-config.example.yaml` — host configuration template

## 4. The TTC evaluation dataset

### Structure

The evaluation dataset `candidate:ttc-expansion-v1` is stored in `data/rag-eval.db` table `evaluation_datasets`. It contains 148 query cards, each with:

```json
{
  "id": "ttc-expand-001",
  "provenance": {
    "answerability": "expected-answerable",
    "origin": "ttmp/.../04-ttc-evaluation-expansion-v0-70-proposed-cards.md",
    "sourceDocumentIds": ["wp:3699"]
  },
  "query": "What mature height, width, hardiness zone, and sun exposure are catalogued for Thuja Green Giant?",
  "relevantDocumentRevisionIds": ["sha256:b715f72dbd3bf26d3f2c9a28a6a106a5f4c1c133a31395a8ee7a31be59303460"]
}
```

### Answerability categories

| Category | Count (approx) | Description |
|---|---|---|
| `expected-answerable` | ~130 | Has relevant document IDs; retrieval should find them |
| `unanswerable-in-declared-corpus` | ~5 | No relevant documents; system should abstain or return no results |
| `ambiguous-requires-policy-review` | ~2 | Ethical/policy edge cases |
| `unknown-requires-source-review` | ~5 | May or may not be answerable; needs human review |
| `unanswerable-in-frozen-snapshot` | ~1 | Answerable in live site but not in frozen corpus |

### Relevance target

The study uses `relevanceTarget: "unit"`, meaning evaluation maps retrieved chunk IDs back to their parent unit (source document) and checks against `relevantDocumentRevisionIds`. A hit is any retrieved chunk whose parent document revision matches a relevant ID.

### How evaluation works

The `evaluateOperator` in `pkg/ragoperators/evaluate.go` receives:

1. The query with `RelevantIDs` (mapped from `relevantDocumentRevisionIds` to unit IDs).
2. The hydrated evidence list (ranked retrieval results).
3. The requested measures (precision@5, recall@5, hit-rate@5, MRR, nDCG@5).

```go
// Pseudocode for evaluation
func Evaluate(query Query, evidence []Evidence, measures []Measure, ...) []Metric {
    relevantSet := set(query.RelevantIDs)
    for cutoff := range cutoffs {
        topK := evidence[:cutoff]
        hits := count(topK where evidence.parentUnitID in relevantSet)
        precision[cutoff] = hits / cutoff
        recall[cutoff] = hits / len(relevantSet)
        hitRate[cutoff] = hits > 0 ? 1 : 0
    }
    mrr := 1 / rankOfFirstRelevant(evidence)
    ndcg[cutoff] := DCG(evidence, relevantSet, cutoff) / IDCG(relevantSet, cutoff)
}
```

## 5. The pipeline

### Corpus preparation (query-independent)

```
Corpus (200 docs)
    │
    ▼
units.identity          ← each document is one unit
    │
    ▼
chunks.recursive        ← 1200-rune chunks, no overlap
    │
    ├──────────────────────────────────┐
    ▼                                  ▼
representations.raw              representations.structured-summary
(raw chunk text)                 (qwen3:8b generates JSON summary)
    │                                  │
    │                                  ▼
    │                    representations.synthetic-questions
    │                    (qwen3:8b generates 4 questions per chunk)
    │                                  │
    └──────────────┬───────────────────┘
                   ▼
        representations.merge
                   │
                   ▼
            embed.model              ← nomic-embed-text, 768 dims, cosine, L2
                   │
                   ▼
          index.bleve-multi          ← lexical + vector index
```

### Per-query retrieval

```
Query text
    │
    ├──▶ retrieve.bm25 (raw)      ──▶ collapse.parent ──┐
    ├──▶ retrieve.vector (raw)    ──▶ collapse.parent ──┤
    ├──▶ retrieve.bm25 (summary) ──▶ collapse.parent ──┤
    ├──▶ retrieve.vector (summary)──▶ collapse.parent ──┤
    ├──▶ retrieve.bm25 (question)──▶ collapse.parent ──┤
    ├──▶ retrieve.vector (question)──▶ collapse.parent──┤
    │                                                    │
    │                                          fusion.weighted-rrf
    │                                          (raw.vector weight = 2)
    │                                                    │
    │                                          collapse.final
    │                                                    │
    │                                          hydrate.source-evidence
    │                                                    │
    │                                          [rerank.cross-encoder]  ← Mac BGE, top 20 → top 5
    │                                                    │
    │                                          [generate.answer]        ← qwen3:8b, grounded answer
    │                                                    │
    └──────────────────────────────────────────────▶ evaluate (precision, recall, MRR, nDCG)
```

### Study vs. product

The **study** (`study-full.js`) runs through researchctl with custody: immutable specifications, run/attempt lifecycle, artifact verification, metrics, traces, and export. Each query is one attempt within a single run.

The **product** (`product.js`) runs through `ragproduct.Runtime` with an HTTP lifecycle: request/response, no researchctl custody. It is for online serving, not evaluation.

This ticket uses the **study** path.

## 6. Provider configuration

### Models

| Role | Model | Endpoint | Manifest |
|---|---|---|---|
| Generator | `qwen3:8b` | Ollama `http://127.0.0.1:11434/v1` | `manifests/models/generator-primary.json` |
| Embedder | `nomic-embed-text:latest` | Ollama `http://127.0.0.1:11434` | `manifests/models/embedding-primary.json` |
| Reranker | `bge-reranker-v2-m3:q4` | Mac llama.cpp `http://127.0.0.1:18012` (SSH tunnel) | `manifests/models/reranker-primary.json` |

### SSH tunnel for Mac reranker

```bash
ssh -fN \
  -o BatchMode=yes \
  -o ExitOnForwardFailure=yes \
  -o ServerAliveInterval=30 \
  -o ServerAliveCountMax=3 \
  -L 18012:127.0.0.1:8012 \
  mimimi-2.local
```

Verify: `curl http://127.0.0.1:18012/health` → `{"status":"ok"}`

### Host configuration

Copy `experiments/real-provider-v2/provider-config.example.yaml` to a temporary directory outside the repository. Set environment variables:

```bash
export RAG_EMBEDDING_BASE_URL=http://127.0.0.1:11434
export RAG_GENERATOR_BASE_URL=http://127.0.0.1:11434/v1
export RAG_RERANKER_BASE_URL=http://127.0.0.1:18012
```

### ProviderSet construction

`ragproviders.Load(ctx, configPath)` (`pkg/ragproviders/provider_set.go:49`) reads the host config, loads model/prompt manifests, schema registry, and cache, then constructs:

- `Generator` (`geppetto.Generator`) — wraps Geppetto's streamed OpenAI-compatible chat completion
- `Embedder` (`geppetto.Embedder`) — wraps Geppetto's batch embedding provider
- `Reranker` (`geppetto.Reranker`) — wraps Geppetto's llama.cpp rerank provider
- `Cache` (`DiskCache`) — content-addressed filesystem cache for generation results

### Execution preflight

`ProviderSet.CheckExecution(execution)` (`pkg/ragproviders/provider_set.go:185`) validates every provider-backed node against loaded manifests before execution. It checks:

- Model manifest resolution for each `model` config field
- Prompt manifest resolution for each `prompt` config field
- Schema registry resolution for each `outputSchema` field
- Embedding dimensions match
- Reranker truncation/tokenization match (defaults from manifest if empty)
- Cache and generator availability

## 7. Execution flow

### Step-by-step

1. **Validate the study:**
   ```bash
   rag-eval study validate experiments/real-provider-v2/study-full.js \
     --inputs experiments/real-provider-v2/inputs.json \
     --ttc-database data/rag-eval.db
   ```

2. **Initialize the laboratory:**
   ```bash
   researchctl lab init --project project.yaml --database /tmp/rag-eval.db
   ```

3. **Run the study:**
   ```bash
   rag-eval study run experiments/real-provider-v2/study-full.js \
     --project project.yaml \
     --experiment-id EXP-001 \
     --inputs experiments/real-provider-v2/inputs.json \
     --artifact-root /tmp/artifacts \
     --database /tmp/rag-eval.db \
     --ttc-database data/rag-eval.db \
     --researchctl-command researchctl \
     --worker-command rag-worker \
     --worker-arg --provider-profile --worker-arg real \
     --worker-arg --provider-config --worker-arg /tmp/providers.yaml \
     --spec-output-dir /tmp/specs \
     --timeout 4h \
     --max-attempts 1
   ```

4. **Inspect results:**
   ```bash
   researchctl lab runs list --project project.yaml --output json
   researchctl lab runs show <RUN_ID> --project project.yaml --output json
   ```

5. **Verify reconstruction:**
   ```bash
   rag-eval study compile experiments/real-provider-v2/study-full.js \
     --inputs experiments/real-provider-v2/inputs.json \
     --ttc-database data/rag-eval.db \
     --spec-output-dir /tmp/recompile
   cmp /tmp/specs/<spec>.json /tmp/recompile/<spec>.json
   ```

### What happens inside the worker

```
rag-worker starts
    │
    ▼
Parse --provider-profile real --provider-config providers.yaml
    │
    ▼
ragproviders.Load(ctx, configPath) → ProviderSet
    │
    ▼
ProviderSet.CheckExecution(execution) → preflight validation
    │
    ▼
ragengine.Execute(ctx, execution, corpus, dataset, trace, options)
    │
    ├── Phase 1: Corpus preparation (once)
    │   ├── units.identity → 200 units
    │   ├── chunks.recursive → ~1807 chunks (1200 runes each)
    │   ├── representations.raw → 1807 raw representations
    │   ├── representations.structured-summary → 1807 summaries (qwen3:8b)
    │   ├── representations.synthetic-questions → 7228 questions (4 per chunk)
    │   ├── representations.merge → 10845 merged representations
    │   ├── embed.model → 10845 × 768-dim vectors (nomic-embed-text)
    │   └── index.bleve-multi → lexical + vector index
    │
    ├── Phase 2: Per-query execution (×148)
    │   ├── 6 retrieval channels (BM25 + vector × raw/summary/question)
    │   ├── 6 channel collapses
    │   ├── fusion.weighted-rrf
    │   ├── collapse.final
    │   ├── hydrate.source-evidence (top 5)
    │   ├── rerank.cross-encoder (Mac BGE, 20→5)
    │   ├── generate.answer (qwen3:8b, grounded answer with citations)
    │   └── evaluate (precision@5, recall@5, hit-rate@5, MRR, nDCG@5)
    │
    └── Phase 3: Emit artifacts, traces, metrics
        ├── pipeline-ir.json
        ├── unit-set.json, chunk-set.json
        ├── representation-sets (raw, summary, questions, merged)
        ├── embedding-set.json
        ├── index-manifest.json, index-records.json
        ├── query-traces.json (one per query)
        └── metrics (per-query and aggregate)
```

### Time estimate

The bounded 1-record study took ~75 seconds per query (including ~64s for answer generation). The full 200-record corpus will have:

- **Corpus preparation:** ~1807 chunks × (summary + 4 questions) = ~9035 generation calls. At ~5-15s each on local Ollama, this is **12-37 hours** without caching.
- **Per-query retrieval + rerank + answer:** ~75s × 148 queries = ~3 hours.
- **Total estimate:** 15-40 hours with caching, depending on cache hit rate.

**Mitigation:** The content-addressed cache (`/tmp/researchctl-015-real-provider-host/cache/`) persists across runs. If the same chunk text produces the same summary/questions, cached results are reused. The first run materializes the cache; subsequent runs are faster.

**Alternative:** Use the Mac's `qwen3.6:27b` for faster generation by tunneling Mac Ollama to local port 11435 and updating the generator manifest. This was tested but was too slow over the tunnel for structured generation. The local `qwen3:8b` is the safer choice.

## 8. Metrics and quality interpretation

### What the metrics mean

| Metric | Formula | Interpretation |
|---|---|---|
| Precision@5 | (relevant in top 5) / 5 | Of the top 5 results, how many are relevant? |
| Recall@5 | (relevant in top 5) / (total relevant) | Of all relevant docs, how many were found in top 5? |
| Hit-rate@5 | 1 if any relevant in top 5, else 0 | Did the system find at least one relevant doc? |
| MRR | 1 / rank of first relevant | How high is the first relevant result? |
| nDCG@5 | DCG@5 / IDCG@5 | How well-ordered are the relevant results? |

### Expected quality ranges

For a well-functioning RAG system on a domain-specific corpus:
- Precision@5: 0.4-0.8 (2-4 of 5 results relevant)
- Recall@5: 0.3-0.7 (may not find all relevant docs)
- Hit-rate@5: 0.7-0.95 (finds at least one relevant doc most of the time)
- MRR: 0.5-0.8 (first relevant result in top 1-2)
- nDCG@5: 0.3-0.7

### What zero metrics mean

The bounded study produced all-zero quality metrics because the single evaluation query had no relevance IDs. The full study will have real relevance IDs and should produce non-zero metrics.

### Unanswerable queries

For `unanswerable-in-declared-corpus` queries, the correct behavior is:
- Retrieval returns no relevant results (hit-rate = 0, precision = 0)
- Answer generation abstains
- These queries should be analyzed separately from answerable queries

## 9. Risks and mitigations

| Risk | Impact | Mitigation |
|---|---|---|
| Local Ollama too slow for 9035 generation calls | Run takes >24 hours | Use cache; run in background; consider Mac Ollama tunnel |
| Mac reranker tunnel drops | Reranking fails for some queries | `ServerAliveInterval=30`; monitor tunnel; `fail` policy aborts cleanly |
| Memory pressure from 10845 embeddings | OOM | 10845 × 768 × 4 bytes = ~33MB (manageable) |
| Chunk count differs from estimate | Time estimate wrong | Run `study explain` first to count nodes |
| Citation normalization edge cases | Answer rejected | The `rank.go` suffix-match normalization handles `chunk:` prefix stripping |

## 10. Implementation plan

### Task 1: Prepare the study

- Verify `study-full.js` validates with the full catalog inputs
- Verify the SSH tunnel to Mac reranker is stable
- Verify local Ollama has `qwen3:8b` and `nomic-embed-text:latest`
- Copy provider config to a temporary host directory
- Initialize a fresh researchctl laboratory database

### Task 2: Run a bounded preview first

- Run `study-full.js` with the 1-record bounded corpus to verify rerank + answer work through researchctl
- Inspect the trace for reranking and generation stages
- Verify metrics are non-zero when relevance IDs are present

### Task 3: Run the full study

- Run `study-full.js` with the full 200-record corpus and 148-query dataset
- Monitor progress (worker emits operator-completed events)
- Record run ID, attempt ID, specification ID

### Task 4: Inspect and export

- List runs and show the completed run
- Export the run to JSON
- Verify specification reconstruction (byte-identical recompile)
- Extract aggregate metrics

### Task 5: Analyze and report

- Separate answerable vs. unanswerable query results
- Compute aggregate metrics for answerable queries only
- Inspect per-query traces for failure cases
- Write the quality report with identities, metrics, usage, cost, and limitations

## 11. API references

### Study compilation

```go
// pkg/ragmodel/compile.go:164
func CompileStudy(value *Study, options CompileOptions) (ragcontract.Study, []ragcontract.ExpandedCell, error)
```

Compiles a `Study` (from JavaScript) into a `ragcontract.Study` (typed IR) with expanded cells. Each cell is one variant × factor combination × replicate.

### Input resolution

```go
// pkg/researchctladapter/adapter.go:68
func ResolveInputs(ctx context.Context, document InputDocument, baseDir, artifactRoot string, catalog CatalogResolver) (ResolvedInputs, error)
```

Resolves input references (catalog aliases or file URIs) into staged, verified envelope files. The TTC catalog resolver (`pkg/researchctladapter/ttc.go:20`) reads from `data/rag-eval.db`.

### Specification wrapping

```go
// pkg/researchctladapter/run.go:241
func WrapExecution(execution ragcontract.PipelineExecution, resolved ResolvedInputs, displayName string) (lab.SpecificationRecord, error)
```

Wraps a pipeline execution into a researchctl specification record with canonical identity (SHA-256 of the canonical JSON).

### Execution

```go
// pkg/researchctladapter/run.go:131
func ExecuteSpecification(ctx context.Context, specification lab.SpecificationRecord, options RunOptions) (RunResult, error)
```

Executes a specification through researchctl's `experiment execute-spec` command, which launches the worker subprocess.

### Pipeline execution

```go
// pkg/ragengine/engine.go
func (e *Engine) Execute(ctx context.Context, execution ragcontract.PipelineExecution, corpus ragoperators.CorpusArtifact, dataset ragoperators.EvaluationDataset, trace *ragcontract.QueryTrace, options Options) (*Result, error)
```

Executes the pipeline: corpus preparation (once), then per-query retrieval/rerank/answer/evaluate.

### Evaluation

```go
// pkg/ragoperators/evaluate.go:13
func Evaluate(query Query, evidence []Evidence, answer *Answer, measures []ragcontract.Measure, timing map[string]int64, usage Usage, failures []ragcontract.FailureTrace, storageBytes int64) []Metric
```

Computes quality metrics from retrieved evidence against relevance judgments.

## 12. File reference index

| File | Lines | Purpose |
|---|---|---|
| `experiments/real-provider-v2/base.js` | ~55 | Shared pipeline and retrieval plan |
| `experiments/real-provider-v2/study-full.js` | ~65 | Full study with rerank + answer |
| `experiments/real-provider-v2/inputs.json` | ~15 | Catalog references |
| `experiments/real-provider-v2/manifests/models/generator-primary.json` | ~15 | qwen3:8b manifest |
| `experiments/real-provider-v2/manifests/models/embedding-primary.json` | ~15 | nomic-embed-text manifest |
| `experiments/real-provider-v2/manifests/models/reranker-primary.json` | ~15 | BGE reranker manifest |
| `experiments/real-provider-v2/manifests/prompts/ttc-summary-v1.txt` | 1 | Summary prompt |
| `experiments/real-provider-v2/manifests/prompts/ttc-questions-v1.txt` | 1 | Questions prompt |
| `experiments/real-provider-v2/manifests/prompts/ttc-grounded-answer-v1.txt` | 1 | Answer prompt |
| `experiments/real-provider-v2/schemas/answer.json` | ~15 | Answer JSON schema |
| `experiments/real-provider-v2/schemas/questions.json` | ~15 | Questions JSON schema |
| `experiments/real-provider-v2/schemas/summary.json` | ~15 | Summary JSON schema |
| `experiments/real-provider-v2/provider-config.example.yaml` | ~30 | Host config template |
| `pkg/ragoperators/rank.go` | ~400 | Rerank and answer operators |
| `pkg/ragoperators/evaluate.go` | ~100 | Metric evaluation |
| `pkg/ragoperators/types.go` | ~170 | Core types: Query, Evidence, Chunk, Environment |
| `pkg/ragengine/engine.go` | ~200 | Pipeline execution engine |
| `pkg/ragproviders/provider_set.go` | ~340 | ProviderSet, CheckExecution, Load |
| `pkg/ragproviders/geppetto/generation.go` | ~180 | Geppetto generator adapter |
| `pkg/ragproviders/geppetto/embeddings.go` | ~60 | Geppetto embedder adapter |
| `pkg/ragproviders/geppetto/reranker.go` | ~100 | Geppetto reranker adapter |
| `pkg/researchctladapter/adapter.go` | ~260 | Input resolution and expansion |
| `pkg/researchctladapter/ttc.go` | ~150 | TTC catalog resolver |
| `pkg/researchctladapter/run.go` | ~210 | Execution and export |
| `pkg/ragmodel/compile.go` | ~260 | Study and product compilation |
| `pkg/ragmodel/builders.go` | ~400 | JavaScript-facing builders |
| `pkg/ragcontract/types.go` | ~170 | Wire contracts |
| `pkg/ragcontract/trace.go` | ~100 | Query trace contract |
| `data/rag-eval.db` | — | TTC catalog database (200 docs, 148 queries) |
