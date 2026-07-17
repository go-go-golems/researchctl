package spec

import (
	"strings"
	"testing"
)

func TestCorpusManifestIdentityNormalizesDocumentOrder(t *testing.T) {
	left := NormalizeCorpusManifest(CorpusSnapshotManifest{
		SchemaVersion: CorpusManifestSchema, SourceDigest: digest('a'),
		SelectionAlgorithm: "fixed", DocumentRevisionIDs: []string{"doc-b", "doc-a"},
	})
	right := NormalizeCorpusManifest(CorpusSnapshotManifest{
		SchemaVersion: CorpusManifestSchema, SourceDigest: digest('a'),
		SelectionAlgorithm: "fixed", DocumentRevisionIDs: []string{"doc-a", "doc-b"},
	})
	leftID, _, err := ManifestIdentity(left)
	if err != nil {
		t.Fatal(err)
	}
	rightID, _, err := ManifestIdentity(right)
	if err != nil {
		t.Fatal(err)
	}
	if leftID != rightID {
		t.Fatalf("set-like document order changed identity: %s != %s", leftID, rightID)
	}
}

func TestManifestLineage(t *testing.T) {
	corpusDigest, chunkDigest := digest('a'), digest('b')
	chunk := ChunkSetManifest{SchemaVersion: ChunkSetManifestSchema, CorpusSnapshotDigest: corpusDigest}
	bm25 := &BM25IndexManifest{SchemaVersion: BM25ManifestSchema, ChunkSetDigest: chunkDigest}
	embedding := &EmbeddingSetManifest{SchemaVersion: EmbeddingManifestSchema, ChunkSetDigest: chunkDigest}
	evaluation := EvaluationDatasetManifest{SchemaVersion: EvaluationManifestSchema, CorpusSnapshotDigest: corpusDigest}
	representations := []RepresentationSetManifest{{SchemaVersion: RepresentationManifestSchema, ChunkSetDigest: chunkDigest}}
	if err := ValidateManifestLineage(corpusDigest, chunkDigest, chunk, bm25, embedding, evaluation, representations); err != nil {
		t.Fatal(err)
	}
	evaluation.CorpusSnapshotDigest = digest('c')
	if err := ValidateManifestLineage(corpusDigest, chunkDigest, chunk, bm25, embedding, evaluation, representations); err == nil || !strings.Contains(err.Error(), "RAG_LINEAGE_EVALUATION") {
		t.Fatalf("expected evaluation lineage failure, got %v", err)
	}
}

func digest(value byte) string { return "sha256:" + strings.Repeat(string(value), 64) }
