module.exports = {
  schemaVersion: "rag-retrieval-spec/v1",
  name: "ttc-expansion-native-rrf",
  dataset: { split: "development" },
  representations: [{ name: "raw", kind: "rawChunks" }],
  retrieval: {
    channels: [
      { name: "bm25", backend: "bm25", representation: "raw", topK: 50 },
      { name: "vector", backend: "vector", representation: "raw", topK: 50 }
    ],
    fusion: { kind: "rrf", rankConstant: 60 },
    collapse: "document",
    results: 10
  },
  metrics: { relevanceAt: "2_SUBSTANTIAL", recallAt: [10], mrr: true },
  tags: { corpus: "ttc", status: "candidate", source: "native" }
};
