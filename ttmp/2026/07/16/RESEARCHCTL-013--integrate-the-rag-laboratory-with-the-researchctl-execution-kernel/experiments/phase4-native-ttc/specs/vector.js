module.exports = {
  "schemaVersion": "rag-retrieval-spec/v1",
  "dataset": {
    "split": "development"
  },
  "representations": [
    {
      "name": "raw",
      "kind": "rawChunks"
    }
  ],
  "metrics": {
    "relevanceAt": "2_SUBSTANTIAL",
    "recallAt": [
      10
    ],
    "mrr": true
  },
  "tags": {
    "corpus": "ttc",
    "status": "candidate"
  },
  "name": "ttc-native-vector",
  "retrieval": {
    "channels": [
      {
        "name": "semantic",
        "backend": "vector",
        "representation": "raw",
        "topK": 50
      }
    ],
    "collapse": "document",
    "results": 10
  }
};
