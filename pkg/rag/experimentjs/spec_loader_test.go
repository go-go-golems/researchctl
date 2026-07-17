package experimentjs

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadPureRAGSpecification(t *testing.T) {
	path := filepath.Join(t.TempDir(), "experiment.js")
	source := `module.exports = {
  schemaVersion: "rag-retrieval-spec/v1",
  name: "fixture",
  dataset: { split: "development" },
  representations: [{ name: "raw", kind: "rawChunks" }],
  retrieval: { channels: [{ name: "lexical", backend: "bm25", representation: "raw", topK: 10 }], collapse: "document", results: 10 },
  metrics: { relevanceAt: "2_SUBSTANTIAL", recallAt: [10], mrr: true }
};`
	if err := os.WriteFile(path, []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}
	specification, err := LoadSpec(context.Background(), path)
	if err != nil {
		t.Fatal(err)
	}
	if specification.Name != "fixture" || specification.Dataset.Split != "development" {
		t.Fatalf("specification = %#v", specification)
	}
}

func TestLoadPureRAGSpecificationRejectsUnknownFieldAndExtension(t *testing.T) {
	path := filepath.Join(t.TempDir(), "experiment.js")
	if err := os.WriteFile(path, []byte(`module.exports = {schemaVersion:"rag-retrieval-spec/v1", unknown:true};`), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadSpec(context.Background(), path); err == nil {
		t.Fatal("expected strict decode failure")
	}
	if _, err := LoadSpec(context.Background(), filepath.Join(t.TempDir(), "experiment.json")); err == nil {
		t.Fatal("expected extension rejection")
	}
}
