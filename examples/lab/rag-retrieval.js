// Pure RAG authoring example: export data only. Execution belongs to
// `researchctl experiment run-rag` and an explicit worker.
module.exports = {
  schemaVersion: "rag-retrieval-spec/v1",
  dataset: { split: "development" },
  representations: [{ name: "raw", kind: "rawChunks" }],
  metrics: {
    relevanceAt: "2_SUBSTANTIAL",
    recallAt: [10],
    mrr: true,
  },
  tags: {
    corpus: "ttc",
    status: "candidate",
    source: "native",
  },
  name: "ttc-candidate-weighted-rrf",
  retrieval: {
    channels: [
      { name: "lexical", backend: "bm25", representation: "raw", topK: 50 },
      { name: "semantic", backend: "vector", representation: "raw", topK: 50 },
    ],
    fusion: {
      kind: "rrf",
      rankConstant: 60,
      weights: { semantic: 2.0 },
    },
    collapse: "document",
    results: 10,
  },
};
