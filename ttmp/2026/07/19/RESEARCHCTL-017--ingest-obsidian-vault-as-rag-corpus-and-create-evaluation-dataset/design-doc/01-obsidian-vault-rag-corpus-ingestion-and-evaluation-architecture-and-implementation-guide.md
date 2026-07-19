---
Title: 'Obsidian vault RAG corpus ingestion and evaluation: architecture and implementation guide'
Ticket: RESEARCHCTL-017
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
    - Path: abs:///home/manuel/code/wesen/go-go-golems/go-go-parc
      Note: |-
        Obsidian vault root (112 markdown files, 256MB)
        Obsidian vault root
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-eval/cmds/corpus/snapshot_ttc.go
      Note: TTC corpus snapshot command (pattern for vault snapshot)
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/cmd/rag-eval/cmds/source/scan.go
      Note: Source scan CLI command
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/ingest/scanner.go
      Note: Filesystem scanner
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/services/corpus/service.go
      Note: Corpus snapshot service
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/internal/services/source/service.go
      Note: Source ingestion service
    - Path: abs:///home/manuel/workspaces/2026-07-13/rag-eval-ttc/rag-evaluation-system/pkg/researchctladapter/ttc.go
      Note: |-
        TTC catalog resolver (pattern for vault resolver)
        TTC catalog resolver pattern
ExternalSources: []
Summary: Intern-facing guide for ingesting the Obsidian vault as a RAG corpus, creating an evaluation dataset, and running quality evaluation.
LastUpdated: 2026-07-19T16:00:00-04:00
WhatFor: Enable a new engineer to understand the vault structure and the ingestion/evaluation pipeline.
WhenToUse: Read before starting work on RESEARCHCTL-017.
---


# Obsidian vault RAG corpus ingestion and evaluation

## 1. Executive summary

This ticket ingests the Obsidian vault at `/home/manuel/code/wesen/go-go-golems/go-go-parc` as a RAG evaluation corpus, creates an evaluation dataset with relevance judgments, and runs a real-provider quality study against it. The vault contains 112 markdown files across Research, Projects, Logs, and Tickets directories. The RAG pipeline has never touched this data; this ticket bridges that gap.

The output will be the first RAG quality evaluation on personal knowledge base content, using the same infrastructure proven on the TTC corpus.

## 2. Problem statement and scope

### What we have

- **Obsidian vault** at `/home/manuel/code/wesen/go-go-golems/go-go-parc`:
  - 112 markdown files (excluding `.git`, `.obsidian`, `.pi`, templates, guidelines)
  - 256MB total (includes attachments)
  - Structure: `Research/` (KB, Institute, playbooks, TIL), `Projects/2026/`, `Logs/2026/`, `Tickets/2026/`
  - Content types: knowledge base articles, project notes, research sources, book summaries, playbooks, guidelines
  - Obsidian-flavored markdown: wikilinks (`[[...]]`), callouts (`> [!summary]`), frontmatter, embeds
- **RAG evaluation infrastructure** (proven on TTC):
  - Corpus ingestion → chunking → representation → embedding → indexing → retrieval → evaluation
  - researchctl custody for runs, artifacts, traces, metrics
  - Real provider qualification (Ollama + Mac reranker)

### What we need

1. Ingest vault markdown files as source documents in a RAG corpus database.
2. Create a corpus snapshot manifest (immutable, content-addressed).
3. Create an evaluation dataset with queries and relevance judgments.
4. Run a real-provider study against the vault corpus.
5. Produce quality metrics.

### What is out of scope

- TTC cross-corpus evaluation — that is a follow-up.
- Vault structure optimization or content editing — this ticket evaluates the vault as-is.
- Real-time vault sync — this is a one-time snapshot.

## 3. Vault structure

```
go-go-parc/
├── index.md                    # Vault home/index
├── Research/
│   ├── KB/                     # Knowledge base
│   │   ├── Fundamentals/       # access-control, encoding, sandbox principles
│   │   ├── On-Ramp/            # getting-started guides
│   │   ├── Projects/           # project descriptions (rag-evaluation-system.md, etc.)
│   │   └── Tribal/             # tribal knowledge (goja-embedding, etc.)
│   ├── Institute/
│   │   ├── Articles/           # deep technical articles
│   │   ├── Books/              # book summaries and research methodology
│   │   ├── Guidelines/         # code review, deep research, process design
│   │   ├── Proposals/          # technical proposals
│   │   ├── Sources/            # raw research sources
│   │   └── Wiki/               # reference wiki entries
│   ├── playbooks/              # operational playbooks (ollama, bleve, etc.)
│   └── TIL/                    # today I learned
├── Projects/
│   └── 2026/                   # project notes for 2026
├── Logs/
│   └── 2026/                   # daily/weekly logs
├── Tickets/
│   └── 2026/                   # ticket documentation
├── Attachments/                 # images, PDFs (not markdown)
└── ttmp/                        # ticket workspace (templates, guidelines)
```

### Content characteristics

- **Frontmatter:** YAML metadata (title, tags, status, type, created, repo)
- **Wikilinks:** `[[Article Name]]` or `[[Article Name|alias]]`
- **Callouts:** `> [!summary]`, `> [!warning]`, `> [!info]`
- **Code blocks:** Go, JavaScript, bash, JSON, YAML
- **Mermaid diagrams:** `mermaid` fenced code blocks
- **Embeds:** `![[file]]` for transclusion
- **Tags:** `#tag` inline and in frontmatter

### Files by type (approximate)

| Directory | Files | Avg size | Content type |
|---|---|---|---|
| `Research/KB/` | ~15 | 2-8KB | Knowledge base articles |
| `Research/Institute/` | ~25 | 2-15KB | Research articles, book summaries |
| `Research/playbooks/` | ~8 | 1-4KB | Operational playbooks |
| `Research/TIL/` | ~2 | 0.5-2KB | Short learnings |
| `Projects/2026/` | ~5 | 1-5KB | Project notes |
| `Logs/2026/` | ~10 | 0.5-3KB | Daily/weekly logs |
| `Tickets/2026/` | ~15 | 2-10KB | Ticket documentation |
| Other | ~32 | varies | Templates, guidelines, index |

## 4. System architecture for vault ingestion

### Overview

The existing RAG evaluation system has a source ingestion pipeline (`internal/services/source/`) and a corpus snapshot service (`internal/services/corpus/`). The TTC corpus was ingested from a WordPress SQLite export. The vault needs a different ingestion path: filesystem scanning of markdown files.

```
┌─────────────────────────────────────────────────────────────┐
│                    Vault Ingestion                           │
│                                                             │
│  go-go-parc/                    rag-eval source scan         │
│  ├── Research/*.md     ──────▶  (filesystem scanner)         │
│  ├── Projects/*.md     ──────▶  → source records              │
│  ├── Logs/*.md         ──────▶  → document revisions         │
│  └── Tickets/*.md      ──────▶  → corpus snapshot            │
│                                    (manifest + data)         │
│                                         │                    │
│                                         ▼                    │
│                              rag-corpus-snapshot-manifest/v2 │
│                              (content-addressed, immutable)   │
│                                         │                    │
└─────────────────────────────────────────┼────────────────────┘
                                          │
                                          ▼
┌─────────────────────────────────────────────────────────────┐
│                    Evaluation Dataset Creation               │
│                                                             │
│  Manual/semi-automated query creation:                      │
│  - "What is the RAG evaluation system?"                     │
│  - "How does bleve vector search work?"                     │
│  - "What are the sandbox principles for host-mediated       │
│    execution?"                                              │
│  Each query has relevantDocumentRevisionIds                  │
│                                         │                    │
│                                         ▼                    │
│                    rag-evaluation-dataset-manifest/v2       │
│                                         │                    │
└─────────────────────────────────────────┼────────────────────┘
                                          │
                                          ▼
┌─────────────────────────────────────────────────────────────┐
│                    Study Execution (same as TTC)             │
│                                                             │
│  study.js + inputs.json + providers.yaml                    │
│    → researchctl → rag-worker → ragengine.Execute            │
│    → metrics, traces, artifacts                             │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

### Ingestion path

The existing `rag-eval source scan` command (`cmd/rag-eval/cmds/source/scan.go`) scans a filesystem directory for source files. It creates source records and document revisions in the RAG SQLite database.

```go
// Pseudocode for vault ingestion
func ingestVault(vaultPath string, db *sql.DB) error {
    files := walkMarkdownFiles(vaultPath, excludeDirs{
        ".git", ".obsidian", ".pi", "ttmp/_templates", "ttmp/_guidelines",
        "Attachments", ".trash",
    })
    for _, file := range files {
        content := readFile(file)
        frontmatter := parseYAMLFrontmatter(content)
        body := stripFrontmatter(content)
        source := SourceRecord{
            ID:        sha256(file.Path + content),
            SessionID: "obsidian-vault",
            Ordinal:   file.Index,
            Role:      "obsidian-note",
            Text:      body,
            Metadata:  frontmatter,
        }
        db.Insert("sources", source)
    }
    return createCorpusSnapshot(db, "obsidian-vault-v1")
}
```

### Corpus snapshot

A corpus snapshot is an immutable, content-addressed manifest + data envelope:

```json
{
  "manifest": {
    "schemaVersion": "rag-corpus-snapshot-manifest/v2",
    "digest": "sha256:<hash-of-corpus-data>",
    "parents": [],
    "sourceNamespace": "obsidian-vault",
    "recordSchema": "rag-source-record/v2",
    "ordering": "session-ordinal-id",
    "recordCount": 112
  },
  "corpus": {
    "schemaVersion": "rag-source-record-set/v2",
    "records": [
      {
        "id": "sha256:<hash>",
        "sessionId": "obsidian-vault",
        "ordinal": 0,
        "role": "obsidian-note",
        "text": "# RAG Evaluation System\n\n...",
        "metadata": {
          "title": "RAG Evaluation System",
          "tags": ["knowledge-base", "project", "rag"],
          "source_path": "Research/KB/Projects/rag-evaluation-system.md"
        }
      }
    ]
  }
}
```

### Evaluation dataset

The evaluation dataset follows the same schema as the TTC dataset:

```json
{
  "manifest": {
    "schemaVersion": "rag-evaluation-dataset-manifest/v2",
    "digest": "sha256:<hash>",
    "parents": [{"role": "corpus", "digest": "sha256:<corpus-digest>"}],
    "datasetId": "obsidian-vault-v1",
    "split": "candidate",
    "status": "candidate",
    "relevanceTarget": "unit",
    "queryCount": 30
  },
  "dataset": {
    "schemaVersion": "rag-evaluation-queries/v2",
    "queries": [
      {
        "id": "vault-001",
        "query": "What is the RAG evaluation system and what does it do?",
        "relevantDocumentRevisionIds": ["sha256:<hash-of-rag-eval-system-article>"]
      }
    ]
  }
}
```

## 5. Markdown processing

### Frontmatter handling

Obsidian markdown files start with YAML frontmatter:

```yaml
---
title: "RAG Evaluation System"
tags: [knowledge-base, project, rag]
status: active
type: knowledge-base
created: "2026-07-15"
---
```

The ingestion should:
1. Parse frontmatter as metadata (not part of the searchable text).
2. Use the `title` field as the document title.
3. Store tags and other metadata for potential filtering.
4. Use the body (after frontmatter) as the source text for chunking.

### Wikilink handling

Wikilinks (`[[Article Name]]`) are part of the text and should be preserved during ingestion. They provide semantic context for retrieval. The chunker will split them naturally.

Options:
- **Preserve as-is:** `[[RAG Evaluation System]]` stays in the text. The embedder and BM25 index see the raw wikilink syntax.
- **Strip to text:** `RAG Evaluation System` (remove brackets). Simpler for BM25 but loses link semantics.
- **Resolve to path:** Replace with the file path. Not useful for retrieval.

**Recommendation:** Preserve as-is. The brackets are minimal noise and the link text is semantically meaningful.

### Callout handling

Callouts (`> [!summary]`) are blockquotes with metadata. They should be preserved as part of the text. The chunker will include them in the appropriate chunk.

### Code block handling

Code blocks (fenced with ` ``` `) should be preserved. They contain technical content that is part of the knowledge base. The chunker's rune-based splitting may break code blocks across chunk boundaries; this is acceptable for retrieval but may produce incomplete code in representations.

### Embed handling

Embeds (`![[file]]`) reference other files. For ingestion, these should be:
1. Left as-is in the text (the embed syntax is a reference, not content).
2. Or resolved to the embedded file's content (more complex, may cause recursion).

**Recommendation:** Leave as-is for the first version. Resolving embeds is a follow-up.

## 6. Evaluation dataset design

### Query creation strategy

Creating a good evaluation dataset requires queries that:
1. Have clear relevance judgments (which documents answer the query).
2. Cover different query types (factual, comparative, procedural).
3. Include unanswerable queries (negative controls).
4. Are realistic (what a user would actually ask).

### Semi-automated approach

1. **Generate candidate queries from document titles and summaries:**
   ```python
   # Pseudocode for query generation
   for doc in vault_documents:
       title = doc.frontmatter.get("title", "")
       summary = generate_summary(doc.text)  # using qwen3:8b
       questions = generate_questions(doc.text)  # using qwen3:8b
       for q in questions:
           candidate_queries.append({
               "query": q,
               "relevantDocumentRevisionIds": [doc.revision_id],
               "provenance": {"answerability": "expected-answerable"}
           })
   ```

2. **Manually review and curate:**
   - Remove duplicates
   - Add comparative queries (spanning multiple documents)
   - Add unanswerable queries
   - Verify relevance judgments

3. **Target: 30-50 queries** for a first evaluation (smaller than TTC's 148, but sufficient for initial quality signal).

### Query categories

| Category | Example | Count (target) |
|---|---|---|
| Factual | "What is the RAG evaluation system?" | 10-15 |
| Comparative | "How does BM25 differ from vector search?" | 5-10 |
| Procedural | "How do I set up Ollama on a Mac?" | 5-10 |
| Unanswerable | "What is the weather in Raleigh?" | 3-5 |
| Cross-document | "What projects use Goja?" | 3-5 |

## 7. Study configuration

### Pipeline

The vault study uses the same pipeline as the TTC study (`base.js`), with potential adjustments:

- **Chunk size:** 1200 runes may be too large for some vault notes. Consider 800 runes for shorter documents.
- **Representations:** Raw + summary + questions (same as TTC).
- **Retrieval:** 6 channels (BM25 + vector × 3 representations).
- **Reranking:** Mac BGE cross-encoder.
- **Answer generation:** qwen3:8b with grounded answer prompt.

### Study file

```javascript
// experiments/obsidian-vault-v1/study.js (pseudocode)
const study = rag.study("obsidian-vault-v1-candidate", (s) =>
    s
        .pipeline(pipeline)
        .dataset(rag.datasets.artifact("evaluation-dataset", {
            split: "candidate",
            status: "candidate",
            relevanceTarget: "unit",
        }))
        .variants((variants) =>
            variants.add("all-real", (entry) =>
                entry
                    .selectRepresentations(["raw", "summary", "question"])
                    .query(() => retrieval())
                    .rerank(rag.rerank.crossEncoder({
                        model: "reranker-primary",
                        candidates: 20,
                        results: 5,
                    }))
                    .generate(rag.generation.answer({
                        model: "generator-primary",
                        prompt: "ttc-grounded-answer-v1",
                        citations: "required",
                        contextBudgetTokens: 6000,
                    }))
            )
        )
        .replicates(1)
        .metrics((metrics) =>
            metrics
                .precisionAt([5])
                .recallAt([5])
                .hitRateAt([5])
                .mrr()
                .ndcgAt([5])
                .latency(["query"])
                .tokenUsage()
                .providerCost()
                .storageBytes()
                .failureRates()
        )
        .tag("evaluationStatus", "candidate")
        .tag("fixtureProviders", "false")
        .tag("benchmarkClaim", "false")
);
```

### Inputs

```json
{
  "inputs": {
    "corpus": {
      "role": "corpus",
      "kind": "manifest-envelope",
      "catalog": {
        "namespace": "obsidian-vault",
        "id": "sha256:<corpus-snapshot-digest>"
      }
    },
    "evaluation-dataset": {
      "role": "evaluation-dataset",
      "kind": "manifest-envelope",
      "catalog": {
        "namespace": "obsidian-vault",
        "id": "candidate:obsidian-vault-v1"
      }
    }
  }
}
```

## 8. Implementation plan

### Task 1: Create vault ingestion tooling

- Write a Go program or CLI command that scans the vault directory for markdown files
- Parse YAML frontmatter and separate it from body text
- Create source records in a new SQLite database (`data/obsidian-vault.db`)
- Exclude `.git`, `.obsidian`, `.pi`, `Attachments`, `.trash`, `ttmp/_templates`, `ttmp/_guidelines`

### Task 2: Create corpus snapshot

- Use the existing corpus snapshot service to create an immutable manifest
- Store the snapshot in `data/obsidian-vault.db`
- Record the digest for use in study inputs

### Task 3: Create evaluation dataset

- Generate candidate queries using the real provider (qwen3:8b)
- Manually curate 30-50 queries with relevance judgments
- Store as an evaluation dataset in `data/obsidian-vault.db`

### Task 4: Create study artifacts

- Create `experiments/obsidian-vault-v1/` directory
- Copy manifests, prompts, schemas from `real-provider-v2`
- Create `base.js`, `study.js`, `inputs.json`
- Create `provider-config.example.yaml`

### Task 5: Run the study

- Validate the study
- Initialize researchctl laboratory
- Run through researchctl with real providers
- Monitor and record run identity

### Task 6: Inspect and report

- Export the run
- Verify reconstruction
- Analyze metrics
- Write quality report

## 9. Risks and mitigations

| Risk | Impact | Mitigation |
|---|---|---|
| Vault content too small (112 files) for meaningful retrieval | Low precision/recall separation | Use 30-50 queries; include cross-document queries |
| Wikilink syntax confuses embedder | Poor semantic representation | Test with and without wikilink stripping |
| Code blocks split across chunks | Incomplete code in representations | Acceptable for retrieval; consider code-aware chunking later |
| Frontmatter parsed as content | Noise in retrieval | Strip frontmatter before chunking |
| Evaluation dataset too easy (queries generated from same model) | Inflated metrics | Manually review queries; include difficult comparative queries |

## 10. API references

### Source scanning

```go
// internal/ingest/scanner.go
func ScanDirectory(root string, opts ScanOptions) ([]SourceFile, error)
```

Scans a filesystem directory for source files. Returns source file metadata.

### Source service

```go
// internal/services/source/service.go
func (s *Service) CreateSource(ctx context.Context, source SourceRecord) error
func (s *Service) ListSources(ctx context.Context) ([]SourceRecord, error)
```

Creates and lists source records in the SQLite database.

### Corpus snapshot service

```go
// internal/services/corpus/service.go
func (s *Service) CreateSnapshot(ctx context.Context, namespace string) (CorpusSnapshot, error)
```

Creates an immutable corpus snapshot from all source records in a namespace.

### TTC catalog resolver (pattern for vault resolver)

```go
// pkg/researchctladapter/ttc.go:20
type TTCCatalog struct{ database string }
func (c *TTCCatalog) Resolve(ctx context.Context, reference InputReference, artifactRoot string) (ResolvedInput, error)
```

The TTC catalog resolver reads from `data/rag-eval.db`. A vault catalog resolver would read from `data/obsidian-vault.db` using the same interface.

## 11. File reference index

| File | Purpose |
|---|---|
| `/home/manuel/code/wesen/go-go-golems/go-go-parc/` | Obsidian vault root |
| `internal/ingest/scanner.go` | Filesystem scanner |
| `internal/services/source/service.go` | Source record CRUD |
| `internal/services/corpus/service.go` | Corpus snapshot creation |
| `internal/services/corpussnapshot/service.go` | Corpus snapshot persistence |
| `cmd/rag-eval/cmds/source/scan.go` | Source scan CLI |
| `cmd/rag-eval/cmds/corpus/snapshot_ttc.go` | TTC snapshot CLI (pattern) |
| `pkg/researchctladapter/ttc.go` | TTC catalog resolver (pattern) |
| `pkg/researchctladapter/adapter.go` | Input resolution framework |
| `pkg/ragoperators/types.go` | SourceRecord, Corpus, Query types |
| `pkg/ragcontract/types.go` | Manifest and record contracts |
| `data/rag-eval.db` | TTC database (pattern for vault DB) |
